package p117

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p116"
	"sync/atomic"
	p "unsafe"
)

func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bm, c, bn, bo, bp, aa, bq, br, ab, bs, bt, y, bu, bv, ac, bw i
	var bx, ad, b, by, bz, bA, z, bB, ae, bC, bD, bE, bF, bG, A, bH i
	var bI, bJ, bK, bL, af, bM, ag, ah, bN, ai, bO, bP, aj, bQ, ak, al i
	var C, bR, am, bS, an, bT, bU, ao, bV, bW, ap, aq, D, bX, ar, bY i
	var as, at, au, E, bZ, av, b0, aw, ax, ay, F, b1, az, b2, aA, b3 i
	var b4, aB, b5, d, b6, b7, aC, b8, aD, f, G, b9, aE, ca, H, cb i
	var cc, cd, ce, aF, aG, e, K, cf, aH, cg, L, ch, ci, cj, aI, ck i
	var N, cl, g, cm, cn, aJ, co, cp, h, cq, cr, cs, ct, aK, aL, O i
	var aM, aN, aO, k, aP, aQ, P, l, cu, cv, aR, cw, cx, cy, cz, cA i
	var aS, Q, aT, aU, aV, n, aW, aX, R, cB, cC, aY, cD, o, cE, cF i
	var aZ, cG, cH, cI, cJ, cK, a0, a1, a2, a3, S, cL, cM, q, a4, T i
	var cN, cO, a5, cP, a6, U, a7, a8, a9, r, ba, bb, V, cQ, cR, bc i
	var cS, cT, bd, be, bf, bg, W, cU, cV, s, bh, X, cW, cX, cY, bi i
	var cZ, t, c0, c1, bj, c2, c3, c4, c5, c6, c7, Y, c8, w i
	var bk, x, bl, c9, Z, da j
	_ = bw
	bm = m.G0
	c = bm - 48
	m.G0 = c
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4)))
	if bn != 0 {
		goto c
	}
	bo = *I(p.Add(a, v(u(l0))+460))
	if bo == 0 {
		goto c
	}
	bp = *I(p.Add(a, v(u(l0))+592))
	if bp == 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 116, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 40, 1))))
	if br&8 != 0 {
		goto d
	}
	ab = *I(p.Add(a, u(aa)))
	if ab < 772 {
		goto d
	}
	if ab == 65536 {
		goto d
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 523954, 1514, 254750)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 80, 786691, y, y)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = y
i:
	Fn3734(m, Y, 523954, 1712)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	w = 0
e:
	m.G0 = c + 48
	return w
c:
	b = Fn3731(m, 620, 523954, 1529)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 523954, 1531, 254750)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 80, 786691, z, z)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Y = z
	goto i
d:
	bk = *J(p.Add(a, v(u(l0))+1984))
	if bk&1073742080 != 256 {
		goto w
	}
	if bk&262144 != 0 {
		goto j
	}
	bv = *I(p.Add(a, v(u(l0))+888))
	if bv != 0 {
		goto j
	}
w:
	ac = 1
	bw = Fn178(m, l0, ac, 100)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		w = ac
		goto e
	}
a:
	return 0
j:
	ad = 1
	*I(p.Add(a, v(u(l0))+64)) = ad
	*I(p.Add(a, v(u(l0))+2276)) = ad
	goto c
v:
	ae = l0 + 2312
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 116, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 1))))
	if bF&8 != 0 {
		A = 0
		goto x
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 100, 4)))
	A = base.B2i32(bG == 2)
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	if A == 0 {
		goto k
	}
	bH = *I(p.Add(a, v(u(l0))+460))
	if bH == 0 {
		goto y
	}
	bI = *I(p.Add(a, v(u(l0))+592))
	if bI != 0 {
		goto z
	}
y:
	bJ = *I(p.Add(a, v(u(l0))+1840))
	if bJ == 0 {
		goto A
	}
z:
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 523954, 1546, 254750)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	af = 0
	Fn863(m, l0, 10, 244, af, af)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 616, 4)))
	Fn3734(m, c6, 523954, 1711)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Y = b
	goto i
k:
	ak = b + 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(al) < 2 {
		an = 0
		goto B
	}
	C = *I(p.Add(a, u(l1)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	am = bR << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = am
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = al + -2
	*I(p.Add(a, u(l1))) = C + 2
	*I(p.Add(a, u(ak))) = am | bS
	an = 1
B:
	if an != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 523954, 1578, 254750)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ao = 0
	Fn863(m, l0, 50, 160, ao, ao)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
A:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ag == 0 {
		goto D
	}
	ah = *I(p.Add(a, u(l1)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*I(p.Add(a, v(u(l1))+4)) = ag + -1
	ai = 1
	*I(p.Add(a, u(l1))) = ah + ai
	if bN == ai {
		goto k
	}
D:
	Fn2571(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn2573(m, 523954, 1572, 254750)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aj = 0
	Fn863(m, l0, 80, 786691, aj, aj)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
C:
	bW = *I(p.Add(a, u(b)))
	if bW == 0 {
		goto E
	}
	ap = c + 24
	aq = *I(p.Add(a, v(u(l1))+4))
	if u(aq) < 2 {
		as = 0
		goto F
	}
	D = *I(p.Add(a, u(l1)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ar = bX << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = ar
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = aq + -2
	*I(p.Add(a, u(l1))) = D + 2
	*I(p.Add(a, u(ap))) = ar | bY
	as = 1
F:
	if as == 0 {
		goto l
	}
	at = c + 12
	au = *I(p.Add(a, v(u(l1))+4))
	if u(au) < 2 {
		aw = 0
		goto G
	}
	E = *I(p.Add(a, u(l1)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	av = bZ << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = av
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = au + -2
	*I(p.Add(a, u(l1))) = E + 2
	*I(p.Add(a, u(at))) = av | b0
	aw = 1
G:
	if aw == 0 {
		goto l
	}
	ax = c + 8
	ay = *I(p.Add(a, v(u(l1))+4))
	if u(ay) < 2 {
		aA = 0
		goto H
	}
	F = *I(p.Add(a, u(l1)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	az = b1 << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = az
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = ay + -2
	*I(p.Add(a, u(l1))) = F + 2
	*I(p.Add(a, u(ax))) = az | b2
	aA = 1
H:
	if aA != 0 {
		goto I
	}
l:
	Fn2571(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn2573(m, 523954, 1595, 254750)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aB = 0
	Fn863(m, l0, 50, 213, aB, aB)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
f:
	t = *I(p.Add(a, v(u(c))+36))
	if u(t) < 256 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = 0
	Fn2571(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn2573(m, 523954, 1693, 254750)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bj = 0
	Fn863(m, l0, 80, 786691, bj, bj)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
E:
	h = 32
	cq = *I(p.Add(a, v(u(l1))+4))
	if u(cq) < u(h) {
		aK = 0
		goto K
	}
	cr = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, b+8, cr, h)
	cs = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = cs + h
	ct = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ct - h
	aK = 1
K:
	if aK == 0 {
		goto m
	}
	aL = c + 40
	O = 0
	aM = *I(p.Add(a, v(u(l1))+4))
	if aM == O {
		P = O
		goto n
	}
	aN = aM + -1
	aO = *I(p.Add(a, u(l1)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if u(aN) < u(k) {
		P = O
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = aN - k
	aP = 1
	aQ = aO + aP
	*I(p.Add(a, u(l1))) = aQ + k
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = k
	*I(p.Add(a, u(aL))) = aQ
	P = aP
n:
	if P == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if u(l) < 33 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
m:
	Fn2571(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn2573(m, 523954, 1640, 254750)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aR = 0
	Fn863(m, l0, 50, 159, aR, aR)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
I:
	d = *I(p.Add(a, v(u(c))+12))
	if u(d) < 33 {
		goto M
	}
	Fn2571(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn2573(m, 523954, 1600, 254750)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aC = 0
	Fn863(m, l0, 47, 159, aC, aC)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
M:
	aD = b + 336
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	G = 0
	if f < G {
		H = G
		goto o
	}
	b9 = *I(p.Add(a, v(u(l1))+4))
	if u(b9) < u(f) {
		H = G
		goto o
	}
	aE = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = f
	*I(p.Add(a, u(l1))) = aE + f
	ca = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ca - f
	H = 1
o:
	if H == 0 {
		goto g
	}
	cb = *I(p.Add(a, v(u(l1))+4))
	if u(cb) < u(d) {
		aF = 0
		goto N
	}
	if d == 0 {
		goto O
	}
	cc = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, b+44, cc, d)
O:
	cd = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = cd + d
	ce = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ce - d
	aF = 1
N:
	if aF == 0 {
		goto g
	}
	aG = c + 40
	e = *I(p.Add(a, v(u(c))+8))
	K = 0
	if e < K {
		L = K
		goto p
	}
	cf = *I(p.Add(a, v(u(l1))+4))
	if u(cf) < u(e) {
		L = K
		goto p
	}
	aH = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = e
	*I(p.Add(a, u(l1))) = aH + e
	cg = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = cg - e
	L = 1
p:
	if L == 0 {
		goto g
	}
	ch = *I(p.Add(a, v(u(l1))+4))
	if ch == 0 {
		goto P
	}
g:
	Fn2571(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn2573(m, 523954, 1610, 254750)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aI = 0
	Fn863(m, l0, 50, 213, aI, aI)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
P:
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = x
	N = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8))) = x
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if u(e) < u(N) {
		goto Q
	}
	g = N
R:
	if u(g) <= u(cl) {
		goto S
	}
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 523954, 1628, 254750)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aJ = 0
	Fn863(m, l0, 80, 786691, aJ, aJ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
S:
	if g == 0 {
		goto T
	}
	cp = *I(p.Add(a, v(u(c))+40))
	base.MemoryCopy(m, b+40-g, cp, g)
T:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 604, 8))) = 0
	*I(p.Add(a, v(u(c))+36)) = 1
	*I(p.Add(a, v(u(c))+32)) = 9375368
	goto f
Q:
	g = e
	goto R
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l
	if l == 0 {
		goto U
	}
	cx = *I(p.Add(a, v(u(c))+40))
	base.MemoryCopy(m, b+44, cx, l)
U:
	cy = *I(p.Add(a, v(u(l0))+12))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 116, 4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 40, 1))))
	if cA&8 == 0 {
		goto h
	}
	aS = c + 16
	Q = 0
	aT = *I(p.Add(a, v(u(l1))+4))
	if aT == Q {
		R = Q
		goto q
	}
	aU = aT + -1
	aV = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if u(aU) < u(n) {
		R = Q
		goto q
	}
	*I(p.Add(a, v(u(l1))+4)) = aU - n
	aW = 1
	aX = aV + aW
	*I(p.Add(a, u(l1))) = aX + n
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = n
	*I(p.Add(a, u(aS))) = aX
	R = aW
q:
	if R != 0 {
		goto V
	}
	Fn2571(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn2573(m, 523954, 1646, 254750)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aY = 0
	Fn863(m, l0, 50, 159, aY, aY)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
h:
	a0 = b + 336
	a1 = 0
	a2 = *I(p.Add(a, v(u(l1))+4))
	if u(a2) < 2 {
		T = a1
		goto r
	}
	a3 = a2 + -2
	S = *I(p.Add(a, u(l1)))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	q = cL<<8 | cM
	if u(a3) < u(q) {
		T = a1
		goto r
	}
	*I(p.Add(a, v(u(l1))+4)) = a3 - q
	a4 = S + 2
	*I(p.Add(a, u(l1))) = a4 + q
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4))) = q
	*I(p.Add(a, u(a0))) = a4
	T = 1
r:
	if T != 0 {
		goto W
	}
	Fn2571(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn2573(m, 523954, 1669, 254750)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a5 = 0
	Fn863(m, l0, 50, 159, a5, a5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
V:
	o = *I(p.Add(a, v(u(c))+20))
	if u(o) < 256 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	Fn2571(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn2573(m, 523954, 1652, 254750)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aZ = 0
	Fn863(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = o
	if o == 0 {
		goto Y
	}
	cH = *I(p.Add(a, v(u(c))+16))
	base.MemoryCopy(m, b+80, cH, o)
Y:
	bl = 0
	if l0 == 0 {
		Z = bl
		goto s
	}
	cI = *I(p.Add(a, u(l0)))
	if cI != 0 {
		Z = bl
		goto s
	}
	c9 = *J(p.Add(a, v(u(l0))+1984))
	Z = c9
s:
	if Z&8192 == 0 {
		goto h
	}
	cJ = *I(p.Add(a, v(u(b))+76))
	if cJ != 0 {
		goto h
	}
	Fn3734(m, b, 523954, 1662)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	w = 1
	goto e
W:
	a6 = c + 32
	U = 0
	a7 = *I(p.Add(a, v(u(l1))+4))
	if a7 == U {
		V = U
		goto t
	}
	a8 = a7 + -1
	a9 = *I(p.Add(a, u(l1)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	if u(a8) < u(r) {
		V = U
		goto t
	}
	*I(p.Add(a, v(u(l1))+4)) = a8 - r
	ba = 1
	bb = a9 + ba
	*I(p.Add(a, u(l1))) = bb + r
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4))) = r
	*I(p.Add(a, u(a6))) = bb
	V = ba
t:
	if V != 0 {
		goto Z
	}
	Fn2571(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn2573(m, 523954, 1674, 254750)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bc = 0
	Fn863(m, l0, 50, 159, bc, bc)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
Z:
	cT = *I(p.Add(a, v(u(l1))+4))
	if cT == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 604, 8))) = 0
		goto f
	}
	bd = b + 604
	be = 0
	bf = *I(p.Add(a, v(u(l1))+4))
	if u(bf) < 2 {
		X = be
		goto u
	}
	bg = bf + -2
	W = *I(p.Add(a, u(l1)))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	s = cU<<8 | cV
	if u(bg) < u(s) {
		X = be
		goto u
	}
	*I(p.Add(a, v(u(l1))+4)) = bg - s
	bh = W + 2
	*I(p.Add(a, u(l1))) = bh + s
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4))) = s
	*I(p.Add(a, u(bd))) = bh
	X = 1
u:
	if X == 0 {
		goto aa
	}
	cW = *I(p.Add(a, v(u(l1))+4))
	if cW == 0 {
		goto f
	}
aa:
	Fn2571(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn2573(m, 523954, 1684, 254750)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bi = 0
	Fn863(m, l0, 50, 159, bi, bi)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = t
	if t == 0 {
		goto ab
	}
	c3 = *I(p.Add(a, v(u(c))+32))
	base.MemoryCopy(m, b+348, c3, t)
ab:
	da = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 604, 8)))
	*J(p.Add(a, v(u(c))+24)) = da
	c4 = Fn715(m, l0, c+24, 128, b+616, b+612, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+2256)) = b
	w = 2
	goto e
}
func Fn2844(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, W, e, s, g, X, A, C, D, l, f, t, w, E, Y, x i
	var Z, aa, ab, F, G, ac, ad, ae, y, J, af, ag, K, L, N, j i
	var ah, O, c, ai, P, d, aj, ak, al, am, an, n, k, Q, ao, R i
	var ap, aq, S, T, ar, o, q, as, U, at, r, au, av, aw, ax, ay i
	var V i
	_ = Y
	z = 0
	W = m.G0
	e = W - 32
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = s + -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if X&4 == z {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = 0
	if C < A {
		goto f
	}
	D = C
g:
	l = 0
	f = l
	t = l
	w = l
	E = l
h:
	if D == f {
		goto i
	}
	Y = base.B2i32(g == f)
	if g == f {
		goto j
	}
	x = E
k:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+t)), 0, 4)))
	ab = Fn1357(m, aa)
	a = m.M
	if g == f {
		goto l
	}
	F = 0
m:
	f = f + 1
	t = t + 4
	w = (x^-1)&32 + w + F
	E = x
	goto h
c:
	J = y * 3
	af = base.I32_div_s(J, i(10))
	ag = base.I32_div_s(J, i(1000))
	K = af + ag
	L = 2
	N = base.I32_div_s(K+L, i(9))
	j = Fn3730(m, N<<(uint(L)%32)+4, 521704, 66)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = K + 5
	c = Fn3730(m, O, 521704, 67)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		r = 0
		goto b
	}
	P = 0
	if j == P {
		r = P
		goto b
	}
	d = Fn1368(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d == 0 {
		r = 0
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if base.B2i32(ak == 0) == 0 {
		goto n
	}
	al = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(al)
o:
	Fn3734(m, j, 521704, 110)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn1363(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = c
p:
	m.G0 = e + 32
	return V
e:
	if s != 0 {
		goto q
	}
	y = 0
	goto c
f:
	D = A
	goto g
i:
	if s != 0 {
		goto r
	}
	G = 0
s:
	y = G
	goto c
j:
	x = -1
	goto k
l:
	F = ab
	goto m
r:
	G = w
	goto s
q:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	ae = Fn1357(m, ad)
	a = m.M
	y = ae + g<<5
	goto c
a:
	return 0
b:
	Fn3734(m, j, 521704, 110)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn1363(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn3734(m, c, 521704, 114)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = z
	goto p
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if base.B2i32(am != 0) == 0 {
		n = c
		goto t
	}
	an = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(an)
	n = c + 1
t:
	k = 0
u:
	Q = j + k
	ao = *I(p.Add(a, v(u(d))+4))
	if ao == 0 {
		goto v
	}
	if N < k>>2 {
		goto d
	}
	R = Fn1484(m, d, 1000000000)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	if R != -1 {
		k = k + 4
		goto u
	}
d:
	r = d
	goto b
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aq
	S = O + c
	T = Fn1308(m, n, S-n, 53951, e+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if T < 0 {
		goto d
	}
	o = k
	q = n + T
w:
	if o == 4 {
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j+-8+o)), 0, 4)))
	*I(p.Add(a, u(e))) = as
	U = Fn1308(m, q, S-q, 50422, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if U < 0 {
		goto d
	}
	o = o + -4
	q = q + U
	goto w
}
func Fn9059(m *base.Module, l0 int32) {
	a := m.M
	var F, a8, a9, aa, ba, K, bb, ab, bc, ac, bd, L, N, d, G, c i
	var be, h, bf, n, O, bg, bh, x, ad, ae, af, ag, ah, o, y, P i
	var z, ai, aj, ak, al, f, am, an, bi, bj, bk, bl, Q, R, b, e i
	var t, bm, bn, bo, ao, bp, ap, aq, bq, br, H, A, q, S, bs, bt i
	var C, ar, as, at, au, av, r, D, T, E, aw, ax, g, ay, az, bu i
	var bv, bw, bx, V, W, l, aA, aB, aC, aD, by, X, aE, aF, Y, aG i
	var aH, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, bz, Z, s, bA, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, bB, bC, a2, a3, a4, bD i
	var bE, a5, a6, a7 i
	_, _, _, _, _, _, _ = bg, bj, bn, bq, bs, bv, bB
	if l0 == 0 {
		goto d
	}
	F = l0 + -8
	a8 = 0
	a9 = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17643072, 17643073))))
	if a9&2 == a8 {
		goto e
	}
	aa = 0
	ba = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, aa, i(17643076), 4))), base.Ui32(i(1))))
	if ba == aa {
		goto e
	}
	K = 1
n:
	bb = *I(p.Add(a, base.MemoryEA32(m, 0, 17643076, 17643080)))
	if bb != 0 {
		goto o
	}
	ab = 0
	bc = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(17643076), 4))), base.Ui32(i(1))))
	if bc == ab {
		goto e
	}
o:
	if K&63 != 0 {
		goto h
	}
	ac = Fn9143(m)
	a = m.M
	if ac != 0 {
		goto p
	}
h:
	K = K + 1
	goto n
d:
	return
e:
	L = *I(p.Add(a, base.MemoryEA32(m, u(l0+-4), 0, 4)))
	N = L & -8
	d = F + N
	if L&1 != 0 {
		b = F
		e = N
		goto b
	}
	if L&2 == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	c = F - G
	be = *I(p.Add(a, k[0]))
	if u(c) < u(be) {
		goto a
	}
	h = G + N
	bf = *I(p.Add(a, k[1]))
	if c == bf {
		goto q
	}
	n = *I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16)))
	if 255 < u(G) {
		goto r
	}
	O = *I(p.Add(a, v(u(c))+8))
	if n != O {
		goto s
	}
	bg = 0
	bh = *I(p.Add(a, k[2]))
	*I(p.Add(a, k[2])) = bh & base.I32_rotl(i(-2), i(u(G)>>3))
	b = c
	e = h
b:
	if u(d) <= u(b) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	if t&1 == 0 {
		goto a
	}
	if t&2 != 0 {
		goto t
	}
	bm = *I(p.Add(a, k[3]))
	if d != bm {
		goto u
	}
	bn = 0
	*I(p.Add(a, k[3])) = b
	bo = *I(p.Add(a, k[4]))
	ao = bo + e
	*I(p.Add(a, k[4])) = ao
	*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = ao | 1
	bp = *I(p.Add(a, k[1]))
	if b != bp {
		goto a
	}
	ap = 0
	*I(p.Add(a, k[5])) = ap
	*I(p.Add(a, k[1])) = ap
a:
	bD = 0
	bE = i(*B(p.Add(a, k[6])))
	if bE&2 == bD {
		goto d
	}
	a5 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a5, i(17643076), 4))), u(a5))
	goto d
p:
	bd = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(bd+28), 0, 4))) = ac
	goto h
f:
	if x == 0 {
		b = c
		e = h
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32)))
	an = am << 2
	bi = *I(p.Add(a, base.MemoryEA32(m, u(an), 17642932, 17642936)))
	if c != bi {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an+i(k[7]))), 0, 4))) = f
	if f != 0 {
		goto i
	}
	bj = 0
	bk = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = bk & base.I32_rotl(i(-2), am)
	b = c
	e = h
	goto b
w:
	f = 0
	goto f
s:
	*I(p.Add(a, base.MemoryEA32(m, u(n), 8, 12))) = O
	*I(p.Add(a, base.MemoryEA32(m, u(O), 12, 16))) = n
	b = c
	e = h
	goto b
q:
	ak = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	al = 3
	if ak&al != al {
		b = c
		e = h
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = ak & -2
	*I(p.Add(a, k[5])) = h
	*I(p.Add(a, u(d))) = h
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = h | 1
	goto a
r:
	x = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	if n != c {
		ad = *I(p.Add(a, v(u(c))+8))
		*I(p.Add(a, base.MemoryEA32(m, u(ad), 12, 16))) = n
		*I(p.Add(a, base.MemoryEA32(m, u(n), 8, 12))) = ad
		f = n
		goto f
	}
	ae = *I(p.Add(a, v(u(c))+20))
	if ae == 0 {
		goto x
	}
	ag = ae
	ah = c + 20
y:
	y = ag
	z = ah
	o = y
	P = z
j:
	ai = *I(p.Add(a, base.MemoryEA32(m, u(o), 20, 24)))
	if ai != 0 {
		y = ai
		z = o + 20
		o = y
		P = z
		goto j
	}
	aj = *I(p.Add(a, v(u(o))+16))
	if aj != 0 {
		y = aj
		z = o + 16
		o = y
		P = z
		goto j
	}
	*I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4))) = 0
	f = o
	goto f
x:
	af = *I(p.Add(a, v(u(c))+16))
	if af == 0 {
		goto w
	}
	ag = af
	ah = c + 16
	goto y
i:
	*I(p.Add(a, base.MemoryEA32(m, u(f), 24, 28))) = x
	Q = *I(p.Add(a, v(u(c))+16))
	if Q == 0 {
		goto z
	}
	*I(p.Add(a, v(u(f))+16)) = Q
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 24, 28))) = f
z:
	R = *I(p.Add(a, v(u(c))+20))
	if R == 0 {
		b = c
		e = h
		goto b
	}
	*I(p.Add(a, v(u(f))+20)) = R
	*I(p.Add(a, base.MemoryEA32(m, u(R), 24, 28))) = f
	b = c
	e = h
	goto b
v:
	bl = *I(p.Add(a, base.MemoryEA32(m, u(x), 16, 20)))
	if bl != c {
		goto A
	}
	*I(p.Add(a, v(u(x))+16)) = f
B:
	if f == 0 {
		b = c
		e = h
		goto b
	}
	goto i
A:
	*I(p.Add(a, base.MemoryEA32(m, u(x), 20, 24))) = f
	goto B
k:
	if 255 < u(l) {
		goto C
	}
	aA = l & -8
	a6 = aA + i(k[9])
	aB = aA + 17642668
	aC = *I(p.Add(a, k[2]))
	aD = i(1) << (uint(i(u(l)>>3)) % 32)
	if aC&aD != 0 {
		goto D
	}
	*I(p.Add(a, k[2])) = i(j(aC) | j(aD))
	X = aB
E:
	*I(p.Add(a, base.MemoryEA32(m, u(X), 12, 16))) = b
	*I(p.Add(a, base.MemoryEA32(m, u(a6), 8, 12))) = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = aB
	*I(p.Add(a, v(u(b))+8)) = X
	goto a
c:
	*I(p.Add(a, base.MemoryEA32(m, u(b+A), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = A | 1
	if b != aq {
		l = A
		goto k
	}
	*I(p.Add(a, k[5])) = A
	goto a
g:
	if C == 0 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA32(m, u(d), 28, 32)))
	az = ay << 2
	bu = *I(p.Add(a, base.MemoryEA32(m, u(az), 17642932, 17642936)))
	if d != bu {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az+i(k[7]))), 0, 4))) = g
	if g != 0 {
		goto l
	}
	bv = 0
	bw = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = bw & base.I32_rotl(i(-2), ay)
	goto c
G:
	g = 0
	goto g
t:
	*I(p.Add(a, v(u(d))+4)) = t & -2
	*I(p.Add(a, base.MemoryEA32(m, u(b+e), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = e | 1
	l = e
	goto k
u:
	aq = *I(p.Add(a, k[1]))
	if d == aq {
		bq = 0
		*I(p.Add(a, k[1])) = b
		br = *I(p.Add(a, k[5]))
		H = br + e
		*I(p.Add(a, k[5])) = H
		*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = H | 1
		*I(p.Add(a, base.MemoryEA32(m, u(b+H), 0, 4))) = H
		goto a
	}
	A = t&-8 + e
	q = *I(p.Add(a, base.MemoryEA32(m, u(d), 12, 16)))
	if 255 < u(t) {
		goto H
	}
	S = *I(p.Add(a, v(u(d))+8))
	if q != S {
		goto I
	}
	bs = 0
	bt = *I(p.Add(a, k[2]))
	*I(p.Add(a, k[2])) = bt & base.I32_rotl(i(-2), i(u(t)>>3))
	goto c
H:
	C = *I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28)))
	if q == d {
		goto J
	}
	ar = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA32(m, u(ar), 12, 16))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(q), 8, 12))) = ar
	g = q
	goto g
I:
	*I(p.Add(a, base.MemoryEA32(m, u(q), 8, 12))) = S
	*I(p.Add(a, base.MemoryEA32(m, u(S), 12, 16))) = q
	goto c
J:
	as = *I(p.Add(a, v(u(d))+20))
	if as == 0 {
		goto K
	}
	au = as
	av = d + 20
L:
	D = au
	E = av
	r = D
	T = E
m:
	aw = *I(p.Add(a, base.MemoryEA32(m, u(r), 20, 24)))
	if aw != 0 {
		D = aw
		E = r + 20
		r = D
		T = E
		goto m
	}
	ax = *I(p.Add(a, v(u(r))+16))
	if ax != 0 {
		D = ax
		E = r + 16
		r = D
		T = E
		goto m
	}
	*I(p.Add(a, base.MemoryEA32(m, u(T), 0, 4))) = 0
	g = r
	goto g
K:
	at = *I(p.Add(a, v(u(d))+16))
	if at == 0 {
		goto G
	}
	au = at
	av = d + 16
	goto L
l:
	*I(p.Add(a, base.MemoryEA32(m, u(g), 24, 28))) = C
	V = *I(p.Add(a, v(u(d))+16))
	if V == 0 {
		goto M
	}
	*I(p.Add(a, v(u(g))+16)) = V
	*I(p.Add(a, base.MemoryEA32(m, u(V), 24, 28))) = g
M:
	W = *I(p.Add(a, v(u(d))+20))
	if W == 0 {
		goto c
	}
	*I(p.Add(a, v(u(g))+20)) = W
	*I(p.Add(a, base.MemoryEA32(m, u(W), 24, 28))) = g
	goto c
F:
	bx = *I(p.Add(a, base.MemoryEA32(m, u(C), 16, 20)))
	if bx != d {
		goto N
	}
	*I(p.Add(a, v(u(C))+16)) = g
O:
	if g == 0 {
		goto c
	}
	goto l
N:
	*I(p.Add(a, base.MemoryEA32(m, u(C), 20, 24))) = g
	goto O
C:
	if 16777215 < u(l) {
		w = 31
		goto P
	}
	aE = 8
	aF = i(u(l) >> (uint(aE) % 32))
	Y = 16
	aG = i(u(aF+1048320)>>(uint(Y)%32)) & aE
	aH = aF << (uint(aG) % 32)
	aI = i(u(i(j(aH)+j(i(520192))))>>(uint(Y)%32)) & 4
	aJ = aH << (uint(aI) % 32)
	aK = i(u(i(j(aJ)+j(i(245760))))>>(uint(Y)%32)) & 2
	aL = i(u(aJ<<(uint(aK)%32))>>15) - (aI | aG | aK)
	aM = 1
	w = aL<<(uint(aM)%32) | i(u(l)>>(uint(aL+21)%32))&aM + 28
P:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 28, 32))) = w
	*J(p.Add(a, v(u(b))+16)) = 0
	aN = w << 2
	a7 = aN + i(k[7])
	aO = *I(p.Add(a, k[8]))
	aP = i(1) << (uint(w) % 32)
	if aO&aP != 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA32(m, u(a7), 0, 4))) = b
	*I(p.Add(a, k[8])) = i(j(aO) | j(aP))
	aT = 24
	aU = 8
	aV = aN + 17642932
R:
	aX = aT
	aY = aU
	aZ = b
	a0 = b
	a1 = aV
S:
	*I(p.Add(a, base.MemoryEA32(m, u(b+aX), 0, 4))) = a1
	*I(p.Add(a, v(u(b))+12)) = a0
	*I(p.Add(a, base.MemoryEA32(m, u(b+aY), 0, 4))) = aZ
	bB = 0
	bC = *I(p.Add(a, k[10]))
	a2 = -1
	a3 = bC + a2
	if a3 != 0 {
		goto T
	}
	a4 = a2
U:
	*I(p.Add(a, k[10])) = a4
	goto a
D:
	by = *I(p.Add(a, base.MemoryEA32(m, u(a6), 8, 12)))
	X = by
	goto E
V:
	aW = *I(p.Add(a, base.MemoryEA32(m, u(s), 8, 12)))
	*I(p.Add(a, base.MemoryEA32(m, u(aW), 12, 16))) = b
	*I(p.Add(a, v(u(s))+8)) = b
	aX = 8
	aY = 24
	aZ = 0
	a0 = s
	a1 = aW
	goto S
Q:
	if w == 31 {
		goto W
	}
	aQ = 25 - i(u(w)>>1)
X:
	bz = *I(p.Add(a, base.MemoryEA32(m, u(a7), 0, 4)))
	Z = l << (uint(aQ) % 32)
	s = bz
Y:
	bA = *I(p.Add(a, base.MemoryEA32(m, u(s), 4, 8)))
	if bA&-8 == l {
		goto V
	}
	aR = s + i(u(Z)>>29)&4
	aS = *I(p.Add(a, base.MemoryEA32(m, u(aR), 16, 20)))
	if aS != 0 {
		Z = Z << 1
		s = aS
		goto Y
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aR+16), 0, 4))) = b
	aT = 24
	aU = 8
	aV = s
	goto R
W:
	aQ = 0
	goto X
T:
	a4 = a3
	goto U
}
func Fn9679(m *base.Module) int32 {
	a := m.M
	var bq, c, l, br, y, bs, z, bt, aD, bu, d, bv, bw, A, aE, bx i
	var C, aF, by, D, E, bz, F, aG, r, aH, G, aI, K, bA, L, N i
	var bB, O, P, bC, aJ, aK, aL, aM, aN, aO, aP, bD, bE, bF, bG, bH i
	var bI, bJ, bK, e, bL, bM, Q, aQ, bN, R, aR, bO, S, T, bP, U i
	var aS, s, aT, V, aU, W, bQ, X, Y, bR, Z, aa, bS, bT, bU, bV i
	var bW, bX, bY, f, bZ, b0, ab, aV, b1, ac, aW, b2, ad, ae, b3, af i
	var aX, t, aY, ag, aZ, ah, b4, ai, aj, b5, ak, al, b6, b7, b8, b9 i
	var ca, cb, cc, am, cd, a0, ce, n, a1, cf, cg, a2, a3, ch, an, ci i
	var w, a4, o, a5, cj, ao, a6, ap, ck, cl, cm, a7, cn, co, cp, cq i
	var cr, cs, g, ct, cu, aq, a8, cv, ar, a9, cw, as, at, cx, au, ba i
	var x, bb, av, bc, aw, cy, ax, ay, cz, az, aA, cA, bd, be, bf, bg i
	var bh, bi, bj, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bk, cL, cM i
	var cN i
	var cO, cP, cQ, aB, q, bl, bm, bn, aC, bo, bp, cR j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bG, bJ, bS, bV, bX, b6, b9, cb, cp, cE, cH, cJ, cL
	bq = m.G0
	c = bq - 592
	m.G0 = c
	l = c + 80
	br = Fn9465(m, l, 17707136)
	a = m.M
	y = 1
c:
	bs = Fn9478(m, l)
	a = m.M
	z = Fn9485(m, l, 47, bs+1)
	a = m.M
	if z == 0 {
		goto d
	}
	if z == l {
		goto d
	}
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bt)
	aD = Fn28728(m, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	switch aD + 2 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	y = 0
	goto c
n:
	cL = Fn9629(m, d)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn9259(m, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = Fn52174(m, 17707136, 436, 268468224, 16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if am < 0 {
		goto e
	}
	a0 = 0
	ce = m.G0
	n = ce - 16
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = a0
	a1 = Fn9165(m, n+12)
	a = m.M
	if a1 == a0 {
		goto o
	}
	cf = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cf+28)), 0, 4))) = a1
	a2 = -1
p:
	m.G0 = n + 16
	aB = base.I64_extend_i32_s(a2)
	a3 = c + 48
	ch = m.G0
	an = ch - 16
	m.G0 = an
	if -1 < aB {
		q = aB
		w = a3
		goto q
	}
	ci = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(ci)
	q = 0 - aB
	w = c + 49
q:
	a4 = Fn65655(m, an+15, q)
	a = m.M
	o = w + a4
	if a4&1 != 0 {
		goto r
	}
	ao = o
	bn = q
s:
	if u(ao) <= u(w) {
		goto t
	}
	a6 = ao
	aC = bn
u:
	ap = a6 + -2
	bo = 100
	bp = base.I64_div_u_s(aC, bo)
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aC-bp*bo)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))) = h(ck)
	if u(w) < u(ap) {
		a6 = ap
		aC = bp
		goto u
	}
t:
	cl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(cl)
	m.G0 = an + 16
	cm = 10
	*B(p.Add(a, u(o))) = b(cm)
	a7 = c + 48
	cn = Fn52246(m, am, a7, o-a7+1, 20)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn52215(m, am, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cn != 0 {
		goto e
	}
	cr = 0
	cs = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17703608, 1))) = b(cs)
	bk = cr
v:
	m.G0 = c + 592
	return bk
f:
	f = Fn9626(m, c+48)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ab = 0
	aV = Fn64572(m, b0, 65536, ab, ab)
	a = m.M
	if aV == ab {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 2
w:
	b1 = *I(p.Add(a, u(f)))
	ac = 0
	aW = Fn64572(m, b1, 2, ac, ac)
	a = m.M
	if aW == ac {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 13184
x:
	b2 = *I(p.Add(a, u(f)))
	ad = 0
	ae = Fn64572(m, b2, 512, ad, ad)
	a = m.M
	if ae == ad {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 6
	*I(p.Add(a, u(ae))) = 224781
y:
	b3 = *I(p.Add(a, u(f)))
	af = 0
	aX = Fn64572(m, b3, 128, af, af)
	a = m.M
	if aX == af {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = 13601
z:
	t = 26
A:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[11]))), 0, 1))))
	if aY == 47 {
		goto g
	}
	if aY == 92 {
		goto g
	}
	ag = -1
	aZ = t + ag
	if aZ != ag {
		t = aZ
		goto A
	}
	ah = ag
B:
	b4 = *I(p.Add(a, u(f)))
	ai = 0
	aj = Fn64572(m, b4, 64, ai, ai)
	a = m.M
	if aj == ai {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 25 - ah
	*I(p.Add(a, u(aj))) = ah + 517038
C:
	b5 = *I(p.Add(a, u(f)))
	ak = 0
	al = Fn64572(m, b5, 256, ak, ak)
	a = m.M
	if al == ak {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = 15
	*I(p.Add(a, u(al))) = 408882
D:
	b6 = Fn9627(m, f, 13184, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto E
	}
	cb = Fn9629(m, f)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
F:
	bX = Fn9629(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if y&1 != 0 {
		goto b
	}
	goto f
d:
	if y&1 != 0 {
		goto b
	}
	goto f
a:
	return 0
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = Fn9626(m, c+48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = 0
	aQ = Fn64572(m, bM, 65536, Q, Q)
	a = m.M
	if aQ == Q {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 2
G:
	bN = *I(p.Add(a, u(e)))
	R = 0
	aR = Fn64572(m, bN, 2, R, R)
	a = m.M
	if aR == R {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = 11810
H:
	bO = *I(p.Add(a, u(e)))
	S = 0
	T = Fn64572(m, bO, 512, S, S)
	a = m.M
	if T == S {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 6
	*I(p.Add(a, u(T))) = 224781
I:
	bP = *I(p.Add(a, u(e)))
	U = 0
	aS = Fn64572(m, bP, 128, U, U)
	a = m.M
	if aS == U {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 13593
J:
	s = 26
K:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[11]))), 0, 1))))
	if aT == 47 {
		goto h
	}
	if aT == 92 {
		goto h
	}
	V = -1
	aU = s + V
	if aU != V {
		s = aU
		goto K
	}
	W = V
L:
	bQ = *I(p.Add(a, u(e)))
	X = 0
	Y = Fn64572(m, bQ, 64, X, X)
	a = m.M
	if Y == X {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 25 - W
	*I(p.Add(a, u(Y))) = W + 517038
M:
	bR = *I(p.Add(a, u(e)))
	Z = 0
	aa = Fn64572(m, bR, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 15
	*I(p.Add(a, u(aa))) = 408882
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l
	bS = Fn9627(m, e, 11810, c+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto O
	}
	goto F
k:
	d = Fn9626(m, c+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = 0
	aE = Fn64572(m, bw, 65536, A, A)
	a = m.M
	if aE == A {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 1
P:
	bx = *I(p.Add(a, u(d)))
	C = 0
	aF = Fn64572(m, bx, 2, C, C)
	a = m.M
	if aF == C {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 11811
Q:
	by = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, by, 512, D, D)
	a = m.M
	if E == D {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 6
	*I(p.Add(a, u(E))) = 224781
R:
	bz = *I(p.Add(a, u(d)))
	F = 0
	aG = Fn64572(m, bz, 128, F, F)
	a = m.M
	if aG == F {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 13589
S:
	r = 26
T:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[11]))), 0, 1))))
	if aH == 47 {
		goto i
	}
	if aH == 92 {
		goto i
	}
	G = -1
	aI = r + G
	if aI != G {
		r = aI
		goto T
	}
	K = G
U:
	bA = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, bA, 64, L, L)
	a = m.M
	if N == L {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 25 - K
	*I(p.Add(a, u(N))) = K + 517038
V:
	bB = *I(p.Add(a, u(d)))
	O = 0
	P = Fn64572(m, bB, 256, O, O)
	a = m.M
	if P == O {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 15
	*I(p.Add(a, u(P))) = 408882
W:
	bC = m.G4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if aK != 0 {
		aM = aK
		goto X
	}
	aL = 17643464
	*I(p.Add(a, k[12])) = aL
	aM = aL
X:
	aN = aJ >> 31
	aO = aJ ^ aN - aN
	if 79 < u(aO) {
		goto Y
	}
	aP = aO
Z:
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP<<1)), 9714976, 2))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	bF = Fn9264(m, bD+9713392, bE)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bF
	bG = Fn9627(m, d, 11811, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aa
	}
	goto n
i:
	K = r
	goto U
aa:
	bI = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn9629(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
Y:
	aP = 0
	goto Z
h:
	W = s
	goto L
O:
	bU = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn9629(m, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
g:
	ah = t
	goto B
E:
	b8 = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn9629(m, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
e:
	g = Fn9626(m, c+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = 0
	a8 = Fn64572(m, cu, 65536, aq, aq)
	a = m.M
	if a8 == aq {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = 1
ab:
	cv = *I(p.Add(a, u(g)))
	ar = 0
	a9 = Fn64572(m, cv, 2, ar, ar)
	a = m.M
	if a9 == ar {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 10092
ac:
	cw = *I(p.Add(a, u(g)))
	as = 0
	at = Fn64572(m, cw, 512, as, as)
	a = m.M
	if at == as {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = 6
	*I(p.Add(a, u(at))) = 224781
ad:
	cx = *I(p.Add(a, u(g)))
	au = 0
	ba = Fn64572(m, cx, 128, au, au)
	a = m.M
	if ba == au {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = 13616
ae:
	x = 26
af:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[11]))), 0, 1))))
	if bb == 47 {
		goto j
	}
	if bb == 92 {
		goto j
	}
	av = -1
	bc = x + av
	if bc != av {
		x = bc
		goto af
	}
	aw = av
ag:
	cy = *I(p.Add(a, u(g)))
	ax = 0
	ay = Fn64572(m, cy, 64, ax, ax)
	a = m.M
	if ay == ax {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = 25 - aw
	*I(p.Add(a, u(ay))) = aw + 517038
ah:
	cz = *I(p.Add(a, u(g)))
	az = 0
	aA = Fn64572(m, cz, 256, az, az)
	a = m.M
	if aA == az {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = 15
	*I(p.Add(a, u(aA))) = 408882
ai:
	cA = m.G4
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if be != 0 {
		bg = be
		goto aj
	}
	bf = 17643464
	*I(p.Add(a, k[12])) = bf
	bg = bf
aj:
	bh = bd >> 31
	bi = bd ^ bh - bh
	if 79 < u(bi) {
		goto ak
	}
	bj = bi
al:
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj<<1)), 9714976, 2))))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	cD = Fn9264(m, cB+9713392, cC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = cD
	cE = Fn9627(m, g, 10092, c+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto am
	}
	cJ = Fn9629(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bk = 1
	goto v
o:
	cg = *I(p.Add(a, v(u(n))+12))
	a2 = cg
	goto p
r:
	a5 = o + -1
	bl = 10
	bm = base.I64_div_u_s(q, bl)
	cj = base.I32_wrap_i64(q-bm*bl) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(cj)
	ao = a5
	bn = bm
	goto s
j:
	aw = x
	goto ag
am:
	cG = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = Fn9629(m, g)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
ak:
	bj = 0
	goto al
}
func Fn10131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, x, ac, ay, ad, az, aA, e, aB, aC, ae, aD, aE, f, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var af, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, K, L, ag, ah, y, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, z, bK, N, c, bL, ai, A, bM i
	var aj, bN, O, bO, ak, bP, al, bQ, C, bR, bS, bT, bU, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, b4, b5, l, b6, am, b7, b8, g, b9, ca i
	var an, cb, cc, k, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, cH, cI, cJ, n, o, D, ao, ap, P, aq, Q, r, s, R i
	var S, E, F, T, G, ar, as, U, at, V, t, w, W, X, Y, Z i
	var au, av, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, d i
	var c8, c9, q, aw, ax, da, db j
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	x = *I(p.Add(a, v(u(l0))+176))
	ac = base.B2i32(ab == aa) | base.B2i32(ab&1|x == aa)
	if base.B2i32(x != 4313)&base.B2i32(x != 4327) != 0 {
		goto e
	}
	if ac == 0 {
		goto e
	}
	ay = *I(p.Add(a, v(u(l0))+168))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 280, 4)))
	e = m.T0[aA].(func(*base.Module, i) i)(m, ad)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l0))+172))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 280, 4)))
	f = m.T0[aE].(func(*base.Module, i) i)(m, ae)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 84, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto r
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 84, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 2 {
		goto c
	}
	aO = *I(p.Add(a, u(f)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 84, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 1 {
		goto c
	}
	aS = *I(p.Add(a, u(f)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 84, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 4 {
		goto c
	}
r:
	af = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 84, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		d = af
		goto b
	}
	a0 = *I(p.Add(a, u(e)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 84, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 2 {
		goto c
	}
	a4 = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 84, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 1 {
		goto c
	}
	a8 = *I(p.Add(a, u(e)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 84, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 4 {
		d = af
		goto b
	}
c:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if L != 13 {
		goto s
	}
	ag = 0
	if K == 11 {
		d = ag
		goto b
	}
	if K != 19 {
		goto d
	}
	d = ag
b:
	return d
f:
	return 1
e:
	l = 0
	if base.B2i32(x != 4319)|(ac^1) != 0 {
		d = l
		goto b
	}
	b6 = *I(p.Add(a, v(u(l0))+168))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 280, 4)))
	g = m.T0[b8].(func(*base.Module, i) i)(m, am)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *I(p.Add(a, v(u(l0))+172))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 280, 4)))
	k = m.T0[cc].(func(*base.Module, i) i)(m, an)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if ce == 13 {
		d = l
		goto b
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if cf == 13 {
		d = l
		goto b
	}
	cg = *I(p.Add(a, u(g)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 188, 4)))
	da = m.T0[ch].(func(*base.Module, i) j)(m, g)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if da&-2305843009213693953 == 0 {
		d = l
		goto b
	}
	cj = *I(p.Add(a, u(g)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 116, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, g)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 1 {
		goto g
	}
	cn = *I(p.Add(a, u(g)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 116, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, g)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 2 {
		goto g
	}
	cr = *I(p.Add(a, u(g)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 116, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, g)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 3 {
		d = l
		goto b
	}
g:
	cv = *I(p.Add(a, u(k)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 188, 4)))
	db = m.T0[cw].(func(*base.Module, i) j)(m, k)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if db&-2305843009213693953 == 0 {
		d = l
		goto b
	}
	cy = *I(p.Add(a, u(k)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 116, 4)))
	cA = m.T0[cz].(func(*base.Module, i) i)(m, k)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 1 {
		goto h
	}
	cC = *I(p.Add(a, u(k)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 116, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, k)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 2 {
		goto h
	}
	cG = *I(p.Add(a, u(k)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 116, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 3 {
		d = l
		goto b
	}
h:
	n = i(*B(p.Add(a, v(u(g))+98)))
	o = i(*B(p.Add(a, v(u(k))+98)))
	if n == o {
		d = l
		goto b
	}
	D = 1
	ao = 0
	switch n + -14 {
	case 0:
		R = D
		S = ao
		goto i
	default:
	case 3, 4:
		r = D
		s = D
		goto j
	case 5:
		Q = ao
		goto k
	}
	ap = 12
	P = base.B2i32(n == ap) | base.B2i32(n == 7)
	if u(ap) < u(n) {
		Q = P
		goto k
	}
	aq = 1
	if aq<<(uint(n)%32)&5248 != 0 {
		r = P
		s = aq
		goto j
	}
	Q = P
k:
	r = Q
	s = 0
j:
	if u(n) <= 19 {
		goto t
	}
	R = s
	S = r
i:
	E = R
	F = S
	T = 0
u:
	G = 1
	ar = 0
	switch o + -14 {
	case 0:
		W = G
		X = ar
		goto l
	default:
	case 3, 4:
		t = G
		w = G
		goto m
	case 5:
		V = ar
		goto n
	}
	as = 12
	U = base.B2i32(o == as) | base.B2i32(o == 7)
	if u(as) < u(o) {
		V = U
		goto n
	}
	at = 1
	if at<<(uint(o)%32)&5248 != 0 {
		t = at
		w = U
		goto m
	}
	V = U
n:
	t = 0
	w = V
m:
	if u(o) <= 19 {
		goto v
	}
	W = t
	X = w
l:
	Y = W
	Z = X
	au = 0
w:
	av = F | Z
	if av != 0 {
		goto o
	}
	if T&Y != 0 {
		goto o
	}
	if E&au == 0 {
		goto x
	}
o:
	if av != 0 {
		goto y
	}
	cK = *I(p.Add(a, v(u(l0))+168))
	cL = Fn9853(m, cK, 12)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto f
	}
	cN = *I(p.Add(a, v(u(l0))+172))
	cO = Fn9853(m, cN, 12)
	a = m.M
	cP = m.ExcPending
	if cP == 0 {
		return cO
	}
a:
	return 0
d:
	y = 0
	bc = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 188, 4)))
	c8 = m.T0[bd].(func(*base.Module, i) j)(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c8&-2305843009213693953 == 0 {
		d = y
		goto b
	}
	bf = *I(p.Add(a, u(e)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 116, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 1 {
		goto p
	}
	bj = *I(p.Add(a, u(e)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 116, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 2 {
		goto p
	}
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 116, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 3 {
		d = y
		goto b
	}
p:
	br = *I(p.Add(a, u(f)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 188, 4)))
	c9 = m.T0[bs].(func(*base.Module, i) j)(m, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if c9&-2305843009213693953 == 0 {
		d = y
		goto b
	}
	bu = *I(p.Add(a, u(f)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 116, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 1 {
		goto q
	}
	by = *I(p.Add(a, u(f)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 116, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 2 {
		goto q
	}
	bC = *I(p.Add(a, u(f)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 116, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 3 {
		d = y
		goto b
	}
q:
	bG = *I(p.Add(a, u(e)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 84, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 1 {
		goto z
	}
	z = *I(p.Add(a, v(u(l0))+168))
	bK = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bK+384)), 0, 4)))
	c = Fn9798(m, 160)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = q
	bM = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bM)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	aj = 15060140
	*I(p.Add(a, v(u(c))+44)) = aj
	*B(p.Add(a, v(u(c))+40)) = b(A)
	*I(p.Add(a, v(u(c))+36)) = A
	*I(p.Add(a, v(u(c))+32)) = aj
	*I(p.Add(a, v(u(c))+28)) = A
	*J(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, u(c))) = 9948048
	bN = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bN)
	*H(p.Add(a, v(u(c))+96)) = h(A)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = q
	O = 1
	*B(p.Add(a, v(u(c))+76)) = b(O)
	*J(p.Add(a, v(u(c))+68)) = q
	*B(p.Add(a, v(u(c))+64)) = b(O)
	*J(p.Add(a, v(u(c))+56)) = q
	bO = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bO&4096 != 0 {
		goto A
	}
	ak = 3
B:
	*I(p.Add(a, v(u(c))+52)) = ak
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = aw
	bP = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bP+384)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = bQ
	*I(p.Add(a, v(u(al))+8)) = c
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ax
	C = 1
	*I(p.Add(a, v(u(c))+136)) = C
	*B(p.Add(a, v(u(c))+132)) = b(C)
	*I(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = ai
	bR = 31
	*B(p.Add(a, v(u(c))+104)) = b(bR)
	bS = 5
	*B(p.Add(a, v(u(c))+98)) = b(bS)
	*I(p.Add(a, u(c))) = 9913568
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(bT)
	bU = Fn12002(m, c, N, z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		d = C
		goto b
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 5884, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	if bX == 3 {
		goto C
	}
	Fn24138(m, N, z, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
C:
	*I(p.Add(a, u(z))) = c
z:
	bZ = *I(p.Add(a, u(f)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 84, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 1 {
		d = 0
		goto b
	}
	b3 = *I(p.Add(a, v(u(l0))+172))
	b4 = Fn9853(m, b3, 5)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	return b4
s:
	if K != 13 {
		goto d
	}
	ah = 0
	if L == 11 {
		d = ah
		goto b
	}
	if L == 19 {
		d = ah
		goto b
	}
	goto d
A:
	ak = O
	goto B
t:
	if i(1)<<(uint(n)%32)&923776 != 0 {
		E = s
		F = r
		T = D
		goto u
	}
	R = s
	S = r
	goto i
v:
	if i(1)<<(uint(o)%32)&923776 != 0 {
		Y = t
		Z = w
		au = G
		goto w
	}
	W = t
	X = w
	goto l
x:
	if E|Y != 1 {
		goto D
	}
	if E == 0 {
		goto E
	}
	cW = *I(p.Add(a, v(u(l0))+172))
	cX = Fn9853(m, cW, 10)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	return cX
y:
	if F&Z != 0 {
		return 0
	}
	if F == 0 {
		goto F
	}
	cQ = *I(p.Add(a, v(u(l0))+172))
	cR = Fn9853(m, cQ, 12)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	return cR
F:
	cT = *I(p.Add(a, v(u(l0))+168))
	cU = Fn9853(m, cT, 12)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	return cU
D:
	if T == 0 {
		goto G
	}
	c2 = *I(p.Add(a, v(u(l0))+172))
	c3 = Fn9853(m, c2, 11)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	return c3
E:
	cZ = *I(p.Add(a, v(u(l0))+168))
	c0 = Fn9853(m, cZ, 10)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	return c0
G:
	c5 = *I(p.Add(a, v(u(l0))+168))
	c6 = Fn9853(m, c5, 11)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d = c6
	goto b
}
func Fn15164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var a4, c, K, a5, ae, af, ag, a6, a7, a8, ah, ai, aj, ak, a9, ba i
	var bb, bc, bd, be, al, bf, am, bg, bh, bi, bj, an, ao, t, o, w i
	var L, d, bk, ap, q, bl, bm, bn, bo, aq, bp, bq, ar, br, x, bs i
	var bt, bu, bv, y, as, at, bw, bx, by, bz, bA, au, f, bB, N, av i
	var bC, aw, z, ax, A, bD, O, bE, bF, bG, P, g, bH, Q, ay, bI i
	var az, C, aA, bJ, bK, e, bL, aB, bM, bN, bO, bP, R, aC, bQ, bR i
	var bS, bT, bU, bV, bW, bX, S, aD, bY, bZ, b0, b1, T, aE, b2, b3 i
	var b4, b5, U, aF, b6, b7, b8, b9, r, ca, aG, cb, cc, h, cd, V i
	var aH, ce, aI, D, aJ, aK, aL, l, cf, W, aM, cg, aN, E, aO, X i
	var ch, Y, ci, cj, ck, n, cl, F, cm, cn, co, cp, aP, aQ, aR, cq i
	var cr, aS, aT, cs, ct, aU, Z, aa, cu, ab, aV, cv, cw, cx, cy, cz i
	var cA, cB, aW, aX, ac, aY, cC, cD, cE, cF, aZ, a0, cG, cH, cI, a1 i
	var G, cJ, cK, s, ad, a2, H, cL, cM i
	var a3, cN, cO, cP, cQ, cR, cS j
	_, _, _, _, _, _, _, _ = a5, bN, bS, bV, b0, b4, b8, cs
	a4 = m.G0
	c = a4 - 12080
	m.G0 = c
	K = 0
q:
	a5 = Fn12388(m, c+64+K)
	a = m.M
	ae = K + 1200
	if ae != 12000 {
		K = ae
		goto q
	}
	a3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = a3
	af = c + 44
	*I(p.Add(a, v(u(c))+40)) = af
	*J(p.Add(a, v(u(c))+44)) = a3
	if l4&-17040385 == 0 {
		goto r
	}
	ag = 0
	Fn52178(m, 1144, ag, ag)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
s:
	ad = 1
i:
	a2 = c + 40
	H = *I(p.Add(a, v(u(c))+44))
	if H == 0 {
		goto t
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn15163(m, a2, cL)
	a = m.M
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Fn15163(m, a2, cM)
	a = m.M
	Fn9018(m, H, 20)
	a = m.M
t:
	m.G0 = c + 12080
	return ad
e:
	*I(p.Add(a, v(u(l0))+1640)) = aj
	if ah != 2 {
		ad = s
		goto i
	}
	*I(p.Add(a, v(u(l0))+v(k[13]))) = 2
	ad = s
	goto i
g:
	cI = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = c + 40
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if G == 0 {
		goto u
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn15163(m, a1, cJ)
	a = m.M
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn15163(m, a1, cK)
	a = m.M
	Fn9018(m, G, 20)
	a = m.M
u:
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
f:
	return 0
r:
	if l5 != 0 {
		goto v
	}
	a7 = Fn23102(m, l0, l1, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto g
	}
	if a7 != 0 {
		goto s
	}
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	ai = 1
	*I(p.Add(a, v(u(l0))+v(k[13]))) = ai
	aj = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = ai
	ak = Fn16234(m, l0, c+64, c+63)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if ak == 0 {
		goto w
	}
	s = base.B2i32(ak != 1)
	goto e
x:
	s = 0
	goto e
c:
	cH = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = aj
	if ah != 2 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
y:
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto g
w:
	ba = 0
	*B(p.Add(a, v(u(c))+36)) = b(ba)
	*I(p.Add(a, v(u(c))+32)) = 2
	*I(p.Add(a, v(u(c))+28)) = l0
	bb = Fn15792(m, c+28, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto z
	}
	Fn16220(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
A:
	aW = 0
	aX = aW
	ac = aW
B:
	aY = 1
	cC = i(*B(p.Add(a, v(u(c))+36)))
	if cC != aY {
		goto C
	}
	*I(p.Add(a, v(u(c))+4)) = 9969724
	cD = *I(p.Add(a, v(u(c))+28))
	Fn15035(m, cD+776, c+4)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto D
	}
C:
	if aX == 0 {
		s = aY
		goto e
	}
	if ac|(l6^1) != 0 {
		s = ac
		goto e
	}
	if l5 != 0 {
		goto E
	}
	aZ = 34
F:
	a0 = 0
	Fn16222(m, l0, aZ, l3, a0, a0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	goto x
G:
	aX = 1
	ac = ci
	goto B
a:
	cx = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if cy != 1 {
		goto H
	}
	*I(p.Add(a, v(u(c))+4)) = 9969724
	cz = *I(p.Add(a, v(u(c))+28))
	Fn15035(m, cz+776, c+4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto I
	}
H:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto c
z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = be
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(c))+24)) = al
	bf = *I(p.Add(a, v(u(l3))+4))
	if al != 0 {
		goto J
	}
	am = c + 16
K:
	*I(p.Add(a, v(u(c))+20)) = am
	bg = Fn15059(m, l0, c+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto L
	}
	Fn16220(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto A
J:
	am = bf
	goto K
L:
	bj = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = 17822332
	if l5 != 0 {
		goto M
	}
	an = 779673
N:
	if l2 != 0 {
		goto O
	}
	ao = 17822436
P:
	t = l3
	o = 0
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12068, 4))) = L
	if L != 0 {
		goto Q
	}
	X = o
j:
	*I(p.Add(a, v(u(l0))+12)) = bj
	ch = i(*B(p.Add(a, v(u(c))+63)))
	Y = 0
	ci = Fn16223(m, l0, ch, Y, Y, X&1, l6, Y)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(c))+40))
	n = ck
k:
	if n == af {
		goto R
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	F = Fn26123(m, l0, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if F == 0 {
		goto S
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 72, 4)))
	aP = *I(p.Add(a, v(u(F))+8))
	aQ = *I(p.Add(a, u(F)))
	aR = Fn15790(m, aP, aQ, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aR != 0 {
		goto T
	}
	aS = 0
U:
	aT = 0
	cs = Fn29149(m, l0, 4, 945361, base.B2i32(cp == 3), aQ, aP, cn, aS&1, aT, aT)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
S:
	aU = *I(p.Add(a, v(u(n))+4))
	if aU != 0 {
		goto V
	}
	Z = n
W:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if base.B2i32(Z == cu) == 0 {
		Z = aa
		goto W
	}
	n = aa
	goto k
M:
	an = 943157
	goto N
O:
	ao = 17822432
	goto P
X:
	X = aL
	goto j
Q:
	d = Fn26123(m, l0, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d == 0 {
		t = w
		o = 1
		goto h
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	ap = c + 4
	*I(p.Add(a, v(u(c))+8)) = ap
	*I(p.Add(a, v(u(c))+4)) = ap
	q = 0
	bl = Fn16136(m, l0, d, c+52, q, q, c+10864, q, an, c+4, q, q)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		au = 1
		goto Y
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bo = *I(p.Add(a, u(d)))
	aq = Fn15790(m, bn, bo, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if aq == 0 {
		goto l
	}
	bq = i(*B(p.Add(a, v(u(c))+52)))
	if bq&2 == 0 {
		goto l
	}
	ar = c + 12068
	Fn15158(m, c+12072, c+40, ar, ar)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l6 == 0 {
		goto Z
	}
	Fn43759(m, l0, x)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
Z:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bu = *I(p.Add(a, v(u(d))+8))
	bv = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	as = 1
	at = Fn15147(m, bt, bu, 0, x, bv, y, as, as)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if at != 0 {
		r = at
		goto d
	}
	if l5 == 0 {
		goto aa
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, v(u(d))+8))
	bz = Fn15156(m, l0, base.B2i32(aq != 0), bx, by, y, 1403)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	au = bz
Y:
	f = c + 4
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bB == 0 {
		goto m
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	N = *I(p.Add(a, v(u(f))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bC = *I(p.Add(a, u(f)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = av
	if N == f {
		goto m
	}
	z = N
ab:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn15339(m, z+8)
	a = m.M
	Fn9018(m, z, 48)
	a = m.M
	if ax != f {
		z = ax
		goto ab
	}
m:
	t = w
	o = au
	goto h
ac:
	aK = 0
	aL = base.B2i32(aG != aK) | o
	l = c + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if cf == aK {
		goto n
	}
	*I(p.Add(a, v(u(l))+8)) = 0
	W = *I(p.Add(a, v(u(l))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cg = *I(p.Add(a, u(l)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = aM
	if W == l {
		goto n
	}
	E = W
ad:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn15339(m, E+8)
	a = m.M
	Fn9018(m, E, 48)
	a = m.M
	if aO != l {
		E = aO
		goto ad
	}
n:
	if 0 <= aG {
		t = w
		o = aL
		goto h
	}
	goto X
b:
	cc = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 4
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if cd == 0 {
		goto o
	}
	*I(p.Add(a, v(u(h))+8)) = 0
	V = *I(p.Add(a, v(u(h))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ce = *I(p.Add(a, u(h)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = aH
	if V == h {
		goto o
	}
	D = V
ae:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn15339(m, D+8)
	a = m.M
	Fn9018(m, D, 48)
	a = m.M
	if aJ != h {
		D = aJ
		goto ae
	}
o:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
d:
	ca = *I(p.Add(a, v(u(c))+v(k[14])))
	aG = Fn16232(m, l0, r, ca, d, x, y, l2, l4, l5, l7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	goto ac
aa:
	A = *I(p.Add(a, v(u(l0))+12))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	O = *I(p.Add(a, v(u(A))+4))
	if u(bD-O) < 56 {
		goto af
	}
	*I(p.Add(a, v(u(A))+4)) = O + 56
	P = O
ag:
	if P != 0 {
		goto ah
	}
	g = c + 4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bH == 0 {
		goto p
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	Q = *I(p.Add(a, v(u(g))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bI = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = ay
	if Q == g {
		goto p
	}
	C = Q
ai:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn15339(m, C+8)
	a = m.M
	Fn9018(m, C, 48)
	a = m.M
	if aA != g {
		C = aA
		goto ai
	}
p:
	X = 1
	goto j
af:
	bE = Fn52150(m, A, 56)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		P = bE
		goto ag
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bJ = *I(p.Add(a, v(u(d))+8))
	bK = *I(p.Add(a, u(d)))
	e = Fn15774(m, P, bJ, x, bK, y, l4, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	aB = e + 44
	if l2 == 0 {
		goto aj
	}
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 17822432, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12072, 4))) = e
	bN = Fn15165(m, bM, aB, c+12072)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto ak
	}
	U = *I(p.Add(a, v(u(c))+v(k[15])))
	aF = 0
	*I(p.Add(a, v(u(c))+v(k[15]))) = aF
	if U == aF {
		r = e
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, U)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto f
	}
	r = e
	goto d
aj:
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 17822436, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12072, 4))) = e
	bV = Fn15165(m, bU, aB, c+12072)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto al
	}
	T = *I(p.Add(a, v(u(c))+v(k[15])))
	aE = 0
	*I(p.Add(a, v(u(c))+v(k[15]))) = aE
	if T == aE {
		r = e
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b4 = m.T0[b3].(func(*base.Module, i) i)(m, T)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto f
	}
	r = e
	goto d
ak:
	bP = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12072, 4)))
	aC = 0
	*I(p.Add(a, v(u(c))+v(k[15]))) = aC
	if R == aC {
		goto am
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, R)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto f
	}
am:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
al:
	bX = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12072, 4)))
	aD = 0
	*I(p.Add(a, v(u(c))+v(k[15]))) = aD
	if S == aD {
		goto an
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, S)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto f
	}
an:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto b
R:
	cv = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto G
T:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 126, 1))))
	aS = cr
	goto U
V:
	ab = aU
ao:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aV != 0 {
		ab = aV
		goto ao
	}
	n = ab
	goto k
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aZ = 44
	goto F
}
func Fn15952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aX, c, ao, aY, l, ap, aq, aZ, ar, a0, as, at, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, x, d, be, e, bf, bg i
	var y, au, bh, z, av, bi, A, C, bj, D, aw, o, ax, E, ay, F i
	var bk, G, H, bl, K, L, bm, bn, bo, bp, bq, br, bs, q, az, bt i
	var N, aA, bu, bv, bw, bx, f, by, bz, O, aB, bA, P, aC, bB, Q i
	var R, bC, S, aD, r, aE, T, aF, U, bD, V, W, bE, X, Y, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, Z, aG, bO, bP, aH, bQ, aI, bR i
	var g, bS, bT, aa, aJ, bU, ab, aK, bV, ac, ad, bW, ae, aL, s, aM i
	var af, aN, ag, bX, ah, ai, bY, aj, ak, h, bZ, aO, b0, aP, b1, t i
	var al, am, aQ, aR, b2, b3, b4, b5, n, aS, b6, aT, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, aU, ch, ci, cj, ck, cl, cm, cn, aV, co i
	var cp, cq, cr, cs, an, ct, aW, cu i
	var cv, cw, cx, cy j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a7, ba, bo, br, bH, bK, bM, bO, b3, b8, cb, cd, ch, cj, cp
	_ = cr
	w = 0
	aX = m.G0
	c = aX - 608
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))) = b(w)
	*I(p.Add(a, v(u(c))+600)) = w
	*I(p.Add(a, v(u(c))+596)) = 15060140
	if l2 != 0 {
		goto l
	}
	ao = 20
m:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ao)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	ap = 47
	aq = Fn9470(m, l, ap)
	a = m.M
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if aZ == ap {
		goto n
	}
	ar = 0
o:
	if ar == 0 {
		goto p
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	as = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+600)) = as
	*I(p.Add(a, v(u(c))+592)) = as
	*I(p.Add(a, v(u(c))+588)) = l
	*I(p.Add(a, v(u(c))+596)) = a0
q:
	bc = Fn9694(m, c+588)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if l2 != 0 {
		goto r
	}
	x = 499858
s:
	d = Fn9385(m, bc, 532646)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d != 0 {
		goto t
	}
	e = Fn9626(m, c+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	au = Fn64572(m, bg, 65536, y, y)
	a = m.M
	if au == y {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 2
u:
	bh = *I(p.Add(a, u(e)))
	z = 0
	av = Fn64572(m, bh, 2, z, z)
	a = m.M
	if av == z {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10284
v:
	bi = *I(p.Add(a, u(e)))
	A = 0
	C = Fn64572(m, bi, 1024, A, A)
	a = m.M
	if C == A {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 15
	*I(p.Add(a, u(C))) = 441699
w:
	bj = *I(p.Add(a, u(e)))
	D = 0
	aw = Fn64572(m, bj, 128, D, D)
	a = m.M
	if aw == D {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 1385
x:
	o = 43
y:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[16]))), 0, 1))))
	if ax == 47 {
		goto b
	}
	if ax == 92 {
		goto b
	}
	E = -1
	ay = o + E
	if ay != E {
		o = ay
		goto y
	}
	F = E
z:
	bk = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, bk, 64, G, G)
	a = m.M
	if H == G {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 42 - F
	*I(p.Add(a, u(H))) = F + 510906
A:
	bl = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, bl, 256, K, K)
	a = m.M
	if L == K {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 13
	*I(p.Add(a, u(L))) = 408192
B:
	bm = Fn9694(m, c+588)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = bm
	*I(p.Add(a, u(c))) = x
	bo = Fn9627(m, e, 10284, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	cr = Fn9629(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	an = 0
e:
	ct = i(*B(p.Add(a, v(u(c))+604)))
	if ct != 1 {
		goto C
	}
	aW = 0
	*I(p.Add(a, v(u(c))+600)) = aW
	*B(p.Add(a, v(u(c))+604)) = b(aW)
	cu = *I(p.Add(a, v(u(c))+588))
	Fn9058(m, cu)
	a = m.M
C:
	m.G0 = c + 608
	return an
D:
	cp = Fn9373(m, d)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	an = 1
	goto e
a:
	cm = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))))
	if cn != 1 {
		goto E
	}
	aV = 0
	*I(p.Add(a, v(u(c))+600)) = aV
	*B(p.Add(a, v(u(c))+604)) = b(aV)
	co = *I(p.Add(a, v(u(c))+588))
	Fn9058(m, co)
	a = m.M
E:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
d:
	return 0
p:
	at = 17820240
	a1 = Fn9478(m, at)
	a = m.M
	a2 = Fn28764(m, c+588, at, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+588))
	a5 = *I(p.Add(a, v(u(c))+592))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+a5)), 0, 1))))
	if a6 == 47 {
		goto F
	}
	a7 = Fn9813(m, c+588, 47)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
F:
	a9 = Fn9478(m, l)
	a = m.M
	ba = Fn28764(m, c+588, l, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto q
l:
	ao = 16
	goto m
n:
	ar = aq
	goto o
r:
	x = 374316
	goto s
t:
	if l2 == 0 {
		goto G
	}
	q = 0
	az = Fn4236(m, d, q, q, q)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = az
	if az == 0 {
		goto f
	}
	aU = q
H:
	ch = Fn9373(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	an = aU
	goto e
b:
	F = o
	goto z
c:
	bq = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn9629(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
I:
	cj = Fn9629(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn2549(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto D
J:
	bM = Fn9399(m, d, 0, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Z = Fn9401(m, d)
	a = m.M
	aG = 0
	bO = Fn9399(m, d, aG, aG)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aH = Fn9014(m, Z+1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aH
	aI = Fn9393(m, aH, Z, 1, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aI == 1 {
		goto K
	}
	g = Fn9626(m, c+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = 0
	aJ = Fn64572(m, bT, 65536, aa, aa)
	a = m.M
	if aJ == aa {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 1
L:
	bU = *I(p.Add(a, u(g)))
	ab = 0
	aK = Fn64572(m, bU, 2, ab, ab)
	a = m.M
	if aK == ab {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 10286
M:
	bV = *I(p.Add(a, u(g)))
	ac = 0
	ad = Fn64572(m, bV, 1024, ac, ac)
	a = m.M
	if ad == ac {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 15
	*I(p.Add(a, u(ad))) = 441699
N:
	bW = *I(p.Add(a, u(g)))
	ae = 0
	aL = Fn64572(m, bW, 128, ae, ae)
	a = m.M
	if aL == ae {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 1424
O:
	s = 43
P:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[16]))), 0, 1))))
	if aM == 47 {
		goto g
	}
	if aM == 92 {
		goto g
	}
	af = -1
	aN = s + af
	if aN != af {
		s = aN
		goto P
	}
	ag = af
Q:
	bX = *I(p.Add(a, u(g)))
	ah = 0
	ai = Fn64572(m, bX, 64, ah, ah)
	a = m.M
	if ai == ah {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 42 - ag
	*I(p.Add(a, u(ai))) = ag + 510906
R:
	bY = *I(p.Add(a, u(g)))
	aj = 0
	ak = Fn64572(m, bY, 256, aj, aj)
	a = m.M
	if ak == aj {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 13
	*I(p.Add(a, u(ak))) = 408192
S:
	h = c + 64
	bZ = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+496)), 0, 4)))
	b0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(b0)
	aP = aO + -120
	if 89 < u(aP) {
		goto T
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP<<2)), 11141184, 4)))
	t = h
	al = b1
	am = 511
U:
	if am == 0 {
		goto V
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aQ)
	aR = 1
	if aQ != 0 {
		t = t + aR
		al = al + aR
		am = am + -1
		goto U
	}
h:
	b4 = i(*B(p.Add(a, u(h))))
	if b4 == 0 {
		goto W
	}
	b5 = Fn9471(m, h, 276951)
	a = m.M
	if b5 != 0 {
		goto i
	}
W:
	n = 0
X:
	aS = h + n
	if 511 == n {
		goto Y
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[17]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(b6)
	aT = n + 1
	if aT != 14 {
		n = aT
		goto X
	}
i:
	*I(p.Add(a, v(u(c))+32)) = h
	b8 = Fn9627(m, g, 10286, c+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto Z
	}
	cd = Fn9629(m, g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
K:
	cf = *I(p.Add(a, u(l3)))
	cg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cf+Z)), 0, 1))) = b(cg)
	aU = base.B2i32(aI != 1)
	goto H
f:
	bv = Fn2553(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2562(m, bv, c+64, 512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	f = Fn9626(m, c+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = 0
	aB = Fn64572(m, bz, 65536, O, O)
	a = m.M
	if aB == O {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 1
aa:
	bA = *I(p.Add(a, u(f)))
	P = 0
	aC = Fn64572(m, bA, 2, P, P)
	a = m.M
	if aC == P {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 10285
ab:
	bB = *I(p.Add(a, u(f)))
	Q = 0
	R = Fn64572(m, bB, 1024, Q, Q)
	a = m.M
	if R == Q {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 15
	*I(p.Add(a, u(R))) = 441699
ac:
	bC = *I(p.Add(a, u(f)))
	S = 0
	aD = Fn64572(m, bC, 128, S, S)
	a = m.M
	if aD == S {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 1400
ad:
	r = 43
ae:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[16]))), 0, 1))))
	if aE == 47 {
		goto j
	}
	if aE == 92 {
		goto j
	}
	T = -1
	aF = r + T
	if aF != T {
		r = aF
		goto ae
	}
	U = T
af:
	bD = *I(p.Add(a, u(f)))
	V = 0
	W = Fn64572(m, bD, 64, V, V)
	a = m.M
	if W == V {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 42 - U
	*I(p.Add(a, u(W))) = U + 510906
ag:
	bE = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bE, 256, X, X)
	a = m.M
	if Y == X {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 13
	*I(p.Add(a, u(Y))) = 408192
ah:
	bF = Fn9694(m, c+588)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+20)) = bF
	*I(p.Add(a, v(u(c))+16)) = x
	*I(p.Add(a, v(u(c))+24)) = c + 64
	bH = Fn9627(m, f, 10285, c+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto k
	}
	goto I
G:
	N = 0
	aA = Fn4229(m, d, N, N, N)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = aA
	if aA != 0 {
		goto J
	}
	goto f
j:
	U = r
	goto af
k:
	bJ = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = Fn9629(m, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
g:
	ag = s
	goto Q
Z:
	ca = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = Fn9629(m, g)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
T:
	b3 = Fn9475(m, aO, h, 512)
	a = m.M
	goto h
V:
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(b2)
	goto h
Y:
	b7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(b7)
	goto i
}
func Fn17428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, D, E, at, au, F, av, aw, G, ax, k, ay, az, l, aA, aB i
	var aC, aD, K, aE, L, n, aF, aG, aH, aI, N, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, O, a0, a1, a2 i
	var P, a3, a4, Q, a5, o, g, a6, a7, R, a8, q, r, f, a9, ba i
	var bb, S, bc, T, bd, U, be, bf, V, bg, s, bh, bi, bj, W, bk i
	var bl, t, bm, bn, bo, bp, bq, h, w, X, br, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, x, bB, bC, bD, Y, bE, bF, bG, Z, bH, bI, aa i
	var bJ, y, bK, bL, bM, z, bN, bO, bP, bQ, bR, bS, ab, bT, bU, bV i
	var ac, bW, ad, e, bX, bY, A, bZ, b0, b1, d i
	var b2, b3, b4, b5, b6, b7 j
	_ = al
	C = 0
	ae = m.G0
	c = ae - 176
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	switch af {
	case 0, 1, 5:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9, 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	default:
		d = C
	}
a:
	m.G0 = c + 176
	return d
c:
	bX = i(*B(p.Add(a, v(u(c))+168)))
	if bX != 1 {
		d = e
		goto a
	}
	bY = i(*B(p.Add(a, v(u(c))+148)))
	if bY&1 != 0 {
		d = e
		goto a
	}
	A = *I(p.Add(a, v(u(c))+144))
	if A == 0 {
		d = e
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, A)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	d = e
	goto a
e:
	e = 0
	goto c
f:
	e = l1
	goto c
y:
	bQ = i(*B(p.Add(a, v(u(l0))+106)))
	if bQ != 1 {
		goto z
	}
	bR = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bR)
	goto e
d:
	bK = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if bL != 1 {
		goto g
	}
	bM = i(*B(p.Add(a, v(u(c))+148)))
	if bM&1 != 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(c))+144))
	if z == 0 {
		goto g
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	m.T0[bO].(func(*base.Module, i))(m, z)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
g:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
b:
	return 0
A:
	aZ = *I(p.Add(a, v(u(c))+128))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	if O == 0 {
		goto B
	}
	a0 = *I(p.Add(a, v(u(c))+116))
	m.T0[O].(func(*base.Module, i))(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto C
	}
B:
	if aF == 0 {
		goto D
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		goto e
	}
	a3 = *I(p.Add(a, v(u(l0))+44))
	a4 = i(*B(p.Add(a, v(u(l0))+40)))
	if a4 != 1 {
		goto E
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	a5 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a5)
	a = m.M
E:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a3
	e = l0 + 24
	goto c
o:
	aX = Fn12996(m, l0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	d = aX
	goto a
p:
	aV = Fn17321(m, l0, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	d = aV
	goto a
q:
	aT = Fn12995(m, l0, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	d = aT
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 774641
	*I(p.Add(a, u(c))) = 845431
	Fn52178(m, 4032, 0, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	d = 0
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 899342
	*I(p.Add(a, v(u(c))+16)) = 845431
	Fn52178(m, 4032, 0, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	d = 0
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 856374
	*I(p.Add(a, v(u(c))+32)) = 845431
	Fn52178(m, 4032, 0, c+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	d = 0
	goto a
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 774496
	*I(p.Add(a, v(u(c))+48)) = 845431
	Fn52178(m, 4032, 0, c+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	d = 0
	goto a
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 899271
	*I(p.Add(a, v(u(c))+64)) = 845431
	Fn52178(m, 4032, 0, c+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	d = 0
	goto a
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 856335
	*I(p.Add(a, v(u(c))+80)) = 845431
	Fn52178(m, 4032, 0, c+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	d = 0
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 850271
	*I(p.Add(a, v(u(c))+96)) = 845431
	Fn52178(m, 4032, 0, c+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto F
	}
	d = 0
	goto a
n:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(D)
	*B(p.Add(a, v(u(c))+148)) = b(D)
	E = 0
	*I(p.Add(a, v(u(c))+144)) = E
	*I(p.Add(a, v(u(c))+140)) = E
	at = Fn17425(m, l0, c+144, c+140)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if at == 0 {
		goto G
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		goto e
	}
	av = *I(p.Add(a, v(u(l0))+44))
	aw = i(*B(p.Add(a, v(u(l0))+40)))
	if aw != 1 {
		goto H
	}
	G = 0
	*I(p.Add(a, v(u(l0))+36)) = G
	*B(p.Add(a, v(u(l0))+40)) = b(G)
	ax = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ax)
	a = m.M
H:
	k = 0
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = av
	e = l0 + 24
	goto c
m:
	ar = Fn12997(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = ar
	goto a
l:
	ap = Fn12999(m, l0, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = ap
	goto a
k:
	an = Fn12998(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = an
	goto a
j:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	b2 = m.T0[ah].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = i(*B(p.Add(a, v(u(l0))+106)))
	if aj != 0 {
		d = C
		goto a
	}
	ak = i(*B(p.Add(a, v(u(l0))+107)))
	al = Fn28753(m, l1, b2, ak, 15060140)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = l1
	goto a
G:
	ay = i(*B(p.Add(a, v(u(l0))+106)))
	if ay == 1 {
		az = 1
		*B(p.Add(a, v(u(l0))+106)) = b(az)
		goto e
	}
	l = *I(p.Add(a, v(u(c))+140))
	if l == 0 {
		goto I
	}
	aA = *I(p.Add(a, v(u(l0))+44))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aC = *I(p.Add(a, v(u(l))+12))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aD != 1 {
		goto J
	}
	K = 0
	*I(p.Add(a, v(u(l1))+12)) = K
	*B(p.Add(a, v(u(l1))+16)) = b(K)
	aE = *I(p.Add(a, u(l1)))
	Fn9058(m, aE)
	a = m.M
J:
	L = 0
	*B(p.Add(a, v(u(l1))+16)) = b(L)
	*I(p.Add(a, v(u(l1))+12)) = L
	*I(p.Add(a, v(u(l1))+4)) = aB
	*I(p.Add(a, u(l1))) = aC
	*I(p.Add(a, v(u(l1))+8)) = aA
	goto f
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, v(u(c))+128)) = 9780912
	*I(p.Add(a, v(u(c))+124)) = 5069
	*I(p.Add(a, v(u(c))+116)) = 5070
	n = 0
	aF = Fn28891(m, c+144, l1, n, n, 369753, n, c+116)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		goto A
	}
	aH = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if N == 0 {
		goto K
	}
	aJ = *I(p.Add(a, v(u(c))+116))
	m.T0[N].(func(*base.Module, i))(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto d
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto b
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	g = *I(p.Add(a, v(u(l1))+4))
	if g != 0 {
		goto M
	}
	a6 = *I(p.Add(a, v(u(l0))+44))
	a7 = i(*B(p.Add(a, v(u(l0))+40)))
	if a7 != 1 {
		goto N
	}
	R = 0
	*I(p.Add(a, v(u(l0))+36)) = R
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	a8 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a8)
	a = m.M
N:
	q = 0
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a6
	e = l0 + 24
	goto c
M:
	*I(p.Add(a, v(u(c))+136)) = 0
	r = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, v(u(l1))+8))
	if r == f {
		h = f
		w = g
		goto h
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	bb = Fn9471(m, a9, ba)
	a = m.M
	if bb == 0 {
		h = f
		w = g
		goto h
	}
	S = 0
	*B(p.Add(a, v(u(c))+132)) = b(S)
	*I(p.Add(a, v(u(c))+128)) = S
	*I(p.Add(a, v(u(c))+124)) = 15060140
	*J(p.Add(a, v(u(c))+116)) = 0
	bc = *I(p.Add(a, u(l1)))
	T = Fn28755(m, c+116, bc, g, f, r, c+136)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto O
	}
	if T == 0 {
		goto P
	}
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	if U != 0 {
		t = 0
		goto i
	}
	be = *I(p.Add(a, v(u(l0))+44))
	bf = i(*B(p.Add(a, v(u(l0))+40)))
	if bf != 1 {
		goto Q
	}
	V = 0
	*I(p.Add(a, v(u(l0))+36)) = V
	*B(p.Add(a, v(u(l0))+40)) = b(V)
	bg = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bg)
	a = m.M
Q:
	s = 0
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	*I(p.Add(a, v(u(l0))+36)) = s
	*I(p.Add(a, v(u(l0))+28)) = s
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = be
	t = l0 + 24
i:
	bm = i(*B(p.Add(a, v(u(c))+132)))
	if bm != 1 {
		goto R
	}
	bn = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bn)
	a = m.M
R:
	if T != 0 {
		e = t
		goto c
	}
	bo = *I(p.Add(a, v(u(c))+136))
	if bo != 0 {
		goto S
	}
	bp = *I(p.Add(a, v(u(l1))+4))
	bq = *I(p.Add(a, v(u(l1))+8))
	h = bq
	w = bp
h:
	X = *I(p.Add(a, u(l1)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 12, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i) i)(m, h, X, X+w)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	bv = i(*B(p.Add(a, v(u(l0))+98)))
	bw = *I(p.Add(a, v(u(l0))+80))
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 84, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	if bv == 5 {
		goto T
	}
	x = bw
U:
	if bz != 0 {
		Y = x
		goto V
	}
	bB = *I(p.Add(a, v(u(l0))+44))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 88, 4)))
	bD = base.I32_div_u_s(x, bC)
	Y = bD
V:
	if u(bt) <= u(Y) {
		goto f
	}
S:
	bE = i(*H(p.Add(a, v(u(l0))+246)))
	bF = Fn17429(m, bE, 899512, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	if bF == 0 {
		goto y
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	if Z != 0 {
		e = 0
		goto c
	}
	bH = *I(p.Add(a, v(u(l0))+44))
	bI = i(*B(p.Add(a, v(u(l0))+40)))
	if bI != 1 {
		goto W
	}
	aa = 0
	*I(p.Add(a, v(u(l0))+36)) = aa
	*B(p.Add(a, v(u(l0))+40)) = b(aa)
	bJ = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bJ)
	a = m.M
W:
	y = 0
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	*I(p.Add(a, v(u(l0))+36)) = y
	*I(p.Add(a, v(u(l0))+28)) = y
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bH
	e = l0 + 24
	goto c
P:
	b5 = *J(p.Add(a, v(u(c))+124))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = b5
	W = *I(p.Add(a, u(l1)))
	b6 = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, u(l1))) = b6
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	bl = i(*B(p.Add(a, v(u(c))+132)))
	*B(p.Add(a, v(u(l1))+16)) = b(bl)
	*I(p.Add(a, v(u(c))+116)) = W
	*B(p.Add(a, v(u(c))+132)) = b(bk)
	t = W
	goto i
O:
	bh = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if bi != 1 {
		goto X
	}
	bj = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bj)
	a = m.M
X:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto d
T:
	x = 22
	goto U
z:
	bS = *I(p.Add(a, v(u(l0))+44))
	ab = *I(p.Add(a, v(u(l0))+252))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	bU = *I(p.Add(a, v(u(ab))+12))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bV != 1 {
		goto Y
	}
	ac = 0
	*I(p.Add(a, v(u(l1))+12)) = ac
	*B(p.Add(a, v(u(l1))+16)) = b(ac)
	bW = *I(p.Add(a, u(l1)))
	Fn9058(m, bW)
	a = m.M
Y:
	ad = 0
	*B(p.Add(a, v(u(l1))+16)) = b(ad)
	*I(p.Add(a, v(u(l1))+12)) = ad
	*I(p.Add(a, v(u(l1))+4)) = bT
	*I(p.Add(a, u(l1))) = bU
	*I(p.Add(a, v(u(l1))+8)) = bS
	goto f
}
func Fn20697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cj, b, c, ck, cl, aI, cm, cn, co, y, cp, cq, cr, D, cs, ct i
	var cu, cv, cw, cx, cy, cz, cA, E, a5, cB, cC, cD, cE, cF, cG, cH i
	var F, a6, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, z, cR, cS, cT, a7 i
	var X, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aJ, a8, c5, c6 i
	var c7, c8, d, c9, da, as, db, r, dc, s, G, H, n, at, a9, dd i
	var Y, ba, bb, Z, de, aa, bc, bd, ab, df, ac, be, bf, bg, ad, dg i
	var bh, t, e, f, dh, au, aK, di, bi, bj, bk, aL, aM, av, K, L i
	var aw, bl, dj, bm, N, aN, aO, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var O, o, ax, bw, dk, ae, bx, by, af, dl, ag, bz, bA, ah, dm, ai i
	var bB, bC, bD, aj, dn, bE, w, g, h, do, ay, aP, dp, bF, bG, bH i
	var aQ, aR, az, P, Q, aA, bI, dq, bJ, R, dr, bK, bL, bM, q, T i
	var aB, bN, ds, ak, bO, bP, al, dt, am, bQ, bR, an, du, ao, bS, bT i
	var bU, ap, dv, bV, x, k, l, dw, aC, aS, dx, bW, bX, bY, aT, aU i
	var aD, U, V, aE, bZ, dy, b0, W, aV, aW, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, aF, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, aX, aY i
	var A, dJ, C, dK, dL, ca, cb, dM, dN, dO, dP, dQ, dR, dS, dT, dU i
	var dV, dW, dX, dY, dZ, d0, aG, cc, aq, aH, cd, aZ, d1, a0, ce, cf i
	var ar, d2, d3, d4, d5, d6, d7, d8, a1, a2, cg, a3, a4, d9, ch, ea i
	var eb, ci i
	var ec, ed, ee, ef, eg, eh, ei, ej, ek j
	_, _, _, _, _, _, _ = cv, cy, cW, c7, db, dz, dS
	cj = m.G0
	b = cj - 32
	m.G0 = b
	c = Fn52206(m, 24, 16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto F
	}
	if c != 0 {
		goto G
	}
	ci = 1
H:
	m.G0 = b + 32
	return ci
F:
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
a:
	return 0
p:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10836904
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aI
	*I(p.Add(a, v(u(c))+12)) = aI
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+16)) = cm
	*I(p.Add(a, v(u(c))+8)) = c + 12
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	co = *I(p.Add(a, u(l1)))
	if cn == co {
		goto q
	}
	y = Fn9646(m, b+12, 56431)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, u(l1)))
	cr = *I(p.Add(a, v(u(l1))+4))
	D = Fn52206(m, 20, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto I
	}
	if D == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 0
	cu = *I(p.Add(a, u(l1)))
	cv = Fn9782(m, D+8, cu, cr-cq)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto K
	}
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	cy = Fn28845(m, c, y, D)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto L
	}
	F = *I(p.Add(a, u(b)))
	a6 = 0
	*I(p.Add(a, u(b))) = a6
	if F == a6 {
		goto r
	}
	if F == 0 {
		goto r
	}
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 19, 1))))
	if -1 < cI {
		goto M
	}
	cJ = *I(p.Add(a, v(u(F))+8))
	cK = *I(p.Add(a, v(u(F))+16))
	Fn9018(m, cJ, cK&2147483647)
	a = m.M
M:
	Fn9058(m, F)
	a = m.M
r:
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cL {
		goto N
	}
	cM = *I(p.Add(a, u(y)))
	cN = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
N:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if cO != cP {
		goto O
	}
	cQ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = cQ
O:
	z = Fn9646(m, b+12, 124171)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	cT = *I(p.Add(a, u(l1)))
	a7 = 16
	X = Fn52206(m, a7, a7)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto P
	}
	if X == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 9971128
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = base.I64_extend_i32_s(cT - cS)
Q:
	cW = Fn28845(m, c, z, X)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto R
	}
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < c2 {
		goto q
	}
	c3 = *I(p.Add(a, u(z)))
	c4 = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
q:
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = aJ
	a8 = Fn8591(m, l2, aJ, aJ, b+24)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *I(p.Add(a, v(u(b))+24))
	if c6 != 0 {
		goto S
	}
	c7 = Fn9646(m, b, a8)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn9058(m, a8)
	a = m.M
s:
	dI = *I(p.Add(a, v(u(b))+4))
	aX = i(*S(p.Add(a, v(u(b))+11)))
	if aX < 0 {
		goto T
	}
	aY = aX
U:
	if aY == 0 {
		ch = aX
		goto V
	}
	A = Fn9646(m, b+12, 392301)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto e
	}
	C = Fn52206(m, 20, 16)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto W
	}
	if C == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 9823728
	ca = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = ca
	cb = C + 8
	dM = i(*S(p.Add(a, v(u(b))+11)))
	if dM < ca {
		goto X
	}
	eh = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8))) = eh
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 4))) = dN
t:
	dS = Fn28845(m, c, A, C)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto u
	}
	dY = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < dY {
		goto Y
	}
	dZ = *I(p.Add(a, u(A)))
	d0 = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, dZ, d0&2147483647)
	a = m.M
Y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(cc) <= u(aG) {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = c
	a4 = aG + 4
v:
	*I(p.Add(a, v(u(l0))+4)) = a4
	d9 = i(*B(p.Add(a, v(u(b))+11)))
	ch = d9
V:
	if -1 < base.I32_extend8_s(ch) {
		goto aa
	}
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ea, eb&2147483647)
	a = m.M
aa:
	ci = base.B2i32(aY == 0)
	goto H
I:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cE = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cF {
		goto ab
	}
	cG = *I(p.Add(a, u(y)))
	cH = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, cG, cH&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	goto a
K:
	cx = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, D)
	a = m.M
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	goto w
L:
	cA = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a5 = 0
	*I(p.Add(a, u(b))) = a5
	if E == a5 {
		goto x
	}
	if E == 0 {
		goto x
	}
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 19, 1))))
	if -1 < cB {
		goto ac
	}
	cC = *I(p.Add(a, v(u(E))+8))
	cD = *I(p.Add(a, v(u(E))+16))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
ac:
	Fn9058(m, E)
	a = m.M
x:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto w
P:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cY = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cZ {
		goto ad
	}
	c0 = *I(p.Add(a, u(z)))
	c1 = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	goto a
S:
	d = Fn9646(m, b+12, l2)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	db = base.B2i32(as < 0)
	if as < 0 {
		goto ae
	}
	r = as
af:
	if r < 3 {
		goto f
	}
	dc = *I(p.Add(a, u(d)))
	if as < 0 {
		goto ag
	}
	s = d
ah:
	G = s + r
	H = r
	n = s
ai:
	at = H + -2
	a9 = 0
	if n&3 == a9 {
		goto y
	}
	if at == 0 {
		goto y
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dd != 80 {
		goto aj
	}
	K = n
	L = at
g:
	aw = K
	bl = L
ak:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if dj != 80 {
		goto al
	}
	N = aw
am:
	if N == 0 {
		goto j
	}
	aN = N
	aO = 545288
	bn = 3
an:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bo != bp {
		goto ao
	}
	bq = 1
	br = bn + -1
	if br != 0 {
		aN = aN + bq
		aO = aO + bq
		bn = br
		goto an
	}
	bs = 0
ap:
	if bs == 0 {
		goto aq
	}
	bt = N + 1
	bu = G - bt
	if 3 <= bu {
		H = bu
		n = bt
		goto ai
	}
j:
	if r == 3 {
		goto f
	}
	O = r
	o = s
ar:
	ax = O + -3
	bw = 0
	if o&3 == bw {
		goto z
	}
	if ax == 0 {
		goto z
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dk != 80 {
		goto as
	}
	P = o
	Q = ax
h:
	aA = P
	bI = Q
at:
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if dq != 80 {
		goto au
	}
	R = aA
av:
	if R == 0 {
		goto k
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if dr == 1598641232 {
		goto aw
	}
	bK = R + 1
	bL = G - bK
	if 4 <= bL {
		O = bL
		o = bK
		goto ar
	}
k:
	if r < 5 {
		goto f
	}
	q = s
	T = r
ax:
	aB = T + -4
	bN = 0
	if q&3 == bN {
		goto A
	}
	if aB == 0 {
		goto A
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ds != 73 {
		goto ay
	}
	U = q
	V = aB
i:
	aE = U
	bZ = V
az:
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if dy != 73 {
		goto aA
	}
	W = aE
aB:
	if W == 0 {
		goto f
	}
	aV = W
	aW = 545165
	b1 = 5
aC:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if b2 != b3 {
		goto aD
	}
	b4 = 1
	b5 = b1 + -1
	if b5 != 0 {
		aV = aV + b4
		aW = aW + b4
		b1 = b5
		goto aC
	}
	b6 = 0
aE:
	if b6 == 0 {
		goto aF
	}
	b7 = W + 1
	b8 = G - b7
	if 5 <= b8 {
		q = b7
		T = b8
		goto ax
	}
f:
	aF = 0
l:
	dz = Fn7955(m, b, d, aF, -1, b+31)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto aG
	}
	dF = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < dF {
		goto s
	}
	dG = *I(p.Add(a, u(d)))
	dH = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
	goto s
ae:
	r = da
	goto af
ag:
	s = dc
	goto ah
aq:
	if N == G {
		goto j
	}
	bv = N - s
	if bv != -1 {
		aF = bv
		goto l
	}
	goto j
m:
	N = 0
	goto am
b:
	if t == 0 {
		goto m
	}
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if dh == 80 {
		aM = e
		av = f
		goto B
	}
	if u(f) < 4 {
		aM = e
		av = f
		goto B
	}
	au = e
	aK = f
aH:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bi = di ^ 1347440720
	bj = -2139062144
	if (16843008-bi|bi)&bj != bj {
		K = au
		L = aK
		goto g
	}
	bk = au + 4
	aL = aK + -4
	if 3 < u(aL) {
		au = bk
		aK = aL
		goto aH
	}
	aM = bk
	av = aL
B:
	if av == 0 {
		goto m
	}
	K = aM
	L = av
	goto g
y:
	t = base.B2i32(at != a9)
	e = n
	f = at
	goto b
aj:
	Y = H + -3
	ba = 0
	bb = base.B2i32(Y != ba)
	Z = n + 1
	if Z&3 == ba {
		t = bb
		e = Z
		f = Y
		goto b
	}
	if Y == 0 {
		t = bb
		e = Z
		f = Y
		goto b
	}
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if de == 80 {
		K = Z
		L = Y
		goto g
	}
	aa = H + -4
	bc = 0
	bd = base.B2i32(aa != bc)
	ab = n + 2
	if ab&3 == bc {
		t = bd
		e = ab
		f = aa
		goto b
	}
	if aa == 0 {
		t = bd
		e = ab
		f = aa
		goto b
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if df == 80 {
		K = ab
		L = aa
		goto g
	}
	ac = H + -5
	be = 0
	bf = base.B2i32(ac != be)
	bg = 3
	ad = n + bg
	if ad&bg == be {
		t = bf
		e = ad
		f = ac
		goto b
	}
	if ac == 0 {
		t = bf
		e = ad
		f = ac
		goto b
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if dg == 80 {
		K = ad
		L = ac
		goto g
	}
	bh = H + -6
	t = base.B2i32(bh != 0)
	e = n + 4
	f = bh
	goto b
al:
	bm = bl + -1
	if bm != 0 {
		aw = aw + 1
		bl = bm
		goto ak
	}
	goto m
ao:
	bs = bo - bp
	goto ap
aw:
	if R == G {
		goto k
	}
	bM = R - s
	if bM != -1 {
		aF = bM
		goto l
	}
	goto k
n:
	R = 0
	goto av
c:
	if w == 0 {
		goto n
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if do == 80 {
		aR = g
		az = h
		goto C
	}
	if u(h) < 4 {
		aR = g
		az = h
		goto C
	}
	ay = g
	aP = h
aI:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bF = dp ^ 1347440720
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		P = ay
		Q = aP
		goto h
	}
	bH = ay + 4
	aQ = aP + -4
	if 3 < u(aQ) {
		ay = bH
		aP = aQ
		goto aI
	}
	aR = bH
	az = aQ
C:
	if az == 0 {
		goto n
	}
	P = aR
	Q = az
	goto h
z:
	w = base.B2i32(ax != bw)
	g = o
	h = ax
	goto c
as:
	ae = O + -4
	bx = 0
	by = base.B2i32(ae != bx)
	af = o + 1
	if af&3 == bx {
		w = by
		g = af
		h = ae
		goto c
	}
	if ae == 0 {
		w = by
		g = af
		h = ae
		goto c
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if dl == 80 {
		P = af
		Q = ae
		goto h
	}
	ag = O + -5
	bz = 0
	bA = base.B2i32(ag != bz)
	ah = o + 2
	if ah&3 == bz {
		w = bA
		g = ah
		h = ag
		goto c
	}
	if ag == 0 {
		w = bA
		g = ah
		h = ag
		goto c
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if dm == 80 {
		P = ah
		Q = ag
		goto h
	}
	ai = O + -6
	bB = 0
	bC = base.B2i32(ai != bB)
	bD = 3
	aj = o + bD
	if aj&bD == bB {
		w = bC
		g = aj
		h = ai
		goto c
	}
	if ai == 0 {
		w = bC
		g = aj
		h = ai
		goto c
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if dn == 80 {
		P = aj
		Q = ai
		goto h
	}
	bE = O + -7
	w = base.B2i32(bE != 0)
	g = o + 4
	h = bE
	goto c
au:
	bJ = bI + -1
	if bJ != 0 {
		aA = aA + 1
		bI = bJ
		goto at
	}
	goto n
aF:
	if W == G {
		goto f
	}
	b9 = W - s
	if b9 != -1 {
		aF = b9
		goto l
	}
	goto f
o:
	W = 0
	goto aB
d:
	if x == 0 {
		goto o
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if dw == 73 {
		aU = k
		aD = l
		goto D
	}
	if u(l) < 4 {
		aU = k
		aD = l
		goto D
	}
	aC = k
	aS = l
aJ:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bW = dx ^ 1229539657
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		U = aC
		V = aS
		goto i
	}
	bY = aC + 4
	aT = aS + -4
	if 3 < u(aT) {
		aC = bY
		aS = aT
		goto aJ
	}
	aU = bY
	aD = aT
D:
	if aD == 0 {
		goto o
	}
	U = aU
	V = aD
	goto i
A:
	x = base.B2i32(aB != bN)
	k = q
	l = aB
	goto d
ay:
	ak = T + -5
	bO = 0
	bP = base.B2i32(ak != bO)
	al = q + 1
	if al&3 == bO {
		x = bP
		k = al
		l = ak
		goto d
	}
	if ak == 0 {
		x = bP
		k = al
		l = ak
		goto d
	}
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if dt == 73 {
		U = al
		V = ak
		goto i
	}
	am = T + -6
	bQ = 0
	bR = base.B2i32(am != bQ)
	an = q + 2
	if an&3 == bQ {
		x = bR
		k = an
		l = am
		goto d
	}
	if am == 0 {
		x = bR
		k = an
		l = am
		goto d
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if du == 73 {
		U = an
		V = am
		goto i
	}
	ao = T + -7
	bS = 0
	bT = base.B2i32(ao != bS)
	bU = 3
	ap = q + bU
	if ap&bU == bS {
		x = bT
		k = ap
		l = ao
		goto d
	}
	if ao == 0 {
		x = bT
		k = ap
		l = ao
		goto d
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if dv == 73 {
		U = ap
		V = ao
		goto i
	}
	bV = T + -8
	x = base.B2i32(bV != 0)
	k = q + 4
	l = bV
	goto d
aA:
	b0 = bZ + -1
	if b0 != 0 {
		aE = aE + 1
		bZ = b0
		goto az
	}
	goto o
aD:
	b6 = b2 - b3
	goto aE
aG:
	dB = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < dC {
		goto aK
	}
	dD = *I(p.Add(a, u(d)))
	dE = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, dD, dE&2147483647)
	a = m.M
aK:
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto a
T:
	aY = dI
	goto U
E:
	a2 = a1 + aH
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = c
	cg = a2 - cd<<2
	if aH == 0 {
		goto aL
	}
	base.MemoryCopy(m, cg, aq, aH)
aL:
	*I(p.Add(a, v(u(l0))+8)) = a1 + ar<<2
	a3 = a2 + 4
	*I(p.Add(a, v(u(l0))+4)) = a3
	*I(p.Add(a, u(l0))) = cg
	if aq == 0 {
		a4 = a3
		goto v
	}
	Fn9018(m, aq, a0)
	a = m.M
	a4 = a3
	goto v
e:
	d5 = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < d6 {
		goto aM
	}
	d7 = *I(p.Add(a, u(b)))
	d8 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, d7, d8&2147483647)
	a = m.M
aM:
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	goto a
W:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dU = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < dV {
		goto aN
	}
	dW = *I(p.Add(a, u(A)))
	dX = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
aN:
	{
		m.ExcTag = u(dU)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto e
X:
	dO = *I(p.Add(a, u(b)))
	dP = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, cb, dO, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ == 0 {
		goto t
	}
	dR = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, C)
	a = m.M
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto u
Z:
	aq = *I(p.Add(a, u(l0)))
	aH = aG - aq
	cd = aH >> 2
	aZ = cd + 1
	if u(aZ) < 1073741824 {
		goto aO
	}
	Fn20699(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto e
	}
	goto p
aO:
	a0 = cc - aq
	ce = a0 >> 1
	if u(aZ) < u(ce) {
		goto aP
	}
	cf = aZ
aQ:
	if u(a0) < 2147483644 {
		goto aR
	}
	ar = 1073741823
aS:
	if ar == 0 {
		a1 = 0
		goto E
	}
	if u(ar) < 1073741824 {
		goto aT
	}
	Fn9770(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto e
	}
	goto p
aP:
	cf = ce
	goto aQ
aR:
	ar = cf
	goto aS
aT:
	d3 = Fn9012(m, ar<<2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto e
	}
	a1 = d3
	goto E
}
func Fn22083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, c, ar, bg, bh, bi, e, bj, n, bk, D, bl, bm, bn, f, as i
	var at, E, bo, au, bp, bq, d, br, bs, bt, o, bu, F, bv, bw, bx i
	var l, by, av, bz, bA, aw, ax, ay, bB, bC, bD, bE, az, bF, bG, bH i
	var bI, bJ, bK, bL, G, K, q, aA, L, bM, aB, bN, aC, N, bO, bP i
	var bQ, bR, O, P, r, aD, Q, bS, aE, bT, aF, R, bU, bV, bW, aG i
	var bX, bY, bZ, b0, b1, S, T, s, aH, U, b2, aI, b3, aJ, aK, b4 i
	var V, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, W, X, t, aN, Y, ck, aO, cl, aP, aQ, cm, Z, aR, cn i
	var w, co, cp, cq, aS, aa, ab, cr, cs, ct, cu, cv, cw, ac, ad, x i
	var aT, ae, cx, aU, cy, aV, aW, cz, aX, cA, y, cB, cC, cD, af, aY i
	var cE, cF, cG, cH, ag, ah, z, aZ, ai, cI, a0, cJ, a1, a2, cK, aj i
	var cL, cM, cN, cO, cP, ak, al, A, a3, am, cQ, a4, cR, a5, a6, cS i
	var cT, cU, cV, g, an, a7, cW, cX, ao, ap, a8, cY, aq, cZ, a9, ba i
	var bb, bc, bd, c0, be, c1, C i
	var c2 j
	_ = cU
	bf = m.G0
	c = bf - 240
	m.G0 = c
	ar = 1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bh = Fn16390(m, bg, 20000, c+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	if bh != 0 {
		C = ar
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bj = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	D = *I(p.Add(a, v(u(n))+4))
	if u(bk-D) < 88 {
		goto r
	}
	*I(p.Add(a, v(u(n))+4)) = D + 88
	f = D
s:
	if f == 0 {
		C = ar
		goto f
	}
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = as
	at = 14814388
	*I(p.Add(a, u(f))) = at
	*I(p.Add(a, v(u(f))+8)) = as
	*I(p.Add(a, v(u(f))+12)) = at
	*I(p.Add(a, v(u(f))+16)) = f + 12
	*I(p.Add(a, v(u(f))+4)) = f
	base.MemoryFill(m, f+24, i(0), i(52))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 1))) = b(E)
	*I(p.Add(a, v(u(f))+76)) = 65535
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	au = *I(p.Add(a, v(u(l1))+4))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 1024, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 76, 4)))
	d = Fn20689(m, c+160, au, bq, E, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))) = b(bo)
	*I(p.Add(a, v(u(d))+68)) = 0
	*J(p.Add(a, v(u(d))+60)) = 0
	*I(p.Add(a, v(u(d))+56)) = f
	*I(p.Add(a, v(u(d))+52)) = f
	*I(p.Add(a, v(u(d))+48)) = e
	bs = m.G1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	F = *I(p.Add(a, v(u(o))+4))
	if u(bu-F) < 8 {
		goto t
	}
	*I(p.Add(a, v(u(o))+4)) = F + 8
	l = F
u:
	if l != 0 {
		goto v
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = 0
b:
	g = 1
c:
	an = *I(p.Add(a, v(u(d))+20))
	a7 = *I(p.Add(a, v(u(d))+24))
	if an == a7 {
		goto w
	}
	cW = *I(p.Add(a, v(u(d))+16))
	cX = *I(p.Add(a, v(u(d))+36))
	ao = an * 40
	ap = an
x:
	a8 = base.I32_div_u_s(ap, i(25))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cW+cX<<2+a8<<2)), 0, 4)))
	aq = cY + (ao - a8*1000)
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aq+16)), 0, 4)))
	a9 = 1
	ba = i(u(cZ) >> (uint(a9) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+12)), 0, 4))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+8)), 0, 4))) = ba
	bb = ap + a9
	if a7 != bb {
		ao = ao + 40
		ap = bb
		goto x
	}
w:
	bc = *I(p.Add(a, u(d)))
	bd = 0
	*I(p.Add(a, u(d))) = bd
	c0 = *I(p.Add(a, v(u(d))+28))
	be = i(u(c0) >> 1)
	*I(p.Add(a, v(u(d))+24)) = be
	*I(p.Add(a, v(u(d))+20)) = be
	if bc == bd {
		C = g
		goto f
	}
	Fn20692(m, d, bc)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto d
	}
	C = g
f:
	m.G0 = c + 240
	return C
d:
	return 0
r:
	bl = Fn52150(m, n, 88)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		f = bl
		goto s
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*I(p.Add(a, v(u(e))+264)) = af
	g = aj
	goto c
a:
	cT = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = Fn20728(m, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto d
t:
	bv = Fn52150(m, o, 8)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		l = bv
		goto u
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = f
	av = 0
	*I(p.Add(a, v(u(f))+72)) = av
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 296, 2))) = h(av)
	bz = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+4)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4))) = l
	bA = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = bA + 1
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 108, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 20, 4)))
	bD = m.T0[bC].(func(*base.Module, i, i, i, i, i) i)(m, aw, ax, ax+ay, 64, c+236)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+36))
	if ay != bD {
		goto z
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	if bF == 0 {
		goto A
	}
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = az
	Fn52178(m, 1059, 0, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
A:
	*I(p.Add(a, v(u(f))+48)) = az
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	switch bH + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	cg = *I(p.Add(a, v(u(d))+4))
	ch = *I(p.Add(a, v(u(l1))+4))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 1756, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 52, 4)))
	W = 1105
	X = 0
	t = -40
E:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[18]))), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[19]))), 0, 4)))
	if W < Y {
		goto h
	}
	if aN+Y <= W {
		goto h
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 4, 4)))
	aO = 2
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck+(W-Y)<<(uint(aO)%32)+X<<(uint(aO)%32))), 0, 4)))
	aQ = cl
F:
	*I(p.Add(a, v(u(c))+16)) = aQ
	Fn24162(m, cg, l0+20, 202486, c+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if Z == 0 {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	w = aR
G:
	if w == aR+cn<<2 {
		goto H
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cp = Fn20850(m, co, d)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto b
	}
	w = w + 4
	goto G
I:
	*I(p.Add(a, v(u(e))+244)) = 2
	goto e
D:
	cb = *I(p.Add(a, v(u(e))+244))
	switch cb {
	case 0:
		goto J
	default:
	case 3:
		goto i
	}
	*I(p.Add(a, v(u(c))+148)) = 860687
	*I(p.Add(a, v(u(c))+144)) = 769997
	Fn52178(m, 1480, 0, c+144)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
B:
	bV = *I(p.Add(a, v(u(e))+244))
	switch bV {
	case 0:
		goto K
	case 1:
		goto j
	default:
	}
	*I(p.Add(a, v(u(c))+116)) = 862527
	*I(p.Add(a, v(u(c))+112)) = 945106
	Fn52178(m, 1480, 0, c+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
C:
	bI = *I(p.Add(a, v(u(e))+244))
	switch bI {
	case 0:
		goto I
	case 1:
		goto L
	default:
		goto e
	case 3:
	}
	bP = *I(p.Add(a, v(u(l1))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 1756, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 52, 4)))
	O = 1479
	P = 0
	r = -40
M:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[18]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[19]))), 0, 4)))
	if O < Q {
		goto k
	}
	if aD+Q <= O {
		goto k
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	aE = 2
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+(O-Q)<<(uint(aE)%32)+P<<(uint(aE)%32))), 0, 4)))
	R = bT
N:
	*I(p.Add(a, v(u(c))+100)) = 860687
	*I(p.Add(a, v(u(c))+96)) = 769997
	Fn22084(m, R, d, l0+20, R, c+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
L:
	bJ = *I(p.Add(a, v(u(l1))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 1756, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 52, 4)))
	G = 1479
	K = 0
	q = -40
O:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[18]))), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[19]))), 0, 4)))
	if G < L {
		goto l
	}
	if aA+L <= G {
		goto l
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	aB = 2
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+(G-L)<<(uint(aB)%32)+K<<(uint(aB)%32))), 0, 4)))
	N = bN
P:
	*I(p.Add(a, v(u(c))+84)) = 862527
	*I(p.Add(a, v(u(c))+80)) = 945106
	Fn22084(m, N, d, l0+20, N, c+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
Q:
	N = 433701
	goto P
l:
	aC = q + 4
	if aC != 0 {
		K = aA + K
		q = aC
		goto O
	}
	goto Q
R:
	R = 433701
	goto N
k:
	aF = r + 4
	if aF != 0 {
		P = aD + P
		r = aF
		goto M
	}
	goto R
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aG != 0 {
		goto S
	}
	bX = *I(p.Add(a, v(u(e))+200))
	if u(bX) < 2 {
		goto T
	}
	bY = *I(p.Add(a, v(u(d))+4))
	bZ = *I(p.Add(a, v(u(l1))+4))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 1756, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 52, 4)))
	S = 1653
	T = 0
	s = -40
U:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[18]))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[19]))), 0, 4)))
	if S < U {
		goto m
	}
	if aH+U <= S {
		goto m
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	aI = 2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+(S-U)<<(uint(aI)%32)+T<<(uint(aI)%32))), 0, 4)))
	aK = b3
V:
	*I(p.Add(a, v(u(c))+128)) = aK
	Fn24162(m, bY, l0+52, 202486, c+128)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
K:
	*I(p.Add(a, v(u(e))+244)) = 1
	goto j
S:
	b9 = Fn20850(m, aG, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto b
	}
	goto e
T:
	V = 1
	*I(p.Add(a, v(u(e))+200)) = V
	aL = d + 48
	b5 = Fn22151(m, aL)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		g = V
		goto c
	}
	aM = Fn22149(m, aL)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aM == 0 {
		g = V
		goto c
	}
	b8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 1))) = b(b8)
	goto e
W:
	aK = 433701
	goto V
m:
	aJ = s + 4
	if aJ != 0 {
		T = aH + T
		s = aJ
		goto U
	}
	goto W
i:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ce = Fn20850(m, cd, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto b
	}
	goto e
J:
	*I(p.Add(a, v(u(e))+244)) = 3
	goto i
X:
	aQ = 433701
	goto F
h:
	aP = t + 4
	if aP != 0 {
		X = aN + X
		t = aP
		goto E
	}
	goto X
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aa != 0 {
		goto Y
	}
	ab = 0
	cr = *I(p.Add(a, v(u(e))+264))
	if cr == ab {
		g = ab
		goto c
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 298, 1))))
	if cs != 0 {
		g = ab
		goto c
	}
	ct = *I(p.Add(a, v(u(d))+4))
	cu = *I(p.Add(a, v(u(l1))+4))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 1756, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 52, 4)))
	ac = 1485
	ad = 0
	x = -40
Z:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[18]))), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[19]))), 0, 4)))
	if ac < ae {
		goto n
	}
	if aT+ae <= ac {
		goto n
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 4)))
	aU = 2
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+(ac-ae)<<(uint(aU)%32)+ad<<(uint(aU)%32))), 0, 4)))
	aW = cy
aa:
	*I(p.Add(a, v(u(c))+32)) = aW
	Fn24162(m, ct, l0+76, 202486, c+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
H:
	aS = *I(p.Add(a, v(u(f))+68))
	if aS == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+240)) = aS
	goto g
Y:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	y = aX
ab:
	if y == aX+cA<<2 {
		goto ac
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cC = Fn20850(m, cB, d)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto b
	}
	y = y + 4
	goto ab
ad:
	aW = 433701
	goto aa
n:
	aV = x + 4
	if aV != 0 {
		ad = aT + ad
		x = aV
		goto Z
	}
	goto ad
ac:
	af = *I(p.Add(a, v(u(d))+68))
	aY = *I(p.Add(a, v(u(e))+264))
	if aY == 0 {
		goto ae
	}
	if aY != af {
		goto af
	}
	g = 0
	goto c
ae:
	aj = 0
	if af == aj {
		g = aj
		goto c
	}
	cL = *I(p.Add(a, v(u(e))+8))
	if u(cL) < 2 {
		goto y
	}
	cM = *I(p.Add(a, v(u(d))+4))
	cN = *I(p.Add(a, v(u(l1))+4))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 1756, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 52, 4)))
	ak = 1485
	al = 0
	A = -40
ag:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[18]))), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[19]))), 0, 4)))
	if ak < am {
		goto o
	}
	if a3+am <= ak {
		goto o
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 4, 4)))
	a4 = 2
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+(ak-am)<<(uint(a4)%32)+al<<(uint(a4)%32))), 0, 4)))
	a6 = cR
ah:
	*I(p.Add(a, v(u(c))+48)) = a6
	Fn24162(m, cM, l0+76, 202486, c+48)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
af:
	cE = *I(p.Add(a, v(u(d))+4))
	cF = *I(p.Add(a, v(u(l1))+4))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 1756, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 52, 4)))
	ag = 1485
	ah = 0
	z = -40
ai:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[18]))), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[19]))), 0, 4)))
	if ag < ai {
		goto p
	}
	if aZ+ai <= ag {
		goto p
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4)))
	a0 = 2
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+(ag-ai)<<(uint(a0)%32)+ah<<(uint(a0)%32))), 0, 4)))
	a2 = cJ
aj:
	*I(p.Add(a, v(u(c))+64)) = a2
	Fn24162(m, cE, l0+76, 202486, c+64)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
ak:
	a2 = 433701
	goto aj
p:
	a1 = z + 4
	if a1 != 0 {
		ah = aZ + ah
		z = a1
		goto ai
	}
	goto ak
q:
	a6 = 433701
	goto ah
o:
	a5 = A + 4
	if a5 != 0 {
		al = a3 + al
		A = a5
		goto ag
	}
	goto q
	goto q
}
func Fn22479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, f, g, w, x, h, l, y, d, z, A, C i
	var D, E, n, F, G, H, c, o, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah, ai i
	var aj, ak j
	_, _, _ = s, W, Z
	r = m.G0
	b = r - 32
	m.G0 = b
	s = Fn14572(m, l3, 392301, 423124)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	f = l0 + 6936
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if g == e {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w == 0 {
		goto e
	}
	Fn20658(m, b+16, f, 0, 357185, 128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	d = l
g:
	if d != l+y<<2 {
		goto h
	}
	z = i(*B(p.Add(a, v(u(b))+16)))
	if z&1 == 0 {
		goto i
	}
	A = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	D = i(*B(p.Add(a, v(u(b))+18)))
	E = i(*B(p.Add(a, v(u(b))+17)))
	if E != 0 {
		goto j
	}
	n = 2
k:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 10214465, 1))))
	Fn20663(m, A, C, D, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
i:
	m.G0 = b + 32
	return
a:
	return
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 4)))
	if o == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K == 0 {
		goto f
	}
	Fn20658(m, b, f, 1, 0, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch N + -12 {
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
	case 5:
		goto r
	default:
	}
b:
	ab = i(*B(p.Add(a, u(b))))
	if ab&1 == 0 {
		goto s
	}
	ac = *I(p.Add(a, v(u(b))+4))
	ad = *I(p.Add(a, v(u(b))+8))
	ae = i(*B(p.Add(a, v(u(b))+2)))
	af = i(*B(p.Add(a, v(u(b))+1)))
	if af != 0 {
		goto t
	}
	q = 2
u:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 10214465, 1))))
	Fn20663(m, ac, ad, ae, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
s:
	d = d + 4
	goto g
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = 3
	goto k
d:
	Y = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn10058(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
c:
	V = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn10058(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto d
r:
	Fn22481(m, l0, c, l2, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto b
q:
	Fn22537(m, l0, c, l2, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto b
p:
	Fn22609(m, l0, c, l2, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
o:
	Fn22608(m, l0, c, l2, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
n:
	Fn22479(m, l0, c, l2, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
m:
	Fn22530(m, l0, c, l2, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto b
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = 3
	goto u
}
func Fn22608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, h, E, F, l, G, H, e, K, L, N, O, n, P, Q i
	var o, R, T, U, V, g, q, W, X, Y, r, s, t, Z, aa, w i
	var x, ab, f, ac, ad, ae, af, ag, y, ah, ai, aj, c, z, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, A, aE, aF, aG i
	var aH, aI d
	var aJ, aK j
	_, _ = au, ax
	C = m.G0
	b = C - 32
	m.G0 = b
	h = Fn14572(m, l3, 392301, 96903)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if F != 1 {
		goto d
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	l = Fn20668(m, h, 102480, aH)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if H != 1 {
		goto d
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	e = Fn20668(m, l, 61765, aI)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if L != 1 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 1))))
	n = O << 3
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 10214256, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 10214260, 4)))
	o = 0
	Fn20661(m, N, 349427, P, Q, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = i(*B(p.Add(a, u(e))))
	if T != 1 {
		goto d
	}
	U = *I(p.Add(a, v(u(e))+4))
	V = *I(p.Add(a, v(u(l1))+104))
	g = 0
	q = base.B2i32(V != g) << 3
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10214256, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 10214260, 4)))
	Fn20661(m, U, 297652, W, X, g, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	s = l0 + 6936
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if t == r {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if Z == 0 {
		goto f
	}
	Fn20658(m, b+16, s, 0, 357163, 128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = x
h:
	if f != x+ab<<2 {
		goto i
	}
	ac = i(*B(p.Add(a, v(u(b))+16)))
	if ac&1 == 0 {
		goto j
	}
	ad = *I(p.Add(a, v(u(b))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	af = i(*B(p.Add(a, v(u(b))+18)))
	ag = i(*B(p.Add(a, v(u(b))+17)))
	if ag != 0 {
		goto k
	}
	y = 2
l:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 10214465, 1))))
	Fn20663(m, ad, ae, af, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
j:
	m.G0 = b + 32
	return
a:
	return
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 4)))
	if z == 0 {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ak == 0 {
		goto g
	}
	Fn20658(m, b, s, 1, 0, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
g:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch am + -12 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	default:
	}
b:
	az = i(*B(p.Add(a, u(b))))
	if az&1 == 0 {
		goto t
	}
	aA = *I(p.Add(a, v(u(b))+4))
	aB = *I(p.Add(a, v(u(b))+8))
	aC = i(*B(p.Add(a, v(u(b))+2)))
	aD = i(*B(p.Add(a, v(u(b))+1)))
	if aD != 0 {
		goto u
	}
	A = 2
v:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 10214465, 1))))
	Fn20663(m, aA, aB, aC, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto w
	}
t:
	f = f + 4
	goto h
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = 3
	goto l
e:
	aw = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn10058(m, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
c:
	at = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn10058(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto e
s:
	Fn22481(m, l0, c, l2, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto b
r:
	Fn22537(m, l0, c, l2, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	goto b
q:
	Fn22609(m, l0, c, l2, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto b
p:
	Fn22608(m, l0, c, l2, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	goto b
o:
	Fn22479(m, l0, c, l2, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto b
n:
	Fn22530(m, l0, c, l2, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto b
w:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = 3
	goto v
}
func Fn22609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, f, g, w, x, h, l, y, d, z, A, C i
	var D, E, n, F, G, H, c, o, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah, ai i
	var aj, ak j
	_, _, _ = s, W, Z
	r = m.G0
	b = r - 32
	m.G0 = b
	s = Fn14572(m, l3, 392301, 286044)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	f = l0 + 6936
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if g == e {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w == 0 {
		goto e
	}
	Fn20658(m, b+16, f, 0, 357176, 128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	d = l
g:
	if d != l+y<<2 {
		goto h
	}
	z = i(*B(p.Add(a, v(u(b))+16)))
	if z&1 == 0 {
		goto i
	}
	A = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	D = i(*B(p.Add(a, v(u(b))+18)))
	E = i(*B(p.Add(a, v(u(b))+17)))
	if E != 0 {
		goto j
	}
	n = 2
k:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 10214465, 1))))
	Fn20663(m, A, C, D, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
i:
	m.G0 = b + 32
	return
a:
	return
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 4)))
	if o == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K == 0 {
		goto f
	}
	Fn20658(m, b, f, 1, 0, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch N + -12 {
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
	case 5:
		goto r
	default:
	}
b:
	ab = i(*B(p.Add(a, u(b))))
	if ab&1 == 0 {
		goto s
	}
	ac = *I(p.Add(a, v(u(b))+4))
	ad = *I(p.Add(a, v(u(b))+8))
	ae = i(*B(p.Add(a, v(u(b))+2)))
	af = i(*B(p.Add(a, v(u(b))+1)))
	if af != 0 {
		goto t
	}
	q = 2
u:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 10214465, 1))))
	Fn20663(m, ac, ad, ae, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto v
	}
s:
	d = d + 4
	goto g
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = 3
	goto k
d:
	Y = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn10058(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
c:
	V = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn10058(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto d
r:
	Fn22481(m, l0, c, l2, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto b
q:
	Fn22537(m, l0, c, l2, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto b
p:
	Fn22609(m, l0, c, l2, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
o:
	Fn22608(m, l0, c, l2, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
n:
	Fn22479(m, l0, c, l2, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
m:
	Fn22530(m, l0, c, l2, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto b
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = 3
	goto u
}
func Fn23982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var aQ, c, aR, aS, aT, U, V, aU, aV, aW, aX, aY, aZ, z, a0, a1 i
	var W, a2, a3, a4, a5, a6, X, Y, P, Z, q, aa, a7, a8, a9, ba i
	var bb, r, A, C, ab, ac, ad, D, bc, bd, be, s, g, t, w, bf i
	var bg, bh, h, bi, bj, bk, ae, x, bl, af, bm, bn, ag, ah, E, bo i
	var bp, ai, bq, br, aj, bs, ak, al, bt, am, an, Q, ao, F, ap, aq i
	var bu, ar, bv, bw, bx, by, bz, bA, as, bB, f, at, au, y, bC, d i
	var G, l, bD, av, bE, bF, bG, bH, bI, bJ, n, bK, bL, R, H, bM i
	var bN, K, bO, aw, bP, bQ, bR, bS, bT, ax, bU, S, L, bV, bW, N i
	var bX, ay, bY, az, bZ, b0, aA, b1, aB, b2, aC, b3, b4, b5, b6, aD i
	var aE, b7, T, b8, O, b9, aF, ca, aG, cb, cc, aH, cd, aI, ce, aJ i
	var aK, aL, o, cf, cg, ch, ci, aM, aN, cj, ck, cl, cm, cn, co, cp i
	var aO, cq, cr, cs, ct, cu, cv, cw, e i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aP j
	_ = cs
	aQ = m.G0
	c = aQ - 64
	m.G0 = c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if aR == 0 {
		goto p
	}
	if l6 == 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l1))+176))
	if aS != 0 {
		goto h
	}
c:
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = Y
	P = *I(p.Add(a, v(u(l1))+176))
	if P == Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(l1))+180))
	if P == Z {
		e = 0
		goto b
	}
	q = P
r:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 112, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i) i)(m, aa, a7, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto s
	}
	r = 0
	if l11 == r {
		s = r
		g = r
		t = r
		w = r
		goto d
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	if 2 < ab {
		s = A
		g = A
		t = A
		w = A
		goto d
	}
	ac = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, v(u(C))+8))
	if ac != ad {
		goto t
	}
	D = 0
	s = D
	g = D
	t = D
	w = D
d:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 76, 4)))
	h = Fn28145(m, l1, q, bf, bh+256)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto u
	}
	if g == 0 {
		goto v
	}
	cG = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = cG
	b8 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = b8
	*I(p.Add(a, v(u(l0))+8)) = w
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(l0))+12)) = s
v:
	if h != 0 {
		goto w
	}
e:
	e = 0
b:
	m.G0 = c + 64
	return e
h:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if aT == 0 {
		goto c
	}
	U = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	aU = *I(p.Add(a, v(u(l1))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 112, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 32, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i, i) i)(m, V, aU, l6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		e = U
		goto b
	}
	if l5 == 0 {
		goto c
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aZ == 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l1))+12))
	if z == 0 {
		goto c
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a0 == 0 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(l1))+156))
	if a1 == 0 {
		goto x
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, W, l5, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = a4
y:
	if X != 0 {
		e = U
		goto b
	}
	goto c
p:
	if l6 == 0 {
		goto c
	}
	goto h
a:
	return 0
x:
	a6 = Fn9471(m, l5, z)
	a = m.M
	X = a6
	goto y
i:
	if l8 == 0 {
		goto f
	}
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if o == cf {
		goto z
	}
	cg = *I(p.Add(a, u(l12)))
	ch = Fn15188(m, l0, cg, l2, l3, l8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto f
	}
A:
	e = -1
	goto b
j:
	*I(p.Add(a, u(l12))) = l1
	o = aL
	goto i
w:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if O == 0 {
		goto k
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 1))))
	if b9 != 0 {
		goto k
	}
	cH = *J(p.Add(a, v(u(O))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = cH
	aF = 64
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+aF)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+aF)), 0, 1))) = b(ca)
	aG = *I(p.Add(a, u(l7)))
	cb = *I(p.Add(a, u(h)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 280, 4)))
	aH = m.T0[cc].(func(*base.Module, i) i)(m, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aI = 64
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+aI)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+aI)), 0, 1))) = b(ce)
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 56, 8))) = cI
k:
	*I(p.Add(a, u(l7))) = h
	aJ = 0
	aK = *I(p.Add(a, k[21]))
	if aK == aJ {
		e = aJ
		goto b
	}
	aL = aK
	goto j
q:
	x = *I(p.Add(a, v(u(l1))+520))
	if x != 0 {
		goto B
	}
	bl = *I(p.Add(a, v(u(l1))+100))
	af = Fn23981(m, bl, l2, l9, l10)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if af != 0 {
		aL = af
		goto j
	}
	e = 0
	goto b
s:
	ae = q + 8
	if ae != Z {
		q = ae
		goto r
	}
	goto e
t:
	*I(p.Add(a, v(u(l0))+12)) = ad
	bc = *I(p.Add(a, v(u(l0))+8))
	bd = *I(p.Add(a, v(u(C))+4))
	*I(p.Add(a, v(u(l0))+8)) = bd
	be = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = ab
	s = ac
	g = C
	t = be
	w = bc
	goto d
u:
	bj = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto C
	}
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = cy
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = bk
	*I(p.Add(a, v(u(l0))+8)) = w
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(l0))+12)) = s
C:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
B:
	if l6 == 0 {
		goto l
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if bn == 0 {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if ag == ah {
		goto e
	}
	E = ag
D:
	bo = *I(p.Add(a, u(x)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	ai = 2
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bo+bp<<(uint(ai)%32)+i(u(E)>>6)&67108860)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+E&255<<(uint(ai)%32))), 0, 4)))
	aj = Fn23982(m, l0, br, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aj != 0 {
		e = aj
		goto b
	}
	ak = E + 1
	if ah == ak {
		goto e
	}
	E = ak
	goto D
l:
	al = 0
	bt = *I(p.Add(a, v(u(l1))+84))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if an == al {
		e = al
		goto b
	}
	Q = 0
	ao = am
	F = an
E:
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if aq != 0 {
		goto F
	}
	ar = bu + 140
G:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 112, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 32, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i) i)(m, ap, bv, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto H
	}
	f = Q
I:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if au != 0 {
		Q = f
		ao = at
		F = au
		goto E
	}
	y = 0
	if f == y {
		e = y
		goto b
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if bC == 0 {
		goto J
	}
	d = c + 36
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = G
	*I(p.Add(a, v(u(d))+8)) = 9761244
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(d))) = l0
	*J(p.Add(a, v(u(d))+12)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 1))) = b(G)
	if l11 == G {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if bD == 3 {
		goto g
	}
	av = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l))+8))
	if av == bE {
		goto g
	}
	*I(p.Add(a, v(u(d))+16)) = av
	bF = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(d))+12)) = bF
	bG = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(d))+24)) = bG
	*I(p.Add(a, v(u(d))+4)) = l
	bH = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, v(u(l0))+12)) = bH
	bI = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, v(u(l0))+8)) = bI
	bJ = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l0))+20)) = bJ
g:
	n = Fn28144(m, f, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto K
	}
	S = *I(p.Add(a, v(u(d))+4))
	if S == 0 {
		goto L
	}
	L = *I(p.Add(a, u(d)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 8))) = cC
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4))) = bV
	cD = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, v(u(L))+8)) = cD
	bW = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(L))+20)) = bW
L:
	if n == 0 {
		e = y
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if N == 0 {
		goto m
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 64, 1))))
	if bX != 0 {
		goto m
	}
	cE = *J(p.Add(a, v(u(N))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = cE
	ay = 64
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+ay)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+ay)), 0, 1))) = b(bY)
	az = *I(p.Add(a, u(l7)))
	bZ = *I(p.Add(a, u(n)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 280, 4)))
	aA = m.T0[b0].(func(*base.Module, i) i)(m, n)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aB = 64
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+aB)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA+aB)), 0, 1))) = b(b2)
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 56, 8))) = cF
m:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 164, 1))))
	if b3 != 1 {
		goto M
	}
	b4 = *I(p.Add(a, u(f)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 156, 4)))
	T = b6
N:
	if T == 0 {
		e = y
		goto b
	}
	o = T
	goto i
H:
	if Q == 0 {
		f = F
		goto I
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4324, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = bA
	*I(p.Add(a, v(u(c))+16)) = l2
	as = 0
	Fn52178(m, 1052, as, c+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = as
	goto b
F:
	ar = aq + 4
	goto G
n:
	*I(p.Add(a, u(l12))) = aE
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	T = b7
	goto N
J:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 103, 1))))
	if bO != 0 {
		ax = K
		goto O
	}
	aw = f + 4
	bP = *I(p.Add(a, u(K)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 44, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i, i) i)(m, K, l0, aw)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		e = y
		goto b
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = bT
O:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aD = ax + 156
	aE = bU
	goto n
K:
	bL = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if R == 0 {
		goto P
	}
	H = *I(p.Add(a, u(d)))
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 8))) = cA
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4))) = bM
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
	*J(p.Add(a, v(u(H))+8)) = cB
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(H))+20)) = bN
P:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
M:
	*I(p.Add(a, u(l7))) = n
	aD = 14776696
	aE = aC
	goto n
f:
	co = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if o != co {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1012, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = cp
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	aP = 4294967668
	*J(p.Add(a, v(u(c))+28)) = aP
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 300, 4)))
	*J(p.Add(a, u(c))) = aP
	cs = m.T0[cr].(func(*base.Module, i, i, i, i) i)(m, aO, c, 6, c+36)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
o:
	e = o
	goto b
z:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	*I(p.Add(a, v(u(l0))+1016)) = l8
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 4294967680
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 300, 4)))
	cJ = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+8)) = cJ
	cl = m.T0[ck].(func(*base.Module, i, i, i, i) i)(m, aN, c+8, 1, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto R
	}
	*I(p.Add(a, v(u(l0))+1016)) = aM
	if cl != 0 {
		goto A
	}
	goto f
R:
	cn = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = aM
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
Q:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1012, 4)))
	Fn28159(m, cu, o, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn25619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aX, f, aY, c, E, F, aZ, a0, a1, a2, w, a3, g, ah, a4, ai i
	var a5, G, a6, a7, a8, a9, K, h, ba, aj, bb, ak, bc, L, bd, be i
	var bf, bg, N, bh, O, al, am, bi, x, an, n, ao, bj, ap, bk, P i
	var bl, bm, bn, bo, y, bp, aq, ar, bq, as, br, at, Q, R, bs, au i
	var av, l, bt, aw, o, q, S, bu, T, bv, bw, bx, ax, ay, by, bz i
	var bA, bB, bC, bD, bE, r, e, bF, bG, az, bH, z, bI, bJ, V, bK i
	var bL, bM, bN, bO, bP, bQ, bR, aA, bS, bT, bU, bV, bW, d, bX, bY i
	var W, bZ, b0, b1, b2, b3, aB, b4, b5, X, Y, A, aC, Z, b6, aD i
	var b7, aE, aF, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aG, aH i
	var aa, s, cj, ck, cl, cm, cn, co, cp, aI, aJ, t, cq, cr, cs, ab i
	var ac, C, aK, ad, ct, aL, cu, aM, aN, cv, cw, cx, cy, aO, cz, cA i
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ i
	var cR, cS, ae, af, D, aP, ag, cT, aQ, cU, aR, aS, cV, cW, cX, aT i
	var cY, cZ, c0, c1, c2, c3, aU, aV, c4, c5, aW i
	var c6, c7, c8, c9 j
	_, _, _ = co, cJ, c0
	aX = m.G0
	f = aX - 48
	m.G0 = f
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 68, 1))))
	if aY != 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	E = l4 + 72
	F = l5
v:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 69, 1))))
	if aZ != 1 {
		goto w
	}
	a0 = 0
	*B(p.Add(a, v(u(l4))+69)) = b(a0)
	a1 = Fn25625(m, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto d
	}
w:
	w = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4))) = w
	a3 = *I(p.Add(a, v(u(l4))+8))
	if u(a3) <= u(w) {
		T = w
		goto i
	}
	g = w
x:
	ah = *I(p.Add(a, v(u(l4))+64))
	a4 = *I(p.Add(a, v(u(l4))+60))
	if ah == a4 {
		goto y
	}
	ai = ah + -4
	*I(p.Add(a, v(u(l4))+64)) = ai
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	K = a5
z:
	if K == -2147483648 {
		O = g
		goto A
	}
	h = K
B:
	ba = *I(p.Add(a, v(u(l4))+56))
	if h != ba {
		goto C
	}
	aj = *I(p.Add(a, v(u(l4))+64))
	bb = *I(p.Add(a, v(u(l4))+60))
	if aj == bb {
		goto D
	}
	ak = aj + -4
	*I(p.Add(a, v(u(l4))+64)) = ak
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	N = bc
E:
	if N != -2147483648 {
		av = N
		goto k
	}
	bh = *I(p.Add(a, v(u(l4))+56))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(bh)
	O = g + 1
A:
	al = 1
	*B(p.Add(a, v(u(l4))+68)) = b(al)
	*B(p.Add(a, v(u(l4))+70)) = b(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 268, 4))) = O
	am = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+264)) = am
	if O != am {
		goto l
	}
d:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 260, 1))))
	aW = c5
F:
	m.G0 = f + 48
	return aW & 1
G:
	aW = 1
	goto F
b:
	return 0
l:
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bv == 0 {
		goto H
	}
	Fn24151(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
I:
	goto G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 268, 4))) = T
	goto l
J:
	T = S
	goto i
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	S = g + 1
	bu = *I(p.Add(a, v(u(l4))+8))
	if u(S) < u(bu) {
		g = S
		goto x
	}
	goto J
k:
	l = base.I32_extend8_s(av)
	if 97 < l {
		goto K
	}
	if l == 48 {
		goto L
	}
	if l == 78 {
		goto M
	}
	if l != 90 {
		goto g
	}
	o = 26
f:
	q = o
	goto e
C:
	bi = *I(p.Add(a, v(u(l4))+48))
	if h != bi {
		q = h
		goto e
	}
	x = *I(p.Add(a, v(u(l4))+36))
	if u(x) < 2 {
		goto N
	}
	an = *I(p.Add(a, v(u(l4))+20))
	n = 1
O:
	ao = *I(p.Add(a, v(u(l4))+64))
	bj = *I(p.Add(a, v(u(l4))+60))
	if ao == bj {
		goto P
	}
	ap = ao + -4
	*I(p.Add(a, v(u(l4))+64)) = ap
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	y = bk
m:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+n)), 0, 1))))
	if y != bp {
		goto Q
	}
	aq = n + 1
	if x != aq {
		n = aq
		goto O
	}
n:
	bq = 1
	*B(p.Add(a, v(u(l4))+68)) = b(bq)
	T = g
	goto i
y:
	G = *I(p.Add(a, v(u(l4))+88))
	a6 = *I(p.Add(a, v(u(l4))+92))
	if G != a6 {
		*I(p.Add(a, v(u(l4))+88)) = G + 1
		a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
		h = a7
		goto B
	}
	a8 = Fn52090(m, E)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	K = a8
	goto z
D:
	L = *I(p.Add(a, v(u(l4))+88))
	bd = *I(p.Add(a, v(u(l4))+92))
	if L != bd {
		*I(p.Add(a, v(u(l4))+88)) = L + 1
		be = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
		av = be
		goto k
	}
	bf = Fn52090(m, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	N = bf
	goto E
R:
	as = *I(p.Add(a, v(u(l4))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = y
	*I(p.Add(a, v(u(l4))+64)) = as + 4
	if u(n) < 2 {
		q = h
		goto e
	}
	br = *I(p.Add(a, v(u(l4))+64))
	at = n
	Q = br
S:
	R = at + -1
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+an)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = bs
	au = Q + 4
	*I(p.Add(a, v(u(l4))+64)) = au
	if 1 < u(R) {
		at = R
		Q = au
		goto S
	}
	q = h
	goto e
Q:
	if x != n {
		goto R
	}
	goto n
N:
	if x == 1 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l4))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 0
	*I(p.Add(a, v(u(l4))+64)) = ar + 4
	q = h
	goto e
P:
	P = *I(p.Add(a, v(u(l4))+88))
	bl = *I(p.Add(a, v(u(l4))+92))
	if P != bl {
		*I(p.Add(a, v(u(l4))+88)) = P + 1
		bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		y = bm
		goto m
	}
	bn = Fn52090(m, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	y = bn
	goto m
o:
	o = aw
	goto f
g:
	aw = l
	goto o
M:
	bt = 1
	*B(p.Add(a, v(u(l4))+262)) = b(bt)
	goto g
L:
	o = 0
	goto f
K:
	switch l + -110 {
	case 0:
		aw = 10
		goto o
	case 1, 2, 3, 5:
		goto g
	case 4:
		goto T
	case 6:
		goto U
	default:
	}
	if l != 98 {
		goto g
	}
	o = 8
	goto f
T:
	o = 13
	goto f
U:
	o = 9
	goto f
H:
	if F == 0 {
		goto V
	}
	aV = F + -1
W:
	c4 = i(*B(p.Add(a, v(u(l4))+68)))
	if c4 == 0 {
		F = aV
		goto v
	}
	goto d
V:
	bx = *I(p.Add(a, v(u(l4))+264))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 304, 4)))
	if ay == 0 {
		goto X
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	bz = *I(p.Add(a, v(u(ax))+128))
	base.MemoryCopy(m, by, bz, ay)
X:
	bA = Fn25404(m, l1, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA != 0 {
		bC = 1
		*B(p.Add(a, v(u(l4))+260)) = b(bC)
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bE = *I(p.Add(a, v(u(l0))+104))
	r = bE
	e = bx
Y:
	if r == bD {
		goto Z
	}
	bF = *I(p.Add(a, v(u(l0))+100))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	az = 2
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bF+bG<<(uint(az)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bH+r&255<<(uint(az)%32))), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 280, 4)))
	V = m.T0[bJ].(func(*base.Module, i) i)(m, z)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	if bL == 0 {
		goto p
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 116, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, V)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 1 {
		goto p
	}
	bQ = *I(p.Add(a, v(u(c))+28))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 156, 4)))
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(bR)), 104, 2))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+i(u(aA)>>3))), 0, 1))))
	if i(u(bS)>>(uint(aA&7)%32))&1 != 0 {
		t = e
		goto h
	}
p:
	bT = *I(p.Add(a, u(z)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 280, 4)))
	bV = m.T0[bU].(func(*base.Module, i) i)(m, z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 156, 4)))
	bX = *I(p.Add(a, v(u(c))+168))
	if d != bX {
		goto aa
	}
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(bY)
aa:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if W == 0 {
		goto ab
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	b1 = bZ & (b0 ^ -1)
	*B(p.Add(a, u(W))) = b(b1)
q:
	aB = *I(p.Add(a, v(u(l4))+268))
	if e != aB {
		goto ac
	}
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8)))
	*J(p.Add(a, v(u(l1))+v(k[22]))) = c6 + 1
	b4 = *I(p.Add(a, v(u(l1))+1756))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 52, 4)))
	X = 1261
	Y = 0
	A = -40
ad:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[18]))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[19]))), 0, 4)))
	if X < Z {
		goto r
	}
	if aC+Z <= X {
		goto r
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 4, 4)))
	aD = 2
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6+(X-Z)<<(uint(aD)%32)+Y<<(uint(aD)%32))), 0, 4)))
	aF = b7
ae:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = b9
	Fn25222(m, l1, 1, 1261, aF, f+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(l1))+v(k[23])))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 72, 4)))
	if cc == 3 {
		goto c
	}
	cd = *I(p.Add(a, u(d)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 168, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 7 {
		t = e
		goto h
	}
	ch = *I(p.Add(a, v(u(d))+12))
	if ch != 0 {
		t = e
		goto h
	}
	Fn11614(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	t = e
h:
	r = r + 1
	e = t
	goto Y
j:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(aU)
	aV = aU
	goto W
a:
	c2 = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	c3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(c3)
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto b
af:
	c0 = Fn25617(m, l4)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto j
c:
	cZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(cZ)
	goto I
Z:
	cq = *I(p.Add(a, v(u(l4))+268))
	if e == cq {
		goto ag
	}
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8)))
	*J(p.Add(a, v(u(l1))+v(k[22]))) = c7 + 1
	cr = *I(p.Add(a, v(u(l1))+1756))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 52, 4)))
	ab = 1262
	ac = 0
	C = -40
ah:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[18]))), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[19]))), 0, 4)))
	if ab < ad {
		goto s
	}
	if aK+ad <= ab {
		goto s
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 4, 4)))
	aL = 2
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct+(ab-ad)<<(uint(aL)%32)+ac<<(uint(aL)%32))), 0, 4)))
	aN = cu
ai:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = cw
	Fn25222(m, l1, 1, 1262, aN, f+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
ag:
	cy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if cy != 0 {
		goto c
	}
	aO = 0
	cz = *I(p.Add(a, u(c)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 364, 4)))
	cB = Fn23999(m, l1, l2, l0+132, l0+164, c, aO, cA, 1, aO)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto c
	}
	cD = Fn28138(m, l3, l1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	switch cD + -1 {
	case 0:
		goto c
	case 1:
		goto af
	default:
	}
	cF = Fn23998(m, l1, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto aj
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 72, 4)))
	if cI == 3 {
		goto c
	}
	cJ = Fn25617(m, l4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto j
ab:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if b2 != 1 {
		goto q
	}
	b3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(b3)
	goto q
ac:
	aG = aB - e
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if u(aG) < u(aH) {
		goto ak
	}
	aa = aH
al:
	s = e + aa
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ck = 0
	*B(p.Add(a, u(s))) = b(ck)
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 272, 4)))
	cm = *I(p.Add(a, u(d)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 24, 4)))
	co = m.T0[cn].(func(*base.Module, i, i, i, i) i)(m, d, e, aa, cl)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*B(p.Add(a, u(s))) = b(cj)
	aI = *I(p.Add(a, v(u(l4))+268))
	if u(aI) < u(s) {
		goto am
	}
	aJ = s
an:
	t = aJ
	goto h
ao:
	aF = 433701
	goto ae
r:
	aE = A + 4
	if aE != 0 {
		Y = aC + Y
		A = aE
		goto ad
	}
	goto ao
ak:
	aa = aG
	goto al
am:
	aJ = aI
	goto an
ap:
	aN = 433701
	goto ai
s:
	aM = C + 4
	if aM != 0 {
		ac = aK + ac
		C = aM
		goto ah
	}
	goto ap
aj:
	cL = Fn25412(m, l1, c, l2, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	cN = Fn25617(m, l4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		cP = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1701, 1))) = b(cP)
		goto d
	}
	cQ = i(*B(p.Add(a, v(u(l4))+261)))
	if cQ != 1 {
		goto aq
	}
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6064, 8)))
	*J(p.Add(a, v(u(l1))+v(k[22]))) = c8 + 1
	cR = *I(p.Add(a, v(u(l1))+1756))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 52, 4)))
	ae = 1262
	af = 0
	D = -40
ar:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[18]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[19]))), 0, 4)))
	if ae < ag {
		goto t
	}
	if aP+ag <= ae {
		goto t
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 4, 4)))
	aQ = 2
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT+(ae-ag)<<(uint(aQ)%32)+af<<(uint(aQ)%32))), 0, 4)))
	aS = cU
as:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = cW
	Fn25222(m, l1, 1, 1262, aS, f)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
aq:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 644, 4)))
	*I(p.Add(a, v(u(aT))+644)) = cY + 1
	goto j
u:
	aS = 433701
	goto as
t:
	aR = D + 4
	if aR != 0 {
		af = aP + af
		D = aR
		goto ar
	}
	goto u
	goto u
}
func Fn26760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var bA, b, aC, G, ae, aD, N, aE, bB, aF, bC, aG, bD, af, aH, aI i
	var bE, bF, bG, aJ, bH, aK, bI, ag, Y, ah, bJ, bK, bL, O, Z, P i
	var aL, bM, bN, ai, bO, aj, ak, aM, aN, bP, bQ, aO, bR, bS, bT, Q i
	var R, al, am, k, g, l, n, aa, bU, bV, aP, bW, bX, bY, bZ, H i
	var b0, aQ, b1, b2, b3, b4, aR, K, aS, b5, b6, aT, b7, b8, b9, aU i
	var ca, aV, aW, E, aX, cb, cc, aY, cd, aZ, a0, ce, cf, cg, a1, ch i
	var ci, cj, ck, a2, cl, cm, cn, o, q, c, t, co, an, a3, S i
	var cp, ao, a4, cq, ap, cr, w, aq, cs, ct, a5, T, L, x, e, ab j
	var cu, cv, cw, a6, ar, a7, ac, a8, a9, as, at, h, cx, ba, bb, cy j
	var cz, V, bc, y, r, z, bd, cA, be j
	var bf, au, cB, av, cC, cD, cE, ad, W, bg, bh, C, bi, A, bj, bk d
	var aw, bl, bm, cF, cG, cH, bn, bo, ax, s d
	var cI, bp, cJ, ay, bq, br, bs, bt, bu, X, bv, az, bw, bx, by, aA f
	var bz, aB f
	bA = m.G0
	b = bA - 48
	m.G0 = b
	if l0 != 0 {
		goto m
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 96, 8)))
	ag = l2 + 4
	Y = aC
	ap = cp
	ah = 5
h:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 1656, 8)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 76, 4)))
	m.T0[bK].(func(*base.Module, i, i))(m, b+16, Y)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	O = ag
	w = ap
	Z = ah
	P = 0
	aq = cr
	ad = base.F64_add(base.F64_add(cC, cD), cE)
	W = d(1)
i:
	aL = 0
	bg = base.F64_convert_i64_u(aq)
	if l4 < aL {
		C = bg
		goto c
	}
	if Z != 4 {
		C = bg
		goto c
	}
	cs = *J(p.Add(a, v(u(l2))+112))
	if j(v(cs)>>(uint(base.I64_extend_i32_u(l4))%64))&1 == 0 {
		goto n
	}
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l2+l4<<3)), 376, 8)))
	C = base.F64_convert_i64_u(ct)
c:
	bR = *I(p.Add(a, u(l2)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 372, 4)))
	if bS == 0 {
		S = aL
		goto e
	}
	bT = m.G1
	bi = base.F64_convert_i64_u(w)
	Q = 0
	a5 = 0
	R = Q
	al = l2 + 376
	am = Q
	T = a5
	L = l5
	x = -1
	k = Q
	g = Q
	A = d(0)
	l = -1
	n = Q
	e = a5
o:
	ab = j(1) << (uint(T) % 64)
	if ab&l3 == 0 {
		y = L
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	aa = Fn25688(m, l1, l2, R, b+12, b+11)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if aa == 0 {
		y = L
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	cu = *J(p.Add(a, v(u(l2))+104))
	if cu&ab == 0 {
		goto p
	}
	H = 1
j:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if b0 != 1 {
		goto q
	}
	cw = *J(p.Add(a, v(u(l2))+112))
	*J(p.Add(a, v(u(l2))+112)) = cw & (ab ^ -1)
q:
	if H|base.B2i32(L != -1) != 0 {
		goto r
	}
	a6 = -1
	if -1 < l4 {
		y = a6
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	aQ = base.I32_wrap_i64(T)
	if P == 0 {
		goto s
	}
	b1 = *I(p.Add(a, v(u(l2))+160))
	K = b1 + aQ*112
	a7 = w
t:
	bs = f(1)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aS == 0 {
		X = bs
		goto g
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(bT+384)), 0, 4)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 1394, 1))))
	if b6&1 != 0 {
		goto u
	}
	aT = 12
v:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(K+aT)), 0, 4)))
	if u(b7) < u(aS) {
		X = bs
		goto g
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	b9 = *I(p.Add(a, v(u(b))+12))
	aU = (b9 + -1) << 2
	bt = *F(p.Add(a, base.MemoryEA(m, v(u(b8+aU)), 0, 4)))
	if base.F32_ne(bt, f(-1)) != 0 {
		X = bt
		goto g
	}
	ca = *I(p.Add(a, v(u(K))+60))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ca+aU)), 0, 4)))
	if aV != 0 {
		goto w
	}
	bu = f(-1)
x:
	X = bu
g:
	bv = f(1)
	if base.F32_lt(X, bv) != 0 {
		goto y
	}
	az = X
z:
	bw = base.F32_convert_i64_u(a7)
	if base.F32_lt(base.F32_div(base.F32_convert_i64_u(w), az), bw) == 0 {
		goto A
	}
	aW = K
B:
	E = aW
	ac = w
k:
	if base.F64_gt(W, d(0)) != 0 {
		goto C
	}
	if base.F64_eq(W, d(0)) != 0 {
		goto D
	}
	a8 = ac
E:
	as = a8
F:
	bl = base.F64_convert_i64_u(as)
	aX = base.F64_lt(C, bl)
	if aX != 0 {
		goto G
	}
	at = as
H:
	if aX != 0 {
		h = at
		goto l
	}
	if base.F64_le(C, bi) == 0 {
		h = at
		goto l
	}
	h = base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(bi, bl), C))
l:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 88, 4)))
	cc = *I(p.Add(a, v(u(E))+12))
	aY = (cc + -1) << 2
	bx = *F(p.Add(a, base.MemoryEA(m, v(u(cb+aY)), 0, 4)))
	if base.F32_ne(bx, f(-1)) != 0 {
		aA = bx
		goto I
	}
	cd = *I(p.Add(a, v(u(E))+60))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cd+aY)), 0, 4)))
	if aZ != 0 {
		goto J
	}
	by = f(-1)
K:
	aA = by
I:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 76, 4)))
	m.T0[cf].(func(*base.Module, i, i))(m, b+16, a0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	a1 = *I(p.Add(a, u(O)))
	bz = f(1)
	if base.F32_lt(aA, bz) != 0 {
		goto L
	}
	aB = aA
M:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 88, 4)))
	bm = m.T0[ci].(func(*base.Module, i, i, d) d)(m, a1, R, base.F64_promote_f32(aB))
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	bn = base.F64_add(base.F64_add(cF, cG), cH)
	if base.F64_lt(bn, bm) != 0 {
		goto N
	}
	bo = bm
O:
	ax = base.F64_mul(bo, base.F64_promote_f32(base.F32_div(base.F32_convert_i64_u(h), aB)))
	if Z&-3 != 5 {
		goto P
	}
	if (H|P)&1 != 0 {
		goto f
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1693, 1))))
	if ck != 0 {
		goto f
	}
	if base.F64_lt(ax, ad) != 0 {
		goto f
	}
	y = h
	r = x
	o = k
	q = g
	s = A
	c = l
	t = n
	z = e
a:
	bd = T + 1
	co = *I(p.Add(a, u(l2)))
	cA = j(*U(p.Add(a, base.MemoryEA(m, v(u(co)), 372, 4))))
	if v(bd) < v(cA) {
		R = R + 1
		al = al + 8
		am = am + 112
		T = bd
		L = y
		x = r
		k = o
		g = q
		A = s
		l = c
		n = t
		e = z
		goto o
	}
	an = 0
	if c < an {
		S = an
		goto e
	}
	if c == l4 {
		S = an
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = q
	if l5 == -1 {
		goto Q
	}
	be = r
R:
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8))) = be
	if l9 == 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = o
S:
	a3 = 1
	if l11 == 0 {
		S = a3
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 8))) = s
	S = a3
e:
	m.G0 = b + 48
	return S
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G == 0 {
		goto T
	}
	ae = l2 + 4
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 96, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if N == 0 {
		goto U
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 89, 1))))
	aF = bB & base.B2i32(l1 == N+448)
	bC = *I(p.Add(a, v(u(N))+72))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 1656, 8)))
	bD = *I(p.Add(a, v(u(G))+12))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 8)))
	af = aE<<2 + 4
	aH = aE
	au = d(1)
V:
	aI = aH + 1
	if u(bC) <= u(aI) {
		O = ae
		w = ao
		Z = aG
		P = aF
		aq = a4
		ad = bf
		W = au
		goto i
	}
	bE = *I(p.Add(a, v(u(N))+16))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+af)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	cI = *F(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	av = base.F64_mul(au, base.F64_mul(cB, base.F64_promote_f32(cI)))
	if base.F64_lt(av, d(0)) == 0 {
		af = af + 4
		aH = aI
		au = av
		goto V
	}
	O = ae
	w = ao
	Z = aG
	P = aF
	aq = a4
	ad = bf
	W = av
	goto i
U:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 116, 4)))
	ag = ae
	Y = aD
	ap = ao
	ah = bI
	goto h
T:
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 116, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 96, 8)))
	ag = l2 + 4
	Y = aK
	ap = cq
	ah = bH
	goto h
b:
	return 0
n:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 44, 4)))
	ai = bN + -1
	bO = *I(p.Add(a, v(u(l2))+160))
	aj = bO + l4*112
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 88, 4)))
	if ak == 0 {
		goto W
	}
	bp = *F(p.Add(a, base.MemoryEA(m, v(u(ak+ai<<2)), 0, 4)))
	if base.F32_ne(bp, f(-1)) != 0 {
		ay = bp
		goto X
	}
W:
	bh = d(1)
	aM = *I(p.Add(a, v(u(aj))+60))
	if aM == 0 {
		C = bh
		goto c
	}
	aN = ai << 2
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aN)), 0, 4)))
	if bP == 0 {
		C = bh
		goto c
	}
	cJ = *F(p.Add(a, base.MemoryEA(m, v(u(ak+aN)), 0, 4)))
	ay = cJ
X:
	if base.F32_ne(ay, f(-1)) != 0 {
		br = ay
		goto Y
	}
	bQ = *I(p.Add(a, v(u(aj))+60))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+ai<<2)), 0, 4)))
	if aO != 0 {
		goto Z
	}
	bq = f(-1)
aa:
	br = bq
Y:
	C = base.F64_promote_f32(br)
	goto c
Z:
	bq = base.F32_convert_i32_u(aO)
	goto aa
p:
	bV = *I(p.Add(a, u(l2)))
	cv = j(*U(p.Add(a, base.MemoryEA(m, v(u(bV)), 444, 4))))
	if T != cv {
		H = 0
		goto j
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 380, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, aP)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	H = bY
	goto j
A:
	E = K
	ac = base.I64_trunc_sat_f32_u(base.F32_mul(az, bw))
	goto k
r:
	if L == -1 {
		goto ab
	}
	ar = L
ac:
	b4 = *I(p.Add(a, v(u(l2))+160))
	aR = b4 + am
	if P == 0 {
		E = aR
		ac = ar
		goto k
	}
	K = aR
	a7 = ar
	goto t
s:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1693, 1))))
	if b2 != 1 {
		y = a6
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	b3 = *I(p.Add(a, v(u(l2))+160))
	aW = b3 + aQ*112
	goto B
ab:
	ar = w
	goto ac
u:
	aT = 16
	goto v
w:
	bu = base.F32_convert_i32_u(aV)
	goto x
y:
	az = bv
	goto z
C:
	bj = d(1)
	bk = base.F64_div(base.F64_convert_i64_u(ac), W)
	if base.F64_lt(bk, bj) != 0 {
		goto ad
	}
	aw = bk
ae:
	if base.F64_ge(aw, d(1.8446744073709552e+19)) != 0 {
		goto af
	}
	a9 = base.I64_trunc_sat_f64_u(aw)
ag:
	as = a9
	goto F
D:
	a8 = -1
	goto E
ad:
	aw = bj
	goto ae
af:
	a9 = -1
	goto ag
G:
	at = w
	goto H
J:
	by = base.F32_convert_i32_u(aZ)
	goto K
L:
	aB = bz
	goto M
N:
	bo = bn
	goto O
f:
	if 0 <= l4 {
		goto ah
	}
	bb = -1
ai:
	if H != 0 {
		goto aj
	}
	a2 = n
ak:
	if a2&1 != 0 {
		y = h
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	cy = *J(p.Add(a, v(u(l2))+112))
	if cy&ab == 0 {
		V = w
		goto al
	}
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	V = cz
al:
	if l < 0 {
		goto d
	}
	if v(e) < v(V) {
		goto am
	}
	bc = V
an:
	if v(bc) < v(h) {
		goto ao
	}
	cl = *I(p.Add(a, v(u(E))+12))
	if u(cl) < u(k) {
		goto d
	}
	if g < aa {
		goto d
	}
	y = h
	r = x
	o = k
	q = g
	s = A
	c = l
	t = n
	z = e
	goto a
P:
	if base.F64_lt(ax, ad) == 0 {
		y = h
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	goto f
ah:
	cx = *J(p.Add(a, v(u(l2))+104))
	if cx&(j(1)<<(uint(base.I64_extend_i32_u(l4))%64)) == 0 {
		goto ap
	}
	ba = base.I64_trunc_sat_f64_u(C)
aq:
	bb = ba
	goto ai
ap:
	ba = -1
	goto aq
aj:
	a2 = base.B2i32(v(bb) < v(h))
	goto ak
d:
	cm = *I(p.Add(a, v(u(E))+12))
	if l10 == 0 {
		goto ar
	}
	cn = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = cn
ar:
	y = h
	r = h
	o = cm
	q = aa
	s = ax
	c = R
	t = H
	z = V
	goto a
ao:
	if v(V) < v(e) {
		goto d
	}
	if aa <= g {
		y = h
		r = x
		o = k
		q = g
		s = A
		c = l
		t = n
		z = e
		goto a
	}
	goto d
am:
	bc = e
	goto an
Q:
	be = w
	goto R
}
func Fn32769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dn, c, e, do, au, A, dp, dq, a4, dr, h, F, ds, ad, q, P i
	var av, aw, a5, a6, a7, dt, du, Q, y, R, a8, dv, ax, a9, ba, bb i
	var dw, bc, bd, ae, dx, dy, dz, be, S, bf, bg, ay, bh, bi, bj, bk i
	var k, G, dA, af, r, T, az, aA, bl, bm, bn, dB, dC, U, z, V i
	var bo, dD, aB, bp, bq, br, dE, W, dF, dG, dH, bs, X, bt, bu, aC i
	var bv, bw, bx, dI, dJ, aD, ag, dK, dL, aE, by, bz, dM, bA, bB, dN i
	var dO, bC, bD, dP, dQ, aF, bE, dR, dS, ah, aG, bF, bG, bH, aH, bI i
	var dT, dU, dV, dW, dX, dY, f, ai, aI, aj, bJ, bK, dZ, d0, d1, bL i
	var bM, bN, d2, d3, d4, d5, d6, d7, d8, d9, bO, ea, eb, ec, ed, ee i
	var ef, bP, eg, eh, ei, ej, bQ, ek, el, em, en, eo, ep, bR, bS, eq i
	var bT, er, bU, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aJ i
	var bV, bW, eE, bX, bY, eF, eG, bZ, b0, eH, eI, aK, b1, eJ, eK, eL i
	var eM, eN, eO, b2, eP, l, aL, aM, ak, b3, b4, b5, H, b6, b7, b8 i
	var eQ, s, eR, t, b9, al, ca, eS, am, eT, cb, cc, an, ao, cd, eU i
	var ce, cf, eV, cg, ch, eW, eX, C, ci, aN, aO, cj, aP, aQ, eY, ck i
	var cl, cm, cn, eZ, e0, e1, e2, e3, e4, co, e5, K, L, e6, n, cp i
	var cq, cr, cs, N, ct, cu, cv, e7, w, e8, x, cw, ap, cx, e9, aq i
	var fa, cy, cz, ar, as, cA, fb, cB, cC, fc, cD, cE, cF, fd, cG, fe i
	var cH, o, cI, cJ, cK, cL, O, cM, cN, cO, ff, aR, fg, aS, cP, cQ i
	var Y, fh, cR, cS, cT, cU, fi, fj, aT, fk, fl, aU, cV, aV, cW, E i
	var cX, aW, aX, cY, aY, aZ, fm, cZ, fn, fo, fp, fq, fr, fs, ft, fu i
	var at, fv, fw, fx, fy, fz, fA, fB, c0, c1, c2, c3, fC, fD, fE, fF i
	var a0, fG, Z, c4, fH, fI, fJ, a1, fK, aa, c5, fL, c6, c7, fM, fN i
	var fO, fP, a2, fQ, ab, c8, fR, fS, fT, a3, fU, ac, c9, fV, da, db i
	var dc, dd, fW, fX, g, de i
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd j
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu j
	var gv, gw, gx, gy, gz, gA, gB, gC, gD j
	var df, gE, dg, dh, gF, di, gG, gH, dj, dk, gI, dl, gJ, dm d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dE, dR, dV, eL, eT, eU, eV, e1, fa, fb, fc, fh, fp, fr, fy
	_, _, _ = fz, fA, fW
	dn = m.G0
	c = dn - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l5
	e = Fn29996(m, c+192, l0, l1, l3, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	base.MemoryCopy(m, c+32, l2, i(160))
	A = e + 208
	switch au + -97 {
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
	if au == 48 {
		goto O
	}
I:
	at = Fn29535(m, c+16, base.I32_extend8_s(au))
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841994
	*I(p.Add(a, v(u(c))+4)) = 718437
	*I(p.Add(a, u(c))) = 245071
	Fn29536(m, at, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 464
	return g
O:
	c0 = c + 120
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gw
	c1 = 104
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(e+c1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+c1)), 0, 8))) = gy
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gA
	*I(p.Add(a, v(u(c))+48)) = 0
	c2 = 4
	*I(p.Add(a, v(u(c))+128)) = c2
	*I(p.Add(a, v(u(c))+64)) = c2
	gB = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(c))+32)) = gB
	gC = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+88)) = gC
	gD = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, v(u(c))+152)) = gD
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 80, 1))))
	if fC != 1 {
		goto n
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fE = *I(p.Add(a, v(u(c3))+56))
	if fD != fE {
		goto n
	}
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = 32
	fG = m.G0
	Z = fG - a0
	m.G0 = Z
	c4 = Z + 16
	Fn29839(m, fF, c4)
	a = m.M
	Fn29877(m, c+a0, Z)
	a = m.M
	fH = Fn29840(m, c4, Z)
	a = m.M
	m.G0 = Z + a0
	if fH != 0 {
		db = c0
		goto o
	}
n:
	fI = Fn30044(m, l0)
	a = m.M
	if base.B2i32(fI == 2) == 0 {
		goto Q
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a1 = 32
	fK = m.G0
	aa = fK - a1
	m.G0 = aa
	c5 = aa + 16
	Fn29839(m, fJ, c5)
	a = m.M
	Fn29877(m, c+a1, aa)
	a = m.M
	fL = Fn29840(m, c5, aa)
	a = m.M
	m.G0 = aa + a1
	if fL != 0 {
		da = c0
		goto R
	}
Q:
	c6 = c + 184
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 80, 1))))
	if fM != 1 {
		goto p
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	fO = *I(p.Add(a, v(u(c7))+56))
	if fN != fO {
		goto p
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a2 = 32
	fQ = m.G0
	ab = fQ - a2
	m.G0 = ab
	c8 = ab + 16
	Fn29839(m, fP, c8)
	a = m.M
	Fn29877(m, c+a2, ab)
	a = m.M
	fR = Fn29840(m, c8, ab)
	a = m.M
	m.G0 = ab + a2
	if fR != 0 {
		db = c6
		goto o
	}
p:
	fS = Fn30044(m, l1)
	a = m.M
	if base.B2i32(fS == 2) == 0 {
		goto q
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a3 = 32
	fU = m.G0
	ac = fU - a3
	m.G0 = ac
	c9 = ac + 16
	Fn29839(m, fT, c9)
	a = m.M
	Fn29877(m, c+a3, ac)
	a = m.M
	fV = Fn29840(m, c9, ac)
	a = m.M
	m.G0 = ac + a3
	if fV == 0 {
		goto q
	}
	da = c6
R:
	dc = da
	dd = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4))) = dd
q:
	fW = Fn30000(m, l5, c+32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	g = l5
	goto b
H:
	fA = Fn30011(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	g = l5
	goto b
J:
	e3 = Fn30011(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		g = l5
		goto b
	}
	co = 1
	*B(p.Add(a, v(u(c))+188)) = b(co)
	*B(p.Add(a, v(u(c))+124)) = b(co)
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if e5 != 0 {
		goto T
	}
	K = e + 8
	L = e + 56
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if e6 != 0 {
		goto U
	}
	n = c + 32
	cp = 0
	cq = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cr = L + cq<<4
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 8)))
	*J(p.Add(a, u(n))) = ge
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(cr+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gf
	cs = 56
	N = L + cq*cs
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = gg
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(N+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gh
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(N+cs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gi
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = gj
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(N+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gk
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(N+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gl
	ct = Fn30019(m, l0)
	a = m.M
	cu = Fn30019(m, l1)
	a = m.M
	cv = ct | cu
	if cv != 0 {
		w = cp
		goto V
	}
	e7 = Fn30008(m, K)
	a = m.M
	w = e7
V:
	if ct != 0 {
		x = cp
		goto W
	}
	e8 = Fn30031(m, K)
	a = m.M
	x = e8
W:
	if cu == 0 {
		goto X
	}
	cw = 0
	ar = base.B2i32(x == cw)
	as = cw
f:
	if w != 0 {
		goto r
	}
	if ar == 0 {
		goto r
	}
	cA = 4
	*I(p.Add(a, v(u(n))+96)) = cA
	*I(p.Add(a, v(u(n))+32)) = cA
g:
	cF = 4
	fd = *I(p.Add(a, v(u(c))+128))
	if fd == cF {
		goto Y
	}
	cG = 1
Z:
	fe = *I(p.Add(a, v(u(c))+64))
	if fe == 4 {
		goto aa
	}
	cH = 1
ab:
	aV = 3
	cW = cH
ac:
	*I(p.Add(a, v(u(c))+16)) = aV
	E = c + 32
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	switch cX + -2 {
	case 0:
		goto ad
	case 1:
		aW = 2
		goto s
	default:
		aX = cX
	}
ae:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	switch cY + -2 {
	case 0:
		goto af
	case 1:
		aY = 2
		goto t
	default:
		aZ = cY
	}
ag:
	if u(aX+-1) < 2 {
		goto ah
	}
	if 1 < u(aZ+-1) {
		goto ai
	}
ah:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(E))+16)) = fm
ai:
	cZ = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 156, 1))) = b(base.B2i32(aZ != cZ))
	*B(p.Add(a, v(u(E))+92)) = b(base.B2i32(aX != cZ))
	fn = Fn32773(m, c+32, e, aV, cW, l5)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		g = l5
		goto b
	}
	fp = Fn30000(m, l5, c+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	g = l5
	goto b
K:
	eN = Fn30011(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		g = l5
		goto b
	}
	b2 = 1
	*B(p.Add(a, v(u(c))+188)) = b(b2)
	*B(p.Add(a, v(u(c))+124)) = b(b2)
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if eP != 0 {
		g = l5
		goto b
	}
	l = c + 32
	aL = 56
	aM = e + aL
	ak = e + 8
	b3 = 0
	b4 = Fn30040(m, aM)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	b5 = aM + b4<<4
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8)))
	*J(p.Add(a, u(l))) = f6
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(b5+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f7
	H = aM + b4*aL
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = f8
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(H+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f9
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(H+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ga
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = gb
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(H+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gc
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(H+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gd
	b6 = Fn30019(m, l0)
	a = m.M
	b7 = Fn30019(m, l1)
	a = m.M
	b8 = b6 | b7
	if b8 != 0 {
		s = b3
		goto aj
	}
	eQ = Fn30008(m, ak)
	a = m.M
	s = eQ
aj:
	if b6 != 0 {
		t = b3
		goto ak
	}
	eR = Fn30031(m, ak)
	a = m.M
	t = eR
ak:
	if b7 == 0 {
		goto al
	}
	b9 = 0
	an = base.B2i32(t == b9)
	ao = b9
h:
	if s != 0 {
		goto u
	}
	if an == 0 {
		goto u
	}
	cd = 4
	*I(p.Add(a, v(u(l))+96)) = cd
	*I(p.Add(a, v(u(l))+32)) = cd
i:
	eW = *I(p.Add(a, v(u(c))+64))
	eX = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+16)) = 3
	C = c + 32
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	switch ci + -2 {
	case 0:
		goto am
	case 1:
		aN = 2
		goto v
	default:
		aO = ci
	}
an:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	switch cj + -2 {
	case 0:
		goto ao
	case 1:
		aP = 2
		goto w
	default:
		aQ = cj
	}
ap:
	if u(aO+-1) < 2 {
		goto aq
	}
	if 1 < u(aQ+-1) {
		goto ar
	}
aq:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(C))+16)) = eY
ar:
	ck = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 156, 1))) = b(base.B2i32(aQ != ck))
	*B(p.Add(a, v(u(C))+92)) = b(base.B2i32(aO != ck))
	cl = 4
	if eX == cl {
		goto as
	}
	cm = 1
at:
	if eW == 4 {
		goto au
	}
	cn = 1
av:
	eZ = Fn32773(m, c+32, e, 3, cn, l5)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		g = l5
		goto b
	}
	e1 = Fn30000(m, l5, c+32)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	g = l5
	goto b
N:
	dX = Fn29997(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		g = l5
		goto b
	}
	f = e + 8
	Fn30002(m, l0, l1, c+32, e+56, A, f, l3)
	a = m.M
	ai = c + 128
	aI = c + 64
	aj = *I(p.Add(a, v(u(c))+128))
	bJ = *I(p.Add(a, v(u(c))+64))
	if bJ != 3 {
		goto aw
	}
	bK = Fn30003(m, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if aj != 3 {
		goto ax
	}
	if bK == 0 {
		goto x
	}
	d0 = Fn30004(m, e)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto x
	}
	bL = 1
	*I(p.Add(a, v(u(c))+128)) = bL
	*I(p.Add(a, v(u(c))+64)) = bL
c:
	aJ = c + 48
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bW != 3 {
		goto y
	}
	if bV != 3 {
		goto y
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eE == 3 {
		goto ay
	}
	bX = 5
az:
	aK = 4
	b1 = bX
aA:
	*I(p.Add(a, u(aI))) = aK
	*I(p.Add(a, u(aJ))) = b1
	*I(p.Add(a, u(ai))) = aK
aB:
	eJ = Fn32771(m, c+32, e, l5)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		g = l5
		goto b
	}
	eL = Fn30000(m, l5, c+32)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	g = l5
	goto b
L:
	ah = c + 32
	aG = e + 56
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4))) = bF
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	*J(p.Add(a, u(ah))) = fZ
	de = 104
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+de)), 0, 8))) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+de)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f3
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = f4
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 120, 8))) = f5
	bG = c + 64
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aH = 1
	bI = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH != aH)<<(uint(bI)%32))), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH == aH)<<(uint(bI)%32))), 0, 4))) = bF
	dT = *I(p.Add(a, v(u(c))+64))
	if dT != 2 {
		goto aC
	}
	*I(p.Add(a, v(u(c))+64)) = 1
aC:
	dU = *I(p.Add(a, v(u(c))+128))
	if dU != 2 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+128)) = 1
aD:
	dV = Fn30000(m, l5, c+32)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	g = l5
	goto b
M:
	dp = Fn29997(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		g = l5
		goto b
	}
	a4 = e + 56
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if dr != 1 {
		goto aE
	}
	h = c + 32
	F = e + 8
	Fn30026(m, h, 4, a4, A)
	a = m.M
	ds = Fn30019(m, l0)
	a = m.M
	ad = Fn30019(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if ad == 0 {
		goto aF
	}
	P = 0
	if q == P {
		aw = P
		goto z
	}
	Q = P
	y = P
	R = P
aG:
	if y != 1 {
		goto A
	}
	if Q&q != -1 {
		goto A
	}
	a8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = a8
	*I(p.Add(a, v(u(h))+32)) = a8
	dv = 1
	*B(p.Add(a, v(u(h))+20)) = b(dv)
d:
	dI = *I(p.Add(a, v(u(c))+64))
	if dI != 3 {
		goto aH
	}
	dJ = 1
	*B(p.Add(a, v(u(c))+188)) = b(dJ)
aH:
	aD = c + 64
	ag = c + 128
	dK = *I(p.Add(a, v(u(c))+128))
	if dK != 3 {
		goto aI
	}
	dL = 1
	*B(p.Add(a, v(u(c))+124)) = b(dL)
aI:
	aE = c + 48
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if bz != 3 {
		goto B
	}
	if by != 3 {
		goto B
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dM == 3 {
		goto aJ
	}
	bA = 5
aK:
	aF = 4
	bE = bA
aL:
	*I(p.Add(a, u(aD))) = aF
	*I(p.Add(a, u(aE))) = bE
	*I(p.Add(a, u(ag))) = aF
aM:
	dR = Fn30000(m, l5, c+32)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g = l5
	goto b
aE:
	bk = 32
	k = c + bk
	G = e + bk
	Fn30026(m, k, 4, a4, A)
	a = m.M
	dA = Fn30019(m, l1)
	a = m.M
	af = Fn30019(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if af == 0 {
		goto aN
	}
	T = 0
	if r == T {
		aA = T
		goto C
	}
	U = T
	z = T
	V = T
aO:
	if z != 1 {
		goto D
	}
	if U&r != -1 {
		goto D
	}
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bo
	*I(p.Add(a, v(u(k))+32)) = bo
	dD = 1
	*B(p.Add(a, v(u(k))+20)) = b(dD)
e:
	goto d
aP:
	dt = Fn30007(m, F)
	a = m.M
	du = Fn30027(m, F)
	a = m.M
	Q = av
	y = dt
	R = du
	goto aG
z:
	a5 = c + 64
	a6 = -1
	a7 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw == a6)<<(uint(a7)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw != a6)<<(uint(a7)%32))), 0, 4))) = 1
	goto d
aF:
	av = Fn30005(m, F)
	a = m.M
	if q != 0-av {
		goto aP
	}
	aw = av
	goto z
A:
	if y != -1 {
		goto j
	}
	if q != 1 {
		goto j
	}
	if Q != 1 {
		goto j
	}
	ax = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = ax
	*B(p.Add(a, v(u(h))+20)) = b(ax)
	a9 = 3
	if R != -1 {
		goto aQ
	}
	ba = ax
aR:
	if ad != 0 {
		goto aS
	}
	bb = ba
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bb
	goto d
j:
	dw = base.B2i32(q != y)
	if q != y {
		goto E
	}
	if q != Q {
		goto E
	}
	bc = 1
	bd = base.B2i32(y == bc) ^ (ad | base.B2i32(R != 0))
	ae = bd ^ bc
	if ds|ad != 0 {
		S = ae
		goto k
	}
	if R*q != -1 {
		S = ae
		goto k
	}
	dx = Fn30028(m, F)
	a = m.M
	dy = Fn30029(m, F)
	a = m.M
	if dx*dy != 1 {
		S = ae
		goto k
	}
	dz = Fn30030(m, F)
	a = m.M
	if dz*R == -1 {
		goto aU
	}
	be = ae
aV:
	S = be
k:
	bf = c + 64
	bg = 6
	ay = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+S<<(uint(bg)%32))), 0, 4))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(ay)
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+(S^ay)<<(uint(bg)%32))), 0, 4))) = 2
	goto d
aQ:
	ba = a9
	goto aR
aS:
	bb = a9
	goto aT
E:
	if Q != 0 {
		goto aW
	}
	if q != y {
		goto aX
	}
	bh = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bh
	*I(p.Add(a, v(u(h))+32)) = bh
	goto d
aU:
	be = bd
	goto aV
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bi = 1
	if y == bi {
		goto aY
	}
	bj = bi
aZ:
	*I(p.Add(a, v(u(h))+32)) = bj
	goto d
aY:
	bj = 2
	goto aZ
a0:
	dB = Fn30007(m, G)
	a = m.M
	dC = Fn30027(m, G)
	a = m.M
	U = az
	z = dB
	V = dC
	goto aO
C:
	bl = c + 64
	bm = -1
	bn = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA != bm)<<(uint(bn)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA == bm)<<(uint(bn)%32))), 0, 4))) = 1
	goto e
aN:
	az = Fn30005(m, G)
	a = m.M
	if r != 0-az {
		goto a0
	}
	aA = az
	goto C
D:
	if z != -1 {
		goto l
	}
	if r != 1 {
		goto l
	}
	if U != 1 {
		goto l
	}
	aB = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aB
	*B(p.Add(a, v(u(k))+20)) = b(aB)
	bp = 3
	if V != -1 {
		goto a1
	}
	bq = aB
a2:
	if af != 0 {
		goto a3
	}
	br = bq
a4:
	*I(p.Add(a, v(u(k))+32)) = br
	goto e
l:
	dE = base.B2i32(r != z)
	if r != z {
		goto F
	}
	if r != U {
		goto F
	}
	W = base.B2i32(z == 1) ^ (af | base.B2i32(V != 0))
	if dA|af != 0 {
		X = W
		goto m
	}
	if V*r != -1 {
		X = W
		goto m
	}
	dF = Fn30028(m, G)
	a = m.M
	dG = Fn30029(m, G)
	a = m.M
	if dF*dG != 1 {
		X = W
		goto m
	}
	dH = Fn30030(m, G)
	a = m.M
	if dH*V == -1 {
		goto a5
	}
	bs = W
a6:
	X = bs
m:
	bt = c + 64
	bu = 6
	aC = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+X<<(uint(bu)%32))), 0, 4))) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aC)
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+(X^aC)<<(uint(bu)%32))), 0, 4))) = 2
	goto e
a1:
	bq = bp
	goto a2
a3:
	br = bp
	goto a4
F:
	if U != 0 {
		goto a7
	}
	if r != z {
		goto a8
	}
	bv = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bv
	*I(p.Add(a, v(u(k))+32)) = bv
	goto e
a5:
	bs = W ^ 1
	goto a6
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bw = 1
	if z == bw {
		goto a9
	}
	bx = bw
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bx
	goto e
a9:
	bx = 2
	goto ba
B:
	bB = bz + -2
	if 2 < u(bB) {
		bC = by
		goto bb
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 10842596, 4)))
	*I(p.Add(a, u(aD))) = dN
	dO = *I(p.Add(a, u(ag)))
	bC = dO
bb:
	bD = bC + -2
	if 2 < u(bD) {
		goto bc
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bD<<2)), 10842596, 4)))
	*I(p.Add(a, u(ag))) = dP
bc:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dQ != 8 {
		goto aM
	}
	aF = 1
	bE = 4
	goto aL
aJ:
	bA = 6
	goto aK
aw:
	if aj != 3 {
		goto bd
	}
	d8 = Fn30004(m, e)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto be
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 12, 4)))
	ec = Fn30035(m, f)
	a = m.M
	ed = Fn30039(m, f, ea, eb, ec)
	a = m.M
	if ed != 0 {
		goto bf
	}
	ee = 1
	*B(p.Add(a, v(u(c))+188)) = b(ee)
	goto c
ax:
	if bK == 0 {
		goto bg
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	d4 = Fn30038(m, f)
	a = m.M
	d5 = Fn30039(m, f, d2, d3, d4)
	a = m.M
	if d5 != 0 {
		goto bh
	}
	d6 = 1
	*B(p.Add(a, v(u(c))+124)) = b(d6)
	goto c
x:
	bM = 1
	*B(p.Add(a, v(u(c))+188)) = b(bM)
	*B(p.Add(a, v(u(c))+124)) = b(bM)
	goto c
bg:
	d7 = 1
	*B(p.Add(a, v(u(c))+188)) = b(d7)
	goto c
bh:
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
bd:
	switch bJ {
	case 0:
		goto bi
	default:
		goto c
	case 4:
		goto bj
	}
be:
	ef = 1
	*B(p.Add(a, v(u(c))+124)) = b(ef)
	goto c
bf:
	*I(p.Add(a, v(u(c))+128)) = 1
	goto c
bi:
	if aj != 0 {
		goto c
	}
	bS = Fn30003(m, e)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bT = Fn30004(m, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if bS != 0 {
		goto bk
	}
	if bT == 0 {
		goto c
	}
bk:
	bU = 1
	*I(p.Add(a, v(u(c))+128)) = bU
	*I(p.Add(a, v(u(c))+64)) = bU
	es = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 12, 4)))
	eu = Fn30038(m, f)
	a = m.M
	ev = Fn30035(m, f)
	a = m.M
	ew = Fn30039(m, f, et, eu, ev)
	a = m.M
	if ew != 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+64)) = 4
	if bS == 0 {
		goto G
	}
	ex = 1
	*B(p.Add(a, v(u(c))+124)) = b(ex)
G:
	ey = *I(p.Add(a, v(u(f))+16))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 12, 4)))
	eA = Fn30035(m, f)
	a = m.M
	eB = Fn30038(m, f)
	a = m.M
	eC = Fn30039(m, f, ez, eA, eB)
	a = m.M
	if eC != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 4
	if bT == 0 {
		goto c
	}
	eD = 1
	*B(p.Add(a, v(u(c))+188)) = b(eD)
	goto c
bj:
	if aj != 4 {
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4)))
	ei = Fn30035(m, f)
	a = m.M
	ej = Fn30039(m, f, eg, eh, ei)
	a = m.M
	bQ = *I(p.Add(a, v(u(f))+20))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	em = Fn30038(m, f)
	a = m.M
	en = Fn30039(m, f, ek, el, em)
	a = m.M
	if ej != 0-en {
		goto c
	}
	eo = Fn30003(m, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto c
	}
	bR = 1
	*I(p.Add(a, v(u(c))+128)) = bR
	*I(p.Add(a, v(u(c))+64)) = bR
	goto c
y:
	bY = bW + -2
	if 2 < u(bY) {
		bZ = bV
		goto bl
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bY<<2)), 10842596, 4)))
	*I(p.Add(a, u(aI))) = eF
	eG = *I(p.Add(a, u(ai)))
	bZ = eG
bl:
	b0 = bZ + -2
	if 2 < u(b0) {
		goto bm
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(b0<<2)), 10842596, 4)))
	*I(p.Add(a, u(ai))) = eH
bm:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eI != 8 {
		goto aB
	}
	aK = 1
	b1 = 4
	goto aA
ay:
	bX = 6
	goto az
al:
	al = Fn30005(m, ak)
	a = m.M
	ca = base.B2i32(t == al)
	if t != al {
		an = ca
		ao = al
		goto h
	}
	if b8^1 == 0 {
		an = ca
		ao = al
		goto h
	}
	eS = Fn30009(m, ak)
	a = m.M
	if eS*s != -1 {
		an = 1
		ao = t
		goto h
	}
	am = 1
	eT = base.B2i32(s == am)
	if s == am {
		goto bn
	}
	cb = am
bo:
	*I(p.Add(a, v(u(l))+96)) = cb
	if s == am {
		goto bp
	}
	cc = 2
bq:
	*I(p.Add(a, v(u(l))+32)) = cc
	goto i
bn:
	cb = 2
	goto bo
bp:
	cc = 1
	goto bq
u:
	if ao*t == -1 {
		goto br
	}
	eU = base.B2i32(s == -1)
	if s == -1 {
		goto bs
	}
	ce = 2
bt:
	*I(p.Add(a, v(u(l))+96)) = ce
	if s == -1 {
		goto bu
	}
	cf = 1
bv:
	*I(p.Add(a, v(u(l))+32)) = cf
	goto i
br:
	eV = base.B2i32(t == -1)
	if t == -1 {
		goto bw
	}
	cg = 2
bx:
	*I(p.Add(a, v(u(l))+96)) = cg
	if t == -1 {
		goto by
	}
	ch = 1
bz:
	*I(p.Add(a, v(u(l))+32)) = ch
	goto i
bs:
	ce = 1
	goto bt
bu:
	cf = 2
	goto bv
bw:
	cg = 1
	goto bx
by:
	ch = 2
	goto bz
v:
	*I(p.Add(a, v(u(C))+32)) = aN
	aO = aN
	goto an
am:
	aN = 1
	goto v
w:
	*I(p.Add(a, v(u(C))+96)) = aP
	aQ = aP
	goto ap
ao:
	aP = 1
	goto w
as:
	cm = cl
	goto at
au:
	cn = cm
	goto av
T:
	fr = Fn32774(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn32775(m, l0, l1, c+32, c+460, e, e+8, 4)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *I(p.Add(a, v(u(c))+460))
	g = fu
	goto b
U:
	o = c + 32
	cI = 0
	cJ = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	cK = L + cJ<<4
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 8)))
	*J(p.Add(a, u(o))) = gm
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(cK+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gn
	cL = 56
	O = L + cJ*cL
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(O+cL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(O+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gq
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(O+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gs
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = gt
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(O+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gu
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	cN = Fn30019(m, l0)
	a = m.M
	cO = Fn30019(m, l1)
	a = m.M
	if cN != 0 {
		aR = cI
		goto bA
	}
	ff = Fn30031(m, K)
	a = m.M
	aR = ff
bA:
	if cO != 0 {
		aS = cI
		goto bB
	}
	fg = Fn30007(m, K)
	a = m.M
	aS = fg
bB:
	cP = 1
	if cM == cP {
		goto bC
	}
	cQ = aS
bD:
	Y = cQ * cM
	fh = base.B2i32(Y == 1)
	if Y == 1 {
		goto bE
	}
	cR = cP
bF:
	if Y != 0 {
		goto bG
	}
	cS = 4
bH:
	*I(p.Add(a, v(u(o))+96)) = cS
	if Y == 1 {
		goto bI
	}
	cT = 2
bJ:
	if Y != 0 {
		goto bK
	}
	cU = 4
bL:
	*I(p.Add(a, v(u(o))+32)) = cU
	if cN|base.B2i32(aR != 0) != 0 {
		goto bM
	}
	fi = Fn30041(m, l0)
	a = m.M
	aT = fi
bN:
	df = *D(p.Add(a, u(o)))
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 8)))
	dg = base.F64_sub(df, gE)
	dh = *D(p.Add(a, v(u(o))+8))
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 8)))
	di = base.F64_sub(dh, gF)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(dg, dg), base.F64_mul(di, di))
	if cO|base.B2i32(aS != 0) != 0 {
		goto bO
	}
	fk = Fn30041(m, l1)
	a = m.M
	gG = *D(p.Add(a, v(u(o))+8))
	gH = *D(p.Add(a, u(o)))
	aU = fk
	dj = gH
	dk = gG
bP:
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	dl = base.F64_sub(dj, gI)
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 8)))
	dm = base.F64_sub(dk, gJ)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(dl, dl), base.F64_mul(dm, dm))
	cV = 4
	aV = cV
	cW = cV
	goto ac
X:
	ap = Fn30005(m, K)
	a = m.M
	cx = base.B2i32(x == ap)
	if x != ap {
		ar = cx
		as = ap
		goto f
	}
	if cv^1 == 0 {
		ar = cx
		as = ap
		goto f
	}
	e9 = Fn30009(m, K)
	a = m.M
	if e9*w != -1 {
		ar = 1
		as = x
		goto f
	}
	aq = 1
	fa = base.B2i32(w == aq)
	if w == aq {
		goto bQ
	}
	cy = aq
bR:
	*I(p.Add(a, v(u(n))+96)) = cy
	if w == aq {
		goto bS
	}
	cz = 2
bT:
	*I(p.Add(a, v(u(n))+32)) = cz
	goto g
bQ:
	cy = 2
	goto bR
bS:
	cz = 1
	goto bT
r:
	if as*x == -1 {
		goto bU
	}
	fb = base.B2i32(w == -1)
	if w == -1 {
		goto bV
	}
	cB = 2
bW:
	*I(p.Add(a, v(u(n))+96)) = cB
	if w == -1 {
		goto bX
	}
	cC = 1
bY:
	*I(p.Add(a, v(u(n))+32)) = cC
	goto g
bU:
	fc = base.B2i32(x == -1)
	if x == -1 {
		goto bZ
	}
	cD = 2
b0:
	*I(p.Add(a, v(u(n))+96)) = cD
	if x == -1 {
		goto b1
	}
	cE = 1
b2:
	*I(p.Add(a, v(u(n))+32)) = cE
	goto g
bV:
	cB = 1
	goto bW
bX:
	cC = 2
	goto bY
bZ:
	cD = 1
	goto b0
b1:
	cE = 2
	goto b2
Y:
	cG = cF
	goto Z
aa:
	cH = cG
	goto ab
bC:
	cQ = aR
	goto bD
bE:
	cR = 2
	goto bF
bG:
	cS = cR
	goto bH
bI:
	cT = 1
	goto bJ
bK:
	cU = cT
	goto bL
bM:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aT = fj
	goto bN
bO:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aU = fl
	dj = df
	dk = dh
	goto bP
s:
	*I(p.Add(a, v(u(E))+32)) = aW
	aX = aW
	goto ae
ad:
	aW = 1
	goto s
t:
	*I(p.Add(a, v(u(E))+96)) = aY
	aZ = aY
	goto ag
af:
	aY = 1
	goto t
P:
	fx = i(m.ExcTag)
	gv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 10840972
	fy = Fn7946(m, at+4)
	a = m.M
	fz = Fn8959(m, at)
	a = m.M
	{
		m.ExcTag = u(fx)
		m.ExcVals[0] = v(gv)
		m.ExcPending = 1
	}
	goto a
o:
	dc = db
	dd = 1
	goto S
}
func Fn33065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dn, c, e, do, au, A, dp, dq, a4, dr, h, F, ds, ad, q, P i
	var av, aw, a5, a6, a7, dt, du, Q, y, R, a8, dv, ax, a9, ba, bb i
	var dw, bc, bd, ae, dx, dy, dz, be, S, bf, bg, ay, bh, bi, bj, bk i
	var k, G, dA, af, r, T, az, aA, bl, bm, bn, dB, dC, U, z, V i
	var bo, dD, aB, bp, bq, br, dE, W, dF, dG, dH, bs, X, bt, bu, aC i
	var bv, bw, bx, dI, dJ, aD, ag, dK, dL, aE, by, bz, dM, bA, bB, dN i
	var dO, bC, bD, dP, dQ, aF, bE, dR, dS, ah, aG, bF, bG, bH, aH, bI i
	var dT, dU, dV, dW, dX, dY, f, ai, aI, aj, bJ, bK, dZ, d0, d1, bL i
	var bM, bN, d2, d3, d4, d5, d6, d7, d8, d9, bO, ea, eb, ec, ed, ee i
	var ef, bP, eg, eh, ei, ej, bQ, ek, el, em, en, eo, ep, bR, bS, eq i
	var bT, er, bU, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aJ i
	var bV, bW, eE, bX, bY, eF, eG, bZ, b0, eH, eI, aK, b1, eJ, eK, eL i
	var eM, eN, eO, b2, eP, l, aL, aM, ak, b3, b4, b5, H, b6, b7, b8 i
	var eQ, s, eR, t, b9, al, ca, eS, am, eT, cb, cc, an, ao, cd, eU i
	var ce, cf, eV, cg, ch, eW, eX, C, ci, aN, aO, cj, aP, aQ, eY, ck i
	var cl, cm, cn, eZ, e0, e1, e2, e3, e4, co, e5, K, L, e6, n, cp i
	var cq, cr, cs, N, ct, cu, cv, e7, w, e8, x, cw, ap, cx, e9, aq i
	var fa, cy, cz, ar, as, cA, fb, cB, cC, fc, cD, cE, cF, fd, cG, fe i
	var cH, o, cI, cJ, cK, cL, O, cM, cN, cO, ff, aR, fg, aS, cP, cQ i
	var Y, fh, cR, cS, cT, cU, fi, fj, aT, fk, fl, aU, cV, aV, cW, E i
	var cX, aW, aX, cY, aY, aZ, fm, cZ, fn, fo, fp, fq, fr, fs, ft, fu i
	var at, fv, fw, fx, fy, fz, fA, fB, c0, c1, c2, c3, fC, fD, fE, fF i
	var a0, fG, Z, c4, fH, fI, fJ, a1, fK, aa, c5, fL, c6, c7, fM, fN i
	var fO, fP, a2, fQ, ab, c8, fR, fS, fT, a3, fU, ac, c9, fV, da, db i
	var dc, dd, fW, fX, g, de i
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd j
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu j
	var gv, gw, gx, gy, gz, gA, gB, gC, gD j
	var df, gE, dg, dh, gF, di, gG, gH, dj, dk, gI, dl, gJ, dm d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dE, dR, dV, eL, eT, eU, eV, e1, fa, fb, fc, fh, fp, fr, fy
	_, _, _ = fz, fA, fW
	dn = m.G0
	c = dn - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l5
	e = Fn29996(m, c+192, l0, l1, l3, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	base.MemoryCopy(m, c+32, l2, i(160))
	A = e + 208
	switch au + -97 {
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
	if au == 48 {
		goto O
	}
I:
	at = Fn29535(m, c+16, base.I32_extend8_s(au))
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841994
	*I(p.Add(a, v(u(c))+4)) = 712813
	*I(p.Add(a, u(c))) = 245071
	Fn29536(m, at, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 464
	return g
O:
	c0 = c + 120
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gw
	c1 = 104
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(e+c1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+c1)), 0, 8))) = gy
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gA
	*I(p.Add(a, v(u(c))+48)) = 0
	c2 = 4
	*I(p.Add(a, v(u(c))+128)) = c2
	*I(p.Add(a, v(u(c))+64)) = c2
	gB = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(c))+32)) = gB
	gC = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+88)) = gC
	gD = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, v(u(c))+152)) = gD
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 80, 1))))
	if fC != 1 {
		goto n
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fE = *I(p.Add(a, v(u(c3))+56))
	if fD != fE {
		goto n
	}
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = 32
	fG = m.G0
	Z = fG - a0
	m.G0 = Z
	c4 = Z + 16
	Fn29839(m, fF, c4)
	a = m.M
	Fn29877(m, c+a0, Z)
	a = m.M
	fH = Fn29840(m, c4, Z)
	a = m.M
	m.G0 = Z + a0
	if fH != 0 {
		db = c0
		goto o
	}
n:
	fI = Fn30044(m, l0)
	a = m.M
	if base.B2i32(fI == 2) == 0 {
		goto Q
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a1 = 32
	fK = m.G0
	aa = fK - a1
	m.G0 = aa
	c5 = aa + 16
	Fn29839(m, fJ, c5)
	a = m.M
	Fn29877(m, c+a1, aa)
	a = m.M
	fL = Fn29840(m, c5, aa)
	a = m.M
	m.G0 = aa + a1
	if fL != 0 {
		da = c0
		goto R
	}
Q:
	c6 = c + 184
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 80, 1))))
	if fM != 1 {
		goto p
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	fO = *I(p.Add(a, v(u(c7))+56))
	if fN != fO {
		goto p
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a2 = 32
	fQ = m.G0
	ab = fQ - a2
	m.G0 = ab
	c8 = ab + 16
	Fn29839(m, fP, c8)
	a = m.M
	Fn29877(m, c+a2, ab)
	a = m.M
	fR = Fn29840(m, c8, ab)
	a = m.M
	m.G0 = ab + a2
	if fR != 0 {
		db = c6
		goto o
	}
p:
	fS = Fn30044(m, l1)
	a = m.M
	if base.B2i32(fS == 2) == 0 {
		goto q
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a3 = 32
	fU = m.G0
	ac = fU - a3
	m.G0 = ac
	c9 = ac + 16
	Fn29839(m, fT, c9)
	a = m.M
	Fn29877(m, c+a3, ac)
	a = m.M
	fV = Fn29840(m, c9, ac)
	a = m.M
	m.G0 = ac + a3
	if fV == 0 {
		goto q
	}
	da = c6
R:
	dc = da
	dd = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4))) = dd
q:
	fW = Fn30000(m, l5, c+32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	g = l5
	goto b
H:
	fA = Fn30011(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	g = l5
	goto b
J:
	e3 = Fn30011(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		g = l5
		goto b
	}
	co = 1
	*B(p.Add(a, v(u(c))+188)) = b(co)
	*B(p.Add(a, v(u(c))+124)) = b(co)
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if e5 != 0 {
		goto T
	}
	K = e + 8
	L = e + 56
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if e6 != 0 {
		goto U
	}
	n = c + 32
	cp = 0
	cq = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cr = L + cq<<4
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 8)))
	*J(p.Add(a, u(n))) = ge
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(cr+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gf
	cs = 56
	N = L + cq*cs
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = gg
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(N+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gh
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(N+cs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gi
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = gj
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(N+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gk
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(N+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gl
	ct = Fn30019(m, l0)
	a = m.M
	cu = Fn30019(m, l1)
	a = m.M
	cv = ct | cu
	if cv != 0 {
		w = cp
		goto V
	}
	e7 = Fn30008(m, K)
	a = m.M
	w = e7
V:
	if ct != 0 {
		x = cp
		goto W
	}
	e8 = Fn30031(m, K)
	a = m.M
	x = e8
W:
	if cu == 0 {
		goto X
	}
	cw = 0
	ar = base.B2i32(x == cw)
	as = cw
f:
	if w != 0 {
		goto r
	}
	if ar == 0 {
		goto r
	}
	cA = 4
	*I(p.Add(a, v(u(n))+96)) = cA
	*I(p.Add(a, v(u(n))+32)) = cA
g:
	cF = 4
	fd = *I(p.Add(a, v(u(c))+128))
	if fd == cF {
		goto Y
	}
	cG = 1
Z:
	fe = *I(p.Add(a, v(u(c))+64))
	if fe == 4 {
		goto aa
	}
	cH = 1
ab:
	aV = 3
	cW = cH
ac:
	*I(p.Add(a, v(u(c))+16)) = aV
	E = c + 32
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	switch cX + -2 {
	case 0:
		goto ad
	case 1:
		aW = 2
		goto s
	default:
		aX = cX
	}
ae:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	switch cY + -2 {
	case 0:
		goto af
	case 1:
		aY = 2
		goto t
	default:
		aZ = cY
	}
ag:
	if u(aX+-1) < 2 {
		goto ah
	}
	if 1 < u(aZ+-1) {
		goto ai
	}
ah:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(E))+16)) = fm
ai:
	cZ = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 156, 1))) = b(base.B2i32(aZ != cZ))
	*B(p.Add(a, v(u(E))+92)) = b(base.B2i32(aX != cZ))
	fn = Fn33069(m, c+32, e, aV, cW, l5)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		g = l5
		goto b
	}
	fp = Fn30000(m, l5, c+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	g = l5
	goto b
K:
	eN = Fn30011(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		g = l5
		goto b
	}
	b2 = 1
	*B(p.Add(a, v(u(c))+188)) = b(b2)
	*B(p.Add(a, v(u(c))+124)) = b(b2)
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if eP != 0 {
		g = l5
		goto b
	}
	l = c + 32
	aL = 56
	aM = e + aL
	ak = e + 8
	b3 = 0
	b4 = Fn30040(m, aM)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	b5 = aM + b4<<4
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8)))
	*J(p.Add(a, u(l))) = f6
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(b5+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f7
	H = aM + b4*aL
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = f8
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(H+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f9
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(H+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ga
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = gb
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(H+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gc
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(H+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gd
	b6 = Fn30019(m, l0)
	a = m.M
	b7 = Fn30019(m, l1)
	a = m.M
	b8 = b6 | b7
	if b8 != 0 {
		s = b3
		goto aj
	}
	eQ = Fn30008(m, ak)
	a = m.M
	s = eQ
aj:
	if b6 != 0 {
		t = b3
		goto ak
	}
	eR = Fn30031(m, ak)
	a = m.M
	t = eR
ak:
	if b7 == 0 {
		goto al
	}
	b9 = 0
	an = base.B2i32(t == b9)
	ao = b9
h:
	if s != 0 {
		goto u
	}
	if an == 0 {
		goto u
	}
	cd = 4
	*I(p.Add(a, v(u(l))+96)) = cd
	*I(p.Add(a, v(u(l))+32)) = cd
i:
	eW = *I(p.Add(a, v(u(c))+64))
	eX = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+16)) = 3
	C = c + 32
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	switch ci + -2 {
	case 0:
		goto am
	case 1:
		aN = 2
		goto v
	default:
		aO = ci
	}
an:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	switch cj + -2 {
	case 0:
		goto ao
	case 1:
		aP = 2
		goto w
	default:
		aQ = cj
	}
ap:
	if u(aO+-1) < 2 {
		goto aq
	}
	if 1 < u(aQ+-1) {
		goto ar
	}
aq:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(C))+16)) = eY
ar:
	ck = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 156, 1))) = b(base.B2i32(aQ != ck))
	*B(p.Add(a, v(u(C))+92)) = b(base.B2i32(aO != ck))
	cl = 4
	if eX == cl {
		goto as
	}
	cm = 1
at:
	if eW == 4 {
		goto au
	}
	cn = 1
av:
	eZ = Fn33069(m, c+32, e, 3, cn, l5)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		g = l5
		goto b
	}
	e1 = Fn30000(m, l5, c+32)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	g = l5
	goto b
N:
	dX = Fn29997(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		g = l5
		goto b
	}
	f = e + 8
	Fn30002(m, l0, l1, c+32, e+56, A, f, l3)
	a = m.M
	ai = c + 128
	aI = c + 64
	aj = *I(p.Add(a, v(u(c))+128))
	bJ = *I(p.Add(a, v(u(c))+64))
	if bJ != 3 {
		goto aw
	}
	bK = Fn30003(m, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if aj != 3 {
		goto ax
	}
	if bK == 0 {
		goto x
	}
	d0 = Fn30004(m, e)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto x
	}
	bL = 1
	*I(p.Add(a, v(u(c))+128)) = bL
	*I(p.Add(a, v(u(c))+64)) = bL
c:
	aJ = c + 48
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bW != 3 {
		goto y
	}
	if bV != 3 {
		goto y
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eE == 3 {
		goto ay
	}
	bX = 5
az:
	aK = 4
	b1 = bX
aA:
	*I(p.Add(a, u(aI))) = aK
	*I(p.Add(a, u(aJ))) = b1
	*I(p.Add(a, u(ai))) = aK
aB:
	eJ = Fn33067(m, c+32, e, l5)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		g = l5
		goto b
	}
	eL = Fn30000(m, l5, c+32)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	g = l5
	goto b
L:
	ah = c + 32
	aG = e + 56
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4))) = bF
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	*J(p.Add(a, u(ah))) = fZ
	de = 104
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+de)), 0, 8))) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+de)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f3
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = f4
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 120, 8))) = f5
	bG = c + 64
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aH = 1
	bI = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH != aH)<<(uint(bI)%32))), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH == aH)<<(uint(bI)%32))), 0, 4))) = bF
	dT = *I(p.Add(a, v(u(c))+64))
	if dT != 2 {
		goto aC
	}
	*I(p.Add(a, v(u(c))+64)) = 1
aC:
	dU = *I(p.Add(a, v(u(c))+128))
	if dU != 2 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+128)) = 1
aD:
	dV = Fn30000(m, l5, c+32)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	g = l5
	goto b
M:
	dp = Fn29997(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		g = l5
		goto b
	}
	a4 = e + 56
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if dr != 1 {
		goto aE
	}
	h = c + 32
	F = e + 8
	Fn30026(m, h, 4, a4, A)
	a = m.M
	ds = Fn30019(m, l0)
	a = m.M
	ad = Fn30019(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if ad == 0 {
		goto aF
	}
	P = 0
	if q == P {
		aw = P
		goto z
	}
	Q = P
	y = P
	R = P
aG:
	if y != 1 {
		goto A
	}
	if Q&q != -1 {
		goto A
	}
	a8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = a8
	*I(p.Add(a, v(u(h))+32)) = a8
	dv = 1
	*B(p.Add(a, v(u(h))+20)) = b(dv)
d:
	dI = *I(p.Add(a, v(u(c))+64))
	if dI != 3 {
		goto aH
	}
	dJ = 1
	*B(p.Add(a, v(u(c))+188)) = b(dJ)
aH:
	aD = c + 64
	ag = c + 128
	dK = *I(p.Add(a, v(u(c))+128))
	if dK != 3 {
		goto aI
	}
	dL = 1
	*B(p.Add(a, v(u(c))+124)) = b(dL)
aI:
	aE = c + 48
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if bz != 3 {
		goto B
	}
	if by != 3 {
		goto B
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dM == 3 {
		goto aJ
	}
	bA = 5
aK:
	aF = 4
	bE = bA
aL:
	*I(p.Add(a, u(aD))) = aF
	*I(p.Add(a, u(aE))) = bE
	*I(p.Add(a, u(ag))) = aF
aM:
	dR = Fn30000(m, l5, c+32)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g = l5
	goto b
aE:
	bk = 32
	k = c + bk
	G = e + bk
	Fn30026(m, k, 4, a4, A)
	a = m.M
	dA = Fn30019(m, l1)
	a = m.M
	af = Fn30019(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if af == 0 {
		goto aN
	}
	T = 0
	if r == T {
		aA = T
		goto C
	}
	U = T
	z = T
	V = T
aO:
	if z != 1 {
		goto D
	}
	if U&r != -1 {
		goto D
	}
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bo
	*I(p.Add(a, v(u(k))+32)) = bo
	dD = 1
	*B(p.Add(a, v(u(k))+20)) = b(dD)
e:
	goto d
aP:
	dt = Fn30007(m, F)
	a = m.M
	du = Fn30027(m, F)
	a = m.M
	Q = av
	y = dt
	R = du
	goto aG
z:
	a5 = c + 64
	a6 = -1
	a7 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw == a6)<<(uint(a7)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw != a6)<<(uint(a7)%32))), 0, 4))) = 1
	goto d
aF:
	av = Fn30005(m, F)
	a = m.M
	if q != 0-av {
		goto aP
	}
	aw = av
	goto z
A:
	if y != -1 {
		goto j
	}
	if q != 1 {
		goto j
	}
	if Q != 1 {
		goto j
	}
	ax = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = ax
	*B(p.Add(a, v(u(h))+20)) = b(ax)
	a9 = 3
	if R != -1 {
		goto aQ
	}
	ba = ax
aR:
	if ad != 0 {
		goto aS
	}
	bb = ba
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bb
	goto d
j:
	dw = base.B2i32(q != y)
	if q != y {
		goto E
	}
	if q != Q {
		goto E
	}
	bc = 1
	bd = base.B2i32(y == bc) ^ (ad | base.B2i32(R != 0))
	ae = bd ^ bc
	if ds|ad != 0 {
		S = ae
		goto k
	}
	if R*q != -1 {
		S = ae
		goto k
	}
	dx = Fn30028(m, F)
	a = m.M
	dy = Fn30029(m, F)
	a = m.M
	if dx*dy != 1 {
		S = ae
		goto k
	}
	dz = Fn30030(m, F)
	a = m.M
	if dz*R == -1 {
		goto aU
	}
	be = ae
aV:
	S = be
k:
	bf = c + 64
	bg = 6
	ay = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+S<<(uint(bg)%32))), 0, 4))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(ay)
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+(S^ay)<<(uint(bg)%32))), 0, 4))) = 2
	goto d
aQ:
	ba = a9
	goto aR
aS:
	bb = a9
	goto aT
E:
	if Q != 0 {
		goto aW
	}
	if q != y {
		goto aX
	}
	bh = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bh
	*I(p.Add(a, v(u(h))+32)) = bh
	goto d
aU:
	be = bd
	goto aV
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bi = 1
	if y == bi {
		goto aY
	}
	bj = bi
aZ:
	*I(p.Add(a, v(u(h))+32)) = bj
	goto d
aY:
	bj = 2
	goto aZ
a0:
	dB = Fn30007(m, G)
	a = m.M
	dC = Fn30027(m, G)
	a = m.M
	U = az
	z = dB
	V = dC
	goto aO
C:
	bl = c + 64
	bm = -1
	bn = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA != bm)<<(uint(bn)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA == bm)<<(uint(bn)%32))), 0, 4))) = 1
	goto e
aN:
	az = Fn30005(m, G)
	a = m.M
	if r != 0-az {
		goto a0
	}
	aA = az
	goto C
D:
	if z != -1 {
		goto l
	}
	if r != 1 {
		goto l
	}
	if U != 1 {
		goto l
	}
	aB = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aB
	*B(p.Add(a, v(u(k))+20)) = b(aB)
	bp = 3
	if V != -1 {
		goto a1
	}
	bq = aB
a2:
	if af != 0 {
		goto a3
	}
	br = bq
a4:
	*I(p.Add(a, v(u(k))+32)) = br
	goto e
l:
	dE = base.B2i32(r != z)
	if r != z {
		goto F
	}
	if r != U {
		goto F
	}
	W = base.B2i32(z == 1) ^ (af | base.B2i32(V != 0))
	if dA|af != 0 {
		X = W
		goto m
	}
	if V*r != -1 {
		X = W
		goto m
	}
	dF = Fn30028(m, G)
	a = m.M
	dG = Fn30029(m, G)
	a = m.M
	if dF*dG != 1 {
		X = W
		goto m
	}
	dH = Fn30030(m, G)
	a = m.M
	if dH*V == -1 {
		goto a5
	}
	bs = W
a6:
	X = bs
m:
	bt = c + 64
	bu = 6
	aC = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+X<<(uint(bu)%32))), 0, 4))) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aC)
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+(X^aC)<<(uint(bu)%32))), 0, 4))) = 2
	goto e
a1:
	bq = bp
	goto a2
a3:
	br = bp
	goto a4
F:
	if U != 0 {
		goto a7
	}
	if r != z {
		goto a8
	}
	bv = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bv
	*I(p.Add(a, v(u(k))+32)) = bv
	goto e
a5:
	bs = W ^ 1
	goto a6
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bw = 1
	if z == bw {
		goto a9
	}
	bx = bw
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bx
	goto e
a9:
	bx = 2
	goto ba
B:
	bB = bz + -2
	if 2 < u(bB) {
		bC = by
		goto bb
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 10842596, 4)))
	*I(p.Add(a, u(aD))) = dN
	dO = *I(p.Add(a, u(ag)))
	bC = dO
bb:
	bD = bC + -2
	if 2 < u(bD) {
		goto bc
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bD<<2)), 10842596, 4)))
	*I(p.Add(a, u(ag))) = dP
bc:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dQ != 8 {
		goto aM
	}
	aF = 1
	bE = 4
	goto aL
aJ:
	bA = 6
	goto aK
aw:
	if aj != 3 {
		goto bd
	}
	d8 = Fn30004(m, e)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto be
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 12, 4)))
	ec = Fn30035(m, f)
	a = m.M
	ed = Fn30039(m, f, ea, eb, ec)
	a = m.M
	if ed != 0 {
		goto bf
	}
	ee = 1
	*B(p.Add(a, v(u(c))+188)) = b(ee)
	goto c
ax:
	if bK == 0 {
		goto bg
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	d4 = Fn30038(m, f)
	a = m.M
	d5 = Fn30039(m, f, d2, d3, d4)
	a = m.M
	if d5 != 0 {
		goto bh
	}
	d6 = 1
	*B(p.Add(a, v(u(c))+124)) = b(d6)
	goto c
x:
	bM = 1
	*B(p.Add(a, v(u(c))+188)) = b(bM)
	*B(p.Add(a, v(u(c))+124)) = b(bM)
	goto c
bg:
	d7 = 1
	*B(p.Add(a, v(u(c))+188)) = b(d7)
	goto c
bh:
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
bd:
	switch bJ {
	case 0:
		goto bi
	default:
		goto c
	case 4:
		goto bj
	}
be:
	ef = 1
	*B(p.Add(a, v(u(c))+124)) = b(ef)
	goto c
bf:
	*I(p.Add(a, v(u(c))+128)) = 1
	goto c
bi:
	if aj != 0 {
		goto c
	}
	bS = Fn30003(m, e)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bT = Fn30004(m, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if bS != 0 {
		goto bk
	}
	if bT == 0 {
		goto c
	}
bk:
	bU = 1
	*I(p.Add(a, v(u(c))+128)) = bU
	*I(p.Add(a, v(u(c))+64)) = bU
	es = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 12, 4)))
	eu = Fn30038(m, f)
	a = m.M
	ev = Fn30035(m, f)
	a = m.M
	ew = Fn30039(m, f, et, eu, ev)
	a = m.M
	if ew != 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+64)) = 4
	if bS == 0 {
		goto G
	}
	ex = 1
	*B(p.Add(a, v(u(c))+124)) = b(ex)
G:
	ey = *I(p.Add(a, v(u(f))+16))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 12, 4)))
	eA = Fn30035(m, f)
	a = m.M
	eB = Fn30038(m, f)
	a = m.M
	eC = Fn30039(m, f, ez, eA, eB)
	a = m.M
	if eC != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 4
	if bT == 0 {
		goto c
	}
	eD = 1
	*B(p.Add(a, v(u(c))+188)) = b(eD)
	goto c
bj:
	if aj != 4 {
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4)))
	ei = Fn30035(m, f)
	a = m.M
	ej = Fn30039(m, f, eg, eh, ei)
	a = m.M
	bQ = *I(p.Add(a, v(u(f))+20))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	em = Fn30038(m, f)
	a = m.M
	en = Fn30039(m, f, ek, el, em)
	a = m.M
	if ej != 0-en {
		goto c
	}
	eo = Fn30003(m, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto c
	}
	bR = 1
	*I(p.Add(a, v(u(c))+128)) = bR
	*I(p.Add(a, v(u(c))+64)) = bR
	goto c
y:
	bY = bW + -2
	if 2 < u(bY) {
		bZ = bV
		goto bl
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bY<<2)), 10842596, 4)))
	*I(p.Add(a, u(aI))) = eF
	eG = *I(p.Add(a, u(ai)))
	bZ = eG
bl:
	b0 = bZ + -2
	if 2 < u(b0) {
		goto bm
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(b0<<2)), 10842596, 4)))
	*I(p.Add(a, u(ai))) = eH
bm:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eI != 8 {
		goto aB
	}
	aK = 1
	b1 = 4
	goto aA
ay:
	bX = 6
	goto az
al:
	al = Fn30005(m, ak)
	a = m.M
	ca = base.B2i32(t == al)
	if t != al {
		an = ca
		ao = al
		goto h
	}
	if b8^1 == 0 {
		an = ca
		ao = al
		goto h
	}
	eS = Fn30009(m, ak)
	a = m.M
	if eS*s != -1 {
		an = 1
		ao = t
		goto h
	}
	am = 1
	eT = base.B2i32(s == am)
	if s == am {
		goto bn
	}
	cb = am
bo:
	*I(p.Add(a, v(u(l))+96)) = cb
	if s == am {
		goto bp
	}
	cc = 2
bq:
	*I(p.Add(a, v(u(l))+32)) = cc
	goto i
bn:
	cb = 2
	goto bo
bp:
	cc = 1
	goto bq
u:
	if ao*t == -1 {
		goto br
	}
	eU = base.B2i32(s == -1)
	if s == -1 {
		goto bs
	}
	ce = 2
bt:
	*I(p.Add(a, v(u(l))+96)) = ce
	if s == -1 {
		goto bu
	}
	cf = 1
bv:
	*I(p.Add(a, v(u(l))+32)) = cf
	goto i
br:
	eV = base.B2i32(t == -1)
	if t == -1 {
		goto bw
	}
	cg = 2
bx:
	*I(p.Add(a, v(u(l))+96)) = cg
	if t == -1 {
		goto by
	}
	ch = 1
bz:
	*I(p.Add(a, v(u(l))+32)) = ch
	goto i
bs:
	ce = 1
	goto bt
bu:
	cf = 2
	goto bv
bw:
	cg = 1
	goto bx
by:
	ch = 2
	goto bz
v:
	*I(p.Add(a, v(u(C))+32)) = aN
	aO = aN
	goto an
am:
	aN = 1
	goto v
w:
	*I(p.Add(a, v(u(C))+96)) = aP
	aQ = aP
	goto ap
ao:
	aP = 1
	goto w
as:
	cm = cl
	goto at
au:
	cn = cm
	goto av
T:
	fr = Fn33070(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn33071(m, l0, l1, c+32, c+460, e, e+8, 4)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *I(p.Add(a, v(u(c))+460))
	g = fu
	goto b
U:
	o = c + 32
	cI = 0
	cJ = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	cK = L + cJ<<4
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 8)))
	*J(p.Add(a, u(o))) = gm
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(cK+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gn
	cL = 56
	O = L + cJ*cL
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(O+cL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(O+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gq
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(O+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gs
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = gt
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(O+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gu
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	cN = Fn30019(m, l0)
	a = m.M
	cO = Fn30019(m, l1)
	a = m.M
	if cN != 0 {
		aR = cI
		goto bA
	}
	ff = Fn30031(m, K)
	a = m.M
	aR = ff
bA:
	if cO != 0 {
		aS = cI
		goto bB
	}
	fg = Fn30007(m, K)
	a = m.M
	aS = fg
bB:
	cP = 1
	if cM == cP {
		goto bC
	}
	cQ = aS
bD:
	Y = cQ * cM
	fh = base.B2i32(Y == 1)
	if Y == 1 {
		goto bE
	}
	cR = cP
bF:
	if Y != 0 {
		goto bG
	}
	cS = 4
bH:
	*I(p.Add(a, v(u(o))+96)) = cS
	if Y == 1 {
		goto bI
	}
	cT = 2
bJ:
	if Y != 0 {
		goto bK
	}
	cU = 4
bL:
	*I(p.Add(a, v(u(o))+32)) = cU
	if cN|base.B2i32(aR != 0) != 0 {
		goto bM
	}
	fi = Fn30041(m, l0)
	a = m.M
	aT = fi
bN:
	df = *D(p.Add(a, u(o)))
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 8)))
	dg = base.F64_sub(df, gE)
	dh = *D(p.Add(a, v(u(o))+8))
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 8)))
	di = base.F64_sub(dh, gF)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(dg, dg), base.F64_mul(di, di))
	if cO|base.B2i32(aS != 0) != 0 {
		goto bO
	}
	fk = Fn30041(m, l1)
	a = m.M
	gG = *D(p.Add(a, v(u(o))+8))
	gH = *D(p.Add(a, u(o)))
	aU = fk
	dj = gH
	dk = gG
bP:
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	dl = base.F64_sub(dj, gI)
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 8)))
	dm = base.F64_sub(dk, gJ)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(dl, dl), base.F64_mul(dm, dm))
	cV = 4
	aV = cV
	cW = cV
	goto ac
X:
	ap = Fn30005(m, K)
	a = m.M
	cx = base.B2i32(x == ap)
	if x != ap {
		ar = cx
		as = ap
		goto f
	}
	if cv^1 == 0 {
		ar = cx
		as = ap
		goto f
	}
	e9 = Fn30009(m, K)
	a = m.M
	if e9*w != -1 {
		ar = 1
		as = x
		goto f
	}
	aq = 1
	fa = base.B2i32(w == aq)
	if w == aq {
		goto bQ
	}
	cy = aq
bR:
	*I(p.Add(a, v(u(n))+96)) = cy
	if w == aq {
		goto bS
	}
	cz = 2
bT:
	*I(p.Add(a, v(u(n))+32)) = cz
	goto g
bQ:
	cy = 2
	goto bR
bS:
	cz = 1
	goto bT
r:
	if as*x == -1 {
		goto bU
	}
	fb = base.B2i32(w == -1)
	if w == -1 {
		goto bV
	}
	cB = 2
bW:
	*I(p.Add(a, v(u(n))+96)) = cB
	if w == -1 {
		goto bX
	}
	cC = 1
bY:
	*I(p.Add(a, v(u(n))+32)) = cC
	goto g
bU:
	fc = base.B2i32(x == -1)
	if x == -1 {
		goto bZ
	}
	cD = 2
b0:
	*I(p.Add(a, v(u(n))+96)) = cD
	if x == -1 {
		goto b1
	}
	cE = 1
b2:
	*I(p.Add(a, v(u(n))+32)) = cE
	goto g
bV:
	cB = 1
	goto bW
bX:
	cC = 2
	goto bY
bZ:
	cD = 1
	goto b0
b1:
	cE = 2
	goto b2
Y:
	cG = cF
	goto Z
aa:
	cH = cG
	goto ab
bC:
	cQ = aR
	goto bD
bE:
	cR = 2
	goto bF
bG:
	cS = cR
	goto bH
bI:
	cT = 1
	goto bJ
bK:
	cU = cT
	goto bL
bM:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aT = fj
	goto bN
bO:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aU = fl
	dj = df
	dk = dh
	goto bP
s:
	*I(p.Add(a, v(u(E))+32)) = aW
	aX = aW
	goto ae
ad:
	aW = 1
	goto s
t:
	*I(p.Add(a, v(u(E))+96)) = aY
	aZ = aY
	goto ag
af:
	aY = 1
	goto t
P:
	fx = i(m.ExcTag)
	gv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 10840972
	fy = Fn7946(m, at+4)
	a = m.M
	fz = Fn8959(m, at)
	a = m.M
	{
		m.ExcTag = u(fx)
		m.ExcVals[0] = v(gv)
		m.ExcPending = 1
	}
	goto a
o:
	dc = db
	dd = 1
	goto S
}
func Fn39649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dn, c, e, do, au, A, dp, dq, a4, dr, h, F, ds, ad, q, P i
	var av, aw, a5, a6, a7, dt, du, Q, y, R, a8, dv, ax, a9, ba, bb i
	var dw, bc, bd, ae, dx, dy, dz, be, S, bf, bg, ay, bh, bi, bj, bk i
	var k, G, dA, af, r, T, az, aA, bl, bm, bn, dB, dC, U, z, V i
	var bo, dD, aB, bp, bq, br, dE, W, dF, dG, dH, bs, X, bt, bu, aC i
	var bv, bw, bx, dI, dJ, aD, ag, dK, dL, aE, by, bz, dM, bA, bB, dN i
	var dO, bC, bD, dP, dQ, aF, bE, dR, dS, ah, aG, bF, bG, bH, aH, bI i
	var dT, dU, dV, dW, dX, dY, f, ai, aI, aj, bJ, bK, dZ, d0, d1, bL i
	var bM, bN, d2, d3, d4, d5, d6, d7, d8, d9, bO, ea, eb, ec, ed, ee i
	var ef, bP, eg, eh, ei, ej, bQ, ek, el, em, en, eo, ep, bR, bS, eq i
	var bT, er, bU, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aJ i
	var bV, bW, eE, bX, bY, eF, eG, bZ, b0, eH, eI, aK, b1, eJ, eK, eL i
	var eM, eN, eO, b2, eP, l, aL, aM, ak, b3, b4, b5, H, b6, b7, b8 i
	var eQ, s, eR, t, b9, al, ca, eS, am, eT, cb, cc, an, ao, cd, eU i
	var ce, cf, eV, cg, ch, eW, eX, C, ci, aN, aO, cj, aP, aQ, eY, ck i
	var cl, cm, cn, eZ, e0, e1, e2, e3, e4, co, e5, K, L, e6, n, cp i
	var cq, cr, cs, N, ct, cu, cv, e7, w, e8, x, cw, ap, cx, e9, aq i
	var fa, cy, cz, ar, as, cA, fb, cB, cC, fc, cD, cE, cF, fd, cG, fe i
	var cH, o, cI, cJ, cK, cL, O, cM, cN, cO, ff, aR, fg, aS, cP, cQ i
	var Y, fh, cR, cS, cT, cU, fi, fj, aT, fk, fl, aU, cV, aV, cW, E i
	var cX, aW, aX, cY, aY, aZ, fm, cZ, fn, fo, fp, fq, fr, fs, ft, fu i
	var at, fv, fw, fx, fy, fz, fA, fB, c0, c1, c2, c3, fC, fD, fE, fF i
	var a0, fG, Z, c4, fH, fI, fJ, a1, fK, aa, c5, fL, c6, c7, fM, fN i
	var fO, fP, a2, fQ, ab, c8, fR, fS, fT, a3, fU, ac, c9, fV, da, db i
	var dc, dd, fW, fX, g, de i
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd j
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu j
	var gv, gw, gx, gy, gz, gA, gB, gC, gD j
	var df, gE, dg, dh, gF, di, gG, gH, dj, dk, gI, dl, gJ, dm d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dE, dR, dV, eL, eT, eU, eV, e1, fa, fb, fc, fh, fp, fr, fy
	_, _, _ = fz, fA, fW
	dn = m.G0
	c = dn - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l5
	e = Fn39654(m, c+192, l0, l1, l3, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	base.MemoryCopy(m, c+32, l2, i(160))
	A = e + 208
	switch au + -97 {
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
	if au == 48 {
		goto O
	}
I:
	at = Fn29535(m, c+16, base.I32_extend8_s(au))
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841994
	*I(p.Add(a, v(u(c))+4)) = 726679
	*I(p.Add(a, u(c))) = 245071
	Fn29536(m, at, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 464
	return g
O:
	c0 = c + 120
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gw
	c1 = 104
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(e+c1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gx
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+c1)), 0, 8))) = gy
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gA
	*I(p.Add(a, v(u(c))+48)) = 0
	c2 = 4
	*I(p.Add(a, v(u(c))+128)) = c2
	*I(p.Add(a, v(u(c))+64)) = c2
	gB = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(c))+32)) = gB
	gC = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+88)) = gC
	gD = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, v(u(c))+152)) = gD
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 80, 1))))
	if fC != 1 {
		goto n
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fE = *I(p.Add(a, v(u(c3))+56))
	if fD != fE {
		goto n
	}
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = 32
	fG = m.G0
	Z = fG - a0
	m.G0 = Z
	c4 = Z + 16
	Fn29839(m, fF, c4)
	a = m.M
	Fn29877(m, c+a0, Z)
	a = m.M
	fH = Fn29840(m, c4, Z)
	a = m.M
	m.G0 = Z + a0
	if fH != 0 {
		db = c0
		goto o
	}
n:
	fI = Fn39690(m, l0)
	a = m.M
	if base.B2i32(fI == 2) == 0 {
		goto Q
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a1 = 32
	fK = m.G0
	aa = fK - a1
	m.G0 = aa
	c5 = aa + 16
	Fn29839(m, fJ, c5)
	a = m.M
	Fn29877(m, c+a1, aa)
	a = m.M
	fL = Fn29840(m, c5, aa)
	a = m.M
	m.G0 = aa + a1
	if fL != 0 {
		da = c0
		goto R
	}
Q:
	c6 = c + 184
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 80, 1))))
	if fM != 1 {
		goto p
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	fO = *I(p.Add(a, v(u(c7))+56))
	if fN != fO {
		goto p
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a2 = 32
	fQ = m.G0
	ab = fQ - a2
	m.G0 = ab
	c8 = ab + 16
	Fn29839(m, fP, c8)
	a = m.M
	Fn29877(m, c+a2, ab)
	a = m.M
	fR = Fn29840(m, c8, ab)
	a = m.M
	m.G0 = ab + a2
	if fR != 0 {
		db = c6
		goto o
	}
p:
	fS = Fn39690(m, l1)
	a = m.M
	if base.B2i32(fS == 2) == 0 {
		goto q
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a3 = 32
	fU = m.G0
	ac = fU - a3
	m.G0 = ac
	c9 = ac + 16
	Fn29839(m, fT, c9)
	a = m.M
	Fn29877(m, c+a3, ac)
	a = m.M
	fV = Fn29840(m, c9, ac)
	a = m.M
	m.G0 = ac + a3
	if fV == 0 {
		goto q
	}
	da = c6
R:
	dc = da
	dd = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4))) = dd
q:
	fW = Fn30000(m, l5, c+32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	g = l5
	goto b
H:
	fA = Fn39667(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	g = l5
	goto b
J:
	e3 = Fn39667(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		g = l5
		goto b
	}
	co = 1
	*B(p.Add(a, v(u(c))+188)) = b(co)
	*B(p.Add(a, v(u(c))+124)) = b(co)
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if e5 != 0 {
		goto T
	}
	K = e + 8
	L = e + 56
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if e6 != 0 {
		goto U
	}
	n = c + 32
	cp = 0
	cq = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cr = L + cq<<4
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 8)))
	*J(p.Add(a, u(n))) = ge
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(cr+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gf
	cs = 56
	N = L + cq*cs
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = gg
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(N+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gh
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(N+cs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gi
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = gj
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(N+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gk
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(N+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gl
	ct = Fn39673(m, l0)
	a = m.M
	cu = Fn39673(m, l1)
	a = m.M
	cv = ct | cu
	if cv != 0 {
		w = cp
		goto V
	}
	e7 = Fn39664(m, K)
	a = m.M
	w = e7
V:
	if ct != 0 {
		x = cp
		goto W
	}
	e8 = Fn39682(m, K)
	a = m.M
	x = e8
W:
	if cu == 0 {
		goto X
	}
	cw = 0
	ar = base.B2i32(x == cw)
	as = cw
f:
	if w != 0 {
		goto r
	}
	if ar == 0 {
		goto r
	}
	cA = 4
	*I(p.Add(a, v(u(n))+96)) = cA
	*I(p.Add(a, v(u(n))+32)) = cA
g:
	cF = 4
	fd = *I(p.Add(a, v(u(c))+128))
	if fd == cF {
		goto Y
	}
	cG = 1
Z:
	fe = *I(p.Add(a, v(u(c))+64))
	if fe == 4 {
		goto aa
	}
	cH = 1
ab:
	aV = 3
	cW = cH
ac:
	*I(p.Add(a, v(u(c))+16)) = aV
	E = c + 32
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	switch cX + -2 {
	case 0:
		goto ad
	case 1:
		aW = 2
		goto s
	default:
		aX = cX
	}
ae:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	switch cY + -2 {
	case 0:
		goto af
	case 1:
		aY = 2
		goto t
	default:
		aZ = cY
	}
ag:
	if u(aX+-1) < 2 {
		goto ah
	}
	if 1 < u(aZ+-1) {
		goto ai
	}
ah:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(E))+16)) = fm
ai:
	cZ = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 156, 1))) = b(base.B2i32(aZ != cZ))
	*B(p.Add(a, v(u(E))+92)) = b(base.B2i32(aX != cZ))
	fn = Fn39669(m, c+32, e, aV, cW, l5)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != 0 {
		g = l5
		goto b
	}
	fp = Fn30000(m, l5, c+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	g = l5
	goto b
K:
	eN = Fn39667(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		g = l5
		goto b
	}
	b2 = 1
	*B(p.Add(a, v(u(c))+188)) = b(b2)
	*B(p.Add(a, v(u(c))+124)) = b(b2)
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if eP != 0 {
		g = l5
		goto b
	}
	l = c + 32
	aL = 56
	aM = e + aL
	ak = e + 8
	b3 = 0
	b4 = Fn30040(m, aM)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	b5 = aM + b4<<4
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8)))
	*J(p.Add(a, u(l))) = f6
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(b5+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f7
	H = aM + b4*aL
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = f8
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(H+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f9
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(H+aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ga
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = gb
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(H+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gc
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(H+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gd
	b6 = Fn39673(m, l0)
	a = m.M
	b7 = Fn39673(m, l1)
	a = m.M
	b8 = b6 | b7
	if b8 != 0 {
		s = b3
		goto aj
	}
	eQ = Fn39664(m, ak)
	a = m.M
	s = eQ
aj:
	if b6 != 0 {
		t = b3
		goto ak
	}
	eR = Fn39682(m, ak)
	a = m.M
	t = eR
ak:
	if b7 == 0 {
		goto al
	}
	b9 = 0
	an = base.B2i32(t == b9)
	ao = b9
h:
	if s != 0 {
		goto u
	}
	if an == 0 {
		goto u
	}
	cd = 4
	*I(p.Add(a, v(u(l))+96)) = cd
	*I(p.Add(a, v(u(l))+32)) = cd
i:
	eW = *I(p.Add(a, v(u(c))+64))
	eX = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+16)) = 3
	C = c + 32
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	switch ci + -2 {
	case 0:
		goto am
	case 1:
		aN = 2
		goto v
	default:
		aO = ci
	}
an:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	switch cj + -2 {
	case 0:
		goto ao
	case 1:
		aP = 2
		goto w
	default:
		aQ = cj
	}
ap:
	if u(aO+-1) < 2 {
		goto aq
	}
	if 1 < u(aQ+-1) {
		goto ar
	}
aq:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(C))+16)) = eY
ar:
	ck = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 156, 1))) = b(base.B2i32(aQ != ck))
	*B(p.Add(a, v(u(C))+92)) = b(base.B2i32(aO != ck))
	cl = 4
	if eX == cl {
		goto as
	}
	cm = 1
at:
	if eW == 4 {
		goto au
	}
	cn = 1
av:
	eZ = Fn39669(m, c+32, e, 3, cn, l5)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		g = l5
		goto b
	}
	e1 = Fn30000(m, l5, c+32)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	g = l5
	goto b
N:
	dX = Fn39655(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		g = l5
		goto b
	}
	f = e + 8
	Fn39658(m, l0, l1, c+32, e+56, A, f, l3)
	a = m.M
	ai = c + 128
	aI = c + 64
	aj = *I(p.Add(a, v(u(c))+128))
	bJ = *I(p.Add(a, v(u(c))+64))
	if bJ != 3 {
		goto aw
	}
	bK = Fn39659(m, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if aj != 3 {
		goto ax
	}
	if bK == 0 {
		goto x
	}
	d0 = Fn39660(m, e)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto x
	}
	bL = 1
	*I(p.Add(a, v(u(c))+128)) = bL
	*I(p.Add(a, v(u(c))+64)) = bL
c:
	aJ = c + 48
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bW != 3 {
		goto y
	}
	if bV != 3 {
		goto y
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eE == 3 {
		goto ay
	}
	bX = 5
az:
	aK = 4
	b1 = bX
aA:
	*I(p.Add(a, u(aI))) = aK
	*I(p.Add(a, u(aJ))) = b1
	*I(p.Add(a, u(ai))) = aK
aB:
	eJ = Fn39666(m, c+32, e, l5)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		g = l5
		goto b
	}
	eL = Fn30000(m, l5, c+32)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	g = l5
	goto b
L:
	ah = c + 32
	aG = e + 56
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4))) = bF
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	*J(p.Add(a, u(ah))) = fZ
	de = 104
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+de)), 0, 8))) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+de)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f3
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = f4
	f5 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 120, 8))) = f5
	bG = c + 64
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aH = 1
	bI = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH != aH)<<(uint(bI)%32))), 0, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+base.B2i32(bH == aH)<<(uint(bI)%32))), 0, 4))) = bF
	dT = *I(p.Add(a, v(u(c))+64))
	if dT != 2 {
		goto aC
	}
	*I(p.Add(a, v(u(c))+64)) = 1
aC:
	dU = *I(p.Add(a, v(u(c))+128))
	if dU != 2 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+128)) = 1
aD:
	dV = Fn30000(m, l5, c+32)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	g = l5
	goto b
M:
	dp = Fn39655(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		g = l5
		goto b
	}
	a4 = e + 56
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if dr != 1 {
		goto aE
	}
	h = c + 32
	F = e + 8
	Fn30026(m, h, 4, a4, A)
	a = m.M
	ds = Fn39673(m, l0)
	a = m.M
	ad = Fn39673(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if ad == 0 {
		goto aF
	}
	P = 0
	if q == P {
		aw = P
		goto z
	}
	Q = P
	y = P
	R = P
aG:
	if y != 1 {
		goto A
	}
	if Q&q != -1 {
		goto A
	}
	a8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = a8
	*I(p.Add(a, v(u(h))+32)) = a8
	dv = 1
	*B(p.Add(a, v(u(h))+20)) = b(dv)
d:
	dI = *I(p.Add(a, v(u(c))+64))
	if dI != 3 {
		goto aH
	}
	dJ = 1
	*B(p.Add(a, v(u(c))+188)) = b(dJ)
aH:
	aD = c + 64
	ag = c + 128
	dK = *I(p.Add(a, v(u(c))+128))
	if dK != 3 {
		goto aI
	}
	dL = 1
	*B(p.Add(a, v(u(c))+124)) = b(dL)
aI:
	aE = c + 48
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if bz != 3 {
		goto B
	}
	if by != 3 {
		goto B
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dM == 3 {
		goto aJ
	}
	bA = 5
aK:
	aF = 4
	bE = bA
aL:
	*I(p.Add(a, u(aD))) = aF
	*I(p.Add(a, u(aE))) = bE
	*I(p.Add(a, u(ag))) = aF
aM:
	dR = Fn30000(m, l5, c+32)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g = l5
	goto b
aE:
	bk = 32
	k = c + bk
	G = e + bk
	Fn30026(m, k, 4, a4, A)
	a = m.M
	dA = Fn39673(m, l1)
	a = m.M
	af = Fn39673(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if af == 0 {
		goto aN
	}
	T = 0
	if r == T {
		aA = T
		goto C
	}
	U = T
	z = T
	V = T
aO:
	if z != 1 {
		goto D
	}
	if U&r != -1 {
		goto D
	}
	bo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bo
	*I(p.Add(a, v(u(k))+32)) = bo
	dD = 1
	*B(p.Add(a, v(u(k))+20)) = b(dD)
e:
	goto d
aP:
	dt = Fn39663(m, F)
	a = m.M
	du = Fn39678(m, F)
	a = m.M
	Q = av
	y = dt
	R = du
	goto aG
z:
	a5 = c + 64
	a6 = -1
	a7 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw == a6)<<(uint(a7)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+base.B2i32(aw != a6)<<(uint(a7)%32))), 0, 4))) = 1
	goto d
aF:
	av = Fn39661(m, F)
	a = m.M
	if q != 0-av {
		goto aP
	}
	aw = av
	goto z
A:
	if y != -1 {
		goto j
	}
	if q != 1 {
		goto j
	}
	if Q != 1 {
		goto j
	}
	ax = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = ax
	*B(p.Add(a, v(u(h))+20)) = b(ax)
	a9 = 3
	if R != -1 {
		goto aQ
	}
	ba = ax
aR:
	if ad != 0 {
		goto aS
	}
	bb = ba
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bb
	goto d
j:
	dw = base.B2i32(q != y)
	if q != y {
		goto E
	}
	if q != Q {
		goto E
	}
	bc = 1
	bd = base.B2i32(y == bc) ^ (ad | base.B2i32(R != 0))
	ae = bd ^ bc
	if ds|ad != 0 {
		S = ae
		goto k
	}
	if R*q != -1 {
		S = ae
		goto k
	}
	dx = Fn39679(m, F)
	a = m.M
	dy = Fn39680(m, F)
	a = m.M
	if dx*dy != 1 {
		S = ae
		goto k
	}
	dz = Fn39681(m, F)
	a = m.M
	if dz*R == -1 {
		goto aU
	}
	be = ae
aV:
	S = be
k:
	bf = c + 64
	bg = 6
	ay = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+S<<(uint(bg)%32))), 0, 4))) = ay
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(ay)
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+(S^ay)<<(uint(bg)%32))), 0, 4))) = 2
	goto d
aQ:
	ba = a9
	goto aR
aS:
	bb = a9
	goto aT
E:
	if Q != 0 {
		goto aW
	}
	if q != y {
		goto aX
	}
	bh = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bh
	*I(p.Add(a, v(u(h))+32)) = bh
	goto d
aU:
	be = bd
	goto aV
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bi = 1
	if y == bi {
		goto aY
	}
	bj = bi
aZ:
	*I(p.Add(a, v(u(h))+32)) = bj
	goto d
aY:
	bj = 2
	goto aZ
a0:
	dB = Fn39663(m, G)
	a = m.M
	dC = Fn39678(m, G)
	a = m.M
	U = az
	z = dB
	V = dC
	goto aO
C:
	bl = c + 64
	bm = -1
	bn = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA != bm)<<(uint(bn)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+base.B2i32(aA == bm)<<(uint(bn)%32))), 0, 4))) = 1
	goto e
aN:
	az = Fn39661(m, G)
	a = m.M
	if r != 0-az {
		goto a0
	}
	aA = az
	goto C
D:
	if z != -1 {
		goto l
	}
	if r != 1 {
		goto l
	}
	if U != 1 {
		goto l
	}
	aB = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aB
	*B(p.Add(a, v(u(k))+20)) = b(aB)
	bp = 3
	if V != -1 {
		goto a1
	}
	bq = aB
a2:
	if af != 0 {
		goto a3
	}
	br = bq
a4:
	*I(p.Add(a, v(u(k))+32)) = br
	goto e
l:
	dE = base.B2i32(r != z)
	if r != z {
		goto F
	}
	if r != U {
		goto F
	}
	W = base.B2i32(z == 1) ^ (af | base.B2i32(V != 0))
	if dA|af != 0 {
		X = W
		goto m
	}
	if V*r != -1 {
		X = W
		goto m
	}
	dF = Fn39679(m, G)
	a = m.M
	dG = Fn39680(m, G)
	a = m.M
	if dF*dG != 1 {
		X = W
		goto m
	}
	dH = Fn39681(m, G)
	a = m.M
	if dH*V == -1 {
		goto a5
	}
	bs = W
a6:
	X = bs
m:
	bt = c + 64
	bu = 6
	aC = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+X<<(uint(bu)%32))), 0, 4))) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aC)
	*I(p.Add(a, base.MemoryEA(m, v(u(bt+(X^aC)<<(uint(bu)%32))), 0, 4))) = 2
	goto e
a1:
	bq = bp
	goto a2
a3:
	br = bp
	goto a4
F:
	if U != 0 {
		goto a7
	}
	if r != z {
		goto a8
	}
	bv = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bv
	*I(p.Add(a, v(u(k))+32)) = bv
	goto e
a5:
	bs = W ^ 1
	goto a6
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bw = 1
	if z == bw {
		goto a9
	}
	bx = bw
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bx
	goto e
a9:
	bx = 2
	goto ba
B:
	bB = bz + -2
	if 2 < u(bB) {
		bC = by
		goto bb
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 10841532, 4)))
	*I(p.Add(a, u(aD))) = dN
	dO = *I(p.Add(a, u(ag)))
	bC = dO
bb:
	bD = bC + -2
	if 2 < u(bD) {
		goto bc
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bD<<2)), 10841532, 4)))
	*I(p.Add(a, u(ag))) = dP
bc:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dQ != 8 {
		goto aM
	}
	aF = 1
	bE = 4
	goto aL
aJ:
	bA = 6
	goto aK
aw:
	if aj != 3 {
		goto bd
	}
	d8 = Fn39660(m, e)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto be
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 12, 4)))
	ec = Fn39686(m, f)
	a = m.M
	ed = Fn30039(m, f, ea, eb, ec)
	a = m.M
	if ed != 0 {
		goto bf
	}
	ee = 1
	*B(p.Add(a, v(u(c))+188)) = b(ee)
	goto c
ax:
	if bK == 0 {
		goto bg
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	d4 = Fn39688(m, f)
	a = m.M
	d5 = Fn30039(m, f, d2, d3, d4)
	a = m.M
	if d5 != 0 {
		goto bh
	}
	d6 = 1
	*B(p.Add(a, v(u(c))+124)) = b(d6)
	goto c
x:
	bM = 1
	*B(p.Add(a, v(u(c))+188)) = b(bM)
	*B(p.Add(a, v(u(c))+124)) = b(bM)
	goto c
bg:
	d7 = 1
	*B(p.Add(a, v(u(c))+188)) = b(d7)
	goto c
bh:
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
bd:
	switch bJ {
	case 0:
		goto bi
	default:
		goto c
	case 4:
		goto bj
	}
be:
	ef = 1
	*B(p.Add(a, v(u(c))+124)) = b(ef)
	goto c
bf:
	*I(p.Add(a, v(u(c))+128)) = 1
	goto c
bi:
	if aj != 0 {
		goto c
	}
	bS = Fn39659(m, e)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bT = Fn39660(m, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if bS != 0 {
		goto bk
	}
	if bT == 0 {
		goto c
	}
bk:
	bU = 1
	*I(p.Add(a, v(u(c))+128)) = bU
	*I(p.Add(a, v(u(c))+64)) = bU
	es = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 12, 4)))
	eu = Fn39688(m, f)
	a = m.M
	ev = Fn39686(m, f)
	a = m.M
	ew = Fn30039(m, f, et, eu, ev)
	a = m.M
	if ew != 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+64)) = 4
	if bS == 0 {
		goto G
	}
	ex = 1
	*B(p.Add(a, v(u(c))+124)) = b(ex)
G:
	ey = *I(p.Add(a, v(u(f))+16))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 12, 4)))
	eA = Fn39686(m, f)
	a = m.M
	eB = Fn39688(m, f)
	a = m.M
	eC = Fn30039(m, f, ez, eA, eB)
	a = m.M
	if eC != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 4
	if bT == 0 {
		goto c
	}
	eD = 1
	*B(p.Add(a, v(u(c))+188)) = b(eD)
	goto c
bj:
	if aj != 4 {
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4)))
	ei = Fn39686(m, f)
	a = m.M
	ej = Fn30039(m, f, eg, eh, ei)
	a = m.M
	bQ = *I(p.Add(a, v(u(f))+20))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	em = Fn39688(m, f)
	a = m.M
	en = Fn30039(m, f, ek, el, em)
	a = m.M
	if ej != 0-en {
		goto c
	}
	eo = Fn39659(m, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto c
	}
	bR = 1
	*I(p.Add(a, v(u(c))+128)) = bR
	*I(p.Add(a, v(u(c))+64)) = bR
	goto c
y:
	bY = bW + -2
	if 2 < u(bY) {
		bZ = bV
		goto bl
	}
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bY<<2)), 10841532, 4)))
	*I(p.Add(a, u(aI))) = eF
	eG = *I(p.Add(a, u(ai)))
	bZ = eG
bl:
	b0 = bZ + -2
	if 2 < u(b0) {
		goto bm
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(b0<<2)), 10841532, 4)))
	*I(p.Add(a, u(ai))) = eH
bm:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if eI != 8 {
		goto aB
	}
	aK = 1
	b1 = 4
	goto aA
ay:
	bX = 6
	goto az
al:
	al = Fn39661(m, ak)
	a = m.M
	ca = base.B2i32(t == al)
	if t != al {
		an = ca
		ao = al
		goto h
	}
	if b8^1 == 0 {
		an = ca
		ao = al
		goto h
	}
	eS = Fn39665(m, ak)
	a = m.M
	if eS*s != -1 {
		an = 1
		ao = t
		goto h
	}
	am = 1
	eT = base.B2i32(s == am)
	if s == am {
		goto bn
	}
	cb = am
bo:
	*I(p.Add(a, v(u(l))+96)) = cb
	if s == am {
		goto bp
	}
	cc = 2
bq:
	*I(p.Add(a, v(u(l))+32)) = cc
	goto i
bn:
	cb = 2
	goto bo
bp:
	cc = 1
	goto bq
u:
	if ao*t == -1 {
		goto br
	}
	eU = base.B2i32(s == -1)
	if s == -1 {
		goto bs
	}
	ce = 2
bt:
	*I(p.Add(a, v(u(l))+96)) = ce
	if s == -1 {
		goto bu
	}
	cf = 1
bv:
	*I(p.Add(a, v(u(l))+32)) = cf
	goto i
br:
	eV = base.B2i32(t == -1)
	if t == -1 {
		goto bw
	}
	cg = 2
bx:
	*I(p.Add(a, v(u(l))+96)) = cg
	if t == -1 {
		goto by
	}
	ch = 1
bz:
	*I(p.Add(a, v(u(l))+32)) = ch
	goto i
bs:
	ce = 1
	goto bt
bu:
	cf = 2
	goto bv
bw:
	cg = 1
	goto bx
by:
	ch = 2
	goto bz
v:
	*I(p.Add(a, v(u(C))+32)) = aN
	aO = aN
	goto an
am:
	aN = 1
	goto v
w:
	*I(p.Add(a, v(u(C))+96)) = aP
	aQ = aP
	goto ap
ao:
	aP = 1
	goto w
as:
	cm = cl
	goto at
au:
	cn = cm
	goto av
T:
	fr = Fn39671(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn39672(m, l0, l1, c+32, c+460, e, e+8, 4)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *I(p.Add(a, v(u(c))+460))
	g = fu
	goto b
U:
	o = c + 32
	cI = 0
	cJ = Fn30040(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	cK = L + cJ<<4
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 8)))
	*J(p.Add(a, u(o))) = gm
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(cK+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gn
	cL = 56
	O = L + cJ*cL
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(O+cL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(O+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gq
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(O+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = gs
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = gt
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(O+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = gu
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	cN = Fn39673(m, l0)
	a = m.M
	cO = Fn39673(m, l1)
	a = m.M
	if cN != 0 {
		aR = cI
		goto bA
	}
	ff = Fn39682(m, K)
	a = m.M
	aR = ff
bA:
	if cO != 0 {
		aS = cI
		goto bB
	}
	fg = Fn39663(m, K)
	a = m.M
	aS = fg
bB:
	cP = 1
	if cM == cP {
		goto bC
	}
	cQ = aS
bD:
	Y = cQ * cM
	fh = base.B2i32(Y == 1)
	if Y == 1 {
		goto bE
	}
	cR = cP
bF:
	if Y != 0 {
		goto bG
	}
	cS = 4
bH:
	*I(p.Add(a, v(u(o))+96)) = cS
	if Y == 1 {
		goto bI
	}
	cT = 2
bJ:
	if Y != 0 {
		goto bK
	}
	cU = 4
bL:
	*I(p.Add(a, v(u(o))+32)) = cU
	if cN|base.B2i32(aR != 0) != 0 {
		goto bM
	}
	fi = Fn39689(m, l0)
	a = m.M
	aT = fi
bN:
	df = *D(p.Add(a, u(o)))
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 8)))
	dg = base.F64_sub(df, gE)
	dh = *D(p.Add(a, v(u(o))+8))
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 8)))
	di = base.F64_sub(dh, gF)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(dg, dg), base.F64_mul(di, di))
	if cO|base.B2i32(aS != 0) != 0 {
		goto bO
	}
	fk = Fn39689(m, l1)
	a = m.M
	gG = *D(p.Add(a, v(u(o))+8))
	gH = *D(p.Add(a, u(o)))
	aU = fk
	dj = gH
	dk = gG
bP:
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 8)))
	dl = base.F64_sub(dj, gI)
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 8)))
	dm = base.F64_sub(dk, gJ)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(dl, dl), base.F64_mul(dm, dm))
	cV = 4
	aV = cV
	cW = cV
	goto ac
X:
	ap = Fn39661(m, K)
	a = m.M
	cx = base.B2i32(x == ap)
	if x != ap {
		ar = cx
		as = ap
		goto f
	}
	if cv^1 == 0 {
		ar = cx
		as = ap
		goto f
	}
	e9 = Fn39665(m, K)
	a = m.M
	if e9*w != -1 {
		ar = 1
		as = x
		goto f
	}
	aq = 1
	fa = base.B2i32(w == aq)
	if w == aq {
		goto bQ
	}
	cy = aq
bR:
	*I(p.Add(a, v(u(n))+96)) = cy
	if w == aq {
		goto bS
	}
	cz = 2
bT:
	*I(p.Add(a, v(u(n))+32)) = cz
	goto g
bQ:
	cy = 2
	goto bR
bS:
	cz = 1
	goto bT
r:
	if as*x == -1 {
		goto bU
	}
	fb = base.B2i32(w == -1)
	if w == -1 {
		goto bV
	}
	cB = 2
bW:
	*I(p.Add(a, v(u(n))+96)) = cB
	if w == -1 {
		goto bX
	}
	cC = 1
bY:
	*I(p.Add(a, v(u(n))+32)) = cC
	goto g
bU:
	fc = base.B2i32(x == -1)
	if x == -1 {
		goto bZ
	}
	cD = 2
b0:
	*I(p.Add(a, v(u(n))+96)) = cD
	if x == -1 {
		goto b1
	}
	cE = 1
b2:
	*I(p.Add(a, v(u(n))+32)) = cE
	goto g
bV:
	cB = 1
	goto bW
bX:
	cC = 2
	goto bY
bZ:
	cD = 1
	goto b0
b1:
	cE = 2
	goto b2
Y:
	cG = cF
	goto Z
aa:
	cH = cG
	goto ab
bC:
	cQ = aR
	goto bD
bE:
	cR = 2
	goto bF
bG:
	cS = cR
	goto bH
bI:
	cT = 1
	goto bJ
bK:
	cU = cT
	goto bL
bM:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aT = fj
	goto bN
bO:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aU = fl
	dj = df
	dk = dh
	goto bP
s:
	*I(p.Add(a, v(u(E))+32)) = aW
	aX = aW
	goto ae
ad:
	aW = 1
	goto s
t:
	*I(p.Add(a, v(u(E))+96)) = aY
	aZ = aY
	goto ag
af:
	aY = 1
	goto t
P:
	fx = i(m.ExcTag)
	gv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 10840972
	fy = Fn7946(m, at+4)
	a = m.M
	fz = Fn8959(m, at)
	a = m.M
	{
		m.ExcTag = u(fx)
		m.ExcVals[0] = v(gv)
		m.ExcPending = 1
	}
	goto a
o:
	dc = db
	dd = 1
	goto S
}
func Fn40094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b6, c, aS, aT, b7, aU, y, b8, f, b9, ca, cb, P, cc, aV, w i
	var ap, cd, aW, aq, ce, cf, aX, ar, cg, aY, aZ, a0, as, a1, a2, a3 i
	var Q, a4, a5, a6, a7, a8, ch, a9, at, ci, R, cj, ck, x, ba, cl i
	var cm, cn, co, bb, cp, bc, au, cq, bd, cr, z, av, cs, ct, A, aw i
	var cu, be, cv, bf, S, cw, C, ax, cx, cy, E, ay, cz, T, cA, bg i
	var U, F, cB, g, cC, cD, e, az, aA, bh, bi i
	var cE, bj, G, V, W, X, H, Y, bk, bl, cF, cG, bm, cH, bn, cI d
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY d
	var bo, bp, cZ, aB, c0, c1, c2, aC, c3, aD, Z, aa, bq, c4, c5, br d
	var c6, c7, c8, bs, aE, aF, bt, bu, c9, da, I, db, ab, ac, dc, dd d
	var de, df, o, dg, dh, di, dj, dk, dl, dm, dn, do, K, dp, ad, ae d
	var dq, dr, ds, dt, q, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE d
	var dF, r, dG, dH, bv, dI, dJ, bw, dK, L, dL, af, ag, dM, dN, dO d
	var dP, s, N, dQ, ah, ai, dR, dS, dT, dU, t, k, bx, n, by, l d
	var bz, bA, bB, h, aG, aj, bC, bD, O, aH, dV, dW, dX, bE, bF, aI d
	var bG, aJ, aK, aL, bH, ak, bI, bJ, dY, aM, dZ, d0, d1, d2, al, aN d
	var d3, bK, bL, bM, bN, bO, d4, d5, bP, d6, am, bQ, d7, d8, aO, aP d
	var bR, d9, ea, bS, eb, bT, bU, bV, ec, aQ, bW, bX d
	var aR, ed, ee, ef, bY, bZ, b0, eg, eh, ei, b1, b2, b3, b4, an, b5 j
	var ao, ej, ek, el j
	b6 = m.G0
	c = b6 - 336
	m.G0 = c
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 8)))
	bj = *D(p.Add(a, u(l7)))
	aR = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = aR
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = aR
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = aR
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_ne(W, X) != 0 {
		goto o
	}
	if base.F64_eq(G, V) != 0 {
		goto p
	}
o:
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_ne(Y, X) != 0 {
		goto i
	}
	if base.F64_ne(H, V) != 0 {
		goto i
	}
p:
	aS = c + 320
	*D(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = X
	aT = c + 328
	*D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = V
	ed = *J(p.Add(a, v(u(c))+312))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ed
	ee = *J(p.Add(a, u(aS)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ee
	ef = *J(p.Add(a, u(aT)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ef
a:
	m.G0 = c + 336
	return
i:
	*J(p.Add(a, v(u(c))+304)) = 0
	*D(p.Add(a, v(u(c))+296)) = W
	*D(p.Add(a, v(u(c))+288)) = G
	*D(p.Add(a, v(u(c))+280)) = Y
	*D(p.Add(a, v(u(c))+272)) = H
	*D(p.Add(a, v(u(c))+264)) = X
	*D(p.Add(a, v(u(c))+256)) = V
	if base.F64_gt(W, Y) != 0 {
		goto q
	}
	bk = H
	bl = G
r:
	b7 = m.G0
	aU = 16
	y = b7 - aU
	m.G0 = y
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_sub(cF, cG)
	Fn29844(m, y+8)
	a = m.M
	bm = *D(p.Add(a, v(u(y))+8))
	m.G0 = y + aU
	b8 = m.G0
	f = b8 - 48
	m.G0 = f
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = bk
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = bl
	*D(p.Add(a, v(u(f))+24)) = bm
	*J(p.Add(a, v(u(f))+16)) = 4609753056924675352
	*J(p.Add(a, v(u(f))+8)) = 0
	b9 = Fn29370(m, f+24, f+8)
	a = m.M
	if b9 == 0 {
		goto s
	}
	P = 1
j:
	m.G0 = f + 48
	cc = m.G0
	aV = 16
	w = cc - aV
	m.G0 = w
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = base.F64_abs(bm)
	*J(p.Add(a, u(w))) = 4614256656552045848
	ap = Fn29370(m, w+8, w)
	a = m.M
	m.G0 = w + aV
	cd = m.G0
	aW = 16
	aq = cd - aW
	m.G0 = aq
	ce = Fn29441(m, c+288, c+304, aq+15)
	a = m.M
	m.G0 = aq + aW
	if ce == 0 {
		goto k
	}
	cf = m.G0
	aX = 16
	ar = cf - aX
	m.G0 = ar
	cg = Fn29441(m, c+272, c+304, ar+15)
	a = m.M
	m.G0 = ar + aX
	if ap|(cg^1) != 0 {
		goto k
	}
	bn = *D(p.Add(a, v(u(c))+264))
	cI = *D(p.Add(a, v(u(c))+296))
	if base.F64_le(bn, cI) == 0 {
		goto t
	}
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	cN = Fn40146(m, cJ, cK, cL, cM, l7)
	a = m.M
	bY = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bY
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = bY
	*D(p.Add(a, u(l0))) = cN
	goto a
q:
	*D(p.Add(a, v(u(c))+280)) = W
	*D(p.Add(a, v(u(c))+296)) = Y
	*D(p.Add(a, v(u(c))+288)) = H
	*D(p.Add(a, v(u(c))+272)) = G
	bk = G
	bl = H
	goto r
s:
	ca = Fn29370(m, f+32, f+16)
	a = m.M
	if ca == 0 {
		P = 0
		goto j
	}
	cH = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, u(f))) = base.F64_neg(cH)
	cb = Fn29370(m, f+40, f)
	a = m.M
	P = cb
	goto j
k:
	if P|ap != 1 {
		goto l
	}
	bo = *D(p.Add(a, v(u(c))+288))
	bp = *D(p.Add(a, v(u(c))+272))
	if base.F64_gt(base.F64_abs(bo), base.F64_abs(bp)) == 0 {
		goto l
	}
	*D(p.Add(a, v(u(c))+272)) = bo
	*D(p.Add(a, v(u(c))+288)) = bp
l:
	if ap == 0 {
		goto u
	}
	cZ = *D(p.Add(a, v(u(c))+256))
	if base.F64_ge(cZ, d(0)) != 0 {
		goto v
	}
	aB = d(-1.5707963267948966)
w:
	*D(p.Add(a, v(u(c))+176)) = aB
	aZ = c + 216
	a0 = c + 296
	as = c + 176
	a1 = c + 264
	a2 = c + 256
	Fn40094(m, aZ, a0, c+288, a0, as, a1, a2, l7)
	a = m.M
	*D(p.Add(a, v(u(c))+128)) = aB
	a3 = c + 280
	Fn40094(m, as, a3, c+272, a3, c+128, a1, a2, l7)
	a = m.M
	c0 = *D(p.Add(a, v(u(c))+216))
	c1 = *D(p.Add(a, v(u(c))+176))
	if base.F64_lt(c0, c1) != 0 {
		goto x
	}
	Q = as
y:
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = eg
	a4 = 8
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(Q+a4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+a4)), 0, 8))) = eh
	a5 = 16
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(Q+a5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+a5)), 0, 8))) = ei
	goto a
t:
	cO = *D(p.Add(a, v(u(c))+280))
	if base.F64_ge(bn, cO) != 0 {
		cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
		cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
		cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
		cS = *D(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
		cT = Fn40146(m, cP, cQ, cR, cS, l7)
		a = m.M
		bZ = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bZ
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = bZ
		*D(p.Add(a, u(l0))) = cT
		goto a
	}
	aY = c + 264
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	cW = *D(p.Add(a, u(aY)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	cY = Fn40146(m, cU, cV, cW, cX, l7)
	a = m.M
	b0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b0
	*D(p.Add(a, u(l0))) = cY
	goto a
u:
	a6 = c + 216
	a7 = c + 296
	a8 = c + 288
	Fn33769(m, a6, a7, a8, c+280, c+272, l7)
	a = m.M
	Fn30048(m, c+176, a7, a8, c+264, c+256, l7)
	a = m.M
	ch = m.G0
	a9 = 16
	at = ch - a9
	m.G0 = at
	ci = Fn29441(m, a6, c+304, at+15)
	a = m.M
	m.G0 = at + a9
	if ci == 0 {
		goto z
	}
	R = c + 128
	c2 = *D(p.Add(a, v(u(c))+296))
	aC = *D(p.Add(a, v(u(c))+288))
	c3 = *D(p.Add(a, v(u(c))+264))
	aD = *D(p.Add(a, v(u(c))+256))
	cj = 0
	ck = m.G0
	x = ck - 16
	m.G0 = x
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 1))) = b(cj)
	*J(p.Add(a, u(R))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = c3
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = c2
	ba = base.F64_gt(aC, aD)
	if ba != 0 {
		goto A
	}
	Z = aC
B:
	if ba != 0 {
		goto C
	}
	aa = aD
D:
	bq = Fn29860(m, x+8, x)
	a = m.M
	cl = Fn40138(m, Z, aa, bq)
	a = m.M
	if cl == 0 {
		goto E
	}
	c4 = Fn40148(m, Z, aa, l7)
	a = m.M
	br = c4
F:
	cn = 1
	*B(p.Add(a, v(u(R))+8)) = b(cn)
	*D(p.Add(a, u(R))) = br
G:
	m.G0 = x + 16
	b1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b1
	co = i(*B(p.Add(a, v(u(c))+136)))
	if co != 0 {
		goto H
	}
	bb = c + 176
I:
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	*D(p.Add(a, u(l0))) = c6
	goto a
v:
	aB = d(1.5707963267948966)
	goto w
x:
	Q = aZ
	goto y
z:
	c7 = *D(p.Add(a, v(u(c))+184))
	c8 = *D(p.Add(a, v(u(c))+224))
	*D(p.Add(a, v(u(c))+168)) = base.F64_sub(c7, c8)
	cp = m.G0
	bc = 16
	au = cp - bc
	m.G0 = au
	cq = Fn29441(m, c+168, c+304, au+15)
	a = m.M
	m.G0 = au + bc
	if P&cq != 1 {
		goto g
	}
	bs = *D(p.Add(a, v(u(c))+256))
	aE = *D(p.Add(a, v(u(c))+272))
	aF = *D(p.Add(a, v(u(c))+288))
	bd = base.F64_lt(aE, aF)
	if bd != 0 {
		goto J
	}
	bt = aF
K:
	if base.F64_ge(bs, bt) == 0 {
		goto g
	}
	if bd != 0 {
		goto L
	}
	bu = aE
M:
	if base.F64_le(bs, bu) == 0 {
		goto g
	}
	b2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b2
	c9 = *D(p.Add(a, v(u(c))+304))
	*D(p.Add(a, u(l0))) = c9
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b2
	goto a
E:
	cm = Fn40139(m, bq)
	a = m.M
	if cm == 0 {
		goto G
	}
	c5 = Fn40149(m, Z, aa, l7)
	a = m.M
	br = c5
	goto F
A:
	Z = aD
	goto B
C:
	aa = aC
	goto D
H:
	bb = c + 128
	goto I
g:
	da = *D(p.Add(a, v(u(c))+176))
	I = *D(p.Add(a, v(u(c))+168))
	cr = m.G0
	z = cr - 16
	m.G0 = z
	av = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(I))>>32)) & 2147483647
	if 1072243195 < u(av) {
		goto N
	}
	if u(av) < 1044816030 {
		o = d(1)
		goto b
	}
	db = Fn11982(m, I, d(0))
	a = m.M
	o = db
b:
	m.G0 = z + 16
	dg = *D(p.Add(a, v(u(c))+216))
	if base.F64_lt(base.F64_div(base.F64_mul(da, o), dg), d(0)) == 0 {
		goto O
	}
	dh = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	di = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	dl = Fn40146(m, dh, di, dj, dk, l7)
	a = m.M
	b3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b3
	*D(p.Add(a, u(l0))) = dl
	goto a
J:
	bt = aE
	goto K
L:
	bu = aF
	goto M
O:
	Fn30048(m, c+128, c+280, c+272, c+264, c+256, l7)
	a = m.M
	dm = *D(p.Add(a, v(u(c))+128))
	dn = *D(p.Add(a, v(u(c))+136))
	do = *D(p.Add(a, v(u(c))+232))
	K = base.F64_add(base.F64_sub(dn, do), d(3.141592653589793))
	ct = m.G0
	A = ct - 16
	m.G0 = A
	aw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(K))>>32)) & 2147483647
	if 1072243195 < u(aw) {
		goto P
	}
	if u(aw) < 1044816030 {
		q = d(1)
		goto c
	}
	dp = Fn11982(m, K, d(0))
	a = m.M
	q = dp
c:
	m.G0 = A + 16
	du = *D(p.Add(a, v(u(c))+216))
	if base.F64_lt(base.F64_div(base.F64_mul(dm, q), du), d(0)) == 0 {
		goto Q
	}
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8)))
	dw = *D(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8)))
	dx = *D(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
	dz = Fn40146(m, dv, dw, dx, dy, l7)
	a = m.M
	b4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b4
	*D(p.Add(a, u(l0))) = dz
	goto a
N:
	if !(u(av) < 2146435072) {
		o = base.F64_sub(I, I)
		goto b
	}
	cs = Fn11984(m, I, z)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	ac = *D(p.Add(a, u(z)))
	switch cs & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	dc = Fn11982(m, ac, ab)
	a = m.M
	o = dc
	goto b
T:
	df = Fn11985(m, ac, ab, 1)
	a = m.M
	o = df
	goto b
S:
	de = Fn11982(m, ac, ab)
	a = m.M
	o = base.F64_neg(de)
	goto b
R:
	dd = Fn11985(m, ac, ab, 1)
	a = m.M
	o = base.F64_neg(dd)
	goto b
Q:
	dA = *D(p.Add(a, v(u(c))+296))
	*D(p.Add(a, v(u(c))+112)) = dA
	dB = *D(p.Add(a, v(u(c))+288))
	*D(p.Add(a, v(u(c))+120)) = dB
	dC = *D(p.Add(a, v(u(c))+280))
	*D(p.Add(a, v(u(c))+96)) = dC
	dD = *D(p.Add(a, v(u(c))+272))
	*D(p.Add(a, v(u(c))+104)) = dD
	dE = *D(p.Add(a, v(u(c))+264))
	*D(p.Add(a, v(u(c))+80)) = dE
	dF = *D(p.Add(a, v(u(c))+256))
	*D(p.Add(a, v(u(c))+88)) = dF
	r = base.F64_div(base.F64_add(base.F64_add(bj, bj), cE), d(3))
	*D(p.Add(a, v(u(c))+72)) = r
	be = c + 72
	cv = m.G0
	bf = 16
	S = cv - bf
	m.G0 = S
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = dG
	dH = Fn40150(m, S+8, c+80, c+112, c+96)
	a = m.M
	bv = Fn11979(m, base.F64_sqrt(dH))
	a = m.M
	dI = *D(p.Add(a, u(be)))
	m.G0 = S + bf
	*D(p.Add(a, v(u(c))+64)) = r
	dJ = Fn40151(m, c+112, c+80)
	a = m.M
	bw = Fn11979(m, base.F64_sqrt(dJ))
	a = m.M
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	L = base.F64_div(base.F64_mul(dK, base.F64_add(bw, bw)), r)
	cw = m.G0
	C = cw - 16
	m.G0 = C
	ax = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(L))>>32)) & 2147483647
	if 1072243195 < u(ax) {
		goto U
	}
	if u(ax) < 1044816030 {
		s = d(1)
		goto d
	}
	dL = Fn11982(m, L, d(0))
	a = m.M
	s = dL
d:
	m.G0 = C + 16
	N = base.F64_div(base.F64_mul(dI, base.F64_add(bv, bv)), r)
	cy = m.G0
	E = cy - 16
	m.G0 = E
	ay = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(N))>>32)) & 2147483647
	if 1072243195 < u(ay) {
		goto V
	}
	if u(ay) < 1044816030 {
		t = d(1)
		goto e
	}
	dQ = Fn11982(m, N, d(0))
	a = m.M
	t = dQ
e:
	m.G0 = E + 16
	k = base.F64_div(s, t)
	if base.F64_ge(k, d(1)) != 0 {
		aH = d(0)
		goto m
	}
	if base.F64_le(k, d(-1)) == 0 {
		goto W
	}
	aH = base.F64_mul(r, d(3.141592653589793))
m:
	*D(p.Add(a, v(u(c))+56)) = aH
	cA = m.G0
	bg = 16
	U = cA - bg
	m.G0 = U
	Fn40152(m, U, c+296, c+288, c+280, c+272)
	a = m.M
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	m.G0 = U + bg
	*D(p.Add(a, v(u(c))+48)) = dV
	*D(p.Add(a, u(c))) = r
	F = c + 8
	b5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8))) = b5
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = b5
	dW = *D(p.Add(a, u(c)))
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	aI = Fn11986(m, bF)
	a = m.M
	bG = Fn11986(m, bE)
	a = m.M
	aJ = Fn11987(m, bE)
	a = m.M
	aK = Fn11981(m, aJ, base.F64_mul(aI, bG))
	a = m.M
	aL = Fn11987(m, bF)
	a = m.M
	bH = Fn11981(m, base.F64_mul(bG, aL), base.F64_sqrt(base.F64_add(base.F64_mul(aI, aI), base.F64_mul(aJ, base.F64_mul(aJ, base.F64_mul(aL, aL))))))
	a = m.M
	ak = Fn11987(m, bH)
	a = m.M
	bI = base.F64_add(aK, base.F64_div(dX, dW))
	bJ = Fn11987(m, bI)
	a = m.M
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8)))
	aM = Fn11986(m, bI)
	a = m.M
	dZ = Fn11981(m, base.F64_mul(bJ, ak), aM)
	a = m.M
	d0 = Fn11987(m, aK)
	a = m.M
	d1 = Fn11986(m, aK)
	a = m.M
	d2 = Fn11981(m, base.F64_mul(ak, d0), d1)
	a = m.M
	al = base.F64_sub(base.F64_add(dY, dZ), d2)
	*D(p.Add(a, u(F))) = al
	aN = Fn11986(m, bH)
	a = m.M
	d3 = Fn11981(m, base.F64_mul(bJ, aN), base.F64_sqrt(base.F64_add(base.F64_mul(aM, base.F64_mul(aM, base.F64_mul(aN, aN))), base.F64_mul(ak, ak))))
	a = m.M
	*D(p.Add(a, v(u(F))+8)) = d3
	if base.F64_gt(al, d(3.141592653589793)) == 0 {
		goto X
	}
	bK = d(-6.283185307179586)
Y:
	*D(p.Add(a, u(F))) = base.F64_add(al, bK)
Z:
	bL = *D(p.Add(a, v(u(c))+296))
	bM = *D(p.Add(a, v(u(c))+288))
	bN = *D(p.Add(a, v(u(c))+8))
	bO = *D(p.Add(a, v(u(c))+16))
	cB = m.G0
	g = cB - 96
	m.G0 = g
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8))) = bM
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 8))) = bL
	*D(p.Add(a, v(u(g))+72)) = bN
	*D(p.Add(a, v(u(g))+64)) = bO
	Fn40141(m, g+48, bL, bM, bN, bO, l7)
	a = m.M
	cC = i(*B(p.Add(a, v(u(g))+56)))
	if cC != 1 {
		goto aa
	}
	d4 = *D(p.Add(a, v(u(g))+48))
	bP = d4
ab:
	m.G0 = g + 96
	*D(p.Add(a, u(c))) = bP
	cD = m.G0
	e = cD - 96
	m.G0 = e
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = ao
	az = e + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8))) = 4607182418800017408
	d6 = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(e))+40)) = d6
	aA = 0
	am = d(-1)
	bQ = d(0)
ac:
	Fn40089(m, e, c+296, c+288, e+40, c+224, l7)
	a = m.M
	base.MemoryCopy(m, e+56, e, i(40))
	bh = e + 56
	Fn30096(m, e, bh, az, c+280, c+272, l7)
	a = m.M
	d7 = *D(p.Add(a, v(u(e))+8))
	Fn40153(m, e, bh, az, c+264, c+256, l7)
	a = m.M
	d8 = *D(p.Add(a, v(u(e))+8))
	aO = base.F64_sub(d8, d7)
	*D(p.Add(a, v(u(e))+48)) = aO
	aP = *D(p.Add(a, u(e)))
	bR = *D(p.Add(a, v(u(e))+24))
	if base.F64_eq(bR, d(0)) != 0 {
		aQ = bQ
		bW = aO
		goto ad
	}
	d9 = *D(p.Add(a, v(u(e))+32))
	ea = Fn11987(m, aO)
	a = m.M
	*D(p.Add(a, u(e))) = base.F64_mul(ea, base.F64_div(d9, bR))
	bS = Fn40154(m, e+48, e)
	a = m.M
	eb = *D(p.Add(a, v(u(e))+40))
	bT = *D(p.Add(a, u(e)))
	bU = d(0)
	if base.F64_ne(bT, bU) != 0 {
		goto ae
	}
	bV = bU
af:
	*D(p.Add(a, v(u(e))+40)) = base.F64_sub(eb, bV)
	ec = *D(p.Add(a, v(u(e))+48))
	aQ = bS
	bW = ec
ad:
	bi = base.F64_eq(am, d(-1)) | base.F64_gt(am, aP)
	if bi != 0 {
		goto ag
	}
	bX = am
ah:
	*D(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = bX
	if bi == 0 {
		goto h
	}
	if base.F64_eq(bW, d(1.5707963267948966)) != 0 {
		goto h
	}
	if base.F64_eq(aQ, d(0)) != 0 {
		goto h
	}
	if u(aA) < 100 {
		aA = aA + 1
		am = aP
		bQ = aQ
		goto ac
	}
h:
	m.G0 = e + 96
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ej
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ek
	el = *J(p.Add(a, v(u(c))+312))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = el
	goto a
P:
	if !(u(aw) < 2146435072) {
		q = base.F64_sub(K, K)
		goto c
	}
	cu = Fn11984(m, K, A)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	ae = *D(p.Add(a, u(A)))
	switch cu & 3 {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	}
	dq = Fn11982(m, ae, ad)
	a = m.M
	q = dq
	goto c
ak:
	dt = Fn11985(m, ae, ad, 1)
	a = m.M
	q = dt
	goto c
aj:
	ds = Fn11982(m, ae, ad)
	a = m.M
	q = base.F64_neg(ds)
	goto c
ai:
	dr = Fn11985(m, ae, ad, 1)
	a = m.M
	q = base.F64_neg(dr)
	goto c
U:
	if !(u(ax) < 2146435072) {
		s = base.F64_sub(L, L)
		goto d
	}
	cx = Fn11984(m, L, C)
	a = m.M
	af = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	ag = *D(p.Add(a, u(C)))
	switch cx & 3 {
	default:
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	}
	dM = Fn11982(m, ag, af)
	a = m.M
	s = dM
	goto d
an:
	dP = Fn11985(m, ag, af, 1)
	a = m.M
	s = dP
	goto d
am:
	dO = Fn11982(m, ag, af)
	a = m.M
	s = base.F64_neg(dO)
	goto d
al:
	dN = Fn11985(m, ag, af, 1)
	a = m.M
	s = base.F64_neg(dN)
	goto d
V:
	if !(u(ay) < 2146435072) {
		t = base.F64_sub(N, N)
		goto e
	}
	cz = Fn11984(m, N, E)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	ai = *D(p.Add(a, u(E)))
	switch cz & 3 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	}
	dR = Fn11982(m, ai, ah)
	a = m.M
	t = dR
	goto e
aq:
	dU = Fn11985(m, ai, ah, 1)
	a = m.M
	t = dU
	goto e
ap:
	dT = Fn11982(m, ai, ah)
	a = m.M
	t = base.F64_neg(dT)
	goto e
ao:
	dS = Fn11985(m, ai, ah, 1)
	a = m.M
	t = base.F64_neg(dS)
	goto e
W:
	an = base.I64_reinterpret_f64(k)
	T = base.I32_wrap_i64(j(v(an)>>32)) & 2147483647
	if u(T) < 1072693248 {
		goto ar
	}
	if T+-1072693248|base.I32_wrap_i64(an) != 0 {
		goto as
	}
	if -1 < an {
		goto at
	}
	bx = d(3.141592653589793)
au:
	O = bx
f:
	aH = base.F64_mul(r, O)
	goto m
ar:
	if 1071644671 < u(T) {
		goto av
	}
	if u(T) < 1012924417 {
		bD = d(1.5707963267948966)
		goto n
	}
	n = base.F64_mul(k, k)
	O = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(k, base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), k), d(1.5707963267948966))
	goto f
as:
	O = base.F64_div(d(0), base.F64_sub(k, k))
	goto f
at:
	bx = d(0)
	goto au
n:
	O = bD
	goto f
av:
	if !(-1 < an) {
		by = d(1)
		l = base.F64_mul(base.F64_add(k, by), d(0.5))
		bz = base.F64_sqrt(l)
		bA = base.F64_sub(d(1.5707963267948966), base.F64_add(bz, base.F64_add(base.F64_mul(bz, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), by))), d(-6.123233995736766e-17))))
		O = base.F64_add(bA, bA)
		goto f
	}
	bB = d(1)
	h = base.F64_mul(base.F64_sub(bB, k), d(0.5))
	aG = base.F64_sqrt(h)
	aj = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aG) & -4294967296)
	bC = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bB)), aG), base.F64_div(base.F64_sub(h, base.F64_mul(aj, aj)), base.F64_add(aG, aj))), aj)
	bD = base.F64_add(bC, bC)
	goto n
X:
	if base.F64_le(al, d(-3.141592653589793)) == 0 {
		goto Z
	}
	bK = d(6.283185307179586)
	goto Y
aa:
	Fn30067(m, g+8, g+88, g+80, g+72, g+64, l7)
	a = m.M
	d5 = *D(p.Add(a, v(u(g))+8))
	bP = d5
	goto ab
ae:
	bV = base.F64_div(bS, bT)
	goto af
ag:
	bX = aP
	goto ah
}
func Fn43638(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, c, ab, D, ac, ad, ae, af, E, ag, ah, ai, aj, ak, al, F i
	var q, G, am, an, K, t, g, ao, w, ap, aq, ar, L, as, at, au i
	var av, l, d, aw, ax, ay, N, e, az, n, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, r, aQ, O, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, x, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, P, bi, bj, bk, bl, bm, bn i
	var bo, Q, R, bp, bq, br, y, s, bs, bt, T, f, bu, o, bv, bw i
	var bx, V, by, bz, bA, bB, bC, bD, bE, bF, z, bG, A, bH, bI, bJ i
	var W, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, C i
	var X, Y, bY, bZ, b0, b1, Z, b2, b3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ah, aj, at, aB, aE, aG, aI, aL, aN, aR, aU, aW, a1, bg, bs
	_, _, _ = bA, bQ, bS
	aa = m.G0
	c = aa - 784
	m.G0 = c
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4)))))
	if ab == 1 {
		C = 0
		goto f
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+776)), 0, 4))) = D
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 768, 8))) = X
	*I(p.Add(a, v(u(c))+764)) = D
	*J(p.Add(a, v(u(c))+756)) = X
	base.MemoryFill(m, c+216, i(0), i(537))
	Fn43630(m, c+36, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = i(*B(p.Add(a, v(u(c))+212)))
	if ad != 1 {
		goto o
	}
	ae = Fn7950(m, c+768, 1497305, 30)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	E = l0 + 1264
	ag = Fn9478(m, E)
	a = m.M
	ah = Fn7953(m, c+768, E, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn7953(m, c+768, 1498852, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
p:
	bt = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bt+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8964, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if bu == 3 {
		goto q
	}
r:
	bw = *I(p.Add(a, v(u(c))+768))
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if bx < 0 {
		goto s
	}
	V = c + 768
t:
	*I(p.Add(a, u(c))) = V
	Fn52178(m, 3809, 0, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	z = 1
g:
	Fn43557(m, c+36)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	A = z
u:
	bH = i(*S(p.Add(a, v(u(c))+207)))
	if -1 < bH {
		goto v
	}
	bI = *I(p.Add(a, v(u(c))+196))
	bJ = *I(p.Add(a, v(u(c))+204))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
v:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(c))+48)) = W
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(W+-12)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48+bK)), 0, 4))) = bL
	*I(p.Add(a, v(u(c))+60)) = 9686584
	bM = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+56)) = bM
	bN = i(*S(p.Add(a, v(u(c))+103)))
	if -1 < bN {
		goto w
	}
	bO = *I(p.Add(a, v(u(c))+92))
	bP = *I(p.Add(a, v(u(c))+100))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+60)) = 9686480
	bQ = Fn8423(m, c+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn8075(m, c+112)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn43557(m, c+36)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < bV {
		C = A
		goto f
	}
	bW = *I(p.Add(a, v(u(c))+768))
	bX = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
	C = A
f:
	m.G0 = c + 784
	return C & 1
d:
	bC = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < bD {
		goto x
	}
	bE = *I(p.Add(a, v(u(c))+768))
	bF = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
a:
	return 0
c:
	bz = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn43636(m, c+36)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto d
o:
	al = m.G1
	F = l0 + 1264
	q = l0 + 844
	G = c + 36
	am = *I(p.Add(a, v(u(c))+36))
	an = *I(p.Add(a, v(u(c))+40))
	if G == an {
		goto y
	}
	K = am
z:
	t = 0
	g = K
A:
	ao = *I(p.Add(a, v(u(c))+40))
	if g == ao {
		z = t
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 19, 1))))
	*I(p.Add(a, v(u(c))+32)) = 2039
	*I(p.Add(a, v(u(c))+28)) = 513227
	*I(p.Add(a, v(u(c))+24)) = q
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ar&15 != 0 {
		goto B
	}
	L = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if as == L {
		goto C
	}
B:
	at = Fn9547(m, q, 0)
	a = m.M
C:
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17708584, 4)))
	if aq < au {
		goto D
	}
	l = w + 8
E:
	d = Fn43639(m, av, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto h
	}
	if d != 0 {
		goto F
	}
	ax = Fn43631(m, l0, c+216, l, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	switch ax + 2 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	}
	aI = Fn7950(m, c+768, 1497305, 30)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = Fn9478(m, F)
	a = m.M
	aL = Fn7953(m, c+768, F, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = Fn7953(m, c+768, 1498852, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
I:
	y = g
	s = 4
i:
	bs = Fn9550(m, q)
	a = m.M
	if s == 0 {
		g = y
		goto A
	}
	switch s + -4 {
	case 0:
		goto p
	default:
	case 2:
		z = t
		goto g
	}
	A = t
	goto u
y:
	K = G
	goto z
j:
	y = g
	s = 6
	goto i
k:
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 4)))
	m.T0[bq].(func(*base.Module, i))(m, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	y = Q
	s = R
	goto i
l:
	bo = *I(p.Add(a, u(g)))
	Q = bo
	R = 0
	goto k
m:
	bi = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bi {
		goto J
	}
	bj = *I(p.Add(a, v(u(c))+12))
	bk = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
J:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	m.T0[bm].(func(*base.Module, i))(m, r)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if O != 0 {
		Q = g
		R = P
		goto k
	}
	goto l
K:
	P = 4
	goto m
h:
	bf = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn12971(m, c+24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto c
D:
	l = ap
	goto E
b:
	bb = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto L
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	m.T0[bd].(func(*base.Module, i))(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
L:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto h
F:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if aP != 1 {
		goto l
	}
	r = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = 0
	Fn43976(m, c+8, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto n
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O == 1 {
		goto M
	}
	P = 0
	goto m
H:
	aB = Fn7950(m, c+768, 1497466, 25)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn9478(m, l)
	a = m.M
	aE = Fn7953(m, c+768, l, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = Fn7953(m, c+768, 1498852, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto I
G:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(al+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8964, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if az == 3 {
		goto N
	}
	goto j
O:
	aA = 0
	*B(p.Add(a, v(u(N))+v(k[24]))) = b(aA)
	goto j
N:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = n
	*I(p.Add(a, v(u(e))+588)) = n
	*B(p.Add(a, v(u(e))+76)) = b(n)
	*H(p.Add(a, v(u(e))+68)) = h(n)
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = Y
	*I(p.Add(a, v(u(e))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = n
	goto O
n:
	a7 = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	m.T0[a9].(func(*base.Module, i))(m, r)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto b
M:
	aR = Fn7950(m, c+768, 1497434, 31)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	aT = Fn9478(m, l)
	a = m.M
	aU = Fn7953(m, c+768, l, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	aW = Fn7953(m, c+768, 1548846, 3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	aY = *I(p.Add(a, v(u(c))+12))
	aZ = i(*S(p.Add(a, v(u(c))+23)))
	if aZ < 0 {
		goto P
	}
	x = c + 12
Q:
	a0 = Fn9478(m, x)
	a = m.M
	a1 = Fn7953(m, c+768, x, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		goto K
	}
e:
	a3 = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < a4 {
		goto R
	}
	a5 = *I(p.Add(a, v(u(c))+12))
	a6 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto n
P:
	x = aY
	goto Q
S:
	bv = 0
	*B(p.Add(a, v(u(T))+v(k[24]))) = b(bv)
	goto r
q:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = o
	*I(p.Add(a, v(u(f))+588)) = o
	*B(p.Add(a, v(u(f))+76)) = b(o)
	*H(p.Add(a, v(u(f))+68)) = h(o)
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = Z
	*I(p.Add(a, v(u(f))+72)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = o
	goto S
s:
	V = bw
	goto t
}
func Fn45084(m *base.Module, l0 int32) {
	a := m.M
	var aU, c, O, l, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, P, ag, bd, ah, ai, F, be, e, q, bf i
	var aj, ak, bg, al, am, Q, y, R, z, T, f, an, r, d, bh, U i
	var ao, s, ap, t, bi, V, aq, ar, as, w, at, A, au, av, bj, G i
	var aw, ax, x, ay, W, az, aA, X, bk, bl, bm, bn, Y, aB, aC, aD i
	var H, g, h, n, Z, bo, bp, aE, C, aF, aG, bq, D, K, aH, br i
	var L, N, aI, aJ, bs, aa, bt, bu, ab, bv, bw, bx, aK, by, ac, bz i
	var bA, bB, aL, bC, bD, bE, bF, bG, bH, ad, bI, bJ, aM, bK, bL, bM i
	var bN, aN, bO, bP, aO, bQ, bR, bS, bT, aP, bU, bV, bW, bX, ae, bY i
	var bZ, b0, aQ, b1, af, b2, b3, b4, aR, b5, b6, o, b7, aS, b8, b9 i
	var ca i
	var cb, cc, E, cd, aT j
	_ = bj
	aU = m.G0
	c = aU - 80
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	l = Fn9646(m, c+68, 9359917)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 825, 1))))
	if aW&128 != 0 {
		goto h
	}
	Fn15659(m, c+66, O, 859426, 12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto i
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 66, 1))))
	if aY != 0 {
		goto h
	}
	Fn15659(m, c+64, O, 829635, 19)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto i
	}
	a7 = i(*B(p.Add(a, v(u(c))+64)))
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a8 {
		goto r
	}
	a9 = *I(p.Add(a, u(l)))
	ba = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
r:
	if a7&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+48)) = 829612
	Fn52178(m, 1227, 0, c+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
j:
	m.G0 = c + 80
	return
a:
	return
d:
	bc = *I(p.Add(a, v(u(l0))+1024))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 140, 4)))
	if P != 0 {
		goto s
	}
	ag = 0
	Fn52178(m, 1149, ag, ag)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto j
h:
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a4 {
		goto d
	}
	a5 = *I(p.Add(a, u(l)))
	a6 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
	goto d
i:
	a0 = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a1 {
		goto t
	}
	a2 = *I(p.Add(a, u(l)))
	a3 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
s:
	cc = *J(p.Add(a, v(u(l0))+1440))
	ah = *I(p.Add(a, v(u(l0))+1180))
	if ah != 0 {
		e = ah
		goto k
	}
	ai = 0
	F = Fn45408(m, 2, ai, 9359917)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if F == 0 {
		e = ai
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 1492, 4))) = l0
	*I(p.Add(a, v(u(l0))+1180)) = F
	e = F
k:
	q = Fn52206(m, base.I32_wrap_i64(j(v(base.I64_extend_i32_u(P)*3)>>2)), 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = aj
	if e == aj {
		goto l
	}
	if q == 0 {
		goto l
	}
	ak = *I(p.Add(a, v(u(l0))+1024))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 140, 4)))
	if bg == 0 {
		goto e
	}
	al = *I(p.Add(a, v(u(ak))+136))
	Q = al
	R = P
	T = al
	am = Q
	y = R
	z = T
u:
	f = z + y
	an = 0
	if y == an {
		g = am
		h = q
		n = an
		goto c
	}
	r = z
	d = q
m:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(bh)), 11013616, 1))))
	if U != -2 {
		goto v
	}
	ao = r + 1
	if ao != f {
		r = ao
		goto m
	}
	H = 0
f:
	g = f
	h = d
	n = H
c:
	if u(f) <= u(g) {
		C = g
		goto w
	}
	Z = g
x:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 11013616, 1))))
	if bp != 254 {
		goto y
	}
	aE = Z + 1
	if aE != f {
		Z = aE
		goto x
	}
	C = z + y
w:
	aF = h - q
	if n|base.B2i32(aF < 0) != 1 {
		goto z
	}
y:
	aG = 0
	Fn52178(m, 1575, aG, aG)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	Fn45649(m, e, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
A:
	*J(p.Add(a, v(u(l0))+1440)) = cc
	Fn9058(m, q)
	a = m.M
	goto j
l:
	*I(p.Add(a, v(u(c))+32)) = 1
	Fn52178(m, 1037, 1024, c+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	goto b
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if u(b7+-3) < 2 {
		goto b
	}
	aT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 608, 8))) = aT
	aS = 0
	*I(p.Add(a, v(u(o))+588)) = aS
	*B(p.Add(a, v(u(o))+76)) = b(aS)
	*I(p.Add(a, v(u(o))+72)) = 1
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 628, 4)))
	*I(p.Add(a, v(u(o))+624)) = b8
	*J(p.Add(a, base.MemoryEA(m, v(u(o+616)), 0, 8))) = aT
	goto b
n:
	aD = 1
	g = aC + aD
	h = d
	n = aD
	goto c
o:
	g = x
	h = d
	n = s
	goto c
B:
	g = x + 1
	h = Y
	n = 0
	goto c
v:
	s = 1
	if U < 0 {
		g = r
		h = d
		n = s
		goto c
	}
	ap = r + 1
	if u(f) <= u(ap) {
		aC = r
		goto n
	}
	t = ap
C:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(bi)), 11013616, 1))))
	if V != -2 {
		goto D
	}
	aq = t + 1
	if aq == f {
		H = s
		goto f
	}
	t = aq
	goto C
D:
	if !(0 <= V) {
		g = t
		h = d
		n = s
		goto c
	}
	ar = t + 1
	if !(u(ar) < u(f)) {
		as = 1
		g = t + as
		h = d
		n = as
		goto c
	}
	w = ar
E:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 11013616, 1))))
	if A != -2 {
		goto F
	}
	au = w + 1
	if au == f {
		H = s
		goto f
	}
	w = au
	goto E
F:
	av = V<<6 + U<<12
	bj = base.B2i32(A < 0)
	if A < 0 {
		goto G
	}
	G = av + A
	aw = -1
H:
	ax = w + 1
	if u(f) <= u(ax) {
		aC = w
		goto n
	}
	x = ax
I:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(ay)), 11013616, 1))))
	if W != -2 {
		goto J
	}
	az = x + 1
	if az == f {
		H = s
		goto f
	}
	x = az
	goto I
G:
	if at != 61 {
		g = w
		h = d
		n = s
		goto c
	}
	G = av
	aw = -2
	goto H
J:
	aA = G << 6
	if W < 0 {
		goto K
	}
	if A < 0 {
		goto o
	}
	X = aA + W
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(X)
	bk = i(u(X) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(bk)
	bl = i(u(X) >> 16)
	*B(p.Add(a, u(d))) = b(bl)
	Y = d + 3
L:
	aB = x + 1
	if u(aB) < u(f) {
		r = aB
		d = Y
		goto m
	}
	goto B
K:
	if ay != 61 {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aA)
	bm = i(u(G) >> 2)
	*B(p.Add(a, v(u(d))+1)) = b(bm)
	bn = i(u(G) >> 10)
	*B(p.Add(a, u(d))) = b(bn)
	Y = d + aw + 3
	goto L
z:
	if h == q {
		goto e
	}
	D = q
	E = base.I64_extend_i32_s(aF)
M:
	if E < 1 {
		goto N
	}
	if v(E) < 13 {
		goto O
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 9, 4)))
	if u(K) <= u(base.I32_wrap_i64(E)) {
		goto P
	}
O:
	aH = 0
	Fn52178(m, 1149, aH, aH)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
N:
	aR = *I(p.Add(a, v(u(l0))+1024))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 136, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 140, 4)))
	if u(C) < u(b5+b6) {
		Q = C
		R = z + y - C
		T = C
		am = Q
		y = R
		z = T
		goto u
	}
	goto e
Q:
	aQ = 0
	Fn52178(m, 1105, aQ, aQ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(e))+v(k[25])))
	if af == 0 {
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 4)))
	m.T0[b3].(func(*base.Module, i))(m, af)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+v(k[25]))) = 0
	goto b
P:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 14176, 4)))
	N = i(*B(p.Add(a, v(u(D))+4)))
	aI = N + -29
	if 10 < u(aI) {
		goto R
	}
	if i(1)<<(uint(aI)%32)&1039 != 0 {
		goto p
	}
R:
	switch N + -15 {
	case 0:
		goto S
	default:
	case 4:
		goto p
	}
	ac = Fn52568(m, base.I32_extend8_s(N))
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
	if bB < 0 {
		goto T
	}
	aL = ac
U:
	*I(p.Add(a, u(c))) = aL
	Fn52178(m, 1730, 0, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
V:
	aN = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 64, 4))) = l0
	bO = Fn44036(m, aN, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+68))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 20, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, aO)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 15 {
		goto q
	}
	aP = *I(p.Add(a, v(u(c))+68))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, aP)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 29 {
		goto q
	}
	ae = *I(p.Add(a, v(u(c))+68))
	if ae == 0 {
		goto W
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 40, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, ae)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
W:
	*I(p.Add(a, v(u(c))+68)) = 0
q:
	if bO == 0 {
		D = D + K
		E = E - base.I64_extend_i32_u(K)
		goto M
	}
	goto Q
X:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, aa)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
g:
	bI = Fn43988(m, D, K, ad, 0, c+68)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto V
	}
	aM = 0
	Fn52178(m, 1149, aM, aM)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
Y:
	bD = *I(p.Add(a, u(e)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 44, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i) i)(m, e, aa)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto X
	}
	bH = *I(p.Add(a, v(u(e))+v(k[26])))
	ad = bH
	goto g
p:
	if L != 0 {
		ad = L
		goto g
	}
	ab = Fn52568(m, N)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if bx < 0 {
		goto Z
	}
	aK = ab
aa:
	*I(p.Add(a, v(u(c))+16)) = aK
	Fn52178(m, 1609, 0, c+16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
S:
	if L != 0 {
		ad = L
		goto g
	}
	aJ = Fn52206(m, 312, 24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aa = Fn44066(m, aJ)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		goto Y
	}
	bu = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, aJ)
	a = m.M
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
Z:
	aK = bw
	goto aa
T:
	aL = bA
	goto U
}
func Fn45550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, bb, c, bc, at, h, bd, be, bf, bg, bh, bi, bj, l, s, au i
	var av, P, bk, Q, bl, bm, aw, ax, A, t, ay, az, R, aA, bn, T i
	var aB, bo, bp, bq, br, aC, bs, bt, C, w, d, bu, aD, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, D, bW, bX, U, aE, V, E, W i
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var ce, aF, e, cf, aG, cg, F, ch, aH, ci, aI, cj, ck, n, cl, aJ i
	var cm, aK, cn, co, o, cp, cq, cr, cs, ct, cu, cv, G, aL, cw, cx i
	var cy, cz, cA, cB, cC, cD, f, cE, cF, X, aM, cG, Y, aN, g, aO i
	var Z, cH, cI, cJ, aP, q, cK, aa, ab, cL, cM, ac, aQ, H, aR, ad i
	var aS, aT, aU, ae, cN, af, ag, cO, aV, ah, cP, ai, cQ, cR, cS, cT i
	var cU, cV, cW, cX, cY, aj, aW, r, K, aX, x, cZ, c0, ak, al, am i
	var aY, aZ, c1, c2, c3, c4, c5, c6, a0, L, y, a1, a2, an, a3, c7 i
	var ao, a4, c8, ap, c9, da, db, N, a5, O, z, a6, a7, aq, a8, dc i
	var ar, a9, dd i
	var de, df, ba, dg, dh, di, dj, dk j
	_, _, _, _, _, _, _, _, _ = bv, by, ch, cx, cy, cA, cS, cV, cX
	as = 0
	bb = m.G0
	c = bb - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9684, 1))) = b(as)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = as
	*J(p.Add(a, v(u(c))+116)) = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 17703612, 4)))
	at = l1 + 1516
	h = Fn9646(m, c+104, at)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Fn45515(m, c+40, bc, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto r
	}
	bj = i(*B(p.Add(a, v(u(c))+40)))
	l = c + 116
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if s == 0 {
		goto s
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if s == au {
		Q = s
		goto t
	}
	av = au
u:
	P = av + -64
	Fn45542(m, P)
	a = m.M
	if P != s {
		av = P
		goto u
	}
	bk = *I(p.Add(a, u(l)))
	Q = bk
t:
	*I(p.Add(a, v(u(l))+4)) = s
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, Q, bl-Q)
	a = m.M
	*I(p.Add(a, v(u(l))+8)) = 0
	*J(p.Add(a, u(l))) = 0
s:
	bm = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+116)) = bm
	df = *J(p.Add(a, v(u(c))+48))
	aw = 0
	*I(p.Add(a, v(u(c))+52)) = aw
	*J(p.Add(a, v(u(c))+120)) = df
	*J(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+24)) = c + 44
	ax = c + 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if t == aw {
		goto v
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if t == ay {
		T = t
		aB = A
		goto w
	}
	az = ay
x:
	R = az + -64
	Fn45542(m, R)
	a = m.M
	if R != t {
		az = R
		goto x
	}
	aA = *I(p.Add(a, u(ax)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	T = bn
	aB = aA
w:
	*I(p.Add(a, v(u(A))+4)) = t
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	Fn9018(m, T, bo-T)
	a = m.M
v:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bp {
		goto y
	}
	bq = *I(p.Add(a, u(h)))
	br = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
y:
	if bj&1 == 0 {
		goto z
	}
	N = 2
e:
	*I(p.Add(a, v(u(c))+40)) = c + 116
	a5 = c + 40
	O = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if z == 0 {
		goto A
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if z == a6 {
		ar = z
		a9 = O
		goto B
	}
	a7 = a6
C:
	aq = a7 + -64
	Fn45542(m, aq)
	a = m.M
	if aq != z {
		a7 = aq
		goto C
	}
	a8 = *I(p.Add(a, u(a5)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ar = dc
	a9 = a8
B:
	*I(p.Add(a, v(u(O))+4)) = z
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	Fn9018(m, ar, dd-ar)
	a = m.M
A:
	m.G0 = c + 128
	return N
h:
	c9 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < c9 {
		N = ap
		goto e
	}
	da = *I(p.Add(a, u(e)))
	db = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, da, db&2147483647)
	a = m.M
	N = ap
	goto e
b:
	c6 = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c + 116
	a0 = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if y == 0 {
		goto D
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if y == a1 {
		ao = y
		a4 = L
		goto E
	}
	a2 = a1
F:
	an = a2 + -64
	Fn45542(m, an)
	a = m.M
	if an != y {
		a2 = an
		goto F
	}
	a3 = *I(p.Add(a, u(a0)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ao = c7
	a4 = a3
E:
	*I(p.Add(a, v(u(L))+4)) = y
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	Fn9018(m, ao, c8-ao)
	a = m.M
D:
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	return 0
r:
	bf = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bg {
		goto G
	}
	bh = *I(p.Add(a, u(h)))
	bi = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto b
z:
	aC = l1 + 1710
	bs = *I(p.Add(a, v(u(c))+120))
	bt = *I(p.Add(a, v(u(c))+116))
	C = bt
	w = 0
H:
	if C == bs {
		aF = w
		goto I
	}
	d = Fn45519(m, c+40, C)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = aD
	ba = 0
	*J(p.Add(a, v(u(c))+104)) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aD
	*J(p.Add(a, v(u(c))+24)) = ba
	bv = Fn9696(m, c+104, c+52)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto i
	}
	bx = *I(p.Add(a, v(u(c))+64))
	by = Fn9696(m, c+24, c+84)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto i
	}
	bT = Fn7962(m, c+104, aC)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT == 0 {
		goto J
	}
	bV = i(*B(p.Add(a, v(u(c))+35)))
	V = bV
	E = w
	W = 1
j:
	if -1 < base.I32_extend8_s(V) {
		goto K
	}
	bY = *I(p.Add(a, v(u(c))+24))
	bZ = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
K:
	b0 = i(*S(p.Add(a, v(u(c))+115)))
	if -1 < b0 {
		goto L
	}
	b1 = *I(p.Add(a, v(u(c))+104))
	b2 = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
L:
	b3 = i(*S(p.Add(a, v(u(c))+95)))
	if -1 < b3 {
		goto M
	}
	b4 = *I(p.Add(a, v(u(c))+84))
	b5 = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
M:
	b6 = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < b6 {
		goto N
	}
	b7 = *I(p.Add(a, v(u(c))+68))
	b8 = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
N:
	b9 = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < b9 {
		goto O
	}
	ca = *I(p.Add(a, v(u(c))+52))
	cb = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
O:
	cc = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < cc {
		goto P
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ce = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
P:
	if W != 0 {
		C = C + 64
		w = E
		goto H
	}
	aF = E
I:
	if aF&1 != 0 {
		goto Q
	}
	N = 0
	goto e
i:
	bA = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bB {
		goto R
	}
	bC = *I(p.Add(a, v(u(c))+24))
	bD = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
R:
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 115, 1))))
	if -1 < bE {
		goto S
	}
	bF = *I(p.Add(a, v(u(c))+104))
	bG = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
S:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < bH {
		goto T
	}
	bI = *I(p.Add(a, v(u(d))+44))
	bJ = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
T:
	bK = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < bK {
		goto U
	}
	bL = *I(p.Add(a, v(u(d))+28))
	bM = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
U:
	bN = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bN {
		goto V
	}
	bO = *I(p.Add(a, v(u(d))+12))
	bP = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
V:
	bQ = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bQ {
		goto W
	}
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto b
J:
	D = i(*S(p.Add(a, v(u(c))+35)))
	bW = *I(p.Add(a, v(u(l1))+v(k[27])))
	if bx != bW {
		V = D
		E = w
		W = 1
		goto j
	}
	bX = *I(p.Add(a, v(u(c))+28))
	if D < 0 {
		goto X
	}
	U = D
Y:
	aE = 0
	V = D
	E = base.B2i32(U != aE) | w
	W = base.B2i32(U == aE)
	goto j
X:
	U = bX
	goto Y
Q:
	e = Fn9646(m, c+104, 1530958)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	aG = 0
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ch = base.B2i32(F < 0)
	if F < 0 {
		goto Z
	}
	aH = e
aa:
	ci = *I(p.Add(a, v(u(e))+4))
	if F < 0 {
		goto ab
	}
	aI = F
ac:
	cj = Fn28621(m, l0, aH, aI)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		aj = aG
		goto f
	}
	n = Fn28679(m, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if n == 0 {
		aj = aG
		goto f
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if aJ == 0 {
		goto ad
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	aK = m.T0[cm].(func(*base.Module, i) i)(m, n)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aK == 0 {
		goto k
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	o = Fn9646(m, c+40, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn7975(m, o, 0, 10)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto ae
	}
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cB {
		goto af
	}
	cC = *I(p.Add(a, u(o)))
	cD = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
af:
	if cq != 2 {
		aY = 0
		aZ = n
		goto l
	}
	f = Fn9626(m, c+40)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = 0
	aM = Fn64572(m, cF, 65536, X, X)
	a = m.M
	if aM == X {
		goto ag
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 1
ag:
	cG = *I(p.Add(a, u(f)))
	Y = 0
	aN = Fn64572(m, cG, 2, Y, Y)
	a = m.M
	if aN == Y {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 13683
ah:
	g = 43
ai:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if aO == 47 {
		goto m
	}
	if aO == 92 {
		goto m
	}
	g = g + -1
	goto ai
aj:
	ap = aY
	goto h
a:
	c2 = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < c3 {
		goto ak
	}
	c4 = *I(p.Add(a, u(e)))
	c5 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto b
Z:
	aH = cg
	goto aa
ab:
	aI = ci
	goto ac
l:
	Fn28624(m, aZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aj
n:
	if am == 0 {
		ap = al
		goto h
	}
	aY = al
	aZ = am
	goto l
f:
	if l0 != 0 {
		goto al
	}
	aW = 18366164
am:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if r != 1193 {
		goto an
	}
	ak = 0
o:
	al = ak
	am = aj
	goto n
k:
	aj = n
	goto f
ad:
	G = *I(p.Add(a, v(u(n))+24))
	aL = 2014
	if G == 0 {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4))) = aL
	cw = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	cx = Fn9472(m, G+85, cw)
	a = m.M
	cy = Fn9472(m, G+597, 1081172)
	a = m.M
ap:
	goto k
ae:
	cs = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ct {
		goto aq
	}
	cu = *I(p.Add(a, u(o)))
	cv = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
ao:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = aL
	cz = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	cA = Fn9472(m, 18366176, cz)
	a = m.M
	goto ap
m:
	Z = 0
	if g == 38 {
		goto ar
	}
	if g != 16 {
		q = Z
		goto g
	}
ar:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if cH != 112 {
		q = Z
		goto g
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if cI != 108 {
		q = Z
		goto g
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[31]))), 0, 1))))
	if cJ == 95 {
		goto as
	}
	aP = 0
at:
	q = aP
g:
	if q == 0 {
		goto p
	}
	cK = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, cK, 512, aa, aa)
	a = m.M
	if ab == aa {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = q
	cL = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = cL
p:
	cM = *I(p.Add(a, u(f)))
	ac = 0
	aQ = Fn64572(m, cM, 128, ac, ac)
	a = m.M
	if aQ == ac {
		goto au
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 322
au:
	H = 43
av:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+i(k[28]))), 0, 1))))
	if aR == 47 {
		goto q
	}
	if aR == 92 {
		goto q
	}
	ad = -1
	aS = H + ad
	if aS != ad {
		H = aS
		goto av
	}
	aT = ad
aw:
	aU = aT + 507898
	ae = 0
	cN = *I(p.Add(a, u(f)))
	af = Fn64572(m, cN, 64, ae, ae)
	a = m.M
	if af == ae {
		goto ax
	}
	if aU != 0 {
		goto ay
	}
	ag = 9359917
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = ag
	cO = Fn9478(m, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = cO
ax:
	aV = 103031
	ah = 0
	cP = *I(p.Add(a, u(f)))
	ai = Fn64572(m, cP, 256, ah, ah)
	a = m.M
	if ai == ah {
		goto aA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = aV
	cQ = Fn9478(m, aV)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = cQ
aA:
	cR = *I(p.Add(a, v(u(l1))+v(k[27])))
	*I(p.Add(a, v(u(c))+12)) = at
	*I(p.Add(a, v(u(c))+8)) = 9359917
	*I(p.Add(a, v(u(c))+4)) = cR
	*I(p.Add(a, u(c))) = aC
	cS = Fn9627(m, f, 13683, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto aB
	}
	cX = Fn9629(m, f)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	al = 3
	am = n
	goto n
as:
	aP = 305676
	goto at
aB:
	cU = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = Fn9629(m, f)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
q:
	aT = H
	goto aw
ay:
	ag = aU
	goto az
an:
	K = 1
	if 2001 < r {
		goto aC
	}
	switch r + -1159 {
	case 0, 2:
		x = K
		goto d
	case 1:
		goto c
	default:
	}
	if r == 1040 {
		x = K
		goto d
	}
	if r != 1053 {
		goto c
	}
	x = K
d:
	if x == 0 {
		goto aD
	}
	cZ = 1
	*B(p.Add(a, v(u(l1))+v(k[32]))) = b(cZ)
	ak = 2
	goto o
al:
	aW = l0 + 80
	goto am
aD:
	Fn45523(m, 15088, l0, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ak = 1
	goto o
c:
	x = 0
	goto d
aC:
	aX = r + -2002
	if 11 < u(aX) {
		goto c
	}
	if i(1)<<(uint(aX)%32)&2067 != 0 {
		x = K
		goto d
	}
	goto c
	goto c
}
func Fn48431(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, b, c, N, e, O, P, Q, R, T, U, V, W, f, X, g i
	var Y, d, D, E, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, h i
	var ak, k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, l, ax i
	var n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, o, aK, q i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, r, aX, s, aY i
	var F, G, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, t, ba, w i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, x, bn, y, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, z, bA, A, bB, H i
	var J, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, B, bN, C, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, K, bY, bZ, b0, b1, b2, b3 i
	var b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl j
	var cm, cn, co, cp j
	_, _, _, _ = P, bX, b0, b1
	L = m.G0
	b = L - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11046656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11046596
	e = Fn11138(m, b+68, 425521)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn12400(m, c+24, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto l
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto m
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
m:
	f = Fn11138(m, b+68, 964514)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = Fn11138(m, b+56, 871934)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	d = c + 8
	D = c + 48
	E = c + 60
	Fn46625(m, d, 0, f, g, D, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto n
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto o
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
o:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ai {
		goto p
	}
	aj = *I(p.Add(a, u(f)))
	Fn9058(m, aj)
	a = m.M
p:
	h = Fn11138(m, b+68, 848135)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = Fn11138(m, b+44, 872698)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	Fn46625(m, d, 1, h, k, D, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto q
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto r
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
r:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto s
	}
	aw = *I(p.Add(a, u(h)))
	Fn9058(m, aw)
	a = m.M
s:
	l = Fn11138(m, b+68, 966457)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = Fn11138(m, b+32, 872344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	Fn46625(m, d, 2, l, n, D, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto t
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto u
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
u:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto v
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
v:
	o = Fn11138(m, b+68, 929342)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = Fn11138(m, b+20, 323863)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	Fn46625(m, d, 3, o, q, D, E)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto w
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto x
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
x:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aV {
		goto y
	}
	aW = *I(p.Add(a, u(o)))
	Fn9058(m, aW)
	a = m.M
y:
	r = Fn11138(m, b+68, 848158)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = Fn11138(m, b+8, 1427175)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	F = c + 72
	G = c + 84
	Fn46625(m, d, 0, r, s, F, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto z
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto A
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
A:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto B
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
B:
	t = Fn11138(m, b+68, 966473)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = Fn11138(m, b+8, 1431947)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	Fn46625(m, d, 1, t, w, F, G)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto C
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto D
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
D:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bl {
		goto E
	}
	bm = *I(p.Add(a, u(t)))
	Fn9058(m, bm)
	a = m.M
E:
	x = Fn11138(m, b+68, 966426)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = Fn11138(m, b+8, 1437371)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto i
	}
	Fn46625(m, d, 2, x, y, F, G)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto F
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto G
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
G:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < by {
		goto H
	}
	bz = *I(p.Add(a, u(x)))
	Fn9058(m, bz)
	a = m.M
H:
	z = Fn11138(m, b+68, 964496)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	A = Fn11138(m, b+8, 1437942)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto j
	}
	H = c + 96
	J = c + 108
	Fn46625(m, d, 0, z, A, H, J)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto I
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bJ {
		goto J
	}
	bK = *I(p.Add(a, u(A)))
	Fn9058(m, bK)
	a = m.M
J:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto K
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
K:
	B = Fn11138(m, b+68, 966444)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	C = Fn11138(m, b+8, 1438823)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto k
	}
	Fn46625(m, d, 1, B, C, H, J)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto L
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < b2 {
		goto M
	}
	b3 = *I(p.Add(a, u(C)))
	Fn9058(m, b3)
	a = m.M
M:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < b4 {
		goto N
	}
	b5 = *I(p.Add(a, u(B)))
	Fn9058(m, b5)
	a = m.M
N:
	m.G0 = b + 80
	return c
b:
	return 0
a:
	bW = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bX = 11046656
	K = *I(p.Add(a, base.MemoryEA(m, 11046656, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = K
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(K+-60)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, 11046656, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bY)), 0, 4))) = bZ
	b0 = Fn46627(m, c+160)
	a = m.M
	b1 = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto b
l:
	R = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto O
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
O:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
c:
	ad = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ae {
		goto P
	}
	af = *I(p.Add(a, u(f)))
	Fn9058(m, af)
	a = m.M
P:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
n:
	aa = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto Q
	}
	ac = *I(p.Add(a, u(g)))
	Fn9058(m, ac)
	a = m.M
Q:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto c
d:
	aq = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto R
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
R:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
q:
	an = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ao {
		goto S
	}
	ap = *I(p.Add(a, u(k)))
	Fn9058(m, ap)
	a = m.M
S:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto d
e:
	aD = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto T
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
T:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
t:
	aA = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aB {
		goto U
	}
	aC = *I(p.Add(a, u(n)))
	Fn9058(m, aC)
	a = m.M
U:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto e
f:
	aQ = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto V
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
V:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
w:
	aN = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aO {
		goto W
	}
	aP = *I(p.Add(a, u(q)))
	Fn9058(m, aP)
	a = m.M
W:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto f
g:
	a3 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto X
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
X:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
z:
	a0 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a1 {
		goto Y
	}
	a2 = *I(p.Add(a, u(s)))
	Fn9058(m, a2)
	a = m.M
Y:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto g
h:
	bg = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto Z
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
Z:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
C:
	bd = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < be {
		goto aa
	}
	bf = *I(p.Add(a, u(w)))
	Fn9058(m, bf)
	a = m.M
aa:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto h
i:
	bt = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto ab
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
ab:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
F:
	bq = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto ac
	}
	bs = *I(p.Add(a, u(y)))
	Fn9058(m, bs)
	a = m.M
ac:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto i
j:
	bG = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto ad
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
ad:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
I:
	bD = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bE {
		goto ae
	}
	bF = *I(p.Add(a, u(A)))
	Fn9058(m, bF)
	a = m.M
ae:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto j
k:
	bT = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bU {
		goto af
	}
	bV = *I(p.Add(a, u(B)))
	Fn9058(m, bV)
	a = m.M
af:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
L:
	bQ = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bR {
		goto ag
	}
	bS = *I(p.Add(a, u(C)))
	Fn9058(m, bS)
	a = m.M
ag:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto k
}
func Fn53973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, bN, bO, aI, d, bP, bQ, k, bR, bS, aJ, bT, ak, bU, bV, R i
	var al, bW, am, bX, T, aK, aL, aM, aN, bY, an, aO, aP, bZ, b0, aQ i
	var aR, aS, U, b1, ao, b2, aT, ap, aU, b3, V, b4, W, X, Y, Z i
	var aa, ab, y, l, K, z, aV, aW, b5, b6, aX, ac, b7, b8, aY, L i
	var aZ, b9, ca, a0, cb, aq, cc, A, a1, cd, ce, a2, cf, ar, a3, a4 i
	var cg, ch, a5, a6, a7, ci, a8, as, a9, C, D, N, cj, ck, ba, cl i
	var cm, cn, E, F, bb, bc, bd, ad, co, at, cp, be, au, bf, cq, ae i
	var cr, O, P, av, af, aw, ax, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, ay, ag, e, G, c, b, n, f, o, cs, az, ct, cu, br i
	var aA, ah, Q, q, bs, bt, bu, cv, cw, bv, cx, bw, cy, bx, cz, cA i
	var by, cB, bz, cC, bA, J, cD, ai, aB, bB, cE, aC, aD, cF, bC, cG i
	var bD, cH, cI, cJ, cK, bE, bF, aE, bG, bH, bI, aF, bJ, aG, aj, bK i
	var r, s, t, g, w, h, x, cL, bL, cM, cN i
	var bM, cO j
	if l1 == 0 {
		goto v
	}
	aH = l0 + -1
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bO&67108864 != 0 {
		goto w
	}
	aI = 10
x:
	d = i(u(bN)>>(uint(aI)%32)) & 1023
	bP = *I(p.Add(a, v(u(l2))+20))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 48, 4)))
	k = Fn53994(m, l2, l0, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if bQ&1 != 0 {
		goto y
	}
	if k != 5 {
		goto z
	}
	bS = *I(p.Add(a, v(u(l2))+44))
	y = d
	l = aH
	K = bS & 1023
	z = 255
c:
	aV = l - i(u(K+7)>>3)
	aW = 1
	b5 = *I(p.Add(a, v(u(l2))+20))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 48, 1))))
	if b6&aW != 0 {
		bg = y
		bh = l
		bi = k
		bj = z
		bk = aV
		goto j
	}
	if u(k) < 2 {
		goto A
	}
	aX = k
B:
	bl = y
	bm = l
	bn = aX
	bo = z
	bp = aV
	bq = aW
C:
	ay = 0
	ag = ay
	e = bm
	G = bo
	c = bp
	b = ay
	n = ay
	f = 1
D:
	o = ag & 65535
	cs = *I(p.Add(a, v(u(l2))+44))
	az = cs & 67108864
	if az == 0 {
		br = o
		goto E
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(ct+o<<1)), 0, 2))))
	br = cu
E:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	ah = aA + br*12
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	switch bn {
	case 0, 1:
		goto F
	case 2, 4:
		q = G
		goto k
	case 3:
		goto G
	default:
		J = G
	}
f:
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 5, 1))))
	if cD&1 != 0 {
		aC = e
		aD = f
		goto l
	}
	if f&255 == 0 {
		goto H
	}
	ai = e
	aB = f
I:
	bB = aB << 1
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if aB&cE == 0 {
		aC = ai
		aD = bB
		goto l
	}
	r = ai
	s = J
	t = b | -2147483648
	g = c
	w = b
	h = n
	x = bB
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+12+o<<2)), 0, 4))) = t
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bL = ag + 1
	if u(bL&65535) < u(cL) {
		ag = bL
		e = r
		G = s
		c = g
		b = w
		n = h
		f = x
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = g ^ -1 + l0 | h | -2147483648
	return
J:
	Fn58989(m, 1427498, 340950, 953)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 1427498, 340950, 1029)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	bq = 0
	goto C
v:
	ac = l0 + -6
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if b8&67108864 != 0 {
		goto L
	}
	aY = 10
M:
	L = i(u(b7)>>(uint(aY)%32)) & 1023
	aZ = Fn53994(m, l2, l0, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	switch aZ {
	default:
	case 1:
		goto N
	case 2, 4:
		goto O
	case 3:
		goto P
	case 5:
		goto Q
	}
	ad = *I(p.Add(a, v(u(l2))+44))
	if ad&33554432 == 0 {
		goto R
	}
	at = i(u(ad)>>10) & 1023
m:
	cp = *I(p.Add(a, v(u(l2))+20))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 52, 4)))
	au = 1023
	bf = 10
	cq = *I(p.Add(a, v(u(l2))+40))
	O = i(u(be)>>20)&au - i(u(be)>>(uint(bf)%32))&au + i(u(cq)>>(uint(bf)%32))&au
	P = at
d:
	av = O
	af = ac
	aw = P
	ax = 255
n:
	bg = av
	bh = af
	bi = aZ
	bj = ax
	bk = af - i(u(aw&65535+7)>>3)
	goto j
w:
	aI = 20
	goto x
b:
	return
y:
	if k != 5 {
		goto S
	}
	bV = *I(p.Add(a, v(u(l2))+44))
	y = d
	l = aH
	K = bV & 1023
	z = 255
	goto c
z:
	aJ = l0 + -2
	if i(1)<<(uint(k)%32)&11 != 0 {
		bT = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 2))))
		y = d
		l = aJ
		K = bT
		z = 255
		goto c
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if 65 <= u(ak) {
		goto J
	}
	bU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+ak<<2)), 76, 2))))
	y = d
	l = l0 + -3
	K = bU
	z = ak
	goto c
S:
	R = l0 + -2
	switch k {
	default:
	case 1:
		goto T
	case 2, 4:
		goto U
	case 3:
		goto V
	}
	U = *I(p.Add(a, v(u(l2))+44))
	if U&33554432 == 0 {
		goto W
	}
	ao = i(u(U)>>10) & 1023
o:
	b2 = *I(p.Add(a, v(u(l2))+20))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 52, 4)))
	ap = 1023
	aU = 10
	b3 = *I(p.Add(a, v(u(l2))+40))
	W = i(u(aT)>>20)&ap - i(u(aT)>>(uint(aU)%32))&ap + i(u(b3)>>(uint(aU)%32))&ap
	X = ao
g:
	Y = W
	Z = R
	aa = 255
	ab = X
h:
	y = Y
	l = Z
	K = ab & 65535
	z = aa
	goto c
V:
	V = *I(p.Add(a, v(u(l2))+44))
	if V&33554432 == 0 {
		goto X
	}
	W = d
	X = i(u(V)>>10) & 1023
	goto g
T:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if am < 0 {
		goto Y
	}
	T = am
	aK = -1
Z:
	aL = R + aK
	aM = 255
	if T != 0 {
		goto aa
	}
	aN = 0
	Y = aN
	Z = aL
	aa = aM
	ab = aN
	goto h
U:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if 65 <= u(al) {
		goto K
	}
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+al<<2)), 76, 2))))
	Y = d
	Z = l0 + -3
	aa = al
	ab = bW
	goto h
Y:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	T = am&127<<8 | bX
	aK = -2
	goto Z
aa:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	an = bY
	aO = 0
	aP = T & 65535
ab:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	aQ = -1
	aR = i(u(b0^aQ)>>8)&1 + aO
	aS = aP + aQ
	if aS != 0 {
		an = an + 12
		aO = aR
		aP = aS
		goto ab
	}
	Y = T
	Z = aL
	aa = aM
	ab = aR
	goto h
W:
	if U&67108864 != 0 {
		b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 2))))
		ao = b1
		goto o
	}
	ao = U & 1023
	goto o
X:
	if V&67108864 != 0 {
		b4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 2))))
		W = d
		X = b4
		goto g
	}
	W = d
	X = V & 1023
	goto g
A:
	aX = 3
	goto B
L:
	aY = 20
	goto M
P:
	ae = *I(p.Add(a, v(u(l2))+44))
	if ae&33554432 == 0 {
		goto ac
	}
	O = L
	P = i(u(ae)>>10) & 1023
	goto d
N:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aq < 0 {
		goto ad
	}
	A = aq
	a1 = -1
ae:
	cd = i(*B(p.Add(a, v(u(l2))+47)))
	if cd&4 == 0 {
		goto af
	}
	ce = *I(p.Add(a, v(u(l2))+40))
	a2 = ce & 1023
	if a2 != 0 {
		goto ag
	}
ah:
	bd = 0
ai:
	av = A
	af = ac + a1
	aw = bd
	ax = 255
	goto n
O:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+a0<<2)), 76, 2))))
	av = L
	af = l0 + -7
	aw = cb
	ax = a0
	goto n
Q:
	ca = *I(p.Add(a, v(u(l2))+44))
	O = L
	P = ca & 1023
	goto d
ad:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-7)), 0, 1))))
	A = aq&127<<8 | cc
	a1 = -2
	goto ae
p:
	bd = bc
	goto ai
ag:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	a8 = 0
	as = ci
	a9 = a2
	C = a8
	D = a8
aj:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 1))))
	if u((cj+-1)&255) < 254 {
		E = C
		F = D
		goto e
	}
	ck = *I(p.Add(a, v(u(N))+16))
	ba = ck & 32767
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 21, 1))))
	if 253 < u((cl+-1)&255) {
		goto ak
	}
	if u(A) <= u(ba) {
		E = C
		F = D
		goto e
	}
	cm = *I(p.Add(a, v(u(N))+4))
	E = i(u(cm^-1)>>8)&1 + C
	F = D
e:
	bb = a9 + -1
	if bb != 0 {
		as = as + 12
		a9 = bb
		C = E
		D = F
		goto aj
	}
	bc = E + F
	goto p
af:
	if A == 0 {
		goto ah
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	ar = cf
	a3 = A
	a4 = 0
al:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	a5 = -1
	a6 = i(u(ch^a5)>>8)&1 + a4
	a7 = a3 + a5
	if a7 != 0 {
		ar = ar + 12
		a3 = a7
		a4 = a6
		goto al
	}
	bc = a6
	goto p
ak:
	if u(A) <= u(ba) {
		E = C
		F = D
		goto e
	}
	cn = *I(p.Add(a, v(u(N))+4))
	E = C
	F = i(u(cn^-1)>>8)&1 + D
	goto e
R:
	if ad&67108864 != 0 {
		co = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 2))))
		at = co
		goto m
	}
	at = ad & 1023
	goto m
ac:
	if ae&67108864 != 0 {
		cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 2))))
		O = L
		P = cr
		goto d
	}
	O = L
	P = ae & 1023
	goto d
q:
	r = e
	s = bK
	t = b | 536870912
	g = c
	w = b
	h = n
	x = f
	goto a
F:
	if u(ag&65535) < u(bl&65535) {
		J = G
		goto f
	}
	if az == 0 {
		by = o
		goto am
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(cz+o<<1)), 0, 2))))
	by = cA
am:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+by*12)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	if bz == 0 {
		bK = G
		goto q
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	if cC == -1 {
		goto an
	}
	bA = 536870912
ao:
	r = e
	s = G
	t = bA | b
	g = c
	w = b
	h = n
	x = f
	goto a
k:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 21, 1))))
	bt = q & 255
	if u(bt) < u(bs) {
		goto r
	}
	if 253 < u((bs+-1)&255) {
		goto r
	}
	r = e
	s = q
	t = b | 268435456
	g = c
	w = b
	h = n
	x = f
	goto a
G:
	q = 0
	goto k
r:
	bu = i(*B(p.Add(a, v(u(Q))+20)))
	if u(bu) <= u(bt) {
		J = q
		goto f
	}
	if 253 < u((bu+-1)&255) {
		J = q
		goto f
	}
	if az == 0 {
		bv = o
		goto ap
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(cv+o<<1)), 0, 2))))
	bv = cw
ap:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aA+bv*12)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	if bw == 0 {
		bK = q
		goto q
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	if cy == -1 {
		goto aq
	}
	bx = 536870912
ar:
	r = e
	s = q
	t = bx | b
	g = c
	w = b
	h = n
	x = f
	goto a
aq:
	bx = -1610612736
	goto ar
an:
	bA = -1610612736
	goto ao
l:
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 2))))
	bC = ah + 10
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))))
	bD = cF | cG<<16
	if bD&4190208 == 0 {
		goto s
	}
	if bq == 0 {
		bE = bD
		goto as
	}
	cH = Fn53940(m, Q, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if cH == 0 {
		goto s
	}
	cJ = i(*H(p.Add(a, v(u(ah))+8)))
	cK = i(*B(p.Add(a, u(bC))))
	bE = cJ | cK<<16
as:
	aG = c
	aj = b + i(u(bE)>>12)&1023
t:
	r = aC
	s = J
	t = aj
	g = aG
	w = aj
	h = n
	x = aD
	goto a
H:
	ai = e + -1
	aB = 1
	goto I
s:
	bF = c + -1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if bG&16711680 != 0 {
		goto u
	}
	bH = bG & 255
	switch bH + -14 {
	case 0, 2:
		goto u
	case 1:
		goto i
	default:
	}
	if bH != 5 {
		goto i
	}
u:
	if -1 < base.I32_extend8_s(aE) {
		goto i
	}
	bI = c + -2
	bM = base.I64_extend_i32_u(aE)
	cO = j(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	aF = base.I32_wrap_i64(bM<<8|cO)&16383 + b
	if bM&64 == 0 {
		aG = bI
		aj = aF
		goto t
	}
	bJ = 1073741824
	r = aC
	s = J
	t = aF | bJ
	g = bI
	w = aF
	h = bJ
	x = aD
	goto a
i:
	aG = bF
	aj = b + aE
	goto t
}
func Fn54537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, bq, c, ai, t, Q, br, R, bs, aj, aB, ak, aC, aD, aE, aF i
	var bt, bu, aG, aH, aI, q, bv, bw, n, C, bx, S, by, aJ, aK, D i
	var E, bz, al, bA, aL, G, bB, am, bC, g, d, bD, bE, r, bF, aM i
	var aN, T, K, bG, an, bH, aO, L, l, bI, aP, bJ, bK, aQ, bL, aR i
	var aS, z, bM, bN, bO, s, w, bP, V, aT, bQ, bR, ao, W, bS, e i
	var aU, bT, bU, ap, aq, bV, aV, bW, bX, bY, bZ, aW, aX, aY, aZ, b0 i
	var X, Y, Z, b1, b2, aa, a0, x, ab, ac, ad, b3, N, ae, b4, b5 i
	var b6, b7, b8, ar, af, a1, o, a2, b9, y, O, a3, a4, as, ca, a5 i
	var ag, a6, cb, at, cc, cd, P, ah, au, ce, a7, a8, cf, a9, ba, bb i
	var bc, cg, bd, av, be, ch, bf, ci, cj, ck, cl, A, cm, cn, co, bg i
	var aw, cp, cq, cr, bh, cs, ct, ax, bi, ay, bj, bk, bl i
	var bm, cu, cv, cw, az, bn, cx, cy j
	var bo, bp, cz f
	_, _, _, _ = bD, b1, ci, cp
	aA = 0
	bm = 0
	bq = m.G0
	c = bq - 48
	m.G0 = c
	ai = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = bm
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1065353216
	t = aA
	Q = aA
g:
	if u(t) < u(l3) {
		goto A
	}
	br = *I(p.Add(a, v(u(c))+24))
	R = br
B:
	if R != 0 {
		goto C
	}
	Fn57643(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = c + 16
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if aB == 0 {
		goto D
	}
	ak = aB
E:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	Fn9058(m, ak)
	a = m.M
	if aC != 0 {
		ak = aC
		goto E
	}
D:
	aD = *I(p.Add(a, u(aj)))
	aE = 0
	*I(p.Add(a, u(aj))) = aE
	if aD == aE {
		goto F
	}
	Fn9058(m, aD)
	a = m.M
F:
	m.G0 = c + 48
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ct = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = c + 16
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	if bi == 0 {
		goto G
	}
	ay = bi
H:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
	if bj != 0 {
		ay = bj
		goto H
	}
G:
	bk = *I(p.Add(a, u(ax)))
	bl = 0
	*I(p.Add(a, u(ax))) = bl
	if bk == bl {
		goto I
	}
	Fn9058(m, bk)
	a = m.M
I:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
i:
	return
A:
	aG = t << 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2+aG)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = aH
	aI = l1 + aG
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = q
	bv = 0
	cu = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	cv = base.I64_rem_u_s(base.I64_extend_i32_u(q)*1048577+base.I64_extend_i32_u(i(u(aH)>>6))^1653893711, cu)
	bw = *I(p.Add(a, k[33]))
	n = *I(p.Add(a, v(u(c))+20))
	if n == bv {
		G = Q
		goto c
	}
	C = base.B2i32(1 < u(base.I32_popcnt(n)))
	if 1 < u(base.I32_popcnt(n)) {
		goto J
	}
	S = (n + -1) & q
k:
	by = *I(p.Add(a, v(u(c))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(by+S<<2)), 0, 4)))
	if aJ == 0 {
		G = C
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if aK == 0 {
		G = C
		goto c
	}
	D = aK
K:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == q {
		goto L
	}
	if 1 < u(base.I32_popcnt(n)) {
		goto M
	}
	al = E & (n + -1)
l:
	if al == S {
		goto m
	}
	G = C
c:
	bB = *I(p.Add(a, k[34]))
	am = Fn53429(m, bB, q, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = *I(p.Add(a, u(aI)))
	d = *I(p.Add(a, v(u(c))+20))
	if d == 0 {
		L = G
		goto d
	}
	bD = base.B2i32(1 < u(base.I32_popcnt(d)))
	if 1 < u(base.I32_popcnt(d)) {
		goto N
	}
	r = (d + -1) & g
n:
	bF = *I(p.Add(a, v(u(c))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bF+r<<2)), 0, 4)))
	if aM == 0 {
		L = r
		goto d
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 0 {
		L = r
		goto d
	}
	T = aN
O:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if K == g {
		goto P
	}
	if 1 < u(base.I32_popcnt(d)) {
		goto Q
	}
	an = K & (d + -1)
o:
	if an == r {
		goto p
	}
	L = r
d:
	l = Fn9055(m, 16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if l != 0 {
		goto R
	}
	aP = Fn9036(m, 4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = 9706628
	Fn9040(m, aP, 9706744, 3542)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto h
C:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if aF == 0 {
		goto S
	}
	Fn53430(m, aF)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
S:
	bu = *I(p.Add(a, u(R)))
	R = bu
	goto B
j:
	if ah != 0 {
		goto T
	}
	au = 0
	Fn56623(m, au, c+8, au, au)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	t = t + 1
	Q = P
	goto g
e:
	a3 = *I(p.Add(a, v(u(c))+16))
	a4 = a3 + O<<2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	if as != 0 {
		goto U
	}
	ca = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(l))) = ca
	*I(p.Add(a, v(u(c))+24)) = l
	*I(p.Add(a, u(a4))) = ai
	a5 = *I(p.Add(a, u(l)))
	if a5 == 0 {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	a6 = y + -1
	if y&a6 != 0 {
		goto V
	}
	at = ag & a6
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+at<<2)), 0, 4))) = l
q:
	cd = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = cd + 1
	P = O
	ah = am
	goto j
f:
	a2 = o + -1
	if o&a2 != 0 {
		goto W
	}
	y = o
	O = a2 & g
	goto e
X:
	aZ = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = aq
	if aZ == 0 {
		X = aq
		goto Y
	}
	Fn9058(m, aZ)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+16))
	X = b0
Y:
	*I(p.Add(a, v(u(c))+20)) = e
	if ap == 0 {
		goto Z
	}
	base.MemoryFill(m, X, i(0), ap)
Z:
	Y = *I(p.Add(a, v(u(c))+24))
	if Y == 0 {
		goto s
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	b1 = base.B2i32(1 < u(base.I32_popcnt(e)))
	if 1 < u(base.I32_popcnt(e)) {
		goto aa
	}
	aa = Z & (e + -1)
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+aa<<2)), 0, 4))) = ai
	a0 = *I(p.Add(a, u(Y)))
	if a0 == 0 {
		goto s
	}
	x = a0
	ab = aa
	ac = Y
ab:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(base.I32_popcnt(e)) {
		goto ac
	}
	N = ad & (e + -1)
u:
	if N != ab {
		goto ad
	}
	ar = ab
	af = x
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if a1 != 0 {
		x = a1
		ab = ar
		ac = af
		goto ab
	}
s:
	o = e
	goto f
ae:
	aW = *I(p.Add(a, v(u(c))+16))
	aX = 0
	*I(p.Add(a, v(u(c))+16)) = aX
	if aW == aX {
		goto af
	}
	Fn9058(m, aW)
	a = m.M
af:
	aY = 0
	*I(p.Add(a, v(u(c))+20)) = aY
	o = aY
	goto f
ag:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	P = C
	ah = bZ
	goto j
J:
	if u(q) < u(n) {
		S = q
		goto k
	}
	bx = base.I32_rem_u_s(q, n)
	S = bx
	goto k
ah:
	G = C
	goto c
m:
	aL = *I(p.Add(a, u(D)))
	if aL != 0 {
		D = aL
		goto K
	}
	goto ah
L:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if bA == q {
		goto ag
	}
	goto m
M:
	if u(E) < u(n) {
		al = E
		goto l
	}
	bz = base.I32_rem_u_s(E, n)
	al = bz
	goto l
N:
	if u(g) < u(d) {
		r = g
		goto n
	}
	bE = base.I32_rem_u_s(g, d)
	r = bE
	goto n
ai:
	L = r
	goto d
p:
	aO = *I(p.Add(a, u(T)))
	if aO != 0 {
		T = aO
		goto O
	}
	goto ai
P:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if bH == g {
		P = r
		ah = am
		goto j
	}
	goto p
Q:
	if u(K) < u(d) {
		an = K
		goto o
	}
	bG = base.I32_rem_u_s(K, d)
	an = bG
	goto o
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = am
	*I(p.Add(a, v(u(l))+8)) = g
	*I(p.Add(a, v(u(l))+4)) = g
	aQ = 0
	*I(p.Add(a, u(l))) = aQ
	bo = *F(p.Add(a, v(u(c))+32))
	bL = *I(p.Add(a, v(u(c))+28))
	bp = base.F32_convert_i32_u(bL + 1)
	if d == aQ {
		goto aj
	}
	if base.F32_lt(base.F32_mul(bo, base.F32_convert_i32_u(d)), bp) == 0 {
		y = d
		O = L
		goto e
	}
aj:
	aR = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	aS = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bp, bo)))
	if u(aS) < u(aR) {
		goto ak
	}
	z = aS
al:
	if z == 1 {
		s = d
		w = 2
		goto w
	}
	if z&(z+-1) != 0 {
		goto am
	}
	s = d
	w = z
w:
	if u(s) < u(w) {
		e = w
		goto x
	}
	if u(s) <= u(w) {
		o = s
		goto f
	}
	bP = *I(p.Add(a, v(u(c))+28))
	cz = *F(p.Add(a, v(u(c))+32))
	V = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(bP), cz)))
	if u(s) < 3 {
		goto y
	}
	if 1 < u(base.I32_popcnt(s)) {
		goto y
	}
	if u(V) < 2 {
		goto an
	}
	aT = i(1) << (uint(32-base.I32_clz(V+-1)) % 32)
ao:
	ao = aT
ap:
	if u(ao) < u(w) {
		goto aq
	}
	W = ao
ar:
	if u(W) < u(s) {
		goto as
	}
	bS = *I(p.Add(a, v(u(c))+20))
	o = bS
	goto f
b:
	bY = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
ak:
	z = aR
	goto al
am:
	bM = Fn7927(m, z)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	bO = *I(p.Add(a, v(u(c))+20))
	s = bO
	w = bM
	goto w
x:
	if u(e) < 1073741824 {
		goto at
	}
	aU = Fn9036(m, 4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = 9706648
	Fn9040(m, aU, 9706704, 3542)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto h
y:
	bQ = Fn7927(m, V)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	ao = bQ
	goto ap
an:
	aT = V
	goto ao
as:
	if W == 0 {
		goto ae
	}
	e = W
	goto x
aq:
	W = w
	goto ar
at:
	ap = e << 2
	aq = Fn9055(m, ap)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if aq != 0 {
		goto X
	}
	aV = Fn9036(m, 4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = 9706628
	Fn9040(m, aV, 9706744, 3542)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto h
aa:
	if u(Z) < u(e) {
		aa = Z
		goto t
	}
	b2 = base.I32_rem_u_s(Z, e)
	aa = b2
	goto t
ac:
	if u(ad) < u(e) {
		N = ad
		goto u
	}
	b3 = base.I32_rem_u_s(ad, e)
	N = b3
	goto u
ad:
	ae = X + N<<2
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b4 == 0 {
		*I(p.Add(a, u(ae))) = ac
		ar = N
		af = x
		goto v
	}
	b5 = *I(p.Add(a, u(x)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = b5
	b6 = *I(p.Add(a, u(ae)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	*I(p.Add(a, u(x))) = b7
	b8 = *I(p.Add(a, u(ae)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4))) = x
	ar = ab
	af = ac
	goto v
W:
	if !(u(o) <= u(g)) {
		y = o
		O = g
		goto e
	}
	b9 = base.I32_rem_u_s(g, o)
	y = o
	O = b9
	goto e
U:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(l))) = cc
	*I(p.Add(a, u(as))) = l
	goto q
V:
	if u(ag) < u(y) {
		at = ag
		goto r
	}
	cb = base.I32_rem_u_s(ag, y)
	at = cb
	goto r
T:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 112, 4)))
	a8 = 6
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 1))))
	a9 = i(u(a7)>>(uint(a8)%32)) & 15
	if a9 != 0 {
		goto au
	}
	ba = 16384
av:
	bb = ba & 130560
	bc = cf<<16&-131072 | bb
	cg = *I(p.Add(a, u(c)))
	bd = i(u(a7)>>1) & 15
	if bd != 0 {
		goto aw
	}
	av = bc & 16645632
	be = bb
ax:
	*H(p.Add(a, v(u(c))+4)) = h(av)
	ch = i(u(av) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(ch)
	*I(p.Add(a, u(c))) = be | cg&-131072
	bf = bw + base.I32_wrap_i64(cv)*9120
	ci = base.AtomicFence(m)
ay:
	cj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bf, i(260), 4)))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 240, 4)))
	if u(cj) <= u(i(u(ck)>>1)) {
		goto az
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 500000000
	cl = m.G0
	A = cl - 16
	m.G0 = A
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	if az < 1 {
		goto z
	}
	bn = base.I64_div_u_s(az, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = bn
	cx = bn*3294967296 + az
	*U(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = u(cx)
	cm = m.G1
aA:
	cn = Fn9094(m, A, A)
	a = m.M
	if cn != -1 {
		goto z
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cm+28)), 0, 4)))
	if co == 27 {
		goto aA
	}
z:
	m.G0 = A + 16
	goto ay
au:
	ba = i(512) << (uint(a9) % 32)
	goto av
aw:
	av = bc | 131072
	be = i(512) << (uint(bd) % 32) & 130048
	goto ax
az:
	bg = 1
	aw = t + bg
	cp = Fn54531(m, c+40, l0&base.B2i32(aw == l3), 128, 132, c+8, c, bg)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if cr != 43 {
		t = aw
		Q = P
		goto g
	}
	bh = 0
	Fn56623(m, bh, c+8, c, bh)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	t = aw
	Q = P
	goto g
}
func Fn56522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a0, b, t, d, a1, a2, a3, f, ai, h, w, L, a4, N, aj, O i
	var P, a5, l, ak, al, x, Q, am, R, S, n, c, o, T, an, ao i
	var ap, y, z, A, a6, q, a7, a8, aq, C, a9, ba, bb, bc, ar, bd i
	var be, as, V, at, W, X, bf, Y, au, bg, av, bh, bi, bj, bk, bl i
	var bm, bn, e, Z, D, bo, aw, ax, bp, aa, ay, r, bq, az, aA, aB i
	var br, ab, aC, s, bs, aD, aE, g, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var aF, bR, bS, bT, bU, aG, bV, bW, bX, bY, aH, bZ, b0, b1, b2, aI i
	var b3, b4, b5, b6, aJ, b7, b8, b9, ca, cb, cc, aK, cd, ce, E, cf i
	var cg, ch, ci, cj, ck, aL, cl, cm, cn, co, cp, cq, F, cr, cs, ct i
	var cu, cv, cw, aM, cx, aN, G, cy, aO, cz, cA, cB, cC, ac, cD, aP i
	var aQ, ad, aR, ae, cE, aS, cF, cG, cH, cI, aT, H, cJ, cK, cL, cM i
	var aU, af, aV, ag, ah, cN, aW, cO, aX, K, cP, cQ, aY i
	var cR, cS, cT, aZ, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 j
	var c6, c7, c8, c9, da, db, dc, dd j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bx, bA, bE, bG, bJ, bM, bP, bT, bX, b1, b5, b9, cj, cv, cB
	_ = cH
	a0 = m.G0
	b = a0 - 1104
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	a1 = Fn15245(m, l0, 256)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		aY = 0
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1100, 4))) = 1216
	*I(p.Add(a, v(u(b))+1096)) = 507062
	cR = *J(p.Add(a, v(u(b))+1096))
	*J(p.Add(a, v(u(b))+56)) = cR
	Fn52839(m, 18459636, b+56)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	f = b + 1088
	*I(p.Add(a, v(u(b))+1084)) = f
	*J(p.Add(a, v(u(b))+1088)) = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18425184, 4)))
	if ai == 18425188 {
		goto n
	}
	h = ai
o:
	w = h + 16
	L = *I(p.Add(a, v(u(b))+1088))
	a4 = *I(p.Add(a, v(u(b))+1084))
	if f == a4 {
		x = f
		goto f
	}
	if L == 0 {
		goto p
	}
	N = L
q:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if aj != 0 {
		N = aj
		goto q
	}
	l = N
r:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(ak) < u(al) {
		x = l
		goto f
	}
	if ak != al {
		goto g
	}
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(cT) <= v(cS) {
		goto g
	}
	x = l
f:
	if L != 0 {
		goto s
	}
	*I(p.Add(a, v(u(b))+80)) = f
	A = f
h:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if a6 != 0 {
		goto t
	}
	q = Fn56524(m, b+1084, 1, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto u
	}
	base.MemoryCopy(m, q+16, w, i(48))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 0
	*I(p.Add(a, u(A))) = q
	bb = *I(p.Add(a, v(u(b))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = bb
	bc = *I(p.Add(a, v(u(b))+1084))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if ar == 0 {
		goto v
	}
	*I(p.Add(a, v(u(b))+1084)) = ar
v:
	bd = *I(p.Add(a, v(u(b))+1088))
	Fn13373(m, bd, q)
	a = m.M
	be = *I(p.Add(a, v(u(b))+1092))
	*I(p.Add(a, v(u(b))+1092)) = be + 1
t:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if as == 0 {
		goto w
	}
	V = as
x:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if at != 0 {
		V = at
		goto x
	}
	Y = V
y:
	if Y != 18425188 {
		h = Y
		goto o
	}
n:
	au = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, au, i(18459636), 4))), u(au))
	bg = base.AtomicLoad32_8u(m, i(0), i(18459664))
	if bg != 1 {
		goto z
	}
	av = 0
	base.AtomicStore32_8(m, av, i(18459664), av)
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = bk + 1
z:
	*I(p.Add(a, v(u(b))+1080)) = 1220
	*I(p.Add(a, v(u(b))+1076)) = 507062
	bl = *I(p.Add(a, k[36]))
	cX = *J(p.Add(a, v(u(b))+1076))
	*J(p.Add(a, v(u(b))+48)) = cX
	Fn52839(m, bl, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(b))+1084))
	e = bn
	Z = 0
A:
	if e == f {
		goto B
	}
	D = e + 16
	bo = 0
	aw = *I(p.Add(a, k[36]))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 88, 4)))
	if ax == bo {
		goto C
	}
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	bp = *I(p.Add(a, u(D)))
	aa = ax
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 100, 4)))
	if ay == 0 {
		goto E
	}
	r = ay
F:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if bq != bp {
		goto G
	}
	cZ = *J(p.Add(a, u(r)))
	if cZ == cY {
		g = r
		goto i
	}
G:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 348, 4)))
	if az != 0 {
		r = az
		goto F
	}
E:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 116, 4)))
	if aA != 0 {
		aa = aA
		goto D
	}
C:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 100, 4)))
	if aB == 0 {
		goto H
	}
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	br = *I(p.Add(a, u(D)))
	ab = aB
I:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 100, 4)))
	if aC == 0 {
		goto J
	}
	s = aC
K:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if bs != br {
		goto L
	}
	c1 = *J(p.Add(a, u(s)))
	if c1 == c0 {
		g = s
		goto i
	}
L:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 348, 4)))
	if aD != 0 {
		s = aD
		goto K
	}
J:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	if aE != 0 {
		ab = aE
		goto I
	}
H:
	g = 0
i:
	if g == 0 {
		goto M
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 33, 1))))
	if bt&64 != 0 {
		goto j
	}
	bu = *I(p.Add(a, v(u(g))+16))
	Fn53983(m, bu, b+672, 193, b+80, 584)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bx = Fn56519(m, bw, b+672)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bA = Fn56519(m, bz, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bD = *I(p.Add(a, v(u(g))+12))
	bE = Fn56526(m, bC, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
N:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, j, i) i)(m, aF, c3, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	c4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 32, 4)))
	bX = m.T0[bW].(func(*base.Module, i, j, i) i)(m, aG, c4, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	c6 = base.I64_div_s(c5, j(1000000))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 32, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, j, i) i)(m, aH, c6, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	c7 = j(*U(p.Add(a, v(u(e))+40)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 32, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, j, i) i)(m, aI, c7, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	c9 = base.I64_div_s(c8, j(1000000))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 32, 4)))
	b9 = m.T0[b8].(func(*base.Module, i, j, i) i)(m, aJ, c9, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(t))+4))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	aK = Fn14820(m, cb, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aK == 0 {
		goto O
	}
	ce = 0
	E = *I(p.Add(a, k[36]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(ce))
	cf = base.AtomicLoad32_8u(m, E, i(28))
	if cf != 1 {
		goto P
	}
	cg = 0
	base.AtomicStore32_8(m, E, i(28), cg)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn57688(m, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = ck + 1
P:
	aL = 0
	cl = Fn27328(m, l0, t, aK, 1, aL, aL)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(b))+76)) = 1276
	*I(p.Add(a, v(u(b))+72)) = 507062
	cn = *I(p.Add(a, k[36]))
	da = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+24)) = da
	Fn52839(m, cn, b+24)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
O:
	cp = base.I32_rem_u_s(Z, i(1000))
	if cp != 0 {
		goto j
	}
	cq = 0
	F = *I(p.Add(a, k[36]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), u(cq))
	cr = base.AtomicLoad32_8u(m, F, i(28))
	if cr != 1 {
		goto R
	}
	cs = 0
	base.AtomicStore32_8(m, F, i(28), cs)
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn57688(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	cw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = cw + 1
R:
	aM = Fn9143(m)
	a = m.M
	if aM != 0 {
		goto S
	}
T:
	*I(p.Add(a, v(u(b))+68)) = 1286
	*I(p.Add(a, v(u(b))+64)) = 507062
	cL = *I(p.Add(a, k[36]))
	dc = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+16)) = dc
	Fn52839(m, cL, b+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
j:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aU == 0 {
		goto U
	}
	af = aU
V:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aV != 0 {
		af = aV
		goto V
	}
	aW = af
W:
	e = aW
	Z = Z + 1
	goto A
e:
	m.G0 = b + 1104
	return aY
b:
	return 0
u:
	a8 = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = b + 1084
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4)))
	if C == 0 {
		goto X
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn56525(m, aq, a9)
	a = m.M
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn56525(m, aq, ba)
	a = m.M
	Fn9058(m, C)
	a = m.M
X:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto b
g:
	Q = b + 1088
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b+1084)), 4, 4)))
	if am != 0 {
		goto Y
	}
	y = Q
	z = Q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = y
	A = z
	goto h
p:
	O = f
Z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O == a5 {
		O = P
		goto Z
	}
	l = P
	goto r
s:
	*I(p.Add(a, v(u(b))+80)) = x
	A = x + 4
	goto h
Y:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	R = *I(p.Add(a, u(w)))
	n = Q
	o = am
	S = n
	c = o
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(R) < u(T) {
		goto aa
	}
	if R != T {
		goto l
	}
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(cU) <= v(aZ) {
		goto l
	}
aa:
	an = *I(p.Add(a, u(c)))
	if an != 0 {
		n = c
		o = an
		S = n
		c = o
		goto k
	}
	y = c
	z = c
	goto c
ab:
	y = c
	z = ao
	goto c
l:
	if u(T) < u(R) {
		goto ac
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(aZ) <= v(cV) {
		y = c
		z = S
		goto c
	}
ac:
	ao = c + 4
	ap = *I(p.Add(a, v(u(c))+4))
	if ap != 0 {
		n = ao
		o = ap
		S = n
		c = o
		goto k
	}
	goto ab
w:
	W = h
ad:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != bf {
		W = X
		goto ad
	}
	Y = X
	goto y
ae:
	aY = ac
	goto e
a:
	cO = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = b + 1084
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4)))
	if K == 0 {
		goto af
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn56525(m, aX, cP)
	a = m.M
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn56525(m, aX, cQ)
	a = m.M
	Fn9058(m, K)
	a = m.M
af:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto b
d:
	if l2 == 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+84)) = 335
	*I(p.Add(a, v(u(b))+80)) = 501121
	db = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+8)) = db
	Fn52839(m, 18459636, b+8)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = *I(p.Add(a, k[37]))
	aQ = 18425188
	if aP == aQ {
		goto ag
	}
	ad = aP
ah:
	aR = Fn53240(m, 18425184, ad)
	a = m.M
	Fn9058(m, ad)
	a = m.M
	if aR != aQ {
		ad = aR
		goto ah
	}
ag:
	ae = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ae, i(18459636), 4))), u(ae))
	cE = base.AtomicLoad32_8u(m, ae, i(18459664))
	if cE != 1 {
		goto m
	}
	aS = 0
	base.AtomicStore32_8(m, aS, i(18459664), aS)
	cF = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 0
	cI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = cI + 1
m:
	aT = b + 1084
	H = *I(p.Add(a, v(u(b))+1088))
	if H == 0 {
		goto ai
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn56525(m, aT, cJ)
	a = m.M
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Fn56525(m, aT, cK)
	a = m.M
	Fn9058(m, H)
	a = m.M
ai:
	goto ae
B:
	aN = 0
	G = *I(p.Add(a, k[36]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(aN))
	cy = base.AtomicLoad32_8u(m, G, i(28))
	if cy != 1 {
		ac = aN
		goto d
	}
	aO = 0
	base.AtomicStore32_8(m, G, i(28), aO)
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn57688(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 0
	cC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = cC + 1
	ac = aO
	goto d
M:
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(b))+32)) = c2
	bG = Fn9423(m, b+880, 192, 45829, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bJ = Fn56519(m, bI, 258350)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bM = Fn56519(m, bL, 258350)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bP = Fn56519(m, bO, b+880)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto N
Q:
	ac = 1
	goto d
S:
	cx = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cx+28)), 0, 4))) = aM
	goto T
U:
	ag = e
aj:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != cN {
		ag = ah
		goto aj
	}
	aW = ah
	goto W
}
func Fn57414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var au, c, av, s, aw, ax, ay, az, V, aA, t, aB, W, aC, aD, aE i
	var aF, aG, aH, aI, X, aJ, w, aK, Y, aL, aM, h, aN, Z, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aa, l, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, ab, x, y, a5, ac, a6, a7, a8, a9, ba, bb, bc, bd, be, ad i
	var bf, bg, ae, af, bh, bi, bj, bk, d, bl, bm, z, ag, bn, A, ah i
	var bo, C, D, bp, E, ai, n, aj, F, ak, G, bq, H, K, br, L i
	var N, e, bs, O, bt, o, bu, al, bv, am, P, bw, an, bx, ao, by i
	var bz, ap, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, Q i
	var bN, aq, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ar i
	var b1, R, b2, as, b3, b4, b5, b6 i
	var q, b7, b8, b9, ca, cb, cc, cd, ce, cf, r, g j
	var at, T f
	_, _, _, _, _, _, _, _, _, _, _, _ = aQ, a0, a8, ba, bh, bj, bu, bA, bL, bW, b5, ca
	au = m.G0
	c = au - 128
	m.G0 = c
	q = 1
	av = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(av+384)), 0, 4)))
	aw = Fn57395(m, s, 911843)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		g = q
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 1597
	*I(p.Add(a, v(u(c))+120)) = 518255
	b7 = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+48)) = b7
	Fn52839(m, 18411944, c+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416169, 1))))
	if az != 0 {
		goto i
	}
	V = 0
	Fn52178(m, 3849, V, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18411944), 4))), u(t))
	aB = base.AtomicLoad32_8u(m, t, i(18411972))
	if aB != 1 {
		g = q
		goto b
	}
	W = 0
	base.AtomicStore32_8(m, W, i(18411972), W)
	aC = *I(p.Add(a, k[38]))
	Fn57688(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 1
c:
	b5 = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = b6 + 1
	g = r
b:
	m.G0 = c + 128
	return g
a:
	return 0
i:
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18416172, 4)))
	aF = Fn52798(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aE != aH {
		goto j
	}
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18416176, 4)))
	if aI == s {
		goto k
	}
j:
	X = 0
	Fn52178(m, 3851, X, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(18411944), 4))), u(w))
	aK = base.AtomicLoad32_8u(m, w, i(18411972))
	if aK != 1 {
		g = q
		goto b
	}
	Y = 0
	base.AtomicStore32_8(m, Y, i(18411972), Y)
	aL = *I(p.Add(a, k[38]))
	Fn57688(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = 1
	goto c
k:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18416204, 1))) = b(h)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18411944), 4))), u(h))
	aN = base.AtomicLoad32_8u(m, h, i(18411972))
	if aN != 1 {
		goto l
	}
	Z = 0
	base.AtomicStore32_8(m, Z, i(18411972), Z)
	aO = *I(p.Add(a, k[38]))
	Fn57688(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = aR + 1
l:
	*I(p.Add(a, v(u(c))+116)) = 1636
	*I(p.Add(a, v(u(c))+112)) = 518255
	b8 = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+40)) = b8
	aS = *I(p.Add(a, k[39]))
	Fn52839(m, aS+1224, c+40)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 1
	*B(p.Add(a, k[40])) = b(aU)
	Fn57389(m, 18416108, 18412000)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, k[40])) = b(aa)
	l = *I(p.Add(a, k[39]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(1224), 4))), u(aa))
	aW = base.AtomicLoad32_8u(m, l, i(1252))
	if aW != 1 {
		goto m
	}
	aX = 0
	base.AtomicStore32_8(m, l, i(1252), aX)
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1228, 4)))
	Fn57688(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = a1 + 1
m:
	*I(p.Add(a, v(u(c))+108)) = 1648
	*I(p.Add(a, v(u(c))+104)) = 518255
	b9 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+32)) = b9
	Fn52839(m, 18411944, c+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = i(*B(p.Add(a, k[41])))
	if a3 != 0 {
		goto d
	}
	a4 = 0
	ab = *I(p.Add(a, k[42]))
	if ab == a4 {
		goto d
	}
	x = ab
	at = f(600)
n:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(18411944), 4))), u(y))
	a5 = base.AtomicLoad32_8u(m, y, i(18411972))
	if a5 != 1 {
		goto o
	}
	ac = 0
	base.AtomicStore32_8(m, ac, i(18411972), ac)
	a6 = *I(p.Add(a, k[38]))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = a9 + 1
o:
	ba = Fn57683(m, x, 125000, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ca = Fn57690(m, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 511
	*I(p.Add(a, v(u(c))+88)) = 518255
	cb = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+24)) = cb
	Fn52839(m, 18411944, c+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = base.F32_add(at, f(-0.125))
	be = i(*B(p.Add(a, k[41])))
	if be != 0 {
		goto e
	}
	if base.F32_gt(T, f(0)) == 0 {
		goto e
	}
	ad = *I(p.Add(a, k[42]))
	if ad != 0 {
		x = ad
		at = T
		goto n
	}
e:
	if base.F32_le(T, f(0)) == 0 {
		goto d
	}
	bf = 0
	bg = *I(p.Add(a, k[43]))
	ae = i(*S(p.Add(a, k[44])))
	if ae < bf {
		goto p
	}
	af = ae
q:
	if af == 0 {
		goto r
	}
	bh = Fn7953(m, 18411976, 1536772, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
r:
	bj = Fn7953(m, 18411976, 58277, 37)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = Fn9626(m, c+88)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = 0
	ag = Fn64572(m, bm, 65536, z, z)
	a = m.M
	if ag == z {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 3
s:
	bn = *I(p.Add(a, u(d)))
	A = 0
	ah = Fn64572(m, bn, 2, A, A)
	a = m.M
	if ah == A {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 11066
t:
	bo = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, bo, 512, C, C)
	a = m.M
	if D == C {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 6
	*I(p.Add(a, u(D))) = 1007706
u:
	bp = *I(p.Add(a, u(d)))
	E = 0
	ai = Fn64572(m, bp, 128, E, E)
	a = m.M
	if ai == E {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1658
v:
	n = 44
w:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[45]))), 0, 1))))
	if aj == 47 {
		goto f
	}
	if aj == 92 {
		goto f
	}
	F = -1
	ak = n + F
	if ak != F {
		n = ak
		goto w
	}
	G = F
x:
	bq = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, bq, 64, H, H)
	a = m.M
	if K == H {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 43 - G
	*I(p.Add(a, u(K))) = G + 518256
y:
	br = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, br, 256, L, L)
	a = m.M
	if N == L {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 22
	*I(p.Add(a, u(N))) = 332806
z:
	e = Fn9646(m, c+60, 1543295)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto g
	}
	O = 0
	bt = *I(p.Add(a, k[46]))
	o = i(*S(p.Add(a, k[44])))
	bu = base.B2i32(o < O)
	if o < O {
		goto A
	}
	al = 18411976
B:
	bv = *I(p.Add(a, k[43]))
	if o < O {
		goto C
	}
	am = o
D:
	P = Fn7953(m, e, al, am)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto h
	}
	an = P + 8
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = bx
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, v(u(c))+72)) = cc
	*J(p.Add(a, u(P))) = 0
	ao = 0
	*I(p.Add(a, u(an))) = ao
	by = *I(p.Add(a, v(u(c))+72))
	bz = i(*S(p.Add(a, v(u(c))+83)))
	if bz < ao {
		goto E
	}
	ap = c + 72
F:
	*I(p.Add(a, v(u(c))+16)) = ap
	bA = Fn9627(m, d, 11066, c+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto G
	}
	bQ = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < bQ {
		goto H
	}
	bR = *I(p.Add(a, v(u(c))+72))
	bS = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
H:
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bT {
		goto I
	}
	bU = *I(p.Add(a, u(e)))
	bV = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
I:
	bW = Fn9629(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 0
	bZ = *I(p.Add(a, k[46]))
	b0 = i(*S(p.Add(a, k[44])))
	if b0 < bY {
		goto J
	}
	ar = 18411976
K:
	*I(p.Add(a, u(c))) = ar
	Fn52178(m, 3850, 0, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	R = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(18411944), 4))), u(R))
	b2 = base.AtomicLoad32_8u(m, R, i(18411972))
	if b2 != 1 {
		g = q
		goto b
	}
	as = 0
	base.AtomicStore32_8(m, as, i(18411972), as)
	b3 = *I(p.Add(a, k[38]))
	Fn57688(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	r = 1
	goto c
d:
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18411944), 4))), u(Q))
	bN = base.AtomicLoad32_8u(m, Q, i(18411972))
	if bN != 1 {
		g = 0
		goto b
	}
	aq = 0
	base.AtomicStore32_8(m, aq, i(18411972), aq)
	bO = *I(p.Add(a, k[38]))
	Fn57688(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	r = 0
	goto c
p:
	af = bg
	goto q
f:
	G = n
	goto x
g:
	bK = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = Fn9629(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
h:
	bG = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bH {
		goto L
	}
	bI = *I(p.Add(a, u(e)))
	bJ = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto g
A:
	al = bt
	goto B
C:
	am = bv
	goto D
E:
	ap = by
	goto F
G:
	bC = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < bD {
		goto M
	}
	bE = *I(p.Add(a, v(u(c))+72))
	bF = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto h
J:
	ar = bZ
	goto K
}
func Fn57625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c, aU, O, aV, aW, aj, aX, aY, P, Q, aZ, ak, C, R, al i
	var a0, a1, am, an, a2, S, a3, a4, ao, a5, a6, T, a7, a8, a9, t i
	var ap, V, ba, bb, W, aq, bc, ar, bd, be, bf, bg, as, D, bh, f i
	var X, bi, bj, n, bk, at, au, E, g, F, bl, bm, av, aw, w, ax i
	var ay, Y, bn, bo, az, G, aA, aB, aC, aD, bp, d, x, bq, br, o i
	var y, bs, bt, e, aE, bu, bv, bw, bx, by, aF, H, q, Z, bz, bA i
	var bB, bC, aa, r, bD, bE, bF, bG, aG, bH, bI, aH, ab, s, bJ, bK i
	var bL, bM, bN, bO, bP, aI, bQ, ac, aJ, bR, bS, aK, bT, z, h, bU i
	var bV, bW, aL, aM, bX, bY, bZ, b0, b1, b2, aN, b3, b4, b5, b6, ad i
	var b7, K, b8, b9, aO, ca, cb, cc, ae, cd, L, ce, cf, cg, ch, l i
	var ci, cj, af, N, ck, cl, ag, aP, A, cm, aQ, aR, aS, ah, ai, cn j
	var co, cp, cq, cr, cs, ct j
	_ = cs
	aT = m.G0
	c = aT - 64
	m.G0 = c
	aU = i(*B(p.Add(a, base.MemoryEA(m, 0, 18469344, 1))))
	if aU == 1 {
		goto o
	}
	if 130 <= u(l0) {
		goto p
	}
	O = l0 << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 18469888, 4))) = 412422
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = aV
	aW = *I(p.Add(a, k[47]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aW+O)), 0, 4)))
	aX = Fn57583(m, c+60, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+48)) = 0
	*I(p.Add(a, v(u(c))+32)) = aX
	P = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+24)) = P
	Q = Fn9012(m, 256)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.MemoryFill(m, Q, i(0), i(256))
	ak = Q + 256
	*I(p.Add(a, v(u(c))+44)) = ak
	*I(p.Add(a, v(u(c))+40)) = ak
	*I(p.Add(a, v(u(c))+36)) = Q
	l = O + i(k[48])
	C = P
	R = P
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 1446291
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	a0 = *I(p.Add(a, v(u(C))+48))
	a1 = *I(p.Add(a, v(u(C))+44))
	am = base.I32_div_s(a0-a1, i(112))
	if u(am) < u(al) {
		goto i
	}
	an = 0
	*I(p.Add(a, v(u(c))+8)) = an
	*J(p.Add(a, u(c))) = 0
	*J(p.Add(a, v(u(c))+16)) = -1
	a2 = base.I32_div_u_s(am, al)
	*I(p.Add(a, v(u(c))+28)) = a2
	S = *I(p.Add(a, v(u(c))+48))
	if S == an {
		goto q
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(S+-4)), 0, 4)))
	Fn9058(m, S-a3)
	a = m.M
q:
	a4 = *I(p.Add(a, v(u(c))+36))
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = ao
	*I(p.Add(a, u(l))) = 1444511
	*I(p.Add(a, v(u(c))+48)) = ao
	Fn53125(m, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(c))+24))
	T = *I(p.Add(a, v(u(c))+28))
	a7 = *I(p.Add(a, v(u(c))+32))
	a8 = Fn57626(m, a6, T*a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if T == 0 {
		goto r
	}
	t = a8
	ap = T
	V = 0
s:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+2)), 0, 1))))
	if ba != 1 {
		W = V
		goto t
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+80)), 0, 1))))
	if bb != 0 {
		z = t
		h = R
		goto j
	}
	W = V + 1
t:
	aq = ap + -1
	if aq != 0 {
		t = t + 112
		ap = aq
		V = W
		goto s
	}
	if W != 0 {
		goto f
	}
r:
	bc = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18514596, 4)))
	if ar == bc {
		goto u
	}
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4)))))
	if bd&-2 == 2 {
		goto f
	}
u:
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if be != 9 {
		goto f
	}
	bf = *I(p.Add(a, v(u(c))+60))
	Fn53127(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = as
v:
	ad = *I(p.Add(a, v(u(c))+48))
	if ad == 0 {
		goto w
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-4)), 0, 4)))
	Fn9058(m, ad-b7)
	a = m.M
w:
	K = *I(p.Add(a, v(u(c))+36))
	if K == 0 {
		goto x
	}
	*I(p.Add(a, v(u(c))+40)) = K
	b8 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, K, b8-K)
	a = m.M
x:
	m.G0 = c + 64
	return 10
o:
	Fn58494(m, l0, 412404)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	Fn58989(m, 0, 515009, 5921)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 809004, 503904, 882)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	cc = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ae == 0 {
		goto y
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-4)), 0, 4)))
	Fn9058(m, ae-cd)
	a = m.M
y:
	L = *I(p.Add(a, v(u(c))+36))
	if L == 0 {
		goto z
	}
	*I(p.Add(a, v(u(c))+40)) = L
	ce = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, L, ce-L)
	a = m.M
z:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto b
k:
	*I(p.Add(a, u(l))) = 78425
	cs = Fn57690(m, aj)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+60))
	Fn53127(m, aO)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*I(p.Add(a, u(l))) = 65155
	Fn57679(m, aj, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	C = D
	R = aO
	goto i
g:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = bU
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bV
	base.MemoryCopy(m, l3, z+24, i(40))
	bW = 0
	*B(p.Add(a, v(u(z))+2)) = b(bW)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	aM = aL + -1
	*I(p.Add(a, v(u(h))+68)) = aM
	bX = *I(p.Add(a, v(u(h))+48))
	bY = *I(p.Add(a, v(u(h))+44))
	bZ = base.I32_div_s(bX-bY, i(112))
	if aL != bZ {
		aN = aM
		goto A
	}
	b0 = *I(p.Add(a, v(u(h))+60))
	Fn57688(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(h))+68))
	aN = b2
A:
	if aN != 0 {
		goto B
	}
	b3 = *I(p.Add(a, v(u(h))+64))
	Fn57688(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
B:
	b5 = *I(p.Add(a, v(u(c))+60))
	Fn53127(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto v
f:
	D = *I(p.Add(a, v(u(c))+24))
	bh = *I(p.Add(a, v(u(c))+32))
	f = *I(p.Add(a, v(u(c))+28))
	X = bh * f
	bi = Fn57626(m, D, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if f == 0 {
		goto C
	}
	n = *I(p.Add(a, v(u(c))+36))
	bk = *I(p.Add(a, v(u(c))+8))
	ci = *J(p.Add(a, v(u(c))+16))
	cj = *J(p.Add(a, u(c)))
	at = bi
	au = 0
	E = bk
	af = ci
	N = cj
D:
	g = at + 112
	F = au
E:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-110)), 0, 1))))
	if bl != 1 {
		goto c
	}
	ck = Fn7923(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(g+-104)), 0, 8)))
	ag = ck - cl
	if ag < 2000000000 {
		goto c
	}
	aP = 0
	if aP < ag {
		goto F
	}
	A = aP
G:
	if A <= N {
		goto H
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 8)))
	ai = cm
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = g + -112
	aB = 1
	if f+-1 != F {
		at = g
		au = F + aB
		E = aB
		af = ai
		N = A
		goto D
	}
	*J(p.Add(a, v(u(c))+16)) = ai
	*J(p.Add(a, u(c))) = A
	aC = 1
	*I(p.Add(a, v(u(c))+8)) = aC
	d = n
	x = aC
d:
	bq = *I(p.Add(a, v(u(c))+44))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = br
	y = x
J:
	bs = Fn57626(m, D, X)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if f == 0 {
		q = y
		goto l
	}
	e = bs
	aE = f
K:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if bu != 1 {
		goto e
	}
	if e == o {
		goto e
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 4)))
	if bv != bw {
		goto e
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8)))
	co = *J(p.Add(a, v(u(o))+64))
	cp = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4))))
	if cn != co+cp {
		goto e
	}
	bx = *I(p.Add(a, v(u(o))+28))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4)))
	if bx == by {
		goto L
	}
e:
	aF = aE + -1
	if aF != 0 {
		e = e + 112
		aE = aF
		goto K
	}
	q = y
l:
	*I(p.Add(a, u(l))) = 105314
	Z = *I(p.Add(a, v(u(c))+60))
	Fn53127(m, Z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, u(l))) = 258102
	if q != 0 {
		goto M
	}
	Fn58989(m, 1082917, 515009, 7218)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
C:
	aD = *I(p.Add(a, v(u(c))+8))
	if aD == 0 {
		goto N
	}
	bp = *I(p.Add(a, v(u(c))+36))
	d = bp
	x = aD
	goto d
O:
	*J(p.Add(a, v(u(c))+16)) = af
	*J(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+8)) = E
	if E != 0 {
		d = n
		x = E
		goto d
	}
	aR = -1
	*J(p.Add(a, v(u(c))+16)) = aR
	aw = 0
	w = aw
	ax = 1
	ay = aw
	aS = aR
m:
	Y = Fn57626(m, D, w+X)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	if bo != 1 {
		goto P
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 64, 8)))
	if v(ah) < v(aS) {
		goto Q
	}
P:
	az = w + 1
	if u(az) < u(f) {
		w = az
		goto m
	}
	if ax&1 == 0 {
		d = n
		x = ay
		goto d
	}
	goto k
c:
	av = F + 1
	if f != av {
		g = g + 112
		F = av
		goto E
	}
	goto O
H:
	if A != N {
		goto c
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 8)))
	if v(aQ) < v(af) {
		ai = aQ
		goto I
	}
	goto c
F:
	A = ag
	goto G
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = Y
	*J(p.Add(a, v(u(c))+16)) = ah
	G = 1
	*I(p.Add(a, v(u(c))+8)) = G
	aA = w + G
	if u(aA) < u(f) {
		w = aA
		ax = 0
		ay = G
		aS = ah
		goto m
	}
	d = n
	x = G
	goto d
N:
	*J(p.Add(a, v(u(c))+16)) = -1
	goto k
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+y<<2)), 0, 4))) = e
	H = y + 1
	*I(p.Add(a, v(u(c))+8)) = H
	if u(H) < u((bq-d)>>2) {
		o = e
		y = H
		goto J
	}
	q = H
	goto l
M:
	bB = *I(p.Add(a, u(d)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 28, 1))))
	if bC&2 == 0 {
		goto R
	}
	aa = 0
S:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+aa<<2)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	bE = *I(p.Add(a, v(u(r))+72))
	bF = *I(p.Add(a, v(u(r))+20))
	cq = *J(p.Add(a, v(u(r))+64))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	aG = Fn57613(m, r+24, bD, bE, bF, cq, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aG == 10 {
		goto n
	}
	if aG == 102 {
		goto n
	}
	Fn58989(m, 932131, 515009, 7243)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
h:
	*I(p.Add(a, u(l))) = 393805
	Fn53125(m, Z)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ac = d
	aJ = q
T:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 80, 1))) = b(bS)
	aK = aJ + -1
	if aK != 0 {
		ac = ac + 4
		aJ = aK
		goto T
	}
	bT = *I(p.Add(a, u(d)))
	z = bT
	h = Z
	goto j
R:
	ab = 0
U:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+ab<<2)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	bK = *I(p.Add(a, v(u(s))+72))
	bL = *I(p.Add(a, v(u(s))+20))
	cr = *J(p.Add(a, v(u(s))+64))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	bN = Fn57617(m, s+24, bJ, bK, bL, cr, bM, 0, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 10 {
		goto V
	}
	Fn58989(m, 795263, 515009, 7235)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto g
n:
	aH = aa + 1
	if u(aH) < u(q) {
		aa = aH
		goto S
	}
	goto h
V:
	aI = ab + 1
	if u(aI) < u(q) {
		ab = aI
		goto U
	}
	goto h
	goto h
}
func Fn57708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b4, d, b5, c, b6, b7, am, f, P, b8, b9, an, ca, cb, q i
	var ao, cc, Q, ap, cd, ce, aq, R, cf, cg, r, ch, ar, as, at, au i
	var av, aw, ax, ay, az, s, T, aA, ci, aB, aC, aD, cj, ck, U, aE i
	var aF, aG, cl, cm, aH, cn, co, cp, aI, cq, aJ, cr, aK, cs, aL, ct i
	var cu, cv, aM, aN, t, V, o, aO, cw, cx, cy, aP, cz, w, aQ, cA i
	var W, aR, cB, aS, X, cC, cD, x, cE, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, y, Y, a2, cF, a3, a4, a5, cG, cH, Z, aa, e, cI, a6 i
	var a7, a8, a9, ba, bb, g, bc, z, cJ, l, bd, be, ab, cK, bf, ac i
	var ad, bg, bh, cL, cM, ae, af, cN, bi, ag, A, cO, cP, cQ, bj, cR i
	var C, cS, bk, bl, cT, bm, bn, cU, cV, bo, bp, cW, cX, cY, cZ, bq i
	var br, bs, bt, c0, c1, ah, c2, bu, c3, c4, bv, c5, bw, bx, by, D i
	var E, c6, n, bz, bA, bB, c7, c8, ai, c9, bC, da, bD, bE, db, bF i
	var dc, dd, bG, bH, bI, bJ, de, df, dg, dh, di, dj, bK, aj, ak, bL i
	var dk, dl, bM, dm, bN, al, bO, bP, bQ, dn, bR, F, G, bS, bT, bU i
	var K, bV, bW, bX, do, dp, dq, dr, L, bY, bZ, b0, N, b1, b2, b3 i
	var ds, dt, du, dv i
	var dw j
	_, _, _ = cS, dp, dt
	O = 0
	b4 = m.G0
	d = b4 - 496
	m.G0 = d
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = (O - b5) & l0
	if c == O {
		goto e
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))))
	am = b6<<8 | b7
	if am == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = 1463
	*I(p.Add(a, v(u(d))+68)) = 507245
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))) = 100
	*I(p.Add(a, v(u(d))+76)) = 0
	dw = *J(p.Add(a, v(u(d))+68))
	*J(p.Add(a, v(u(d))+56)) = dw
	f = c + am
	P = Fn59087(m, f, l1, d+80, -1, d+56, d+76)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	an = b9 & 1073741823
	ca = *I(p.Add(a, v(u(P))+4))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(P+8+ca<<2)), 0, 4)))
	if u(l4) <= u(an+cb&268435455) {
		goto k
	}
	q = *I(p.Add(a, v(u(d))+76))
	if q == 0 {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	Fn59059(m, q)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	Q = ao
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn59057(m, q, Q)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if ap != 0 {
		Q = ap
		goto n
	}
m:
	*I(p.Add(a, v(u(d))+76)) = 0
l:
	ce = 0
	aq = i(*S(p.Add(a, v(u(c))+42)))
	R = aq & 255
	cf = i(*B(p.Add(a, v(u(c))+40)))
	cg = i(*B(p.Add(a, v(u(c))+41)))
	r = cf<<8 | cg
	ch = *I(p.Add(a, k[49]))
	if -1 < aq {
		goto o
	}
	ar = i(*B(p.Add(a, v(u(c))+43)))
	at = ar
	au = r + i(u(R<<8&32512|ar)>>1) + -120
	av = -132
p:
	aw = 0
	ax = av + ch
	ay = ax - au
	if u(ax) < u(ay) {
		goto q
	}
	az = ay
r:
	if u(az) < u(l4) {
		U = aw
		goto s
	}
	if r != 0 {
		goto t
	}
	s = 0
u:
	if s != 0 {
		goto v
	}
	T = 0
w:
	aA = 8
	ci = T<<(uint(aA)%32) | i(u(T&65280)>>(uint(aA)%32))
	*H(p.Add(a, v(u(c))+40)) = h(ci)
	aB = 8
	aC = R<<(uint(aB)%32)&32512 | at&255
	*I(p.Add(a, base.MemoryEA(m, v(u(d+492)), 0, 4))) = aC
	aD = aC + 1
	*B(p.Add(a, v(u(c))+43)) = b(aD)
	cj = i(*S(p.Add(a, v(u(c))+42)))
	ck = i(u(cj&32768|aD) >> (uint(aB) % 32))
	*B(p.Add(a, v(u(c))+42)) = b(ck)
	U = s
s:
	if U != 0 {
		aa = U
		goto b
	}
	F = ce
c:
	m.G0 = d + 496
	return F
x:
	L = *I(p.Add(a, v(u(E))+34))
	bY = 24
	bZ = 65280
	b0 = 8
	N = *I(p.Add(a, v(u(E))+4))
	b1 = 24
	b2 = 65280
	b3 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = N<<(uint(b1)%32) | N&b2<<(uint(b3)%32) | (i(u(N)>>(uint(b3)%32))&b2 | i(u(N)>>(uint(b1)%32)))
	*I(p.Add(a, v(u(d))+12)) = L<<(uint(bY)%32) | L&bZ<<(uint(b0)%32) | (i(u(L)>>(uint(b0)%32))&bZ | i(u(L)>>(uint(bY)%32)))
	*I(p.Add(a, u(d))) = n
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, v(u(d))+4)) = (D + -1) & e
	ds = *I(p.Add(a, k[50]))
	dt = Fn9386(m, ds, 1557723, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	G = *I(p.Add(a, v(u(z))+34))
	bS = 24
	bT = 65280
	bU = 8
	K = *I(p.Add(a, v(u(z))+4))
	bV = 24
	bW = 65280
	bX = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = K<<(uint(bV)%32) | K&bW<<(uint(bX)%32) | (i(u(K)>>(uint(bX)%32))&bW | i(u(K)>>(uint(bV)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = G<<(uint(bS)%32) | G&bT<<(uint(bU)%32) | (i(u(G)>>(uint(bU)%32))&bT | i(u(G)>>(uint(bS)%32)))
	*I(p.Add(a, v(u(d))+32)) = l
	*I(p.Add(a, v(u(d))+40)) = l0
	*I(p.Add(a, v(u(d))+36)) = (g + -1) & l0
	do = *I(p.Add(a, k[50]))
	dp = Fn9386(m, do, 1557723, d+32)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn57936(m, aa, l1, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a6 = l0 + -2
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	a8 = 8
	a9 = a7<<(uint(a8)%32) | i(u(a7)>>(uint(a8)%32))
	ba = a9 & 65535
	bb = 0
	g = *I(p.Add(a, k[49]))
	bc = bb - g
	z = bc & l0
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 42, 1))))
	if cJ <= -1 {
		goto z
	}
	l = ba
f:
	if u(g) <= u(l) {
		goto y
	}
	if l != 0 {
		goto A
	}
	bd = 0
B:
	be = -1
	ab = bd & (g + be)
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(bc&e)), 42, 1))))
	if be < cK {
		ac = ab
		goto C
	}
	if ab != 0 {
		goto D
	}
	bf = 0
E:
	ac = bf
C:
	ad = -1
	bg = e + -2
	bh = 8
	cL = ac<<(uint(bh)%32) | i(u(ac&65280)>>(uint(bh)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))) = h(cL)
	cM = 0
	ae = *I(p.Add(a, k[49]))
	af = (ae + ad) & e
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u((cM-ae)&l0)), 42, 1))))
	if ad < cN {
		ag = af
		goto F
	}
	if af != 0 {
		goto G
	}
	bi = 0
H:
	ag = bi
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 0, 1))) = b(ag)
	A = 8
	cO = i(u(ag) >> (uint(A) % 32))
	*B(p.Add(a, u(a6))) = b(cO)
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	bj = cP<<(uint(A)%32) | cQ + 1
	cR = bj<<(uint(A)%32) | i(u(bj&65280)>>(uint(A)%32))
	*H(p.Add(a, v(u(c))+54)) = h(cR)
	C = i(*S(p.Add(a, v(u(c))+42)))
	cS = base.B2i32(C < 0)
	if C < 0 {
		goto I
	}
	bk = -5
J:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4)))
	cT = i(u(bl) >> 5)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+bk)), 0, 1))) = b(cT)
	if C < 0 {
		goto K
	}
	bm = -6
L:
	bn = e + bm
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	cV = cU & 240
	*B(p.Add(a, u(bn))) = b(cV)
	if C < 0 {
		goto M
	}
	bo = -4
N:
	bp = e + bo
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	cX = cW&7 | bl<<3
	*B(p.Add(a, u(bp))) = b(cX)
	if c == 0 {
		goto O
	}
	cY = i(*B(p.Add(a, v(u(c))+48)))
	cZ = i(*B(p.Add(a, v(u(c))+49)))
	bq = cY<<8 | cZ
	if bq != 0 {
		goto P
	}
O:
	*I(p.Add(a, v(u(c))+50)) = 1280
d:
	bD = e - c
	bE = 8
	db = bD<<(uint(bE)%32) | i(u(bD&65280)>>(uint(bE)%32))
	*H(p.Add(a, v(u(c))+48)) = h(db)
	bF = Fn57705(m, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = i(*S(p.Add(a, v(u(c))+42)))
	if dd < 0 {
		goto Q
	}
	bG = -6
R:
	bH = bF + bG
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	bJ = bI & 15
	de = bJ + 1 | bI&240
	*B(p.Add(a, u(bH))) = b(de)
	if bJ != 8 {
		goto S
	}
	df = Fn57716(m, bF)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn57737(m, c, 0, df)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
S:
	di = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1089, 1))) = b(di)
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	bK = -3
	if u(bK) < u(dj+bK) {
		F = e
		goto c
	}
	aj = *I(p.Add(a, v(u(l3))+552))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 520, 4)))
	if u(ak) < 513 {
		bN = ak
		al = aj
		bO = ak
		bP = aj
		goto T
	}
	bL = Fn53450(m, l3+544)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 520, 4)))
	bM = *I(p.Add(a, v(u(l3))+552))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 520, 4)))
	bN = dl
	al = bM
	bO = dm
	bP = bL
T:
	bQ = bP + bN - al
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 520, 4))) = bQ
	dn = *I(p.Add(a, v(u(l3))+560))
	bR = -16777217
	*I(p.Add(a, v(u(l3))+560)) = dn - bO&bR + bQ&bR
	F = e
	goto c
e:
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	X = aS & 255
	cC = i(*B(p.Add(a, v(u(c))+40)))
	cD = i(*B(p.Add(a, v(u(c))+41)))
	x = cC<<8 | cD
	cE = *I(p.Add(a, k[49]))
	if -1 < aS {
		goto U
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	aV = aT
	aW = x + i(u(X<<8&32512|aT)>>1) + -120
	aX = -132
V:
	aY = 0
	aZ = aX + cE
	a0 = aZ - aW
	if u(aZ) < u(a0) {
		goto W
	}
	a1 = a0
X:
	if u(a1) < u(l4) {
		Z = aY
		goto Y
	}
	if x != 0 {
		goto Z
	}
	y = 0
aa:
	if y != 0 {
		goto ab
	}
	Y = 0
ac:
	a2 = 8
	cF = Y<<(uint(a2)%32) | i(u(Y&65280)>>(uint(a2)%32))
	*H(p.Add(a, v(u(c))+40)) = h(cF)
	a3 = 8
	a4 = X<<(uint(a3)%32)&32512 | aV&255
	*I(p.Add(a, base.MemoryEA(m, v(u(d+492)), 0, 4))) = a4
	a5 = a4 + 1
	*B(p.Add(a, v(u(c))+43)) = b(a5)
	cG = i(*S(p.Add(a, v(u(c))+42)))
	cH = i(u(cG&32768|a5) >> (uint(a3) % 32))
	*B(p.Add(a, v(u(c))+42)) = b(cH)
	Z = y
Y:
	if Z == 0 {
		F = O
		goto c
	}
	aa = Z
	goto b
k:
	aE = -1
	aF = f + aE
	aG = f + -2
	cl = i(*S(p.Add(a, v(u(c))+42)))
	if aE < cl {
		goto ad
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 1))))
	aH = 8
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-3)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4))) = i(u(cm<<(uint(aH)%32)|cn) >> 3)
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	aI = (co<<(uint(aH)%32) | cp) & 65535
	if aI != 0 {
		goto ae
	}
	t = 0
g:
	if t != 0 {
		goto af
	}
	V = 0
ag:
	o = 8
	aO = 65280
	cw = V<<(uint(o)%32) | i(u(V&aO)>>(uint(o)%32))
	*H(p.Add(a, v(u(c))+44)) = h(cw)
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	aP = cx<<(uint(o)%32) | cy - l4
	cz = aP<<(uint(o)%32) | i(u(aP&aO)>>(uint(o)%32))
	*H(p.Add(a, v(u(c))+46)) = h(cz)
	w = *I(p.Add(a, v(u(d))+76))
	if w == 0 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	Fn59059(m, w)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if aQ == 0 {
		goto h
	}
	W = aQ
ah:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Fn59057(m, w, W)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aR != 0 {
		W = aR
		goto ah
	}
h:
	aa = f - an
	goto b
a:
	return 0
o:
	as = i(*B(p.Add(a, v(u(c))+43)))
	at = as
	au = r + i(u(as<<1|R<<9)>>2) + -125
	av = -137
	goto p
q:
	az = aw
	goto r
t:
	s = c + r
	goto u
v:
	T = s + l4 - c
	goto w
ad:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-5)), 0, 1))))
	aK = 8
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4))) = i(u(cr<<(uint(aK)%32)|cs) >> 3)
	aL = 0
	ct = *I(p.Add(a, k[49]))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	aM = (cu<<(uint(aK)%32) | cv) & 65535
	if aM != 0 {
		goto ai
	}
	aN = aL
aj:
	t = aN
	goto g
ae:
	cq = 0
	aJ = *I(p.Add(a, k[49]))
	t = (cq-aJ)&f + (aJ+-1)&(f+aI)
	goto g
ai:
	aN = (aL-ct)&f + aM
	goto aj
af:
	V = t - c
	goto ag
U:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	aV = aU
	aW = x + i(u(aU<<1|X<<9)>>2) + -125
	aX = -137
	goto V
W:
	a1 = aY
	goto X
Z:
	y = c + x
	goto aa
ab:
	Y = y + l4 - c
	goto ac
z:
	if a9&65535 == 0 {
		l = bb
		goto f
	}
	l = (g + -1) & (l0 + ba)
	goto f
A:
	bd = z + l
	goto B
D:
	bf = ab - (g+65535)&e
	goto E
G:
	bi = af - (ae+65535)&l0
	goto H
I:
	bk = -4
	goto J
K:
	bm = -5
	goto L
M:
	bo = -3
	goto N
P:
	br = c + bq
	if br != l0 {
		goto ak
	}
	bs = i(*H(p.Add(a, v(u(c))+50)))
	bt = 8
	if (bs<<(uint(bt)%32)|i(u(bs)>>(uint(bt)%32)))&65535 != 1 {
		c0 = 512
		*H(p.Add(a, v(u(c))+50)) = h(c0)
		c1 = i(*B(p.Add(a, v(u(c))+52)))
		ah = 8
		c2 = i(*B(p.Add(a, v(u(c))+53)))
		bu = c1<<(uint(ah)%32) | c2 + 1
		c3 = bu<<(uint(ah)%32) | i(u(bu&65280)>>(uint(ah)%32))
		*H(p.Add(a, v(u(c))+52)) = h(c3)
		goto d
	}
ak:
	c4 = i(*B(p.Add(a, u(bg))))
	bv = -1
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+bv)), 0, 1))))
	bw = c4<<8 | c5
	bx = bw & 65535
	by = 0
	D = *I(p.Add(a, k[49]))
	E = (by - D) & e
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 42, 1))))
	if c6 <= bv {
		goto al
	}
	n = bx
i:
	if u(D) <= u(n) {
		goto x
	}
	if n != 0 {
		goto am
	}
	bz = 0
an:
	if bz != br {
		goto j
	}
	bA = i(*H(p.Add(a, v(u(c))+50)))
	bB = 8
	if (bA<<(uint(bB)%32)|i(u(bA)>>(uint(bB)%32)))&65535 == 2 {
		goto j
	}
	c7 = 256
	*H(p.Add(a, v(u(c))+50)) = h(c7)
	c8 = i(*B(p.Add(a, v(u(c))+52)))
	ai = 8
	c9 = i(*B(p.Add(a, v(u(c))+53)))
	bC = c8<<(uint(ai)%32) | c9 + 1
	da = bC<<(uint(ai)%32) | i(u(bC&65280)>>(uint(ai)%32))
	*H(p.Add(a, v(u(c))+52)) = h(da)
	goto d
al:
	if bw&65535 == 0 {
		n = by
		goto i
	}
	n = (D + -1) & (e + bx)
	goto i
j:
	*I(p.Add(a, v(u(c))+50)) = 1280
	goto d
am:
	bz = E + n
	goto an
Q:
	bG = -5
	goto R
}
func Fn57711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, bz, c, N, O, ah, ai, aj, ak, al, t, bA, f, am, P, an i
	var bB, bC, Q, bD, bE, ao, bF, ap, aq, ar, w, bG, bH, bI, R, bJ i
	var as, at, T, e, au, x, y, z, U, av, A, aw, g, bK, ax, bL i
	var bM, bN, V, ay, az, aA, d, W, bO, aB, X, aC, aD, aE, Y, bP i
	var bQ, aF, bR, bS, aG, bT, bU, aH, Z, aI, aa, ab, aJ, aK, bV, bW i
	var aL, bX, aM, aN, bY, bZ, l, o, q, b0, b1, b2, aO, b3, aP, aQ i
	var aR, aS, b4, r, aT, C, b5, n, aU, ac, ad, aV, b6, b7, b8, aW i
	var aX, b9, ca, ae, D, aY, cb, cc, s, cd, ce, aZ, a0, a1, a2, cf i
	var cg, a3, a4, a5, a6, ch, a7, a8, ci, a9, af, ba, bb, cj, bc, ck i
	var bd, cl, be, bf, cm, bg, cn, bh, E, co, bi, bj, cp, cq, cr, cs i
	var ct, bk, cu, cv, cw, bl, cx, F, bm, bn, bo, G, bp, bq, br, cy i
	var cz, cA, cB, K, bs, bt, bu, L, bv, bw, bx, cC, cD, cE, cF, cG i
	var by i
	var cH j
	_, _, _ = bJ, cz, cD
	ag = 0
	bz = m.G0
	c = bz - 480
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = ag
	*I(p.Add(a, v(u(c))+472)) = ag
	*I(p.Add(a, v(u(c))+64)) = 100
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	O = N + -1
	ah = O & l1
	switch ah + -99 {
	case 0, 2:
		goto h
	default:
		P = l1
	}
i:
	if O&P&-5 == 112 {
		goto b
	}
	an = Fn57547(m, l3, l0, l2, 71, 4, c+476)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if an != 0 {
		goto j
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	ar = bC
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(bG)), 49, 2))))
	if bH&4097 != 0 {
		goto c
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 14862259, 1))))
	if bI != 1 {
		goto c
	}
	*I(p.Add(a, v(u(l3))+1100)) = 3
c:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	bJ = base.B2i32(R < 0)
	if R < 0 {
		goto l
	}
	as = 125
m:
	if R < 0 {
		goto n
	}
	at = 101
o:
	T = 0
	e = P
	au = c + 64
	x = l0 + at
	y = l0 + as
	z = 16
	U = 2
	av = T
	A = T
	aw = T
p:
	*I(p.Add(a, v(u(c))+60)) = 2150
	*I(p.Add(a, v(u(c))+56)) = 507245
	cH = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = cH
	g = Fn59087(m, e, l2, au, -1, c+24, c+472)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ax = g + 8
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ax+bL<<2)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	V = bN & 1073741823
	ay = bM&268435455 + V
	if ay == 0 {
		goto q
	}
	base.MemoryCopy(m, y, e-V, ay)
q:
	az = *I(p.Add(a, k[49]))
	aA = -1
	d = y + V
	W = (az + aA) & d
	bO = i(*S(p.Add(a, v(u(l0))+42)))
	if bO <= aA {
		goto r
	}
	X = W
	aC = -4
	aD = -5
	aE = -6
s:
	Y = 8
	bP = X<<(uint(Y)%32) | i(u(X&65280)>>(uint(Y)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 2))) = h(bP)
	bQ = i(u(z) >> (uint(Y) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 1))) = b(bQ)
	aF = d + aE
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	bS = bR & 240
	*B(p.Add(a, u(aF))) = b(bS)
	aG = d + aC
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	bU = bT&7 | z
	*B(p.Add(a, u(aG))) = b(bU)
	aH = av + 1
	if aH != 4 {
		l = aH
		o = A
		q = aw
		goto t
	}
	Z = 0
	aI = *I(p.Add(a, k[49]))
	aa = l0 + (aI - A<<1) + -12
	ab = (aI + -1) & d
	aJ = 8
	aK = ab & 65280
	bV = ab<<(uint(aJ)%32) | i(u(aK)>>(uint(aJ)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))) = h(bV)
	bW = *I(p.Add(a, k[49]))
	aL = aa & (Z - bW)
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 42, 1))))
	if bX < Z {
		goto u
	}
	aM = -6
v:
	aN = aL + aK + ab&255 + aM
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	bZ = bY&240 | 4
	*B(p.Add(a, u(aN))) = b(bZ)
	l = Z
	o = A + 1
	q = aa
t:
	b0 = *I(p.Add(a, v(u(g))+8))
	b1 = *I(p.Add(a, v(u(g))+4))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ax+b1<<2)), 0, 4)))
	aO = b0&1073741823 + b2&268435455
	Fn57706(m, d, aO, x, l2, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	aQ = 8
	aR = aP<<(uint(aQ)%32) | i(u(aP)>>(uint(aQ)%32))
	aS = aR & 65535
	b4 = 0
	r = *I(p.Add(a, k[49]))
	aT = b4 - r
	C = aT & e
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if -1 < b5 {
		n = aS
		goto d
	}
	if aR&65535 != 0 {
		goto w
	}
	n = 0
d:
	if u(r) <= u(n) {
		goto x
	}
	aU = y + aO
	ac = U + 1
	if n != 0 {
		goto y
	}
	ad = 0
z:
	if (r+-1)&ad&-5 != 112 {
		e = ad
		au = g
		x = d
		y = aU
		z = z + 8
		U = ac
		av = l
		A = o
		aw = q
		goto p
	}
	if o != 0 {
		goto A
	}
	ae = l
	D = 0
e:
	aY = *I(p.Add(a, v(u(c))+472))
	if aY == 0 {
		goto B
	}
	Fn57697(m, aY)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
B:
	cc = *I(p.Add(a, v(u(l3))+560))
	s = cc - ar
	cd = *I(p.Add(a, k[49]))
	if u(cd*100) <= u(s) {
		goto C
	}
	if an == 0 {
		goto D
	}
	ce = *I(p.Add(a, v(u(c))+476))
	aZ = 24
	a0 = 65280
	a1 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4))) = s<<(uint(aZ)%32) | s&a0<<(uint(a1)%32) | (i(u(s)>>(uint(a1)%32))&a0 | i(u(s)>>(uint(aZ)%32)))
D:
	by = -1
	a2 = U + by
	cf = i(*S(p.Add(a, v(u(l0))+42)))
	if by < cf {
		a4 = 0
		a5 = 116
		goto E
	}
	cg = *I(p.Add(a, k[49]))
	a3 = 112 - (cg+65535)&d
	a4 = i(u(a3) >> 8)
	a5 = a3
E:
	a6 = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(d+a6)), 0, 1))) = b(a5)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))) = b(a4)
	ch = 0
	a7 = *I(p.Add(a, k[49]))
	a8 = l0 + (a7 - D<<1) + -12
	ci = i(*S(p.Add(a, v(u(l0))+42)))
	if ci < ch {
		goto F
	}
	a9 = 116
G:
	af = (a7 + a6) & (l0 + a9)
	ba = 8
	bb = af & 65280
	cj = af<<(uint(ba)%32) | i(u(bb)>>(uint(ba)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))) = h(cj)
	bc = 0
	ck = *I(p.Add(a, k[49]))
	bd = (bc - ck) & a8
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(bd)), 42, 1))))
	if cl < bc {
		goto H
	}
	be = -6
I:
	bf = bd + bb + af&255 + be
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	bg = 1
	cn = cm&240 | (ae + bg)
	*B(p.Add(a, u(bf))) = b(cn)
	bh = aU - l0
	*B(p.Add(a, v(u(l0))+41)) = b(bh)
	E = 8
	co = i(u(bh) >> (uint(E) % 32))
	*B(p.Add(a, v(u(l0))+40)) = b(co)
	bi = 2
	bj = D + bi
	*B(p.Add(a, v(u(l0))+39)) = b(bj)
	cp = i(u(bj) >> (uint(E) % 32))
	*B(p.Add(a, v(u(l0))+38)) = b(cp)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))) = b(a2)
	cq = i(u(a2) >> (uint(E) % 32))
	*B(p.Add(a, v(u(l0))+54)) = b(cq)
	*B(p.Add(a, v(u(l0))+43)) = b(ac)
	cr = 0
	*H(p.Add(a, v(u(l0))+52)) = h(cr)
	*I(p.Add(a, v(u(l0))+48)) = 83886080
	cs = i(*S(p.Add(a, v(u(l0))+42)))
	ct = i(u(cs&32768|ac) >> (uint(E) % 32))
	*B(p.Add(a, v(u(l0))+42)) = b(ct)
	bk = *I(p.Add(a, v(u(l3))+1100))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk<<(uint(bi)%32)+w)), 14862256, 1))))
	if cu != bg {
		goto J
	}
	*I(p.Add(a, v(u(l3))+1100)) = w
J:
	if w != 2 {
		goto b
	}
	if bk != 2 {
		goto b
	}
	cv = i(*B(p.Add(a, v(u(l3))+1090)))
	if cv != 1 {
		goto f
	}
	cw = *I(p.Add(a, v(u(l3))+1092))
	Fn57557(m, 18416520, cw)
	a = m.M
	bl = 0
	*I(p.Add(a, v(u(l3))+1092)) = bl
	*B(p.Add(a, v(u(l3))+1090)) = b(bl)
	cx = *I(p.Add(a, v(u(l3))+1100))
	if cx != 2 {
		goto f
	}
	*I(p.Add(a, v(u(l3))+1100)) = 0
f:
	*I(p.Add(a, v(u(l3))+1100)) = 2
b:
	m.G0 = c + 480
	return
C:
	Fn58989(m, 909889, 507245, 2213)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = *I(p.Add(a, v(u(C))+34))
	bs = 24
	bt = 65280
	bu = 8
	L = *I(p.Add(a, v(u(C))+4))
	bv = 24
	bw = 65280
	bx = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = L<<(uint(bv)%32) | L&bw<<(uint(bx)%32) | (i(u(L)>>(uint(bx)%32))&bw | i(u(L)>>(uint(bv)%32)))
	*I(p.Add(a, v(u(c))+12)) = K<<(uint(bs)%32) | K&bt<<(uint(bu)%32) | (i(u(K)>>(uint(bu)%32))&bt | i(u(K)>>(uint(bs)%32)))
	*I(p.Add(a, u(c))) = n
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = (r + -1) & e
	cC = *I(p.Add(a, k[50]))
	cD = Fn9386(m, cC, 1557723, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	F = *I(p.Add(a, v(u(t))+34))
	bm = 24
	bn = 65280
	bo = 8
	G = *I(p.Add(a, v(u(t))+4))
	bp = 24
	bq = 65280
	br = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = G<<(uint(bp)%32) | G&bq<<(uint(br)%32) | (i(u(G)>>(uint(br)%32))&bq | i(u(G)>>(uint(bp)%32)))
	*I(p.Add(a, v(u(c))+44)) = F<<(uint(bm)%32) | F&bn<<(uint(bo)%32) | (i(u(F)>>(uint(bo)%32))&bn | i(u(F)>>(uint(bm)%32)))
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+36)) = ah
	*I(p.Add(a, v(u(c))+32)) = f
	cy = *I(p.Add(a, k[50]))
	cz = Fn9386(m, cy, 1557723, c+32)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-2)), 0, 2))))
	aj = 8
	ak = ai<<(uint(aj)%32) | i(u(ai)>>(uint(aj)%32))
	al = ak & 65535
	t = (0 - N) & l1
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if -1 < bA {
		f = al
		goto g
	}
	if ak&65535 != 0 {
		goto L
	}
	f = 0
g:
	if u(N) <= u(f) {
		goto K
	}
	if f != 0 {
		goto M
	}
	am = 0
N:
	P = am
	goto i
L:
	f = O & (l1 + al)
	goto g
M:
	am = t + f
	goto N
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 552, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 520, 4)))
	bE = *I(p.Add(a, v(u(c))+476))
	ao = bE - Q + 4
	*I(p.Add(a, v(u(Q))+520)) = ao
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	ap = -16777217
	aq = bF - bD&ap + ao&ap
	*I(p.Add(a, v(u(l3))+560)) = aq
	ar = aq
	goto k
a:
	return
l:
	as = 120
	goto m
n:
	at = 99
	goto o
r:
	if W != 0 {
		goto O
	}
	aB = 0
P:
	X = aB
	aC = -3
	aD = -4
	aE = -5
	goto s
O:
	aB = W - (az+65535)&x
	goto P
u:
	aM = -5
	goto v
w:
	n = (r + -1) & (e + aS)
	goto d
y:
	ad = C + n
	goto z
A:
	if 8 < u(l+5) {
		ae = l
		D = o
		goto e
	}
	aV = aT & q
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aV)), 42, 1))))
	if b8 < 0 {
		goto Q
	}
	aW = -6
R:
	aX = aV + b6<<8 + b7 + aW
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	ca = b9 & 240
	*B(p.Add(a, u(aX))) = b(ca)
	ae = l + 4
	D = o + -1
	goto e
Q:
	aW = -5
	goto R
F:
	a9 = 112
	goto G
H:
	be = -5
	goto I
}
func Fn57759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bS, c, R, bT, bU, aD, aE, aF, S, aG, aH, aI, r, aJ, bV, aK i
	var bW, bX, bY, bZ, b0, T, b1, b2, aL, s, b3, U, aM, b4, aN, b5 i
	var aO, V, aP, W, b6, aQ, aR, aS, d, g, aT, aU, X, b7, b8, z i
	var b9, ca, Y, cb, Z, cc, aV, cd, aW, ce, aX, cf, aa, cg, A, ab i
	var ch, ci, aY, aZ, cj, ac, e, ck, ad, ae, af, a0, ag, cl, cm, a1 i
	var cn, a2, co, a3, ah, cp, cq, a4, a5, a6, C, ai, a7, a8, a9, ba i
	var aj, cr, bb, bc, ak, cs, bd, be, D, al, bf, am, ct, an, cu, bg i
	var bh, bi, cv, bj, bk, ao, bl, bm, t, bn, cw, cx, bo, bp, cy, bq i
	var br, bs, cz, cA, cB, bt, l, f, n, o, cC, cD, bu, cE, bv, cF i
	var bw, w, bx, cG, ap, E, F, G, aq, cH, cI, by, cJ, bz, cK, bA i
	var ar, cL, cM, cN, cO, bB, cP, bC, cQ, bD, K, cR, as, L, x, N i
	var bE, at, bF, cS, O, au, P, av, bG, bH, aw, bI, ax, cT, ay, cU i
	var cV, bJ, cW, bK, cX, bL, az, cY, q, bM, bN, aA, bO, bP, cZ, c0 i
	var aB, c1, c2, aC, c3, c4, Q, c5, y, c6, c7, c8, c9, da, bQ, bR i
	var db, dc, dd, de, df, dg, dh, di j
	bS = m.G0
	c = bS - 32
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 54, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 55, 1))))
	aD = 0 - (bT<<9 | bU<<1)
	if -1 < aD {
		goto k
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	S = (aE - aF) & l1
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if aG != 0 {
		goto l
	}
	aH = aE
m:
	aI = R + aH
	r = aI + aD
n:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+1)), 0, 1))))
	if (aF+-1)&l1 == aJ<<8&16128|bV {
		goto o
	}
	aK = r + 2
	if u(aK) < u(aI) {
		r = aK
		goto n
	}
k:
	Fn58989(m, 71494, 510303, 1690)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))))
	bY = bX<<2&128 | aJ&127
	*B(p.Add(a, u(r))) = b(bY)
	bZ = *I(p.Add(a, u(l0)))
	b0 = i(*H(p.Add(a, v(u(l0))+4)))
	T = bZ + b0
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	aL = i(u(b1<<8|b2) >> 3)
	s = aL + -1
	if u(s) < 64 {
		U = T
		goto p
	}
	b3 = i(u(s)>>7) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(b3)
	U = T + 1
p:
	aM = 1
	b4 = s << (uint(aM) % 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(b4)
	aN = U + aM
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	aO = b5 & 1073741823
	if aO == 5 {
		d = aN
		goto q
	}
	V = aN
	aP = aO + -5
	W = l1 + -6
r:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(b6)
	aQ = -1
	aR = V + 1
	aS = aP + aQ
	if aS != 0 {
		V = aR
		aP = aS
		W = W + aQ
		goto r
	}
	d = aR
q:
	g = l3 + 8
	aT = i(*B(p.Add(a, v(u(l0))+9)))
	if aT != 0 {
		goto s
	}
	aU = 0
t:
	X = *I(p.Add(a, u(l0)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 43, 1))))
	b8 = i(*B(p.Add(a, v(u(X))+42)))
	z = aU - (b7|b8<<8&32512)<<1 + X + 4
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 64, 2))))
	if b9 != 0 {
		goto u
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if ca&64 == 0 {
		goto v
	}
	Y = *I(p.Add(a, v(u(l2))+20))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 49, 1))))
	if cb&128 != 0 {
		goto w
	}
	Z = -3
x:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	aV = i(u(cc)>>10) & 1023
	cd = i(*B(p.Add(a, v(u(l2))+32)))
	if cd&64 == 0 {
		goto y
	}
	aW = -1
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aX = ce & 1023
	if aX == 0 {
		ac = aW
		goto b
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 64, 4)))
	aa = 24
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	A = cg
	ab = 0
z:
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 2))))
	if ch&4095 != 0 {
		goto g
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ci != cf+Z*aa+aV*aa+aa {
		goto g
	}
	e = ab
A:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if ck&64 == 0 {
		goto B
	}
	ad = l3 + 12
	ae = *I(p.Add(a, v(u(l3))+4))
	if ae != 0 {
		goto C
	}
	C = 0
D:
	ai = 0
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 2))))
	a8 = 8
	a9 = i(u((a7<<(uint(a8)%32)|i(u(a7)>>(uint(a8)%32)))&65528) >> 3)
	ba = a9 + -2
	if ba == ai {
		t = ai
		goto c
	}
	aj = *I(p.Add(a, u(l0)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 54, 1))))
	bb = cr << 8
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 55, 1))))
	if bb|bc == 0 {
		t = ai
		goto c
	}
	ak = 0
	cs = *I(p.Add(a, k[49]))
	bd = i(*B(p.Add(a, v(u(l0))+9)))
	if bd != 0 {
		goto E
	}
	be = ak
F:
	D = be + aj + -2
	al = ak
	bf = bb + bc
	am = ba
G:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	an = 8
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+1)), 0, 1))))
	bg = (ak-cs)&l1 + ct<<(uint(an)%32)&16128 + cu
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg+-4)), 0, 2))))
	if u(a9) <= u(i(u((bh<<(uint(an)%32)|i(u(bh)>>(uint(an)%32)))&65528)>>3)) {
		ao = al
		bl = am
		goto H
	}
	bi = -1
	cv = Fn57931(m, bg, l2, bi)
	a = m.M
	bj = cv + al
	bk = am + bi
	if bk == 0 {
		t = bj
		goto c
	}
	ao = bj
	bl = bk
H:
	bm = bf + -1
	if bm != 0 {
		D = D + -2
		al = ao
		bf = bm
		am = bl
		goto G
	}
	t = ao
c:
	bn = t * -20
	cw = i(*B(p.Add(a, v(u(S))+42)))
	cx = i(*B(p.Add(a, v(u(S))+43)))
	bo = z + (cw<<8&32512|cx)*-13 + 26
	if l4 == 0 {
		goto h
	}
	bp = i(*H(p.Add(a, v(u(l0))+6)))
	cy = bp + C
	*H(p.Add(a, v(u(l0))+6)) = h(cy)
	bq = bp * -20
	br = bn - bq
	if br == 0 {
		goto h
	}
	bs = bo + bq
	base.MemoryCopy(m, bs+C*-20, bs, br)
h:
	cz = i(*H(p.Add(a, v(u(l0))+6)))
	if u(cz) < u(t+C) {
		goto I
	}
	cA = *I(p.Add(a, v(u(l3))+4))
	if cA != 0 {
		goto J
	}
	aw = d
	bI = 0
	ax = l1
K:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(g+bI<<2)), 0, 4)))
	ay = cT&268435455 + (l1 - ax)
	if ay == 0 {
		goto L
	}
	base.MemoryCopy(m, aw, ax, ay)
L:
	y = aw + ay
d:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if c6 == 0 {
		goto M
	}
	Fn58989(m, 537928, 510303, 1816)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = i(512) << (uint(aG) % 32)
	goto m
a:
	return
s:
	aU = i(512) << (uint(aT) % 32)
	goto t
u:
	c3 = *I(p.Add(a, v(u(l3))+4))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g+c3<<2)), 0, 4)))
	Q = c4&268435455 + -4
	if Q == 0 {
		goto N
	}
	base.MemoryCopy(m, d, l1, Q)
N:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z-s<<2)), 0, 4))) = c5
	y = d + Q
	goto d
v:
	c1 = *I(p.Add(a, v(u(l3))+4))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(g+c1<<2)), 0, 4)))
	aC = c2 & 268435455
	if aC == 0 {
		goto O
	}
	base.MemoryCopy(m, d, l1, aC)
O:
	y = d + aC
	goto d
w:
	Z = -2
	goto x
b:
	e = ac
	goto A
y:
	aZ = 0
	cj = Fn54283(m, l2, aV+1+Z, aZ, aZ)
	a = m.M
	ac = cj
	goto b
g:
	aY = ab + 1
	if aX != aY {
		A = A + 12
		ab = aY
		goto z
	}
	ac = aW
	goto b
B:
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cU&4 == 0 {
		az = e
		goto P
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bJ = cV + e*12
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 16, 4)))
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 2))))
	if cX&4095 != 0 {
		goto Q
	}
	bL = bK & 32767
R:
	az = bL
P:
	if az != 0 {
		goto S
	}
	q = 0
T:
	if q == 0 {
		goto U
	}
	base.MemoryCopy(m, d, l1, q)
U:
	bM = -13
	bN = z + s*bM
	aA = l1 + q
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8))) = dh
	bO = 5
	di = *J(p.Add(a, base.MemoryEA(m, v(u(aA+bO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bN+bO)), 0, 8))) = di
	bP = d + q
	cZ = *I(p.Add(a, v(u(l3))+4))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(g+cZ<<2)), 0, 4)))
	aB = c0&268435455 - q + bM
	if aB == 0 {
		goto V
	}
	base.MemoryCopy(m, bP, aA+13, aB)
V:
	y = bP + aB
	goto d
C:
	af = ae + -1
	a0 = 0
	ag = ae*12 + -4
W:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cl&4 == 0 {
		ah = af
		goto X
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	a1 = cm + ag
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-8)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 16, 4)))
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))))
	if co&4095 != 0 {
		goto Y
	}
	a3 = a2 & 32767
Z:
	ah = a3
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	db = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = db
	Fn57954(m, l2, l3, ah, c+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ah<<2)), 0, 4)))
	a4 = i(u(cq)>>30)&1 + a0
	a5 = -1
	a6 = af + a5
	if a6 != a5 {
		af = a6
		a0 = a4
		ag = ag + -12
		goto W
	}
	C = a4
	goto D
Y:
	a3 = i(u(a2) >> 16)
	goto Z
E:
	be = i(512) << (uint(bd) % 32)
	goto F
J:
	bt = z + aL*-13
	l = d
	f = 0
	n = l1
	o = bo + bn
aa:
	if f != e {
		goto ab
	}
	if l2 == 0 {
		w = e
		goto i
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cC&4 == 0 {
		w = e
		goto i
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bu = cD + e*12
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 16, 4)))
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 2))))
	if cF&4095 != 0 {
		goto ac
	}
	bw = bv & 32767
ad:
	w = bw
i:
	bx = 0
	if w == bx {
		ap = bx
		goto ae
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l3+w<<2)), 8, 4)))
	ap = cG & 268435455
ae:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3+w<<2+12)), 0, 4)))
	if 0 <= E {
		goto af
	}
	F = -1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = F
	G = l1 + ap
	aq = G - n
	if aq == 0 {
		goto ag
	}
	base.MemoryCopy(m, l, n, aq)
ag:
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(G+5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bt+18)), 0, 8))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bt+13)), 0, 8))) = dd
	O = l + aq
	au = e + 1
	P = G + 13
	av = o
j:
	bG = au + 1
	bH = *I(p.Add(a, v(u(l3))+4))
	if u(bG) < u(bH) {
		l = O
		f = bG
		n = P
		o = av
		goto aa
	}
	aw = O
	bI = bH
	ax = P
	goto K
I:
	Fn58989(m, 167782, 510303, 1602)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cH&4 == 0 {
		ar = f
		goto ah
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	by = cI + f*12
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 16, 4)))
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 2))))
	if cK&4095 != 0 {
		goto ai
	}
	bA = bz & 32767
aj:
	ar = bA
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	de = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = de
	Fn57954(m, l2, l3, ar, c)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ar<<2)), 0, 4)))
	if cM&1073741824 == 0 {
		O = l
		au = f
		P = n
		av = o
		goto j
	}
	cN = i(*B(p.Add(a, v(u(l2))+47)))
	if cN&4 == 0 {
		K = f
		goto ak
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bB = cO + f*12
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 16, 4)))
	cQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 2))))
	if cQ&4095 != 0 {
		goto al
	}
	bD = bC & 32767
am:
	K = bD
ak:
	if K != 0 {
		goto an
	}
	as = 0
ao:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ad+K<<2)), 0, 4)))
	if 0 <= L {
		goto ap
	}
	x = -1
f:
	*I(p.Add(a, v(u(c))+20)) = x
	N = l1 + as + x
	bE = N + -20
	at = bE - n
	if at == 0 {
		goto aq
	}
	base.MemoryCopy(m, l, n, at)
aq:
	bF = o + -20
	bQ = -4
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(N+bQ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+bQ)), 0, 4))) = cS
	bR = -12
	df = *J(p.Add(a, base.MemoryEA(m, v(u(N+bR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+bR)), 0, 8))) = df
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8))) = dg
	O = l + at
	au = f
	P = N
	av = bF
	goto j
ac:
	bw = i(u(bv) >> 16)
	goto ad
af:
	if E&536870912 != 0 {
		F = -2
		goto e
	}
	if E&268435456 != 0 {
		F = -5
		goto e
	}
	F = E&268435455 - ap
	goto e
ai:
	bA = i(u(bz) >> 16)
	goto aj
al:
	bD = i(u(bC) >> 16)
	goto am
an:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(g+K<<2)), 0, 4)))
	as = cR & 268435455
	goto ao
ap:
	if L&536870912 != 0 {
		x = -2
		goto f
	}
	if L&268435456 != 0 {
		x = -5
		goto f
	}
	x = L&268435455 - as
	goto f
Q:
	bL = i(u(bK) >> 16)
	goto R
S:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(g+az<<2)), 0, 4)))
	q = cY & 268435455
	goto T
M:
	c8 = 1
	*B(p.Add(a, v(u(l0))+8)) = b(c8)
	c9 = *I(p.Add(a, u(l0)))
	da = y - c9
	*H(p.Add(a, v(u(l0))+4)) = h(da)
	m.G0 = c + 32
	return
}
func Fn58432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b1, b, b2, x, R, S, y, aT, T, V, aU, aV, W, b3, b4, X i
	var Y, c, aW, aX, Z, aY, aa, b5, ab, b6, aZ, b7, a0, b8, a1, b9 i
	var ac, ca, D, ad, cb, cc, a2, a3, cd, ae, af, ce, cf, z, a4, a5 i
	var E, F, ag, o, e, cg, ah, ch, a6, ci, a7, cj, a8, r, ck, ai i
	var G, a9, ba, bb, cl, cm, bc, cn, co, aj, bd, cp, cq, be, d, g i
	var cr, cs, h, ct, cu, bf, cv, bg, cw, bh, ak, cx, cy, al, cz, am i
	var an, cA, bi, cB, cC, cD, s, bj, bk, cE, cF, cG, cH, cI, bl, K i
	var bm, cJ, ao, ap, aq, bn, bo, bp, bq, br, ar, cK, as, at, au, bs i
	var bt, bu, bv, bw, av, cL, L, cM, cN, k, bx, aw, cO, by, cP, ax i
	var ay, az, aA, l, cQ, bz, cR, bA, aB, cS, bB, cT, bC, cU, cV, cW i
	var aC, t, cX, q, bD, aD, A, n, cY, aE, aF, cZ, bE, c0, c1, c2 i
	var w, bF, bG, c3, c4, c5, c6, c7, bH, N, bI, c8, aG, aH, aI, bJ i
	var bK, bL, bM, bN, aJ, c9, aK, aL, aM, bO, bP, bQ, bR, bS, aN, da i
	var C, bT, aO, bU, bV, db, dc, aP, aQ, O, aR, dd, bW, de, df, f i
	var bX, P, bY, dg, aS, bZ, dh, Q, di, b0 i
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds j
	b1 = m.G0
	b = b1 - 448
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 436, 4))) = l6
	*I(p.Add(a, v(u(b))+32)) = 100
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if b2&64 == 0 {
		goto u
	}
	x = *I(p.Add(a, v(u(l0))+20))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 2))))
	S = i(*H(p.Add(a, v(u(l1))+2)))
	y = R + S
	aT = y * 96
	T = aT + 36
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	aV = (aT + 43) & 33554408
	dj = j(*U(p.Add(a, v(u(V))+28)))
	if v(base.I64_extend_i32_u(aU)+base.I64_extend_i32_u(aV)) <= v(dj) {
		X = V
		Y = aU
		goto k
	}
	W = Fn59052(m, l6, T)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if W != 0 {
		goto v
	}
	c = 0
w:
	if T == 0 {
		goto x
	}
	base.MemoryFill(m, c, i(0), T)
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 36
	*I(p.Add(a, v(u(c))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = y
	aW = 0
	*I(p.Add(a, v(u(c))+4)) = aW
	*I(p.Add(a, u(c))) = l6
	if y == aW {
		goto y
	}
	aX = y
	Z = c + 124
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = l6
	aY = aX + -1
	if aY != 0 {
		aX = aY
		Z = Z + 96
		goto z
	}
y:
	*I(p.Add(a, v(u(c))+16)) = x
	aa = *I(p.Add(a, v(u(l0))+20))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 49, 1))))
	if b5&128 != 0 {
		goto A
	}
	ab = -3
B:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	aZ = i(u(b6)>>10) & 1023
	b7 = i(*B(p.Add(a, v(u(l0))+32)))
	if b7&64 == 0 {
		goto C
	}
	a0 = -1
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	a1 = b8 & 1023
	if a1 == 0 {
		ae = a0
		goto j
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 64, 4)))
	ac = 24
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	D = ca
	ad = 0
D:
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 2))))
	if cb&4095 != 0 {
		goto l
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if cc != b9+ab*ac+aZ*ac+ac {
		goto l
	}
	af = ad
E:
	if l3 != 0 {
		z = l3
		goto F
	}
	*I(p.Add(a, v(u(b))+28)) = 875
	*I(p.Add(a, v(u(b))+24)) = 516888
	dk = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = dk
	ce = Fn59087(m, l2, l0, b+32, -1, b+8, b+436)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	z = ce
F:
	if S != 0 {
		goto G
	}
	aw = 0
H:
	if R == 0 {
		Q = aw
		goto f
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	if l5 != 0 {
		goto I
	}
	cO = m.G1
	by = cO + 384
J:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	ax = 0
	ay = ax
	az = ax
	aA = ax
	l = aw
K:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4)))
	bz = cQ + aA
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+13)), 0, 1))))
	if cR&4 == 0 {
		f = l
		goto c
	}
	bA = *I(p.Add(a, v(u(c))+12))
	if bA != 0 {
		bC = bA
		goto L
	}
	aB = 0
	cS = *I(p.Add(a, v(u(b))+436))
	bB = Fn58296(m, 2, l0, l2, z, x, aB, aB, aB, b+440, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = bB
	bC = bB
L:
	cU = i(*H(p.Add(a, v(u(l1))+2)))
	cV = *I(p.Add(a, v(u(l1))+8))
	cW = *I(p.Add(a, v(u(b))+436))
	aC = 0
	t = Fn53106(m, bC, bz, x, b+20, cW, cP, l7, aC, aC, aC)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if t == 0 {
		goto M
	}
	q = cV + cU*20 + ay
	bD = q + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+13)), 0, 1))))
	if cY&64 == 0 {
		goto N
	}
	if aD != -4 {
		goto O
	}
	if n != -4 {
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if aF != cZ {
		N = 0
		goto g
	}
	bE = 1
	if aF == 0 {
		N = bE
		goto g
	}
	c0 = *I(p.Add(a, u(aE)))
	c1 = *I(p.Add(a, v(u(A))+4))
	c2 = *I(p.Add(a, v(u(aE))+4))
	w = 0
	bF = aF
P:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c2+w)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+w)), 0, 4)))
	if bG != c3 {
		goto m
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+w)), 0, 4)))
	c5 = *I(p.Add(a, u(A)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5+w)), 0, 4)))
	c7 = Fn9463(m, c4, c6, bG)
	a = m.M
	if c7 != 0 {
		goto m
	}
	bH = bF + -1
	if bH == 0 {
		N = bE
		goto g
	}
	w = w + 4
	bF = bH
	goto P
n:
	m.G0 = b + 448
	return b0
u:
	Fn58989(m, 1471016, 516888, 861)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4))) = Y + aV
	c = X + Y
	goto w
v:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	X = W
	Y = b4
	goto k
a:
	return 0
A:
	ab = -2
	goto B
j:
	af = ae
	goto E
C:
	a3 = 0
	cd = Fn54283(m, l0, aZ+1+ab, a3, a3)
	a = m.M
	ae = cd
	goto j
l:
	a2 = ad + 1
	if a1 != a2 {
		D = D + 12
		ad = a2
		goto D
	}
	ae = a0
	goto j
G:
	a4 = 12
	a5 = z + a4
	E = 0
	F = E
	ag = E
	o = E
	e = E
Q:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ah = cg & 67108864
	if ah == 0 {
		r = o
		goto R
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	a6 = ch + F
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 16, 4)))
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6+8)), 0, 2))))
	if cj&4095 != 0 {
		goto S
	}
	a8 = a7 & 32767
T:
	r = a8
R:
	if r != 0 {
		goto U
	}
	ai = 0
V:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a5+r<<2)), 0, 4)))
	if 0 <= G {
		goto W
	}
	be = -1
X:
	d = be
	g = l2 + ai
h:
	cr = *I(p.Add(a, v(u(l1))+8))
	if l4 == 0 {
		goto o
	}
	if af == o {
		k = e
		goto b
	}
	if af+1 != o {
		goto o
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 49, 1))))
	if cs&128 == 0 {
		k = e
		goto b
	}
o:
	h = cr + ag
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 1))))
	if ah == 0 {
		ak = o
		goto Y
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	bf = cu + F
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 16, 4)))
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bf+8)), 0, 2))))
	if cw&4095 != 0 {
		goto Z
	}
	bh = bg & 32767
aa:
	ak = bh
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 4))) = 156
	*I(p.Add(a, v(u(b))+440)) = 340804
	dl = *J(p.Add(a, v(u(b))+440))
	*J(p.Add(a, u(b))) = dl
	Fn57954(m, l0, z, ak, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(a5+ak<<2)), 0, 4)))
	if base.B2i32(cy&1073741824 == 0) == ct&1 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+13)), 0, 1))))
	if cz&64 == 0 {
		goto ab
	}
	if al != -4 {
		goto ac
	}
	if d != -4 {
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if an != cA {
		K = 0
		goto i
	}
	bi = 1
	if an == 0 {
		K = bi
		goto i
	}
	cB = *I(p.Add(a, u(am)))
	cC = *I(p.Add(a, v(u(g))+4))
	cD = *I(p.Add(a, v(u(am))+4))
	s = 0
	bj = an
ad:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(cD+s)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cC+s)), 0, 4)))
	if bk != cE {
		goto p
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cB+s)), 0, 4)))
	cG = *I(p.Add(a, u(g)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG+s)), 0, 4)))
	cI = Fn9463(m, cF, cH, bk)
	a = m.M
	if cI != 0 {
		goto p
	}
	bl = bj + -1
	if bl == 0 {
		K = bi
		goto i
	}
	s = s + 4
	bj = bl
	goto ad
ae:
	aw = k
	goto H
S:
	a8 = i(u(a7) >> 16)
	goto T
U:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(z+8+r<<2)), 0, 4)))
	ai = ck & 268435455
	goto V
W:
	if G&536870912 != 0 {
		goto af
	}
	a9 = 0
	if G&268435456 != 0 {
		d = a9
		g = a9
		goto h
	}
	ba = 0
	bb = G&268435455 - ai
	switch bb + 5 {
	case 0:
		d = ba
		g = ba
		goto h
	default:
		be = bb
		goto X
	case 3:
	}
af:
	if ah == 0 {
		bc = r
		goto ag
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(cl+r<<1)), 0, 2))))
	bc = cm
ag:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+bc*12)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if aj == 0 {
		bd = 0
		d = bd
		g = bd
		goto h
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	d = cq
	g = cp
	goto h
b:
	bx = F + 12
	if S*a4 != bx {
		F = bx
		ag = ag + 20
		o = o + 1
		e = k
		goto Q
	}
	goto ae
Z:
	bh = i(u(bg) >> 16)
	goto aa
d:
	cL = *I(p.Add(a, v(u(c))+28))
	L = cL + e*96
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 8))) = dm
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+44)), 0, 4))) = cM
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+36)), 0, 8))) = dn
	Fn53995(m, L, o, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	k = e + 1
	goto b
ab:
	if d != al {
		goto d
	}
	if u(d+1) < 2 {
		k = e
		goto b
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = 0
	if d == as {
		av = as
		goto q
	}
	at = cK
	au = g
	bs = d
ah:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if bt != bu {
		goto ai
	}
	bv = 1
	bw = bs + -1
	if bw != 0 {
		at = at + bv
		au = au + bv
		bs = bw
		goto ah
	}
	av = as
q:
	if av == 0 {
		k = e
		goto b
	}
	goto d
ac:
	if al != d {
		goto d
	}
	bm = -3
	if d&bm == bm {
		k = e
		goto b
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ao = 0
	if d == ao {
		ar = ao
		goto r
	}
	ap = cJ
	aq = g
	bn = d
aj:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if bo != bp {
		goto ak
	}
	bq = 1
	br = bn + -1
	if br != 0 {
		ap = ap + bq
		aq = aq + bq
		bn = br
		goto aj
	}
	ar = ao
r:
	if ar != 0 {
		goto d
	}
	k = e
	goto b
al:
	if K == 0 {
		goto d
	}
	k = e
	goto b
i:
	goto al
p:
	K = 0
	goto i
ak:
	ar = bo - bp
	goto r
ai:
	av = bt - bu
	goto q
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = 111
	b0 = 0
	goto n
f:
	*I(p.Add(a, v(u(c))+24)) = Q
	b0 = c
	goto n
I:
	by = l5 + 264
	goto J
am:
	P = *I(p.Add(a, v(u(b))+20))
	if P == 0 {
		Q = f
		goto f
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	Fn59059(m, P)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if bY == 0 {
		Q = f
		goto f
	}
	aS = bY
an:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	Fn59057(m, P, aS)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if bZ != 0 {
		aS = bZ
		goto an
	}
	Q = f
	goto f
c:
	bX = az + 1
	if R != bX {
		ay = ay + 20
		az = bX
		aA = aA + 40
		l = f
		goto K
	}
	goto am
e:
	da = *I(p.Add(a, v(u(c))+28))
	C = da + l*96
	bT = *I(p.Add(a, v(u(b))+436))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 20, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	do = j(*U(p.Add(a, v(u(aO))+28)))
	if v(base.I64_extend_i32_u(bU)+24) <= v(do) {
		aP = bU
		aQ = aO
		goto ao
	}
	bV = Fn59052(m, bT, 20)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 40, 4)))
	aP = dc
	aQ = bV
ao:
	O = aQ + aP
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 4))) = aP + 24
	aR = 16
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(t+aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+aR)), 0, 4))) = dd
	bW = 8
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(t+bW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+bW)), 0, 8))) = dp
	dq = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = dq
	de = *I(p.Add(a, base.MemoryEA(m, v(u(q+aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+44)), 0, 4))) = de
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+36)), 0, 8))) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(C))+28)) = ds
	Fn58061(m, C, az, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f = l + 1
	goto c
N:
	if n != aD {
		goto e
	}
	if u(n+1) < 2 {
		f = l
		goto c
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aK = 0
	if n == aK {
		aN = aK
		goto s
	}
	aL = c9
	aM = A
	bO = n
ap:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if bP != bQ {
		goto aq
	}
	bR = 1
	bS = bO + -1
	if bS != 0 {
		aL = aL + bR
		aM = aM + bR
		bO = bS
		goto ap
	}
	aN = aK
s:
	if aN == 0 {
		f = l
		goto c
	}
	goto e
O:
	if aD != n {
		goto e
	}
	bI = -3
	if n&bI == bI {
		f = l
		goto c
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aG = 0
	if n == aG {
		aJ = aG
		goto t
	}
	aH = c8
	aI = A
	bJ = n
ar:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if bK != bL {
		goto as
	}
	bM = 1
	bN = bJ + -1
	if bN != 0 {
		aH = aH + bM
		aI = aI + bM
		bJ = bN
		goto ar
	}
	aJ = aG
t:
	if aJ != 0 {
		goto e
	}
	f = l
	goto c
at:
	if N == 0 {
		goto e
	}
	f = l
	goto c
g:
	goto at
m:
	N = 0
	goto g
as:
	aJ = bK - bL
	goto t
aq:
	aN = bP - bQ
	goto s
}
func Fn60176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cO, c, ac, cP, ad, cQ, cR, cS, cT, cU, aY, ae, cV, cW, cX, aZ i
	var a0, F, af, a1, cY, a2, ag, cZ, c0, c1, c2, c3, c4, c5, a3, c6 i
	var l, r, a4, a5, a6, a7, a8, a9, c7, n, c8, G, w, ah, c9, C i
	var ai, ba, aj, bb, J, o, bc, ak, bd, be, bf, bg, bh, bi, bj, al i
	var da, K, db, dc, bk, dd, L, de, bl, bm, df, dg, d, dh, bn, di i
	var j, dj, D, am, bo, dk, bp, bq, br, an, bs, bt, bu, ao, bv, bw i
	var bx, by, N, dl, dm, dn, O, x, P, y, bz, bA, do, bB, bC, Q i
	var ap, R, bD, bE, bF, aq, T, ar, as, at, au, V, av, bG, dp, bH i
	var bI, W, bJ, bK, aw, X, ax, bL, ay, az, bM, bN, aA, aB, aC, bO i
	var dq, dr, bP, aD, bQ, ds, bR, bS, bT, bU, bV, bW, dt, du, dv, bX i
	var bY, bZ, aE, b0, aF, Y, dw, b1, dx, b2, b3, b4, dy, b5, dz, b6 i
	var b7, aG, b8, b9, aH, dA, ca, dB, cb, cc, cd, ce, cf, dC, cg, aI i
	var aJ, ch, ci, cj, ck, aK, cl, Z, aL, dD, aM, cm, cn, aN, co, cp i
	var aO, aP, cq, cr, dE, E, dF, cs, aQ, ct, q, z, cu, cv, cw, cx i
	var aR, aa, cy, cz, cA, cB, cC, aS, cD, aT, cE, aU, aV, ab, cF, cG i
	var aW, cH, A, cI, dG, aX, cJ, cK, dH, cL, cM, cN, e, f, g, s i
	var t i
	_, _ = dD, dH
	cO = m.G0
	c = cO - 400
	m.G0 = c
	base.MemoryFill(m, c+128, i(0), i(120))
	base.MemoryFill(m, c, i(0), i(120))
	ac = 65535
	if l2 == 0 {
		s = c
		t = ac
		goto c
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < cP {
		s = c
		t = ac
		goto c
	}
	ad = 1
	if 3 < l0 {
		e = l2
		f = c
		g = ad
		goto a
	}
	if l1 == 0 {
		e = l2
		f = c
		g = ad
		goto a
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if cQ == 0 {
		e = l2
		f = c
		g = ad
		goto a
	}
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526384), 4)))))
	if cR == 2 {
		goto g
	}
	cS = Fn60174(m, 18526384)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto d
	}
	if cS == 0 {
		goto g
	}
	cU = *I(p.Add(a, u(l2)))
	if 0 < cU {
		goto k
	}
	aY = 0
	ae = Fn60035(m, aY, 11486020, 11486024, 24835, aY, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18526392, 4))) = ae
	cW = *I(p.Add(a, u(l2)))
	if cW < 1 {
		goto l
	}
k:
	cX = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526392, 4))) = cX
m:
	Fn60173(m, 18526348)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto d
	}
	c0 = 0
	*I(p.Add(a, k[51])) = 24836
	c1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c0, i(18526372), 4)))))
	Fn8040(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto d
	}
	c3 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, k[52])) = c3
	Fn60175(m, 18526384)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto d
	}
n:
	c6 = *I(p.Add(a, u(l2)))
	if 0 < c6 {
		s = c
		t = ac
		goto c
	}
	l = -3
o:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l+3)), 0, 1))))
	if r == 0 {
		goto p
	}
	if u((r+-65)&255) < 26 {
		goto q
	}
	a4 = r
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l+3)), 0, 1))) = b(a4)
	if u((r+-97)&255) < 26 {
		goto s
	}
	a5 = r
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+128+l+3)), 0, 1))) = b(a5)
	a6 = l + 1
	if a6 != 117 {
		l = a6
		goto o
	}
	cM = l2
	cN = c
u:
	e = cM
	f = cN
	g = 12
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = g
	s = f
	t = 65535
c:
	m.G0 = s + 400
	return t
g:
	c5 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18526388, 4)))
	if c5 < a3 {
		e = l2
		f = c
		g = a3
		goto a
	}
	goto n
d:
	return 0
l:
	aZ = 0
	if ae == aZ {
		ag = aZ
		goto h
	}
	a0 = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if F == a0 {
		ag = a0
		goto h
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	a1 = 8
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 1))))
	if cY != 0 {
		goto v
	}
	a2 = af
w:
	ag = F + a2&65535
h:
	*I(p.Add(a, k[53])) = ag
	goto m
v:
	a2 = af<<(uint(a1)%32) | i(u(af)>>(uint(a1)%32))
	goto w
p:
	a7 = c + l
	a8 = 3
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+a8)), 0, 1))) = b(a9)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+128+l+a8)), 0, 1))) = b(a9)
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if c7 != 60 {
		goto x
	}
	n = 12
	if l0 != 2 {
		e = l2
		f = c
		g = n
		goto a
	}
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+2)), 0, 1))))
	if c8 != 62 {
		e = l2
		f = c
		g = n
		goto a
	}
	G = l + 2
	if u(G) < 3 {
		goto y
	}
	w = l + 1
z:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))))
	if ah == 45 {
		C = w
		ai = ah
		goto i
	}
	if 2 < u(w) {
		w = w + -1
		goto z
	}
	C = w
	ai = ah
i:
	if ai&255 != 45 {
		e = l2
		f = c
		g = n
		goto a
	}
	if 7 < u(l-C) {
		e = l2
		f = c
		g = n
		goto a
	}
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 1))) = b(ba)
	aj = C + 1
	if u(aj) < u(G) {
		goto A
	}
	bb = aj
B:
	J = aj
	o = ba
C:
	if u(G) <= u(J) {
		goto D
	}
	bc = -48
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+J)), 0, 1))))
	if u((ak+bc)&255) < 10 {
		bd = bc
		goto E
	}
	if 5 < u((ak+-97)&255) {
		e = l2
		f = c
		g = n
		goto a
	}
	bd = -87
E:
	be = o<<4 + ak + bd
	if be <= 1114111 {
		J = J + 1
		o = be
		goto C
	}
	e = l2
	f = c
	g = n
	goto a
q:
	a4 = r | 32
	goto r
s:
	a5 = r + -32
	goto t
x:
	dd = 0
	L = *I(p.Add(a, k[53]))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	bl = L + de
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if bm == dd {
		aQ = l0
		ct = l2
		q = c
		z = L
		goto F
	}
	df = l0
	dg = l2
	d = c
	dh = L
	bn = bm
	di = l0 & -3
	j = bl + 4
G:
	if di != 0 {
		goto b
	}
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))))
	switch dj {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
b:
	dF = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 10, 2))))
	cs = bn + -1
	if cs != 0 {
		bn = cs
		j = j + dF
		goto G
	}
	aQ = df
	ct = dg
	q = d
	z = dh
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 336, 4))) = q + 128
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 340, 4))) = 65535
	cu = q + 336
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	cw = z + cv
	cx = 2
	aR = cw + cx
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 2))))
	if u(aa) < u(cx) {
		ab = 0
		goto J
	}
	cy = 0
	cz = aa
	cA = cy
	cB = aa
	cC = cy
K:
	aS = i(u(cA+cz) >> 1)
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR+aS*6)), 0, 2))))
	if cD != 0 {
		goto L
	}
	aT = cB
M:
	cE = aT & 65535
	if cD != 0 {
		goto N
	}
	aU = aS
O:
	aV = aU & 65535
	if aV < cE+-1 {
		cz = cE
		cA = aV
		cB = aT
		cC = aU
		goto K
	}
	ab = aV * 6
J:
	cF = aa * 6
	if u(cF) <= u(ab) {
		goto e
	}
	cG = aR + ab
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 2))))
	if 34814 < u(aW) {
		cJ = aW
		cK = cG
		goto P
	}
	cH = aW
	A = ab + cv + z + 8
Q:
	cI = cH << 5 & 2097120
	dG = Fn60182(m, z, A+-6, cI, cI|31, cu, aQ)
	a = m.M
	if dG == 0 {
		goto e
	}
	if u(aR+cF) <= u(A) {
		goto e
	}
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if u(aX) <= 34814 {
		cH = aX
		A = A + 6
		goto Q
	}
	cJ = aX
	cK = A + 0
P:
	if cJ != 34815 {
		goto e
	}
	dH = Fn60182(m, z, cK, 1114080, 1114111, cu, aQ)
	a = m.M
e:
	cL = *I(p.Add(a, v(u(q))+340))
	if cL != 65535 {
		s = q
		t = cL
		goto c
	}
	cM = ct
	cN = q
	goto u
y:
	if l != 0 {
		e = l2
		f = c
		g = n
		goto a
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	C = 2
	ai = c9
	goto i
A:
	bb = G
	goto B
D:
	if o < 64976 {
		goto R
	}
	bf = 30
	if u(o) < 65008 {
		al = bf
		goto j
	}
	bg = 65534
	if o&bg == bg {
		al = bf
		goto j
	}
R:
	if o&-1024 == 55296 {
		goto S
	}
	bh = 32
T:
	bi = Fn59900(m, o)
	a = m.M
	if bi == 18 {
		goto U
	}
	bj = bi
V:
	al = bj
j:
	da = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+bb)), 0, 1))) = b(da)
	K = 0
W:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[54]))), 0, 4)))
	dc = Fn9471(m, c|1, db)
	a = m.M
	if dc != 0 {
		goto X
	}
	if al<<2 != K {
		e = l2
		f = c
		g = n
		goto a
	}
	s = c
	t = o
	goto c
S:
	bh = 31
	goto T
U:
	bj = bh
	goto V
X:
	bk = K + 4
	if bk != 132 {
		K = bk
		goto W
	}
	e = l2
	f = c
	g = n
	goto a
f:
	if E != 65535 {
		s = d
		t = E
		goto c
	}
	goto b
I:
	O = j + 12
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))))
	P = O + x<<1
	y = d + 128
Y:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bz == 0 {
		goto Z
	}
	bA = 1
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bz == do {
		P = P + bA
		y = y + bA
		goto Y
	}
	E = 65535
	goto f
H:
	D = 0
aa:
	am = d + 128 + D
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+D+12)), 0, 1))))
	if bo == 0 {
		goto ab
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if bo == dk {
		D = D + 1
		goto aa
	}
	goto b
ab:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))))
	if bp != 0 {
		goto ac
	}
	by = am
	N = 0
ad:
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	if dl != 0 {
		goto b
	}
	dm = *I(p.Add(a, u(j)))
	if u(N) < u(dm) {
		goto b
	}
	dn = *I(p.Add(a, v(u(j))+4))
	if u(dn) < u(N) {
		goto b
	}
	E = N
	goto f
ac:
	bq = (bp + -1) & 65535
	br = 1
	an = am
	bs = 0
	bt = bq + br
ae:
	bu = -48
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if u((ao+bu)&255) < 10 {
		bv = bu
		goto af
	}
	if 5 < u((ao+-65)&255) {
		goto b
	}
	bv = -55
af:
	bw = bv + ao | bs<<4
	bx = bt + -1
	if bx != 0 {
		an = an + 1
		bs = bw
		bt = bx
		goto ae
	}
	by = d + 128 + bq + D + br
	N = bw
	goto ad
Z:
	bB = *I(p.Add(a, v(u(j))+4))
	bC = *I(p.Add(a, u(j)))
	Q = d + 320
	ap = 0
	R = (x + -1) & 65535
	if R == ap {
		bE = ap
		goto ag
	}
	bD = R << 1
	if bD == 0 {
		goto ah
	}
	base.MemoryFill(m, Q+(R-(x+-2)&65535)<<1, i(0), bD)
ah:
	bE = R
ag:
	bF = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))) = h(bF)
	aq = 64
	T = P + 1
	ar = d + 288
	as = d + 256
	at = d + 336
	au = ap
	V = bF
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = T
	if au&65535 == 0 {
		W = T
		goto aj
	}
	av = T
	bG = au
ak:
	dp = Fn9478(m, av)
	a = m.M
	bH = av + dp + 1
	bI = bG + -1
	if bI&65535 != 0 {
		av = bH
		bG = bI
		goto ak
	}
	W = bH
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = W
	bJ = W + 1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bK != 0 {
		goto al
	}
	aA = aq
	aB = bJ
	aC = at
am:
	if V == bE {
		goto an
	}
	bO = V << 1
	dq = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+bO)), 0, 2))))
	dr = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+bO)), 0, 2))))
	bP = dq + (dr ^ -1)
	if bP&65535 == 0 {
		bT = aB
		goto ao
	}
	aD = aB
	bQ = bP
ap:
	ds = Fn9478(m, aD)
	a = m.M
	bR = aD + ds + 1
	bS = bQ + -1
	if bS&65535 != 0 {
		aD = bR
		bQ = bS
		goto ap
	}
	bT = bR
ao:
	bU = 4
	bV = 1
	bW = V + bV
	dt = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+bW<<(uint(bV)%32))), 0, 2))))
	aq = aA
	T = bT
	ar = ar + bU
	as = as + bU
	at = aC
	au = dt
	V = bW
	goto ai
aq:
	dv = Fn9471(m, y, d+336)
	a = m.M
	if dv == 0 {
		E = bC
		goto f
	}
	bX = 1
	bY = bC + bX
	if bB+bX <= bY {
		goto b
	}
	bZ = x + -1
	aE = bZ & 65535
	b0 = aE << 1
	aF = d + 320 + b0
	Y = bY
ar:
	dw = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	b1 = dw + 1
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+b0)), 0, 2))))
	if u(b1&65535) < u(dx) {
		cb = aF
		cc = aE
		cd = b1
		goto as
	}
	b2 = aF
	b3 = aE
	b4 = bZ
at:
	dy = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 2))) = h(dy)
	b5 = b3 << 2
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(d+288+b5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+256+b5)), 0, 4))) = dz
	b6 = b4 + -1
	b7 = 65535
	aG = b6 & b7
	b8 = 1
	b9 = aG << (uint(b8) % 32)
	aH = d + 320 + b9
	dA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	ca = dA + b8
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+b9)), 0, 2))))
	if u(dB) <= u(ca&b7) {
		b2 = aH
		b3 = aG
		b4 = b6
		goto at
	}
	cb = aH
	cc = aG
	cd = ca
as:
	*H(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 2))) = h(cd)
	ce = d + 256 + cc<<2
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	dC = Fn9478(m, cf)
	a = m.M
	*I(p.Add(a, u(ce))) = cf + dC + 1
	if x == 0 {
		cr = y
		goto au
	}
	cg = 0
	aI = cg
	aJ = y
	ch = cg
av:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d+256+ch<<2)), 0, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if cj == 0 {
		cp = aI
		aO = aJ
		goto aw
	}
	ck = aI
	aK = aJ
	cl = ci
	Z = cj
ax:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	dD = base.B2i32(Z&255 == aL)
	if Z&255 == aL {
		goto ay
	}
	aM = 99
az:
	cm = 1
	cn = aK + cm
	if Z&255 == aL {
		goto aA
	}
	aN = 9359917
aB:
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if co != 0 {
		ck = aM
		aK = cn
		cl = aN
		Z = co
		goto ax
	}
	cp = aM
	aO = cn
aw:
	aP = cp + 1
	cq = aP & 65535
	if u(cq) < u(x) {
		aI = aP
		aJ = aO
		ch = cq
		goto av
	}
	if 98 < u(aP&65535) {
		goto aC
	}
	cr = aO
au:
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))))
	if dE == 0 {
		E = Y
		goto f
	}
aC:
	if base.B2i32(Y == bB) == 0 {
		Y = Y + 1
		goto ar
	}
	goto b
an:
	if aA&65535 == 0 {
		goto aD
	}
	du = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(du)
aD:
	goto aq
al:
	aw = aq
	X = at
	ax = bJ
	bL = bK
aE:
	if aw&65535 != 0 {
		goto aF
	}
	ay = 0
	az = X
aG:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	bN = ax + 1
	if bM != 0 {
		aw = ay
		X = az
		ax = bN
		bL = bM
		goto aE
	}
	aA = ay
	aB = bN
	aC = az
	goto am
aF:
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(bL)
	ay = aw + -1
	az = X + 1
	goto aG
ay:
	aM = ck
	goto az
aA:
	aN = cl + cm
	goto aB
L:
	aT = aS
	goto M
N:
	aU = cC
	goto O
}
func Fn60977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b2, c, aE, P, Q, aF, b3, b4, n, b5, z, b6, b7, b8, R, T i
	var aG, A, b9, ca, d, cb, cc, V, cd, o, ce, aH, aI, aJ, cf, W i
	var cg, C, aK, X, aL, ch, Y, aM, Z, ci, cj, ck, cl, aN, cm, aa i
	var cn, D, aO, ab, aP, co, ac, aQ, ad, cp, cq, cr, cs, ct, aR, cu i
	var aS, cv, ae, cw, E, aT, af, aU, cx, ag, aV, ah, cy, cz, ai, cA i
	var cB, cC, aW, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aX, aj, aY, cM i
	var aZ, F, a0, cN, a1, a2, ak, a3, a4, cO, a5, a6, a7, cP, al, a8 i
	var e, cQ, cR, a9, cS, cT, ba, G, cU, bb, cV, cW, cX, cY, cZ, c0 i
	var bc, c1, am, c2, K, bd, an, be, c3, ao, bf, ap, c4, c5, c6, c7 i
	var bg, c8, aq, c9, L, bh, ar, bi, da, as, bj, at, db, dc, dd, de i
	var df, dg, bk, dh, au, di, N, bl, av, bm, dj, aw, bn, ax, dk, dl i
	var dm, q i
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC j
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bo j
	var l, r, bp, bq, br, ay, bs, bt, s, bu, bv, bw, az, bx, by, bz j
	var t, bA, bB, bC, aA, bD, bE, dS, dT, dU, g, bF, bG, bH, bI, bJ j
	var bK, bL, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 j
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, f, em, O j
	var bM, w, bN, bO, bP, aB, bQ, bR, en, eo, x, bS, bT, bU, aC, bV j
	var bW, y, bX, bY, bZ, aD, b0, b1 j
	_ = cF
	b2 = m.G0
	c = b2 - 1200
	m.G0 = c
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 2))))
	if aE&1024 != 0 {
		goto g
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 2))))
	Q = c - (P+15)&131056
	m.G0 = Q
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if -1 < aF {
		n = 0
		goto m
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 300, 4)))
	n = b4
m:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, v(u(l0))+72)) = dn + base.I64_extend_i32_u(P)
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, v(u(l0))+80)) = do + 1
	dp = *J(p.Add(a, v(u(l0))+64))
	z = b5 | aF<<8&32512
	*J(p.Add(a, v(u(l0))+64)) = dp + base.I64_extend_i32_u(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = l4 + n + 2
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if u(l7) <= u(b6) {
		goto n
	}
	*I(p.Add(a, v(u(l0))+164)) = l7
n:
	if u(P) < u(z) {
		goto o
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18508, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 6288, 4)))
	if b8 != 0 {
		q = 1
		goto e
	}
	if aE&1 != 0 {
		goto p
	}
	R = 4
q:
	T = l4 + z
	aG = l0 + 1032
	A = 0
r:
	if A == 0 {
		goto s
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	base.MemoryCopy(m, b9, c+160, A)
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4))) = A
	if n == 0 {
		goto t
	}
	ca = *I(p.Add(a, v(u(c))+156))
	d = ca - n
	switch n + -1 {
	case 0:
		goto u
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
	default:
		bo = -1
	}
B:
	l = bo
d:
	cb = Fn60979(m, l0, l1, l2, l, Q, l5, l6, l7+1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto b
	}
t:
	V = *I(p.Add(a, v(u(c))+156))
	if u(T) <= u(V) {
		aI = V
		goto C
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	o = m.T0[cd].(func(*base.Module, i, i, i, i) i)(m, l2, n, c+156, c+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(c))+156))
	if o != 0 {
		goto D
	}
	aI = aH
C:
	if aI == T {
		goto g
	}
	aJ = c + 128
	cf = m.G0
	W = cf - 16
	m.G0 = W
	if -1 < l3 {
		r = l3
		C = aJ
		goto E
	}
	cg = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(cg)
	r = 0 - l3
	C = c + 129
E:
	aK = Fn65655(m, W+15, r)
	a = m.M
	X = C + aK
	if aK&1 != 0 {
		goto F
	}
	Y = X
	br = r
G:
	if u(Y) <= u(C) {
		goto H
	}
	aM = Y
	ay = br
I:
	Z = aM + -2
	bs = 100
	bt = base.I64_div_u_s(ay, bs)
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ay-bt*bs)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))) = h(ci)
	if u(C) < u(Z) {
		aM = Z
		ay = bt
		goto I
	}
H:
	cj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(cj)
	m.G0 = W + 16
	*I(p.Add(a, v(u(c))+20)) = z
	ck = *I(p.Add(a, v(u(c))+156))
	*I(p.Add(a, v(u(c))+24)) = ck - l4
	*I(p.Add(a, v(u(c))+16)) = c + 128
	Fn60820(m, l0, 496703, c+16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
b:
	q = 1
e:
	m.G0 = c + 1200
	return q
g:
	q = 0
	goto e
o:
	bk = c + 128
	dh = m.G0
	au = dh - 16
	m.G0 = au
	if -1 < l3 {
		y = l3
		N = bk
		goto J
	}
	di = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))) = b(di)
	y = 0 - l3
	N = c + 129
J:
	bl = Fn65655(m, au+15, y)
	a = m.M
	av = N + bl
	if bl&1 != 0 {
		goto K
	}
	aw = av
	bZ = y
L:
	if u(aw) <= u(N) {
		goto M
	}
	bn = aw
	aD = bZ
N:
	ax = bn + -2
	b0 = 100
	b1 = base.I64_div_u_s(aD, b0)
	dk = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aD-b1*b0)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))) = h(dk)
	if u(N) < u(ax) {
		bn = ax
		aD = b1
		goto N
	}
M:
	dl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(dl)
	m.G0 = au + 16
	*I(p.Add(a, u(c))) = c + 128
	Fn60820(m, l0, 195155, c)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
p:
	R = 65
	goto q
u:
	dR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bo = dR << 10
	goto B
v:
	dP = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	dQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	l = dP<<18 | dQ<<10
	goto d
w:
	dM = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	dN = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dO = j(*B(p.Add(a, u(d))))
	l = dM<<18 | dN<<10 | dO<<26
	goto d
x:
	dI = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	dJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	dK = j(*B(p.Add(a, v(u(d))+1)))
	dL = j(*B(p.Add(a, u(d))))
	l = dI<<18 | dJ<<10 | dK<<26 | dL<<34
	goto d
y:
	dD = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	dE = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	dF = j(*B(p.Add(a, v(u(d))+2)))
	dG = j(*B(p.Add(a, v(u(d))+1)))
	dH = j(*B(p.Add(a, u(d))))
	l = dD<<18 | dE<<10 | dF<<26 | dG<<34 | dH<<42
	goto d
z:
	dx = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	dy = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	dz = j(*B(p.Add(a, v(u(d))+3)))
	dA = j(*B(p.Add(a, v(u(d))+2)))
	dB = j(*B(p.Add(a, v(u(d))+1)))
	dC = j(*B(p.Add(a, u(d))))
	l = dx<<18 | dy<<10 | dz<<26 | dA<<34 | dB<<42 | dC<<50
	goto d
A:
	dq = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	dr = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	ds = j(*B(p.Add(a, v(u(d))+4)))
	dt = j(*B(p.Add(a, v(u(d))+3)))
	du = j(*B(p.Add(a, v(u(d))+2)))
	dv = j(*B(p.Add(a, v(u(d))+1)))
	dw = j(*B(p.Add(a, u(d))))
	l = dq<<18 | dr<<10 | ds<<26 | dt<<34 | du<<42 | dv<<50 | dw<<58
	goto d
a:
	return 0
D:
	if u(aH) <= u(T) {
		goto O
	}
	aN = c + 128
	cm = m.G0
	aa = cm - 16
	m.G0 = aa
	if -1 < l3 {
		s = l3
		D = aN
		goto P
	}
	cn = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(cn)
	s = 0 - l3
	D = c + 129
P:
	aO = Fn65655(m, aa+15, s)
	a = m.M
	ab = D + aO
	if aO&1 != 0 {
		goto Q
	}
	ac = ab
	bw = s
R:
	if u(ac) <= u(D) {
		goto S
	}
	aQ = ac
	az = bw
T:
	ad = aQ + -2
	bx = 100
	by = base.I64_div_u_s(az, bx)
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(az-by*bx)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))) = h(cp)
	if u(D) < u(ad) {
		aQ = ad
		az = by
		goto T
	}
S:
	cq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(cq)
	m.G0 = aa + 16
	*I(p.Add(a, v(u(c))+32)) = c + 128
	Fn60820(m, l0, 195182, c+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
F:
	aL = X + -1
	bp = 10
	bq = base.I64_div_u_s(r, bp)
	ch = base.I32_wrap_i64(r-bq*bp) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(ch)
	Y = aL
	br = bq
	goto G
O:
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, u(l5))) = bz + 1
	if bz == 0 {
		goto h
	}
	cs = *I(p.Add(a, v(u(l2))+32))
	ct = *I(p.Add(a, v(u(l1))+168))
	aR = Fn55796(m, cs, ct, c+160, o, R, c+120)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aR < 0 {
		goto h
	}
	aS = c + 128
	cv = m.G0
	ae = cv - 16
	m.G0 = ae
	if -1 < l3 {
		t = l3
		E = aS
		goto U
	}
	cw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(cw)
	t = 0 - l3
	E = c + 129
U:
	aT = Fn65655(m, ae+15, t)
	a = m.M
	af = E + aT
	if aT&1 != 0 {
		goto V
	}
	ag = af
	bC = t
W:
	if u(ag) <= u(E) {
		goto X
	}
	aV = ag
	aA = bC
Y:
	ah = aV + -2
	bD = 100
	bE = base.I64_div_u_s(aA, bD)
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aA-bE*bD)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))) = h(cy)
	if u(E) < u(ah) {
		aV = ah
		aA = bE
		goto Y
	}
X:
	cz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(cz)
	m.G0 = ae + 16
	ai = 1
	if R&ai == 0 {
		goto i
	}
	if aR != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+80)) = c + 128
	Fn60820(m, l0, 183823, c+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	q = ai
	goto e
Q:
	aP = ab + -1
	bu = 10
	bv = base.I64_div_u_s(s, bu)
	co = base.I32_wrap_i64(s-bv*bu) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(co)
	ac = aP
	bw = bv
	goto R
h:
	cC = i(*B(p.Add(a, v(u(l0))+171)))
	if cC&2 == 0 {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18524, 4)))
	dS = *J(p.Add(a, u(l5)))
	if dS == 1 {
		goto Z
	}
	switch aW {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
j:
	cL = *I(p.Add(a, v(u(c))+120))
	aX = cL<<3 + (l0 + 896) + -8
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	*J(p.Add(a, u(aX))) = dT + 1
f:
	cN = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 544, 4)))
	if o == a1 {
		a7 = 0
		goto ac
	}
	a2 = 0
	ak = c + 160
	a3 = o - a1
ad:
	a4 = 1
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	a5 = base.I32_rotl(a2, a4) + cO
	a6 = a3 + -1
	if a6 != 0 {
		a2 = a5
		ak = ak + a4
		a3 = a6
		goto ad
	}
	a7 = a5
ac:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, u(l6))) = cP + a7
	al = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 544, 4)))
	e = c + 160 + o - (0 + a8)
	switch a8 + -2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	default:
		f = 0
	}
c:
	cQ = i(*B(p.Add(a, v(u(al))+528)))
	if cQ&5 != 0 {
		O = f
		goto al
	}
	em = j(*U(p.Add(a, v(u(al))+272)))
	O = f * em
al:
	cR = i(*B(p.Add(a, v(u(l2))+6)))
	if cR&128 == 0 {
		goto k
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))))
	if a9 == 255 {
		goto am
	}
	ba = a9 + 1
an:
	G = c + 160 + ba
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bb = cU << 24
	if -1 < bb {
		goto k
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	*J(p.Add(a, v(u(c))+112)) = 0
	cY = *I(p.Add(a, u(l1)))
	cZ = Fn60979(m, l0, l1, cY+344, O, Q, c+112, l6, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto b
	}
	bM = *J(p.Add(a, v(u(c))+112))
	if bM == 0-base.I64_extend_i32_s(cW<<8|cX|cV<<16|bb) {
		goto ao
	}
	bc = c + 128
	c1 = m.G0
	am = c1 - 16
	m.G0 = am
	if -1 < l3 {
		w = l3
		K = bc
		goto ap
	}
	c2 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))) = b(c2)
	w = 0 - l3
	K = c + 129
ap:
	bd = Fn65655(m, am+15, w)
	a = m.M
	an = K + bd
	if bd&1 != 0 {
		goto aq
	}
	ao = an
	bP = w
ar:
	if u(ao) <= u(K) {
		goto as
	}
	bf = ao
	aB = bP
at:
	ap = bf + -2
	bQ = 100
	bR = base.I64_div_u_s(aB, bQ)
	c4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aB-bR*bQ)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))) = h(c4)
	if u(K) < u(ap) {
		bf = ap
		aB = bR
		goto at
	}
as:
	c5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(c5)
	m.G0 = am + 16
	*I(p.Add(a, v(u(c))+68)) = V - l4
	*I(p.Add(a, v(u(c))+64)) = c + 128
	Fn60820(m, l0, 51369, c+64)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
V:
	aU = af + -1
	bA = 10
	bB = base.I64_div_u_s(t, bA)
	cx = base.I32_wrap_i64(t-bB*bA) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(cx)
	ag = aU
	bC = bB
	goto W
i:
	*I(p.Add(a, v(u(c))+96)) = c + 128
	Fn60820(m, l0, 183855, c+96)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	q = ai
	goto e
Z:
	if aW != 2 {
		goto f
	}
	aj = *I(p.Add(a, v(u(l2))+32))
	aY = Fn61008(m, aj, c+160)
	a = m.M
	if aY == aj {
		goto au
	}
	cM = base.I32_div_s(aY-aj, i(28))
	aZ = cM
	F = aG
av:
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(F))) = dU + 1
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		F = F + 8
		goto av
	}
au:
	goto f
ab:
	cH = *I(p.Add(a, v(u(l2))+32))
	cI = *I(p.Add(a, v(u(l1))+168))
	cJ = Fn60980(m, cH, aG, cI, c+160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+120)) = cJ
	goto j
aa:
	cD = *I(p.Add(a, v(u(l2))+32))
	cE = *I(p.Add(a, v(u(l1))+168))
	cF = Fn55796(m, cD, cE, c+160, 2224, 65537, c+120)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto j
ae:
	ek = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	el = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	f = ek<<8 | el
	goto c
af:
	eh = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ei = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ej = j(*B(p.Add(a, u(e))))
	f = eh<<8 | ei | ej<<16
	goto c
ag:
	ed = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ee = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	ef = j(*B(p.Add(a, v(u(e))+1)))
	eg = j(*B(p.Add(a, u(e))))
	f = ed<<8 | ee | ef<<16 | eg<<24
	goto c
ah:
	d8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	d9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	ea = j(*B(p.Add(a, v(u(e))+2)))
	eb = j(*B(p.Add(a, v(u(e))+1)))
	ec = j(*B(p.Add(a, u(e))))
	f = d8<<8 | d9 | ea<<16 | eb<<24 | ec<<32
	goto c
ai:
	d2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	d3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	d4 = j(*B(p.Add(a, v(u(e))+3)))
	d5 = j(*B(p.Add(a, v(u(e))+2)))
	d6 = j(*B(p.Add(a, v(u(e))+1)))
	d7 = j(*B(p.Add(a, u(e))))
	f = d2<<8 | d3 | d4<<16 | d5<<24 | d6<<32 | d7<<40
	goto c
aj:
	dV = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	dW = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	dX = j(*B(p.Add(a, v(u(e))+4)))
	dY = j(*B(p.Add(a, v(u(e))+3)))
	dZ = j(*B(p.Add(a, v(u(e))+2)))
	d0 = j(*B(p.Add(a, v(u(e))+1)))
	d1 = j(*B(p.Add(a, u(e))))
	f = dV<<8 | dW | dX<<16 | dY<<24 | dZ<<32 | d0<<40 | d1<<48
	goto c
ak:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bF = 56
	bG = 65280
	bH = 40
	bI = 16711680
	bJ = 24
	bK = 4278190080
	bL = 8
	f = g<<(uint(bF)%64) | g&bG<<(uint(bH)%64) | (g&bI<<(uint(bJ)%64) | g&bK<<(uint(bL)%64)) | (j(v(g)>>(uint(bL)%64))&bK | j(v(g)>>(uint(bJ)%64))&bI | (j(v(g)>>(uint(bH)%64))&bG | j(v(g)>>(uint(bF)%64))))
	goto c
l:
	df = *I(p.Add(a, v(u(l0))+v(k[55])))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 6288, 4)))
	if dg == 0 {
		A = o
		goto r
	}
	goto b
k:
	c7 = *I(p.Add(a, v(u(l1))+4))
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(c7)), 40, 8)))
	if v(O) < v(eo) {
		goto aw
	}
	bg = c + 128
	c8 = m.G0
	aq = c8 - 16
	m.G0 = aq
	if -1 < l3 {
		x = l3
		L = bg
		goto ax
	}
	c9 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))) = b(c9)
	x = 0 - l3
	L = c + 129
ax:
	bh = Fn65655(m, aq+15, x)
	a = m.M
	ar = L + bh
	if bh&1 != 0 {
		goto ay
	}
	as = ar
	bU = x
az:
	if u(as) <= u(L) {
		goto aA
	}
	bj = as
	aC = bU
aB:
	at = bj + -2
	bV = 100
	bW = base.I64_div_u_s(aC, bV)
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aC-bW*bV)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))) = h(db)
	if u(L) < u(at) {
		bj = at
		aC = bW
		goto aB
	}
aA:
	dc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(dc)
	m.G0 = aq + 16
	*I(p.Add(a, v(u(c))+48)) = c + 128
	Fn60820(m, l0, 408079, c+48)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
am:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 161, 1))))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 162, 1))))
	ba = cS<<8 | cT + 3
	goto an
ao:
	en = *J(p.Add(a, u(l5)))
	*J(p.Add(a, u(l5))) = bM + en + -1
	goto l
aq:
	be = an + -1
	bN = 10
	bO = base.I64_div_u_s(w, bN)
	c3 = base.I32_wrap_i64(w-bO*bN) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))) = b(c3)
	ao = be
	bP = bO
	goto ar
aw:
	de = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, v(u(l0))+112)) = de + base.I32_wrap_i64(O)
	goto l
ay:
	bi = ar + -1
	bS = 10
	bT = base.I64_div_u_s(x, bS)
	da = base.I32_wrap_i64(x-bT*bS) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))) = b(da)
	as = bi
	bU = bT
	goto az
K:
	bm = av + -1
	bX = 10
	bY = base.I64_div_u_s(y, bX)
	dj = base.I32_wrap_i64(y-bY*bX) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))) = b(dj)
	aw = bm
	bZ = bY
	goto L
}
func Fn60979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aG, c, aH, aI, aJ, aK, S, aL, q, aM, k, T, r, U, aN, s i
	var V, t, aO, aP, aQ, aR, W, aS, w, aT, l, X, x, Y, aU, y i
	var Z, z, aV, aW, aX, aY, aa, aZ, A, a0, n, ab, C, ac, a1, D i
	var ad, E, a2, a3, a4, ae, a5, a6, af, a7, F, a8, o, ag, G, ah i
	var a9, K, ai, L, ba, bb, bc, bd, be, aj i
	var bf, bg, ak, d, al, am, an, N, ao, ap, O, e, aq, ar, as, P j
	var at, au, av, f, aw, ax, ay, Q, az, aA, g, aB, aC, aD, R, aE j
	var aF, bh, bi j
	aG = m.G0
	c = aG - 112
	m.G0 = c
	bf = j(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 2))))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 32, 8)))
	if v(l3+bf) <= v(bg) {
		goto c
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 556, 4)))
	ak = Fn52220(m, aJ, 0, 2, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	S = c + 80
	aL = m.G0
	q = aL - 16
	m.G0 = q
	if -1 < l3 {
		d = l3
		k = S
		goto d
	}
	aM = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(aM)
	d = 0 - l3
	k = c + 81
d:
	T = Fn65655(m, q+15, d)
	a = m.M
	r = k + T
	if T&1 != 0 {
		goto e
	}
	s = r
	an = d
f:
	if u(s) <= u(k) {
		goto g
	}
	V = s
	N = an
h:
	t = V + -2
	ao = 100
	ap = base.I64_div_u_s(N, ao)
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(N-ap*ao)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(aO)
	if u(k) < u(t) {
		V = t
		N = ap
		goto h
	}
g:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aP)
	m.G0 = q + 16
	aQ = i(*H(p.Add(a, v(u(l2))+10)))
	aR = *I(p.Add(a, v(u(l1))+4))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 32, 8)))
	W = c + 48
	aS = m.G0
	w = aS - 16
	m.G0 = w
	if -1 < O {
		e = O
		l = W
		goto i
	}
	aT = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(aT)
	e = 0 - O
	l = c + 49
i:
	X = Fn65655(m, w+15, e)
	a = m.M
	x = l + X
	if X&1 != 0 {
		goto j
	}
	y = x
	as = e
k:
	if u(y) <= u(l) {
		goto l
	}
	Z = y
	P = as
m:
	z = Z + -2
	at = 100
	au = base.I64_div_u_s(P, at)
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(P-au*at)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(aV)
	if u(l) < u(z) {
		Z = z
		P = au
		goto m
	}
l:
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aW)
	m.G0 = w + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = c + 48
	*I(p.Add(a, v(u(c))+32)) = c + 80
	Fn60820(m, l0, 192424, c+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	av = j(*H(p.Add(a, v(u(l2))+10)))
	if v(ak) < v(l3+av) {
		goto b
	}
	aY = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 8))) = ak & (0 - av)
c:
	if l3&1023 == 0 {
		goto n
	}
	aa = c + 80
	aZ = m.G0
	A = aZ - 16
	m.G0 = A
	if -1 < l3 {
		f = l3
		n = aa
		goto o
	}
	a0 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(a0)
	f = 0 - l3
	n = c + 81
o:
	ab = Fn65655(m, A+15, f)
	a = m.M
	C = n + ab
	if ab&1 != 0 {
		goto p
	}
	D = C
	ay = f
q:
	if u(D) <= u(n) {
		goto r
	}
	ad = D
	Q = ay
s:
	E = ad + -2
	az = 100
	aA = base.I64_div_u_s(Q, az)
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(Q-aA*az)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))) = h(a2)
	if u(n) < u(E) {
		ad = E
		Q = aA
		goto s
	}
r:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(a3)
	m.G0 = A + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1024
	*I(p.Add(a, v(u(c))+16)) = c + 80
	Fn60820(m, l0, 53873, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	aj = 1
t:
	m.G0 = c + 112
	return aj
a:
	return 0
e:
	U = r + -1
	al = 10
	am = base.I64_div_u_s(d, al)
	aN = base.I32_wrap_i64(d-am*al) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(aN)
	s = U
	an = am
	goto f
j:
	Y = x + -1
	aq = 10
	ar = base.I64_div_u_s(e, aq)
	aU = base.I32_wrap_i64(e-ar*aq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aU)
	y = Y
	as = ar
	goto k
n:
	ae = 0
	a5 = Fn61133(m, l1, l2, l3, 3, l4, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto u
	}
	af = c + 80
	a7 = m.G0
	F = a7 - 16
	m.G0 = F
	if -1 < l3 {
		g = l3
		o = af
		goto v
	}
	a8 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(a8)
	g = 0 - l3
	o = c + 81
v:
	ag = Fn65655(m, F+15, g)
	a = m.M
	G = o + ag
	if ag&1 != 0 {
		goto w
	}
	K = G
	aD = g
x:
	if u(K) <= u(o) {
		goto y
	}
	ai = K
	R = aD
z:
	L = ai + -2
	aE = 100
	aF = base.I64_div_u_s(R, aE)
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(R-aF*aE)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(ba)
	if u(o) < u(L) {
		ai = L
		R = aF
		goto z
	}
y:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(bb)
	m.G0 = F + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 80
	Fn60820(m, l0, 187548, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
p:
	ac = C + -1
	aw = 10
	ax = base.I64_div_u_s(f, aw)
	a1 = base.I32_wrap_i64(f-ax*aw) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(a1)
	D = ac
	ay = ax
	goto q
u:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	bi = j(*H(p.Add(a, v(u(l2))+10)))
	*J(p.Add(a, v(u(l0))+56)) = bh + bi
	bd = Fn60977(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		aj = ae
		goto t
	}
	goto b
w:
	ah = G + -1
	aB = 10
	aC = base.I64_div_u_s(g, aB)
	a9 = base.I32_wrap_i64(g-aC*aB) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(a9)
	K = ah
	aD = aC
	goto x
}
func Fn65218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, b, aA, aB, aC, x, g, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var d, c, ac, aM, k, aN, ad, ae, y, z, aO, V, aP, af, A, e i
	var aQ, W, aR, ag, ah, w, aS, aT, aU, o, q, aV, D, ai, aW, aX i
	var X, E, h, aY, Y, aj, aZ, a0, a1, a2, a3, a4, ak, al, a5, am i
	var a6, a7, G, H, K, an, a8, L, ao, r, N, O, P, a9, C, Q i
	var ba, bb, bc, bd, be, R, Z, ap, s, aq, bf, t, T, ar, as, aa i
	var bg, at, U, au, bh, ab, bi, bj, av, bk, bl, bm, bn, bo, l, bp i
	var aw, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, n, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY j
	var ax, ay, bZ f
	az = m.G0
	b = az - 64
	m.G0 = b
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aB = Fn65209(m, b+56, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	g = Fn9646(m, b+40, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto u
	}
	if x != 0 {
		Fn9016(m, x)
		a = m.M
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aF < 0 {
		goto v
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = aG
	bT = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = bT
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = b + 24
	Fn65222(m, b+56, l0+32, b+24, b+52)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 20, 4))) = l1
	d = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c != 0 {
		goto x
	}
	A = 0
c:
	e = Fn9012(m, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = W
	*I(p.Add(a, v(u(e))+8)) = d
	*I(p.Add(a, v(u(e))+4)) = d
	*I(p.Add(a, u(e))) = W
	ax = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aR = *I(p.Add(a, v(u(l0))+24))
	ay = base.F32_convert_i32_u(aR + 1)
	if c == W {
		goto y
	}
	if base.F32_lt(base.F32_mul(ax, base.F32_convert_i32_u(c)), ay) == 0 {
		t = c
		T = A
		goto d
	}
y:
	ag = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ah = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ay, ax)))
	if u(ah) < u(ag) {
		goto z
	}
	w = ah
A:
	if w == 1 {
		o = c
		q = 2
		goto i
	}
	if w&(w+-1) != 0 {
		goto B
	}
	o = c
	q = w
i:
	if u(o) < u(q) {
		h = q
		goto C
	}
	if u(o) <= u(q) {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+24))
	bZ = *F(p.Add(a, v(u(l0))+28))
	D = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aV), bZ)))
	if u(o) < 3 {
		goto j
	}
	if 1 < u(base.I32_popcnt(o)) {
		goto j
	}
	if u(D) < 2 {
		goto D
	}
	ai = i(1) << (uint(32-base.I32_clz(D+-1)) % 32)
E:
	X = ai
F:
	if u(X) < u(q) {
		goto G
	}
	E = X
H:
	if u(o) <= u(E) {
		goto a
	}
	if E == 0 {
		goto I
	}
	h = E
C:
	if u(h) < 1073741824 {
		goto J
	}
	Fn9770(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aE = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if x != 0 {
		Fn9016(m, x)
		a = m.M
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
h:
	return 0
f:
	bP = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < bP {
		goto K
	}
	bQ = *I(p.Add(a, u(g)))
	bR = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
K:
	m.G0 = b + 64
	return 0
L:
	bL = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 20, 4))) = l1
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bM {
		goto f
	}
	bN = *I(p.Add(a, u(n)))
	bO = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
	goto f
b:
	bH = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bI {
		goto M
	}
	bJ = *I(p.Add(a, u(g)))
	bK = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto h
v:
	aH = *I(p.Add(a, u(g)))
	aI = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, b+24, aH, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto w
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4))) = l1
	bk = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bk {
		goto N
	}
	bl = *I(p.Add(a, v(u(b))+24))
	bm = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
N:
	bn = i(*B(p.Add(a, v(u(l1))+12)))
	if bn&32 == 0 {
		goto l
	}
	bo = *I(p.Add(a, v(u(l1))+16))
	l = Fn9646(m, b+12, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = l
	aw = 52
	Fn65222(m, b+56, l0+aw, l, b+aw)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto O
	}
	bv = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 20, 4))) = l1
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bw {
		goto l
	}
	bx = *I(p.Add(a, u(l)))
	by = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
l:
	if l1 == 15996320 {
		goto f
	}
	bz = *I(p.Add(a, v(u(l1))+12))
	if bz&16 == 0 {
		goto f
	}
	bA = *I(p.Add(a, v(u(l1))+16))
	n = Fn9646(m, b, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+52)) = n
	Fn65222(m, b+56, l0+72, n, b+52)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto P
	}
	goto L
d:
	ar = *I(p.Add(a, v(u(l0))+12))
	as = ar + T<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if aa != 0 {
		goto Q
	}
	bg = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(e))) = bg
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(as))) = l0 + 20
	at = *I(p.Add(a, u(e)))
	if at == 0 {
		goto m
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	au = t + -1
	if t&au != 0 {
		goto R
	}
	ab = U & au
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+ab<<2)), 0, 4))) = e
m:
	bj = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = bj + 1
	av = e
	goto k
a:
	s = *I(p.Add(a, v(u(l0))+16))
	aq = s + -1
	if s&aq != 0 {
		goto S
	}
	t = s
	T = aq & d
	goto d
T:
	am = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = aj
	if am == 0 {
		G = aj
		goto U
	}
	a6 = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, am, a6<<2)
	a = m.M
	a7 = *I(p.Add(a, v(u(l0))+12))
	G = a7
U:
	*I(p.Add(a, v(u(l0))+16)) = h
	if Y == 0 {
		goto V
	}
	base.MemoryFill(m, G, i(0), Y)
V:
	H = *I(p.Add(a, v(u(l0))+20))
	if H == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	an = base.I32_popcnt(h)
	if 1 < u(an) {
		goto W
	}
	L = K & (h + -1)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+L<<2)), 0, 4))) = l0 + 20
	ao = *I(p.Add(a, u(H)))
	if ao == 0 {
		goto a
	}
	r = ao
	N = H
	O = L
X:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(an) {
		goto Y
	}
	C = P & (h + -1)
p:
	if C != O {
		goto Z
	}
	R = r
	Z = O
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ap != 0 {
		r = ap
		N = R
		O = Z
		goto X
	}
	goto a
I:
	ak = *I(p.Add(a, v(u(l0))+12))
	al = 0
	*I(p.Add(a, v(u(l0))+12)) = al
	if ak == al {
		goto aa
	}
	a5 = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, ak, a5<<2)
	a = m.M
aa:
	*I(p.Add(a, v(u(l0))+16)) = 0
	goto a
g:
	a1 = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < a2 {
		goto ab
	}
	a3 = *I(p.Add(a, v(u(b))+24))
	a4 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
x:
	ac = base.I32_popcnt(c)
	if 1 < u(ac) {
		goto ac
	}
	k = (c + -1) & d
r:
	aN = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aN+k<<2)), 0, 4)))
	if ad == 0 {
		A = k
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae == 0 {
		A = k
		goto c
	}
	y = ae
ad:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == d {
		goto ae
	}
	if 1 < u(ac) {
		goto af
	}
	V = z & (c + -1)
s:
	if V == k {
		goto t
	}
	A = k
	goto c
ac:
	if u(d) < u(c) {
		k = d
		goto r
	}
	aM = base.I32_rem_u_s(d, c)
	k = aM
	goto r
ag:
	A = k
	goto c
t:
	af = *I(p.Add(a, u(y)))
	if af != 0 {
		y = af
		goto ad
	}
	goto ag
ae:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if aP == d {
		av = y
		goto k
	}
	goto t
af:
	if u(z) < u(c) {
		V = z
		goto s
	}
	aO = base.I32_rem_u_s(z, c)
	V = aO
	goto s
e:
	a0 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 16)
	a = m.M
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto g
z:
	w = ag
	goto A
B:
	aS = Fn7927(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	aU = *I(p.Add(a, v(u(l0))+16))
	o = aU
	q = aS
	goto i
j:
	aW = Fn7927(m, D)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	X = aW
	goto F
D:
	ai = D
	goto E
G:
	E = q
	goto H
J:
	Y = h << 2
	aj = Fn9012(m, Y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	goto T
W:
	if u(K) < u(h) {
		L = K
		goto o
	}
	a8 = base.I32_rem_u_s(K, h)
	L = a8
	goto o
Y:
	if u(P) < u(h) {
		C = P
		goto p
	}
	a9 = base.I32_rem_u_s(P, h)
	C = a9
	goto p
Z:
	Q = G + C<<2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ba == 0 {
		*I(p.Add(a, u(Q))) = N
		R = r
		Z = C
		goto q
	}
	bb = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bb
	bc = *I(p.Add(a, u(Q)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	*I(p.Add(a, u(r))) = bd
	be = *I(p.Add(a, u(Q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = r
	R = N
	Z = O
	goto q
S:
	if !(u(s) <= u(d)) {
		t = s
		T = d
		goto d
	}
	bf = base.I32_rem_u_s(d, s)
	t = s
	T = bf
	goto d
Q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(e))) = bi
	*I(p.Add(a, u(aa))) = e
	goto m
R:
	if u(U) < u(t) {
		ab = U
		goto n
	}
	bh = base.I32_rem_u_s(U, t)
	ab = bh
	goto n
O:
	br = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bs {
		goto ah
	}
	bt = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto b
P:
	bD = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bE {
		goto ai
	}
	bF = *I(p.Add(a, u(n)))
	bG = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
}
func Fn65966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dr, ap, aq, aW, W, aX, ds, bB, bC, X, b, dt, du, bD, bE, bF i
	var dv, s, Y, dw, aY, dx, bG, bH, dy, Z, aa, aZ, ar, as, bI, a0 i
	var k, dz, dA, bJ, bK, bL, bM, bN, bO, c, g, y, l, dB, dC, ab i
	var a1, bP, dD, dE, bQ, bR, bS, at, bT, a2, bU, bV, bW, dF, a3, dG i
	var ac, bX, au, bY, bZ, b0, z, b1, b2, b3, b4, b5, ad, A, dH, dI i
	var b6, a4, C, dJ, dK, b7, t, av, b8, b9, ca, cb, cc, D, cd, ce i
	var cf, cg, ch, ae, E, dL, dM, ci, a5, F, dN, dO, cj, a6, ck, G i
	var af, dP, dQ, cl, K, a7, dR, dS, cm, aw, ag, cn, co, a8, n, o i
	var a9, ba, cp, bb, bc, bd, be, cq, bf, cr, bg, bh, cs, ct, ax, e i
	var bi, ah, ai, ay, az, aA, aB, cu, L, cv, aC, cw, cx, aD, cy, bj i
	var cz, cA, cB, aj, N, dT, dU, cC, bk, O, dV, dW, cD, bl, f, cE i
	var bm, cF, aE, bn, aF, bo, dX, dY, cG, cH, aG, aH, cI, cJ, aI, cK i
	var aJ, aK, ak, bp, bq, cL, cM, br, dZ, cN, bs, bt, cO, d0, cP, aL i
	var aM, w, aN, bu, bv, aO, aP, h, cQ, P, cR, aQ, cS, cT, cU, cV i
	var Q, cW, cX, cY, cZ, c0, al, R, d1, d2, c1, bw, S, d3, d4, c2 i
	var x, aR, c3, c4, c5, c6, c7, T, c8, c9, da, db, dc, am, U, d5 i
	var d6, dd, bx, V, d7, d8, de, by, df, d, dg, bz, aS, bA, an, dh i
	var ao, di, aT, aU, d9, dj, dk, dl, dm, dn, q, r, aV, do i
	var dp, dq j
	_ = d9
	dr = m.G0
	ap = dr - 16
	m.G0 = ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(aq+aW) {
		aV = 0
		goto c
	}
	W = l3 - aq
	if u(aW) < u(W) {
		goto u
	}
	X = aq
	b = W
v:
	*I(p.Add(a, v(u(l1))+28)) = W
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	dq = dp * -3523014627271114752
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	bD = dt + base.I32_wrap_i64(j(v(dq)>>(uint(base.I64_extend_i32_u(64-du))%64)))<<2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = *I(p.Add(a, v(u(l1))+100))
	dv = *I(p.Add(a, v(u(l1))+188))
	s = *I(p.Add(a, v(u(l1))+180))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	aY = *I(p.Add(a, v(u(l1))+16))
	dx = *I(p.Add(a, v(u(l1))+184))
	bG = i(1) << (uint(dx) % 32)
	if u(bG) < u(b-aY) {
		goto w
	}
	bH = aY
x:
	dy = *I(p.Add(a, v(u(l1))+24))
	if dy != 0 {
		goto y
	}
	Z = bH
z:
	aa = *I(p.Add(a, u(s)))
	aZ = *I(p.Add(a, v(u(s))+4))
	ar = aa - aZ
	as = Z - ar
	bI = l7 + -1
	a0 = *I(p.Add(a, v(u(l1))+12))
	k = X + a0
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	if u(l6) <= 4294967292 {
		goto A
	}
	a9 = 0
	ba = bI
B:
	cp = b + 9
	bb = -1
	bc = i(j(bb<<(uint(dv+bb)%32)) ^ j(bb))
	bd = bF + b&bc<<3
	be = 1
	cq = be << (uint(dz) % 32)
	*I(p.Add(a, u(bD))) = b
	if u(be) < u(Z) {
		goto C
	}
	bf = be
D:
	if u(bf) <= u(bE) {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 0
	bq = a9
	cL = ba
	cM = cq
	br = cp
F:
	dZ = *I(p.Add(a, v(u(s))+92))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+base.I32_wrap_i64(j(v(dq)>>(uint(base.I64_extend_i32_u(64-dA))%64)))<<2)), 0, 4)))
	if u(cN) <= u(Y) {
		q = bq
		r = br
		goto a
	}
	bs = -1
	bt = i(j(bs<<(uint(dw+bs)%32)) ^ j(bs))
	if u(bt) < u(ar-Y) {
		goto G
	}
	cO = Y
H:
	d0 = *I(p.Add(a, v(u(s))+100))
	cP = 0
	aL = cP
	aM = bq
	w = cN
	aN = cP
	bu = cL
	bv = cM + -1
	aO = br
I:
	if u(aL) < u(aN) {
		goto J
	}
	aP = aN
K:
	h = l3 + aP
	cQ = aZ + w
	P = cQ + aP
	cR = h + (aa - P)
	if u(cR) < u(l4) {
		goto L
	}
	aQ = l4
M:
	cS = aQ + -3
	if u(cS) <= u(h) {
		al = P
		R = h
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if cT != cU {
		goto N
	}
	cV = 4
	Q = 0
O:
	cW = h + cV + Q
	if u(cS) <= u(cW) {
		goto P
	}
	cX = Q + 4
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(P+cV+Q)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	if cY == cZ {
		Q = cX
		goto O
	}
	x = i(u(base.I32_ctz(cZ^cY))>>3) + cX
g:
	if P+x != aa {
		df = x
		goto Q
	}
	aR = h + x
	c3 = l4 + -3
	if u(aR) < u(c3) {
		goto R
	}
	am = k
	U = aR
S:
	if u(l4+-1) <= u(U) {
		bx = am
		V = U
		goto h
	}
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	d6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if d5 != d6 {
		bx = am
		V = U
		goto h
	}
	dd = 2
	bx = am + dd
	V = U + dd
h:
	if u(l4) <= u(V) {
		de = V
		goto T
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	de = V + base.B2i32(d7 == d8)
T:
	by = de - aR
i:
	df = by + x
Q:
	d = df + aP
	if u(d) <= u(bu) {
		an = aM
		dh = bu
		ao = aO
		goto U
	}
	dg = l0 + aM<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4))) = d
	bz = w + as
	*I(p.Add(a, u(dg))) = b + 3 - bz
	if u(aO-bz) < u(d) {
		goto V
	}
	aS = aO
W:
	bA = aM + 1
	if 4096 < u(d) {
		q = bA
		r = aS
		goto a
	}
	if l3+d == l4 {
		q = bA
		r = aS
		goto a
	}
	an = bA
	dh = d
	ao = aS
U:
	if u(w) <= u(cO) {
		q = an
		r = ao
		goto a
	}
	if bv == 0 {
		q = an
		r = ao
		goto a
	}
	if u(d+w) < u(ar) {
		goto X
	}
	di = X + as + w
Y:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(di+d)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	d9 = base.B2i32(u(aT) < u(aU))
	if u(aT) < u(aU) {
		goto Z
	}
	dj = aL
aa:
	if u(aT) < u(aU) {
		goto ab
	}
	dk = d
ac:
	if u(aT) < u(aU) {
		goto ad
	}
	dl = 0
ae:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d0+w&bt<<3+dl)), 0, 4)))
	if u(Y) < u(dm) {
		aL = dj
		aM = an
		w = dm
		aN = dk
		bu = dh
		bv = bv + -1
		aO = ao
		goto I
	}
	q = an
	r = ao
a:
	*I(p.Add(a, v(u(l1))+28)) = r + -8
	aV = q
c:
	m.G0 = ap + 16
	return aV
u:
	aX = aW
af:
	ds = Fn65935(m, l1, aq+aX, l4, W, 5, 0)
	a = m.M
	bB = ds + aX
	if u(bB) < u(W) {
		aX = bB
		goto af
	}
	bC = *I(p.Add(a, v(u(l1))+4))
	X = bC
	b = l3 - bC
	goto v
w:
	bH = b - bG
	goto x
y:
	Z = aY
	goto z
A:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bK = 4095
	if u(bJ) < u(bK) {
		goto ag
	}
	bL = bK
ah:
	bM = base.I32_wrap_i64(j(v(dp) >> 32))
	bN = l3 + 8
	bO = l4 + -3
	c = l3 + 4
	g = 0
	y = l6
	l = bI
ai:
	if y != 3 {
		goto aj
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ab = dB + -1
ak:
	a1 = b - ab
	bP = ab + -1
	if u(b-a0) <= u(bP) {
		goto al
	}
	if u(a1) < u(Z) {
		n = g
		o = l
		goto b
	}
	dD = *I(p.Add(a, u(l3)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l3-ab)), 0, 4)))
	if dD != dE {
		n = g
		o = l
		goto b
	}
	bQ = 0 - ab
	bR = c + bQ
	if u(c) < u(bO) {
		goto am
	}
	G = c
	af = bR
an:
	if u(l4+-1) <= u(G) {
		K = G
		a7 = af
		goto j
	}
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if dP != dQ {
		K = G
		a7 = af
		goto j
	}
	cl = 2
	K = G + cl
	a7 = af + cl
j:
	if u(l4) <= u(K) {
		cm = K
		goto ao
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	cm = K + base.B2i32(dR == dS)
ao:
	aw = cm - c
d:
	ag = aw + 4
	if u(ag) <= u(l) {
		n = g
		o = l
		goto b
	}
	cn = l0 + g<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4))) = ag
	co = 1
	*I(p.Add(a, u(cn))) = y - l6 + co
	a8 = g + co
	if u(bL) < u(ag) {
		aV = a8
		goto c
	}
	if l3+ag == l4 {
		aV = a8
		goto c
	}
	n = a8
	o = ag
b:
	if y != l6+2 {
		g = n
		y = y + 1
		l = o
		goto ai
	}
	a9 = n
	ba = o
	goto B
ag:
	bL = bJ
	goto ah
aj:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l5+y<<2)), 0, 4)))
	ab = dC
	goto ak
ap:
	aw = i(u(base.I32_ctz(bS^bM)) >> 3)
	goto d
al:
	if u(b-(Y+as)) <= u(bP) {
		n = g
		o = l
		goto b
	}
	if 4294967292 < u(a1-a0) {
		n = g
		o = l
		goto b
	}
	dF = *I(p.Add(a, u(l3)))
	a3 = aZ - as + a1
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if dF != dG {
		n = g
		o = l
		goto b
	}
	ac = a3 + 4
	bX = c + (aa - ac)
	if u(bX) < u(l4) {
		goto aq
	}
	au = l4
ar:
	bY = au + -3
	if u(bY) <= u(c) {
		ad = ac
		A = c
		goto k
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bZ != b0 {
		goto as
	}
	do = 8
	z = 0
at:
	b1 = l3 + do + z
	if u(bY) <= u(b1) {
		goto au
	}
	b2 = z + 4
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+do+z)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	if b3 == b4 {
		z = b2
		goto at
	}
	t = i(u(base.I32_ctz(b4^b3))>>3) + b2
l:
	if ac+t != aa {
		ck = t
		goto av
	}
	av = c + t
	b8 = l4 + -3
	if u(av) < u(b8) {
		goto aw
	}
	ae = k
	E = av
ax:
	if u(l4+-1) <= u(E) {
		a5 = ae
		F = E
		goto m
	}
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if dL != dM {
		a5 = ae
		F = E
		goto m
	}
	ci = 2
	a5 = ae + ci
	F = E + ci
m:
	if u(l4) <= u(F) {
		cj = F
		goto ay
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	cj = F + base.B2i32(dN == dO)
ay:
	a6 = cj - av
n:
	ck = a6 + t
av:
	aw = ck
	goto d
am:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if bS != bM {
		goto ap
	}
	at = 0
az:
	bT = bN + bQ + at
	a2 = bN + at
	if u(bO) <= u(a2) {
		G = a2
		af = bT
		goto an
	}
	bU = at + 4
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if bV == bW {
		at = bU
		goto az
	}
	aw = i(u(base.I32_ctz(bW^bV))>>3) + bU
	goto d
as:
	t = i(u(base.I32_ctz(b0^bZ)) >> 3)
	goto l
k:
	if u(au+-1) <= u(A) {
		a4 = ad
		C = A
		goto o
	}
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if dH != dI {
		a4 = ad
		C = A
		goto o
	}
	b6 = 2
	a4 = ad + b6
	C = A + b6
o:
	if u(au) <= u(C) {
		b7 = C
		goto aA
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	b7 = C + base.B2i32(dJ == dK)
aA:
	t = b7 - c
	goto l
aq:
	au = bX
	goto ar
au:
	b5 = 4
	ad = ac + z + b5
	A = c + z + b5
	goto k
aB:
	a6 = i(u(base.I32_ctz(ca^b9)) >> 3)
	goto n
aw:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if b9 != ca {
		goto aB
	}
	cb = 4
	cc = c + t
	D = 0
aC:
	cd = cc + cb + D
	if u(b8) <= u(cd) {
		goto aD
	}
	ce = D + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(k+cb+D)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		D = ce
		goto aC
	}
	a6 = i(u(base.I32_ctz(cg^cf))>>3) + ce
	goto n
aD:
	ch = 4
	ae = k + D + ch
	E = cc + D + ch
	goto ax
p:
	dn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = dn
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = dn
	q = cF
	r = bm
	goto a
E:
	cr = b - bc
	if u(b) < u(cr) {
		goto aE
	}
	bg = cr
aF:
	bh = 4
	cs = l4 + -3
	ct = 0
	ax = a9
	e = bE
	bi = ba
	ah = bd
	ai = bd + bh
	ay = ct
	az = ct
	aA = cq
	aB = cp
aG:
	cu = X + e
	if u(ay) < u(az) {
		goto aH
	}
	L = az
aI:
	cv = cu + L
	aC = l3 + L
	if u(aC) < u(cs) {
		goto aJ
	}
	aj = cv
	N = aC
aK:
	if u(l4+-1) <= u(N) {
		bk = aj
		O = N
		goto q
	}
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if dT != dU {
		bk = aj
		O = N
		goto q
	}
	cC = 2
	bk = aj + cC
	O = N + cC
q:
	if u(l4) <= u(O) {
		cD = O
		goto aL
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	cD = O + base.B2i32(dV == dW)
aL:
	bl = cD - aC
r:
	f = bl + L
	if u(f) <= u(bi) {
		aE = ax
		bn = bi
		aF = aB
		goto aM
	}
	cE = l0 + ax<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4))) = f
	*I(p.Add(a, u(cE))) = b + 3 - e
	if u(aB-e) < u(f) {
		goto aN
	}
	bm = aB
aO:
	cF = ax + 1
	if 4096 < u(f) {
		goto p
	}
	if l3+f == l4 {
		goto p
	}
	aE = cF
	bn = f
	aF = bm
aM:
	bo = bF + e&bc<<3
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu+f)), 0, 1))))
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	if u(dY) <= u(dX) {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = e
	if u(bg) < u(e) {
		goto aQ
	}
	aJ = ap + 12
	aK = ai
	ak = aA
e:
	bp = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = bp
	if ak == bp {
		q = aE
		r = aF
		goto a
	}
	bq = aE
	cL = bn
	cM = ak
	br = aF
	goto F
C:
	bf = Z
	goto D
aE:
	bg = 0
	goto aF
aH:
	L = ay
	goto aI
aJ:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if cw != cx {
		goto aR
	}
	aD = 0
aS:
	cy = X + bh + (e + L) + aD
	bj = l3 + bh + L + aD
	if u(cs) <= u(bj) {
		aj = cy
		N = bj
		goto aK
	}
	cz = aD + 4
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if cA == cB {
		aD = cz
		goto aS
	}
	bl = i(u(base.I32_ctz(cB^cA))>>3) + cz
	goto r
aR:
	bl = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto r
aN:
	bm = f + e
	goto aO
s:
	aI = aA + -1
	if aI == 0 {
		aJ = aG
		aK = aH
		ak = aI
		goto e
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if u(bf) <= u(cK) {
		ax = aE
		e = cK
		bi = bn
		ah = aG
		ai = aH
		ay = cI
		az = cJ
		aA = aI
		aB = aF
		goto aG
	}
	aJ = aG
	aK = aH
	ak = aI
	goto e
aQ:
	cG = bo + 4
	cH = cG
	aG = cG
	aH = ai
	cI = f
	cJ = az
	goto s
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = e
	if !(u(e) <= u(bg)) {
		cH = bo
		aG = ah
		aH = bo
		cI = ay
		cJ = f
		goto s
	}
	aJ = ah
	aK = ap + 12
	ak = aA
	goto e
G:
	cO = ar - bt
	goto H
J:
	aP = aL
	goto K
N:
	x = i(u(base.I32_ctz(cU^cT)) >> 3)
	goto g
f:
	if u(aQ+-1) <= u(R) {
		bw = al
		S = R
		goto t
	}
	d1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	d2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if d1 != d2 {
		bw = al
		S = R
		goto t
	}
	c1 = 2
	bw = al + c1
	S = R + c1
t:
	if u(aQ) <= u(S) {
		c2 = S
		goto aT
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	c2 = S + base.B2i32(d3 == d4)
aT:
	x = c2 - h
	goto g
L:
	aQ = cR
	goto M
P:
	c0 = 4
	al = P + Q + c0
	R = h + Q + c0
	goto f
aU:
	by = i(u(base.I32_ctz(c5^c4)) >> 3)
	goto i
R:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if c4 != c5 {
		goto aU
	}
	c6 = 4
	c7 = h + x
	T = 0
aV:
	c8 = c7 + c6 + T
	if u(c3) <= u(c8) {
		goto aW
	}
	c9 = T + 4
	da = *I(p.Add(a, base.MemoryEA(m, v(u(k+c6+T)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if da == db {
		T = c9
		goto aV
	}
	by = i(u(base.I32_ctz(db^da))>>3) + c9
	goto i
aW:
	dc = 4
	am = k + T + dc
	U = c7 + T + dc
	goto S
V:
	aS = d + bz
	goto W
X:
	di = cQ
	goto Y
Z:
	dj = d
	goto aa
ab:
	dk = aN
	goto ac
ad:
	dl = 4
	goto ae
}
func Fn65967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dr, ap, aq, aW, W, aX, ds, bB, bC, X, b, dt, du, bD, bE, bF i
	var dv, s, Y, dw, aY, dx, bG, bH, dy, Z, aa, aZ, ar, as, bI, a0 i
	var k, dz, dA, bJ, bK, bL, bM, bN, bO, c, g, y, l, dB, dC, ab i
	var a1, bP, dD, dE, bQ, bR, bS, at, bT, a2, bU, bV, bW, dF, a3, dG i
	var ac, bX, au, bY, bZ, b0, z, b1, b2, b3, b4, b5, ad, A, dH, dI i
	var b6, a4, C, dJ, dK, b7, t, av, b8, b9, ca, cb, cc, D, cd, ce i
	var cf, cg, ch, ae, E, dL, dM, ci, a5, F, dN, dO, cj, a6, ck, G i
	var af, dP, dQ, cl, K, a7, dR, dS, cm, aw, ag, cn, co, a8, n, o i
	var a9, ba, cp, bb, bc, bd, be, cq, bf, cr, bg, bh, cs, ct, ax, e i
	var bi, ah, ai, ay, az, aA, aB, cu, L, cv, aC, cw, cx, aD, cy, bj i
	var cz, cA, cB, aj, N, dT, dU, cC, bk, O, dV, dW, cD, bl, f, cE i
	var bm, cF, aE, bn, aF, bo, dX, dY, cG, cH, aG, aH, cI, cJ, aI, cK i
	var aJ, aK, ak, bp, bq, cL, cM, br, dZ, cN, bs, bt, cO, d0, cP, aL i
	var aM, w, aN, bu, bv, aO, aP, h, cQ, P, cR, aQ, cS, cT, cU, cV i
	var Q, cW, cX, cY, cZ, c0, al, R, d1, d2, c1, bw, S, d3, d4, c2 i
	var x, aR, c3, c4, c5, c6, c7, T, c8, c9, da, db, dc, am, U, d5 i
	var d6, dd, bx, V, d7, d8, de, by, df, d, dg, bz, aS, bA, an, dh i
	var ao, di, aT, aU, d9, dj, dk, dl, dm, dn, q, r, aV, do i
	var dp, dq j
	_ = d9
	dr = m.G0
	ap = dr - 16
	m.G0 = ap
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(aq+aW) {
		aV = 0
		goto c
	}
	W = l3 - aq
	if u(aW) < u(W) {
		goto u
	}
	X = aq
	b = W
v:
	*I(p.Add(a, v(u(l1))+28)) = W
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	dq = dp * -3523014627193847808
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	bD = dt + base.I32_wrap_i64(j(v(dq)>>(uint(base.I64_extend_i32_u(64-du))%64)))<<2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = *I(p.Add(a, v(u(l1))+100))
	dv = *I(p.Add(a, v(u(l1))+188))
	s = *I(p.Add(a, v(u(l1))+180))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	aY = *I(p.Add(a, v(u(l1))+16))
	dx = *I(p.Add(a, v(u(l1))+184))
	bG = i(1) << (uint(dx) % 32)
	if u(bG) < u(b-aY) {
		goto w
	}
	bH = aY
x:
	dy = *I(p.Add(a, v(u(l1))+24))
	if dy != 0 {
		goto y
	}
	Z = bH
z:
	aa = *I(p.Add(a, u(s)))
	aZ = *I(p.Add(a, v(u(s))+4))
	ar = aa - aZ
	as = Z - ar
	bI = l7 + -1
	a0 = *I(p.Add(a, v(u(l1))+12))
	k = X + a0
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 192, 4)))
	if u(l6) <= 4294967292 {
		goto A
	}
	a9 = 0
	ba = bI
B:
	cp = b + 9
	bb = -1
	bc = i(j(bb<<(uint(dv+bb)%32)) ^ j(bb))
	bd = bF + b&bc<<3
	be = 1
	cq = be << (uint(dz) % 32)
	*I(p.Add(a, u(bD))) = b
	if u(be) < u(Z) {
		goto C
	}
	bf = be
D:
	if u(bf) <= u(bE) {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 0
	bq = a9
	cL = ba
	cM = cq
	br = cp
F:
	dZ = *I(p.Add(a, v(u(s))+92))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(dZ+base.I32_wrap_i64(j(v(dq)>>(uint(base.I64_extend_i32_u(64-dA))%64)))<<2)), 0, 4)))
	if u(cN) <= u(Y) {
		q = bq
		r = br
		goto a
	}
	bs = -1
	bt = i(j(bs<<(uint(dw+bs)%32)) ^ j(bs))
	if u(bt) < u(ar-Y) {
		goto G
	}
	cO = Y
H:
	d0 = *I(p.Add(a, v(u(s))+100))
	cP = 0
	aL = cP
	aM = bq
	w = cN
	aN = cP
	bu = cL
	bv = cM + -1
	aO = br
I:
	if u(aL) < u(aN) {
		goto J
	}
	aP = aN
K:
	h = l3 + aP
	cQ = aZ + w
	P = cQ + aP
	cR = h + (aa - P)
	if u(cR) < u(l4) {
		goto L
	}
	aQ = l4
M:
	cS = aQ + -3
	if u(cS) <= u(h) {
		al = P
		R = h
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if cT != cU {
		goto N
	}
	cV = 4
	Q = 0
O:
	cW = h + cV + Q
	if u(cS) <= u(cW) {
		goto P
	}
	cX = Q + 4
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(P+cV+Q)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	if cY == cZ {
		Q = cX
		goto O
	}
	x = i(u(base.I32_ctz(cZ^cY))>>3) + cX
g:
	if P+x != aa {
		df = x
		goto Q
	}
	aR = h + x
	c3 = l4 + -3
	if u(aR) < u(c3) {
		goto R
	}
	am = k
	U = aR
S:
	if u(l4+-1) <= u(U) {
		bx = am
		V = U
		goto h
	}
	d5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	d6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if d5 != d6 {
		bx = am
		V = U
		goto h
	}
	dd = 2
	bx = am + dd
	V = U + dd
h:
	if u(l4) <= u(V) {
		de = V
		goto T
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	de = V + base.B2i32(d7 == d8)
T:
	by = de - aR
i:
	df = by + x
Q:
	d = df + aP
	if u(d) <= u(bu) {
		an = aM
		dh = bu
		ao = aO
		goto U
	}
	dg = l0 + aM<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4))) = d
	bz = w + as
	*I(p.Add(a, u(dg))) = b + 3 - bz
	if u(aO-bz) < u(d) {
		goto V
	}
	aS = aO
W:
	bA = aM + 1
	if 4096 < u(d) {
		q = bA
		r = aS
		goto a
	}
	if l3+d == l4 {
		q = bA
		r = aS
		goto a
	}
	an = bA
	dh = d
	ao = aS
U:
	if u(w) <= u(cO) {
		q = an
		r = ao
		goto a
	}
	if bv == 0 {
		q = an
		r = ao
		goto a
	}
	if u(d+w) < u(ar) {
		goto X
	}
	di = X + as + w
Y:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(di+d)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	d9 = base.B2i32(u(aT) < u(aU))
	if u(aT) < u(aU) {
		goto Z
	}
	dj = aL
aa:
	if u(aT) < u(aU) {
		goto ab
	}
	dk = d
ac:
	if u(aT) < u(aU) {
		goto ad
	}
	dl = 0
ae:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d0+w&bt<<3+dl)), 0, 4)))
	if u(Y) < u(dm) {
		aL = dj
		aM = an
		w = dm
		aN = dk
		bu = dh
		bv = bv + -1
		aO = ao
		goto I
	}
	q = an
	r = ao
a:
	*I(p.Add(a, v(u(l1))+28)) = r + -8
	aV = q
c:
	m.G0 = ap + 16
	return aV
u:
	aX = aW
af:
	ds = Fn65935(m, l1, aq+aX, l4, W, 6, 0)
	a = m.M
	bB = ds + aX
	if u(bB) < u(W) {
		aX = bB
		goto af
	}
	bC = *I(p.Add(a, v(u(l1))+4))
	X = bC
	b = l3 - bC
	goto v
w:
	bH = b - bG
	goto x
y:
	Z = aY
	goto z
A:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bK = 4095
	if u(bJ) < u(bK) {
		goto ag
	}
	bL = bK
ah:
	bM = base.I32_wrap_i64(j(v(dp) >> 32))
	bN = l3 + 8
	bO = l4 + -3
	c = l3 + 4
	g = 0
	y = l6
	l = bI
ai:
	if y != 3 {
		goto aj
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ab = dB + -1
ak:
	a1 = b - ab
	bP = ab + -1
	if u(b-a0) <= u(bP) {
		goto al
	}
	if u(a1) < u(Z) {
		n = g
		o = l
		goto b
	}
	dD = *I(p.Add(a, u(l3)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l3-ab)), 0, 4)))
	if dD != dE {
		n = g
		o = l
		goto b
	}
	bQ = 0 - ab
	bR = c + bQ
	if u(c) < u(bO) {
		goto am
	}
	G = c
	af = bR
an:
	if u(l4+-1) <= u(G) {
		K = G
		a7 = af
		goto j
	}
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))))
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if dP != dQ {
		K = G
		a7 = af
		goto j
	}
	cl = 2
	K = G + cl
	a7 = af + cl
j:
	if u(l4) <= u(K) {
		cm = K
		goto ao
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	cm = K + base.B2i32(dR == dS)
ao:
	aw = cm - c
d:
	ag = aw + 4
	if u(ag) <= u(l) {
		n = g
		o = l
		goto b
	}
	cn = l0 + g<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4))) = ag
	co = 1
	*I(p.Add(a, u(cn))) = y - l6 + co
	a8 = g + co
	if u(bL) < u(ag) {
		aV = a8
		goto c
	}
	if l3+ag == l4 {
		aV = a8
		goto c
	}
	n = a8
	o = ag
b:
	if y != l6+2 {
		g = n
		y = y + 1
		l = o
		goto ai
	}
	a9 = n
	ba = o
	goto B
ag:
	bL = bJ
	goto ah
aj:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l5+y<<2)), 0, 4)))
	ab = dC
	goto ak
ap:
	aw = i(u(base.I32_ctz(bS^bM)) >> 3)
	goto d
al:
	if u(b-(Y+as)) <= u(bP) {
		n = g
		o = l
		goto b
	}
	if 4294967292 < u(a1-a0) {
		n = g
		o = l
		goto b
	}
	dF = *I(p.Add(a, u(l3)))
	a3 = aZ - as + a1
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if dF != dG {
		n = g
		o = l
		goto b
	}
	ac = a3 + 4
	bX = c + (aa - ac)
	if u(bX) < u(l4) {
		goto aq
	}
	au = l4
ar:
	bY = au + -3
	if u(bY) <= u(c) {
		ad = ac
		A = c
		goto k
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bZ != b0 {
		goto as
	}
	do = 8
	z = 0
at:
	b1 = l3 + do + z
	if u(bY) <= u(b1) {
		goto au
	}
	b2 = z + 4
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+do+z)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	if b3 == b4 {
		z = b2
		goto at
	}
	t = i(u(base.I32_ctz(b4^b3))>>3) + b2
l:
	if ac+t != aa {
		ck = t
		goto av
	}
	av = c + t
	b8 = l4 + -3
	if u(av) < u(b8) {
		goto aw
	}
	ae = k
	E = av
ax:
	if u(l4+-1) <= u(E) {
		a5 = ae
		F = E
		goto m
	}
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if dL != dM {
		a5 = ae
		F = E
		goto m
	}
	ci = 2
	a5 = ae + ci
	F = E + ci
m:
	if u(l4) <= u(F) {
		cj = F
		goto ay
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	cj = F + base.B2i32(dN == dO)
ay:
	a6 = cj - av
n:
	ck = a6 + t
av:
	aw = ck
	goto d
am:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if bS != bM {
		goto ap
	}
	at = 0
az:
	bT = bN + bQ + at
	a2 = bN + at
	if u(bO) <= u(a2) {
		G = a2
		af = bT
		goto an
	}
	bU = at + 4
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if bV == bW {
		at = bU
		goto az
	}
	aw = i(u(base.I32_ctz(bW^bV))>>3) + bU
	goto d
as:
	t = i(u(base.I32_ctz(b0^bZ)) >> 3)
	goto l
k:
	if u(au+-1) <= u(A) {
		a4 = ad
		C = A
		goto o
	}
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if dH != dI {
		a4 = ad
		C = A
		goto o
	}
	b6 = 2
	a4 = ad + b6
	C = A + b6
o:
	if u(au) <= u(C) {
		b7 = C
		goto aA
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	b7 = C + base.B2i32(dJ == dK)
aA:
	t = b7 - c
	goto l
aq:
	au = bX
	goto ar
au:
	b5 = 4
	ad = ac + z + b5
	A = c + z + b5
	goto k
aB:
	a6 = i(u(base.I32_ctz(ca^b9)) >> 3)
	goto n
aw:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if b9 != ca {
		goto aB
	}
	cb = 4
	cc = c + t
	D = 0
aC:
	cd = cc + cb + D
	if u(b8) <= u(cd) {
		goto aD
	}
	ce = D + 4
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(k+cb+D)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if cf == cg {
		D = ce
		goto aC
	}
	a6 = i(u(base.I32_ctz(cg^cf))>>3) + ce
	goto n
aD:
	ch = 4
	ae = k + D + ch
	E = cc + D + ch
	goto ax
p:
	dn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = dn
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = dn
	q = cF
	r = bm
	goto a
E:
	cr = b - bc
	if u(b) < u(cr) {
		goto aE
	}
	bg = cr
aF:
	bh = 4
	cs = l4 + -3
	ct = 0
	ax = a9
	e = bE
	bi = ba
	ah = bd
	ai = bd + bh
	ay = ct
	az = ct
	aA = cq
	aB = cp
aG:
	cu = X + e
	if u(ay) < u(az) {
		goto aH
	}
	L = az
aI:
	cv = cu + L
	aC = l3 + L
	if u(aC) < u(cs) {
		goto aJ
	}
	aj = cv
	N = aC
aK:
	if u(l4+-1) <= u(N) {
		bk = aj
		O = N
		goto q
	}
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if dT != dU {
		bk = aj
		O = N
		goto q
	}
	cC = 2
	bk = aj + cC
	O = N + cC
q:
	if u(l4) <= u(O) {
		cD = O
		goto aL
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	cD = O + base.B2i32(dV == dW)
aL:
	bl = cD - aC
r:
	f = bl + L
	if u(f) <= u(bi) {
		aE = ax
		bn = bi
		aF = aB
		goto aM
	}
	cE = l0 + ax<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4))) = f
	*I(p.Add(a, u(cE))) = b + 3 - e
	if u(aB-e) < u(f) {
		goto aN
	}
	bm = aB
aO:
	cF = ax + 1
	if 4096 < u(f) {
		goto p
	}
	if l3+f == l4 {
		goto p
	}
	aE = cF
	bn = f
	aF = bm
aM:
	bo = bF + e&bc<<3
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu+f)), 0, 1))))
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	if u(dY) <= u(dX) {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = e
	if u(bg) < u(e) {
		goto aQ
	}
	aJ = ap + 12
	aK = ai
	ak = aA
e:
	bp = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = bp
	if ak == bp {
		q = aE
		r = aF
		goto a
	}
	bq = aE
	cL = bn
	cM = ak
	br = aF
	goto F
C:
	bf = Z
	goto D
aE:
	bg = 0
	goto aF
aH:
	L = ay
	goto aI
aJ:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if cw != cx {
		goto aR
	}
	aD = 0
aS:
	cy = X + bh + (e + L) + aD
	bj = l3 + bh + L + aD
	if u(cs) <= u(bj) {
		aj = cy
		N = bj
		goto aK
	}
	cz = aD + 4
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if cA == cB {
		aD = cz
		goto aS
	}
	bl = i(u(base.I32_ctz(cB^cA))>>3) + cz
	goto r
aR:
	bl = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto r
aN:
	bm = f + e
	goto aO
s:
	aI = aA + -1
	if aI == 0 {
		aJ = aG
		aK = aH
		ak = aI
		goto e
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if u(bf) <= u(cK) {
		ax = aE
		e = cK
		bi = bn
		ah = aG
		ai = aH
		ay = cI
		az = cJ
		aA = aI
		aB = aF
		goto aG
	}
	aJ = aG
	aK = aH
	ak = aI
	goto e
aQ:
	cG = bo + 4
	cH = cG
	aG = cG
	aH = ai
	cI = f
	cJ = az
	goto s
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = e
	if !(u(e) <= u(bg)) {
		cH = bo
		aG = ah
		aH = bo
		cI = ay
		cJ = f
		goto s
	}
	aJ = ah
	aK = ap + 12
	ak = aA
	goto e
G:
	cO = ar - bt
	goto H
J:
	aP = aL
	goto K
N:
	x = i(u(base.I32_ctz(cU^cT)) >> 3)
	goto g
f:
	if u(aQ+-1) <= u(R) {
		bw = al
		S = R
		goto t
	}
	d1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	d2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if d1 != d2 {
		bw = al
		S = R
		goto t
	}
	c1 = 2
	bw = al + c1
	S = R + c1
t:
	if u(aQ) <= u(S) {
		c2 = S
		goto aT
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	c2 = S + base.B2i32(d3 == d4)
aT:
	x = c2 - h
	goto g
L:
	aQ = cR
	goto M
P:
	c0 = 4
	al = P + Q + c0
	R = h + Q + c0
	goto f
aU:
	by = i(u(base.I32_ctz(c5^c4)) >> 3)
	goto i
R:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if c4 != c5 {
		goto aU
	}
	c6 = 4
	c7 = h + x
	T = 0
aV:
	c8 = c7 + c6 + T
	if u(c3) <= u(c8) {
		goto aW
	}
	c9 = T + 4
	da = *I(p.Add(a, base.MemoryEA(m, v(u(k+c6+T)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if da == db {
		T = c9
		goto aV
	}
	by = i(u(base.I32_ctz(db^da))>>3) + c9
	goto i
aW:
	dc = 4
	am = k + T + dc
	U = c7 + T + dc
	goto S
V:
	aS = d + bz
	goto W
X:
	di = cQ
	goto Y
Z:
	dj = d
	goto aa
ab:
	dk = aN
	goto ac
ad:
	dl = 4
	goto ae
}
