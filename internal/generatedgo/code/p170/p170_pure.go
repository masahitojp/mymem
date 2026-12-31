package p170

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p169"
	"sync/atomic"
	p "unsafe"
)

func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, bp, aq, bq, ar, br, bs, bt, bu, bv, as, bw, bx, by, F, j i
	var bz, at, au, av, w, c, G, H, aw, bA, J, bB, bC, bD, ax, ay i
	var bE, bF, bG, K, k, L, l, bH, az, aA, aB, x, d, N, O, aC i
	var bI, P, bJ, bK, bL, aD, aE, bM, bN, bO, Q, bP, bQ, aF, bR, bS i
	var bT, bU, aG, bV, aH, R, bW, aI, S, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, b5, n, T, o, b6, aJ, aK, aL, y, e, U, V, aM, b7, W i
	var b8, b9, ca, aN, aO, cb, cc, cd, X, q, Y, r, ce, aP, aQ, aR i
	var z, f, Z, aa, aS, cf, ab, cg, ch, ci, aT, aU, cj, ck, cl, ac i
	var cm, aV, aW, cn, b, co, cp, g, cq, cr, cs, aX, s, ad, t, ct i
	var aY, aZ, a0, A, h, ae, af, a1, cu, ag, cv, cw, cx, a2, a3, cy i
	var cz, cA, ah, cB, cC, cD, cE, cF, cG, cH, cI, cJ, a4, cK, cL, a5 i
	var cM, cN, a6, cO, cP, cQ, a7, cR, a8, cS, ai, a9, ba, bb, aj, ak i
	var cT, cU, bc, cV, bd, cW, be, cX, al, bf, bg, bh, am, an, cY, cZ i
	var bi, c0, bj, bk, bl, c1, c2, c3, bm, c4, ao, c5, c6, c7, C, ap i
	var c8, c9, da, db, dc, dd, bn, D, de, df, dg, E i
	_, _, _, _, _ = bA, bI, b7, cf, cu
	if l1 != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 531602, 374, 208821)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = 0
	Fn2574(m, 16, 786690, aq, aq)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	return 0
v:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if ar == 0 {
		goto l
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if br == 0 {
		goto l
	}
	bs = *I(p.Add(a, v(u(l0))+40))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4)))
	if base.B2i32(bt != 0) == 0 {
		goto w
	}
l:
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 531602, 381, 208821)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = 0
	Fn2574(m, 16, 103, as, as)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		return 0
	}
a:
	return 0
w:
	if l2 == 0 {
		goto c
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if bx == 0 {
		goto c
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if by != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l2))+4))
	j = F + -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if bz&4 == 0 {
		goto x
	}
	at = *I(p.Add(a, v(u(l2))+8))
	au = 0
	if au < at {
		goto y
	}
	av = au
z:
	w = 0
	c = w
	G = w
	H = w
	aw = w
A:
	if av == c {
		goto B
	}
	bA = base.B2i32(j == c)
	if j == c {
		goto C
	}
	J = aw
D:
	bB = *I(p.Add(a, u(l2)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+G)), 0, 4)))
	bD = Fn1357(m, bC)
	a = m.M
	if j == c {
		goto E
	}
	ax = 0
F:
	c = c + 1
	G = G + 4
	H = (J^-1)&32 + H + ax
	aw = J
	goto A
G:
	if l3 == 0 {
		goto m
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if base.B2i32(bS != 0) == 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 531602, 402, 208821)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aG = 0
	Fn2574(m, 16, 164, aG, aG)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	return 0
c:
	Fn2571(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn2573(m, 531602, 392, 208821)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aF = 0
	Fn2574(m, 16, 122, aF, aF)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return 0
e:
	k = *I(p.Add(a, v(u(l0))+40))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = L + -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bH&4 == 0 {
		goto H
	}
	az = *I(p.Add(a, v(u(k))+8))
	aA = 0
	if aA < az {
		goto I
	}
	aB = aA
J:
	x = 0
	d = x
	N = x
	O = x
	aC = x
K:
	if aB == d {
		goto L
	}
	bI = base.B2i32(l == d)
	if l == d {
		goto M
	}
	P = aC
N:
	bJ = *I(p.Add(a, u(k)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+N)), 0, 4)))
	bL = Fn1357(m, bK)
	a = m.M
	if l == d {
		goto O
	}
	aD = 0
P:
	d = d + 1
	N = N + 4
	O = (P^-1)&32 + O + aD
	aC = P
	goto K
x:
	if F != 0 {
		goto Q
	}
	K = 0
	goto e
y:
	av = at
	goto z
B:
	if F != 0 {
		goto R
	}
	ay = 0
S:
	K = ay
	goto e
C:
	J = -1
	goto D
E:
	ax = bD
	goto F
R:
	ay = H
	goto S
Q:
	bE = *I(p.Add(a, u(l2)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+j<<2)), 0, 4)))
	bG = Fn1357(m, bF)
	a = m.M
	K = bG + j<<5
	goto e
f:
	if K <= Q+1 {
		goto G
	}
	goto c
H:
	if L != 0 {
		goto T
	}
	Q = 0
	goto f
I:
	aB = az
	goto J
L:
	if L != 0 {
		goto U
	}
	aE = 0
V:
	Q = aE
	goto f
M:
	P = -1
	goto N
O:
	aD = bL
	goto P
U:
	aE = O
	goto V
T:
	bM = *I(p.Add(a, u(k)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+l<<2)), 0, 4)))
	bO = Fn1357(m, bN)
	a = m.M
	Q = bO + l<<5
	goto f
m:
	aH = *I(p.Add(a, v(u(l0))+4))
	if aH != 0 {
		aI = aH
		goto n
	}
	R = Fn2036(m, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = R
	if R != 0 {
		aI = R
		goto n
	}
	return 0
n:
	S = 0
	bX = Fn2037(m, aI, l1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		E = S
		goto d
	}
	bZ = *I(p.Add(a, v(u(l0))+8))
	b0 = Fn1369(m, bZ, l2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		E = S
		goto d
	}
	if l3 == 0 {
		goto o
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if b2 == 0 {
		goto o
	}
	b3 = *I(p.Add(a, v(u(l0))+12))
	b4 = Fn1369(m, b3, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		E = S
		goto d
	}
p:
	bl = *I(p.Add(a, v(u(l0))+8))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if 1 <= c1 {
		goto W
	}
	bm = 0
X:
	if bm == 0 {
		goto Y
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	ao = Fn1416(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *I(p.Add(a, v(u(l0))+92))
	Fn1463(m, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	C = 0
	*I(p.Add(a, v(u(l0))+92)) = C
	if ao == C {
		D = C
		goto g
	}
	ap = Fn1461(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = ap
	if ap == 0 {
		D = C
		goto g
	}
	c9 = *I(p.Add(a, v(u(l0))+8))
	da = Fn1464(m, ap, c9, ao)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		D = 1
		goto g
	}
	dc = *I(p.Add(a, v(u(l0))+92))
	Fn1463(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bn = 0
	*I(p.Add(a, v(u(l0))+92)) = bn
	D = bn
g:
	Fn1420(m, ao)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	return D
d:
	return E
o:
	n = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = T + -1
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if b6&4 == 0 {
		goto Z
	}
	aJ = *I(p.Add(a, v(u(n))+8))
	aK = 0
	if aK < aJ {
		goto aa
	}
	aL = aK
ab:
	y = 0
	e = y
	U = y
	V = y
	aM = y
ac:
	if aL == e {
		goto ad
	}
	b7 = base.B2i32(o == e)
	if o == e {
		goto ae
	}
	W = aM
af:
	b8 = *I(p.Add(a, u(n)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+U)), 0, 4)))
	ca = Fn1357(m, b9)
	a = m.M
	if o == e {
		goto ag
	}
	aN = 0
ah:
	e = e + 1
	U = U + 4
	V = (W^-1)&32 + V + aN
	aM = W
	goto ac
ai:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	b = Fn1416(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	Fn1421(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = Fn1423(m, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	cr = *I(p.Add(a, u(l0)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 4, 4)))
	if cs != 407 {
		goto aj
	}
	aX = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = aX
	s = *I(p.Add(a, v(u(l0))+40))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = ad + -1
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if ct&4 == 0 {
		goto ak
	}
	aY = *I(p.Add(a, v(u(s))+8))
	aZ = 0
	if aZ < aY {
		goto al
	}
	a0 = aZ
am:
	A = 0
	h = A
	ae = A
	af = A
	a1 = A
an:
	if a0 == h {
		goto ao
	}
	cu = base.B2i32(t == h)
	if t == h {
		goto ap
	}
	ag = a1
aq:
	cv = *I(p.Add(a, u(s)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+ae)), 0, 4)))
	cx = Fn1357(m, cw)
	a = m.M
	if t == h {
		goto ar
	}
	a2 = 0
as:
	h = h + 1
	ae = ae + 4
	af = (ag^-1)&32 + af + a2
	a1 = ag
	goto an
i:
	q = *I(p.Add(a, v(u(l0))+40))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = Y + -1
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if ce&4 == 0 {
		goto at
	}
	aP = *I(p.Add(a, v(u(q))+8))
	aQ = 0
	if aQ < aP {
		goto au
	}
	aR = aQ
av:
	z = 0
	f = z
	Z = z
	aa = z
	aS = z
aw:
	if aR == f {
		goto ax
	}
	cf = base.B2i32(r == f)
	if r == f {
		goto ay
	}
	ab = aS
az:
	cg = *I(p.Add(a, u(q)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+Z)), 0, 4)))
	ci = Fn1357(m, ch)
	a = m.M
	if r == f {
		goto aA
	}
	aT = 0
aB:
	f = f + 1
	Z = Z + 4
	aa = (ab^-1)&32 + aa + aT
	aS = ab
	goto aw
Z:
	if T != 0 {
		goto aC
	}
	X = 0
	goto i
aa:
	aL = aJ
	goto ab
ad:
	if T != 0 {
		goto aD
	}
	aO = 0
aE:
	X = aO
	goto i
ae:
	W = -1
	goto af
ag:
	aN = ca
	goto ah
aD:
	aO = V
	goto aE
aC:
	cb = *I(p.Add(a, u(n)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb+o<<2)), 0, 4)))
	cd = Fn1357(m, cc)
	a = m.M
	X = cd + o<<5
	goto i
j:
	cm = base.I32_div_s(ac+1, i(2))
	if cm+3 < X {
		goto ai
	}
	aV = *I(p.Add(a, v(u(l0))+12))
	aW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4))) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4))) = aW
	goto p
at:
	if Y != 0 {
		goto aF
	}
	ac = 0
	goto j
au:
	aR = aP
	goto av
ax:
	if Y != 0 {
		goto aG
	}
	aU = 0
aH:
	ac = aU
	goto j
ay:
	ab = -1
	goto az
aA:
	aT = ci
	goto aB
aG:
	aU = aa
	goto aH
aF:
	cj = *I(p.Add(a, u(q)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj+r<<2)), 0, 4)))
	cl = Fn1357(m, ck)
	a = m.M
	ac = cl + r<<5
	goto j
h:
	bj = *I(p.Add(a, v(u(l0))+12))
	bk = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4))) = bk
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4))) = bk
	return 0
b:
	if b == 0 {
		goto q
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if bd == 0 {
		goto aI
	}
	*I(p.Add(a, v(u(b))+36)) = bd + -1
aJ:
	Fn1420(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto h
r:
	cG = *I(p.Add(a, v(u(l0))+12))
	cH = *I(p.Add(a, v(u(l0))+8))
	cI = Fn1474(m, cG, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(l0))+12))
	cK = Fn1436(m, a4, a4, g)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(l0))+12))
	cM = Fn1436(m, a5, a5, 9391864)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+12))
	cO = *I(p.Add(a, v(u(l0))+8))
	cP = Fn1434(m, a6, 0, a6, cO, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if a7 == 0 {
		goto aK
	}
	*I(p.Add(a, v(u(b))+36)) = a7 + -1
aL:
	Fn1420(m, b)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cP != 0 {
		goto p
	}
	goto h
aj:
	cD = *I(p.Add(a, v(u(l0))+40))
	cE = Fn1369(m, g, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto b
	}
	goto r
k:
	cB = Fn1391(m, g, ah+-1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto r
	}
	goto b
ak:
	if ad != 0 {
		goto aM
	}
	ah = 0
	goto k
al:
	a0 = aY
	goto am
ao:
	if ad != 0 {
		goto aN
	}
	a3 = 0
aO:
	ah = a3
	goto k
ap:
	ag = -1
	goto aq
ar:
	a2 = cx
	goto as
aN:
	a3 = af
	goto aO
aM:
	cy = *I(p.Add(a, u(s)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy+t<<2)), 0, 4)))
	cA = Fn1357(m, cz)
	a = m.M
	ah = cA + t<<5
	goto k
s:
	goto aL
aK:
	cR = *I(p.Add(a, v(u(b))+24))
	a8 = cR + -1
	*I(p.Add(a, v(u(b))+24)) = a8
	cS = *I(p.Add(a, v(u(b))+20))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(cS+a8<<2)), 0, 4)))
	a9 = *I(p.Add(a, v(u(b))+32))
	if u(a9) <= u(ai) {
		goto t
	}
	ba = *I(p.Add(a, v(u(b))+12))
	bb = ai - a9
	*I(p.Add(a, v(u(b))+12)) = ba + bb
	aj = bb
	ak = (ba + -1) & 15
aP:
	if aj == 0 {
		goto t
	}
	if ak != 0 {
		goto aQ
	}
	cT = *I(p.Add(a, v(u(b))+4))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cU
	bc = 15
aR:
	aj = aj + 1
	ak = bc
	goto aP
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = ai
	goto s
aQ:
	bc = ak + -1
	goto aR
q:
	goto aJ
aI:
	cW = *I(p.Add(a, v(u(b))+24))
	be = cW + -1
	*I(p.Add(a, v(u(b))+24)) = be
	cX = *I(p.Add(a, v(u(b))+20))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(cX+be<<2)), 0, 4)))
	bf = *I(p.Add(a, v(u(b))+32))
	if u(bf) <= u(al) {
		goto u
	}
	bg = *I(p.Add(a, v(u(b))+12))
	bh = al - bf
	*I(p.Add(a, v(u(b))+12)) = bg + bh
	am = bh
	an = (bg + -1) & 15
aS:
	if am == 0 {
		goto u
	}
	if an != 0 {
		goto aT
	}
	cY = *I(p.Add(a, v(u(b))+4))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cZ
	bi = 15
aU:
	am = am + 1
	an = bi
	goto aS
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = al
	goto q
aT:
	bi = an + -1
	goto aU
Y:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn1463(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = 0
	E = 1
	goto d
W:
	c2 = *I(p.Add(a, u(bl)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	bm = c3 & 1
	goto X
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, b, N, O, n, P, o, Q, c, R, S, T, j, U, q, k i
	var V, W, X, r, Y, s, Z, aa, l, e, d, f, g, ab, ac, ad i
	var ae, t, af, w, ag, ah, ai, aj, ak, x, al, am, an, ao, ap, y i
	var aq, ar, as, at, au, z, av, A, B, aw, ax, ay, az, C, aA, aB i
	var aC, aD, aE, D, aF, aG, aH, E, aI, F, G, J, aJ, aK, K i
	L = m.G0
	b = L - 64
	m.G0 = b
	if l2<<3 == l6 {
		goto d
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 532353, 294, 357059)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 4, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	K = -1
e:
	m.G0 = b + 64
	return K
d:
	o = 8
	Q = l6<<(uint(o)%32) | i(u(l6)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 2))) = h(Q)
	c = Fn3447(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 532353, 303, 357059)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 4, 786691, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = j
g:
	G = -1
	J = s
h:
	Fn3448(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2603(m, J)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		K = G
		goto e
	}
a:
	return 0
i:
	Z = Fn3440(m, c, l5, 32, k, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		goto j
	}
	l = 0
	e = l
	d = l
	f = l2
k:
	if u(l2) <= u(d) {
		F = l
		goto l
	}
	g = 0
	ab = Fn3440(m, c, g, g, g, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto m
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 532353, 327, 357059)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 786691, t, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	F = -1
l:
	G = F
	J = k
	goto h
f:
	q = 0
	k = Fn2612(m, l0, 1041355, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 532353, 316, 357059)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 786691, r, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = q
	goto g
j:
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 532353, 321, 357059)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 4, 786691, E, E)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
m:
	w = 8
	ag = e<<(uint(w)%32) | i(u(e&65280)>>(uint(w)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 62, 2))) = h(ag)
	ah = Fn3444(m, c, b+62, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto n
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 532353, 335, 357059)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 4, 786691, x, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	am = Fn3444(m, c, l3, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 < am {
		goto o
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 532353, 339, 357059)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 4, 786691, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	ar = Fn3444(m, c, b+60, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto p
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 532353, 343, 357059)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 4, 786691, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
p:
	A = 32
	*I(p.Add(a, v(u(b))+12)) = A
	B = d + A
	if u(B) <= u(l2) {
		goto q
	}
	aw = Fn3445(m, c, b+16, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto r
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 532353, 355, 357059)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 4, 786691, C, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
c:
	e = e + 1
	d = B
	f = f + -32
	goto k
q:
	aB = Fn3445(m, c, l1+d, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < aB {
		goto c
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 532353, 361, 357059)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 4, 786691, D, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
r:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, l1+d, b+16, f)
	goto c
}
func Fn4696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c, aK, aL, q, aM, aN, aO, aP, H, aQ, aR, aS, aT, d, aU i
	var aV, aW, aX, aY, aZ, e, r, j, J, K, a0, L, N, O, P, s i
	var Q, R, T, U, a1, V, t, W, k, a2, a3, a4, f, w, l, X i
	var Y, a5, Z, aa, ab, ac, x, ad, ae, af, ag, a6, ah, y, ai, a7 i
	var a8, a9, aj, ba, bb, bc, bd, be, bf, bg, bh, g, z, n, ak, al i
	var bi, am, an, ao, ap, A, aq, ar, as, at, bj, au, B, av, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, h, C, o, aw i
	var ax, by, ay, az, aA, aB, D, aC, aD, aE, aF, bz, aG, E, aH, bA i
	var bB, bC, bD, bE, bF, F, bG, bH, G, bI, bJ, bK, bL, aI, bM, b i
	aJ = m.G0
	c = aJ - 16
	m.G0 = c
	if l2 != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 527191, 653, 203080)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 4, 147, q, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b = q
b:
	m.G0 = c + 16
	return b
n:
	aN = Fn9471(m, l1, 428355)
	a = m.M
	if aN != 0 {
		goto o
	}
	aO = Fn9471(m, l2, 1070231)
	a = m.M
	if aO != 0 {
		goto p
	}
	d = 1
c:
	aU = Fn4637(m, l0, d)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		b = aU
		goto b
	}
a:
	return 0
q:
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 527191, 672, 203080)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = 0
	Fn2574(m, 4, 118, aI, aI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	b = -2
	goto b
o:
	aW = Fn9471(m, l1, 294158)
	a = m.M
	if aW != 0 {
		goto r
	}
	aX = Fn9471(m, l2, 66308)
	a = m.M
	if aX != 0 {
		goto s
	}
	k = -1
d:
	a2 = Fn4642(m, l0, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b = a2
	goto b
p:
	aP = Fn9471(m, l2, 393115)
	a = m.M
	if aP == 0 {
		d = 3
		goto c
	}
	H = 4
	aQ = Fn9471(m, l2, 252302)
	a = m.M
	if aQ == 0 {
		d = H
		goto c
	}
	aR = Fn9471(m, l2, 251077)
	a = m.M
	if aR == 0 {
		d = H
		goto c
	}
	aS = Fn9471(m, l2, 1073611)
	a = m.M
	if aS == 0 {
		d = 5
		goto c
	}
	aT = Fn9471(m, l2, 114714)
	a = m.M
	if aT != 0 {
		goto q
	}
	d = 6
	goto c
r:
	a4 = Fn9471(m, l1, 112079)
	a = m.M
	if a4 != 0 {
		goto t
	}
	f = l2
e:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = f + 1
	X = w & 255
	if X == 32 {
		f = l
		goto e
	}
	if 4294967290 < u(w+-14) {
		f = l
		goto e
	}
	switch X + -43 {
	case 0:
		Y = 1
		goto f
	default:
	case 2:
		goto u
	}
	Z = w
	aa = f + 0
	ab = 1
v:
	ac = Z + -48
	if 9 < u(ac) {
		y = 0
		goto w
	}
	x = aa + 1
	ad = ac
	ae = 0
x:
	af = 10
	ag = ae*af - ad
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ah = a6 + -48
	if u(ah) < u(af) {
		x = x + 1
		ad = ah
		ae = ag
		goto x
	}
	y = ag
w:
	if ab != 0 {
		goto y
	}
	ai = y
z:
	a7 = Fn4645(m, l0, ai)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b = a7
	goto b
s:
	aY = Fn9471(m, l2, 39218)
	a = m.M
	if aY == 0 {
		k = -3
		goto d
	}
	aZ = Fn9471(m, l2, 253162)
	a = m.M
	if aZ == 0 {
		k = -2
		goto d
	}
	e = l2
g:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = e + 1
	J = r & 255
	if J == 32 {
		e = j
		goto g
	}
	if 4294967290 < u(r+-14) {
		e = j
		goto g
	}
	switch J + -43 {
	case 0:
		K = 1
		goto h
	default:
	case 2:
		goto A
	}
	L = r
	N = e + 0
	O = 1
B:
	P = L + -48
	if 9 < u(P) {
		t = 0
		goto C
	}
	s = N + 1
	Q = P
	R = 0
D:
	T = 10
	U = R*T - Q
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	V = a1 + -48
	if u(V) < u(T) {
		s = s + 1
		Q = V
		R = U
		goto D
	}
	t = U
C:
	if O != 0 {
		goto E
	}
	W = t
F:
	k = W
	goto d
h:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	L = a0
	N = j
	O = K
	goto B
A:
	K = 0
	goto h
E:
	W = 0 - t
	goto F
t:
	a9 = Fn9471(m, l1, 239165)
	a = m.M
	if a9 != 0 {
		goto G
	}
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aj
	ba = Fn2848(m, c+12, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		b = aj
		goto b
	}
	bc = *I(p.Add(a, v(u(c))+12))
	bd = Fn4646(m, l0, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(c))+12))
	Fn1363(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b = bd
	goto b
f:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Z = a5
	aa = l
	ab = Y
	goto v
u:
	Y = 0
	goto f
y:
	ai = 0 - y
	goto z
G:
	bh = Fn9471(m, l1, 150002)
	a = m.M
	if bh != 0 {
		goto H
	}
	g = l2
i:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = g + 1
	ak = z & 255
	if ak == 32 {
		g = n
		goto i
	}
	if 4294967290 < u(z+-14) {
		g = n
		goto i
	}
	switch ak + -43 {
	case 0:
		al = 1
		goto j
	default:
	case 2:
		goto I
	}
	am = z
	an = g + 0
	ao = 1
J:
	ap = am + -48
	if 9 < u(ap) {
		B = 0
		goto K
	}
	A = an + 1
	aq = ap
	ar = 0
L:
	as = 10
	at = ar*as - aq
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	au = bj + -48
	if u(au) < u(as) {
		A = A + 1
		aq = au
		ar = at
		goto L
	}
	B = at
K:
	if ao != 0 {
		goto M
	}
	av = B
N:
	bk = Fn4647(m, l0, av)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	b = bk
	goto b
H:
	bm = Fn9471(m, l1, 447980)
	a = m.M
	if bm != 0 {
		goto O
	}
	bn = Fn3381(m, l0, 51184, 4101, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b = bn
	goto b
j:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	am = bi
	an = n
	ao = al
	goto J
I:
	al = 0
	goto j
M:
	av = 0 - B
	goto N
O:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if bq != 912 {
		goto k
	}
	br = Fn9471(m, l1, 447957)
	a = m.M
	if br != 0 {
		goto P
	}
	bs = Fn3381(m, l0, 4, 4101, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = bs
	goto b
k:
	bC = Fn9471(m, l1, 447818)
	a = m.M
	if bC != 0 {
		goto Q
	}
	bD = Fn3381(m, l0, 1536, 4105, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b = bD
	goto b
P:
	bu = Fn9471(m, l1, 447830)
	a = m.M
	if bu != 0 {
		goto R
	}
	bv = Fn3381(m, l0, 4, 1, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b = bv
	goto b
R:
	bx = Fn9471(m, l1, 294191)
	a = m.M
	if bx != 0 {
		goto k
	}
	h = l2
l:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	o = h + 1
	aw = C & 255
	if aw == 32 {
		h = o
		goto l
	}
	if 4294967290 < u(C+-14) {
		h = o
		goto l
	}
	switch aw + -43 {
	case 0:
		ax = 1
		goto m
	default:
	case 2:
		goto S
	}
	ay = C
	az = h + 0
	aA = 1
T:
	aB = ay + -48
	if 9 < u(aB) {
		E = 0
		goto U
	}
	D = az + 1
	aC = aB
	aD = 0
V:
	aE = 10
	aF = aD*aE - aC
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aG = bz + -48
	if u(aG) < u(aE) {
		D = D + 1
		aC = aG
		aD = aF
		goto V
	}
	E = aF
U:
	if aA != 0 {
		goto W
	}
	aH = E
X:
	bA = Fn4644(m, l0, aH)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = bA
	goto b
m:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ay = by
	az = o
	aA = ax
	goto T
S:
	ax = 0
	goto m
W:
	aH = 0 - E
	goto X
Q:
	bF = Fn9471(m, l1, 311641)
	a = m.M
	if bF != 0 {
		b = -2
		goto b
	}
	F = Fn3758(m, l2, c+8)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	G = Fn4641(m, l0, F, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < G {
		b = G
		goto b
	}
	Fn3734(m, F, 527191, 751)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b = G
	goto b
}
func Fn6068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, D, ab, g, ac, ad, ae, af, ag, E, ah, w, h, F, ai i
	var j, aj, ak, al, am, an, G, ao, x, k, H, ap, c, aq, J, ar i
	var as, at, K, au, L, av, aw, ax, ay, az, aA, aB, N, aC, y, l i
	var O, aD, d, aE, P, aF, aG, aH, Q, aI, R, aJ, aK, aL, aM, aN i
	var aO, aP, S, aQ, z, n, T, aR, o, aS, aT, aU, aV, aW, U, aX i
	var A, q, V, aY, r, aZ, a0, a1, a2, a3, W, a4, C, s, X, a5 i
	var e, a6, Y, a7, a8, Z, a9, ba, bb, bc, aa, bd, be, bf, bg, bh i
	var bi, bj, bk, bl i
	t = 0
	if l1 == t {
		g = t
		goto d
	}
	f = l1
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if D == 0 {
		g = t
		goto d
	}
	ab = Fn9471(m, 294005, D)
	a = m.M
	if ab != 0 {
		goto q
	}
	g = f
d:
	if g == 0 {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = Fn3848(m, g, 15-ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 525907, 155, 133054)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 57, 104, E, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
e:
	w = 0
	if l1 == w {
		j = w
		goto f
	}
	h = l1
r:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if F == 0 {
		j = w
		goto f
	}
	ai = Fn9471(m, 294356, F)
	a = m.M
	if ai != 0 {
		goto s
	}
	j = h
f:
	if j == 0 {
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = Fn3848(m, j, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 525907, 164, 133054)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 57, 104, G, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
q:
	f = f + 20
	goto p
a:
	return 0
g:
	x = 0
	if l1 == x {
		c = x
		goto h
	}
	k = l1
t:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if H == 0 {
		c = x
		goto h
	}
	ap = Fn9471(m, 43553, H)
	a = m.M
	if ap != 0 {
		goto u
	}
	c = k
h:
	if c == 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	J = 15 - aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(J) <= u(ar) {
		goto v
	}
	Fn2571(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2573(m, 525907, 172, 133054)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 57, 109, K, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
s:
	h = h + 20
	goto r
b:
	y = 0
	if l1 == y {
		d = y
		goto i
	}
	l = l1
w:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if O == 0 {
		d = y
		goto i
	}
	aD = Fn9471(m, 43499, O)
	a = m.M
	if aD != 0 {
		goto x
	}
	d = l
i:
	if d == 0 {
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = 15 - aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(P) <= u(aF) {
		goto y
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525907, 185, 133054)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 57, 109, Q, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return 0
u:
	k = k + 20
	goto t
v:
	L = l0 + 24
	av = Fn3861(m, c, L, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = Fn3869(m, c, L, 15-ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 525907, 177, 133054)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 57, 104, N, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return 0
c:
	z = 0
	if l1 == z {
		o = z
		goto j
	}
	n = l1
z:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if T == 0 {
		o = z
		goto j
	}
	aR = Fn9471(m, 293991, T)
	a = m.M
	if aR != 0 {
		goto A
	}
	o = n
j:
	if o == 0 {
		goto k
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aT = Fn3848(m, o, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 525907, 197, 133054)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 57, 104, U, U)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return 0
x:
	l = l + 20
	goto w
y:
	R = l0 + 24
	aJ = Fn3861(m, d, R, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	aL = *I(p.Add(a, v(u(l0))+4))
	aM = Fn3869(m, d, R, 15-aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 525907, 190, 133054)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = 0
	Fn2574(m, 57, 104, S, S)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return 0
k:
	A = 0
	if l1 == A {
		r = A
		goto l
	}
	q = l1
B:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if V == 0 {
		r = A
		goto l
	}
	aY = Fn9471(m, 487914, V)
	a = m.M
	if aY != 0 {
		goto C
	}
	r = q
l:
	if r == 0 {
		goto m
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a0 = Fn3848(m, r, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 525907, 203, 133054)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 57, 104, W, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
A:
	n = n + 20
	goto z
m:
	C = 0
	if l1 == C {
		e = C
		goto n
	}
	s = l1
D:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if X == 0 {
		e = C
		goto n
	}
	a5 = Fn9471(m, 356095, X)
	a = m.M
	if a5 != 0 {
		goto E
	}
	e = s
n:
	if e == 0 {
		goto o
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	Y = 9
	if a6&Y == Y {
		goto F
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 525907, 210, 133054)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 57, 119, Z, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return 0
C:
	q = q + 20
	goto B
o:
	return 1
E:
	s = s + 20
	goto D
F:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ba == 5 {
		goto G
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 525907, 214, 133054)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 57, 104, aa, aa)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return 0
G:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i) i)(m, l0, be, bf)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		return 0
	}
	bk = i(*B(p.Add(a, u(l0))))
	bl = bk & 227
	*B(p.Add(a, u(l0))) = b(bl)
	goto o
}
func Fn8196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, c, y, z, A, g, C, D, E, F, G, k, H, J, K, l i
	var L, n, o, N, O, P, Q, R, T, V, W, q, X, Y, Z, r i
	var aa, s, e, ab, ac, ad, ae, af, ag, ah, ai, aj, t, ak, al, am i
	var h, an, d, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, w i
	var aA, aB, aC, aD, aE, aF, f i
	var aG, aH, aI, aJ j
	_, _, _, _, _, _ = G, P, T, W, ad, af
	x = m.G0
	c = x - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if y&1 != 0 {
		goto g
	}
	*I(p.Add(a, u(c))) = -1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	g = m.T0[A].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(c)))
	switch D {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(F)
	f = g
b:
	m.G0 = c + 48
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = Fn8423(m, c+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8422(m, c+32, l3+28)
	a = m.M
	q = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+40)) = 17640472
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if X == -1 {
		goto k
	}
	*I(p.Add(a, u(c))) = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c
	Fn7918(m, 17640472, c+44, 3642)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
k:
	Z = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	r = Z + -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = *I(p.Add(a, v(u(q))+8))
	if u((aa-s)>>2) <= u(r) {
		goto l
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<2)), 0, 4)))
	if e != 0 {
		goto m
	}
l:
	Fn8163(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	goto c
h:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(R)
	f = g
	goto b
g:
	G = Fn8422(m, c+32, l3+28)
	a = m.M
	k = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 17640416
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if H == -1 {
		goto n
	}
	*I(p.Add(a, u(c))) = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c
	Fn7918(m, 17640416, c+44, 3642)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
n:
	K = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	l = K + -1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = *I(p.Add(a, v(u(k))+8))
	if u((L-n)>>2) <= u(l) {
		goto o
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+l<<2)), 0, 4)))
	if o != 0 {
		goto j
	}
o:
	Fn8163(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	goto c
a:
	return 0
i:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(E)
	f = g
	goto b
e:
	O = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn8423(m, c+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
m:
	af = Fn8423(m, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		h = c
		goto f
	}
	t = c | 12
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 28, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, t, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		h = t
		goto f
	}
	ar = Fn8198(m, c+36, l2, c, c+24, o, l4, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(base.B2i32(ar == c))
	w = *I(p.Add(a, v(u(c))+36))
	aA = i(*S(p.Add(a, v(u(c))+23)))
	if 0 <= aA {
		goto q
	}
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
q:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		f = w
		goto b
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
	f = w
	goto b
d:
	ac = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn8423(m, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
f:
	an = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if c == h {
		goto r
	}
	d = h + -12
s:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if -1 < ao {
		goto t
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
t:
	if d != c {
		d = d + -12
		goto s
	}
r:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
p:
	at = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if 0 <= au {
		goto u
	}
	av = *I(p.Add(a, v(u(c))+12))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, av, aw&2147483647)
	a = m.M
u:
	ax = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ax {
		goto v
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
}
func Fn8729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, aE, C, aF, aG, g, D, h, E, F, G, K, k, l, aH, L i
	var N, O, P, aI, c, aJ, Q, R, S, T, U, aK, V, aL, W, n i
	var X, Y, Z, o, q, aM, aN, aa, ab, aO, aP, d, ac, ad, ae, af i
	var ag, ah, ai, r, s, aQ, aR, aj, ak, aS, al, aT, f, am, an, ao i
	var ap, t, w, aU, aV, aq, ar, aW, aX, aY, aZ, as, a0, a1, at, x i
	var au, av, aw, ax, y, z, a2, ay, az, aA, aB, a3, a4 i
	var aC, aD, A j
	e = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if aE != 0 {
		c = e
		goto c
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	C = base.I32_wrap_i64(aC)
	switch base.I32_wrap_i64(j(v(aC)>>32)) + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = e
	}
c:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Q = i(*H(p.Add(a, v(u(l0))+5)))
	R = 26
	S = Q << 10
	T = S & 64512
	if T == 17408 {
		goto g
	}
	U = Q << (uint(R) % 32) >> (uint(R) % 32)
h:
	Fn8730(m, aJ, l1, U, base.B2i32(T != 17408))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if aD&-4294967296 != 4294967296 {
		goto i
	}
	V = base.I32_wrap_i64(aD)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aL == 44 {
		d = 1
		ac = V
		goto j
	}
i:
	W = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	X = *I(p.Add(a, v(u(l1))+8))
	if u(n+1) <= u(X) {
		aa = W
		ab = n
		goto k
	}
	Y = X << 1
	Z = n + 993
	if u(Z) < u(Y) {
		goto l
	}
	o = Z
m:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, W, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(l1))+4))
	aa = q
	ab = aN
k:
	aO = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+ab)), 0, 1))) = b(aO)
	aP = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aP + 1
	A = *J(p.Add(a, v(u(l0))+12))
	if v(A) <= 4294967295 {
		goto n
	}
	d = base.I32_wrap_i64(j(v(A) >> 32))
	ac = base.I32_wrap_i64(A)
j:
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, v(u(l1))+4))
	af = ae + d
	ag = *I(p.Add(a, v(u(l1))+8))
	if u(af) <= u(ag) {
		aj = ad
		ak = ae
		goto o
	}
	ah = ag << 1
	ai = af + 992
	if u(ai) < u(ah) {
		goto p
	}
	r = ai
q:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, ad, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l1))+4))
	aj = s
	ak = aR
o:
	if d == 0 {
		goto r
	}
	base.MemoryCopy(m, aj+ak, ac, d)
r:
	aS = *I(p.Add(a, v(u(l1))+4))
	al = aS + d
	*I(p.Add(a, v(u(l1))+4)) = al
	f = al
s:
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, v(u(l1))+8))
	if u(f+1) <= u(an) {
		aq = f
		ar = am
		goto t
	}
	ao = an << 1
	ap = f + 993
	if u(ap) < u(ao) {
		goto u
	}
	t = ap
v:
	*I(p.Add(a, v(u(l1))+8)) = t
	w = Fn9061(m, am, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = w
	if w == 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(l1))+4))
	aq = aV
	ar = w
t:
	aW = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+aq)), 0, 1))) = b(aW)
	aX = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aX + 1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aZ = i(*H(p.Add(a, v(u(l0))+5)))
	as = 26
	Fn8730(m, aY, l1, aZ<<(uint(as)%32)>>(uint(as)%32), base.B2i32(S&65535 == 17408))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	a1 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a1 + -1
	at = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l1))+4))
	au = x + 1
	av = *I(p.Add(a, v(u(l1))+8))
	if u(au) <= u(av) {
		az = at
		aA = x
		aB = au
		goto x
	}
	aw = av << 1
	ax = x + 993
	if u(ax) < u(aw) {
		goto y
	}
	y = ax
z:
	*I(p.Add(a, v(u(l1))+8)) = y
	z = Fn9061(m, at, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = z
	if z == 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l1))+4))
	az = z
	aA = ay
	aB = ay + 1
x:
	*I(p.Add(a, v(u(l1))+4)) = aB
	a3 = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 1))) = b(a3)
w:
	return
b:
	Fn9185(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 1
	*I(p.Add(a, v(u(l1))+20)) = g
	D = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	E = h + g
	F = *I(p.Add(a, v(u(l1))+8))
	if u(E) <= u(F) {
		N = D
		O = h
		P = E
		goto A
	}
	G = F << 1
	K = h + 993
	if u(K) < u(G) {
		goto B
	}
	k = K
C:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, D, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	N = l
	O = L
	P = L + 1
A:
	*I(p.Add(a, v(u(l1))+4)) = P
	aI = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(N+O)), 0, 1))) = b(aI)
	c = g
	goto c
f:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if aG != 15934 {
		c = e
		goto c
	}
	goto d
e:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aF == 62 {
		goto d
	}
	c = e
	goto c
B:
	k = G
	goto C
a:
	return
g:
	U = 15
	goto h
n:
	aT = *I(p.Add(a, v(u(l1))+4))
	f = aT
	goto s
l:
	o = Y
	goto m
p:
	r = ah
	goto q
u:
	t = ao
	goto v
y:
	y = aw
	goto z
}
func Fn9340(m *base.Module, l0 int32) {
	var r u
	a := m.M
	var X, c, e, s, h, Y, y, z, A, C, D, E, F, G, H, K i
	var Z, L, aa, l, ab, ac, ad, t, N, ae, n, af, ag, ah, d, O i
	var f, o, q, ai, aj, ak, al, am, an, ao, ap, P, Q, aq, ar, R i
	var S, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, w, T i
	var V, aU, aV, aW, W, g, x j
	_, _ = ac, ag
	X = m.G0
	c = X - 160
	m.G0 = c
	Fn9501(m, 17688004)
	a = m.M
	e = l0 * 20
	T = e + i(k[0])
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 4)))
	*I(p.Add(a, v(u(c))+152)) = h
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 4)))
	*I(p.Add(a, v(u(c))+148)) = Y
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 1))))
	*B(p.Add(a, v(u(c))+144)) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 1))))
	*B(p.Add(a, v(u(c))+143)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 1))))
	*B(p.Add(a, v(u(c))+142)) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 1))))
	*B(p.Add(a, v(u(c))+141)) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 1))))
	*B(p.Add(a, v(u(c))+140)) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 1))))
	*B(p.Add(a, v(u(c))+139)) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[9]))), 0, 1))))
	*B(p.Add(a, v(u(c))+138)) = b(F)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 1))))
	*B(p.Add(a, v(u(c))+137)) = b(G)
	if s == 0 {
		goto a
	}
	if -1 < h {
		goto a
	}
	H = c + 8
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = V
	K = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = V
	aU = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aU
	aV = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 8))) = aV
	Z = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4))) = Z
	L = 17688004
	aa = *I(p.Add(a, base.MemoryEA(m, 17688004, 0, 4)))
	if -1 < aa {
		goto b
	}
f:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, k[11]))
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), base.Ui32(l), base.Ui32(l+2147483647)))
	if l != ab {
		goto f
	}
	if l == -2147483647 {
		goto b
	}
	ac = Fn9368(m, L, 1)
	a = m.M
b:
	ad = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad+376)), 0, 4)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 8)))
	f = t
	o = t + 108
	g = aW
g:
	q = base.I32_wrap_i64(g)
	ai = y | q
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 1))) = b(ai)
	aj = G | base.I32_wrap_i64(j(v(g)>>56))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 115, 1))) = b(aj)
	ak = F | base.I32_wrap_i64(j(v(g)>>48))
	*B(p.Add(a, v(u(f))+114)) = b(ak)
	al = E | base.I32_wrap_i64(j(v(g)>>40))
	*B(p.Add(a, v(u(f))+113)) = b(al)
	am = D | base.I32_wrap_i64(j(v(g)>>32))
	*B(p.Add(a, v(u(f))+112)) = b(am)
	an = C | i(u(q)>>24)
	*B(p.Add(a, v(u(f))+111)) = b(an)
	ao = A | i(u(q)>>16)
	*B(p.Add(a, v(u(f))+110)) = b(ao)
	ap = z | i(u(q)>>8)
	*B(p.Add(a, v(u(f))+109)) = b(ap)
	if h&1073741824 != 0 {
		R = h
		goto h
	}
	P = l0 + -1
	Q = o + i(u(P)>>3)&536870908
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = i(j(aq) | j(i(1)<<(uint(P)%32)))
	ar = *I(p.Add(a, v(u(c))+152))
	R = ar
h:
	S = *I(p.Add(a, v(u(c))+156))
	if R&4 == 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(136))
	*I(p.Add(a, u(c))) = l0
	m.T0[S].(func(*base.Module, i, i, i))(m, l0, c, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	w = o
	x = g
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = x
	m.G0 = c + 160
	return
j:
	*J(p.Add(a, u(c))) = -15032385537
	au = i(*B(p.Add(a, v(u(d))+108)))
	av = i(*B(p.Add(a, u(c))))
	aw = au | av
	*B(p.Add(a, v(u(d))+108)) = b(aw)
	ax = i(*B(p.Add(a, v(u(d))+109)))
	ay = i(*B(p.Add(a, v(u(c))+1)))
	az = ax | ay
	*B(p.Add(a, v(u(d))+109)) = b(az)
	aA = i(*B(p.Add(a, v(u(d))+110)))
	aB = i(*B(p.Add(a, v(u(c))+2)))
	aC = aA | aB
	*B(p.Add(a, v(u(d))+110)) = b(aC)
	aD = i(*B(p.Add(a, v(u(d))+111)))
	aE = i(*B(p.Add(a, v(u(c))+3)))
	aF = aD | aE
	*B(p.Add(a, v(u(d))+111)) = b(aF)
	aG = i(*B(p.Add(a, v(u(d))+112)))
	aH = i(*B(p.Add(a, v(u(c))+4)))
	aI = aG | aH
	*B(p.Add(a, v(u(d))+112)) = b(aI)
	aJ = i(*B(p.Add(a, v(u(d))+113)))
	aK = i(*B(p.Add(a, v(u(c))+5)))
	aL = aJ | aK
	*B(p.Add(a, v(u(d))+113)) = b(aL)
	aM = i(*B(p.Add(a, v(u(d))+114)))
	aN = i(*B(p.Add(a, v(u(c))+6)))
	aO = aM | aN
	*B(p.Add(a, v(u(d))+114)) = b(aO)
	aP = i(*B(p.Add(a, v(u(d))+115)))
	aQ = i(*B(p.Add(a, v(u(c))+7)))
	aR = aP | aQ
	*B(p.Add(a, v(u(d))+115)) = b(aR)
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 17689316, 4)))
	m.T0[aS].(func(*base.Module, i))(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	w = O
	x = W
	goto d
a:
	N = 17688004
	ae = *I(p.Add(a, base.MemoryEA(m, 17688004, 0, 4)))
	if -1 < ae {
		goto e
	}
k:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, k[11]))
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(n), base.Ui32(n+2147483647)))
	if n != af {
		goto k
	}
	if n == -2147483647 {
		goto e
	}
	ag = Fn9368(m, N, 1)
	a = m.M
e:
	ah = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	O = d + 108
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 8)))
	if s == 0 {
		goto j
	}
	f = d
	o = O
	g = W
	goto g
i:
	m.T0[S].(func(*base.Module, i))(m, l0)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		w = o
		x = g
		goto d
	}
c:
	return
}
func Fn9437(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var e, x, V, W, X, Y, Z, aa, ab, aV, aW, y, c, d, z, ac j
	var A, ad, B, ae, C, af, ag, aX, aY, ah, aZ, D, ai, aj, a0, h j
	var ak, al, am, an, ao, k, E, F, G, ap, a1, a2, aq, H, ar, q j
	var I, K, as, at, a3, a4, L, r, N, au, av, aw, O, P, Q, a5 j
	var a6, f, g j
	var a7, a, ax, ay, az, aA, l, aB, aC, aD, aE, R, aF, aG, aH, aI i
	var aJ, S, n, aK, aL, aM, aN, aO, T, o, aP, s, t, aQ, aR, U i
	var aS, aT, w, aU i
	e = 0
	a7 = m.G0
	a = a7 - 128
	m.G0 = a
	x = l4 & 9223372036854775807
	V = 9223090561878065152
	if x == V {
		goto k
	}
	ax = base.B2i32(v(V) < v(x))
l:
	if ax != 0 {
		aA = 1
		goto g
	}
	if base.B2i32(e|l3|(0|x) == 0) == 0 {
		goto m
	}
	l = 0
b:
	if l == 0 {
		goto h
	}
	W = l4 & 9223372036854775807
	X = 9223090561878065152
	if W == X {
		goto n
	}
	aB = base.B2i32(v(X) < v(W))
o:
	Y = l4 & 9223372036854775807
	Z = 9223090561878065152
	if Y == Z {
		goto p
	}
	aC = base.B2i32(v(Z) < v(Y))
q:
	if aB|aC != 0 {
		goto h
	}
	aD = base.I32_wrap_i64(j(v(l2) >> 48))
	aE = 32767
	R = aD & aE
	if R != aE {
		goto r
	}
h:
	Fn9602(m, a+16, l1, l2, l3, l4)
	b = m.M
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8)))
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	Fn9595(m, a, aa, ab, aa, ab)
	b = m.M
	aV = *J(p.Add(b, v(u(a))+8))
	aW = *J(p.Add(b, u(a)))
	f = aV
	g = aW
a:
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = f
	m.G0 = a + 128
	return
r:
	y = 9223372036854775807
	c = l2 & y
	d = l4 & y
	aF = 1
	z = c & y
	ac = 9223090561878065152
	if z == ac {
		goto s
	}
	aG = base.B2i32(v(ac) < v(z))
t:
	if aG != 0 {
		S = aF
		goto e
	}
	A = d & 9223372036854775807
	ad = 9223090561878065152
	if A == ad {
		goto u
	}
	aH = base.B2i32(v(ad) < v(A))
v:
	if aH != 0 {
		S = aF
		goto e
	}
	if base.B2i32(l3|l1|(A|z) == 0) == 0 {
		goto w
	}
	n = 0
c:
	if 0 < n {
		goto x
	}
	aK = 1
	B = c & 9223372036854775807
	ae = 9223090561878065152
	if B == ae {
		goto y
	}
	aL = base.B2i32(v(ae) < v(B))
z:
	if aL != 0 {
		T = aK
		goto f
	}
	C = d & 9223372036854775807
	af = 9223090561878065152
	if C == af {
		goto A
	}
	aM = base.B2i32(v(af) < v(C))
B:
	if aM != 0 {
		T = aK
		goto f
	}
	if base.B2i32(l3|l1|(C|B) == 0) == 0 {
		goto C
	}
	o = 0
d:
	if o == 0 {
		goto D
	}
	f = l2
	g = l1
	goto a
g:
	l = aA
	goto b
k:
	ax = base.B2i32(l3 != e)
	goto l
m:
	if e&l4 < 0 {
		goto E
	}
	if l4 == e {
		goto F
	}
	ay = base.B2i32(l4 < e)
G:
	if ay == 0 {
		goto H
	}
	l = -1
	goto b
E:
	if l4 == e {
		goto I
	}
	az = base.B2i32(e < l4)
J:
	if az == 0 {
		goto K
	}
	l = -1
	goto b
H:
	l = base.B2i32(l3^e|(l4^e) != 0)
	goto b
F:
	ay = base.B2i32(v(l3) < v(e))
	goto G
K:
	aA = base.B2i32(l3^e|(l4^e) != 0)
	goto g
I:
	az = base.B2i32(v(e) < v(l3))
	goto J
n:
	aB = base.B2i32(l3 != 0)
	goto o
p:
	aC = base.B2i32(l3 != 0)
	goto q
x:
	aP = base.I32_wrap_i64(j(v(l4)>>48)) & 32767
	if R == 0 {
		goto L
	}
	D = l1
	s = R
	ai = c
M:
	if aP != 0 {
		h = l3
		ak = d
		t = aP
		goto N
	}
	Fn9602(m, a+80, l3, d, 0, 4645181540655955968)
	b = m.M
	aj = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 8)))
	a0 = *J(p.Add(b, v(u(a))+80))
	h = a0
	ak = aj
	t = base.I32_wrap_i64(j(v(aj)>>48)) + -120
N:
	al = 281474976710655
	am = 281474976710656
	an = ak&al | am
	ao = ai&al | am
	if s <= t {
		q = D
		U = s
		I = ao
		goto i
	}
	k = D
	aQ = s
	E = ao
O:
	F = E - an - base.I64_extend_i32_u(base.B2i32(v(k) < v(h)))
	if F < 0 {
		goto P
	}
	G = k - h
	if F|G != 0 {
		goto Q
	}
	ap = 0
	Fn9602(m, a+32, l1, l2, ap, ap)
	b = m.M
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8)))
	a2 = *J(p.Add(b, v(u(a))+32))
	f = a1
	g = a2
	goto a
e:
	n = S
	goto c
s:
	aG = base.B2i32(l1 != 0)
	goto t
u:
	aH = base.B2i32(l3 != 0)
	goto v
w:
	if d&c < 0 {
		goto R
	}
	if c == d {
		goto S
	}
	aI = base.B2i32(c < d)
T:
	if aI == 0 {
		goto U
	}
	n = -1
	goto c
R:
	if c == d {
		goto V
	}
	aJ = base.B2i32(d < c)
W:
	if aJ == 0 {
		goto X
	}
	n = -1
	goto c
U:
	n = base.B2i32(l1^l3|(c^d) != 0)
	goto c
S:
	aI = base.B2i32(v(l1) < v(l3))
	goto T
X:
	S = base.B2i32(l1^l3|(c^d) != 0)
	goto e
V:
	aJ = base.B2i32(v(l3) < v(l1))
	goto W
D:
	ag = 0
	Fn9602(m, a+112, l1, l2, ag, ag)
	b = m.M
	aX = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 8)))
	aY = *J(p.Add(b, v(u(a))+112))
	f = aX
	g = aY
	goto a
f:
	o = T
	goto d
y:
	aL = base.B2i32(l1 != 0)
	goto z
A:
	aM = base.B2i32(l3 != 0)
	goto B
C:
	if d&c < 0 {
		goto Y
	}
	if c == d {
		goto Z
	}
	aN = base.B2i32(c < d)
aa:
	if aN == 0 {
		goto ab
	}
	o = -1
	goto d
Y:
	if c == d {
		goto ac
	}
	aO = base.B2i32(d < c)
ad:
	if aO == 0 {
		goto ae
	}
	o = -1
	goto d
ab:
	o = base.B2i32(l1^l3|(c^d) != 0)
	goto d
Z:
	aN = base.B2i32(v(l1) < v(l3))
	goto aa
ae:
	T = base.B2i32(l1^l3|(c^d) != 0)
	goto f
ac:
	aO = base.B2i32(v(l3) < v(l1))
	goto ad
L:
	Fn9602(m, a+96, l1, c, 0, 4645181540655955968)
	b = m.M
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 8)))
	aZ = *J(p.Add(b, v(u(a))+96))
	D = aZ
	s = base.I32_wrap_i64(j(v(ah)>>48)) + -120
	ai = ah
	goto M
i:
	K = I - an - base.I64_extend_i32_u(base.B2i32(v(q) < v(h)))
	if 0 <= K {
		goto af
	}
	L = q
	r = I
ag:
	if 281474976710655 < v(r) {
		P = L
		w = U
		Q = r
		goto ah
	}
	N = L
	aS = U
	au = r
ai:
	aT = aS + -1
	av = 1
	aw = N << (uint(av) % 64)
	O = j(v(N)>>63) | au<<(uint(av)%64)
	if v(O) < 281474976710656 {
		N = aw
		aS = aT
		au = O
		goto ai
	}
	P = aw
	w = aT
	Q = O
ah:
	aU = aD & 32768
	if 0 < w {
		goto aj
	}
	Fn9602(m, a+64, P, Q&281474976710655|base.I64_extend_i32_u(w+120|aU)<<48, 0, 4577627546245398528)
	b = m.M
	a5 = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8)))
	a6 = *J(p.Add(b, v(u(a))+64))
	f = a5
	g = a6
	goto a
ak:
	q = ar
	U = t
	I = H
	goto i
j:
	ar = aq << 1
	aR = aQ + -1
	if t < aR {
		k = ar
		aQ = aR
		E = H
		goto O
	}
	goto ak
P:
	aq = k
	H = E<<1 | j(v(k)>>63)
	goto j
Q:
	aq = G
	H = F<<1 | j(v(G)>>63)
	goto j
af:
	as = q - h
	if K|as != 0 {
		L = as
		r = K
		goto ag
	}
	at = 0
	Fn9602(m, a+48, l1, l2, at, at)
	b = m.M
	a3 = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	a4 = *J(p.Add(b, v(u(a))+48))
	f = a3
	g = a4
	goto a
aj:
	f = Q&281474976710655 | base.I64_extend_i32_u(w|aU)<<48
	g = P
	goto a
}
func Fn13371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, c, g, l, an, r, ao, ap, aq, ar, as, at, au, av, s, aw i
	var ax, t, ay, az, aA, aB, aC, aD, w, aE, aF, O, x, aG, aH, aI i
	var aJ, aK, e, aL, P, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, Q, R, y, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, S, bd, d, T, be, U, bf, V, bg, W, bh, X, bi i
	var bj, z, A, C, n, Y, D, bk, Z, bl, aa, ab, bm, bn, E, F i
	var o, ac, G, bo, ad, bp, ae, af, bq, br, bs, bt, ag, bu, bv, bw i
	var K, L, q, ah, N, bx, ai, by, aj, ak, bz, f i
	var al, bA, bB j
	_, _, _ = a3, a6, bm
	am = m.G0
	c = am - 64
	m.G0 = c
	g = l0 + 212
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 103, 1))))
	if an != 0 {
		s = l
		goto h
	}
	r = *I(p.Add(a, v(u(l0))+128))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ap = *I(p.Add(a, v(u(r))+12))
	*I(p.Add(a, v(u(r))+16)) = ap
	aq = *I(p.Add(a, u(l)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 44, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, l, l1, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4))) = ao
	if as != 0 {
		f = 1
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = av
h:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 280, 4)))
	t = m.T0[ax].(func(*base.Module, i) i)(m, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 116, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 268715
	*I(p.Add(a, v(u(c))+48)) = 9359917
	Fn52178(m, 1054, 0, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 64
	return f
a:
	return 0
i:
	w = 1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 1166, 1))))
	if aF != w {
		goto c
	}
	O = *I(p.Add(a, u(g)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 156, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 68, 4)))
	if aH == 0 {
		goto c
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	aJ = *I(p.Add(a, u(x)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 252, 4)))
	e = m.T0[aK].(func(*base.Module, i, i) i)(m, x, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e == 0 {
		f = w
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	aN = *I(p.Add(a, v(u(P))+56))
	aO = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 256, 4)))
	m.T0[aP].(func(*base.Module, i, i))(m, e, aM-aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(e))+24))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = aS
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 168, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 252 {
		goto j
	}
	aX = *I(p.Add(a, u(e)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 168, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 255 {
		goto k
	}
j:
	a1 = *I(p.Add(a, v(u(l1))+1024))
	Fn13372(m, a1, O, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto l
	}
k:
	Fn13124(m, l0, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l0))+212))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 56, 4)))
	*I(p.Add(a, v(u(l0))+140)) = bt
	ag = 0
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if bu != 1 {
		f = ag
		goto b
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 52, 4)))
	K = 1287
	L = 0
	q = -40
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[12]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[13]))), 0, 4)))
	if K < N {
		goto d
	}
	if ah+N <= K {
		goto d
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	ai = 2
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+(K-N)<<(uint(ai)%32)+L<<(uint(ai)%32))), 0, 4)))
	ak = by
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 307441
	*I(p.Add(a, v(u(c))+16)) = 268681
	Fn25222(m, l1, 1, 1287, ak, c+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = ag
	goto b
c:
	S = Fn9798(m, 120)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if S == 0 {
		f = w
		goto b
	}
	d = Fn12990(m, S)
	a = m.M
	T = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(T)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = T
	*I(p.Add(a, v(u(d))+44)) = 15060140
	be = 257
	*H(p.Add(a, v(u(d))+105)) = h(be)
	*I(p.Add(a, v(u(d))+80)) = 0
	U = 1
	*B(p.Add(a, v(u(d))+103)) = b(U)
	bf = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bf&4096 != 0 {
		goto o
	}
	V = 3
p:
	*I(p.Add(a, v(u(d))+52)) = V
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	*J(p.Add(a, v(u(d))+56)) = bB
	bg = 1
	*B(p.Add(a, v(u(d))+64)) = b(bg)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	W = 0
	*I(p.Add(a, v(u(l0))+212)) = W
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 52, 4)))
	bi = *I(p.Add(a, v(u(l1))+1024))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1166, 1))))
	if bj != 1 {
		goto q
	}
	z = 0
	A = 3963
	C = z
	n = -40
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[12]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[13]))), 0, 4)))
	if A < D {
		goto e
	}
	if Y+D <= A {
		goto e
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Z = 2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+(A-D)<<(uint(Z)%32)+C<<(uint(Z)%32))), 0, 4)))
	ab = bl
s:
	bm = Fn24115(m, l1, 1287, z, 1, ab, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = z
	goto b
l:
	Q = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if Q != 0 {
		m.ExcPending = 1
		goto a
	}
	R = i(al)
	m.G0 = c
	y = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 9919140
	*I(p.Add(a, u(y))) = 0
	a3 = Fn9026(m, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if a5 != 1 {
		goto t
	}
	a6 = Fn9042(m, R)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 164746
	*I(p.Add(a, v(u(c))+32)) = 9359917
	Fn52178(m, 3044, 0, c+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto u
	}
	Fn9043(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = 1
	goto b
t:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
u:
	a9 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		{
			m.ExcTag = u(a9)
			m.ExcVals[0] = v(bA)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = U
	goto p
q:
	E = 1681
	F = 0
	o = -40
v:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[12]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[13]))), 0, 4)))
	if E < G {
		goto f
	}
	if ac+G <= E {
		goto f
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	ad = 2
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+(E-G)<<(uint(ad)%32)+F<<(uint(ad)%32))), 0, 4)))
	af = bp
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 268681
	Fn25222(m, l1, 1, 1681, af, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = W
	goto b
x:
	ab = 433701
	goto s
e:
	aa = n + 4
	if aa != 0 {
		C = Y + C
		n = aa
		goto r
	}
	goto x
y:
	af = 433701
	goto w
f:
	ae = o + 4
	if ae != 0 {
		F = ac + F
		o = ae
		goto v
	}
	goto y
g:
	ak = 433701
	goto n
d:
	aj = q + 4
	if aj != 0 {
		L = ah + L
		q = aj
		goto m
	}
	goto g
	goto g
}
func Fn13870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, k, l, c, n, P, o, Q, q, r, s, R, t, w, d, S i
	var x, T, y, e, z, U, A, V, C, D, E, W, F, f, G, X i
	var H, Y, I, g, K, Z, L, aa i
	var N, h, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao j
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU j
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3 j
	O = m.G0
	k = O - 192
	m.G0 = k
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if h < ab {
		if h <= N {
			an = *J(p.Add(a, u(l0)))
			ao = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = ao
			t = 8
			w = l0 + t
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			d = l1 + t
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, u(w))) = b(S)
			*J(p.Add(a, u(l1))) = an
			*B(p.Add(a, u(d))) = b(ap)
			aq = *J(p.Add(a, u(l2)))
			ar = *J(p.Add(a, u(l1)))
			if ar <= aq {
			} else {
				as = *J(p.Add(a, u(l1)))
				at = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = at
				au = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
				x = l2 + 8
				T = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
				*B(p.Add(a, u(d))) = b(T)
				*J(p.Add(a, u(l2))) = as
				*B(p.Add(a, u(x))) = b(au)
			}
		} else {
			ak = *J(p.Add(a, u(l0)))
			al = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = al
			q = 8
			r = l0 + q
			am = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			s = l2 + q
			R = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
			*B(p.Add(a, u(r))) = b(R)
			*J(p.Add(a, u(l2))) = ak
			*B(p.Add(a, u(s))) = b(am)
		}
	} else {
		if h <= N {
		} else {
			ac = *J(p.Add(a, u(l1)))
			ad = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ad
			l = 8
			c = l1 + l
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = l2 + l
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			*B(p.Add(a, u(c))) = b(P)
			*J(p.Add(a, u(l2))) = ac
			*B(p.Add(a, u(n))) = b(ae)
			af = *J(p.Add(a, u(l1)))
			ag = *J(p.Add(a, u(l0)))
			if ag <= af {
			} else {
				ah = *J(p.Add(a, u(l0)))
				ai = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ai
				o = l0 + 8
				aj = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				Q = i(*B(p.Add(a, u(c))))
				*B(p.Add(a, u(o))) = b(Q)
				*J(p.Add(a, u(l1))) = ah
				*B(p.Add(a, u(c))) = b(aj)
			}
		}
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aw = *J(p.Add(a, u(l2)))
	if aw <= av {
	} else {
		ax = *J(p.Add(a, u(l2)))
		ay = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = ay
		y = 8
		e = l2 + y
		az = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		z = l3 + y
		U = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
		*B(p.Add(a, u(e))) = b(U)
		*J(p.Add(a, u(l3))) = ax
		*B(p.Add(a, u(z))) = b(az)
		aA = *J(p.Add(a, u(l2)))
		aB = *J(p.Add(a, u(l1)))
		if aB <= aA {
		} else {
			aC = *J(p.Add(a, u(l1)))
			aD = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aD
			A = l1 + 8
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			V = i(*B(p.Add(a, u(e))))
			*B(p.Add(a, u(A))) = b(V)
			*J(p.Add(a, u(l2))) = aC
			*B(p.Add(a, u(e))) = b(aE)
			aF = *J(p.Add(a, u(l1)))
			aG = *J(p.Add(a, u(l0)))
			if aG <= aF {
			} else {
				aH = *J(p.Add(a, u(l0)))
				aI = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aI
				C = 8
				D = l0 + C
				aJ = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
				E = l1 + C
				W = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
				*B(p.Add(a, u(D))) = b(W)
				*J(p.Add(a, u(l1))) = aH
				*B(p.Add(a, u(E))) = b(aJ)
			}
		}
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aL = *J(p.Add(a, u(l3)))
	if aL <= aK {
	} else {
		aM = *J(p.Add(a, u(l3)))
		aN = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = aN
		F = 8
		f = l3 + F
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		G = l4 + F
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
		*B(p.Add(a, u(f))) = b(X)
		*J(p.Add(a, u(l4))) = aM
		*B(p.Add(a, u(G))) = b(aO)
		aP = *J(p.Add(a, u(l3)))
		aQ = *J(p.Add(a, u(l2)))
		if aQ <= aP {
		} else {
			aR = *J(p.Add(a, u(l2)))
			aS = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = aS
			H = l2 + 8
			aT = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
			Y = i(*B(p.Add(a, u(f))))
			*B(p.Add(a, u(H))) = b(Y)
			*J(p.Add(a, u(l3))) = aR
			*B(p.Add(a, u(f))) = b(aT)
			aU = *J(p.Add(a, u(l2)))
			aV = *J(p.Add(a, u(l1)))
			if aV <= aU {
			} else {
				aW = *J(p.Add(a, u(l1)))
				aX = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aX
				I = 8
				g = l1 + I
				aY = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				K = l2 + I
				Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
				*B(p.Add(a, u(g))) = b(Z)
				*J(p.Add(a, u(l2))) = aW
				*B(p.Add(a, u(K))) = b(aY)
				aZ = *J(p.Add(a, u(l1)))
				a0 = *J(p.Add(a, u(l0)))
				if a0 <= aZ {
				} else {
					a1 = *J(p.Add(a, u(l0)))
					a2 = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = a2
					L = l0 + 8
					a3 = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
					aa = i(*B(p.Add(a, u(g))))
					*B(p.Add(a, u(L))) = b(aa)
					*J(p.Add(a, u(l1))) = a1
					*B(p.Add(a, u(g))) = b(a3)
				}
			}
		}
	}
	m.G0 = k + 192
	return
}
func Fn15635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, d, ak, al, am, an, ao, ap, aq, ar, as, at, k, au, av, aw i
	var ax, D, ay, E, az, aA, aB, aC, F, l, aD, aE, aF, G, aG, K i
	var L, aH, aI, aJ, n, N, o, O, e, q, r, P, Q, aK, R, s i
	var S, t, T, f, w, x, U, V, aL, W, y, X, z, Y, g, A i
	var C, Z, aa, aM, ab, ac, aN, ad, ae, c, aO, aP, aQ, aR, af, aS i
	var ag, aT, ah, aU, ai, aV i
	var aW, aX j
	_ = aP
	aj = m.G0
	d = aj - 16
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn15636(m, l0, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Fn15637(m, l0, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	Fn15638(m, l0, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14770308, 4)))
	au = Fn9471(m, at, k)
	a = m.M
	if au != 0 {
		goto e
	}
	av = Fn9478(m, k)
	a = m.M
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if ax != 1 {
		goto f
	}
	D = 0
	*I(p.Add(a, v(u(l0))+72)) = D
	*B(p.Add(a, v(u(l0))+76)) = b(D)
	ay = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, ay)
	a = m.M
f:
	E = 0
	*B(p.Add(a, v(u(l0))+76)) = b(E)
	*I(p.Add(a, v(u(l0))+72)) = E
	*I(p.Add(a, v(u(l0))+64)) = av
	*I(p.Add(a, v(u(l0))+60)) = k
	L = aw
g:
	*I(p.Add(a, v(u(l0))+68)) = L
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	Fn15639(m, l0, aH, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if n == 0 {
		goto h
	}
	N = 95
	if u(n) < u(N) {
		goto i
	}
	o = N
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = o
	O = 100
	e = l0 + O
	q = l1 + O
	r = o
k:
	if r == 0 {
		goto l
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(P)
	Q = 1
	if P != 0 {
		e = e + Q
		q = q + Q
		r = r + -1
		goto k
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 4)))
	if s == 0 {
		goto m
	}
	S = 356
	if u(s) < u(S) {
		goto n
	}
	t = S
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = t
	T = 200
	f = l0 + T
	w = l1 + T
	x = t
p:
	if x == 0 {
		goto q
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	V = 1
	if U != 0 {
		f = f + V
		w = w + V
		x = x + -1
		goto p
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 820, 4)))
	if y == 0 {
		goto r
	}
	X = 255
	if u(y) < u(X) {
		goto s
	}
	z = X
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = z
	Y = 564
	g = l0 + Y
	A = l1 + Y
	C = z
u:
	if C == 0 {
		goto v
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		g = g + aa
		A = A + aa
		C = C + -1
		goto u
	}
d:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))) = ac
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 854, 2))) = h(ac)
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	*J(p.Add(a, v(u(l0))+824)) = aW
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 1))))
	*B(p.Add(a, v(u(l0))+832)) = b(aN)
	ad = 860
	ae = l0 + ad
	c = Fn15670(m, d+8, l1+ad)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ae == c {
		goto w
	}
	aP = Fn15676(m, ae, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto x
	}
w:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ah == 0 {
		goto y
	}
	aU = Fn15674(m, ah)
	a = m.M
	Fn9018(m, aU, 20)
	a = m.M
y:
	*I(p.Add(a, v(u(c))+4)) = 0
	ai = *I(p.Add(a, v(u(c))+4))
	if ai == 0 {
		goto z
	}
	aV = Fn15674(m, ai)
	a = m.M
	Fn9018(m, aV, 20)
	a = m.M
z:
	*I(p.Add(a, v(u(c))+4)) = 0
	m.G0 = d + 16
	return
a:
	return
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if az == 0 {
		goto A
	}
	aA = *I(p.Add(a, v(u(l0))+20))
	l = aA
B:
	aD = Fn9478(m, l)
	a = m.M
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if aF != 1 {
		goto C
	}
	G = 0
	*I(p.Add(a, v(u(l0))+72)) = G
	*B(p.Add(a, v(u(l0))+76)) = b(G)
	aG = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, aG)
	a = m.M
C:
	K = 0
	*B(p.Add(a, v(u(l0))+76)) = b(K)
	*I(p.Add(a, v(u(l0))+72)) = K
	*I(p.Add(a, v(u(l0))+64)) = aD
	*I(p.Add(a, v(u(l0))+60)) = l
	L = aE
	goto g
A:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if aC != 0 {
		goto D
	}
	F = 9359917
E:
	l = F
	goto B
D:
	F = aB
	goto E
h:
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = R
	*B(p.Add(a, v(u(l0))+100)) = b(R)
	goto b
i:
	o = n
	goto j
l:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aK)
	goto b
m:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = W
	*B(p.Add(a, v(u(l0))+200)) = b(W)
	goto c
n:
	t = s
	goto o
q:
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aL)
	goto c
r:
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = ab
	*B(p.Add(a, v(u(l0))+564)) = b(ab)
	goto d
s:
	z = y
	goto t
v:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aM)
	goto d
x:
	aR = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if af == 0 {
		goto F
	}
	aS = Fn15674(m, af)
	a = m.M
	Fn9018(m, aS, 20)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+4)) = 0
	ag = *I(p.Add(a, v(u(c))+4))
	if ag == 0 {
		goto G
	}
	aT = Fn15674(m, ag)
	a = m.M
	Fn9018(m, aT, 20)
	a = m.M
G:
	*I(p.Add(a, v(u(c))+4)) = 0
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
}
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, r, K, L, g, h, l, N, O, s, t, n, P, Q, w i
	var x, y, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, e, ae i
	var af, o, ag, ah, ai, aj, d, z, ak, al, am, an, A, C, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, D i
	var aE, aF, aG, aH, aI, aJ, aK, aL, E, aM, aN, aO, aP, aQ, aR, aS i
	var aT, F, aU, aV, aW, q, G i
	var aX, aY, aZ j
	_, _, _ = ar, au, ax
	H = m.G0
	c = H - 48
	m.G0 = c
	r = l0 + 576
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 1))))
	if K == 0 {
		goto h
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 581, 1))) = b(L)
	g = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6936, 4)))
	if h != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
c:
	ab = 0
	*B(p.Add(a, v(u(l0))+176)) = b(ab)
	ac = Fn16602(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		f = 1
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+8))
	Fn27324(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 205, 1))) = b(af)
	o = 1
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 372, 4))) = o
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = Fn27316(m, ah, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		f = o
		goto d
	}
	d = *I(p.Add(a, v(u(e))+4))
	z = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 468, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, d, z, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto k
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = A
	*B(p.Add(a, v(u(d))+177)) = b(A)
	f = o
d:
	az = i(*B(p.Add(a, u(c))))
	if az&1 == 0 {
		goto l
	}
	aA = *I(p.Add(a, v(u(c))+4))
	aB = *I(p.Add(a, v(u(c))+8))
	aC = i(*B(p.Add(a, v(u(c))+2)))
	aD = i(*B(p.Add(a, v(u(c))+1)))
	if aD != 0 {
		goto m
	}
	D = 2
n:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 10214465, 1))))
	Fn20663(m, aA, aB, aC, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto o
	}
l:
	aH = i(*B(p.Add(a, v(u(c))+16)))
	if aH&1 == 0 {
		goto p
	}
	aI = *I(p.Add(a, v(u(c))+20))
	aJ = *I(p.Add(a, v(u(c))+24))
	aK = i(*B(p.Add(a, v(u(c))+18)))
	aL = i(*B(p.Add(a, v(u(c))+17)))
	if aL != 0 {
		goto q
	}
	E = 2
r:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 10214465, 1))))
	Fn20663(m, aI, aJ, aK, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto s
	}
p:
	aP = i(*B(p.Add(a, v(u(c))+32)))
	if aP&1 == 0 {
		q = f
		goto g
	}
	aQ = *I(p.Add(a, v(u(c))+36))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aS = i(*B(p.Add(a, v(u(c))+34)))
	aT = i(*B(p.Add(a, v(u(c))+33)))
	if aT != 0 {
		goto t
	}
	F = 2
u:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 10214465, 1))))
	Fn20663(m, aQ, aR, aS, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto v
	}
	q = f
g:
	m.G0 = c + 48
	return q
e:
	aw = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn10058(m, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
a:
	return 0
w:
	f = ao
	goto d
f:
	at = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn10058(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto e
h:
	U = *I(p.Add(a, v(u(l0))+192))
	V = *I(p.Add(a, v(u(l0))+196))
	W = *I(p.Add(a, v(u(l0))+200))
	X = *I(p.Add(a, v(u(l0))+180))
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = Fn16601(m, r, l1, U, V, W, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	goto g
i:
	G = g + i(k[14])
	l = g + 6936
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if N != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	n = h
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if P != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	y = n
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if R == 0 {
		goto c
	}
	Fn20658(m, c, l, 0, 123816, 128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto c
x:
	Fn20658(m, c+32, l, 1, 0, 128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = t
	*J(p.Add(a, v(u(c))+16)) = 0
	if s == t {
		goto j
	}
	n = s
	goto y
z:
	Fn20658(m, c+16, l, 1, 36300, 128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = x
	*J(p.Add(a, u(c))) = 0
	if w == x {
		goto c
	}
	y = w
	goto A
b:
	aq = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn10058(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto f
k:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = C
	*B(p.Add(a, v(u(d))+177)) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = 1
	ao = Fn16578(m, l0, e, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto w
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = 3
	goto n
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = 3
	goto r
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 3
	goto u
}
func Fn17379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, J, o, q, l, d, A, K, L, N, O, P, Q, R, S i
	var T, U, V, W, C, X, Y, n, Z, aa, ab, ac, D, ad, e, ae i
	var af, ag, r, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, s, aC, aD, t, aE, aF, aG, E i
	var aH, aI, aJ, F, aK, aL, aM, aN, w, aO, aP, aQ, G, aR, g, h i
	var x, aS, aT, y, aU, aV, aW, k, f, aX, aY, aZ, z i
	var a0, a1, a2, a3 j
	_, _ = al, aK
	H = m.G0
	c = H - 32
	m.G0 = c
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if J == 0 {
		goto o
	}
	o = 0
	q = o
	l = o
	d = o
p:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(A)
	*B(p.Add(a, v(u(c))+4)) = b(A)
	*I(p.Add(a, u(c))) = 0
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		e = d
		goto b
	}
	Q = Fn17311(m, K, l, l0+160, O, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		e = d
		goto b
	}
	if Q != 0 {
		goto h
	}
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+q)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))))
	if U == 0 {
		goto q
	}
	g = 0
	h = d
	x = 1
i:
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	aS = i(*B(p.Add(a, v(u(c))+24)))
	if aS != 1 {
		k = g
		f = h
		goto c
	}
	aT = i(*B(p.Add(a, v(u(c))+4)))
	if aT&1 != 0 {
		k = g
		f = h
		goto c
	}
	y = *I(p.Add(a, u(c)))
	if y == 0 {
		k = g
		f = h
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	m.T0[aV].(func(*base.Module, i))(m, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = g
	f = h
c:
	if f == 0 {
		z = k
		goto j
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	m.T0[aY].(func(*base.Module, i))(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	z = k
j:
	m.G0 = c + 32
	return z
h:
	aR = i(*B(p.Add(a, v(u(l0))+105)))
	g = 1
	h = d
	x = aR
	goto i
k:
	aK = Fn28887(m, l1, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, v(u(c))+24)))
	if aM != 1 {
		goto e
	}
	aN = i(*B(p.Add(a, v(u(c))+4)))
	if aN&1 != 0 {
		goto e
	}
	w = *I(p.Add(a, u(c)))
	if w == 0 {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	m.T0[aP].(func(*base.Module, i))(m, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	G = 0
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	z = G
	goto j
o:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(F)
	*I(p.Add(a, u(c))) = 0
	*B(p.Add(a, v(u(c))+4)) = b(F)
	goto k
r:
	aI = 1
	*B(p.Add(a, v(u(c))+24)) = b(aI)
	aJ = 0
	*B(p.Add(a, v(u(c))+4)) = b(aJ)
	*I(p.Add(a, u(c))) = s
	goto k
l:
	aC = i(*B(p.Add(a, v(u(c))+24)))
	if aC != 1 {
		goto f
	}
	aD = i(*B(p.Add(a, v(u(c))+4)))
	if aD&1 != 0 {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	if t == 0 {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	m.T0[aF].(func(*base.Module, i))(m, t)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	E = l + 1
	aH = *I(p.Add(a, v(u(l0))+128))
	if u(E) < u(aH) {
		q = q + 4
		l = E
		d = s
		goto p
	}
	goto r
m:
	s = n
	goto l
s:
	if D != 0 {
		s = D
		goto l
	}
	aB = i(*B(p.Add(a, v(u(l0))+105)))
	g = 1
	h = 0
	x = aB
	goto i
b:
	ae = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if af != 1 {
		goto g
	}
	ag = i(*B(p.Add(a, v(u(c))+4)))
	if ag&1 != 0 {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r == 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	m.T0[ai].(func(*base.Module, i))(m, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	ak = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	if ak == 0 {
		goto t
	}
	m.ExcPending = 1
d:
	ax = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
a:
	return 0
q:
	V = i(*B(p.Add(a, v(u(c))+24)))
	if V != 1 {
		goto v
	}
	W = *I(p.Add(a, u(c)))
	n = W
w:
	Z = 1
	*B(p.Add(a, v(u(c))+4)) = b(Z)
	if n == 0 {
		goto h
	}
	if l != 0 {
		goto x
	}
	if d == 0 {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
v:
	C = Fn28850(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		e = d
		goto b
	}
	Y = 1
	*B(p.Add(a, v(u(c))+24)) = b(Y)
	*I(p.Add(a, u(c))) = C
	n = C
	goto w
x:
	D = Fn28839(m, d, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		e = 0
		goto b
	}
	goto s
t:
	m.G0 = c
	al = Fn9042(m, i(a1))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 664, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto n
	}
	Fn25232(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(av)
	Fn9043(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	k = 1
	f = e
	goto c
n:
	as = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		{
			m.ExcTag = u(as)
			m.ExcVals[0] = v(a2)
			m.ExcPending = 1
		}
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, c, h, z, q, X, A, e, d, Y, r, k, aB, Z, aC, aD i
	var C, aE, aF, aa, aG, ab, aH, aI, ac, aJ, aK, D, aL, f, ad, ae i
	var l, aM, af, aN, aO, E, ag, F, aP, aQ, G, ah, H, ai, s, K i
	var aj, ak, al, am, n, aR, t, w, an, aS, L, aT, ao, N, aU, aV i
	var O, ap, P, aq, x, Q, ar, as, at, au, R, aW, av, aX, aY, aZ i
	var o, a0, aw, a1, a2, T, y, U, ax, V, W, a3, g i
	var ay, az, a4, a5 j
	aA = m.G0
	c = aA - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if z == q {
		A = z
		goto m
	}
	X = z + 1
	*I(p.Add(a, u(h))) = X
	A = X
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, u(c))) = l0
	if A != q {
		goto n
	}
	V = h
	W = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	g = W - a3
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g
b:
	m.G0 = c + 16
	return
n:
	e = h
	d = A
	Y = q
o:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r == 92 {
		goto p
	}
	if r != 34 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d + 1
	k = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Z = *I(p.Add(a, v(u(k))+12))
	if 0 < aB-Z {
		C = Z
		goto r
	}
	Fn17613(m, k, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = *I(p.Add(a, v(u(k))+12))
	C = aD
r:
	*I(p.Add(a, v(u(k))+12)) = C + 1
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aE)
	ay = *J(p.Add(a, v(u(c))+8))
	az = ay + 1
	*J(p.Add(a, v(u(c))+8)) = az
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aF != 0 {
		goto b
	}
	aa = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ab = aG + (base.I32_wrap_i64(ay) ^ -1)
	*I(p.Add(a, v(u(aa))+12)) = ab
	aH = Fn17627(m, l2, ab, az&4294967295+-1, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = 16
	ac = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aJ - aK
	goto b
s:
	*I(p.Add(a, v(u(l0))+24)) = 9
	g = f
	goto a
d:
	y = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if U != ax {
		e = y
		d = U
		Y = ax
		goto o
	}
	V = y
	W = U
	goto f
q:
	if 31 < u(r) {
		goto t
	}
	if r == 0 {
		V = e
		W = d
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 12
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = d - aY
	goto a
p:
	D = d + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = D
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = d - aL
	if D == Y {
		goto g
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 10036528, 1))))
	if ae == 0 {
		goto u
	}
	*I(p.Add(a, u(e))) = d + 2
	l = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	af = *I(p.Add(a, v(u(l))+12))
	if 0 < aM-af {
		E = af
		goto v
	}
	Fn17613(m, l, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = *I(p.Add(a, v(u(l))+12))
	E = aO
v:
	*I(p.Add(a, v(u(l))+12)) = E + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ae)
	a4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = a4 + 1
	goto d
c:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 10
	g = f
	goto a
u:
	if ad != 117 {
		goto g
	}
	*I(p.Add(a, u(e))) = d + 2
	ag = 0
	F = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	G = ag
	ah = ag
w:
	H = aP + G
	if H == aQ {
		goto h
	}
	ai = -48
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if u((s+ai)&255) < 10 {
		K = ai
		goto i
	}
	if 6 <= u((s+-65)&255) {
		goto x
	}
	K = -55
i:
	aj = 1
	*I(p.Add(a, u(F))) = H + aj
	ak = 4
	al = ah<<(uint(ak)%32) + s + K
	am = G + aj
	if am != ak {
		G = am
		ah = al
		goto w
	}
	n = al
y:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aR != 0 {
		goto b
	}
	if n&-2048 != 55296 {
		av = n
		goto j
	}
	if 56319 < u(n) {
		goto s
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w == an {
		goto e
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aS != 92 {
		goto e
	}
	L = w + 1
	*I(p.Add(a, u(t))) = L
	if L == an {
		goto e
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aT == 117 {
		goto z
	}
e:
	*I(p.Add(a, v(u(l0))+24)) = 9
	g = f
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f
	*I(p.Add(a, v(u(l0))+24)) = 8
	n = 0
	goto y
x:
	if 6 <= u((s+-97)&255) {
		goto h
	}
	K = -87
	goto i
j:
	Fn17629(m, c, av)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto d
z:
	*I(p.Add(a, u(t))) = w + 2
	ao = 0
	N = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	O = ao
	ap = ao
A:
	P = aU + O
	if P == aV {
		goto k
	}
	aq = -48
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if u((x+aq)&255) < 10 {
		Q = aq
		goto l
	}
	if 6 <= u((x+-65)&255) {
		goto B
	}
	Q = -55
l:
	ar = 1
	*I(p.Add(a, u(N))) = P + ar
	as = 4
	at = ap<<(uint(as)%32) + x + Q
	au = O + ar
	if au != as {
		O = au
		ap = at
		goto A
	}
	R = at
C:
	aW = *I(p.Add(a, v(u(l0))+24))
	if aW != 0 {
		goto b
	}
	if 4294966271 < u(R+-57344) {
		goto D
	}
	*I(p.Add(a, v(u(l0))+24)) = 9
	g = f
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f
	*I(p.Add(a, v(u(l0))+24)) = 8
	R = 0
	goto C
B:
	if 6 <= u((x+-97)&255) {
		goto k
	}
	Q = -87
	goto l
D:
	av = n<<10 + R + -56613888
	goto j
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d + 1
	aZ = i(*B(p.Add(a, u(d))))
	o = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aw = *I(p.Add(a, v(u(o))+12))
	if 0 < a0-aw {
		T = aw
		goto E
	}
	Fn17613(m, o, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(o))+12))
	T = a2
E:
	*I(p.Add(a, v(u(o))+12)) = T + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(aZ)
	a5 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = a5 + 1
	goto d
}
func Fn20744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, ak, al, am, y, e, an, ao, ap, z, A, aq, ar, as, at i
	var C, au, av, aw, ax, D, E, ay, az, aA, aB, aC, n, F, G, aD i
	var aE, K, aF, aG, L, N, aH, aI, aJ, O, f, aK, P, aL, aM, aN i
	var g, Q, R, aO, aP, o, S, aQ, T, U, q, V, aR, aS, W, aT i
	var X, Y, Z, aU, r, aV, aW, aX, aa, s, aY, aZ, t, ab, k, ac i
	var a0, ad, w, a1, ae, a2, af, ag, a3, a4, ah, a5, ai, a6, a7, d i
	var x, l j
	_, _ = ao, aW
	aj = m.G0
	c = aj - 48
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	al = Fn16390(m, ak, 20000, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		d = 1
		goto b
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = x
	y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 2))) = h(y)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = x
	e = 1
	*I(p.Add(a, v(u(c))+8)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+40)) = an
	ao = Fn20690(m, l1+16, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 384, 4))) = 3
	A = *I(p.Add(a, v(u(l1))+4))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if l&17179869184 == 0 {
		goto d
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6384, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 148, 8))) = 12884901892
d:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1024, 4)))
	as = Fn25567(m, z, ar, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		d = e
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 552, 8))) = l
	*J(p.Add(a, v(u(C))+544)) = l
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	av = Fn10178(m, au, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		d = e
		goto b
	}
	ax = *I(p.Add(a, v(u(l1))+12))
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 384, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if E == D {
		goto e
	}
	ay = Fn10178(m, E, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		d = e
		goto b
	}
e:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if aA == 0 {
		goto f
	}
	aB = Fn20734(m, l1, l0+44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 268, 4))) = F
	*I(p.Add(a, v(u(n))+264)) = F
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if G == 0 {
		goto g
	}
	aD = Fn10068(m, G, l1, l0+60)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		d = e
		goto b
	}
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if K == 0 {
		goto h
	}
	aF = Fn10178(m, K, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		d = e
		goto b
	}
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if L != 0 {
		goto i
	}
	O = 0
j:
	f = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 572, 4))) = O
	aK = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(f))+568)) = aK
	*I(p.Add(a, v(u(f))+384)) = 3
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if P == 0 {
		g = f
		goto k
	}
	aL = Fn10178(m, P, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		d = e
		goto b
	}
	aN = *I(p.Add(a, v(u(l1))+12))
	g = aN
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4))) = 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if Q != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 576, 4))) = 0
	q = g
c:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 384, 4))) = V
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	W = 2
	aT = *I(p.Add(a, v(u(l1))+24))
	X = aT + -1
	Y = 25
	Z = base.I32_div_u_s(X, Y)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(W)%32)+Z<<(uint(W)%32))), 0, 4)))
	r = aU + (X-Z*Y)*40
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = aV
	aW = Fn20695(m, c+12, r+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+24))
	s = aa + -1
	*I(p.Add(a, v(u(l1))+24)) = s
	aY = *I(p.Add(a, v(u(l1))+16))
	aZ = *I(p.Add(a, v(u(l1))+36))
	t = 2
	ab = aY + aZ<<(uint(t)%32)
	k = 25
	ac = base.I32_div_u_s(s, k)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(t)%32))), 0, 4)))
	ad = 40
	w = a0 + (s-ac*k)*ad
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 4)))
	ae = i(u(a1) >> 1)
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = ae
	*I(p.Add(a, v(u(w))+8)) = ae
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(a2)
	af = aa + -2
	ag = base.I32_div_u_s(af, k)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ag<<(uint(t)%32))), 0, 4)))
	a4 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+4)) = a4
	ah = 4
	Fn20745(m, a3+(af-ag*k)*ad+ah, c+ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+20))
	if ai == 0 {
		d = V
		goto b
	}
	a6 = Fn10178(m, ai, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = a6
b:
	m.G0 = c + 48
	return d
a:
	return 0
i:
	N = l0 + 68
	aH = Fn10068(m, L, l1, N)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		d = e
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = aJ
	goto j
l:
	R = l0 + 76
	aO = Fn10068(m, Q, l1, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		d = e
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 576, 4))) = S
	if S == 0 {
		q = o
		goto c
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 1024, 4)))
	U = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 92, 4))) = U
	*B(p.Add(a, v(u(T))+88)) = b(U)
	q = o
	goto c
}
func Fn22162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, h, k, b, l, n, o, q, r, s, t, c, w, x, d, y i
	var z, A, B, C, D, e, E, F, G, f, H, I i
	var K, g, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG j
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	var aX, aY, aZ, a0, a1 j
	L = m.G0
	h = L - 192
	m.G0 = h
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if g < N {
		if g <= K {
			ac = *J(p.Add(a, u(l0)))
			ad = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = ad
			s = 8
			t = l0 + s
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			c = l1 + s
			af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, u(t))) = af
			*J(p.Add(a, u(l1))) = ac
			*J(p.Add(a, u(c))) = ae
			ag = *J(p.Add(a, u(l2)))
			ah = *J(p.Add(a, u(l1)))
			if ah <= ag {
			} else {
				ai = *J(p.Add(a, u(l1)))
				aj = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aj
				ak = *J(p.Add(a, u(c)))
				w = l2 + 8
				al = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				*J(p.Add(a, u(c))) = al
				*J(p.Add(a, u(l2))) = ai
				*J(p.Add(a, u(w))) = ak
			}
		} else {
			Y = *J(p.Add(a, u(l0)))
			Z = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = Z
			o = 8
			q = l0 + o
			aa = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + o
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = ab
			*J(p.Add(a, u(l2))) = Y
			*J(p.Add(a, u(r))) = aa
		}
	} else {
		if g <= K {
		} else {
			O = *J(p.Add(a, u(l1)))
			P = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = P
			k = 8
			b = l1 + k
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			l = l2 + k
			R = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(b))) = R
			*J(p.Add(a, u(l2))) = O
			*J(p.Add(a, u(l))) = Q
			S = *J(p.Add(a, u(l1)))
			T = *J(p.Add(a, u(l0)))
			if T <= S {
			} else {
				U = *J(p.Add(a, u(l0)))
				V = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = V
				n = l0 + 8
				W = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				X = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(n))) = X
				*J(p.Add(a, u(l1))) = U
				*J(p.Add(a, u(b))) = W
			}
		}
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	an = *J(p.Add(a, u(l2)))
	if an <= am {
	} else {
		ao = *J(p.Add(a, u(l2)))
		ap = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = ap
		x = 8
		d = l2 + x
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		y = l3 + x
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		*J(p.Add(a, u(d))) = ar
		*J(p.Add(a, u(l3))) = ao
		*J(p.Add(a, u(y))) = aq
		as = *J(p.Add(a, u(l2)))
		at = *J(p.Add(a, u(l1)))
		if at <= as {
		} else {
			au = *J(p.Add(a, u(l1)))
			av = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = av
			z = l1 + 8
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			ax = *J(p.Add(a, u(d)))
			*J(p.Add(a, u(z))) = ax
			*J(p.Add(a, u(l2))) = au
			*J(p.Add(a, u(d))) = aw
			ay = *J(p.Add(a, u(l1)))
			az = *J(p.Add(a, u(l0)))
			if az <= ay {
			} else {
				aA = *J(p.Add(a, u(l0)))
				aB = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aB
				A = 8
				B = l0 + A
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				C = l1 + A
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				*J(p.Add(a, u(B))) = aD
				*J(p.Add(a, u(l1))) = aA
				*J(p.Add(a, u(C))) = aC
			}
		}
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aF = *J(p.Add(a, u(l3)))
	if aF <= aE {
	} else {
		aG = *J(p.Add(a, u(l3)))
		aH = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = aH
		D = 8
		e = l3 + D
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		E = l4 + D
		aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(e))) = aJ
		*J(p.Add(a, u(l4))) = aG
		*J(p.Add(a, u(E))) = aI
		aK = *J(p.Add(a, u(l3)))
		aL = *J(p.Add(a, u(l2)))
		if aL <= aK {
		} else {
			aM = *J(p.Add(a, u(l2)))
			aN = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = aN
			F = l2 + 8
			aO = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			aP = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(F))) = aP
			*J(p.Add(a, u(l3))) = aM
			*J(p.Add(a, u(e))) = aO
			aQ = *J(p.Add(a, u(l2)))
			aR = *J(p.Add(a, u(l1)))
			if aR <= aQ {
			} else {
				aS = *J(p.Add(a, u(l1)))
				aT = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aT
				G = 8
				f = l1 + G
				aU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				H = l2 + G
				aV = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
				*J(p.Add(a, u(f))) = aV
				*J(p.Add(a, u(l2))) = aS
				*J(p.Add(a, u(H))) = aU
				aW = *J(p.Add(a, u(l1)))
				aX = *J(p.Add(a, u(l0)))
				if aX <= aW {
				} else {
					aY = *J(p.Add(a, u(l0)))
					aZ = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = aZ
					I = l0 + 8
					a0 = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
					a1 = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(I))) = a1
					*J(p.Add(a, u(l1))) = aY
					*J(p.Add(a, u(f))) = a0
				}
			}
		}
	}
	m.G0 = h + 192
	return
}
func Fn22540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, ak, A, U, l, n, al, C, E, am, an, e, V, W, X, ao i
	var ap, F, Y, Z, aq, G, aa, o, q, ab, k, ar, r, s, as, K i
	var L, at, au, t, ac, N, av, w, ad, ae, f, O, P, aw, ax, ay i
	var az, Q, x, aA, aB, af, ag, aC, aD, aE, aF, aG, aH, ah, aI, aJ i
	var ai, aK, R, y, aL, S, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU i
	var aV, aW, z i
	var g, T j
	var aX d
	aj = l1
	ak = m.G0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if A != 0 {
		goto h
	}
	R = 0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	S = *I(p.Add(a, v(u(y))+4))
	if u(aL-S) < 136 {
		goto i
	}
	*I(p.Add(a, v(u(y))+4)) = S + 136
	c = S
j:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = g
	T = 1
	*J(p.Add(a, v(u(c))+32)) = T
	*J(p.Add(a, v(u(c))+24)) = T
	aP = 16
	*H(p.Add(a, u(c))) = h(aP)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = g
	aQ = i(*B(p.Add(a, v(u(c))+2)))
	aR = aQ & 252
	*B(p.Add(a, v(u(c))+2)) = b(aR)
	*J(p.Add(a, v(u(c))+88)) = -4436860832214679552
	*J(p.Add(a, v(u(c))+80)) = g
	*I(p.Add(a, v(u(c))+48)) = 0
	*J(p.Add(a, v(u(c))+40)) = g
	*J(p.Add(a, v(u(c))+16)) = -4616189618054758400
	*J(p.Add(a, v(u(c))+4)) = g
	aS = 255
	*B(p.Add(a, v(u(c))+3)) = b(aS)
	*J(p.Add(a, v(u(c))+72)) = g
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(c))+64)) = aX
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	*D(p.Add(a, v(u(c))+56)) = base.F64_convert_i32_u(aT)
	aU = *I(p.Add(a, v(u(l2))+32))
	*I(p.Add(a, v(u(c))+100)) = aU
	aV = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+96)) = aV
	*I(p.Add(a, v(u(l2))+12)) = R
	aW = *I(p.Add(a, v(u(l2))+20))
	*B(p.Add(a, v(u(c))+108)) = b(aj)
	*I(p.Add(a, v(u(c))+104)) = aW
	*I(p.Add(a, v(u(c))+112)) = l2
	z = c
a:
	return z
h:
	U = 0
	l = A * 12
	if u(l) < u(A) {
		z = U
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	C = *I(p.Add(a, v(u(n))+4))
	E = (l + 7) & -8
	if u(al-C) < u(E) {
		goto k
	}
	*I(p.Add(a, v(u(n))+4)) = C + E
	e = C
l:
	if e == 0 {
		z = U
		goto a
	}
	V = 0
	if l == V {
		goto m
	}
	base.MemoryFill(m, e, i(0), l)
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	if ao == 0 {
		Z = V
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	F = X
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if Y != ap {
		F = Y
		goto o
	}
	Z = F
n:
	aq = *I(p.Add(a, v(u(l2))+8))
	if aq == 0 {
		R = e
		goto d
	}
	G = Z
	aa = W
	o = 0
p:
	q = e + o*12
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = ab
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	r = k << 2
	if u(r) < u(k) {
		N = ab
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	K = *I(p.Add(a, v(u(s))+4))
	L = (r + 7) & -8
	if u(as-K) < u(L) {
		goto q
	}
	*I(p.Add(a, v(u(s))+4)) = K + L
	t = K
r:
	ac = 0
	if t == ac {
		N = ac
		goto e
	}
	if k == 0 {
		goto f
	}
	if r == 0 {
		goto f
	}
	base.MemoryFill(m, t, i(0), r)
f:
	N = t
e:
	*I(p.Add(a, v(u(q))+4)) = k
	*I(p.Add(a, u(q))) = N
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	w = G
s:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if ad != av {
		w = ad
		goto s
	}
	ae = 0
	f = w
	O = k + -1
	P = ae
t:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 1))))
	ax = *I(p.Add(a, v(u(l0))+16))
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(az+o*24)), 14, 2))))
	x = Fn11118(m, ax, Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, u(q)))
	if aw != 0 {
		goto u
	}
	af = O
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(aB+af<<2)), 0, 4))) = x
	if x == 0 {
		z = ae
		goto a
	}
	ag = *I(p.Add(a, v(u(f))+12))
	aC = *I(p.Add(a, v(u(f))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	if aD == 0 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aE == 0 {
		goto c
	}
	aF = *I(p.Add(a, v(u(f))+16))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if aG == 0 {
		goto c
	}
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aH)
g:
	ah = *I(p.Add(a, v(u(f))+28))
	if ah != 0 {
		f = ah
		O = O + -1
		P = P + 1
		goto t
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	ai = o + 1
	aK = *I(p.Add(a, v(u(l2))+8))
	if u(ai) < u(aK) {
		G = aJ
		aa = ar
		o = ai
		goto p
	}
	R = e
	goto d
k:
	am = Fn52150(m, n, E)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		e = am
		goto l
	}
b:
	return 0
q:
	at = Fn52150(m, s, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = at
	goto r
u:
	af = P
	goto v
c:
	if Q == 0 {
		goto g
	}
	base.MemoryCopy(m, x, ag, Q)
	goto g
i:
	aM = Fn52150(m, y, 136)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		c = aM
		goto j
	}
	m.ExcPending = 0
	m.G0 = ak
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, ai, g, aj, ak, s, al, G, am, H, an, ao, e, c, K, ap i
	var h, aq, L, N, k, o, ar, C, t, as, at, w, au, O, av, P i
	var aw, x, ax, Q, ay, R, az, aA, aB, T, q, d, aC, y, U, aD i
	var aE, aF, V, W, X, aG, aH, aI, Y, aJ, aK, l, aL, n, z, Z i
	var aa, D, aM, ab, A, ac, aN, E, aO, ad, aP, ae, af i
	var aQ, aR j
	var ag, ah f
	_, _, _ = al, au, ax
	r = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 1
	*J(p.Add(a, u(g))) = 4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	al = base.B2i32(s < r)
	if s < r {
		goto i
	}
	G = l2
j:
	am = *I(p.Add(a, v(u(l2))+4))
	if s < r {
		goto k
	}
	H = s
l:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[an].(func(*base.Module, i, i, i, i, i))(m, aj, G, H, g+8, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(g))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	if c != 0 {
		goto m
	}
	q = r
b:
	d = Fn52206(m, 24, 1040)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	y = 0
	*I(p.Add(a, u(d))) = y
	U = l3 + 8
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = aD
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aQ
	*J(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(U))) = y
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = aE
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aF = *I(p.Add(a, v(u(l1))+20))
	ah = base.F32_convert_i32_u(aF + 1)
	if c == y {
		goto o
	}
	if base.F32_lt(base.F32_mul(ag, base.F32_convert_i32_u(c)), ah) == 0 {
		n = c
		z = q
		goto c
	}
o:
	V = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	W = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ah, ag)))
	if u(W) < u(V) {
		goto p
	}
	X = W
q:
	Fn23195(m, l1, X)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto r
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto s
	}
	n = l
	z = (l + -1) & e
c:
	Z = *I(p.Add(a, u(l1)))
	aa = Z + z<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if D != 0 {
		goto t
	}
	aM = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = aM
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(aa))) = l1 + 12
	ab = *I(p.Add(a, u(d)))
	if ab == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ac = n + -1
	if n&ac != 0 {
		goto u
	}
	E = A & ac
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+E<<2)), 0, 4))) = d
d:
	ad = 1
	aP = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aP + ad
	ae = d
	af = ad
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(af)
	*I(p.Add(a, u(l0))) = ae
	m.G0 = g + 16
	return
i:
	G = ak
	goto j
k:
	H = am
	goto l
a:
	return
m:
	K = base.I32_popcnt(c)
	if 1 < u(K) {
		goto w
	}
	h = (c + -1) & e
f:
	aq = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aq+h<<2)), 0, 4)))
	if L == 0 {
		q = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		q = h
		goto b
	}
	k = N
x:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if o == e {
		goto y
	}
	if 1 < u(K) {
		goto z
	}
	C = o & (c + -1)
g:
	if C == h {
		goto h
	}
	q = h
	goto b
w:
	if u(e) < u(c) {
		h = e
		goto f
	}
	ap = base.I32_rem_u_s(e, c)
	h = ap
	goto f
A:
	q = h
	goto b
h:
	T = *I(p.Add(a, u(k)))
	if T != 0 {
		k = T
		goto x
	}
	goto A
y:
	t = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	au = base.B2i32(w < t)
	if w < t {
		goto B
	}
	O = k + 8
C:
	av = *I(p.Add(a, v(u(k))+12))
	if w < t {
		goto D
	}
	P = w
E:
	aw = *I(p.Add(a, u(l2)))
	x = i(*S(p.Add(a, v(u(l2))+11)))
	ax = base.B2i32(x < 0)
	if x < 0 {
		goto F
	}
	Q = l2
G:
	ay = *I(p.Add(a, v(u(l2))+4))
	if x < 0 {
		goto H
	}
	R = x
I:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, as, O, P, Q, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		ae = k
		af = t
		goto v
	}
	goto h
z:
	if u(o) < u(c) {
		C = o
		goto g
	}
	ar = base.I32_rem_u_s(o, c)
	C = ar
	goto g
B:
	O = at
	goto C
D:
	P = av
	goto E
F:
	Q = aw
	goto G
H:
	R = ay
	goto I
n:
	Y = Fn9036(m, 4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 9706628
	Fn9040(m, Y, 9706744, 3542)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aH = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn23193(m, d+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
p:
	X = V
	goto q
s:
	if !(u(l) <= u(e)) {
		n = l
		z = e
		goto c
	}
	aL = base.I32_rem_u_s(e, l)
	n = l
	z = aL
	goto c
t:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(d))) = aO
	*I(p.Add(a, u(D))) = d
	goto d
u:
	if u(A) < u(n) {
		E = A
		goto e
	}
	aN = base.I32_rem_u_s(A, n)
	E = aN
	goto e
}
func Fn23953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, Q, c, q, R, T, U, e, V, W, X, Y, Z, aa, d, r i
	var ab, ac, ad, ae, s, t, af, ag, ah, ai, g, aj, ak, al, am, an i
	var ao, ap, aq, w, x, ar, as, at, au, y, z, av, A, k, C, aw i
	var ax, ay, D, E, az, F, l, G, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, H, aK, K, n, L, f, N, aL, aM, aN, O, P, h i
	var aO, aP, aQ j
	o = 0
	Q = m.G0
	c = Q - 80
	m.G0 = c
	if l4&4096 != 0 {
		h = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if R != 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1048, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 139, 1))))
	if U&24 != 0 {
		h = o
		goto d
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	e = Fn23956(m, c+40, 10, c+72, c+71, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+1024))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	switch X + -1 {
	case 0, 2:
		goto k
	default:
	}
l:
	d = l1
m:
	if d == 0 {
		goto g
	}
	if d == l2 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	if r == 7 {
		goto a
	}
	if 5 < r {
		goto n
	}
	ab = *I(p.Add(a, v(u(d))+572))
	if ab != 2 {
		goto a
	}
n:
	ac = *I(p.Add(a, v(u(d))+536))
	switch ac {
	case 0:
		goto o
	case 1:
		goto a
	default:
	}
c:
	ag = i(*B(p.Add(a, v(u(d))+608)))
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(d))+28))
	if ah == 0 {
		goto h
	}
	ai = *I(p.Add(a, v(u(d))+24))
	g = Fn9646(m, c, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	Fn22158(m, c+72, e, g, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aA {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aC = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
h:
	aD = *I(p.Add(a, v(u(d))+572))
	if aD == 2 {
		goto a
	}
	aE = *I(p.Add(a, v(u(d))+12))
	aF = *I(p.Add(a, v(u(d))+16))
	aG = Fn46389(m, l0, aE, aF, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto e
	}
a:
	aI = *I(p.Add(a, v(u(d))+4))
	d = aI
	goto m
d:
	m.G0 = c + 80
	return h
f:
	return 0
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if L == 0 {
		goto q
	}
	f = L
r:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	if -1 < aL {
		goto s
	}
	aM = *I(p.Add(a, v(u(f))+8))
	aN = *I(p.Add(a, v(u(f))+16))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
s:
	Fn9058(m, f)
	a = m.M
	if N != 0 {
		f = N
		goto r
	}
q:
	O = *I(p.Add(a, u(e)))
	P = 0
	*I(p.Add(a, u(e))) = P
	if O == P {
		h = n
		goto d
	}
	Fn9058(m, O)
	a = m.M
	h = n
	goto d
e:
	n = 1
	goto i
b:
	aJ = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn23958(m, e, aK)
	a = m.M
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = H
	if K == H {
		goto t
	}
	Fn9058(m, K)
	a = m.M
t:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto f
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6456, 4)))
	Z = Fn22157(m, Y, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto e
	}
	goto l
g:
	ap = *I(p.Add(a, v(u(l0))+1024))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if aq != 37 {
		goto u
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	*J(p.Add(a, v(u(c))+12)) = 35184372097024
	x = 18399584
	*I(p.Add(a, v(u(c))+8)) = x
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(c))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 4192
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17901712, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ar
	as = Fn23146(m, l0, e, l3, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto v
	}
	D = *I(p.Add(a, u(c)))
	if D == 0 {
		goto w
	}
	E = 0
	*I(p.Add(a, u(c))) = E
	az = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = az
	*I(p.Add(a, v(u(c))+24)) = E
	F = 18399584
	*I(p.Add(a, v(u(c))+8)) = F
	*I(p.Add(a, v(u(c))+4)) = F
	l = D
x:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	if G != 0 {
		l = G
		goto x
	}
w:
	if as != 0 {
		goto e
	}
y:
	n = 0
	goto i
o:
	ad = *I(p.Add(a, v(u(d))+172))
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(d))+156))
	if ae != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(d))+100))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 332, 4)))
	if af != 0 {
		goto a
	}
	goto c
p:
	al = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < am {
		goto z
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ao = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
u:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = Fn23146(m, l0, e, l3, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto e
	}
	goto y
v:
	au = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if y == 0 {
		goto A
	}
	z = 0
	*I(p.Add(a, u(c))) = z
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+12)) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	A = 18399584
	*I(p.Add(a, v(u(c))+8)) = A
	*I(p.Add(a, v(u(c))+4)) = A
	k = y
B:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, k)
	a = m.M
	if C != 0 {
		k = C
		goto B
	}
A:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
}
func Fn25278(m *base.Module, l0 int32) int64 {
	a := m.M
	var K, c, L, N, g, O, h, P, Q, k, R, S, l, T, U, n i
	var V, W, X, Y, Z, o, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var q, r, ak, d, s, al, t, w, x, y, am, e, z, an, A, C i
	var D, E, ao, f, F, ap, G, H, aq, ar i
	var as, at, au j
	K = m.G0
	c = K - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*I(p.Add(a, v(u(c))+4)) = c + 8
	switch L + -13 {
	case 0:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
		if r == 0 {
		} else {
			ak = *I(p.Add(a, v(u(q))+4))
			d = ak
			s = r << 2
			for {
				al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				t = 4
				Fn25313(m, al, c+t)
				a = m.M
				w = s + -4
				if w != 0 {
					d = d + t
					s = w
					continue
				}
				break
				break
			}
		}
	case 1:
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
		if y == 0 {
		} else {
			am = *I(p.Add(a, v(u(x))+4))
			e = am
			z = y << 2
			for {
				an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				A = 4
				Fn25313(m, an, c+A)
				a = m.M
				C = z + -4
				if C != 0 {
					e = e + A
					z = C
					continue
				}
				break
				break
			}
		}
	case 2:
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
		if E == 0 {
		} else {
			ao = *I(p.Add(a, v(u(D))+4))
			f = ao
			F = E << 2
			for {
				ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				G = 4
				Fn25313(m, ap, c+G)
				a = m.M
				H = F + -4
				if H != 0 {
					f = f + G
					F = H
					continue
				}
				break
				break
			}
		}
	default:
	case 8:
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
		*I(p.Add(a, v(u(c))+20)) = c + 24
		N = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(N)
		*I(p.Add(a, v(u(c))+40)) = c + 47
		*I(p.Add(a, v(u(c))+36)) = c + 20
		Fn13914(m, l0, c+36)
		a = m.M
		g = *I(p.Add(a, v(u(c))+4))
		as = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		at = *J(p.Add(a, v(u(c))+24))
		*J(p.Add(a, u(g))) = as | at
	case 12:
		O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		h = c + 4
		Fn25313(m, O, h)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		Fn25313(m, P, h)
		a = m.M
	case 13:
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		k = c + 4
		Fn25313(m, Q, k)
		a = m.M
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		Fn25313(m, R, k)
		a = m.M
	case 14:
		S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		l = c + 4
		Fn25313(m, S, l)
		a = m.M
		T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		Fn25313(m, T, l)
		a = m.M
	case 15:
		U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		n = c + 4
		Fn25313(m, U, n)
		a = m.M
		V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		Fn25313(m, V, n)
		a = m.M
	case 16:
		W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, W, c+4)
		a = m.M
	case 17:
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, X, c+4)
		a = m.M
	case 18:
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, Y, c+4)
		a = m.M
	case 19:
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		o = c + 4
		Fn25313(m, Z, o)
		a = m.M
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
		Fn25313(m, aa, o)
		a = m.M
	case 20:
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ab, c+4)
		a = m.M
	case 22:
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ac, c+4)
		a = m.M
	case 23:
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ad, c+4)
		a = m.M
	case 25:
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ae, c+4)
		a = m.M
	case 26:
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, af, c+4)
		a = m.M
	case 27:
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ag, c+4)
		a = m.M
	case 28:
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ah, c+4)
		a = m.M
	case 29:
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		Fn25313(m, ai, c+4)
		a = m.M
	case 30:
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, aj, c+4)
		a = m.M
	case 31:
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, aq, c+4)
		a = m.M
	case 32:
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		Fn25313(m, ar, c+4)
		a = m.M
	}
	au = *J(p.Add(a, v(u(c))+8))
	m.G0 = c + 48
	return au
}
func Fn25345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, d, V, W, k, X, t, Y, Z, aa, ab, ac, q, ad, ae, af i
	var e, ag, w, x, y, z, l, A, C, D, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var c, aD, n, aE, E, aF, r, aG, F, aH, G, aI, K, aJ, aK, aL i
	var aM, L, aN, aO, aP, aQ, aR, aS, aT, aU, f, N, aV, aW, O, aX i
	var aY, aZ, a0, a1, a2, P, a3, o i
	var s, a4, Q, R, a5, g, S, a6 j
	_ = aL
	T = m.G0
	d = T - 32
	m.G0 = d
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 103, 1))))
	if X != 0 {
		q = k
		goto h
	}
	t = l0 + 8
	Y = *I(p.Add(a, u(k)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, k, l1, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		o = 1
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	q = ac
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 132, 4)))
	s = m.T0[ae].(func(*base.Module, i) j)(m, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if s < 1 {
		goto f
	}
	a4 = j(*U(p.Add(a, v(u(l2))+44)))
	if v(a4) < v(s) {
		goto f
	}
	e = W
	Q = s
i:
	if e != 0 {
		goto j
	}
	w = 0
k:
	R = Q + -1
	if R != 0 {
		e = w
		Q = R
		goto i
	}
	x = e + 224
	y = V
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = 0
	C = base.B2i32(l != A)
	if l == A {
		o = C
		goto d
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(D)
	*I(p.Add(a, v(u(d))+24)) = D
	*I(p.Add(a, v(u(d))+20)) = 15060140
	*J(p.Add(a, v(u(d))+12)) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	switch ah {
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
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	default:
	}
e:
	o = 1
d:
	m.G0 = d + 32
	return o
c:
	return 0
f:
	P = 0
	Fn52178(m, 1758, P, P)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	goto e
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	w = ag
	goto k
g:
	N = *I(p.Add(a, v(u(l))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 604, 4)))
	O = m.T0[aW].(func(*base.Module, i) i)(m, N)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i, i) i)(m, O, l1, aY, d+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 == 0 {
		y = z
		goto l
	}
	o = C
	goto d
b:
	*I(p.Add(a, v(u(d))+8)) = f
	if f == 0 {
		goto e
	}
	goto g
a:
	aS = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if aT != 1 {
		goto z
	}
	aU = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aU)
	a = m.M
z:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
m:
	aQ = Fn25346(m, l1, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = aQ
	goto b
y:
	aK = Fn9478(m, x)
	a = m.M
	aL = Fn28761(m, d+12, x, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	L = Fn25346(m, l1, d+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = i(*B(p.Add(a, v(u(d))+28)))
	if aO != 1 {
		f = L
		goto b
	}
	aP = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, aP)
	a = m.M
	f = L
	goto b
x:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 128, aC, 9685386)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	a5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4))))
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = g
	aE = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	E = 15060140
	*I(p.Add(a, v(u(c))+44)) = E
	*B(p.Add(a, v(u(c))+40)) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	aF = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aF)
	*H(p.Add(a, v(u(c))+96)) = h(n)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	r = 1
	*B(p.Add(a, v(u(c))+76)) = b(r)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(r)
	*J(p.Add(a, v(u(c))+56)) = g
	aG = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aG&4096 != 0 {
		goto A
	}
	F = 3
B:
	*I(p.Add(a, v(u(c))+52)) = F
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = S
	aH = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = aI
	*I(p.Add(a, v(u(G))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = a5
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, v(u(c))+112)) = 0
	K = 1
	*B(p.Add(a, v(u(c))+107)) = b(K)
	aJ = 8
	*B(p.Add(a, v(u(c))+98)) = b(aJ)
	*B(p.Add(a, v(u(c))+103)) = b(K)
	*I(p.Add(a, v(u(c))+80)) = 10
	*I(p.Add(a, u(c))) = 9928940
	*I(p.Add(a, v(u(d))+8)) = c
	goto g
w:
	aA = Fn25346(m, l1, e+200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	goto b
v:
	ay = Fn25346(m, l1, e+180)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = ay
	goto b
u:
	aw = Fn25346(m, l1, e+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = aw
	goto b
t:
	au = Fn25346(m, l1, e+140)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	goto b
s:
	as = Fn25346(m, l1, e+120)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	goto b
r:
	aq = Fn25346(m, l1, e+100)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = aq
	goto b
q:
	ao = Fn25346(m, l1, e+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = ao
	goto b
p:
	am = Fn25346(m, l1, e+60)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = am
	goto b
o:
	ak = Fn25346(m, l1, e+40)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto b
n:
	ai = Fn25346(m, l1, e+20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
	goto b
A:
	F = r
	goto B
}
func Fn25687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, c, d, w, Q, R, l, S, x, n, at, T, au, U, av, aw i
	var y, ax, ay, az, V, W, e, z, A, C, X, Y, o, Z, D, aA i
	var aa, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, E, aO i
	var aP, q, aQ, aR, aS, ab, aT, aU, aV, aW, aX, aY, aZ, ac, a0, ad i
	var a1, a2, a3, a4, r, a5, a6, ae, a7, F, a8, a9, af, ag, ba, bb i
	var ah, bc, bd, be, bf, s, h, g, G, bg, ai, bh, bi, bj, K, t i
	var bk, bl, aj, ak, bm, bn, al, L, N, O, am, an, ao, ap, aq, P i
	var bo, bp, bq, br, bs, k, ar, f i
	var bt j
	as = m.G0
	c = as - 1056
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = 4096
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 8))) = 0
	*I(p.Add(a, v(u(c))+528)) = c + 544
	d = c + 528
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Q = 7
	R = w + Q
	l = i(-2) << (uint(R&Q) % 32)
	S = *I(p.Add(a, u(d)))
	if w != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
l:
	*I(p.Add(a, v(u(d))+8)) = 0
	*B(p.Add(a, v(u(d))+11)) = b(l)
e:
	n = 0
	at = *I(p.Add(a, v(u(c))+532))
	T = i(u(at+31)>>3) & 536870908
	if T == n {
		goto m
	}
	au = *I(p.Add(a, v(u(c))+528))
	base.MemoryFill(m, au, i(0), T)
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 448, 8)))
	if 1 < v(bt) {
		f = n
		goto b
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 385, 1))))
	if av != 0 {
		f = n
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 472, 4)))
	if aw != 0 {
		f = n
		goto b
	}
	y = 0
	ax = *I(p.Add(a, v(u(l0))+224))
	ay = Fn26750(m, l0, ax, 1, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		f = y
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+264))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if W == 0 {
		f = y
		goto b
	}
	e = W
	z = 0
	A = V
n:
	*I(p.Add(a, v(u(c))+4)) = 4096
	*I(p.Add(a, u(c))) = c + 16
	*J(p.Add(a, v(u(c))+8)) = 0
	C = *I(p.Add(a, v(u(c))+4))
	X = 7
	Y = C + X
	o = i(-2) << (uint(Y&X) % 32)
	Z = *I(p.Add(a, u(c)))
	if C != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+12)) = Z
p:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(o)
f:
	aA = *I(p.Add(a, v(u(c))+4))
	aa = i(u(aA+31)>>3) & 536870908
	if aa == 0 {
		goto q
	}
	aB = *I(p.Add(a, u(c)))
	base.MemoryFill(m, aB, i(0), aa)
q:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 732, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	switch aE + -1 {
	case 0:
		goto g
	default:
	case 2, 4:
		goto r
	case 5, 6:
		k = z
		goto c
	}
d:
	f = 0
b:
	m.G0 = c + 1056
	return f & 1
k:
	x = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S + i(u(w+31)>>(uint(x)%32))&536870908 + -4
	switch i(u(R)>>(uint(x)%32)) & x {
	default:
		goto l
	case 1:
		goto s
	case 2:
		goto t
	case 3:
	}
	*I(p.Add(a, v(u(d))+8)) = -16777216
	*B(p.Add(a, v(u(d))+10)) = b(l)
	goto e
t:
	*I(p.Add(a, v(u(d))+8)) = -256
	*B(p.Add(a, v(u(d))+9)) = b(l)
	goto e
s:
	*I(p.Add(a, v(u(d))+8)) = -1
	*B(p.Add(a, v(u(d))+8)) = b(l)
	goto e
a:
	return 0
u:
	f = k
	goto b
o:
	D = 3
	*I(p.Add(a, v(u(c))+12)) = Z + i(u(C+31)>>(uint(D)%32))&536870908 + -4
	switch i(u(Y)>>(uint(D)%32)) & D {
	default:
		goto p
	case 1:
		goto v
	case 2:
		goto w
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(o)
	goto f
w:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(o)
	goto f
v:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(o)
	goto f
c:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ar != 0 {
		e = ar
		z = k
		A = A + 4
		goto n
	}
	goto u
g:
	aK = *I(p.Add(a, u(e)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 668, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		s = z
		goto x
	}
	E = 0
y:
	aO = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 676, 4)))
	q = m.T0[aP].(func(*base.Module, i, i) i)(m, e, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 280, 4)))
	ab = m.T0[aS].(func(*base.Module, i) i)(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 116, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, ab)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 1 {
		goto d
	}
	aY = *I(p.Add(a, u(q)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 280, 4)))
	ac = m.T0[aZ].(func(*base.Module, i) i)(m, q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ad != a1 {
		r = ad
		goto z
	}
	a2 = Fn13036(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto h
	}
	a4 = *I(p.Add(a, v(u(l1))+8))
	r = a4
z:
	*I(p.Add(a, v(u(l1))+8)) = r + 1
	a5 = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ae = 2
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+a6<<(uint(ae)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+r&255<<(uint(ae)%32))), 0, 4))) = ac
h:
	F = 1
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 156, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 104, 2))))
	ag = a8 + i(u(af)>>3)
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bb = i(j(ba) | j(F<<(uint(af&7)%32)))
	*B(p.Add(a, u(ag))) = b(bb)
	ah = E + F
	bc = *I(p.Add(a, u(e)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 668, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if u(ah) < u(be) {
		E = ah
		goto y
	}
	s = F
x:
	h = *I(p.Add(a, v(u(c))+528))
	g = *I(p.Add(a, v(u(c))+540))
	if u(g) <= u(h) {
		goto A
	}
	G = h
B:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if bg != 0 {
		goto i
	}
	ai = G + 4
	if u(ai) < u(g) {
		G = ai
		goto B
	}
A:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bi = *I(p.Add(a, v(u(c))+536))
	if bh&(bi^-1) != 0 {
		goto i
	}
	if u(g) < u(h) {
		k = s
		goto c
	}
	bj = *I(p.Add(a, u(c)))
	K = bj
	t = h
C:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(t))) = bk | bl
	aj = 4
	ak = t + aj
	if u(ak) <= u(g) {
		K = K + aj
		t = ak
		goto C
	}
	k = s
	goto c
r:
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 668, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 1 {
		goto d
	}
	goto g
i:
	bm = *I(p.Add(a, u(c)))
	bn = *I(p.Add(a, v(u(c))+532))
	al = i(u(bn+31)>>3)&536870908 + -4
	L = 0
	if al == L {
		P = L
		goto j
	}
	N = h
	O = bm
	am = al
D:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if an != ao {
		goto E
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		N = N + ap
		O = O + ap
		am = aq
		goto D
	}
	P = L
j:
	if P != 0 {
		goto d
	}
	bo = *I(p.Add(a, v(u(c))+536))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bq = *I(p.Add(a, v(u(c))+8))
	br = *I(p.Add(a, v(u(c))+12))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	if bo|bp == bq|bs {
		k = s
		goto c
	}
	goto d
E:
	P = an - ao
	goto j
}
func Fn25860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, f, k, ad, n, G, ae, af, ag, c, ah, K, ai, aj, L, N i
	var ak, s, al, am, an, ao, l, ap, aq, ar, e, as, o, at, au, O i
	var t, av, aw, P, ax, ay, az, aA, aB, aC, Q i
	var q, w, R, x, aD, aE, aF, aG, y, z, S, A, aH, aI j
	var r, T, U, V, C, g, aJ, E, W, X, Y, aK, Z, aa, ab, aL d
	var F, aM, aN, aO, aP, aQ, aR, aS, aT d
	ac = m.G0
	f = ac - 16
	m.G0 = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = *I(p.Add(a, v(u(k))+4))
	G = ad - n
	if l3 != 0 {
		goto d
	}
	if u(G) < 136 {
		goto e
	}
	*I(p.Add(a, v(u(k))+4)) = n + 136
	c = n
f:
	if c != 0 {
		goto g
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	N = ah & -3
h:
	ak = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ak)
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = s
	*H(p.Add(a, v(u(c))+120)) = h(s)
	*J(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, v(u(c))+104)) = 1
	*I(p.Add(a, v(u(c))+96)) = l1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = am
	an = i(*B(p.Add(a, v(u(l1))+2)))
	ao = an&2 | N
	*B(p.Add(a, v(u(c))+2)) = b(ao)
	l = *I(p.Add(a, v(u(c))+96))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	if base.F64_ge(r, d(0)) == s {
		C = d(-1)
		goto b
	}
	aD = *J(p.Add(a, v(u(c))+112))
	T = base.F64_convert_i64_u(aD)
	if base.F64_le(r, T) != 0 {
		C = d(0)
		goto b
	}
	aE = *J(p.Add(a, v(u(c))+104))
	U = base.F64_convert_i64_u(aE)
	if base.F64_gt(r, U) != 0 {
		goto i
	}
	V = r
j:
	C = base.F64_sub(V, T)
b:
	*D(p.Add(a, v(u(c))+56)) = C
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	if base.F64_lt(g, d(0)) == 0 {
		goto k
	}
	aJ = *D(p.Add(a, v(u(l))+64))
	*D(p.Add(a, v(u(c))+64)) = aJ
	F = d(-1e+12)
c:
	*D(p.Add(a, v(u(c))+72)) = F
	Q = c
l:
	m.G0 = f + 16
	return Q
d:
	if u(G) < 136 {
		goto m
	}
	*I(p.Add(a, v(u(k))+4)) = n + 136
	e = n
n:
	if e != 0 {
		goto o
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	t = as & -3
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = l3
	*I(p.Add(a, v(u(e))+100)) = l2
	*I(p.Add(a, v(u(e))+96)) = l1
	av = 40
	*B(p.Add(a, u(e))) = b(av)
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	P = 2
	ax = aw&P | t
	*B(p.Add(a, v(u(e))+2)) = b(ax)
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*D(p.Add(a, v(u(e))+56)) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*D(p.Add(a, v(u(e))+64)) = aN
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, v(u(e))+72)) = aO
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*D(p.Add(a, v(u(e))+80)) = aP
	aH = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(e))+40)) = aH
	ay = i(*B(p.Add(a, v(u(l1))+1)))
	*B(p.Add(a, v(u(e))+1)) = b(ay)
	az = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = az
	aA = i(*B(p.Add(a, v(u(l1))+2)))
	aB = aA&P | t
	*B(p.Add(a, v(u(e))+2)) = b(aB)
	aQ = *D(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l3
	*I(p.Add(a, v(u(f))+8)) = l2
	aI = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(f))) = aI
	aR = Fn18663(m, l0, aQ, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*D(p.Add(a, v(u(e))+56)) = aR
	aS = *D(p.Add(a, v(u(l1))+56))
	aT = *D(p.Add(a, v(u(e))+64))
	*D(p.Add(a, v(u(e))+64)) = base.F64_add(base.F64_mul(aS, d(0.1)), aT)
	Q = e
	goto l
e:
	ae = Fn52150(m, k, 136)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		c = ae
		goto f
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(K)
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = q
	w = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = w
	*J(p.Add(a, v(u(c))+80)) = q
	*J(p.Add(a, v(u(c))+72)) = w
	*J(p.Add(a, v(u(c))+64)) = w
	R = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = R
	*I(p.Add(a, v(u(c))+48)) = K
	*J(p.Add(a, v(u(c))+40)) = q
	x = 1
	*J(p.Add(a, v(u(c))+32)) = x
	*J(p.Add(a, v(u(c))+24)) = x
	*J(p.Add(a, v(u(c))+16)) = R
	*J(p.Add(a, v(u(c))+4)) = q
	ai = 255
	*B(p.Add(a, v(u(c))+3)) = b(ai)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = q
	aj = i(*B(p.Add(a, v(u(c))+2)))
	L = aj & -4
	*B(p.Add(a, v(u(c))+2)) = b(L)
	N = L
	goto h
i:
	V = U
	goto j
k:
	E = *D(p.Add(a, v(u(l))+56))
	if base.F64_lt(E, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = g
		F = g
		goto c
	}
	aF = *J(p.Add(a, v(u(c))+104))
	W = base.F64_div(base.F64_convert_i64_u(aF), E)
	X = d(1)
	if base.F64_lt(W, X) != 0 {
		goto q
	}
	Y = X
r:
	aK = *D(p.Add(a, v(u(l))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(Y, base.F64_sub(aK, g)), g)
	aG = *J(p.Add(a, v(u(c))+112))
	Z = base.F64_div(base.F64_convert_i64_u(aG), E)
	aa = d(1)
	if base.F64_lt(Z, aa) != 0 {
		goto s
	}
	ab = aa
t:
	aL = *D(p.Add(a, v(u(l))+64))
	F = base.F64_add(base.F64_mul(ab, base.F64_sub(aL, g)), g)
	goto c
q:
	Y = W
	goto r
s:
	ab = Z
	goto t
m:
	ap = Fn52150(m, k, 136)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		e = ap
		goto n
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = o
	y = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = y
	z = 0
	*J(p.Add(a, v(u(e))+80)) = z
	*J(p.Add(a, v(u(e))+72)) = y
	*J(p.Add(a, v(u(e))+64)) = y
	S = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = S
	*I(p.Add(a, v(u(e))+48)) = o
	*J(p.Add(a, v(u(e))+40)) = z
	A = 1
	*J(p.Add(a, v(u(e))+32)) = A
	*J(p.Add(a, v(u(e))+24)) = A
	*J(p.Add(a, v(u(e))+16)) = S
	*J(p.Add(a, v(u(e))+4)) = z
	at = 255
	*B(p.Add(a, v(u(e))+3)) = b(at)
	*I(p.Add(a, v(u(e))+104)) = o
	*H(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 2))) = h(o)
	au = i(*B(p.Add(a, v(u(e))+2)))
	O = au & -4
	*B(p.Add(a, v(u(e))+2)) = b(O)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = A
	t = O
	goto p
}
func Fn26172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, d, F, G, H, K, L, g, N, l, w, O, P, Q, R, S i
	var c, T, U, V, o, e, q, W, X, h, Y, n, x, Z, aa, ab i
	var ac, ad, b, y, ae, af, ag, ah, f, ai, z, k, A, aj, ak, al i
	var am, an, ao, ap, aq, t, ar, as, at, au, C i
	var r, av, D, s, aw j
	_, _, _ = K, ap, at
	E = m.G0
	d = E - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 103, 1))))
	if F != 0 {
		goto d
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	K = m.T0[H].(func(*base.Module, i, i, i) i)(m, l1, l0, d+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	w = N - l
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 1))))
	if P != 1 {
		goto e
	}
	if u(w) < 120 {
		goto f
	}
	*I(p.Add(a, v(u(g))+4)) = l + 120
	c = l
g:
	if c == 0 {
		goto b
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = r
	*I(p.Add(a, v(u(c))+8)) = 9957064
	*I(p.Add(a, u(c))) = 9956956
	*I(p.Add(a, v(u(c))+4)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	e = c + 64
	q = c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l2
	*I(p.Add(a, v(u(e))+4)) = l0
	*I(p.Add(a, u(e))) = 10108604
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = 0
	*I(p.Add(a, v(u(e))+24)) = 0
	*J(p.Add(a, v(u(e))+16)) = 4636737291354636288
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	*I(p.Add(a, v(u(e))+12)) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 200, 4)))
	if X != 0 {
		goto i
	}
	D = -1
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 0
	*J(p.Add(a, v(u(e))+40)) = D
	h = *I(p.Add(a, v(u(l0))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = *I(p.Add(a, v(u(h))+4))
	x = Y - n
	Z = *I(p.Add(a, v(u(l0))+1024))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 96, 1))))
	if aa != 1 {
		goto k
	}
	if u(x) < 80 {
		goto l
	}
	*I(p.Add(a, v(u(h))+4)) = n + 80
	b = n
m:
	if b == 0 {
		goto c
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	*I(p.Add(a, v(u(b))+8)) = 9957064
	y = 9955028
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, v(u(b))+4)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l0
	ae = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = ae
	*I(p.Add(a, v(u(b))+68)) = q
	*I(p.Add(a, v(u(b))+60)) = 9976852
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	k = b
	A = y
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto o
	}
	if ak == 0 {
		C = k
		goto p
	}
	t = k
q:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	C = 0
p:
	m.G0 = d + 16
	return C
a:
	return 0
e:
	if u(w) < 56 {
		goto r
	}
	*I(p.Add(a, v(u(g))+4)) = l + 56
	o = l
s:
	if o == 0 {
		goto b
	}
	e = o
	q = o
	goto h
f:
	Q = Fn52150(m, g, 120)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = Q
		goto g
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = Fn52150(m, g, 56)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		o = T
		goto s
	}
	m.ExcPending = 0
	m.G0 = d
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
	av = *J(p.Add(a, v(u(l2))+192))
	D = av
	goto j
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l0
	ai = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ai
	*I(p.Add(a, v(u(f))+8)) = q
	z = 9976852
	*I(p.Add(a, u(f))) = z
	k = f
	A = z
	goto n
c:
	t = q
	goto q
k:
	if u(x) < 16 {
		goto u
	}
	*I(p.Add(a, v(u(h))+4)) = n + 16
	f = n
v:
	if f != 0 {
		goto t
	}
	goto c
l:
	ab = Fn52150(m, h, 80)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		b = ab
		goto m
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = Fn52150(m, h, 16)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		f = af
		goto v
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
}
func Fn26211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var U, c, V, b, W, X, e, Y, Z, z, aa, A, ab, C, ac, D i
	var k, l, n, o, q, E, F, G, K, L, r, s, ad, N, O, ae i
	var af, ag, ah, ai, P, f, t, aj, ak, al, am, Q, an, R, ao, g i
	var S, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, d, aH, aI, j, aJ, T, w, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, x, aX, aY, y i
	U = m.G0
	c = U - 80
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	e = m.T0[X].(func(*base.Module, i) i)(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 2))) = h(Z)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if z != 1 {
		goto n
	}
	*I(p.Add(a, u(l8))) = 14765
	aa = *I(p.Add(a, v(u(l0))+76))
	if aa != 0 {
		goto o
	}
	A = 14926
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	k = A
	l = ab
q:
	if l4 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	if l7 != 0 {
		goto c
	}
	n = 0
	if e == n {
		r = n
		goto h
	}
	o = l3
	q = l4
	E = e
r:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != G {
		goto s
	}
	K = 1
	L = E + -1
	if L != 0 {
		o = o + K
		q = q + K
		E = L
		goto r
	}
	r = n
h:
	if r != 0 {
		goto c
	}
	N = 0
t:
	f = 0
	t = N
i:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aj == 0 {
		goto d
	}
	if l7&5 != 0 {
		goto d
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 307, 1))))
	if ak&1 == 0 {
		goto d
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if al == 0 {
		goto d
	}
	am = 257
	*H(p.Add(a, v(u(l8))+4)) = h(am)
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 8))) = 0
	Q = 1
	if l7&2 != 0 {
		j = Q
		goto e
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if an == 0 {
		j = Q
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = 0
b:
	y = 1
j:
	m.G0 = c + 80
	return y
a:
	return 0
k:
	y = 0
	goto j
e:
	if l7&2 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = l
	goto b
v:
	*J(p.Add(a, v(u(l8))+8)) = 0
	*I(p.Add(a, v(u(l8))+16)) = 0
	aI = 257
	*H(p.Add(a, v(u(l8))+4)) = h(aI)
	y = -1
	goto j
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 32, 4))) = l0
	*I(p.Add(a, u(l8))) = 14923
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if C == 0 {
		goto v
	}
	ac = *I(p.Add(a, v(u(l0))+76))
	if ac != 0 {
		goto w
	}
	D = 14928
x:
	k = D
	l = C
	goto q
o:
	A = 14925
	goto p
w:
	D = 14927
	goto x
l:
	O = *I(p.Add(a, v(u(l0))+120))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 120, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, O)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	switch ag + -2 {
	case 0, 2:
		goto y
	default:
		f = 0
		t = s
		goto i
	}
c:
	s = 1
	if z == s {
		goto l
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 307, 1))))
	if ad == 1 {
		goto l
	}
	N = s
	goto t
s:
	r = F - G
	goto h
y:
	ai = 257
	*H(p.Add(a, v(u(l8))+4)) = h(ai)
	P = 1
	f = P
	t = P
	goto i
d:
	R = 1
	if l7&R != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 8))) = 0
		j = R
		goto e
	}
	Fn25165(m, b, l3, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = 1
	S = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, g, base.B2i32(l7&4 == 0))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4))) = S
	if t != 0 {
		goto z
	}
	aq = *I(p.Add(a, v(u(l0))+120))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 106, 1))))
	if ar == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = 0
		*J(p.Add(a, v(u(l8))+8)) = 0
		as = 257
		*H(p.Add(a, v(u(l8))+4)) = h(as)
		goto b
	}
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4))) = S
	if f == 0 {
		d = g
		goto f
	}
	if l7&2 != 0 {
		d = g
		goto f
	}
	at = *I(p.Add(a, v(u(l0))+120))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 106, 1))))
	if au&1 != 0 {
		d = g
		goto f
	}
	av = *I(p.Add(a, u(b)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 168, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 10 {
		goto A
	}
	az = *I(p.Add(a, u(b)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 168, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 12 {
		d = 1
		goto f
	}
A:
	aD = *I(p.Add(a, u(b)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 300, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i) i)(m, b, c+40, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
f:
	aH = *I(p.Add(a, v(u(l8))+8))
	if aH != l {
		j = d
		goto e
	}
	goto k
u:
	Fn25165(m, b, l4, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = 0
	w = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, T, base.B2i32(l7&8 == T))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = w
	if j|(f^1) != 0 {
		x = w
		goto m
	}
	aL = *I(p.Add(a, v(u(l0))+120))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 106, 1))))
	if aM != 0 {
		x = w
		goto m
	}
	aN = *I(p.Add(a, u(b)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 300, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, b, c, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	aS = *I(p.Add(a, v(u(c))+4))
	if aR != aS {
		goto g
	}
	aT = *I(p.Add(a, v(u(c))+40))
	aU = *I(p.Add(a, u(c)))
	if aT != aU {
		goto g
	}
	aV = 0
	*H(p.Add(a, v(u(l8))+4)) = h(aV)
g:
	aW = *I(p.Add(a, v(u(l8))+16))
	x = aW
m:
	aX = *I(p.Add(a, v(u(l8))+8))
	if u(aX) < u(x) {
		goto b
	}
	aY = i(*B(p.Add(a, v(u(l8))+4)))
	if aY != 1 {
		goto k
	}
	goto b
	goto b
}
func Fn26327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, W, e, aC, X, aD, Y, q, Z, aa, ab, r, ac, g, ad i
	var aE, aF, ae, af, aG, aH, ag, aI, aJ, s, t, w, ah, x, ai, f i
	var aj, aK, ak, h, l, al, am, y, an, ao, aL, aM, aN, z, ap, aO i
	var aP, aQ, c, aR, aS, A, aq, aT, C, ar, aU, D, as, n, at, E i
	var au, F, aV, G, H, aW, K, L, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, av, a6, a7, a8, a9, ba, bb, d, bc, bd, N, aw, be, O, ax i
	var bf, P, ay, o, az, Q, aA, R, bg, S, T, bh, U, V, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aD, aG, aH, aI, aL, aM, a1, a4, a6, a8, bk, bn, bp
	aB = m.G0
	b = aB - 48
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	if e == 0 {
		z = W
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906812, 1))))
	if aC != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if X == 0 {
		goto e
	}
	aD = 0
	Y = *I(p.Add(a, k[15]))
	q = *I(p.Add(a, k[16]))
	Z = (Y - q) >> 4
	aa = 1
	if u(aa) < u(Z) {
		goto l
	}
	ab = aa
m:
	r = e
	ac = X
n:
	if Y == q {
		goto b
	}
	g = q
	ad = ab
o:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aF = Fn9471(m, ac, aE)
	a = m.M
	if aF == 0 {
		goto p
	}
	ae = ad + -1
	if ae == 0 {
		goto b
	}
	g = g + 16
	ad = ae
	goto o
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if i(1)<<(uint(ap)%32)&4045 != 0 {
		goto q
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ap<<2+i(k[17]))), 0, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto c
	}
	c = Fn9626(m, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = 0
	aq = Fn64572(m, aS, 65536, A, A)
	a = m.M
	if aq == A {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 1
r:
	aT = *I(p.Add(a, u(c)))
	C = 0
	ar = Fn64572(m, aT, 2, C, C)
	a = m.M
	if ar == C {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 10731
s:
	aU = *I(p.Add(a, u(c)))
	D = 0
	as = Fn64572(m, aU, 128, D, D)
	a = m.M
	if as == D {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 1132
t:
	n = 30
u:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[18]))), 0, 1))))
	if at == 47 {
		goto f
	}
	if at == 92 {
		goto f
	}
	E = -1
	au = n + E
	if au != E {
		n = au
		goto u
	}
	F = E
v:
	aV = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aV, 64, G, G)
	a = m.M
	if H == G {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 29 - F
	*I(p.Add(a, u(H))) = F + 511114
w:
	aW = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, aW, 256, K, K)
	a = m.M
	if L == K {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 19
	*I(p.Add(a, u(L))) = 366894
x:
	aX = *I(p.Add(a, v(u(l0))+8))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aZ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY<<3+i(k[19]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = a0
	a1 = Fn9627(m, c, 10731, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto y
	}
	a8 = Fn9629(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 4
	Fn29195(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bb == 0 {
		goto g
	}
	d = Fn9626(m, b+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = 0
	aw = Fn64572(m, bd, 65536, N, N)
	a = m.M
	if aw == N {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 1
z:
	be = *I(p.Add(a, u(d)))
	O = 0
	ax = Fn64572(m, be, 2, O, O)
	a = m.M
	if ax == O {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 10732
A:
	bf = *I(p.Add(a, u(d)))
	P = 0
	ay = Fn64572(m, bf, 128, P, P)
	a = m.M
	if ay == P {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 1150
B:
	o = 30
C:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[18]))), 0, 1))))
	if az == 47 {
		goto h
	}
	if az == 92 {
		goto h
	}
	Q = -1
	aA = o + Q
	if aA != Q {
		o = aA
		goto C
	}
	R = Q
D:
	bg = *I(p.Add(a, u(d)))
	S = 0
	T = Fn64572(m, bg, 64, S, S)
	a = m.M
	if T == S {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 29 - R
	*I(p.Add(a, u(T))) = R + 511114
E:
	bh = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, bh, 256, U, U)
	a = m.M
	if V == U {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 19
	*I(p.Add(a, u(V))) = 366894
F:
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = bj
	*I(p.Add(a, u(b))) = bi
	bk = Fn9627(m, d, 10732, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto G
	}
	bp = Fn9629(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
i:
	aN = *I(p.Add(a, v(u(l0))+8))
	z = aN
	goto d
k:
	aH = Fn9546(m, 17820884)
	a = m.M
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ag == 0 {
		goto H
	}
	aI = 0
	aJ = *I(p.Add(a, k[15]))
	s = *I(p.Add(a, k[16]))
	t = (aJ - s) >> 4
	w = e
	ah = ag
	x = i(u(t) >> 1)
I:
	if u(t) < 2 {
		y = x
		goto j
	}
	ai = t
	f = x
	aj = 0
J:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s+f<<4)), 0, 4)))
	ak = Fn9471(m, ah, aK)
	a = m.M
	if 0 <= ak {
		goto K
	}
	h = f
	l = aj
L:
	al = 1
	am = i(u(h+l) >> (uint(al) % 32))
	if u(al) < u(h-l) {
		ai = h
		f = am
		aj = l
		goto J
	}
	an = am
M:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if ao != 0 {
		w = w + 16
		ah = ao
		x = an
		goto I
	}
H:
	Fn26891(m)
	a = m.M
	aL = 0
	bs = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[20])) = bs + 1
	aM = Fn9550(m, 17820884)
	a = m.M
	goto i
e:
	Fn26891(m)
	a = m.M
	aG = 0
	br = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[20])) = br + 1
	goto i
l:
	ab = Z
	goto m
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if af != 0 {
		r = r + 16
		ac = af
		goto n
	}
	goto e
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = 0
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+y<<4)), 8, 4))) = 0
	an = y
	goto M
K:
	if ak == 0 {
		y = f
		goto j
	}
	h = ai
	l = f
	goto L
q:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	if av == 0 {
		goto c
	}
	a6 = m.T0[av].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto c
	}
a:
	return
f:
	F = n
	goto v
y:
	a3 = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn9629(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
h:
	R = o
	goto D
G:
	bm = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = Fn9629(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
}
func Fn27573(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, b, L, N, O, P, w, Q, R, x, S, T, y, U, V, z i
	var W, X, A, Y, Z, C, aa, ab, ac, ad, ae, af, ag, f, ah, c i
	var ai, aj, g, D, ak, h, E, al, l, F, d, G, n, H, o, am i
	var q, r, an, s, t, ao, ap, aq, ar, as, at, au, e, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH j
	_, _, _, _ = ah, ao, ar, at
	K = m.G0
	b = K - 448
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	m.T0[N].(func(*base.Module, i))(m, 17907332)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17911216, 4)))
	if w == P {
		goto f
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if Q != 0 {
		goto b
	}
f:
	R = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17914120, 4)))
	if x == R {
		goto g
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if S != 0 {
		goto b
	}
g:
	T = 0
	y = *I(p.Add(a, k[21]))
	if y == T {
		goto h
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if U != 0 {
		goto b
	}
h:
	V = 0
	z = *I(p.Add(a, k[22]))
	if z == V {
		goto i
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if W != 0 {
		goto b
	}
i:
	X = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17915088, 4)))
	if A == X {
		goto j
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if Y != 0 {
		goto b
	}
j:
	Z = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17916056, 4)))
	if C == Z {
		goto k
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aa != 0 {
		goto b
	}
k:
	ab = Fn52202(m, 302614, b+304, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn52202(m, 302554, b+160, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn52202(m, 302630, b+16, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	switch i(j(i(1)<<(uint(base.B2i32(ab != f))%32)<<(uint(base.B2i32(ad != f))%32)<<(uint(base.B2i32(af != f))%32)) + j(i(-2))) {
	case 0, 2:
		e = 2
		goto d
	default:
	case 6:
		goto l
	}
	e = 0
d:
	av = Fn15979(m, e, 17908312, 17914120, 17911216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aC = *I(p.Add(a, k[23]))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	m.T0[aD].(func(*base.Module, i))(m, 17907332)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto m
	}
	m.G0 = b + 448
	return av ^ 1
c:
	return 0
a:
	ax = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, 17907332)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto n
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto c
b:
	e = 1
	goto d
l:
	ah = 0
	*I(p.Add(a, k[24])) = 302614
	*I(p.Add(a, k[21])) = 302630
	*I(p.Add(a, k[25])) = 302554
	c = Fn9626(m, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 0
	D = Fn64572(m, aj, 65536, g, g)
	a = m.M
	if D == g {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 3
o:
	ak = *I(p.Add(a, u(c)))
	h = 0
	E = Fn64572(m, ak, 2, h, h)
	a = m.M
	if E == h {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10182
p:
	al = *I(p.Add(a, u(c)))
	l = 0
	F = Fn64572(m, al, 128, l, l)
	a = m.M
	if F == l {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 466
q:
	d = 37
r:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if G == 47 {
		goto e
	}
	if G == 92 {
		goto e
	}
	n = -1
	H = d + n
	if H != n {
		d = H
		goto r
	}
	o = n
s:
	am = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, am, 64, q, q)
	a = m.M
	if r == q {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 36 - o
	*I(p.Add(a, u(r))) = o + 512910
t:
	an = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, an, 256, s, s)
	a = m.M
	if t == s {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 15
	*I(p.Add(a, u(t))) = 105657
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 302554
	*I(p.Add(a, v(u(b))+4)) = 302614
	*I(p.Add(a, u(b))) = 302630
	ao = Fn9627(m, c, 10182, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto v
	}
	at = Fn9629(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = 3
	goto d
e:
	o = d
	goto s
v:
	aq = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn9629(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, c, N, D, O, r, h, k, f, d, P, am, Q, an, ao, ap i
	var aq, s, t, R, ar, S, T, E, U, as, at, au, V, av, aw, W i
	var l, ax, ay, X, az, aA, aB, F, Y, aC, aD, aE, aF, aG, n, o i
	var C, g, e, Z, aH, aa, aI, aJ, aK, aL, w, x, G, aM, ab, aN i
	var y, ac, ad, z, A, ae, af, aO, ag, ah, aP, ai, aQ, aR, q, aS i
	var aT, aU, aV, aW, aj, aX, aY, aZ, K, ak, a0, a1, a2, a3, a4, a5 i
	var a6 i
	var L, a7 j
	_, _, _, _ = aF, aU, a3, a5
	al = m.G0
	c = al - 224
	m.G0 = c
	if l2 != 0 {
		goto k
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(N)
	*B(p.Add(a, u(l0))) = b(N)
i:
	m.G0 = c + 224
	return
k:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if !(u(D) < 3) {
		O = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(O)
		*B(p.Add(a, u(l0))) = b(O)
		goto i
	}
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l1 + r
	*I(p.Add(a, v(u(c))+36)) = l2 + -1
	h = c + 220
	k = c + 36
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		t = r
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 250 < u(P) {
		goto l
	}
	*I(p.Add(a, u(k))) = f + -1
	*I(p.Add(a, u(h))) = d + 1
	am = i(*B(p.Add(a, u(d))))
	s = am
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = s
	t = 0
d:
	if t != 0 {
		goto m
	}
	R = *I(p.Add(a, v(u(c))+216))
	ar = *I(p.Add(a, v(u(c))+36))
	if u(R) <= u(ar) {
		goto n
	}
m:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(S)
	*B(p.Add(a, u(l0))) = b(S)
	goto i
n:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = L
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 1))) = b(T)
	*J(p.Add(a, v(u(c))+136)) = L
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+132)) = E
	*J(p.Add(a, v(u(c))+192)) = L
	*J(p.Add(a, v(u(c))+184)) = 1099511628032
	U = 18399584
	*I(p.Add(a, v(u(c))+180)) = U
	*I(p.Add(a, v(u(c))+176)) = U
	*I(p.Add(a, v(u(c))+172)) = T
	*I(p.Add(a, v(u(c))+208)) = E
	*I(p.Add(a, v(u(c))+212)) = E
	*I(p.Add(a, v(u(c))+204)) = 4192
	as = *I(p.Add(a, v(u(c))+220))
	at = Fn28993(m, R, as, c+132, c+36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto o
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(V)
	*B(p.Add(a, u(l0))) = b(V)
c:
	a5 = Fn17281(m, c+132)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto i
l:
	switch P + -251 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	if u(f) < 9 {
		t = r
		goto d
	}
	*I(p.Add(a, u(k))) = f + -9
	*I(p.Add(a, u(h))) = d + 9
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	s = aq
	goto e
r:
	if u(f) < 4 {
		t = r
		goto d
	}
	*I(p.Add(a, u(k))) = f + -4
	*I(p.Add(a, u(h))) = d + 4
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	s = ao | ap<<16
	goto e
q:
	if u(f) < 3 {
		t = r
		goto d
	}
	*I(p.Add(a, u(k))) = f + -3
	*I(p.Add(a, u(h))) = d + 3
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	s = an
	goto e
p:
	Q = -1
	*I(p.Add(a, u(k))) = f + Q
	*I(p.Add(a, u(h))) = d + 1
	s = Q
	goto e
j:
	aW = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 4))) = aW - l1
	aj = Fn28826(m, l0, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 96, 1))) = b(aY)
	aZ = *I(p.Add(a, v(u(q))+92))
	*I(p.Add(a, v(u(aj))+92)) = aZ
	K = *I(p.Add(a, v(u(q))+88))
	ak = 0
	*I(p.Add(a, v(u(q))+88)) = ak
	if K == ak {
		goto s
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	m.T0[a1].(func(*base.Module, i))(m, K)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
s:
	a3 = Fn17281(m, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto c
a:
	aT = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn17281(m, c+132)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
b:
	return
o:
	av = *I(p.Add(a, v(u(c))+220))
	aw = *I(p.Add(a, v(u(c))+216))
	W = av + aw
	*I(p.Add(a, v(u(c))+220)) = W
	if D != 2 {
		goto t
	}
	l = Fn28818(m, c+36, c+132, 2, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4))) = ay - l1
	X = Fn28826(m, l0, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 96, 1))) = b(aA)
	aB = *I(p.Add(a, v(u(l))+92))
	*I(p.Add(a, v(u(X))+92)) = aB
	F = *I(p.Add(a, v(u(l))+88))
	Y = 0
	*I(p.Add(a, v(u(l))+88)) = Y
	if F == Y {
		goto u
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
u:
	aF = Fn17281(m, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
t:
	*I(p.Add(a, v(u(c))+36)) = l1 + l2 - W
	n = c + 220
	o = c + 36
	C = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if g == 0 {
		x = C
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 250 < u(Z) {
		goto v
	}
	*I(p.Add(a, u(o))) = g + -1
	*I(p.Add(a, u(n))) = e + 1
	aH = i(*B(p.Add(a, u(e))))
	w = aH
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = w
	x = 0
f:
	if x != 0 {
		goto w
	}
	G = *I(p.Add(a, v(u(c))+32))
	aM = *I(p.Add(a, v(u(c))+36))
	if u(G) <= u(aM) {
		goto x
	}
w:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(ab)
	*B(p.Add(a, u(l0))) = b(ab)
	goto c
v:
	switch Z + -251 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	if u(g) < 9 {
		x = C
		goto f
	}
	*I(p.Add(a, u(o))) = g + -9
	*I(p.Add(a, u(n))) = e + 9
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	w = aL
	goto g
A:
	if u(g) < 4 {
		x = C
		goto f
	}
	*I(p.Add(a, u(o))) = g + -4
	*I(p.Add(a, u(n))) = e + 4
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	w = aJ | aK<<16
	goto g
z:
	if u(g) < 3 {
		x = C
		goto f
	}
	*I(p.Add(a, u(o))) = g + -3
	*I(p.Add(a, u(n))) = e + 3
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	w = aI
	goto g
y:
	aa = -1
	*I(p.Add(a, u(o))) = g + aa
	*I(p.Add(a, u(n))) = e + 1
	w = aa
	goto g
x:
	if G != 0 {
		goto B
	}
	aN = 6
	*B(p.Add(a, v(u(c))+28)) = b(aN)
	*I(p.Add(a, v(u(c))+8)) = 0
C:
	ah = Fn28850(m, c+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if ah != 0 {
		goto D
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(ai)
	*B(p.Add(a, u(l0))) = b(ai)
	goto c
B:
	y = c + 8
	ac = *I(p.Add(a, v(u(c))+220))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	z = ac + 1
	A = G + -1
	switch ad {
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
	Fn28795(m, y, ad, z, A)
	a = m.M
h:
	aO = i(*B(p.Add(a, v(u(c))+28)))
	if aO != 10 {
		goto C
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(ag)
	*B(p.Add(a, u(l0))) = b(ag)
	goto c
H:
	af = 1
	Fn28798(m, y, af, z, A, af)
	a = m.M
	goto h
G:
	Fn28798(m, y, 1, z, A, 0)
	a = m.M
	goto h
F:
	Fn28798(m, y, 0, z, A, 1)
	a = m.M
	goto h
E:
	ae = 0
	Fn28798(m, y, ae, z, A, ae)
	a = m.M
	goto h
D:
	aQ = *I(p.Add(a, v(u(c))+220))
	aR = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+220)) = aQ + aR
	q = Fn28818(m, c+36, c+132, D, ah)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn29005(m *base.Module, l0 int32, l1 int32) int32 {
	var ad u
	a := m.M
	var H, ae, b, K, af, L, ag, ah, ai, aj, N, f, g, ak, O, P i
	var al, am, an, ao, ap, Q, n, aq, ar, as, at, R, o, au, h, av i
	var aw, ax, ay, az, q, aA, S, aB, aC, aD, aE, c, aF, aG, r, T i
	var aH, s, W, d, X, t, aI, aJ, aK, Y, e, aL, w, x, aM, aN i
	var y, Z, l, aa, z, ab, A, aO, C, D, aP, E, F, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ac, a5, a6, G i
	var a7, a8, a9, ba, bb j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ah, ai, ao, ar, as, at, av, aB, aQ, aT, aX, a2, a3, a5, a6, bb
	H = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = H
	K = 18366908
	af = i(*B(p.Add(a, base.MemoryEA(m, 18366908, 0, 1))))
	if af&15 != 0 {
		goto h
	}
	L = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if ag == L {
		goto i
	}
h:
	ah = Fn9547(m, K, 0)
	a = m.M
i:
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18367052, 4)))
	N = *I(p.Add(a, k[27]))
	if u(aj) <= u(N) {
		goto j
	}
	f = *I(p.Add(a, k[28]))
	g = Fn9012(m, 12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(g))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l1
	P = 1
	*I(p.Add(a, k[27])) = N + P
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = g
	*I(p.Add(a, u(f))) = g
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = al + P
	am = 18366936
	an = *I(p.Add(a, base.MemoryEA(m, 18366936, 0, 4)))
	if an != 0 {
		goto k
	}
	ao = Fn9521(m, am, 1)
	a = m.M
l:
	as = Fn9550(m, 18366908)
	a = m.M
	G = H
c:
	m.G0 = b + 32
	return G
j:
	at = Fn9550(m, 18366908)
	a = m.M
	R = 16
	o = b + R
	au = m.G0
	h = au - R
	m.G0 = h
	if o == 0 {
		goto m
	}
	av = Fn9092(m, 0, h)
	a = m.M
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = a7
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ax = base.I32_div_s(aw, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.I64_extend_i32_s(ax)
m:
	m.G0 = h + 16
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = a8*1000000 + a9
	ay = 0
	az = *I(p.Add(a, k[29]))
	q = Fn61424(m, az, ay, b+12, 17704384, 16083, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	S = 1
	aB = 0
	aC = *I(p.Add(a, k[30]))
	*I(p.Add(a, k[30])) = aC + S
	aD = Fn16055(m, 14842648)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	c = Fn9626(m, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	T = Fn64572(m, aG, 65536, r, r)
	a = m.M
	if T == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 1
o:
	aH = *I(p.Add(a, u(c)))
	s = 0
	W = Fn64572(m, aH, 2, s, s)
	a = m.M
	if W == s {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 10249
p:
	d = 66
q:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[31]))), 0, 1))))
	if X == 47 {
		goto e
	}
	if X == 92 {
		goto e
	}
	d = d + -1
	goto q
a:
	return 0
k:
	ap = *I(p.Add(a, base.MemoryEA(m, 18366936, 12, 4)))
	if ap == 0 {
		goto r
	}
	Q = 18366944
s:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, 18366944, 0, 4)))
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != aq {
		goto s
	}
	ar = Fn9368(m, Q, 1)
	a = m.M
r:
	goto l
d:
	aZ = *I(p.Add(a, u(l1)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 4)))
	m.T0[a0].(func(*base.Module, i, i, i, i))(m, l1, 1135, q, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	a3 = Fn9546(m, 17823660)
	a = m.M
	a4 = *I(p.Add(a, k[32]))
	ac = a4 + -1
	*I(p.Add(a, k[32])) = ac
	if ac != 0 {
		goto t
	}
	a5 = Fn9517(m, 17823688)
	a = m.M
t:
	a6 = Fn9550(m, 17823660)
	a = m.M
	G = S
	goto c
u:
	aX = Fn9629(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
n:
	aV = 0
	aW = *I(p.Add(a, k[33]))
	bb = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aW, i(6888), 8))), base.Ui64(j(1))))
	G = aV
	goto c
e:
	t = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&38421334589440000 == 0 {
		e = t
		goto b
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if aI != 112 {
		e = t
		goto b
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if aJ != 108 {
		e = t
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if aK == 95 {
		goto v
	}
	Y = 0
w:
	e = Y
b:
	if e == 0 {
		goto f
	}
	aL = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aL, 512, w, w)
	a = m.M
	if x == w {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e
	aM = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aM
f:
	aN = *I(p.Add(a, u(c)))
	y = 0
	Z = Fn64572(m, aN, 128, y, y)
	a = m.M
	if Z == y {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 438
x:
	l = 62
y:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[36]))), 0, 1))))
	if aa == 47 {
		goto g
	}
	if aa == 92 {
		goto g
	}
	z = -1
	ab = l + z
	if ab != z {
		l = ab
		goto y
	}
	A = z
z:
	aO = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aO, 64, C, C)
	a = m.M
	if D == C {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 61 - A
	*I(p.Add(a, u(D))) = A + 517404
A:
	aP = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aP, 256, E, E)
	a = m.M
	if F == E {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 14
	*I(p.Add(a, u(F))) = 269831
B:
	*I(p.Add(a, u(b))) = q
	aQ = Fn9627(m, c, 10249, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto C
	}
	goto u
v:
	Y = 305676
	goto w
C:
	aS = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn9629(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
g:
	A = l
	goto z
}
func Fn29082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, e, z, A, k, l, C, D, E, n, o, F, G, H, K i
	var q, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa i
	var r, ab, ac, ad, s, c i
	var h, ae, f, af, g, ag, ah, t, w, ai, aj, ak, al, am, x j
	d = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if z != 1 {
		c = d
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if h != 0 {
		goto g
	}
	ae = *J(p.Add(a, v(u(l0))+88))
	if ae == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = 2
	A = *I(p.Add(a, v(u(l0))+72))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(base.B2i32(A == 1))
	c = d
a:
	m.G0 = e + 16
	return c
g:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	k = i(*B(p.Add(a, v(u(l0))+121)))
	if k != 0 {
		goto e
	}
	af = *J(p.Add(a, v(u(l0))+112))
	if f <= af {
		goto e
	}
	l = 1
	*B(p.Add(a, v(u(l0))+122)) = b(l)
	*J(p.Add(a, v(u(l0))+96)) = 0
	C = *I(p.Add(a, v(u(l0))+72))
	if C != l {
		goto h
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(D)
h:
	*I(p.Add(a, v(u(l0))+76)) = 2
	c = d
	goto a
e:
	E = i(*B(p.Add(a, v(u(l0))+120)))
	if E != 0 {
		goto i
	}
	g = *J(p.Add(a, v(u(l0))+104))
	if g < f {
		goto f
	}
	if f != g {
		goto j
	}
	ag = *J(p.Add(a, v(u(l0))+88))
	if g == ag {
		goto f
	}
j:
	n = 0
	*B(p.Add(a, v(u(l0))+122)) = b(n)
	*J(p.Add(a, v(u(l0))+96)) = g
	c = n
	goto a
d:
	s = 0
	*B(p.Add(a, v(u(l0))+122)) = b(s)
	c = s
	goto a
k:
	ad = 0
	*B(p.Add(a, v(u(l0))+122)) = b(ad)
	*J(p.Add(a, v(u(l0))+96)) = x
	c = d
	goto a
b:
	c = 1
	goto a
l:
	if w != 0 {
		goto m
	}
	*J(p.Add(a, v(u(l0))+96)) = f
	c = d
	goto a
n:
	T = *I(p.Add(a, v(u(l0))+68))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	V = Fn29083(m, T, e+8, g, f, o, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto b
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(l0))+96)) = ak
	goto d
i:
	w = *J(p.Add(a, v(u(l0))+88))
	if k == 0 {
		goto l
	}
	if w == 0 {
		goto o
	}
	P = *I(p.Add(a, v(u(l0))+68))
	ai = *J(p.Add(a, v(u(l0))+104))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	R = Fn29083(m, P, e+8, ai, f, base.I32_wrap_i64(h), Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto b
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(l0))+96)) = aj
	goto d
f:
	o = base.I32_wrap_i64(h)
	if k != 0 {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+68))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	H = Fn29083(m, F, e+8, g, f, o, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if H != 0 {
		goto b
	}
	ah = *J(p.Add(a, v(u(l0))+112))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if t <= ah {
		goto p
	}
	q = 1
	*B(p.Add(a, v(u(l0))+122)) = b(q)
	*J(p.Add(a, v(u(l0))+96)) = 0
	L = *I(p.Add(a, v(u(l0))+72))
	if L != q {
		goto q
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(N)
q:
	*I(p.Add(a, v(u(l0))+76)) = 2
	c = d
	goto a
c:
	return 0
p:
	O = 0
	*B(p.Add(a, v(u(l0))+122)) = b(O)
	*J(p.Add(a, v(u(l0))+96)) = t
	c = d
	goto a
o:
	*J(p.Add(a, v(u(l0))+96)) = f
	goto d
m:
	X = *I(p.Add(a, v(u(l0))+68))
	al = *J(p.Add(a, v(u(l0))+104))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	Z = Fn29083(m, X, e+8, al, f, base.I32_wrap_i64(h), Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 0 {
		goto b
	}
	am = *J(p.Add(a, v(u(l0))+112))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if x <= am {
		goto k
	}
	r = 1
	*B(p.Add(a, v(u(l0))+122)) = b(r)
	*J(p.Add(a, v(u(l0))+96)) = 0
	*I(p.Add(a, v(u(l0))+76)) = 2
	ab = *I(p.Add(a, v(u(l0))+72))
	if ab != r {
		c = d
		goto a
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(ac)
	c = d
	goto a
}
func Fn30440(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, U, b, l, n, o, q, V, W, X, Y, Z, aa, G, ab, ac i
	var ad, ae, af, H, J, K, L, N, O, r, s, t, ag, ah, ai, aj i
	var x, ak, al, am, an, ao, y, ap, aq, ar, as, at, au, av, aw, c i
	var ax, ay, az, aA, z, aB, aC, aD, aE, A, B, P, w, aF, aG, aH i
	var aI, aJ, C, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, e, aT, aU i
	var aV, aW, aX, aY, aZ, a0, Q, D, R, S, T, a1, a2, a3, f, E i
	var g, F, a4, a5, a6, a7, a8, a9, ba, bb, bc, h i
	var bd, be, bf, bg j
	k = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	l = k
	n = k
	o = k
	q = k
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 44, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if u(X) <= u(q) {
		goto k
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 64, 4)))
	G = m.T0[aa].(func(*base.Module, i, i) i)(m, l0, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	switch ae + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3, 4, 5, 6:
		h = l0
		goto c
	default:
		r = l
		s = n
		t = o
	}
e:
	l = r
	n = s
	o = t
	q = q + 1
	goto j
c:
	m.G0 = b + 16
	return h
f:
	F = *I(p.Add(a, v(u(b))+8))
	if F == 0 {
		goto o
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	m.T0[a5].(func(*base.Module, i))(m, F)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
o:
	if g == 0 {
		goto p
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	m.T0[a8].(func(*base.Module, i))(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
p:
	if f == 0 {
		goto q
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	m.T0[bb].(func(*base.Module, i))(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
q:
	h = E
	goto c
i:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	m.T0[a2].(func(*base.Module, i))(m, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = R
	E = T
	g = S
	goto f
r:
	Q = 0
	if aH == Q {
		f = l0
		E = w
		g = c
		goto f
	}
	D = w
	R = Q
	S = c
	T = l0
	goto i
b:
	aX = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	m.T0[aZ].(func(*base.Module, i))(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
a:
	return 0
k:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	x = Fn34724(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		e = x
		goto g
	}
	y = Fn34805(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		e = x
		goto g
	}
	*I(p.Add(a, v(u(b))+8)) = y
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		d = y
		goto h
	}
	au = Fn34826(m, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		d = y
		goto h
	}
	*I(p.Add(a, v(u(b))+4)) = au
	Fn30428(m, l0, b+12, b+8, b+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(b))+12))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if az != 0 {
		goto s
	}
	A = 0
	B = c
t:
	P = *I(p.Add(a, v(u(b))+4))
	if P != 0 {
		D = P
		R = l0
		S = A
		T = B
		goto i
	}
	f = l0
	E = B
	g = A
	goto f
n:
	N = 1
	if (l|n)&N != 0 {
		h = l0
		goto c
	}
	O = 0
	r = O
	s = O
	t = N
	goto e
m:
	K = 1
	if (l|o)&K != 0 {
		h = l0
		goto c
	}
	L = 0
	r = L
	s = K
	t = L
	goto e
l:
	H = 1
	if (n|o)&H != 0 {
		h = l0
		goto c
	}
	J = 0
	r = H
	s = J
	t = J
	goto e
g:
	aT = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto u
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	m.T0[aV].(func(*base.Module, i))(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
u:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto b
h:
	aO = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto v
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
v:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	e = aS
	goto g
d:
	aJ = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if C == 0 {
		goto w
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	m.T0[aL].(func(*base.Module, i))(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	d = aN
	goto h
x:
	w = *I(p.Add(a, v(u(b))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	goto r
s:
	z = *I(p.Add(a, v(u(b))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	if aD != 0 {
		goto x
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	A = c
	B = z
	goto t
	goto a
}
func Fn31530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, av, h, aw, ax, o, ay, az, q, aA, aB, H, aC, aD, K i
	var aE, aF, aG, aH, aI, aJ, aK, aL, D, aM, aN, L, aO, d, aP, k i
	var aQ, aR, r, aS, aT, s, aU, aV, N, aW, aX, O, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, E, a6, a7, P, a8, c, Q, R, S, t, T, U i
	var V, a9, l, ba, bb, w, bc, bd, x, be, bf, W, bg, bh, X, bi i
	var bj, bk, bl, bm, bn, bo, bp, F, bq, br, Y, bs, e, Z, aa, ab i
	var ac, ad, y, z, ae, af, ag, ah, ai, aj, ak, A, al, bt, n, bu i
	var bv, B, bw, bx, C, by, bz, am, bA, bB, an, bC, bD, bE, bF, bG i
	var bH, bI, bJ, G, bK, bL, ao, bM, f, ap, aq, ar, as, at, g i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 j
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	au = m.G0
	b = au - 80
	m.G0 = b
	av = m.G0
	h = av - 16
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	o = Fn29558(m, aw, ax, l1)
	a = m.M
	ay = *I(p.Add(a, u(l3)))
	az = *I(p.Add(a, v(u(l3))+4))
	q = Fn29558(m, ay, az, l0)
	a = m.M
	if o|q != 0 {
		goto j
	}
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	H = Fn29555(m, aA, aB, l1)
	a = m.M
	aC = *I(p.Add(a, u(l3)))
	aD = *I(p.Add(a, v(u(l3))+4))
	K = Fn29555(m, aC, aD, l0)
	a = m.M
	if H == K {
		goto k
	}
	d = base.B2i32(H < K)
a:
	m.G0 = h + 16
	aP = m.G0
	k = aP - 16
	m.G0 = k
	aQ = *I(p.Add(a, u(l3)))
	aR = *I(p.Add(a, v(u(l3))+4))
	r = Fn29558(m, aQ, aR, l2)
	a = m.M
	aS = *I(p.Add(a, u(l3)))
	aT = *I(p.Add(a, v(u(l3))+4))
	s = Fn29558(m, aS, aT, l1)
	a = m.M
	if r|s != 0 {
		goto l
	}
	aU = *I(p.Add(a, u(l3)))
	aV = *I(p.Add(a, v(u(l3))+4))
	N = Fn29555(m, aU, aV, l2)
	a = m.M
	aW = *I(p.Add(a, u(l3)))
	aX = *I(p.Add(a, v(u(l3))+4))
	O = Fn29555(m, aW, aX, l1)
	a = m.M
	if N == O {
		goto m
	}
	c = base.B2i32(N < O)
b:
	m.G0 = k + 16
	if d != 0 {
		goto n
	}
	Q = 0
	if c == Q {
		g = Q
		goto e
	}
	R = b + 72
	S = l1 + 16
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = bO
	t = l1 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	T = l2 + 16
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(S))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bQ
	U = l2 + 24
	base.MemoryCopy(m, t, U, i(52))
	bR = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(T))) = bR
	bS = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = bS
	base.MemoryCopy(m, U, b+8, i(52))
	V = 1
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	ba = *I(p.Add(a, u(l3)))
	bb = *I(p.Add(a, v(u(l3))+4))
	w = Fn29558(m, ba, bb, l1)
	a = m.M
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l3))+4))
	x = Fn29558(m, bc, bd, l0)
	a = m.M
	if w|x != 0 {
		goto o
	}
	be = *I(p.Add(a, u(l3)))
	bf = *I(p.Add(a, v(u(l3))+4))
	W = Fn29555(m, be, bf, l1)
	a = m.M
	bg = *I(p.Add(a, u(l3)))
	bh = *I(p.Add(a, v(u(l3))+4))
	X = Fn29555(m, bg, bh, l0)
	a = m.M
	if W == X {
		goto p
	}
	e = base.B2i32(W < X)
c:
	m.G0 = l + 16
	if e == 0 {
		g = V
		goto e
	}
	Z = l1 + 8
	aa = b + 72
	ab = l0 + 16
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bU
	ac = l0 + 24
	base.MemoryCopy(m, b+8, ac, i(52))
	ad = l1 + 16
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(ab))) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bW
	base.MemoryCopy(m, ac, t, i(52))
	bX = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ad))) = bX
	bY = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(Z))) = bY
	base.MemoryCopy(m, t, b+8, i(52))
	g = V
e:
	m.G0 = b + 80
	return g
j:
	if o != 0 {
		goto f
	}
	aF = *I(p.Add(a, u(l3)))
	aG = *I(p.Add(a, v(u(l3))+4))
	aH = Fn29555(m, aF, aG, l1)
	a = m.M
	if aH != -1 {
		goto f
	}
	d = 1
	goto a
k:
	aE = Fn31539(m, h+15, l1, l0)
	a = m.M
	d = aE
	goto a
f:
	if q != 0 {
		goto q
	}
	aI = *I(p.Add(a, u(l3)))
	aJ = *I(p.Add(a, v(u(l3))+4))
	aK = Fn29555(m, aI, aJ, l0)
	a = m.M
	if aK == -1 {
		d = 0
		goto a
	}
q:
	if o != q {
		d = base.B2i32(o < q)
		goto a
	}
	aL = *I(p.Add(a, v(u(l3))+4))
	D = Fn29558(m, aL, l1, l0)
	a = m.M
	if D == 0 {
		aM = Fn31539(m, h+15, l1, l0)
		a = m.M
		d = aM
		goto a
	}
	aN = *I(p.Add(a, v(u(l3))+4))
	L = Fn29558(m, aN, l0, l1)
	a = m.M
	if D != 0-L {
		aO = Fn31539(m, h+15, l1, l0)
		a = m.M
		d = aO
		goto a
	}
	d = base.B2i32(L < D)
	goto a
l:
	if r != 0 {
		goto g
	}
	aZ = *I(p.Add(a, u(l3)))
	a0 = *I(p.Add(a, v(u(l3))+4))
	a1 = Fn29555(m, aZ, a0, l2)
	a = m.M
	if a1 != -1 {
		goto g
	}
	c = 1
	goto b
m:
	aY = Fn31539(m, k+15, l2, l1)
	a = m.M
	c = aY
	goto b
g:
	if s != 0 {
		goto r
	}
	a2 = *I(p.Add(a, u(l3)))
	a3 = *I(p.Add(a, v(u(l3))+4))
	a4 = Fn29555(m, a2, a3, l1)
	a = m.M
	if a4 == -1 {
		c = 0
		goto b
	}
r:
	if r != s {
		c = base.B2i32(r < s)
		goto b
	}
	a5 = *I(p.Add(a, v(u(l3))+4))
	E = Fn29558(m, a5, l2, l1)
	a = m.M
	if E == 0 {
		a6 = Fn31539(m, k+15, l2, l1)
		a = m.M
		c = a6
		goto b
	}
	a7 = *I(p.Add(a, v(u(l3))+4))
	P = Fn29558(m, a7, l1, l2)
	a = m.M
	if E != 0-P {
		a8 = Fn31539(m, k+15, l2, l1)
		a = m.M
		c = a8
		goto b
	}
	c = base.B2i32(P < E)
	goto b
n:
	y = l0 + 24
	z = l0 + 8
	if c == 0 {
		goto s
	}
	ae = b + 72
	af = l0 + 16
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = b0
	base.MemoryCopy(m, b+8, y, i(52))
	ag = l2 + 16
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(af))) = b1
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(z))) = b2
	ah = l2 + 24
	base.MemoryCopy(m, y, ah, i(52))
	b3 = *J(p.Add(a, u(ae)))
	*J(p.Add(a, u(ag))) = b3
	b4 = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = b4
	base.MemoryCopy(m, ah, b+8, i(52))
	g = 1
	goto e
o:
	if w != 0 {
		goto h
	}
	bj = *I(p.Add(a, u(l3)))
	bk = *I(p.Add(a, v(u(l3))+4))
	bl = Fn29555(m, bj, bk, l1)
	a = m.M
	if bl != -1 {
		goto h
	}
	e = 1
	goto c
p:
	bi = Fn31539(m, l+15, l1, l0)
	a = m.M
	e = bi
	goto c
h:
	if x != 0 {
		goto t
	}
	bm = *I(p.Add(a, u(l3)))
	bn = *I(p.Add(a, v(u(l3))+4))
	bo = Fn29555(m, bm, bn, l0)
	a = m.M
	if bo == -1 {
		e = 0
		goto c
	}
t:
	if w != x {
		e = base.B2i32(w < x)
		goto c
	}
	bp = *I(p.Add(a, v(u(l3))+4))
	F = Fn29558(m, bp, l1, l0)
	a = m.M
	if F == 0 {
		bq = Fn31539(m, l+15, l1, l0)
		a = m.M
		e = bq
		goto c
	}
	br = *I(p.Add(a, v(u(l3))+4))
	Y = Fn29558(m, br, l0, l1)
	a = m.M
	if F != 0-Y {
		bs = Fn31539(m, l+15, l1, l0)
		a = m.M
		e = bs
		goto c
	}
	e = base.B2i32(Y < F)
	goto c
s:
	ai = b + 72
	aj = l0 + 16
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = b6
	base.MemoryCopy(m, b+8, y, i(52))
	ak = l1 + 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(aj))) = b7
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(z))) = b8
	A = l1 + 24
	base.MemoryCopy(m, y, A, i(52))
	b9 = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(ak))) = b9
	ca = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l1))+8)) = ca
	base.MemoryCopy(m, A, b+8, i(52))
	al = 1
	bt = m.G0
	n = bt - 16
	m.G0 = n
	bu = *I(p.Add(a, u(l3)))
	bv = *I(p.Add(a, v(u(l3))+4))
	B = Fn29558(m, bu, bv, l2)
	a = m.M
	bw = *I(p.Add(a, u(l3)))
	bx = *I(p.Add(a, v(u(l3))+4))
	C = Fn29558(m, bw, bx, l1)
	a = m.M
	if B|C != 0 {
		goto u
	}
	by = *I(p.Add(a, u(l3)))
	bz = *I(p.Add(a, v(u(l3))+4))
	am = Fn29555(m, by, bz, l2)
	a = m.M
	bA = *I(p.Add(a, u(l3)))
	bB = *I(p.Add(a, v(u(l3))+4))
	an = Fn29555(m, bA, bB, l1)
	a = m.M
	if am == an {
		goto v
	}
	f = base.B2i32(am < an)
d:
	m.G0 = n + 16
	if f == 0 {
		g = al
		goto e
	}
	ap = b + 72
	aq = l1 + 8
	ar = l1 + 16
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = cc
	base.MemoryCopy(m, b+8, A, i(52))
	as = l2 + 16
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(ar))) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(aq))) = ce
	at = l2 + 24
	base.MemoryCopy(m, A, at, i(52))
	cf = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(as))) = cf
	cg = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = cg
	base.MemoryCopy(m, at, b+8, i(52))
	g = al
	goto e
u:
	if B != 0 {
		goto i
	}
	bD = *I(p.Add(a, u(l3)))
	bE = *I(p.Add(a, v(u(l3))+4))
	bF = Fn29555(m, bD, bE, l2)
	a = m.M
	if bF != -1 {
		goto i
	}
	f = 1
	goto d
v:
	bC = Fn31539(m, n+15, l2, l1)
	a = m.M
	f = bC
	goto d
i:
	if C != 0 {
		goto w
	}
	bG = *I(p.Add(a, u(l3)))
	bH = *I(p.Add(a, v(u(l3))+4))
	bI = Fn29555(m, bG, bH, l1)
	a = m.M
	if bI == -1 {
		f = 0
		goto d
	}
w:
	if B != C {
		f = base.B2i32(B < C)
		goto d
	}
	bJ = *I(p.Add(a, v(u(l3))+4))
	G = Fn29558(m, bJ, l2, l1)
	a = m.M
	if G == 0 {
		bK = Fn31539(m, n+15, l2, l1)
		a = m.M
		f = bK
		goto d
	}
	bL = *I(p.Add(a, v(u(l3))+4))
	ao = Fn29558(m, bL, l1, l2)
	a = m.M
	if G != 0-ao {
		bM = Fn31539(m, n+15, l2, l1)
		a = m.M
		f = bM
		goto d
	}
	f = base.B2i32(ao < G)
	goto d
}
func Fn33470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, P, Q, h, R, k, l, n, d, o, q, r, S, T, s i
	var t, w, x, y, e, f, z, A, B, C, D, E, F, g, G, U i
	var V, H, I, K, L, N, c i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	O = m.G0
	b = O - 80
	m.G0 = b
	P = Fn33469(m, l3, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = Fn33469(m, l3, l2, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if P != 0 {
		goto c
	}
	k = 0
	if h == k {
		c = k
		goto a
	}
	l = b + 72
	n = l1 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = X
	d = l1 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	o = l2 + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = Z
	q = l2 + 24
	base.MemoryCopy(m, d, q, i(52))
	aa = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(o))) = aa
	ab = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = ab
	base.MemoryCopy(m, q, b+8, i(52))
	r = 1
	S = Fn33469(m, l3, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = r
		goto a
	}
	s = l1 + 8
	t = b + 72
	w = l0 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ad
	x = l0 + 24
	base.MemoryCopy(m, b+8, x, i(52))
	y = l1 + 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(w))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	base.MemoryCopy(m, x, d, i(52))
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(y))) = ag
	ah = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(s))) = ah
	base.MemoryCopy(m, d, b+8, i(52))
	c = r
a:
	m.G0 = b + 80
	return c
b:
	return 0
c:
	e = l0 + 24
	f = l0 + 8
	if h != 0 {
		z = b + 72
		A = l0 + 16
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = aj
		base.MemoryCopy(m, b+8, e, i(52))
		B = l2 + 16
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
		*J(p.Add(a, u(A))) = ak
		al = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*J(p.Add(a, u(f))) = al
		C = l2 + 24
		base.MemoryCopy(m, e, C, i(52))
		am = *J(p.Add(a, u(z)))
		*J(p.Add(a, u(B))) = am
		an = *J(p.Add(a, v(u(b))+64))
		*J(p.Add(a, v(u(l2))+8)) = an
		base.MemoryCopy(m, C, b+8, i(52))
		c = 1
		goto a
	}
	D = b + 72
	E = l0 + 16
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ap
	base.MemoryCopy(m, b+8, e, i(52))
	F = l1 + 16
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(f))) = ar
	g = l1 + 24
	base.MemoryCopy(m, e, g, i(52))
	as = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(F))) = as
	at = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l1))+8)) = at
	base.MemoryCopy(m, g, b+8, i(52))
	G = 1
	U = Fn33469(m, l3, l2, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		c = G
		goto a
	}
	H = b + 72
	I = l1 + 8
	K = l1 + 16
	au = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = av
	base.MemoryCopy(m, b+8, g, i(52))
	L = l2 + 16
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(K))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(I))) = ax
	N = l2 + 24
	base.MemoryCopy(m, g, N, i(52))
	ay = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(L))) = ay
	az = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = az
	base.MemoryCopy(m, N, b+8, i(52))
	c = G
	goto a
}
func Fn35215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, s, N, O, P, Q, R, S, T, U, V, W, t, c, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, w, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay, az, aA, aB i
	var aC, k, l i
	var y, z, A, B, e, f, n, g, h, o, q, r, aD, aE, C, aF d
	var aG, aH, E, F, G, H, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR d
	var aS d
	var K, aT j
	_ = aA
	L = m.G0
	b = L - 144
	m.G0 = b
	s = 1
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	z = *D(p.Add(a, u(l1)))
	if base.F64_lt(y, z) != 0 {
		l = s
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	B = *D(p.Add(a, v(u(l1))+16))
	if base.F64_lt(A, B) != 0 {
		l = s
		goto b
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	f = *D(p.Add(a, v(u(l2))+16))
	if base.F64_lt(f, e) != 0 {
		goto e
	}
	n = f
f:
	g = *D(p.Add(a, v(u(l2))+8))
	h = *D(p.Add(a, u(l2)))
	if base.F64_lt(h, g) != 0 {
		goto g
	}
	o = h
h:
	if base.F64_lt(e, f) != 0 {
		goto i
	}
	q = f
j:
	if base.F64_lt(g, h) != 0 {
		goto k
	}
	r = h
l:
	if l0 == 0 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	aD = m.T0[O].(func(*base.Module, i) d)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 120, 4)))
	aE = m.T0[R].(func(*base.Module, i) d)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = aE
	*D(p.Add(a, v(u(b))+128)) = aD
	*I(p.Add(a, v(u(b))+120)) = 10845028
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 104, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *D(p.Add(a, u(l1)))
	if V == 0 {
		goto n
	}
	aF = *D(p.Add(a, v(u(l1))+24))
	aG = *D(p.Add(a, v(u(l1))+8))
	aH = *D(p.Add(a, v(u(l1))+16))
	E = aG
	F = C
	G = aF
	H = aH
o:
	*D(p.Add(a, v(u(b))+88)) = H
	*D(p.Add(a, v(u(b))+80)) = F
	t = 10841228
	*I(p.Add(a, v(u(b))+64)) = t
	*D(p.Add(a, v(u(b))+112)) = G
	*D(p.Add(a, v(u(b))+104)) = E
	c = 10841320
	*I(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+96)) = c
	*D(p.Add(a, v(u(b))+32)) = q
	*D(p.Add(a, v(u(b))+24)) = r
	*I(p.Add(a, v(u(b))+8)) = t
	*D(p.Add(a, v(u(b))+56)) = n
	*D(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+40)) = c
	X = Fn35229(m, b+120, b+64, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
c:
	l = k
b:
	m.G0 = b + 144
	return l
e:
	n = e
	goto f
g:
	o = g
	goto h
i:
	q = e
	goto j
k:
	r = g
	goto l
a:
	az = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	if az == 0 {
		goto p
	}
	m.ExcPending = 1
d:
	return 0
n:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 148, 4)))
	aI = m.T0[aa].(func(*base.Module, i, d) d)(m, l0, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *D(p.Add(a, v(u(l1))+16))
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 148, 4)))
	aK = m.T0[ad].(func(*base.Module, i, d) d)(m, l0, aJ)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aL = *D(p.Add(a, v(u(l1))+8))
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 148, 4)))
	aM = m.T0[ag].(func(*base.Module, i, d) d)(m, l0, aL)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *D(p.Add(a, v(u(l1))+24))
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 148, 4)))
	aO = m.T0[aj].(func(*base.Module, i, d) d)(m, l0, aN)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+88)) = aK
	*D(p.Add(a, v(u(b))+80)) = aI
	*I(p.Add(a, v(u(b))+64)) = 10841468
	*D(p.Add(a, v(u(b))+112)) = aO
	*D(p.Add(a, v(u(b))+104)) = aM
	w = 10841392
	*I(p.Add(a, v(u(b))+72)) = w
	*I(p.Add(a, v(u(b))+96)) = w
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 148, 4)))
	aP = m.T0[am].(func(*base.Module, i, d) d)(m, l0, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 148, 4)))
	aQ = m.T0[ap].(func(*base.Module, i, d) d)(m, l0, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 148, 4)))
	aR = m.T0[as].(func(*base.Module, i, d) d)(m, l0, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 148, 4)))
	aS = m.T0[av].(func(*base.Module, i, d) d)(m, l0, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+32)) = aQ
	*D(p.Add(a, v(u(b))+24)) = aP
	*I(p.Add(a, v(u(b))+8)) = 10841468
	*D(p.Add(a, v(u(b))+56)) = aS
	*D(p.Add(a, v(u(b))+48)) = aR
	x = 10841392
	*I(p.Add(a, v(u(b))+16)) = x
	*I(p.Add(a, v(u(b))+40)) = x
	ax = Fn35229(m, b+120, b+64, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = ax
	goto c
m:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = K
	*I(p.Add(a, v(u(b))+120)) = 10845028
	E = y
	F = z
	G = A
	H = B
	goto o
p:
	m.G0 = b
	aA = Fn9042(m, i(aT))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	k = 0
	goto c
}
func Fn36247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, av, h, aw, ax, o, ay, az, q, aA, aB, H, aC, aD, K i
	var aE, aF, aG, aH, aI, aJ, aK, aL, D, aM, aN, L, aO, d, aP, k i
	var aQ, aR, r, aS, aT, s, aU, aV, N, aW, aX, O, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, E, a6, a7, P, a8, c, Q, R, S, t, T, U i
	var V, a9, l, ba, bb, w, bc, bd, x, be, bf, W, bg, bh, X, bi i
	var bj, bk, bl, bm, bn, bo, bp, F, bq, br, Y, bs, e, Z, aa, ab i
	var ac, ad, y, z, ae, af, ag, ah, ai, aj, ak, A, al, bt, n, bu i
	var bv, B, bw, bx, C, by, bz, am, bA, bB, an, bC, bD, bE, bF, bG i
	var bH, bI, bJ, G, bK, bL, ao, bM, f, ap, aq, ar, as, at, g i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 j
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	au = m.G0
	b = au - 80
	m.G0 = b
	av = m.G0
	h = av - 16
	m.G0 = h
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	o = Fn29558(m, aw, ax, l1)
	a = m.M
	ay = *I(p.Add(a, u(l3)))
	az = *I(p.Add(a, v(u(l3))+4))
	q = Fn29558(m, ay, az, l0)
	a = m.M
	if o|q != 0 {
		goto j
	}
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	H = Fn29555(m, aA, aB, l1)
	a = m.M
	aC = *I(p.Add(a, u(l3)))
	aD = *I(p.Add(a, v(u(l3))+4))
	K = Fn29555(m, aC, aD, l0)
	a = m.M
	if H == K {
		goto k
	}
	d = base.B2i32(H < K)
a:
	m.G0 = h + 16
	aP = m.G0
	k = aP - 16
	m.G0 = k
	aQ = *I(p.Add(a, u(l3)))
	aR = *I(p.Add(a, v(u(l3))+4))
	r = Fn29558(m, aQ, aR, l2)
	a = m.M
	aS = *I(p.Add(a, u(l3)))
	aT = *I(p.Add(a, v(u(l3))+4))
	s = Fn29558(m, aS, aT, l1)
	a = m.M
	if r|s != 0 {
		goto l
	}
	aU = *I(p.Add(a, u(l3)))
	aV = *I(p.Add(a, v(u(l3))+4))
	N = Fn29555(m, aU, aV, l2)
	a = m.M
	aW = *I(p.Add(a, u(l3)))
	aX = *I(p.Add(a, v(u(l3))+4))
	O = Fn29555(m, aW, aX, l1)
	a = m.M
	if N == O {
		goto m
	}
	c = base.B2i32(N < O)
b:
	m.G0 = k + 16
	if d != 0 {
		goto n
	}
	Q = 0
	if c == Q {
		g = Q
		goto e
	}
	R = b + 72
	S = l1 + 16
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = bO
	t = l1 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	T = l2 + 16
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(S))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bQ
	U = l2 + 24
	base.MemoryCopy(m, t, U, i(52))
	bR = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(T))) = bR
	bS = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = bS
	base.MemoryCopy(m, U, b+8, i(52))
	V = 1
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	ba = *I(p.Add(a, u(l3)))
	bb = *I(p.Add(a, v(u(l3))+4))
	w = Fn29558(m, ba, bb, l1)
	a = m.M
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l3))+4))
	x = Fn29558(m, bc, bd, l0)
	a = m.M
	if w|x != 0 {
		goto o
	}
	be = *I(p.Add(a, u(l3)))
	bf = *I(p.Add(a, v(u(l3))+4))
	W = Fn29555(m, be, bf, l1)
	a = m.M
	bg = *I(p.Add(a, u(l3)))
	bh = *I(p.Add(a, v(u(l3))+4))
	X = Fn29555(m, bg, bh, l0)
	a = m.M
	if W == X {
		goto p
	}
	e = base.B2i32(W < X)
c:
	m.G0 = l + 16
	if e == 0 {
		g = V
		goto e
	}
	Z = l1 + 8
	aa = b + 72
	ab = l0 + 16
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bU
	ac = l0 + 24
	base.MemoryCopy(m, b+8, ac, i(52))
	ad = l1 + 16
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(ab))) = bV
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bW
	base.MemoryCopy(m, ac, t, i(52))
	bX = *J(p.Add(a, u(aa)))
	*J(p.Add(a, u(ad))) = bX
	bY = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(Z))) = bY
	base.MemoryCopy(m, t, b+8, i(52))
	g = V
e:
	m.G0 = b + 80
	return g
j:
	if o != 0 {
		goto f
	}
	aF = *I(p.Add(a, u(l3)))
	aG = *I(p.Add(a, v(u(l3))+4))
	aH = Fn29555(m, aF, aG, l1)
	a = m.M
	if aH != -1 {
		goto f
	}
	d = 1
	goto a
k:
	aE = Fn31539(m, h+15, l1, l0)
	a = m.M
	d = aE
	goto a
f:
	if q != 0 {
		goto q
	}
	aI = *I(p.Add(a, u(l3)))
	aJ = *I(p.Add(a, v(u(l3))+4))
	aK = Fn29555(m, aI, aJ, l0)
	a = m.M
	if aK == -1 {
		d = 0
		goto a
	}
q:
	if o != q {
		d = base.B2i32(q < o)
		goto a
	}
	aL = *I(p.Add(a, v(u(l3))+4))
	D = Fn29558(m, aL, l1, l0)
	a = m.M
	if D == 0 {
		aM = Fn31539(m, h+15, l1, l0)
		a = m.M
		d = aM
		goto a
	}
	aN = *I(p.Add(a, v(u(l3))+4))
	L = Fn29558(m, aN, l0, l1)
	a = m.M
	if D != 0-L {
		aO = Fn31539(m, h+15, l1, l0)
		a = m.M
		d = aO
		goto a
	}
	d = base.B2i32(D < L)
	goto a
l:
	if r != 0 {
		goto g
	}
	aZ = *I(p.Add(a, u(l3)))
	a0 = *I(p.Add(a, v(u(l3))+4))
	a1 = Fn29555(m, aZ, a0, l2)
	a = m.M
	if a1 != -1 {
		goto g
	}
	c = 1
	goto b
m:
	aY = Fn31539(m, k+15, l2, l1)
	a = m.M
	c = aY
	goto b
g:
	if s != 0 {
		goto r
	}
	a2 = *I(p.Add(a, u(l3)))
	a3 = *I(p.Add(a, v(u(l3))+4))
	a4 = Fn29555(m, a2, a3, l1)
	a = m.M
	if a4 == -1 {
		c = 0
		goto b
	}
r:
	if r != s {
		c = base.B2i32(s < r)
		goto b
	}
	a5 = *I(p.Add(a, v(u(l3))+4))
	E = Fn29558(m, a5, l2, l1)
	a = m.M
	if E == 0 {
		a6 = Fn31539(m, k+15, l2, l1)
		a = m.M
		c = a6
		goto b
	}
	a7 = *I(p.Add(a, v(u(l3))+4))
	P = Fn29558(m, a7, l1, l2)
	a = m.M
	if E != 0-P {
		a8 = Fn31539(m, k+15, l2, l1)
		a = m.M
		c = a8
		goto b
	}
	c = base.B2i32(E < P)
	goto b
n:
	y = l0 + 24
	z = l0 + 8
	if c == 0 {
		goto s
	}
	ae = b + 72
	af = l0 + 16
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = bZ
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = b0
	base.MemoryCopy(m, b+8, y, i(52))
	ag = l2 + 16
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(af))) = b1
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(z))) = b2
	ah = l2 + 24
	base.MemoryCopy(m, y, ah, i(52))
	b3 = *J(p.Add(a, u(ae)))
	*J(p.Add(a, u(ag))) = b3
	b4 = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = b4
	base.MemoryCopy(m, ah, b+8, i(52))
	g = 1
	goto e
o:
	if w != 0 {
		goto h
	}
	bj = *I(p.Add(a, u(l3)))
	bk = *I(p.Add(a, v(u(l3))+4))
	bl = Fn29555(m, bj, bk, l1)
	a = m.M
	if bl != -1 {
		goto h
	}
	e = 1
	goto c
p:
	bi = Fn31539(m, l+15, l1, l0)
	a = m.M
	e = bi
	goto c
h:
	if x != 0 {
		goto t
	}
	bm = *I(p.Add(a, u(l3)))
	bn = *I(p.Add(a, v(u(l3))+4))
	bo = Fn29555(m, bm, bn, l0)
	a = m.M
	if bo == -1 {
		e = 0
		goto c
	}
t:
	if w != x {
		e = base.B2i32(x < w)
		goto c
	}
	bp = *I(p.Add(a, v(u(l3))+4))
	F = Fn29558(m, bp, l1, l0)
	a = m.M
	if F == 0 {
		bq = Fn31539(m, l+15, l1, l0)
		a = m.M
		e = bq
		goto c
	}
	br = *I(p.Add(a, v(u(l3))+4))
	Y = Fn29558(m, br, l0, l1)
	a = m.M
	if F != 0-Y {
		bs = Fn31539(m, l+15, l1, l0)
		a = m.M
		e = bs
		goto c
	}
	e = base.B2i32(F < Y)
	goto c
s:
	ai = b + 72
	aj = l0 + 16
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = b6
	base.MemoryCopy(m, b+8, y, i(52))
	ak = l1 + 16
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(aj))) = b7
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(z))) = b8
	A = l1 + 24
	base.MemoryCopy(m, y, A, i(52))
	b9 = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(ak))) = b9
	ca = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l1))+8)) = ca
	base.MemoryCopy(m, A, b+8, i(52))
	al = 1
	bt = m.G0
	n = bt - 16
	m.G0 = n
	bu = *I(p.Add(a, u(l3)))
	bv = *I(p.Add(a, v(u(l3))+4))
	B = Fn29558(m, bu, bv, l2)
	a = m.M
	bw = *I(p.Add(a, u(l3)))
	bx = *I(p.Add(a, v(u(l3))+4))
	C = Fn29558(m, bw, bx, l1)
	a = m.M
	if B|C != 0 {
		goto u
	}
	by = *I(p.Add(a, u(l3)))
	bz = *I(p.Add(a, v(u(l3))+4))
	am = Fn29555(m, by, bz, l2)
	a = m.M
	bA = *I(p.Add(a, u(l3)))
	bB = *I(p.Add(a, v(u(l3))+4))
	an = Fn29555(m, bA, bB, l1)
	a = m.M
	if am == an {
		goto v
	}
	f = base.B2i32(am < an)
d:
	m.G0 = n + 16
	if f == 0 {
		g = al
		goto e
	}
	ap = b + 72
	aq = l1 + 8
	ar = l1 + 16
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = cb
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = cc
	base.MemoryCopy(m, b+8, A, i(52))
	as = l2 + 16
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(ar))) = cd
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(aq))) = ce
	at = l2 + 24
	base.MemoryCopy(m, A, at, i(52))
	cf = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(as))) = cf
	cg = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = cg
	base.MemoryCopy(m, at, b+8, i(52))
	g = al
	goto e
u:
	if B != 0 {
		goto i
	}
	bD = *I(p.Add(a, u(l3)))
	bE = *I(p.Add(a, v(u(l3))+4))
	bF = Fn29555(m, bD, bE, l2)
	a = m.M
	if bF != -1 {
		goto i
	}
	f = 1
	goto d
v:
	bC = Fn31539(m, n+15, l2, l1)
	a = m.M
	f = bC
	goto d
i:
	if C != 0 {
		goto w
	}
	bG = *I(p.Add(a, u(l3)))
	bH = *I(p.Add(a, v(u(l3))+4))
	bI = Fn29555(m, bG, bH, l1)
	a = m.M
	if bI == -1 {
		f = 0
		goto d
	}
w:
	if B != C {
		f = base.B2i32(C < B)
		goto d
	}
	bJ = *I(p.Add(a, v(u(l3))+4))
	G = Fn29558(m, bJ, l2, l1)
	a = m.M
	if G == 0 {
		bK = Fn31539(m, n+15, l2, l1)
		a = m.M
		f = bK
		goto d
	}
	bL = *I(p.Add(a, v(u(l3))+4))
	ao = Fn29558(m, bL, l1, l2)
	a = m.M
	if G != 0-ao {
		bM = Fn31539(m, n+15, l2, l1)
		a = m.M
		f = bM
		goto d
	}
	f = base.B2i32(G < ao)
	goto d
}
func Fn36421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, P, Q, h, R, k, l, n, d, o, q, r, S, T, s i
	var t, w, x, y, e, f, z, A, B, C, D, E, F, g, G, U i
	var V, H, I, K, L, N, c i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	O = m.G0
	b = O - 80
	m.G0 = b
	P = Fn36420(m, l3, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = Fn36420(m, l3, l2, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if P != 0 {
		goto c
	}
	k = 0
	if h == k {
		c = k
		goto a
	}
	l = b + 72
	n = l1 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = X
	d = l1 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	o = l2 + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = Z
	q = l2 + 24
	base.MemoryCopy(m, d, q, i(52))
	aa = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(o))) = aa
	ab = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = ab
	base.MemoryCopy(m, q, b+8, i(52))
	r = 1
	S = Fn36420(m, l3, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = r
		goto a
	}
	s = l1 + 8
	t = b + 72
	w = l0 + 16
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = ad
	x = l0 + 24
	base.MemoryCopy(m, b+8, x, i(52))
	y = l1 + 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(w))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	base.MemoryCopy(m, x, d, i(52))
	ag = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(y))) = ag
	ah = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(s))) = ah
	base.MemoryCopy(m, d, b+8, i(52))
	c = r
a:
	m.G0 = b + 80
	return c
b:
	return 0
c:
	e = l0 + 24
	f = l0 + 8
	if h != 0 {
		z = b + 72
		A = l0 + 16
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ai
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = aj
		base.MemoryCopy(m, b+8, e, i(52))
		B = l2 + 16
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
		*J(p.Add(a, u(A))) = ak
		al = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*J(p.Add(a, u(f))) = al
		C = l2 + 24
		base.MemoryCopy(m, e, C, i(52))
		am = *J(p.Add(a, u(z)))
		*J(p.Add(a, u(B))) = am
		an = *J(p.Add(a, v(u(b))+64))
		*J(p.Add(a, v(u(l2))+8)) = an
		base.MemoryCopy(m, C, b+8, i(52))
		c = 1
		goto a
	}
	D = b + 72
	E = l0 + 16
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ap
	base.MemoryCopy(m, b+8, e, i(52))
	F = l1 + 16
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(f))) = ar
	g = l1 + 24
	base.MemoryCopy(m, e, g, i(52))
	as = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(F))) = as
	at = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l1))+8)) = at
	base.MemoryCopy(m, g, b+8, i(52))
	G = 1
	U = Fn36420(m, l3, l2, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		c = G
		goto a
	}
	H = b + 72
	I = l1 + 8
	K = l1 + 16
	au = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = av
	base.MemoryCopy(m, b+8, g, i(52))
	L = l2 + 16
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(K))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, u(I))) = ax
	N = l2 + 24
	base.MemoryCopy(m, g, N, i(52))
	ay = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(L))) = ay
	az = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l2))+8)) = az
	base.MemoryCopy(m, N, b+8, i(52))
	c = G
	goto a
}
func Fn36684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, q, R, r, S, T, V, W, X, Y, Z, k, s, t, w i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, x, y, aj, ak, al, am, an i
	var ao, ap, z, A, C, aq, ar, as, at, au, av, aw, ax, ay, D, l i
	var az, aA, aB, aC, n, E, F, G, H, K, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, L, N, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, e, aZ, O, a0, a1, o, f, a2, P, a3, g i
	var h, d, a4 j
	_, _, _, _ = ab, ac, ar, as
	Q = m.G0
	c = Q - 64
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(R) < 2 {
		F = q
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 132, 4)))
	h = m.T0[T].(func(*base.Module, i) j)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8964, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 72, 4)))
	if Z == 3 {
		goto i
	}
	k = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	w = 0
	if t != 0 {
		g = w
		goto b
	}
	if v(h) < 2147483648 {
		goto j
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 107, 1))))
	if aa != 1 {
		goto k
	}
	ab = Fn65654(m, h, c+32, 10)
	a = m.M
l:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 664, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = af
	*I(p.Add(a, u(c))) = 111883
	*I(p.Add(a, v(u(c))+4)) = c + 32
	Fn52178(m, 1411, 0, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	g = 1
b:
	m.G0 = c + 64
	return g
e:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(H)
	*I(p.Add(a, v(u(c))+44)) = H
	*I(p.Add(a, v(u(c))+40)) = 15060140
	*J(p.Add(a, v(u(c))+32)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 144, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, K, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8964, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 72, 4)))
	if aK != 3 {
		goto m
	}
	aL = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aL)
n:
	o = 1
f:
	f = c + 32
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if a2 != 1 {
		goto o
	}
	P = 0
	*I(p.Add(a, v(u(f))+12)) = P
	*B(p.Add(a, v(u(f))+16)) = b(P)
	a3 = *I(p.Add(a, u(f)))
	Fn9058(m, a3)
	a = m.M
	*J(p.Add(a, u(f))) = 0
o:
	g = o
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4))) = 2147483647
	G = F
	goto e
a:
	return 0
j:
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4))) = u(h)
	x = *I(p.Add(a, v(u(l0))+128))
	if u(x) < 3 {
		n = k
		E = x
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	d = m.T0[ak].(func(*base.Module, i) j)(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8964, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 72, 4)))
	if ap == 3 {
		goto p
	}
	z = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		g = w
		goto b
	}
	if v(d) < 8 {
		goto q
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 107, 1))))
	if aq != 1 {
		goto r
	}
	ar = Fn65654(m, d, c+32, 10)
	a = m.M
s:
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 664, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = av
	*I(p.Add(a, v(u(c))+16)) = 125390
	*I(p.Add(a, v(u(c))+20)) = c + 32
	Fn52178(m, 1411, 0, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	ay = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ay)
	g = 1
	goto b
k:
	ac = Fn65654(m, h, c+32, -10)
	a = m.M
	goto l
g:
	if 1 < u(E) {
		G = n
		goto e
	}
	F = n
	goto d
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 946, 1))) = b(base.B2i32(3 < v(d)))
	D = base.I32_wrap_i64(d)
	l = 1
	az = D & l
	*B(p.Add(a, v(u(l0))+944)) = b(az)
	aA = i(u(D)>>(uint(l)%32)) & l
	*B(p.Add(a, v(u(l0))+945)) = b(aA)
	if v(d) < 4 {
		goto t
	}
	aB = 0
	*B(p.Add(a, v(u(l0))+945)) = b(aB)
t:
	aC = *I(p.Add(a, v(u(l0))+128))
	n = z
	E = aC
	goto g
r:
	as = Fn65654(m, d, c+32, -10)
	a = m.M
	goto s
h:
	if aW == 0 {
		o = N
		goto f
	}
	a1 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a1)
	goto n
c:
	aY = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 32
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aZ != 1 {
		goto u
	}
	O = 0
	*I(p.Add(a, v(u(e))+12)) = O
	*B(p.Add(a, v(u(e))+16)) = b(O)
	a0 = *I(p.Add(a, u(e)))
	Fn9058(m, a0)
	a = m.M
	*J(p.Add(a, u(e))) = 0
u:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
m:
	aM = *I(p.Add(a, v(u(l0))+116))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	N = 0
	if L != 0 {
		o = N
		goto f
	}
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 664, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l0))+940))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 944, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 945, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 946, 1))))
	aW = Fn36676(m, l1, aF, aQ, aS, aT, aU, aV, l0+948)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto h
	goto h
}
func Fn37878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, c, z, A, C, E, F, G, q, H, f, K, L, N, O, P i
	var Q, R, S, T, U, r, V, s, W, X, Y, t, Z, w, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, e i
	var x, ak, al, g, h d
	var k, l, n, o, am j
	_ = ae
	y = m.G0
	c = y - 176
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	q = m.T0[G].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(q)
	f = 0
	if q != 0 {
		e = f
		goto b
	}
	if l0 != 0 {
		goto e
	}
	x = d(0)
	g = x
	h = x
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = h
	*D(p.Add(a, v(u(c))+160)) = g
	*D(p.Add(a, v(u(c))+152)) = h
	*D(p.Add(a, v(u(c))+144)) = g
	*D(p.Add(a, v(u(c))+136)) = h
	*D(p.Add(a, v(u(c))+128)) = g
	*I(p.Add(a, v(u(c))+120)) = 10888904
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = f
	}
b:
	m.G0 = c + 176
	return e
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ab)
	e = f
	goto b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(ai)
	e = 0
	goto b
a:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto k
	}
	m.ExcPending = 1
	goto c
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	ak = m.T0[L].(func(*base.Module, i) d)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 120, 4)))
	al = m.T0[P].(func(*base.Module, i) d)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = ak
	h = al
	goto f
h:
	n = 9221120237041090560
	*J(p.Add(a, v(u(c))+88)) = n
	*J(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, v(u(c))+64)) = 10841468
	*J(p.Add(a, v(u(c))+112)) = n
	*J(p.Add(a, v(u(c))+104)) = n
	t = 10841392
	*I(p.Add(a, v(u(c))+72)) = t
	*I(p.Add(a, v(u(c))+96)) = t
	Fn35141(m, l1, l0, c+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = o
	*J(p.Add(a, v(u(c))+24)) = o
	*I(p.Add(a, v(u(c))+8)) = 10841468
	*J(p.Add(a, v(u(c))+56)) = o
	*J(p.Add(a, v(u(c))+48)) = o
	w = 10841392
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+40)) = w
	Fn35141(m, l2, l0, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn37845(m, c+120, c+64, c+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto i
g:
	k = 9221120237041090560
	*J(p.Add(a, v(u(c))+88)) = k
	*J(p.Add(a, v(u(c))+80)) = k
	*I(p.Add(a, v(u(c))+64)) = 10841228
	*J(p.Add(a, v(u(c))+112)) = k
	*J(p.Add(a, v(u(c))+104)) = k
	r = 10841320
	*I(p.Add(a, v(u(c))+72)) = r
	*I(p.Add(a, v(u(c))+96)) = r
	Fn35141(m, l1, l0, c+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+24)) = l
	*I(p.Add(a, v(u(c))+8)) = 10841228
	*J(p.Add(a, v(u(c))+56)) = l
	*J(p.Add(a, v(u(c))+48)) = l
	s = 10841320
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, v(u(c))+40)) = s
	Fn35141(m, l2, l0, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn37845(m, c+120, c+64, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(X)
	e = f
	goto b
k:
	m.G0 = c
	ae = Fn9042(m, i(am))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	Fn25233(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	e = 1
	goto b
j:
	return 0
}
func Fn40852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, bb, c, G, q, bc, an, bd, be, ao, bf, bg, bh, ap, aq, ar i
	var bi, as, at, au, av, bj, z, H, aw, ax, e, n, g, f, bk, bl i
	var bm, bn, bo, ay, az, aA, bp, bq, aB, aC, aD, br, aE, aF, bs, aG i
	var aH, aI, aJ, A, aK, bt, aL, aM, r, aN, bu, bv, bw, aO, bx, by i
	var bz, bA, bB, U, aP, bC, aQ, aR, K, bD, k, bE, aS, aT, V, aU i
	var bF, bG, bH, bI, bJ, W, X, Y, bK, s, bL, bM, bN, bO, L, aV i
	var N, Z, aa, ab, bP, t, bQ, bR, bS, bT, O, aW, P, ac, bU, l i
	var bV, aX, aY, ad, aZ, bW, bX, bY, bZ, b0, ae, af, b1, w, b2, b3 i
	var b4, b5, Q, R, a0, S, ag, ah, b6, x, b7, b8, b9, ca, C, ai i
	var aj, T, E, cb, cc, o, ak, cd, ce, cf, cg, a1, ch, a2, ci, cj i
	var a3, al, a4, a5, a6, y, ck, a7, a8, a9, cl, h, ba i
	var am, cm, cn, co, cp, cq, cr, cs, ct, cu, cv j
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL d
	F = 0
	bb = m.G0
	c = bb - 224
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if G == F {
		h = F
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 1))))
	if bc != 1 {
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bd = *I(p.Add(a, v(u(q))+56))
	if an == bd {
		goto q
	}
p:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 81, 1))))
	if be != 1 {
		h = F
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bf = *I(p.Add(a, v(u(q))+60))
	if ao+1 < bf {
		h = F
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	as = ao
	at = l0 + 8
	au = bg
	av = bh
r:
	bj = *I(p.Add(a, v(u(q))+60))
	z = base.B2i32(bj <= as+1)
	H = at
	aw = au
	ax = av
s:
	e = c + 200
	n = l3 + 56
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = am
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 192, 4)))
	f = *I(p.Add(a, v(u(n))+188))
	bk = *I(p.Add(a, v(u(n))+164))
	bl = *I(p.Add(a, v(u(n))+168))
	if bk|bl != 0 {
		goto t
	}
	bm = *I(p.Add(a, u(n)))
	if bm != 2 {
		goto u
	}
	*I(p.Add(a, u(e))) = 2
	bn = i(*B(p.Add(a, v(u(n))+153)))
	if bn != 0 {
		goto v
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bo = Fn29628(m, f, z)
	a = m.M
	ay = 1
	if g == ay {
		goto w
	}
	az = ay
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = az
	*I(p.Add(a, v(u(e))+12)) = bo
	aA = l3 + 64
	bp = Fn30018(m, ax, aA)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bp)
	bq = Fn30018(m, aw, aA)
	a = m.M
	aB = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aB))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aB))
	*B(p.Add(a, v(u(e))+10)) = b(bq)
c:
	r = 0
	aN = *I(p.Add(a, u(l0)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 81, 1))))
	if bu != 1 {
		h = r
		goto a
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	bw = *I(p.Add(a, v(u(aN))+60))
	if bv+1 < bw {
		h = r
		goto a
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if G == 1 {
		goto y
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if bx != 1 {
		h = r
		goto a
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if by&1 == 0 {
		goto h
	}
	h = r
a:
	m.G0 = c + 224
	return h
q:
	ap = l0 + 8
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 81, 1))))
	if bi != 1 {
		z = 0
		H = ap
		aw = aq
		ax = ar
		goto s
	}
	as = an
	at = ap
	au = aq
	av = ar
	goto r
t:
	A = 1
	*I(p.Add(a, v(u(e))+4)) = A
	aK = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aK))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aK))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == A))
	bt = base.B2i32(f == A)
	*B(p.Add(a, v(u(e))+9)) = b(bt)
	if f == A {
		goto z
	}
	aL = A
A:
	if z != 0 {
		goto B
	}
	aM = 1
C:
	*I(p.Add(a, u(e))) = aM
	goto c
u:
	bs = Fn29628(m, f, z)
	a = m.M
	aG = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aG))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aG))
	*I(p.Add(a, u(e))) = bs
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aH))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aH))
	aI = 1
	if g == aI {
		goto D
	}
	aJ = aI
E:
	*I(p.Add(a, v(u(e))+4)) = aJ
	goto c
v:
	aC = 1
	if g == aC {
		goto F
	}
	aD = aC
G:
	*I(p.Add(a, v(u(e))+4)) = aD
	br = Fn29628(m, f, z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = br
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aE))
	aF = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aF))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aF))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aE))
	goto c
w:
	az = 3
	goto x
F:
	aD = 3
	goto G
D:
	aJ = 3
	goto E
z:
	aL = 3
	goto A
B:
	aM = aL
	goto C
h:
	base.MemoryCopy(m, c+40, l2, i(160))
	bB = *I(p.Add(a, u(n)))
	if u(bB) < 2 {
		goto H
	}
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(U)
	if aO&U != 0 {
		goto I
	}
	aP = U
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = aP
	bC = i(*B(p.Add(a, v(u(e))+11)))
	a3 = bC
K:
	al = base.B2i32(G != 1)
	a4 = 4
	a5 = l3 + al<<(uint(a4)%32)
	co = *J(p.Add(a, base.MemoryEA(m, v(u(a5+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = co
	a6 = 104
	y = l3 + al*56
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(y+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 8))) = cp
	ba = 112
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(y+ba)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ba)), 0, 8))) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(y+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = cr
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(y+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = cs
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	a7 = 3
	*I(p.Add(a, v(u(c))+72)) = a7
	if G != 1 {
		goto L
	}
	a8 = a3
M:
	if a8&1 != 0 {
		goto N
	}
	a9 = a4
O:
	*I(p.Add(a, v(u(c))+56)) = a9
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = cv
	Fn35744(m, l4, c+40)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto P
	}
	h = al&aO ^ 1
	goto a
y:
	bz = i(*B(p.Add(a, v(u(e))+9)))
	if bz != 1 {
		h = r
		goto a
	}
	bA = i(*B(p.Add(a, v(u(e))+10)))
	if bA&1 != 0 {
		h = r
		goto a
	}
	goto h
H:
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = cn
	aQ = i(*B(p.Add(a, v(u(e))+11)))
	if aQ != 1 {
		goto Q
	}
	aR = c + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bD = m.G0
	k = bD - 32
	m.G0 = k
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bE != 0 {
		goto i
	}
	aS = *I(p.Add(a, v(u(l1))+12))
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = cw
	cx = *D(p.Add(a, v(u(aS))+8))
	*D(p.Add(a, v(u(k))+16)) = cx
	aT = l1 + 16
	V = 0
R:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(aU+-8)), 0, 8)))
	*D(p.Add(a, v(u(k))+8)) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(aU+-16)), 0, 8)))
	*D(p.Add(a, u(k))) = cz
	bF = Fn30112(m, k+16, k)
	a = m.M
	if bF == 0 {
		goto j
	}
	bG = *I(p.Add(a, u(l1)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 68, 4)))
	if u(bH) <= u(V) {
		goto j
	}
	Fn30232(m, aT)
	a = m.M
	V = V + 1
	goto R
I:
	aP = 4
	goto J
k:
	E = c + 16
	if ai != 0 {
		goto l
	}
	if T != aj {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
b:
	cb = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = cb
	cc = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = cc
	*I(p.Add(a, v(u(c))+12)) = 0
	o = c + 40
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	if u(ak+-1) < 2 {
		goto S
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	if 1 < u(cd+-1) {
		goto T
	}
S:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(o))+16)) = ce
T:
	cf = base.B2i32(ak != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 1))) = b(cf)
	if ak != 3 {
		goto U
	}
	*I(p.Add(a, v(u(o))+32)) = 4
U:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	switch cg + -2 {
	case 0:
		goto V
	case 1:
		a1 = 4
		goto m
	default:
	}
W:
	ch = *I(p.Add(a, v(u(c))+72))
	a2 = 4
	ci = *I(p.Add(a, v(u(c))+136))
	cj = base.B2i32(ch == a2) & base.B2i32(ci == a2)
	*B(p.Add(a, v(u(c))+132)) = b(cj)
	a3 = aQ
	goto K
Q:
	R = 0
	a0 = c + 24
	S = *I(p.Add(a, v(u(l1))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	b6 = m.G0
	x = b6 - 16
	m.G0 = x
	b7 = Fn29296(m, ah, S)
	a = m.M
	if b7 != 0 {
		C = R
		goto d
	}
	b8 = Fn29296(m, ah, ag)
	a = m.M
	if b8 != 0 {
		C = R
		goto d
	}
	b9 = Fn29296(m, S, ag)
	a = m.M
	if b9 != 0 {
		C = R
		goto d
	}
	cK = Fn40739(m, S, ah, a0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cK
	cL = Fn40739(m, S, ag, a0)
	a = m.M
	*D(p.Add(a, u(x))) = cL
	ca = Fn30049(m, x+8, x)
	a = m.M
	C = ca
d:
	m.G0 = x + 16
	ai = C
	aj = R
	T = C
	goto k
X:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Y = 0
	bK = m.G0
	s = bK - 16
	m.G0 = s
	bL = Fn29296(m, X, K)
	a = m.M
	if bL != 0 {
		L = Y
		goto e
	}
	bM = Fn29296(m, X, W)
	a = m.M
	if bM != 0 {
		L = Y
		goto e
	}
	bN = Fn29296(m, K, W)
	a = m.M
	if bN != 0 {
		L = Y
		goto e
	}
	cA = Fn40739(m, K, X, aR)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = cA
	cB = Fn40739(m, K, W, aR)
	a = m.M
	*D(p.Add(a, u(s))) = cB
	bO = Fn30049(m, s+8, s)
	a = m.M
	L = bO
e:
	m.G0 = s + 16
	aV = c + 24
	N = *I(p.Add(a, v(u(l1))+8))
	Z = *I(p.Add(a, v(u(l1))+12))
	aa = *I(p.Add(a, u(H)))
	ab = 0
	bP = m.G0
	t = bP - 16
	m.G0 = t
	bQ = Fn29296(m, aa, N)
	a = m.M
	if bQ != 0 {
		O = ab
		goto f
	}
	bR = Fn29296(m, aa, Z)
	a = m.M
	if bR != 0 {
		O = ab
		goto f
	}
	bS = Fn29296(m, N, Z)
	a = m.M
	if bS != 0 {
		O = ab
		goto f
	}
	cC = Fn40739(m, N, aa, aV)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = cC
	cD = Fn40739(m, N, Z, aV)
	a = m.M
	*D(p.Add(a, u(t))) = cD
	bT = Fn30049(m, t+8, t)
	a = m.M
	O = bT
f:
	m.G0 = t + 16
	aW = c + 24
	P = *I(p.Add(a, v(u(l1))+8))
	ac = *I(p.Add(a, v(u(l1))+12))
	bU = m.G0
	l = bU - 32
	m.G0 = l
	bV = i(*B(p.Add(a, v(u(l1))+32)))
	if bV != 0 {
		goto n
	}
	aX = *I(p.Add(a, v(u(l1))+12))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = cE
	cF = *D(p.Add(a, v(u(aX))+8))
	*D(p.Add(a, v(u(l))+16)) = cF
	aY = l1 + 16
	ad = 0
Y:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(aZ+-8)), 0, 8)))
	*D(p.Add(a, v(u(l))+8)) = cG
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(aZ+-16)), 0, 8)))
	*D(p.Add(a, u(l))) = cH
	bW = Fn30112(m, l+16, l)
	a = m.M
	if bW == 0 {
		goto o
	}
	bX = *I(p.Add(a, u(l1)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 68, 4)))
	if u(bY) <= u(ad) {
		goto o
	}
	Fn30232(m, aY)
	a = m.M
	ad = ad + 1
	goto Y
i:
	bJ = *I(p.Add(a, v(u(l1))+16))
	m.G0 = k + 32
	W = bJ + -24
	goto X
j:
	bI = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bI)
	goto i
Z:
	af = 0
	b1 = m.G0
	w = b1 - 16
	m.G0 = w
	b2 = Fn29296(m, ae, P)
	a = m.M
	if b2 != 0 {
		Q = af
		goto g
	}
	b3 = Fn29296(m, ae, ac)
	a = m.M
	if b3 != 0 {
		Q = af
		goto g
	}
	b4 = Fn29296(m, P, ac)
	a = m.M
	if b4 != 0 {
		Q = af
		goto g
	}
	cI = Fn40739(m, P, ae, aW)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = cI
	cJ = Fn40739(m, P, ac, aW)
	a = m.M
	*D(p.Add(a, u(w))) = cJ
	b5 = Fn30049(m, w+8, w)
	a = m.M
	Q = b5
g:
	m.G0 = w + 16
	ai = L
	aj = Q
	T = O
	goto k
n:
	b0 = *I(p.Add(a, v(u(l1))+16))
	m.G0 = l + 32
	ae = b0 + -24
	goto Z
o:
	bZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bZ)
	goto n
l:
	if aj*T == -1 {
		goto aa
	}
	if ai == -1 {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto b
aa:
	if T == -1 {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto b
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto b
ac:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto b
m:
	*I(p.Add(a, v(u(o))+96)) = a1
	goto W
V:
	a1 = 1
	goto m
L:
	a8 = ck
	goto M
N:
	a9 = a7
	goto O
P:
	return 0
}
func Fn42928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, c, ah, ai, aj, ak, al, am, an, ao, ap, r, aq, ar, as, at i
	var au, l, av, n, B, aw, ax, s, ay, az, aA, aB, aC i
	var L, aD, C, t, N, b, f, O, e, P, g, Q, R, o, S, E d
	var T, U, w, aE, h, aF, aG, aH, aI, x, V, aJ, k, q, W, X d
	var y, Y, F, G, Z, aa, H, aK, ab, ac, ad, z, ae, aL, af, A d
	var aM, K, aN j
	_, _, _, _ = at, au, aB, aC
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = base.AtomicLoad32_8u(m, i(0), i(18376144))
	if ah&1 != 0 {
		goto e
	}
	ai = Fn8947(m, 18376144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376136, 8))) = 4609753056924675352
	Fn8949(m, 18376144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = base.AtomicLoad32_8u(m, i(0), i(18376160))
	if al&1 != 0 {
		goto f
	}
	am = Fn8947(m, 18376160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376152, 8))) = 4614256656552045848
	Fn8949(m, 18376160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ap = 0
	aD = *D(p.Add(a, base.MemoryEA(m, 0, 18376136, 8)))
	C = base.F64_abs(base.F64_div(L, aD))
	if base.F64_gt(base.F64_add(C, d(-1e-10)), d(1)) == ap {
		goto h
	}
	r = Fn41819(m, c+16, -20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 412316860500
	*I(p.Add(a, v(u(c))+4)) = 582841
	*I(p.Add(a, u(c))) = 245512
	Fn41820(m, r, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_le(base.F64_abs(L), d(1e-10)) == 0 {
		goto k
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = t
	A = d(0)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = A
l:
	m.G0 = c + 32
	return
i:
	as = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10891920
	at = Fn8971(m, r+8)
	a = m.M
	au = Fn8959(m, r)
	a = m.M
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
k:
	N = d(1)
	if base.F64_gt(C, N) != 0 {
		goto m
	}
	b = C
n:
	if base.F64_le(base.F64_abs(t), d(1e-10)) != 0 {
		goto o
	}
	if base.F64_lt(base.F64_abs(base.F64_add(b, d(-1))), d(1e-10)) == 0 {
		goto p
	}
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	K = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(j(v(K)>>32)) & 2147483647
	if u(l) < 1072693248 {
		goto q
	}
	if l+-1072693248|base.I32_wrap_i64(K) != 0 {
		goto r
	}
	w = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
c:
	aE = *D(p.Add(a, base.MemoryEA(m, 0, 18376152, 8)))
	h = base.F64_mul(w, d(0.5))
	av = m.G0
	n = av - 16
	m.G0 = n
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto s
	}
	if u(B) < 1044381696 {
		x = h
		goto d
	}
	aF = Fn11988(m, h, d(0), 0)
	a = m.M
	x = aF
d:
	m.G0 = n + 16
	V = base.F64_mul(aE, x)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = V
	aJ = *D(p.Add(a, u(l3)))
	if base.F64_lt(aJ, d(0)) == 0 {
		goto l
	}
	A = base.F64_neg(V)
	goto b
m:
	b = N
	goto n
p:
	ax = 0
	k = *D(p.Add(a, base.MemoryEA(m, 0, 18376152, 8)))
	q = base.F64_mul(base.F64_abs(base.F64_sub(base.F64_div(k, t), base.F64_div(t, k))), d(0.5))
	W = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(b, b)))
	X = d(-1)
	y = base.F64_div(W, base.F64_add(base.F64_add(b, W), X))
	Y = base.F64_mul(y, base.F64_add(base.F64_div(d(2), b), X))
	F = base.F64_mul(Y, Y)
	G = base.F64_sub(y, F)
	Z = base.F64_mul(q, q)
	aa = base.F64_add(F, Z)
	H = base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(q, G), base.F64_sqrt(base.F64_sub(base.F64_mul(base.F64_mul(G, Z), G), base.F64_mul(aa, base.F64_sub(base.F64_mul(y, y), F)))))), aa)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = H
	aK = *D(p.Add(a, u(l2)))
	if base.F64_lt(aK, d(0)) == ax {
		ac = H
		goto t
	}
	ab = base.F64_neg(H)
	*D(p.Add(a, u(l4))) = ab
	ac = ab
t:
	ad = base.F64_abs(base.F64_div(ac, k))
	z = base.F64_sub(d(1), base.F64_mul(ad, base.F64_add(ad, base.F64_add(q, q))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = z
	if base.F64_lt(z, d(-1e-10)) == 0 {
		goto u
	}
	s = Fn41819(m, c+16, -20)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 429496729709
	*I(p.Add(a, v(u(c))+4)) = 582841
	*I(p.Add(a, u(c))) = 245512
	Fn41820(m, s, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto v
	}
	goto j
q:
	if 1071644671 < u(l) {
		goto w
	}
	if u(l+-1048576) < 1044381696 {
		U = b
		goto g
	}
	f = base.F64_mul(b, b)
	w = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto c
r:
	w = base.F64_div(d(0), base.F64_sub(b, b))
	goto c
g:
	w = U
	goto c
w:
	O = d(1)
	e = base.F64_mul(base.F64_sub(O, base.F64_abs(b)), d(0.5))
	P = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), O))
	g = base.F64_sqrt(e)
	if u(l) < 1072640819 {
		goto x
	}
	Q = base.F64_add(base.F64_mul(g, P), g)
	E = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(Q, Q), d(-6.123233995736766e-17)))
y:
	if K < 0 {
		goto z
	}
	T = E
A:
	U = T
	goto g
x:
	R = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	S = base.F64_div(base.F64_sub(e, base.F64_mul(o, o)), base.F64_add(g, o))
	E = base.F64_add(base.F64_sub(base.F64_sub(R, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(g, g), P), base.F64_sub(d(6.123233995736766e-17), base.F64_add(S, S)))), R)
	goto y
z:
	T = base.F64_neg(E)
	goto A
s:
	if !(u(B) < 2146435072) {
		x = base.F64_sub(h, h)
		goto d
	}
	aw = Fn11984(m, h, n)
	a = m.M
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	aI = Fn11988(m, aG, aH, aw&1)
	a = m.M
	x = aI
	goto d
u:
	ae = d(0)
	if base.F64_lt(z, ae) != 0 {
		A = ae
		goto b
	}
	aL = *D(p.Add(a, u(l3)))
	if base.F64_lt(aL, d(0)) != 0 {
		goto B
	}
	af = k
C:
	A = base.F64_mul(base.F64_sqrt(z), af)
	goto b
v:
	aA = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	aB = Fn8971(m, s+8)
	a = m.M
	aC = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
B:
	af = base.F64_neg(k)
	goto C
}
func Fn44974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var g u
	a := m.M
	var as, d, at, au, av, aw, ax, w, ay, az, aA, h, aB, aC, V, x i
	var aD, W, aE, aF, aG, aH, X, aI, Y, Z, aJ, aK, aL, aM, aa, aN i
	var aO, aP, ab, q, l, aQ, ac, y, ad, z, aR, aS, aT, aU, ae, aV i
	var r, n, aW, af, A, ag, C, aX, aY, aZ, ah, s, o, a0, ai, D i
	var aj, E, a1, a2, a3, a4, ak, a5, a6, c, a7, a8, F, al, a9, G i
	var am, e, an, H, ba, bb, bc, ao, f, bd, K, L, be, bf, N, ap i
	var t, aq, O, ar, P, bg, Q, R, bh, S, T, bi, bj, bk, bl, bm i
	var bn, bo i
	var bp, bq j
	_, _, _, _, _, _, _, _, _, _, _ = aA, aF, aK, aO, aS, aY, a2, a6, bi, bl, bn
	as = m.G0
	d = as - 32
	m.G0 = d
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 1))))
	if at&2 != 0 {
		goto n
	}
	au = *I(p.Add(a, v(u(l1))+v(k[37])))
	if au != 0 {
		goto f
	}
n:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6925, 1))))
	if av != 0 {
		goto f
	}
	aw = *I(p.Add(a, v(u(l1))+1792))
	if aw != 1 {
		goto c
	}
	ax = 0
	*B(p.Add(a, v(u(l1))+1816)) = b(ax)
	*I(p.Add(a, v(u(l1))+1792)) = 3
c:
	m.G0 = d + 32
	return
f:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6924, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(w)
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	aA = Fn9559(m, az+4, ay)
	a = m.M
	bp = *J(p.Add(a, v(u(l1))+v(k[38])))
	h = *I(p.Add(a, v(u(l1))+v(k[37])))
	if h == -1 {
		goto g
	}
	if h < 1 {
		goto o
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aC = *I(p.Add(a, v(u(l0))+36))
	if aC < 0 {
		goto p
	}
	V = l0 + 40
q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(V+h<<2)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aD&15 != 0 {
		goto r
	}
	W = 0
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aE == W {
		goto s
	}
r:
	aF = Fn9547(m, x, 0)
	a = m.M
s:
	Fn44968(m, l0, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+40))
	X = l0 + 40
	aI = *I(p.Add(a, v(u(l0))+36))
	if aI < 0 {
		goto t
	}
	Y = X
u:
	Z = h << 2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y+Z)), 0, 4)))
	aK = Fn9514(m, aJ+28)
	a = m.M
	aL = *I(p.Add(a, v(u(l0))+40))
	aM = *I(p.Add(a, v(u(l0))+36))
	if aM < 0 {
		goto v
	}
	aa = X
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aa+Z)), 0, 4)))
	aO = Fn9550(m, aN)
	a = m.M
	aP = 0
	ab = *I(p.Add(a, k[39]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aP)
	q = ab + 4
x:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ac = 0
	y = l & 2147483647
	if y == 1 {
		goto y
	}
	ad = l + -1
z:
	if y == 2147483647 {
		goto A
	}
	z = ad
B:
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(l), base.Ui32(z)))
	if l != aR {
		goto x
	}
	if z != 0 {
		goto h
	}
	if aQ != 0 {
		goto C
	}
	if -1 < l {
		goto h
	}
C:
	aS = Fn9368(m, q, y)
	a = m.M
h:
	if w&1 == 0 {
		goto d
	}
b:
	if bp < 9131138316486228043 {
		goto c
	}
	c = Fn9626(m, d+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = 0
	al = Fn64572(m, a8, 65536, F, F)
	a = m.M
	if al == F {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 2
D:
	a9 = *I(p.Add(a, u(c)))
	G = 0
	am = Fn64572(m, a9, 2, G, G)
	a = m.M
	if am == G {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 13693
E:
	e = 0
F:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[40]))), 0, 1))))
	if an == 47 {
		goto i
	}
	if an == 92 {
		goto i
	}
	e = e + -1
	goto F
d:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6925, 1))))
	if a3 != 1 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(l1))+1792))
	if a4 != 0 {
		goto G
	}
	ak = 508
H:
	a5 = 0
	a6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0+ak, i(0), 4))), base.Ui32(i(1))))
	*B(p.Add(a, v(u(l1))+v(k[41]))) = b(a5)
	goto b
g:
	aZ = 0
	ah = *I(p.Add(a, k[39]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aZ)
	s = ah + 4
I:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ai = 0
	D = o & 2147483647
	if D == 1 {
		goto J
	}
	aj = o + -1
K:
	if D == 2147483647 {
		goto L
	}
	E = aj
M:
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(o), base.Ui32(E)))
	if o != a1 {
		goto I
	}
	if E != 0 {
		goto j
	}
	if a0 != 0 {
		goto N
	}
	if -1 < o {
		goto j
	}
N:
	a2 = Fn9368(m, s, D)
	a = m.M
j:
	if w&1 != 0 {
		goto b
	}
	goto d
o:
	if h != -2 {
		goto g
	}
	Fn44969(m, l0, l1, d+31)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	ae = *I(p.Add(a, k[39]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(aU)
	aV = i(*B(p.Add(a, v(u(d))+31)))
	r = ae + 4
O:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	af = 0
	A = n & 2147483647
	if A == 1 {
		goto P
	}
	ag = n + -1
Q:
	if A == 2147483647 {
		goto R
	}
	C = ag
S:
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(n), base.Ui32(C)))
	if n != aX {
		goto O
	}
	if C != 0 {
		goto k
	}
	if aW != 0 {
		goto T
	}
	if -1 < n {
		goto k
	}
T:
	aY = Fn9368(m, r, A)
	a = m.M
k:
	if aV == 0 {
		goto d
	}
	goto b
p:
	V = aB
	goto q
a:
	return
t:
	Y = aH
	goto u
v:
	aa = aL
	goto w
y:
	ad = ac
	goto z
A:
	z = ac
	goto B
P:
	ag = af
	goto Q
R:
	C = af
	goto S
J:
	aj = ai
	goto K
L:
	E = ai
	goto M
G:
	ak = 512
	goto H
i:
	H = 0
	if e != -18 {
		f = H
		goto e
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[42]))), 0, 1))))
	if ba != 112 {
		f = H
		goto e
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[43]))), 0, 1))))
	if bb != 108 {
		f = H
		goto e
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[44]))), 0, 1))))
	if bc == 95 {
		goto U
	}
	ao = 0
V:
	f = ao
e:
	if f == 0 {
		goto l
	}
	bd = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, bd, 512, K, K)
	a = m.M
	if L == K {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = f
	be = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = be
l:
	bf = *I(p.Add(a, u(c)))
	N = 0
	ap = Fn64572(m, bf, 128, N, N)
	a = m.M
	if ap == N {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 266
W:
	t = 34
X:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[45]))), 0, 1))))
	if aq == 47 {
		goto m
	}
	if aq == 92 {
		goto m
	}
	O = -1
	ar = t + O
	if ar != O {
		t = ar
		goto X
	}
	P = O
Y:
	bg = *I(p.Add(a, u(c)))
	Q = 0
	R = Fn64572(m, bg, 64, Q, Q)
	a = m.M
	if R == Q {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 33 - P
	*I(p.Add(a, u(R))) = P + 514529
Z:
	bh = *I(p.Add(a, u(c)))
	S = 0
	T = Fn64572(m, bh, 256, S, S)
	a = m.M
	if T == S {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 17
	*I(p.Add(a, u(T))) = 305619
aa:
	bi = Fn9627(m, c, 13693, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto ab
	}
	bn = Fn9629(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
U:
	ao = 305676
	goto V
ab:
	bk = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bl = Fn9629(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
m:
	P = t
	goto Y
}
func Fn45054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ac, s, ad, d, ae, y, F, G, K, L, N, z, af, ag, ah, ai i
	var aj, ak, O, t, A, w, o, C, e, f, P, al, Q, x, am, an i
	var R, c, D, S, q, r, E, T, U, ao, ap, V, aq, ar, W, as i
	var at, X, Y, au, av, aw, j, k, ax, ay, l, az, aA, Z, aa, aB i
	var g, aC, n, ab, aD i
	_, _ = aj, am
	ac = l6
	s = 0
	ad = m.G0
	d = ad - 48
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(s)
	ae = 256
	*H(p.Add(a, v(u(l0))+36)) = h(ae)
	*I(p.Add(a, v(u(l0))+32)) = s
	*J(p.Add(a, v(u(l0))+24)) = -4294967296
	*H(p.Add(a, v(u(l0))+20)) = h(ac)
	*J(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l4
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = l2
	y = 16
	F = 32
	G = l0 + F
	*I(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = l2
	K = l0 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = i(u(l2+7) >> 3)
	L = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	N = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = N
	z = l2 << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = z
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18380740, 4)))
	ag = Fn52147(m, af, y, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+24)) = ag
	if z == 0 {
		goto i
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	base.MemoryFill(m, ai, i(0), z)
i:
	aj = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto j
	}
	ak = *I(p.Add(a, v(u(l0))+32))
	base.MemoryFill(m, ak, i(0), l2)
j:
	O = *I(p.Add(a, v(u(l0))+4))
	if O != 0 {
		goto k
	}
	*I(p.Add(a, u(l0))) = 0
c:
	m.G0 = d + 48
	return l0
h:
	return 0
k:
	if l2 == 0 {
		goto l
	}
	base.MemoryCopy(m, O, l1, l2)
l:
	t = *I(p.Add(a, u(l0)))
	if l4 == 0 {
		n = t
		goto d
	}
	if t == 0 {
		n = t
		goto d
	}
	A = 0
	w = A
	o = A
	C = A
	e = t
m:
	f = l3 + o
	P = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Q = al + w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	am = base.B2i32(x != 20)
	if x != 20 {
		c = P
		D = P
		S = x
		goto n
	}
	if l4 == o {
		g = e
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	R = 1
	c = R
	D = R
	S = an
n:
	q = l4 - o
	r = S & 255
	E = r + -245
	if 10 < u(E) {
		goto e
	}
	T = i(1) << (uint(E) % 32)
	if T&1265 != 0 {
		goto f
	}
	if T&524 != 0 {
		goto o
	}
	if E != 1 {
		goto e
	}
	if u(q-c) < 2 {
		g = e
		goto a
	}
	U = f + c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 1, 1))))
	W = ao<<8 | ap
p:
	j = W
	k = c | 2
b:
	if x != 20 {
		l = e
		goto q
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, u(Q))) = b(ax)
	ay = *I(p.Add(a, u(l0)))
	l = ay
q:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az+C)), 0, 4))) = j
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA+w)), 0, 1))) = b(D)
	Z = k + o
	aa = w + 1
	if u(aa) < u(l) {
		w = aa
		o = Z
		C = C + 4
		e = l
		goto m
	}
	aB = i(*B(p.Add(a, v(u(l0))+37)))
	if aB != 1 {
		n = l
		goto d
	}
	if Z == l4 {
		n = l
		goto d
	}
	g = l
a:
	aC = 0
	*B(p.Add(a, v(u(l0))+37)) = b(aC)
	n = g
d:
	if l5 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	ab = i(u(n+7) >> 3)
	if ab == 0 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	base.MemoryCopy(m, aD, l5, ab)
	goto c
g:
	j = 0
	k = c
	goto b
r:
	X = q - c
	if D == 0 {
		goto s
	}
	if u(X) < 3 {
		g = e
		goto a
	}
	Y = f + c
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	j = au | av<<16
	k = c + 3
	goto b
f:
	if q == c {
		g = e
		goto a
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	j = at
	k = c + 1
	goto b
e:
	if 19 < u(r) {
		goto g
	}
	if i(1)<<(uint(r)%32)&917552 != 0 {
		goto f
	}
	if r == 15 {
		goto r
	}
	if r != 16 {
		goto g
	}
	if u(q-c) < 2 {
		g = e
		goto a
	}
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 2))))
	j = as
	k = c | 2
	goto b
o:
	if u(q-c) < 2 {
		g = e
		goto a
	}
	V = f + c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	W = aq<<8 | ar
	goto p
s:
	if u(X) < 2 {
		g = e
		goto a
	}
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 2))))
	j = aw
	k = c | 2
	goto b
}
func Fn45554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, c, t, aO, l, aP, aQ, G, aR, H, aS, K, aT, L, aU, aV i
	var aW, N, aX, O, aY, aZ, a0, P, a1, Q, a2, a3, d, e, a4, n i
	var a5, a6, R, a7, T, a8, U, a9, V, ba, bb, bc, W, bd, X, be i
	var bf, bg, Y, bh, Z, bi, bj, bk, aa, bl, ab, bm, ac, bn, ad, bo i
	var bp, bq, ae, br, af, bs, bt, bu, ag, bv, ah, bw, bx, by, ai, bz i
	var aj, bA, ak, bB, al, bC, bD, bE, am, bF, an, bG, bH, bI, ao, bJ i
	var ap, bK, bL, aq, bM, ar, as, at, z, g, A, C, D, E, F, bN i
	var bO, au, bP, w, av, bQ, aw, bR, bS, bT, ax, bU, x, h, k, o i
	var bV, bW, bX, bY, ay, bZ, b0, b1, b2, az, b3, b4, b5, b6, b7, aA i
	var b8, b9, ca, cb, cc, aB, cd, ce, cf, q, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, cq, cr, aC, f, r, cs, ct, cu, cv, aD, cw, cx i
	var cy, cz, aE, cA, cB, cC, cD, cE, aF, cF, cG, cH, cI, cJ, aG, cK i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aH, aI, aJ, aK, s i
	var aL, aM i
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db j
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr j
	var ds, y, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE j
	aN = m.G0
	c = aN - 64
	m.G0 = c
	t = 1
	aO = base.I32_div_s(l1-l0, i(56))
	switch aO {
	case 0, 1:
		s = t
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	aq = l0 + 112
	Fn45552(m, l0, l0+56, aq)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	ar = l0 + 168
	if ar == l1 {
		s = t
		goto a
	}
	as = 0
	z = aq
	A = ar
	D = as
	F = as
	at = z
	g = A
	C = D
	E = F
g:
	bN = Fn45551(m, g, at)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN == 0 {
		aI = E
		goto h
	}
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	y = 0
	*J(p.Add(a, u(g))) = y
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 8)))
	*J(p.Add(a, v(u(g))+12)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = dt
	du = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = du
	*J(p.Add(a, v(u(g))+28)) = y
	au = g + 8
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = bP
	w = 0
	*I(p.Add(a, u(au))) = w
	av = g + 20
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, u(av))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = bQ
	aw = g + 36
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = bR
	*I(p.Add(a, u(aw))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ds
	bS = *I(p.Add(a, v(u(g))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = bS
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bT
	ax = g + 52
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = bU
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = dv
	*I(p.Add(a, u(ax))) = w
	*J(p.Add(a, v(u(g))+44)) = y
	x = C
i:
	h = l0 + x
	k = h + 168
	o = h + 112
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bV {
		goto j
	}
	bW = *I(p.Add(a, u(k)))
	bX = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
j:
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(k))) = dw
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(h+120)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = bY
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))) = b(ay)
	*B(p.Add(a, u(o))) = b(ay)
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 23, 1))))
	if -1 < bZ {
		goto k
	}
	b0 = *I(p.Add(a, v(u(k))+12))
	b1 = *I(p.Add(a, v(u(k))+20))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
k:
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(h+124)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 8))) = dx
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h+132)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = b2
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 23, 1))) = b(az)
	*B(p.Add(a, v(u(o))+12)) = b(az)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = b3
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 39, 1))))
	if -1 < b4 {
		goto l
	}
	b5 = *I(p.Add(a, v(u(k))+28))
	b6 = *I(p.Add(a, v(u(k))+36))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
l:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(h+140)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+196)), 0, 8))) = dy
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(h+148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+204)), 0, 4))) = b7
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 39, 1))) = b(aA)
	*B(p.Add(a, v(u(o))+28)) = b(aA)
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = b8
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 55, 1))))
	if -1 < b9 {
		goto m
	}
	ca = *I(p.Add(a, v(u(k))+44))
	cb = *I(p.Add(a, v(u(k))+52))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
m:
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+212)), 0, 8))) = dz
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+220)), 0, 4))) = cc
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 55, 1))) = b(aB)
	*B(p.Add(a, v(u(o))+44)) = b(aB)
	if x != -112 {
		goto n
	}
	f = l0
o:
	r = c + 8
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < cs {
		goto p
	}
	ct = *I(p.Add(a, u(f)))
	cu = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
p:
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(f))) = dB
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = cv
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))) = b(aD)
	*B(p.Add(a, u(r))) = b(aD)
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < cw {
		goto q
	}
	cx = *I(p.Add(a, v(u(f))+12))
	cy = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
q:
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = dC
	aL = 28
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = cz
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 23, 1))) = b(aE)
	*B(p.Add(a, v(u(r))+12)) = b(aE)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = cA
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 39, 1))))
	if -1 < cB {
		goto r
	}
	cC = *I(p.Add(a, v(u(f))+28))
	cD = *I(p.Add(a, v(u(f))+36))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
r:
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+aL)), 0, 8))) = dD
	aM = 44
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4))) = cE
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 39, 1))) = b(aF)
	*B(p.Add(a, v(u(r))+28)) = b(aF)
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = cF
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if -1 < cG {
		goto s
	}
	cH = *I(p.Add(a, v(u(f))+44))
	cI = *I(p.Add(a, v(u(f))+52))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
s:
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+aM)), 0, 8))) = dE
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4))) = cJ
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 55, 1))) = b(aG)
	*B(p.Add(a, v(u(r))+44)) = b(aG)
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < cK {
		goto t
	}
	cL = *I(p.Add(a, v(u(c))+52))
	cM = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
t:
	cN = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < cN {
		goto u
	}
	cO = *I(p.Add(a, v(u(c))+36))
	cP = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, cO, cP&2147483647)
	a = m.M
u:
	cQ = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < cQ {
		goto v
	}
	cR = *I(p.Add(a, v(u(c))+20))
	cS = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, cR, cS&2147483647)
	a = m.M
v:
	cT = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cT {
		goto w
	}
	cU = *I(p.Add(a, v(u(c))+8))
	cV = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
w:
	aH = E + 1
	if aH == 8 {
		goto x
	}
	aI = aH
h:
	aJ = 56
	aK = g + aJ
	if aK != l1 {
		z = g
		A = aK
		D = C + aJ
		F = aI
		at = z
		g = A
		C = D
		E = F
		goto g
	}
	s = 1
a:
	m.G0 = c + 64
	return s
f:
	Fn45553(m, l0, l0+56, l0+112, l0+168, l1+-56)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	s = t
	goto a
e:
	d = l0 + 56
	e = l0 + 112
	Fn45552(m, l0, d, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	n = l1 + -56
	a5 = Fn45551(m, n, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		s = t
		goto a
	}
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(e))) = c5
	R = l0 + 120
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = l1 + -48
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(R))) = a8
	*J(p.Add(a, u(n))) = c4
	*I(p.Add(a, u(T))) = a7
	U = l0 + 132
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = l1 + -36
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(U))) = ba
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8)))
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8)))
	*J(p.Add(a, v(u(e))+12)) = c7
	*J(p.Add(a, v(u(n))+12)) = c6
	*I(p.Add(a, u(V))) = a9
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	*I(p.Add(a, v(u(e))+24)) = bc
	*I(p.Add(a, v(u(n))+24)) = bb
	W = l0 + 148
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = l1 + -20
	be = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(W))) = be
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8)))
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 8)))
	*J(p.Add(a, v(u(e))+28)) = c9
	*J(p.Add(a, v(u(n))+28)) = c8
	*I(p.Add(a, u(X))) = bd
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	*I(p.Add(a, v(u(e))+40)) = bg
	*I(p.Add(a, v(u(n))+40)) = bf
	Y = l0 + 164
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = l1 + -4
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Y))) = bi
	da = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 8)))
	*J(p.Add(a, v(u(e))+44)) = db
	*J(p.Add(a, v(u(n))+44)) = da
	*I(p.Add(a, u(Z))) = bh
	bj = Fn45551(m, e, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj == 0 {
		s = t
		goto a
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	dd = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = dd
	aa = l0 + 64
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = l0 + 120
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(aa))) = bm
	*J(p.Add(a, u(e))) = dc
	*I(p.Add(a, u(ab))) = bl
	ac = l0 + 76
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = l0 + 132
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ac))) = bo
	de = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
	df = *J(p.Add(a, v(u(e))+12))
	*J(p.Add(a, v(u(d))+12)) = df
	*J(p.Add(a, v(u(e))+12)) = de
	*I(p.Add(a, u(ad))) = bn
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bq = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(d))+24)) = bq
	*I(p.Add(a, v(u(e))+24)) = bp
	ae = l0 + 92
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = l0 + 148
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(ae))) = bs
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8)))
	dh = *J(p.Add(a, v(u(e))+28))
	*J(p.Add(a, v(u(d))+28)) = dh
	*J(p.Add(a, v(u(e))+28)) = dg
	*I(p.Add(a, u(af))) = br
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	bu = *I(p.Add(a, v(u(e))+40))
	*I(p.Add(a, v(u(d))+40)) = bu
	*I(p.Add(a, v(u(e))+40)) = bt
	ag = l0 + 108
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = l0 + 164
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ag))) = bw
	di = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 8)))
	dj = *J(p.Add(a, v(u(e))+44))
	*J(p.Add(a, v(u(d))+44)) = dj
	*J(p.Add(a, v(u(e))+44)) = di
	*I(p.Add(a, u(ah))) = bv
	bx = Fn45551(m, d, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx == 0 {
		s = t
		goto a
	}
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	dl = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l0))) = dl
	ai = l0 + 8
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = l0 + 64
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(ai))) = bA
	*J(p.Add(a, u(d))) = dk
	*I(p.Add(a, u(aj))) = bz
	ak = l0 + 20
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = l0 + 76
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(ak))) = bC
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	dn = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, v(u(l0))+12)) = dn
	*J(p.Add(a, v(u(d))+12)) = dm
	*I(p.Add(a, u(al))) = bB
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bE = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(l0))+24)) = bE
	*I(p.Add(a, v(u(d))+24)) = bD
	am = l0 + 36
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = l0 + 92
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(am))) = bG
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	dp = *J(p.Add(a, v(u(d))+28))
	*J(p.Add(a, v(u(l0))+28)) = dp
	*J(p.Add(a, v(u(d))+28)) = do
	*I(p.Add(a, u(an))) = bF
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bI = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, v(u(l0))+40)) = bI
	*I(p.Add(a, v(u(d))+40)) = bH
	ao = l0 + 52
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = l0 + 108
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ao))) = bK
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	dr = *J(p.Add(a, v(u(d))+44))
	*J(p.Add(a, v(u(l0))+44)) = dr
	*J(p.Add(a, v(u(d))+44)) = dq
	*I(p.Add(a, u(ap))) = bJ
	s = t
	goto a
d:
	Fn45552(m, l0, l0+56, l1+-56)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	s = t
	goto a
c:
	l = l1 + -56
	aP = Fn45551(m, l, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		s = t
		goto a
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l0))) = cX
	G = l0 + 8
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = l1 + -48
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(G))) = aS
	*J(p.Add(a, u(l))) = cW
	*I(p.Add(a, u(H))) = aR
	K = l0 + 20
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = l1 + -36
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = aU
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8)))
	*J(p.Add(a, v(u(l0))+12)) = cZ
	*J(p.Add(a, v(u(l))+12)) = cY
	*I(p.Add(a, u(L))) = aT
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = aW
	*I(p.Add(a, v(u(l))+24)) = aV
	N = l0 + 36
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = l1 + -20
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(N))) = aY
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 8)))
	*J(p.Add(a, v(u(l0))+28)) = c1
	*J(p.Add(a, v(u(l))+28)) = c0
	*I(p.Add(a, u(O))) = aX
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = a0
	*I(p.Add(a, v(u(l))+40)) = aZ
	P = l0 + 52
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = l1 + -4
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(P))) = a2
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 8)))
	*J(p.Add(a, v(u(l0))+44)) = c3
	*J(p.Add(a, v(u(l))+44)) = c2
	*I(p.Add(a, u(Q))) = a1
	s = t
	goto a
b:
	return 0
x:
	s = base.B2i32(g+56 == l1)
	goto a
y:
	f = l0 + aC + 168
	goto o
n:
	cd = Fn45551(m, c+8, h+56)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto z
	}
	aC = x + -56
	if cd != 0 {
		x = aC
		goto i
	}
	goto y
z:
	cf = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = c + 8
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 55, 1))))
	if -1 < cg {
		goto A
	}
	ch = *I(p.Add(a, v(u(q))+44))
	ci = *I(p.Add(a, v(u(q))+52))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
A:
	cj = i(*S(p.Add(a, v(u(q))+39)))
	if -1 < cj {
		goto B
	}
	ck = *I(p.Add(a, v(u(q))+28))
	cl = *I(p.Add(a, v(u(q))+36))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
B:
	cm = i(*S(p.Add(a, v(u(q))+23)))
	if -1 < cm {
		goto C
	}
	cn = *I(p.Add(a, v(u(q))+12))
	co = *I(p.Add(a, v(u(q))+20))
	Fn9018(m, cn, co&2147483647)
	a = m.M
C:
	cp = i(*S(p.Add(a, v(u(q))+11)))
	if -1 < cp {
		goto D
	}
	cq = *I(p.Add(a, u(q)))
	cr = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto b
}
func Fn45596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bA, O, aL, P, C, aM, Q, aN, o, aO, bB, D, bC, ae, aP, R i
	var aQ, bD, aR, E, aS, bE, af, bF, bG, bH, aT, ag, T, aU, ah, bI i
	var q, aV, aW, aX, bJ, F, bK, ai, aY, U, aZ, bL, a0, G, a1, bM i
	var aj, bN, bO, bP, r, c, a2, ak, al, a3, bQ, a4, a5, a6, bR, x i
	var a7, am, an, bS, ao, a8, a9, bT, bU, ap, ba, bb, aq, bc, H, bd i
	var bV, ar, as, be, f, J, K, bf, bg, bW, L, at, bX, V, bY, bh i
	var au, bZ, bi, av, s, h, bj, d, t, b0, bk, y, aw, W, b1, bl i
	var bm, b2, ax, e, j, b3, ay, b4, b5, X, b6, b7, az, b8, bn, b9 i
	var bo, aA, Y, ca, bp, aB, l, cb, bq, z, aC, Z, cc, cd, br, aD i
	var aa, ce, bs, bt, cf, aE, g, N, cg, k, ch, ci, ab, cj, ck, cl i
	var cm, bu, aF, ac, cn, bv, aG, bw, co, bx, cp, cq, by, aH, n, cr i
	var bz, A, aI, ad, cs, ct, cu, cv, cw, aJ, cx, cy, cz, aK, cA, cB i
	var cC, cD, cE, cF, w i
	_ = bI
	bA = m.G0
	O = bA - 16
	m.G0 = O
	aL = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if P == 0 {
		w = aL
		goto a
	}
	C = l0 + 4
	aM = C
	Q = P
q:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if aN < 0 {
		goto r
	}
	o = Q
s:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(aN)>>29)&4)), 0, 4)))
	if aO != 0 {
		aM = o
		Q = aO
		goto q
	}
	if o == C {
		ag = P
		goto f
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if 0 < bB {
		ag = P
		goto f
	}
	D = Fn9646(m, O+4, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	ae = o + 24
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o+20)), 4, 4)))
	if aP == 0 {
		goto g
	}
	R = aP
	aQ = ae
t:
	bD = Fn15126(m, R+16, D)
	a = m.M
	aR = base.I32_extend8_s(bD)
	if aR < 0 {
		goto u
	}
	E = R
v:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(aR)>>29)&4)), 0, 4)))
	if aS != 0 {
		R = aS
		aQ = E
		goto t
	}
	if E == ae {
		goto g
	}
	bE = Fn15126(m, D, E+16)
	a = m.M
	if -1 < base.I32_extend8_s(bE) {
		af = E
		goto w
	}
g:
	af = ae
w:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bF {
		goto x
	}
	bG = *I(p.Add(a, u(D)))
	bH = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
x:
	if af != o+24 {
		r = o
		c = af
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aT == 0 {
		w = aL
		goto a
	}
	ag = aT
f:
	T = ag
	aU = C
y:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	bI = base.B2i32(ah < 1)
	if ah < 1 {
		goto z
	}
	q = T
A:
	if ah < 1 {
		goto B
	}
	aV = 0
C:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(T+aV)), 0, 4)))
	if aW != 0 {
		T = aW
		aU = q
		goto y
	}
	if q != C {
		goto D
	}
	w = 1
a:
	m.G0 = O + 16
	return w
r:
	o = aM
	goto s
d:
	if c == r+24 {
		w = 1
		goto a
	}
	a2 = l0 + 24
	ak = 0
	al = a2
E:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if a3 == 0 {
		goto F
	}
	bQ = Fn9471(m, a3+1516, l1)
	a = m.M
	if bQ == 0 {
		a5 = ak
		goto G
	}
F:
	a4 = ak + 1
	if a4 != 256 {
		ak = a4
		al = al + 4
		goto E
	}
	a5 = -1
G:
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+a5<<2)), 0, 4))) = a6
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = bR + -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = a6
	a7 = *I(p.Add(a, v(u(c))+4))
	if a7 != 0 {
		goto H
	}
	am = c
I:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if am != bS {
		am = an
		goto I
	}
	a9 = an
J:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if bT != c {
		goto K
	}
	*I(p.Add(a, v(u(r))+20)) = a9
K:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	*I(p.Add(a, v(u(r))+28)) = bU + -1
	ap = *I(p.Add(a, v(u(r))+24))
	ba = *I(p.Add(a, u(c)))
	if ba == 0 {
		H = c
		goto L
	}
	bb = *I(p.Add(a, v(u(c))+4))
	if bb == 0 {
		ar = c
		as = ba
		goto h
	}
	aq = bb
M:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if bc != 0 {
		aq = bc
		goto M
	}
	H = aq
L:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if bd != 0 {
		ar = H
		as = bd
		goto h
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	f = H
	J = 0
	K = bV
	bf = 1
N:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if f != bg {
		goto O
	}
	*I(p.Add(a, u(K))) = J
	if f != ap {
		goto P
	}
	L = J
	at = 0
i:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		av = L
		goto Q
	}
	V = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(f))+8)) = V
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if c != bY {
		goto R
	}
	*I(p.Add(a, u(V))) = f
S:
	bh = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4))) = f
	*I(p.Add(a, u(f))) = bh
	au = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = au
	if au == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = f
T:
	bZ = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(f))+12)) = b(bZ)
	if L == c {
		goto U
	}
	bi = L
V:
	av = bi
Q:
	if av == 0 {
		goto e
	}
	if bX&1 == 0 {
		goto e
	}
	if bf == 0 {
		goto W
	}
	s = av
	h = at
X:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == t {
		goto Y
	}
	if bj&1 != 0 {
		ax = s
		e = h
		goto Z
	}
	b0 = 1
	*B(p.Add(a, v(u(h))+12)) = b(b0)
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(bk)
	y = *I(p.Add(a, v(u(d))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = aw
	if aw == bk {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4))) = d
aa:
	W = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = W
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if d != b1 {
		goto ab
	}
	*I(p.Add(a, u(W))) = y
ac:
	*I(p.Add(a, u(y))) = d
	*I(p.Add(a, v(u(d))+8)) = y
	bl = *I(p.Add(a, u(h)))
	if s == bl {
		goto ad
	}
	bm = s
ae:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	ax = bm
	e = b2
Z:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto af
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if b3 != 1 {
		goto ag
	}
af:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ay == 0 {
		goto ah
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 1))))
	if b4 != 1 {
		bn = ay
		goto j
	}
ah:
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(b5)
	X = *I(p.Add(a, v(u(e))+8))
	if X == ax {
		goto ai
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))))
	if b6 != 0 {
		bv = ax
		aG = X
		goto k
	}
ai:
	b7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))) = b(b7)
c:
	ct = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ct {
		goto aj
	}
	cu = *I(p.Add(a, v(u(c))+16))
	cv = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
aj:
	Fn9018(m, c, 32)
	a = m.M
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if cw != x {
		goto ak
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
ak:
	aJ = 0
	if x == aJ {
		w = aJ
		goto a
	}
	cx = m.G1
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+384)), 0, 4)))
	Fn45581(m, x, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 7988, 4)))
	if aK == 0 {
		goto al
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 16, 4)))
	m.T0[cB].(func(*base.Module, i))(m, aK)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
al:
	cD = *I(p.Add(a, u(x)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 16, 4)))
	m.T0[cE].(func(*base.Module, i))(m, x)
	a = m.M
	cF = m.ExcPending
	if cF == 0 {
		w = aJ
		goto a
	}
b:
	return 0
u:
	E = aQ
	goto v
z:
	q = aU
	goto A
B:
	aV = 4
	goto C
D:
	aX = 1
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if aX < bJ {
		w = aX
		goto a
	}
	F = Fn9646(m, O+4, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	ai = q + 24
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q+20)), 4, 4)))
	if aY == 0 {
		goto l
	}
	U = aY
	aZ = ai
am:
	bL = Fn15126(m, U+16, F)
	a = m.M
	a0 = base.I32_extend8_s(bL)
	if a0 < 0 {
		goto an
	}
	G = U
ao:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(a0)>>29)&4)), 0, 4)))
	if a1 != 0 {
		U = a1
		aZ = G
		goto am
	}
	if G == ai {
		goto l
	}
	bM = Fn15126(m, F, G+16)
	a = m.M
	if -1 < base.I32_extend8_s(bM) {
		aj = G
		goto ap
	}
l:
	aj = ai
ap:
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < bN {
		r = q
		c = aj
		goto d
	}
	bO = *I(p.Add(a, u(F)))
	bP = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
	r = q
	c = aj
	goto d
an:
	G = aZ
	goto ao
H:
	ao = a7
aq:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if a8 != 0 {
		ao = a8
		goto aq
	}
	a9 = ao
	goto J
h:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4))) = be
	f = ar
	J = as
	K = be
	bf = 0
	goto N
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = J
	L = ap
	at = bg
	goto i
P:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = ap
	at = bW
	goto i
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = f
	goto S
U:
	bi = f
	goto V
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 1))) = b(cr)
	bz = 1
	*B(p.Add(a, v(u(n))+12)) = b(bz)
	A = *I(p.Add(a, u(n)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, u(n))) = aI
	*B(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 1))) = b(bz)
	if aI == 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4))) = n
ar:
	ad = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = ad
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if n != cs {
		goto as
	}
	*I(p.Add(a, u(ad))) = A
at:
	*I(p.Add(a, v(u(n))+8)) = A
	*I(p.Add(a, v(u(A))+4)) = n
	goto c
n:
	by = N
	aH = g
	goto m
e:
	goto c
W:
	cq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 1))) = b(cq)
	goto e
k:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if aG == co {
		goto au
	}
	bx = 0
av:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(bw+bx)), 0, 4)))
	s = bv
	h = cp
	goto X
Y:
	if bj&1 != 0 {
		aE = s
		g = h
		goto aw
	}
	cd = 1
	*B(p.Add(a, v(u(h))+12)) = b(cd)
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(br)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(d))) = aD
	if aD == br {
		goto ax
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4))) = d
ax:
	aa = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = aa
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if d != ce {
		goto ay
	}
	*I(p.Add(a, u(aa))) = t
az:
	*I(p.Add(a, v(u(t))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = t
	bs = *I(p.Add(a, v(u(h))+4))
	if s == bs {
		goto aA
	}
	bt = s
aB:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	aE = bt
	g = cf
aw:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if N == 0 {
		goto aC
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 1))))
	if cg != 1 {
		goto n
	}
aC:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto aD
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if ch != 1 {
		goto aE
	}
aD:
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(ci)
	ab = *I(p.Add(a, v(u(g))+8))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if cj != 1 {
		goto aF
	}
	if ab != aE {
		bv = aE
		aG = ab
		goto k
	}
aF:
	ck = 1
	*B(p.Add(a, v(u(ab))+12)) = b(ck)
	goto c
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = y
	goto ac
ad:
	bm = h
	goto ae
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(cb)
	bq = 1
	*B(p.Add(a, v(u(l))+12)) = b(bq)
	z = *I(p.Add(a, v(u(l))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 12, 1))) = b(bq)
	if aC == 0 {
		goto aG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = l
aG:
	Z = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = Z
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if l != cc {
		goto aH
	}
	*I(p.Add(a, u(Z))) = z
aI:
	*I(p.Add(a, v(u(l))+8)) = z
	*I(p.Add(a, u(z))) = l
	goto c
p:
	b9 = 1
	*B(p.Add(a, v(u(j))+12)) = b(b9)
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bo)
	aA = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = aA
	if aA == bo {
		goto aJ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4))) = e
aJ:
	Y = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = Y
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if e != ca {
		goto aK
	}
	*I(p.Add(a, u(Y))) = j
aL:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	bp = e
	aB = j
	goto o
j:
	bp = bn
	aB = e
	goto o
ag:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if az == 0 {
		goto p
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 1))))
	if b8 == 1 {
		goto p
	}
	bn = az
	goto j
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = j
	goto aL
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = z
	goto aI
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = t
	goto az
aA:
	bt = h
	goto aB
aE:
	if N == 0 {
		goto aM
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 1))))
	if cl != 1 {
		goto n
	}
aM:
	cm = 1
	*B(p.Add(a, v(u(k))+12)) = b(cm)
	bu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bu)
	aF = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = aF
	if aF == bu {
		goto aN
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4))) = g
aN:
	ac = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = ac
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if g != cn {
		goto aO
	}
	*I(p.Add(a, u(ac))) = k
aP:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	by = g
	aH = k
	goto m
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = k
	goto aP
au:
	bx = 4
	goto av
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = A
	goto at
}
func Fn47537(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47524(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47530(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47529(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+36)) = 11027416
	aL = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 72)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47529(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47564(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47551(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47557(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47556(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+36)) = 11027416
	aL = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 72)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47556(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47588(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47575(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47581(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47580(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+40)) = 11027476
	aL = i(*S(p.Add(a, v(u(e))+75)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 88)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47580(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47615(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47602(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47608(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47607(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+40)) = 11027476
	aL = i(*S(p.Add(a, v(u(e))+75)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 88)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47607(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47642(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47629(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47635(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47634(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+40)) = 11027920
	aL = i(*S(p.Add(a, v(u(e))+87)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+76))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 104)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47634(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47672(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47659(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47665(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47664(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+40)) = 11027476
	aL = i(*S(p.Add(a, v(u(e))+75)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 88)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47664(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47699(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47686(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47692(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47691(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+40)) = 11027476
	aL = i(*S(p.Add(a, v(u(e))+75)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 88)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47691(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn47753(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, ai, aj, P, Q, l, h, n, o, q, ak, s, R, T, al i
	var am, U, V, an, d, ao, ap, t, W, aq, w, X, f, Y, x, ar i
	var as, at, Z, g, au, y, z, av, aw, A, aa, r, ab, C, ac, D i
	var ax, E, F, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, K, ad, L, ae, e, N, aL, aM, aN, O, af, aO, ag i
	var aP, aQ j
	_, _, _, _, _, _ = ai, az, aC, aF, aH, aJ
	ah = m.G0
	c = ah - 64
	m.G0 = c
	ai = Fn47740(m, c+28, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, v(u(l0))+208))
	if P == Q {
		goto i
	}
	l = P
	h = Q
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 0
k:
	q = h + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ak != n {
		goto l
	}
	s = l - h - o + -4
	R = q + 4
	if R == l {
		goto d
	}
	if s == 0 {
		goto d
	}
	base.MemoryCopy(m, q, R, s)
d:
	*I(p.Add(a, v(u(l0))+212)) = q + s
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = al + 1
	Fn47746(m, l0, n, c+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+212))
	V = *I(p.Add(a, v(u(l0))+208))
	if U != V {
		l = U
		h = V
		goto j
	}
i:
	an = *I(p.Add(a, v(u(l0))+12))
	if an == 0 {
		goto e
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	W = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2
n:
	aq = *I(p.Add(a, u(d)))
	w = 0
	X = Fn64572(m, aq, 2, w, w)
	a = m.M
	if X == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 10025
o:
	f = 0
p:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if Y == 47 {
		goto f
	}
	if Y == 92 {
		goto f
	}
	f = f + -1
	goto p
a:
	return
e:
	aJ = Fn47745(m, c+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	ad = *I(p.Add(a, v(u(l0))+228))
	if K == ad {
		ag = K
		goto q
	}
	L = K
	ae = ad
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if e == 0 {
		O = ae
		goto s
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(N)
	*B(p.Add(a, v(u(e))+32)) = b(N)
	*B(p.Add(a, v(u(e))+8)) = b(N)
	*I(p.Add(a, v(u(e))+36)) = 11027416
	aL = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, aM)
	a = m.M
t:
	Fn9018(m, e, 72)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+228))
	O = aN
s:
	af = L + 4
	if af != O {
		L = af
		ae = O
		goto r
	}
	aO = *I(p.Add(a, v(u(l0))+224))
	ag = aO
q:
	*I(p.Add(a, v(u(l0))+228)) = ag
	m.G0 = c + 64
	return
u:
	aH = Fn9629(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
b:
	aE = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn47745(m, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
l:
	T = o + 4
	if h+T != l {
		o = T
		goto k
	}
	goto m
f:
	x = 0
	if f != -17 {
		g = x
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if ar != 112 {
		g = x
		goto c
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[48]))), 0, 1))))
	if as != 108 {
		g = x
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if at == 95 {
		goto v
	}
	Z = 0
w:
	g = Z
c:
	if g == 0 {
		goto g
	}
	au = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	av = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(d)))
	A = 0
	aa = Fn64572(m, aw, 128, A, A)
	a = m.M
	if aa == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 155
x:
	r = 50
y:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[50]))), 0, 1))))
	if ab == 47 {
		goto h
	}
	if ab == 92 {
		goto h
	}
	C = -1
	ac = r + C
	if ac != C {
		r = ac
		goto y
	}
	D = C
z:
	ax = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 49 - D
	*I(p.Add(a, u(F))) = D + 510381
A:
	ay = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, ay, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 8
	*I(p.Add(a, u(H))) = 259016
B:
	az = Fn9627(m, d, 10025, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto C
	}
	goto u
v:
	Z = 305676
	goto w
C:
	aB = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
h:
	D = r
	goto z
}
func Fn48859(m *base.Module) {
	a := m.M
	var X, d, c, Y, h, Z, aa, k, ab, ac, l, ad, ae, n, af, ag i
	var o, ah, ai, q, aj, ak, r, al, am, s, an, ao, t, ap, aq, w i
	var ar, as, x, at, au, y, av, aw, z, ax, ay, A, az, aA, B, aB i
	var aC, C, aD, aE, D, aF, aG, E, aH, aI, F, aJ, aK, G, aL, aM i
	var H, aN, aO, K, aP, aQ, L, aR, aS, N, aT, aU, O, aV, aW, P i
	var aX, aY, b, aZ, e, a0, a1, a2, a3, a4, f, Q, R, a5, a6, T i
	var g, U, V, a7, a8, W, a9, ba i
	var bb, bc, bd j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ab, ad, af, ah, aj, al, an, ap, ar, at, av, ax, az, aB, aD
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, a2, a9
	X = m.G0
	d = X - 352
	m.G0 = d
	c = Fn11138(m, d+20, 329718)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		b = d + 20
		goto a
	}
	h = c + 12
	Z = Fn11138(m, h, 298499)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		b = h
		goto a
	}
	k = c + 24
	ab = Fn11138(m, k, 114855)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		b = k
		goto a
	}
	l = c + 36
	ad = Fn11138(m, l, 348761)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		b = l
		goto a
	}
	n = c + 48
	af = Fn11138(m, n, 373484)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		b = n
		goto a
	}
	o = c + 60
	ah = Fn11138(m, o, 389184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		b = o
		goto a
	}
	q = c + 72
	aj = Fn11138(m, q, 438499)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		b = q
		goto a
	}
	r = c + 84
	al = Fn11138(m, r, 361187)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		b = r
		goto a
	}
	s = c + 96
	an = Fn11138(m, s, 480640)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		b = s
		goto a
	}
	t = c + 108
	ap = Fn11138(m, t, 101519)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		b = t
		goto a
	}
	w = c + 120
	ar = Fn11138(m, w, 101559)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		b = w
		goto a
	}
	x = c + 132
	at = Fn11138(m, x, 100874)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		b = x
		goto a
	}
	y = c + 144
	av = Fn11138(m, y, 442414)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		b = y
		goto a
	}
	z = c + 156
	ax = Fn11138(m, z, 283321)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		b = z
		goto a
	}
	A = c + 168
	az = Fn11138(m, A, 388819)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		b = A
		goto a
	}
	B = c + 180
	aB = Fn11138(m, B, 394761)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		b = B
		goto a
	}
	C = c + 192
	aD = Fn11138(m, C, 488174)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		b = C
		goto a
	}
	D = c + 204
	aF = Fn11138(m, D, 413931)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		b = D
		goto a
	}
	E = c + 216
	aH = Fn11138(m, E, 413914)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		b = E
		goto a
	}
	F = c + 228
	aJ = Fn11138(m, F, 499463)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		b = F
		goto a
	}
	G = c + 240
	aL = Fn11138(m, G, 79268)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		b = G
		goto a
	}
	H = c + 252
	aN = Fn11138(m, H, 159214)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		b = H
		goto a
	}
	K = c + 264
	aP = Fn11138(m, K, 426443)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		b = K
		goto a
	}
	L = c + 276
	aR = Fn11138(m, L, 439765)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		b = L
		goto a
	}
	N = c + 288
	aT = Fn11138(m, N, 249994)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		b = N
		goto a
	}
	O = c + 300
	aV = Fn11138(m, O, 453569)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		b = O
		goto a
	}
	P = c + 312
	aX = Fn11138(m, P, 316027)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		b = P
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4))) = 27
	*I(p.Add(a, v(u(d))+344)) = c
	bc = *J(p.Add(a, v(u(d))+344))
	*J(p.Add(a, v(u(d))+8)) = bc
	a2 = Fn48750(m, 18389636, d+8, d+19)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	g = 324
d:
	U = d + 20 + g
	V = -1
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(U+V)), 0, 1))))
	if V < a7 {
		goto e
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(U+-12)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
e:
	W = g + -12
	if W != 0 {
		g = W
		goto d
	}
	a9 = Fn9255(m, 19820, 0, 1024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	m.G0 = d + 352
	return
a:
	aZ = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if d+20 == b {
		goto f
	}
	e = b + -12
g:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < a0 {
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, a1)
	a = m.M
h:
	if e != d+20 {
		e = e + -12
		goto g
	}
f:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
b:
	return
c:
	a4 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	f = 324
i:
	Q = d + 20 + f
	R = -1
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 1))))
	if R < a5 {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-12)), 0, 4)))
	Fn9058(m, a6)
	a = m.M
j:
	T = f + -12
	if T != 0 {
		f = T
		goto i
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
}
func Fn51274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, ap, aq, d, ar, as, q, H, at, au, av, K, aw, y, L, r i
	var N, ax, O, e, P, ay, z, s, az, Q, aA, aB, aC, f, aD, aE i
	var aF, R, aG, aH, aI, S, aJ, A, T, t, U, aK, V, g, W, aL i
	var C, aM, X, aN, aO, aP, h, aQ, aR, aS, Y, aT, aU, aV, Z, aW i
	var D, aa, w, ab, aX, ac, k, ad, aY, E, aZ, ae, a0, a1, a2, b i
	var a3, a4, a5, af, a6, a7, a8, ag, a9, ba, ah, bb, F, ai, x, aj i
	var bc, ak, l, al, bd, G, be, am, bf, bg, bh, n, bi, bj, bk, an i
	var bl, bm, bn, bo, bp, bq, o, br, bs, bt, c i
	var bu, bv, bw, bx, by j
	ao = 0
	ap = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	aq = *I(p.Add(a, base.MemoryEA32(m, 0, 18385916, 18385920)))
	d = 1
	ar = Fn48757(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = d
		goto b
	}
	q = l1 + 12
	H = Fn48446(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA32(m, u(au), 0, 4)))
	K = m.T0[av].(func(*base.Module, i) i)(m, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = l1 + 16
	L = *I(p.Add(a, base.MemoryEA32(m, u(q), 4, 8)))
	if L == 0 {
		goto c
	}
	r = L
	N = y
g:
	ax = Fn25398(m, r+16, K)
	a = m.M
	O = base.I32_extend8_s(ax)
	if O < 0 {
		goto h
	}
	e = r
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(O)>>29)&4)), 0, 4)))
	if P != 0 {
		r = P
		N = e
		goto g
	}
	if e == y {
		goto c
	}
	ay = Fn25398(m, K, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(ay) {
		z = e
		goto j
	}
c:
	z = y
j:
	s = l1 + 16
	if z == s {
		Q = ao
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA32(m, u(z), 28, 32)))
	Q = az
k:
	aA = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA32(m, u(aA), 60, 64)))
	bu = m.T0[aB].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = Fn9013(m, 24, 9685386)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA32(m, u(f), 16, 24))) = bu
	*J(p.Add(a, v(u(f))+4)) = 4294967297
	*I(p.Add(a, u(f))) = 11027352
l:
	aE = Fn46068(m, l0+292, l0, l1, Q, f, 21852)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = d
		goto b
	}
	R = Fn48434(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA32(m, u(aH), 0, 4)))
	S = m.T0[aI].(func(*base.Module, i) i)(m, R)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = l1 + 16
	T = *I(p.Add(a, v(u(q))+4))
	if T == 0 {
		goto d
	}
	t = T
	U = A
m:
	aK = Fn25398(m, t+16, S)
	a = m.M
	V = base.I32_extend8_s(aK)
	if V < 0 {
		goto n
	}
	g = t
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(V)>>29)&4)), 0, 4)))
	if W != 0 {
		t = W
		U = g
		goto m
	}
	if g == A {
		goto d
	}
	aL = Fn25398(m, S, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(aL) {
		C = g
		goto p
	}
d:
	C = A
p:
	if C != s {
		goto q
	}
	X = 0
r:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA32(m, u(aN), 60, 64)))
	bv = m.T0[aO].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = Fn9013(m, 24, 9685386)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA32(m, u(h), 16, 24))) = bv
	*J(p.Add(a, v(u(h))+4)) = 8589934594
	*I(p.Add(a, u(h))) = 11027352
s:
	aR = Fn46055(m, l0+316, l0, l1, X, h)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		c = d
		goto b
	}
	Y = Fn48523(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA32(m, u(aU), 0, 4)))
	Z = m.T0[aV].(func(*base.Module, i) i)(m, Y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = l1 + 16
	aa = *I(p.Add(a, v(u(q))+4))
	if aa == 0 {
		goto e
	}
	w = aa
	ab = D
t:
	aX = Fn25398(m, w+16, Z)
	a = m.M
	ac = base.I32_extend8_s(aX)
	if ac < 0 {
		goto u
	}
	k = w
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(ac)>>29)&4)), 0, 4)))
	if ad != 0 {
		w = ad
		ab = k
		goto t
	}
	if k == D {
		goto e
	}
	aY = Fn25398(m, Z, k+16)
	a = m.M
	if -1 < base.I32_extend8_s(aY) {
		E = k
		goto w
	}
e:
	E = D
w:
	if E != s {
		goto x
	}
	ae = 0
y:
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(a0), 60, 64)))
	bw = m.T0[a1].(func(*base.Module, i) j)(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = Fn9013(m, 40, 9685386)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if b == 0 {
		goto z
	}
	*J(p.Add(a, base.MemoryEA32(m, u(b), 32, 40))) = -1
	*I(p.Add(a, v(u(b))+24)) = 2
	*J(p.Add(a, v(u(b))+16)) = bw
	*J(p.Add(a, v(u(b))+4)) = 4294967298
	*I(p.Add(a, u(b))) = 11028052
z:
	a4 = Fn46087(m, l0+352, l0, l1, ae, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		c = d
		goto b
	}
	af = Fn46598(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(af), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(a7+-60), 0, 4)))
	ag = af + a8
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(ag), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA32(m, u(a9), 0, 4)))
	ah = m.T0[ba].(func(*base.Module, i) i)(m, ag)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	F = l1 + 16
	ai = *I(p.Add(a, v(u(q))+4))
	if ai == 0 {
		goto f
	}
	x = ai
	aj = F
A:
	bc = Fn25398(m, x+16, ah)
	a = m.M
	ak = base.I32_extend8_s(bc)
	if ak < 0 {
		goto B
	}
	l = x
C:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(ak)>>29)&4)), 0, 4)))
	if al != 0 {
		x = al
		aj = l
		goto A
	}
	if l == F {
		goto f
	}
	bd = Fn25398(m, ah, l+16)
	a = m.M
	if -1 < base.I32_extend8_s(bd) {
		G = l
		goto D
	}
f:
	G = F
D:
	if G != s {
		goto E
	}
	am = 0
F:
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA32(m, u(bf), 60, 64)))
	bx = m.T0[bg].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = Fn9013(m, 24, 9685386)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if n == 0 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA32(m, u(n), 16, 24))) = bx
	*J(p.Add(a, v(u(n))+4)) = 17179869186
	*I(p.Add(a, u(n))) = 11027352
G:
	bj = Fn46124(m, l0+388, l0, l1, am, n)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		c = d
		goto b
	}
	an = Fn51270(m, l0, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if (ap^-1)&base.B2i32(u(aq) < 80016)|an != 0 {
		c = an
		goto b
	}
	bm = Fn51275(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, u(l0)))
	bp = *I(p.Add(a, base.MemoryEA32(m, u(bo), 60, 64)))
	by = m.T0[bp].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	o = Fn9013(m, 24, 9685386)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if o == 0 {
		goto H
	}
	*J(p.Add(a, base.MemoryEA32(m, u(o), 16, 24))) = by
	*J(p.Add(a, v(u(o))+4)) = 8589934594
	*I(p.Add(a, u(o))) = 11027352
H:
	bs = Fn46131(m, l0+412, l0, l1, bm, o)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = bs
b:
	return c
a:
	return 0
h:
	e = N
	goto i
q:
	aM = *I(p.Add(a, base.MemoryEA32(m, u(C), 28, 32)))
	X = aM
	goto r
n:
	g = U
	goto o
x:
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(E), 28, 32)))
	ae = aZ
	goto y
u:
	k = ab
	goto v
E:
	be = *I(p.Add(a, base.MemoryEA32(m, u(G), 28, 32)))
	am = be
	goto F
B:
	l = aj
	goto C
}
func Fn53448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, c, V, W, q, r, s, t, X, Y, w, x, d, y, z, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e i
	var f, ap, aq, A, C, D, j, ar, k, E, as, l, at, F, au, G i
	var av, J, aw, ax, K, L, N, O, ay, az, P, Q, R, n, S, aA i
	var o, aB, T, aC, U, aD, aE i
	g = l0
	c = l1
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1089, 1))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 1100, 4)))
	q = -3
	if u(q) < u(W+q) {
		goto c
	}
	r = *I(p.Add(a, v(u(l5))+552))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	if u(s+18) < 513 {
		w = r
		x = s
		goto d
	}
	t = Fn53450(m, l5+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 520, 4)))
	w = t
	x = Y
d:
	d = w + x
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	y = 1
	z = d + y
	if 127 < u(c) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(c)
	e = y
a:
	f = z + e
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, v(u(l5))+1096))
	*I(p.Add(a, v(u(l5))+1096)) = aq + 1
	if g == 33 {
		goto f
	}
	j = f + 1
g:
	ar = Fn9478(m, l2)
	a = m.M
	k = ar + 1
	E = 8
	as = k<<(uint(E)%32) | i(u(k&65280)>>(uint(E)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(as)
	l = *I(p.Add(a, v(u(l5))+552))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 520, 4)))
	F = j - l + 2
	*I(p.Add(a, v(u(l))+520)) = F
	au = *I(p.Add(a, v(u(l5))+560))
	G = -16777217
	*I(p.Add(a, v(u(l5))+560)) = au - at&G + F&G
	Fn57535(m, l5, l2, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if g != 34 {
		goto c
	}
	J = Fn9478(m, l3)
	a = m.M
	aw = 1
	*B(p.Add(a, v(u(l5))+1089)) = b(aw)
	ax = *I(p.Add(a, v(u(l5))+1100))
	K = -3
	if u(K) < u(ax+K) {
		goto h
	}
	L = *I(p.Add(a, v(u(l5))+552))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 520, 4)))
	if u(J+N+3) < 513 {
		P = L
		Q = N
		goto i
	}
	O = Fn53450(m, l5+544)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	P = O
	Q = az
i:
	R = P + Q
	n = J + 1
	S = 8
	aA = n<<(uint(S)%32) | i(u(n&65280)>>(uint(S)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))) = h(aA)
	o = *I(p.Add(a, v(u(l5))+552))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 520, 4)))
	T = R - o + 2
	*I(p.Add(a, v(u(o))+520)) = T
	aC = *I(p.Add(a, v(u(l5))+560))
	U = -16777217
	*I(p.Add(a, v(u(l5))+560)) = aC - aB&U + T&U
	Fn57535(m, l5, l3, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
c:
	return
h:
	Fn58989(m, 1425607, 512239, 4449)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	if !(16383 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
		Z = i(u(c)>>8) | 128
		*B(p.Add(a, v(u(d))+1)) = b(Z)
		e = 2
		goto a
	}
	if !(2097151 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
		aa = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aa)
		ab = i(u(c)>>16) | 192
		*B(p.Add(a, v(u(d))+1)) = b(ab)
		e = 3
		goto a
	}
	if !(268435455 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
		ac = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+3)) = b(ac)
		ad = i(u(c) >> 16)
		*B(p.Add(a, v(u(d))+2)) = b(ad)
		ae = i(u(c)>>24) | 224
		*B(p.Add(a, v(u(d))+1)) = b(ae)
		e = 4
		goto a
	}
	if !(u(c) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
		af = i(u(c)>>8) & 251
		*B(p.Add(a, v(u(d))+1)) = b(af)
		e = 2
		goto a
	}
	if !(u(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
		ag = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(ag)
		ah = i(u(c)>>16) & 253
		*B(p.Add(a, v(u(d))+1)) = b(ah)
		e = 3
		goto a
	}
	if !(u(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
		ai = 254
		*B(p.Add(a, v(u(d))+1)) = b(ai)
		aj = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+3)) = b(aj)
		ak = i(u(c) >> 16)
		*B(p.Add(a, v(u(d))+2)) = b(ak)
		e = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(c)
	al = 240
	*B(p.Add(a, v(u(d))+1)) = b(al)
	am = i(u(c) >> 8)
	*B(p.Add(a, v(u(d))+4)) = b(am)
	an = i(u(c) >> 16)
	*B(p.Add(a, v(u(d))+3)) = b(an)
	ao = i(u(c) >> 24)
	*B(p.Add(a, v(u(d))+2)) = b(ao)
	e = 5
	goto a
f:
	A = 24
	C = 65280
	D = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 4))) = l4<<(uint(A)%32) | l4&C<<(uint(D)%32) | (i(u(l4)>>(uint(D)%32))&C | i(u(l4)>>(uint(A)%32)))
	j = f + 5
	goto g
}
func Fn53843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, ad, b, w, ae, N, g, O, x, y, af, n, h, ag, ah, ai i
	var d, aj, ak, c, e, z, al, am, an, P, o, Q, ao, R, A, q i
	var C, f, r, S, D, ap, T, V, W, E, aq, X, Y, ar, F, Z i
	var aa, l, ab, G, H, as, K, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, s, aD, aE, t, aF i
	var ac, aG, aH, aI, aJ j
	_ = az
	L = 0
	ad = m.G0
	b = ad - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = L
	*I(p.Add(a, v(u(b))+16)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = b + 16
	w = Fn9012(m, 8192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, v(u(b))+20)) = w
	ac = 0
	*J(p.Add(a, v(u(b))+36)) = ac
	*J(p.Add(a, v(u(b))+28)) = ac
	*I(p.Add(a, v(u(b))+24)) = w + 8192
	N = (l2 - l1) >> 2
	g = b + 28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if O == x {
		goto f
	}
	*I(p.Add(a, v(u(g))+8)) = x + (O-x+7)&-8
f:
	y = *I(p.Add(a, u(g)))
	if y == 0 {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, y, af-y)
	a = m.M
g:
	n = 0
h:
	h = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if u(n) < u(ag) {
		goto i
	}
	if h == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+20)) = h
	ah = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, h, ah-h)
	a = m.M
j:
	m.G0 = b + 48
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aE = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if t == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = t
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn9018(m, t, aF-t)
	a = m.M
k:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	return
i:
	*I(p.Add(a, v(u(b))+20)) = h
	*I(p.Add(a, v(u(b))+12)) = 1326
	*I(p.Add(a, v(u(b))+8)) = 518928
	ai = *I(p.Add(a, k[51]))
	aG = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aG
	d = ai + n*9120
	Fn52839(m, d+32, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9012, 4)))
	c = ak
b:
	if c == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	z = i(*B(p.Add(a, v(u(c))+21)))
	if u(z+-1) < 2 {
		c = e
		goto b
	}
	if z == 5 {
		goto l
	}
	if z != 0 {
		goto m
	}
	Fn58989(m, 0, 501420, 351)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
d:
	au = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(au))
	av = base.AtomicLoad32_8u(m, d, i(60))
	if av != 1 {
		goto n
	}
	aw = 0
	base.AtomicStore32_8(m, d, i(60), aw)
	ax = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = aA + 1
n:
	aB = *I(p.Add(a, v(u(b))+20))
	aC = *I(p.Add(a, v(u(b))+16))
	s = aC
o:
	if s != aB {
		goto p
	}
	n = n + 1
	goto h
l:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
	if an != 0 {
		c = e
		goto b
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4)))))
	if P == 0 {
		c = e
		goto b
	}
	if N == 0 {
		goto e
	}
	o = l1
	Q = N
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ao != P {
		goto r
	}
	A = o
s:
	if A == 0 {
		c = e
		goto b
	}
	if A == l2 {
		c = e
		goto b
	}
	q = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, v(u(b))+24))
	if u(C) <= u(q) {
		goto t
	}
	aH = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aH
	K = q + 8
u:
	*I(p.Add(a, v(u(b))+20)) = K
	at = *I(p.Add(a, v(u(b))+16))
	if K-at != 8192 {
		c = e
		goto b
	}
	goto d
m:
	Fn58989(m, 1434845, 518928, 1333)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
e:
	A = 0
	goto s
r:
	R = Q + -1
	if R != 0 {
		o = o + 4
		Q = R
		goto q
	}
	goto e
t:
	f = *I(p.Add(a, v(u(b))+16))
	r = q - f
	S = r >> 3
	D = S + 1
	if u(D) < 536870912 {
		goto v
	}
	Fn53845(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
v:
	*I(p.Add(a, v(u(b))+44)) = b + 16
	T = C - f
	V = T >> 2
	if u(D) < u(V) {
		goto w
	}
	W = D
x:
	if u(T) < 2147483640 {
		goto y
	}
	E = 536870911
z:
	if u(E) < 536870912 {
		goto A
	}
	Fn9770(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
A:
	X = E << 3
	Y = Fn9012(m, X)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = Y + r
	aI = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = aI
	Z = F - S<<3
	if r == 0 {
		goto B
	}
	base.MemoryCopy(m, Z, f, r)
B:
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+16)) = Z
	aa = F + 8
	*I(p.Add(a, v(u(b))+20)) = aa
	*I(p.Add(a, v(u(b))+36)) = f
	*I(p.Add(a, v(u(b))+24)) = Y + X
	*I(p.Add(a, v(u(b))+40)) = C
	*I(p.Add(a, v(u(b))+28)) = f
	l = b + 28
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ab == G {
		goto C
	}
	*I(p.Add(a, v(u(l))+8)) = G + (ab-G+7)&-8
C:
	H = *I(p.Add(a, u(l)))
	if H == 0 {
		goto D
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9018(m, H, as-H)
	a = m.M
D:
	K = aa
	goto u
w:
	W = V
	goto x
y:
	E = W
	goto z
p:
	Fn53841(m, s, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = s + 8
	goto o
}
func Fn54362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, c, ak, al, A, am, an, ao, C, w, ap, x, D, aq, E, F i
	var ar, f, as, at, G, g, K, L, d, N, O, P, Q, au, l, n i
	var av, e, R, T, U, o, V, aw, y, W, ax, ay, q, X, Y, Z i
	var r, aa, ab, ac, az, aA, aB, aC, aD, aE, s, aF, z, aG, aH, ad i
	var aI, ae, t, af, ag, ah i
	var aJ, aK, ai, aL j
	_, _ = am, aA
	aj = m.G0
	c = aj - 496
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	*I(p.Add(a, v(u(c))+80)) = 100
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, v(u(c))+72)) = aJ
	ak = *I(p.Add(a, v(u(l1))+20))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	A = i(u(al)>>1) & 15
	if A != 0 {
		goto e
	}
	aK = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+64)) = aK
f:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	x = -1
	D = c + 80
g:
	*J(p.Add(a, v(u(c))+56)) = ai
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	*J(p.Add(a, v(u(c))+40)) = ai
	E = 0
	F = Fn53750(m, c+72, c+64, 8, E, aq, c+40, l5, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	if x != -1 {
		g = x
		goto h
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 65, 1))))
	G = as<<8 | at
	if u(G) < u(l3) {
		goto i
	}
	g = G
h:
	*I(p.Add(a, v(u(l2))+16)) = F
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if l0 == 0 {
		goto j
	}
	if K < 0 {
		goto k
	}
	L = 101
l:
	d = f + L
	*I(p.Add(a, v(u(l2))+8)) = d
	if g == l3 {
		goto b
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	O = 8
	P = N<<(uint(O)%32) | i(u(N)>>(uint(O)%32))
	Q = P & 65535
	au = 0
	l = *I(p.Add(a, k[53]))
	n = (au - l) & d
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < av {
		e = Q
		goto c
	}
	if P&65535 != 0 {
		goto m
	}
	e = 0
c:
	if u(l) <= u(e) {
		goto n
	}
	if e != 0 {
		goto o
	}
	R = 0
p:
	s = R
q:
	*I(p.Add(a, v(u(l2))+8)) = s
	*I(p.Add(a, v(u(c))+52)) = 2240
	*I(p.Add(a, v(u(c))+48)) = 507200
	aF = *I(p.Add(a, u(l2)))
	aL = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+8)) = aL
	z = Fn59087(m, s, aF, D, -1, c+8, c+492)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ad = aH + -1
	if ad != 0 {
		goto r
	}
	ae = 0
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+ae)), 0, 4)))
	af = 24
	ag = 65280
	ah = 8
	*I(p.Add(a, v(u(c))+76)) = t<<(uint(af)%32) | t&ag<<(uint(ah)%32) | (i(u(t)>>(uint(ah)%32))&ag | i(u(t)>>(uint(af)%32)))
	x = g + -1
	D = z
	goto g
e:
	*I(p.Add(a, v(u(c))+64)) = i(512) << (uint(A) % 32) & 130048
	am = 0
	an = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	C = (an | ao<<16) & 131071
	if C != 0 {
		goto t
	}
	w = 147456
u:
	*H(p.Add(a, v(u(c))+68)) = h(w)
	ap = i(u(w) >> 16)
	*B(p.Add(a, v(u(c))+70)) = b(ap)
	goto f
t:
	w = C | 131072
	goto u
a:
	return
v:
	aD = Fn54357(m, U)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = aD
	goto q
n:
	q = *I(p.Add(a, v(u(n))+34))
	X = 24
	Y = 65280
	Z = 8
	r = *I(p.Add(a, v(u(n))+4))
	aa = 24
	ab = 65280
	ac = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = r<<(uint(aa)%32) | r&ab<<(uint(ac)%32) | (i(u(r)>>(uint(ac)%32))&ab | i(u(r)>>(uint(aa)%32)))
	*I(p.Add(a, v(u(c))+28)) = q<<(uint(X)%32) | q&Y<<(uint(Z)%32) | (i(u(q)>>(uint(Z)%32))&Y | i(u(q)>>(uint(X)%32)))
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = (l + -1) & d
	az = *I(p.Add(a, k[54]))
	aA = Fn9386(m, az, 1557723, c+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 310889, 507200, 2212)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, v(u(c))+492))
	if o == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Fn59059(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	y = V
w:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn59057(m, o, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if W != 0 {
		y = W
		goto w
	}
d:
	m.G0 = c + 496
	return
j:
	if K < 0 {
		goto x
	}
	T = 116
y:
	U = f + T
	*I(p.Add(a, v(u(l2))+8)) = U
	if g != l3 {
		goto v
	}
	goto b
k:
	L = 99
	goto l
m:
	e = (l + -1) & (d + Q)
	goto c
o:
	R = n + e
	goto p
x:
	T = 112
	goto y
r:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z+ad<<2)), 8, 4)))
	ae = aI & 268435455
	goto s
}
func Fn54769(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, b, Y, w, G, Z, aa, n, ab, ac, x, H, y, g, e, ad i
	var ae, c, o, af, ag, q, ah, d, ai, aj, ak, al, am, an, ao, ap i
	var aq, K, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var z, L, A, h, B, aF, N, aG, aH, aI, aJ, aK, l, O, P, aL i
	var C, r, aM, D, Q, R, f, aN, aO, aP, aQ, S, T, aR, E, s i
	var aS, F, V, aT, W, t, aU i
	var aV j
	_, _, _, _, _ = au, ax, aB, aC, aN
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if G == 0 {
		goto g
	}
	Z = *I(p.Add(a, v(u(w))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa*(G+-1))), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	x = 0
	H = ac
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if y != ab {
		x = y
		H = y
		goto h
	}
	if x != 0 {
		goto i
	}
	t = 10
c:
	m.G0 = b + 16
	return t
g:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = x
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 320, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	o = Fn58867(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if ah != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3254
	*I(p.Add(a, v(u(b))+8)) = 505868
	aV = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aV
	d = c + 72
	Fn58611(m, d, 0, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+248))
	if aj != 0 {
		goto k
	}
	ak = Fn54770(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+248)) = ak
k:
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if am != 0 {
		goto l
	}
	an = 0
	base.AtomicStore32_8(m, c, i(77), an)
l:
	ao = 0
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ap == ao {
		goto m
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aq != -268435456 {
		goto n
	}
m:
	K = 536870912
	ar = 0
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(K)))
	if as+K <= ar {
		goto o
	}
	at = base.AtomicLoad32_8u(m, c, i(76))
	if at != 1 {
		goto b
	}
	au = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(76), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	av = *I(p.Add(a, v(u(c))+96))
	Fn57688(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = ay + 1
b:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	z = 0
	L = aE
p:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if A != aD {
		z = A
		L = A
		goto p
	}
	if z != 0 {
		goto q
	}
	f = 10
e:
	aN = Fn54703(m, o)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	Fn58874(m, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn58876(m, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if g == 0 {
		t = f
		goto c
	}
	S = *I(p.Add(a, v(u(g))+8))
	T = *I(p.Add(a, u(n)))
	if S != T {
		goto r
	}
	aR = *I(p.Add(a, v(u(n))+4))
	E = g
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if s == aR {
		t = f
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if E == aS {
		E = s
		goto s
	}
	W = s
t:
	if f == 10 {
		g = W
		goto j
	}
	t = f
	goto c
a:
	return 0
o:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if az == -536870912 {
		goto u
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aA != -805306368 {
		goto v
	}
u:
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(536870912))))
	goto b
v:
	aC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	goto b
q:
	h = z
w:
	B = h + 16
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	switch aF {
	case 0:
		goto f
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	Fn58989(m, 0, 505868, 3279)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	f = l
	goto e
d:
	O = *I(p.Add(a, v(u(h))+8))
	P = *I(p.Add(a, u(q)))
	if O != P {
		goto A
	}
	aL = *I(p.Add(a, v(u(q))+4))
	C = h
B:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if r == aL {
		f = l
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if C == aM {
		C = r
		goto B
	}
	R = r
C:
	if l == 10 {
		h = R
		goto w
	}
	goto z
y:
	aJ = Fn54771(m, e, B)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = aJ
	goto d
f:
	Fn54772(m, e, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = 10
	goto d
x:
	N = Fn54771(m, e, B)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if N != 10 {
		l = N
		goto d
	}
	goto f
A:
	D = O
D:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if Q != P {
		D = Q
		goto D
	}
	R = D
	goto C
r:
	F = S
E:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if V != T {
		F = V
		goto E
	}
	W = F
	goto t
}
func Fn55521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, c, k, f, g, h, l, n, o, q, S, T, U, aA, aB, V i
	var W, aC, X, aD, Y, aE, Z, aa, H, ab, ac, r, ad, K, s, ae i
	var af, ag, t, ah, aF, aG, ai, aj, L, ak, al, am, N, O, w, an i
	var ao, ap, P, aH, aq, ar, aI, Q, as, R, x, at, au, av, aw, ax i
	var y, aJ, ay, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var d, z, A, C, D, E, F, G, e, aT j
	_, _, _, _ = aK, aM, aP, aR
	az = m.G0
	c = az - 176
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k<<(uint(f)%32) | k&g<<(uint(h)%32) | (i(u(k)>>(uint(h)%32))&g | i(u(k)>>(uint(f)%32)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l<<(uint(f)%32) | l&g<<(uint(h)%32) | (i(u(l)>>(uint(h)%32))&g | i(u(l)>>(uint(f)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = n<<(uint(f)%32) | n&g<<(uint(h)%32) | (i(u(n)>>(uint(h)%32))&g | i(u(n)>>(uint(f)%32)))
	o = *I(p.Add(a, v(u(l0))+4))
	if u(o) < 34 {
		goto a
	}
	if u(l2) < u(o) {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	z = 56
	A = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d<<(uint(z)%64) | d&A<<(uint(C)%64) | (d&D<<(uint(E)%64) | d&F<<(uint(G)%64)) | (j(v(d)>>(uint(G)%64))&F | j(v(d)>>(uint(E)%64))&D | (j(v(d)>>(uint(C)%64))&A | j(v(d)>>(uint(z)%64))))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = e<<(uint(z)%64) | e&A<<(uint(C)%64) | (e&D<<(uint(E)%64) | e&F<<(uint(G)%64)) | (j(v(e)>>(uint(G)%64))&F | j(v(e)>>(uint(E)%64))&D | (j(v(e)>>(uint(C)%64))&A | j(v(e)>>(uint(z)%64))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	S = 24
	T = 65280
	U = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = q<<(uint(S)%32) | q&T<<(uint(U)%32) | (i(u(q)>>(uint(U)%32))&T | i(u(q)>>(uint(S)%32)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = aA
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(base.B2i32(aB != V))
	if l3 == V {
		goto a
	}
	W = o + -34
	if W == 0 {
		goto a
	}
	if u(W) < 4 {
		goto a
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	X = aC << 16
	aD = i(*B(p.Add(a, v(u(l1))+34)))
	Y = aD << 24
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	Z = aE << 8
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 37, 1))))
	H = X | Y | Z | aa
	if 256 < u(H) {
		goto d
	}
	ab = o + -38
	ac = l1 + 38
	if H == 0 {
		N = ac
		O = ab
		goto e
	}
	r = ac
	ad = Y + X + Z + aa
	K = ab
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = 24
	af = 65280
	ag = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s<<(uint(ae)%32) | s&af<<(uint(ag)%32) | (i(u(s)>>(uint(ag)%32))&af | i(u(s)>>(uint(ae)%32)))
	if u(K) <= 7 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4)))
	ah = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = ah
	Fn44266(m, c+16, l3+12, ah, 9958345, c+172, c+171)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(c))+16))
	ai = 24
	aj = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4))) = t<<(uint(ai)%32) | t&aj<<(uint(L)%32) | (i(u(t)>>(uint(L)%32))&aj | i(u(t)>>(uint(ai)%32)))
	ak = r + L
	al = K + -8
	am = ad + -1
	if am != 0 {
		r = ak
		ad = am
		K = al
		goto f
	}
	N = ak
	O = al
e:
	if u(O) < 4 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = 24
	ao = 65280
	ap = 8
	P = w<<(uint(an)%32) | w&ao<<(uint(ap)%32) | (i(u(w)>>(uint(ap)%32))&ao | i(u(w)>>(uint(an)%32))) + -1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if u(aH) <= u(P) {
		goto a
	}
	aq = i(u(O+-4) >> 2)
	if u(aq) < u(P) {
		goto g
	}
	ar = P
h:
	aI = *I(p.Add(a, u(l3)))
	Q = N + 7
	as = ar + 1
	R = aI
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-3)), 0, 4)))
	at = 24
	au = 65280
	av = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = x<<(uint(at)%32) | x&au<<(uint(av)%32) | (i(u(x)>>(uint(av)%32))&au | i(u(x)>>(uint(at)%32)))
	aw = 4
	ax = as + -1
	if ax != 0 {
		Q = Q + aw
		as = ax
		R = R + aw
		goto i
	}
a:
	m.G0 = c + 176
	return
d:
	y = Fn52838(m, c+16, 1, 13459)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150416
	ay = y + 4
	aK = Fn9639(m, ay, 1538351, 34)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = Fn8119(m, ay, H)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aR = Fn59015(m, y)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto a
	}
b:
	return
g:
	ar = aq
	goto h
c:
	aO = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn59015(m, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
}
func Fn55661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, Q, R, o, T, U, V, W, e, X, w, x, Y, f i
	var q, r, y, z, Z, A, aa, ab, s, d, ac, ad, ae, af, C, ag i
	var ah, D, ai, aj, E, ak, al, am, g, an, h, ao, F, ap, G, aq i
	var ar, as, at, au, av, aw, k, ax, H, ay, K, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, l, aK, aL, n, aM, L, aN, N, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, t i
	var a9, ba, bb, bc j
	_, _, _, _, _, _, _, _, _, _, _ = ae, ao, aq, as, ax, az, aI, aM, aO, aR, a1
	O = m.G0
	c = O - 320
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 1 {
		t = 10
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 319, 1))) = b(o)
	*B(p.Add(a, v(u(c))+318)) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 4))) = o
	*J(p.Add(a, v(u(c))+304)) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn55634(m, U, c+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, v(u(c))+300)) = X
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if u(w+50800016) < 50800000 {
		goto e
	}
	x = 7
	Y = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == Y {
		s = x
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, u(f)))
	if q != r {
		goto f
	}
	A = 0
g:
	if A == 0 {
		s = x
		goto d
	}
e:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ab = base.I32_div_u_s(i(16777216), aa)
	s = ab
d:
	d = Fn9646(m, c+164, 1549855)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = i(*B(p.Add(a, v(u(e))+48)))
	if ad != 1 {
		D = 0
		goto h
	}
	ae = Fn7953(m, d, 1547171, 12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = c + 176
	ag = Fn57668(m, e+84, 1, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		g = 11
		goto i
	}
	D = C
h:
	ai = *I(p.Add(a, v(u(c))+304))
	aj = i(*S(p.Add(a, v(u(c))+315)))
	if aj < 0 {
		goto j
	}
	E = c + 304
k:
	ak = *I(p.Add(a, v(u(e))+56))
	al = Fn53468(m, R, E, 4, s, D, ak, c+300, c+319, c+318)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = al
i:
	an = *I(p.Add(a, v(u(c))+304))
	h = i(*S(p.Add(a, v(u(c))+315)))
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	F = c + 304
m:
	ap = *I(p.Add(a, v(u(c))+308))
	if h < 0 {
		goto n
	}
	G = h
o:
	aq = Fn7953(m, d, F, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn7953(m, d, 1548150, 11)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(e))+56))
	Fn7985(m, c+12, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+12))
	k = i(*S(p.Add(a, v(u(c))+23)))
	ax = base.B2i32(k < 0)
	if k < 0 {
		goto p
	}
	H = c + 12
q:
	ay = *I(p.Add(a, v(u(c))+16))
	if k < 0 {
		goto r
	}
	K = k
s:
	az = Fn7953(m, d, H, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto t
	}
	aF = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aF {
		goto u
	}
	aG = *I(p.Add(a, v(u(c))+12))
	aH = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
u:
	if g == 10 {
		goto v
	}
	aI = Fn7953(m, d, 995706, 7)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
v:
	l = Fn52838(m, c+12, 3, 13793)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aM = base.B2i32(n < 0)
	if n < 0 {
		goto w
	}
	L = d
x:
	aN = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto y
	}
	N = n
z:
	aO = Fn9639(m, l+4, L, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto A
	}
	a1 = Fn59015(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto B
	}
	a3 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a3 {
		goto C
	}
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
C:
	a6 = i(*S(p.Add(a, v(u(c))+315)))
	if -1 < a6 {
		t = g
		goto c
	}
	a7 = *I(p.Add(a, v(u(c))+304))
	a8 = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
	t = g
c:
	m.G0 = c + 320
	return t
b:
	aX = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 315, 1))))
	if -1 < aY {
		goto D
	}
	aZ = *I(p.Add(a, v(u(c))+304))
	a0 = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
B:
	return 0
f:
	y = Fn9494(m, r, w, (q-r)>>2)
	a = m.M
	if y != 0 {
		goto E
	}
	z = q
F:
	Z = *I(p.Add(a, v(u(f))+4))
	A = base.B2i32(z != Z)
	goto g
E:
	z = y
	goto F
a:
	aT = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aU {
		goto G
	}
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
j:
	E = ai
	goto k
l:
	F = an
	goto m
n:
	G = ap
	goto o
t:
	aB = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aC {
		goto H
	}
	aD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
p:
	H = aw
	goto q
r:
	K = ay
	goto s
A:
	aQ = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = Fn59015(m, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
w:
	L = aL
	goto x
y:
	N = aN
	goto z
}
func Fn55671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, c, Q, R, T, V, W, X, x, y, o, aD, aE, aF, aG, aH i
	var Y, d, aI, aJ, aK, aL, z, e, aM, Z, aN, q, A, C, aa, ab i
	var aO, aP, aQ, aR, l, ac, aS, ad, aT, ae, af, aU, D, r, aV, ag i
	var ah, ai, aj, aW, ak, E, al, aX, F, am, an, aY, aZ, a0, a1, ao i
	var a2, a3, a4, a5, ap, a6, a7, a8, a9, G, ba, bb, bc, bd, be, K i
	var f, bf, aq, bg, s, L, N, ar, as, bh, bi, bj, bk, n, at, bl i
	var au, bm, av, aw, bn, bo, bp, bq, br, O, t, bs, bt, bu, ax, ay i
	var az i
	var aA, bv, g, bw, P, w, aB, bx j
	_, _, _, _ = aP, ba, bi, bw
	aC = m.G0
	c = aC - 192
	m.G0 = c
	if l1 != 0 {
		goto i
	}
	Q = 96
j:
	R = l0 + Q
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if T == V {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	W = 104
m:
	X = m.G4
	x = T
	y = 0
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if u(aD+-5) < 2 {
		ax = y
		goto o
	}
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))) = b(aE)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	Fn55634(m, o, c+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(c))+48))
	aH = i(*S(p.Add(a, v(u(c))+59)))
	if aH < 0 {
		goto p
	}
	Y = c + 48
q:
	d = Fn57598(m, Y, 179, W, 0, c+63)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = i(*B(p.Add(a, v(u(c))+63)))
	if aJ != 0 {
		goto r
	}
	aK = i(*S(p.Add(a, v(u(c))+59)))
	aL = *I(p.Add(a, v(u(c))+48))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	e = c + 64
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aM)
	Z = z + -120
	if 89 < u(Z) {
		goto s
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 11141184, 4)))
	q = e
	A = aN
	C = 127
t:
	if C == 0 {
		goto u
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aa)
	ab = 1
	if aa != 0 {
		q = q + ab
		A = A + ab
		C = C + -1
		goto t
	}
b:
	aQ = i(*B(p.Add(a, u(e))))
	if aQ == 0 {
		goto v
	}
	aR = Fn9471(m, e, 276951)
	a = m.M
	if aR != 0 {
		goto c
	}
v:
	l = 0
w:
	ac = e + l
	if 127 == l {
		goto x
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[55]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(aS)
	ad = l + 1
	if ad != 14 {
		l = ad
		goto w
	}
c:
	ae = 0
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = z
	if aK < ae {
		goto y
	}
	af = c + 48
z:
	*I(p.Add(a, v(u(c))+16)) = af
	Fn52178(m, 1016, 0, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = ae
	t = 1016
d:
	bs = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < bs {
		goto A
	}
	bt = *I(p.Add(a, v(u(c))+48))
	bu = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
A:
	if O == 0 {
		az = t
		goto B
	}
	ax = t
o:
	ay = x + 4
	if ay != V {
		x = ay
		y = ax
		goto n
	}
k:
	az = 0
B:
	m.G0 = c + 192
	return az
i:
	Q = 312
	goto j
l:
	W = 105
	goto m
a:
	bo = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bp {
		goto C
	}
	bq = *I(p.Add(a, v(u(c))+48))
	br = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bq, br&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	return 0
p:
	Y = aG
	goto q
r:
	aA = 0
	bv = Fn9101(m, d, aA, 1)
	a = m.M
	g = Fn9101(m, d, aA, 2)
	a = m.M
	bw = Fn9101(m, d, bv, 0)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if D != -1 {
		goto D
	}
	w = 0
e:
	aB = *J(p.Add(a, v(u(o))+24))
	if v(aB) <= v(g) {
		goto E
	}
	a0 = *I(p.Add(a, v(u(c))+48))
	a1 = i(*S(p.Add(a, v(u(c))+59)))
	if a1 < 0 {
		goto F
	}
	ao = c + 48
G:
	a2 = Fn57612(m, ao, d, g, aB, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	G = a2
f:
	*B(p.Add(a, v(u(c))+63)) = b(G)
	ba = Fn57604(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = i(*B(p.Add(a, v(u(c))+63)))
	if bc != 0 {
		O = 1
		t = y
		goto d
	}
	bd = i(*S(p.Add(a, v(u(c))+59)))
	be = *I(p.Add(a, v(u(c))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	f = c + 64
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bf)
	aq = K + -120
	if 89 < u(aq) {
		goto H
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aq<<2)), 11141184, 4)))
	s = f
	L = bg
	N = 127
I:
	if N == 0 {
		goto J
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ar)
	as = 1
	if ar != 0 {
		s = s + as
		L = L + as
		N = N + -1
		goto I
	}
g:
	bj = i(*B(p.Add(a, u(f))))
	if bj == 0 {
		goto K
	}
	bk = Fn9471(m, f, 276951)
	a = m.M
	if bk != 0 {
		goto h
	}
K:
	n = 0
L:
	at = f + n
	if 127 == n {
		goto M
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[55]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bl)
	au = n + 1
	if au != 14 {
		n = au
		goto L
	}
h:
	av = 0
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = K
	if bd < av {
		goto N
	}
	aw = c + 48
O:
	*I(p.Add(a, u(c))) = aw
	Fn52178(m, 1026, 0, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	O = av
	t = 1026
	goto d
s:
	aP = Fn9475(m, z, e, 128)
	a = m.M
	goto b
u:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aO)
	goto b
x:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(aT)
	goto c
y:
	af = aL
	goto z
D:
	r = c + 40
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))))
	ag = i(u(D)>>6) & 15
	if ag != 0 {
		goto P
	}
	ah = 16384
Q:
	ai = ah & 130560
	aj = aV<<16&-131072 | ai
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = i(u(D)>>1) & 15
	if ak != 0 {
		goto R
	}
	E = aj & 16645632
	al = ai
S:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(E)
	aX = i(u(E) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+46)), 0, 1))) = b(aX)
	*I(p.Add(a, u(r))) = al | aW&-131072
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(F) < 32769 {
		goto T
	}
	am = 4194304
U:
	if u(F) < 16385 {
		goto V
	}
	an = am
W:
	aY = base.I32_div_u_s(an, F)
	aZ = *I(p.Add(a, u(r)))
	P = base.I64_extend_i32_u(aY * (aZ & 131071))
	if v(g) <= v(P) {
		w = 0
		goto e
	}
	w = (0 - P) & (g + P + -1) & 4294967295
	goto e
P:
	ah = i(512) << (uint(ag) % 32)
	goto Q
R:
	E = aj | 131072
	al = i(512) << (uint(ak) % 32) & 130048
	goto S
T:
	am = 2097152
	goto U
V:
	an = 1048576
	goto W
E:
	if v(w) <= v(g) {
		goto X
	}
	a4 = *I(p.Add(a, v(u(c))+48))
	a5 = i(*S(p.Add(a, v(u(c))+59)))
	if a5 < 0 {
		goto Y
	}
	ap = c + 48
Z:
	a6 = Fn57612(m, ap, d, g, w, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = a6
	goto f
F:
	ao = a0
	goto G
X:
	a8 = Fn57595(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	G = a8
	goto f
Y:
	ap = a4
	goto Z
H:
	bi = Fn9475(m, K, f, 128)
	a = m.M
	goto g
J:
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(bh)
	goto g
M:
	bm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bm)
	goto h
N:
	aw = be
	goto O
}
func Fn56246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, d, al, am, E, an, ao, F, l, ap, aq, G, ar, as, f, at i
	var K, au, av, n, L, N, o, O, q, r, P, aw, Q, ax, s, R i
	var S, t, w, T, x, U, ay, V, g, e, az, W, aA, aB, aC, X i
	var aD, aE, aF, aG, Y, Z, aH, aI, y, aJ, aK, z, aL, aa, A, k i
	var aM, h, aN, ab, ac, aO, ad, ae, C, aP, aQ, af, ag, ah, aR, aS i
	var aT, aU, aV, ai, aW, aX, aY, aj, aZ, a0, a1, a2, D, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, b i
	var c j
	ak = m.G0
	d = ak - 32
	m.G0 = d
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	if c&12582912 == 0 {
		goto n
	}
	al = Fn52177(m, 1506)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = al
d:
	b = 1
b:
	m.G0 = d + 32
	return b
n:
	if c&1 == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(l2))+28))
	if E == 0 {
		goto f
	}
	an = *I(p.Add(a, v(u(l2))+32))
	ao = *I(p.Add(a, v(u(l2))+12))
	F = E
	l = an
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+ap*112)), 4, 1))))
	if aq&128 != 0 {
		goto p
	}
	G = F + -1
	if G == 0 {
		goto f
	}
	F = G
	l = l + 4
	goto o
a:
	return 0
f:
	if c&65536 == 0 {
		goto q
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	at = *I(p.Add(a, v(u(l2))+4))
	K = at + 112
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 302, 1))))
	if au != 1 {
		goto h
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 1))))
	if av&1 != 0 {
		goto h
	}
	n = 0
	L = *I(p.Add(a, v(u(f))+68))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == n {
		g = n
		goto e
	}
	o = L
	O = N
	q = K
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if P == 0 {
		g = n
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if aw != O {
		q = r
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if Q != 0 {
		o = o + 4
		O = Q
		q = r
		goto i
	}
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 303, 1))))
	if ax != 1 {
		goto r
	}
	s = 0
	R = *I(p.Add(a, v(u(f))+72))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if S == s {
		g = s
		goto e
	}
	t = K
	w = R
	T = S
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if U == 0 {
		g = s
		goto e
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 72, 4)))
	if ay != T {
		t = x
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if V != 0 {
		t = x
		w = w + 4
		T = V
		goto j
	}
r:
	g = 1
e:
	if g == 0 {
		goto d
	}
q:
	if c&48 == 0 {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if az != 2 {
		goto k
	}
	W = 1
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 302, 1))))
	if aA != W {
		goto k
	}
	aB = *I(p.Add(a, v(u(e))+24))
	if aB == 14814388 {
		b = W
		goto b
	}
k:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if aC != 2 {
		goto g
	}
	X = 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 303, 1))))
	if aD != X {
		goto g
	}
	aE = *I(p.Add(a, v(u(e))+36))
	if aE == 14814388 {
		b = X
		goto b
	}
g:
	if c&4405294268416 == 0 {
		goto s
	}
	if c&268435456 == 0 {
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 244, 4)))
	switch aG + -1 {
	case 0, 2:
		b = 5
		goto b
	default:
	}
t:
	if c&536870912 == 0 {
		goto u
	}
	Y = 5
v:
	b = Y
	goto b
p:
	ar = Fn52177(m, 1757)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = ar
	goto d
s:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 2))))
	if Z == 0 {
		goto l
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	y = 0
w:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+y)), 0, 4)))
	z = Fn56166(m, l2, aK, aH, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	aa = y + 4
	if Z<<2 == aa {
		goto x
	}
	y = aa
	goto w
u:
	Y = 3
	goto v
c:
	Fn56006(m, l0, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn56165(m, l0, l1, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b = ba
	goto b
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 0
	if z != 3 {
		goto m
	}
	A = *I(p.Add(a, v(u(l2))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 164, 4)))
	if k == 1 {
		goto c
	}
	aM = *I(p.Add(a, v(u(l0))+504))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	ab = 0
	ac = *I(p.Add(a, v(u(A))+112))
	aO = *I(p.Add(a, v(u(A))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if ac == ad {
		ah = ab
		goto y
	}
	ae = ab
	C = ac
z:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 72, 4)))
	af = ae + base.B2i32(aQ == 0)
	ag = *I(p.Add(a, u(C)))
	if ag != ad {
		ae = af
		C = ag
		goto z
	}
	ah = af
y:
	if u(ah+aN&1023) < 1021 {
		goto A
	}
	if k != 2 {
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 364, 4)))
	if u(aS) < 1018 {
		goto B
	}
	aT = Fn52177(m, 1117)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = aT
	goto d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 0
	goto c
m:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 364, 4)))
	if u(a6) < 1018 {
		goto C
	}
	a7 = Fn52177(m, 1117)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = a7
	goto d
A:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 1))))
	if u((aX+1)&255) < 65 {
		goto D
	}
	if k != 2 {
		goto c
	}
	aY = *I(p.Add(a, v(u(h))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aY
	aj = 0
	Fn52178(m, 4092, aj, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = aj
	goto b
B:
	aV = *I(p.Add(a, v(u(h))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aV
	ai = 0
	Fn52178(m, 4158, ai, d+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b = ai
	goto b
D:
	a0 = *I(p.Add(a, v(u(l0))+8))
	a1 = Fn56331(m, l2, a0, l1, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto E
	}
	if k != 2 {
		goto c
	}
	D = 0
	Fn52178(m, 4157, D, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b = D
	goto b
E:
	a4 = i(*B(p.Add(a, v(u(l2))+8)))
	if a4 != 0 {
		goto c
	}
	goto m
C:
	*I(p.Add(a, v(u(l2))+88)) = z
	b = 7
	goto b
}
func Fn58306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aq, n, ar, as, L, N, O, P, Q, y, z, R, A, S, T, U i
	var at, au, V, W, e, av, o, aw, ax, C, X, c, D, g, ay, E i
	var F, Y, f, az, aA, q, Z, r, aB, k, l, s, t, aa, aC, w i
	var aD, aE, aF, ab, ac, G, K, ad, aG, ae, aH, af, ag, x, ah, ai i
	var aI, aJ, aK, d i
	var aj, ak, al, am, an, aL, ao, ap j
	aq = m.G0
	n = aq - 16
	m.G0 = n
	if l4 != 0 {
		goto k
	}
	d = 0
a:
	m.G0 = n + 16
	return d
k:
	if l1 != -1 {
		goto l
	}
	ar = Fn9423(m, l3, l4, 878768, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	L = ar + 1
	if u(l4) < u(L) {
		goto m
	}
	N = L
n:
	d = N
	goto a
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 1))))
	switch Q + -1 {
	case 0, 1:
		goto o
	case 2, 3, 4:
		goto b
	case 5:
		goto p
	default:
	}
	if 2 <= u(Q+-12) {
		goto b
	}
o:
	e = i(u(P)>>16) & 32767
	if 62 < e {
		goto q
	}
	if e == 11 {
		goto c
	}
	if e == 33 {
		goto c
	}
h:
	aJ = Fn52806(m, l0, l1, e, l3, l4)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		d = aJ
		goto a
	}
g:
	return 0
m:
	N = l4
	goto n
b:
	if u(l4) < 3 {
		goto r
	}
	aA = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(aA)
	q = l4 + -2
	Z = 1
	r = l1 << (uint(Z) % 32)
	aB = base.B2i32(u(q) <= u(r))
	if u(q) <= u(r) {
		goto s
	}
	k = l1
t:
	l = l3 + 2
	if l&1 == 0 {
		goto u
	}
	if k == 0 {
		x = l
		goto e
	}
	s = l0
	t = l
	aa = k
v:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	w = 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC<<(uint(w)%32))), 11197008, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aD)
	aE = i(*B(p.Add(a, u(s))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE<<(uint(w)%32))), 11197009, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(aF)
	ab = t + 2
	ac = aa + -1
	if ac != 0 {
		s = s + w
		t = ab
		aa = ac
		goto v
	}
	x = ab
e:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x-aB&base.B2i32(l4&1 == ah))), 0, 1))) = b(ah)
	if u(q) <= u(r) {
		goto w
	}
	ai = r + 3
x:
	d = ai
	goto a
p:
	if 8 < u(l1) {
		goto b
	}
	aj = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if -1 < base.I32_extend8_s(y) {
		goto y
	}
	ak = aj
z:
	z = P & 512
	if z != 0 {
		goto A
	}
	al = ak
B:
	if z != 0 {
		goto C
	}
	R = y ^ 128
D:
	am = al | base.I64_extend_i32_u(R)&255
	if u(l1) < 2 {
		ap = am
		goto E
	}
	A = l0 + 1
	S = l1 + -1
	an = am
F:
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ao = an<<8 | aL
	T = S + -1
	if T != 0 {
		A = A + 1
		S = T
		an = ao
		goto F
	}
	ap = ao
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ap
	if z != 0 {
		goto G
	}
	U = 448906
H:
	at = Fn9423(m, l3, l4, U, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	V = at + 1
	if u(l4) < u(V) {
		goto I
	}
	W = V
J:
	d = W
	goto a
y:
	ak = -256
	goto z
A:
	al = aj
	goto B
C:
	R = y
	goto D
G:
	U = 47650
	goto H
I:
	W = l4
	goto J
c:
	switch l4 + -1 {
	case 0, 1:
		o = 0
		goto f
	case 2:
		goto K
	default:
	}
	ax = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ax)
	if l1 != 0 {
		goto L
	}
	f = 1
d:
	az = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 2))) = h(az)
	d = f + 2
	goto a
q:
	switch e + -63 {
	case 0:
		goto b
	case 1:
		goto h
	case 2:
		goto c
	default:
	}
	if e != 83 {
		goto h
	}
	goto c
f:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+o)), 0, 1))) = b(aw)
	d = o | 1
	goto a
K:
	if l1 != 0 {
		o = 0
		goto f
	}
	av = 10023
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(av)
	o = 2
	goto f
L:
	C = l0
	X = l1
	c = 1
M:
	D = l4 - c
	if D == 2 {
		f = c
		goto d
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if g == 92 {
		goto i
	}
	if g == 39 {
		goto i
	}
	if g != 0 {
		E = c
		goto j
	}
	if u(D) < 4 {
		f = c
		goto d
	}
	ay = 12380
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 2))) = h(ay)
	F = c + 2
N:
	Y = X + -1
	if Y != 0 {
		C = C + 1
		X = Y
		c = F
		goto M
	}
	f = F
	goto d
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 1))) = b(g)
	F = E + 1
	goto N
i:
	if u(D) < 4 {
		f = c
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))) = b(g)
	E = c + 1
	goto j
r:
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(aI)
	d = 1
	goto a
s:
	k = i(u(q) >> (uint(Z) % 32))
	goto t
u:
	if k == 0 {
		x = l
		goto e
	}
	G = l0
	K = l
	ad = k
O:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ae = 1
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG<<(uint(ae)%32))), 11197008, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(aH)
	af = K + 2
	ag = ad + -1
	if ag != 0 {
		G = G + ae
		K = af
		ad = ag
		goto O
	}
	x = af
	goto e
w:
	ai = l4
	goto x
}
func Fn58449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aM, w, Z, aN, aO, aP, aQ, aR, aa, c, aS, ab, x, aT, aU, aV i
	var y, aW, aX, z, e, ac, ad, aY, aZ, a0, ae, af, a1, a2, a3, ag i
	var ah, l, f, a4, a5, a6, ai, aj, ak, a7, al, n, a8, am, an, a9 i
	var ao, ba, bb, A, o, bc, bd, ap, C, be, aq, D, bf, E, bg, ar i
	var as, bh, q, g, bi, F, G, K, bj, at, bk, bl, bm, k, au, av i
	var bn, bo, bp, bq, br, aw, r, bs, bt, L, N, O, ax, ay, az, aA i
	var aB, P, aC, aD, bu, Q, bv, bw, bx, by, bz, bA, R, aE, bB, aF i
	var bC, aG, bD, s, aH, S, aI, T, V, bE, W, X, aJ, bF, Y, aK i
	var bG, t i
	var aL, d j
	_, _, _, _ = aY, a1, bv, by
	aM = m.G0
	w = aM - 16
	m.G0 = w
	Z = 10
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 412, 1))))
	if aN != 0 {
		t = Z
		goto d
	}
	aO = *I(p.Add(a, v(u(l2))+196))
	if aO == 0 {
		t = Z
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	aa = 0
	c = Fn59055(m, aa, 500, aa)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	ab = c + 16
	aL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aL
	x = c + 24
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aT
	*I(p.Add(a, u(ab))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	aV = aU + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(aV))
o:
	y = Fn58298(m, aP, l3, l4, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn57561(m, l6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = 1
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 544, 8))) = d
	ac = l6 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 1128, 1))) = b(z)
	*I(p.Add(a, v(u(l6))+1084)) = e
	*J(p.Add(a, v(u(l6))+1076)) = d
	ad = l6 + 564
	*I(p.Add(a, v(u(l6))+548)) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+560)), 0, 4))) = e
	*I(p.Add(a, u(ac))) = ad
	aY = 556
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l6, i(556), 4)))))
	a0 = aZ + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l6, i(556), 4))), u(a0))
	*J(p.Add(a, u(l6))) = d
	ae = l6 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = d
	*I(p.Add(a, v(u(l6))+540)) = e
	*J(p.Add(a, v(u(l6))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+16)), 0, 4))) = e
	af = l6 + 20
	*I(p.Add(a, v(u(l6))+4)) = af
	*I(p.Add(a, u(ae))) = af
	a1 = 12
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l6, i(12), 4)))))
	a3 = a2 + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l6, i(12), 4))), u(a3))
	*J(p.Add(a, v(u(l6))+1104)) = 12231
	*J(p.Add(a, v(u(l6))+1096)) = d
	*H(p.Add(a, v(u(l6))+1088)) = h(e)
	*B(p.Add(a, v(u(l6))+1090)) = b(e)
	*I(p.Add(a, v(u(l6))+1112)) = l6
	Fn57559(m, l6)
	a = m.M
	ag = *I(p.Add(a, v(u(l2))+188))
	ah = l2 + 192
	if ag == ah {
		goto g
	}
	l = ag
p:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if a4 != l3 {
		goto e
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if a5 != 0 {
		goto b
	}
	a6 = i(*H(p.Add(a, v(u(f))+8)))
	ai = a6 & 1023
	if ai == 0 {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 100, 4)))
	n = 0
q:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	am = a8 + n*12
	an = -1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 40, 4)))
	ao = a9 & 1023
	if ao == 0 {
		C = an
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 60, 4)))
	A = 0
	o = bb
r:
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 2))))
	if bc&4095 != 0 {
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bd != ba {
		goto i
	}
	C = A
h:
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 2))))
	if be&4095 != 0 {
		goto s
	}
	if ak == 0 {
		goto j
	}
	aq = ak
	D = 36
t:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	E = bf + D
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+-36)), 0, 2))))
	if C != bg {
		goto c
	}
	ar = E + -8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	q = bh + n*20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 13, 1))))
	if bi&64 == 0 {
		goto u
	}
	if g != as {
		goto b
	}
	if g != -4 {
		goto c
	}
	F = *I(p.Add(a, u(q)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if K != bj {
		r = 0
		goto f
	}
	at = 1
	if K == 0 {
		r = at
		goto f
	}
	bk = *I(p.Add(a, u(F)))
	bl = *I(p.Add(a, v(u(G))+4))
	bm = *I(p.Add(a, v(u(F))+4))
	k = 0
	au = K
v:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bm+k)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bl+k)), 0, 4)))
	if av != bn {
		goto k
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bk+k)), 0, 4)))
	bp = *I(p.Add(a, u(G)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+k)), 0, 4)))
	br = Fn9463(m, bo, bq, av)
	a = m.M
	if br != 0 {
		goto k
	}
	aw = au + -1
	if aw == 0 {
		r = at
		goto f
	}
	k = k + 4
	au = aw
	goto v
d:
	m.G0 = w + 16
	return t
a:
	return 0
l:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aJ == 0 {
		t = X
		goto d
	}
	Y = aJ
w:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	Fn59057(m, c, Y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aK != 0 {
		Y = aK
		goto w
	}
	t = X
	goto d
g:
	X = 10
	goto l
e:
	aH = *I(p.Add(a, v(u(l))+4))
	if aH == 0 {
		goto x
	}
	S = aH
y:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aI != 0 {
		S = aI
		goto y
	}
	W = S
z:
	if W != ah {
		l = W
		goto p
	}
	goto g
b:
	Q = *I(p.Add(a, v(u(f))+20))
	if Q == 0 {
		goto A
	}
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Q, i(164), 4))), base.Ui32(i(1))))
	bw = Fn58035(m, 0, f, l2, y, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Q, i(164), 4))), base.Ui32(i(1))))
	s = bw
m:
	if s != 10 {
		X = s
		goto l
	}
	goto e
s:
	Fn58989(m, 1085572, 516888, 1745)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	C = an
	goto h
i:
	ap = A + 1
	if ao != ap {
		A = ap
		o = o + 12
		goto r
	}
	goto B
j:
	aD = n + 1
	if aD != ai {
		n = aD
		goto q
	}
	goto e
c:
	aC = aq + -1
	if aC != 0 {
		aq = aC
		D = D + 96
		goto t
	}
	goto j
u:
	if g != as {
		goto b
	}
	if g == -1 {
		goto c
	}
	bs = *I(p.Add(a, u(q)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	L = 0
	if g == L {
		P = L
		goto n
	}
	N = bs
	O = bt
	ax = g
C:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ay != az {
		goto D
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		N = N + aA
		O = O + aA
		ax = aB
		goto C
	}
	P = L
n:
	if P != 0 {
		goto b
	}
	goto c
E:
	if r != 0 {
		goto c
	}
	goto b
f:
	goto E
k:
	r = 0
	goto f
D:
	P = ay - az
	goto n
A:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 264, 4)))
	bA = *I(p.Add(a, v(u(f))+16))
	R = 0
	aE = Fn54127(m, bz, w+12, bA, R, R, R)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aF = Fn58035(m, 0, f, l2, y, l5)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aE == 0 {
		s = aF
		goto m
	}
	aG = 0
	Fn53890(m, aE, aG, aG)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	s = aF
	goto m
x:
	T = l
F:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if T != bE {
		T = V
		goto F
	}
	W = V
	goto z
}
func Fn58922(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, O, s, P, Q, R, S, t, f, w, T, V, x, W, y i
	var z, X, Y, Z, n, d, q, g, A, C, aa, ab, ac, D, E, ad i
	var ae, af, ag, F, ah, ai, G, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, K, aD, aE, aF, aG i
	var aH, aI, o, aJ, aK, aL, aM, aN, aO, aP, L, aQ, aR, aS i
	var l, e, aT, aU, aV, r, aW j
	_, _, _, _, _, _, _, _, _, _ = T, X, aa, ad, ah, al, as, aw, aA, aN
	N = m.G0
	c = N - 1168
	m.G0 = c
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if O != 3 {
		goto f
	}
	s = Fn58957(m, l0, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 10 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 1002737
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if Q != 3 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if R != 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if S != 0 {
		goto c
	}
	r = 0
i:
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	K = aC + 80
	Fn55733(m, K, l0, c+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aE != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 617
	*I(p.Add(a, v(u(c))+1160)) = 338297
	aW = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = aW
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, aF+256, c+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn55719(m, K, c+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	o = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(256), 4))), u(aI))
	aJ = base.AtomicLoad32_8u(m, o, i(284))
	if aJ != 1 {
		goto d
	}
	aK = 0
	base.AtomicStore32_8(m, o, i(284), aK)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 260, 4)))
	Fn57688(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	aO = *I(p.Add(a, k[52]))
	*I(p.Add(a, k[52])) = aO + 1
d:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 453, 1))) = b(aP)
	if r == 0 {
		goto e
	}
	L = *I(p.Add(a, v(u(l0))+264))
	if L == 0 {
		goto j
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 6284, 4)))
	if aQ != 0 {
		goto e
	}
j:
	aR = 0
	*B(p.Add(a, v(u(l0))+237)) = b(aR)
	Fn58898(m, r, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(l0))+216)) = 9359917
g:
	m.G0 = c + 1168
	return s
k:
	aV = *J(p.Add(a, v(u(c))+1144))
	aA = Fn53157(m, c+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = aV
	goto i
f:
	Fn58989(m, 981956, 503479, 3654)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	Fn58989(m, 981956, 503479, 3090)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = c + 32
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	w = c + 44
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = l
	*I(p.Add(a, v(u(c))+28)) = w
	T = 36
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	x = 1
	W = V + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(W))
	y = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	z = c + 588
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = l
	*I(p.Add(a, v(u(c))+572)) = z
	X = 580
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	Z = Y + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(Z))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	n = *I(p.Add(a, v(u(l0))+384))
	d = c + 24
	q = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	A = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	C = c + 588
	*I(p.Add(a, v(u(d))+548)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(A))) = C
	aa = 556
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ac = ab + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ac))
	*J(p.Add(a, u(d))) = e
	D = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	E = c + 44
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(D))) = E
	ad = 12
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	af = ae + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(af))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 224
	*I(p.Add(a, v(u(c))+1160)) = 338445
	aT = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+16)) = aT
	Fn52839(m, n+4, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+388))
	if F == 0 {
		goto l
	}
	ah = Fn58979(m, l0, F, c+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if G == 0 {
		goto m
	}
	Fn58963(m, l0, G, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+392))
	al = Fn58979(m, l0, ak, c+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
m:
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, n, i(32))
	if ao != 1 {
		goto n
	}
	ap = 0
	base.AtomicStore32_8(m, n, i(32), ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = at + 1
n:
	Fn57561(m, c+24)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto k
	}
b:
	av = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn53157(m, c+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn59218(m *base.Module, l0 int32) {
	a := m.M
	var y, S, c, z, T, U, V, n, W, o, e, g, X, Y, Z, aa i
	var ab, A, ac, ad, ae, C, af, ag, D, ah, E, f, d, F, k, G i
	var ai, q, l, aj, r, ak, al, K, am, an, ao, L, ap, aq, s, N i
	var ar, as, at, au, O, av, aw, P, Q, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, t, aK, aL, aM i
	var R, aN, w, x, aO, aP j
	_, _, _, _ = aE, aG, aI, aL
	y = 0
	S = m.G0
	c = S - 96
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y < T {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = R
	*I(p.Add(a, v(u(c))+76)) = 11535592
	Fn60644(m, c+76, n, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	o = y
	e = 0
i:
	if n <= e {
		goto j
	}
	g = *I(p.Add(a, v(u(c))+80))
	if g < -1 {
		goto k
	}
	X = *I(p.Add(a, v(u(c))+84))
	if g < X {
		A = g
		goto l
	}
k:
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn60648(m, c+76, g+1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		goto m
	}
	ab = *I(p.Add(a, v(u(c))+80))
	A = ab
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+A<<2)), 0, 4))) = o
	ad = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+80)) = ad + 1
m:
	ae = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if af <= e {
		D = 0
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	aN = j(*B(p.Add(a, base.MemoryEA(m, v(u(ag+e<<3)), 3, 1))))
	D = base.B2i32(aN<<24 == 117440512)
n:
	o = D + o
	e = e + 1
	goto i
e:
	m.G0 = c + 96
	return
d:
	return
b:
	aK = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn60645(m, c+76)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto d
j:
	ah = 2
	*H(p.Add(a, v(u(c))+16)) = h(ah)
	*I(p.Add(a, v(u(c))+12)) = 11515044
	E = 0
	f = E
	d = E
o:
	F = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if n <= f {
		goto p
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if G <= f {
		x = 0
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(ai+f<<3)), 0, 8)))
	q = base.I32_wrap_i64(w)
	l = i(u(q) >> 24)
	switch l {
	case 0, 1, 2, 3, 4, 5, 8, 9, 10, 11, 12, 14, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 30, 32, 33, 35, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58:
		x = w
		goto f
	case 6, 13, 15, 18, 28, 29, 31, 36:
		goto q
	case 7:
		t = d
		goto g
	case 34, 41:
		goto r
	default:
	}
	if l != 255 {
		goto s
	}
	x = w
f:
	if d < 0 {
		goto a
	}
	if G <= d {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+d<<3)), 0, 8))) = base.I64_extend32_s(x)
a:
	t = d + 1
g:
	f = f + 1
	d = t
	goto o
t:
	aG = Fn60353(m, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = Fn60645(m, c+76)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto e
c:
	aD = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn60353(m, c+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto b
p:
	Fn60657(m, k, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto t
s:
	Fn9185(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s = q & 16777215
	N = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if s <= ar {
		goto u
	}
	Fn59216(m, l0, 66314)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	t = d
	goto g
q:
	aj = *I(p.Add(a, v(u(c))+80))
	r = q & 16777215
	if aj <= r {
		K = 0
		goto v
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+r<<2)), 0, 4)))
	K = al
v:
	am = Fn59225(m, l0, l, r-K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if d < 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if ap <= d {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq+d<<3)), 0, 8))) = base.I64_extend_i32_s(am)
	goto a
u:
	if s != 0 {
		goto w
	}
	O = 0
x:
	av = Fn59225(m, l0, l, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+8))
	if d < 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if ax <= d {
		goto h
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+d<<3)), 0, 8))) = base.I64_extend_i32_s(av)
h:
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 136, 1))) = b(az)
	goto a
w:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+s<<2+-4)), 0, 4)))
	O = au
	goto x
}
func Fn60715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, h, k, b, l, n, o, q, r, s, t, c, w, x, d, y i
	var z, A, B, C, D, e, E, F, G, f, H, I i
	var K, g, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG j
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	var aX, aY, aZ, a0, a1 j
	L = m.G0
	h = L - 192
	m.G0 = h
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(g) < v(N) {
		if v(g) <= v(K) {
			ac = *J(p.Add(a, u(l0)))
			ad = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = ad
			s = 8
			t = l0 + s
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			c = l1 + s
			af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, u(t))) = af
			*J(p.Add(a, u(l1))) = ac
			*J(p.Add(a, u(c))) = ae
			ag = *J(p.Add(a, u(l2)))
			ah = *J(p.Add(a, u(l1)))
			if v(ah) <= v(ag) {
			} else {
				ai = *J(p.Add(a, u(l1)))
				aj = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aj
				ak = *J(p.Add(a, u(c)))
				w = l2 + 8
				al = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				*J(p.Add(a, u(c))) = al
				*J(p.Add(a, u(l2))) = ai
				*J(p.Add(a, u(w))) = ak
			}
		} else {
			Y = *J(p.Add(a, u(l0)))
			Z = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = Z
			o = 8
			q = l0 + o
			aa = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + o
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = ab
			*J(p.Add(a, u(l2))) = Y
			*J(p.Add(a, u(r))) = aa
		}
	} else {
		if v(g) <= v(K) {
		} else {
			O = *J(p.Add(a, u(l1)))
			P = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = P
			k = 8
			b = l1 + k
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			l = l2 + k
			R = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(b))) = R
			*J(p.Add(a, u(l2))) = O
			*J(p.Add(a, u(l))) = Q
			S = *J(p.Add(a, u(l1)))
			T = *J(p.Add(a, u(l0)))
			if v(T) <= v(S) {
			} else {
				U = *J(p.Add(a, u(l0)))
				V = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = V
				n = l0 + 8
				W = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				X = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(n))) = X
				*J(p.Add(a, u(l1))) = U
				*J(p.Add(a, u(b))) = W
			}
		}
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	an = *J(p.Add(a, u(l2)))
	if v(an) <= v(am) {
	} else {
		ao = *J(p.Add(a, u(l2)))
		ap = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = ap
		x = 8
		d = l2 + x
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		y = l3 + x
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		*J(p.Add(a, u(d))) = ar
		*J(p.Add(a, u(l3))) = ao
		*J(p.Add(a, u(y))) = aq
		as = *J(p.Add(a, u(l2)))
		at = *J(p.Add(a, u(l1)))
		if v(at) <= v(as) {
		} else {
			au = *J(p.Add(a, u(l1)))
			av = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = av
			z = l1 + 8
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			ax = *J(p.Add(a, u(d)))
			*J(p.Add(a, u(z))) = ax
			*J(p.Add(a, u(l2))) = au
			*J(p.Add(a, u(d))) = aw
			ay = *J(p.Add(a, u(l1)))
			az = *J(p.Add(a, u(l0)))
			if v(az) <= v(ay) {
			} else {
				aA = *J(p.Add(a, u(l0)))
				aB = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aB
				A = 8
				B = l0 + A
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				C = l1 + A
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				*J(p.Add(a, u(B))) = aD
				*J(p.Add(a, u(l1))) = aA
				*J(p.Add(a, u(C))) = aC
			}
		}
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aF = *J(p.Add(a, u(l3)))
	if v(aF) <= v(aE) {
	} else {
		aG = *J(p.Add(a, u(l3)))
		aH = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = aH
		D = 8
		e = l3 + D
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		E = l4 + D
		aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(e))) = aJ
		*J(p.Add(a, u(l4))) = aG
		*J(p.Add(a, u(E))) = aI
		aK = *J(p.Add(a, u(l3)))
		aL = *J(p.Add(a, u(l2)))
		if v(aL) <= v(aK) {
		} else {
			aM = *J(p.Add(a, u(l2)))
			aN = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = aN
			F = l2 + 8
			aO = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			aP = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(F))) = aP
			*J(p.Add(a, u(l3))) = aM
			*J(p.Add(a, u(e))) = aO
			aQ = *J(p.Add(a, u(l2)))
			aR = *J(p.Add(a, u(l1)))
			if v(aR) <= v(aQ) {
			} else {
				aS = *J(p.Add(a, u(l1)))
				aT = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aT
				G = 8
				f = l1 + G
				aU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				H = l2 + G
				aV = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
				*J(p.Add(a, u(f))) = aV
				*J(p.Add(a, u(l2))) = aS
				*J(p.Add(a, u(H))) = aU
				aW = *J(p.Add(a, u(l1)))
				aX = *J(p.Add(a, u(l0)))
				if v(aX) <= v(aW) {
				} else {
					aY = *J(p.Add(a, u(l0)))
					aZ = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = aZ
					I = l0 + 8
					a0 = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
					a1 = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(I))) = a1
					*J(p.Add(a, u(l1))) = aY
					*J(p.Add(a, u(f))) = a0
				}
			}
		}
	}
	m.G0 = h + 192
	return
}
func Fn61192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b j
	var c, d, f, g, h, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if b == -1 {
		goto b
	}
	c = 0
	d = Fn61193(m, l0, l1, l5, l2, l3, b, c, c, 0, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto c
	}
b:
	g = Fn61194(m, l0, l1, l2, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = g
c:
	return e
a:
	return 0
}
func Fn61193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	a := m.M
	var t, ad, c, ae, f, af, ag, w, ah, x, ai, aj, ak, al, n, am i
	var y, an, r, z, d, ao, ap, A, aq, ar, C, o, as, D, at, au i
	var av, E, F, G, aw, ax, K, ay, az, L, aA, aB, aC, aD, q, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, N, aN, aO, aP, O, P, aQ, Q i
	var aR, e, aS, R, aT, aU, aV, aW, aX, aY, l i
	var h, T, V, W, X, Y, Z, aa, aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm j
	var bn, bo, bp, g, bq, ab, s, br, bs, bt, bu, bv, bw, bx, by, bz j
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP j
	var bQ, bR, bS, bT, ac, k j
	t = 0
	ad = m.G0
	c = ad - 1136
	m.G0 = c
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	f = c - (ae+2239)&131056
	m.G0 = f
	af = Fn61133(m, l0, l1, l5, 3, f, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	if l2&1 != 0 {
		goto g
	}
	w = 2224
h:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	x = m.T0[ah].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, f, l3, w, l2, c+1132, c+16, c+15)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if -1 < aj {
		n = t
		goto i
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 300, 4)))
	n = al
i:
	if x != 0 {
		O = l2
		P = x
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	y = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, l1, n, c+1132, c+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	s = -1
k:
	ap = i(*B(p.Add(a, v(u(l1))+6)))
	if ap&128 == 0 {
		goto l
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if A == 255 {
		goto m
	}
	C = A + 1
n:
	o = c + 16 + C
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	D = as << 24
	if -1 < D {
		goto o
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	av = i(*B(p.Add(a, v(u(o))+1)))
	*J(p.Add(a, u(c))) = s
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = E + 344
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if G == 255 {
		goto p
	}
	K = G + 1
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4)))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 358, 2))))
	*I(p.Add(a, v(u(c))+1132)) = ay - (n + az)
	L = Fn61192(m, l0, F, l3+K, 0, c, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+1132))
	br = *J(p.Add(a, u(c)))
	Fn61159(m, l0, aB+4, br)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(c))+1132))
	q = at<<8 | au | av<<16 | D + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 3, 1))) = b(q)
	aE = *I(p.Add(a, v(u(c))+1132))
	aF = i(u(q) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 2, 1))) = b(aF)
	aG = *I(p.Add(a, v(u(c))+1132))
	aH = i(u(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 1, 1))) = b(aH)
	aI = *I(p.Add(a, v(u(c))+1132))
	aJ = i(u(q) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))) = b(aJ)
	if L != 0 {
		l = L
		goto d
	}
	aK = Fn61134(m, l0, F, l5, 3, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = aK
d:
	m.G0 = c + 1136
	return l
e:
	l = -1
	goto d
a:
	return 0
g:
	w = l4
	goto h
f:
	if P == 32738 {
		l = -1
		goto d
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	Q = l9 & aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4)))
	e = aR - n
	switch n + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
		ac = -1
	}
y:
	k = ac
c:
	if k == -1 {
		goto z
	}
	aS = *I(p.Add(a, v(u(c))+1132))
	R = Fn61193(m, l0, l1, O, l3, l4, k, f, aS, l5, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if R < 1 {
		l = R
		goto d
	}
z:
	aU = *I(p.Add(a, v(u(c))+1132))
	aV = Fn61195(m, l0, l1, l3, f, aU, c+16, l6, l7, l8, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn61134(m, l0, l1, l5, 3, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		l = aV
		goto d
	}
	goto e
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 544, 4)))
	d = c + 16 + y - (0 + z)
	switch z + -2 {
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
		g = 0
	}
b:
	ao = i(*B(p.Add(a, v(u(r))+528)))
	if ao&5 != 0 {
		ab = g
		goto H
	}
	bq = j(*U(p.Add(a, v(u(r))+272)))
	ab = g * bq
H:
	s = ab
	goto k
A:
	bo = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bp = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	g = bo<<8 | bp
	goto b
B:
	bl = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bm = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bn = j(*B(p.Add(a, u(d))))
	g = bl<<8 | bm | bn<<16
	goto b
C:
	bh = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bi = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bj = j(*B(p.Add(a, v(u(d))+1)))
	bk = j(*B(p.Add(a, u(d))))
	g = bh<<8 | bi | bj<<16 | bk<<24
	goto b
D:
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bd = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	be = j(*B(p.Add(a, v(u(d))+2)))
	bf = j(*B(p.Add(a, v(u(d))+1)))
	bg = j(*B(p.Add(a, u(d))))
	g = bc<<8 | bd | be<<16 | bf<<24 | bg<<32
	goto b
E:
	a6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	a7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	a8 = j(*B(p.Add(a, v(u(d))+3)))
	a9 = j(*B(p.Add(a, v(u(d))+2)))
	ba = j(*B(p.Add(a, v(u(d))+1)))
	bb = j(*B(p.Add(a, u(d))))
	g = a6<<8 | a7 | a8<<16 | a9<<24 | ba<<32 | bb<<40
	goto b
F:
	aZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	a0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	a1 = j(*B(p.Add(a, v(u(d))+4)))
	a2 = j(*B(p.Add(a, v(u(d))+3)))
	a3 = j(*B(p.Add(a, v(u(d))+2)))
	a4 = j(*B(p.Add(a, v(u(d))+1)))
	a5 = j(*B(p.Add(a, u(d))))
	g = aZ<<8 | a0 | a1<<16 | a2<<24 | a3<<32 | a4<<40 | a5<<48
	goto b
G:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	T = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	g = h<<(uint(T)%64) | h&V<<(uint(W)%64) | (h&X<<(uint(Y)%64) | h&Z<<(uint(aa)%64)) | (j(v(h)>>(uint(aa)%64))&Z | j(v(h)>>(uint(Y)%64))&X | (j(v(h)>>(uint(W)%64))&V | j(v(h)>>(uint(T)%64))))
	goto b
o:
	N = 4
	aN = *I(p.Add(a, v(u(l1))+44))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, f, l3, 2224, N, c+1132, c+16, c+15)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = N
	P = aO
	goto f
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8))) = s
	aM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+496)), 0, 4))) = 121
	goto e
m:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	C = aq<<8 | ar + 3
	goto n
p:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	K = aw<<8 | ax + 3
	goto q
r:
	bT = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	ac = bT << 10
	goto y
s:
	bR = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	bS = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	k = bR<<18 | bS<<10
	goto c
t:
	bO = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	bP = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bQ = j(*B(p.Add(a, u(e))))
	k = bO<<18 | bP<<10 | bQ<<26
	goto c
u:
	bK = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bL = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	bM = j(*B(p.Add(a, v(u(e))+1)))
	bN = j(*B(p.Add(a, u(e))))
	k = bK<<18 | bL<<10 | bM<<26 | bN<<34
	goto c
v:
	bF = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	bG = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bH = j(*B(p.Add(a, v(u(e))+2)))
	bI = j(*B(p.Add(a, v(u(e))+1)))
	bJ = j(*B(p.Add(a, u(e))))
	k = bF<<18 | bG<<10 | bH<<26 | bI<<34 | bJ<<42
	goto c
w:
	bz = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bA = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bB = j(*B(p.Add(a, v(u(e))+3)))
	bC = j(*B(p.Add(a, v(u(e))+2)))
	bD = j(*B(p.Add(a, v(u(e))+1)))
	bE = j(*B(p.Add(a, u(e))))
	k = bz<<18 | bA<<10 | bB<<26 | bC<<34 | bD<<42 | bE<<50
	goto c
x:
	bs = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bt = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	bu = j(*B(p.Add(a, v(u(e))+4)))
	bv = j(*B(p.Add(a, v(u(e))+3)))
	bw = j(*B(p.Add(a, v(u(e))+2)))
	bx = j(*B(p.Add(a, v(u(e))+1)))
	by = j(*B(p.Add(a, u(e))))
	k = bs<<18 | bt<<10 | bu<<26 | bv<<34 | bw<<42 | bx<<50 | by<<58
	goto c
}
func Fn64494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, c, z, ai, A, C, k, l, f, aj, ak, al, D, am, an, ao i
	var ap, n, E, o, F, G, H, e, g, K, aq, ar, L, as, at, au i
	var N, q, O, r, s, av, h, aw, ax, ay, az, P, t, Q, R, S i
	var aA, aB, aC, aD, w, aE, x, T, U, V, d, aF, W, y, X, Y i
	var Z, aG, aa, aH, aI, ab, aJ, aK, ac, aL, aM, aN, ad, aO, aP, ae i
	var af, ag, aQ j
	_ = aB
	ah = m.G0
	c = ah - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	*I(p.Add(a, v(u(c))+4)) = l0 + 8
	z = 1
	*B(p.Add(a, v(u(c))+8)) = b(z)
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 57, 1))))
	if ai != z {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if A == C {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = A
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = k
	*B(p.Add(a, v(u(c))+57)) = b(aj)
	ak = i(*B(p.Add(a, v(u(l0))+56)))
	al = 2 - ak
	*B(p.Add(a, v(u(c))+56)) = b(al)
	af = 0
	*J(p.Add(a, v(u(c))+48)) = af
	D = 0
	*B(p.Add(a, v(u(c))+45)) = b(D)
	*J(p.Add(a, v(u(c))+36)) = af
	*B(p.Add(a, v(u(c))+33)) = b(D)
	am = *I(p.Add(a, u(f)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i, i) i)(m, f, c+56, c+44, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = n
	ag = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+16)) = ag
	E = *I(p.Add(a, v(u(c))+20))
	o = base.I32_wrap_i64(ag) & 255
	if o != 0 {
		goto l
	}
	F = E
m:
	if o != 0 {
		goto n
	}
	G = c + 36
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F == H {
		goto d
	}
	e = n
	g = E
p:
	if o != 0 {
		goto q
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if u(K+-1) < 2 {
		goto r
	}
	if K != 0 {
		goto s
	}
	Fn52199(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 64
	return ae
c:
	aD = i(*B(p.Add(a, v(u(l0))+56)))
	if aD != 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))))
	if aE != 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	U = x + -4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	d = U - V
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	W = aF + -1
	*I(p.Add(a, v(u(d))+8)) = W
	y = *I(p.Add(a, u(w)))
	if W == 0 {
		goto t
	}
	X = (T+3)&-4 + 4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if X+V != Y {
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = Y - X
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	*I(p.Add(a, v(u(ab))+4)) = aJ - T
f:
	aK = *I(p.Add(a, v(u(l0))+52))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aK != ac {
		goto u
	}
	Fn64492(m, l0+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
v:
	ae = 0
	goto h
a:
	aA = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = Fn64452(m, c+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
g:
	return 0
w:
	ae = 195
	goto h
d:
	goto w
l:
	F = n
	goto m
n:
	G = c + 40
	goto o
i:
	if Q != H {
		e = R
		g = S
		goto p
	}
	goto d
x:
	t = *I(p.Add(a, u(g)))
	*I(p.Add(a, v(u(c))+20)) = t
	Q = t
	R = e
	S = t
	goto i
j:
	ax = *I(p.Add(a, u(f)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, f, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = l + 8
	if P != C {
		l = P
		goto k
	}
	goto c
r:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if aw != k {
		goto x
	}
	goto j
q:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if u(L+-1) < 2 {
		goto y
	}
	if L != 0 {
		goto z
	}
	Fn52199(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
s:
	Fn52199(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
y:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if au == k {
		goto j
	}
	N = *I(p.Add(a, v(u(e))+4))
	if N == 0 {
		goto A
	}
	q = N
B:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if O != 0 {
		q = O
		goto B
	}
	h = q
C:
	*I(p.Add(a, v(u(c))+24)) = h
	Q = h
	R = h
	S = g
	goto i
z:
	Fn52199(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
A:
	r = e
D:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != av {
		r = s
		goto D
	}
	h = s
	goto C
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 16
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if Z == 0 {
		goto E
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if d == aG {
		goto b
	}
E:
	aa = *I(p.Add(a, u(y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if d == aH {
		goto b
	}
	Fn64412(m, aa, c+44)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	goto b
u:
	aM = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = aM + -1
	aN = *I(p.Add(a, v(u(l0))+28))
	ad = ac + aN
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	aP = aO | 4
	*B(p.Add(a, u(ad))) = b(aP)
	goto v
}
func Fn64922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, c, t, w, x, y, z, A, B, C, D, E, d, F, G i
	var H, K, L, N, O, P, e, Q, R, T, U, V, W, X, Y, Z i
	var f, aa, ab, ac, ad, ae, af, ag, ah, ai, g, aj, ak, al, am, an i
	var ao, ap, aq, ar, h, as, at, au, av, aw, ax, ay, az, aA, l, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, o, aT, aU, aV, aW, aX, aY, aZ, a0, a1, q, a2, a3, a4 i
	var a5, a6, a7, a8, a9, r, ba, bb, bc, bd, be i
	var bf j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y, B, H, L, U, W, ad, af, am, ao, av, ax, aE, aG, aN, aP
	_, _, _ = aW, a4, bc
	s = m.G0
	b = s - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, 275229, b+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+24)) = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	y = Fn7950(m, b+8, 103089, 26)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9478(m, l0)
	a = m.M
	B = Fn7953(m, b+8, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+8))
	E = i(*S(p.Add(a, v(u(b))+19)))
	if E < 0 {
		goto d
	}
	d = b + 8
e:
	F = *I(p.Add(a, k[57]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, d, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn7950(m, b+8, 162836, 11)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+8))
	P = i(*S(p.Add(a, v(u(b))+19)))
	if P < 0 {
		goto f
	}
	e = b + 8
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	R = *I(p.Add(a, k[57]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, e, Q, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn7950(m, b+8, 208866, 17)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+8))
	Z = i(*S(p.Add(a, v(u(b))+19)))
	if Z < 0 {
		goto h
	}
	f = b + 8
i:
	aa = *I(p.Add(a, u(l6)))
	ab = *I(p.Add(a, k[57]))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, f, aa, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn7950(m, b+8, 208696, 30)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+8))
	ai = i(*S(p.Add(a, v(u(b))+19)))
	if ai < 0 {
		goto j
	}
	g = b + 8
k:
	aj = *I(p.Add(a, u(l6)))
	ak = *I(p.Add(a, k[57]))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, g, aj, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn7950(m, b+8, 102889, 24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(b))+8))
	ar = i(*S(p.Add(a, v(u(b))+19)))
	if ar < 0 {
		goto l
	}
	h = b + 8
m:
	as = *I(p.Add(a, u(l6)))
	at = *I(p.Add(a, k[57]))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	av = m.T0[au].(func(*base.Module, i, i, i) i)(m, h, as, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn7950(m, b+8, 21772, 32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(b))+8))
	aA = i(*S(p.Add(a, v(u(b))+19)))
	if aA < 0 {
		goto n
	}
	l = b + 8
o:
	aB = *I(p.Add(a, u(l6)))
	aC = *I(p.Add(a, k[57]))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, l, aB, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn7950(m, b+8, 488272, 12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(b))+8))
	aJ = i(*S(p.Add(a, v(u(b))+19)))
	if aJ < 0 {
		goto p
	}
	n = b + 8
q:
	aK = *I(p.Add(a, u(l6)))
	aL = *I(p.Add(a, k[57]))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i) i)(m, n, aK, l7)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn7950(m, b+8, 227300, 14)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(b))+8))
	aS = i(*S(p.Add(a, v(u(b))+19)))
	if aS < 0 {
		goto r
	}
	o = b + 8
s:
	aT = *I(p.Add(a, u(l6)))
	aU = *I(p.Add(a, k[57]))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i) i)(m, o, aT, l8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a7 = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < a7 {
		goto t
	}
	a8 = *I(p.Add(a, v(u(b))+8))
	a9 = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
t:
	r = *I(p.Add(a, v(u(b))+24))
	if r == 0 {
		goto u
	}
	ba = *I(p.Add(a, v(u(b))+28))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto v
	}
u:
	m.G0 = b + 32
	return
b:
	return
a:
	aY = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aZ {
		goto w
	}
	a0 = *I(p.Add(a, v(u(b))+8))
	a1 = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if q == 0 {
		goto x
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto y
	}
x:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto b
d:
	d = D
	goto e
f:
	e = O
	goto g
h:
	f = Y
	goto i
j:
	g = ah
	goto k
l:
	h = aq
	goto m
n:
	l = az
	goto o
p:
	n = aI
	goto q
r:
	o = aR
	goto s
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65058(m *base.Module, l0 int32) int32 {
	var ai u
	a := m.M
	var aj, c, t, ak, g, l, al, q, am, P, Q, an, R, T, d, ao i
	var ap, w, V, aq, x, W, e, X, y, ar, as, at, Y, h, au, z i
	var A, av, aw, C, Z, r, aa, D, ab, E, ax, F, G, ay, H, K i
	var az, ac, L, aA, aB, ad, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, n, aS, aT, ae, af, aU, aV, f, o, aW i
	var ag, N, ah, O, aX, aY, s i
	var aZ, a0, a1 j
	_, _, _, _, _, _ = aC, aF, aI, aL, aP, aY
	aj = m.G0
	c = aj - 32
	m.G0 = c
	t = 1
	if l0 == 0 {
		s = t
		goto a
	}
	ak = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 23988224, 4)))
	if g == ak {
		s = t
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = Fn9563(m, 23988188, 0)
	a = m.M
	if al != 0 {
		goto l
	}
	q = 23988188
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = q
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	P = *I(p.Add(a, u(g)))
	if u((am-P)>>4) <= u(l) {
		f = q
		goto b
	}
	Q = P + l<<4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if R < 0 {
		goto n
	}
	T = R
o:
	if T == 0 {
		f = q
		goto b
	}
	d = Fn9626(m, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = 0
	V = Fn64572(m, ap, 65536, w, w)
	a = m.M
	if V == w {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 3
p:
	aq = *I(p.Add(a, u(d)))
	x = 0
	W = Fn64572(m, aq, 2, x, x)
	a = m.M
	if W == x {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 14014
q:
	e = 60
r:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[58]))), 0, 1))))
	if X == 47 {
		goto g
	}
	if X == 92 {
		goto g
	}
	e = e + -1
	goto r
a:
	m.G0 = c + 32
	return s
b:
	if f == 0 {
		goto d
	}
s:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ag = 0
	N = o & 2147483647
	if N == 1 {
		goto t
	}
	ah = o + -1
u:
	if N == 2147483647 {
		goto v
	}
	O = ah
w:
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(o), base.Ui32(O)))
	if o != aX {
		goto s
	}
	if O != 0 {
		goto d
	}
	if aW != 0 {
		goto x
	}
	if -1 < o {
		goto d
	}
x:
	aY = Fn9368(m, f, N)
	a = m.M
d:
	Fn9018(m, l0, 4)
	a = m.M
	s = 0
	goto a
y:
	aP = Fn9629(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	aR = *I(p.Add(a, u(g)))
	n = aR + ac
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aS {
		goto z
	}
	aT = *I(p.Add(a, u(n)))
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))) = b(ae)
	*I(p.Add(a, v(u(n))+4)) = ae
A:
	aU = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+l<<4)), 12, 4))) = 0
	aV = *I(p.Add(a, v(u(c))+28))
	f = aV
	goto b
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto y
i:
	aK = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto C
	}
	m.ExcPending = 1
	goto e
l:
	q = 0
	goto m
n:
	T = an
	goto o
c:
	aH = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn22857(m, c+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto i
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto i
g:
	y = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&140737493073920 == 0 {
		h = y
		goto f
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[59]))), 0, 1))))
	if ar != 112 {
		h = y
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[60]))), 0, 1))))
	if as != 108 {
		h = y
		goto f
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[61]))), 0, 1))))
	if at == 95 {
		goto D
	}
	Y = 0
E:
	h = Y
f:
	if h == 0 {
		goto j
	}
	au = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, au, 512, z, z)
	a = m.M
	if A == z {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = h
	av = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = av
j:
	aw = *I(p.Add(a, u(d)))
	C = 0
	Z = Fn64572(m, aw, 128, C, C)
	a = m.M
	if Z == C {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 73
F:
	r = 56
G:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[61]))), 0, 1))))
	if aa == 47 {
		goto k
	}
	if aa == 92 {
		goto k
	}
	D = -1
	ab = r + D
	if ab != D {
		r = ab
		goto G
	}
	E = D
H:
	ax = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, ax, 64, F, F)
	a = m.M
	if G == F {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 55 - E
	*I(p.Add(a, u(G))) = E + 510085
I:
	ay = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, ay, 256, H, H)
	a = m.M
	if K == H {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 8
	*I(p.Add(a, u(K))) = 291967
J:
	az = *I(p.Add(a, u(g)))
	ac = l << 4
	L = az + ac
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	*I(p.Add(a, u(c))) = l
	if aB < 0 {
		goto K
	}
	ad = L
L:
	*I(p.Add(a, v(u(c))+4)) = ad
	aC = Fn9627(m, d, 14014, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto M
	}
	goto B
D:
	Y = 305676
	goto E
M:
	aE = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn9629(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto c
k:
	E = r
	goto H
K:
	ad = aA
	goto L
C:
	m.G0 = c
	aL = Fn9042(m, i(a1))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	s = t
	goto a
h:
	return 0
z:
	af = 0
	*B(p.Add(a, v(u(n))+11)) = b(af)
	*B(p.Add(a, u(n))) = b(af)
	goto A
t:
	ah = ag
	goto u
v:
	O = ag
	goto w
}
func Fn65216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, d, A, c, U, o, g, h, k, q, l, V, C, f, W, r i
	var s, n, X, Y, Z, aa, ab, ac, ad, ae, af, t, ag, ah, ai, aj i
	var ak, D, al, am, w, an, ao, ap, aq, ar, as, at, au, E, av, aw i
	var ax, ay, az, aA, aB, aC, aD, F, aE, G, aF, H, aG, K, aH, L i
	var aI, N, aJ, O, x, P, Q, R, aK, aL, aM, aN, aO, aP, aQ i
	var e, y, z, aR, aS, aT, aU j
	_, _, _ = an, aq, aB
	T = m.G0
	d = T - 16
	m.G0 = d
	if l1 != 0 {
		goto g
	}
	A = 9359917
h:
	c = Fn9646(m, l0, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c), 12, 20))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(c), 32, 40))) = e
	o = 1065353216
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, base.MemoryEA32(m, u(c), 52, 60))) = e
	*I(p.Add(a, v(u(c))+48)) = o
	*J(p.Add(a, base.MemoryEA32(m, u(c), 72, 80))) = e
	*I(p.Add(a, v(u(c))+68)) = o
	*B(p.Add(a, base.MemoryEA32(m, u(c), 92, 93))) = b(base.B2i32(l2 == 0))
	*I(p.Add(a, v(u(c))+88)) = o
	*J(p.Add(a, base.MemoryEA32(m, u(c+20), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(c+40), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(c+60), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(c+80), 0, 8))) = e
	g = c + 72
	h = c + 52
	k = c + 32
	q = c + 12
	if l2 != 0 {
		C = l2
		goto i
	}
	l = Fn9012(m, 28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	y = 0
	*J(p.Add(a, base.MemoryEA32(m, u(l), 4, 12))) = y
	*I(p.Add(a, u(l))) = 11584856
	*J(p.Add(a, base.MemoryEA32(m, u(l+20), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA32(m, u(l+12), 0, 8))) = y
	C = l
i:
	z = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c), 100, 108))) = z
	*I(p.Add(a, v(u(c))+96)) = C
	*J(p.Add(a, base.MemoryEA32(m, u(c+108), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA32(m, u(c+116), 0, 8))) = z
	f = 15066320
j:
	W = *I(p.Add(a, base.MemoryEA32(m, u(f), 20, 24)))
	if W != 0 {
		goto k
	}
	r = 0
l:
	if r != 900 {
		goto m
	}
	s = c + 40
d:
	n = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	if n != 0 {
		goto n
	}
	X = 0
	*I(p.Add(a, base.MemoryEA32(m, 0, 23988284, 23988288))) = c
	if l1 == X {
		goto e
	}
	Y = *I(p.Add(a, v(u(c))+96))
	*I(p.Add(a, base.MemoryEA32(m, u(d+8), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 0, 8))) = 0
	Z = Fn9478(m, l1)
	a = m.M
	Fn7952(m, d, Z+9)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	Fn65217(m, d, l1, 11584836)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	at = *I(p.Add(a, u(d)))
	au = i(*S(p.Add(a, base.MemoryEA32(m, u(d), 11, 12))))
	if au < 0 {
		goto o
	}
	E = d
p:
	Fn65219(m, Y, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto q
	}
	aO = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aO {
		goto e
	}
	aP = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return c
g:
	A = l1
	goto h
b:
	return 0
c:
	aD = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	F = 0
	aE = *I(p.Add(a, base.MemoryEA32(m, u(g), 8, 12)))
	Fn65238(m, g, aE)
	a = m.M
	G = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = F
	if G == F {
		goto r
	}
	aF = *I(p.Add(a, v(u(g))+4))
	Fn9018(m, G, aF<<2)
	a = m.M
r:
	H = 0
	aG = *I(p.Add(a, base.MemoryEA32(m, u(h), 8, 12)))
	Fn65238(m, h, aG)
	a = m.M
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = H
	if K == H {
		goto s
	}
	aH = *I(p.Add(a, v(u(h))+4))
	Fn9018(m, K, aH<<2)
	a = m.M
s:
	L = 0
	aI = *I(p.Add(a, base.MemoryEA32(m, u(k), 8, 12)))
	Fn65238(m, k, aI)
	a = m.M
	N = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = L
	if N == L {
		goto t
	}
	aJ = *I(p.Add(a, v(u(k))+4))
	Fn9018(m, N, aJ<<2)
	a = m.M
t:
	O = *I(p.Add(a, base.MemoryEA32(m, u(q), 8, 12)))
	if O == 0 {
		goto u
	}
	x = O
v:
	P = *I(p.Add(a, base.MemoryEA32(m, u(x), 0, 4)))
	Fn9018(m, x, 16)
	a = m.M
	if P != 0 {
		x = P
		goto v
	}
u:
	Q = *I(p.Add(a, u(q)))
	R = 0
	*I(p.Add(a, u(q))) = R
	if Q == R {
		goto w
	}
	aK = *I(p.Add(a, v(u(q))+4))
	Fn9018(m, Q, aK<<2)
	a = m.M
w:
	aL = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 11, 12))))
	if -1 < aL {
		goto x
	}
	aM = *I(p.Add(a, u(c)))
	aN = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
a:
	aA = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aB = Fn8038(m, c+100)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto c
k:
	aq = Fn65218(m, c, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(f))+12)) = as | 512
	f = f + 120
	goto j
m:
	w = *I(p.Add(a, base.MemoryEA32(m, u(r), 11583936, 11583940)))
	an = Fn65218(m, c, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA32(m, u(w), 12, 16)))
	*I(p.Add(a, v(u(w))+12)) = ap | 66048
	r = r + 4
	goto l
y:
	D = Fn9036(m, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4))) = 9706628
	Fn9040(m, D, 9706744, 3542)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = *I(p.Add(a, base.MemoryEA32(m, u(n), 20, 24)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(t), 36, 40)))
	if ag == 0 {
		s = n
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA32(m, u(t), 84, 88)))
	if ah != 1 {
		s = n
		goto d
	}
	ai = *I(p.Add(a, v(u(c))+96))
	aj = Fn65660(m, ai, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		s = n
		goto d
	}
	goto y
f:
	ac = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ad = i(*S(p.Add(a, base.MemoryEA32(m, u(d), 11, 12))))
	if -1 < ad {
		goto z
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
q:
	aw = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ax = i(*S(p.Add(a, base.MemoryEA32(m, u(d), 11, 12))))
	if -1 < ax {
		goto A
	}
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
o:
	E = at
	goto p
}
func Fn65807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, c, Y, f, Z, d, h, aV, aa, ab, ac, z, aW, k, aX i
	var ad, ae, aY, af, A, aZ, ag, a0, a1, ah, ai, e, a2, C, l, aj i
	var ak, al, D, am, an, a3, ao, ap, aq, ar, a4, a5, as, n, E, o i
	var q, F, r, at, au, av, s, g, t, G, J, aw, a6, K, ax, a7 i
	var a8, ay, a9, ba, az, L, aA, bb, bc, N, bd, aB, aC, O, P, aD i
	var Q, aE, aF, w, aG, aH, aI, aJ, R, S, aK, aL, aM, T, aN, U i
	var aO, aP, V, aQ, W, aR, aS, aT, aU, X, x i
	y = 0
	if u(l3) < 3 {
		x = y
	} else {
		if u(l1) < 5 {
			x = y
		} else {
			b = l0 + l1 + -4
			c = l4 + 4
			Y = 1
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
			if f != 0 {
				Z = Y << (uint(f+-1) % 32)
			} else {
				Z = Y
			}
			d = c + Z<<2
			h = l2 + l3
			aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-1)), 0, 1))))
			aa = d + aV<<3
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
			ac = ab + 32768
			z = 1
			aW = *I(p.Add(a, u(aa)))
			k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+(ac&-65536-ab)>>(uint(i(u(ac)>>16))%32)<<(uint(z)%32)+aW<<(uint(z)%32))), 0, 2))))
			if l3&z == 0 {
				an = h + -2
				a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
				ao = d + a3<<3
				ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
				aq = ap + 32768
				ar = 1
				a4 = *I(p.Add(a, u(ao)))
				a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+(aq&-65536-ap)>>(uint(i(u(aq)>>16))%32)<<(uint(ar)%32)+a4<<(uint(ar)%32))), 0, 2))))
				as = 0
				n = an
				E = k
				o = l0
				q = as
				F = a5
				r = as
			} else {
				aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 1))))
				ad = 3
				ae = d + aX<<(uint(ad)%32)
				aY = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
				af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
				A = h + -3
				aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
				ag = d + aZ<<(uint(ad)%32)
				a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
				a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
				ah = a1 + k
				ai = 16
				e = i(u(ah) >> (uint(ai) % 32))
				a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 14726048, 4)))
				C = a2 & k
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = C
				l = 1
				aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(k)>>(uint(e)%32))<<(uint(l)%32)+a0<<(uint(l)%32))), 0, 2))))
				ak = af + 32768
				al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+(ak&-65536-af)>>(uint(i(u(ak)>>(uint(ai)%32)))%32)<<(uint(l)%32)+aY<<(uint(l)%32))), 0, 2))))
				D = l0 + i(u(ah)>>19)
				if l5 == 0 {
					if u(b) < u(D) {
						am = b
					} else {
						am = D
					}
					n = A
					E = al
					o = am
					q = e & 7
					F = aj
					r = i(u(C) >> (uint(e&65528) % 32))
				} else {
					n = A
					E = al
					o = D
					q = e & 7
					F = aj
					r = i(u(C) >> (uint(e&65528) % 32))
				}
			}
			at = 65535
			au = F & at
			av = E & at
			if u(n) <= u(l2) {
				aI = au
				aJ = av
				R = o
				S = q
				aK = r
			} else {
				s = au
				g = n + -2
				t = av
				G = o
				J = q
				aw = r
				for {
					a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
					K = 3
					ax = d + a6<<(uint(K)%32)
					a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
					a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
					ay = d + a8<<(uint(K)%32)
					a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
					ba = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
					az = 16
					L = i(u(ba+t) >> (uint(az) % 32))
					aA = 2
					bb = *I(p.Add(a, base.MemoryEA(m, v(u(L<<(uint(aA)%32))), 14726048, 4)))
					bc = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
					N = i(u(bc+s) >> (uint(az) % 32))
					bd = *I(p.Add(a, base.MemoryEA(m, v(u(N<<(uint(aA)%32))), 14726048, 4)))
					aB = L + J
					aC = i(j(i(j(bb&t<<(uint(J)%32))|j(aw))) | j(bd&s<<(uint(aB)%32)))
					*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = aC
					O = N + aB
					P = G + i(u(O)>>(uint(K)%32))
					if u(b) < u(P) {
						aD = b
					} else {
						aD = P
					}
					if l5 != 0 {
						Q = P
					} else {
						Q = aD
					}
					aE = i(u(aC) >> (uint(O&-8) % 32))
					aF = O & 7
					w = 1
					aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(s)>>(uint(N)%32))<<(uint(w)%32)+a9<<(uint(w)%32))), 0, 2))))
					aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(t)>>(uint(L)%32))<<(uint(w)%32)+a7<<(uint(w)%32))), 0, 2))))
					if u(l2) < u(g) {
						s = aG
						g = g + -2
						t = aH
						G = Q
						J = aF
						aw = aE
						continue
					}
					break
					break
				}
				aI = aG
				aJ = aH
				R = Q
				S = aF
				aK = aE
			}
			aL = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14726048, 4)))
			aM = i(j(aL&aJ<<(uint(S)%32)) | j(aK))
			*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aM
			T = S + f
			aN = R + i(u(T)>>3)
			if u(b) < u(aN) {
				U = b
			} else {
				U = aN
			}
			aO = T & 7
			aP = i(j(i(u(aM)>>(uint(T&131064)%32))) | j(aL&aI<<(uint(aO)%32)))
			*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aP
			V = aO + f
			aQ = U + i(u(V)>>3)
			if u(b) < u(aQ) {
				W = b
			} else {
				W = aQ
			}
			aR = 1
			aS = V & 7
			*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = i(j(i(u(aP)>>(uint(V&131064)%32))) | j(aR<<(uint(aS)%32)))
			aT = aS + aR
			aU = W + i(u(aT)>>3)
			if u(b) < u(aU) {
				X = b
			} else {
				X = aU
			}
			if u(b) <= u(X) {
				x = y
			} else {
				x = base.B2i32(aT&7 != 0) - l0 + X
			}
		}
	}
	return x
}
func Fn66006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, X, Y, h, Z, aa, ab, C, aU, ac, aV, D, ad, j, q, x i
	var ae, af, ag, ah, ai, aj, d, k, e, ak, E, F, al, am, y, an i
	var ao, r, G, ap, aW, aX, aq, ar, aY, aZ, as, J, at, K, au, L i
	var a0, av, aw, ax, l, f, s, n, ay, c, o, g, az, N, a1, O i
	var t, aA, aB, z, A, a2, aC, aD, a3, a4, aE, P, aF, aG, aH, Q i
	var R, S, aI, aJ, aK, aL, aM, T, U, aN, aO, a5, a6, aP, aQ, V i
	var W, aR, aS, aT i
	_ = a2
	if l3 == 0 {
		return -72
	}
	w = l4 + 4
	X = 0
	if X < l1 {
		goto j
	}
	Y = X
k:
	h = l0 + Y
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	if u(l3) < 4 {
		goto l
	}
	aa = -1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l3+aa)), 0, 1))))
	if ab == 0 {
		aT = aa
		goto b
	}
	if u(l3) <= 4294967176 {
		goto m
	}
	return l3
j:
	Y = l1
	goto k
b:
	return aT
a:
	ay = (0 - Z) & 31
	if 32 < u(f) {
		aF = l
		aG = f
		aH = n
		goto c
	}
	c = l
	o = f
	g = s
	az = n
n:
	if u(g) < u(l2+4) {
		goto o
	}
	t = o & 7
	aA = i(u(o) >> 3)
	aB = 1
p:
	z = g - aA
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a2 = base.B2i32(u(h) <= u(c))
	if u(h) <= u(c) {
		goto q
	}
	if aB != 0 {
		goto r
	}
q:
	if u(h) <= u(c) {
		V = t
		W = z
		goto d
	}
	aJ = c
	aK = t
	aL = z
	aM = A
s:
	T = aJ
	U = aK
t:
	aN = 1
	aO = w + i(u(aM<<(uint(U)%32))>>(uint(ay)%32))<<(uint(aN)%32)
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a6)
	aP = U + a5&255
	aQ = T + aN
	if u(aQ) < u(h) {
		T = aQ
		U = aP
		goto t
	}
	V = aP
	W = aL
d:
	if V == 32 {
		goto u
	}
	aR = -20
v:
	if W == l2 {
		goto w
	}
	aS = -20
x:
	aT = aS
	goto b
e:
	l = av
	f = aw
	s = l2
	n = ax
	goto a
f:
	l = d
	f = y
	s = ao
	n = r
	goto a
y:
	if l3 < 8 {
		goto z
	}
	au = j & 7
	L = x - i(u(j)>>3)
A:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	l = l0
	f = au
	s = L
	n = a0
	goto a
g:
	aj = (0 - Z) & 31
	d = l0
	k = ag
	e = ah
	ak = ai
B:
	if e < 4 {
		goto C
	}
	al = 1
	am = i(u(k) >> 3)
	y = k & 7
D:
	an = e - am
	ao = l2 + an
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if u(h+-3) <= u(d) {
		goto f
	}
	if al == 0 {
		goto f
	}
	G = 1
	ap = w + i(u(r<<(uint(y)%32))>>(uint(aj)%32))<<(uint(G)%32)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aX)
	aq = y + aW
	ar = w + i(u(r<<(uint(aq)%32))>>(uint(aj)%32))<<(uint(G)%32)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 1))) = b(aZ)
	as = d + 2
	J = aq + aY
	if u(J) <= 32 {
		d = as
		k = J
		e = an
		ak = r
		goto B
	}
	l = as
	f = J
	s = 14733648
	n = r
	goto a
E:
	af = base.I32_clz(ad) - l3<<3 + 9
	if l1 < 4 {
		av = l0
		aw = af
		ax = D
		goto e
	}
	ag = af
	ah = 0
	ai = D
	goto g
m:
	j = 8 - (base.I32_clz(ab) ^ 31)
	q = l3 + -4
	x = l2 + q
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l1 <= 3 {
		goto y
	}
	ag = j
	ah = q
	ai = ae
	goto g
l:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	switch l3 + -2 {
	case 0:
		ac = C
		goto h
	case 1:
		goto F
	default:
		D = C
	}
G:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+l3+-1)), 0, 1))))
	if ad != 0 {
		goto E
	}
	return -20
h:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	D = aV<<8 + ac
	goto G
F:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	ac = aU<<16 | C
	goto h
C:
	if e == 0 {
		av = d
		aw = k
		ax = ak
		goto e
	}
	E = i(u(k) >> 3)
	if e < E {
		goto H
	}
	F = E
I:
	al = base.B2i32(E <= e)
	am = F
	y = k - F<<3
	goto D
H:
	F = e
	goto I
z:
	if q == 0 {
		l = l0
		f = j
		s = x
		n = ae
		goto a
	}
	at = i(u(j) >> 3)
	if q < at {
		goto J
	}
	K = at
K:
	au = j - K<<3
	L = x - K
	goto A
J:
	K = q
	goto K
i:
	if u(h) <= u(Q) {
		V = R
		W = S
		goto d
	}
	aJ = Q
	aK = R
	aL = S
	aM = aI
	goto s
c:
	Q = aF
	R = aG
	S = 14733648
	aI = aH
	goto i
L:
	aF = aE
	aG = P
	aH = A
	goto c
o:
	if g == l2 {
		Q = c
		R = o
		S = l2
		aI = az
		goto i
	}
	N = i(u(o) >> 3)
	a1 = base.B2i32(u(l2) <= u(g-N))
	if u(l2) <= u(g-N) {
		goto M
	}
	O = g - l2
N:
	t = o - O<<3
	aA = O
	aB = a1
	goto p
M:
	O = N
	goto N
r:
	aC = 1
	aD = w + i(u(A<<(uint(t)%32))>>(uint(ay)%32))<<(uint(aC)%32)
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a4)
	aE = c + aC
	P = t + a3&255
	if u(P) <= 32 {
		c = aE
		o = P
		g = z
		az = A
		goto n
	}
	goto L
u:
	aR = l1
	goto v
w:
	aS = aR
	goto x
}
func Fn66289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, e, l, c, ak, al, G, am, x, n, d, H, K, L, N, O i
	var o, P, y, Q, R, T, U, b, q, an, r, ao, V, W, X, Y i
	var s, z, Z, aa, A, ab, ac, ad, t, ap, ae, af, C, D, aq, ar i
	var w, E, f, g, ag, as, at, au, av, aw, k, F, ax, ay, az, aA i
	var aB, h i
	var aC, aD, ah, ai, aE, aF j
	_ = ap
	aj = m.G0
	e = aj - 16
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l != 0 {
		goto h
	}
	h = 0
c:
	m.G0 = e + 16
	return h
h:
	c = l0 + 24
	if l == c {
		goto i
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l + ak + -16
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if al != 1 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+56)) = 2
j:
	h = l
	goto c
i:
	G = *I(p.Add(a, v(u(l0))+4))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 8)))
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = aC
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if am < 1 {
		goto d
	}
	if l2 < 0 {
		goto a
	}
	if 15 < l1 {
		goto a
	}
	x = l0 + 40
	n = c + l1
	d = l2
k:
	H = n + 1
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	L = K & 255
	if K <= -1 {
		goto l
	}
	b = H
	q = L
e:
	if u(x) < u(b) {
		goto a
	}
	if q == 0 {
		goto d
	}
	switch q & 7 {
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
a:
	ag = *I(p.Add(a, v(u(l0))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, ag, e+4, l0+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto s
	}
	if au == 0 {
		goto t
	}
	aw = *I(p.Add(a, v(u(l0))+64))
	k = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+64)) = aw - k
	if k < 17 {
		goto u
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, v(u(l0))+40)) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 8)))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(l0))+4)) = l0 + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = aF
	ax = *I(p.Add(a, v(u(l0))+56))
	if u(ax) < 2 {
		h = c
		goto c
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
	h = c
	goto c
d:
	aA = *I(p.Add(a, v(u(l0))+56))
	if aA != 2 {
		goto v
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+56)) = aB - l
v:
	*J(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, v(u(l0))+4)) = l0 + 40
	h = c
	goto c
l:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	O = L + N&255<<7 + -128
	if -1 < N {
		goto w
	}
	o = n + 3
	P = O
	y = 14
x:
	Q = -1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+Q)), 0, 1))))
	T = i(j((R&255+Q)<<(uint(y)%32)) + j(P))
	if 0 <= R {
		b = o
		q = T
		goto e
	}
	U = y + 7
	if U == 35 {
		goto a
	}
	o = o + 1
	P = T
	y = U
	goto x
w:
	b = n + 2
	q = O
	goto e
b:
	if u(f) < u(x) {
		n = f
		d = g
		goto k
	}
	goto a
r:
	f = b + 4
	g = d
	goto b
q:
	if d < 1 {
		goto d
	}
	f = b
	g = d + -1
	goto b
p:
	f = b
	g = d + 1
	goto b
o:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	W = V & 255
	if V < 0 {
		goto y
	}
	w = b + 1
	E = W
z:
	if w == 0 {
		goto a
	}
	if x-w < E {
		goto a
	}
	f = w + E
	g = d
	goto b
n:
	f = b + 8
	g = d
	goto b
m:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if -1 < an {
		goto A
	}
	r = b + 2
	ah = 9
B:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+-1)), 0, 1))))
	if 0 <= ao {
		f = r
		g = d
		goto b
	}
	ai = ah + -1
	if ai == 0 {
		goto a
	}
	r = r + 1
	ah = ai
	goto B
A:
	f = b + 1
	g = d
	goto b
y:
	X = e + 8
	Y = W
	s = b + 2
	z = 7
C:
	Z = -1
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+Z)), 0, 1))))
	A = i(j((aa&255+Z)<<(uint(z)%32)) + j(Y))
	if 0 <= aa {
		C = A
		D = s
		goto f
	}
	ab = z + 7
	if ab != 28 {
		Y = A
		s = s + 1
		z = ab
		goto C
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	if u(ac) <= 7 {
		goto D
	}
	ad = 0
	C = ad
	D = ad
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = C
	*I(p.Add(a, u(X))) = D
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ar = *I(p.Add(a, v(u(e))+8))
	w = ar
	E = aq
	goto z
D:
	t = A + ac<<28 + -268435456
	ap = base.B2i32(2147483631 < u(t))
	if 2147483631 < u(t) {
		goto E
	}
	ae = t
F:
	if 2147483631 < u(t) {
		goto G
	}
	af = b + 5
H:
	C = ae
	D = af
	goto f
E:
	ae = 0
	goto F
G:
	af = 0
	goto H
t:
	*I(p.Add(a, v(u(l0))+64)) = 0
	goto d
g:
	if k == 0 {
		goto I
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	base.MemoryCopy(m, l0+40, ay, k)
I:
	*I(p.Add(a, v(u(l0))+4)) = c + k
	*I(p.Add(a, v(u(l0))+8)) = c
	az = *I(p.Add(a, v(u(l0))+56))
	if u(az) < 2 {
		h = c
		goto c
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
	h = c
	goto c
s:
	return 0
u:
	if k < 1 {
		goto a
	}
	goto g
	goto g
}
