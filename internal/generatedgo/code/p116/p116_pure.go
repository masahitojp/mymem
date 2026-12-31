package p116

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p115"
	"sync/atomic"
	p "unsafe"
)

func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, j, e, at, X, au, b9, av, C, r, aw, ca, Y, ax, ay, az i
	var D, cb, aA, aB, Z, aC, cc, aD, E, s, aE, cd, aa, aF, aG, aH i
	var F, ce, aI, aJ, ab, aK, cf, aL, G, t, aM, cg, ac, aN, aO, aP i
	var J, ch, aQ, aR, ad, aS, ci, aT, K, w, aU, cj, ae, aV, aW, aX i
	var ck, cl, aY, cm, aZ, g, k, af, l, a0, a1, a2, ag, a3, a4, a5 i
	var ah, cn, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var L, N, ai, aj, bk, ak, n, o, O, q, bl, bm, bn, bo, bp, bq i
	var br, bs, d, co, bt, cp, bu, cq, bv, cr, bw, cs, bx, ct, by, cu i
	var bz, cv, cw, bA, bB, bC, f, bD, al, bE, cx, bF, P, x, bG, cy i
	var am, bH, bI, bJ, Q, cz, bK, bL, an, bM, cA, bN, R, y, bO, cB i
	var ao, bP, bQ, bR, T, cC, bS, bT, ap, bU, cD, bV, U, z, bW, cE i
	var aq, bX, bY, bZ, V, cF, b0, b1, ar, b2, cG, b3, W, A, b4, cH i
	var as, b5, b6, b7, cI, c i
	_, _, _, _, _, _, _, _ = ca, cd, cg, cj, cy, cB, cE, cH
	b8 = m.G0
	j = b8 - 16
	switch l0 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	cl = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cl+28)), 0, 4))) = 5
	return -1
a:
	return c
j:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aY != 58 {
		aZ = l1
		goto e
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if cm == 58 {
		goto k
	}
	return 0
i:
	e = 0
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	X = at + -48
	if 9 < u(X) {
		c = e
		goto a
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u(au+-48) <= 9 {
		goto l
	}
	ay = X
	az = 1
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ay)
	D = l1 + az
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if cb != 46 {
		c = e
		goto a
	}
	aA = D + 1
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	Z = aB + -48
	if 9 < u(Z) {
		c = e
		goto a
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 1))))
	if u(aC+-48) <= 9 {
		goto n
	}
	aG = 1
	aH = Z
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(aH)
	F = aA + aG
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ce != 46 {
		c = e
		goto a
	}
	aI = F + 1
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	ab = aJ + -48
	if 9 < u(ab) {
		c = e
		goto a
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	if u(aK+-48) <= 9 {
		goto p
	}
	aO = 1
	aP = ab
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(aP)
	J = aI + aO
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if ch != 46 {
		c = e
		goto a
	}
	aQ = J + 1
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	ad = aR + -48
	if 9 < u(ad) {
		c = e
		goto a
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 2, 1))))
	if 9 < u(aS+-48) {
		aW = ad
		aX = 1
		goto r
	}
	if aR == 48 {
		c = e
		goto a
	}
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 3, 1))))
	aT = -48
	K = ci + aT
	w = 10
	aU = ad*w + aS + aT
	cj = base.B2i32(u(K) < u(w))
	if u(K) < u(w) {
		goto s
	}
	ae = aU
t:
	if 255 < u(ae) {
		c = e
		goto a
	}
	if u(K) < u(w) {
		goto u
	}
	aV = 2
v:
	aW = ae
	aX = aV
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(aW)
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ+aX)), 0, 1))))
	return base.B2i32(ck == 0)
l:
	if at == 48 {
		c = e
		goto a
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	av = -48
	C = b9 + av
	r = 10
	aw = X*r + au + av
	ca = base.B2i32(u(C) < u(r))
	if u(C) < u(r) {
		goto w
	}
	Y = aw
x:
	if 255 < u(Y) {
		c = e
		goto a
	}
	if u(C) < u(r) {
		goto y
	}
	ax = 2
z:
	ay = Y
	az = ax
	goto m
w:
	Y = C + aw*r
	goto x
y:
	ax = 3
	goto z
n:
	if aB == 48 {
		c = e
		goto a
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 3, 1))))
	aD = -48
	E = cc + aD
	s = 10
	aE = Z*s + aC + aD
	cd = base.B2i32(u(E) < u(s))
	if u(E) < u(s) {
		goto A
	}
	aa = aE
B:
	if 255 < u(aa) {
		c = e
		goto a
	}
	if u(E) < u(s) {
		goto C
	}
	aF = 2
D:
	aG = aF
	aH = aa
	goto o
A:
	aa = E + aE*s
	goto B
C:
	aF = 3
	goto D
p:
	if aJ == 48 {
		c = e
		goto a
	}
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 3, 1))))
	aL = -48
	G = cf + aL
	t = 10
	aM = ab*t + aK + aL
	cg = base.B2i32(u(G) < u(t))
	if u(G) < u(t) {
		goto E
	}
	ac = aM
F:
	if 255 < u(ac) {
		c = e
		goto a
	}
	if u(G) < u(t) {
		goto G
	}
	aN = 2
H:
	aO = aN
	aP = ac
	goto q
E:
	ac = G + aM*t
	goto F
G:
	aN = 3
	goto H
s:
	ae = K + aU*w
	goto t
u:
	aV = 3
	goto v
e:
	g = 0
	k = aZ
	af = aY
	l = -1
I:
	if af&255 != 58 {
		goto J
	}
	if l < 0 {
		goto K
	}
J:
	a0 = base.I32_extend8_s(af)
	a1 = a0 + -48
	if u(a1) < 10 {
		ag = a1
		goto L
	}
	a2 = a0 | 32
	if 5 < u(a2+-97) {
		goto f
	}
	ag = a2 + -87
L:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	a4 = a3 + -48
	if u(a4) < 10 {
		a8 = a4
		goto g
	}
	a5 = a3 | 32
	if u(a5+-97) <= 5 {
		goto M
	}
	L = ag
	N = 1
c:
	*H(p.Add(a, base.MemoryEA(m, v(u(j|g&7<<1)), 0, 2))) = h(L)
	ai = k + N
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if aj != 0 {
		goto N
	}
	bk = 1
	if -1 < l {
		n = g
		o = k
		O = bk
		q = l
		goto b
	}
	if g == 7 {
		n = g
		o = k
		O = bk
		q = l
		goto b
	}
	return 0
k:
	aZ = l1 + 1
	goto e
O:
	f = 0
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	al = bD + -48
	if 9 < u(al) {
		c = f
		goto a
	}
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if u(bE+-48) <= 9 {
		goto P
	}
	bI = al
	bJ = 1
Q:
	*B(p.Add(a, v(u(l2))+12)) = b(bI)
	Q = o + bJ
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if cz != 46 {
		c = f
		goto a
	}
	bK = Q + 1
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	an = bL + -48
	if 9 < u(an) {
		c = f
		goto a
	}
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 2, 1))))
	if u(bM+-48) <= 9 {
		goto R
	}
	bQ = 1
	bR = an
S:
	*B(p.Add(a, v(u(l2))+13)) = b(bR)
	T = bK + bQ
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if cC != 46 {
		c = f
		goto a
	}
	bS = T + 1
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	ap = bT + -48
	if 9 < u(ap) {
		c = f
		goto a
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if u(bU+-48) <= 9 {
		goto T
	}
	bY = 1
	bZ = ap
U:
	*B(p.Add(a, v(u(l2))+14)) = b(bZ)
	V = bS + bY
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if cF != 46 {
		c = f
		goto a
	}
	b0 = V + 1
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	ar = b1 + -48
	if 9 < u(ar) {
		c = f
		goto a
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if 9 < u(b2+-48) {
		b6 = ar
		b7 = 1
		goto V
	}
	if b1 == 48 {
		c = f
		goto a
	}
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 3, 1))))
	b3 = -48
	W = cG + b3
	A = 10
	b4 = ar*A + b2 + b3
	cH = base.B2i32(u(W) < u(A))
	if u(W) < u(A) {
		goto W
	}
	as = b4
X:
	if 255 < u(as) {
		c = f
		goto a
	}
	if u(W) < u(A) {
		goto Y
	}
	b5 = 2
Z:
	b6 = as
	b7 = b5
V:
	*B(p.Add(a, v(u(l2))+15)) = b(b6)
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0+b7)), 0, 1))))
	c = base.B2i32(cI == 0)
	goto a
h:
	g = g + 1
	k = bB
	af = bA
	l = bC
	goto I
aa:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 1, 1))))
	bA = cw
	bB = ai + 1
	bC = l
	goto h
b:
	if q < 0 {
		goto d
	}
	bl = (n-q)<<1 + 2
	if bl == 0 {
		goto ab
	}
	bm = 1
	bn = j + q<<(uint(bm)%32)
	base.MemoryCopy(m, bn-n<<(uint(bm)%32)+14, bn, bl)
ab:
	if 6 < n {
		goto d
	}
	bo = 7 - n
	bp = 1
	if bp < bo {
		goto ac
	}
	bq = bp
ad:
	br = bq << 1
	if br == 0 {
		goto d
	}
	base.MemoryFill(m, j+q<<1, i(0), br)
d:
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	d = 8
	co = bs<<(uint(d)%32) | i(u(bs)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(co)
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 2))))
	cp = bt<<(uint(d)%32) | i(u(bt)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(cp)
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 2))))
	cq = bu<<(uint(d)%32) | i(u(bu)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))) = h(cq)
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 2))))
	cr = bv<<(uint(d)%32) | i(u(bv)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 2))) = h(cr)
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 2))))
	cs = bw<<(uint(d)%32) | i(u(bw)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 2))) = h(cs)
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 10, 2))))
	ct = bx<<(uint(d)%32) | i(u(bx)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 2))) = h(ct)
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 2))))
	cu = by<<(uint(d)%32) | i(u(by)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 2))) = h(cu)
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 14, 2))))
	cv = bz<<(uint(d)%32) | i(u(bz)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 2))) = h(cv)
	if O == 0 {
		goto O
	}
	return 1
g:
	a9 = a8 + ag<<4
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	bb = ba + -48
	if u(bb) < 10 {
		bd = bb
		goto ae
	}
	bc = ba | 32
	if 5 < u(bc+-97) {
		goto af
	}
	bd = bc + -87
ae:
	be = bd + a9<<4
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	bg = bf + -48
	if u(bg) < 10 {
		bi = bg
		goto ag
	}
	bh = bf | 32
	if 5 < u(bh+-97) {
		goto ah
	}
	bi = bh + -87
ag:
	bj = 4
	L = bi + be<<(uint(bj)%32)
	N = bj
	goto c
M:
	a8 = a5 + -87
	goto g
f:
	return 0
K:
	ah = 1
	cn = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(j|g&7<<(uint(ah)%32))), 0, 2))) = h(cn)
	a6 = k + ah
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	if a7 == 0 {
		n = g
		o = a6
		O = ah
		q = g
		goto b
	}
	if g != 7 {
		bA = a7
		bB = a6
		bC = g
		goto h
	}
	goto f
ah:
	L = be
	N = 3
	goto c
af:
	L = a9
	N = 2
	goto c
N:
	ak = 0
	if g == 7 {
		c = ak
		goto a
	}
	if aj == 58 {
		goto aa
	}
	if aj != 46 {
		c = ak
		goto a
	}
	if 5 < u(g) {
		goto ai
	}
	if l < 0 {
		c = ak
		goto a
	}
ai:
	n = g + 1
	o = k
	O = 0
	q = l
	goto b
ac:
	bq = bo
	goto ad
P:
	if bD == 48 {
		c = f
		goto a
	}
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	bF = -48
	P = cx + bF
	x = 10
	bG = al*x + bE + bF
	cy = base.B2i32(u(P) < u(x))
	if u(P) < u(x) {
		goto aj
	}
	am = bG
ak:
	if 255 < u(am) {
		c = f
		goto a
	}
	if u(P) < u(x) {
		goto al
	}
	bH = 2
am:
	bI = am
	bJ = bH
	goto Q
aj:
	am = P + bG*x
	goto ak
al:
	bH = 3
	goto am
R:
	if bL == 48 {
		c = f
		goto a
	}
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	bN = -48
	R = cA + bN
	y = 10
	bO = an*y + bM + bN
	cB = base.B2i32(u(R) < u(y))
	if u(R) < u(y) {
		goto an
	}
	ao = bO
ao:
	if 255 < u(ao) {
		c = f
		goto a
	}
	if u(R) < u(y) {
		goto ap
	}
	bP = 2
aq:
	bQ = bP
	bR = ao
	goto S
an:
	ao = R + bO*y
	goto ao
ap:
	bP = 3
	goto aq
T:
	if bT == 48 {
		c = f
		goto a
	}
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 3, 1))))
	bV = -48
	U = cD + bV
	z = 10
	bW = ap*z + bU + bV
	cE = base.B2i32(u(U) < u(z))
	if u(U) < u(z) {
		goto ar
	}
	aq = bW
as:
	if 255 < u(aq) {
		c = f
		goto a
	}
	if u(U) < u(z) {
		goto at
	}
	bX = 2
au:
	bY = bX
	bZ = aq
	goto U
ar:
	aq = U + bW*z
	goto as
at:
	bX = 3
	goto au
W:
	as = W + b4*A
	goto X
Y:
	b5 = 3
	goto Z
}
func Fn16204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var by, b, h, bz, s, Y, bA, Z, aa, ab, ac, bB, bC, bD, bE, z i
	var c, ad, bF, ae, af, ag, ah, bG, bH, bI, bJ, A, k, ai, bK, aj i
	var ak, al, am, bL, bM, bN, bO, t, an, bP, ao, ap, aq, ar, bQ, bR i
	var bS, bT, B, as, bU, at, au, av, aw, bV, bW, bX, bY, C, l, n i
	var o, w, ax, bZ, ay, az, aA, aB, b0, b1, b2, b3, D, aC, b4, aD i
	var aE, aF, aG, b5, b6, b7, b8, E, aH, b9, aI, aJ, aK, aL, ca, cb i
	var cc, cd, F, aM, ce, aN, aO, aP, aQ, cf, cg, ch, ci, G, d, aR i
	var cj, aS, aT, aU, aV, ck, cl, cm, cn, H, g, aW, co, aX, aY, aZ i
	var a0, cp, cq, cr, cs, x, a1, ct, a2, a3, a4, a5, cu, cv, cw, cx i
	var K, a6, cy, a7, a8, a9, ba, cz, cA, cB, cC, L, bb, bc, bd, be i
	var r, O, e, P, Q, R, S, T, bf, cD, bg, bh, bi, bj, cE, cF i
	var cG, cH, N, bk, U, V, bl, bm, W, X, y, bn, bo, bp, bq, cI i
	var cJ, br, bs, bt, q, bu, bv, bw, bx, f i
	var cK, cL, cM, cN, cO, cP, cQ j
	by = m.G0
	b = by - 256
	m.G0 = b
	h = 1
	bz = base.I32_div_s(l1-l0, i(232))
	switch bz {
	case 0, 1:
		f = h
		goto a
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	}
	d = l0 + 232
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if cj == 0 {
		goto y
	}
	if aR != 0 {
		goto z
	}
	H = 1
b:
	g = l0 + 464
	aW = *I(p.Add(a, v(u(d))+8))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if co == 0 {
		goto A
	}
	if aW != 0 {
		goto B
	}
	x = 1
c:
	if H != 0 {
		goto C
	}
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, b+24, d, i(232))
	base.MemoryCopy(m, d, g, i(232))
	base.MemoryCopy(m, g, b+24, i(232))
	a1 = *I(p.Add(a, v(u(l0))+8))
	ct = *I(p.Add(a, v(u(d))+8))
	if ct == 0 {
		goto D
	}
	if a1 != 0 {
		goto E
	}
	K = 1
e:
	if K == 0 {
		goto d
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, d, i(232))
	base.MemoryCopy(m, d, b+24, i(232))
d:
	bb = l0 + 696
	if bb == l1 {
		f = h
		goto a
	}
	bc = 0
	bd = b + 8
	be = b + 16
	O = g
	P = bb
	R = bc
	T = bc
	r = O
	e = P
	Q = R
	S = T
F:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if cD == 0 {
		goto G
	}
	if bf != 0 {
		goto H
	}
	N = 1
f:
	if N == 0 {
		bv = S
		goto s
	}
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = cL
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = cM
	bk = *I(p.Add(a, v(u(e))+20))
	U = *I(p.Add(a, v(u(e))+16))
	V = *I(p.Add(a, v(u(e))+12))
	bl = *I(p.Add(a, v(u(e))+8))
	cN = *J(p.Add(a, u(e)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	base.MemoryCopy(m, b+24, e+52, i(180))
	base.MemoryCopy(m, e, r, i(232))
	W = r
	X = Q
I:
	y = l0 + X
	bn = y + 464
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+240)), 0, 4)))
	if bl == 0 {
		goto J
	}
	if bo == 0 {
		goto r
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(y+248)), 0, 4)))
	if U == bp {
		goto K
	}
	if bp <= U {
		q = bn
		goto t
	}
r:
	br = 232
	base.MemoryCopy(m, bn, y+br, br)
	bs = -232
	bt = X + bs
	if bt != -464 {
		W = W + bs
		X = bt
		goto I
	}
	q = l0
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = cN
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = V
	*I(p.Add(a, v(u(q))+8)) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = bk
	*I(p.Add(a, v(u(q))+16)) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4))) = bm
	cO = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(q))+24)) = cO
	cP = *J(p.Add(a, u(bd)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+32)), 0, 8))) = cP
	cQ = *J(p.Add(a, u(be)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+40)), 0, 8))) = cQ
	base.MemoryCopy(m, q+52, b+24, i(180))
	bu = S + 1
	if bu != 8 {
		bv = bu
		goto s
	}
	f = base.B2i32(e+232 == l1)
a:
	m.G0 = b + 256
	return f
x:
	l = l0 + 232
	n = l0 + 464
	o = l0 + 696
	Fn16202(m, l0, l, n, o, l2)
	a = m.M
	w = l1 + -232
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if bZ == 0 {
		goto L
	}
	if ax != 0 {
		goto M
	}
	D = 1
g:
	if D == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, o, i(232))
	base.MemoryCopy(m, o, w, i(232))
	base.MemoryCopy(m, w, b+24, i(232))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	b4 = *I(p.Add(a, v(u(o))+8))
	if b4 == 0 {
		goto N
	}
	if aC != 0 {
		goto O
	}
	E = 1
h:
	if E == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, n, i(232))
	base.MemoryCopy(m, n, o, i(232))
	base.MemoryCopy(m, o, b+24, i(232))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	b9 = *I(p.Add(a, v(u(n))+8))
	if b9 == 0 {
		goto P
	}
	if aH != 0 {
		goto Q
	}
	F = 1
i:
	if F == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, l, i(232))
	base.MemoryCopy(m, l, n, i(232))
	base.MemoryCopy(m, n, b+24, i(232))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ce = *I(p.Add(a, v(u(l))+8))
	if ce == 0 {
		goto R
	}
	if aM != 0 {
		goto S
	}
	G = 1
j:
	if G == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, l, i(232))
	base.MemoryCopy(m, l, b+24, i(232))
	f = h
	goto a
w:
	Fn16202(m, l0, l0+232, l0+464, l1+-232, l2)
	a = m.M
	f = h
	goto a
v:
	c = l0 + 232
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bF == 0 {
		goto T
	}
	if ad != 0 {
		goto U
	}
	A = 1
k:
	k = l1 + -232
	ai = *I(p.Add(a, v(u(c))+8))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if bK == 0 {
		goto V
	}
	if ai != 0 {
		goto W
	}
	t = 1
l:
	if A != 0 {
		goto X
	}
	if t == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, c, i(232))
	base.MemoryCopy(m, c, k, i(232))
	base.MemoryCopy(m, k, b+24, i(232))
	an = *I(p.Add(a, v(u(l0))+8))
	bP = *I(p.Add(a, v(u(c))+8))
	if bP == 0 {
		goto Y
	}
	if an != 0 {
		goto Z
	}
	B = 1
m:
	if B == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, c, i(232))
	base.MemoryCopy(m, c, b+24, i(232))
	f = h
	goto a
u:
	s = l1 + -232
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if bA == 0 {
		goto aa
	}
	if Y != 0 {
		goto ab
	}
	z = 1
n:
	if z == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, s, i(232))
	base.MemoryCopy(m, s, b+24, i(232))
	f = h
	goto a
aa:
	if Y == 0 {
		goto ac
	}
	z = 0
	goto n
ab:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if Z != aa {
		z = base.B2i32(Z < aa)
		goto n
	}
	ab = *I(p.Add(a, v(u(s))+12))
	ac = *I(p.Add(a, v(u(l0))+12))
	if ab == ac {
		bB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
		bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		z = base.B2i32(u(bC) < u(bB))
		goto n
	}
	z = base.B2i32(ac < ab)
	goto n
ac:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = base.B2i32(u(bE) < u(bD))
	goto n
T:
	if ad == 0 {
		goto ad
	}
	A = 0
	goto k
U:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ae != af {
		A = base.B2i32(ae < af)
		goto k
	}
	ag = *I(p.Add(a, v(u(c))+12))
	ah = *I(p.Add(a, v(u(l0))+12))
	if ag == ah {
		bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		A = base.B2i32(u(bH) < u(bG))
		goto k
	}
	A = base.B2i32(ah < ag)
	goto k
ad:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = base.B2i32(u(bJ) < u(bI))
	goto k
V:
	if ai == 0 {
		goto ae
	}
	t = 0
	goto l
W:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aj != ak {
		t = base.B2i32(aj < ak)
		goto l
	}
	al = *I(p.Add(a, v(u(k))+12))
	am = *I(p.Add(a, v(u(c))+12))
	if al == am {
		bL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
		bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		t = base.B2i32(u(bM) < u(bL))
		goto l
	}
	t = base.B2i32(am < al)
	goto l
ae:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	t = base.B2i32(u(bO) < u(bN))
	goto l
X:
	if t == 0 {
		goto af
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, k, i(232))
	base.MemoryCopy(m, k, b+24, i(232))
	f = h
	goto a
Y:
	if an == 0 {
		goto ag
	}
	B = 0
	goto m
Z:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ao != ap {
		B = base.B2i32(ao < ap)
		goto m
	}
	aq = *I(p.Add(a, v(u(c))+12))
	ar = *I(p.Add(a, v(u(l0))+12))
	if aq == ar {
		bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		B = base.B2i32(u(bR) < u(bQ))
		goto m
	}
	B = base.B2i32(ar < aq)
	goto m
ag:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	B = base.B2i32(u(bT) < u(bS))
	goto m
af:
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, c, i(232))
	base.MemoryCopy(m, c, b+24, i(232))
	as = *I(p.Add(a, v(u(c))+8))
	bU = *I(p.Add(a, v(u(k))+8))
	if bU == 0 {
		goto ah
	}
	if as != 0 {
		goto ai
	}
	C = 1
o:
	if C == 0 {
		f = h
		goto a
	}
	base.MemoryCopy(m, b+24, c, i(232))
	base.MemoryCopy(m, c, k, i(232))
	base.MemoryCopy(m, k, b+24, i(232))
	f = h
	goto a
ah:
	if as == 0 {
		goto aj
	}
	C = 0
	goto o
ai:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if at != au {
		C = base.B2i32(at < au)
		goto o
	}
	av = *I(p.Add(a, v(u(k))+12))
	aw = *I(p.Add(a, v(u(c))+12))
	if av == aw {
		bV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
		bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
		C = base.B2i32(u(bW) < u(bV))
		goto o
	}
	C = base.B2i32(aw < av)
	goto o
aj:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	C = base.B2i32(u(bY) < u(bX))
	goto o
L:
	if ax == 0 {
		goto ak
	}
	D = 0
	goto g
M:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ay != az {
		D = base.B2i32(ay < az)
		goto g
	}
	aA = *I(p.Add(a, v(u(w))+12))
	aB = *I(p.Add(a, v(u(o))+12))
	if aA == aB {
		b0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
		b1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
		D = base.B2i32(u(b1) < u(b0))
		goto g
	}
	D = base.B2i32(aB < aA)
	goto g
ak:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	D = base.B2i32(u(b3) < u(b2))
	goto g
N:
	if aC == 0 {
		goto al
	}
	E = 0
	goto h
O:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if aD != aE {
		E = base.B2i32(aD < aE)
		goto h
	}
	aF = *I(p.Add(a, v(u(o))+12))
	aG = *I(p.Add(a, v(u(n))+12))
	if aF == aG {
		b5 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
		b6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
		E = base.B2i32(u(b6) < u(b5))
		goto h
	}
	E = base.B2i32(aG < aF)
	goto h
al:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	E = base.B2i32(u(b8) < u(b7))
	goto h
P:
	if aH == 0 {
		goto am
	}
	F = 0
	goto i
Q:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if aI != aJ {
		F = base.B2i32(aI < aJ)
		goto i
	}
	aK = *I(p.Add(a, v(u(n))+12))
	aL = *I(p.Add(a, v(u(l))+12))
	if aK == aL {
		ca = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
		cb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
		F = base.B2i32(u(cb) < u(ca))
		goto i
	}
	F = base.B2i32(aL < aK)
	goto i
am:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	F = base.B2i32(u(cd) < u(cc))
	goto i
R:
	if aM == 0 {
		goto an
	}
	G = 0
	goto j
S:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aN != aO {
		G = base.B2i32(aN < aO)
		goto j
	}
	aP = *I(p.Add(a, v(u(l))+12))
	aQ = *I(p.Add(a, v(u(l0))+12))
	if aP == aQ {
		cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
		cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		G = base.B2i32(u(cg) < u(cf))
		goto j
	}
	G = base.B2i32(aQ < aP)
	goto j
an:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = base.B2i32(u(ci) < u(ch))
	goto j
y:
	if aR == 0 {
		goto ao
	}
	H = 0
	goto b
z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aS != aT {
		H = base.B2i32(aS < aT)
		goto b
	}
	aU = *I(p.Add(a, v(u(d))+12))
	aV = *I(p.Add(a, v(u(l0))+12))
	if aU == aV {
		ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
		cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		H = base.B2i32(u(cl) < u(ck))
		goto b
	}
	H = base.B2i32(aV < aU)
	goto b
ao:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	H = base.B2i32(u(cn) < u(cm))
	goto b
A:
	if aW == 0 {
		goto ap
	}
	x = 0
	goto c
B:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aX != aY {
		x = base.B2i32(aX < aY)
		goto c
	}
	aZ = *I(p.Add(a, v(u(g))+12))
	a0 = *I(p.Add(a, v(u(d))+12))
	if aZ == a0 {
		cp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
		cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
		x = base.B2i32(u(cq) < u(cp))
		goto c
	}
	x = base.B2i32(a0 < aZ)
	goto c
ap:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = base.B2i32(u(cs) < u(cr))
	goto c
C:
	if x == 0 {
		goto aq
	}
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, g, i(232))
	base.MemoryCopy(m, g, b+24, i(232))
	goto d
D:
	if a1 == 0 {
		goto ar
	}
	K = 0
	goto e
E:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if a2 != a3 {
		K = base.B2i32(a2 < a3)
		goto e
	}
	a4 = *I(p.Add(a, v(u(d))+12))
	a5 = *I(p.Add(a, v(u(l0))+12))
	if a4 == a5 {
		cu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
		cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		K = base.B2i32(u(cv) < u(cu))
		goto e
	}
	K = base.B2i32(a5 < a4)
	goto e
ar:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	K = base.B2i32(u(cx) < u(cw))
	goto e
aq:
	base.MemoryCopy(m, b+24, l0, i(232))
	base.MemoryCopy(m, l0, d, i(232))
	base.MemoryCopy(m, d, b+24, i(232))
	a6 = *I(p.Add(a, v(u(d))+8))
	cy = *I(p.Add(a, v(u(g))+8))
	if cy == 0 {
		goto as
	}
	if a6 != 0 {
		goto at
	}
	L = 1
p:
	if L == 0 {
		goto d
	}
	base.MemoryCopy(m, b+24, d, i(232))
	base.MemoryCopy(m, d, g, i(232))
	base.MemoryCopy(m, g, b+24, i(232))
	goto d
as:
	if a6 == 0 {
		goto au
	}
	L = 0
	goto p
at:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if a7 != a8 {
		L = base.B2i32(a7 < a8)
		goto p
	}
	a9 = *I(p.Add(a, v(u(g))+12))
	ba = *I(p.Add(a, v(u(d))+12))
	if a9 == ba {
		cz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
		cA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
		L = base.B2i32(u(cA) < u(cz))
		goto p
	}
	L = base.B2i32(ba < a9)
	goto p
au:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	L = base.B2i32(u(cC) < u(cB))
	goto p
av:
	f = 1
	goto a
s:
	bw = 232
	bx = e + bw
	if bx != l1 {
		O = e
		P = bx
		R = Q + bw
		T = bv
		r = O
		e = P
		Q = R
		S = T
		goto F
	}
	goto av
G:
	if bf == 0 {
		goto aw
	}
	N = 0
	goto f
H:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if bg != bh {
		N = base.B2i32(bg < bh)
		goto f
	}
	bi = *I(p.Add(a, v(u(e))+12))
	bj = *I(p.Add(a, v(u(r))+12))
	if bi == bj {
		cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
		cF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
		N = base.B2i32(u(cF) < u(cE))
		goto f
	}
	N = base.B2i32(bj < bi)
	goto f
aw:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	N = base.B2i32(u(cH) < u(cG))
	goto f
q:
	q = W
	goto t
J:
	if bo != 0 {
		goto q
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(y+252)), 0, 4)))
	if u(cJ) < u(bk) {
		goto r
	}
	goto q
K:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(y+244)), 0, 4)))
	if V != bq {
		goto ax
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y+280)), 0, 4)))
	if u(cI) < u(bm) {
		goto r
	}
	goto q
ax:
	if bq < V {
		goto r
	}
	goto q
	goto q
}
func Fn17381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, c, L, k, av, N, aw, ax, ay, az, aA, aB, O, aC, aD, P i
	var aE, l, aF, aG, aH, aI, aJ, aK, aL, aM, Q, n, aN, aO, aP, aQ i
	var R, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, S, a0, a1, a2, a3 i
	var a4, T, a5, a6, U, a7, o, V, a8, a9, W, ba, h, q, r, bb i
	var bc, bd, be, bf, bg, X, bh, bi, Y, bj, s, bk, bl, bm, bn, bo i
	var bp, bq, br, Z, bs, bt, bu, bv, aa, bw, bx, by, bz, bA, ab, bB i
	var t, bC, ac, bD, bE, bF, bG, ad, bH, bI, bJ, ae, af, bK, bL, ag i
	var bM, w, e, ah, bN, bO, ai, bP, bQ, bR, bS, aj, bT, ak, bU, bV i
	var al, bW, x, bX, bY, bZ, b0, b1, y, am, b2, b3, b4, z, b5, b6 i
	var b7, A, C, D, b8, b9, ca, cb, cc, an, cd, ce, cf, ao, cg, ch i
	var ap, ci, E, cj, ck, cl, cm, aq, cn, F, co, cp, cq, G, cr, cs i
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, ar, cC, cD, as, cE, H, cF i
	var cG, cH, at, cI, f, cJ, cK, K, cL, cM, cN, d i
	var cO, cP, cQ, cR, cS, cT, cU j
	_ = cv
	au = m.G0
	c = au - 80
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if av != 245 {
		goto p
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(N)
	*B(p.Add(a, v(u(c))+52)) = b(N)
	*I(p.Add(a, v(u(c))+48)) = 0
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 664, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	aA = Fn17311(m, L, 0, l1, ay, c+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	if aA == 0 {
		goto q
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		goto g
	}
	aC = *I(p.Add(a, v(u(l0))+44))
	aD = i(*B(p.Add(a, v(u(l0))+40)))
	if aD != 1 {
		goto r
	}
	P = 0
	*I(p.Add(a, v(u(l0))+36)) = P
	*B(p.Add(a, v(u(l0))+40)) = b(P)
	aE = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aE)
	a = m.M
r:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aC
	f = l0 + 24
f:
	cJ = i(*B(p.Add(a, v(u(c))+72)))
	if cJ != 1 {
		d = f
		goto a
	}
	cK = i(*B(p.Add(a, v(u(c))+52)))
	if cK&1 != 0 {
		d = f
		goto a
	}
	K = *I(p.Add(a, v(u(c))+48))
	if K == 0 {
		d = f
		goto a
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	m.T0[cM].(func(*base.Module, i))(m, K)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	d = f
a:
	m.G0 = c + 80
	return d
g:
	f = 0
	goto f
c:
	cu = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	if cu == 0 {
		goto s
	}
	m.ExcPending = 1
b:
	return 0
e:
	co = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if cp != 1 {
		goto h
	}
	cq = i(*B(p.Add(a, v(u(c))+52)))
	if cq&1 != 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+48))
	if G == 0 {
		goto h
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 4, 4)))
	m.T0[cs].(func(*base.Module, i))(m, G)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
h:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto c
t:
	cc = *I(p.Add(a, v(u(c))+44))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	if an == 0 {
		goto u
	}
	cd = *I(p.Add(a, v(u(c))+32))
	m.T0[an].(func(*base.Module, i))(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto v
	}
u:
	if aN == 0 {
		goto w
	}
	ao = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ao)
	if ao != 0 {
		goto g
	}
	cg = *I(p.Add(a, v(u(l0))+44))
	ch = i(*B(p.Add(a, v(u(l0))+40)))
	if ch != 1 {
		goto x
	}
	ap = 0
	*I(p.Add(a, v(u(l0))+36)) = ap
	*B(p.Add(a, v(u(l0))+40)) = b(ap)
	ci = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ci)
	a = m.M
x:
	E = 0
	*B(p.Add(a, v(u(l0))+40)) = b(E)
	*I(p.Add(a, v(u(l0))+36)) = E
	*I(p.Add(a, v(u(l0))+28)) = E
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = cg
	f = l0 + 24
	goto f
p:
	aU = *I(p.Add(a, u(k)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 144, 4)))
	g = m.T0[aV].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto y
	}
	if g != 0 {
		goto z
	}
	aX = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
l:
	d = 0
	goto a
q:
	aF = *I(p.Add(a, v(u(l0))+116))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 106, 1))))
	if aH == 1 {
		aI = 1
		*B(p.Add(a, v(u(l0))+106)) = b(aI)
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = 0
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 664, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 16044356
	*I(p.Add(a, v(u(c))+44)) = 9780912
	*I(p.Add(a, v(u(c))+40)) = 5069
	*I(p.Add(a, v(u(c))+32)) = 5070
	Q = l0 + 160
	n = 0
	aN = Fn28891(m, c+48, Q, n, n, aL, n, c+32)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto t
	}
	aP = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	if R == 0 {
		goto A
	}
	aR = *I(p.Add(a, v(u(c))+32))
	m.T0[R].(func(*base.Module, i))(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto B
	}
A:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto e
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto c
z:
	aY = *I(p.Add(a, v(u(l0))+116))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 98, 1))))
	if u(S+-249) < 6 {
		goto m
	}
	if S == 15 {
		goto m
	}
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 664, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a2
	*I(p.Add(a, u(c))) = 1077466
	Fn52178(m, 3064, 0, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	T = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	if T != 0 {
		d = 0
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+44))
	a6 = i(*B(p.Add(a, v(u(l0))+40)))
	if a6 != 1 {
		goto C
	}
	U = 0
	*I(p.Add(a, v(u(l0))+36)) = U
	*B(p.Add(a, v(u(l0))+40)) = b(U)
	a7 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a7)
	a = m.M
C:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a5
	d = l0 + 24
	goto a
m:
	V = l0 + 180
	a8 = Fn17267(m, g, V, c+28, c+24, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 == 0 {
		goto D
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W == 0 {
		goto E
	}
	goto l
i:
	D = *I(p.Add(a, v(u(c))+20))
	if D == 0 {
		goto F
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	m.T0[b9].(func(*base.Module, i))(m, D)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
F:
	if A == 0 {
		d = C
		goto a
	}
	cb = 0
	*B(p.Add(a, v(u(l0))+106)) = b(cb)
	d = l1
	goto a
j:
	if e == 0 {
		goto G
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 4, 4)))
	m.T0[b6].(func(*base.Module, i))(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
G:
	A = aj ^ 1
	C = z
	goto i
d:
	b1 = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	am = 0
	*I(p.Add(a, v(u(c))+20)) = am
	if y == am {
		goto H
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	m.T0[b3].(func(*base.Module, i))(m, y)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
H:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto c
I:
	bC = *I(p.Add(a, v(u(c))+44))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	if ac == 0 {
		goto J
	}
	bD = *I(p.Add(a, v(u(c))+32))
	m.T0[ac].(func(*base.Module, i))(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto K
	}
J:
	bG = *I(p.Add(a, v(u(c))+60))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	if ad == 0 {
		goto L
	}
	bH = *I(p.Add(a, v(u(c))+48))
	m.T0[ad].(func(*base.Module, i))(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto M
	}
L:
	if bo == 0 {
		goto N
	}
	ae = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	af = 0
	if ae != 0 {
		A = af
		C = af
		goto i
	}
	bK = *I(p.Add(a, v(u(l0))+44))
	bL = i(*B(p.Add(a, v(u(l0))+40)))
	if bL != 1 {
		goto O
	}
	ag = 0
	*I(p.Add(a, v(u(l0))+36)) = ag
	*B(p.Add(a, v(u(l0))+40)) = b(ag)
	bM = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bM)
	a = m.M
O:
	w = 0
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = w
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bK
	A = 0
	C = l0 + 24
	goto i
E:
	bz = *I(p.Add(a, v(u(l0))+44))
	bA = i(*B(p.Add(a, v(u(l0))+40)))
	if bA != 1 {
		goto P
	}
	ab = 0
	*I(p.Add(a, v(u(l0))+36)) = ab
	*B(p.Add(a, v(u(l0))+40)) = b(ab)
	bB = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bB)
	a = m.M
P:
	t = 0
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	*I(p.Add(a, v(u(l0))+36)) = t
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bz
	d = l0 + 24
	goto a
D:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if ba == h {
		goto Q
	}
	q = V
R:
	r = *I(p.Add(a, v(u(c))+24))
	if u(r) < 2 {
		goto n
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bb != 34 {
		goto n
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+r+-1)), 0, 1))))
	if bc == 34 {
		goto S
	}
n:
	bd = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bd)
	if g == q {
		d = g
		goto a
	}
	be = *I(p.Add(a, v(u(l0))+44))
	bf = Fn28756(m, l1, h, r, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if bf == 0 {
		d = l1
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	if X != 0 {
		goto l
	}
	bh = *I(p.Add(a, v(u(l0))+44))
	bi = i(*B(p.Add(a, v(u(l0))+40)))
	if bi != 1 {
		goto T
	}
	Y = 0
	*I(p.Add(a, v(u(l0))+36)) = Y
	*B(p.Add(a, v(u(l0))+40)) = b(Y)
	bj = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bj)
	a = m.M
T:
	s = 0
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	*I(p.Add(a, v(u(l0))+36)) = s
	*I(p.Add(a, v(u(l0))+28)) = s
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bh
	d = l0 + 24
	goto a
Q:
	q = g
	goto R
S:
	*I(p.Add(a, v(u(c))+20)) = 0
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 664, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 10035532
	*I(p.Add(a, v(u(c))+56)) = 9771
	*J(p.Add(a, v(u(c))+48)) = base.I64_extend_i32_u(bm)
	*I(p.Add(a, v(u(c))+44)) = 9780912
	*I(p.Add(a, v(u(c))+40)) = 5069
	*I(p.Add(a, v(u(c))+32)) = 5070
	bo = Fn17268(m, q, c+20, 1, c+48, c+32)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		goto I
	}
	bq = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	if Z == 0 {
		goto U
	}
	bs = *I(p.Add(a, v(u(c))+32))
	m.T0[Z].(func(*base.Module, i))(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto V
	}
U:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	if aa == 0 {
		goto W
	}
	bw = *I(p.Add(a, v(u(c))+48))
	m.T0[aa].(func(*base.Module, i))(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto X
	}
W:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto d
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	e = *I(p.Add(a, v(u(c))+20))
	ah = 0
	*I(p.Add(a, v(u(c))+20)) = ah
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(bN)
	*B(p.Add(a, v(u(c))+52)) = b(ah)
	*I(p.Add(a, v(u(c))+48)) = e
	if e != 0 {
		goto Y
	}
	bO = 1
	*B(p.Add(a, v(u(c))+52)) = b(bO)
Y:
	ai = Fn28897(m, c+48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto k
	}
	bQ = Fn28898(m, c+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto k
	}
	bS = *I(p.Add(a, v(u(l0))+44))
	aj = Fn28756(m, l1, ai, bQ, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto k
	}
	if aj == 0 {
		z = ai
		goto j
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	if ak != 0 {
		z = 0
		goto j
	}
	bU = *I(p.Add(a, v(u(l0))+44))
	bV = i(*B(p.Add(a, v(u(l0))+40)))
	if bV != 1 {
		goto Z
	}
	al = 0
	*I(p.Add(a, v(u(l0))+36)) = al
	*B(p.Add(a, v(u(l0))+40)) = b(al)
	bW = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bW)
	a = m.M
Z:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bU
	z = l0 + 24
	goto j
k:
	bX = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto aa
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
aa:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto d
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cj = 0
	*B(p.Add(a, v(u(l0))+106)) = b(cj)
	ck = *I(p.Add(a, v(u(l0))+164))
	if ck != 0 {
		f = Q
		goto f
	}
	cl = *I(p.Add(a, v(u(l0))+44))
	cm = i(*B(p.Add(a, v(u(l0))+40)))
	if cm != 1 {
		goto ab
	}
	aq = 0
	*I(p.Add(a, v(u(l0))+36)) = aq
	*B(p.Add(a, v(u(l0))+40)) = b(aq)
	cn = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, cn)
	a = m.M
ab:
	F = 0
	*B(p.Add(a, v(u(l0))+40)) = b(F)
	*I(p.Add(a, v(u(l0))+36)) = F
	*I(p.Add(a, v(u(l0))+28)) = F
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = cl
	f = l0 + 24
	goto f
s:
	m.G0 = c
	cv = Fn9042(m, i(cT))
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 664, 4)))
	cz = m.T0[cy].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto o
	}
	Fn25232(m, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto o
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ar)
	if ar != 0 {
		at = 0
		goto ac
	}
	cC = *I(p.Add(a, v(u(l0))+44))
	cD = i(*B(p.Add(a, v(u(l0))+40)))
	if cD != 1 {
		goto ad
	}
	as = 0
	*I(p.Add(a, v(u(l0))+36)) = as
	*B(p.Add(a, v(u(l0))+40)) = b(as)
	cE = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, cE)
	a = m.M
ad:
	H = 0
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	*I(p.Add(a, v(u(l0))+36)) = H
	*I(p.Add(a, v(u(l0))+28)) = H
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = cC
	at = l0 + 24
ac:
	Fn9043(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	d = at
	goto a
o:
	cF = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		{
			m.ExcTag = u(cF)
			m.ExcVals[0] = v(cU)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, bi, e, bj, Y, x, Z, bk, bl, bm, bn, ax, bo, bp, aa, ay i
	var y, z, bq, az, s, aA, ab, br, bs, bt, bu, aB, bv, bw, ac, aC i
	var A, C, bx, aD, aE, D, E, by, aF, aG, bz, bA, bB, bC, f, aH i
	var g, bD, aI, bE, n, ad, bF, F, bG, bH, bI, G, bJ, aJ, ae, bK i
	var bL, bM, bN, bO, bP, bQ, aK, bR, aL, bS, aM, bT, bU, af, aN, H i
	var K, bV, aO, aP, bW, bX, bY, bZ, b0, aQ, b1, b2, b3, b4, ag, aR i
	var b5, b6, ah, aS, L, aT, b7, b8, N, aU, O, q, ai, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, d, ck, h, cl, o, cm, cn, co i
	var aV, cp, cq, aj, aW, P, Q, cr, aX, R, cs, ct, cu, cv, cw, cx i
	var cy, ak, cz, cA, cB, cC, cD, cE, cF, cG, cH, al, cI, cJ, cK, am i
	var cL, cM, cN, c, cO, cP, cQ, cR, aY, cS, cT, cU, cV, cW, aZ, a0 i
	var a1, cX, cY, r, cZ, a2, a3, an, a4, ao, c0, ap, a5, aq, c1, T i
	var c2, c3, c4, c5, c6, ar, c7, c8, a6, a7, c9, t, a8, a9, w, da i
	var ba, db, dc, as, bb, U, V, dd, bc, de, bd, df, dg, at, be, W i
	var X, dh, bf, di, bg, dj, dk, dl, dm, au, dn, do, av, l i
	var bh j
	_, _ = by, c8
	aw = 0
	bi = m.G0
	e = bi - 16
	m.G0 = e
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if bj != 0 {
		l = aw
		goto b
	}
	if l1 == 0 {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, u(l1)))
	if x != 2 {
		goto c
	}
	if Y != 1 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 2, 1))))
	if bk != 0 {
		goto c
	}
	bl = i(*B(p.Add(a, u(Z))))
	if bl&1 == 0 {
		goto c
	}
	bm = i(*B(p.Add(a, v(u(Z))+1)))
	if bm&2 == 0 {
		goto c
	}
	bn = *I(p.Add(a, v(u(l1))+8))
	if bn != 0 {
		goto e
	}
	ax = *I(p.Add(a, v(u(l1))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	if bo == 0 {
		goto e
	}
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	aa = ax
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	if ay != bp {
		aa = ay
		goto y
	}
	y = aa
z:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if z == 0 {
		goto A
	}
	*I(p.Add(a, v(u(y))+40)) = 0
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(z))+8)) = bq + -1
	Fn22630(m, z)
	a = m.M
A:
	az = *I(p.Add(a, v(u(y))+28))
	if az != 0 {
		y = az
		goto z
	}
e:
	l = l2
b:
	m.G0 = e + 16
	return l
c:
	if l2 == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ab = *I(p.Add(a, u(l2)))
	if ab != 2 {
		goto d
	}
	if aA != 1 {
		goto d
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	if br != 0 {
		goto d
	}
	bs = i(*B(p.Add(a, u(s))))
	if bs&1 == 0 {
		goto d
	}
	bt = i(*B(p.Add(a, v(u(s))+1)))
	if bt&2 == 0 {
		goto d
	}
	bu = *I(p.Add(a, v(u(l2))+8))
	if bu != 0 {
		goto f
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	if bv == 0 {
		goto f
	}
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	ac = aB
B:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	if aC != bw {
		ac = aC
		goto B
	}
	A = ac
C:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if C == 0 {
		goto D
	}
	*I(p.Add(a, v(u(A))+40)) = 0
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(C))+8)) = bx + -1
	Fn22630(m, C)
	a = m.M
D:
	aD = *I(p.Add(a, v(u(A))+28))
	if aD != 0 {
		A = aD
		goto C
	}
f:
	l = l1
	goto b
d:
	aE = *I(p.Add(a, v(u(l1))+4))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 3, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))))
	if D == E {
		goto E
	}
	by = base.B2i32(u(E) < u(D))
	if u(E) < u(D) {
		goto F
	}
	aF = l1
G:
	if u(E) < u(D) {
		goto H
	}
	aG = l2
I:
	bz = Fn22640(m, l0, aF, aG)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	l = bz
	goto b
E:
	if aA != 1 {
		goto J
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if bB == 0 {
		goto j
	}
	if Y == 1 {
		goto k
	}
j:
	if x != 1 {
		goto l
	}
m:
	f = l1
	aH = x
	g = l2
K:
	if aH != 1 {
		goto L
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if bD == 0 {
		n = g
		goto M
	}
	aI = Fn22631(m, g, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aI == 0 {
		l = aw
		goto b
	}
	n = aI
M:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bF = *I(p.Add(a, u(n)))
	if bF != 1 {
		goto N
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	if F == 0 {
		goto O
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(F))+8)) = bG + -1
O:
	*I(p.Add(a, v(u(ad))+40)) = 0
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 40, 4)))
	G = Fn22639(m, l0, F, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(n))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4)))
	if ae == 0 {
		goto P
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	*I(p.Add(a, v(u(ae))+8)) = bK + -1
P:
	*I(p.Add(a, v(u(aJ))+40)) = G
	if G == 0 {
		av = n
		goto n
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(G))+8)) = bL + 1
	av = n
n:
	l = av
	goto b
F:
	aF = l2
	goto G
H:
	aG = l1
	goto I
a:
	return 0
l:
	f = l2
	aH = ab
	g = l1
	goto K
k:
	if x == 1 {
		goto m
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	if base.B2i32(ab != 1)&base.B2i32(bC == 0) != 0 {
		goto m
	}
	goto l
J:
	if Y != 1 {
		goto j
	}
	goto k
g:
	dn = Fn22640(m, l0, au, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	l = dn
	goto b
Q:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 376, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, aP)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		au = g
		goto g
	}
	b0 = *I(p.Add(a, v(u(f))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 376, 4)))
	b3 = m.T0[b2].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		au = g
		goto g
	}
	ag = 0
	aR = *I(p.Add(a, v(u(g))+4))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	if b5 == ag {
		L = ag
		goto R
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	ah = aR
S:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	if aS != b6 {
		ah = aS
		goto S
	}
	L = ah
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = L
	aT = *I(p.Add(a, v(u(f))+4))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	if b7 == 0 {
		w = ag
		goto h
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	N = aT
T:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if aU != b8 {
		N = aU
		goto T
	}
	*I(p.Add(a, v(u(e))+8)) = N
	if L != 0 {
		goto U
	}
	w = 0
h:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if da != 0 {
		goto o
	}
	ba = *I(p.Add(a, v(u(g))+4))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	if db == 0 {
		goto o
	}
	dc = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	as = ba
V:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	if bb != dc {
		as = bb
		goto V
	}
	U = as
W:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	if V == 0 {
		goto X
	}
	*I(p.Add(a, v(u(U))+40)) = 0
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(V))+8)) = dd + -1
	Fn22630(m, V)
	a = m.M
X:
	bc = *I(p.Add(a, v(u(U))+28))
	if bc != 0 {
		U = bc
		goto W
	}
o:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if de != 0 {
		goto p
	}
	bd = *I(p.Add(a, v(u(f))+4))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	if df == 0 {
		goto p
	}
	dg = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	at = bd
Y:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	if be != dg {
		at = be
		goto Y
	}
	W = at
Z:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	if X == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(W))+40)) = 0
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(X))+8)) = dh + -1
	Fn22630(m, X)
	a = m.M
aa:
	bf = *I(p.Add(a, v(u(W))+28))
	if bf != 0 {
		W = bf
		goto Z
	}
p:
	if w != 0 {
		l = w
		goto b
	}
	di = *I(p.Add(a, v(u(l0))+20))
	bg = Fn9898(m, 16, di, 9685386)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bg == 0 {
		goto q
	}
	dk = *I(p.Add(a, v(u(l0))+20))
	dl = Fn22633(m, bg, dk, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	l = dl
	goto b
r:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bS != 0 {
		goto s
	}
	aM = *I(p.Add(a, v(u(f))+4))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	if bT == 0 {
		goto s
	}
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	af = aM
ab:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	if aN != bU {
		af = aN
		goto ab
	}
	H = af
ac:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	if K == 0 {
		goto ad
	}
	*I(p.Add(a, v(u(H))+40)) = 0
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(K))+8)) = bV + -1
	Fn22630(m, K)
	a = m.M
ad:
	aO = *I(p.Add(a, v(u(H))+28))
	if aO != 0 {
		H = aO
		goto ac
	}
s:
	av = aL
	goto n
L:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if -1 < base.I32_extend8_s(bQ|bR) {
		goto Q
	}
	aL = g
	goto r
N:
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))) = b(bM)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 40, 4)))
	if bO == 0 {
		aL = n
		goto r
	}
	au = n
	goto g
q:
	l = 0
	goto b
U:
	O = L
	q = 0
	ai = N
ae:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	cc = i(*B(p.Add(a, u(O))))
	cd = i(*B(p.Add(a, u(ai))))
	ce = Fn22637(m, b9, ca, cb, cc, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if -1 < ce {
		goto af
	}
	cg = Fn22641(m, e+12, e+8, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto t
	}
	t = q
u:
	a8 = *I(p.Add(a, v(u(e))+12))
	if a8 == 0 {
		w = t
		goto h
	}
	a9 = *I(p.Add(a, v(u(e))+8))
	if a9 != 0 {
		O = a8
		q = t
		ai = a9
		goto ae
	}
	w = t
	goto h
t:
	d = *I(p.Add(a, v(u(e))+12))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	h = *I(p.Add(a, v(u(e))+8))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	o = Fn22639(m, l0, ck, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if cn != 0 {
		goto v
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if co != 0 {
		goto w
	}
	aV = *I(p.Add(a, v(u(o))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	if cp == 0 {
		goto w
	}
	cq = *I(p.Add(a, k[0]))
	aj = aV
ag:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	if aW != cq {
		aj = aW
		goto ag
	}
	P = aj
ah:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	if Q == 0 {
		goto ai
	}
	*I(p.Add(a, v(u(P))+40)) = 0
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(Q))+8)) = cr + -1
	Fn22630(m, Q)
	a = m.M
ai:
	aX = *I(p.Add(a, v(u(P))+28))
	if aX != 0 {
		P = aX
		goto ah
	}
w:
	T = q
i:
	c2 = *I(p.Add(a, v(u(d))+8))
	c3 = *I(p.Add(a, v(u(d))+16))
	c4 = *I(p.Add(a, v(u(h))+16))
	c5 = i(*B(p.Add(a, v(u(d))+1)))
	c6 = i(*B(p.Add(a, v(u(h))+1)))
	ar = Fn22637(m, c2, c3, c4, c5, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = base.B2i32(ar < 0)
	if ar < 0 {
		goto aj
	}
	a6 = e + 8
ak:
	if ar < 0 {
		goto al
	}
	a7 = h
am:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = c9
	t = T
	goto u
af:
	ci = Fn22641(m, e+8, e+12, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		t = q
		goto u
	}
	goto t
v:
	R = *I(p.Add(a, v(u(l0))+20))
	cs = *I(p.Add(a, v(u(d))+8))
	ct = *I(p.Add(a, v(u(d))+12))
	cu = *I(p.Add(a, v(u(h))+12))
	cv = i(*B(p.Add(a, u(d))))
	cw = i(*B(p.Add(a, u(h))))
	cx = Fn22637(m, cs, ct, cu, cv, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx < 0 {
		goto an
	}
	ak = d
ao:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	cB = *I(p.Add(a, v(u(d))+8))
	cC = *I(p.Add(a, v(u(d))+16))
	cD = *I(p.Add(a, v(u(h))+16))
	cE = i(*B(p.Add(a, v(u(d))+1)))
	cF = i(*B(p.Add(a, v(u(h))+1)))
	cG = Fn22637(m, cB, cC, cD, cE, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG < 1 {
		goto ap
	}
	al = h
aq:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 1, 1))))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	am = *I(p.Add(a, v(u(R))+4))
	if u(cK-am) < 56 {
		goto ar
	}
	*I(p.Add(a, v(u(R))+4)) = am + 56
	c = am
as:
	if c == 0 {
		goto q
	}
	cO = i(*B(p.Add(a, v(u(d))+3)))
	cP = *I(p.Add(a, v(u(d))+8))
	cQ = i(*B(p.Add(a, v(u(d))+2)))
	if cQ != 1 {
		aY = 0
		goto at
	}
	cR = i(*B(p.Add(a, v(u(h))+2)))
	aY = cR
at:
	cS = *I(p.Add(a, v(u(d))+4))
	cT = i(*S(p.Add(a, u(d))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = bh
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = cJ
	*I(p.Add(a, v(u(c))+12)) = cA
	*I(p.Add(a, v(u(c))+8)) = cP
	*B(p.Add(a, v(u(c))+3)) = b(cO)
	cV = aY & 1
	*B(p.Add(a, v(u(c))+2)) = b(cV)
	*B(p.Add(a, v(u(c))+1)) = b(cI)
	*B(p.Add(a, u(c))) = b(cz)
	cW = 0
	aZ = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aZ
	*I(p.Add(a, v(u(c))+20)) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = bh
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = cW
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(cU)
	*I(p.Add(a, v(u(c))+40)) = o
	a0 = -1
	if a0 < cT {
		goto au
	}
	a1 = cS
av:
	*I(p.Add(a, v(u(c))+4)) = a1
	if o == 0 {
		goto aw
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = cX + 1
aw:
	if q != 0 {
		goto ax
	}
	cY = *I(p.Add(a, v(u(l0))+20))
	r = Fn9898(m, 16, cY, 9685386)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if r != 0 {
		goto ay
	}
	T = 0
	goto i
an:
	ak = h
	goto ao
ap:
	al = d
	goto aq
ar:
	cL = Fn52150(m, R, 56)
	a = m.M
	cM = m.ExcPending
	if cM == 0 {
		c = cL
		goto as
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	a1 = a0
	goto av
ax:
	Fn22642(m, q, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	T = q
	goto i
ay:
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = a2
	*I(p.Add(a, v(u(r))+4)) = c
	*I(p.Add(a, u(r))) = 2
	a3 = *I(p.Add(a, k[0]))
	an = c
	a4 = a2
az:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	if ao == 0 {
		ap = 1
		goto x
	}
	if ao == a3 {
		ap = 1
		goto x
	}
	c0 = Fn22634(m, ao)
	a = m.M
	ap = c0 + 1
x:
	a5 = ap + a4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	if aq == 0 {
		goto aA
	}
	if aq != a3 {
		an = aq
		a4 = a5
		goto az
	}
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = a5
	T = r
	goto i
aj:
	a6 = e + 12
	goto ak
al:
	a7 = d
	goto am
}
func Fn22640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, aq, aZ, j, ar, as, T, a0, a1, a2, U, at, d, O, a3, y i
	var a4, V, a5, a6, a7, a8, l, au, av, W, a9, e, X, Y, ba, P i
	var bb, aw, Q, z, A, h, ax, bc, ay, bd, az, be, aA, R, Z, bf i
	var aB, aa, bg, bh, aC, w, ab, ac, x, bi, bj, aD, ad, c, ae, n i
	var r, bk, af, C, bl, aE, aF, bm, f, ag, aG, o, bn, ah, D, bo i
	var aH, aI, ai, bp, bq, s, E, aj, br, aJ, F, bs, aK, aL, bt, ak i
	var G, bu, aM, aN, bv, g, al, aO, q, bw, aP, am, bx, by, an, H i
	var bz, aQ, aR, ao, bA, bB, t, K, ap, bC, aS, L, bD, aT, aU, aV i
	var S, N, bE, aW, bF, aX i
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aY == 0 {
		j = l1
		goto f
	}
	aq = Fn22631(m, l1, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	if aq != 0 {
		j = aq
		goto f
	}
	return 0
f:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	as = 1
	*I(p.Add(a, v(u(l2))+8)) = ar + as
	T = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	a0 = *I(p.Add(a, u(j)))
	if a0 != as {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 8))) = 0
k:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if a1 == 0 {
		aX = ar
		goto l
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	U = T
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	if at != a2 {
		U = at
		goto m
	}
	d = U
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if O == 0 {
		goto o
	}
	*I(p.Add(a, v(u(d))+40)) = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(O))+8)) = a3 + -1
	y = Fn22639(m, l0, O, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(d))+40))
	if V == 0 {
		goto p
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(V))+8)) = a5 + -1
p:
	*I(p.Add(a, v(u(d))+40)) = y
	if y == 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(y))+8)) = a6 + 1
	a7 = *I(p.Add(a, u(y)))
	if a7 != 0 {
		goto a
	}
	a8 = m.G0
	l = a8 - 16
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if au != 1 {
		goto q
	}
	av = 0
	*I(p.Add(a, u(j))) = av
	W = *I(p.Add(a, v(u(d))+40))
	if W == av {
		goto r
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(W))+8)) = a9 + -1
r:
	*I(p.Add(a, v(u(d))+40)) = 0
a:
	aW = *I(p.Add(a, v(u(d))+28))
	if aW != 0 {
		d = aW
		goto n
	}
	bF = *I(p.Add(a, v(u(l2))+8))
	aX = bF + -1
l:
	*I(p.Add(a, v(u(l2))+8)) = aX
	return j
g:
	return 0
o:
	*I(p.Add(a, v(u(d))+40)) = l2
	bE = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l2))+8)) = bE + 1
	goto a
q:
	e = *I(p.Add(a, v(u(d))+28))
	X = *I(p.Add(a, v(u(d))+32))
	if X == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4))) = e
s:
	if e == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = X
t:
	Y = *I(p.Add(a, v(u(d))+40))
	if Y == 0 {
		goto u
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(Y))+8)) = ba + -1
u:
	P = *I(p.Add(a, v(u(d))+36))
	if P != 0 {
		goto v
	}
	Q = j + 4
w:
	z = *I(p.Add(a, v(u(d))+24))
	A = *I(p.Add(a, v(u(d))+20))
	h = *I(p.Add(a, k[0]))
	if A != h {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = z
	ax = *I(p.Add(a, v(u(d))+36))
	if z == A {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4))) = ax
y:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	w = z
	ab = ax
	ac = bc
h:
	*I(p.Add(a, v(u(j))+12)) = au + -1
	x = *I(p.Add(a, v(u(j))+4))
	if x == h {
		goto c
	}
	if ac != 0 {
		goto c
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = x
	if w == x {
		goto i
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	if bj != 0 {
		goto i
	}
	ad = w
	ae = ab
	aD = ad
	c = ae
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if aD != n {
		goto A
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if bk != 1 {
		f = r
		goto B
	}
	*I(p.Add(a, v(u(r))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	af = *I(p.Add(a, v(u(r))+20))
	*I(p.Add(a, v(u(c))+24)) = af
	if af == h {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 4))) = c
C:
	C = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(r))+36)) = C
	if C != 0 {
		goto D
	}
	aF = l + 12
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = r
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(r))+20)) = c
	bm = *I(p.Add(a, v(u(c))+24))
	f = bm
B:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4)))
	o = *I(p.Add(a, v(u(f))+20))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	if bn != 0 {
		goto F
	}
	if aG != 0 {
		s = f
		E = o
		aj = ag
		goto d
	}
	aP = f
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 44, 4))) = 1
	am = *I(p.Add(a, v(u(l))+12))
	if c == am {
		S = c
		N = am
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if by != 0 {
		S = c
		N = am
		goto b
	}
	ad = c
	ae = bx
	aD = ad
	c = ae
	goto z
v:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	if bb == d {
		goto H
	}
	aw = P + 24
I:
	Q = aw
	goto w
H:
	aw = P + 20
	goto I
x:
	if z == h {
		*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = A
		ay = *I(p.Add(a, v(u(d))+36))
		*I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4))) = ay
		bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		w = A
		ab = ay
		ac = bd
		goto h
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	if be == e {
		goto J
	}
	aA = 24
K:
	R = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 4))) = R
	Z = *I(p.Add(a, v(u(e))+36))
	if R == h {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 4))) = Z
L:
	bf = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, v(u(e))+36)) = bf
	aB = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(e))+20)) = aB
	aa = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(e))+24)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 36, 4))) = e
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if aa == h {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4))) = e
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = e
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	*I(p.Add(a, v(u(e))+44)) = bh
	if Z == d {
		goto N
	}
	aC = Z
O:
	w = R
	ab = aC
	ac = bg
	goto h
J:
	aA = 20
	goto K
N:
	aC = e
	goto O
c:
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))) = b(bi)
	*I(p.Add(a, v(u(j))+4)) = N
	goto c
i:
	S = w
	N = x
	goto b
j:
	aV = *I(p.Add(a, v(u(l))+12))
	S = aV
	N = aV
	goto b
e:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4))) = bC
	aS = 0
	*I(p.Add(a, v(u(c))+44)) = aS
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 44, 4))) = aS
	if K == h {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4))) = c
P:
	L = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(t))+36)) = L
	if L != 0 {
		goto Q
	}
	aU = l + 12
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = t
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(t))+24)) = c
	goto j
S:
	if aO != 0 {
		t = g
		K = q
		ap = al
		goto e
	}
	*I(p.Add(a, v(u(q))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = 1
	an = *I(p.Add(a, v(u(q))+20))
	*I(p.Add(a, v(u(g))+24)) = an
	if an == h {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 36, 4))) = g
T:
	H = *I(p.Add(a, v(u(g))+36))
	*I(p.Add(a, v(u(q))+36)) = H
	if H != 0 {
		goto U
	}
	aR = l + 12
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = q
	*I(p.Add(a, v(u(q))+20)) = g
	*I(p.Add(a, v(u(g))+36)) = q
	ao = *I(p.Add(a, v(u(c))+20))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	bB = *I(p.Add(a, v(u(ao))+20))
	t = ao
	K = bA
	ap = bB
	goto e
A:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if bt != 1 {
		g = n
		goto W
	}
	*I(p.Add(a, v(u(n))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	ak = *I(p.Add(a, v(u(n))+24))
	*I(p.Add(a, v(u(c))+20)) = ak
	if ak == h {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4))) = c
X:
	G = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(n))+36)) = G
	if G != 0 {
		goto Y
	}
	aN = l + 12
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = n
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(n))+24)) = c
	bv = *I(p.Add(a, v(u(c))+20))
	g = bv
W:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 44, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if bw != 0 {
		goto S
	}
	if aO != 0 {
		t = g
		K = q
		ap = al
		goto e
	}
	aP = g
	goto G
D:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if bl == c {
		goto aa
	}
	aE = C + 24
ab:
	aF = aE
	goto E
aa:
	aE = C + 20
	goto ab
d:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4))) = br
	aJ = 0
	*I(p.Add(a, v(u(c))+44)) = aJ
	*I(p.Add(a, v(u(c))+24)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 44, 4))) = aJ
	if E == h {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4))) = c
ac:
	F = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(s))+36)) = F
	if F != 0 {
		goto ad
	}
	aL = l + 12
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = s
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(s))+20)) = c
	goto j
F:
	if aG != 0 {
		s = f
		E = o
		aj = ag
		goto d
	}
	*I(p.Add(a, v(u(o))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = 1
	ah = *I(p.Add(a, v(u(o))+24))
	*I(p.Add(a, v(u(f))+20)) = ah
	if ah == h {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4))) = f
af:
	D = *I(p.Add(a, v(u(f))+36))
	*I(p.Add(a, v(u(o))+36)) = D
	if D != 0 {
		goto ag
	}
	aI = l + 12
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = o
	*I(p.Add(a, v(u(o))+24)) = f
	*I(p.Add(a, v(u(f))+36)) = o
	ai = *I(p.Add(a, v(u(c))+24))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	s = ai
	E = bp
	aj = bq
	goto d
ag:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if bo == f {
		goto ai
	}
	aH = D + 24
aj:
	aI = aH
	goto ah
ai:
	aH = D + 20
	goto aj
ad:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if bs == c {
		goto ak
	}
	aK = F + 24
al:
	aL = aK
	goto ae
ak:
	aK = F + 20
	goto al
Y:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if bu == c {
		goto am
	}
	aM = G + 24
an:
	aN = aM
	goto Z
am:
	aM = G + 20
	goto an
U:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if bz == g {
		goto ao
	}
	aQ = H + 24
ap:
	aR = aQ
	goto V
ao:
	aQ = H + 20
	goto ap
Q:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if bD == c {
		goto aq
	}
	aT = L + 24
ar:
	aU = aT
	goto R
aq:
	aT = L + 20
	goto ar
}
func Fn22702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, b, a3, a4, aq, a5, a6, G, a7, a8, a9, o, ba, ar, bb, bc i
	var bd, be, y, bf, as, at, g, h, x, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, d, bp, bq, br, bs, bt, au, z, bu, bv, bw, av, aw, c i
	var A, ax, ay, az, H, bx, aA, aB, aC, aD, q, by, bz, bA, bB, bC i
	var aE, K, aF, L, aG, bD, bE, aH, N, O, bF, aI, aJ, P, Q, e i
	var bG, bH, R, aK, bI, T, aL, l, aM, U, bJ, bK, bL, aN, r, bM i
	var V, W, bN, bO, X, aO, C, aP, Y, aQ, Z, bP, aa, ab, bQ, ac i
	var ad, bR, bS, bT, bU, bV, bW, bX, aR, bY, f, bZ, b0, ae, aS, b1 i
	var af, aT, n, aU, ag, b2, b3, b4, aV, s, b5, ah, ai, b6, b7, aj i
	var aW, D, aX, ak, aY, al, b8, am, an, b9, ao, ap, ca, cb, cc, cd i
	var ce, cf, t, aZ, E, cg, ch, ci, a0, w, a1, F, cj i
	var ck, cl, cm, cn j
	_, _, _, _, _, _, _ = bw, bR, bU, bW, ca, cd, ch
	a2 = m.G0
	b = a2 - 192
	m.G0 = b
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-48)), 0, 4)))
	aq = l1 + a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 20, 4)))
	G = m.T0[a6].(func(*base.Module, i) i)(m, aq)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if a9 < 0 {
		goto q
	}
	o = G
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = o
	if o == 0 {
		ar = 0
		goto s
	}
	ba = Fn9478(m, o)
	a = m.M
	ar = ba
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = ar
	bb = *I(p.Add(a, u(l1)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	base.MemoryCopy(m, b+36, bd, i(128))
	y = Fn9013(m, 12, 9685386)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if y == 0 {
		goto t
	}
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = as
	*J(p.Add(a, u(y))) = 0
	*I(p.Add(a, v(u(b))+32)) = y
	at = -1
	g = at
	h = as
	x = at
u:
	if u(h) < 1024 {
		goto v
	}
	bg = *I(p.Add(a, u(l1)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 48, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bl = *I(p.Add(a, u(l1)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 56, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+28)) = d
	*I(p.Add(a, v(u(b))+32)) = 0
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 72, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto w
	}
	aR = Fn22707(m, d, b+164, bk, bn, d, br)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aR != 0 {
		a0 = aR
		goto e
	}
	f = Fn9626(m, b+172)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = 0
	aS = Fn64572(m, b0, 65536, ae, ae)
	a = m.M
	if aS == ae {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 1
x:
	b1 = *I(p.Add(a, u(f)))
	af = 0
	aT = Fn64572(m, b1, 2, af, af)
	a = m.M
	if aT == af {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 10977
y:
	n = 57
z:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 1))))
	if aU == 47 {
		goto f
	}
	if aU == 92 {
		goto f
	}
	n = n + -1
	goto z
b:
	return 0
q:
	o = a8
	goto r
e:
	w = *I(p.Add(a, v(u(b))+32))
	a1 = 0
	*I(p.Add(a, v(u(b))+32)) = a1
	if w == a1 {
		goto g
	}
	if w == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if F == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = F
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn9018(m, F, cj-F)
	a = m.M
A:
	Fn9018(m, w, 12)
	a = m.M
g:
	m.G0 = b + 192
	return a0
h:
	a0 = 0
	goto e
B:
	ch = Fn9629(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto h
a:
	cf = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	aZ = 0
	*I(p.Add(a, v(u(b))+32)) = aZ
	if t == aZ {
		goto i
	}
	if t == 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if E == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = E
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9018(m, E, cg-E)
	a = m.M
C:
	Fn9018(m, t, 12)
	a = m.M
i:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto b
t:
	*I(p.Add(a, v(u(b))+32)) = 0
	e = Fn9626(m, b+172)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = 0
	aK = Fn64572(m, bH, 65536, R, R)
	a = m.M
	if aK == R {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 1
D:
	bI = *I(p.Add(a, u(e)))
	T = 0
	aL = Fn64572(m, bI, 2, T, T)
	a = m.M
	if aL == T {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 10975
E:
	l = 57
F:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 1))))
	if aM == 47 {
		goto j
	}
	if aM == 92 {
		goto j
	}
	l = l + -1
	goto F
v:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b+36+i(u(h)>>3)&536870908)), 0, 4)))
	if i(u(bv)>>(uint(h)%32))&1 == 0 {
		goto G
	}
	bw = base.B2i32(g == -1)
	if g == -1 {
		goto H
	}
	av = x + 1
I:
	if g == -1 {
		goto J
	}
	aw = g
K:
	P = aw
	Q = av
k:
	g = P
	h = h + 1
	x = Q
	goto u
w:
	bt = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = au
	if d == au {
		goto l
	}
	if d == 0 {
		goto l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if z == 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = z
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, z, bu-z)
	a = m.M
L:
	Fn9018(m, d, 12)
	a = m.M
l:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
G:
	if g != -1 {
		goto M
	}
	P = -1
	Q = x
	goto k
H:
	av = h
	goto I
J:
	aw = h
	goto K
M:
	c = *I(p.Add(a, v(u(b))+32))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(ax) <= u(A) {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = base.I64_extend_i32_u(x)<<32 | base.I64_extend_i32_u(g)
	aI = A + 8
O:
	*I(p.Add(a, v(u(c))+4)) = aI
	aJ = -1
	P = aJ
	Q = aJ
	goto k
N:
	ay = *I(p.Add(a, u(c)))
	az = (A - ay) >> 3
	H = az + 1
	if u(H) < 536870912 {
		goto P
	}
	Fn22704(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = ax - ay
	aB = aA >> 2
	if u(H) < u(aB) {
		goto Q
	}
	aC = H
R:
	if u(aA) < 2147483640 {
		goto S
	}
	aD = 536870911
T:
	q = Fn22705(m, b+172, aD, az, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = base.I64_extend_i32_u(x)<<32 | base.I64_extend_i32_u(g)
	bA = *I(p.Add(a, v(u(b))+180))
	*I(p.Add(a, v(u(b))+180)) = bA + 8
	bB = *I(p.Add(a, v(u(b))+176))
	bC = *I(p.Add(a, v(u(c))+4))
	aE = *I(p.Add(a, u(c)))
	K = bC - aE
	aF = bB - K
	if K == 0 {
		goto U
	}
	base.MemoryCopy(m, aF, aE, K)
U:
	L = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = aF
	*I(p.Add(a, v(u(b))+176)) = L
	aG = *I(p.Add(a, v(u(b))+180))
	*I(p.Add(a, v(u(c))+4)) = aG
	*I(p.Add(a, v(u(b))+180)) = L
	bD = *I(p.Add(a, v(u(c))+8))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	*I(p.Add(a, v(u(c))+8)) = bE
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = L
	*I(p.Add(a, v(u(b))+184)) = bD
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if aH == N {
		goto V
	}
	*I(p.Add(a, v(u(q))+8)) = N + (aH-N+7)&-8
V:
	O = *I(p.Add(a, u(q)))
	if O == 0 {
		goto W
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Fn9018(m, O, bF-O)
	a = m.M
W:
	aI = aG
	goto O
Q:
	aC = aB
	goto R
S:
	aD = aC
	goto T
j:
	U = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&567489805287424 == 0 {
		r = U
		goto c
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 1))))
	if bJ != 112 {
		r = U
		goto c
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if bK != 108 {
		r = U
		goto c
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 1))))
	if bL == 95 {
		goto X
	}
	aN = 0
Y:
	r = aN
c:
	if r == 0 {
		goto m
	}
	bM = *I(p.Add(a, u(e)))
	V = 0
	W = Fn64572(m, bM, 512, V, V)
	a = m.M
	if W == V {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = r
	bN = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = bN
m:
	bO = *I(p.Add(a, u(e)))
	X = 0
	aO = Fn64572(m, bO, 128, X, X)
	a = m.M
	if aO == X {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 227
Z:
	C = 53
aa:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[4]))), 0, 1))))
	if aP == 47 {
		goto n
	}
	if aP == 92 {
		goto n
	}
	Y = -1
	aQ = C + Y
	if aQ != Y {
		C = aQ
		goto aa
	}
	Z = Y
ab:
	bP = *I(p.Add(a, u(e)))
	aa = 0
	ab = Fn64572(m, bP, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 52 - Z
	*I(p.Add(a, u(ab))) = Z + 507718
ac:
	bQ = *I(p.Add(a, u(e)))
	ac = 0
	ad = Fn64572(m, bQ, 256, ac, ac)
	a = m.M
	if ad == ac {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 26
	*I(p.Add(a, u(ad))) = 239826
ad:
	*I(p.Add(a, u(b))) = o
	bR = Fn9627(m, e, 10975, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto ae
	}
	bW = Fn9629(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
X:
	aN = 305676
	goto Y
ae:
	bT = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = Fn9629(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
n:
	Z = C
	goto ab
f:
	ag = 0
	if j(1)<<(uint(base.I64_extend_i32_u(n+-3))%64)&567489805287424 == 0 {
		s = ag
		goto d
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[2]))), 0, 1))))
	if b2 != 112 {
		s = ag
		goto d
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 1))))
	if b3 != 108 {
		s = ag
		goto d
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[4]))), 0, 1))))
	if b4 == 95 {
		goto af
	}
	aV = 0
ag:
	s = aV
d:
	if s == 0 {
		goto o
	}
	b5 = *I(p.Add(a, u(f)))
	ah = 0
	ai = Fn64572(m, b5, 512, ah, ah)
	a = m.M
	if ai == ah {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = s
	b6 = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = b6
o:
	b7 = *I(p.Add(a, u(f)))
	aj = 0
	aW = Fn64572(m, b7, 128, aj, aj)
	a = m.M
	if aW == aj {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 247
ah:
	D = 53
ai:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[4]))), 0, 1))))
	if aX == 47 {
		goto p
	}
	if aX == 92 {
		goto p
	}
	ak = -1
	aY = D + ak
	if aY != ak {
		D = aY
		goto ai
	}
	al = ak
aj:
	b8 = *I(p.Add(a, u(f)))
	am = 0
	an = Fn64572(m, b8, 64, am, am)
	a = m.M
	if an == am {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = 52 - al
	*I(p.Add(a, u(an))) = al + 507718
ak:
	b9 = *I(p.Add(a, u(f)))
	ao = 0
	ap = Fn64572(m, b9, 256, ao, ao)
	a = m.M
	if ap == ao {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = 26
	*I(p.Add(a, u(ap))) = 239826
al:
	*I(p.Add(a, v(u(b))+16)) = o
	ca = Fn9627(m, f, 10977, b+16)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto am
	}
	goto B
af:
	aV = 305676
	goto ag
am:
	cc = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = Fn9629(m, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
p:
	al = D
	goto aj
}
func Fn23632(m *base.Module, l0 int32) {
	a := m.M
	var be, c, ao, d, e, ap, aq, bf, l, ar, bg, as, at, au, x, f i
	var g, av, y, n, aw, ax, ay, az, z, bh, bi, r, s, aA, bj, h i
	var S, o, bk, bl, aB, bm, bn, bo, bp, aC, bq, br, aD, bs, aE, bt i
	var bu, bv, bw, bx, T, k, U, by, V, t, bz, bA, A, aF, W, w i
	var C, bB, D, aG, aH, aI, bC, X, E, bD, F, bE, G, aJ, aK, Y i
	var aL, Z, aa, bF, q, bG, bH, aM, aN, H, aO, aP, ab, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, ac, ad, ae, af, bT, bU, K, aQ i
	var bV, aR, aS, bW, aT, aU, aV, aW, bX, aX, bY, bZ, b0, b1, L, b2 i
	var b3, N, b4, b5, aY, O, aZ, a0, ag, a1, ah, ai, b6, aj, P, b7 i
	var b8, Q, b9, ca i
	var ak, a2, a3, R, cb, al, am, a4, a5, a6, cc, cd, a7, a8, a9, ba j
	var ce, cf, cg, bb, bc, ch, ci, bd, cj, an j
	_, _ = bg, bB
	be = m.G0
	c = be - 64
	m.G0 = c
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ak | 2199023255552
	ao = 4
	d = i(u(base.I32_wrap_i64(ak))>>(uint(ao)%32)) & 31
	if u(ao) < u(d) {
		goto m
	}
	if i(1)<<(uint(d)%32)&26 != 0 {
		goto b
	}
m:
	if d == 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto b
	}
	if ak&8796093022208 == 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ap == 0 {
		goto b
	}
	a2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = a2
	aq = c + 48
	*I(p.Add(a, v(u(c))+44)) = aq
	bf = *I(p.Add(a, v(u(l0))+8))
	l = c + 36
	*I(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+36)) = a2
	ar = 0
	*I(p.Add(a, v(u(c))+28)) = ar
	bg = base.B2i32(d == 31)
	if d == 31 {
		goto n
	}
	as = c + 32
o:
	if d == 31 {
		goto p
	}
	at = 5
q:
	if d == 31 {
		goto r
	}
	au = c + 28
s:
	x = 0
	f = bf
	g = x
	av = x
	y = x
	n = x
t:
	if u(g) < u(ap) {
		goto u
	}
	a3 = *J(p.Add(a, v(u(l0))+16))
	aw = *I(p.Add(a, v(u(c))+52))
	if aw == 0 {
		an = a3
		goto e
	}
	ax = base.I32_wrap_i64(j(v(a3)>>9)) & 1073741823
	if d == 31 {
		goto v
	}
	ay = 4
w:
	if ax != 0 {
		goto x
	}
	az = ay
y:
	z = az + y
	bh = Fn52206(m, z+41, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = bh + 9
	s = r + z
	R = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = R
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+31)), 0, 1))) = b(aA)
	*J(p.Add(a, base.MemoryEA(m, v(u(s+23)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = R
	bj = *I(p.Add(a, v(u(c))+44))
	h = bj
	S = aA
	o = r
f:
	if h != aq {
		goto z
	}
	bk = *I(p.Add(a, v(u(e))+16))
	if u(bk+-1) <= u(S) {
		goto g
	}
	bl = *I(p.Add(a, v(u(l0))+8))
	cb = *J(p.Add(a, v(u(l0))+16))
	aB = bl + base.I32_wrap_i64(j(v(cb)>>9))&1073741823 - f
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, o, f, aB)
g:
	if d == 31 {
		goto A
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = bm + aw
A:
	bn = *I(p.Add(a, v(u(l0))+28))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 16, 4)))
	Fn23624(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	al = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = al | 2199023255552
	if al&496 == 48 {
		goto h
	}
	if al&8 != 0 {
		goto i
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	if aC == 0 {
		goto i
	}
	Fn9058(m, aC+-9)
	a = m.M
i:
	*I(p.Add(a, v(u(l0))+8)) = r
	bq = *I(p.Add(a, v(u(l0))+28))
	if bq == 0 {
		goto h
	}
	Fn23624(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	am = *J(p.Add(a, v(u(l0))+16))
	if base.I32_wrap_i64(j(v(am)>>9))&1073741823 == z {
		a5 = am
		goto B
	}
	a4 = am&-4947802324481 | base.I64_extend_i32_u(z&1073741823)<<9
	*J(p.Add(a, v(u(l0))+16)) = a4
	a5 = a4
B:
	a6 = 496
	if a5&a6 == a6 {
		goto j
	}
	aD = *I(p.Add(a, v(u(l0))+8))
	if aD == 0 {
		goto j
	}
	bs = *I(p.Add(a, v(u(l0))+28))
	if bs != 0 {
		aX = aD
		goto C
	}
	aE = Fn9012(m, 24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn23631(m, aE, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto D
	}
	*I(p.Add(a, v(u(l0))+28)) = bu
	bX = *I(p.Add(a, v(u(l0))+8))
	aX = bX
C:
	Fn23538(m, l0, aX, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	if d != 31 {
		goto E
	}
	bZ = *I(p.Add(a, v(u(l0))+8))
	Fn23538(m, l0, bZ, bo)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
E:
	ci = *J(p.Add(a, v(u(l0))+16))
	bd = ci & -9
	*J(p.Add(a, v(u(l0))+16)) = bd
	aY = *I(p.Add(a, v(u(c))+32))
	if aY == l {
		an = bd
		goto e
	}
	O = aY
F:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if aZ == 0 {
		goto G
	}
	Fn9058(m, aZ+-9)
	a = m.M
G:
	a0 = *I(p.Add(a, v(u(O))+4))
	if a0 == 0 {
		goto H
	}
	ag = a0
I:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if a1 != 0 {
		ag = a1
		goto I
	}
	aj = ag
J:
	if aj != l {
		O = aj
		goto F
	}
	cj = *J(p.Add(a, v(u(l0))+16))
	an = cj
e:
	*J(p.Add(a, v(u(l0))+16)) = an & -8796093022209
	P = *I(p.Add(a, v(u(c))+36))
	if P == 0 {
		goto K
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn23565(m, b7)
	a = m.M
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn23565(m, b8)
	a = m.M
	Fn9018(m, P, 28)
	a = m.M
K:
	Q = *I(p.Add(a, v(u(c))+48))
	if Q == 0 {
		goto b
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn23566(m, b9)
	a = m.M
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn23566(m, ca)
	a = m.M
	Fn9018(m, Q, 28)
	a = m.M
b:
	m.G0 = c + 64
	return
n:
	as = ar
	goto o
p:
	at = 0
	goto q
r:
	au = 0
	goto s
a:
	b1 = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if L == 0 {
		goto L
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn23565(m, b2)
	a = m.M
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn23565(m, b3)
	a = m.M
	Fn9018(m, L, 28)
	a = m.M
L:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if N == 0 {
		goto M
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn23566(m, b4)
	a = m.M
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Fn23566(m, b5)
	a = m.M
	Fn9018(m, N, 28)
	a = m.M
M:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	return
u:
	q = Fn23633(m, e, g)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ba = a9 & 496
	if ba == 48 {
		goto N
	}
	if a9&8 == 0 {
		goto c
	}
O:
	aT = f
	aU = 0
	aV = y
	aW = g
P:
	f = aT
	g = g + 1
	av = aU
	y = aV
	n = aW
	goto t
v:
	ay = 0
	goto w
x:
	az = ax
	goto y
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	T = *I(p.Add(a, v(u(h))+20))
	k = *I(p.Add(a, v(u(h))+16))
	U = Fn23633(m, e, k)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if T == 0 {
		t = o
		goto Q
	}
	V = bx - T
	if V == 0 {
		goto R
	}
	base.MemoryCopy(m, o, T, V)
R:
	t = o + V
Q:
	cd = *J(p.Add(a, v(u(l0))+16))
	a7 = 496
	if cd&a7 == a7 {
		A = t
		goto S
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(bA)
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 4))) = i(u(bz)>>4) & 31
	A = t + 5
S:
	aF = *I(p.Add(a, v(u(c))+36))
	if aF == 0 {
		goto k
	}
	W = l
	w = aF
T:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bB = base.B2i32(u(C) < u(k))
	if u(C) < u(k) {
		goto U
	}
	D = w
V:
	if u(C) < u(k) {
		goto W
	}
	aG = 0
X:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(w+aG)), 0, 4)))
	if aH != 0 {
		W = D
		w = aH
		goto T
	}
	if D == l {
		goto k
	}
	if u(C) < u(k) {
		goto Y
	}
	aI = w
Z:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	if u(bC) <= u(k) {
		X = D
		goto aa
	}
k:
	X = l
aa:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	if a8&496 == 48 {
		goto ab
	}
	E = base.I32_wrap_i64(j(v(a8)>>9)) & 1073741823
	if E == 0 {
		G = E
		goto d
	}
	bD = *I(p.Add(a, v(u(U))+8))
	base.MemoryCopy(m, A, bD, E)
	G = E
d:
	aJ = A + G
	aK = *I(p.Add(a, v(u(h))+4))
	if aK == 0 {
		goto ac
	}
	Y = aK
ad:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aL != 0 {
		Y = aL
		goto ad
	}
	h = Y
	S = k
	o = aJ
	goto f
D:
	bw = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, aE, 24)
	a = m.M
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
U:
	D = W
	goto V
W:
	aG = 4
	goto X
Y:
	aI = W
	goto Z
ab:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if F == 0 {
		G = F
		goto d
	}
	bE = *I(p.Add(a, v(u(X))+20))
	base.MemoryCopy(m, A, bE, F)
	G = F
	goto d
ac:
	Z = h
ae:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if base.B2i32(Z == bF) == 0 {
		Z = aa
		goto ae
	}
	h = aa
	S = k
	o = aJ
	goto f
c:
	if g != 0 {
		goto af
	}
	H = *I(p.Add(a, v(u(l0))+8))
	if H != 0 {
		goto ag
	}
	aO = as
ah:
	if H != 0 {
		goto ai
	}
	aP = au
aj:
	ad = f
	ae = aO
	af = aP
l:
	bb = *J(p.Add(a, v(u(q))+16))
	if bb&496 == 48 {
		goto ak
	}
	aR = base.I32_wrap_i64(j(v(bb)>>9)) & 1073741823
al:
	*I(p.Add(a, v(u(c))+20)) = ae
	*I(p.Add(a, v(u(c))+16)) = af
	*I(p.Add(a, v(u(c))+12)) = g
	aS = c + 12
	Fn23568(m, c+56, c+44, aS, aS)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aT = ad
	aU = 1
	aV = y + at + aR
	aW = n
	goto P
N:
	bH = *I(p.Add(a, v(u(q))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 4)))
	aN = *I(p.Add(a, v(u(l0))+8))
	if u(aM) <= u(aN) {
		goto c
	}
	ce = *J(p.Add(a, v(u(l0))+16))
	if u(aM) < u(aN+base.I32_wrap_i64(j(v(ce)>>9))&1073741823) {
		goto O
	}
	goto c
af:
	ab = 0
	if (av|base.B2i32(f == ab))&1 == ab {
		goto am
	}
	ad = f
	ae = ab
	af = 0
	goto l
ag:
	aO = H + 4
	goto ah
ai:
	aP = H
	goto aj
am:
	if ba != 48 {
		goto an
	}
	bI = Fn23633(m, e, n)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	bM = Fn23633(m, e, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 16, 8)))
	ac = bL + base.I32_wrap_i64(j(v(cf)>>9))&1073741823 + -4
ao:
	ad = ac
	ae = ac
	af = f
	goto l
an:
	bO = Fn23633(m, e, n)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	bR = Fn23633(m, e, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 16, 8)))
	ac = bQ + base.I32_wrap_i64(j(v(cg)>>9))&1073741823
	goto ao
ak:
	*I(p.Add(a, v(u(c))+24)) = 0
	bT = Fn23494(m, q, c+24)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bc = *J(p.Add(a, v(u(q))+16))
	K = *I(p.Add(a, v(u(c))+24))
	if base.I32_wrap_i64(j(v(bc)>>9))&1073741823 == K {
		goto ap
	}
	*J(p.Add(a, v(u(q))+16)) = base.I64_extend_i32_u(K&1073741823)<<9 | bc&-4947802324481
ap:
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = bT
	*I(p.Add(a, v(u(c))+12)) = g
	aQ = c + 12
	Fn23567(m, c+56, c+32, aQ, aQ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aR = K
	goto al
H:
	ah = O
aq:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if ah != b6 {
		ah = ai
		goto aq
	}
	aj = ai
	goto J
}
func Fn23639(m *base.Module, l0 int32) {
	a := m.M
	var be, c, ao, d, e, ap, aq, bf, l, ar, bg, as, at, au, x, f i
	var g, av, y, n, aw, ax, ay, az, z, bh, bi, r, s, aA, bj, h i
	var S, o, bk, bl, aB, bm, bn, bo, bp, aC, bq, br, aD, bs, aE, bt i
	var bu, bv, bw, bx, T, k, U, by, V, t, bz, bA, A, aF, W, w i
	var C, bB, D, aG, aH, aI, bC, X, E, bD, F, bE, G, aJ, aK, Y i
	var aL, Z, aa, bF, q, bG, bH, aM, aN, H, aO, aP, ab, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, ac, ad, ae, af, bT, bU, K, aQ i
	var bV, aR, aS, bW, aT, aU, aV, aW, bX, aX, bY, bZ, b0, b1, L, b2 i
	var b3, N, b4, b5, aY, O, aZ, a0, ag, a1, ah, ai, b6, aj, P, b7 i
	var b8, Q, b9, ca i
	var ak, a2, a3, R, cb, al, am, a4, a5, a6, cc, cd, a7, a8, a9, ba j
	var ce, cf, cg, bb, bc, ch, ci, bd, cj, an j
	_, _ = bg, bB
	be = m.G0
	c = be - 64
	m.G0 = c
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ak | 2199023255552
	ao = 4
	d = i(u(base.I32_wrap_i64(ak))>>(uint(ao)%32)) & 31
	if u(ao) < u(d) {
		goto m
	}
	if i(1)<<(uint(d)%32)&26 != 0 {
		goto b
	}
m:
	if d == 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto b
	}
	if ak&8796093022208 == 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ap == 0 {
		goto b
	}
	a2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = a2
	aq = c + 48
	*I(p.Add(a, v(u(c))+44)) = aq
	bf = *I(p.Add(a, v(u(l0))+8))
	l = c + 36
	*I(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+36)) = a2
	ar = 0
	*I(p.Add(a, v(u(c))+28)) = ar
	bg = base.B2i32(d == 31)
	if d == 31 {
		goto n
	}
	as = c + 32
o:
	if d == 31 {
		goto p
	}
	at = 5
q:
	if d == 31 {
		goto r
	}
	au = c + 28
s:
	x = 0
	f = bf
	g = x
	av = x
	y = x
	n = x
t:
	if u(g) < u(ap) {
		goto u
	}
	a3 = *J(p.Add(a, v(u(l0))+16))
	aw = *I(p.Add(a, v(u(c))+52))
	if aw == 0 {
		an = a3
		goto e
	}
	ax = base.I32_wrap_i64(j(v(a3)>>9)) & 1073741823
	if d == 31 {
		goto v
	}
	ay = 4
w:
	if ax != 0 {
		goto x
	}
	az = ay
y:
	z = az + y
	bh = Fn52206(m, z+41, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = bh + 9
	s = r + z
	R = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = R
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+31)), 0, 1))) = b(aA)
	*J(p.Add(a, base.MemoryEA(m, v(u(s+23)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = R
	bj = *I(p.Add(a, v(u(c))+44))
	h = bj
	S = aA
	o = r
f:
	if h != aq {
		goto z
	}
	bk = *I(p.Add(a, v(u(e))+16))
	if u(bk+-1) <= u(S) {
		goto g
	}
	bl = *I(p.Add(a, v(u(l0))+8))
	cb = *J(p.Add(a, v(u(l0))+16))
	aB = bl + base.I32_wrap_i64(j(v(cb)>>9))&1073741823 - f
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, o, f, aB)
g:
	if d == 31 {
		goto A
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = bm + aw
A:
	bn = *I(p.Add(a, v(u(l0))+28))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 16, 4)))
	Fn23627(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	al = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = al | 2199023255552
	if al&496 == 48 {
		goto h
	}
	if al&8 != 0 {
		goto i
	}
	aC = *I(p.Add(a, v(u(l0))+8))
	if aC == 0 {
		goto i
	}
	Fn9058(m, aC+-9)
	a = m.M
i:
	*I(p.Add(a, v(u(l0))+8)) = r
	bq = *I(p.Add(a, v(u(l0))+28))
	if bq == 0 {
		goto h
	}
	Fn23627(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	am = *J(p.Add(a, v(u(l0))+16))
	if base.I32_wrap_i64(j(v(am)>>9))&1073741823 == z {
		a5 = am
		goto B
	}
	a4 = am&-4947802324481 | base.I64_extend_i32_u(z&1073741823)<<9
	*J(p.Add(a, v(u(l0))+16)) = a4
	a5 = a4
B:
	a6 = 496
	if a5&a6 == a6 {
		goto j
	}
	aD = *I(p.Add(a, v(u(l0))+8))
	if aD == 0 {
		goto j
	}
	bs = *I(p.Add(a, v(u(l0))+28))
	if bs != 0 {
		aX = aD
		goto C
	}
	aE = Fn9012(m, 24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn23638(m, aE, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto D
	}
	*I(p.Add(a, v(u(l0))+28)) = bu
	bX = *I(p.Add(a, v(u(l0))+8))
	aX = bX
C:
	Fn23538(m, l0, aX, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
j:
	if d != 31 {
		goto E
	}
	bZ = *I(p.Add(a, v(u(l0))+8))
	Fn23538(m, l0, bZ, bo)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
E:
	ci = *J(p.Add(a, v(u(l0))+16))
	bd = ci & -9
	*J(p.Add(a, v(u(l0))+16)) = bd
	aY = *I(p.Add(a, v(u(c))+32))
	if aY == l {
		an = bd
		goto e
	}
	O = aY
F:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if aZ == 0 {
		goto G
	}
	Fn9058(m, aZ+-9)
	a = m.M
G:
	a0 = *I(p.Add(a, v(u(O))+4))
	if a0 == 0 {
		goto H
	}
	ag = a0
I:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if a1 != 0 {
		ag = a1
		goto I
	}
	aj = ag
J:
	if aj != l {
		O = aj
		goto F
	}
	cj = *J(p.Add(a, v(u(l0))+16))
	an = cj
e:
	*J(p.Add(a, v(u(l0))+16)) = an & -8796093022209
	P = *I(p.Add(a, v(u(c))+36))
	if P == 0 {
		goto K
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn23565(m, b7)
	a = m.M
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn23565(m, b8)
	a = m.M
	Fn9018(m, P, 28)
	a = m.M
K:
	Q = *I(p.Add(a, v(u(c))+48))
	if Q == 0 {
		goto b
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn23566(m, b9)
	a = m.M
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn23566(m, ca)
	a = m.M
	Fn9018(m, Q, 28)
	a = m.M
b:
	m.G0 = c + 64
	return
n:
	as = ar
	goto o
p:
	at = 0
	goto q
r:
	au = 0
	goto s
a:
	b1 = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if L == 0 {
		goto L
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn23565(m, b2)
	a = m.M
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn23565(m, b3)
	a = m.M
	Fn9018(m, L, 28)
	a = m.M
L:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if N == 0 {
		goto M
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn23566(m, b4)
	a = m.M
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Fn23566(m, b5)
	a = m.M
	Fn9018(m, N, 28)
	a = m.M
M:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	return
u:
	q = Fn23622(m, e, g)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	ba = a9 & 496
	if ba == 48 {
		goto N
	}
	if a9&8 == 0 {
		goto c
	}
O:
	aT = f
	aU = 0
	aV = y
	aW = g
P:
	f = aT
	g = g + 1
	av = aU
	y = aV
	n = aW
	goto t
v:
	ay = 0
	goto w
x:
	az = ax
	goto y
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	T = *I(p.Add(a, v(u(h))+20))
	k = *I(p.Add(a, v(u(h))+16))
	U = Fn23622(m, e, k)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if T == 0 {
		t = o
		goto Q
	}
	V = bx - T
	if V == 0 {
		goto R
	}
	base.MemoryCopy(m, o, T, V)
R:
	t = o + V
Q:
	cd = *J(p.Add(a, v(u(l0))+16))
	a7 = 496
	if cd&a7 == a7 {
		A = t
		goto S
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(bA)
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 4))) = i(u(bz)>>4) & 31
	A = t + 5
S:
	aF = *I(p.Add(a, v(u(c))+36))
	if aF == 0 {
		goto k
	}
	W = l
	w = aF
T:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bB = base.B2i32(u(C) < u(k))
	if u(C) < u(k) {
		goto U
	}
	D = w
V:
	if u(C) < u(k) {
		goto W
	}
	aG = 0
X:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(w+aG)), 0, 4)))
	if aH != 0 {
		W = D
		w = aH
		goto T
	}
	if D == l {
		goto k
	}
	if u(C) < u(k) {
		goto Y
	}
	aI = w
Z:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	if u(bC) <= u(k) {
		X = D
		goto aa
	}
k:
	X = l
aa:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	if a8&496 == 48 {
		goto ab
	}
	E = base.I32_wrap_i64(j(v(a8)>>9)) & 1073741823
	if E == 0 {
		G = E
		goto d
	}
	bD = *I(p.Add(a, v(u(U))+8))
	base.MemoryCopy(m, A, bD, E)
	G = E
d:
	aJ = A + G
	aK = *I(p.Add(a, v(u(h))+4))
	if aK == 0 {
		goto ac
	}
	Y = aK
ad:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aL != 0 {
		Y = aL
		goto ad
	}
	h = Y
	S = k
	o = aJ
	goto f
D:
	bw = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, aE, 24)
	a = m.M
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
U:
	D = W
	goto V
W:
	aG = 4
	goto X
Y:
	aI = W
	goto Z
ab:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if F == 0 {
		G = F
		goto d
	}
	bE = *I(p.Add(a, v(u(X))+20))
	base.MemoryCopy(m, A, bE, F)
	G = F
	goto d
ac:
	Z = h
ae:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if base.B2i32(Z == bF) == 0 {
		Z = aa
		goto ae
	}
	h = aa
	S = k
	o = aJ
	goto f
c:
	if g != 0 {
		goto af
	}
	H = *I(p.Add(a, v(u(l0))+8))
	if H != 0 {
		goto ag
	}
	aO = as
ah:
	if H != 0 {
		goto ai
	}
	aP = au
aj:
	ad = f
	ae = aO
	af = aP
l:
	bb = *J(p.Add(a, v(u(q))+16))
	if bb&496 == 48 {
		goto ak
	}
	aR = base.I32_wrap_i64(j(v(bb)>>9)) & 1073741823
al:
	*I(p.Add(a, v(u(c))+20)) = ae
	*I(p.Add(a, v(u(c))+16)) = af
	*I(p.Add(a, v(u(c))+12)) = g
	aS = c + 12
	Fn23568(m, c+56, c+44, aS, aS)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aT = ad
	aU = 1
	aV = y + at + aR
	aW = n
	goto P
N:
	bH = *I(p.Add(a, v(u(q))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 4)))
	aN = *I(p.Add(a, v(u(l0))+8))
	if u(aM) <= u(aN) {
		goto c
	}
	ce = *J(p.Add(a, v(u(l0))+16))
	if u(aM) < u(aN+base.I32_wrap_i64(j(v(ce)>>9))&1073741823) {
		goto O
	}
	goto c
af:
	ab = 0
	if (av|base.B2i32(f == ab))&1 == ab {
		goto am
	}
	ad = f
	ae = ab
	af = 0
	goto l
ag:
	aO = H + 4
	goto ah
ai:
	aP = H
	goto aj
am:
	if ba != 48 {
		goto an
	}
	bI = Fn23622(m, e, n)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	bM = Fn23622(m, e, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 16, 8)))
	ac = bL + base.I32_wrap_i64(j(v(cf)>>9))&1073741823 + -4
ao:
	ad = ac
	ae = ac
	af = f
	goto l
an:
	bO = Fn23622(m, e, n)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	bR = Fn23622(m, e, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 16, 8)))
	ac = bQ + base.I32_wrap_i64(j(v(cg)>>9))&1073741823
	goto ao
ak:
	*I(p.Add(a, v(u(c))+24)) = 0
	bT = Fn23494(m, q, c+24)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bc = *J(p.Add(a, v(u(q))+16))
	K = *I(p.Add(a, v(u(c))+24))
	if base.I32_wrap_i64(j(v(bc)>>9))&1073741823 == K {
		goto ap
	}
	*J(p.Add(a, v(u(q))+16)) = base.I64_extend_i32_u(K&1073741823)<<9 | bc&-4947802324481
ap:
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = bT
	*I(p.Add(a, v(u(c))+12)) = g
	aQ = c + 12
	Fn23567(m, c+56, c+32, aQ, aQ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aR = K
	goto al
H:
	ah = O
aq:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if ah != b6 {
		ah = ai
		goto aq
	}
	aj = ai
	goto J
}
func Fn24049(m *base.Module, l0 int32) int32 {
	a := m.M
	var aY, c, n, aZ, au, a0, av, w, aw, a1, a2, a3, d, a4, a5, x i
	var ax, a6, y, ay, a7, z, az, o, aA, A, aB, aC, a8, e, a9, ba i
	var C, aD, bb, D, aE, bc, E, aF, q, aG, F, aH, G, bd, H, K i
	var be, L, N, bf, bg, bh, bi, bj, O, bk, P, Q, bl, R, S, bm i
	var bn, bo, bp, bq, f, br, bs, T, aI, bt, U, aJ, bu, V, aK, r i
	var aL, W, aM, X, bv, Y, Z, bw, aa, ab, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, g, bM, bN, ac, aN, bO, ad i
	var aO, bP, ae, aP, s, aQ, af, aR, ag, bQ, ah, ai, bR, aj, ak, bS i
	var bT, bU, bV, bW, aS, bX, bY, bZ, b0, b1, h, b2, b3, al, aT, b4 i
	var am, aU, b5, an, aV, t, aW, ao, aX, ap, b6, aq, ar, b7, as, at i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, l i
	var cj, ck, cl, cm, cn j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bf, bi, bm, bp, bx, bA, bC, bI, bS, bV, bY, b0, b8, cb, cd, cf
	_ = ch
	aY = m.G0
	c = aY - 544
	m.G0 = c
	n = Fn52201(m, l0, 512)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if au == 0 {
		goto c
	}
	a0 = *I(p.Add(a, u(n)))
	av = au
	w = a0
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if a1 == 46 {
		goto d
	}
	a2 = Fn9471(m, aw, 444391)
	a = m.M
	if a2 == 0 {
		goto d
	}
	Fn52200(m, n)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = Fn9626(m, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = 0
	ax = Fn64572(m, a5, 65536, x, x)
	a = m.M
	if ax == x {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 1
m:
	a6 = *I(p.Add(a, u(d)))
	y = 0
	ay = Fn64572(m, a6, 2, y, y)
	a = m.M
	if ay == y {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 10457
n:
	a7 = *I(p.Add(a, u(d)))
	z = 0
	az = Fn64572(m, a7, 128, z, z)
	a = m.M
	if az == z {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 253
o:
	o = 34
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[5]))), 0, 1))))
	if aA == 47 {
		goto e
	}
	if aA == 92 {
		goto e
	}
	A = -1
	aB = o + A
	if aB != A {
		o = aB
		goto p
	}
	G = A
q:
	bd = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, bd, 64, H, H)
	a = m.M
	if K == H {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 33 - G
	*I(p.Add(a, u(K))) = G + 513912
r:
	be = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, be, 256, L, L)
	a = m.M
	if N == L {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 32
	*I(p.Add(a, u(N))) = 15544
s:
	bf = Fn9627(m, d, 10457, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto t
	}
	ch = Fn9629(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = 1
b:
	m.G0 = c + 544
	return l
u:
	bI = Fn9629(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn52070(m, c+32, 413401, l0, 9359917, 68)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto v
	}
	g = Fn9626(m, c+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = 0
	aN = Fn64572(m, bN, 65536, ac, ac)
	a = m.M
	if aN == ac {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 1
w:
	bO = *I(p.Add(a, u(g)))
	ad = 0
	aO = Fn64572(m, bO, 2, ad, ad)
	a = m.M
	if aO == ad {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 10459
x:
	bP = *I(p.Add(a, u(g)))
	ae = 0
	aP = Fn64572(m, bP, 128, ae, ae)
	a = m.M
	if aP == ae {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 262
y:
	s = 34
z:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[5]))), 0, 1))))
	if aQ == 47 {
		goto f
	}
	if aQ == 92 {
		goto f
	}
	af = -1
	aR = s + af
	if aR != af {
		s = aR
		goto z
	}
	ag = af
A:
	bQ = *I(p.Add(a, u(g)))
	ah = 0
	ai = Fn64572(m, bQ, 64, ah, ah)
	a = m.M
	if ai == ah {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 33 - ag
	*I(p.Add(a, u(ai))) = ag + 513912
B:
	bR = *I(p.Add(a, u(g)))
	aj = 0
	ak = Fn64572(m, bR, 256, aj, aj)
	a = m.M
	if ak == aj {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 32
	*I(p.Add(a, u(ak))) = 15544
C:
	bS = Fn9627(m, g, 10459, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto D
	}
	cf = Fn9629(m, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	l = 1
	goto b
k:
	f = Fn9626(m, c+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = 0
	aI = Fn64572(m, bs, 65536, T, T)
	a = m.M
	if aI == T {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 3
E:
	bt = *I(p.Add(a, u(f)))
	U = 0
	aJ = Fn64572(m, bt, 2, U, U)
	a = m.M
	if aJ == U {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 10461
F:
	bu = *I(p.Add(a, u(f)))
	V = 0
	aK = Fn64572(m, bu, 128, V, V)
	a = m.M
	if aK == V {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 284
G:
	r = 34
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[5]))), 0, 1))))
	if aL == 47 {
		goto g
	}
	if aL == 92 {
		goto g
	}
	W = -1
	aM = r + W
	if aM != W {
		r = aM
		goto H
	}
	X = W
I:
	bv = *I(p.Add(a, u(f)))
	Y = 0
	Z = Fn64572(m, bv, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 33 - X
	*I(p.Add(a, u(Z))) = X + 513912
J:
	bw = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, bw, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 32
	*I(p.Add(a, u(ab))) = 15544
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	bx = Fn9627(m, f, 10461, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto L
	}
	bC = Fn9629(m, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn52211(m, l0, 488, 16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		l = 1
		goto b
	}
	bG = 0
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17903321, 1))) = b(bH)
	l = bG
	goto b
a:
	return 0
h:
	bk = *I(p.Add(a, u(e)))
	P = 0
	Q = Fn64572(m, bk, 64, P, P)
	a = m.M
	if Q == P {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 33 - O
	*I(p.Add(a, u(Q))) = O + 513912
M:
	bl = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, bl, 256, R, R)
	a = m.M
	if S == R {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 32
	*I(p.Add(a, u(S))) = 15544
N:
	bm = Fn9627(m, e, 10458, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto O
	}
	goto u
i:
	O = q
	goto h
e:
	G = o
	goto q
c:
	Fn52200(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = Fn9626(m, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = 0
	aD = Fn64572(m, ba, 65536, C, C)
	a = m.M
	if aD == C {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 3
P:
	bb = *I(p.Add(a, u(e)))
	D = 0
	aE = Fn64572(m, bb, 2, D, D)
	a = m.M
	if aE == D {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 10458
Q:
	bc = *I(p.Add(a, u(e)))
	E = 0
	aF = Fn64572(m, bc, 128, E, E)
	a = m.M
	if aF == E {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 257
R:
	q = 34
S:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[5]))), 0, 1))))
	if aG == 47 {
		goto i
	}
	if aG == 92 {
		goto i
	}
	F = -1
	aH = q + F
	if aH != F {
		q = aH
		goto S
	}
	O = F
	goto h
d:
	aC = av + -1
	if aC != 0 {
		av = aC
		w = w + 8
		goto l
	}
	goto c
t:
	bh = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn9629(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
O:
	bo = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn9629(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
g:
	X = r
	goto I
L:
	bz = i(m.ExcTag)
	cl = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
v:
	aS = Fn52174(m, c+32, 384, 268451840, 16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aS == -1 {
		goto T
	}
	bY = Fn52215(m, aS, 16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn52175(m, c+32, 16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	l = 0
	goto b
f:
	ag = s
	goto A
D:
	bU = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn9629(m, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
T:
	h = Fn9626(m, c+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	al = 0
	aT = Fn64572(m, b3, 65536, al, al)
	a = m.M
	if aT == al {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 1
U:
	b4 = *I(p.Add(a, u(h)))
	am = 0
	aU = Fn64572(m, b4, 2, am, am)
	a = m.M
	if aU == am {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = 10460
V:
	b5 = *I(p.Add(a, u(h)))
	an = 0
	aV = Fn64572(m, b5, 128, an, an)
	a = m.M
	if aV == an {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 276
W:
	t = 34
X:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[5]))), 0, 1))))
	if aW == 47 {
		goto j
	}
	if aW == 92 {
		goto j
	}
	ao = -1
	aX = t + ao
	if aX != ao {
		t = aX
		goto X
	}
	ap = ao
Y:
	b6 = *I(p.Add(a, u(h)))
	aq = 0
	ar = Fn64572(m, b6, 64, aq, aq)
	a = m.M
	if ar == aq {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = 33 - ap
	*I(p.Add(a, u(ar))) = ap + 513912
Z:
	b7 = *I(p.Add(a, u(h)))
	as = 0
	at = Fn64572(m, b7, 256, as, as)
	a = m.M
	if at == as {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = 32
	*I(p.Add(a, u(at))) = 15544
aa:
	b8 = Fn9627(m, h, 10460, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto ab
	}
	cd = Fn9629(m, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	l = 1
	goto b
j:
	ap = t
	goto Y
ab:
	ca = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = Fn9629(m, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
}
func Fn24791(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c, n, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, z, A, o i
	var Y, C, aZ, Z, a0, aa, ab, ac, a1, ad, a2, a3, a4, ae, a5, a6 i
	var a7, a8, a9, D, E, q, af, F, ba, ag, bb, ah, ai, bc, bd, aj i
	var ak, be, bf, bg, bh, al, bi, bj, G, K, r, am, L, bk, an, bl i
	var ao, ap, bm, N, bn, aq, ar, s, as, bo, t, at, au, bp, av, bq i
	var br, bs, bt, aw, bu, d, bv, g, bw, bx, ax, by, bz, O, P, w i
	var ay, Q, bA, az, bB, aA, aB, bC, bD, aC, aD, bE, bF, bG, f, bH i
	var aE, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aF, bV i
	var bW, aG, bX, bY, R, T, x, aH, U, bZ, aI, b0, aJ, aK, b1, b2 i
	var aL, b3, b4, b5, b6, b7, b8, b9, ca, V, cb, cc, cd, l, ce, y i
	var cf, aM, cg, aN, ch, ci, cj, ck, cl, e i
	var cm, W, cn, aO, co, cp j
	_, _, _, _ = bo, cb, cf, cj
	aP = m.G0
	c = aP - 912
	m.G0 = c
	base.MemoryFill(m, c+256, i(0), i(656))
	n = Fn22698(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	aT = m.T0[aS].(func(*base.Module, i, j, i) i)(m, 0, l1, c+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto l
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8)))
	if l1 == cm {
		goto m
	}
l:
	if l3 == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = l1
	Fn52178(m, 3660, 0, c+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 912
	return e
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 900, 1))))
	if a2 != 1 {
		goto o
	}
	if ad != 1 {
		goto c
	}
p:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 1))))
	if bf != 0 {
		goto d
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if bg == 0 {
		goto d
	}
	bh = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bh+384)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 1756, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 52, 4)))
	G = 3659
	K = 0
	r = -40
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[6]))), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 4)))
	if G < L {
		goto e
	}
	if am+L <= G {
		goto e
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	an = 2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+(G-L)<<(uint(an)%32)+K<<(uint(an)%32))), 0, 4)))
	ap = bl
r:
	*I(p.Add(a, v(u(c))+132)) = 370201
	*I(p.Add(a, v(u(c))+128)) = 12181
	Fn25222(m, al, 1, 3659, ap, c+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
d:
	N = l2 + 48
	Fn8039(m, N)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aq == 0 {
		goto f
	}
	ar = l2 + 40
	s = aq
	as = ar
s:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	bo = base.B2i32(v(W) < v(l1))
	if v(W) < v(l1) {
		goto t
	}
	t = s
u:
	if v(W) < v(l1) {
		goto v
	}
	at = 0
w:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s+at)), 0, 4)))
	if au != 0 {
		s = au
		as = t
		goto s
	}
	if t == ar {
		goto f
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if v(cn) <= v(l1) {
		goto x
	}
f:
	Fn8040(m, N)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+252)) = 0
	av = c + 644
	bq = Fn22711(m, n, l0, av, 2, c+252, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto y
	}
	if l3 == 0 {
		goto z
	}
	bs = *I(p.Add(a, u(l2)))
	bt = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1239338
	*J(p.Add(a, v(u(c))+8)) = l1
	if bt < 0 {
		goto A
	}
	aw = l2
B:
	*I(p.Add(a, u(c))) = aw
	Fn52178(m, 3661, 0, c)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		e = 1
		goto b
	}
a:
	return 0
n:
	aW = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aW+384)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 1756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 52, 4)))
	z = 3660
	A = 0
	o = -40
C:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[6]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[7]))), 0, 4)))
	if z < C {
		goto g
	}
	if Y+C <= z {
		goto g
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	Z = 2
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+(z-C)<<(uint(Z)%32)+A<<(uint(Z)%32))), 0, 4)))
	ab = a0
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = l1
	ac = 1
	Fn25222(m, X, ac, 3660, ab, c+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = ac
	goto b
E:
	ab = 433701
	goto D
g:
	aa = o + 4
	if aa != 0 {
		A = Y + A
		o = aa
		goto C
	}
	goto E
c:
	if l3 == 0 {
		goto F
	}
	a3 = *I(p.Add(a, u(l2)))
	a4 = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = 1242210
	*J(p.Add(a, v(u(c))+152)) = l1
	if a4 < 0 {
		goto G
	}
	ae = l2
H:
	*I(p.Add(a, v(u(c))+144)) = ae
	Fn52178(m, 3661, 0, c+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = 1
	goto b
o:
	if ad == 2 {
		goto p
	}
	goto c
F:
	a6 = m.G1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+384)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 52, 4)))
	D = 3661
	E = 0
	q = -40
I:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[6]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[7]))), 0, 4)))
	if D < F {
		goto h
	}
	if af+F <= D {
		goto h
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	ag = 2
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+(D-F)<<(uint(ag)%32)+E<<(uint(ag)%32))), 0, 4)))
	ai = bb
J:
	bc = *I(p.Add(a, u(l2)))
	bd = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = 336105
	*J(p.Add(a, v(u(c))+184)) = l1
	if bd < 0 {
		goto K
	}
	aj = l2
L:
	*I(p.Add(a, v(u(c))+176)) = aj
	ak = 1
	Fn25222(m, a7, ak, 3661, ai, c+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = ak
	goto b
G:
	ae = a3
	goto H
M:
	ai = 433701
	goto J
h:
	ah = q + 4
	if ah != 0 {
		E = af + E
		q = ah
		goto I
	}
	goto M
K:
	aj = bc
	goto L
N:
	ap = 433701
	goto r
e:
	ao = r + 4
	if ao != 0 {
		K = am + K
		r = ao
		goto q
	}
	goto N
O:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bO {
		goto P
	}
	bP = *I(p.Add(a, u(f)))
	bQ = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
P:
	cp = *J(p.Add(a, v(u(c))+272))
	bR = Fn22739(m, l2+20, cp)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto Q
	}
	if l3 == 0 {
		goto R
	}
	bT = *I(p.Add(a, u(l2)))
	bU = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = 1151445
	*J(p.Add(a, v(u(c))+72)) = l1
	if bU < 0 {
		goto S
	}
	aF = l2
T:
	*I(p.Add(a, v(u(c))+64)) = aF
	Fn52178(m, 3661, 0, c+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
U:
	b4 = *I(p.Add(a, v(u(c))+252))
	Fn15025(m, l0+776, 2, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = 1
	goto b
x:
	Fn8040(m, N)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = 0
	goto b
t:
	t = as
	goto u
v:
	at = 4
	goto w
y:
	bF = Fn22698(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto i
	}
	f = Fn9646(m, c+240, av)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto i
	}
	aE = Fn22723(m, bF, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto V
	}
	goto O
z:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if bv != 3 {
		goto W
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = g
	*I(p.Add(a, v(u(d))+588)) = g
	*B(p.Add(a, v(u(d))+76)) = b(g)
	*H(p.Add(a, v(u(d))+68)) = h(g)
	aO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = aO
	*I(p.Add(a, v(u(d))+72)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = g
W:
	bw = 0
	*B(p.Add(a, v(u(l0))+v(k[8]))) = b(bw)
	bx = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bx+384)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 1756, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 52, 4)))
	O = 3661
	P = 0
	w = -40
X:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[6]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[7]))), 0, 4)))
	if O < Q {
		goto j
	}
	if ay+Q <= O {
		goto j
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	az = 2
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+(O-Q)<<(uint(az)%32)+P<<(uint(az)%32))), 0, 4)))
	aB = bB
Y:
	bC = *I(p.Add(a, u(l2)))
	bD = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 1239310
	*J(p.Add(a, v(u(c))+40)) = l1
	if bD < 0 {
		goto Z
	}
	aC = l2
aa:
	*I(p.Add(a, v(u(c))+32)) = aC
	aD = 1
	Fn25222(m, ax, aD, 3661, aB, c+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = aD
	goto b
A:
	aw = bs
	goto B
ab:
	aB = 433701
	goto Y
j:
	aA = w + 4
	if aA != 0 {
		P = ay + P
		w = aA
		goto X
	}
	goto ab
Z:
	aC = bC
	goto aa
V:
	bJ = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bK {
		goto ac
	}
	bL = *I(p.Add(a, u(f)))
	bM = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
Q:
	b6 = i(*B(p.Add(a, v(u(c))+900)))
	if b6 != 0 {
		goto ad
	}
	b7 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = b7
	*I(p.Add(a, v(u(c))+240)) = 10213128
	b8 = 0
	*B(p.Add(a, v(u(c))+248)) = b(b8)
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20564(m, c+236, b9, c+240)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+236))
	if V != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(V)), 1080, 4))) = l2
		cb = Fn9550(m, V+3128)
		a = m.M
	}
ad:
	if aE == 0 {
		goto ae
	}
	Fn22700(m, aE, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ae:
	Fn22701(m, l2, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	l = 0
	ce = *I(p.Add(a, u(l2)))
	y = i(*S(p.Add(a, v(u(l2))+11)))
	cf = base.B2i32(y < l)
	if y < l {
		goto af
	}
	aM = l2
ag:
	cg = *I(p.Add(a, v(u(l2))+4))
	if y < l {
		goto ah
	}
	aN = y
ai:
	ch = *I(p.Add(a, v(u(n))+4))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	cj = m.T0[ci].(func(*base.Module, i, j, i, i, i) i)(m, l, l1, aM, aN, 0)
	a = m.M
	ck = *I(p.Add(a, v(u(c))+252))
	Fn15025(m, l0+776, 2, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = l
	goto b
R:
	bW = m.G1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bW+384)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 1756, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 52, 4)))
	R = 3661
	T = 0
	x = -40
aj:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[6]))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[7]))), 0, 4)))
	if R < U {
		goto k
	}
	if aH+U <= R {
		goto k
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	aI = 2
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+(R-U)<<(uint(aI)%32)+T<<(uint(aI)%32))), 0, 4)))
	aK = b0
ak:
	b1 = *I(p.Add(a, u(l2)))
	b2 = i(*S(p.Add(a, v(u(l2))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = 1151445
	*J(p.Add(a, v(u(c))+104)) = l1
	if b2 < 0 {
		goto al
	}
	aL = l2
am:
	*I(p.Add(a, v(u(c))+96)) = aL
	Fn25222(m, aG, 1, 3661, aK, c+96)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto U
S:
	aF = bT
	goto T
an:
	aK = 433701
	goto ak
k:
	aJ = x + 4
	if aJ != 0 {
		T = aH + T
		x = aJ
		goto aj
	}
	goto an
al:
	aL = b1
	goto am
af:
	aM = ce
	goto ag
ah:
	aN = cg
	goto ai
}
func Fn26338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var n u
	a := m.M
	var af, a8, c, ag, a9, ba, bb, ah, t, bc, ai, K, aj, L, bd, be i
	var bf, bg, N, bh, ak, bi, al, bj, g, bk, am, an, bl, bm, ao, bn i
	var bo, bp, bq, br, ap, aq, bs, ar, bt, bu, bv, O, as, bw, w, C i
	var P, at, au, av, aw, ax, bx, Q, by, bz, bA, bB, bC, ay, x, bD i
	var az, R, aA, T, bE, bF, bG, aB, bH, bI, bJ, aC, bK, y, bL, D i
	var bM, V, bN, aD, W, aE, h, bO, aF, bP, bQ, bR, bS, bT, bU, bV i
	var X, bW, bX, bY, d, q, aG, aH, aI, bZ, aJ, o, e, aK, aL, b0 i
	var b1, b2, aM, Y, E, b3, F, b4, aN, b5, aO, f, b6, b7, b8, b9 i
	var ca, cb, l, cc, cd, ce, cf, cg, ch, ci, cj, aP, z, ck, aQ, Z i
	var aR, aa, cl, cm, cn, co, cp, cq, cr, aS, G, cs, ct, aT, H, cu i
	var cv, aU, cw, cx, cy, aV, cz, cA, aW, A, cB, aX, ab, aY, ac, cC i
	var cD, cE, aZ, a0, cF, a1, ad, a2, r, a3, a4, cG, a5, ae, a6, a7 i
	var s, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bb, be, bz, bC, bF, bM, bQ, bU, b4, b6, cj, cm, cA, cD
	af = 0
	a8 = m.G0
	c = a8 - 944
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+888)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+880)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(c+920)), 0, 1))) = b(af)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 864, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 912, 8))) = s
	*J(p.Add(a, v(u(c))+904)) = 2199023256064
	ag = 18399584
	*I(p.Add(a, v(u(c))+900)) = ag
	*I(p.Add(a, v(u(c))+896)) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 928, 4))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 8))) = s
	*I(p.Add(a, v(u(c))+924)) = 4192
	a9 = Fn26317(m, l1, -1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto l
	}
	bb = Fn9550(m, 17906692)
	a = m.M
	ah = 17820816
m:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	ai = 0
	K = t & 2147483647
	if K == 1 {
		goto n
	}
	aj = t + -1
o:
	if K == 2147483647 {
		goto p
	}
	L = aj
q:
	bd = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), base.Ui32(t), base.Ui32(L)))
	if t != bd {
		goto m
	}
	if L != 0 {
		goto e
	}
	if bc != 0 {
		goto r
	}
	if -1 < t {
		goto e
	}
r:
	be = Fn9368(m, ah, K)
	a = m.M
e:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = bf
	Fn26366(m, l5, 1125, c+64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = 1
b:
	a3 = *I(p.Add(a, v(u(c))+892))
	if a3 == 0 {
		goto s
	}
	a4 = 0
	*I(p.Add(a, v(u(c))+892)) = a4
	cG = *I(p.Add(a, v(u(c))+908))
	*I(p.Add(a, v(u(c))+904)) = cG
	*I(p.Add(a, v(u(c))+916)) = a4
	a5 = 18399584
	*I(p.Add(a, v(u(c))+900)) = a5
	*I(p.Add(a, v(u(c))+896)) = a5
	ae = a3
t:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
	if a6 != 0 {
		ae = a6
		goto t
	}
s:
	m.G0 = c + 944
	return r
a:
	cE = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 892, 4)))
	if aZ == 0 {
		goto u
	}
	a0 = 0
	*I(p.Add(a, v(u(c))+892)) = a0
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 908, 4)))
	*I(p.Add(a, v(u(c))+904)) = cF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 916, 4))) = a0
	a1 = 18399584
	*I(p.Add(a, v(u(c))+900)) = a1
	*I(p.Add(a, v(u(c))+896)) = a1
	ad = aZ
v:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	Fn9058(m, ad)
	a = m.M
	if a2 != 0 {
		ad = a2
		goto v
	}
u:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	return 0
l:
	N = Fn26337(m, l2, l5)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+876)) = N
	ak = 1
	if N == 0 {
		r = ak
		goto b
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	al = *I(p.Add(a, u(l1)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	g = bj
w:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if bk == 0 {
		goto x
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	an = Fn9478(m, am)
	a = m.M
	bl = *I(p.Add(a, u(g)))
	if 11 < u(bl) {
		goto f
	}
	bm = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 112, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i, i, i, i) i)(m, ao, al, bi, am, an, bm)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto f
	}
	br = *I(p.Add(a, v(u(g))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	aq = *I(p.Add(a, u(g)))
	a7 = aq<<2 + i(k[9])
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if ap < bs {
		goto y
	}
	ar = 8
	bt = *I(p.Add(a, u(a7)))
	if ap>>(uint(ar)%32) <= bt>>(uint(ar)%32) {
		goto z
	}
y:
	*I(p.Add(a, v(u(c))+36)) = 80117
	*I(p.Add(a, v(u(c))+40)) = 0
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq<<3+i(k[10]))), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = bu
	bv = m.G0
	O = bv - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c + 32
	as = c + 847
	bw = *I(p.Add(a, v(u(O))+12))
	w = c + 592
	C = 1514537
	P = bw
g:
	if w != as {
		goto A
	}
	ax = as
B:
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(bx)
	Q = c + 80
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bz = Fn9466(m, Q, by, 511)
	a = m.M
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 511, 1))) = b(bA)
	Fn26339(m, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9550(m, 17906692)
	a = m.M
	ay = 17820816
C:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	az = 0
	R = x & 2147483647
	if R == 1 {
		goto D
	}
	aA = x + -1
E:
	if R == 2147483647 {
		goto F
	}
	T = aA
G:
	bE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ay, i(0), 4))), base.Ui32(x), base.Ui32(T)))
	if x != bE {
		goto C
	}
	if T != 0 {
		goto h
	}
	if bD != 0 {
		goto H
	}
	if -1 < x {
		goto h
	}
H:
	bF = Fn9368(m, ay, R)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+16)) = Q
	*I(p.Add(a, v(u(c))+24)) = c + 592
	Fn26366(m, l5, 1126, c+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	r = 1
	goto b
n:
	aj = ai
	goto o
p:
	L = ai
	goto q
c:
	cs = *I(p.Add(a, v(u(c))+932))
	Fn22981(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+932))
	if aT == 0 {
		goto I
	}
	H = aT
J:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 12, 4)))
	aU = m.T0[cv].(func(*base.Module, i) i)(m, H)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 968, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 972, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4))) = cy
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if aV != 0 {
		H = aV
		goto J
	}
I:
	Fn26339(m, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn9550(m, 17906692)
	a = m.M
	aW = 17820816
K:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aX = 0
	ab = A & 2147483647
	if ab == 1 {
		goto L
	}
	aY = A + -1
M:
	if ab == 2147483647 {
		goto N
	}
	ac = aY
O:
	cC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aW, i(0), 4))), base.Ui32(A), base.Ui32(ac)))
	if A != cC {
		goto K
	}
	if ac != 0 {
		goto i
	}
	if cB != 0 {
		goto P
	}
	if -1 < A {
		goto i
	}
P:
	cD = Fn9368(m, aW, ab)
	a = m.M
i:
	r = 1
	goto b
Q:
	co = i(*B(p.Add(a, v(u(c))+596)))
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cp {
		goto R
	}
	cq = *I(p.Add(a, u(l)))
	cr = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
R:
	if co&1 == 0 {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 0
	*J(p.Add(a, v(u(f))+40)) = 17592186048512
	aS = 18399584
	*I(p.Add(a, v(u(f))+36)) = aS
	*I(p.Add(a, v(u(f))+32)) = aS
	G = 0
	*I(p.Add(a, v(u(f))+28)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4))) = G
	*I(p.Add(a, v(u(f))+60)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 1))) = b(G)
	r = G
	goto b
x:
	Fn26339(m, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn9550(m, 17906692)
	a = m.M
	aP = 17820816
T:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aQ = 0
	Z = z & 2147483647
	if Z == 1 {
		goto U
	}
	aR = z + -1
V:
	if Z == 2147483647 {
		goto W
	}
	aa = aR
X:
	cl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aP, i(0), 4))), base.Ui32(z), base.Ui32(aa)))
	if z != cl {
		goto T
	}
	if aa != 0 {
		goto j
	}
	if ck != 0 {
		goto Y
	}
	if -1 < z {
		goto j
	}
Y:
	cm = Fn9368(m, aP, Z)
	a = m.M
j:
	*I(p.Add(a, u(c))) = al
	Fn26366(m, l5, 1127, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	r = ak
	goto b
f:
	g = g + 56
	goto w
z:
	*I(p.Add(a, v(u(c))+868)) = an
	*J(p.Add(a, v(u(c))+880)) = 4
	aB = 0
	*B(p.Add(a, v(u(c))+76)) = b(aB)
	*B(p.Add(a, v(u(c))+72)) = b(aB)
	*I(p.Add(a, v(u(c))+872)) = g
	bH = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(c))+864)) = bH
	cH = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+56)) = cH
	bI = Fn26343(m, l0, c+864, l3, l4, c+56)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+880)) = 32
Z:
	*I(p.Add(a, v(u(c))+80)) = c + 864
	aC = 0
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aC, i(17703604), 4)))))
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17906100, 4)))
	if bK == aC {
		goto d
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	D = *I(p.Add(a, v(u(y))+4))
	bM = base.B2i32(D < 0)
	if D < 0 {
		goto aa
	}
	V = D
ab:
	if V == 0 {
		goto d
	}
	bN = *I(p.Add(a, v(u(y))+8))
	if D < 0 {
		goto ac
	}
	aD = y + 8
ad:
	W = aD
	aE = V << 2
ae:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if bO == 1 {
		goto af
	}
	aF = aE + -4
	if aF == 0 {
		goto d
	}
	W = W + 4
	aE = aF
	goto ae
ag:
	ax = w
	goto B
A:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(at)
	if at != 0 {
		au = 1
		w = w + au
		C = C + au
		goto g
	}
	av = P + 4
	*I(p.Add(a, v(u(O))+12)) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aw != 0 {
		C = aw
		P = av
		goto g
	}
	goto ag
D:
	aA = az
	goto E
F:
	T = az
	goto G
k:
	b6 = 0
	b7 = *I(p.Add(a, base.MemoryEA(m, 0, 17906172, 4)))
	*I(p.Add(a, k[11])) = b7 + 1
	b8 = *I(p.Add(a, u(g)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8<<2+i(k[12]))), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = Fn9782(m, c+80, ca, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn26344(m, c+592, b9, l, l, c+860)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto ah
	}
	goto Q
d:
	bS = Fn26319(m, y, c+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto c
	}
	bU = 0
	bV = *I(p.Add(a, k[13]))
	X = *I(p.Add(a, k[14]))
	if u(bV-X) < 80 {
		goto ai
	}
	*I(p.Add(a, k[14])) = X + 80
	d = X
aj:
	if d == 0 {
		goto ak
	}
	q = *I(p.Add(a, v(u(c))+80))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = cM
	aG = 8
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(q+aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aG)), 0, 8))) = cN
	aH = 16
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(q+aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aH)), 0, 8))) = cO
	aI = 24
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q+aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aI)), 0, 4))) = bZ
	aJ = 28
	o = d + aJ
	e = q + aJ
	aK = 0
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = cQ
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 8))) = cR
	aL = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(o))+16)) = aL
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))) = b(b0)
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4))) = b1
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = b2
	aM = 18399584
	*I(p.Add(a, v(u(e))+4)) = aM
	*I(p.Add(a, v(u(e))+12)) = aL
	*I(p.Add(a, v(u(e))+24)) = aK
	*I(p.Add(a, u(e))) = aK
	*I(p.Add(a, v(u(e))+8)) = aM
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 8))) = cS
ak:
	Y = 0
	E = *I(p.Add(a, k[15]))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	F = *I(p.Add(a, v(u(E))+4))
	b4 = base.B2i32(F < Y)
	if F < Y {
		goto al
	}
	aN = E + 8
am:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if F < Y {
		goto an
	}
	aO = F
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+aO<<2+-4)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+860)) = d
	if d == 0 {
		goto c
	}
	f = d
	goto k
aa:
	V = bL
	goto ab
ac:
	aD = bN
	goto ad
af:
	cI = *J(p.Add(a, v(u(c))+864))
	*J(p.Add(a, u(h))) = cI
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c+888)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 4))) = bP
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+880)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = cJ
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = cK
	bQ = Fn15824(m, h+28, c+892)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cL = *J(p.Add(a, v(u(c))+932))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 8))) = cL
	*I(p.Add(a, v(u(c))+860)) = h
	f = h
	goto k
ai:
	bW = Fn52150(m, 17906052, 80)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		d = bW
		goto aj
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aN = b3
	goto am
an:
	aO = b5
	goto ao
ah:
	ce = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cf {
		goto ap
	}
	cg = *I(p.Add(a, u(l)))
	ch = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
U:
	aR = aQ
	goto V
W:
	aa = aQ
	goto X
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 1
	goto c
L:
	aY = aX
	goto M
N:
	ac = aX
	goto O
}
func Fn26789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, a7, d, n, a8, a9, ac, ad, ae, ba, bb, af, ag, ah, bc, L i
	var ai, r, aj, bd, o, be, N, bf, bg, ak, bh, bi, bj, O, bk, bl i
	var bm, g, bn, al, P, bo, bp, bq, br, bs, bt, am, bu, Q, bv, bw i
	var bx, an, by, ao, bz, bA, ap, bB, aq, bC, bD, ar, bE, as, bF, bG i
	var at, bH, au, bI, bJ, av, bK, R, w, T, y, aw, ax, bL, ay, az i
	var aA, aB, V, aC, aD, aE, aF, bM, aG, W, aH, bN, bO, X, bP, bQ i
	var aI, bR, bS, aJ, bT, aK, bU, bV, aL, bW, aM, e, c, bX, bY, z i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, A, cd i
	var aN, ce, aO, cf, cg, q, ch, ci, cj, ck, cl, cm, cn, C, co, aP i
	var cp, aQ, cq, cr, t, h, cs, ct, D, cu, aR, aS, s, x, cv, Y i
	var cw, cx, E, cy, aT, cz, aU, cA, G, cB, aV, cC, aW, cD, cE, cF i
	var aX, cG, aY, aZ, a0, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR i
	var cS, cT, cU, cV, H, l, cW, cX, Z, a1, a2, aa, cY, a3, K, cZ i
	var ab, c0, c1 i
	var c2, c3, c4, c5, c6 j
	var a4, a5 f
	_, _, _, _, _, _, _, _, _, _, _, _ = bb, bi, b0, b3, b8, cd, co, cs, cy, cB, cQ, cW
	a6 = 0
	a7 = m.G0
	d = a7 - 32
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17906796, 4)))
	if n == a6 {
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if a8 == 0 {
		goto f
	}
	a9 = *I(p.Add(a, v(u(n))+12))
	Fn26795(m, n, a9)
	a = m.M
	ac = 0
	*I(p.Add(a, v(u(n))+12)) = ac
	ad = *I(p.Add(a, v(u(n))+4))
	if ad == ac {
		goto g
	}
	ae = ad << 2
	if ae == 0 {
		goto g
	}
	ba = *I(p.Add(a, u(n)))
	base.MemoryFill(m, ba, i(0), ae)
g:
	*I(p.Add(a, v(u(n))+20)) = 0
f:
	bb = 17906720
	af = *I(p.Add(a, base.MemoryEA(m, 17906720, 0, 4)))
	if af == 0 {
		goto v
	}
	ag = 0
	*I(p.Add(a, k[16])) = ag
	*I(p.Add(a, base.MemoryEA(m, 17906720, 24, 4))) = ag
	ah = 18399584
	*I(p.Add(a, k[17])) = ah
	*I(p.Add(a, k[18])) = ah
	bc = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[20])) = bc
	L = af
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, L)
	a = m.M
	if ai != 0 {
		L = ai
		goto w
	}
v:
	r = 0
	*J(p.Add(a, k[21])) = 0
	*J(p.Add(a, k[20])) = 4398046512128
	aj = 18399584
	*I(p.Add(a, k[17])) = aj
	*I(p.Add(a, k[18])) = aj
	*I(p.Add(a, k[22])) = 4192
	bd = *I(p.Add(a, k[23]))
	*I(p.Add(a, k[24])) = bd
	*I(p.Add(a, k[16])) = r
	*B(p.Add(a, k[25])) = b(r)
	o = Fn25310(m, l0, l1, r, r, r, r, r)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	N = d + 8
i:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	ak = m.T0[bg].(func(*base.Module, i) i)(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ak != 0 {
		goto x
	}
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17906728, 4)))
	O = *I(p.Add(a, k[18]))
	if u(bj-O) < 48 {
		goto y
	}
	*I(p.Add(a, k[18])) = O + 48
	g = O
z:
	if g == 0 {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = -4294967296
	base.MemoryFill(m, g+8, i(0), i(36))
A:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = bn + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = al
	*I(p.Add(a, v(u(l1))+340)) = al
	P = *I(p.Add(a, v(u(l1))+4))
	if P == 0 {
		goto j
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if bo&1 == 0 {
		goto j
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 152, 4)))
	m.T0[bq].(func(*base.Module, i))(m, P)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto B
	}
j:
	bs = *I(p.Add(a, v(u(l1))+48))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	am = Fn28107(m, 17906720, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if am != 0 {
		goto C
	}
	Q = 9359917
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Q
	bv = Fn9478(m, Q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = bv
	bw = *I(p.Add(a, v(u(l1))+48))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	an = Fn28107(m, 17906720, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if an != 0 {
		goto E
	}
	ao = 9359917
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = ao
	bz = *I(p.Add(a, v(u(l1))+48))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	ap = Fn28107(m, 17906720, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ap != 0 {
		goto G
	}
	aq = 9359917
H:
	*I(p.Add(a, v(u(g))+12)) = aq
	bC = *I(p.Add(a, v(u(l1))+48))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	ar = Fn28107(m, 17906720, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ar != 0 {
		goto I
	}
	as = 9359917
J:
	*I(p.Add(a, v(u(g))+20)) = as
	bF = *I(p.Add(a, v(u(l1))+48))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 16, 4)))
	at = Fn28107(m, 17906720, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if at != 0 {
		goto K
	}
	au = 9359917
L:
	*I(p.Add(a, v(u(g))+24)) = au
	bI = *I(p.Add(a, v(u(l1))+48))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 20, 4)))
	av = Fn28107(m, 17906720, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if av != 0 {
		goto M
	}
	R = 9359917
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = R
	w = R
k:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	y = w + 1
	aw = T & 255
	if aw == 32 {
		w = y
		goto k
	}
	if 4294967290 < u(T+-14) {
		w = y
		goto k
	}
	switch aw + -43 {
	case 0:
		ax = 1
		goto l
	default:
	case 2:
		goto O
	}
	ay = T
	az = w + 0
	aA = 1
P:
	aB = ay + -48
	if 9 < u(aB) {
		W = 0
		goto Q
	}
	V = az + 1
	aC = aB
	aD = 0
R:
	aE = 10
	aF = aD*aE - aC
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aG = bM + -48
	if u(aG) < u(aE) {
		V = V + 1
		aC = aG
		aD = aF
		goto R
	}
	W = aF
Q:
	if aA != 0 {
		goto S
	}
	aH = W
T:
	*I(p.Add(a, v(u(g))+4)) = aH
	bN = *I(p.Add(a, v(u(l1))+48))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 24, 4)))
	X = Fn28107(m, 17906720, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if X == 0 {
		goto U
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if bQ != 0 {
		aI = X
		goto V
	}
U:
	aI = 9359917
V:
	*I(p.Add(a, v(u(g))+28)) = aI
	bR = *I(p.Add(a, v(u(l1))+48))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 28, 4)))
	aJ = Fn28107(m, 17906720, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aJ != 0 {
		goto W
	}
	aK = 9359917
X:
	*I(p.Add(a, v(u(g))+16)) = aK
	bU = *I(p.Add(a, v(u(l1))+48))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 32, 4)))
	aL = Fn28107(m, 17906720, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aL != 0 {
		goto Y
	}
	aM = 9359917
Z:
	*I(p.Add(a, v(u(g))+32)) = aM
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17906796, 4)))
	c = Fn26792(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(bY)
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, v(u(d))+8)) = e + 16
	z = c + 8
	bZ = *I(p.Add(a, u(g)))
	b0 = Fn9646(m, z, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
ab:
	ca = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(ca)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = 1
	*J(p.Add(a, v(u(d))+16)) = 4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	cd = base.B2i32(A < 0)
	if A < 0 {
		goto ac
	}
	aN = z
ad:
	ce = *I(p.Add(a, v(u(c))+12))
	if A < 0 {
		goto ae
	}
	aO = A
af:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[cf].(func(*base.Module, i, i, i, i, i))(m, cb, aN, aO, d+24, d+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		q = c
		goto b
	}
	c4 = *J(p.Add(a, v(u(d))+24))
	*U(p.Add(a, v(u(c))+4)) = u(c4)
	*J(p.Add(a, v(u(d))+24)) = 1
	*J(p.Add(a, v(u(d))+16)) = 4
	cm = *I(p.Add(a, v(u(e))+24))
	cn = *I(p.Add(a, v(u(c))+8))
	C = i(*S(p.Add(a, v(u(c))+19)))
	co = base.B2i32(C < 0)
	if C < 0 {
		goto ag
	}
	aP = z
ah:
	cp = *I(p.Add(a, v(u(c))+12))
	if C < 0 {
		goto ai
	}
	aQ = C
aj:
	cq = *I(p.Add(a, v(u(e))+28))
	m.T0[cq].(func(*base.Module, i, i, i, i, i))(m, cm, aP, aQ, d+24, d+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(c))+4)) = t
	h = *I(p.Add(a, v(u(e))+4))
	if h == 0 {
		goto d
	}
	cs = base.B2i32(1 < u(base.I32_popcnt(h)))
	if 1 < u(base.I32_popcnt(h)) {
		goto ak
	}
	D = (h + -1) & t
m:
	cu = *I(p.Add(a, u(e)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(cu+D<<2)), 0, 4)))
	if aR == 0 {
		goto d
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if aS == 0 {
		goto d
	}
	s = aS
al:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if x == t {
		goto am
	}
	if 1 < u(base.I32_popcnt(h)) {
		goto an
	}
	Y = x & (h + -1)
n:
	if Y == D {
		goto o
	}
d:
	a4 = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	cG = *I(p.Add(a, v(u(e))+20))
	a5 = base.F32_convert_i32_u(cG + 1)
	if h == 0 {
		goto ao
	}
	if base.F32_lt(base.F32_mul(a4, base.F32_convert_i32_u(h)), a5) == 0 {
		goto ap
	}
ao:
	aY = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	aZ = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(a5, a4)))
	if u(aZ) < u(aY) {
		goto aq
	}
	a0 = aZ
ar:
	Fn26794(m, e, a0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto e
	}
ap:
	H = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(e))+4))
	cW = base.B2i32(1 < u(base.I32_popcnt(l)))
	if 1 < u(base.I32_popcnt(l)) {
		goto as
	}
	Z = (l + -1) & H
p:
	a1 = *I(p.Add(a, u(e)))
	a2 = a1 + Z<<2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if aa != 0 {
		goto at
	}
	cY = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(c))) = cY
	*I(p.Add(a, v(u(e))+12)) = c
	*I(p.Add(a, u(a2))) = e + 12
	a3 = *I(p.Add(a, u(c)))
	if a3 == 0 {
		goto q
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if 1 < u(base.I32_popcnt(l)) {
		goto au
	}
	ab = K & (l + -1)
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(a1+ab<<2)), 0, 4))) = c
q:
	c1 = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = c1 + 1
	goto i
h:
	m.G0 = d + 32
	return base.B2i32(o == 0)
c:
	return 0
av:
	*I(p.Add(a, v(u(d))+4)) = 0
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 1))))
	if cS != 1 {
		goto s
	}
	cT = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cT {
		goto s
	}
	cU = *I(p.Add(a, v(u(c))+8))
	cV = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
s:
	Fn9058(m, c)
	a = m.M
	goto i
a:
	cN = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	cQ = m.T0[cP].(func(*base.Module, i) i)(m, o)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto c
b:
	ch = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 1))))
	if ci != 1 {
		goto t
	}
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 19, 1))))
	if -1 < cj {
		goto t
	}
	ck = *I(p.Add(a, v(u(q))+8))
	cl = *I(p.Add(a, v(u(q))+16))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
t:
	Fn9058(m, q)
	a = m.M
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
x:
	b6 = *I(p.Add(a, u(o)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, o)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	goto h
y:
	bk = Fn52150(m, 17906720, 48)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		g = bk
		goto z
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		q = ak
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto a
C:
	Q = am
	goto D
E:
	ao = an
	goto F
G:
	aq = ap
	goto H
I:
	as = ar
	goto J
K:
	au = at
	goto L
M:
	R = av
	goto N
l:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ay = bL
	az = y
	aA = ax
	goto P
O:
	ax = 0
	goto l
S:
	aH = 0 - W
	goto T
W:
	aK = aJ
	goto X
Y:
	aM = aL
	goto Z
aa:
	b2 = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	if b2 != 0 {
		m.ExcPending = 1
		q = c
		goto b
	}
	m.G0 = d
	b3 = Fn9042(m, i(c2))
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		q = c
		goto b
	}
	Fn9043(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		q = c
		goto b
	}
	goto ab
ac:
	aN = cc
	goto ad
ae:
	aO = ce
	goto af
e:
	cI = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 1))))
	if cJ != 1 {
		goto u
	}
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cK {
		goto u
	}
	cL = *I(p.Add(a, v(u(c))+8))
	cM = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
u:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
ag:
	aP = cn
	goto ah
ai:
	aQ = cp
	goto aj
ak:
	if u(t) < u(h) {
		D = t
		goto m
	}
	ct = base.I32_rem_u_s(t, h)
	D = ct
	goto m
o:
	aX = *I(p.Add(a, u(s)))
	if aX != 0 {
		s = aX
		goto al
	}
	goto d
am:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 19, 1))))
	cy = base.B2i32(E < 0)
	if E < 0 {
		goto aw
	}
	aT = s + 8
ax:
	cz = *I(p.Add(a, v(u(s))+12))
	if E < 0 {
		goto ay
	}
	aU = E
az:
	cA = *I(p.Add(a, v(u(c))+8))
	G = i(*S(p.Add(a, v(u(c))+19)))
	cB = base.B2i32(G < 0)
	if G < 0 {
		goto aA
	}
	aV = z
aB:
	cC = *I(p.Add(a, v(u(c))+12))
	if G < 0 {
		goto aC
	}
	aW = G
aD:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	cE = m.T0[cD].(func(*base.Module, i, i, i, i, i) i)(m, cw, aT, aU, aV, aW)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	if cE == 0 {
		goto av
	}
	goto o
an:
	if u(x) < u(h) {
		Y = x
		goto n
	}
	cv = base.I32_rem_u_s(x, h)
	Y = cv
	goto n
aw:
	aT = cx
	goto ax
ay:
	aU = cz
	goto az
aA:
	aV = cA
	goto aB
aC:
	aW = cC
	goto aD
aq:
	a0 = aY
	goto ar
as:
	if u(H) < u(l) {
		Z = H
		goto p
	}
	cX = base.I32_rem_u_s(H, l)
	Z = cX
	goto p
at:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(c))) = c0
	*I(p.Add(a, u(aa))) = c
	goto q
au:
	if u(K) < u(l) {
		ab = K
		goto r
	}
	cZ = base.I32_rem_u_s(K, l)
	ab = cZ
	goto r
}
func Fn27320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aY, c, x, aZ, a0, a1, a2, a3, a4, a5, a6, h, a7, a8, af, y i
	var ag, ah, ai, z, aj, ak, a9, n, al, am, an, ao, A, q, k, r i
	var C, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, ap, aq, s, D, O i
	var ar, P, as, E, at, au, av, aw, Q, ax, e, F, R, ay, G, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, d, S, H, K, bw i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, az, bG, bH, f, aA, aB, T i
	var U, aC, V, W, aD, X, aE, L, aF, aG, aH, Y, N, Z, aI, aa i
	var aJ, o, ab, ac, l, ad, aK, aL, aM, aN, ae, t, w, aO, aP, aQ i
	var aR, aS, aT, aU, aV, g i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX j
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aW j
	var cd, aX, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr j
	var cs, ct, cu, cv, cw, cx, cy, cz j
	aY = m.G0
	c = aY - 192
	m.G0 = c
	switch l3 + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if a9 < l3 {
		goto i
	}
	n = *I(p.Add(a, u(l4)))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bZ
	al = 8
	am = l0 + al
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+al)), 0, 8))) = b0
	an = 16
	ao = n + an
	A = l0 + an
	if A != l1 {
		goto j
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(l0))) = b1
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, u(am))) = b2
	P = A
	as = ao
k:
	E = 0
l:
	at = P + E
	au = n + E
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = ca
	av = 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(au+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at+av)), 0, 8))) = cb
	aw = E + 16
	if u(n+aw) < u(as) {
		E = aw
		goto l
	}
	g = P
a:
	m.G0 = c + 192
	return g
c:
	g = e
	goto a
g:
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = cx
	aT = 8
	aU = l0 + aT
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l1 + aT
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = cz
	*J(p.Add(a, u(l1))) = cw
	*J(p.Add(a, u(aV))) = cy
	g = l1
	goto a
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 616, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = a1 ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(a3)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+152)) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	*I(p.Add(a, v(u(c))+160)) = 15266
	a5 = *I(p.Add(a, u(x)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 300, 4)))
	bI = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+48)) = bI
	h = l0 + 16
	a7 = m.T0[a6].(func(*base.Module, i, i, i, i) i)(m, x, c+48, 5, c+152)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 != 0 {
		goto m
	}
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(h))) = bK
	*J(p.Add(a, u(l0))) = bJ
	af = 8
	y = l0 + 24
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ag = l0 + af
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(y))) = bM
	*J(p.Add(a, u(ag))) = bL
	bN = *J(p.Add(a, u(y)))
	ah = l1 + af
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, u(y))) = bO
	bP = *J(p.Add(a, u(h)))
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(h))) = bQ
	*J(p.Add(a, u(l1))) = bP
	*J(p.Add(a, u(ah))) = bN
	g = l1
	goto a
b:
	return 0
m:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(h))) = bS
	ai = 8
	z = l0 + 24
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aj = l1 + ai
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(z))) = bU
	*J(p.Add(a, u(l1))) = bR
	*J(p.Add(a, u(aj))) = bT
	bV = *J(p.Add(a, u(h)))
	bW = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(h))) = bW
	*J(p.Add(a, u(l0))) = bV
	bX = *J(p.Add(a, u(z)))
	ak = l0 + ai
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(z))) = bY
	*J(p.Add(a, u(ak))) = bX
	g = h
	goto a
i:
	Q = base.I32_div_s(l3, i(2))
	ax = Q << 4
	e = l0 + ax
	F = ax + -16
	R = Q
n:
	ay = l0 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 616, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, G)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = bm ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(bo)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+152)) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	*I(p.Add(a, v(u(c))+160)) = 15266
	bq = *I(p.Add(a, u(G)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 300, 4)))
	cc = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+32)) = cc
	bs = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, G, c+32, 5, c+152)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto o
	}
	if F == 0 {
		d = l0
		goto d
	}
	F = F + -16
	R = R + -1
	goto n
j:
	q = l0
	k = A
	r = ao
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 616, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, C)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = bc ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(be)
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+152)) = bf
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 0
	*I(p.Add(a, v(u(c))+160)) = 15266
	bg = *I(p.Add(a, u(C)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 300, 4)))
	b3 = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+40)) = b3
	bi = m.T0[bh].(func(*base.Module, i, i, i, i) i)(m, C, c+40, 5, c+152)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto q
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = b4
	ap = 8
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(k+ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ap)), 0, 8))) = b5
	s = q + 16
	D = r
r:
	O = k + 16
	if O != l1 {
		q = s
		k = O
		r = D
		goto p
	}
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = b8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = b9
	ar = s + 16
	if u(D) <= u(n) {
		g = ar
		goto a
	}
	P = ar
	as = D
	goto k
q:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = b6
	aq = 8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(k+aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+aq)), 0, 8))) = b7
	s = q
	D = r + 16
	goto r
d:
	S = l3 - Q
	H = e
s:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 616, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, K)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = by ^ 1
	*B(p.Add(a, v(u(c))+156)) = b(bA)
	bB = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(c))+152)) = bB
	*I(p.Add(a, v(u(c))+164)) = 0
	*I(p.Add(a, v(u(c))+160)) = 15266
	bC = *I(p.Add(a, u(K)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 300, 4)))
	cd = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(c))+16)) = cd
	bE = m.T0[bD].(func(*base.Module, i, i, i, i) i)(m, K, c+16, 5, c+152)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto t
	}
	az = H + 16
	if az == l1 {
		f = l1 + 16
		goto e
	}
	S = S + -1
	H = az
	goto s
o:
	aW = *J(p.Add(a, u(l4)))
	*J(p.Add(a, v(u(c))+64)) = aW
	*J(p.Add(a, v(u(c))+24)) = aW
	bu = Fn27320(m, l0, ay, l2, R, c+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	d = bu
	goto d
e:
	if d != e {
		goto u
	}
	g = f
	goto a
t:
	aX = *J(p.Add(a, u(l4)))
	*J(p.Add(a, v(u(c))+56)) = aX
	*J(p.Add(a, v(u(c))+8)) = aX
	bG = Fn27320(m, H, l1, l2, S, c+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	f = bG
	goto e
u:
	if e == f {
		g = d
		goto a
	}
	aA = d + 16
	if aA != e {
		goto v
	}
	aB = c + 168
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = ce
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+160)) = cf
	T = f - e
	if T == 0 {
		goto w
	}
	base.MemoryCopy(m, d, aA, T)
w:
	U = d + T
	cg = *J(p.Add(a, u(aB)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 8))) = cg
	ch = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = ch
	g = U
	goto a
v:
	if e+16 != f {
		goto x
	}
	aC = c + 168
	V = f + -16
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = ci
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(c))+160)) = cj
	W = V - d
	aD = f - W
	if V == d {
		goto f
	}
	if W == 0 {
		goto f
	}
	base.MemoryCopy(m, aD, d, W)
f:
	ck = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ck
	cl = *J(p.Add(a, u(aC)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = cl
	g = aD
	goto a
x:
	X = e - d
	aE = 4
	L = X >> (uint(aE) % 32)
	aF = f - e
	aG = aF >> (uint(aE) % 32)
	if L == aG {
		goto y
	}
	Y = L
	Z = aG
	aH = Y
	N = Z
z:
	aI = base.I32_rem_s(aH, N)
	if aI != 0 {
		Y = N
		Z = aI
		aH = Y
		N = Z
		goto z
	}
	aa = d + N<<4
A:
	aJ = c + 168
	o = aa + -16
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(aa+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, v(u(c))+160)) = cn
	ac = o
	ad = o + X
	ab = ac
	l = ad
B:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = co
	aK = 8
	aL = l + aK
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab+aK)), 0, 8))) = cp
	aM = 4
	aN = (f - l) >> (uint(aM) % 32)
	if L < aN {
		goto C
	}
	ae = d + (L-aN)<<(uint(aM)%32)
D:
	if ae != o {
		ac = l
		ad = ae
		ab = ac
		l = ad
		goto B
	}
	cq = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, u(l))) = cq
	cr = *J(p.Add(a, u(aJ)))
	*J(p.Add(a, u(aL))) = cr
	if o != d {
		aa = o
		goto A
	}
	g = d + aF
	goto a
y:
	t = d
	w = e
E:
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = ct
	aO = 8
	aP = t + aO
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	aQ = w + aO
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	*J(p.Add(a, u(aP))) = cv
	*J(p.Add(a, u(w))) = cs
	*J(p.Add(a, u(aQ))) = cu
	aR = t + 16
	if aR == e {
		goto c
	}
	aS = w + 16
	if aS != f {
		t = aR
		w = aS
		goto E
	}
	goto c
C:
	ae = l + X
	goto D
}
func Fn27432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bu, b, aL, aM, bv, bw, x, bx, by, bz, aN, aO, aP, bA, bB i
	var bC, y, aQ, bD, bE, aR, z, aS, aa, q, A, k, bF, bG, aT, aU i
	var bH, bI, bJ, l, aV, bK, bL, bM, ab, bN, c, ac, bO, bP, aW, bQ i
	var bR, aX, bS, bT, C, bU, bV, bW, e, bX, aY, bY, bZ, b0, aZ, b1 i
	var a0, f, b2, D, b3, E, b4, F, ad, ae, af, a1, ag, b5, ah, ai i
	var aj, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, a2, ch, G, ci i
	var g, cj, a3, ak, d, r, K, L, N, O, a4, al, am, an, a5, ao i
	var ck, ap, aq, ar, P, as, at, au, a6, av, cl, aw, ax, Q, a7, ay i
	var R, T, U, cm, a8, cn, s, co, az, cp, a9, ba, bb, cq, aA, cr i
	var cs, ct, bc, cu, aB, aC, cv, aD, V, bd, cw, cx, cy, t, W, n i
	var cz, cA, be, bf, cB, cC, cD, o, bg, cE, cF, cG, aE, cH, h, bh i
	var aF, cI, cJ, bi, cK, cL, bj, cM, cN, X, cO, cP, cQ, aG, cR, cS i
	var aH, cT, bk, cU, bl, cV, cW, cX, bm, cY, cZ, aI, c0, bn, c1, c2 i
	var aJ, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh i
	var w, di, dj, dk, dl, dm, dn, do, dp, dq, bo, dr, ds, dt, du, dv i
	var dw, dx, dy, bp, dz, dA, dB, Y i
	var Z, bq, br, bs, bt, dC, dD, dE, dF j
	_, _, _, _, _, _, _, _ = b3, b5, ci, ck, cl, co, dd, dg
	aK = 0
	bu = m.G0
	b = bu - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = l0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aL == aM {
		Y = aK
		goto d
	}
	bv = *I(p.Add(a, u(l1)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	x = aL
p:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bv+bw<<2+i(u(x)>>6)&67108860)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+x&255<<2)), 0, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 98, 1))))
	if bz == 245 {
		goto q
	}
	aN = x + 1
	if aM == aN {
		Y = aK
		goto d
	}
	x = aN
	goto p
d:
	m.G0 = b + 160
	return Y
q:
	aO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = aO
	*J(p.Add(a, v(u(b))+136)) = 0
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aP == aO {
		y = l0
		goto k
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bA == 0 {
		y = l0
		goto k
	}
	Fn20658(m, b+136, l0, 1, 377061, 128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	bC = *I(p.Add(a, v(u(b))+148))
	y = bC
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+120)) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if aQ == 0 {
		goto l
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if bD == 0 {
		goto l
	}
	Fn20658(m, b+120, y, 0, 130303, 128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto f
	}
l:
	aR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = aR
	z = b + 88
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = Z
	*J(p.Add(a, v(u(b))+80)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	aS = b + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = Z
	*J(p.Add(a, v(u(b))+40)) = Z
	*I(p.Add(a, u(b))) = l1
	aa = b + 24
	q = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	bq = 32
	br = base.I64_extend_i32_u(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8))) = base.I64_extend_i32_u(A)<<(uint(bq)%64) | br
	k = *I(p.Add(a, v(u(q))+4))
	*J(p.Add(a, u(aa))) = base.I64_extend_i32_u(k)<<(uint(bq)%64) | br
	if k == A {
		goto m
	}
	bF = *I(p.Add(a, u(q)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	aT = 2
	aU = bF + bG<<(uint(aT)%32)
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aU+i(u(k)>>6)&67108860)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+k&255<<(uint(aT)%32))), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 109, 1))))
	if bJ != 1 {
		ab = k
		goto g
	}
	l = k + 1
r:
	if A == l {
		goto s
	}
	aV = 1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aU+i(u(l)>>6)&67108860)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+l&255<<2)), 0, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 109, 1))))
	if bM != aV {
		goto t
	}
	l = l + aV
	goto r
c:
	return 0
e:
	di = *I(p.Add(a, v(u(b))+44))
	if -1 < di {
		goto u
	}
	dj = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, dj)
	a = m.M
u:
	dk = *I(p.Add(a, v(u(b))+84))
	if -1 < dk {
		goto v
	}
	dl = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, dl)
	a = m.M
v:
	dm = i(*B(p.Add(a, v(u(b))+120)))
	if dm&1 == 0 {
		goto w
	}
	dn = *I(p.Add(a, v(u(b))+124))
	do = *I(p.Add(a, v(u(b))+128))
	dp = i(*B(p.Add(a, v(u(b))+122)))
	dq = i(*B(p.Add(a, v(u(b))+121)))
	if dq != 0 {
		goto x
	}
	bo = 2
y:
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(bo)), 10214465, 1))))
	Fn20663(m, dn, do, dp, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto z
	}
w:
	du = i(*B(p.Add(a, v(u(b))+136)))
	if du&1 == 0 {
		Y = w
		goto d
	}
	dv = *I(p.Add(a, v(u(b))+140))
	dw = *I(p.Add(a, v(u(b))+144))
	dx = i(*B(p.Add(a, v(u(b))+138)))
	dy = i(*B(p.Add(a, v(u(b))+137)))
	if dy != 0 {
		goto A
	}
	bp = 2
B:
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(bp)), 10214465, 1))))
	Fn20663(m, dv, dw, dx, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto C
	}
	Y = w
	goto d
f:
	df = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dg = Fn10058(m, b+136)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto c
a:
	c8 = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if -1 < c9 {
		goto D
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Fn9058(m, da)
	a = m.M
D:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if -1 < db {
		goto E
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	Fn9058(m, dc)
	a = m.M
E:
	dd = Fn10058(m, b+120)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto f
	}
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto f
F:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = bN
b:
	ac = *I(p.Add(a, v(u(b))+28))
	bO = *I(p.Add(a, v(u(l1))+8))
	if ac == bO {
		goto n
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if c == bP {
		goto n
	}
	aW = *I(p.Add(a, v(u(b))+24))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	aX = bQ + bR<<2
	bS = *I(p.Add(a, v(u(b))+36))
G:
	bT = *I(p.Add(a, v(u(b))+28))
	C = bT + 1
	*I(p.Add(a, v(u(b))+28)) = C
	if C == bS {
		goto H
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(C)>>6)&67108860)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+C&255<<2)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 109, 1))))
	if bW != 0 {
		goto G
	}
H:
	e = c + 1
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(ac)>>6)&67108860)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+ac&255<<2)), 0, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 98, 1))))
	if bY != 245 {
		c = e
		goto b
	}
	bZ = *I(p.Add(a, u(l2)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aZ = 2
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+b0<<(uint(aZ)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+c&255<<(uint(aZ)%32))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 156, 4)))
	*I(p.Add(a, v(u(b))+20)) = f
	b2 = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, v(u(b))+44))
	b3 = base.B2i32(D < 0)
	if D < 0 {
		goto I
	}
	E = aS
J:
	b4 = *I(p.Add(a, v(u(b))+52))
	if D < 0 {
		goto K
	}
	F = D
L:
	if F == 0 {
		aj = E
		goto M
	}
	ad = E
	ae = F
N:
	af = i(u(ae) >> 1)
	a1 = ad + af<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	b5 = base.B2i32(u(ag) < u(f))
	if u(ag) < u(f) {
		goto O
	}
	ah = ad
P:
	if u(ag) < u(f) {
		goto Q
	}
	ai = af
R:
	if ai != 0 {
		ad = ah
		ae = ai
		goto N
	}
	aj = ah
M:
	if aj == E+F<<2 {
		goto S
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if u(b6) <= u(f) {
		c = e
		goto b
	}
S:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 22, 1))))
	*I(p.Add(a, v(u(b))+8)) = b + 40
	*I(p.Add(a, v(u(b))+4)) = b + 20
	*I(p.Add(a, u(b))) = b + 148
	if b9&2 != 0 {
		goto T
	}
	Fn27433(m, b, 377625)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = e
	goto b
m:
	goto F
g:
	*I(p.Add(a, v(u(aa))+4)) = ab
	goto m
t:
	ab = l + 0
	goto g
s:
	ab = A
	goto g
n:
	bc = 0
	cu = *I(p.Add(a, v(u(b))+92))
	aB = *I(p.Add(a, v(u(b))+84))
	if aB < bc {
		goto U
	}
	aC = aB
V:
	if aC == 0 {
		w = bc
		goto e
	}
	cv = *I(p.Add(a, v(u(b))+88))
	if aB < 0 {
		goto W
	}
	aD = z
X:
	V = aD
Y:
	if V == aD+aC<<2 {
		goto Z
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 24, 4)))
	cx = Fn28191(m, cw, bd)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		V = V + 4
		goto Y
	}
	w = 1
	goto e
I:
	E = b2
	goto J
K:
	F = b4
	goto L
O:
	ah = a1 + 4
	goto P
Q:
	ai = ae + (af ^ -1)
	goto R
T:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 648, 4)))
	cd = m.T0[cc].(func(*base.Module, i, i) i)(m, a0, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto aa
	}
	Fn27433(m, b, 234641)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+16)) = cg
	a2 = b + 152
	ch = *I(p.Add(a, v(u(b))+88))
	G = *I(p.Add(a, v(u(b))+84))
	ci = base.B2i32(G < 0)
	if G < 0 {
		goto ab
	}
	g = z
ac:
	cj = *I(p.Add(a, v(u(b))+92))
	if G < 0 {
		goto ad
	}
	a3 = G
ae:
	ak = g + a3<<2
	if ak != g {
		goto af
	}
	R = g
	T = g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4))) = T
	*I(p.Add(a, u(a2))) = R
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if U == cm {
		c = e
		goto b
	}
	a8 = U + 4
	cn = *I(p.Add(a, v(u(b))+88))
	s = *I(p.Add(a, v(u(b))+84))
	co = base.B2i32(s < 0)
	if s < 0 {
		goto ag
	}
	az = z
ah:
	cp = *I(p.Add(a, v(u(b))+92))
	if s < 0 {
		goto ai
	}
	a9 = s
aj:
	ba = a9 << 2
	if a8 == az+ba {
		aA = s
		goto ak
	}
	bb = ba - (U - az) + -4
	if bb == 0 {
		goto al
	}
	base.MemoryCopy(m, U, a8, bb)
al:
	cq = *I(p.Add(a, v(u(b))+84))
	aA = cq
ak:
	if aA < 0 {
		goto am
	}
	*I(p.Add(a, v(u(b))+84)) = aA + -1
	c = e
	goto b
aa:
	cs = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+16)) = cs
	Fn27435(m, b+152, b+80, b+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = e
	goto b
ab:
	g = ch
	goto ac
ad:
	a3 = cj
	goto ae
af:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	r = g
	K = ak
	L = (ak - g) >> 2
an:
	N = i(u(L) >> 1)
	O = r + N<<2
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if u(d) <= u(a4) {
		goto ao
	}
	Q = O + 4
	a7 = K
	ay = L + (N ^ -1)
ap:
	if ay != 0 {
		r = Q
		K = a7
		L = ay
		goto an
	}
	R = Q
	T = Q
	goto h
ao:
	if !(u(a4) <= u(d)) {
		Q = r
		a7 = O
		ay = N
		goto ap
	}
	if L == 1 {
		ar = r
		goto aq
	}
	al = r
	am = N
ar:
	an = i(u(am) >> 1)
	a5 = al + an<<2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ck = base.B2i32(u(ao) < u(d))
	if u(ao) < u(d) {
		goto as
	}
	ap = al
at:
	if u(ao) < u(d) {
		goto au
	}
	aq = an
av:
	if aq != 0 {
		al = ap
		am = aq
		goto ar
	}
	ar = ap
aq:
	P = O + 4
	if K == P {
		R = ar
		T = P
		goto h
	}
	as = P
	at = (K - P) >> 2
aw:
	au = i(u(at) >> 1)
	a6 = as + au<<2
	av = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	cl = base.B2i32(u(d) < u(av))
	if u(d) < u(av) {
		goto ax
	}
	aw = a6 + 4
ay:
	if u(d) < u(av) {
		goto az
	}
	ax = at + (au ^ -1)
aA:
	if ax != 0 {
		as = aw
		at = ax
		goto aw
	}
	R = ar
	T = aw
	goto h
as:
	ap = a5 + 4
	goto at
au:
	aq = am + (an ^ -1)
	goto av
ax:
	aw = as
	goto ay
az:
	ax = au
	goto aA
ag:
	az = cn
	goto ah
ai:
	a9 = cp
	goto aj
am:
	cr = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = cr + -1
	c = e
	goto b
U:
	aC = cu
	goto V
W:
	aD = cv
	goto X
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	bs = 32
	bt = base.I64_extend_i32_u(t)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(W)<<(uint(bs)%64) | bt
	n = *I(p.Add(a, v(u(t))+4))
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(n)<<(uint(bs)%64) | bt
	if n == W {
		goto o
	}
	cz = *I(p.Add(a, u(t)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	be = 2
	bf = cz + cA<<(uint(be)%32)
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bf+i(u(n)>>6)&67108860)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+n&255<<(uint(be)%32))), 0, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 109, 1))))
	if cD != 1 {
		aE = n
		goto i
	}
	o = n + 1
aB:
	if W == o {
		goto aC
	}
	bg = 1
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(bf+i(u(o)>>6)&67108860)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+o&255<<2)), 0, 4)))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 109, 1))))
	if cG != bg {
		goto aD
	}
	o = o + bg
	goto aB
aE:
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = dC
	dD = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+24)) = dD
	cH = *I(p.Add(a, v(u(l2))+4))
	h = cH
j:
	bh = 0
	aF = *I(p.Add(a, v(u(b))+28))
	cI = *I(p.Add(a, v(u(l1))+8))
	if aF == cI {
		w = bh
		goto e
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if h == cJ {
		w = bh
		goto e
	}
	bi = *I(p.Add(a, v(u(b))+24))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4)))
	bj = cK + cL<<2
	cM = *I(p.Add(a, v(u(b))+36))
aF:
	cN = *I(p.Add(a, v(u(b))+28))
	X = cN + 1
	*I(p.Add(a, v(u(b))+28)) = X
	if X == cM {
		goto aG
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bj+i(u(X)>>6)&67108860)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+X&255<<2)), 0, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 109, 1))))
	if cQ != 0 {
		goto aF
	}
aG:
	aG = h + 1
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bj+i(u(aF)>>6)&67108860)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR+aF&255<<2)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 156, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 24, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 1824, 4)))
	if bk == 0 {
		h = aG
		goto j
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 104, 2))))
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU+i(u(bl)>>3))), 0, 1))))
	if i(u(cV)>>(uint(bl&7)%32))&1 == 0 {
		h = aG
		goto j
	}
	cW = *I(p.Add(a, u(l2)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bm = 2
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cW+cX<<(uint(bm)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY+h&255<<(uint(bm)%32))), 0, 4)))
	aI = cZ
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 936, 4))) = aH
	c0 = *I(p.Add(a, v(u(aI))+116))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 280, 4)))
	aJ = m.T0[c2].(func(*base.Module, i) i)(m, bn)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 116, 4)))
	c6 = m.T0[c5].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 1 {
		h = aG
		goto j
	}
	aI = aJ
	goto aH
o:
	goto aE
i:
	*I(p.Add(a, v(u(b))+4)) = aE
	goto o
aD:
	aE = o + 0
	goto i
aC:
	aE = W
	goto i
z:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bo = 3
	goto y
C:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = 3
	goto B
}
func Fn29054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, as, c, at, au, q, av, aw, ax, ay, az, aA, aB, aC, R, S i
	var T, A, aD, aE, aF, aG, U, V, aH, d, aI, W, s, aJ, aK, aL i
	var aM, aN, X, Y, aO, aP, aQ, aR, Z, aa, f, w, ab, aS, aT, aU i
	var ac, aV, ad, ae, aW, aX, aY, g, aZ, a0, C, af, a1, D, ag, a2 i
	var E, ah, x, ai, F, aj, ak, al, G, a3, K, L, a4, am, N, a5 i
	var O, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, an, bg, bh, bi, bj i
	var bk, bl, ao, bm, ap, bn, bo, y, bp, aq, bq, br, bs, ar, bt, bu i
	var P, bv, bw, n, bx, by, bz, bA, e, bB, bC, bD, o, bE, bF, bG i
	var bH, t, z, bI, bJ, bK, bL, bM, r i
	var l, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	_, _, _, _, _, _, _ = a7, ba, bn, bx, bz, bC, bI
	Q = 0
	as = m.G0
	c = as - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 174, 1))) = b(Q)
	at = Fn29066(m, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		o = Q
		goto c
	}
	if at != 0 {
		r = 1
		goto d
	}
	q = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	aw = Fn15060(m, l0, 67108864, av, q, q, q, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		o = q
		goto c
	}
	if aw != 0 {
		r = 1
		goto d
	}
	ay = *I(p.Add(a, v(u(l1))+28))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	aA = Fn23147(m, l0, 8, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		o = q
		goto c
	}
	if aA != 0 {
		r = 1
		goto d
	}
	aC = i(*B(p.Add(a, v(u(l1))+24)))
	if aC != 0 {
		r = 0
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	S = 1
	*I(p.Add(a, v(u(l0))+v(k[26]))) = S
	T = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = S
	A = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+124)) = A
	base.MemoryFill(m, c+128, i(0), i(40))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	*I(p.Add(a, v(u(c))+168)) = aD
	*I(p.Add(a, v(u(A))+184)) = c + 124
	aE = Fn29067(m, l0, l1, l2, c+175)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		e = 0
		goto a
	}
	if aE != 0 {
		n = 0
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18367208, 4)))
	if aG != 2 {
		goto l
	}
	U = 0
	f = U
	w = U
g:
	ab = 0
	*B(p.Add(a, v(u(c))+100)) = b(ab)
	*I(p.Add(a, v(u(c))+96)) = ab
	*I(p.Add(a, v(u(c))+92)) = 15060140
	*J(p.Add(a, v(u(c))+84)) = 0
	aS = Fn28764(m, c+84, 1534354, 7)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto m
	}
	aU = *I(p.Add(a, v(u(l0))+1024))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 328, 4)))
	Fn26877(m, l0, c+84, ac, ac+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+1024))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1156, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1160, 4)))
	aX = Fn28764(m, c+84, ae, aW-ae)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		goto n
	}
m:
	g = Fn9626(m, c+68)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = 0
	af = Fn64572(m, a0, 65536, C, C)
	a = m.M
	if af == C {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 1
o:
	a1 = *I(p.Add(a, u(g)))
	D = 0
	ag = Fn64572(m, a1, 2, D, D)
	a = m.M
	if ag == D {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 10801
p:
	a2 = *I(p.Add(a, u(g)))
	E = 0
	ah = Fn64572(m, a2, 128, E, E)
	a = m.M
	if ah == E {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 408
q:
	x = 26
r:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[27]))), 0, 1))))
	if ai == 47 {
		goto i
	}
	if ai == 92 {
		goto i
	}
	F = -1
	aj = x + F
	if aj != F {
		x = aj
		goto r
	}
	ak = F
s:
	al = ak + 505842
	G = 0
	a3 = *I(p.Add(a, u(g)))
	K = Fn64572(m, a3, 64, G, G)
	a = m.M
	if K == G {
		goto t
	}
	if al != 0 {
		goto u
	}
	L = 9359917
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	a4 = Fn9478(m, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = a4
t:
	am = 78161
	N = 0
	a5 = *I(p.Add(a, u(g)))
	O = Fn64572(m, a5, 256, N, N)
	a = m.M
	if O == N {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = am
	a6 = Fn9478(m, am)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = a6
w:
	a7 = Fn9627(m, g, 10801, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto x
	}
	bn = Fn9629(m, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		e = f
		goto a
	}
	y = 6
y:
	bp = i(*B(p.Add(a, v(u(c))+100)))
	if bp != 1 {
		goto z
	}
	aq = 0
	*I(p.Add(a, v(u(c))+96)) = aq
	*B(p.Add(a, v(u(c))+100)) = b(aq)
	bq = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, bq)
	a = m.M
z:
	if y == 6 {
		goto f
	}
	if y == 0 {
		goto A
	}
	t = f
	z = y
j:
	bI = Fn46843(m, c+124)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+1640)) = T
	if R != 2 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+v(k[26]))) = 2
B:
	if t == 0 {
		r = z
		goto d
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	m.T0[bL].(func(*base.Module, i))(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto h
	}
	r = z
d:
	m.G0 = c + 176
	return r & 1
c:
	bE = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if o == 0 {
		goto C
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, o)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto h
	}
C:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
h:
	return 0
D:
	t = n
	z = 1
	goto j
a:
	bB = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn46843(m, c+124)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		o = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = T
	if R != 2 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
E:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	o = e
	goto c
e:
	bx = Fn28317(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		e = n
		goto a
	}
	bz = Fn28314(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		e = n
		goto a
	}
	goto D
k:
	bT = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(c))+56)) = bT
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, v(u(c))+48)) = bU
	bv = *I(p.Add(a, k[28]))
	bV = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = bV
	bW = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(c))) = bW
	Fn29109(m, bv, l0, c+8, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		e = P
		goto a
	}
	n = P
	goto e
l:
	V = 0
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))))
	if aH&1 != 0 {
		f = V
		w = V
		goto g
	}
	d = Fn9012(m, 152)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		e = 0
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = l
	*J(p.Add(a, v(u(d))+16)) = 1099511628032
	W = 18399584
	*I(p.Add(a, v(u(d))+12)) = W
	*I(p.Add(a, v(u(d))+8)) = W
	s = 0
	*I(p.Add(a, v(u(d))+4)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = s
	*I(p.Add(a, v(u(d))+36)) = 4192
	*J(p.Add(a, v(u(d))+44)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = l
	*J(p.Add(a, v(u(d))+72)) = 4294967297
	*I(p.Add(a, u(d))) = 10839732
	*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))) = b(s)
	aJ = *I(p.Add(a, k[29]))
	*I(p.Add(a, v(u(d))+40)) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = s
	*B(p.Add(a, v(u(d))+140)) = b(s)
	*J(p.Add(a, v(u(d))+128)) = l
	aK = 1
	*B(p.Add(a, v(u(d))+122)) = b(aK)
	aL = 257
	*H(p.Add(a, v(u(d))+120)) = h(aL)
	bN = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(c))+112)) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, v(u(c))+104)) = bO
	bP = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+40)) = bP
	bQ = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+32)) = bQ
	aM = Fn29071(m, l0, c+40, c+32, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		e = d
		goto a
	}
	if aM != 0 {
		n = d
		goto e
	}
	X = 0
	Y = *I(p.Add(a, k[28]))
	if Y == X {
		f = d
		w = X
		goto g
	}
	aO = Fn29102(m, Y, l0, d, c+174)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = d
		goto a
	}
	if aO == 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	Fn52178(m, 1037, 1024, c+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		e = d
		goto a
	}
	aR = i(*B(p.Add(a, v(u(c))+174)))
	if aR == 0 {
		n = d
		goto e
	}
	P = d
	goto k
F:
	Z = i(*B(p.Add(a, v(u(c))+174)))
	if Z&1 != 0 {
		goto G
	}
	aa = d
H:
	f = aa
	w = Z
	goto g
G:
	aa = 0
	goto H
I:
	if bi != 0 {
		goto J
	}
	ap = 0
K:
	y = ap
	goto y
b:
	bk = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if bl != 1 {
		goto L
	}
	ao = 0
	*I(p.Add(a, v(u(c))+96)) = ao
	*B(p.Add(a, v(u(c))+100)) = b(ao)
	bm = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, bm)
	a = m.M
L:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	e = f
	goto a
n:
	bc = *I(p.Add(a, v(u(l1))+28))
	Fn43759(m, l0, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = Fn9694(m, c+84)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	an = 1
	bg = *I(p.Add(a, v(u(c))+88))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))))
	bi = Fn26993(m, l0, an, be, bg, (bh^-1)&an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto I
i:
	ak = x
	goto s
x:
	a9 = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn9629(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
u:
	L = al
	goto v
J:
	ap = 6
	goto K
f:
	if w&1 == 0 {
		n = f
		goto e
	}
	P = f
	goto k
A:
	br = Fn28316(m, l0, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		e = f
		goto a
	}
	if br != 0 {
		goto f
	}
	ar = 0
	bt = Fn28312(m, l0, ar)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		e = f
		goto a
	}
	if bt == 0 {
		t = f
		z = ar
		goto j
	}
	goto f
	goto f
}
func Fn29491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d8, c, e, d9, aG, A, ea, eb, bh, ec, h, K, ed, aj, q, Z i
	var aH, aI, bi, bj, bk, ee, ef, aa, y, ab, bl, eg, aJ, bm, bn, bo i
	var eh, bp, bq, ak, ei, ej, ek, br, ac, bs, bt, aK, bu, bv, bw, k i
	var L, el, al, r, ad, aL, aM, bx, by, bz, em, en, ae, z, af, bA i
	var eo, aN, bB, bC, bD, ep, ag, eq, er, es, bE, ah, bF, bG, aO, bH i
	var bI, bJ, et, eu, aP, am, ev, ew, aQ, bK, bL, ex, bM, bN, ey, ez i
	var bO, bP, eA, eB, aR, bQ, eC, eD, an, aS, bR, bS, bT, aT, bU, eE i
	var eF, eG, eH, eI, eJ, g, ao, aU, ap, bV, aV, eK, aq, eL, eM, eN i
	var bW, bX, eO, bY, eP, eQ, eR, eS, C, aW, eT, ar, eU, eV, eW, bZ i
	var b0, eX, b1, eY, eZ, e0, e1, N, b2, b3, b4, e2, e3, e4, e5, e6 i
	var e7, aX, e8, as, e9, fa, fb, b5, b6, fc, b7, fd, fe, ff, fg, O i
	var b8, fh, fi, fj, fk, fl, fm, b9, fn, fo, fp, fq, ca, fr, fs, ft i
	var fu, aY, fv, at, fw, fx, fy, cb, cc, fz, cd, fA, fB, fC, fD, P i
	var ce, aZ, fE, au, fF, fG, fH, cf, cg, fI, ch, fJ, fK, fL, fM, E i
	var a0, fN, av, fO, fP, fQ, ci, cj, fR, ck, fS, fT, fU, fV, F, cl i
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, a1, cm, cn, f8 i
	var co, cp, f9, ga, cq, cr, gb, gc, a2, cs, gd, ge, gf, gg, gh, gi i
	var ct, gj, l, a3, aw, cu, cv, cw, cx, Q, cy, cz, cA, gk, s, gl i
	var t, cB, ax, cC, gm, ay, gn, cD, cE, az, aA, cF, gp, cG, cH, gq i
	var cI, cJ, gr, gs, G, cK, a4, a5, cL, a6, a7, gt, cM, cN, cO, cP i
	var gu, gv, gw, gx, gy, gz, cQ, gA, R, S, gB, n, cR, cS, cT, cU i
	var T, cV, cW, cX, gC, w, gD, x, cY, aB, cZ, gE, aC, gF, c0, c1 i
	var aD, aE, c2, gG, c3, c4, gH, c5, c6, c7, gI, c8, gJ, c9, o, da i
	var db, dc, dd, U, de, df, dg, gK, a8, gL, a9, dh, di, ai, gM, dj i
	var dk, dl, dm, gN, gO, ba, gP, gQ, bb, dn, bc, do, H, dp, bd, be i
	var dq, bf, bg, gR, dr, gS, gT, gU, gV, gW, gX, gY, gZ, aF, g0, g1 i
	var g2, g3, g4, g5, g6, ds, dt, du, dv, dw, dx, g7, g8, g9, dy, dz i
	var dA, ha, V, hb, hc, dB, hd, dC, dD, dE, he, W, hf, hg, dF, dG i
	var dH, hh, hi, hj, dI, dJ, dK, hk, X, hl, hm, dL, hn, dM, dN, dO i
	var ho, Y, hp, hq, dP, dQ, dR, dS, dT, hr, hs, f, dU, dV, dW, dX i
	var dY, dZ i
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI j
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY j
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 j
	var d0, h8, d1, d2, h9, d3, ia, ib, d4, d5, ic, d6, id, d7, ie, ig d
	var ih, ii, ij, ik, il, im d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ep, eC, eG, gf, gn, gp, gq, gw, gF, gG, gH, gM, gU, gW, g3
	_, _, _ = g4, g5, hr
	d8 = m.G0
	c = d8 - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29512(m, c+200, l0, l1, l3, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+40, l2, i(160))
	A = e + 184
	switch aG + -97 {
	case 0, 5, 18:
		goto N
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto O
	case 2:
		goto P
	case 3:
		f = l5
		goto b
	case 4:
		goto Q
	case 8:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	default:
	}
	if aG == 48 {
		goto U
	}
O:
	aF = Fn29535(m, c+24, base.I32_extend8_s(aG))
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841994
	*I(p.Add(a, v(u(c))+12)) = 680942
	*I(p.Add(a, v(u(c))+8)) = 245071
	Fn29536(m, aF, c+8)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 448
	return f
U:
	ds = c + 128
	dt = 48
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dt)), 0, 8))) = h0
	du = 104
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = h1
	dv = 112
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dv)), 0, 8))) = h2
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h3
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h4
	*I(p.Add(a, v(u(c))+56)) = 0
	dw = 4
	*I(p.Add(a, v(u(c))+136)) = dw
	*I(p.Add(a, v(u(c))+72)) = dw
	h5 = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(c))+40)) = h5
	h6 = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(c))+96)) = h6
	h7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+160)) = h7
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 80, 1))))
	if g7 != 1 {
		goto t
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g9 = *I(p.Add(a, v(u(dx))+56))
	if g8 != g9 {
		goto t
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dz = c + 40
	dA = 0
	ha = m.G0
	V = ha - 16
	m.G0 = V
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ie
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*D(p.Add(a, u(V))) = ig
	hb = Fn29370(m, V+8, V)
	a = m.M
	if hb == dA {
		dB = dA
		goto W
	}
	hc = Fn29649(m, dy, dz)
	a = m.M
	dB = hc
W:
	m.G0 = V + 16
	if dB != 0 {
		dR = ds
		goto u
	}
t:
	hd = Fn29563(m, l0)
	a = m.M
	if base.B2i32(hd == 2) == 0 {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dD = c + 40
	dE = 0
	he = m.G0
	W = he - 16
	m.G0 = W
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = ih
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8)))
	*D(p.Add(a, u(W))) = ii
	hf = Fn29370(m, W+8, W)
	a = m.M
	if hf == dE {
		dF = dE
		goto Y
	}
	hg = Fn29649(m, dC, dD)
	a = m.M
	dF = hg
Y:
	m.G0 = W + 16
	if dF != 0 {
		dQ = ds
		goto Z
	}
X:
	dG = c + 192
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 1))))
	if hh != 1 {
		goto v
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	hj = *I(p.Add(a, v(u(dH))+56))
	if hi != hj {
		goto v
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dJ = c + 40
	dK = 0
	hk = m.G0
	X = hk - 16
	m.G0 = X
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ij
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	*D(p.Add(a, u(X))) = ik
	hl = Fn29370(m, X+8, X)
	a = m.M
	if hl == dK {
		dL = dK
		goto aa
	}
	hm = Fn29649(m, dI, dJ)
	a = m.M
	dL = hm
aa:
	m.G0 = X + 16
	if dL != 0 {
		dR = dG
		goto u
	}
v:
	hn = Fn29563(m, l1)
	a = m.M
	if base.B2i32(hn == 2) == 0 {
		goto w
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dN = c + 40
	dO = 0
	ho = m.G0
	Y = ho - 16
	m.G0 = Y
	il = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = il
	im = *D(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	*D(p.Add(a, u(Y))) = im
	hp = Fn29370(m, Y+8, Y)
	a = m.M
	if hp == dO {
		dP = dO
		goto ab
	}
	hq = Fn29649(m, dM, dN)
	a = m.M
	dP = hq
ab:
	m.G0 = Y + 16
	if dP == 0 {
		goto w
	}
	dQ = dG
Z:
	dS = dQ
	dT = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = dT
w:
	hr = Fn29517(m, l5, c+40)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	f = l5
	goto b
N:
	g5 = Fn29528(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	f = l5
	goto b
P:
	gy = Fn29528(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		f = l5
		goto b
	}
	cQ = 1
	*B(p.Add(a, v(u(c))+196)) = b(cQ)
	*B(p.Add(a, v(u(c))+132)) = b(cQ)
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gA != 0 {
		goto ad
	}
	R = e + 8
	S = e + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if gB != 0 {
		goto ae
	}
	n = c + 40
	cR = 0
	cS = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cT = S + cS<<4
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	*J(p.Add(a, u(n))) = hJ
	dZ = 48
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cT+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dZ)), 0, 8))) = hK
	cU = 56
	T = S + cS*cU
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = hL
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(T+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(T+cU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = hO
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hQ
	cV = Fn29539(m, l0)
	a = m.M
	cW = Fn29539(m, l1)
	a = m.M
	cX = cV | cW
	if cX != 0 {
		w = cR
		goto af
	}
	gC = Fn29525(m, R)
	a = m.M
	w = gC
af:
	if cV != 0 {
		x = cR
		goto ag
	}
	gD = Fn29550(m, R)
	a = m.M
	x = gD
ag:
	if cW == 0 {
		goto ah
	}
	cY = 0
	aD = base.B2i32(x == cY)
	aE = cY
l:
	if w != 0 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	c2 = 4
	*I(p.Add(a, v(u(n))+96)) = c2
	*I(p.Add(a, v(u(n))+32)) = c2
m:
	c7 = 4
	gI = *I(p.Add(a, v(u(c))+136))
	if gI == c7 {
		goto ai
	}
	c8 = 1
aj:
	gJ = *I(p.Add(a, v(u(c))+72))
	if gJ == 4 {
		goto ak
	}
	c9 = 1
al:
	bc = 3
	do = c9
am:
	*I(p.Add(a, v(u(c))+24)) = bc
	H = c + 40
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	switch dp + -2 {
	case 0:
		goto an
	case 1:
		bd = 2
		goto y
	default:
		be = dp
	}
ao:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	switch dq + -2 {
	case 0:
		goto ap
	case 1:
		bf = 2
		goto z
	default:
		bg = dq
	}
aq:
	if u(be+-1) < 2 {
		goto ar
	}
	if 1 < u(bg+-1) {
		goto as
	}
ar:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(H))+16)) = gR
as:
	dr = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 1))) = b(base.B2i32(bg != dr))
	*B(p.Add(a, v(u(H))+92)) = b(base.B2i32(be != dr))
	gS = Fn29531(m, c+40, e, bc, do, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		f = l5
		goto b
	}
	gU = Fn29517(m, l5, c+40)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	gh = Fn29528(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		f = l5
		goto b
	}
	ct = 1
	*B(p.Add(a, v(u(c))+196)) = b(ct)
	*B(p.Add(a, v(u(c))+132)) = b(ct)
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gj != 0 {
		f = l5
		goto b
	}
	l = c + 40
	a3 = e + 32
	aw = e + 8
	cu = 0
	cv = Fn29559(m, a3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cw = a3 + cv<<4
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	*J(p.Add(a, u(l))) = hB
	dX = 48
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dX)), 0, 8))) = hC
	cx = 56
	Q = a3 + cv*cx
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = hD
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(Q+dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hE
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = hG
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(Q+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hI
	cy = Fn29539(m, l0)
	a = m.M
	cz = Fn29539(m, l1)
	a = m.M
	cA = cy | cz
	if cA != 0 {
		s = cu
		goto at
	}
	gk = Fn29525(m, aw)
	a = m.M
	s = gk
at:
	if cy != 0 {
		t = cu
		goto au
	}
	gl = Fn29550(m, aw)
	a = m.M
	t = gl
au:
	if cz == 0 {
		goto av
	}
	cB = 0
	az = base.B2i32(t == cB)
	aA = cB
n:
	if s != 0 {
		goto A
	}
	if az == 0 {
		goto A
	}
	cF = 4
	*I(p.Add(a, v(u(l))+96)) = cF
	*I(p.Add(a, v(u(l))+32)) = cF
o:
	gr = *I(p.Add(a, v(u(c))+72))
	gs = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+24)) = 3
	G = c + 40
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	switch cK + -2 {
	case 0:
		goto aw
	case 1:
		a4 = 2
		goto B
	default:
		a5 = cK
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto ay
	case 1:
		a6 = 2
		goto C
	default:
		a7 = cL
	}
az:
	if u(a5+-1) < 2 {
		goto aA
	}
	if 1 < u(a7+-1) {
		goto aB
	}
aA:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = gt
aB:
	cM = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))) = b(base.B2i32(a7 != cM))
	*B(p.Add(a, v(u(G))+92)) = b(base.B2i32(a5 != cM))
	cN = 4
	if gs == cN {
		goto aC
	}
	cO = 1
aD:
	if gr == 4 {
		goto aE
	}
	cP = 1
aF:
	gu = Fn29531(m, c+40, e, 3, cP, l5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		f = l5
		goto b
	}
	gw = Fn29517(m, l5, c+40)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = l5
	goto b
T:
	eI = Fn29513(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn29519(m, l0, l1, c+40, e+32, A, g, l3)
	a = m.M
	ao = c + 136
	aU = c + 72
	ap = *I(p.Add(a, v(u(c))+136))
	bV = *I(p.Add(a, v(u(c))+72))
	if bV != 3 {
		goto aG
	}
	aV = 0
	eK = Fn29551(m, e)
	a = m.M
	if eK != 0 {
		C = aV
		goto f
	}
	aq = e + 8
	eL = Fn29550(m, aq)
	a = m.M
	if eL != 0 {
		C = aV
		goto f
	}
	eM = Fn29552(m, e)
	a = m.M
	if eM == 0 {
		C = aV
		goto f
	}
	eN = Fn29553(m, e)
	a = m.M
	if eN != 0 {
		goto aH
	}
	bW = 0
	bX = Fn29522(m, aq)
	a = m.M
	eO = Fn29526(m, aq)
	a = m.M
	if bX != bW-eO {
		C = bW
		goto f
	}
	if bX != 0 {
		C = 1
		goto f
	}
aH:
	bY = *I(p.Add(a, v(u(e))+12))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 4)))
	eR = Fn29554(m, aq)
	a = m.M
	eS = Fn29555(m, eP, eQ, eR)
	a = m.M
	C = base.B2i32(eS == -1)
f:
	if ap != 3 {
		goto aI
	}
	if C == 0 {
		goto D
	}
	aW = 0
	eT = Fn29553(m, e)
	a = m.M
	if eT != 0 {
		N = aW
		goto g
	}
	ar = e + 8
	eU = Fn29524(m, ar)
	a = m.M
	if eU != 0 {
		N = aW
		goto g
	}
	eV = Fn29556(m, e)
	a = m.M
	if eV == 0 {
		N = aW
		goto g
	}
	eW = Fn29551(m, e)
	a = m.M
	if eW != 0 {
		goto aJ
	}
	bZ = 0
	b0 = Fn29523(m, ar)
	a = m.M
	eX = Fn29525(m, ar)
	a = m.M
	if b0 != bZ-eX {
		N = bZ
		goto g
	}
	if b0 != 0 {
		N = 1
		goto g
	}
aJ:
	b1 = *I(p.Add(a, v(u(e))+16))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 12, 4)))
	e0 = Fn29557(m, ar)
	a = m.M
	e1 = Fn29555(m, eY, eZ, e0)
	a = m.M
	N = base.B2i32(e1 == -1)
g:
	if N == 0 {
		goto D
	}
	b2 = 1
	*I(p.Add(a, v(u(c))+136)) = b2
	*I(p.Add(a, v(u(c))+72)) = b2
c:
	a1 = c + 56
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cn != 3 {
		goto E
	}
	if cm != 3 {
		goto E
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if f8 == 3 {
		goto aK
	}
	co = 5
aL:
	a2 = 4
	cs = co
aM:
	*I(p.Add(a, u(aU))) = a2
	*I(p.Add(a, u(a1))) = cs
	*I(p.Add(a, u(ao))) = a2
aN:
	gd = Fn29527(m, c+40, e, l5)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		f = l5
		goto b
	}
	gf = Fn29517(m, l5, c+40)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = l5
	goto b
R:
	an = c + 40
	aS = e + 32
	bR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4))) = bR
	dU = 48
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(e+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dU)), 0, 8))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*J(p.Add(a, u(an))) = hu
	dV = 112
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dV)), 0, 8))) = hv
	dW = 104
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dW)), 0, 8))) = hw
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(e+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(e+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 120, 8))) = hA
	bS = c + 72
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aT = 1
	bU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT != aT)<<(uint(bU)%32))), 0, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT == aT)<<(uint(bU)%32))), 0, 4))) = bR
	eE = *I(p.Add(a, v(u(c))+72))
	if eE != 2 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+72)) = 1
aO:
	eF = *I(p.Add(a, v(u(c))+136))
	if eF != 2 {
		goto aP
	}
	*I(p.Add(a, v(u(c))+136)) = 1
aP:
	eG = Fn29517(m, l5, c+40)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	f = l5
	goto b
S:
	ea = Fn29513(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = l5
		goto b
	}
	bh = e + 32
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if ec != 1 {
		goto aQ
	}
	h = c + 40
	K = e + 8
	Fn29545(m, h, 4, bh, A)
	a = m.M
	ed = Fn29539(m, l0)
	a = m.M
	aj = Fn29539(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if aj == 0 {
		goto aR
	}
	Z = 0
	if q == Z {
		aI = Z
		goto F
	}
	aa = Z
	y = Z
	ab = Z
aS:
	if y != 1 {
		goto G
	}
	if aa&q != -1 {
		goto G
	}
	bl = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bl
	*I(p.Add(a, v(u(h))+32)) = bl
	eg = 1
	*B(p.Add(a, v(u(h))+20)) = b(eg)
d:
	et = *I(p.Add(a, v(u(c))+72))
	if et != 3 {
		goto aT
	}
	eu = 1
	*B(p.Add(a, v(u(c))+196)) = b(eu)
aT:
	aP = c + 72
	am = c + 136
	ev = *I(p.Add(a, v(u(c))+136))
	if ev != 3 {
		goto aU
	}
	ew = 1
	*B(p.Add(a, v(u(c))+132)) = b(ew)
aU:
	aQ = c + 56
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL != 3 {
		goto H
	}
	if bK != 3 {
		goto H
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ex == 3 {
		goto aV
	}
	bM = 5
aW:
	aR = 4
	bQ = bM
aX:
	*I(p.Add(a, u(aP))) = aR
	*I(p.Add(a, u(aQ))) = bQ
	*I(p.Add(a, u(am))) = aR
aY:
	eC = Fn29517(m, l5, c+40)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	f = l5
	goto b
aQ:
	k = c + 40
	L = e + 20
	Fn29545(m, k, 4, bh, A)
	a = m.M
	el = Fn29539(m, l1)
	a = m.M
	al = Fn29539(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if al == 0 {
		goto aZ
	}
	ad = 0
	if r == ad {
		aM = ad
		goto I
	}
	ae = ad
	z = ad
	af = ad
a0:
	if z != 1 {
		goto J
	}
	if ae&r != -1 {
		goto J
	}
	bA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bA
	*I(p.Add(a, v(u(k))+32)) = bA
	eo = 1
	*B(p.Add(a, v(u(k))+20)) = b(eo)
e:
	goto d
a1:
	ee = Fn29524(m, K)
	a = m.M
	ef = Fn29546(m, K)
	a = m.M
	aa = aH
	y = ee
	ab = ef
	goto aS
F:
	bi = c + 72
	bj = -1
	bk = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI == bj)<<(uint(bk)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI != bj)<<(uint(bk)%32))), 0, 4))) = 1
	goto d
aR:
	aH = Fn29522(m, K)
	a = m.M
	if q != 0-aH {
		goto a1
	}
	aI = aH
	goto F
G:
	if y != -1 {
		goto p
	}
	if q != 1 {
		goto p
	}
	if aa != 1 {
		goto p
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bm = 3
	if ab != -1 {
		goto a2
	}
	bn = aJ
a3:
	if aj != 0 {
		goto a4
	}
	bo = bn
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	goto d
p:
	eh = base.B2i32(q != y)
	if q != y {
		goto K
	}
	if q != aa {
		goto K
	}
	bp = 1
	bq = base.B2i32(y == bp) ^ (aj | base.B2i32(ab != 0))
	ak = bq ^ bp
	if ed|aj != 0 {
		ac = ak
		goto q
	}
	if ab*q != -1 {
		ac = ak
		goto q
	}
	ei = Fn29547(m, K)
	a = m.M
	ej = Fn29548(m, K)
	a = m.M
	if ei*ej != 1 {
		ac = ak
		goto q
	}
	ek = Fn29549(m, K)
	a = m.M
	if ek*ab == -1 {
		goto a6
	}
	br = ak
a7:
	ac = br
q:
	bs = c + 72
	bt = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+ac<<(uint(bt)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+(ac^aK)<<(uint(bt)%32))), 0, 4))) = 2
	goto d
a2:
	bn = bm
	goto a3
a4:
	bo = bm
	goto a5
K:
	if aa != 0 {
		goto a8
	}
	if q != y {
		goto a9
	}
	bu = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bu
	*I(p.Add(a, v(u(h))+32)) = bu
	goto d
a6:
	br = bq
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bv = 1
	if y == bv {
		goto ba
	}
	bw = bv
bb:
	*I(p.Add(a, v(u(h))+32)) = bw
	goto d
ba:
	bw = 2
	goto bb
bc:
	em = Fn29524(m, L)
	a = m.M
	en = Fn29546(m, L)
	a = m.M
	ae = aL
	z = em
	af = en
	goto a0
I:
	bx = c + 72
	by = -1
	bz = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM != by)<<(uint(bz)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM == by)<<(uint(bz)%32))), 0, 4))) = 1
	goto e
aZ:
	aL = Fn29522(m, L)
	a = m.M
	if r != 0-aL {
		goto bc
	}
	aM = aL
	goto I
J:
	if z != -1 {
		goto r
	}
	if r != 1 {
		goto r
	}
	if ae != 1 {
		goto r
	}
	aN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aN
	*B(p.Add(a, v(u(k))+20)) = b(aN)
	bB = 3
	if af != -1 {
		goto bd
	}
	bC = aN
be:
	if al != 0 {
		goto bf
	}
	bD = bC
bg:
	*I(p.Add(a, v(u(k))+32)) = bD
	goto e
r:
	ep = base.B2i32(r != z)
	if r != z {
		goto L
	}
	if r != ae {
		goto L
	}
	ag = base.B2i32(z == 1) ^ (al | base.B2i32(af != 0))
	if el|al != 0 {
		ah = ag
		goto s
	}
	if af*r != -1 {
		ah = ag
		goto s
	}
	eq = Fn29547(m, L)
	a = m.M
	er = Fn29548(m, L)
	a = m.M
	if eq*er != 1 {
		ah = ag
		goto s
	}
	es = Fn29549(m, L)
	a = m.M
	if es*af == -1 {
		goto bh
	}
	bE = ag
bi:
	ah = bE
s:
	bF = c + 72
	bG = 6
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+ah<<(uint(bG)%32))), 0, 4))) = aO
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+(ah^aO)<<(uint(bG)%32))), 0, 4))) = 2
	goto e
bd:
	bC = bB
	goto be
bf:
	bD = bB
	goto bg
L:
	if ae != 0 {
		goto bj
	}
	if r != z {
		goto bk
	}
	bH = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bH
	*I(p.Add(a, v(u(k))+32)) = bH
	goto e
bh:
	bE = ag ^ 1
	goto bi
bj:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bI = 1
	if z == bI {
		goto bl
	}
	bJ = bI
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bJ
	goto e
bl:
	bJ = 2
	goto bm
H:
	bN = bL + -2
	if 2 < u(bN) {
		bO = bK
		goto bn
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2)), 10841532, 4)))
	*I(p.Add(a, u(aP))) = ey
	ez = *I(p.Add(a, u(am)))
	bO = ez
bn:
	bP = bO + -2
	if 2 < u(bP) {
		goto bo
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 10841532, 4)))
	*I(p.Add(a, u(am))) = eA
bo:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eB != 8 {
		goto aY
	}
	aR = 1
	bQ = 4
	goto aX
aV:
	bM = 6
	goto aW
aG:
	if ap != 3 {
		goto bp
	}
	aX = 0
	e8 = Fn29553(m, e)
	a = m.M
	if e8 != 0 {
		O = aX
		goto h
	}
	as = e + 8
	e9 = Fn29524(m, as)
	a = m.M
	if e9 != 0 {
		O = aX
		goto h
	}
	fa = Fn29556(m, e)
	a = m.M
	if fa == 0 {
		O = aX
		goto h
	}
	fb = Fn29551(m, e)
	a = m.M
	if fb != 0 {
		goto bq
	}
	b5 = 0
	b6 = Fn29523(m, as)
	a = m.M
	fc = Fn29525(m, as)
	a = m.M
	if b6 != b5-fc {
		O = b5
		goto h
	}
	if b6 != 0 {
		O = 1
		goto h
	}
bq:
	b7 = *I(p.Add(a, v(u(e))+16))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	ff = Fn29557(m, as)
	a = m.M
	fg = Fn29555(m, fd, fe, ff)
	a = m.M
	O = base.B2i32(fg == -1)
h:
	if O == 0 {
		goto br
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	fj = Fn29554(m, g)
	a = m.M
	fk = Fn29558(m, fh, fi, fj)
	a = m.M
	if fk != 0 {
		goto bs
	}
	fl = 1
	*B(p.Add(a, v(u(c))+196)) = b(fl)
	goto c
aI:
	if C == 0 {
		goto bt
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	e4 = Fn29557(m, g)
	a = m.M
	e5 = Fn29558(m, e2, e3, e4)
	a = m.M
	if e5 != 0 {
		goto bu
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+132)) = b(e6)
	goto c
D:
	b3 = 1
	*B(p.Add(a, v(u(c))+196)) = b(b3)
	*B(p.Add(a, v(u(c))+132)) = b(b3)
	goto c
bt:
	e7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(e7)
	goto c
bu:
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
bp:
	switch bV {
	case 0:
		goto bv
	default:
		goto c
	case 4:
		goto bw
	}
br:
	fm = 1
	*B(p.Add(a, v(u(c))+132)) = b(fm)
	goto c
bs:
	*I(p.Add(a, v(u(c))+136)) = 1
	goto c
bv:
	if ap != 0 {
		goto c
	}
	aZ = 0
	fE = Fn29551(m, e)
	a = m.M
	if fE != 0 {
		E = aZ
		goto i
	}
	au = e + 8
	fF = Fn29550(m, au)
	a = m.M
	if fF != 0 {
		E = aZ
		goto i
	}
	fG = Fn29552(m, e)
	a = m.M
	if fG == 0 {
		E = aZ
		goto i
	}
	fH = Fn29553(m, e)
	a = m.M
	if fH != 0 {
		goto bx
	}
	cf = 0
	cg = Fn29522(m, au)
	a = m.M
	fI = Fn29526(m, au)
	a = m.M
	if cg != cf-fI {
		E = cf
		goto i
	}
	if cg != 0 {
		E = 1
		goto i
	}
bx:
	ch = *I(p.Add(a, v(u(e))+12))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 12, 4)))
	fL = Fn29554(m, au)
	a = m.M
	fM = Fn29555(m, fJ, fK, fL)
	a = m.M
	E = base.B2i32(fM == -1)
i:
	a0 = 0
	fN = Fn29553(m, e)
	a = m.M
	if fN != 0 {
		F = a0
		goto j
	}
	av = e + 8
	fO = Fn29524(m, av)
	a = m.M
	if fO != 0 {
		F = a0
		goto j
	}
	fP = Fn29556(m, e)
	a = m.M
	if fP == 0 {
		F = a0
		goto j
	}
	fQ = Fn29551(m, e)
	a = m.M
	if fQ != 0 {
		goto by
	}
	ci = 0
	cj = Fn29523(m, av)
	a = m.M
	fR = Fn29525(m, av)
	a = m.M
	if cj != ci-fR {
		F = ci
		goto j
	}
	if cj != 0 {
		F = 1
		goto j
	}
by:
	ck = *I(p.Add(a, v(u(e))+16))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4)))
	fU = Fn29557(m, av)
	a = m.M
	fV = Fn29555(m, fS, fT, fU)
	a = m.M
	F = base.B2i32(fV == -1)
j:
	if E != 0 {
		goto bz
	}
	if F == 0 {
		goto c
	}
bz:
	cl = 1
	*I(p.Add(a, v(u(c))+136)) = cl
	*I(p.Add(a, v(u(c))+72)) = cl
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 12, 4)))
	fY = Fn29557(m, g)
	a = m.M
	fZ = Fn29554(m, g)
	a = m.M
	f0 = Fn29558(m, fX, fY, fZ)
	a = m.M
	if f0 != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+72)) = 4
	if E == 0 {
		goto M
	}
	f1 = 1
	*B(p.Add(a, v(u(c))+132)) = b(f1)
M:
	f2 = *I(p.Add(a, v(u(g))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 12, 4)))
	f4 = Fn29554(m, g)
	a = m.M
	f5 = Fn29557(m, g)
	a = m.M
	f6 = Fn29558(m, f3, f4, f5)
	a = m.M
	if f6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 4
	if F == 0 {
		goto c
	}
	f7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(f7)
	goto c
bw:
	if ap != 4 {
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	fp = Fn29554(m, g)
	a = m.M
	fq = Fn29558(m, fn, fo, fp)
	a = m.M
	ca = *I(p.Add(a, v(u(g))+8))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	ft = Fn29557(m, g)
	a = m.M
	fu = Fn29558(m, fr, fs, ft)
	a = m.M
	if fq != 0-fu {
		goto c
	}
	aY = 0
	fv = Fn29551(m, e)
	a = m.M
	if fv != 0 {
		P = aY
		goto k
	}
	at = e + 8
	fw = Fn29550(m, at)
	a = m.M
	if fw != 0 {
		P = aY
		goto k
	}
	fx = Fn29552(m, e)
	a = m.M
	if fx == 0 {
		P = aY
		goto k
	}
	fy = Fn29553(m, e)
	a = m.M
	if fy != 0 {
		goto bA
	}
	cb = 0
	cc = Fn29522(m, at)
	a = m.M
	fz = Fn29526(m, at)
	a = m.M
	if cc != cb-fz {
		P = cb
		goto k
	}
	if cc != 0 {
		P = 1
		goto k
	}
bA:
	cd = *I(p.Add(a, v(u(e))+12))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	fC = Fn29554(m, at)
	a = m.M
	fD = Fn29555(m, fA, fB, fC)
	a = m.M
	P = base.B2i32(fD == -1)
k:
	if P == 0 {
		goto c
	}
	ce = 1
	*I(p.Add(a, v(u(c))+136)) = ce
	*I(p.Add(a, v(u(c))+72)) = ce
	goto c
E:
	cp = cn + -2
	if 2 < u(cp) {
		cq = cm
		goto bB
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 10841532, 4)))
	*I(p.Add(a, u(aU))) = f9
	ga = *I(p.Add(a, u(ao)))
	cq = ga
bB:
	cr = cq + -2
	if 2 < u(cr) {
		goto bC
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(cr<<2)), 10841532, 4)))
	*I(p.Add(a, u(ao))) = gb
bC:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if gc != 8 {
		goto aN
	}
	a2 = 1
	cs = 4
	goto aM
aK:
	co = 6
	goto aL
av:
	ax = Fn29522(m, aw)
	a = m.M
	cC = base.B2i32(t == ax)
	if t != ax {
		az = cC
		aA = ax
		goto n
	}
	if cA^1 == 0 {
		az = cC
		aA = ax
		goto n
	}
	gm = Fn29526(m, aw)
	a = m.M
	if gm*s != -1 {
		az = 1
		aA = t
		goto n
	}
	ay = 1
	gn = base.B2i32(s == ay)
	if s == ay {
		goto bD
	}
	cD = ay
bE:
	*I(p.Add(a, v(u(l))+96)) = cD
	if s == ay {
		goto bF
	}
	cE = 2
bG:
	*I(p.Add(a, v(u(l))+32)) = cE
	goto o
bD:
	cD = 2
	goto bE
bF:
	cE = 1
	goto bG
A:
	if aA*t == -1 {
		goto bH
	}
	gp = base.B2i32(s == -1)
	if s == -1 {
		goto bI
	}
	cG = 2
bJ:
	*I(p.Add(a, v(u(l))+96)) = cG
	if s == -1 {
		goto bK
	}
	cH = 1
bL:
	*I(p.Add(a, v(u(l))+32)) = cH
	goto o
bH:
	gq = base.B2i32(t == -1)
	if t == -1 {
		goto bM
	}
	cI = 2
bN:
	*I(p.Add(a, v(u(l))+96)) = cI
	if t == -1 {
		goto bO
	}
	cJ = 1
bP:
	*I(p.Add(a, v(u(l))+32)) = cJ
	goto o
bI:
	cG = 1
	goto bJ
bK:
	cH = 2
	goto bL
bM:
	cI = 1
	goto bN
bO:
	cJ = 2
	goto bP
B:
	*I(p.Add(a, v(u(G))+32)) = a4
	a5 = a4
	goto ax
aw:
	a4 = 1
	goto B
C:
	*I(p.Add(a, v(u(G))+96)) = a6
	a7 = a6
	goto az
ay:
	a6 = 1
	goto C
aC:
	cO = cN
	goto aD
aE:
	cP = cO
	goto aF
ad:
	gW = Fn29533(m, c+40, e, l5)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn29534(m, l0, l1, c+40, c+444, e, e+8, 4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+444))
	f = gZ
	goto b
ae:
	o = c + 40
	da = 0
	db = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	dc = S + db<<4
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 8)))
	*J(p.Add(a, u(o))) = hR
	dY = 48
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dY)), 0, 8))) = hS
	dd = 56
	U = S + db*dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(U+dd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hT
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(U+dY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = hV
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hW
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hY
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	df = Fn29539(m, l0)
	a = m.M
	dg = Fn29539(m, l1)
	a = m.M
	if df != 0 {
		a8 = da
		goto bQ
	}
	gK = Fn29550(m, R)
	a = m.M
	a8 = gK
bQ:
	if dg != 0 {
		a9 = da
		goto bR
	}
	gL = Fn29524(m, R)
	a = m.M
	a9 = gL
bR:
	dh = 1
	if de == dh {
		goto bS
	}
	di = a9
bT:
	ai = di * de
	gM = base.B2i32(ai == 1)
	if ai == 1 {
		goto bU
	}
	dj = dh
bV:
	if ai != 0 {
		goto bW
	}
	dk = 4
bX:
	*I(p.Add(a, v(u(o))+96)) = dk
	if ai == 1 {
		goto bY
	}
	dl = 2
bZ:
	if ai != 0 {
		goto b0
	}
	dm = 4
b1:
	*I(p.Add(a, v(u(o))+32)) = dm
	if df|base.B2i32(a8 != 0) != 0 {
		goto b2
	}
	gN = Fn29560(m, l0)
	a = m.M
	ba = gN
b3:
	d0 = *D(p.Add(a, u(o)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	d1 = base.F64_sub(d0, h8)
	d2 = *D(p.Add(a, v(u(o))+8))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	d3 = base.F64_sub(d2, h9)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(d1, d1), base.F64_mul(d3, d3))
	if dg|base.B2i32(a9 != 0) != 0 {
		goto b4
	}
	gP = Fn29560(m, l1)
	a = m.M
	ia = *D(p.Add(a, v(u(o))+8))
	ib = *D(p.Add(a, u(o)))
	bb = gP
	d4 = ib
	d5 = ia
b5:
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	d6 = base.F64_sub(d4, ic)
	id = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	d7 = base.F64_sub(d5, id)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(d6, d6), base.F64_mul(d7, d7))
	dn = 4
	bc = dn
	do = dn
	goto am
ah:
	aB = Fn29522(m, R)
	a = m.M
	cZ = base.B2i32(x == aB)
	if x != aB {
		aD = cZ
		aE = aB
		goto l
	}
	if cX^1 == 0 {
		aD = cZ
		aE = aB
		goto l
	}
	gE = Fn29526(m, R)
	a = m.M
	if gE*w != -1 {
		aD = 1
		aE = x
		goto l
	}
	aC = 1
	gF = base.B2i32(w == aC)
	if w == aC {
		goto b6
	}
	c0 = aC
b7:
	*I(p.Add(a, v(u(n))+96)) = c0
	if w == aC {
		goto b8
	}
	c1 = 2
b9:
	*I(p.Add(a, v(u(n))+32)) = c1
	goto m
b6:
	c0 = 2
	goto b7
b8:
	c1 = 1
	goto b9
x:
	if aE*x == -1 {
		goto ca
	}
	gG = base.B2i32(w == -1)
	if w == -1 {
		goto cb
	}
	c3 = 2
cc:
	*I(p.Add(a, v(u(n))+96)) = c3
	if w == -1 {
		goto cd
	}
	c4 = 1
ce:
	*I(p.Add(a, v(u(n))+32)) = c4
	goto m
ca:
	gH = base.B2i32(x == -1)
	if x == -1 {
		goto cf
	}
	c5 = 2
cg:
	*I(p.Add(a, v(u(n))+96)) = c5
	if x == -1 {
		goto ch
	}
	c6 = 1
ci:
	*I(p.Add(a, v(u(n))+32)) = c6
	goto m
cb:
	c3 = 1
	goto cc
cd:
	c4 = 2
	goto ce
cf:
	c5 = 1
	goto cg
ch:
	c6 = 2
	goto ci
ai:
	c8 = c7
	goto aj
ak:
	c9 = c8
	goto al
bS:
	di = a8
	goto bT
bU:
	dj = 2
	goto bV
bW:
	dk = dj
	goto bX
bY:
	dl = 1
	goto bZ
b0:
	dm = dl
	goto b1
b2:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ba = gO
	goto b3
b4:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bb = gQ
	d4 = d0
	d5 = d2
	goto b5
y:
	*I(p.Add(a, v(u(H))+32)) = bd
	be = bd
	goto ao
an:
	bd = 1
	goto y
z:
	*I(p.Add(a, v(u(H))+96)) = bf
	bg = bf
	goto aq
ap:
	bf = 1
	goto z
V:
	g2 = i(m.ExcTag)
	hZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 10840972
	g3 = Fn7946(m, aF+4)
	a = m.M
	g4 = Fn8959(m, aF)
	a = m.M
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(hZ)
		m.ExcPending = 1
	}
	goto a
u:
	dS = dR
	dT = 1
	goto ac
}
func Fn29978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*I(p.Add(a, v(u(c))+4)) = 724147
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
	fn = Fn30014(m, c+32, e, aV, cW, l5)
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
	eZ = Fn30014(m, c+32, e, 3, cn, l5)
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
	eJ = Fn30010(m, c+32, e, l5)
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
	fr = Fn30016(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn30017(m, l0, l1, c+32, c+460, e, e+8, 4)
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
func Fn30730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d8, c, e, d9, aG, A, ea, eb, bh, ec, h, K, ed, aj, q, Z i
	var aH, aI, bi, bj, bk, ee, ef, aa, y, ab, bl, eg, aJ, bm, bn, bo i
	var eh, bp, bq, ak, ei, ej, ek, br, ac, bs, bt, aK, bu, bv, bw, k i
	var L, el, al, r, ad, aL, aM, bx, by, bz, em, en, ae, z, af, bA i
	var eo, aN, bB, bC, bD, ep, ag, eq, er, es, bE, ah, bF, bG, aO, bH i
	var bI, bJ, et, eu, aP, am, ev, ew, aQ, bK, bL, ex, bM, bN, ey, ez i
	var bO, bP, eA, eB, aR, bQ, eC, eD, an, aS, bR, bS, bT, aT, bU, eE i
	var eF, eG, eH, eI, eJ, g, ao, aU, ap, bV, aV, eK, aq, eL, eM, eN i
	var bW, bX, eO, bY, eP, eQ, eR, eS, C, aW, eT, ar, eU, eV, eW, bZ i
	var b0, eX, b1, eY, eZ, e0, e1, N, b2, b3, b4, e2, e3, e4, e5, e6 i
	var e7, aX, e8, as, e9, fa, fb, b5, b6, fc, b7, fd, fe, ff, fg, O i
	var b8, fh, fi, fj, fk, fl, fm, b9, fn, fo, fp, fq, ca, fr, fs, ft i
	var fu, aY, fv, at, fw, fx, fy, cb, cc, fz, cd, fA, fB, fC, fD, P i
	var ce, aZ, fE, au, fF, fG, fH, cf, cg, fI, ch, fJ, fK, fL, fM, E i
	var a0, fN, av, fO, fP, fQ, ci, cj, fR, ck, fS, fT, fU, fV, F, cl i
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, a1, cm, cn, f8 i
	var co, cp, f9, ga, cq, cr, gb, gc, a2, cs, gd, ge, gf, gg, gh, gi i
	var ct, gj, l, a3, aw, cu, cv, cw, cx, Q, cy, cz, cA, gk, s, gl i
	var t, cB, ax, cC, gm, ay, gn, cD, cE, az, aA, cF, gp, cG, cH, gq i
	var cI, cJ, gr, gs, G, cK, a4, a5, cL, a6, a7, gt, cM, cN, cO, cP i
	var gu, gv, gw, gx, gy, gz, cQ, gA, R, S, gB, n, cR, cS, cT, cU i
	var T, cV, cW, cX, gC, w, gD, x, cY, aB, cZ, gE, aC, gF, c0, c1 i
	var aD, aE, c2, gG, c3, c4, gH, c5, c6, c7, gI, c8, gJ, c9, o, da i
	var db, dc, dd, U, de, df, dg, gK, a8, gL, a9, dh, di, ai, gM, dj i
	var dk, dl, dm, gN, gO, ba, gP, gQ, bb, dn, bc, do, H, dp, bd, be i
	var dq, bf, bg, gR, dr, gS, gT, gU, gV, gW, gX, gY, gZ, aF, g0, g1 i
	var g2, g3, g4, g5, g6, ds, dt, du, dv, dw, dx, g7, g8, g9, dy, dz i
	var dA, ha, V, hb, hc, dB, hd, dC, dD, dE, he, W, hf, hg, dF, dG i
	var dH, hh, hi, hj, dI, dJ, dK, hk, X, hl, hm, dL, hn, dM, dN, dO i
	var ho, Y, hp, hq, dP, dQ, dR, dS, dT, hr, hs, f, dU, dV, dW, dX i
	var dY, dZ i
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI j
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY j
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 j
	var d0, h8, d1, d2, h9, d3, ia, ib, d4, d5, ic, d6, id, d7, ie, ig d
	var ih, ii, ij, ik, il, im d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ep, eC, eG, gf, gn, gp, gq, gw, gF, gG, gH, gM, gU, gW, g3
	_, _, _ = g4, g5, hr
	d8 = m.G0
	c = d8 - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29512(m, c+200, l0, l1, l3, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+40, l2, i(160))
	A = e + 184
	switch aG + -97 {
	case 0, 5, 18:
		goto N
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto O
	case 2:
		goto P
	case 3:
		f = l5
		goto b
	case 4:
		goto Q
	case 8:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	default:
	}
	if aG == 48 {
		goto U
	}
O:
	aF = Fn29535(m, c+24, base.I32_extend8_s(aG))
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841994
	*I(p.Add(a, v(u(c))+12)) = 676158
	*I(p.Add(a, v(u(c))+8)) = 245071
	Fn29536(m, aF, c+8)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 448
	return f
U:
	ds = c + 128
	dt = 48
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dt)), 0, 8))) = h0
	du = 104
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = h1
	dv = 112
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dv)), 0, 8))) = h2
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h3
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h4
	*I(p.Add(a, v(u(c))+56)) = 0
	dw = 4
	*I(p.Add(a, v(u(c))+136)) = dw
	*I(p.Add(a, v(u(c))+72)) = dw
	h5 = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(c))+40)) = h5
	h6 = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(c))+96)) = h6
	h7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+160)) = h7
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 80, 1))))
	if g7 != 1 {
		goto t
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g9 = *I(p.Add(a, v(u(dx))+56))
	if g8 != g9 {
		goto t
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dz = c + 40
	dA = 0
	ha = m.G0
	V = ha - 16
	m.G0 = V
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ie
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*D(p.Add(a, u(V))) = ig
	hb = Fn29370(m, V+8, V)
	a = m.M
	if hb == dA {
		dB = dA
		goto W
	}
	hc = Fn29649(m, dy, dz)
	a = m.M
	dB = hc
W:
	m.G0 = V + 16
	if dB != 0 {
		dR = ds
		goto u
	}
t:
	hd = Fn29563(m, l0)
	a = m.M
	if base.B2i32(hd == 2) == 0 {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dD = c + 40
	dE = 0
	he = m.G0
	W = he - 16
	m.G0 = W
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = ih
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8)))
	*D(p.Add(a, u(W))) = ii
	hf = Fn29370(m, W+8, W)
	a = m.M
	if hf == dE {
		dF = dE
		goto Y
	}
	hg = Fn29649(m, dC, dD)
	a = m.M
	dF = hg
Y:
	m.G0 = W + 16
	if dF != 0 {
		dQ = ds
		goto Z
	}
X:
	dG = c + 192
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 1))))
	if hh != 1 {
		goto v
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	hj = *I(p.Add(a, v(u(dH))+56))
	if hi != hj {
		goto v
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dJ = c + 40
	dK = 0
	hk = m.G0
	X = hk - 16
	m.G0 = X
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ij
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	*D(p.Add(a, u(X))) = ik
	hl = Fn29370(m, X+8, X)
	a = m.M
	if hl == dK {
		dL = dK
		goto aa
	}
	hm = Fn29649(m, dI, dJ)
	a = m.M
	dL = hm
aa:
	m.G0 = X + 16
	if dL != 0 {
		dR = dG
		goto u
	}
v:
	hn = Fn29563(m, l1)
	a = m.M
	if base.B2i32(hn == 2) == 0 {
		goto w
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dN = c + 40
	dO = 0
	ho = m.G0
	Y = ho - 16
	m.G0 = Y
	il = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = il
	im = *D(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	*D(p.Add(a, u(Y))) = im
	hp = Fn29370(m, Y+8, Y)
	a = m.M
	if hp == dO {
		dP = dO
		goto ab
	}
	hq = Fn29649(m, dM, dN)
	a = m.M
	dP = hq
ab:
	m.G0 = Y + 16
	if dP == 0 {
		goto w
	}
	dQ = dG
Z:
	dS = dQ
	dT = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = dT
w:
	hr = Fn29517(m, l5, c+40)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	f = l5
	goto b
N:
	g5 = Fn29528(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	f = l5
	goto b
P:
	gy = Fn29528(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		f = l5
		goto b
	}
	cQ = 1
	*B(p.Add(a, v(u(c))+196)) = b(cQ)
	*B(p.Add(a, v(u(c))+132)) = b(cQ)
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gA != 0 {
		goto ad
	}
	R = e + 8
	S = e + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if gB != 0 {
		goto ae
	}
	n = c + 40
	cR = 0
	cS = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cT = S + cS<<4
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	*J(p.Add(a, u(n))) = hJ
	dZ = 48
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cT+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dZ)), 0, 8))) = hK
	cU = 56
	T = S + cS*cU
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = hL
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(T+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(T+cU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = hO
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hQ
	cV = Fn29539(m, l0)
	a = m.M
	cW = Fn29539(m, l1)
	a = m.M
	cX = cV | cW
	if cX != 0 {
		w = cR
		goto af
	}
	gC = Fn29525(m, R)
	a = m.M
	w = gC
af:
	if cV != 0 {
		x = cR
		goto ag
	}
	gD = Fn29550(m, R)
	a = m.M
	x = gD
ag:
	if cW == 0 {
		goto ah
	}
	cY = 0
	aD = base.B2i32(x == cY)
	aE = cY
l:
	if w != 0 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	c2 = 4
	*I(p.Add(a, v(u(n))+96)) = c2
	*I(p.Add(a, v(u(n))+32)) = c2
m:
	c7 = 4
	gI = *I(p.Add(a, v(u(c))+136))
	if gI == c7 {
		goto ai
	}
	c8 = 1
aj:
	gJ = *I(p.Add(a, v(u(c))+72))
	if gJ == 4 {
		goto ak
	}
	c9 = 1
al:
	bc = 3
	do = c9
am:
	*I(p.Add(a, v(u(c))+24)) = bc
	H = c + 40
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	switch dp + -2 {
	case 0:
		goto an
	case 1:
		bd = 2
		goto y
	default:
		be = dp
	}
ao:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	switch dq + -2 {
	case 0:
		goto ap
	case 1:
		bf = 2
		goto z
	default:
		bg = dq
	}
aq:
	if u(be+-1) < 2 {
		goto ar
	}
	if 1 < u(bg+-1) {
		goto as
	}
ar:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(H))+16)) = gR
as:
	dr = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 1))) = b(base.B2i32(bg != dr))
	*B(p.Add(a, v(u(H))+92)) = b(base.B2i32(be != dr))
	gS = Fn30734(m, c+40, e, bc, do, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		f = l5
		goto b
	}
	gU = Fn29517(m, l5, c+40)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	gh = Fn29528(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		f = l5
		goto b
	}
	ct = 1
	*B(p.Add(a, v(u(c))+196)) = b(ct)
	*B(p.Add(a, v(u(c))+132)) = b(ct)
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gj != 0 {
		f = l5
		goto b
	}
	l = c + 40
	a3 = e + 32
	aw = e + 8
	cu = 0
	cv = Fn29559(m, a3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cw = a3 + cv<<4
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	*J(p.Add(a, u(l))) = hB
	dX = 48
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dX)), 0, 8))) = hC
	cx = 56
	Q = a3 + cv*cx
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = hD
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(Q+dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hE
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = hG
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(Q+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hI
	cy = Fn29539(m, l0)
	a = m.M
	cz = Fn29539(m, l1)
	a = m.M
	cA = cy | cz
	if cA != 0 {
		s = cu
		goto at
	}
	gk = Fn29525(m, aw)
	a = m.M
	s = gk
at:
	if cy != 0 {
		t = cu
		goto au
	}
	gl = Fn29550(m, aw)
	a = m.M
	t = gl
au:
	if cz == 0 {
		goto av
	}
	cB = 0
	az = base.B2i32(t == cB)
	aA = cB
n:
	if s != 0 {
		goto A
	}
	if az == 0 {
		goto A
	}
	cF = 4
	*I(p.Add(a, v(u(l))+96)) = cF
	*I(p.Add(a, v(u(l))+32)) = cF
o:
	gr = *I(p.Add(a, v(u(c))+72))
	gs = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+24)) = 3
	G = c + 40
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	switch cK + -2 {
	case 0:
		goto aw
	case 1:
		a4 = 2
		goto B
	default:
		a5 = cK
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto ay
	case 1:
		a6 = 2
		goto C
	default:
		a7 = cL
	}
az:
	if u(a5+-1) < 2 {
		goto aA
	}
	if 1 < u(a7+-1) {
		goto aB
	}
aA:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = gt
aB:
	cM = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))) = b(base.B2i32(a7 != cM))
	*B(p.Add(a, v(u(G))+92)) = b(base.B2i32(a5 != cM))
	cN = 4
	if gs == cN {
		goto aC
	}
	cO = 1
aD:
	if gr == 4 {
		goto aE
	}
	cP = 1
aF:
	gu = Fn30734(m, c+40, e, 3, cP, l5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		f = l5
		goto b
	}
	gw = Fn29517(m, l5, c+40)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = l5
	goto b
T:
	eI = Fn29513(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn29519(m, l0, l1, c+40, e+32, A, g, l3)
	a = m.M
	ao = c + 136
	aU = c + 72
	ap = *I(p.Add(a, v(u(c))+136))
	bV = *I(p.Add(a, v(u(c))+72))
	if bV != 3 {
		goto aG
	}
	aV = 0
	eK = Fn29551(m, e)
	a = m.M
	if eK != 0 {
		C = aV
		goto f
	}
	aq = e + 8
	eL = Fn29550(m, aq)
	a = m.M
	if eL != 0 {
		C = aV
		goto f
	}
	eM = Fn29552(m, e)
	a = m.M
	if eM == 0 {
		C = aV
		goto f
	}
	eN = Fn29553(m, e)
	a = m.M
	if eN != 0 {
		goto aH
	}
	bW = 0
	bX = Fn29522(m, aq)
	a = m.M
	eO = Fn29526(m, aq)
	a = m.M
	if bX != bW-eO {
		C = bW
		goto f
	}
	if bX != 0 {
		C = 1
		goto f
	}
aH:
	bY = *I(p.Add(a, v(u(e))+12))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 4)))
	eR = Fn29554(m, aq)
	a = m.M
	eS = Fn29555(m, eP, eQ, eR)
	a = m.M
	C = base.B2i32(eS == -1)
f:
	if ap != 3 {
		goto aI
	}
	if C == 0 {
		goto D
	}
	aW = 0
	eT = Fn29553(m, e)
	a = m.M
	if eT != 0 {
		N = aW
		goto g
	}
	ar = e + 8
	eU = Fn29524(m, ar)
	a = m.M
	if eU != 0 {
		N = aW
		goto g
	}
	eV = Fn29556(m, e)
	a = m.M
	if eV == 0 {
		N = aW
		goto g
	}
	eW = Fn29551(m, e)
	a = m.M
	if eW != 0 {
		goto aJ
	}
	bZ = 0
	b0 = Fn29523(m, ar)
	a = m.M
	eX = Fn29525(m, ar)
	a = m.M
	if b0 != bZ-eX {
		N = bZ
		goto g
	}
	if b0 != 0 {
		N = 1
		goto g
	}
aJ:
	b1 = *I(p.Add(a, v(u(e))+16))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 12, 4)))
	e0 = Fn29557(m, ar)
	a = m.M
	e1 = Fn29555(m, eY, eZ, e0)
	a = m.M
	N = base.B2i32(e1 == -1)
g:
	if N == 0 {
		goto D
	}
	b2 = 1
	*I(p.Add(a, v(u(c))+136)) = b2
	*I(p.Add(a, v(u(c))+72)) = b2
c:
	a1 = c + 56
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cn != 3 {
		goto E
	}
	if cm != 3 {
		goto E
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if f8 == 3 {
		goto aK
	}
	co = 5
aL:
	a2 = 4
	cs = co
aM:
	*I(p.Add(a, u(aU))) = a2
	*I(p.Add(a, u(a1))) = cs
	*I(p.Add(a, u(ao))) = a2
aN:
	gd = Fn30732(m, c+40, e, l5)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		f = l5
		goto b
	}
	gf = Fn29517(m, l5, c+40)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = l5
	goto b
R:
	an = c + 40
	aS = e + 32
	bR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4))) = bR
	dU = 48
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(e+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dU)), 0, 8))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*J(p.Add(a, u(an))) = hu
	dV = 112
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dV)), 0, 8))) = hv
	dW = 104
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dW)), 0, 8))) = hw
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(e+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(e+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 120, 8))) = hA
	bS = c + 72
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aT = 1
	bU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT != aT)<<(uint(bU)%32))), 0, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT == aT)<<(uint(bU)%32))), 0, 4))) = bR
	eE = *I(p.Add(a, v(u(c))+72))
	if eE != 2 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+72)) = 1
aO:
	eF = *I(p.Add(a, v(u(c))+136))
	if eF != 2 {
		goto aP
	}
	*I(p.Add(a, v(u(c))+136)) = 1
aP:
	eG = Fn29517(m, l5, c+40)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	f = l5
	goto b
S:
	ea = Fn29513(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = l5
		goto b
	}
	bh = e + 32
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if ec != 1 {
		goto aQ
	}
	h = c + 40
	K = e + 8
	Fn29545(m, h, 4, bh, A)
	a = m.M
	ed = Fn29539(m, l0)
	a = m.M
	aj = Fn29539(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if aj == 0 {
		goto aR
	}
	Z = 0
	if q == Z {
		aI = Z
		goto F
	}
	aa = Z
	y = Z
	ab = Z
aS:
	if y != 1 {
		goto G
	}
	if aa&q != -1 {
		goto G
	}
	bl = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bl
	*I(p.Add(a, v(u(h))+32)) = bl
	eg = 1
	*B(p.Add(a, v(u(h))+20)) = b(eg)
d:
	et = *I(p.Add(a, v(u(c))+72))
	if et != 3 {
		goto aT
	}
	eu = 1
	*B(p.Add(a, v(u(c))+196)) = b(eu)
aT:
	aP = c + 72
	am = c + 136
	ev = *I(p.Add(a, v(u(c))+136))
	if ev != 3 {
		goto aU
	}
	ew = 1
	*B(p.Add(a, v(u(c))+132)) = b(ew)
aU:
	aQ = c + 56
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL != 3 {
		goto H
	}
	if bK != 3 {
		goto H
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ex == 3 {
		goto aV
	}
	bM = 5
aW:
	aR = 4
	bQ = bM
aX:
	*I(p.Add(a, u(aP))) = aR
	*I(p.Add(a, u(aQ))) = bQ
	*I(p.Add(a, u(am))) = aR
aY:
	eC = Fn29517(m, l5, c+40)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	f = l5
	goto b
aQ:
	k = c + 40
	L = e + 20
	Fn29545(m, k, 4, bh, A)
	a = m.M
	el = Fn29539(m, l1)
	a = m.M
	al = Fn29539(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if al == 0 {
		goto aZ
	}
	ad = 0
	if r == ad {
		aM = ad
		goto I
	}
	ae = ad
	z = ad
	af = ad
a0:
	if z != 1 {
		goto J
	}
	if ae&r != -1 {
		goto J
	}
	bA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bA
	*I(p.Add(a, v(u(k))+32)) = bA
	eo = 1
	*B(p.Add(a, v(u(k))+20)) = b(eo)
e:
	goto d
a1:
	ee = Fn29524(m, K)
	a = m.M
	ef = Fn29546(m, K)
	a = m.M
	aa = aH
	y = ee
	ab = ef
	goto aS
F:
	bi = c + 72
	bj = -1
	bk = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI == bj)<<(uint(bk)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI != bj)<<(uint(bk)%32))), 0, 4))) = 1
	goto d
aR:
	aH = Fn29522(m, K)
	a = m.M
	if q != 0-aH {
		goto a1
	}
	aI = aH
	goto F
G:
	if y != -1 {
		goto p
	}
	if q != 1 {
		goto p
	}
	if aa != 1 {
		goto p
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bm = 3
	if ab != -1 {
		goto a2
	}
	bn = aJ
a3:
	if aj != 0 {
		goto a4
	}
	bo = bn
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	goto d
p:
	eh = base.B2i32(q != y)
	if q != y {
		goto K
	}
	if q != aa {
		goto K
	}
	bp = 1
	bq = base.B2i32(y == bp) ^ (aj | base.B2i32(ab != 0))
	ak = bq ^ bp
	if ed|aj != 0 {
		ac = ak
		goto q
	}
	if ab*q != -1 {
		ac = ak
		goto q
	}
	ei = Fn29547(m, K)
	a = m.M
	ej = Fn29548(m, K)
	a = m.M
	if ei*ej != 1 {
		ac = ak
		goto q
	}
	ek = Fn29549(m, K)
	a = m.M
	if ek*ab == -1 {
		goto a6
	}
	br = ak
a7:
	ac = br
q:
	bs = c + 72
	bt = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+ac<<(uint(bt)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+(ac^aK)<<(uint(bt)%32))), 0, 4))) = 2
	goto d
a2:
	bn = bm
	goto a3
a4:
	bo = bm
	goto a5
K:
	if aa != 0 {
		goto a8
	}
	if q != y {
		goto a9
	}
	bu = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bu
	*I(p.Add(a, v(u(h))+32)) = bu
	goto d
a6:
	br = bq
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bv = 1
	if y == bv {
		goto ba
	}
	bw = bv
bb:
	*I(p.Add(a, v(u(h))+32)) = bw
	goto d
ba:
	bw = 2
	goto bb
bc:
	em = Fn29524(m, L)
	a = m.M
	en = Fn29546(m, L)
	a = m.M
	ae = aL
	z = em
	af = en
	goto a0
I:
	bx = c + 72
	by = -1
	bz = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM != by)<<(uint(bz)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM == by)<<(uint(bz)%32))), 0, 4))) = 1
	goto e
aZ:
	aL = Fn29522(m, L)
	a = m.M
	if r != 0-aL {
		goto bc
	}
	aM = aL
	goto I
J:
	if z != -1 {
		goto r
	}
	if r != 1 {
		goto r
	}
	if ae != 1 {
		goto r
	}
	aN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aN
	*B(p.Add(a, v(u(k))+20)) = b(aN)
	bB = 3
	if af != -1 {
		goto bd
	}
	bC = aN
be:
	if al != 0 {
		goto bf
	}
	bD = bC
bg:
	*I(p.Add(a, v(u(k))+32)) = bD
	goto e
r:
	ep = base.B2i32(r != z)
	if r != z {
		goto L
	}
	if r != ae {
		goto L
	}
	ag = base.B2i32(z == 1) ^ (al | base.B2i32(af != 0))
	if el|al != 0 {
		ah = ag
		goto s
	}
	if af*r != -1 {
		ah = ag
		goto s
	}
	eq = Fn29547(m, L)
	a = m.M
	er = Fn29548(m, L)
	a = m.M
	if eq*er != 1 {
		ah = ag
		goto s
	}
	es = Fn29549(m, L)
	a = m.M
	if es*af == -1 {
		goto bh
	}
	bE = ag
bi:
	ah = bE
s:
	bF = c + 72
	bG = 6
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+ah<<(uint(bG)%32))), 0, 4))) = aO
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+(ah^aO)<<(uint(bG)%32))), 0, 4))) = 2
	goto e
bd:
	bC = bB
	goto be
bf:
	bD = bB
	goto bg
L:
	if ae != 0 {
		goto bj
	}
	if r != z {
		goto bk
	}
	bH = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bH
	*I(p.Add(a, v(u(k))+32)) = bH
	goto e
bh:
	bE = ag ^ 1
	goto bi
bj:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bI = 1
	if z == bI {
		goto bl
	}
	bJ = bI
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bJ
	goto e
bl:
	bJ = 2
	goto bm
H:
	bN = bL + -2
	if 2 < u(bN) {
		bO = bK
		goto bn
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2)), 10842596, 4)))
	*I(p.Add(a, u(aP))) = ey
	ez = *I(p.Add(a, u(am)))
	bO = ez
bn:
	bP = bO + -2
	if 2 < u(bP) {
		goto bo
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 10842596, 4)))
	*I(p.Add(a, u(am))) = eA
bo:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eB != 8 {
		goto aY
	}
	aR = 1
	bQ = 4
	goto aX
aV:
	bM = 6
	goto aW
aG:
	if ap != 3 {
		goto bp
	}
	aX = 0
	e8 = Fn29553(m, e)
	a = m.M
	if e8 != 0 {
		O = aX
		goto h
	}
	as = e + 8
	e9 = Fn29524(m, as)
	a = m.M
	if e9 != 0 {
		O = aX
		goto h
	}
	fa = Fn29556(m, e)
	a = m.M
	if fa == 0 {
		O = aX
		goto h
	}
	fb = Fn29551(m, e)
	a = m.M
	if fb != 0 {
		goto bq
	}
	b5 = 0
	b6 = Fn29523(m, as)
	a = m.M
	fc = Fn29525(m, as)
	a = m.M
	if b6 != b5-fc {
		O = b5
		goto h
	}
	if b6 != 0 {
		O = 1
		goto h
	}
bq:
	b7 = *I(p.Add(a, v(u(e))+16))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	ff = Fn29557(m, as)
	a = m.M
	fg = Fn29555(m, fd, fe, ff)
	a = m.M
	O = base.B2i32(fg == -1)
h:
	if O == 0 {
		goto br
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	fj = Fn29554(m, g)
	a = m.M
	fk = Fn29558(m, fh, fi, fj)
	a = m.M
	if fk != 0 {
		goto bs
	}
	fl = 1
	*B(p.Add(a, v(u(c))+196)) = b(fl)
	goto c
aI:
	if C == 0 {
		goto bt
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	e4 = Fn29557(m, g)
	a = m.M
	e5 = Fn29558(m, e2, e3, e4)
	a = m.M
	if e5 != 0 {
		goto bu
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+132)) = b(e6)
	goto c
D:
	b3 = 1
	*B(p.Add(a, v(u(c))+196)) = b(b3)
	*B(p.Add(a, v(u(c))+132)) = b(b3)
	goto c
bt:
	e7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(e7)
	goto c
bu:
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
bp:
	switch bV {
	case 0:
		goto bv
	default:
		goto c
	case 4:
		goto bw
	}
br:
	fm = 1
	*B(p.Add(a, v(u(c))+132)) = b(fm)
	goto c
bs:
	*I(p.Add(a, v(u(c))+136)) = 1
	goto c
bv:
	if ap != 0 {
		goto c
	}
	aZ = 0
	fE = Fn29551(m, e)
	a = m.M
	if fE != 0 {
		E = aZ
		goto i
	}
	au = e + 8
	fF = Fn29550(m, au)
	a = m.M
	if fF != 0 {
		E = aZ
		goto i
	}
	fG = Fn29552(m, e)
	a = m.M
	if fG == 0 {
		E = aZ
		goto i
	}
	fH = Fn29553(m, e)
	a = m.M
	if fH != 0 {
		goto bx
	}
	cf = 0
	cg = Fn29522(m, au)
	a = m.M
	fI = Fn29526(m, au)
	a = m.M
	if cg != cf-fI {
		E = cf
		goto i
	}
	if cg != 0 {
		E = 1
		goto i
	}
bx:
	ch = *I(p.Add(a, v(u(e))+12))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 12, 4)))
	fL = Fn29554(m, au)
	a = m.M
	fM = Fn29555(m, fJ, fK, fL)
	a = m.M
	E = base.B2i32(fM == -1)
i:
	a0 = 0
	fN = Fn29553(m, e)
	a = m.M
	if fN != 0 {
		F = a0
		goto j
	}
	av = e + 8
	fO = Fn29524(m, av)
	a = m.M
	if fO != 0 {
		F = a0
		goto j
	}
	fP = Fn29556(m, e)
	a = m.M
	if fP == 0 {
		F = a0
		goto j
	}
	fQ = Fn29551(m, e)
	a = m.M
	if fQ != 0 {
		goto by
	}
	ci = 0
	cj = Fn29523(m, av)
	a = m.M
	fR = Fn29525(m, av)
	a = m.M
	if cj != ci-fR {
		F = ci
		goto j
	}
	if cj != 0 {
		F = 1
		goto j
	}
by:
	ck = *I(p.Add(a, v(u(e))+16))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4)))
	fU = Fn29557(m, av)
	a = m.M
	fV = Fn29555(m, fS, fT, fU)
	a = m.M
	F = base.B2i32(fV == -1)
j:
	if E != 0 {
		goto bz
	}
	if F == 0 {
		goto c
	}
bz:
	cl = 1
	*I(p.Add(a, v(u(c))+136)) = cl
	*I(p.Add(a, v(u(c))+72)) = cl
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 12, 4)))
	fY = Fn29557(m, g)
	a = m.M
	fZ = Fn29554(m, g)
	a = m.M
	f0 = Fn29558(m, fX, fY, fZ)
	a = m.M
	if f0 != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+72)) = 4
	if E == 0 {
		goto M
	}
	f1 = 1
	*B(p.Add(a, v(u(c))+132)) = b(f1)
M:
	f2 = *I(p.Add(a, v(u(g))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 12, 4)))
	f4 = Fn29554(m, g)
	a = m.M
	f5 = Fn29557(m, g)
	a = m.M
	f6 = Fn29558(m, f3, f4, f5)
	a = m.M
	if f6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 4
	if F == 0 {
		goto c
	}
	f7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(f7)
	goto c
bw:
	if ap != 4 {
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	fp = Fn29554(m, g)
	a = m.M
	fq = Fn29558(m, fn, fo, fp)
	a = m.M
	ca = *I(p.Add(a, v(u(g))+8))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	ft = Fn29557(m, g)
	a = m.M
	fu = Fn29558(m, fr, fs, ft)
	a = m.M
	if fq != 0-fu {
		goto c
	}
	aY = 0
	fv = Fn29551(m, e)
	a = m.M
	if fv != 0 {
		P = aY
		goto k
	}
	at = e + 8
	fw = Fn29550(m, at)
	a = m.M
	if fw != 0 {
		P = aY
		goto k
	}
	fx = Fn29552(m, e)
	a = m.M
	if fx == 0 {
		P = aY
		goto k
	}
	fy = Fn29553(m, e)
	a = m.M
	if fy != 0 {
		goto bA
	}
	cb = 0
	cc = Fn29522(m, at)
	a = m.M
	fz = Fn29526(m, at)
	a = m.M
	if cc != cb-fz {
		P = cb
		goto k
	}
	if cc != 0 {
		P = 1
		goto k
	}
bA:
	cd = *I(p.Add(a, v(u(e))+12))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	fC = Fn29554(m, at)
	a = m.M
	fD = Fn29555(m, fA, fB, fC)
	a = m.M
	P = base.B2i32(fD == -1)
k:
	if P == 0 {
		goto c
	}
	ce = 1
	*I(p.Add(a, v(u(c))+136)) = ce
	*I(p.Add(a, v(u(c))+72)) = ce
	goto c
E:
	cp = cn + -2
	if 2 < u(cp) {
		cq = cm
		goto bB
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 10842596, 4)))
	*I(p.Add(a, u(aU))) = f9
	ga = *I(p.Add(a, u(ao)))
	cq = ga
bB:
	cr = cq + -2
	if 2 < u(cr) {
		goto bC
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(cr<<2)), 10842596, 4)))
	*I(p.Add(a, u(ao))) = gb
bC:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if gc != 8 {
		goto aN
	}
	a2 = 1
	cs = 4
	goto aM
aK:
	co = 6
	goto aL
av:
	ax = Fn29522(m, aw)
	a = m.M
	cC = base.B2i32(t == ax)
	if t != ax {
		az = cC
		aA = ax
		goto n
	}
	if cA^1 == 0 {
		az = cC
		aA = ax
		goto n
	}
	gm = Fn29526(m, aw)
	a = m.M
	if gm*s != -1 {
		az = 1
		aA = t
		goto n
	}
	ay = 1
	gn = base.B2i32(s == ay)
	if s == ay {
		goto bD
	}
	cD = ay
bE:
	*I(p.Add(a, v(u(l))+96)) = cD
	if s == ay {
		goto bF
	}
	cE = 2
bG:
	*I(p.Add(a, v(u(l))+32)) = cE
	goto o
bD:
	cD = 2
	goto bE
bF:
	cE = 1
	goto bG
A:
	if aA*t == -1 {
		goto bH
	}
	gp = base.B2i32(s == -1)
	if s == -1 {
		goto bI
	}
	cG = 2
bJ:
	*I(p.Add(a, v(u(l))+96)) = cG
	if s == -1 {
		goto bK
	}
	cH = 1
bL:
	*I(p.Add(a, v(u(l))+32)) = cH
	goto o
bH:
	gq = base.B2i32(t == -1)
	if t == -1 {
		goto bM
	}
	cI = 2
bN:
	*I(p.Add(a, v(u(l))+96)) = cI
	if t == -1 {
		goto bO
	}
	cJ = 1
bP:
	*I(p.Add(a, v(u(l))+32)) = cJ
	goto o
bI:
	cG = 1
	goto bJ
bK:
	cH = 2
	goto bL
bM:
	cI = 1
	goto bN
bO:
	cJ = 2
	goto bP
B:
	*I(p.Add(a, v(u(G))+32)) = a4
	a5 = a4
	goto ax
aw:
	a4 = 1
	goto B
C:
	*I(p.Add(a, v(u(G))+96)) = a6
	a7 = a6
	goto az
ay:
	a6 = 1
	goto C
aC:
	cO = cN
	goto aD
aE:
	cP = cO
	goto aF
ad:
	gW = Fn30735(m, c+40, e, l5)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn30736(m, l0, l1, c+40, c+444, e, e+8, 4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+444))
	f = gZ
	goto b
ae:
	o = c + 40
	da = 0
	db = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	dc = S + db<<4
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 8)))
	*J(p.Add(a, u(o))) = hR
	dY = 48
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dY)), 0, 8))) = hS
	dd = 56
	U = S + db*dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(U+dd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hT
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(U+dY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = hV
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hW
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hY
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	df = Fn29539(m, l0)
	a = m.M
	dg = Fn29539(m, l1)
	a = m.M
	if df != 0 {
		a8 = da
		goto bQ
	}
	gK = Fn29550(m, R)
	a = m.M
	a8 = gK
bQ:
	if dg != 0 {
		a9 = da
		goto bR
	}
	gL = Fn29524(m, R)
	a = m.M
	a9 = gL
bR:
	dh = 1
	if de == dh {
		goto bS
	}
	di = a9
bT:
	ai = di * de
	gM = base.B2i32(ai == 1)
	if ai == 1 {
		goto bU
	}
	dj = dh
bV:
	if ai != 0 {
		goto bW
	}
	dk = 4
bX:
	*I(p.Add(a, v(u(o))+96)) = dk
	if ai == 1 {
		goto bY
	}
	dl = 2
bZ:
	if ai != 0 {
		goto b0
	}
	dm = 4
b1:
	*I(p.Add(a, v(u(o))+32)) = dm
	if df|base.B2i32(a8 != 0) != 0 {
		goto b2
	}
	gN = Fn29560(m, l0)
	a = m.M
	ba = gN
b3:
	d0 = *D(p.Add(a, u(o)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	d1 = base.F64_sub(d0, h8)
	d2 = *D(p.Add(a, v(u(o))+8))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	d3 = base.F64_sub(d2, h9)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(d1, d1), base.F64_mul(d3, d3))
	if dg|base.B2i32(a9 != 0) != 0 {
		goto b4
	}
	gP = Fn29560(m, l1)
	a = m.M
	ia = *D(p.Add(a, v(u(o))+8))
	ib = *D(p.Add(a, u(o)))
	bb = gP
	d4 = ib
	d5 = ia
b5:
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	d6 = base.F64_sub(d4, ic)
	id = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	d7 = base.F64_sub(d5, id)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(d6, d6), base.F64_mul(d7, d7))
	dn = 4
	bc = dn
	do = dn
	goto am
ah:
	aB = Fn29522(m, R)
	a = m.M
	cZ = base.B2i32(x == aB)
	if x != aB {
		aD = cZ
		aE = aB
		goto l
	}
	if cX^1 == 0 {
		aD = cZ
		aE = aB
		goto l
	}
	gE = Fn29526(m, R)
	a = m.M
	if gE*w != -1 {
		aD = 1
		aE = x
		goto l
	}
	aC = 1
	gF = base.B2i32(w == aC)
	if w == aC {
		goto b6
	}
	c0 = aC
b7:
	*I(p.Add(a, v(u(n))+96)) = c0
	if w == aC {
		goto b8
	}
	c1 = 2
b9:
	*I(p.Add(a, v(u(n))+32)) = c1
	goto m
b6:
	c0 = 2
	goto b7
b8:
	c1 = 1
	goto b9
x:
	if aE*x == -1 {
		goto ca
	}
	gG = base.B2i32(w == -1)
	if w == -1 {
		goto cb
	}
	c3 = 2
cc:
	*I(p.Add(a, v(u(n))+96)) = c3
	if w == -1 {
		goto cd
	}
	c4 = 1
ce:
	*I(p.Add(a, v(u(n))+32)) = c4
	goto m
ca:
	gH = base.B2i32(x == -1)
	if x == -1 {
		goto cf
	}
	c5 = 2
cg:
	*I(p.Add(a, v(u(n))+96)) = c5
	if x == -1 {
		goto ch
	}
	c6 = 1
ci:
	*I(p.Add(a, v(u(n))+32)) = c6
	goto m
cb:
	c3 = 1
	goto cc
cd:
	c4 = 2
	goto ce
cf:
	c5 = 1
	goto cg
ch:
	c6 = 2
	goto ci
ai:
	c8 = c7
	goto aj
ak:
	c9 = c8
	goto al
bS:
	di = a8
	goto bT
bU:
	dj = 2
	goto bV
bW:
	dk = dj
	goto bX
bY:
	dl = 1
	goto bZ
b0:
	dm = dl
	goto b1
b2:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ba = gO
	goto b3
b4:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bb = gQ
	d4 = d0
	d5 = d2
	goto b5
y:
	*I(p.Add(a, v(u(H))+32)) = bd
	be = bd
	goto ao
an:
	bd = 1
	goto y
z:
	*I(p.Add(a, v(u(H))+96)) = bf
	bg = bf
	goto aq
ap:
	bf = 1
	goto z
V:
	g2 = i(m.ExcTag)
	hZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 10840972
	g3 = Fn7946(m, aF+4)
	a = m.M
	g4 = Fn8959(m, aF)
	a = m.M
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(hZ)
		m.ExcPending = 1
	}
	goto a
u:
	dS = dR
	dT = 1
	goto ac
}
func Fn31032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d8, c, e, d9, aG, A, ea, eb, bh, ec, h, K, ed, aj, q, Z i
	var aH, aI, bi, bj, bk, ee, ef, aa, y, ab, bl, eg, aJ, bm, bn, bo i
	var eh, bp, bq, ak, ei, ej, ek, br, ac, bs, bt, aK, bu, bv, bw, k i
	var L, el, al, r, ad, aL, aM, bx, by, bz, em, en, ae, z, af, bA i
	var eo, aN, bB, bC, bD, ep, ag, eq, er, es, bE, ah, bF, bG, aO, bH i
	var bI, bJ, et, eu, aP, am, ev, ew, aQ, bK, bL, ex, bM, bN, ey, ez i
	var bO, bP, eA, eB, aR, bQ, eC, eD, an, aS, bR, bS, bT, aT, bU, eE i
	var eF, eG, eH, eI, eJ, g, ao, aU, ap, bV, aV, eK, aq, eL, eM, eN i
	var bW, bX, eO, bY, eP, eQ, eR, eS, C, aW, eT, ar, eU, eV, eW, bZ i
	var b0, eX, b1, eY, eZ, e0, e1, N, b2, b3, b4, e2, e3, e4, e5, e6 i
	var e7, aX, e8, as, e9, fa, fb, b5, b6, fc, b7, fd, fe, ff, fg, O i
	var b8, fh, fi, fj, fk, fl, fm, b9, fn, fo, fp, fq, ca, fr, fs, ft i
	var fu, aY, fv, at, fw, fx, fy, cb, cc, fz, cd, fA, fB, fC, fD, P i
	var ce, aZ, fE, au, fF, fG, fH, cf, cg, fI, ch, fJ, fK, fL, fM, E i
	var a0, fN, av, fO, fP, fQ, ci, cj, fR, ck, fS, fT, fU, fV, F, cl i
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, a1, cm, cn, f8 i
	var co, cp, f9, ga, cq, cr, gb, gc, a2, cs, gd, ge, gf, gg, gh, gi i
	var ct, gj, l, a3, aw, cu, cv, cw, cx, Q, cy, cz, cA, gk, s, gl i
	var t, cB, ax, cC, gm, ay, gn, cD, cE, az, aA, cF, gp, cG, cH, gq i
	var cI, cJ, gr, gs, G, cK, a4, a5, cL, a6, a7, gt, cM, cN, cO, cP i
	var gu, gv, gw, gx, gy, gz, cQ, gA, R, S, gB, n, cR, cS, cT, cU i
	var T, cV, cW, cX, gC, w, gD, x, cY, aB, cZ, gE, aC, gF, c0, c1 i
	var aD, aE, c2, gG, c3, c4, gH, c5, c6, c7, gI, c8, gJ, c9, o, da i
	var db, dc, dd, U, de, df, dg, gK, a8, gL, a9, dh, di, ai, gM, dj i
	var dk, dl, dm, gN, gO, ba, gP, gQ, bb, dn, bc, do, H, dp, bd, be i
	var dq, bf, bg, gR, dr, gS, gT, gU, gV, gW, gX, gY, gZ, aF, g0, g1 i
	var g2, g3, g4, g5, g6, ds, dt, du, dv, dw, dx, g7, g8, g9, dy, dz i
	var dA, ha, V, hb, hc, dB, hd, dC, dD, dE, he, W, hf, hg, dF, dG i
	var dH, hh, hi, hj, dI, dJ, dK, hk, X, hl, hm, dL, hn, dM, dN, dO i
	var ho, Y, hp, hq, dP, dQ, dR, dS, dT, hr, hs, f, dU, dV, dW, dX i
	var dY, dZ i
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI j
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY j
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 j
	var d0, h8, d1, d2, h9, d3, ia, ib, d4, d5, ic, d6, id, d7, ie, ig d
	var ih, ii, ij, ik, il, im d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ep, eC, eG, gf, gn, gp, gq, gw, gF, gG, gH, gM, gU, gW, g3
	_, _, _ = g4, g5, hr
	d8 = m.G0
	c = d8 - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29512(m, c+200, l0, l1, l3, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+40, l2, i(160))
	A = e + 184
	switch aG + -97 {
	case 0, 5, 18:
		goto N
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto O
	case 2:
		goto P
	case 3:
		f = l5
		goto b
	case 4:
		goto Q
	case 8:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	default:
	}
	if aG == 48 {
		goto U
	}
O:
	aF = Fn29535(m, c+24, base.I32_extend8_s(aG))
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841994
	*I(p.Add(a, v(u(c))+12)) = 671460
	*I(p.Add(a, v(u(c))+8)) = 245071
	Fn29536(m, aF, c+8)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 448
	return f
U:
	ds = c + 128
	dt = 48
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dt)), 0, 8))) = h0
	du = 104
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = h1
	dv = 112
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dv)), 0, 8))) = h2
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h3
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h4
	*I(p.Add(a, v(u(c))+56)) = 0
	dw = 4
	*I(p.Add(a, v(u(c))+136)) = dw
	*I(p.Add(a, v(u(c))+72)) = dw
	h5 = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(c))+40)) = h5
	h6 = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(c))+96)) = h6
	h7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+160)) = h7
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 80, 1))))
	if g7 != 1 {
		goto t
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g9 = *I(p.Add(a, v(u(dx))+56))
	if g8 != g9 {
		goto t
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dz = c + 40
	dA = 0
	ha = m.G0
	V = ha - 16
	m.G0 = V
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ie
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*D(p.Add(a, u(V))) = ig
	hb = Fn29370(m, V+8, V)
	a = m.M
	if hb == dA {
		dB = dA
		goto W
	}
	hc = Fn29649(m, dy, dz)
	a = m.M
	dB = hc
W:
	m.G0 = V + 16
	if dB != 0 {
		dR = ds
		goto u
	}
t:
	hd = Fn29563(m, l0)
	a = m.M
	if base.B2i32(hd == 2) == 0 {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dD = c + 40
	dE = 0
	he = m.G0
	W = he - 16
	m.G0 = W
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = ih
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8)))
	*D(p.Add(a, u(W))) = ii
	hf = Fn29370(m, W+8, W)
	a = m.M
	if hf == dE {
		dF = dE
		goto Y
	}
	hg = Fn29649(m, dC, dD)
	a = m.M
	dF = hg
Y:
	m.G0 = W + 16
	if dF != 0 {
		dQ = ds
		goto Z
	}
X:
	dG = c + 192
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 1))))
	if hh != 1 {
		goto v
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	hj = *I(p.Add(a, v(u(dH))+56))
	if hi != hj {
		goto v
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dJ = c + 40
	dK = 0
	hk = m.G0
	X = hk - 16
	m.G0 = X
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ij
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	*D(p.Add(a, u(X))) = ik
	hl = Fn29370(m, X+8, X)
	a = m.M
	if hl == dK {
		dL = dK
		goto aa
	}
	hm = Fn29649(m, dI, dJ)
	a = m.M
	dL = hm
aa:
	m.G0 = X + 16
	if dL != 0 {
		dR = dG
		goto u
	}
v:
	hn = Fn29563(m, l1)
	a = m.M
	if base.B2i32(hn == 2) == 0 {
		goto w
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dN = c + 40
	dO = 0
	ho = m.G0
	Y = ho - 16
	m.G0 = Y
	il = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = il
	im = *D(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	*D(p.Add(a, u(Y))) = im
	hp = Fn29370(m, Y+8, Y)
	a = m.M
	if hp == dO {
		dP = dO
		goto ab
	}
	hq = Fn29649(m, dM, dN)
	a = m.M
	dP = hq
ab:
	m.G0 = Y + 16
	if dP == 0 {
		goto w
	}
	dQ = dG
Z:
	dS = dQ
	dT = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = dT
w:
	hr = Fn29517(m, l5, c+40)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	f = l5
	goto b
N:
	g5 = Fn29528(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	f = l5
	goto b
P:
	gy = Fn29528(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		f = l5
		goto b
	}
	cQ = 1
	*B(p.Add(a, v(u(c))+196)) = b(cQ)
	*B(p.Add(a, v(u(c))+132)) = b(cQ)
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gA != 0 {
		goto ad
	}
	R = e + 8
	S = e + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if gB != 0 {
		goto ae
	}
	n = c + 40
	cR = 0
	cS = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cT = S + cS<<4
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	*J(p.Add(a, u(n))) = hJ
	dZ = 48
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cT+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dZ)), 0, 8))) = hK
	cU = 56
	T = S + cS*cU
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = hL
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(T+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(T+cU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = hO
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hQ
	cV = Fn29539(m, l0)
	a = m.M
	cW = Fn29539(m, l1)
	a = m.M
	cX = cV | cW
	if cX != 0 {
		w = cR
		goto af
	}
	gC = Fn29525(m, R)
	a = m.M
	w = gC
af:
	if cV != 0 {
		x = cR
		goto ag
	}
	gD = Fn29550(m, R)
	a = m.M
	x = gD
ag:
	if cW == 0 {
		goto ah
	}
	cY = 0
	aD = base.B2i32(x == cY)
	aE = cY
l:
	if w != 0 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	c2 = 4
	*I(p.Add(a, v(u(n))+96)) = c2
	*I(p.Add(a, v(u(n))+32)) = c2
m:
	c7 = 4
	gI = *I(p.Add(a, v(u(c))+136))
	if gI == c7 {
		goto ai
	}
	c8 = 1
aj:
	gJ = *I(p.Add(a, v(u(c))+72))
	if gJ == 4 {
		goto ak
	}
	c9 = 1
al:
	bc = 3
	do = c9
am:
	*I(p.Add(a, v(u(c))+24)) = bc
	H = c + 40
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	switch dp + -2 {
	case 0:
		goto an
	case 1:
		bd = 2
		goto y
	default:
		be = dp
	}
ao:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	switch dq + -2 {
	case 0:
		goto ap
	case 1:
		bf = 2
		goto z
	default:
		bg = dq
	}
aq:
	if u(be+-1) < 2 {
		goto ar
	}
	if 1 < u(bg+-1) {
		goto as
	}
ar:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(H))+16)) = gR
as:
	dr = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 1))) = b(base.B2i32(bg != dr))
	*B(p.Add(a, v(u(H))+92)) = b(base.B2i32(be != dr))
	gS = Fn31036(m, c+40, e, bc, do, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		f = l5
		goto b
	}
	gU = Fn29517(m, l5, c+40)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	gh = Fn29528(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		f = l5
		goto b
	}
	ct = 1
	*B(p.Add(a, v(u(c))+196)) = b(ct)
	*B(p.Add(a, v(u(c))+132)) = b(ct)
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gj != 0 {
		f = l5
		goto b
	}
	l = c + 40
	a3 = e + 32
	aw = e + 8
	cu = 0
	cv = Fn29559(m, a3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cw = a3 + cv<<4
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	*J(p.Add(a, u(l))) = hB
	dX = 48
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dX)), 0, 8))) = hC
	cx = 56
	Q = a3 + cv*cx
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = hD
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(Q+dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hE
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = hG
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(Q+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hI
	cy = Fn29539(m, l0)
	a = m.M
	cz = Fn29539(m, l1)
	a = m.M
	cA = cy | cz
	if cA != 0 {
		s = cu
		goto at
	}
	gk = Fn29525(m, aw)
	a = m.M
	s = gk
at:
	if cy != 0 {
		t = cu
		goto au
	}
	gl = Fn29550(m, aw)
	a = m.M
	t = gl
au:
	if cz == 0 {
		goto av
	}
	cB = 0
	az = base.B2i32(t == cB)
	aA = cB
n:
	if s != 0 {
		goto A
	}
	if az == 0 {
		goto A
	}
	cF = 4
	*I(p.Add(a, v(u(l))+96)) = cF
	*I(p.Add(a, v(u(l))+32)) = cF
o:
	gr = *I(p.Add(a, v(u(c))+72))
	gs = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+24)) = 3
	G = c + 40
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	switch cK + -2 {
	case 0:
		goto aw
	case 1:
		a4 = 2
		goto B
	default:
		a5 = cK
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto ay
	case 1:
		a6 = 2
		goto C
	default:
		a7 = cL
	}
az:
	if u(a5+-1) < 2 {
		goto aA
	}
	if 1 < u(a7+-1) {
		goto aB
	}
aA:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = gt
aB:
	cM = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))) = b(base.B2i32(a7 != cM))
	*B(p.Add(a, v(u(G))+92)) = b(base.B2i32(a5 != cM))
	cN = 4
	if gs == cN {
		goto aC
	}
	cO = 1
aD:
	if gr == 4 {
		goto aE
	}
	cP = 1
aF:
	gu = Fn31036(m, c+40, e, 3, cP, l5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		f = l5
		goto b
	}
	gw = Fn29517(m, l5, c+40)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = l5
	goto b
T:
	eI = Fn29513(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn29519(m, l0, l1, c+40, e+32, A, g, l3)
	a = m.M
	ao = c + 136
	aU = c + 72
	ap = *I(p.Add(a, v(u(c))+136))
	bV = *I(p.Add(a, v(u(c))+72))
	if bV != 3 {
		goto aG
	}
	aV = 0
	eK = Fn29551(m, e)
	a = m.M
	if eK != 0 {
		C = aV
		goto f
	}
	aq = e + 8
	eL = Fn29550(m, aq)
	a = m.M
	if eL != 0 {
		C = aV
		goto f
	}
	eM = Fn29552(m, e)
	a = m.M
	if eM == 0 {
		C = aV
		goto f
	}
	eN = Fn29553(m, e)
	a = m.M
	if eN != 0 {
		goto aH
	}
	bW = 0
	bX = Fn29522(m, aq)
	a = m.M
	eO = Fn29526(m, aq)
	a = m.M
	if bX != bW-eO {
		C = bW
		goto f
	}
	if bX != 0 {
		C = 1
		goto f
	}
aH:
	bY = *I(p.Add(a, v(u(e))+12))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 4)))
	eR = Fn29554(m, aq)
	a = m.M
	eS = Fn29555(m, eP, eQ, eR)
	a = m.M
	C = base.B2i32(eS == -1)
f:
	if ap != 3 {
		goto aI
	}
	if C == 0 {
		goto D
	}
	aW = 0
	eT = Fn29553(m, e)
	a = m.M
	if eT != 0 {
		N = aW
		goto g
	}
	ar = e + 8
	eU = Fn29524(m, ar)
	a = m.M
	if eU != 0 {
		N = aW
		goto g
	}
	eV = Fn29556(m, e)
	a = m.M
	if eV == 0 {
		N = aW
		goto g
	}
	eW = Fn29551(m, e)
	a = m.M
	if eW != 0 {
		goto aJ
	}
	bZ = 0
	b0 = Fn29523(m, ar)
	a = m.M
	eX = Fn29525(m, ar)
	a = m.M
	if b0 != bZ-eX {
		N = bZ
		goto g
	}
	if b0 != 0 {
		N = 1
		goto g
	}
aJ:
	b1 = *I(p.Add(a, v(u(e))+16))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 12, 4)))
	e0 = Fn29557(m, ar)
	a = m.M
	e1 = Fn29555(m, eY, eZ, e0)
	a = m.M
	N = base.B2i32(e1 == -1)
g:
	if N == 0 {
		goto D
	}
	b2 = 1
	*I(p.Add(a, v(u(c))+136)) = b2
	*I(p.Add(a, v(u(c))+72)) = b2
c:
	a1 = c + 56
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cn != 3 {
		goto E
	}
	if cm != 3 {
		goto E
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if f8 == 3 {
		goto aK
	}
	co = 5
aL:
	a2 = 4
	cs = co
aM:
	*I(p.Add(a, u(aU))) = a2
	*I(p.Add(a, u(a1))) = cs
	*I(p.Add(a, u(ao))) = a2
aN:
	gd = Fn31034(m, c+40, e, l5)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		f = l5
		goto b
	}
	gf = Fn29517(m, l5, c+40)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = l5
	goto b
R:
	an = c + 40
	aS = e + 32
	bR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4))) = bR
	dU = 48
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(e+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dU)), 0, 8))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*J(p.Add(a, u(an))) = hu
	dV = 112
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dV)), 0, 8))) = hv
	dW = 104
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dW)), 0, 8))) = hw
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(e+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(e+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 120, 8))) = hA
	bS = c + 72
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aT = 1
	bU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT != aT)<<(uint(bU)%32))), 0, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT == aT)<<(uint(bU)%32))), 0, 4))) = bR
	eE = *I(p.Add(a, v(u(c))+72))
	if eE != 2 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+72)) = 1
aO:
	eF = *I(p.Add(a, v(u(c))+136))
	if eF != 2 {
		goto aP
	}
	*I(p.Add(a, v(u(c))+136)) = 1
aP:
	eG = Fn29517(m, l5, c+40)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	f = l5
	goto b
S:
	ea = Fn29513(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = l5
		goto b
	}
	bh = e + 32
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if ec != 1 {
		goto aQ
	}
	h = c + 40
	K = e + 8
	Fn29545(m, h, 4, bh, A)
	a = m.M
	ed = Fn29539(m, l0)
	a = m.M
	aj = Fn29539(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if aj == 0 {
		goto aR
	}
	Z = 0
	if q == Z {
		aI = Z
		goto F
	}
	aa = Z
	y = Z
	ab = Z
aS:
	if y != 1 {
		goto G
	}
	if aa&q != -1 {
		goto G
	}
	bl = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bl
	*I(p.Add(a, v(u(h))+32)) = bl
	eg = 1
	*B(p.Add(a, v(u(h))+20)) = b(eg)
d:
	et = *I(p.Add(a, v(u(c))+72))
	if et != 3 {
		goto aT
	}
	eu = 1
	*B(p.Add(a, v(u(c))+196)) = b(eu)
aT:
	aP = c + 72
	am = c + 136
	ev = *I(p.Add(a, v(u(c))+136))
	if ev != 3 {
		goto aU
	}
	ew = 1
	*B(p.Add(a, v(u(c))+132)) = b(ew)
aU:
	aQ = c + 56
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL != 3 {
		goto H
	}
	if bK != 3 {
		goto H
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ex == 3 {
		goto aV
	}
	bM = 5
aW:
	aR = 4
	bQ = bM
aX:
	*I(p.Add(a, u(aP))) = aR
	*I(p.Add(a, u(aQ))) = bQ
	*I(p.Add(a, u(am))) = aR
aY:
	eC = Fn29517(m, l5, c+40)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	f = l5
	goto b
aQ:
	k = c + 40
	L = e + 20
	Fn29545(m, k, 4, bh, A)
	a = m.M
	el = Fn29539(m, l1)
	a = m.M
	al = Fn29539(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if al == 0 {
		goto aZ
	}
	ad = 0
	if r == ad {
		aM = ad
		goto I
	}
	ae = ad
	z = ad
	af = ad
a0:
	if z != 1 {
		goto J
	}
	if ae&r != -1 {
		goto J
	}
	bA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bA
	*I(p.Add(a, v(u(k))+32)) = bA
	eo = 1
	*B(p.Add(a, v(u(k))+20)) = b(eo)
e:
	goto d
a1:
	ee = Fn29524(m, K)
	a = m.M
	ef = Fn29546(m, K)
	a = m.M
	aa = aH
	y = ee
	ab = ef
	goto aS
F:
	bi = c + 72
	bj = -1
	bk = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI == bj)<<(uint(bk)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI != bj)<<(uint(bk)%32))), 0, 4))) = 1
	goto d
aR:
	aH = Fn29522(m, K)
	a = m.M
	if q != 0-aH {
		goto a1
	}
	aI = aH
	goto F
G:
	if y != -1 {
		goto p
	}
	if q != 1 {
		goto p
	}
	if aa != 1 {
		goto p
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bm = 3
	if ab != -1 {
		goto a2
	}
	bn = aJ
a3:
	if aj != 0 {
		goto a4
	}
	bo = bn
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	goto d
p:
	eh = base.B2i32(q != y)
	if q != y {
		goto K
	}
	if q != aa {
		goto K
	}
	bp = 1
	bq = base.B2i32(y == bp) ^ (aj | base.B2i32(ab != 0))
	ak = bq ^ bp
	if ed|aj != 0 {
		ac = ak
		goto q
	}
	if ab*q != -1 {
		ac = ak
		goto q
	}
	ei = Fn29547(m, K)
	a = m.M
	ej = Fn29548(m, K)
	a = m.M
	if ei*ej != 1 {
		ac = ak
		goto q
	}
	ek = Fn29549(m, K)
	a = m.M
	if ek*ab == -1 {
		goto a6
	}
	br = ak
a7:
	ac = br
q:
	bs = c + 72
	bt = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+ac<<(uint(bt)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+(ac^aK)<<(uint(bt)%32))), 0, 4))) = 2
	goto d
a2:
	bn = bm
	goto a3
a4:
	bo = bm
	goto a5
K:
	if aa != 0 {
		goto a8
	}
	if q != y {
		goto a9
	}
	bu = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bu
	*I(p.Add(a, v(u(h))+32)) = bu
	goto d
a6:
	br = bq
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bv = 1
	if y == bv {
		goto ba
	}
	bw = bv
bb:
	*I(p.Add(a, v(u(h))+32)) = bw
	goto d
ba:
	bw = 2
	goto bb
bc:
	em = Fn29524(m, L)
	a = m.M
	en = Fn29546(m, L)
	a = m.M
	ae = aL
	z = em
	af = en
	goto a0
I:
	bx = c + 72
	by = -1
	bz = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM != by)<<(uint(bz)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM == by)<<(uint(bz)%32))), 0, 4))) = 1
	goto e
aZ:
	aL = Fn29522(m, L)
	a = m.M
	if r != 0-aL {
		goto bc
	}
	aM = aL
	goto I
J:
	if z != -1 {
		goto r
	}
	if r != 1 {
		goto r
	}
	if ae != 1 {
		goto r
	}
	aN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aN
	*B(p.Add(a, v(u(k))+20)) = b(aN)
	bB = 3
	if af != -1 {
		goto bd
	}
	bC = aN
be:
	if al != 0 {
		goto bf
	}
	bD = bC
bg:
	*I(p.Add(a, v(u(k))+32)) = bD
	goto e
r:
	ep = base.B2i32(r != z)
	if r != z {
		goto L
	}
	if r != ae {
		goto L
	}
	ag = base.B2i32(z == 1) ^ (al | base.B2i32(af != 0))
	if el|al != 0 {
		ah = ag
		goto s
	}
	if af*r != -1 {
		ah = ag
		goto s
	}
	eq = Fn29547(m, L)
	a = m.M
	er = Fn29548(m, L)
	a = m.M
	if eq*er != 1 {
		ah = ag
		goto s
	}
	es = Fn29549(m, L)
	a = m.M
	if es*af == -1 {
		goto bh
	}
	bE = ag
bi:
	ah = bE
s:
	bF = c + 72
	bG = 6
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+ah<<(uint(bG)%32))), 0, 4))) = aO
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+(ah^aO)<<(uint(bG)%32))), 0, 4))) = 2
	goto e
bd:
	bC = bB
	goto be
bf:
	bD = bB
	goto bg
L:
	if ae != 0 {
		goto bj
	}
	if r != z {
		goto bk
	}
	bH = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bH
	*I(p.Add(a, v(u(k))+32)) = bH
	goto e
bh:
	bE = ag ^ 1
	goto bi
bj:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bI = 1
	if z == bI {
		goto bl
	}
	bJ = bI
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bJ
	goto e
bl:
	bJ = 2
	goto bm
H:
	bN = bL + -2
	if 2 < u(bN) {
		bO = bK
		goto bn
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2)), 10842596, 4)))
	*I(p.Add(a, u(aP))) = ey
	ez = *I(p.Add(a, u(am)))
	bO = ez
bn:
	bP = bO + -2
	if 2 < u(bP) {
		goto bo
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 10842596, 4)))
	*I(p.Add(a, u(am))) = eA
bo:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eB != 8 {
		goto aY
	}
	aR = 1
	bQ = 4
	goto aX
aV:
	bM = 6
	goto aW
aG:
	if ap != 3 {
		goto bp
	}
	aX = 0
	e8 = Fn29553(m, e)
	a = m.M
	if e8 != 0 {
		O = aX
		goto h
	}
	as = e + 8
	e9 = Fn29524(m, as)
	a = m.M
	if e9 != 0 {
		O = aX
		goto h
	}
	fa = Fn29556(m, e)
	a = m.M
	if fa == 0 {
		O = aX
		goto h
	}
	fb = Fn29551(m, e)
	a = m.M
	if fb != 0 {
		goto bq
	}
	b5 = 0
	b6 = Fn29523(m, as)
	a = m.M
	fc = Fn29525(m, as)
	a = m.M
	if b6 != b5-fc {
		O = b5
		goto h
	}
	if b6 != 0 {
		O = 1
		goto h
	}
bq:
	b7 = *I(p.Add(a, v(u(e))+16))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	ff = Fn29557(m, as)
	a = m.M
	fg = Fn29555(m, fd, fe, ff)
	a = m.M
	O = base.B2i32(fg == -1)
h:
	if O == 0 {
		goto br
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	fj = Fn29554(m, g)
	a = m.M
	fk = Fn29558(m, fh, fi, fj)
	a = m.M
	if fk != 0 {
		goto bs
	}
	fl = 1
	*B(p.Add(a, v(u(c))+196)) = b(fl)
	goto c
aI:
	if C == 0 {
		goto bt
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	e4 = Fn29557(m, g)
	a = m.M
	e5 = Fn29558(m, e2, e3, e4)
	a = m.M
	if e5 != 0 {
		goto bu
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+132)) = b(e6)
	goto c
D:
	b3 = 1
	*B(p.Add(a, v(u(c))+196)) = b(b3)
	*B(p.Add(a, v(u(c))+132)) = b(b3)
	goto c
bt:
	e7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(e7)
	goto c
bu:
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
bp:
	switch bV {
	case 0:
		goto bv
	default:
		goto c
	case 4:
		goto bw
	}
br:
	fm = 1
	*B(p.Add(a, v(u(c))+132)) = b(fm)
	goto c
bs:
	*I(p.Add(a, v(u(c))+136)) = 1
	goto c
bv:
	if ap != 0 {
		goto c
	}
	aZ = 0
	fE = Fn29551(m, e)
	a = m.M
	if fE != 0 {
		E = aZ
		goto i
	}
	au = e + 8
	fF = Fn29550(m, au)
	a = m.M
	if fF != 0 {
		E = aZ
		goto i
	}
	fG = Fn29552(m, e)
	a = m.M
	if fG == 0 {
		E = aZ
		goto i
	}
	fH = Fn29553(m, e)
	a = m.M
	if fH != 0 {
		goto bx
	}
	cf = 0
	cg = Fn29522(m, au)
	a = m.M
	fI = Fn29526(m, au)
	a = m.M
	if cg != cf-fI {
		E = cf
		goto i
	}
	if cg != 0 {
		E = 1
		goto i
	}
bx:
	ch = *I(p.Add(a, v(u(e))+12))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 12, 4)))
	fL = Fn29554(m, au)
	a = m.M
	fM = Fn29555(m, fJ, fK, fL)
	a = m.M
	E = base.B2i32(fM == -1)
i:
	a0 = 0
	fN = Fn29553(m, e)
	a = m.M
	if fN != 0 {
		F = a0
		goto j
	}
	av = e + 8
	fO = Fn29524(m, av)
	a = m.M
	if fO != 0 {
		F = a0
		goto j
	}
	fP = Fn29556(m, e)
	a = m.M
	if fP == 0 {
		F = a0
		goto j
	}
	fQ = Fn29551(m, e)
	a = m.M
	if fQ != 0 {
		goto by
	}
	ci = 0
	cj = Fn29523(m, av)
	a = m.M
	fR = Fn29525(m, av)
	a = m.M
	if cj != ci-fR {
		F = ci
		goto j
	}
	if cj != 0 {
		F = 1
		goto j
	}
by:
	ck = *I(p.Add(a, v(u(e))+16))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4)))
	fU = Fn29557(m, av)
	a = m.M
	fV = Fn29555(m, fS, fT, fU)
	a = m.M
	F = base.B2i32(fV == -1)
j:
	if E != 0 {
		goto bz
	}
	if F == 0 {
		goto c
	}
bz:
	cl = 1
	*I(p.Add(a, v(u(c))+136)) = cl
	*I(p.Add(a, v(u(c))+72)) = cl
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 12, 4)))
	fY = Fn29557(m, g)
	a = m.M
	fZ = Fn29554(m, g)
	a = m.M
	f0 = Fn29558(m, fX, fY, fZ)
	a = m.M
	if f0 != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+72)) = 4
	if E == 0 {
		goto M
	}
	f1 = 1
	*B(p.Add(a, v(u(c))+132)) = b(f1)
M:
	f2 = *I(p.Add(a, v(u(g))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 12, 4)))
	f4 = Fn29554(m, g)
	a = m.M
	f5 = Fn29557(m, g)
	a = m.M
	f6 = Fn29558(m, f3, f4, f5)
	a = m.M
	if f6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 4
	if F == 0 {
		goto c
	}
	f7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(f7)
	goto c
bw:
	if ap != 4 {
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	fp = Fn29554(m, g)
	a = m.M
	fq = Fn29558(m, fn, fo, fp)
	a = m.M
	ca = *I(p.Add(a, v(u(g))+8))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	ft = Fn29557(m, g)
	a = m.M
	fu = Fn29558(m, fr, fs, ft)
	a = m.M
	if fq != 0-fu {
		goto c
	}
	aY = 0
	fv = Fn29551(m, e)
	a = m.M
	if fv != 0 {
		P = aY
		goto k
	}
	at = e + 8
	fw = Fn29550(m, at)
	a = m.M
	if fw != 0 {
		P = aY
		goto k
	}
	fx = Fn29552(m, e)
	a = m.M
	if fx == 0 {
		P = aY
		goto k
	}
	fy = Fn29553(m, e)
	a = m.M
	if fy != 0 {
		goto bA
	}
	cb = 0
	cc = Fn29522(m, at)
	a = m.M
	fz = Fn29526(m, at)
	a = m.M
	if cc != cb-fz {
		P = cb
		goto k
	}
	if cc != 0 {
		P = 1
		goto k
	}
bA:
	cd = *I(p.Add(a, v(u(e))+12))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	fC = Fn29554(m, at)
	a = m.M
	fD = Fn29555(m, fA, fB, fC)
	a = m.M
	P = base.B2i32(fD == -1)
k:
	if P == 0 {
		goto c
	}
	ce = 1
	*I(p.Add(a, v(u(c))+136)) = ce
	*I(p.Add(a, v(u(c))+72)) = ce
	goto c
E:
	cp = cn + -2
	if 2 < u(cp) {
		cq = cm
		goto bB
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 10842596, 4)))
	*I(p.Add(a, u(aU))) = f9
	ga = *I(p.Add(a, u(ao)))
	cq = ga
bB:
	cr = cq + -2
	if 2 < u(cr) {
		goto bC
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(cr<<2)), 10842596, 4)))
	*I(p.Add(a, u(ao))) = gb
bC:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if gc != 8 {
		goto aN
	}
	a2 = 1
	cs = 4
	goto aM
aK:
	co = 6
	goto aL
av:
	ax = Fn29522(m, aw)
	a = m.M
	cC = base.B2i32(t == ax)
	if t != ax {
		az = cC
		aA = ax
		goto n
	}
	if cA^1 == 0 {
		az = cC
		aA = ax
		goto n
	}
	gm = Fn29526(m, aw)
	a = m.M
	if gm*s != -1 {
		az = 1
		aA = t
		goto n
	}
	ay = 1
	gn = base.B2i32(s == ay)
	if s == ay {
		goto bD
	}
	cD = ay
bE:
	*I(p.Add(a, v(u(l))+96)) = cD
	if s == ay {
		goto bF
	}
	cE = 2
bG:
	*I(p.Add(a, v(u(l))+32)) = cE
	goto o
bD:
	cD = 2
	goto bE
bF:
	cE = 1
	goto bG
A:
	if aA*t == -1 {
		goto bH
	}
	gp = base.B2i32(s == -1)
	if s == -1 {
		goto bI
	}
	cG = 2
bJ:
	*I(p.Add(a, v(u(l))+96)) = cG
	if s == -1 {
		goto bK
	}
	cH = 1
bL:
	*I(p.Add(a, v(u(l))+32)) = cH
	goto o
bH:
	gq = base.B2i32(t == -1)
	if t == -1 {
		goto bM
	}
	cI = 2
bN:
	*I(p.Add(a, v(u(l))+96)) = cI
	if t == -1 {
		goto bO
	}
	cJ = 1
bP:
	*I(p.Add(a, v(u(l))+32)) = cJ
	goto o
bI:
	cG = 1
	goto bJ
bK:
	cH = 2
	goto bL
bM:
	cI = 1
	goto bN
bO:
	cJ = 2
	goto bP
B:
	*I(p.Add(a, v(u(G))+32)) = a4
	a5 = a4
	goto ax
aw:
	a4 = 1
	goto B
C:
	*I(p.Add(a, v(u(G))+96)) = a6
	a7 = a6
	goto az
ay:
	a6 = 1
	goto C
aC:
	cO = cN
	goto aD
aE:
	cP = cO
	goto aF
ad:
	gW = Fn31037(m, c+40, e, l5)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn31038(m, l0, l1, c+40, c+444, e, e+8, 4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+444))
	f = gZ
	goto b
ae:
	o = c + 40
	da = 0
	db = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	dc = S + db<<4
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 8)))
	*J(p.Add(a, u(o))) = hR
	dY = 48
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dY)), 0, 8))) = hS
	dd = 56
	U = S + db*dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(U+dd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hT
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(U+dY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = hV
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hW
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hY
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	df = Fn29539(m, l0)
	a = m.M
	dg = Fn29539(m, l1)
	a = m.M
	if df != 0 {
		a8 = da
		goto bQ
	}
	gK = Fn29550(m, R)
	a = m.M
	a8 = gK
bQ:
	if dg != 0 {
		a9 = da
		goto bR
	}
	gL = Fn29524(m, R)
	a = m.M
	a9 = gL
bR:
	dh = 1
	if de == dh {
		goto bS
	}
	di = a9
bT:
	ai = di * de
	gM = base.B2i32(ai == 1)
	if ai == 1 {
		goto bU
	}
	dj = dh
bV:
	if ai != 0 {
		goto bW
	}
	dk = 4
bX:
	*I(p.Add(a, v(u(o))+96)) = dk
	if ai == 1 {
		goto bY
	}
	dl = 2
bZ:
	if ai != 0 {
		goto b0
	}
	dm = 4
b1:
	*I(p.Add(a, v(u(o))+32)) = dm
	if df|base.B2i32(a8 != 0) != 0 {
		goto b2
	}
	gN = Fn29560(m, l0)
	a = m.M
	ba = gN
b3:
	d0 = *D(p.Add(a, u(o)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	d1 = base.F64_sub(d0, h8)
	d2 = *D(p.Add(a, v(u(o))+8))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	d3 = base.F64_sub(d2, h9)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(d1, d1), base.F64_mul(d3, d3))
	if dg|base.B2i32(a9 != 0) != 0 {
		goto b4
	}
	gP = Fn29560(m, l1)
	a = m.M
	ia = *D(p.Add(a, v(u(o))+8))
	ib = *D(p.Add(a, u(o)))
	bb = gP
	d4 = ib
	d5 = ia
b5:
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	d6 = base.F64_sub(d4, ic)
	id = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	d7 = base.F64_sub(d5, id)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(d6, d6), base.F64_mul(d7, d7))
	dn = 4
	bc = dn
	do = dn
	goto am
ah:
	aB = Fn29522(m, R)
	a = m.M
	cZ = base.B2i32(x == aB)
	if x != aB {
		aD = cZ
		aE = aB
		goto l
	}
	if cX^1 == 0 {
		aD = cZ
		aE = aB
		goto l
	}
	gE = Fn29526(m, R)
	a = m.M
	if gE*w != -1 {
		aD = 1
		aE = x
		goto l
	}
	aC = 1
	gF = base.B2i32(w == aC)
	if w == aC {
		goto b6
	}
	c0 = aC
b7:
	*I(p.Add(a, v(u(n))+96)) = c0
	if w == aC {
		goto b8
	}
	c1 = 2
b9:
	*I(p.Add(a, v(u(n))+32)) = c1
	goto m
b6:
	c0 = 2
	goto b7
b8:
	c1 = 1
	goto b9
x:
	if aE*x == -1 {
		goto ca
	}
	gG = base.B2i32(w == -1)
	if w == -1 {
		goto cb
	}
	c3 = 2
cc:
	*I(p.Add(a, v(u(n))+96)) = c3
	if w == -1 {
		goto cd
	}
	c4 = 1
ce:
	*I(p.Add(a, v(u(n))+32)) = c4
	goto m
ca:
	gH = base.B2i32(x == -1)
	if x == -1 {
		goto cf
	}
	c5 = 2
cg:
	*I(p.Add(a, v(u(n))+96)) = c5
	if x == -1 {
		goto ch
	}
	c6 = 1
ci:
	*I(p.Add(a, v(u(n))+32)) = c6
	goto m
cb:
	c3 = 1
	goto cc
cd:
	c4 = 2
	goto ce
cf:
	c5 = 1
	goto cg
ch:
	c6 = 2
	goto ci
ai:
	c8 = c7
	goto aj
ak:
	c9 = c8
	goto al
bS:
	di = a8
	goto bT
bU:
	dj = 2
	goto bV
bW:
	dk = dj
	goto bX
bY:
	dl = 1
	goto bZ
b0:
	dm = dl
	goto b1
b2:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ba = gO
	goto b3
b4:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bb = gQ
	d4 = d0
	d5 = d2
	goto b5
y:
	*I(p.Add(a, v(u(H))+32)) = bd
	be = bd
	goto ao
an:
	bd = 1
	goto y
z:
	*I(p.Add(a, v(u(H))+96)) = bf
	bg = bf
	goto aq
ap:
	bf = 1
	goto z
V:
	g2 = i(m.ExcTag)
	hZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 10840972
	g3 = Fn7946(m, aF+4)
	a = m.M
	g4 = Fn8959(m, aF)
	a = m.M
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(hZ)
		m.ExcPending = 1
	}
	goto a
u:
	dS = dR
	dT = 1
	goto ac
}
func Fn32361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d8, c, e, d9, aG, A, ea, eb, bh, ec, h, K, ed, aj, q, Z i
	var aH, aI, bi, bj, bk, ee, ef, aa, y, ab, bl, eg, aJ, bm, bn, bo i
	var eh, bp, bq, ak, ei, ej, ek, br, ac, bs, bt, aK, bu, bv, bw, k i
	var L, el, al, r, ad, aL, aM, bx, by, bz, em, en, ae, z, af, bA i
	var eo, aN, bB, bC, bD, ep, ag, eq, er, es, bE, ah, bF, bG, aO, bH i
	var bI, bJ, et, eu, aP, am, ev, ew, aQ, bK, bL, ex, bM, bN, ey, ez i
	var bO, bP, eA, eB, aR, bQ, eC, eD, an, aS, bR, bS, bT, aT, bU, eE i
	var eF, eG, eH, eI, eJ, g, ao, aU, ap, bV, aV, eK, aq, eL, eM, eN i
	var bW, bX, eO, bY, eP, eQ, eR, eS, C, aW, eT, ar, eU, eV, eW, bZ i
	var b0, eX, b1, eY, eZ, e0, e1, N, b2, b3, b4, e2, e3, e4, e5, e6 i
	var e7, aX, e8, as, e9, fa, fb, b5, b6, fc, b7, fd, fe, ff, fg, O i
	var b8, fh, fi, fj, fk, fl, fm, b9, fn, fo, fp, fq, ca, fr, fs, ft i
	var fu, aY, fv, at, fw, fx, fy, cb, cc, fz, cd, fA, fB, fC, fD, P i
	var ce, aZ, fE, au, fF, fG, fH, cf, cg, fI, ch, fJ, fK, fL, fM, E i
	var a0, fN, av, fO, fP, fQ, ci, cj, fR, ck, fS, fT, fU, fV, F, cl i
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, a1, cm, cn, f8 i
	var co, cp, f9, ga, cq, cr, gb, gc, a2, cs, gd, ge, gf, gg, gh, gi i
	var ct, gj, l, a3, aw, cu, cv, cw, cx, Q, cy, cz, cA, gk, s, gl i
	var t, cB, ax, cC, gm, ay, gn, cD, cE, az, aA, cF, gp, cG, cH, gq i
	var cI, cJ, gr, gs, G, cK, a4, a5, cL, a6, a7, gt, cM, cN, cO, cP i
	var gu, gv, gw, gx, gy, gz, cQ, gA, R, S, gB, n, cR, cS, cT, cU i
	var T, cV, cW, cX, gC, w, gD, x, cY, aB, cZ, gE, aC, gF, c0, c1 i
	var aD, aE, c2, gG, c3, c4, gH, c5, c6, c7, gI, c8, gJ, c9, o, da i
	var db, dc, dd, U, de, df, dg, gK, a8, gL, a9, dh, di, ai, gM, dj i
	var dk, dl, dm, gN, gO, ba, gP, gQ, bb, dn, bc, do, H, dp, bd, be i
	var dq, bf, bg, gR, dr, gS, gT, gU, gV, gW, gX, gY, gZ, aF, g0, g1 i
	var g2, g3, g4, g5, g6, ds, dt, du, dv, dw, dx, g7, g8, g9, dy, dz i
	var dA, ha, V, hb, hc, dB, hd, dC, dD, dE, he, W, hf, hg, dF, dG i
	var dH, hh, hi, hj, dI, dJ, dK, hk, X, hl, hm, dL, hn, dM, dN, dO i
	var ho, Y, hp, hq, dP, dQ, dR, dS, dT, hr, hs, f, dU, dV, dW, dX i
	var dY, dZ i
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI j
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY j
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 j
	var d0, h8, d1, d2, h9, d3, ia, ib, d4, d5, ic, d6, id, d7, ie, ig d
	var ih, ii, ij, ik, il, im d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ep, eC, eG, gf, gn, gp, gq, gw, gF, gG, gH, gM, gU, gW, g3
	_, _, _ = g4, g5, hr
	d8 = m.G0
	c = d8 - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29512(m, c+200, l0, l1, l3, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+40, l2, i(160))
	A = e + 184
	switch aG + -97 {
	case 0, 5, 18:
		goto N
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto O
	case 2:
		goto P
	case 3:
		f = l5
		goto b
	case 4:
		goto Q
	case 8:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	default:
	}
	if aG == 48 {
		goto U
	}
O:
	aF = Fn29535(m, c+24, base.I32_extend8_s(aG))
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841994
	*I(p.Add(a, v(u(c))+12)) = 673809
	*I(p.Add(a, v(u(c))+8)) = 245071
	Fn29536(m, aF, c+8)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 448
	return f
U:
	ds = c + 128
	dt = 48
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dt)), 0, 8))) = h0
	du = 104
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = h1
	dv = 112
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dv)), 0, 8))) = h2
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h3
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h4
	*I(p.Add(a, v(u(c))+56)) = 0
	dw = 4
	*I(p.Add(a, v(u(c))+136)) = dw
	*I(p.Add(a, v(u(c))+72)) = dw
	h5 = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(c))+40)) = h5
	h6 = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(c))+96)) = h6
	h7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+160)) = h7
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 80, 1))))
	if g7 != 1 {
		goto t
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g9 = *I(p.Add(a, v(u(dx))+56))
	if g8 != g9 {
		goto t
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dz = c + 40
	dA = 0
	ha = m.G0
	V = ha - 16
	m.G0 = V
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ie
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*D(p.Add(a, u(V))) = ig
	hb = Fn29370(m, V+8, V)
	a = m.M
	if hb == dA {
		dB = dA
		goto W
	}
	hc = Fn29649(m, dy, dz)
	a = m.M
	dB = hc
W:
	m.G0 = V + 16
	if dB != 0 {
		dR = ds
		goto u
	}
t:
	hd = Fn29563(m, l0)
	a = m.M
	if base.B2i32(hd == 2) == 0 {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dD = c + 40
	dE = 0
	he = m.G0
	W = he - 16
	m.G0 = W
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = ih
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8)))
	*D(p.Add(a, u(W))) = ii
	hf = Fn29370(m, W+8, W)
	a = m.M
	if hf == dE {
		dF = dE
		goto Y
	}
	hg = Fn29649(m, dC, dD)
	a = m.M
	dF = hg
Y:
	m.G0 = W + 16
	if dF != 0 {
		dQ = ds
		goto Z
	}
X:
	dG = c + 192
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 1))))
	if hh != 1 {
		goto v
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	hj = *I(p.Add(a, v(u(dH))+56))
	if hi != hj {
		goto v
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dJ = c + 40
	dK = 0
	hk = m.G0
	X = hk - 16
	m.G0 = X
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ij
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	*D(p.Add(a, u(X))) = ik
	hl = Fn29370(m, X+8, X)
	a = m.M
	if hl == dK {
		dL = dK
		goto aa
	}
	hm = Fn29649(m, dI, dJ)
	a = m.M
	dL = hm
aa:
	m.G0 = X + 16
	if dL != 0 {
		dR = dG
		goto u
	}
v:
	hn = Fn29563(m, l1)
	a = m.M
	if base.B2i32(hn == 2) == 0 {
		goto w
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dN = c + 40
	dO = 0
	ho = m.G0
	Y = ho - 16
	m.G0 = Y
	il = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = il
	im = *D(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	*D(p.Add(a, u(Y))) = im
	hp = Fn29370(m, Y+8, Y)
	a = m.M
	if hp == dO {
		dP = dO
		goto ab
	}
	hq = Fn29649(m, dM, dN)
	a = m.M
	dP = hq
ab:
	m.G0 = Y + 16
	if dP == 0 {
		goto w
	}
	dQ = dG
Z:
	dS = dQ
	dT = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = dT
w:
	hr = Fn29517(m, l5, c+40)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	f = l5
	goto b
N:
	g5 = Fn29528(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	f = l5
	goto b
P:
	gy = Fn29528(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		f = l5
		goto b
	}
	cQ = 1
	*B(p.Add(a, v(u(c))+196)) = b(cQ)
	*B(p.Add(a, v(u(c))+132)) = b(cQ)
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gA != 0 {
		goto ad
	}
	R = e + 8
	S = e + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if gB != 0 {
		goto ae
	}
	n = c + 40
	cR = 0
	cS = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cT = S + cS<<4
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	*J(p.Add(a, u(n))) = hJ
	dZ = 48
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cT+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dZ)), 0, 8))) = hK
	cU = 56
	T = S + cS*cU
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = hL
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(T+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(T+cU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = hO
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hQ
	cV = Fn29539(m, l0)
	a = m.M
	cW = Fn29539(m, l1)
	a = m.M
	cX = cV | cW
	if cX != 0 {
		w = cR
		goto af
	}
	gC = Fn29525(m, R)
	a = m.M
	w = gC
af:
	if cV != 0 {
		x = cR
		goto ag
	}
	gD = Fn29550(m, R)
	a = m.M
	x = gD
ag:
	if cW == 0 {
		goto ah
	}
	cY = 0
	aD = base.B2i32(x == cY)
	aE = cY
l:
	if w != 0 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	c2 = 4
	*I(p.Add(a, v(u(n))+96)) = c2
	*I(p.Add(a, v(u(n))+32)) = c2
m:
	c7 = 4
	gI = *I(p.Add(a, v(u(c))+136))
	if gI == c7 {
		goto ai
	}
	c8 = 1
aj:
	gJ = *I(p.Add(a, v(u(c))+72))
	if gJ == 4 {
		goto ak
	}
	c9 = 1
al:
	bc = 3
	do = c9
am:
	*I(p.Add(a, v(u(c))+24)) = bc
	H = c + 40
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	switch dp + -2 {
	case 0:
		goto an
	case 1:
		bd = 2
		goto y
	default:
		be = dp
	}
ao:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	switch dq + -2 {
	case 0:
		goto ap
	case 1:
		bf = 2
		goto z
	default:
		bg = dq
	}
aq:
	if u(be+-1) < 2 {
		goto ar
	}
	if 1 < u(bg+-1) {
		goto as
	}
ar:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(H))+16)) = gR
as:
	dr = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 1))) = b(base.B2i32(bg != dr))
	*B(p.Add(a, v(u(H))+92)) = b(base.B2i32(be != dr))
	gS = Fn32365(m, c+40, e, bc, do, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		f = l5
		goto b
	}
	gU = Fn29517(m, l5, c+40)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	gh = Fn29528(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		f = l5
		goto b
	}
	ct = 1
	*B(p.Add(a, v(u(c))+196)) = b(ct)
	*B(p.Add(a, v(u(c))+132)) = b(ct)
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gj != 0 {
		f = l5
		goto b
	}
	l = c + 40
	a3 = e + 32
	aw = e + 8
	cu = 0
	cv = Fn29559(m, a3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cw = a3 + cv<<4
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	*J(p.Add(a, u(l))) = hB
	dX = 48
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dX)), 0, 8))) = hC
	cx = 56
	Q = a3 + cv*cx
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = hD
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(Q+dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hE
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = hG
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(Q+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hI
	cy = Fn29539(m, l0)
	a = m.M
	cz = Fn29539(m, l1)
	a = m.M
	cA = cy | cz
	if cA != 0 {
		s = cu
		goto at
	}
	gk = Fn29525(m, aw)
	a = m.M
	s = gk
at:
	if cy != 0 {
		t = cu
		goto au
	}
	gl = Fn29550(m, aw)
	a = m.M
	t = gl
au:
	if cz == 0 {
		goto av
	}
	cB = 0
	az = base.B2i32(t == cB)
	aA = cB
n:
	if s != 0 {
		goto A
	}
	if az == 0 {
		goto A
	}
	cF = 4
	*I(p.Add(a, v(u(l))+96)) = cF
	*I(p.Add(a, v(u(l))+32)) = cF
o:
	gr = *I(p.Add(a, v(u(c))+72))
	gs = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+24)) = 3
	G = c + 40
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	switch cK + -2 {
	case 0:
		goto aw
	case 1:
		a4 = 2
		goto B
	default:
		a5 = cK
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto ay
	case 1:
		a6 = 2
		goto C
	default:
		a7 = cL
	}
az:
	if u(a5+-1) < 2 {
		goto aA
	}
	if 1 < u(a7+-1) {
		goto aB
	}
aA:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = gt
aB:
	cM = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))) = b(base.B2i32(a7 != cM))
	*B(p.Add(a, v(u(G))+92)) = b(base.B2i32(a5 != cM))
	cN = 4
	if gs == cN {
		goto aC
	}
	cO = 1
aD:
	if gr == 4 {
		goto aE
	}
	cP = 1
aF:
	gu = Fn32365(m, c+40, e, 3, cP, l5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		f = l5
		goto b
	}
	gw = Fn29517(m, l5, c+40)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = l5
	goto b
T:
	eI = Fn29513(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn29519(m, l0, l1, c+40, e+32, A, g, l3)
	a = m.M
	ao = c + 136
	aU = c + 72
	ap = *I(p.Add(a, v(u(c))+136))
	bV = *I(p.Add(a, v(u(c))+72))
	if bV != 3 {
		goto aG
	}
	aV = 0
	eK = Fn29551(m, e)
	a = m.M
	if eK != 0 {
		C = aV
		goto f
	}
	aq = e + 8
	eL = Fn29550(m, aq)
	a = m.M
	if eL != 0 {
		C = aV
		goto f
	}
	eM = Fn29552(m, e)
	a = m.M
	if eM == 0 {
		C = aV
		goto f
	}
	eN = Fn29553(m, e)
	a = m.M
	if eN != 0 {
		goto aH
	}
	bW = 0
	bX = Fn29522(m, aq)
	a = m.M
	eO = Fn29526(m, aq)
	a = m.M
	if bX != bW-eO {
		C = bW
		goto f
	}
	if bX != 0 {
		C = 1
		goto f
	}
aH:
	bY = *I(p.Add(a, v(u(e))+12))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 4)))
	eR = Fn29554(m, aq)
	a = m.M
	eS = Fn29555(m, eP, eQ, eR)
	a = m.M
	C = base.B2i32(eS == -1)
f:
	if ap != 3 {
		goto aI
	}
	if C == 0 {
		goto D
	}
	aW = 0
	eT = Fn29553(m, e)
	a = m.M
	if eT != 0 {
		N = aW
		goto g
	}
	ar = e + 8
	eU = Fn29524(m, ar)
	a = m.M
	if eU != 0 {
		N = aW
		goto g
	}
	eV = Fn29556(m, e)
	a = m.M
	if eV == 0 {
		N = aW
		goto g
	}
	eW = Fn29551(m, e)
	a = m.M
	if eW != 0 {
		goto aJ
	}
	bZ = 0
	b0 = Fn29523(m, ar)
	a = m.M
	eX = Fn29525(m, ar)
	a = m.M
	if b0 != bZ-eX {
		N = bZ
		goto g
	}
	if b0 != 0 {
		N = 1
		goto g
	}
aJ:
	b1 = *I(p.Add(a, v(u(e))+16))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 12, 4)))
	e0 = Fn29557(m, ar)
	a = m.M
	e1 = Fn29555(m, eY, eZ, e0)
	a = m.M
	N = base.B2i32(e1 == -1)
g:
	if N == 0 {
		goto D
	}
	b2 = 1
	*I(p.Add(a, v(u(c))+136)) = b2
	*I(p.Add(a, v(u(c))+72)) = b2
c:
	a1 = c + 56
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cn != 3 {
		goto E
	}
	if cm != 3 {
		goto E
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if f8 == 3 {
		goto aK
	}
	co = 5
aL:
	a2 = 4
	cs = co
aM:
	*I(p.Add(a, u(aU))) = a2
	*I(p.Add(a, u(a1))) = cs
	*I(p.Add(a, u(ao))) = a2
aN:
	gd = Fn32363(m, c+40, e, l5)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		f = l5
		goto b
	}
	gf = Fn29517(m, l5, c+40)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = l5
	goto b
R:
	an = c + 40
	aS = e + 32
	bR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4))) = bR
	dU = 48
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(e+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dU)), 0, 8))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*J(p.Add(a, u(an))) = hu
	dV = 112
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dV)), 0, 8))) = hv
	dW = 104
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dW)), 0, 8))) = hw
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(e+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(e+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 120, 8))) = hA
	bS = c + 72
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aT = 1
	bU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT != aT)<<(uint(bU)%32))), 0, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT == aT)<<(uint(bU)%32))), 0, 4))) = bR
	eE = *I(p.Add(a, v(u(c))+72))
	if eE != 2 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+72)) = 1
aO:
	eF = *I(p.Add(a, v(u(c))+136))
	if eF != 2 {
		goto aP
	}
	*I(p.Add(a, v(u(c))+136)) = 1
aP:
	eG = Fn29517(m, l5, c+40)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	f = l5
	goto b
S:
	ea = Fn29513(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = l5
		goto b
	}
	bh = e + 32
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if ec != 1 {
		goto aQ
	}
	h = c + 40
	K = e + 8
	Fn29545(m, h, 4, bh, A)
	a = m.M
	ed = Fn29539(m, l0)
	a = m.M
	aj = Fn29539(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if aj == 0 {
		goto aR
	}
	Z = 0
	if q == Z {
		aI = Z
		goto F
	}
	aa = Z
	y = Z
	ab = Z
aS:
	if y != 1 {
		goto G
	}
	if aa&q != -1 {
		goto G
	}
	bl = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bl
	*I(p.Add(a, v(u(h))+32)) = bl
	eg = 1
	*B(p.Add(a, v(u(h))+20)) = b(eg)
d:
	et = *I(p.Add(a, v(u(c))+72))
	if et != 3 {
		goto aT
	}
	eu = 1
	*B(p.Add(a, v(u(c))+196)) = b(eu)
aT:
	aP = c + 72
	am = c + 136
	ev = *I(p.Add(a, v(u(c))+136))
	if ev != 3 {
		goto aU
	}
	ew = 1
	*B(p.Add(a, v(u(c))+132)) = b(ew)
aU:
	aQ = c + 56
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL != 3 {
		goto H
	}
	if bK != 3 {
		goto H
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ex == 3 {
		goto aV
	}
	bM = 5
aW:
	aR = 4
	bQ = bM
aX:
	*I(p.Add(a, u(aP))) = aR
	*I(p.Add(a, u(aQ))) = bQ
	*I(p.Add(a, u(am))) = aR
aY:
	eC = Fn29517(m, l5, c+40)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	f = l5
	goto b
aQ:
	k = c + 40
	L = e + 20
	Fn29545(m, k, 4, bh, A)
	a = m.M
	el = Fn29539(m, l1)
	a = m.M
	al = Fn29539(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if al == 0 {
		goto aZ
	}
	ad = 0
	if r == ad {
		aM = ad
		goto I
	}
	ae = ad
	z = ad
	af = ad
a0:
	if z != 1 {
		goto J
	}
	if ae&r != -1 {
		goto J
	}
	bA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bA
	*I(p.Add(a, v(u(k))+32)) = bA
	eo = 1
	*B(p.Add(a, v(u(k))+20)) = b(eo)
e:
	goto d
a1:
	ee = Fn29524(m, K)
	a = m.M
	ef = Fn29546(m, K)
	a = m.M
	aa = aH
	y = ee
	ab = ef
	goto aS
F:
	bi = c + 72
	bj = -1
	bk = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI == bj)<<(uint(bk)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI != bj)<<(uint(bk)%32))), 0, 4))) = 1
	goto d
aR:
	aH = Fn29522(m, K)
	a = m.M
	if q != 0-aH {
		goto a1
	}
	aI = aH
	goto F
G:
	if y != -1 {
		goto p
	}
	if q != 1 {
		goto p
	}
	if aa != 1 {
		goto p
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bm = 3
	if ab != -1 {
		goto a2
	}
	bn = aJ
a3:
	if aj != 0 {
		goto a4
	}
	bo = bn
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	goto d
p:
	eh = base.B2i32(q != y)
	if q != y {
		goto K
	}
	if q != aa {
		goto K
	}
	bp = 1
	bq = base.B2i32(y == bp) ^ (aj | base.B2i32(ab != 0))
	ak = bq ^ bp
	if ed|aj != 0 {
		ac = ak
		goto q
	}
	if ab*q != -1 {
		ac = ak
		goto q
	}
	ei = Fn29547(m, K)
	a = m.M
	ej = Fn29548(m, K)
	a = m.M
	if ei*ej != 1 {
		ac = ak
		goto q
	}
	ek = Fn29549(m, K)
	a = m.M
	if ek*ab == -1 {
		goto a6
	}
	br = ak
a7:
	ac = br
q:
	bs = c + 72
	bt = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+ac<<(uint(bt)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+(ac^aK)<<(uint(bt)%32))), 0, 4))) = 2
	goto d
a2:
	bn = bm
	goto a3
a4:
	bo = bm
	goto a5
K:
	if aa != 0 {
		goto a8
	}
	if q != y {
		goto a9
	}
	bu = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bu
	*I(p.Add(a, v(u(h))+32)) = bu
	goto d
a6:
	br = bq
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bv = 1
	if y == bv {
		goto ba
	}
	bw = bv
bb:
	*I(p.Add(a, v(u(h))+32)) = bw
	goto d
ba:
	bw = 2
	goto bb
bc:
	em = Fn29524(m, L)
	a = m.M
	en = Fn29546(m, L)
	a = m.M
	ae = aL
	z = em
	af = en
	goto a0
I:
	bx = c + 72
	by = -1
	bz = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM != by)<<(uint(bz)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM == by)<<(uint(bz)%32))), 0, 4))) = 1
	goto e
aZ:
	aL = Fn29522(m, L)
	a = m.M
	if r != 0-aL {
		goto bc
	}
	aM = aL
	goto I
J:
	if z != -1 {
		goto r
	}
	if r != 1 {
		goto r
	}
	if ae != 1 {
		goto r
	}
	aN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aN
	*B(p.Add(a, v(u(k))+20)) = b(aN)
	bB = 3
	if af != -1 {
		goto bd
	}
	bC = aN
be:
	if al != 0 {
		goto bf
	}
	bD = bC
bg:
	*I(p.Add(a, v(u(k))+32)) = bD
	goto e
r:
	ep = base.B2i32(r != z)
	if r != z {
		goto L
	}
	if r != ae {
		goto L
	}
	ag = base.B2i32(z == 1) ^ (al | base.B2i32(af != 0))
	if el|al != 0 {
		ah = ag
		goto s
	}
	if af*r != -1 {
		ah = ag
		goto s
	}
	eq = Fn29547(m, L)
	a = m.M
	er = Fn29548(m, L)
	a = m.M
	if eq*er != 1 {
		ah = ag
		goto s
	}
	es = Fn29549(m, L)
	a = m.M
	if es*af == -1 {
		goto bh
	}
	bE = ag
bi:
	ah = bE
s:
	bF = c + 72
	bG = 6
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+ah<<(uint(bG)%32))), 0, 4))) = aO
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+(ah^aO)<<(uint(bG)%32))), 0, 4))) = 2
	goto e
bd:
	bC = bB
	goto be
bf:
	bD = bB
	goto bg
L:
	if ae != 0 {
		goto bj
	}
	if r != z {
		goto bk
	}
	bH = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bH
	*I(p.Add(a, v(u(k))+32)) = bH
	goto e
bh:
	bE = ag ^ 1
	goto bi
bj:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bI = 1
	if z == bI {
		goto bl
	}
	bJ = bI
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bJ
	goto e
bl:
	bJ = 2
	goto bm
H:
	bN = bL + -2
	if 2 < u(bN) {
		bO = bK
		goto bn
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2)), 10842596, 4)))
	*I(p.Add(a, u(aP))) = ey
	ez = *I(p.Add(a, u(am)))
	bO = ez
bn:
	bP = bO + -2
	if 2 < u(bP) {
		goto bo
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 10842596, 4)))
	*I(p.Add(a, u(am))) = eA
bo:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eB != 8 {
		goto aY
	}
	aR = 1
	bQ = 4
	goto aX
aV:
	bM = 6
	goto aW
aG:
	if ap != 3 {
		goto bp
	}
	aX = 0
	e8 = Fn29553(m, e)
	a = m.M
	if e8 != 0 {
		O = aX
		goto h
	}
	as = e + 8
	e9 = Fn29524(m, as)
	a = m.M
	if e9 != 0 {
		O = aX
		goto h
	}
	fa = Fn29556(m, e)
	a = m.M
	if fa == 0 {
		O = aX
		goto h
	}
	fb = Fn29551(m, e)
	a = m.M
	if fb != 0 {
		goto bq
	}
	b5 = 0
	b6 = Fn29523(m, as)
	a = m.M
	fc = Fn29525(m, as)
	a = m.M
	if b6 != b5-fc {
		O = b5
		goto h
	}
	if b6 != 0 {
		O = 1
		goto h
	}
bq:
	b7 = *I(p.Add(a, v(u(e))+16))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	ff = Fn29557(m, as)
	a = m.M
	fg = Fn29555(m, fd, fe, ff)
	a = m.M
	O = base.B2i32(fg == -1)
h:
	if O == 0 {
		goto br
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	fj = Fn29554(m, g)
	a = m.M
	fk = Fn29558(m, fh, fi, fj)
	a = m.M
	if fk != 0 {
		goto bs
	}
	fl = 1
	*B(p.Add(a, v(u(c))+196)) = b(fl)
	goto c
aI:
	if C == 0 {
		goto bt
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	e4 = Fn29557(m, g)
	a = m.M
	e5 = Fn29558(m, e2, e3, e4)
	a = m.M
	if e5 != 0 {
		goto bu
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+132)) = b(e6)
	goto c
D:
	b3 = 1
	*B(p.Add(a, v(u(c))+196)) = b(b3)
	*B(p.Add(a, v(u(c))+132)) = b(b3)
	goto c
bt:
	e7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(e7)
	goto c
bu:
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
bp:
	switch bV {
	case 0:
		goto bv
	default:
		goto c
	case 4:
		goto bw
	}
br:
	fm = 1
	*B(p.Add(a, v(u(c))+132)) = b(fm)
	goto c
bs:
	*I(p.Add(a, v(u(c))+136)) = 1
	goto c
bv:
	if ap != 0 {
		goto c
	}
	aZ = 0
	fE = Fn29551(m, e)
	a = m.M
	if fE != 0 {
		E = aZ
		goto i
	}
	au = e + 8
	fF = Fn29550(m, au)
	a = m.M
	if fF != 0 {
		E = aZ
		goto i
	}
	fG = Fn29552(m, e)
	a = m.M
	if fG == 0 {
		E = aZ
		goto i
	}
	fH = Fn29553(m, e)
	a = m.M
	if fH != 0 {
		goto bx
	}
	cf = 0
	cg = Fn29522(m, au)
	a = m.M
	fI = Fn29526(m, au)
	a = m.M
	if cg != cf-fI {
		E = cf
		goto i
	}
	if cg != 0 {
		E = 1
		goto i
	}
bx:
	ch = *I(p.Add(a, v(u(e))+12))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 12, 4)))
	fL = Fn29554(m, au)
	a = m.M
	fM = Fn29555(m, fJ, fK, fL)
	a = m.M
	E = base.B2i32(fM == -1)
i:
	a0 = 0
	fN = Fn29553(m, e)
	a = m.M
	if fN != 0 {
		F = a0
		goto j
	}
	av = e + 8
	fO = Fn29524(m, av)
	a = m.M
	if fO != 0 {
		F = a0
		goto j
	}
	fP = Fn29556(m, e)
	a = m.M
	if fP == 0 {
		F = a0
		goto j
	}
	fQ = Fn29551(m, e)
	a = m.M
	if fQ != 0 {
		goto by
	}
	ci = 0
	cj = Fn29523(m, av)
	a = m.M
	fR = Fn29525(m, av)
	a = m.M
	if cj != ci-fR {
		F = ci
		goto j
	}
	if cj != 0 {
		F = 1
		goto j
	}
by:
	ck = *I(p.Add(a, v(u(e))+16))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4)))
	fU = Fn29557(m, av)
	a = m.M
	fV = Fn29555(m, fS, fT, fU)
	a = m.M
	F = base.B2i32(fV == -1)
j:
	if E != 0 {
		goto bz
	}
	if F == 0 {
		goto c
	}
bz:
	cl = 1
	*I(p.Add(a, v(u(c))+136)) = cl
	*I(p.Add(a, v(u(c))+72)) = cl
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 12, 4)))
	fY = Fn29557(m, g)
	a = m.M
	fZ = Fn29554(m, g)
	a = m.M
	f0 = Fn29558(m, fX, fY, fZ)
	a = m.M
	if f0 != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+72)) = 4
	if E == 0 {
		goto M
	}
	f1 = 1
	*B(p.Add(a, v(u(c))+132)) = b(f1)
M:
	f2 = *I(p.Add(a, v(u(g))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 12, 4)))
	f4 = Fn29554(m, g)
	a = m.M
	f5 = Fn29557(m, g)
	a = m.M
	f6 = Fn29558(m, f3, f4, f5)
	a = m.M
	if f6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 4
	if F == 0 {
		goto c
	}
	f7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(f7)
	goto c
bw:
	if ap != 4 {
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	fp = Fn29554(m, g)
	a = m.M
	fq = Fn29558(m, fn, fo, fp)
	a = m.M
	ca = *I(p.Add(a, v(u(g))+8))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	ft = Fn29557(m, g)
	a = m.M
	fu = Fn29558(m, fr, fs, ft)
	a = m.M
	if fq != 0-fu {
		goto c
	}
	aY = 0
	fv = Fn29551(m, e)
	a = m.M
	if fv != 0 {
		P = aY
		goto k
	}
	at = e + 8
	fw = Fn29550(m, at)
	a = m.M
	if fw != 0 {
		P = aY
		goto k
	}
	fx = Fn29552(m, e)
	a = m.M
	if fx == 0 {
		P = aY
		goto k
	}
	fy = Fn29553(m, e)
	a = m.M
	if fy != 0 {
		goto bA
	}
	cb = 0
	cc = Fn29522(m, at)
	a = m.M
	fz = Fn29526(m, at)
	a = m.M
	if cc != cb-fz {
		P = cb
		goto k
	}
	if cc != 0 {
		P = 1
		goto k
	}
bA:
	cd = *I(p.Add(a, v(u(e))+12))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	fC = Fn29554(m, at)
	a = m.M
	fD = Fn29555(m, fA, fB, fC)
	a = m.M
	P = base.B2i32(fD == -1)
k:
	if P == 0 {
		goto c
	}
	ce = 1
	*I(p.Add(a, v(u(c))+136)) = ce
	*I(p.Add(a, v(u(c))+72)) = ce
	goto c
E:
	cp = cn + -2
	if 2 < u(cp) {
		cq = cm
		goto bB
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 10842596, 4)))
	*I(p.Add(a, u(aU))) = f9
	ga = *I(p.Add(a, u(ao)))
	cq = ga
bB:
	cr = cq + -2
	if 2 < u(cr) {
		goto bC
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(cr<<2)), 10842596, 4)))
	*I(p.Add(a, u(ao))) = gb
bC:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if gc != 8 {
		goto aN
	}
	a2 = 1
	cs = 4
	goto aM
aK:
	co = 6
	goto aL
av:
	ax = Fn29522(m, aw)
	a = m.M
	cC = base.B2i32(t == ax)
	if t != ax {
		az = cC
		aA = ax
		goto n
	}
	if cA^1 == 0 {
		az = cC
		aA = ax
		goto n
	}
	gm = Fn29526(m, aw)
	a = m.M
	if gm*s != -1 {
		az = 1
		aA = t
		goto n
	}
	ay = 1
	gn = base.B2i32(s == ay)
	if s == ay {
		goto bD
	}
	cD = ay
bE:
	*I(p.Add(a, v(u(l))+96)) = cD
	if s == ay {
		goto bF
	}
	cE = 2
bG:
	*I(p.Add(a, v(u(l))+32)) = cE
	goto o
bD:
	cD = 2
	goto bE
bF:
	cE = 1
	goto bG
A:
	if aA*t == -1 {
		goto bH
	}
	gp = base.B2i32(s == -1)
	if s == -1 {
		goto bI
	}
	cG = 2
bJ:
	*I(p.Add(a, v(u(l))+96)) = cG
	if s == -1 {
		goto bK
	}
	cH = 1
bL:
	*I(p.Add(a, v(u(l))+32)) = cH
	goto o
bH:
	gq = base.B2i32(t == -1)
	if t == -1 {
		goto bM
	}
	cI = 2
bN:
	*I(p.Add(a, v(u(l))+96)) = cI
	if t == -1 {
		goto bO
	}
	cJ = 1
bP:
	*I(p.Add(a, v(u(l))+32)) = cJ
	goto o
bI:
	cG = 1
	goto bJ
bK:
	cH = 2
	goto bL
bM:
	cI = 1
	goto bN
bO:
	cJ = 2
	goto bP
B:
	*I(p.Add(a, v(u(G))+32)) = a4
	a5 = a4
	goto ax
aw:
	a4 = 1
	goto B
C:
	*I(p.Add(a, v(u(G))+96)) = a6
	a7 = a6
	goto az
ay:
	a6 = 1
	goto C
aC:
	cO = cN
	goto aD
aE:
	cP = cO
	goto aF
ad:
	gW = Fn32366(m, c+40, e, l5)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn32367(m, l0, l1, c+40, c+444, e, e+8, 4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+444))
	f = gZ
	goto b
ae:
	o = c + 40
	da = 0
	db = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	dc = S + db<<4
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 8)))
	*J(p.Add(a, u(o))) = hR
	dY = 48
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dY)), 0, 8))) = hS
	dd = 56
	U = S + db*dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(U+dd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hT
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(U+dY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = hV
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hW
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hY
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	df = Fn29539(m, l0)
	a = m.M
	dg = Fn29539(m, l1)
	a = m.M
	if df != 0 {
		a8 = da
		goto bQ
	}
	gK = Fn29550(m, R)
	a = m.M
	a8 = gK
bQ:
	if dg != 0 {
		a9 = da
		goto bR
	}
	gL = Fn29524(m, R)
	a = m.M
	a9 = gL
bR:
	dh = 1
	if de == dh {
		goto bS
	}
	di = a9
bT:
	ai = di * de
	gM = base.B2i32(ai == 1)
	if ai == 1 {
		goto bU
	}
	dj = dh
bV:
	if ai != 0 {
		goto bW
	}
	dk = 4
bX:
	*I(p.Add(a, v(u(o))+96)) = dk
	if ai == 1 {
		goto bY
	}
	dl = 2
bZ:
	if ai != 0 {
		goto b0
	}
	dm = 4
b1:
	*I(p.Add(a, v(u(o))+32)) = dm
	if df|base.B2i32(a8 != 0) != 0 {
		goto b2
	}
	gN = Fn29560(m, l0)
	a = m.M
	ba = gN
b3:
	d0 = *D(p.Add(a, u(o)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	d1 = base.F64_sub(d0, h8)
	d2 = *D(p.Add(a, v(u(o))+8))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	d3 = base.F64_sub(d2, h9)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(d1, d1), base.F64_mul(d3, d3))
	if dg|base.B2i32(a9 != 0) != 0 {
		goto b4
	}
	gP = Fn29560(m, l1)
	a = m.M
	ia = *D(p.Add(a, v(u(o))+8))
	ib = *D(p.Add(a, u(o)))
	bb = gP
	d4 = ib
	d5 = ia
b5:
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	d6 = base.F64_sub(d4, ic)
	id = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	d7 = base.F64_sub(d5, id)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(d6, d6), base.F64_mul(d7, d7))
	dn = 4
	bc = dn
	do = dn
	goto am
ah:
	aB = Fn29522(m, R)
	a = m.M
	cZ = base.B2i32(x == aB)
	if x != aB {
		aD = cZ
		aE = aB
		goto l
	}
	if cX^1 == 0 {
		aD = cZ
		aE = aB
		goto l
	}
	gE = Fn29526(m, R)
	a = m.M
	if gE*w != -1 {
		aD = 1
		aE = x
		goto l
	}
	aC = 1
	gF = base.B2i32(w == aC)
	if w == aC {
		goto b6
	}
	c0 = aC
b7:
	*I(p.Add(a, v(u(n))+96)) = c0
	if w == aC {
		goto b8
	}
	c1 = 2
b9:
	*I(p.Add(a, v(u(n))+32)) = c1
	goto m
b6:
	c0 = 2
	goto b7
b8:
	c1 = 1
	goto b9
x:
	if aE*x == -1 {
		goto ca
	}
	gG = base.B2i32(w == -1)
	if w == -1 {
		goto cb
	}
	c3 = 2
cc:
	*I(p.Add(a, v(u(n))+96)) = c3
	if w == -1 {
		goto cd
	}
	c4 = 1
ce:
	*I(p.Add(a, v(u(n))+32)) = c4
	goto m
ca:
	gH = base.B2i32(x == -1)
	if x == -1 {
		goto cf
	}
	c5 = 2
cg:
	*I(p.Add(a, v(u(n))+96)) = c5
	if x == -1 {
		goto ch
	}
	c6 = 1
ci:
	*I(p.Add(a, v(u(n))+32)) = c6
	goto m
cb:
	c3 = 1
	goto cc
cd:
	c4 = 2
	goto ce
cf:
	c5 = 1
	goto cg
ch:
	c6 = 2
	goto ci
ai:
	c8 = c7
	goto aj
ak:
	c9 = c8
	goto al
bS:
	di = a8
	goto bT
bU:
	dj = 2
	goto bV
bW:
	dk = dj
	goto bX
bY:
	dl = 1
	goto bZ
b0:
	dm = dl
	goto b1
b2:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ba = gO
	goto b3
b4:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bb = gQ
	d4 = d0
	d5 = d2
	goto b5
y:
	*I(p.Add(a, v(u(H))+32)) = bd
	be = bd
	goto ao
an:
	bd = 1
	goto y
z:
	*I(p.Add(a, v(u(H))+96)) = bf
	bg = bf
	goto aq
ap:
	bf = 1
	goto z
V:
	g2 = i(m.ExcTag)
	hZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 10840972
	g3 = Fn7946(m, aF+4)
	a = m.M
	g4 = Fn8959(m, aF)
	a = m.M
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(hZ)
		m.ExcPending = 1
	}
	goto a
u:
	dS = dR
	dT = 1
	goto ac
}
func Fn32389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d8, c, e, d9, aG, A, ea, eb, bh, ec, h, K, ed, aj, q, Z i
	var aH, aI, bi, bj, bk, ee, ef, aa, y, ab, bl, eg, aJ, bm, bn, bo i
	var eh, bp, bq, ak, ei, ej, ek, br, ac, bs, bt, aK, bu, bv, bw, k i
	var L, el, al, r, ad, aL, aM, bx, by, bz, em, en, ae, z, af, bA i
	var eo, aN, bB, bC, bD, ep, ag, eq, er, es, bE, ah, bF, bG, aO, bH i
	var bI, bJ, et, eu, aP, am, ev, ew, aQ, bK, bL, ex, bM, bN, ey, ez i
	var bO, bP, eA, eB, aR, bQ, eC, eD, an, aS, bR, bS, bT, aT, bU, eE i
	var eF, eG, eH, eI, eJ, g, ao, aU, ap, bV, aV, eK, aq, eL, eM, eN i
	var bW, bX, eO, bY, eP, eQ, eR, eS, C, aW, eT, ar, eU, eV, eW, bZ i
	var b0, eX, b1, eY, eZ, e0, e1, N, b2, b3, b4, e2, e3, e4, e5, e6 i
	var e7, aX, e8, as, e9, fa, fb, b5, b6, fc, b7, fd, fe, ff, fg, O i
	var b8, fh, fi, fj, fk, fl, fm, b9, fn, fo, fp, fq, ca, fr, fs, ft i
	var fu, aY, fv, at, fw, fx, fy, cb, cc, fz, cd, fA, fB, fC, fD, P i
	var ce, aZ, fE, au, fF, fG, fH, cf, cg, fI, ch, fJ, fK, fL, fM, E i
	var a0, fN, av, fO, fP, fQ, ci, cj, fR, ck, fS, fT, fU, fV, F, cl i
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, a1, cm, cn, f8 i
	var co, cp, f9, ga, cq, cr, gb, gc, a2, cs, gd, ge, gf, gg, gh, gi i
	var ct, gj, l, a3, aw, cu, cv, cw, cx, Q, cy, cz, cA, gk, s, gl i
	var t, cB, ax, cC, gm, ay, gn, cD, cE, az, aA, cF, gp, cG, cH, gq i
	var cI, cJ, gr, gs, G, cK, a4, a5, cL, a6, a7, gt, cM, cN, cO, cP i
	var gu, gv, gw, gx, gy, gz, cQ, gA, R, S, gB, n, cR, cS, cT, cU i
	var T, cV, cW, cX, gC, w, gD, x, cY, aB, cZ, gE, aC, gF, c0, c1 i
	var aD, aE, c2, gG, c3, c4, gH, c5, c6, c7, gI, c8, gJ, c9, o, da i
	var db, dc, dd, U, de, df, dg, gK, a8, gL, a9, dh, di, ai, gM, dj i
	var dk, dl, dm, gN, gO, ba, gP, gQ, bb, dn, bc, do, H, dp, bd, be i
	var dq, bf, bg, gR, dr, gS, gT, gU, gV, gW, gX, gY, gZ, aF, g0, g1 i
	var g2, g3, g4, g5, g6, ds, dt, du, dv, dw, dx, g7, g8, g9, dy, dz i
	var dA, ha, V, hb, hc, dB, hd, dC, dD, dE, he, W, hf, hg, dF, dG i
	var dH, hh, hi, hj, dI, dJ, dK, hk, X, hl, hm, dL, hn, dM, dN, dO i
	var ho, Y, hp, hq, dP, dQ, dR, dS, dT, hr, hs, f, dU, dV, dW, dX i
	var dY, dZ i
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI j
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY j
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7 j
	var d0, h8, d1, d2, h9, d3, ia, ib, d4, d5, ic, d6, id, d7, ie, ig d
	var ih, ii, ij, ik, il, im d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, ep, eC, eG, gf, gn, gp, gq, gw, gF, gG, gH, gM, gU, gW, g3
	_, _, _ = g4, g5, hr
	d8 = m.G0
	c = d8 - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29512(m, c+200, l0, l1, l3, l4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+40, l2, i(160))
	A = e + 184
	switch aG + -97 {
	case 0, 5, 18:
		goto N
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto O
	case 2:
		goto P
	case 3:
		f = l5
		goto b
	case 4:
		goto Q
	case 8:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	default:
	}
	if aG == 48 {
		goto U
	}
O:
	aF = Fn29535(m, c+24, base.I32_extend8_s(aG))
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841994
	*I(p.Add(a, v(u(c))+12)) = 669101
	*I(p.Add(a, v(u(c))+8)) = 245071
	Fn29536(m, aF, c+8)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 448
	return f
U:
	ds = c + 128
	dt = 48
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dt)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dt)), 0, 8))) = h0
	du = 104
	h1 = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = h1
	dv = 112
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dv)), 0, 8))) = h2
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = h3
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+dv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h4
	*I(p.Add(a, v(u(c))+56)) = 0
	dw = 4
	*I(p.Add(a, v(u(c))+136)) = dw
	*I(p.Add(a, v(u(c))+72)) = dw
	h5 = *J(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(c))+40)) = h5
	h6 = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, v(u(c))+96)) = h6
	h7 = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+160)) = h7
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 80, 1))))
	if g7 != 1 {
		goto t
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g9 = *I(p.Add(a, v(u(dx))+56))
	if g8 != g9 {
		goto t
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	dz = c + 40
	dA = 0
	ha = m.G0
	V = ha - 16
	m.G0 = V
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(dy)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ie
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 8)))
	*D(p.Add(a, u(V))) = ig
	hb = Fn29370(m, V+8, V)
	a = m.M
	if hb == dA {
		dB = dA
		goto W
	}
	hc = Fn29649(m, dy, dz)
	a = m.M
	dB = hc
W:
	m.G0 = V + 16
	if dB != 0 {
		dR = ds
		goto u
	}
t:
	hd = Fn29563(m, l0)
	a = m.M
	if base.B2i32(hd == 2) == 0 {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dD = c + 40
	dE = 0
	he = m.G0
	W = he - 16
	m.G0 = W
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(dC)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = ih
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8)))
	*D(p.Add(a, u(W))) = ii
	hf = Fn29370(m, W+8, W)
	a = m.M
	if hf == dE {
		dF = dE
		goto Y
	}
	hg = Fn29649(m, dC, dD)
	a = m.M
	dF = hg
Y:
	m.G0 = W + 16
	if dF != 0 {
		dQ = ds
		goto Z
	}
X:
	dG = c + 192
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 1))))
	if hh != 1 {
		goto v
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	hj = *I(p.Add(a, v(u(dH))+56))
	if hi != hj {
		goto v
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	dJ = c + 40
	dK = 0
	hk = m.G0
	X = hk - 16
	m.G0 = X
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8))) = ij
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8)))
	*D(p.Add(a, u(X))) = ik
	hl = Fn29370(m, X+8, X)
	a = m.M
	if hl == dK {
		dL = dK
		goto aa
	}
	hm = Fn29649(m, dI, dJ)
	a = m.M
	dL = hm
aa:
	m.G0 = X + 16
	if dL != 0 {
		dR = dG
		goto u
	}
v:
	hn = Fn29563(m, l1)
	a = m.M
	if base.B2i32(hn == 2) == 0 {
		goto w
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dN = c + 40
	dO = 0
	ho = m.G0
	Y = ho - 16
	m.G0 = Y
	il = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = il
	im = *D(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	*D(p.Add(a, u(Y))) = im
	hp = Fn29370(m, Y+8, Y)
	a = m.M
	if hp == dO {
		dP = dO
		goto ab
	}
	hq = Fn29649(m, dM, dN)
	a = m.M
	dP = hq
ab:
	m.G0 = Y + 16
	if dP == 0 {
		goto w
	}
	dQ = dG
Z:
	dS = dQ
	dT = 2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4))) = dT
w:
	hr = Fn29517(m, l5, c+40)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	f = l5
	goto b
N:
	g5 = Fn29528(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	f = l5
	goto b
P:
	gy = Fn29528(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		f = l5
		goto b
	}
	cQ = 1
	*B(p.Add(a, v(u(c))+196)) = b(cQ)
	*B(p.Add(a, v(u(c))+132)) = b(cQ)
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gA != 0 {
		goto ad
	}
	R = e + 8
	S = e + 32
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if gB != 0 {
		goto ae
	}
	n = c + 40
	cR = 0
	cS = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	cT = S + cS<<4
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	*J(p.Add(a, u(n))) = hJ
	dZ = 48
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(cT+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dZ)), 0, 8))) = hK
	cU = 56
	T = S + cS*cU
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = hL
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(T+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(T+cU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hN
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = hO
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(T+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hP
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hQ
	cV = Fn29539(m, l0)
	a = m.M
	cW = Fn29539(m, l1)
	a = m.M
	cX = cV | cW
	if cX != 0 {
		w = cR
		goto af
	}
	gC = Fn29525(m, R)
	a = m.M
	w = gC
af:
	if cV != 0 {
		x = cR
		goto ag
	}
	gD = Fn29550(m, R)
	a = m.M
	x = gD
ag:
	if cW == 0 {
		goto ah
	}
	cY = 0
	aD = base.B2i32(x == cY)
	aE = cY
l:
	if w != 0 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	c2 = 4
	*I(p.Add(a, v(u(n))+96)) = c2
	*I(p.Add(a, v(u(n))+32)) = c2
m:
	c7 = 4
	gI = *I(p.Add(a, v(u(c))+136))
	if gI == c7 {
		goto ai
	}
	c8 = 1
aj:
	gJ = *I(p.Add(a, v(u(c))+72))
	if gJ == 4 {
		goto ak
	}
	c9 = 1
al:
	bc = 3
	do = c9
am:
	*I(p.Add(a, v(u(c))+24)) = bc
	H = c + 40
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	switch dp + -2 {
	case 0:
		goto an
	case 1:
		bd = 2
		goto y
	default:
		be = dp
	}
ao:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 96, 4)))
	switch dq + -2 {
	case 0:
		goto ap
	case 1:
		bf = 2
		goto z
	default:
		bg = dq
	}
aq:
	if u(be+-1) < 2 {
		goto ar
	}
	if 1 < u(bg+-1) {
		goto as
	}
ar:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(H))+16)) = gR
as:
	dr = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 1))) = b(base.B2i32(bg != dr))
	*B(p.Add(a, v(u(H))+92)) = b(base.B2i32(be != dr))
	gS = Fn32393(m, c+40, e, bc, do, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		f = l5
		goto b
	}
	gU = Fn29517(m, l5, c+40)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	gh = Fn29528(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		f = l5
		goto b
	}
	ct = 1
	*B(p.Add(a, v(u(c))+196)) = b(ct)
	*B(p.Add(a, v(u(c))+132)) = b(ct)
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if gj != 0 {
		f = l5
		goto b
	}
	l = c + 40
	a3 = e + 32
	aw = e + 8
	cu = 0
	cv = Fn29559(m, a3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cw = a3 + cv<<4
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	*J(p.Add(a, u(l))) = hB
	dX = 48
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dX)), 0, 8))) = hC
	cx = 56
	Q = a3 + cv*cx
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = hD
	hE = *J(p.Add(a, base.MemoryEA(m, v(u(Q+dX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hE
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+cx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hF
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = hG
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hH
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(Q+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hI
	cy = Fn29539(m, l0)
	a = m.M
	cz = Fn29539(m, l1)
	a = m.M
	cA = cy | cz
	if cA != 0 {
		s = cu
		goto at
	}
	gk = Fn29525(m, aw)
	a = m.M
	s = gk
at:
	if cy != 0 {
		t = cu
		goto au
	}
	gl = Fn29550(m, aw)
	a = m.M
	t = gl
au:
	if cz == 0 {
		goto av
	}
	cB = 0
	az = base.B2i32(t == cB)
	aA = cB
n:
	if s != 0 {
		goto A
	}
	if az == 0 {
		goto A
	}
	cF = 4
	*I(p.Add(a, v(u(l))+96)) = cF
	*I(p.Add(a, v(u(l))+32)) = cF
o:
	gr = *I(p.Add(a, v(u(c))+72))
	gs = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+24)) = 3
	G = c + 40
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	switch cK + -2 {
	case 0:
		goto aw
	case 1:
		a4 = 2
		goto B
	default:
		a5 = cK
	}
ax:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch cL + -2 {
	case 0:
		goto ay
	case 1:
		a6 = 2
		goto C
	default:
		a7 = cL
	}
az:
	if u(a5+-1) < 2 {
		goto aA
	}
	if 1 < u(a7+-1) {
		goto aB
	}
aA:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = gt
aB:
	cM = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 1))) = b(base.B2i32(a7 != cM))
	*B(p.Add(a, v(u(G))+92)) = b(base.B2i32(a5 != cM))
	cN = 4
	if gs == cN {
		goto aC
	}
	cO = 1
aD:
	if gr == 4 {
		goto aE
	}
	cP = 1
aF:
	gu = Fn32393(m, c+40, e, 3, cP, l5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		f = l5
		goto b
	}
	gw = Fn29517(m, l5, c+40)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = l5
	goto b
T:
	eI = Fn29513(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn29519(m, l0, l1, c+40, e+32, A, g, l3)
	a = m.M
	ao = c + 136
	aU = c + 72
	ap = *I(p.Add(a, v(u(c))+136))
	bV = *I(p.Add(a, v(u(c))+72))
	if bV != 3 {
		goto aG
	}
	aV = 0
	eK = Fn29551(m, e)
	a = m.M
	if eK != 0 {
		C = aV
		goto f
	}
	aq = e + 8
	eL = Fn29550(m, aq)
	a = m.M
	if eL != 0 {
		C = aV
		goto f
	}
	eM = Fn29552(m, e)
	a = m.M
	if eM == 0 {
		C = aV
		goto f
	}
	eN = Fn29553(m, e)
	a = m.M
	if eN != 0 {
		goto aH
	}
	bW = 0
	bX = Fn29522(m, aq)
	a = m.M
	eO = Fn29526(m, aq)
	a = m.M
	if bX != bW-eO {
		C = bW
		goto f
	}
	if bX != 0 {
		C = 1
		goto f
	}
aH:
	bY = *I(p.Add(a, v(u(e))+12))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 4)))
	eR = Fn29554(m, aq)
	a = m.M
	eS = Fn29555(m, eP, eQ, eR)
	a = m.M
	C = base.B2i32(eS == -1)
f:
	if ap != 3 {
		goto aI
	}
	if C == 0 {
		goto D
	}
	aW = 0
	eT = Fn29553(m, e)
	a = m.M
	if eT != 0 {
		N = aW
		goto g
	}
	ar = e + 8
	eU = Fn29524(m, ar)
	a = m.M
	if eU != 0 {
		N = aW
		goto g
	}
	eV = Fn29556(m, e)
	a = m.M
	if eV == 0 {
		N = aW
		goto g
	}
	eW = Fn29551(m, e)
	a = m.M
	if eW != 0 {
		goto aJ
	}
	bZ = 0
	b0 = Fn29523(m, ar)
	a = m.M
	eX = Fn29525(m, ar)
	a = m.M
	if b0 != bZ-eX {
		N = bZ
		goto g
	}
	if b0 != 0 {
		N = 1
		goto g
	}
aJ:
	b1 = *I(p.Add(a, v(u(e))+16))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 12, 4)))
	e0 = Fn29557(m, ar)
	a = m.M
	e1 = Fn29555(m, eY, eZ, e0)
	a = m.M
	N = base.B2i32(e1 == -1)
g:
	if N == 0 {
		goto D
	}
	b2 = 1
	*I(p.Add(a, v(u(c))+136)) = b2
	*I(p.Add(a, v(u(c))+72)) = b2
c:
	a1 = c + 56
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if cn != 3 {
		goto E
	}
	if cm != 3 {
		goto E
	}
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if f8 == 3 {
		goto aK
	}
	co = 5
aL:
	a2 = 4
	cs = co
aM:
	*I(p.Add(a, u(aU))) = a2
	*I(p.Add(a, u(a1))) = cs
	*I(p.Add(a, u(ao))) = a2
aN:
	gd = Fn32391(m, c+40, e, l5)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd != 0 {
		f = l5
		goto b
	}
	gf = Fn29517(m, l5, c+40)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = l5
	goto b
R:
	an = c + 40
	aS = e + 32
	bR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4))) = bR
	dU = 48
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(e+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dU)), 0, 8))) = ht
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*J(p.Add(a, u(an))) = hu
	dV = 112
	hv = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dV)), 0, 8))) = hv
	dW = 104
	hw = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dW)), 0, 8))) = hw
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 8))) = hx
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(e+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hy
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(e+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hz
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 120, 8))) = hA
	bS = c + 72
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aT = 1
	bU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT != aT)<<(uint(bU)%32))), 0, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+base.B2i32(bT == aT)<<(uint(bU)%32))), 0, 4))) = bR
	eE = *I(p.Add(a, v(u(c))+72))
	if eE != 2 {
		goto aO
	}
	*I(p.Add(a, v(u(c))+72)) = 1
aO:
	eF = *I(p.Add(a, v(u(c))+136))
	if eF != 2 {
		goto aP
	}
	*I(p.Add(a, v(u(c))+136)) = 1
aP:
	eG = Fn29517(m, l5, c+40)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	f = l5
	goto b
S:
	ea = Fn29513(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		f = l5
		goto b
	}
	bh = e + 32
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if ec != 1 {
		goto aQ
	}
	h = c + 40
	K = e + 8
	Fn29545(m, h, 4, bh, A)
	a = m.M
	ed = Fn29539(m, l0)
	a = m.M
	aj = Fn29539(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if aj == 0 {
		goto aR
	}
	Z = 0
	if q == Z {
		aI = Z
		goto F
	}
	aa = Z
	y = Z
	ab = Z
aS:
	if y != 1 {
		goto G
	}
	if aa&q != -1 {
		goto G
	}
	bl = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bl
	*I(p.Add(a, v(u(h))+32)) = bl
	eg = 1
	*B(p.Add(a, v(u(h))+20)) = b(eg)
d:
	et = *I(p.Add(a, v(u(c))+72))
	if et != 3 {
		goto aT
	}
	eu = 1
	*B(p.Add(a, v(u(c))+196)) = b(eu)
aT:
	aP = c + 72
	am = c + 136
	ev = *I(p.Add(a, v(u(c))+136))
	if ev != 3 {
		goto aU
	}
	ew = 1
	*B(p.Add(a, v(u(c))+132)) = b(ew)
aU:
	aQ = c + 56
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bL != 3 {
		goto H
	}
	if bK != 3 {
		goto H
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ex == 3 {
		goto aV
	}
	bM = 5
aW:
	aR = 4
	bQ = bM
aX:
	*I(p.Add(a, u(aP))) = aR
	*I(p.Add(a, u(aQ))) = bQ
	*I(p.Add(a, u(am))) = aR
aY:
	eC = Fn29517(m, l5, c+40)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	f = l5
	goto b
aQ:
	k = c + 40
	L = e + 20
	Fn29545(m, k, 4, bh, A)
	a = m.M
	el = Fn29539(m, l1)
	a = m.M
	al = Fn29539(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if al == 0 {
		goto aZ
	}
	ad = 0
	if r == ad {
		aM = ad
		goto I
	}
	ae = ad
	z = ad
	af = ad
a0:
	if z != 1 {
		goto J
	}
	if ae&r != -1 {
		goto J
	}
	bA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bA
	*I(p.Add(a, v(u(k))+32)) = bA
	eo = 1
	*B(p.Add(a, v(u(k))+20)) = b(eo)
e:
	goto d
a1:
	ee = Fn29524(m, K)
	a = m.M
	ef = Fn29546(m, K)
	a = m.M
	aa = aH
	y = ee
	ab = ef
	goto aS
F:
	bi = c + 72
	bj = -1
	bk = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI == bj)<<(uint(bk)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bi+base.B2i32(aI != bj)<<(uint(bk)%32))), 0, 4))) = 1
	goto d
aR:
	aH = Fn29522(m, K)
	a = m.M
	if q != 0-aH {
		goto a1
	}
	aI = aH
	goto F
G:
	if y != -1 {
		goto p
	}
	if q != 1 {
		goto p
	}
	if aa != 1 {
		goto p
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bm = 3
	if ab != -1 {
		goto a2
	}
	bn = aJ
a3:
	if aj != 0 {
		goto a4
	}
	bo = bn
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	goto d
p:
	eh = base.B2i32(q != y)
	if q != y {
		goto K
	}
	if q != aa {
		goto K
	}
	bp = 1
	bq = base.B2i32(y == bp) ^ (aj | base.B2i32(ab != 0))
	ak = bq ^ bp
	if ed|aj != 0 {
		ac = ak
		goto q
	}
	if ab*q != -1 {
		ac = ak
		goto q
	}
	ei = Fn29547(m, K)
	a = m.M
	ej = Fn29548(m, K)
	a = m.M
	if ei*ej != 1 {
		ac = ak
		goto q
	}
	ek = Fn29549(m, K)
	a = m.M
	if ek*ab == -1 {
		goto a6
	}
	br = ak
a7:
	ac = br
q:
	bs = c + 72
	bt = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+ac<<(uint(bt)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+(ac^aK)<<(uint(bt)%32))), 0, 4))) = 2
	goto d
a2:
	bn = bm
	goto a3
a4:
	bo = bm
	goto a5
K:
	if aa != 0 {
		goto a8
	}
	if q != y {
		goto a9
	}
	bu = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bu
	*I(p.Add(a, v(u(h))+32)) = bu
	goto d
a6:
	br = bq
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bv = 1
	if y == bv {
		goto ba
	}
	bw = bv
bb:
	*I(p.Add(a, v(u(h))+32)) = bw
	goto d
ba:
	bw = 2
	goto bb
bc:
	em = Fn29524(m, L)
	a = m.M
	en = Fn29546(m, L)
	a = m.M
	ae = aL
	z = em
	af = en
	goto a0
I:
	bx = c + 72
	by = -1
	bz = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM != by)<<(uint(bz)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+base.B2i32(aM == by)<<(uint(bz)%32))), 0, 4))) = 1
	goto e
aZ:
	aL = Fn29522(m, L)
	a = m.M
	if r != 0-aL {
		goto bc
	}
	aM = aL
	goto I
J:
	if z != -1 {
		goto r
	}
	if r != 1 {
		goto r
	}
	if ae != 1 {
		goto r
	}
	aN = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aN
	*B(p.Add(a, v(u(k))+20)) = b(aN)
	bB = 3
	if af != -1 {
		goto bd
	}
	bC = aN
be:
	if al != 0 {
		goto bf
	}
	bD = bC
bg:
	*I(p.Add(a, v(u(k))+32)) = bD
	goto e
r:
	ep = base.B2i32(r != z)
	if r != z {
		goto L
	}
	if r != ae {
		goto L
	}
	ag = base.B2i32(z == 1) ^ (al | base.B2i32(af != 0))
	if el|al != 0 {
		ah = ag
		goto s
	}
	if af*r != -1 {
		ah = ag
		goto s
	}
	eq = Fn29547(m, L)
	a = m.M
	er = Fn29548(m, L)
	a = m.M
	if eq*er != 1 {
		ah = ag
		goto s
	}
	es = Fn29549(m, L)
	a = m.M
	if es*af == -1 {
		goto bh
	}
	bE = ag
bi:
	ah = bE
s:
	bF = c + 72
	bG = 6
	aO = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+ah<<(uint(bG)%32))), 0, 4))) = aO
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+(ah^aO)<<(uint(bG)%32))), 0, 4))) = 2
	goto e
bd:
	bC = bB
	goto be
bf:
	bD = bB
	goto bg
L:
	if ae != 0 {
		goto bj
	}
	if r != z {
		goto bk
	}
	bH = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bH
	*I(p.Add(a, v(u(k))+32)) = bH
	goto e
bh:
	bE = ag ^ 1
	goto bi
bj:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bI = 1
	if z == bI {
		goto bl
	}
	bJ = bI
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bJ
	goto e
bl:
	bJ = 2
	goto bm
H:
	bN = bL + -2
	if 2 < u(bN) {
		bO = bK
		goto bn
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2)), 10842596, 4)))
	*I(p.Add(a, u(aP))) = ey
	ez = *I(p.Add(a, u(am)))
	bO = ez
bn:
	bP = bO + -2
	if 2 < u(bP) {
		goto bo
	}
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<2)), 10842596, 4)))
	*I(p.Add(a, u(am))) = eA
bo:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if eB != 8 {
		goto aY
	}
	aR = 1
	bQ = 4
	goto aX
aV:
	bM = 6
	goto aW
aG:
	if ap != 3 {
		goto bp
	}
	aX = 0
	e8 = Fn29553(m, e)
	a = m.M
	if e8 != 0 {
		O = aX
		goto h
	}
	as = e + 8
	e9 = Fn29524(m, as)
	a = m.M
	if e9 != 0 {
		O = aX
		goto h
	}
	fa = Fn29556(m, e)
	a = m.M
	if fa == 0 {
		O = aX
		goto h
	}
	fb = Fn29551(m, e)
	a = m.M
	if fb != 0 {
		goto bq
	}
	b5 = 0
	b6 = Fn29523(m, as)
	a = m.M
	fc = Fn29525(m, as)
	a = m.M
	if b6 != b5-fc {
		O = b5
		goto h
	}
	if b6 != 0 {
		O = 1
		goto h
	}
bq:
	b7 = *I(p.Add(a, v(u(e))+16))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	ff = Fn29557(m, as)
	a = m.M
	fg = Fn29555(m, fd, fe, ff)
	a = m.M
	O = base.B2i32(fg == -1)
h:
	if O == 0 {
		goto br
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	fj = Fn29554(m, g)
	a = m.M
	fk = Fn29558(m, fh, fi, fj)
	a = m.M
	if fk != 0 {
		goto bs
	}
	fl = 1
	*B(p.Add(a, v(u(c))+196)) = b(fl)
	goto c
aI:
	if C == 0 {
		goto bt
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	e4 = Fn29557(m, g)
	a = m.M
	e5 = Fn29558(m, e2, e3, e4)
	a = m.M
	if e5 != 0 {
		goto bu
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+132)) = b(e6)
	goto c
D:
	b3 = 1
	*B(p.Add(a, v(u(c))+196)) = b(b3)
	*B(p.Add(a, v(u(c))+132)) = b(b3)
	goto c
bt:
	e7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(e7)
	goto c
bu:
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
bp:
	switch bV {
	case 0:
		goto bv
	default:
		goto c
	case 4:
		goto bw
	}
br:
	fm = 1
	*B(p.Add(a, v(u(c))+132)) = b(fm)
	goto c
bs:
	*I(p.Add(a, v(u(c))+136)) = 1
	goto c
bv:
	if ap != 0 {
		goto c
	}
	aZ = 0
	fE = Fn29551(m, e)
	a = m.M
	if fE != 0 {
		E = aZ
		goto i
	}
	au = e + 8
	fF = Fn29550(m, au)
	a = m.M
	if fF != 0 {
		E = aZ
		goto i
	}
	fG = Fn29552(m, e)
	a = m.M
	if fG == 0 {
		E = aZ
		goto i
	}
	fH = Fn29553(m, e)
	a = m.M
	if fH != 0 {
		goto bx
	}
	cf = 0
	cg = Fn29522(m, au)
	a = m.M
	fI = Fn29526(m, au)
	a = m.M
	if cg != cf-fI {
		E = cf
		goto i
	}
	if cg != 0 {
		E = 1
		goto i
	}
bx:
	ch = *I(p.Add(a, v(u(e))+12))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 12, 4)))
	fL = Fn29554(m, au)
	a = m.M
	fM = Fn29555(m, fJ, fK, fL)
	a = m.M
	E = base.B2i32(fM == -1)
i:
	a0 = 0
	fN = Fn29553(m, e)
	a = m.M
	if fN != 0 {
		F = a0
		goto j
	}
	av = e + 8
	fO = Fn29524(m, av)
	a = m.M
	if fO != 0 {
		F = a0
		goto j
	}
	fP = Fn29556(m, e)
	a = m.M
	if fP == 0 {
		F = a0
		goto j
	}
	fQ = Fn29551(m, e)
	a = m.M
	if fQ != 0 {
		goto by
	}
	ci = 0
	cj = Fn29523(m, av)
	a = m.M
	fR = Fn29525(m, av)
	a = m.M
	if cj != ci-fR {
		F = ci
		goto j
	}
	if cj != 0 {
		F = 1
		goto j
	}
by:
	ck = *I(p.Add(a, v(u(e))+16))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 8, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 12, 4)))
	fU = Fn29557(m, av)
	a = m.M
	fV = Fn29555(m, fS, fT, fU)
	a = m.M
	F = base.B2i32(fV == -1)
j:
	if E != 0 {
		goto bz
	}
	if F == 0 {
		goto c
	}
bz:
	cl = 1
	*I(p.Add(a, v(u(c))+136)) = cl
	*I(p.Add(a, v(u(c))+72)) = cl
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 12, 4)))
	fY = Fn29557(m, g)
	a = m.M
	fZ = Fn29554(m, g)
	a = m.M
	f0 = Fn29558(m, fX, fY, fZ)
	a = m.M
	if f0 != 0 {
		goto M
	}
	*I(p.Add(a, v(u(c))+72)) = 4
	if E == 0 {
		goto M
	}
	f1 = 1
	*B(p.Add(a, v(u(c))+132)) = b(f1)
M:
	f2 = *I(p.Add(a, v(u(g))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 12, 4)))
	f4 = Fn29554(m, g)
	a = m.M
	f5 = Fn29557(m, g)
	a = m.M
	f6 = Fn29558(m, f3, f4, f5)
	a = m.M
	if f6 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 4
	if F == 0 {
		goto c
	}
	f7 = 1
	*B(p.Add(a, v(u(c))+196)) = b(f7)
	goto c
bw:
	if ap != 4 {
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	fp = Fn29554(m, g)
	a = m.M
	fq = Fn29558(m, fn, fo, fp)
	a = m.M
	ca = *I(p.Add(a, v(u(g))+8))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 8, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	ft = Fn29557(m, g)
	a = m.M
	fu = Fn29558(m, fr, fs, ft)
	a = m.M
	if fq != 0-fu {
		goto c
	}
	aY = 0
	fv = Fn29551(m, e)
	a = m.M
	if fv != 0 {
		P = aY
		goto k
	}
	at = e + 8
	fw = Fn29550(m, at)
	a = m.M
	if fw != 0 {
		P = aY
		goto k
	}
	fx = Fn29552(m, e)
	a = m.M
	if fx == 0 {
		P = aY
		goto k
	}
	fy = Fn29553(m, e)
	a = m.M
	if fy != 0 {
		goto bA
	}
	cb = 0
	cc = Fn29522(m, at)
	a = m.M
	fz = Fn29526(m, at)
	a = m.M
	if cc != cb-fz {
		P = cb
		goto k
	}
	if cc != 0 {
		P = 1
		goto k
	}
bA:
	cd = *I(p.Add(a, v(u(e))+12))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	fC = Fn29554(m, at)
	a = m.M
	fD = Fn29555(m, fA, fB, fC)
	a = m.M
	P = base.B2i32(fD == -1)
k:
	if P == 0 {
		goto c
	}
	ce = 1
	*I(p.Add(a, v(u(c))+136)) = ce
	*I(p.Add(a, v(u(c))+72)) = ce
	goto c
E:
	cp = cn + -2
	if 2 < u(cp) {
		cq = cm
		goto bB
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(cp<<2)), 10842596, 4)))
	*I(p.Add(a, u(aU))) = f9
	ga = *I(p.Add(a, u(ao)))
	cq = ga
bB:
	cr = cq + -2
	if 2 < u(cr) {
		goto bC
	}
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(cr<<2)), 10842596, 4)))
	*I(p.Add(a, u(ao))) = gb
bC:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if gc != 8 {
		goto aN
	}
	a2 = 1
	cs = 4
	goto aM
aK:
	co = 6
	goto aL
av:
	ax = Fn29522(m, aw)
	a = m.M
	cC = base.B2i32(t == ax)
	if t != ax {
		az = cC
		aA = ax
		goto n
	}
	if cA^1 == 0 {
		az = cC
		aA = ax
		goto n
	}
	gm = Fn29526(m, aw)
	a = m.M
	if gm*s != -1 {
		az = 1
		aA = t
		goto n
	}
	ay = 1
	gn = base.B2i32(s == ay)
	if s == ay {
		goto bD
	}
	cD = ay
bE:
	*I(p.Add(a, v(u(l))+96)) = cD
	if s == ay {
		goto bF
	}
	cE = 2
bG:
	*I(p.Add(a, v(u(l))+32)) = cE
	goto o
bD:
	cD = 2
	goto bE
bF:
	cE = 1
	goto bG
A:
	if aA*t == -1 {
		goto bH
	}
	gp = base.B2i32(s == -1)
	if s == -1 {
		goto bI
	}
	cG = 2
bJ:
	*I(p.Add(a, v(u(l))+96)) = cG
	if s == -1 {
		goto bK
	}
	cH = 1
bL:
	*I(p.Add(a, v(u(l))+32)) = cH
	goto o
bH:
	gq = base.B2i32(t == -1)
	if t == -1 {
		goto bM
	}
	cI = 2
bN:
	*I(p.Add(a, v(u(l))+96)) = cI
	if t == -1 {
		goto bO
	}
	cJ = 1
bP:
	*I(p.Add(a, v(u(l))+32)) = cJ
	goto o
bI:
	cG = 1
	goto bJ
bK:
	cH = 2
	goto bL
bM:
	cI = 1
	goto bN
bO:
	cJ = 2
	goto bP
B:
	*I(p.Add(a, v(u(G))+32)) = a4
	a5 = a4
	goto ax
aw:
	a4 = 1
	goto B
C:
	*I(p.Add(a, v(u(G))+96)) = a6
	a7 = a6
	goto az
ay:
	a6 = 1
	goto C
aC:
	cO = cN
	goto aD
aE:
	cP = cO
	goto aF
ad:
	gW = Fn32394(m, c+40, e, l5)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn32395(m, l0, l1, c+40, c+444, e, e+8, 4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+444))
	f = gZ
	goto b
ae:
	o = c + 40
	da = 0
	db = Fn29559(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	dc = S + db<<4
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 8)))
	*J(p.Add(a, u(o))) = hR
	dY = 48
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dY)), 0, 8))) = hS
	dd = 56
	U = S + db*dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(U+dd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = hT
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(U+dY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = hV
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = hW
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = hX
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = hY
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	df = Fn29539(m, l0)
	a = m.M
	dg = Fn29539(m, l1)
	a = m.M
	if df != 0 {
		a8 = da
		goto bQ
	}
	gK = Fn29550(m, R)
	a = m.M
	a8 = gK
bQ:
	if dg != 0 {
		a9 = da
		goto bR
	}
	gL = Fn29524(m, R)
	a = m.M
	a9 = gL
bR:
	dh = 1
	if de == dh {
		goto bS
	}
	di = a9
bT:
	ai = di * de
	gM = base.B2i32(ai == 1)
	if ai == 1 {
		goto bU
	}
	dj = dh
bV:
	if ai != 0 {
		goto bW
	}
	dk = 4
bX:
	*I(p.Add(a, v(u(o))+96)) = dk
	if ai == 1 {
		goto bY
	}
	dl = 2
bZ:
	if ai != 0 {
		goto b0
	}
	dm = 4
b1:
	*I(p.Add(a, v(u(o))+32)) = dm
	if df|base.B2i32(a8 != 0) != 0 {
		goto b2
	}
	gN = Fn29560(m, l0)
	a = m.M
	ba = gN
b3:
	d0 = *D(p.Add(a, u(o)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	d1 = base.F64_sub(d0, h8)
	d2 = *D(p.Add(a, v(u(o))+8))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 8)))
	d3 = base.F64_sub(d2, h9)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(d1, d1), base.F64_mul(d3, d3))
	if dg|base.B2i32(a9 != 0) != 0 {
		goto b4
	}
	gP = Fn29560(m, l1)
	a = m.M
	ia = *D(p.Add(a, v(u(o))+8))
	ib = *D(p.Add(a, u(o)))
	bb = gP
	d4 = ib
	d5 = ia
b5:
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 8)))
	d6 = base.F64_sub(d4, ic)
	id = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	d7 = base.F64_sub(d5, id)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(d6, d6), base.F64_mul(d7, d7))
	dn = 4
	bc = dn
	do = dn
	goto am
ah:
	aB = Fn29522(m, R)
	a = m.M
	cZ = base.B2i32(x == aB)
	if x != aB {
		aD = cZ
		aE = aB
		goto l
	}
	if cX^1 == 0 {
		aD = cZ
		aE = aB
		goto l
	}
	gE = Fn29526(m, R)
	a = m.M
	if gE*w != -1 {
		aD = 1
		aE = x
		goto l
	}
	aC = 1
	gF = base.B2i32(w == aC)
	if w == aC {
		goto b6
	}
	c0 = aC
b7:
	*I(p.Add(a, v(u(n))+96)) = c0
	if w == aC {
		goto b8
	}
	c1 = 2
b9:
	*I(p.Add(a, v(u(n))+32)) = c1
	goto m
b6:
	c0 = 2
	goto b7
b8:
	c1 = 1
	goto b9
x:
	if aE*x == -1 {
		goto ca
	}
	gG = base.B2i32(w == -1)
	if w == -1 {
		goto cb
	}
	c3 = 2
cc:
	*I(p.Add(a, v(u(n))+96)) = c3
	if w == -1 {
		goto cd
	}
	c4 = 1
ce:
	*I(p.Add(a, v(u(n))+32)) = c4
	goto m
ca:
	gH = base.B2i32(x == -1)
	if x == -1 {
		goto cf
	}
	c5 = 2
cg:
	*I(p.Add(a, v(u(n))+96)) = c5
	if x == -1 {
		goto ch
	}
	c6 = 1
ci:
	*I(p.Add(a, v(u(n))+32)) = c6
	goto m
cb:
	c3 = 1
	goto cc
cd:
	c4 = 2
	goto ce
cf:
	c5 = 1
	goto cg
ch:
	c6 = 2
	goto ci
ai:
	c8 = c7
	goto aj
ak:
	c9 = c8
	goto al
bS:
	di = a8
	goto bT
bU:
	dj = 2
	goto bV
bW:
	dk = dj
	goto bX
bY:
	dl = 1
	goto bZ
b0:
	dm = dl
	goto b1
b2:
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ba = gO
	goto b3
b4:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bb = gQ
	d4 = d0
	d5 = d2
	goto b5
y:
	*I(p.Add(a, v(u(H))+32)) = bd
	be = bd
	goto ao
an:
	bd = 1
	goto y
z:
	*I(p.Add(a, v(u(H))+96)) = bf
	bg = bf
	goto aq
ap:
	bf = 1
	goto z
V:
	g2 = i(m.ExcTag)
	hZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 10840972
	g3 = Fn7946(m, aF+4)
	a = m.M
	g4 = Fn8959(m, aF)
	a = m.M
	{
		m.ExcTag = u(g2)
		m.ExcVals[0] = v(hZ)
		m.ExcPending = 1
	}
	goto a
u:
	dS = dR
	dT = 1
	goto ac
}
func Fn34349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*I(p.Add(a, v(u(c))+4)) = 715625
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
	fn = Fn34353(m, c+32, e, aV, cW, l5)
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
	eZ = Fn34353(m, c+32, e, 3, cn, l5)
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
	eJ = Fn34351(m, c+32, e, l5)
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
	fr = Fn34354(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn34355(m, l0, l1, c+32, c+460, e, e+8, 4)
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
func Fn34377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*I(p.Add(a, v(u(c))+4)) = 709991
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
	fn = Fn34381(m, c+32, e, aV, cW, l5)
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
	eZ = Fn34381(m, c+32, e, 3, cn, l5)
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
	eJ = Fn34379(m, c+32, e, l5)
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
	fr = Fn34382(m, c+32, e, l5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn34383(m, l0, l1, c+32, c+460, e, e+8, 4)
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
func Fn42886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, z, al, a9, c, ba, bb, aH, bc, g, bd, be, E, A, bf, F i
	var am, bg, bh, G, an, bi, H, bj, J, ao, bk, aI, bl, K, ap, bm i
	var bn, L, aq, bo, U, ar, bp, N, as, bq, V, at, br, O, au, bs i
	var aJ i
	var bt, av, e, aK, aL, aM, h, bu, W, X, bv, bw, bx, by, q, bz d
	var Y, Z, bA, bB, bC, bD, w, bE, bF, aw, bG, bH, bI, bJ, aN, aO d
	var aP, n, o, aQ, f, aR, B, aS, aT, P, aU, ax, aV, aW, aa, C d
	var bK, bL, bM, bN, Q, b, r, R, S, T, ab, aX, bO, aY, aZ, a0 d
	var a1, a2, ay, k, bP, ac, ad, bQ, bR, bS, bT, s, bU, ae, af, bV d
	var bW, bX, bY, x, a3, bZ, a4, az, aA, aB, a5, aC, b0, a6, aD, l d
	var b1, ag, ah, b2, b3, b4, b5, t, ai, aE, a7, aF, b6, b7, aj, ak d
	var b8, b9, ca, cb, y d
	var cc, cd, aG j
	a8 = m.G0
	z = a8 - 48
	m.G0 = z
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if base.F64_eq(bt, d(0)) != 0 {
		goto l
	}
	al = Fn9012(m, 504)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	c = Fn41958(m, al, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10973124
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	aG = base.I64_reinterpret_f64(n)
	H = base.I32_wrap_i64(j(v(aG)>>32)) & 2147483647
	if u(H) < 1072693248 {
		goto n
	}
	if H+-1072693248|base.I32_wrap_i64(aG) != 0 {
		goto o
	}
	aa = base.F64_add(base.F64_mul(n, d(1.5707963267948966)), d(7.52316384526264e-37))
h:
	C = base.F64_mul(aa, d(0.5))
	bj = m.G0
	J = bj - 16
	m.G0 = J
	ao = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(ao) {
		goto p
	}
	if u(ao) < 1044381696 {
		Q = C
		goto i
	}
	bK = Fn11988(m, C, d(0), 0)
	a = m.M
	Q = bK
i:
	m.G0 = J + 16
	b = base.F64_mul(Q, Q)
	r = base.F64_mul(b, b)
	R = base.F64_mul(b, r)
	S = base.F64_mul(b, R)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.7518165784832451)), d(-2.4))), d(1.9634920634920634)), S)
	*D(p.Add(a, v(u(c))+336)) = base.F64_mul(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-28.188500881834216)), d(-9.485714285714286))), d(6.792063492063492)), S)
	T = base.F64_mul(b, S)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, d(3.5144460477793813)), d(-2.3301587301587303)), T)
	*D(p.Add(a, v(u(c))+344)) = base.F64_mul(base.F64_add(base.F64_mul(b, d(-23.22238255571589)), d(13.250793650793652)), T)
	ab = base.F64_mul(b, T)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = base.F64_mul(ab, d(2.8496841430174764))
	*D(p.Add(a, v(u(c))+352)) = base.F64_mul(ab, d(27.011268237934903))
	*D(p.Add(a, v(u(c))+376)) = base.F64_mul(R, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-4.474779541446208)), d(1.6))), d(1.619047619047619))), d(-1.7333333333333334)))
	*D(p.Add(a, v(u(c))+328)) = base.F64_mul(R, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(26.03668430335097)), d(-12.019047619047619))), d(-3.8857142857142857))), d(3.7333333333333334)))
	aX = d(1)
	bO = *D(p.Add(a, v(u(c))+104))
	aY = base.F64_mul(base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.00390625)), d(0.015625))), d(0.25))), aX), base.F64_div(bO, base.F64_add(b, aX)))
	*D(p.Add(a, v(u(c))+296)) = aY
	*D(p.Add(a, v(u(c))+368)) = base.F64_mul(r, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.6105820105820106)), d(2.86984126984127))), d(-1.4444444444444444))), d(-1.0666666666666667))), d(1.6666666666666667)))
	*D(p.Add(a, v(u(c))+320)) = base.F64_mul(r, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(2.458201058201058)), d(8.584126984126984))), d(-5.044444444444444))), d(-1.6))), d(2.3333333333333335)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 8))) = base.F64_mul(r, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.0248393063822752)), d(0.44603174603174606))), d(0.38680555555555557))), d(-0.6))), d(0.2708333333333333)))
	*D(p.Add(a, v(u(c))+416)) = base.F64_mul(r, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.2890188388723545)), d(-0.4380952380952381))), d(0.3034722222222222))), d(-0.06666666666666667))), d(-0.020833333333333332)))
	aZ = d(0.6666666666666666)
	a0 = d(-2)
	*D(p.Add(a, v(u(c))+360)) = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.9824338624338624)), d(0.7111111111111111))), d(-1.8222222222222222))), d(1.3333333333333333))), aZ)), a0))
	a1 = d(-0.6666666666666666)
	*D(p.Add(a, v(u(c))+312)) = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-4.228148148148148)), d(0.5777777777777777))), d(2.577777777777778))), a0)), a1)), d(2)))
	*D(p.Add(a, v(u(c))+456)) = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.20875661375661375)), d(-0.4409722222222222))), d(0.22777777777777777))), d(0.3125))), a1)), d(0.5)))
	*D(p.Add(a, v(u(c))+408)) = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.15905919312169312)), d(0.158203125))), d(0.002777777777777778))), d(-0.3854166666666667))), aZ)), d(-0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 8))) = base.F64_mul(R, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.9237378747795415)), d(0.5603050595238095))), d(-0.7357142857142858))), d(0.25416666666666665)))
	*D(p.Add(a, v(u(c))+424)) = base.F64_mul(R, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.06138668430335097)), d(0.046651785714285715))), d(0.04404761904761905))), d(-0.035416666666666666)))
	*D(p.Add(a, v(u(c))+432)) = base.F64_mul(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.11439745921516754)), d(0.021825396825396824))), d(-0.02726314484126984)), S)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 480, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.9096203979276896)), d(-1.0654761904761905))), d(0.30729786706349205)), S)
	*D(p.Add(a, v(u(c))+440)) = base.F64_mul(base.F64_add(base.F64_mul(b, d(0.027268468414301746)), d(-0.02841641865079365)), T)
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, d(-1.713007555715889)), d(0.4306671626984127)), T)
	*D(p.Add(a, v(u(c))+448)) = base.F64_mul(ab, d(-0.03233083094085698))
	a2 = base.F64_mul(ab, d(0.6650675310896665))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 8))) = a2
	ay = *D(p.Add(a, v(u(c))+80))
	aI = c + 360
	k = base.F64_add(ay, ay)
	bl = m.G0
	K = bl - 16
	m.G0 = K
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto q
	}
	if u(ap) < 1044816030 {
		s = d(1)
		goto a
	}
	bP = Fn11982(m, k, d(0))
	a = m.M
	s = bP
a:
	m.G0 = K + 16
	bn = m.G0
	L = bn - 16
	m.G0 = L
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto r
	}
	if u(aq) < 1045430272 {
		x = k
		goto b
	}
	bU = Fn11985(m, k, d(0), 0)
	a = m.M
	x = bU
b:
	m.G0 = L + 16
	a3 = d(0)
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 8)))
	az = a3
	aB = bZ
	ar = 32
	aC = a3
	a4 = az
	aA = aB
	U = ar
	a5 = aC
s:
	if U == -8 {
		goto t
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(aI+U)), 0, 8)))
	a6 = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(s, s), aA), a4), b0)
	az = aA
	aB = a6
	ar = U + -8
	aC = a6
	a4 = az
	aA = aB
	U = ar
	a5 = aC
	goto s
j:
	m.G0 = z + 48
	return aJ
l:
	aH = Fn9012(m, 352)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	g = Fn41958(m, aH, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10973612
	av = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	if base.F64_eq(av, d(0)) != 0 {
		goto v
	}
	E = z + 8
	e = *D(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 8)))
	aK = base.F64_mul(e, e)
	aL = base.F64_mul(e, aK)
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(e, d(-0.005696614583333333)), d(0.3645833333333333)), aL)
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 8))) = base.F64_mul(base.F64_mul(e, aL), d(0.3076171875))
	*D(p.Add(a, v(u(E))+16)) = base.F64_mul(aK, base.F64_sub(d(0.46875), base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.007120768229166667)), d(0.013020833333333334)))))
	aM = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(E))+8)) = base.F64_mul(e, base.F64_sub(d(0.75), aM))
	*D(p.Add(a, u(E))) = base.F64_sub(d(1), base.F64_mul(e, base.F64_add(aM, d(0.25))))
	A = g + 312
	base.MemoryCopy(m, A, z+8, i(40))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	bf = m.G0
	F = bf - 16
	m.G0 = F
	am = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(am) {
		goto w
	}
	if u(am) < 1045430272 {
		q = h
		goto c
	}
	bu = Fn11985(m, h, d(0), 0)
	a = m.M
	q = bu
c:
	m.G0 = F + 16
	bh = m.G0
	G = bh - 16
	m.G0 = G
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto x
	}
	if u(an) < 1044816030 {
		w = d(1)
		goto d
	}
	bz = Fn11982(m, h, d(0))
	a = m.M
	w = bz
d:
	m.G0 = G + 16
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(g+80)), 0, 8)))
	aw = base.F64_mul(q, q)
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 8)))
	bH = *D(p.Add(a, v(u(A))+24))
	bI = *D(p.Add(a, v(u(A))+16))
	bJ = *D(p.Add(a, v(u(A))+8))
	aO = base.F64_div(av, base.F64_sub(d(1), av))
	aP = base.F64_sub(base.F64_mul(bE, bF), base.F64_mul(base.F64_mul(q, w), base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, bG), bH)), bI)), bJ)))
y:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 296, 8))) = aO
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 304, 8))) = aP
	*I(p.Add(a, u(g))) = 10973148
	aJ = g
	goto j
m:
	bb = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	Fn9018(m, al, 504)
	a = m.M
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
g:
	return 0
u:
	be = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	Fn9018(m, aH, 352)
	a = m.M
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto g
v:
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 8)))
	aO = aN
	aP = base.F64_mul(aN, d(0.5))
	goto y
w:
	if !(u(am) < 2146435072) {
		q = base.F64_sub(h, h)
		goto c
	}
	bg = Fn11984(m, h, F)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	X = *D(p.Add(a, u(F)))
	switch bg & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	bv = Fn11985(m, X, W, 1)
	a = m.M
	q = bv
	goto c
B:
	by = Fn11982(m, X, W)
	a = m.M
	q = base.F64_neg(by)
	goto c
A:
	bx = Fn11985(m, X, W, 1)
	a = m.M
	q = base.F64_neg(bx)
	goto c
z:
	bw = Fn11982(m, X, W)
	a = m.M
	q = bw
	goto c
x:
	if !(u(an) < 2146435072) {
		w = base.F64_sub(h, h)
		goto d
	}
	bi = Fn11984(m, h, G)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	Z = *D(p.Add(a, u(G)))
	switch bi & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	bA = Fn11982(m, Z, Y)
	a = m.M
	w = bA
	goto d
E:
	bD = Fn11985(m, Z, Y, 1)
	a = m.M
	w = bD
	goto d
D:
	bC = Fn11982(m, Z, Y)
	a = m.M
	w = base.F64_neg(bC)
	goto d
C:
	bB = Fn11985(m, Z, Y, 1)
	a = m.M
	w = base.F64_neg(bB)
	goto d
n:
	if 1071644671 < u(H) {
		goto F
	}
	if u(H+-1048576) < 1044381696 {
		aW = n
		goto k
	}
	o = base.F64_mul(n, n)
	aa = base.F64_add(base.F64_mul(n, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), n)
	goto h
o:
	aa = base.F64_div(d(0), base.F64_sub(n, n))
	goto h
k:
	aa = aW
	goto h
F:
	aQ = d(1)
	f = base.F64_mul(base.F64_sub(aQ, base.F64_abs(n)), d(0.5))
	aR = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aQ))
	B = base.F64_sqrt(f)
	if u(H) < 1072640819 {
		goto G
	}
	aS = base.F64_add(base.F64_mul(B, aR), B)
	ax = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aS, aS), d(-6.123233995736766e-17)))
H:
	if aG < 0 {
		goto I
	}
	aV = ax
J:
	aW = aV
	goto k
G:
	aT = d(0.7853981633974483)
	P = base.F64_reinterpret_i64(base.I64_reinterpret_f64(B) & -4294967296)
	aU = base.F64_div(base.F64_sub(f, base.F64_mul(P, P)), base.F64_add(B, P))
	ax = base.F64_add(base.F64_sub(base.F64_sub(aT, base.F64_add(P, P)), base.F64_sub(base.F64_mul(base.F64_add(B, B), aR), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aU, aU)))), aT)
	goto H
I:
	aV = base.F64_neg(ax)
	goto J
p:
	if !(u(ao) < 2146435072) {
		Q = base.F64_sub(C, C)
		goto i
	}
	bk = Fn11984(m, C, J)
	a = m.M
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 8)))
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	bN = Fn11988(m, bL, bM, bk&1)
	a = m.M
	Q = bN
	goto i
q:
	if !(u(ap) < 2146435072) {
		s = base.F64_sub(k, k)
		goto a
	}
	bm = Fn11984(m, k, K)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ad = *D(p.Add(a, u(K)))
	switch bm & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bQ = Fn11982(m, ad, ac)
	a = m.M
	s = bQ
	goto a
M:
	bT = Fn11985(m, ad, ac, 1)
	a = m.M
	s = bT
	goto a
L:
	bS = Fn11982(m, ad, ac)
	a = m.M
	s = base.F64_neg(bS)
	goto a
K:
	bR = Fn11985(m, ad, ac, 1)
	a = m.M
	s = base.F64_neg(bR)
	goto a
r:
	if !(u(aq) < 2146435072) {
		x = base.F64_sub(k, k)
		goto b
	}
	bo = Fn11984(m, k, L)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	af = *D(p.Add(a, u(L)))
	switch bo & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bV = Fn11985(m, af, ae, 1)
	a = m.M
	x = bV
	goto b
P:
	bY = Fn11982(m, af, ae)
	a = m.M
	x = base.F64_neg(bY)
	goto b
O:
	bX = Fn11985(m, af, ae, 1)
	a = m.M
	x = base.F64_neg(bX)
	goto b
N:
	bW = Fn11982(m, af, ae)
	a = m.M
	x = bW
	goto b
Q:
	l = base.F64_add(aD, aD)
	bp = m.G0
	N = bp - 16
	m.G0 = N
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto R
	}
	if u(as) < 1044816030 {
		t = d(1)
		goto e
	}
	b1 = Fn11982(m, l, d(0))
	a = m.M
	t = b1
e:
	m.G0 = N + 16
	at = 0
	aE = a2
	aF = d(0)
	V = at
	ai = aE
	a7 = aF
S:
	if V == -40 {
		goto T
	}
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(al+488+V)), 0, 8)))
	at = V + -8
	aE = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(t, t), ai), a7), b6)
	aF = ai
	V = at
	ai = aE
	a7 = aF
	goto S
t:
	aD = base.F64_add(base.F64_mul(a5, x), ay)
	goto Q
R:
	if !(u(as) < 2146435072) {
		t = base.F64_sub(l, l)
		goto e
	}
	bq = Fn11984(m, l, N)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ah = *D(p.Add(a, u(N)))
	switch bq & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	b2 = Fn11982(m, ah, ag)
	a = m.M
	t = b2
	goto e
W:
	b5 = Fn11985(m, ah, ag, 1)
	a = m.M
	t = b5
	goto e
V:
	b4 = Fn11982(m, ah, ag)
	a = m.M
	t = base.F64_neg(b4)
	goto e
U:
	b3 = Fn11985(m, ah, ag, 1)
	a = m.M
	t = base.F64_neg(b3)
	goto e
T:
	*I(p.Add(a, u(c))) = 10972648
	br = m.G0
	O = br - 16
	m.G0 = O
	au = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(au) {
		goto X
	}
	if u(au) < 1045430272 {
		y = l
		goto f
	}
	b7 = Fn11985(m, l, d(0), 0)
	a = m.M
	y = b7
f:
	m.G0 = O + 16
	*D(p.Add(a, v(u(c))+304)) = base.F64_mul(base.F64_add(aD, base.F64_mul(y, ai)), base.F64_neg(aY))
	aJ = c
	goto j
X:
	if !(u(au) < 2146435072) {
		y = base.F64_sub(l, l)
		goto f
	}
	bs = Fn11984(m, l, O)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	ak = *D(p.Add(a, u(O)))
	switch bs & 3 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	}
	b8 = Fn11985(m, ak, aj, 1)
	a = m.M
	y = b8
	goto f
aa:
	cb = Fn11982(m, ak, aj)
	a = m.M
	y = base.F64_neg(cb)
	goto f
Z:
	ca = Fn11985(m, ak, aj, 1)
	a = m.M
	y = base.F64_neg(ca)
	goto f
Y:
	b9 = Fn11982(m, ak, aj)
	a = m.M
	y = b9
	goto f
}
func Fn43722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c, a3, a4, d, a5, a6, t, at, a7, w, au, a8, x, av, l i
	var aw, y, ax, z, a9, A, C, ba, D, E, bb, bc, bd, be, bf, n i
	var bg, bh, e, bi, bj, F, ay, bk, G, az, bl, H, aA, o, aB, K i
	var aC, L, bm, N, O, bn, P, Q, bo, bp, bq, br, bs, aD, bt, bu i
	var aE, bv, bw, bx, by, R, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, f, bK, bL, S, aF, bM, T, aG, bN, U, aH, q, aI, V, aJ i
	var W, bO, X, Y, bP, Z, aa, bQ, bR, bS, bT, bU, bV, bW, g, bX i
	var bY, ab, aK, bZ, ac, aL, b0, ad, aM, r, aN, ae, aO, aP, aQ, af i
	var b1, ag, ah, b2, aR, ai, b3, aj, b4, b5, b6, b7, b8, b9, ca, cb i
	var h, cc, cd, ak, aS, ce, al, aT, cf, am, aU, s, aV, an, aW, aX i
	var aY, ao, cg, ap, aq, ch, aZ, ar, ci, as, cj, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, a0 i
	var cz, a1, cA, cB, cC, cD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bb, be, bo, br, bQ, bT, b5, b8, ck, cn, cp, cr, ct, cv, cx
	a2 = m.G0
	c = a2 - 96
	m.G0 = c
	a3 = Fn43723(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto i
	}
	d = Fn9626(m, c+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	at = Fn64572(m, a6, 65536, t, t)
	a = m.M
	if at == t {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 1
j:
	a7 = *I(p.Add(a, u(d)))
	w = 0
	au = Fn64572(m, a7, 2, w, w)
	a = m.M
	if au == w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 10835
k:
	a8 = *I(p.Add(a, u(d)))
	x = 0
	av = Fn64572(m, a8, 128, x, x)
	a = m.M
	if av == x {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 5478
l:
	l = 26
m:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[30]))), 0, 1))))
	if aw == 47 {
		goto d
	}
	if aw == 92 {
		goto d
	}
	y = -1
	ax = l + y
	if ax != y {
		l = ax
		goto m
	}
	z = y
n:
	a9 = *I(p.Add(a, u(d)))
	A = 0
	C = Fn64572(m, a9, 64, A, A)
	a = m.M
	if C == A {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 25 - z
	*I(p.Add(a, u(C))) = z + 513228
o:
	ba = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, ba, 256, D, D)
	a = m.M
	if E == D {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 16
	*I(p.Add(a, u(E))) = 35355
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 35340
	bb = Fn9627(m, d, 10835, c+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto q
	}
	cx = Fn9629(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
b:
	a0 = -1
r:
	m.G0 = c + 96
	return a0
i:
	n = l0 + 1776
	a1 = 0
	bg = Fn43724(m, l0+1080, n, a1, a1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto s
	}
	e = Fn9626(m, c+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = 0
	ay = Fn64572(m, bj, 65536, F, F)
	a = m.M
	if ay == F {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 1
t:
	bk = *I(p.Add(a, u(e)))
	G = 0
	az = Fn64572(m, bk, 2, G, G)
	a = m.M
	if az == G {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 10836
u:
	bl = *I(p.Add(a, u(e)))
	H = 0
	aA = Fn64572(m, bl, 128, H, H)
	a = m.M
	if aA == H {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 5484
v:
	o = 26
w:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[30]))), 0, 1))))
	if aB == 47 {
		goto e
	}
	if aB == 92 {
		goto e
	}
	K = -1
	aC = o + K
	if aC != K {
		o = aC
		goto w
	}
	L = K
x:
	bm = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, bm, 64, N, N)
	a = m.M
	if O == N {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 25 - L
	*I(p.Add(a, u(O))) = L + 513228
y:
	bn = *I(p.Add(a, u(e)))
	P = 0
	Q = Fn64572(m, bn, 256, P, P)
	a = m.M
	if Q == P {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 16
	*I(p.Add(a, u(Q))) = 35355
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 35340
	bo = Fn9627(m, e, 10836, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto A
	}
	cv = Fn9629(m, e)
	a = m.M
	cw = m.ExcPending
	if cw == 0 {
		goto b
	}
a:
	return 0
d:
	z = l
	goto n
q:
	bd = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = Fn9629(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
s:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1816, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1820, 4)))
	if u(bt) < u(aD+l2) {
		goto B
	}
	if l2 == 0 {
		goto C
	}
	base.MemoryCopy(m, aD, l1, l2)
C:
	bu = *I(p.Add(a, v(u(l0))+1816))
	aE = bu + l2
	*I(p.Add(a, v(u(l0))+1816)) = aE
	R = aE
D:
	bz = *I(p.Add(a, v(u(l0))+1820))
	if u(bz) < u(R+1) {
		goto E
	}
	bA = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(bA)
	bB = *I(p.Add(a, v(u(l0))+1816))
	*I(p.Add(a, v(u(l0))+1816)) = bB + 1
F:
	bF = Fn52085(m, n, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto c
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1908, 4)))
	bI = Fn52238(m, bH, 16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto G
	}
c:
	f = Fn9626(m, c+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = 0
	aF = Fn64572(m, bL, 65536, S, S)
	a = m.M
	if aF == S {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 1
H:
	bM = *I(p.Add(a, u(f)))
	T = 0
	aG = Fn64572(m, bM, 2, T, T)
	a = m.M
	if aG == T {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 10829
I:
	bN = *I(p.Add(a, u(f)))
	U = 0
	aH = Fn64572(m, bN, 128, U, U)
	a = m.M
	if aH == U {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 5493
J:
	q = 26
K:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[30]))), 0, 1))))
	if aI == 47 {
		goto f
	}
	if aI == 92 {
		goto f
	}
	V = -1
	aJ = q + V
	if aJ != V {
		q = aJ
		goto K
	}
	W = V
L:
	bO = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bO, 64, X, X)
	a = m.M
	if Y == X {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 25 - W
	*I(p.Add(a, u(Y))) = W + 513228
M:
	bP = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, bP, 256, Z, Z)
	a = m.M
	if aa == Z {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 16
	*I(p.Add(a, u(aa))) = 35355
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l1
	bQ = Fn9627(m, f, 10829, c+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto O
	}
	ct = Fn9629(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
e:
	L = o
	goto x
A:
	bq = i(m.ExcTag)
	cA = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
G:
	bV = Fn43725(m, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto P
	}
	g = Fn9626(m, c+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = 0
	aK = Fn64572(m, bY, 65536, ab, ab)
	a = m.M
	if aK == ab {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 1
Q:
	bZ = *I(p.Add(a, u(g)))
	ac = 0
	aL = Fn64572(m, bZ, 2, ac, ac)
	a = m.M
	if aL == ac {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 10837
R:
	b0 = *I(p.Add(a, u(g)))
	ad = 0
	aM = Fn64572(m, b0, 128, ad, ad)
	a = m.M
	if aM == ad {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 5499
S:
	r = 26
T:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[30]))), 0, 1))))
	if aN == 47 {
		goto g
	}
	if aN == 92 {
		goto g
	}
	ae = -1
	aO = r + ae
	if aO != ae {
		r = aO
		goto T
	}
	aP = ae
U:
	aQ = aP + 513228
	af = 0
	b1 = *I(p.Add(a, u(g)))
	ag = Fn64572(m, b1, 64, af, af)
	a = m.M
	if ag == af {
		goto V
	}
	if aQ != 0 {
		goto W
	}
	ah = 9359917
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = ah
	b2 = Fn9478(m, ah)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = b2
V:
	aR = 35355
	ai = 0
	b3 = *I(p.Add(a, u(g)))
	aj = Fn64572(m, b3, 256, ai, ai)
	a = m.M
	if aj == ai {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = aR
	b4 = Fn9478(m, aR)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = b4
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 35340
	b5 = Fn9627(m, g, 10837, c+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto Z
	}
	cr = Fn9629(m, g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
B:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1868, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i, i) i)(m, n, l1, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	by = *I(p.Add(a, v(u(l0))+1816))
	R = by
	goto D
E:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1868, 4)))
	bD = m.T0[bC].(func(*base.Module, i, i, i) i)(m, n, 9359890, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto c
	}
	goto F
f:
	W = q
	goto L
O:
	bS = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = Fn9629(m, f)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
P:
	ca = Fn43726(m, l0, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto aa
	}
	a0 = 0
	goto r
g:
	aP = r
	goto U
Z:
	b7 = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = Fn9629(m, g)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
W:
	ah = aQ
	goto X
aa:
	h = Fn9626(m, c+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ak = 0
	aS = Fn64572(m, cd, 65536, ak, ak)
	a = m.M
	if aS == ak {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 1
ab:
	ce = *I(p.Add(a, u(h)))
	al = 0
	aT = Fn64572(m, ce, 2, al, al)
	a = m.M
	if aT == al {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 10838
ac:
	cf = *I(p.Add(a, u(h)))
	am = 0
	aU = Fn64572(m, cf, 128, am, am)
	a = m.M
	if aU == am {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = 5505
ad:
	s = 26
ae:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[30]))), 0, 1))))
	if aV == 47 {
		goto h
	}
	if aV == 92 {
		goto h
	}
	an = -1
	aW = s + an
	if aW != an {
		s = aW
		goto ae
	}
	aX = an
af:
	aY = aX + 513228
	ao = 0
	cg = *I(p.Add(a, u(h)))
	ap = Fn64572(m, cg, 64, ao, ao)
	a = m.M
	if ap == ao {
		goto ag
	}
	if aY != 0 {
		goto ah
	}
	aq = 9359917
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = aq
	ch = Fn9478(m, aq)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = ch
ag:
	aZ = 35355
	ar = 0
	ci = *I(p.Add(a, u(h)))
	as = Fn64572(m, ci, 256, ar, ar)
	a = m.M
	if as == ar {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = aZ
	cj = Fn9478(m, aZ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = cj
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 35340
	ck = Fn9627(m, h, 10838, c+16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto ak
	}
	cp = Fn9629(m, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
h:
	aX = s
	goto af
ak:
	cm = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = Fn9629(m, h)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
ah:
	aq = aY
	goto ai
}
func Fn52102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	var Z u
	a := m.M
	var cr, w, cs, g, s, ct, aa, cu, G, ab, x, cv, a9, ac, cw, cx i
	var ad, cy, cz, ae, af, cA, cB, H, q, d, ag, b, cC, ah, ba, cD i
	var bb, ai, K, cE, cF, cG, bc, aj, L, cH, cI, bd, ak, cJ, cK, cL i
	var cM, al, be, am, bf, an, bg, bh, cN, n, cO, bi, cP, cQ, cR, ao i
	var ap, cS, bj, cT, cU, cV, aq, ar, cW, as, at, cX, cY, cZ, c0, bk i
	var au, N, c1, c2, bl, av, c3, c4, c5, bm, O, c6, aw, c7, bn, c8 i
	var e, bo, bp, bq, ax, br, c9, bs, da, bt, ay, az, db, dc, dd, bu i
	var de, bv, h, bw, aA, P, df, dg, c, t, dh, bx, by, aB, di, dj i
	var dk, dl, bz, dm, dn, aC, do, dp, dq, dr, bA, ds, dt, bB, aD, bC i
	var du, dv, bD, aE, bE, bF, aF, bG, dw, bH, dx, Q, aG, dy, y, dz i
	var dA, dB, dC, dD, dE, dF, aH, dG, z, dH, dI, f, bI, aI, bJ, aJ i
	var bK, bL, dJ, o, dK, bM, dL, dM, dN, aK, aL, dO, bN, dP, dQ, dR i
	var aM, aN, dS, bO, aO, dT, bP, bQ, aP, bR, dU, bS, dV, bT, aQ, R i
	var dW, dX, dY, dZ, aR, A, C, S, T, aS, d0, d1, d2, d3, bU, d4 i
	var bV, D, d5, d6, d7, aT, aU, d8, d9, ea, bW, bX, eb, bY, bZ, b0 i
	var b1, b2, b3, ec, aV, k, aW, V, ed, ee, aX, ef, b4, eg, b5, eh i
	var b6, E, ei, ej, ek, aY, aZ, el, em, en, a0, b7, eo, b8, ep, eq i
	var er, es, et, b9, ca, a1, W, eu, ev, ew, ex, cb, cc, a2, ey, cd i
	var ez, eA, eB, a3, eC, F, eD, eE, eF, ce, cf, eG, cg, ch, ci, cj i
	var ck, cl, eH, a4, l, a5, X, eI, eJ, a6, eK, cm, eL, a7, eM, eN i
	var eO, eP, Y, a8, eQ, eR, r i
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 j
	var e8, cn, co, e9, fa, fb, cp, cq, fc, fd, fe j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cK, cR, cY, c4, dc, dj, dl, dt, dz, dD, dH, dN, d1, d6, d9
	_, _, _, _, _ = ej, em, eq, eD, eN
	cr = m.G0
	w = cr - 16
	m.G0 = w
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if cs != 1 {
		goto h
	}
	g = l0 + 112
	s = l1 + 52
i:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	aa = *I(p.Add(a, v(u(l0))+8))
	eS = base.I64_div_u_s(l3, base.I64_extend_i32_u(aa))
	cu = *I(p.Add(a, v(u(l0))+40))
	G = ct + (l2+base.I32_wrap_i64(eS))&(cu+-1)<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ab == 0 {
		goto z
	}
	x = ab
A:
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	if eT != l3 {
		goto B
	}
	cv = *I(p.Add(a, v(u(x))+12))
	if cv == l2 {
		d = x
		goto C
	}
B:
	a9 = *I(p.Add(a, u(x)))
	if a9 != 0 {
		x = a9
		goto A
	}
z:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if ac == 0 {
		goto D
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, v(u(l0))+88)) = cw
	cx = *I(p.Add(a, u(G)))
	H = cx
	q = ac
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = l3
	*I(p.Add(a, v(u(q))+12)) = l2
	if H == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = q
F:
	*I(p.Add(a, u(q))) = H
	*I(p.Add(a, v(u(q))+4)) = G
	*I(p.Add(a, u(G))) = q
	d = q
C:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(d))+24)) = ag + 1
	b = *I(p.Add(a, v(u(d))+8))
	if b == 0 {
		goto G
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if cC != d {
		goto H
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	ba = ah & 2
	cD = i(*B(p.Add(a, v(u(l0))+1)))
	if cD == 0 {
		goto I
	}
	bb = *I(p.Add(a, v(u(b))+28))
	if bb != 0 {
		goto J
	}
	ai = *I(p.Add(a, u(b)))
	if ai != b {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
j:
	*I(p.Add(a, u(b))) = 0
J:
	*I(p.Add(a, v(u(b))+28)) = bb + 1
	if ba == 0 {
		goto k
	}
L:
	if l5 == 0 {
		goto M
	}
	S = b + 24
N:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if T&16 == 0 {
		goto O
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aS != 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
Q:
	*I(p.Add(a, u(S))) = l1
R:
	d1 = Fn9522(m, l1, g)
	a = m.M
	d2 = *I(p.Add(a, v(u(l1))+52))
	if d2 != 0 {
		goto R
	}
	d3 = i(*B(p.Add(a, v(u(l0))+1)))
	if d3 != 0 {
		goto N
	}
	bU = *I(p.Add(a, v(u(b))+16))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 24, 4)))
	bV = d4 + -1
	*I(p.Add(a, v(u(bU))+24)) = bV
	if bV != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if D == 0 {
		goto e
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if d5 != 0 {
		goto S
	}
	d6 = Fn9521(m, D, 1)
	a = m.M
e:
	ea = *I(p.Add(a, v(u(b))+28))
	bW = ea + -1
	*I(p.Add(a, v(u(b))+28)) = bW
	if bW != 0 {
		goto a
	}
	bX = 1
	eb = i(*B(p.Add(a, v(u(b))+44)))
	if eb&bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if bY == 0 {
		b0 = bX
		goto T
	}
	bZ = bY + -1
	*I(p.Add(a, v(u(b))+52)) = bZ
	b0 = base.B2i32(bZ == 0)
T:
	b1 = 0
	if b0 == b1 {
		aV = b1
		goto l
	}
	e8 = *J(p.Add(a, v(u(l0))+16))
	b2 = *I(p.Add(a, v(u(l0))+68))
	if v(base.I64_extend_i32_u(b2)) <= v(e8) {
		aV = 0
		goto l
	}
	b3 = 1
	ec = *I(p.Add(a, v(u(b))+48))
	if ec != b3 {
		goto U
	}
	*I(p.Add(a, v(u(l0))+68)) = b2 + -1
U:
	*I(p.Add(a, v(u(b))+48)) = 2
	aV = b3
l:
	Fn52110(m, l0, b, aV, 1)
	a = m.M
	cn = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = cn
	co = cn + 1
	*J(p.Add(a, v(u(l0))+32)) = co
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if k == 0 {
		goto a
	}
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	fa = *J(p.Add(a, v(u(l0))+24))
	if v(co-e9) <= v(fa) {
		goto a
	}
	aW = *I(p.Add(a, u(k)))
	if aW != k {
		goto V
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
m:
	aX = 0
	*I(p.Add(a, u(k))) = aX
	Fn52110(m, l0, k, aX, aX)
	a = m.M
	ef = *I(p.Add(a, v(u(k))+48))
	if ef == 1 {
		goto a
	}
	b4 = 1
	*I(p.Add(a, v(u(k))+48)) = b4
	eg = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = eg + b4
a:
	eR = i(*B(p.Add(a, v(u(l0))+3)))
	if eR != 0 {
		goto i
	}
h:
	r = 0
b:
	m.G0 = w + 16
	return r
D:
	ad = *I(p.Add(a, v(u(l0))+48))
	cy = *I(p.Add(a, v(u(l0))+44))
	if !(cy <= ad) {
		*I(p.Add(a, v(u(l0))+48)) = ad + 1
		cz = *I(p.Add(a, v(u(l0))+84))
		H = ab
		q = cz + ad<<5
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = l3
	*I(p.Add(a, u(w))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = w
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if ae != 0 {
		goto W
	}
	*I(p.Add(a, v(u(l1))+56)) = s
	*I(p.Add(a, v(u(l1))+52)) = l1
X:
	*I(p.Add(a, v(u(l0))+148)) = l1
	cB = Fn9520(m, l1, g, 0)
	a = m.M
	*I(p.Add(a, v(u(l1))+60)) = 0
	goto i
W:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 52, 4)))
	*I(p.Add(a, v(u(l1))+52)) = af
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 56, 4)))
	*I(p.Add(a, v(u(l1))+56)) = cA
	*I(p.Add(a, v(u(ae))+52)) = l1
	*I(p.Add(a, v(u(af))+56)) = s
	goto X
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = A
	r = C
	goto b
f:
	A = aR
	C = b
	goto d
g:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if bT != 0 {
		goto Y
	}
	aQ = *I(p.Add(a, u(b)))
	if aQ != b {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
n:
	*I(p.Add(a, u(b))) = 0
Y:
	*I(p.Add(a, v(u(b))+28)) = bT + 1
	dY = *I(p.Add(a, v(u(b))+16))
	if dY == d {
		goto aa
	}
	aR = 2
	goto f
ab:
	bm = *I(p.Add(a, v(u(l0))+60))
	if bm == 0 {
		goto ac
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if O == 0 {
		goto ad
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, v(u(l0))+92)) = c6
	*I(p.Add(a, u(O))) = 0
	e = O
ae:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = 274877906944
	*I(p.Add(a, v(u(e))+36)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = 0
	*I(p.Add(a, v(u(e))+52)) = l4
	*I(p.Add(a, v(u(e))+48)) = 0
	bo = 1
	*I(p.Add(a, v(u(e))+28)) = bo
	*I(p.Add(a, v(u(e))+16)) = d
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, v(u(l0))+60)) = bm + -1
	bp = l0 + l2&127<<2
	bq = bp + 668
	*I(p.Add(a, v(u(e))+12)) = bq
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 668, 4)))
	*I(p.Add(a, v(u(e))+8)) = ax
	if ax == 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4))) = e + 8
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = e
	br = *I(p.Add(a, v(u(e))+44))
	if br&32 == 0 {
		goto ag
	}
	*I(p.Add(a, v(u(e))+44)) = br & -33
	c9 = *I(p.Add(a, v(u(l0))+64))
	bs = -1
	*I(p.Add(a, v(u(l0))+64)) = c9 + bs
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1216, 4)))
	*I(p.Add(a, v(u(l0))+1216)) = da + bs
ag:
	A = bo
	C = e
	goto d
I:
	if ba == 0 {
		goto g
	}
	if ah&140 == 0 {
		goto g
	}
	if ah&8|l5 != 0 {
		goto ah
	}
	bk = *I(p.Add(a, v(u(b))+28))
	if bk != 0 {
		goto ai
	}
	au = *I(p.Add(a, u(b)))
	if au != b {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
o:
	*I(p.Add(a, u(b))) = 0
ai:
	*I(p.Add(a, v(u(b))+28)) = bk + 1
	aR = 0
	goto f
G:
	cM = i(*B(p.Add(a, v(u(l0))+1)))
	if cM != 1 {
		goto ab
	}
	if ag != 0 {
		goto ak
	}
	al = 0
	*I(p.Add(a, v(u(d))+24)) = al
	be = *I(p.Add(a, v(u(d))+4))
	am = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = am
	if am == al {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = be
al:
	bf = 0
	*I(p.Add(a, v(u(d))+8)) = bf
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if an == bf {
		goto am
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 60, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = cN
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 8)))
	*J(p.Add(a, v(u(d))+16)) = eU
	n = bg
an:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	cQ = *I(p.Add(a, v(u(d))+12))
	if cP != cQ {
		goto p
	}
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 8)))
	eW = *J(p.Add(a, v(u(d))+16))
	if eV != eW {
		goto p
	}
	cR = Fn9517(m, n)
	a = m.M
	ao = *I(p.Add(a, v(u(n))+52))
	if ao != n {
		goto ao
	}
	bj = 0
ap:
	*I(p.Add(a, v(u(l0))+148)) = bj
aq:
	*I(p.Add(a, v(u(n))+52)) = 0
p:
	if n != an {
		n = cO
		goto an
	}
	cT = *I(p.Add(a, v(u(l0))+80))
	cU = *I(p.Add(a, v(u(l0))+40))
	cV = *I(p.Add(a, v(u(d))+12))
	eX = *J(p.Add(a, v(u(d))+16))
	eY = j(*U(p.Add(a, v(u(l0))+8)))
	eZ = base.I64_div_u_s(eX, eY)
	aq = cT + (cU+-1)&(cV+base.I32_wrap_i64(eZ))<<2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar == 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = d
ar:
	*I(p.Add(a, u(d))) = ar
	*I(p.Add(a, v(u(d))+4)) = aq
	*I(p.Add(a, u(aq))) = d
as:
	r = al
	goto b
k:
	bd = b + 20
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if ak != 0 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
au:
	*I(p.Add(a, u(bd))) = l1
av:
	cK = Fn9522(m, l1, g)
	a = m.M
	cL = *I(p.Add(a, v(u(l1))+52))
	if cL != 0 {
		goto av
	}
	goto L
H:
	cG = i(*B(p.Add(a, v(u(l0))+1)))
	if cG != 1 {
		goto g
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if bc != 0 {
		goto aw
	}
	aj = *I(p.Add(a, u(b)))
	if aj != b {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
q:
	*I(p.Add(a, u(b))) = 0
aw:
	*I(p.Add(a, v(u(b))+28)) = bc + 1
	goto k
K:
	K = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = K
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if cE != b {
		goto ay
	}
	*I(p.Add(a, v(u(l0))+104)) = K
ay:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if cF != b {
		goto j
	}
	*I(p.Add(a, v(u(l0))+108)) = K
	goto j
ax:
	L = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = L
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if cH != b {
		goto az
	}
	*I(p.Add(a, v(u(l0))+104)) = L
az:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if cI != b {
		goto q
	}
	*I(p.Add(a, v(u(l0))+108)) = L
	goto q
at:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = cJ
	*I(p.Add(a, v(u(ak))+52)) = l1
	goto au
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = d
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if as != 0 {
		goto aA
	}
	*I(p.Add(a, v(u(l1))+56)) = s
	*I(p.Add(a, v(u(l1))+52)) = l1
aB:
	*I(p.Add(a, v(u(l0))+152)) = l1
aC:
	cY = Fn9520(m, l1, g, 0)
	a = m.M
	cZ = *I(p.Add(a, v(u(l1))+52))
	if cZ != 0 {
		goto aC
	}
	*I(p.Add(a, v(u(l1))+60)) = 0
	c0 = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(d))+24)) = c0 + -1
	goto a
am:
	cW = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, u(d))) = cW
	*I(p.Add(a, v(u(l0))+88)) = d
	goto as
ao:
	ap = *I(p.Add(a, v(u(n))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4))) = ap
	cS = *I(p.Add(a, v(u(l0))+148))
	if cS != n {
		goto aq
	}
	bj = ap + -52
	goto ap
aA:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 52, 4)))
	*I(p.Add(a, v(u(l1))+52)) = at
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 56, 4)))
	*I(p.Add(a, v(u(l1))+56)) = cX
	*I(p.Add(a, v(u(as))+52)) = l1
	*I(p.Add(a, v(u(at))+56)) = s
	goto aB
ah:
	*I(p.Add(a, v(u(d))+24)) = ag
	bl = b + 24
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if av != 0 {
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
aE:
	*I(p.Add(a, u(bl))) = l1
aF:
	c4 = Fn9522(m, l1, g)
	a = m.M
	c5 = *I(p.Add(a, v(u(l1))+52))
	if c5 != 0 {
		goto aF
	}
	goto a
aj:
	N = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = N
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if c1 != b {
		goto aG
	}
	*I(p.Add(a, v(u(l0))+104)) = N
aG:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if c2 != b {
		goto o
	}
	*I(p.Add(a, v(u(l0))+108)) = N
	goto o
aD:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = c3
	*I(p.Add(a, v(u(av))+52)) = l1
	goto aE
ac:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if bt != 0 {
		bv = bt
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = d
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if ay != 0 {
		goto aI
	}
	*I(p.Add(a, v(u(l1))+56)) = s
	*I(p.Add(a, v(u(l1))+52)) = l1
aJ:
	*I(p.Add(a, v(u(l0))+152)) = l1
aK:
	dc = Fn9520(m, l1, g, 0)
	a = m.M
	dd = *I(p.Add(a, v(u(l1))+52))
	if dd != 0 {
		goto aK
	}
	*I(p.Add(a, v(u(l1))+60)) = 0
	bu = *I(p.Add(a, v(u(d))+8))
	if bu != 0 {
		c = bu
		goto aL
	}
	de = *I(p.Add(a, v(u(l0))+104))
	bv = de
aH:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = 0
	*I(p.Add(a, v(u(h))+52)) = l4
	*I(p.Add(a, v(u(d))+8)) = h
	bw = *I(p.Add(a, v(u(h))+28))
	if bw != 0 {
		goto aM
	}
	aA = *I(p.Add(a, u(h)))
	if aA != h {
		goto aN
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
r:
	*I(p.Add(a, u(h))) = 0
aM:
	*I(p.Add(a, v(u(h))+28)) = bw + 1
	c = h
aL:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	dh = *I(p.Add(a, v(u(c))+16))
	if dh == d {
		goto aO
	}
	if t&4 == 0 {
		goto aP
	}
	A = 2
	C = c
	goto d
ad:
	aw = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = aw + 1
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bn = c7 + aw*72
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 32, 4))) = c8 + aw*aa
	e = bn
	goto ae
aI:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	*I(p.Add(a, v(u(l1))+52)) = az
	db = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 56, 4)))
	*I(p.Add(a, v(u(l1))+56)) = db
	*I(p.Add(a, v(u(ay))+52)) = l1
	*I(p.Add(a, v(u(az))+56)) = s
	goto aJ
aN:
	P = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = P
	df = *I(p.Add(a, v(u(l0))+104))
	if df != h {
		goto aQ
	}
	*I(p.Add(a, v(u(l0))+104)) = P
aQ:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if dg != h {
		goto r
	}
	*I(p.Add(a, v(u(l0))+108)) = P
	goto r
aO:
	A = (t ^ -1) & 2
	C = c
	goto d
aP:
	*I(p.Add(a, v(u(c))+44)) = t | 4
	bx = 64
	if t&32 == 0 {
		aD = bx
		goto s
	}
	if t&16 == 0 {
		goto aR
	}
	by = c + 24
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	if aB != 0 {
		goto aS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
aT:
	*I(p.Add(a, u(by))) = l1
aU:
	dj = Fn9522(m, l1, g)
	a = m.M
	dk = *I(p.Add(a, v(u(l1))+52))
	if dk != 0 {
		goto aU
	}
	aD = bx
s:
	bC = *I(p.Add(a, v(u(c))+16))
	if bC == 0 {
		goto aV
	}
	du = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+44)) = du&-281 | 8
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	bD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, v(u(c))+8))
	if aE == 0 {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4))) = bD
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4))) = aE
	bE = l0 + dv&127<<2
	bF = bE + 668
	*I(p.Add(a, v(u(c))+12)) = bF
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 668, 4)))
	*I(p.Add(a, v(u(c))+8)) = aF
	if aF == 0 {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4))) = c + 8
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4))) = c
	bG = *I(p.Add(a, v(u(c))+44))
	if bG&32 == 0 {
		goto aY
	}
	*I(p.Add(a, v(u(c))+44)) = bG & -33
	dw = *I(p.Add(a, v(u(l0))+64))
	bH = -1
	*I(p.Add(a, v(u(l0))+64)) = dw + bH
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1216, 4)))
	*I(p.Add(a, v(u(l0))+1216)) = dx + bH
aY:
	Q = c + 24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aG == 0 {
		goto aZ
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	y = dy
a0:
	dz = Fn9517(m, y)
	a = m.M
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	*I(p.Add(a, v(u(y))+52)) = 0
	if y != aG {
		y = dA
		goto a0
	}
	*I(p.Add(a, u(Q))) = 0
aZ:
	dB = *I(p.Add(a, v(u(c))+16))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 24, 4)))
	if dC == 0 {
		goto a1
	}
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l1
	dD = Fn9522(m, l1, l0+112)
	a = m.M
	*I(p.Add(a, v(u(c))+64)) = 0
	dE = *I(p.Add(a, v(u(c))+16))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 24, 4)))
	if dF != 0 {
		goto a2
	}
a1:
	aH = *I(p.Add(a, u(Q)))
	if aH == 0 {
		goto a3
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 52, 4)))
	z = dG
a4:
	dH = Fn9517(m, z)
	a = m.M
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	*I(p.Add(a, v(u(z))+52)) = 0
	if z != aH {
		z = dI
		goto a4
	}
	*I(p.Add(a, u(Q))) = 0
a3:
	f = *I(p.Add(a, v(u(c))+16))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aI = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4))) = aI
	if aI == 0 {
		goto a5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4))) = bI
a5:
	bJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = bJ
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if aJ == bJ {
		goto a6
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 52, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 60, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = dJ
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e2
	o = bK
a7:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	dM = *I(p.Add(a, v(u(f))+12))
	if dL != dM {
		goto t
	}
	e3 = *J(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 8)))
	e4 = *J(p.Add(a, v(u(f))+16))
	if e3 != e4 {
		goto t
	}
	dN = Fn9517(m, o)
	a = m.M
	aK = *I(p.Add(a, v(u(o))+52))
	if aK != o {
		goto a8
	}
	bN = 0
a9:
	*I(p.Add(a, v(u(l0))+148)) = bN
ba:
	*I(p.Add(a, v(u(o))+52)) = 0
t:
	if o != aJ {
		o = dK
		goto a7
	}
	dP = *I(p.Add(a, v(u(l0))+80))
	dQ = *I(p.Add(a, v(u(l0))+40))
	dR = *I(p.Add(a, v(u(f))+12))
	e5 = *J(p.Add(a, v(u(f))+16))
	e6 = j(*U(p.Add(a, v(u(l0))+8)))
	e7 = base.I64_div_u_s(e5, e6)
	aM = dP + (dQ+-1)&(dR+base.I32_wrap_i64(e7))<<2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 0 {
		goto bb
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4))) = f
bb:
	*I(p.Add(a, u(f))) = aN
	*I(p.Add(a, v(u(f))+4)) = aM
	*I(p.Add(a, u(aM))) = f
bc:
	bO = *I(p.Add(a, v(u(c))+12))
	aO = *I(p.Add(a, v(u(c))+8))
	if aO == 0 {
		goto bd
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4))) = bO
bd:
	*I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4))) = aO
aV:
	*I(p.Add(a, v(u(c))+40)) = 0
	*I(p.Add(a, v(u(c))+44)) = aD
	*I(p.Add(a, v(u(c))+16)) = d
	dT = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+36)) = dT
	bP = l0 + l2&127<<2
	bQ = bP + 668
	*I(p.Add(a, v(u(c))+12)) = bQ
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 668, 4)))
	*I(p.Add(a, v(u(c))+8)) = aP
	if aP == 0 {
		goto be
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4))) = c + 8
be:
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = c
	bR = *I(p.Add(a, v(u(c))+44))
	if bR&32 == 0 {
		goto bf
	}
	*I(p.Add(a, v(u(c))+44)) = bR & -33
	dU = *I(p.Add(a, v(u(l0))+64))
	bS = -1
	*I(p.Add(a, v(u(l0))+64)) = dU + bS
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1216, 4)))
	*I(p.Add(a, v(u(l0))+1216)) = dV + bS
bf:
	A = 1
	C = c
	goto d
aR:
	*I(p.Add(a, v(u(c))+44)) = t | 276
	dl = Fn9550(m, g)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+16))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 12, 4)))
	dn = *I(p.Add(a, v(u(c))+32))
	aC = *I(p.Add(a, v(u(c))+36))
	do = *I(p.Add(a, v(u(c))+40))
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 16, 8)))
	dp = Fn52217(m, dm, dn+aC, do-aC, e0+base.I64_extend_i32_u(aC), 36)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto bg
	}
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if dr&15 != 0 {
		goto bh
	}
	bA = 0
	ds = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(bA), base.Ui32(i(10))))
	if ds == bA {
		goto bi
	}
bh:
	dt = Fn9547(m, g, 0)
	a = m.M
bi:
	e1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1232, 8)))
	*J(p.Add(a, v(u(l0))+1232)) = e1 + 1
	if dp != 0 {
		goto bj
	}
	bB = 64
bk:
	aD = bB
	goto s
aS:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = di
	*I(p.Add(a, v(u(aB))+52)) = l1
	goto aT
bg:
	return 0
bj:
	bB = 1
	goto bk
a6:
	dS = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, u(f))) = dS
	*I(p.Add(a, v(u(l0))+88)) = f
	goto bc
a8:
	aL = *I(p.Add(a, v(u(o))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 56, 4))) = aL
	dO = *I(p.Add(a, v(u(l0))+148))
	if dO != o {
		goto ba
	}
	bN = aL + -52
	goto a9
Z:
	R = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4))) = R
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if dW != b {
		goto bl
	}
	*I(p.Add(a, v(u(l0))+104)) = R
bl:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if dX != b {
		goto n
	}
	*I(p.Add(a, v(u(l0))+108)) = R
	goto n
aa:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	aR = (dZ ^ -1) & 2
	goto f
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	r = b
	goto b
O:
	if T&32 == 0 {
		goto bm
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	r = b
	goto b
P:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = d0
	*I(p.Add(a, v(u(aS))+52)) = l1
	goto Q
S:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if d7 == 0 {
		goto bn
	}
	aT = D + 8
bo:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	d8 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aT, i(0), 4))), base.Ui32(aU), base.Ui32(aU+1)))
	if aU != d8 {
		goto bo
	}
	d9 = Fn9368(m, aT, 1)
	a = m.M
bn:
	goto e
V:
	V = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = V
	ed = *I(p.Add(a, v(u(l0))+104))
	if ed != k {
		goto bp
	}
	*I(p.Add(a, v(u(l0))+104)) = V
bp:
	ee = *I(p.Add(a, v(u(l0))+108))
	if ee != k {
		goto m
	}
	*I(p.Add(a, v(u(l0))+108)) = V
	goto m
bm:
	b5 = *I(p.Add(a, v(u(b))+16))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 24, 4)))
	b6 = eh + -1
	*I(p.Add(a, v(u(b5))+24)) = b6
	if b6 != 0 {
		a0 = T
		goto u
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if E == 0 {
		a0 = T
		goto u
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ei != 0 {
		goto bq
	}
	ej = Fn9521(m, E, 1)
	a = m.M
br:
	en = *I(p.Add(a, v(u(b))+44))
	a0 = en
u:
	if a0&140 != 0 {
		goto bs
	}
	b7 = *I(p.Add(a, v(u(b))+16))
	if b7 == 0 {
		goto bt
	}
	eo = *I(p.Add(a, v(u(b))+44))
	b8 = eo | 8
	*I(p.Add(a, v(u(b))+44)) = b8
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 24, 4)))
	if ep == 0 {
		b9 = b8
		goto bu
	}
bv:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l1
	eq = Fn9522(m, l1, l0+112)
	a = m.M
	*I(p.Add(a, v(u(b))+64)) = 0
	er = *I(p.Add(a, v(u(b))+16))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 24, 4)))
	if es != 0 {
		goto bv
	}
	et = *I(p.Add(a, v(u(b))+44))
	b9 = et
bu:
	*I(p.Add(a, v(u(b))+44)) = b9 & -9
bt:
	Fn52104(m, l0, b, 0)
	a = m.M
	ca = *I(p.Add(a, v(u(b))+44))
	if ca&128 != 0 {
		goto v
	}
	if ca&1 != 0 {
		goto bw
	}
	a1 = *I(p.Add(a, u(b)))
	if a1 != b {
		goto bx
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
w:
	*I(p.Add(a, u(b))) = 0
bw:
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if ew != 1 {
		goto by
	}
	ex = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = ex + -1
by:
	cb = 0
	*I(p.Add(a, v(u(b))+48)) = cb
	cc = *I(p.Add(a, v(u(b))+12))
	a2 = *I(p.Add(a, v(u(b))+8))
	if a2 == cb {
		goto bz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4))) = cc
bz:
	*I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4))) = a2
	ey = *I(p.Add(a, v(u(b))+16))
	Fn52107(m, l0, ey)
	a = m.M
	cd = 0
	*I(p.Add(a, v(u(b))+16)) = cd
	*J(p.Add(a, v(u(b))+40)) = 0
	ez = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+36)) = ez
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, u(b))) = eA
	eB = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = eB + 1
	a3 = *I(p.Add(a, v(u(b))+24))
	if a3 == cd {
		goto v
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	F = eC
bA:
	eD = Fn9517(m, F)
	a = m.M
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	*I(p.Add(a, v(u(F))+52)) = 0
	if F != a3 {
		F = eE
		goto bA
	}
	*I(p.Add(a, v(u(b))+24)) = 0
v:
	goto h
bq:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if ek == 0 {
		goto bB
	}
	aY = E + 8
bC:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	el = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aY, i(0), 4))), base.Ui32(aZ), base.Ui32(aZ+1)))
	if aZ != el {
		goto bC
	}
	em = Fn9368(m, aY, 1)
	a = m.M
bB:
	goto br
bs:
	eF = *I(p.Add(a, v(u(b))+28))
	ce = eF + -1
	*I(p.Add(a, v(u(b))+28)) = ce
	if ce != 0 {
		goto c
	}
	cf = 1
	eG = i(*B(p.Add(a, v(u(b))+44)))
	if eG&cf != 0 {
		goto c
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if cg == 0 {
		ci = cf
		goto bD
	}
	ch = cg + -1
	*I(p.Add(a, v(u(b))+52)) = ch
	ci = base.B2i32(ch == 0)
bD:
	cj = 0
	if ci == cj {
		a4 = cj
		goto x
	}
	fb = *J(p.Add(a, v(u(l0))+16))
	ck = *I(p.Add(a, v(u(l0))+68))
	if v(base.I64_extend_i32_u(ck)) <= v(fb) {
		a4 = 0
		goto x
	}
	cl = 1
	eH = *I(p.Add(a, v(u(b))+48))
	if eH != cl {
		goto bE
	}
	*I(p.Add(a, v(u(l0))+68)) = ck + -1
bE:
	*I(p.Add(a, v(u(b))+48)) = 2
	a4 = cl
x:
	Fn52110(m, l0, b, a4, 1)
	a = m.M
	cp = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = cp
	cq = cp + 1
	*J(p.Add(a, v(u(l0))+32)) = cq
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l == 0 {
		goto c
	}
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	fd = *J(p.Add(a, v(u(l0))+24))
	if v(cq-fc) <= v(fd) {
		goto c
	}
	a5 = *I(p.Add(a, u(l)))
	if a5 != l {
		goto bF
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
y:
	a6 = 0
	*I(p.Add(a, u(l))) = a6
	Fn52110(m, l0, l, a6, a6)
	a = m.M
	eK = *I(p.Add(a, v(u(l))+48))
	if eK == 1 {
		goto c
	}
	cm = 1
	*I(p.Add(a, v(u(l))+48)) = cm
	eL = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = eL + cm
c:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a7 != 0 {
		goto bG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
bH:
	*I(p.Add(a, u(S))) = l1
bI:
	eN = Fn9522(m, l1, g)
	a = m.M
	eO = *I(p.Add(a, v(u(l1))+52))
	if eO != 0 {
		goto bI
	}
	eP = i(*B(p.Add(a, v(u(l0))+1)))
	if eP != 1 {
		goto a
	}
	Y = 0
	a8 = *I(p.Add(a, v(u(b))+16))
	if a8 == Y {
		r = Y
		goto b
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	if eQ != l2 {
		r = Y
		goto b
	}
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 8)))
	if fe == l3 {
		goto c
	}
	r = Y
	goto b
bx:
	W = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4))) = W
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if eu != b {
		goto bJ
	}
	*I(p.Add(a, v(u(l0))+104)) = W
bJ:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ev != b {
		goto w
	}
	*I(p.Add(a, v(u(l0))+108)) = W
	goto w
bF:
	X = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4))) = X
	eI = *I(p.Add(a, v(u(l0))+104))
	if eI != l {
		goto bK
	}
	*I(p.Add(a, v(u(l0))+104)) = X
bK:
	eJ = *I(p.Add(a, v(u(l0))+108))
	if eJ != l {
		goto y
	}
	*I(p.Add(a, v(u(l0))+108)) = X
	goto y
bG:
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = eM
	*I(p.Add(a, v(u(a7))+52)) = l1
	goto bH
}
func Fn53993(m *base.Module, l0 int32) {
	a := m.M
	var bi, bj, n, bk, aq, ar, as, d, bl, at, w, bm, bn, bo, x, au i
	var bp, bq, av, y, r, c, br, aw, bs, ax, bt, ay, bu, az, bv, bw i
	var aA, bx, by, bz, z, bA, bB, aB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var aC, bK, bL, t, bM, bN, bO, bP, bQ, bR, aD, bS, A, aE, bT, bU i
	var aF, bV, C, bW, aG, bX, aH, f, bY, aI, D, bZ, b0, b1, aJ, g i
	var b2, aK, E, b3, b4, b5, aL, h, b6, aM, F, b7, b8, b9, aN, G i
	var aO, K, ca, cb, L, N, O, cc, aP, P, aQ, aR, cd, ce, Q, R i
	var q, cf, cg, ch, S, ci, aS, T, aT, W, cj, ck, X, Y, Z, cl i
	var aU, aa, aV, aW, cm, cn, ab, ac, e, co, aX, cp, ad, ae, aY, cq i
	var l, aZ, cr, cs, af, a0, ct, a1, cu, cv, a2, cw, a3, cx, cy, ag i
	var cz, a4, ah, a5, ai, cA, cB, aj, ak, s, cC, al, cD, o, am, cE i
	var a6, cF, a7, cG, an, cH, cI, a8, cJ, a9, cK, ao, cL, cM, ba, cN i
	var bb, cO, ap, cP i
	var bc, cQ, bd, be, cR, cS, bf, bg, bh, cT, cU, cV, cW, cX j
	_, _, _, _ = bC, bK, bQ, cS
	bi = 0
	bj = m.G0
	n = bj - 16
	m.G0 = n
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 84, 4)))
	if aq == bi {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ar
	C = ar
g:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	*I(p.Add(a, v(u(C))+36)) = bW | 4096
	aG = *I(p.Add(a, u(l0)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 44, 4)))
	*I(p.Add(a, v(u(aG))+44)) = bX | 1048576
	aH = 0
	f = Fn59055(m, aH, 500, aH)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	aI = f + 16
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bf
	D = f + 24
	bZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = bZ
	*I(p.Add(a, u(aI))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	b1 = b0 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), u(b1))
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	aJ = 0
	g = Fn59055(m, aJ, 100, aJ)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	aK = g + 16
	bg = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bg
	E = g + 24
	b3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = b3
	*I(p.Add(a, u(aK))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = g
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	b5 = b4 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(b5))
i:
	*I(p.Add(a, v(u(l0))+4)) = g
	aL = 0
	h = Fn59055(m, aL, 100, aL)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	aM = h + 16
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bh
	F = h + 24
	b7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = b7
	*I(p.Add(a, u(aM))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = h
	b8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	b9 = b8 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), u(b9))
j:
	*I(p.Add(a, v(u(l0))+8)) = h
	aN = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	cT = j(*U(p.Add(a, v(u(G))+28)))
	if v(base.I64_extend_i32_u(aO)+8) <= v(cT) {
		L = G
		N = aO
		goto b
	}
	K = Fn59052(m, aN, 8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	O = 0
l:
	cc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(cc)
	aP = *I(p.Add(a, v(u(l0))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 20, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	cU = j(*U(p.Add(a, v(u(P))+28)))
	if v(base.I64_extend_i32_u(aQ)+48) <= v(cU) {
		Q = P
		R = aQ
		goto m
	}
	aR = Fn59052(m, aP, 48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	Q = aR
	R = ce
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4))) = R + 48
	q = Q + R
	base.MemoryFill(m, q, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = q + 28
	*I(p.Add(a, v(u(q))+2)) = 65537
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = q
	cf = *I(p.Add(a, u(l0)))
	Fn53946(m, q, cf, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = 8
	ci = 0
	*B(p.Add(a, v(u(S))+4)) = b(ci)
	*I(p.Add(a, u(S))) = O
	aS = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	cV = j(*U(p.Add(a, v(u(T))+28)))
	if v(base.I64_extend_i32_u(aT)+8) <= v(cV) {
		X = T
		Y = aT
		goto c
	}
	W = Fn59052(m, aS, 8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if W != 0 {
		goto n
	}
	Z = 0
o:
	cl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(cl)
	aU = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	cW = j(*U(p.Add(a, v(u(aa))+28)))
	if v(base.I64_extend_i32_u(aV)+152) <= v(cW) {
		ab = aa
		ac = aV
		goto p
	}
	aW = Fn59052(m, aU, 148)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 40, 4)))
	ab = aW
	ac = cn
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4))) = ac + 152
	e = ab + ac
	base.MemoryFill(m, e, i(0), i(148))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = e + 28
	*I(p.Add(a, v(u(e))+2)) = 393222
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = e
	co = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 20, 4)))
	cp = i(*H(p.Add(a, v(u(e))+2)))
	if cp == 0 {
		goto q
	}
	ad = 16
	ae = 4
	aY = 0
r:
	cq = *I(p.Add(a, v(u(e))+8))
	l = cq + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 4))) = -1
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 1))) = b(aZ)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 4))) = aZ
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 64, 4)))
	af = cs + ae
	a0 = af + 4
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	a1 = cr&-256 | ct
	*I(p.Add(a, u(l))) = a1
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4))) = cu
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+5)), 0, 2))))
	a2 = cv<<8 | a1&-16776961
	*I(p.Add(a, u(l))) = a2
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, u(l))) = a2&-520093697 | cw&520093696
	a3 = aY + 1
	cx = i(*H(p.Add(a, v(u(e))+2)))
	if u(a3) < u(cx) {
		ad = ad + 20
		ae = ae + 24
		aY = a3
		goto r
	}
q:
	Fn53947(m, e, aX)
	a = m.M
	cy = *I(p.Add(a, v(u(l0))+20))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = 8
	cz = 0
	*B(p.Add(a, v(u(ag))+4)) = b(cz)
	*I(p.Add(a, u(ag))) = Z
	a4 = *I(p.Add(a, v(u(l0))+12))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	cX = j(*U(p.Add(a, v(u(ah))+28)))
	if v(base.I64_extend_i32_u(a5)+8) <= v(cX) {
		aj = ah
		ak = a5
		goto d
	}
	ai = Fn59052(m, a4, 8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if ai != 0 {
		goto s
	}
	s = 0
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = -1
	cC = *I(p.Add(a, v(u(l0))+20))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 4)))
	cD = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	cE = *I(p.Add(a, v(u(o))+48))
	if cE&32768 != 0 {
		goto u
	}
	a6 = -72
v:
	cF = *I(p.Add(a, v(u(o))+52))
	a7 = 1023
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+a6+i(u(cF)>>10)&a7*24+12)), 0, 2))))
	an = al + cG&a7*20
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4))) = 6
	*I(p.Add(a, u(an))) = s
	cH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an+4)), 0, 1))) = b(cH)
	cI = *I(p.Add(a, v(u(o))+48))
	if cI&32768 != 0 {
		goto w
	}
	a8 = -72
x:
	cJ = *I(p.Add(a, v(u(o))+52))
	a9 = 1023
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+a8+i(u(cJ)>>10)&a9*24+36)), 0, 2))))
	ao = al + cK&a9*20
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = 6
	cL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+4)), 0, 1))) = b(cL)
	cM = *I(p.Add(a, v(u(o))+48))
	if cM&32768 != 0 {
		goto y
	}
	ba = -72
z:
	cN = *I(p.Add(a, v(u(o))+52))
	bb = 1023
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+ba+i(u(cN)>>10)&bb*24+60)), 0, 2))))
	ap = al + cO&bb*20
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4))) = 7
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap+4)), 0, 1))) = b(cP)
	m.G0 = n + 16
	return
f:
	as = 0
	d = Fn59055(m, as, 256, as)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	at = d + 16
	bc = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = bc
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bc
	w = d + 24
	bm = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = bm
	*I(p.Add(a, u(at))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	bo = bn + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(bo))
A:
	x = 4
	au = 0
B:
	bp = Fn52992(m, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = x + bp
	y = 1
	if au&y == 0 {
		x = av + y
		au = y
		goto B
	}
	r = 0
	c = Fn59044(m, 536863, -2, 3, r, r, r, r, r)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 1))) = b(aw)
	*J(p.Add(a, v(u(c))+8)) = 2
	*J(p.Add(a, v(u(c))+40)) = 1
	bs = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+48)) = bs | 161
	ax = 255
	Fn59046(m, c, d, 456402, 6, 1800, 8, aw, -1, ax, ax)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = 255
	Fn59046(m, c, d, 284586, 6, 1800, 8, 1, -1, ay, ay)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = 255
	Fn59046(m, c, d, 537026, 5, 4130300, 10, 1, -1, az, az)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn53914(m, c, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aA = Fn59045(m, 536863, 752205, -2, 3, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aA
	by = *I(p.Add(a, v(u(c))+64))
	Fn59038(m, aA, c, by, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	*I(p.Add(a, v(u(z))+36)) = bA&-8380417 | 8192
	*J(p.Add(a, u(z))) = 2
	bB = *I(p.Add(a, u(l0)))
	aB = 0
	bC = Fn53937(m, c, bB, aB, av, aB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, u(l0))) = bE
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = 5362
	*I(p.Add(a, v(u(n))+8)) = 505635
	cQ = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, u(n))) = cQ
	bF = *I(p.Add(a, k[31]))
	Fn52839(m, bF, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn53916(m, c, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	bJ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if bJ&16 == bI {
		goto e
	}
	aC = 0
	bK = 18427480
	bd = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aC, i(18427480), 8)))))
	be = bd + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aC, i(18427480), 8))), v(be))
	cR = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if bd < cR {
		goto e
	}
	*J(p.Add(a, k[32])) = be
e:
	cS = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	bL = 0
	t = *I(p.Add(a, k[31]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(bL))
	bM = base.AtomicLoad32_8u(m, t, i(28))
	if bM != 1 {
		goto C
	}
	bN = 0
	base.AtomicStore32_8(m, t, i(28), bN)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	bR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = bR + 1
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aD == 0 {
		goto D
	}
	A = aD
E:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn59057(m, d, A)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aE != 0 {
		A = aE
		goto E
	}
D:
	bU = *I(p.Add(a, k[31]))
	aF = *I(p.Add(a, u(l0)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 84, 4))) = bV
	C = aF
	goto g
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4))) = N + 8
	O = L + N
	goto l
k:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	L = K
	N = cb
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4))) = Y + 8
	Z = X + Y
	goto o
n:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	X = W
	Y = ck
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4))) = ak + 8
	s = aj + ak
	goto t
s:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	aj = ai
	ak = cB
	goto d
u:
	a6 = -48
	goto v
w:
	a8 = -48
	goto x
y:
	ba = -48
	goto z
}
func Fn54153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, aE, F, aF, aG, o, aH, G, K, d i
	var L, N, aI, aJ, O, g, aK, P, Q, R, aL, aM, aN, T, aO, U i
	var aP, q, V, k, W, l, X, Y, aQ, aR, Z, n, r, aS, aT, aa i
	var aU, aV, c, aW, aX, aY, ab, aZ, a0, ac, a1, a2, f, a3, ad, s i
	var t, ae, a4, a5, af, a6, a7, w, a8, a9, ba, ag, bb, bc, bd, be i
	var bf, ah, bg, bh, e, bi, x, bj, bk, bl, bm, bn, bo, bp, bq, y i
	var br, bs, bt, bu, bv, bw, bx, by, bz, z, bA, bB, bC, bD, bE, bF i
	var bG, bH, ai, bI, bJ, bK, bL, A, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, aj, bW, C, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 i
	var ak, al, am, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, an i
	var ao, ap, ck, cl, cm, cn, co, cp, cq, cr, aq, ar, cs, ct, D, cu i
	var cv, cw, cx, cy, cz, as, cA, cB, cC, cD, at, cE, cF, cG, cH, cI i
	var au, cJ, cK, cL, cM, E, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW i
	var cX, av, cY, cZ, c0, c1, aw, ax i
	var c2, c3, c4, c5, c6, c7, c8, c9 j
	_, _, _, _, _, _, _ = aK, bk, bt, bB, bN, cC, cQ
	ay = m.G0
	b = ay - 96
	m.G0 = b
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 132, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+-148)), 0, 4)))
	F = l0 + aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 112, 4)))
	o = m.T0[aG].(func(*base.Module, i) i)(m, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if G == K {
		goto b
	}
	d = G
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if L != 0 {
		goto j
	}
	N = 0
k:
	aI = Fn54099(m, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto l
	}
	O = d + 4
	g = *I(p.Add(a, v(u(o))+4))
	aK = base.B2i32(d == g)
	if d == g {
		goto m
	}
	P = O
n:
	if d == g {
		goto o
	}
	Q = O
p:
	if Q != K {
		d = P
		goto i
	}
b:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 49, 1))))
	if aN&128 != 0 {
		goto q
	}
	T = 3
r:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4)))
	U = T + aO
	if U == 0 {
		Y = 0
		goto s
	}
	aP = *I(p.Add(a, v(u(l2))+64))
	q = aP + 16
	V = U
	k = 0
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if W == -1 {
		l = k
		goto e
	}
	if W&32768 == 0 {
		goto u
	}
	l = k + 2
e:
	X = V + -1
	if X != 0 {
		q = q + 24
		V = X
		k = l
		goto t
	}
	Y = l
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aR = *I(p.Add(a, u(l3)))
	Z = b + 24
	n = aR
	r = 0
v:
	if n != aQ {
		goto w
	}
	aS = *I(p.Add(a, v(u(l3))+4))
	aT = *I(p.Add(a, u(l3)))
	aa = (aS - aT) >> 2
	aU = *I(p.Add(a, v(u(l2))+136))
	*I(p.Add(a, v(u(l2))+136)) = aa + aU
	aV = *I(p.Add(a, v(u(l2))+140))
	*I(p.Add(a, v(u(l2))+140)) = aV + aa
	ax = 0
x:
	m.G0 = b + 96
	return ax
a:
	return 0
l:
	R = 1
	aL = Fn54150(m, l0, l1, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		ax = R
		goto x
	}
	goto b
j:
	N = L + 32
	goto k
m:
	P = d
	goto n
o:
	Q = g
	goto p
q:
	T = 2
	goto r
u:
	l = k + 1
	goto e
w:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+-148)), 0, 4)))
	ab = l1 + aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 112, 4)))
	ac = m.T0[a0].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	f = a2
y:
	a3 = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = s + 32
	if s != 0 {
		goto z
	}
	ae = a3
A:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-48)), 0, 4)))
	af = ae + a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	w = m.T0[a7].(func(*base.Module, i) i)(m, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if ba < 0 {
		goto B
	}
	ag = w
C:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 112, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 32, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, ad, ag, aW)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto D
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if f == bf {
		goto E
	}
	ah = f + 4
F:
	f = ah
	goto y
D:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 280, 4)))
	e = m.T0[bh].(func(*base.Module, i) i)(m, t)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	x = Fn11138(m, b+68, 456402)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	c2 = *J(p.Add(a, v(u(l2))+8))
	bk = Fn27204(m, e, x, c2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto G
	}
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bp {
		goto H
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bq)
	a = m.M
H:
	y = Fn11138(m, b+68, 486622)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l2))+128))
	bt = Fn46345(m, e, y, bs+1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto I
	}
	by = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < by {
		goto J
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bz)
	a = m.M
J:
	z = Fn11138(m, b+68, 124234)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn46345(m, e, z, r+Y)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto K
	}
	bG = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < bG {
		goto L
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, bH)
	a = m.M
L:
	ai = *I(p.Add(a, v(u(c))+12))
	if ai == 0 {
		goto M
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bI&bJ != 0 {
		goto g
	}
h:
	bU = *I(p.Add(a, u(c)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 108, 4)))
	aj = m.T0[bV].(func(*base.Module, i) i)(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	C = Fn52863(m, b+92, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, v(u(c))+12))
	bZ = *I(p.Add(a, u(c)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 152, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if u(C) < 6 {
		goto N
	}
	if 1 < u(C+-12) {
		ak = 0
		goto O
	}
N:
	b3 = *I(p.Add(a, u(c)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 308, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	ak = b7
O:
	if bY != 0 {
		goto P
	}
	al = 256
Q:
	if b1 != 0 {
		goto R
	}
	am = 0
S:
	b8 = *I(p.Add(a, u(c)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 168, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 15 {
		ao = aj
		ap = 0
		goto T
	}
	cc = *I(p.Add(a, u(c)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 380, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, u(c)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 380, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 2 {
		goto U
	}
	an = 0
V:
	ao = aj - ce
	ap = an
T:
	ck = *I(p.Add(a, u(c)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 168, 4)))
	cm = m.T0[cl].(func(*base.Module, i) i)(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	cp = Fn54297(m, am|al|ap|cm|co, ak)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 65535
	*H(p.Add(a, v(u(b))+88)) = h(cr)
	aq = -1
	*I(p.Add(a, v(u(b))+84)) = aq
	ar = 0
	cs = i(*B(p.Add(a, v(u(l2))+128)))
	Fn59047(m, b+68, ar, C, cp, ao, 1, aq, cs, ar)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	D = 0
	*H(p.Add(a, v(u(b))+52)) = h(D)
	cu = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+60)) = cu
	cv = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+64)) = cv & 536870911
	*I(p.Add(a, v(u(b))+48)) = D
	*I(p.Add(a, v(u(b))+56)) = D
	cw = *I(p.Add(a, u(c)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 108, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, c)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	as = 1
	cA = *I(p.Add(a, v(u(c))+4))
	cB = *I(p.Add(a, v(u(l2))+48))
	cC = Fn58084(m, b+48, b+40, as, cA, cy, cB&as)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	at = 0
	*I(p.Add(a, v(u(b))+36)) = at
	*I(p.Add(a, v(u(b))+32)) = at
	cE = *I(p.Add(a, v(u(b))+48))
	cF = *I(p.Add(a, v(u(b))+56))
	cG = Fn54096(m, b+36, cE, cF, b+32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	cI = *I(p.Add(a, v(u(b))+32))
	au = Fn18321(m, b+4, cG, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	cK = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cK {
		goto W
	}
	cL = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cL)
	a = m.M
W:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(au+8)), 0, 4)))
	*I(p.Add(a, u(Z))) = cM
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = c7
	E = Fn11138(m, b+4, 84561)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 56, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i) i)(m, e, E, b+16)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto X
	}
	cY = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < cY {
		goto Y
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, cZ)
	a = m.M
Y:
	c0 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < c0 {
		goto Z
	}
	c1 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, c1)
	a = m.M
Z:
	aw = *I(p.Add(a, v(u(b))+36))
	if aw == 0 {
		goto d
	}
	Fn9058(m, aw+-16)
	a = m.M
d:
	n = n + 4
	r = r + 1
	goto v
z:
	ae = t
	goto A
B:
	ag = a9
	goto C
E:
	ah = f
	goto F
G:
	bm = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bn {
		goto aa
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bo)
	a = m.M
aa:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
I:
	bv = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bw {
		goto ab
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bx)
	a = m.M
ab:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
K:
	bD = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bE {
		goto ac
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, bF)
	a = m.M
ac:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
g:
	A = Fn11138(m, b+68, 307979)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn27109(m, e, A, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto ad
	}
	bS = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < bS {
		goto d
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bT)
	a = m.M
	goto d
M:
	bK = i(*B(p.Add(a, v(u(c))+16)))
	if bK != 1 {
		goto h
	}
	bL = i(*B(p.Add(a, v(u(c))+17)))
	if bL != 1 {
		goto h
	}
	goto g
ad:
	bP = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bQ {
		goto ae
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bR)
	a = m.M
ae:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
P:
	al = 0
	goto Q
R:
	am = 1024
	goto S
U:
	an = 4096
	goto V
c:
	cV = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < cW {
		goto af
	}
	cX = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cX)
	a = m.M
af:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if av == 0 {
		goto ag
	}
	Fn9058(m, av+-16)
	a = m.M
ag:
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto a
X:
	cS = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < cT {
		goto ah
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, cU)
	a = m.M
ah:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto c
}
func Fn54591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, c, g, F, ay, G, K, L, N, az, O, r, P, aA, aB, Q i
	var R, T, s, aC, aD, aE, aF, t, U, V, aG, aH, aI, w, W, x i
	var aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, X, a1, a2, a3, a4, a5, a6, Y, Z, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, e, bg, bh, bi, bj, bk, bl, bm, bn, aa, bo i
	var bp, bq, br, bs, bt, ab, ac, bu, bv, bw, bx, by, bz, y, bA, ad i
	var bB, bC, bD, bE, bF, bG, bH, z, ae, bI, bJ, bK, bL, bM, bN, bO i
	var bP, af, ag, ah, ai, bQ, bR, bS, n, bT, o, aj, ak, al, bU, bV i
	var A, q, am, C, an, ao, ap, bW, aq, D, bX, bY, bZ, E, ar, b0 i
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, l, as, at i
	var ce, au, av, cf, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq i
	var cr, cs, ct, aw i
	var cu, cv, cw j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a8, bp, bv, bE, bG, bM, bO, b1, ce, cf, cm, cs
	ax = m.G0
	c = ax - 8896
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4))) = l2
	g = c + 688
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+694)), 0, 1))))
	G = i(u(F)>>6) & 15
	if G != 0 {
		goto i
	}
	K = 16384
j:
	L = K & 130560
	N = ay<<16&-131072 | L
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = i(u(F)>>1) & 15
	if O != 0 {
		goto k
	}
	r = N & 16645632
	P = L
l:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))) = h(r)
	aA = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+694)), 0, 1))) = b(aA)
	*I(p.Add(a, u(g))) = P | az&-131072
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	Q = *I(p.Add(a, v(u(l1))+20))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))))
	T = 8
	if 2 < u((R<<(uint(T)%32)|i(u(R)>>(uint(T)%32))+-15)&65535) {
		goto c
	}
	s = 0
	*I(p.Add(a, v(u(c))+668)) = s
	*J(p.Add(a, v(u(c))+660)) = 0
	*I(p.Add(a, v(u(c))+644)) = s
	*B(p.Add(a, v(u(c))+640)) = b(s)
	*J(p.Add(a, v(u(c))+632)) = 4294967808
	*I(p.Add(a, v(u(c))+676)) = l1 + 216
	*I(p.Add(a, v(u(c))+684)) = l1 + 252
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	*I(p.Add(a, v(u(c))+672)) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	*I(p.Add(a, v(u(c))+680)) = aD
	aE = Fn53486(m, l1, c+696)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		f = l0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 84, 4)))
	*I(p.Add(a, v(u(c))+632)) = t
	U = i(*H(p.Add(a, v(u(l0))+24)))
	V = 8
	if (U<<(uint(V)%32)|i(u(U)>>(uint(V)%32)))&65535 != 16 {
		goto m
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	w = (t + (aG<<8 | aH) + 37) & (0 - t)
n:
	W = 0
	x = Fn57674(m, c+672, c+632, l0, w, W, W)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		f = l0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x
	if x == 10 {
		goto o
	}
	if x != 105 {
		goto d
	}
	d = Fn15420(m, c+704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9639(m, d, 1019471, 9)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l1))+20))
	aO = Fn8119(m, aL, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9639(m, aO, 1018752, 10)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(c))+696))
	aT = Fn8119(m, aQ, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9639(m, aT, 1019095, 12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn8123(m, aV, w)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9639(m, aX, 1019191, 13)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+16))
	a1 = Fn9478(m, X)
	a = m.M
	a2 = Fn9639(m, aZ, X, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15195(m, c+336, d+4, c+180)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+336))
	a6 = i(*S(p.Add(a, v(u(c))+347)))
	if a6 < 0 {
		goto p
	}
	Y = c + 336
q:
	*I(p.Add(a, v(u(c))+168)) = Y
	Z = Fn52841(m, c+480, 2, 13674, c+168)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11150336
	a8 = Fn59015(m, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		f = d
		goto b
	}
	ba = i(*S(p.Add(a, v(u(c))+347)))
	if -1 < ba {
		goto r
	}
	bb = *I(p.Add(a, v(u(c))+336))
	bc = *I(p.Add(a, v(u(c))+344))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
r:
	bd = *I(p.Add(a, v(u(c))+672))
	if bd == 0 {
		goto s
	}
	be = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	bf = *I(p.Add(a, k[34]))
	z = bf
	ae = be
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+bI)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < bJ {
		goto u
	}
	bK = *I(p.Add(a, v(u(d))+36))
	bL = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
u:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	bM = Fn8423(m, d+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		f = d
		goto b
	}
	bO = Fn8075(m, d+56)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		f = d
		goto b
	}
d:
	aw = 1
v:
	m.G0 = c + 8896
	return aw
w:
	cp = i(*S(p.Add(a, v(u(c))+347)))
	if -1 < cp {
		goto x
	}
	cq = *I(p.Add(a, v(u(c))+336))
	cr = *I(p.Add(a, v(u(c))+344))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
x:
	*I(p.Add(a, v(u(c))+16)) = 11150416
	cs = Fn59015(m, c+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto e
	}
	goto d
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = i(512) << (uint(G) % 32)
	goto j
k:
	r = N | 131072
	P = i(512) << (uint(O) % 32) & 130048
	goto l
b:
	cl = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = Fn15421(m, f)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
f:
	ce = base.B2i32(base.I32_extend8_s(l) < 0)
	if base.I32_extend8_s(l) < 0 {
		goto y
	}
	au = c + 336
z:
	if base.I32_extend8_s(l) < 0 {
		goto A
	}
	av = l & 255
B:
	cf = Fn9639(m, n, au, av)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto C
	}
	goto w
D:
	cb = *I(p.Add(a, v(u(c))+340))
	cc = *I(p.Add(a, v(u(c))+336))
	cd = i(*B(p.Add(a, v(u(c))+347)))
	l = cd
	as = cb
	at = cc
	goto f
c:
	b7 = base.B2i32(u(Q+51200015) < 399999) | base.B2i32(Q == aB)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 1))) = b(b7)
	*I(p.Add(a, v(u(c))+716)) = g
	*I(p.Add(a, v(u(c))+712)) = l0
	b8 = 1
	*B(p.Add(a, v(u(c))+708)) = b(b8)
	*I(p.Add(a, v(u(c))+704)) = 11152092
	b9 = Fn59031(m, c+704)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aw = b9
	goto v
m:
	aI = *I(p.Add(a, u(g)))
	w = aI & 131071
	goto n
o:
	af = i(*H(p.Add(a, v(u(l0))+24)))
	ag = 8
	if (af<<(uint(ag)%32)|i(u(af)>>(uint(ag)%32)))&65535 != 14 {
		goto c
	}
	ah = 0
	ai = Fn59062(m, 1, l0, ah, ah)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = ai
	if ai == 10 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 11200428
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	bS = i(*B(p.Add(a, v(u(l0))+30)))
	n = Fn15420(m, c+20)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+160)) = 4294980969
	o = 13673
	aj = 0
	ak = *I(p.Add(a, k[35]))
	if ak == aj {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if bU == 0 {
		goto g
	}
	bV = Fn11504(m, al, o)
	a = m.M
	D = bV
h:
	bX = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(c))+4)) = bS<<8 | bR
	*I(p.Add(a, u(c))) = bX
	bY = Fn9423(m, c+704, 8192, D, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		f = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+336)) = 0
	if u(bY+-1) <= 8190 {
		goto E
	}
	E = 0
	l = E
	as = E
	at = E
	goto f
p:
	Y = a5
	goto q
s:
	e = Fn15420(m, c+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn9639(m, e, 1019471, 9)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l1))+20))
	bk = Fn8119(m, bh, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9639(m, bk, 1019191, 13)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+16))
	bo = Fn9478(m, aa)
	a = m.M
	bp = Fn9639(m, bm, aa, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15195(m, c+168, e+4, c+703)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(c))+168))
	bt = i(*S(p.Add(a, v(u(c))+179)))
	if bt < 0 {
		goto F
	}
	ab = c + 168
G:
	*I(p.Add(a, v(u(c))+180)) = ab
	ac = Fn52841(m, c+184, 2, 13675, c+180)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 11150336
	bv = Fn59015(m, ac)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		f = d
		goto b
	}
	bx = i(*S(p.Add(a, v(u(c))+179)))
	if -1 < bx {
		goto H
	}
	by = *I(p.Add(a, v(u(c))+168))
	bz = *I(p.Add(a, v(u(c))+176))
	Fn9018(m, by, bz&2147483647)
	a = m.M
H:
	y = *I(p.Add(a, k[34]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+bA)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 9686584
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if -1 < bB {
		goto I
	}
	bC = *I(p.Add(a, v(u(e))+36))
	bD = *I(p.Add(a, v(u(e))+44))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
I:
	*I(p.Add(a, v(u(e))+4)) = 9686480
	bE = Fn8423(m, e+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		f = d
		goto b
	}
	bG = Fn8075(m, e+56)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		f = d
		goto b
	}
	z = y
	ae = ad
	goto t
F:
	ab = bs
	goto G
g:
	A = aj
	q = -40
J:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[6]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[7]))), 0, 4)))
	if o < C {
		goto K
	}
	if o < am+C {
		goto L
	}
K:
	an = q + 4
	if an != 0 {
		A = am + A
		q = an
		goto J
	}
	D = 0
	goto h
L:
	ao = 0
	ap = A + o - C
	if ap < ao {
		aq = ao
		goto M
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ap*24+i(k[36]))), 0, 4)))
	aq = bW
M:
	D = aq
	goto h
E:
	ar = c + 704
	b0 = Fn9478(m, ar)
	a = m.M
	b1 = Fn7953(m, c+336, ar, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		goto D
	}
	b3 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 347, 1))))
	if -1 < b4 {
		goto N
	}
	b5 = *I(p.Add(a, v(u(c))+336))
	b6 = *I(p.Add(a, v(u(c))+344))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	f = n
	goto b
C:
	ch = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 347, 1))))
	if -1 < ci {
		goto O
	}
	cj = *I(p.Add(a, v(u(c))+336))
	ck = *I(p.Add(a, v(u(c))+344))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	f = n
	goto b
y:
	au = at
	goto z
A:
	av = as
	goto B
e:
	return 0
}
func Fn55344(m *base.Module, l0 int32) int32 {
	a := m.M
	var aK, b, aL, s, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aa, ab i
	var aW, ac, aX, ad, aY, aZ, k, ae, af, ag, a0, a1, a2, a3, a4, a5 i
	var a6, t, w, x, a7, a8, a9, y, ah, z, ba, bb, bc, d, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, A, bm, bn, bo, bp, bq, l, br, bs i
	var bt, bu, ai, aj, bv, ak, C, al, bw, bx, by, bz, am, bA, bB, e i
	var f, g, an, D, ao, ap, E, aq, ar, bC, bD, F, G, c, as, at i
	var au, av, n, bE, K, bF, L, aw, bG, ax, ay, o, bH, bI, N, O i
	var bJ, bK, P, az, bL, aA, aB, q, aC, bM, bN, Q, aD, aE, bO, bP i
	var bQ, bR, R, aF, S, bS, T, bT, bU, bV, bW, bX, bY, V, W, bZ i
	var aG, X, Y, aH, b0, b1, b2, b3, b4, b5, aI, Z, aJ i
	var b6, r, b7, b8, b9, ca, cb, cc, cd, ce, cf j
	_, _, _, _ = a8, bb, bT, bZ
	aK = m.G0
	b = aK - 144
	m.G0 = b
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	if s&2048 == 0 {
		goto m
	}
	Fn58989(m, 1465167, 509275, 1842)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = *I(p.Add(a, v(u(b))+28))
	if aJ == 0 {
		goto n
	}
	Fn9058(m, aJ)
	a = m.M
n:
	m.G0 = b + 144
	return Z
o:
	Fn55332(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+28))
	W = *I(p.Add(a, v(u(l0))+24))
	bZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32((V-W)>>2)))
	aG = 10
	if V == W {
		Z = aG
		goto e
	}
	X = W
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if aH == 0 {
		goto q
	}
	b0 = Fn55184(m, aH)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	Fn9058(m, b0)
	a = m.M
	*I(p.Add(a, v(u(Y))+4)) = 0
q:
	b2 = *I(p.Add(a, v(u(l0))+12))
	b3 = *I(p.Add(a, u(Y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = b3
	*I(p.Add(a, v(u(b))+64)) = l0
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 16, 4)))
	Fn55393(m, b4, b+64)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	aI = X + 4
	if aI != V {
		X = aI
		goto p
	}
	Z = aG
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = *I(p.Add(a, v(u(l0))+8))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 48, 8)))
	if b6 != 0 {
		goto r
	}
	Fn58989(m, 1084162, 509275, 1843)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
r:
	if s&4096 == 0 {
		goto s
	}
	Fn58989(m, 1465222, 509275, 1844)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
s:
	aR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aR != 1 {
		goto t
	}
	Fn58989(m, 427958, 509275, 1845)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
t:
	if s&512 == 0 {
		goto u
	}
	Fn58989(m, 1411742, 509275, 1846)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
u:
	aU = base.AtomicLoad32_8u(m, l0, i(4))
	if aU == 2 {
		goto v
	}
	Fn58989(m, 770399, 509275, 1847)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
v:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if aa != ab {
		goto w
	}
	Fn58989(m, 1464277, 509275, 1849)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
w:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = ac
	*J(p.Add(a, v(u(b))+28)) = 0
	*I(p.Add(a, v(u(b))+24)) = ac
	aX = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+12)) = aX
	ad = *I(p.Add(a, v(u(l0))+8))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 64, 4)))
	*I(p.Add(a, v(u(b))+16)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 72, 4)))
	*I(p.Add(a, v(u(b))+20)) = aZ
	k = aa
x:
	if k != ab {
		goto y
	}
	ae = *I(p.Add(a, v(u(b))+28))
	af = *I(p.Add(a, v(u(b))+32))
	if ae == af {
		goto g
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = r
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = ag
	*J(p.Add(a, v(u(b))+68)) = 42949672960
	*I(p.Add(a, v(u(b))+64)) = 11160628
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = r
	*I(p.Add(a, v(u(b))+76)) = l0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(b))+100)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = a1
	a2 = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, v(u(l0))+28))
	a4 = *I(p.Add(a, v(u(l0))+24))
	Fn55157(m, b+56, a2, (a3-a4)>>2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(b))+60))
	t = ae
	w = ag
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
	if a7 != 1 {
		y = w
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = 0
	b7 = *J(p.Add(a, v(u(x))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = b7
	a8 = Fn55311(m, b+64, x+16, a6, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = w + 1
A:
	ah = t + 4
	if ah != af {
		t = ah
		w = y
		goto z
	}
	if y == 0 {
		goto B
	}
	z = Fn55317(m, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if z == 10 {
		goto C
	}
	if z != 1502 {
		T = z
		goto h
	}
B:
	bb = Fn55308(m, b+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	if bV == 0 {
		goto o
	}
	Fn58989(m, 1085164, 509275, 1901)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
h:
	bT = Fn55308(m, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if T != 10 {
		Z = T
		goto e
	}
	goto g
C:
	A = 0
	*I(p.Add(a, v(u(b))+52)) = A
	*I(p.Add(a, v(u(b))+48)) = A
	bm = *I(p.Add(a, v(u(l0))+16))
	bn = *I(p.Add(a, v(u(l0))+64))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 32, 4)))
	bp = Fn55255(m, b+128, bm, b+12, base.B2i32(bo&64 == A))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+16))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if br&64 == 0 {
		goto D
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	aj = i(u(bs) >> 13)
E:
	*I(p.Add(a, v(u(b))+44)) = 1734
	*I(p.Add(a, v(u(b))+40)) = 509275
	ca = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = ca
	Fn55168(m, b+48, 2048, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = aj & 1023
	C = 0
F:
	al = Fn55320(m, b+64, b+52)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if al != 10 {
		R = al
		goto i
	}
	if C == 0 {
		goto j
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	by = *I(p.Add(a, v(u(b))+52))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	am = Fn55258(m, bp, bx, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	if am <= 0 {
		goto G
	}
	S = 39
k:
	Fn54065(m, b+48, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = S
	goto h
y:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = d
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	if b8 == 0 {
		goto H
	}
	Fn58989(m, 1085322, 509275, 1856)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
H:
	b9 = j(*U(p.Add(a, v(u(d))+8)))
	*J(p.Add(a, v(u(d))+32)) = b9
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if 1 < u(be) {
		goto f
	}
	bf = *I(p.Add(a, v(u(l0))+16))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 33, 1))))
	if bg&8 == 0 {
		goto I
	}
	Fn58989(m, 1465167, 339088, 121)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto J
	}
	goto b
f:
	k = k + 4
	goto x
I:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 32, 1))))
	if bk&128 == 0 {
		goto f
	}
	Fn55331(m, b+28, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto f
J:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 47, 1))))
	if bu&4 != 0 {
		goto K
	}
	ai = 10
L:
	aj = i(u(bt) >> (uint(ai) % 32))
	goto E
K:
	ai = 20
	goto L
i:
	if R == 1502 {
		goto M
	}
	aF = R
N:
	S = aF
	goto k
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn55300(m, b+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(b))+52))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))))
	g = i(*H(p.Add(a, v(u(e))+2)))
	an = (f + g) * 20
	D = an + 28
	ao = (an + 35) & 8388600
	ap = *I(p.Add(a, v(u(b))+48))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	cb = j(*U(p.Add(a, v(u(E))+28)))
	if v(base.I64_extend_i32_u(ao)+base.I64_extend_i32_u(aq)) <= v(cb) {
		F = E
		G = aq
		goto O
	}
	ar = Fn59052(m, ap, D)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	F = ar
	G = bD
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = G + ao
	c = F + G
	if D == 0 {
		goto P
	}
	base.MemoryFill(m, c, i(0), D)
P:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(f)
	*H(p.Add(a, v(u(c))+2)) = h(g)
	as = 0
	*H(p.Add(a, u(c))) = h(as)
	at = c + 28
	*I(p.Add(a, v(u(c))+8)) = at
	*H(p.Add(a, v(u(c))+4)) = h(g)
	au = g * 20
	if f != 0 {
		goto Q
	}
	av = as
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = av
	if g == 0 {
		goto S
	}
	n = 0
T:
	bE = *I(p.Add(a, v(u(c))+8))
	K = bE + n
	bF = *I(p.Add(a, v(u(e))+8))
	L = bF + n
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = cc
	aw = 16
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(L+aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+aw)), 0, 4))) = bG
	ax = 8
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(L+ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K+ax)), 0, 8))) = cd
	ay = n + 20
	if au != ay {
		n = ay
		goto T
	}
S:
	if f == 0 {
		goto U
	}
	o = 0
V:
	bH = *I(p.Add(a, v(u(c))+8))
	bI = i(*H(p.Add(a, v(u(c))+2)))
	N = 20
	O = bH + bI*N + o
	bJ = *I(p.Add(a, v(u(e))+8))
	bK = i(*H(p.Add(a, v(u(e))+2)))
	P = bJ + bK*N + o
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = ce
	az = 16
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(P+az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+az)), 0, 4))) = bL
	aA = 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(P+aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+aA)), 0, 8))) = cf
	aB = o + N
	if f*20 != aB {
		o = aB
		goto V
	}
U:
	*H(p.Add(a, v(u(c))+4)) = h(ak)
	q = 0
W:
	if u(q) < u(ak) {
		goto X
	}
	aC = Fn55323(m, b+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if aC == 10 {
		C = c
		goto F
	}
	R = aC
	goto i
G:
	if am != 0 {
		goto j
	}
	S = 19
	goto k
Q:
	av = at + au
	goto R
X:
	bN = *I(p.Add(a, v(u(c))+8))
	Q = bN + q*20
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if aD == -1 {
		goto l
	}
	aE = *I(p.Add(a, u(Q)))
	if aE == 0 {
		goto l
	}
	bO = *I(p.Add(a, v(u(b))+48))
	bP = Fn59051(m, bO, aE, aD)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	*I(p.Add(a, u(Q))) = bP
l:
	q = q + 1
	goto W
M:
	aF = 10
	goto N
d:
	return 0
}
func Fn56502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, a7, f, a8, a9, ba, bb, D, bc, g, bd, O, P, q, be, bf i
	var bg, bh, bi, bj, bk, bl, ae, Q, R, S, bm, af, bn, bo, bp, bq i
	var br, bs, bt, ag, c, ah, e, bu, ai, T, bv, bw, bx, V, aj, d i
	var by, bz, bA, bB, ak, bC, bD, bE, bF, al, bG, bH, bI, bJ, am, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, an, bT, bU, bV, bW, ao, bX, bY i
	var bZ, b0, ap, b1, b2, b3, b4, b5, aq, b6, b7, b8, b9, ar, ca, cb i
	var cc, cd, as, ce, cf, cg, ch, t, at, au, av, ci, cj, ck, cl, cm i
	var cn, co, cp, w, aw, ax, ay, cq, cr, cs, ct, cu, cv, cw, cx, cy i
	var cz, cA, cB, E, cC, az, aA, cD, W, aB, x, cE, aC, aD, aE, cF i
	var X, aF, y, cG, aG, aH, z, aI, cH, cI, cJ, aJ, aK, cK, cL, cM i
	var cN, cO, F, Y, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, G, cZ i
	var c0, c1, c2, c3, c4, aL, c5, c6, c7, c8, aM, c9, da, db, dc, aN i
	var dd, aO, de, df, dg, dh, di, dj, dk, r, l, s, aP, dl, K, dm i
	var aQ, aR, A, C, dn, Z, do, aS, n, dp, dq, aT, dr, ds, dt, du i
	var dv, dw, dx, dy, dz, dA, aU, dB, dC, aV, dD, dE, dF, dG, dH, dI i
	var aW, dJ, aa, aX, dK, dL, L, ab, aY, o, dM, aZ, dN, h, dO, a0 i
	var dP, dQ, dR, a1, a2, dS, ac, a3, dT, dU, a4, dV, dW, N i
	var dX, a5, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb j
	var ec, ed, ee, a6, ef j
	_, _, _, _ = bk, bs, c3, dk
	ad = 0
	a7 = m.G0
	f = a7 - 704
	m.G0 = f
	a8 = Fn15245(m, l0, 256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		N = ad
		goto d
	}
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if bb == ba {
		N = ad
		goto d
	}
	D = 0
q:
	bc = *I(p.Add(a, k[37]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 5057
	*I(p.Add(a, v(u(f))+16)) = 507062
	dX = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+8)) = dX
	g = bc + D*9120
	Fn52839(m, g+32, f+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(9016), 4)))))
	P = O << 6
	q = Fn52206(m, P, 16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if q != 0 {
		goto r
	}
	bf = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), u(bf))
	bg = base.AtomicLoad32_8u(m, g, i(60))
	if bg != 1 {
		goto f
	}
	bh = 0
	base.AtomicStore32_8(m, g, i(60), bh)
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	Fn57688(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = bl + 1
f:
	N = 1
d:
	m.G0 = f + 704
	return N
a:
	return 0
b:
	Fn9058(m, q)
	a = m.M
	goto f
s:
	Fn12960(m, 444521)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if P == 0 {
		goto t
	}
	base.MemoryFill(m, q, i(0), P)
t:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 9012, 4)))
	if ae == 0 {
		goto u
	}
	Q = ae
	R = 0
	S = q
v:
	Fn56537(m, Q, D, R, S)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 4)))
	if af != 0 {
		Q = af
		R = R + 1
		S = S + 64
		goto v
	}
u:
	bn = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), u(bn))
	bo = base.AtomicLoad32_8u(m, g, i(60))
	if bo != 1 {
		goto w
	}
	bp = 0
	base.AtomicStore32_8(m, g, i(60), bp)
	bq = *I(p.Add(a, v(u(g))+36))
	Fn57688(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = bt + 1
w:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ah = 0
	e = Fn59055(m, ah, 100, ah)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	ai = e + 16
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a5
	T = e + 24
	bv = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = bv
	*I(p.Add(a, u(ai))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4)))))
	bx = bw + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), u(bx))
x:
	if O == 0 {
		goto g
	}
	V = 0
y:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = q + V<<6
	dY = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 58, 1))))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 32, 4)))
	bA = m.T0[bz].(func(*base.Module, i, j, i) i)(m, aj, dY, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	dZ = j(*U(p.Add(a, u(d))))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 32, 4)))
	bE = m.T0[bD].(func(*base.Module, i, j, i) i)(m, ak, dZ, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d0 = j(*U(p.Add(a, v(u(d))+4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 32, 4)))
	bI = m.T0[bH].(func(*base.Module, i, j, i) i)(m, al, d0, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d1 = j(*U(p.Add(a, v(u(d))+8)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 32, 4)))
	bM = m.T0[bL].(func(*base.Module, i, j, i) i)(m, am, d1, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP<<3)), 11172688, 4)))
	bR = Fn56519(m, bO, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d2 = j(*H(p.Add(a, v(u(d))+56)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 4)))
	bV = m.T0[bU].(func(*base.Module, i, j, i) i)(m, an, d2&3, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d3 = j(*U(p.Add(a, v(u(d))+44)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 32, 4)))
	bZ = m.T0[bY].(func(*base.Module, i, j, i) i)(m, ao, d3, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b1 = i(*B(p.Add(a, v(u(d))+56)))
	if b1&16 == 0 {
		goto z
	}
	b2 = Fn56519(m, ap, 801962)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto h
	}
	goto b
g:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if a2 == 0 {
		goto A
	}
	ac = a2
B:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	Fn59057(m, e, ac)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if a3 != 0 {
		ac = a3
		goto B
	}
A:
	Fn9058(m, q)
	a = m.M
	dU = 0
	a4 = D + 1
	dV = *I(p.Add(a, k[38]))
	if u(a4) < u(dV) {
		D = a4
		goto q
	}
	N = dU
	goto d
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	d4 = *J(p.Add(a, v(u(d))+16))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 32, 4)))
	b8 = m.T0[b7].(func(*base.Module, i, j, i) i)(m, aq, d4, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	d5 = *J(p.Add(a, v(u(d))+24))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 32, 4)))
	cc = m.T0[cb].(func(*base.Module, i, j, i) i)(m, ar, d5, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d6 = j(*U(p.Add(a, v(u(d))+40)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 32, 4)))
	cg = m.T0[cf].(func(*base.Module, i, j, i) i)(m, as, d6, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if au == at {
		goto C
	}
	av = au + at
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	ck = ci | cj
	*B(p.Add(a, u(av))) = b(ck)
D:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if ax == aw {
		goto E
	}
	ay = ax + aw
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	cs = cq | cr
	*B(p.Add(a, u(ay))) = b(cs)
F:
	cy = i(*B(p.Add(a, v(u(d))+60)))
	if cy != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = 4983
	*I(p.Add(a, v(u(f))+24)) = 507062
	d7 = *J(p.Add(a, v(u(d))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = d7
	cz = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(f))+32)) = cz
	d8 = *J(p.Add(a, v(u(f))+24))
	*J(p.Add(a, u(f))) = d8
	cA = *I(p.Add(a, k[31]))
	Fn52839(m, cA, f)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	E = f + 32
	cC = 0
	az = *I(p.Add(a, k[31]))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 88, 4)))
	if aA == cC {
		goto G
	}
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	cD = *I(p.Add(a, u(E)))
	W = aA
H:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 100, 4)))
	if aB == 0 {
		goto I
	}
	x = aB
J:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if cE != cD {
		goto K
	}
	ea = *J(p.Add(a, u(x)))
	if ea == d9 {
		z = x
		goto j
	}
K:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 348, 4)))
	if aC != 0 {
		x = aC
		goto J
	}
I:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	if aD != 0 {
		W = aD
		goto H
	}
G:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 100, 4)))
	if aE == 0 {
		goto L
	}
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	cF = *I(p.Add(a, u(E)))
	X = aE
M:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 100, 4)))
	if aF == 0 {
		goto N
	}
	y = aF
O:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if cG != cF {
		goto P
	}
	ec = *J(p.Add(a, u(y)))
	if ec == eb {
		z = y
		goto j
	}
P:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 348, 4)))
	if aG != 0 {
		y = aG
		goto O
	}
N:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	if aH != 0 {
		X = aH
		goto M
	}
L:
	z = 0
j:
	if z == 0 {
		goto Q
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	cH = Fn9478(m, aI)
	a = m.M
	cI = Fn52823(m, f+48, 655, aI, cH, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+44))
	aK = f + 48
	cK = *I(p.Add(a, k[39]))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 24, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i, i, i) i)(m, aJ, aK, cI-aK, cK)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+44))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if Y == 0 {
		goto R
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	cR = cP & (cQ ^ -1)
	*B(p.Add(a, u(Y))) = b(cR)
k:
	cU = *I(p.Add(a, v(u(c))+48))
	cV = *I(p.Add(a, v(u(z))+12))
	cW = Fn56526(m, cU, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto b
	}
Q:
	cY = 0
	G = *I(p.Add(a, k[31]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), u(cY))
	cZ = base.AtomicLoad32_8u(m, G, i(28))
	if cZ != 1 {
		goto i
	}
	c0 = 0
	base.AtomicStore32_8(m, G, i(28), c0)
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	Fn57688(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	c4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = c4 + 1
i:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ed = j(*U(p.Add(a, v(u(d))+52)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 32, 4)))
	c7 = m.T0[c6].(func(*base.Module, i, j, i) i)(m, aL, ed&16383, 1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	ee = j(*U(p.Add(a, v(u(d))+52)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 32, 4)))
	db = m.T0[da].(func(*base.Module, i, j, i) i)(m, aM, j(v(ee)>>14)&65535, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	dd = i(*H(p.Add(a, v(u(d))+56)))
	aO = i(u(dd)>>6) & 7
	if aO != 0 {
		goto S
	}
	a6 = 0
T:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 32, 4)))
	dg = m.T0[df].(func(*base.Module, i, j, i) i)(m, aN, a6, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto b
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	dj = i(*B(p.Add(a, v(u(d))+59)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))) = b(dj)
	dk = 18410636
	r = 0
	l = *I(p.Add(a, base.MemoryEA(m, 18410636, 4, 4)))
	if l == r {
		n = r
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 1))))
	aP = base.I32_popcnt(l)
	if 1 < u(aP) {
		goto U
	}
	K = (l + -1) & s
l:
	dm = *I(p.Add(a, k[40]))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(dm+K<<2)), 0, 4)))
	if aQ == 0 {
		n = r
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if aR == 0 {
		n = r
		goto c
	}
	A = aR
V:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C == s {
		goto W
	}
	if 1 < u(aP) {
		goto X
	}
	Z = C & (l + -1)
m:
	if Z != K {
		n = r
		goto c
	}
Y:
	aS = *I(p.Add(a, u(A)))
	if aS != 0 {
		A = aS
		goto V
	}
	n = r
c:
	if n == 0 {
		goto s
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if dq != 0 {
		goto Z
	}
	aT = 0
aa:
	dr = Fn56519(m, di, aT)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	du = i(*B(p.Add(a, v(u(d))+56)))
	dv = Fn56538(m, i(u(du)>>2)&3)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn56519(m, dt, dv)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto b
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	dA = i(*H(p.Add(a, v(u(d))+56)))
	if dA&32 != 0 {
		goto ab
	}
	aU = 838778
ac:
	dB = Fn56519(m, dz, aU)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	ef = j(*U(p.Add(a, v(u(d))+48)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 32, 4)))
	dF = m.T0[dE].(func(*base.Module, i, j, i) i)(m, aV, ef, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		goto b
	}
	dH = Fn26892(m, l0, ag)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto ad
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	aa = aW
ae:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn59057(m, e, aa)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if aX != 0 {
		aa = aX
		goto ae
	}
	goto b
z:
	b4 = Fn56519(m, ap, 838778)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto b
	}
	goto h
C:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if cl != 1 {
		goto af
	}
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))) = b(cm)
	cn = m.G1
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+384)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4))) = cp
af:
	goto D
E:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if ct != 1 {
		goto ag
	}
	cu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(cu)
	cv = m.G1
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+384)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = cx
ag:
	goto F
R:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 1))))
	if cS != 1 {
		goto k
	}
	cT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 17, 1))) = b(cT)
	goto k
S:
	a6 = base.I64_extend_i32_u(i(512) << (uint(aO) % 32))
	goto T
U:
	if u(s) < u(l) {
		K = s
		goto l
	}
	dl = base.I32_rem_u_s(s, l&255)
	K = dl
	goto l
W:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))))
	if do != s {
		goto Y
	}
	n = A
	goto c
X:
	if u(C) < u(l) {
		Z = C
		goto m
	}
	dn = base.I32_rem_u_s(C, l)
	Z = dn
	goto m
Z:
	aT = dp
	goto aa
ab:
	aU = 801962
	goto ac
ad:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	L = e + dL
	ab = 0
	aY = *I(p.Add(a, v(u(e))+20))
	if aY == ab {
		h = ab
		goto n
	}
	o = aY
ah:
	if u(L) < u(o) {
		goto o
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(o+dM) < u(L) {
		goto o
	}
	h = o
n:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if L == h+dO {
		goto e
	}
	a0 = L - h
	*I(p.Add(a, v(u(h))+40)) = a0
	if e == h {
		goto e
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if a0 != dP {
		goto e
	}
	Fn59057(m, e, h)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
e:
	Fn59059(m, e)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	a1 = V + 1
	if a1 != O {
		V = a1
		goto y
	}
	goto g
p:
	h = ab
	goto n
o:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, e, o)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aZ != 0 {
		o = aZ
		goto ah
	}
	goto p
	goto p
}
func Fn57936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, o, bd, be, bf, aj, bg, bh, bi, bj, bk, q, bl, bm, ak, bn i
	var bo, bp, bq, al, br, am, an, bs, Q, bt, r, bu, bv, bw, bx, ao i
	var by, ap, aq, R, d, ar, s, as, at, au, av, aw, ax, S, ay, az i
	var T, U, aA, f, e, bz, bA, bB, bC, bD, V, bE, aB, bF, bG, aC i
	var aD, bH, bI, bJ, bK, bL, W, bM, aE, bN, bO, bP, bQ, c, t, bR i
	var bS, bT, bU, w, aF, bV, aG, aH, x, y, X, Y, Z, k, aa, g i
	var bW, bX, bY, ab, bZ, b0, b1, b2, z, A, aI, aJ, aK, C, D, b3 i
	var b4, ac, aL, aM, aN, b5, aO, ad, aP, b6, aQ, aR, b7, aS, E, F i
	var aT, aU, b8, b9, ca, cb, cc, G, J, aV, cd, aW, ce, aX, cf, K i
	var aY, ae, af, l, ag, cg, L, N, aZ, a0, a1, a2, O, P, ch, ci i
	var ah, a3, a4, a5, cj, a6, a7, ai, ck, a8, a9, cl, ba, bb, n, cm i
	_ = bi
	bc = m.G0
	o = bc - 16
	m.G0 = o
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 48, 1))))
	if be&1 == 0 {
		goto o
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	aj = bf & 7
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	bh = i(*H(p.Add(a, v(u(l2))+2)))
	bi = Fn57935(m, l1, aj, bg, bh, o+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = l0 + bk
	bl = *I(p.Add(a, v(u(l2))+8))
	bm = i(*H(p.Add(a, v(u(l2))+2)))
	ak = 0
	bn = *I(p.Add(a, v(u(l1))+20))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 128, 1))))
	bp = Fn57937(m, q, l1, bl, bm, ak, aj, ak, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = q + -3
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = 248
	an = i(*B(p.Add(a, u(l2))))
	bs = br&am | an&7
	*B(p.Add(a, u(al))) = b(bs)
	Q = q + -5
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	r = bt&15 | an&am
	*B(p.Add(a, u(Q))) = b(r)
	switch bp {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	R = r & 63
e:
	*B(p.Add(a, u(Q))) = b(R)
	n = q
b:
	m.G0 = o + 16
	return n
f:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 0 {
		n = c
		goto b
	}
	K = 0
	aY = c + -6
	ae = K
	af = K
	l = K
	ag = -2
r:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	L = cg + af
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 4)))
	if N != -1 {
		goto s
	}
	aZ = 16
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(L+aZ)), 0, 4)))
	a1 = a0 & 255
	if u(aZ) < u(a1) {
		goto f
	}
	a2 = i(1) << (uint(a1) % 32)
	if a2&42828 == 0 {
		goto t
	}
	O = i(u(a0)>>8) & 65535
u:
	if O == 0 {
		goto v
	}
	base.MemoryFill(m, c+l, i(0), O)
v:
	P = O + l
	if f != 0 {
		goto w
	}
	a4 = P
	a5 = P | 128
x:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	if cj&64 != 0 {
		goto y
	}
	a6 = -7
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+(a6+ae))), 0, 1))) = b(a5)
	ba = a4
A:
	bb = ae + -1
	if K-d != bb {
		ae = bb
		af = af + 20
		l = ba
		ag = ag + -2
		goto r
	}
	n = c
	goto b
c:
	if G == 0 {
		n = c
		goto b
	}
	aV = c + -4
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	aW = 8
	ce = i(*B(p.Add(a, u(t))))
	aX = (cd<<(uint(aW)%32)|ce)&63489 | (d-J)<<1
	*B(p.Add(a, u(t))) = b(aX)
	cf = i(u(aX) >> (uint(aW) % 32))
	*B(p.Add(a, u(aV))) = b(cf)
	n = c
	goto b
h:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 1466146, 518078, 1086)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1466078, 518078, 1085)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1466078, 518078, 1081)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
	if d != 0 {
		goto C
	}
	f = 0
D:
	e = i(j(l0) + j(d<<(uint(f)%32)))
	bz = i(*B(p.Add(a, u(l2))))
	if bz&3 != 0 {
		goto d
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bA&64 == 0 {
		goto d
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bB&6 == 0 {
		goto d
	}
	bC = *I(p.Add(a, v(u(l1))+40))
	if u(d) < u(i(u(bC)>>10)&1023) {
		goto d
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	V = 8
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	aB = (bD<<(uint(V)%32)|bE)&63489 | d<<1
	bF = aB<<(uint(V)%32) | i(u(aB&65280)>>(uint(V)%32))
	*H(p.Add(a, v(u(e))+3)) = h(bF)
	bG = i(*B(p.Add(a, v(u(e))+1)))
	aC = bG & 15
	aD = i(*B(p.Add(a, u(l2))))
	bH = aC | aD&240
	*B(p.Add(a, v(u(e))+1)) = b(bH)
	bI = *I(p.Add(a, v(u(l1))+20))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 128, 4)))
	bK = aC | aD&176 | 64
	*B(p.Add(a, v(u(e))+1)) = b(bK)
	*B(p.Add(a, u(e))) = b(bJ)
	c = e + 7
E:
	t = c + -3
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	bS = bR&254 | (f ^ 1)
	*B(p.Add(a, u(t))) = b(bS)
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT&64 == 0 {
		goto g
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bU&6 == 0 {
		goto g
	}
	w = 0
	aF = base.B2i32(d != w)
	if d == w {
		G = aF
		J = w
		goto c
	}
	bV = *I(p.Add(a, v(u(l1))+40))
	aG = i(u(bV)>>20) & 1023
	if aG == 0 {
		G = aF
		J = w
		goto c
	}
	aH = c + -6
	x = 0
	y = 1
	X = x
	Y = x
	Z = c + -1
	k = x
	aa = c
	g = x
F:
	bW = i(*B(p.Add(a, v(u(l1))+47)))
	if bW&4 != 0 {
		goto G
	}
	ab = y + -1
H:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+ab*12)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 21, 1))))
	if 253 < u((b1+-1)&255) {
		goto I
	}
	E = X
	F = k + 1
	aT = g
J:
	aU = base.B2i32(u(E) < u(d))
	if u(aG) <= u(y) {
		G = aU
		J = F
		goto c
	}
	if u(E) < u(d) {
		y = y + 1
		X = E
		Y = Y + 2
		Z = Z + -2
		k = F
		aa = aa + -1
		g = aT
		goto F
	}
	G = aU
	J = F
	goto c
a:
	return 0
q:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bw&64 == 0 {
		goto j
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bx&6 == 0 {
		goto j
	}
	ao = *I(p.Add(a, v(u(l1))+20))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 1))))
	if by != 0 {
		goto K
	}
	ap = *I(p.Add(a, v(u(ao))+52))
	aq = 1023
	if u(i(u(ap)>>10)&aq) <= u(i(u(ap)>>20)&aq) {
		goto B
	}
K:
	R = r&63 | -128
	goto e
p:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bu&64 == 0 {
		goto k
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if bv&6 == 0 {
		goto k
	}
	R = r&63 | 64
	goto e
C:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	s = ar + 16
	as = 0
	at = d
L:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 4)))
	if au != -1 {
		S = au
		goto l
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = av & 255
	if 16 < u(aw) {
		goto i
	}
	ax = i(1) << (uint(aw) % 32)
	if ax&42828 == 0 {
		goto M
	}
	S = i(u(av)>>8) & 65535
l:
	ay = S + as
	az = at + -1
	if az != 0 {
		s = s + 20
		as = ay
		at = az
		goto L
	}
	T = ar + 4
	U = d + -1
N:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aA != 0 {
		goto O
	}
	if U != 0 {
		T = T + 20
		U = U + -1
		goto N
	}
O:
	f = base.B2i32(127 < u(ay)) | aA
	goto D
M:
	if ax&88114 == 0 {
		goto i
	}
	S = 0
	goto l
d:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	W = 8
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	aE = (bL<<(uint(W)%32)|bM)&63489 | d<<1
	bN = aE<<(uint(W)%32) | i(u(aE&65280)>>(uint(W)%32))
	*H(p.Add(a, v(u(e))+2)) = h(bN)
	bO = i(*B(p.Add(a, u(l2))))
	bP = i(*B(p.Add(a, u(e))))
	bQ = bO&176 | bP&15
	*B(p.Add(a, u(e))) = b(bQ)
	c = e + 6
	goto E
G:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(bX+Y)), 0, 2))))
	ab = bY
	goto H
I:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = b2 + ab*20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if A != -1 {
		goto P
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	aJ = aI & 255
	if 16 < u(aJ) {
		goto h
	}
	aK = i(1) << (uint(aJ) % 32)
	if aK&42828 == 0 {
		goto Q
	}
	C = i(u(aI)>>8) & 65535
R:
	if C == 0 {
		goto S
	}
	base.MemoryFill(m, c+g, i(0), C)
S:
	D = C + g
	if f != 0 {
		goto T
	}
	aM = D | 128
	aN = D
U:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if b5&64 != 0 {
		goto V
	}
	aO = -7
W:
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+(aO+k))), 0, 1))) = b(aM)
	aS = aN
X:
	E = X + 1
	F = k
	aT = aS
	goto J
m:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if b6&64 != 0 {
		goto Y
	}
	aQ = -6
Z:
	aR = 8
	b7 = ad<<(uint(aR)%32) | i(u(ad&65280)>>(uint(aR)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(Z+(aQ+k<<1)+-1)), 0, 2))) = h(b7)
	aS = aP
	goto X
T:
	ad = D | 32768
	aP = D
	goto m
P:
	if A == 0 {
		goto aa
	}
	b3 = *I(p.Add(a, u(z)))
	base.MemoryCopy(m, c+g, b3, A)
aa:
	b4 = i(*B(p.Add(a, v(u(z))+4)))
	ac = A + g
	aL = b4<<14 | ac
	if f != 0 {
		ad = aL
		aP = ac
		goto m
	}
	aM = aL
	aN = ac
	goto U
Q:
	if aK&88114 == 0 {
		goto h
	}
	C = 0
	goto R
V:
	aO = -8
	goto W
Y:
	aQ = -7
	goto Z
n:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	if ck&64 != 0 {
		goto ab
	}
	a8 = -6
ac:
	a9 = 8
	cl = ai<<(uint(a9)%32) | i(u(ai&65280)>>(uint(a9)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+(a8+ag))), 0, 2))) = h(cl)
	ba = a7
	goto A
w:
	a7 = P
	ai = P | 32768
	goto n
s:
	if N == 0 {
		goto ad
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	base.MemoryCopy(m, c+l, ch, N)
ad:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+4)), 0, 1))))
	ah = N + l
	a3 = ci<<14 | ah
	if f != 0 {
		a7 = ah
		ai = a3
		goto n
	}
	a4 = ah
	a5 = a3
	goto x
t:
	if a2&88114 == 0 {
		goto f
	}
	O = 0
	goto u
y:
	a6 = -8
	goto z
ab:
	a8 = -7
	goto ac
}
func Fn58470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aR, c, w, x, aS, aT, aU, s, aV, t, aW, r, aX, aY, y i
	var z, A, Q, R, aZ, a0, a1, a2, a3, d, a4, a5, E, T, U, V i
	var W, X, Y, a6, a7, a8, a9, ba, Z, bb, bc, bd, be, bf, bg, bh i
	var aa, n, ab, ac, ad, bi, bj, bk, bl, bm, e, bn, bo, F, ae, af i
	var ag, ah, ai, aj, bp, bq, br, bs, bt, ak, bu, bv, bw, bx, by, bz i
	var G, al, C, bA, D, am, K, an, L, ao, bB, bC, bD, ap, bE, bF i
	var bG, f, bH, bI, N, aq, ar, as, at, au, av, bJ, bK, bL, bM, bN i
	var aw, bO, bP, bQ, bR, bS, bT, bU, ax, o, ay, az, aA, bV, bW, bX i
	var bY, bZ, aB, aC, b0, g, b1, b2, O, aD, aE, aF, aG, aH, aI, b3 i
	var b4, b5, b6, b7, aJ, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci i
	var cj, ck, cl, cm, cn, co, cp, cq, P i
	var l, aK, aL, aM, aN, aO, aP, aQ, cr, cs, ct, cu j
	q = 0
	aR = m.G0
	c = aR - 128
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 2))) = h(q)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 2))) = h(q)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 2))) = h(q)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(q)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*B(p.Add(a, v(u(c))+91)) = b(w)
	x = *I(p.Add(a, v(u(l0))+32))
	aS = i(u(x) >> 16)
	*B(p.Add(a, v(u(c))+87)) = b(aS)
	aT = i(u(x) >> 6)
	*B(p.Add(a, v(u(c))+83)) = b(aT)
	aU = i(u(w) >> 13)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))) = b(aU)
	s = 3
	aV = i(u(x)>>14) & s
	*B(p.Add(a, v(u(c))+82)) = b(aV)
	t = 24
	aW = i(u(x)>>(uint(t)%32)) & 15
	*B(p.Add(a, v(u(c))+86)) = b(aW)
	r = 8
	aX = i(u(w)>>(uint(r)%32)) & s
	*B(p.Add(a, v(u(c))+90)) = b(aX)
	aY = i(u(w)>>21) & s
	*B(p.Add(a, v(u(c))+94)) = b(aY)
	y = *I(p.Add(a, v(u(l0))+24))
	z = 65280
	*I(p.Add(a, v(u(c))+72)) = y<<(uint(t)%32) | y&z<<(uint(r)%32) | (i(u(y)>>(uint(r)%32))&z | i(u(y)>>(uint(t)%32)))
	A = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+76)) = A<<(uint(t)%32) | A&z<<(uint(r)%32) | (i(u(A)>>(uint(r)%32))&z | i(u(A)>>(uint(t)%32)))
	l = *J(p.Add(a, u(l0)))
	aK = 56
	aL = 65280
	aM = 40
	aN = 16711680
	aO = 24
	aP = 4278190080
	aQ = 8
	*J(p.Add(a, v(u(c))+64)) = l<<(uint(aK)%64) | l&aL<<(uint(aM)%64) | (l&aN<<(uint(aO)%64) | l&aP<<(uint(aQ)%64)) | (j(v(l)>>(uint(aQ)%64))&aP | j(v(l)>>(uint(aO)%64))&aN | (j(v(l)>>(uint(aM)%64))&aL | j(v(l)>>(uint(aK)%64))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 2))) = h(q)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 2))) = h(q)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*B(p.Add(a, v(u(c))+99)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+40))
	aZ = i(u(R) >> 10)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))) = b(aZ)
	a0 = i(u(Q)>>(uint(r)%32)) & s
	*B(p.Add(a, v(u(c))+98)) = b(a0)
	a1 = i(u(R)>>18) & s
	*B(p.Add(a, v(u(c))+102)) = b(a1)
	a2 = Fn9405(m, c+64, 1, 40, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 40 {
		goto e
	}
	d = Fn9646(m, c+116, 1346692)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = m.G4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if T != 0 {
		V = T
		goto f
	}
	U = 17643464
	*I(p.Add(a, k[41])) = U
	V = U
f:
	W = E >> 31
	X = E ^ W - W
	if 79 < u(X) {
		goto g
	}
	Y = X
h:
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y<<1)), 9714976, 2))))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	a8 = Fn9264(m, a6+9713392, a7)
	a = m.M
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, v(u(c))+52)) = a8
	*I(p.Add(a, v(u(c))+48)) = E
	if ba < 0 {
		goto i
	}
	Z = d
j:
	*I(p.Add(a, v(u(c))+56)) = Z
	Fn52877(m, l2, 1, 1811, c+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto k
	}
	co = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < co {
		goto b
	}
	cp = *I(p.Add(a, u(d)))
	cq = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
b:
	P = 100
c:
	m.G0 = c + 128
	return P
e:
	bg = *I(p.Add(a, v(u(l0))+12))
	bh = Fn9478(m, bg)
	a = m.M
	aa = 1
	n = bh + aa
	if u(n) <= u(aa) {
		goto l
	}
	ab = 24
	ac = 65280
	ad = 8
	*I(p.Add(a, v(u(c))+64)) = n<<(uint(ab)%32) | n&ac<<(uint(ad)%32) | (i(u(n)>>(uint(ad)%32))&ac | i(u(n)>>(uint(ab)%32)))
	bi = Fn9405(m, c+64, 1, 4, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 4 {
		goto m
	}
	bk = *I(p.Add(a, v(u(l0))+12))
	bl = Fn9405(m, bk, 1, n, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == n {
		goto n
	}
m:
	e = Fn9646(m, c+116, 1277959)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = m.G4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if ae != 0 {
		ag = ae
		goto o
	}
	af = 17643464
	*I(p.Add(a, k[41])) = af
	ag = af
o:
	ah = F >> 31
	ai = F ^ ah - ah
	if 79 < u(ai) {
		goto p
	}
	aj = ai
q:
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj<<1)), 9714976, 2))))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	br = Fn9264(m, bp+9713392, bq)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	*I(p.Add(a, v(u(c))+36)) = br
	*I(p.Add(a, v(u(c))+32)) = F
	if bt < 0 {
		goto r
	}
	ak = e
s:
	*I(p.Add(a, v(u(c))+40)) = ak
	Fn52877(m, l2, 1, 1811, c+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto t
	}
	cl = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cl {
		goto b
	}
	cm = *I(p.Add(a, u(e)))
	cn = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
	goto b
a:
	return 0
k:
	bc = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bd {
		goto u
	}
	be = *I(p.Add(a, u(d)))
	bf = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
g:
	Y = 0
	goto h
i:
	Z = a9
	goto j
v:
	ci = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ci {
		goto b
	}
	cj = *I(p.Add(a, u(f)))
	ck = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
	goto b
w:
	cf = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < cf {
		goto b
	}
	cg = *I(p.Add(a, u(g)))
	ch = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
	goto b
x:
	Fn58989(m, 1076206, 516241, 92)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1076206, 516241, 161)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bz = i(*H(p.Add(a, v(u(l0))+41)))
	if bz&4092 != 0 {
		goto y
	}
	P = 10
	goto c
t:
	bv = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bw {
		goto z
	}
	bx = *I(p.Add(a, u(e)))
	by = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
p:
	aj = 0
	goto q
r:
	ak = bs
	goto s
y:
	G = 4
	al = 0
A:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 126, 1))) = b(C)
	*H(p.Add(a, v(u(c))+124)) = h(C)
	*H(p.Add(a, v(u(c))+120)) = h(C)
	*H(p.Add(a, v(u(c))+116)) = h(C)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	D = bA + G
	am = 4
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+am)), 0, 2))))
	*B(p.Add(a, v(u(c))+119)) = b(K)
	an = 6
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+an)), 0, 1))))
	ao = 1
	bB = i(u(L)>>(uint(an)%32)) & ao
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(bB)
	bC = i(u(L)>>(uint(am)%32)) & 3
	*B(p.Add(a, v(u(c))+122)) = b(bC)
	bD = i(u(K)>>8) & 15
	*B(p.Add(a, v(u(c))+118)) = b(bD)
	ap = 12
	bE = i(u(K|L<<16) >> (uint(ap) % 32))
	*B(p.Add(a, v(u(c))+123)) = b(bE)
	bF = Fn9405(m, c+116, ao, ap, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 12 {
		goto B
	}
	f = Fn9646(m, c+104, 1167019)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = m.G4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if aq != 0 {
		as = aq
		goto C
	}
	ar = 17643464
	*I(p.Add(a, k[41])) = ar
	as = ar
C:
	at = N >> 31
	au = N ^ at - at
	if 79 < u(au) {
		goto D
	}
	av = au
E:
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(av<<1)), 9714976, 2))))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	bL = Fn9264(m, bJ+9713392, bK)
	a = m.M
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	*I(p.Add(a, v(u(c))+20)) = bL
	*I(p.Add(a, v(u(c))+16)) = N
	if bN < 0 {
		goto F
	}
	aw = f
G:
	*I(p.Add(a, v(u(c))+24)) = aw
	Fn52877(m, l2, 1, 1811, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto H
	}
	goto v
I:
	g = Fn9646(m, c+104, 1225090)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = m.G4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if aD != 0 {
		aF = aD
		goto J
	}
	aE = 17643464
	*I(p.Add(a, k[41])) = aE
	aF = aE
J:
	aG = O >> 31
	aH = O ^ aG - aG
	if 79 < u(aH) {
		goto K
	}
	aI = aH
L:
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI<<1)), 9714976, 2))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 20, 4)))
	b5 = Fn9264(m, b3+9713392, b4)
	a = m.M
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	*I(p.Add(a, v(u(c))+4)) = b5
	*I(p.Add(a, u(c))) = O
	if b7 < 0 {
		goto M
	}
	aJ = g
N:
	*I(p.Add(a, v(u(c))+8)) = aJ
	Fn52877(m, l2, 1, 1811, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto O
	}
	goto w
B:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bU = Fn9478(m, bT)
	a = m.M
	ax = 1
	o = bU + ax
	if u(o) <= u(ax) {
		goto x
	}
	ay = 24
	az = 65280
	aA = 8
	*I(p.Add(a, v(u(c))+116)) = o<<(uint(ay)%32) | o&az<<(uint(aA)%32) | (i(u(o)>>(uint(aA)%32))&az | i(u(o)>>(uint(ay)%32)))
	bV = Fn9405(m, c+116, 1, 4, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 4 {
		goto d
	}
	bX = *I(p.Add(a, u(D)))
	bY = Fn9405(m, bX, 1, o, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != o {
		goto d
	}
	aB = 10
	aC = al + 1
	b0 = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(b0)>>(uint(aB)%32))&1023) <= u(aC) {
		P = aB
		goto c
	}
	G = G + 12
	al = aC
	goto A
H:
	bP = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bQ {
		goto P
	}
	bR = *I(p.Add(a, u(f)))
	bS = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
D:
	av = 0
	goto E
F:
	aw = bM
	goto G
d:
	goto I
O:
	b9 = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ca {
		goto Q
	}
	cb = *I(p.Add(a, u(g)))
	cc = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
K:
	aI = 0
	goto L
M:
	aJ = b6
	goto N
}
func Fn60080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ap, bc, c, bd, aa, be, aq, bf, bg, bh, bi, ar, bj, ab, bk, as i
	var bl, at, bm, P, z, au, ac, bn, k, l, av, aw, t, A, ad, Q i
	var n, o, ax, bo, C, ay, az, D, bp, E, aA, aB, F, bq, G, aC i
	var aD, aE, H, br, aF, q, e, f, bs, R, ae, bt, aG, aH, aI, af i
	var ag, S, w, x, T, aJ, bu, aK, U, r, V, bv, aL, y, aM, K i
	var bw, ah, ai, bx, aN, by, W, L, aO, bz, bA, bB, aP, aQ, aR, aS i
	var N, h, bC, X, aT, O, bD, aj, bE, bF, aU, aV, bG, aW, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aX, bT, bU, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, ak, al, aY, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, aZ, am, Y, cd, a0, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, a1, g, a2, ct, cu, an, cv, cw, cx, cy i
	var cz, cA, cB, cC, ao, cD, cE, a3, cF, a4, s, cG, cH, Z, cI, cJ i
	var cK, a5, a6, cL, cM, a7, cN, a8, cO, cP, cQ, cR, cS, cT, cU, cV i
	var cW, d, cX, cY, cZ, c0, c1, c2, c3, c4, a9, c5, c6, ba, c7, c8 i
	var bb i
	var c9, da, db, dc, dd, de j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bK, bQ, bW, b2, b7, cb, ch, cn, cq, cB, cD, cS, cV, cX, c0
	_, _, _ = c3, c5, c7
	ap = 0
	bc = m.G0
	c = bc - 240
	m.G0 = c
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if ap < bd {
		bb = ap
		goto t
	}
	aa = c + 184
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 1))) = b(be)
	*I(p.Add(a, v(u(aa))+4)) = 40
	*I(p.Add(a, u(aa))) = c + 193
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = aq
	bf = *I(p.Add(a, v(u(c))+184))
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))) = b(aq)
	bg = *I(p.Add(a, u(l4)))
	if bg != -124 {
		goto u
	}
	*I(p.Add(a, u(l4))) = 0
u:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if bh != 0 {
		goto v
	}
	*I(p.Add(a, u(l4))) = 1
	ba = 0
w:
	c7 = Fn59114(m, c+184)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	bb = ba
t:
	m.G0 = c + 240
	return bb
v:
	c9 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+120)) = c9
	da = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, u(c))) = da
	Fn60079(m, c+128, c, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto j
	}
	ar = 0
	bj = *I(p.Add(a, u(l4)))
	if ar < bj {
		a9 = ar
		goto k
	}
	ab = c + 64
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))) = b(bk)
	*I(p.Add(a, v(u(ab))+4)) = 40
	*I(p.Add(a, u(ab))) = c + 73
	as = 0
	*I(p.Add(a, v(u(c))+116)) = as
	bl = *I(p.Add(a, v(u(c))+64))
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	P = at
x:
	if P == at+bm {
		goto y
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if u((z+-48)&255) < 10 {
		goto g
	}
	if u((z&223+-65)&255) < 26 {
		goto g
	}
	au = z + -43
	if 4 < u(au) {
		goto l
	}
	if i(1)<<(uint(au)%32)&21 == 0 {
		goto l
	}
g:
	cS = Fn59302(m, c+64, base.I32_extend8_s(z), l4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto e
	}
	P = P + 1
	goto x
k:
	c5 = Fn59114(m, c+128)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	ba = a9
	goto w
j:
	c2 = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = Fn59114(m, c+184)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
c:
	return 0
z:
	cZ = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c0 = Fn59114(m, c+128)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto j
b:
	cX = Fn59114(m, c+64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	a9 = d
	goto k
e:
	cU = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = Fn59114(m, c+64)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto z
l:
	if z == 95 {
		goto g
	}
	*I(p.Add(a, u(l4))) = 1
	d = 0
	goto b
y:
	ac = 0
	bn = *I(p.Add(a, u(l4)))
	if ac < bn {
		d = ac
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) < 2 {
		goto A
	}
	l = *I(p.Add(a, u(l0)))
	av = l + -1
	aw = 0
	t = 64
	A = aw
	ad = aw
B:
	if ad == -1 {
		goto C
	}
	Q = ad + 1
	if u(k) <= u(Q) {
		goto m
	}
	n = l + Q
	o = k - Q
	ax = 0
	if n&3 == ax {
		goto n
	}
	if o == 0 {
		goto n
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bo != 61 {
		goto D
	}
	w = n
	x = o
f:
	T = w
	aJ = x
E:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bu != 61 {
		goto F
	}
	U = T
G:
	if U == 0 {
		goto m
	}
	r = U - l
	if r != -1 {
		goto H
	}
m:
	*I(p.Add(a, u(l4))) = 1
	d = 0
	goto b
A:
	a3 = *I(p.Add(a, v(u(c))+116))
	if a3 == 0 {
		d = ac
		goto b
	}
	cF = *I(p.Add(a, v(u(c))+180))
	a4 = 0
	*I(p.Add(a, v(u(c))+8)) = a4
	s = a3 + cF + 2
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 12, 4)))
	Z = m.T0[cH].(func(*base.Module, i, i, i, i, i, i) i)(m, l3, s, s, a4, s, c+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto e
	}
	if Z == 0 {
		goto I
	}
	cJ = *I(p.Add(a, v(u(c))+8))
	if s <= cJ {
		goto J
	}
I:
	*I(p.Add(a, u(l4))) = 15
	d = s
	goto b
h:
	cD = Fn59114(m, c+8)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	t = am
	A = ao
	ad = N
	goto B
o:
	cB = Fn59114(m, c+8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	d = 0
	goto b
p:
	*I(p.Add(a, u(l4))) = 1
	goto o
C:
	cs = *I(p.Add(a, u(l4)))
	a1 = 1
	if A&base.B2i32(cs < a1) != a1 {
		d = k
		goto b
	}
	g = *I(p.Add(a, v(u(c))+236))
	if g < 1 {
		d = g
		goto b
	}
	a2 = 0
	*I(p.Add(a, v(u(c))+8)) = a2
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 12, 4)))
	an = m.T0[cu].(func(*base.Module, i, i, i, i, i, i) i)(m, l3, g, g, a2, g, c+8)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto e
	}
	if an == 0 {
		goto q
	}
	cw = *I(p.Add(a, v(u(c))+8))
	if cw < g {
		goto q
	}
	if g == 0 {
		goto K
	}
	cx = *I(p.Add(a, v(u(c))+184))
	base.MemoryCopy(m, an, cx, g)
K:
	cy = *I(p.Add(a, u(l3)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 4)))
	m.T0[cz].(func(*base.Module, i, i, i))(m, l3, an, g)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto e
	}
	d = g
	goto b
H:
	V = Q
L:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+V)), 0, 1))))
	if bv != 32 {
		y = V
		goto M
	}
	aL = V + 1
	if k != aL {
		V = aL
		goto L
	}
	y = k
M:
	if u(y) < u(r) {
		goto N
	}
	aM = r
O:
	K = r
P:
	if u(y) < u(K) {
		goto Q
	}
	ah = aM
R:
	if y != ah {
		goto S
	}
	*I(p.Add(a, u(l4))) = 1
	d = 0
	goto b
i:
	U = 0
	goto G
d:
	if q == 0 {
		goto i
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bs == 61 {
		ag = e
		S = f
		goto r
	}
	if u(f) < 4 {
		ag = e
		S = f
		goto r
	}
	R = e
	ae = f
T:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aG = bt ^ 1027423549
	aH = -2139062144
	if (16843008-aG|aG)&aH != aH {
		w = R
		x = ae
		goto f
	}
	aI = R + 4
	af = ae + -4
	if 3 < u(af) {
		R = aI
		ae = af
		goto T
	}
	ag = aI
	S = af
r:
	if S == 0 {
		goto i
	}
	w = ag
	x = S
	goto f
n:
	q = base.B2i32(o != ax)
	e = n
	f = o
	goto d
D:
	C = o + -1
	ay = 0
	az = base.B2i32(C != ay)
	D = n + 1
	if D&3 == ay {
		q = az
		e = D
		f = C
		goto d
	}
	if C == 0 {
		q = az
		e = D
		f = C
		goto d
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if bp == 61 {
		w = D
		x = C
		goto f
	}
	E = o + -2
	aA = 0
	aB = base.B2i32(E != aA)
	F = n + 2
	if F&3 == aA {
		q = aB
		e = F
		f = E
		goto d
	}
	if E == 0 {
		q = aB
		e = F
		f = E
		goto d
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bq == 61 {
		w = F
		x = E
		goto f
	}
	G = o + -3
	aC = 0
	aD = base.B2i32(G != aC)
	aE = 3
	H = n + aE
	if H&aE == aC {
		q = aD
		e = H
		f = G
		goto d
	}
	if G == 0 {
		q = aD
		e = H
		f = G
		goto d
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if br == 61 {
		w = H
		x = G
		goto f
	}
	aF = o + -4
	q = base.B2i32(aF != 0)
	e = n + 4
	f = aF
	goto d
F:
	aK = aJ + -1
	if aK != 0 {
		T = T + 1
		aJ = aK
		goto E
	}
	goto i
N:
	aM = y
	goto O
U:
	ah = K
	goto R
Q:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+K)), 0, 1))))
	if bw == 32 {
		K = K + -1
		goto P
	}
	goto U
S:
	ai = c + 8
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 1))) = b(bx)
	*I(p.Add(a, v(u(ai))+4)) = 40
	*I(p.Add(a, u(ai))) = c + 17
	aN = 0
	*I(p.Add(a, v(u(c))+60)) = aN
	by = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))) = b(aN)
	W = y
V:
	if u(ah) <= u(W) {
		goto W
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+W)), 0, 1))))
	if u((L+-48)&255) < 10 {
		goto X
	}
	if 25 < u((L&-33+-65)&255) {
		goto p
	}
X:
	if u((L+-65)&255) < 26 {
		goto Y
	}
	aO = L
Z:
	bz = Fn59302(m, c+8, base.I32_extend8_s(aO), l4)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		W = W + 1
		goto V
	}
a:
	cp = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = Fn59114(m, c+8)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto e
W:
	bB = *I(p.Add(a, u(l4)))
	if 0 < bB {
		goto o
	}
	aP = *I(p.Add(a, v(u(l0))+4))
	if u(aP) <= u(r) {
		N = -1
		goto aa
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = Fn9462(m, aQ+r, 59, aP-r)
	a = m.M
	if aR != 0 {
		goto ab
	}
	aS = -1
ac:
	N = aS
aa:
	h = 1 - l + U
ad:
	if u(k) <= u(h) {
		goto ae
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 1))))
	if bC == 32 {
		h = h + 1
		goto ad
	}
ae:
	if N == -1 {
		goto af
	}
	X = N
ag:
	if u(X) < u(h) {
		goto ah
	}
	aT = h
ai:
	O = X
aj:
	if u(h) < u(O) {
		goto ak
	}
	aj = aT
al:
	if aj == h {
		goto p
	}
	bE = *I(p.Add(a, v(u(c))+128))
	bF = *I(p.Add(a, v(u(c))+8))
	aU = Fn9471(m, bE, bF)
	a = m.M
	if aU != 0 {
		goto am
	}
	aV = 1
	bG = *I(p.Add(a, v(u(c))+116))
	if bG == 0 {
		am = t
		Y = aV
		goto an
	}
	aW = Fn59302(m, c+184, base.I32_extend8_s(t), l4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(c))+128))
	bJ = *I(p.Add(a, v(u(c))+180))
	bK = Fn59301(m, aW, bI, bJ, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn59302(m, aW, 61, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, v(u(c))+64))
	bP = *I(p.Add(a, v(u(c))+116))
	bQ = Fn59301(m, bM, bO, bP, l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aZ = aV
ao:
	am = 59
	Y = aZ
an:
	if N != -1 {
		ao = Y
		goto h
	}
	cd = *I(p.Add(a, v(u(c))+116))
	if (base.B2i32(cd == 0)|Y)&1 != 0 {
		ao = Y
		goto h
	}
	a0 = Fn59302(m, c+184, base.I32_extend8_s(am), l4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(c))+128))
	cg = *I(p.Add(a, v(u(c))+180))
	ch = Fn59301(m, a0, cf, cg, l4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn59302(m, a0, 61, l4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, v(u(c))+64))
	cm = *I(p.Add(a, v(u(c))+116))
	cn = Fn59301(m, cj, cl, cm, l4)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ao = 1
	goto h
Y:
	aO = L | 32
	goto Z
ab:
	aS = aR - aQ
	goto ac
af:
	X = k
	goto ag
ah:
	aT = X
	goto ai
ap:
	aj = O
	goto al
ak:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+O)), 0, 1))))
	if bD == 32 {
		O = O + -1
		goto aj
	}
	goto ap
am:
	if -1 < aU {
		ak = t
		al = A
		goto s
	}
	bS = *I(p.Add(a, v(u(c))+116))
	if (base.B2i32(bS == 0)|A)&1 != 0 {
		ak = t
		al = A
		goto s
	}
	aX = Fn59302(m, c+184, base.I32_extend8_s(t), l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(c))+128))
	bV = *I(p.Add(a, v(u(c))+180))
	bW = Fn59301(m, aX, bU, bV, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn59302(m, aX, 61, l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, v(u(c))+64))
	b1 = *I(p.Add(a, v(u(c))+116))
	b2 = Fn59301(m, bY, b0, b1, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ak = 59
	al = 1
s:
	aY = Fn59302(m, c+184, base.I32_extend8_s(ak), l4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, v(u(c))+8))
	b6 = *I(p.Add(a, v(u(c))+60))
	b7 = Fn59301(m, aY, b5, b6, l4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn59302(m, aY, 61, l4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn59301(m, b9, l+h, aj-h, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aZ = al
	goto ao
q:
	*I(p.Add(a, u(l4))) = 15
	d = g
	goto b
J:
	cK = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(cK)
	a5 = Z + 1
	a6 = *I(p.Add(a, v(u(c))+180))
	if a6 == 0 {
		goto aq
	}
	cL = *I(p.Add(a, v(u(c))+128))
	base.MemoryCopy(m, a5, cL, a6)
aq:
	cM = *I(p.Add(a, v(u(c))+180))
	a7 = a5 + cM
	cN = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))) = b(cN)
	a8 = *I(p.Add(a, v(u(c))+116))
	if a8 == 0 {
		goto ar
	}
	cO = *I(p.Add(a, v(u(c))+64))
	base.MemoryCopy(m, a7+1, cO, a8)
ar:
	cP = *I(p.Add(a, u(l3)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 8, 4)))
	m.T0[cQ].(func(*base.Module, i, i, i))(m, l3, Z, s)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto e
	}
	d = s
	goto b
	goto c
}
func Fn61041(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ar, c, e, w, q, f, Q, o, C, as, R, at, S, au, av, aw i
	var ax, ay, az, T, aA, D, aB, aC, E, aD, aE, U, V, W, aF, F i
	var aG, aH, X, aI, Y, Z, G, aJ, aa, aK, ab, aL, aM, aN, ac, ad i
	var ae, K, aO, af, g, k, n, ag, x, ah, r, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, s, l, aZ, a0, a1, a2, z, A, ai, L, a3 i
	var N, a4, a5, a6, a7, aj, ak, y, a8, a9, ba, bb, bc, bd, be, al i
	var bf, bg, bh, bi, bj, O, bk, bl, bm, P i
	var am, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA j
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ j
	var bR, bS, bT, bU, bV, bW, an, ao, bX, bY, t, bZ, b0, b1, b2, b3 j
	var b4, b5, b6, b7, ap, b8, b9, aq, ca j
	_ = aP
	ar = m.G0
	c = ar - 160
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = (l2 - e + -17) & -4
	if u(e+48) < u(l2) {
		goto i
	}
	q = 0
j:
	f = l2 - q
	Q = 65519
	o = base.B2i32(u(Q) < u(e)) | base.B2i32(u(Q) < u(f))
	if o != 0 {
		goto k
	}
	C = 3
l:
	if f != C+e {
		goto m
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if o != 0 {
		goto n
	}
	R = 1
o:
	at = as + R
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(at)
	S = i(u(e) >> 8)
	if o == 0 {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(S)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))) = b(e)
	au = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+81)) = b(au)
	g = f
	k = 4
	n = 0
a:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if k == 0 {
		goto q
	}
	base.MemoryCopy(m, ag-k, c+80, k)
q:
	x = ag + g - k
	if q != 0 {
		goto r
	}
	ah = 0
s:
	r = n + ah
	aP = base.B2i32(r == 0)
	if r == 0 {
		goto t
	}
	base.MemoryCopy(m, c+80, x, r)
t:
	if n == 0 {
		goto u
	}
	base.MemoryFill(m, x, i(0), n)
u:
	if q != 0 {
		goto v
	}
	aq = -1
w:
	ai = 0
	L = ai - k
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if a3&16 == ai {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if N&256 == 0 {
		goto f
	}
	if N&2048 == 0 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+300)) = N & -2049
	a4 = *I(p.Add(a, u(l4)))
	a5 = Fn52093(m, l0+368, a4+L, g+r, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto d
	}
c:
	P = 1
g:
	m.G0 = c + 160
	return P
m:
	if u(e+4) <= u(f-o) {
		goto y
	}
	if l3 != -1 {
		d = l3
		goto h
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 88, 8)))
	if am == -1 {
		goto z
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))))
	if aw != 1 {
		d = am
		goto h
	}
z:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 8)))
	d = bn
h:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if ay != 0 {
		goto A
	}
	if u(e) < 16777213 {
		goto B
	}
	az = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(e)
	T = 8
	aA = i(u(e) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+83)) = b(aA)
	D = 16
	aB = i(u(e) >> (uint(D) % 32))
	*B(p.Add(a, v(u(c))+82)) = b(aB)
	aC = i(u(e) >> 24)
	*B(p.Add(a, v(u(c))+81)) = b(aC)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))) = b(d)
	bo = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+91)) = b(bo)
	bp = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+90)) = b(bp)
	bq = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+89)) = b(bq)
	br = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+88)) = b(br)
	bs = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+94)) = b(bs)
	bt = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+93)) = b(bt)
	bu = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+92)) = b(bu)
	E = f + -16
	*B(p.Add(a, v(u(c))+87)) = b(E)
	aD = i(u(E) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+86)) = b(aD)
	aE = i(u(E) >> (uint(D) % 32))
	*B(p.Add(a, v(u(c))+85)) = b(aE)
	g = f
	k = D
	n = 0
	goto a
i:
	q = w
	goto j
k:
	C = 4
	goto l
n:
	R = 2
	goto o
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 81, 1))) = b(S)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(e)
	g = f
	k = 3
	n = 0
	goto a
y:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aN = aM + C
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(aN)
	ac = i(u(e) >> 8)
	ad = 4
	ae = e + o + ad
	K = f - ae
	if o == 0 {
		goto C
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(K)
	*B(p.Add(a, v(u(c))+83)) = b(e)
	aO = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+81)) = b(aO)
	af = 5
D:
	g = ae
	k = af
	n = K
	goto a
A:
	Y = 12
	if o != 0 {
		goto E
	}
	Z = 11
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(Z)
	if o == 0 {
		goto G
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))) = b(d)
	bJ = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+87)) = b(bJ)
	G = f + -12
	aJ = i(u(G) >> 16)
	*B(p.Add(a, v(u(c))+81)) = b(aJ)
	bK = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+86)) = b(bK)
	bL = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+85)) = b(bL)
	bM = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+84)) = b(bM)
	bN = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+90)) = b(bN)
	bO = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+89)) = b(bO)
	bP = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+88)) = b(bP)
	aa = 8
	aK = G<<(uint(aa)%32) | i(u(G&65280)>>(uint(aa)%32))
	*H(p.Add(a, v(u(c))+82)) = h(aK)
	g = f
	k = Y
	n = 0
	goto a
B:
	if o != 0 {
		goto H
	}
	U = 5
I:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(U)
	V = i(u(e) >> 8)
	if o == 0 {
		goto J
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(V)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))) = b(e)
	W = 16
	aF = i(u(e) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+81)) = b(aF)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 94, 1))) = b(d)
	bv = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+90)) = b(bv)
	bw = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+89)) = b(bw)
	bx = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+88)) = b(bx)
	by = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+87)) = b(by)
	bz = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+93)) = b(bz)
	bA = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+92)) = b(bA)
	bB = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+91)) = b(bB)
	F = f + -15
	*B(p.Add(a, v(u(c))+86)) = b(F)
	aG = i(u(F) >> 8)
	*B(p.Add(a, v(u(c))+85)) = b(aG)
	aH = i(u(F) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+84)) = b(aH)
	g = f
	k = 15
	n = 0
	goto a
H:
	U = 6
	goto I
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 81, 1))) = b(V)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(d)
	bC = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+88)) = b(bC)
	bD = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+87)) = b(bD)
	bE = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+86)) = b(bE)
	bF = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+85)) = b(bF)
	bG = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+91)) = b(bG)
	bH = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+90)) = b(bH)
	bI = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+89)) = b(bI)
	X = f + -13
	*B(p.Add(a, v(u(c))+84)) = b(X)
	aI = i(u(X) >> 8)
	*B(p.Add(a, v(u(c))+83)) = b(aI)
	g = f
	k = 13
	n = 0
	goto a
E:
	Z = Y
	goto F
G:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 90, 1))) = b(d)
	bQ = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+86)) = b(bQ)
	bR = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+85)) = b(bR)
	bS = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+84)) = b(bS)
	bT = j(v(d) >> 56)
	*B(p.Add(a, v(u(c))+83)) = b(bT)
	bU = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+89)) = b(bU)
	bV = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+88)) = b(bV)
	bW = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+87)) = b(bW)
	ab = f + -11
	*B(p.Add(a, v(u(c))+82)) = b(ab)
	aL = i(u(ab) >> 8)
	*B(p.Add(a, v(u(c))+81)) = b(aL)
	g = f
	k = 11
	n = 0
	goto a
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))) = b(K)
	*B(p.Add(a, v(u(c))+81)) = b(ac)
	*B(p.Add(a, v(u(c))+82)) = b(e)
	af = ad
	goto D
r:
	ah = 20
	goto s
v:
	*I(p.Add(a, v(u(c))+72)) = 0
	an = l1 + base.I64_extend_i32_u(n) + base.I64_extend_i32_u(g)
	ao = an + base.I64_extend_i32_u(q)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 8)))
	if v(bX) <= v(ao) {
		s = w
		goto e
	}
	aR = *I(p.Add(a, u(l0)))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 88, 8)))
	if bY == -1 {
		s = w
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	aT = Fn61044(m, c+8, aS, ao)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT&4 == 0 {
		s = w
		goto e
	}
	aV = *I(p.Add(a, v(u(c))+36))
	if 16777211 < u(aV+q) {
		s = w
		goto e
	}
	aW = Fn61045(m, l0, c+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto c
	}
	aY = *I(p.Add(a, v(u(c))+36))
	s = aY + q
e:
	l = x + n
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(s)
	aZ = 0
	*B(p.Add(a, u(l))) = b(aZ)
	a0 = i(u(s) >> 8)
	*B(p.Add(a, v(u(l))+2)) = b(a0)
	a1 = i(u(s) >> 16)
	*B(p.Add(a, v(u(l))+1)) = b(a1)
	a2 = *I(p.Add(a, u(l0)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 88, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -1
	bZ = j(v(t) >> 40)
	*B(p.Add(a, v(u(l))+6)) = b(bZ)
	b0 = j(v(t) >> 32)
	*B(p.Add(a, v(u(l))+7)) = b(b0)
	b1 = j(v(t) >> 48)
	*B(p.Add(a, v(u(l))+5)) = b(b1)
	b2 = j(v(t) >> 56)
	*B(p.Add(a, v(u(l))+4)) = b(b2)
	b3 = j(v(t) >> 8)
	*B(p.Add(a, v(u(l))+10)) = b(b3)
	b4 = j(v(t) >> 16)
	*B(p.Add(a, v(u(l))+9)) = b(b4)
	b5 = j(v(t) >> 24)
	*B(p.Add(a, v(u(l))+8)) = b(b5)
	z = *I(p.Add(a, u(l0)))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 8)))
	*J(p.Add(a, v(u(z))+88)) = an
	A = *I(p.Add(a, v(u(l0))+4))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	ap = 1
	*J(p.Add(a, v(u(A))+8)) = b7 + ap
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*J(p.Add(a, v(u(A))+16)) = b8 + base.I64_extend_i32_u(s)
	b9 = *J(p.Add(a, v(u(z))+80))
	*J(p.Add(a, v(u(z))+80)) = b9 + ap
	aq = b6
	goto w
b:
	return 0
d:
	if r == 0 {
		goto K
	}
	base.MemoryCopy(m, x, c+80, r)
K:
	*I(p.Add(a, u(l4))) = x
	*I(p.Add(a, u(l6))) = 6
	bj = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = k - g + bj
	O = 0
	if q == O {
		P = O
		goto g
	}
	bk = *I(p.Add(a, u(l0)))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 88, 8)))
	bl = Fn61046(m, l0, aq, ca)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		P = O
		goto g
	}
	goto c
f:
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(bd)
	be = *I(p.Add(a, u(l4)))
	al = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 588, 4)))
	bg = *I(p.Add(a, v(u(al))+512))
	bh = m.T0[bg].(func(*base.Module, i, i, i, j, i) i)(m, l0, be+L, g+r, l1, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto c
	}
	goto d
x:
	a7 = *I(p.Add(a, u(l4)))
	aj = a7 + L
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	y = g + r
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	if u(a8) < u(ak+y) {
		goto L
	}
	if y == 0 {
		goto M
	}
	base.MemoryCopy(m, ak, aj, y)
M:
	a9 = *I(p.Add(a, v(u(l0))+408))
	*I(p.Add(a, v(u(l0))+408)) = a9 + y
	goto d
L:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i) i)(m, l0+368, aj, y)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn65960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dY, aH, aI, a2, aq, a3, dZ, bw, bx, k, b, a4, d0, by, bz, d1 i
	var ar, d2, d3, d4, d5, bA, bB, bC, bD, a5, bE, s, f, as, D, bF i
	var d6, bG, bH, d, h, E, l, d7, d8, at, a6, bI, d9, ea, bJ, bK i
	var bL, bM, aJ, bN, a7, bO, bP, bQ, a8, eb, ec, au, bR, aK, bS, bT i
	var bU, F, bV, bW, bX, bY, bZ, av, G, ed, ee, b0, a9, J, ef, eg i
	var b1, t, aL, b2, b3, b4, b5, b6, K, b7, b8, b9, ca, cb, aw, L i
	var eh, ei, cc, ba, N, ej, ek, cd, bb, ce, O, ax, el, em, cf, P i
	var bc, en, eo, cg, aM, ay, ch, ci, bd, n, o, az, Q, cj, aN, ep i
	var ck, eq, cl, cm, cn, be, aO, er, co, R, cp, cq, cr, cs, ct, cu i
	var cv, S, cw, cx, cy, cz, cA, T, aA, es, et, cB, U, bf, eu, ev i
	var cC, V, cD, aP, cE, cF, cG, cH, W, cI, cJ, cK, cL, cM, aB, X i
	var ew, ex, cN, bg, Y, ey, ez, cO, w, aQ, cP, cQ, cR, cS, cT, Z i
	var cU, cV, cW, cX, cY, aC, aa, eA, eB, cZ, bh, ab, eC, eD, c0, bi i
	var c1, q, c2, ac, aD, c3, bj, bk, bl, c4, c5, bm, c6, c7, c8, aR i
	var ad, aS, c, bn, aT, aU, ae, c9, r, e, da, db, dc, dd, aV, de i
	var bo, df, dg, dh, af, di, aW, dj, dk, dl, dm, ag, dn, do, dp, dq i
	var dr, aE, ah, eE, eF, ds, bp, ai, eG, eH, dt, x, aX, du, dv, dw i
	var dx, dy, aj, dz, dA, dB, dC, dD, aF, ak, eI, eJ, dE, bq, al, eK i
	var eL, dF, br, dG, dH, dI, am, aG, eM, eN, dJ, an, bs, eO, eP, dK i
	var bt, g, dL, dM, aY, bu, ao, dN, ap, bv, eQ, eR, dO, dP, aZ, dQ i
	var dR, a0, dS, dT, y, z, A, C, dU, dV, dW, a1, dX i
	dY = m.G0
	aH = dY - 16
	m.G0 = aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(aI+a2) {
		a1 = 0
		goto d
	}
	aq = l3 - aI
	if u(a2) < u(aq) {
		goto A
	}
	k = aI
	b = aq
B:
	*I(p.Add(a, v(u(l1))+28)) = aq
	a4 = *I(p.Add(a, v(u(l1))+16))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	by = i(1) << (uint(d0) % 32)
	if u(by) < u(b-a4) {
		goto C
	}
	bz = a4
D:
	d1 = *I(p.Add(a, v(u(l1))+24))
	if d1 != 0 {
		goto E
	}
	ar = bz
F:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	d3 = *I(p.Add(a, v(u(l1))+92))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	bA = d3 + i(u(d4*-1640531535)>>(uint(32-d5)%32))<<2
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bD = 4095
	if u(bC) < u(bD) {
		goto G
	}
	a5 = bD
H:
	bE = l7 + -1
	s = *I(p.Add(a, v(u(l1))+12))
	f = k + s
	as = *I(p.Add(a, v(u(l1))+8))
	D = as + s
	bF = *I(p.Add(a, v(u(l1))+100))
	d6 = *I(p.Add(a, v(u(l1))+196))
	if u(l6) <= 4294967292 {
		goto I
	}
	az = 0
	Q = bE
J:
	cj = 1
	if u(cj) < u(ar) {
		goto K
	}
	aN = cj
L:
	if 2 < u(Q) {
		ac = az
		aD = Q
		goto c
	}
	ep = *I(p.Add(a, v(u(l1))+32))
	ck = 32 - ep
	eq = *I(p.Add(a, u(l3)))
	cl = *I(p.Add(a, v(u(l1))+96))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cn = *I(p.Add(a, v(u(l1))+4))
	be = l3 - cn
	if u(be) <= u(cm) {
		goto M
	}
	aO = cm
N:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(cn+aO)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cl+i(u(er*900185344)>>(uint(ck)%32))<<2)), 0, 4))) = aO
	co = aO + 1
	if u(co) < u(be) {
		aO = co
		goto N
	}
M:
	*I(p.Add(a, u(l2))) = be
	R = *I(p.Add(a, base.MemoryEA(m, v(u(cl+i(u(eq*900185344)>>(uint(ck)%32))<<2)), 0, 4)))
	if u(R) < u(aN) {
		ac = az
		aD = Q
		goto c
	}
	cp = b - R
	if 262143 < u(cp) {
		ac = az
		aD = Q
		goto c
	}
	if u(R) < u(s) {
		goto O
	}
	cq = k + R
	cr = l4 + -3
	if u(l3) < u(cr) {
		goto P
	}
	T = l3
	aA = cq
Q:
	if u(l4+-1) <= u(T) {
		U = T
		bf = aA
		goto g
	}
	es = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	et = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	if es != et {
		U = T
		bf = aA
		goto g
	}
	cB = 2
	U = T + cB
	bf = aA + cB
g:
	if u(l4) <= u(U) {
		cC = U
		goto R
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	cC = U + base.B2i32(eu == ev)
R:
	q = cC - l3
e:
	if u(q) < 3 {
		ac = az
		aD = Q
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = q
	*I(p.Add(a, u(l0))) = cp + 3
	if u(a5) < u(q) {
		goto S
	}
	if l3+q != l4 {
		ac = 1
		aD = q
		goto c
	}
S:
	c2 = 1
	dV = c2
	dW = b + c2
T:
	*I(p.Add(a, v(u(l1))+28)) = dW
	a1 = dV
d:
	m.G0 = aH + 16
	return a1
A:
	a3 = a2
U:
	dZ = Fn65935(m, l1, aI+a3, l4, aq, 3, 1)
	a = m.M
	bw = dZ + a3
	if u(bw) < u(aq) {
		a3 = bw
		goto U
	}
	bx = *I(p.Add(a, v(u(l1))+4))
	k = bx
	b = l3 - bx
	goto B
C:
	bz = b - by
	goto D
E:
	ar = a4
	goto F
G:
	a5 = bC
	goto H
I:
	bG = l3 + 7
	bH = l4 + -3
	d = l3 + 3
	h = 0
	E = l6
	l = bE
V:
	if E != 3 {
		goto W
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	at = d7 + -1
X:
	a6 = b - at
	bI = at + -1
	if u(b-s) <= u(bI) {
		goto Y
	}
	if u(a6) < u(ar) {
		n = h
		o = l
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3-at)), 0, 4)))
	ea = *I(p.Add(a, u(l3)))
	if (d9^ea)&16777215 != 0 {
		n = h
		o = l
		goto a
	}
	bJ = 0 - at
	bK = d + bJ
	if u(d) < u(bH) {
		goto Z
	}
	O = d
	ax = bK
aa:
	if u(l4+-1) <= u(O) {
		P = O
		bc = ax
		goto h
	}
	el = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	em = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if el != em {
		P = O
		bc = ax
		goto h
	}
	cf = 2
	P = O + cf
	bc = ax + cf
h:
	if u(l4) <= u(P) {
		cg = P
		goto ab
	}
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	cg = P + base.B2i32(en == eo)
ab:
	aM = cg - d
f:
	ay = aM + 3
	if u(ay) <= u(l) {
		n = h
		o = l
		goto a
	}
	ch = l0 + h<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4))) = ay
	ci = 1
	*I(p.Add(a, u(ch))) = E - l6 + ci
	bd = h + ci
	if u(a5) < u(ay) {
		a1 = bd
		goto d
	}
	if l3+ay == l4 {
		a1 = bd
		goto d
	}
	n = bd
	o = ay
a:
	if E != l6+2 {
		h = n
		E = E + 1
		l = o
		goto V
	}
	az = n
	Q = o
	goto J
W:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l5+E<<2)), 0, 4)))
	at = d8
	goto X
ac:
	aM = i(u(base.I32_ctz(bM^bL)) >> 3)
	goto f
Y:
	if u(b-ar) <= u(bI) {
		n = h
		o = l
		goto a
	}
	if 4294967292 < u(a6-s) {
		n = h
		o = l
		goto a
	}
	a8 = as + a6
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ec = *I(p.Add(a, u(l3)))
	if (eb^ec)&16777215 != 0 {
		n = h
		o = l
		goto a
	}
	au = a8 + 3
	bR = d + (D - au)
	if u(bR) < u(l4) {
		goto ad
	}
	aK = l4
ae:
	bS = aK + -3
	if u(bS) <= u(d) {
		av = au
		G = d
		goto i
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bT != bU {
		goto af
	}
	dX = 7
	F = 0
ag:
	bV = l3 + dX + F
	if u(bS) <= u(bV) {
		goto ah
	}
	bW = F + 4
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(a8+dX+F)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	if bX == bY {
		F = bW
		goto ag
	}
	t = i(u(base.I32_ctz(bY^bX))>>3) + bW
j:
	if au+t != D {
		ce = t
		goto ai
	}
	aL = d + t
	b2 = l4 + -3
	if u(aL) < u(b2) {
		goto aj
	}
	aw = f
	L = aL
ak:
	if u(l4+-1) <= u(L) {
		ba = aw
		N = L
		goto k
	}
	eh = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	ei = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if eh != ei {
		ba = aw
		N = L
		goto k
	}
	cc = 2
	ba = aw + cc
	N = L + cc
k:
	if u(l4) <= u(N) {
		cd = N
		goto al
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	cd = N + base.B2i32(ej == ek)
al:
	bb = cd - aL
l:
	ce = bb + t
ai:
	aM = ce
	goto f
Z:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bL != bM {
		goto ac
	}
	aJ = 0
am:
	bN = bG + bJ + aJ
	a7 = bG + aJ
	if u(bH) <= u(a7) {
		O = a7
		ax = bN
		goto aa
	}
	bO = aJ + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if bP == bQ {
		aJ = bO
		goto am
	}
	aM = i(u(base.I32_ctz(bQ^bP))>>3) + bO
	goto f
af:
	t = i(u(base.I32_ctz(bU^bT)) >> 3)
	goto j
i:
	if u(aK+-1) <= u(G) {
		a9 = av
		J = G
		goto m
	}
	ed = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	ee = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if ed != ee {
		a9 = av
		J = G
		goto m
	}
	b0 = 2
	a9 = av + b0
	J = G + b0
m:
	if u(aK) <= u(J) {
		b1 = J
		goto an
	}
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	b1 = J + base.B2i32(ef == eg)
an:
	t = b1 - d
	goto j
ad:
	aK = bR
	goto ae
ah:
	bZ = 4
	av = au + F + bZ
	G = d + F + bZ
	goto i
ao:
	bb = i(u(base.I32_ctz(b4^b3)) >> 3)
	goto l
aj:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if b3 != b4 {
		goto ao
	}
	b5 = 4
	b6 = d + t
	K = 0
ap:
	b7 = b6 + b5 + K
	if u(b2) <= u(b7) {
		goto aq
	}
	b8 = K + 4
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(f+b5+K)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if b9 == ca {
		K = b8
		goto ap
	}
	bb = i(u(base.I32_ctz(ca^b9))>>3) + b8
	goto l
aq:
	cb = 4
	aw = f + K + cb
	L = b6 + K + cb
	goto ak
K:
	aN = ar
	goto L
c:
	c3 = b + 9
	bj = -1
	bk = i(j(bj<<(uint(d2+bj)%32)) ^ j(bj))
	bl = bF + b&bk<<3
	c4 = bl + 4
	*I(p.Add(a, u(bA))) = b
	if u(bB) < u(aN) {
		y = c4
		z = ac
		A = c3
		C = bl
		goto b
	}
	c5 = b - bk
	if u(b) < u(c5) {
		goto ar
	}
	bm = c5
as:
	c6 = 4
	c7 = l4 + -3
	c8 = 0
	aR = c8
	ad = c4
	aS = ac
	c = bB
	bn = aD
	aT = c8
	aU = c3
	ae = bl
	c9 = i(1) << (uint(d6) % 32)
at:
	if u(aR) < u(aT) {
		goto au
	}
	r = aT
av:
	e = l3 + r
	da = r + c
	if u(da) < u(s) {
		goto aw
	}
	db = k + c + r
	if u(e) < u(c7) {
		goto ax
	}
	am = e
	aG = db
ay:
	if u(l4+-1) <= u(am) {
		an = am
		bs = aG
		goto n
	}
	eM = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	eN = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if eM != eN {
		an = am
		bs = aG
		goto n
	}
	dJ = 2
	an = am + dJ
	bs = aG + dJ
n:
	if u(l4) <= u(an) {
		dK = an
		goto az
	}
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	dK = an + base.B2i32(eO == eP)
az:
	bt = dK - e
o:
	g = bt + r
	dL = k
aA:
	if u(g) <= u(bn) {
		ao = aS
		dN = bn
		ap = aU
		goto aB
	}
	dM = l0 + aS<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 4, 4))) = g
	*I(p.Add(a, u(dM))) = b + 3 - c
	if u(aU-c) < u(g) {
		goto aC
	}
	aY = aU
aD:
	bu = aS + 1
	if 4096 < u(g) {
		y = ad
		z = bu
		A = aY
		C = ae
		goto b
	}
	if l3+g == l4 {
		y = ad
		z = bu
		A = aY
		C = ae
		goto b
	}
	ao = bu
	dN = g
	ap = aY
aB:
	bv = bF + c&bk<<3
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dL+c+g)), 0, 1))))
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	if u(eR) <= u(eQ) {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = c
	if u(bm) < u(c) {
		goto aF
	}
	y = ad
	z = ao
	A = ap
	C = aH + 12
b:
	dU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = dU
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = dU
	dV = z
	dW = A + -8
	goto T
aG:
	q = i(u(base.I32_ctz(ct^cs)) >> 3)
	goto e
O:
	V = as + R
	cD = l3 + (D - V)
	if u(cD) < u(l4) {
		goto aH
	}
	aP = l4
aI:
	cE = aP + -3
	if u(cE) <= u(l3) {
		aB = V
		X = l3
		goto p
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cG = *I(p.Add(a, u(l3)))
	if cF != cG {
		goto aJ
	}
	cH = 4
	W = 0
aK:
	cI = l3 + cH + W
	if u(cE) <= u(cI) {
		goto aL
	}
	cJ = W + 4
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(V+cH+W)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	if cK == cL {
		W = cJ
		goto aK
	}
	w = i(u(base.I32_ctz(cL^cK))>>3) + cJ
q:
	if V+w != D {
		c1 = w
		goto aM
	}
	aQ = l3 + w
	cP = l4 + -3
	if u(aQ) < u(cP) {
		goto aN
	}
	aC = f
	aa = aQ
aO:
	if u(l4+-1) <= u(aa) {
		bh = aC
		ab = aa
		goto r
	}
	eA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	eB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	if eA != eB {
		bh = aC
		ab = aa
		goto r
	}
	cZ = 2
	bh = aC + cZ
	ab = aa + cZ
r:
	if u(l4) <= u(ab) {
		c0 = ab
		goto aP
	}
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	c0 = ab + base.B2i32(eC == eD)
aP:
	bi = c0 - aQ
s:
	c1 = bi + w
aM:
	q = c1
	goto e
P:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	ct = *I(p.Add(a, u(l3)))
	if cs != ct {
		goto aG
	}
	cu = 4
	cv = k + R
	S = 0
aQ:
	cw = l3 + cu + S
	if u(cr) <= u(cw) {
		goto aR
	}
	cx = S + 4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cv+cu+S)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	if cy == cz {
		S = cx
		goto aQ
	}
	q = i(u(base.I32_ctz(cz^cy))>>3) + cx
	goto e
aR:
	cA = 4
	T = l3 + S + cA
	aA = cv + S + cA
	goto Q
aJ:
	w = i(u(base.I32_ctz(cG^cF)) >> 3)
	goto q
p:
	if u(aP+-1) <= u(X) {
		bg = aB
		Y = X
		goto t
	}
	ew = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	ex = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	if ew != ex {
		bg = aB
		Y = X
		goto t
	}
	cN = 2
	bg = aB + cN
	Y = X + cN
t:
	if u(aP) <= u(Y) {
		cO = Y
		goto aS
	}
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	cO = Y + base.B2i32(ey == ez)
aS:
	w = cO - l3
	goto q
aH:
	aP = cD
	goto aI
aL:
	cM = 4
	aB = V + W + cM
	X = l3 + W + cM
	goto p
aT:
	bi = i(u(base.I32_ctz(cR^cQ)) >> 3)
	goto s
aN:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if cQ != cR {
		goto aT
	}
	cS = 4
	cT = l3 + w
	Z = 0
aU:
	cU = cT + cS + Z
	if u(cP) <= u(cU) {
		goto aV
	}
	cV = Z + 4
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(f+cS+Z)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	if cW == cX {
		Z = cV
		goto aU
	}
	bi = i(u(base.I32_ctz(cX^cW))>>3) + cV
	goto s
aV:
	cY = 4
	aC = f + Z + cY
	aa = cT + Z + cY
	goto aO
ar:
	bm = 0
	goto as
aW:
	y = aZ
	z = ao
	A = ap
	C = a0
	goto b
au:
	r = aR
	goto av
aX:
	bt = i(u(base.I32_ctz(dd^dc)) >> 3)
	goto o
aw:
	af = as + c + r
	di = e + (D - af)
	if u(di) < u(l4) {
		goto aY
	}
	aW = l4
aZ:
	dj = aW + -3
	if u(dj) <= u(e) {
		aE = af
		ah = e
		goto u
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if dk != dl {
		goto a0
	}
	dm = 4
	ag = 0
a1:
	dn = e + dm + ag
	if u(dj) <= u(dn) {
		goto a2
	}
	do = ag + 4
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(af+dm+ag)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	if dp == dq {
		ag = do
		goto a1
	}
	x = i(u(base.I32_ctz(dq^dp))>>3) + do
v:
	if af+x != D {
		dG = x
		goto a3
	}
	aX = e + x
	du = l4 + -3
	if u(aX) < u(du) {
		goto a4
	}
	aF = f
	ak = aX
a5:
	if u(l4+-1) <= u(ak) {
		bq = aF
		al = ak
		goto w
	}
	eI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	eJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if eI != eJ {
		bq = aF
		al = ak
		goto w
	}
	dE = 2
	bq = aF + dE
	al = ak + dE
w:
	if u(l4) <= u(al) {
		dF = al
		goto a6
	}
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	dF = al + base.B2i32(eK == eL)
a6:
	br = dF - aX
x:
	dG = br + x
a3:
	dH = dG + r
	if u(dH+c) < u(s) {
		goto a7
	}
	dI = k
a8:
	g = dH
	dL = dI
	goto aA
ax:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if dc != dd {
		goto aX
	}
	aV = 0
a9:
	de = k + c6 + da + aV
	bo = l3 + c6 + r + aV
	if u(c7) <= u(bo) {
		am = bo
		aG = de
		goto ay
	}
	df = aV + 4
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if dg == dh {
		aV = df
		goto a9
	}
	bt = i(u(base.I32_ctz(dh^dg))>>3) + df
	goto o
a0:
	x = i(u(base.I32_ctz(dl^dk)) >> 3)
	goto v
u:
	if u(aW+-1) <= u(ah) {
		bp = aE
		ai = ah
		goto y
	}
	eE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	eF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))))
	if eE != eF {
		bp = aE
		ai = ah
		goto y
	}
	ds = 2
	bp = aE + ds
	ai = ah + ds
y:
	if u(aW) <= u(ai) {
		dt = ai
		goto ba
	}
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	dt = ai + base.B2i32(eG == eH)
ba:
	x = dt - e
	goto v
aY:
	aW = di
	goto aZ
a2:
	dr = 4
	aE = af + ag + dr
	ah = e + ag + dr
	goto u
bb:
	br = i(u(base.I32_ctz(dw^dv)) >> 3)
	goto x
a4:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if dv != dw {
		goto bb
	}
	dx = 4
	dy = e + x
	aj = 0
bc:
	dz = dy + dx + aj
	if u(du) <= u(dz) {
		goto bd
	}
	dA = aj + 4
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(f+dx+aj)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4)))
	if dB == dC {
		aj = dA
		goto bc
	}
	br = i(u(base.I32_ctz(dC^dB))>>3) + dA
	goto x
bd:
	dD = 4
	aF = f + aj + dD
	ak = dy + aj + dD
	goto a5
a7:
	dI = as
	goto a8
aC:
	aY = g + c
	goto aD
z:
	dS = c9 + -1
	if dS == 0 {
		y = aZ
		z = ao
		A = ap
		C = a0
		goto b
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	if u(aN) <= u(dT) {
		aR = dP
		ad = aZ
		aS = ao
		c = dT
		bn = dN
		aT = dR
		aU = ap
		ae = a0
		c9 = dS
		goto at
	}
	goto aW
aF:
	dO = bv + 4
	dP = g
	aZ = ad
	dQ = dO
	dR = aT
	a0 = dO
	goto z
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = c
	if !(u(c) <= u(bm)) {
		dP = aR
		aZ = bv
		dQ = bv
		dR = g
		a0 = ae
		goto z
	}
	y = aH + 12
	z = ao
	A = ap
	C = ae
	goto b
}
