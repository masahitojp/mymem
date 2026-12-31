package p135

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p134"
	"sync/atomic"
	p "unsafe"
)

func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, aU, b, q, r, aV, U, V, aW, W, aX, aY, aZ, X, a0, Y i
	var Z, a1, aa, ab, s, ac, a2, a3, t, a4, w, a5, ad, a6, d, a7 i
	var a8, ae, x, a9, y, af, z, ag, ah, ba, A, ai, g, bb, bc, aj i
	var ak, al, h, k, C, D, E, am, an, ao, ap, aq, ar, as, bd, be i
	var at, bf, e, bg, bh, F, bi, bj, bk, bl, G, bm, au, bn, bo, bp i
	var av, bq, aw, H, K, ax, l, ay, f, br, bs, bt, bu, bv, bw, bx i
	var by, L, bz, az, bA, bB, bC, bD, bE, bF, bG, bH, N, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, O, bS, bT, bU, bV, aA, bW, aB, bX i
	var bY, bZ, b0, aC, b1, aD, b2, b3, b4, b5, aE, b6, b7, b8, b9, aF i
	var ca, aG, cb, cc, cd, ce, P, cf, aH, Q, aI, aJ, R, cg, ch, ci i
	var cj, S, aK, ck, n, cl, aL, cm, aM, cn, co, cp, cq, cr, T, aN i
	var aO, cs, aP, ct, cu, c i
	var aQ, cv, aR, aS, cw, aT j
	o = 0
	aU = m.G0
	b = aU - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2228, 4))) = o
	*I(p.Add(a, u(b))) = o
	q = 2
	r = *I(p.Add(a, v(u(l0))+1880))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aV != 772 {
		c = q
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 736, 4)))
	if V != 0 {
		goto l
	}
	aW = *I(p.Add(a, v(u(l0))+1884))
	if aW == 0 {
		c = q
		goto b
	}
l:
	W = 0
	aX = *I(p.Add(a, v(u(l0))+1840))
	if aX != 1 {
		aa = r
		ab = V
		s = W
		goto m
	}
	aY = *I(p.Add(a, v(u(l0))+4))
	aZ = Fn167(m, l0)
	a = m.M
	X = aZ & 255
	if 13 < u(X) {
		Y = 0
		goto n
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+X<<2)), 716, 4)))
	Y = a0
n:
	Z = *I(p.Add(a, v(u(l0))+1880))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 736, 4)))
	aa = Z
	ab = a1
	s = Y
m:
	if ab != 0 {
		goto o
	}
	h = 0
	k = W
d:
	C = h
	D = k
	E = 0
f:
	am = *I(p.Add(a, v(u(l0))+1884))
	if am == 0 {
		c = q
		goto b
	}
	an = am
	ao = C
	ap = D
	aq = 1
	ar = E
	as = l0 + 1884
p:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 708, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 52, 4)))
	at = be & 255
	if 13 < u(at) {
		e = 0
		goto q
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(U+at<<2)), 716, 4)))
	e = bf
q:
	if e != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2573(m, 522350, 1183, 314657)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	F = 0
	Fn863(m, l0, 80, 219, F, F)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = F
b:
	m.G0 = b + 16
	return c
g:
	br = Fn3788(m, l1, 41, 2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto h
	}
	bt = Fn3774(m, l1, 2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto h
	}
	bv = Fn3774(m, l1, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto s
	}
h:
	Fn2571(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn2573(m, 522350, 1207, 314657)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	L = 0
	Fn863(m, l0, 80, 786691, L, L)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c = L
	goto b
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 708, 4)))
	if ac != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 522350, 1099, 314657)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 80, 786691, t, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = t
	goto b
t:
	w = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	ad = a5 & 255
	if 13 < u(ad) {
		d = w
		goto u
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(U+ad<<2)), 716, 4)))
	d = a6
u:
	if d != 0 {
		goto v
	}
	h = w
	k = 0
	goto d
a:
	return 0
v:
	a7 = *I(p.Add(a, v(u(l0))+1840))
	if a7 != 1 {
		goto w
	}
	if d != s {
		h = w
		k = d
		goto d
	}
w:
	aQ = Fn4041(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ae = 0
	x = *I(p.Add(a, v(u(l0))+1880))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 740, 4)))
	cv = *J(p.Add(a, v(u(x))+688))
	aR = aQ - cv
	if v(aQ) < v(aR) {
		goto x
	}
	aS = aR
y:
	cw = base.I64_div_u_s(aS, j(1000000000))
	y = base.I32_wrap_i64(cw)
	af = y + -1
	if u(y) < u(af) {
		goto z
	}
	z = af
A:
	if u(a9) < u(z) {
		h = ae
		k = d
		goto d
	}
	aT = base.I64_extend_i32_u(z) * 1000
	ag = base.I32_wrap_i64(aT)
	if u(y) < 2 {
		goto B
	}
	ah = 0
	if base.I32_wrap_i64(j(v(aT)>>32)) != ah {
		C = ah
		D = d
		E = ag
		goto f
	}
B:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 744, 4)))
	A = ba + ag
	ai = 0
	g = Fn2821(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if g <= 0 {
		C = g
		D = d
		E = A
		goto f
	}
	bc = *I(p.Add(a, v(u(l0))+2228))
	*I(p.Add(a, v(u(l0))+2228)) = bc + 1
	aj = l0 + 1884
	ak = *I(p.Add(a, v(u(l0))+1884))
	if ak != 0 {
		an = ak
		ao = g
		ap = d
		aq = ai
		ar = A
		as = aj
		goto p
	}
	al = 0
	aw = al
	H = al
	K = g
	ax = d
	l = ai
	ay = A
	f = aj
	goto g
x:
	aS = 0
	goto y
z:
	z = ae
	goto A
r:
	bj = *I(p.Add(a, v(u(l0))+1840))
	if bj != 1 {
		goto i
	}
	if e == s {
		goto i
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 522350, 1192, 314657)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 80, 219, G, G)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = G
	goto b
i:
	au = Fn2821(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if 0 < au {
		aw = e
		H = au
		K = ao
		ax = ap
		l = aq
		ay = ar
		f = as
		goto g
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 522350, 1198, 314657)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	av = 0
	Fn863(m, l0, 80, 219, av, av)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if l != 0 {
		goto j
	}
	az = *I(p.Add(a, v(u(l0))+1880))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 732, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 736, 4)))
	bC = Fn3793(m, l1, bA, bB, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto C
	}
	bE = Fn3788(m, l1, base.I64_extend_i32_u(ay), 4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto j
	}
C:
	Fn2571(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn2573(m, 522350, 1215, 314657)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	N = 0
	Fn863(m, l0, 80, 786691, N, N)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = N
	goto b
j:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if bJ == 0 {
		goto k
	}
	bK = *I(p.Add(a, v(u(l0))+1888))
	bL = *I(p.Add(a, v(u(l0))+1892))
	bM = Fn3793(m, l1, bK, bL, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto D
	}
	bO = Fn3788(m, l1, 0, 4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto E
	}
D:
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 522350, 1224, 314657)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 80, 786691, O, O)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = O
	goto b
k:
	bU = Fn3775(m, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto c
	}
	aA = b + 12
	if aA != 0 {
		goto F
	}
	aB = 0
G:
	if aB == 0 {
		goto c
	}
	bX = Fn3774(m, l1, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto c
	}
	if l != 0 {
		goto H
	}
	bZ = Fn3773(m, l1, K, 0, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto c
	}
	aC = b + 4
	if aC != 0 {
		goto I
	}
	aD = 0
J:
	if aD == 0 {
		goto c
	}
H:
	b2 = *I(p.Add(a, u(f)))
	if b2 == 0 {
		goto K
	}
	b3 = Fn3773(m, l1, H, 0, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto c
	}
	if b != 0 {
		goto L
	}
	aE = 0
M:
	if aE == 0 {
		goto c
	}
K:
	b6 = Fn3775(m, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto c
	}
	b8 = Fn3775(m, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	aF = b + 8
	if aF != 0 {
		goto N
	}
	aG = 0
O:
	if aG == 0 {
		goto c
	}
	cb = Fn3786(m, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto P
	}
c:
	Fn2571(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn2573(m, 522350, 1247, 314657)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 80, 786691, P, P)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c = P
	goto b
E:
	bT = *I(p.Add(a, v(u(l0))+2228))
	*I(p.Add(a, v(u(l0))+2228)) = bT + 1
	goto k
P:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aH != 0 {
		R = aH
		goto Q
	}
	Q = 0
	aI = *I(p.Add(a, u(l1)))
	if aI == Q {
		S = Q
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if aJ == 0 {
		S = Q
		goto e
	}
	R = aJ
Q:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if cg&1 == 0 {
		goto R
	}
	ch = *I(p.Add(a, v(u(l1))+16))
	ci = *I(p.Add(a, v(u(l1))+8))
	aK = R + ch - ci
S:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = aK - ck
	cl = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, u(f)))
	if l != 0 {
		T = aL
		goto T
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aM = 0
	cn = *I(p.Add(a, v(u(b))+4))
	co = *I(p.Add(a, v(u(l0))+1880))
	cp = Fn720(m, l0, ax, n, cm, aM, n+cn-K, co, 1, aM)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 1 {
		c = 0
		goto b
	}
	cr = *I(p.Add(a, u(f)))
	T = cr
T:
	if T == 0 {
		goto U
	}
	if aL != 0 {
		goto V
	}
	aN = 0
W:
	aO = 0
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aP = 1
	ct = Fn720(m, l0, aw, n, cs, aO, aN, T, aP, aP)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 1 {
		c = aO
		goto b
	}
U:
	c = 1
	goto b
F:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = bW
	aB = 1
	goto G
I:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = b1
	aD = 1
	goto J
L:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, u(b))) = b5
	aE = 1
	goto M
N:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = ca
	aG = 1
	goto O
e:
	aK = S
	goto S
R:
	cj = *I(p.Add(a, v(u(l1))+8))
	S = R + cj
	goto e
V:
	aN = n + cl - H
	goto W
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bH, l, bI, ay, aa, bJ, e, az, ab, bK, n, bL, bM, bN, L i
	var ac, aA, N, O, o, bO, bP, bQ, bR, q, bS, bT, bU, bV, aB, bW i
	var aC, bX, ad, aD, A, aE, C, ae, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP, D, r, bY, bZ, b0, b1, aQ, aR, af, b2, aS, ag i
	var E, F, aT, s, b3, b4, b5, b6, aU, aV, ah, b7, aW, b8, aX, b9 i
	var ca, aY, aZ, cb, a0, ai, t, a1, aj, cc, cd, G, ak, ce, cf, a2 i
	var al, Q, cg i
	var a3, am, an, a4, a5, w, a6, a7, H, a8, a9, x, ba, bb, J, R j
	var T, bc, U, V, d, f, bd, be, bf, bg, bh, bi, bj, y, bk, ao j
	var ap, bl, bm, aq, bn, bo, bp, ar, as, K, bq, br, bs, bt, bu, z j
	var bv, at, au, bw, bx, av, by, bz, bA, g, W, X, bB, Y, Z, h j
	var k, aw, bC, bD, ax, bE, bF, bG j
	_, _ = ca, cb
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2+-1)), 0, 1))))
	if c < bH {
		goto g
	}
	l = l1 + 1
h:
	if u(l2) <= u(l) {
		e = l
		goto d
	}
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bI <= c {
		l = l + 1
		goto h
	}
	e = l
d:
	if u(l2) <= u(e) {
		n = l2
		goto i
	}
	az = l2
j:
	ab = az + -1
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if c < bK {
		az = ab
		goto j
	}
	n = ab
i:
	bL = base.B2i32(u(n) <= u(e))
	if u(n) <= u(e) {
		L = e
		goto k
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, u(e))) = b(bN)
	*B(p.Add(a, u(n))) = b(bM)
	L = e + 1
k:
	ac = n + -1
	aA = ac - L
	if 127 <= aA {
		goto l
	}
	aF = aA
	aG = 1
	aH = L
	bd = 0
	aI = ac
m:
	aJ = aF + 1
	aK = base.I32_div_s(aJ, i(2))
	aN = aG
	P = aH
	be = bd
	aO = aI
	aP = aJ - aK
	D = aK
n:
	if 1 <= D {
		goto o
	}
	ar = 0
e:
	aS = aN
	ag = P
	as = be
	E = aO
	K = ar
	F = aP
	aT = D
p:
	if aS == 0 {
		g = as
		goto a
	}
	if F < 1 {
		g = as
		goto a
	}
	bq = base.I64_extend_i32_u(F)
	br = bq & 3
	if 4 <= u(F) {
		goto q
	}
	bs = 0
	aV = E
	au = bs
	bw = bs
r:
	if br == 0 {
		g = au
		goto a
	}
	ah = aV
	bx = au
	av = bw
	by = br
s:
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bz = base.I64_extend_i32_u(base.B2i32(b7 < c))<<(uint(av)%64) | bx
	bA = by + -1
	if bA != 0 {
		ah = ah + -1
		bx = bz
		av = av + 1
		by = bA
		goto s
	}
	g = bz
a:
	if K == 0 {
		h = g
		k = K
		goto b
	}
	if g == 0 {
		h = g
		k = K
		goto b
	}
	W = g
	X = K
t:
	aW = ag + base.I32_wrap_i64(base.I64_ctz(X))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	aX = E - base.I32_wrap_i64(base.I64_ctz(W))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	*B(p.Add(a, u(aW))) = b(b9)
	*B(p.Add(a, u(aX))) = b(b8)
	bB = -1
	Y = (X + bB) & X
	Z = (W + bB) & W
	if Z == 0 {
		h = Z
		k = Y
		goto b
	}
	if Y != 0 {
		W = Z
		X = Y
		goto t
	}
	h = Z
	k = Y
b:
	ca = base.B2i32(h == 0)
	if h == 0 {
		goto u
	}
	aY = 0
v:
	aZ = E - aY
	cb = base.B2i32(k == 0)
	if k == 0 {
		goto w
	}
	a0 = 0
x:
	ai = ag + a0
	if k == 0 {
		goto y
	}
	t = aZ
	aw = k
z:
	bC = -1
	a1 = base.I32_wrap_i64(base.I64_clz(aw)) ^ 63
	bD = aw & (bC<<(uint(base.I64_extend_i32_u(a1))%64) ^ bC)
	aj = ai + a1
	if t == aj {
		goto A
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, u(aj))) = b(cd)
	*B(p.Add(a, u(t))) = b(cc)
A:
	if base.B2i32(bD == 0) == 0 {
		t = t + -1
		aw = bD
		goto z
	}
	al = t + 0
f:
	Q = al + -1
	if l1 == Q {
		goto B
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	*B(p.Add(a, u(l1))) = b(cg)
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(bL)
	*I(p.Add(a, u(l0))) = Q
	return
g:
	ay = l1
C:
	aa = ay + 1
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if bJ <= c {
		ay = aa
		goto C
	}
	e = aa
	goto d
D:
	aL = ae + -63
	aM = 64
	if f != 0 {
		aS = ad
		ag = C
		as = d
		E = A
		K = f
		F = aL
		aT = aM
		goto p
	}
	aN = ad
	P = C
	be = d
	aO = A
	aP = aM
	D = aL
	goto n
l:
	a3 = 0
	N = L
	am = a3
	O = ac
	an = a3
E:
	if an != 0 {
		H = an
		goto F
	}
	a4 = 0
	o = N
	a5 = a4
	w = a4
G:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+3)), 0, 1))))
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))))
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+1)), 0, 1))))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	a6 = base.I64_extend_i32_u(base.B2i32(c <= bO))<<(uint(w+3)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bP))<<(uint(w+2)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bQ))<<(uint(w+1)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bR))<<(uint(w)%64) | a5)))
	a7 = w + 4
	if a7 != 64 {
		o = o + 4
		a5 = a6
		w = a7
		goto G
	}
	H = a6
F:
	if am != 0 {
		J = am
		goto H
	}
	a8 = 0
	q = O
	a9 = a8
	x = a8
I:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+-3)), 0, 1))))
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+-2)), 0, 1))))
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+-1)), 0, 1))))
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ba = base.I64_extend_i32_u(base.B2i32(bS < c))<<(uint(x+3)%64) | (base.I64_extend_i32_u(base.B2i32(bT < c))<<(uint(x+2)%64) | (base.I64_extend_i32_u(base.B2i32(bU < c))<<(uint(x+1)%64) | (base.I64_extend_i32_u(base.B2i32(bV < c))<<(uint(x)%64) | a9)))
	bb = x + 4
	if bb != 64 {
		q = q + -4
		a9 = ba
		x = bb
		goto I
	}
	J = ba
H:
	if H == 0 {
		d = J
		f = H
		goto c
	}
	if J == 0 {
		d = J
		f = H
		goto c
	}
	R = J
	T = H
J:
	aB = N + base.I32_wrap_i64(base.I64_ctz(T))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	aC = O - base.I32_wrap_i64(base.I64_ctz(R))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	*B(p.Add(a, u(aB))) = b(bX)
	*B(p.Add(a, u(aC))) = b(bW)
	bc = -1
	U = (T + bc) & T
	V = (R + bc) & R
	if V == 0 {
		d = V
		f = U
		goto c
	}
	if U != 0 {
		R = V
		T = U
		goto J
	}
	d = V
	f = U
c:
	ad = base.B2i32(d == 0)
	if d == 0 {
		goto K
	}
	aD = 0
L:
	A = O + aD
	if f == 0 {
		goto M
	}
	aE = 0
N:
	C = N + aE
	ae = A - C
	if 126 < ae {
		N = C
		am = d
		O = A
		an = f
		goto E
	}
	if f|d != 0 {
		goto D
	}
	aF = ae
	aG = ad
	aH = C
	bd = d
	aI = A
	goto m
K:
	aD = -64
	goto L
M:
	aE = 64
	goto N
o:
	bf = base.I64_extend_i32_u(D)
	bg = bf & 3
	if 4 <= u(D) {
		goto O
	}
	bh = 0
	aR = P
	ap = bh
	bl = bh
P:
	if bg == 0 {
		ar = ap
		goto e
	}
	af = aR
	bm = ap
	aq = bl
	bn = bg
Q:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bo = base.I64_extend_i32_u(base.B2i32(c <= b2))<<(uint(aq)%64) | bm
	bp = bn + -1
	if bp != 0 {
		af = af + 1
		bm = bo
		aq = aq + 1
		bn = bp
		goto Q
	}
	ar = bo
	goto e
O:
	bi = 0
	r = P
	bj = bi
	y = bi
R:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+3)), 0, 1))))
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))))
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+1)), 0, 1))))
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bk = base.I64_extend_i32_u(base.B2i32(c <= bY))<<(uint(y+3)%64) | (base.I64_extend_i32_u(base.B2i32(c <= bZ))<<(uint(y+2)%64) | (base.I64_extend_i32_u(base.B2i32(c <= b0))<<(uint(y+1)%64) | (base.I64_extend_i32_u(base.B2i32(c <= b1))<<(uint(y)%64) | bj)))
	aQ = r + 4
	ao = y + 4
	if ao != bf&2147483644 {
		r = aQ
		bj = bk
		y = ao
		goto R
	}
	aR = aQ
	ap = bk
	bl = ao
	goto P
q:
	bt = 0
	s = E
	bu = bt
	z = bt
S:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+-3)), 0, 1))))
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 1))))
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))))
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bv = base.I64_extend_i32_u(base.B2i32(b3 < c))<<(uint(z+3)%64) | (base.I64_extend_i32_u(base.B2i32(b4 < c))<<(uint(z+2)%64) | (base.I64_extend_i32_u(base.B2i32(b5 < c))<<(uint(z+1)%64) | (base.I64_extend_i32_u(base.B2i32(b6 < c))<<(uint(z)%64) | bu)))
	aU = s + -4
	at = z + 4
	if at != bq&2147483644 {
		s = aU
		bu = bv
		z = at
		goto S
	}
	aV = aU
	au = bv
	bw = at
	goto r
u:
	aY = F
	goto v
w:
	a0 = aT
	goto x
y:
	if h == 0 {
		al = ai
		goto f
	}
	G = ai
	ax = h
T:
	bE = -1
	bF = base.I64_clz(ax)
	bG = ax & (bE<<(uint(bF^63)%64) ^ bE)
	ak = aZ + -63 + base.I32_wrap_i64(bF)
	if G == ak {
		goto U
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, u(ak))) = b(cf)
	*B(p.Add(a, u(G))) = b(ce)
U:
	a2 = G + 1
	if base.B2i32(bG == 0) == 0 {
		G = a2
		ax = bG
		goto T
	}
	al = a2
	goto f
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a1, c, E, s, a2, a3, a4, a5, a6, a7, aa, F, G, ab, ac, ad i
	var ae, af, ag, K, l, ah, ai, aj, a8, a9, ak, al, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, g, t, bj, w, bk, bl, bm, bn, am, bo, bp i
	var an, ao, ap, bq, L, br, aq, N, x, O, ar, o, as, bs, bt, bu i
	var bv, at, bw, bx, au, P, Q, av, aw, ax, ay, az, aA, r, n, y i
	var aB, aC, aD, R, z, S, aE, q, by, aF, bz, bA, bB, bC, bD, T i
	var U, aG, aH, aI, aJ, aK, aL, V, W, aM, aN, aO, aP, aQ, aR, bE i
	var bF, bG, bH, bI, X, A, aS, aT, bJ, Y, bK, aU, bL, bM, bN, bO i
	var bP, bQ, d, Z, aV, aW, aX, aY, C, D, aZ, a0, bR, bS, bT, e i
	var f i
	var bU, bV, bW, bX j
	_, _, _, _, _, _, _, _, _, _ = a6, ba, bg, bm, bB, bG, bM, bN, bQ, bT
	a1 = m.G0
	c = a1 - 2112
	m.G0 = c
	E = -6
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	switch s + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		e = c
		f = E
	}
a:
	m.G0 = e + 2112
	return f
k:
	if l2 == 0 {
		d = c
		goto f
	}
	if l3 == 0 {
		d = c
		goto f
	}
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(bj)
	if l6&1 != 0 {
		goto c
	}
	w = Fn9359(m, 104356, c+376, c+560, 1032)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if w == 0 {
		goto o
	}
	if s != 1 {
		am = g
		goto p
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = bl
	bm = 0
	bV = *J(p.Add(a, base.MemoryEA(m, 0, 9720480, 8)))
	*J(p.Add(a, v(u(c))+544)) = bV
	bn = *I(p.Add(a, base.MemoryEA(m, 0, 9720488, 4)))
	*I(p.Add(a, v(u(c))+552)) = bn
	am = c + 544
p:
	bo = Fn9382(m, c+1600, 512, w)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo == 0 {
		goto g
	}
	an = c + 524
q:
	ao = 35
	ap = Fn9470(m, c+1600, ao)
	a = m.M
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if bq == ao {
		goto r
	}
	L = 0
s:
	if L == 0 {
		goto t
	}
	br = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(br)
t:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1600, 1))))
	if aq != 0 {
		goto u
	}
	o = c + 1600
h:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(as)
	bs = Fn9312(m, c+516, c+1600, as)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs <= 0 {
		goto d
	}
	bu = *I(p.Add(a, v(u(c))+516))
	if bu == 1 {
		goto v
	}
	bv = *I(p.Add(a, v(u(c))+520))
	au = bv
w:
	P = am
	Q = an
	av = 16
x:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aw != ax {
		goto y
	}
	ay = 1
	az = av + -1
	if az != 0 {
		P = P + ay
		Q = Q + ay
		av = az
		goto x
	}
	aA = 0
z:
	if aA != 0 {
		goto d
	}
	if au != t {
		goto d
	}
	r = o
	n = o + 1
l:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y != 0 {
		goto A
	}
	q = n
i:
	by = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(by)
	if 255 < r^-1+q {
		goto d
	}
	aF = q - r
	if aF == 0 {
		goto g
	}
	base.MemoryCopy(m, c+32, n, aF)
g:
	bB = Fn9357(m, w)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = i(*B(p.Add(a, v(u(c))+32)))
	if bD != 0 {
		goto e
	}
o:
	switch s + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
c:
	if l6&8 == 0 {
		goto D
	}
	e = c
	f = -2
	goto a
n:
	if u(l1) < 32 {
		e = c
		f = E
		goto a
	}
	aa = l0 + 8
	F = aa
	G = 9720480
	ab = 12
E:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ac != ad {
		goto F
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		F = F + ae
		G = G + ae
		ab = af
		goto E
	}
	ag = 0
G:
	if ag == 0 {
		goto H
	}
	K = 23
	l = c + 288
I:
	ah = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(l+3)), 0, 1))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(l+1)), 0, 1))) = b(ah)
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 1))))
	aj = 4
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ai)>>(uint(aj)%32)))), 9720496, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+2)), 0, 1))) = b(a8)
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai&15)), 9720496, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(a9)
	ak = l + aj
	al = K + -1
	if al != 7 {
		K = al
		l = ak
		goto I
	}
	ba = 0
	bb = i(*B(p.Add(a, base.MemoryEA(m, 0, 540093, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 1))) = b(bb)
	bU = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = bU
J:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = aa
	t = bi
	goto k
m:
	if u(l1) < 16 {
		e = c
		f = E
		goto a
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	a3 = i(*B(p.Add(a, v(u(l0))+6)))
	a4 = i(*B(p.Add(a, v(u(l0))+5)))
	a5 = i(*B(p.Add(a, v(u(l0))+4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a5
	*I(p.Add(a, v(u(c))+8)) = a4
	*I(p.Add(a, v(u(c))+4)) = a3
	*I(p.Add(a, u(c))) = a2
	a6 = Fn9424(m, c+288, 540060, c)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		g = l0 + 4
		t = 0
		goto k
	}
b:
	return 0
H:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	bd = i(*B(p.Add(a, v(u(l0))+22)))
	be = i(*B(p.Add(a, v(u(l0))+21)))
	bf = i(*B(p.Add(a, v(u(l0))+20)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = bf
	*I(p.Add(a, v(u(c))+24)) = be
	*I(p.Add(a, v(u(c))+20)) = bd
	*I(p.Add(a, v(u(c))+16)) = bc
	bg = Fn9424(m, c+288, 540060, c+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto J
F:
	ag = ac - ad
	goto G
f:
	Z = 0
	if l4 == Z {
		e = d
		f = Z
		goto a
	}
	if l5 == 0 {
		e = d
		f = Z
		goto a
	}
	aV = i(*H(p.Add(a, v(u(l0))+2)))
	aW = 8
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 571, 1))) = b(aX)
	*B(p.Add(a, v(u(d))+32)) = b(aX)
	aY = d + 571
	C = (aV<<(uint(aW)%32) | i(u(aV)>>(uint(aW)%32))) & 65535
K:
	D = aY + -1
	aZ = 10
	a0 = base.I32_div_u_s(C, aZ)
	bR = C - a0*aZ | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(bR)
	if 9 < u(C) {
		aY = D
		C = a0
		goto K
	}
	bS = Fn9478(m, D)
	a = m.M
	if u(bS) < u(l5) {
		goto L
	}
	e = d
	f = -12
	goto a
e:
	bP = Fn9478(m, c+32)
	a = m.M
	if u(bP) < u(l3) {
		goto M
	}
	e = c
	f = -12
	goto a
j:
	bN = 0
	bO = i(*H(p.Add(a, base.MemoryEA(m, 0, 61038, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(bO)
	bX = *J(p.Add(a, k[1]))
	*J(p.Add(a, v(u(c))+32)) = bX
	goto e
r:
	L = ap
	goto s
u:
	N = aq
	x = c + 1600
N:
	if N&255 == 32 {
		o = x
		goto h
	}
	if 4294967290 < u(base.I32_extend8_s(N)+-14) {
		o = x
		goto h
	}
	O = x + 1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ar != 0 {
		N = ar
		x = O
		goto N
	}
	o = O
	goto h
d:
	bz = Fn9382(m, c+1600, 512, w)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 0 {
		goto q
	}
	goto g
v:
	at = 0
	bw = *I(p.Add(a, v(u(c))+524))
	bW = *J(p.Add(a, base.MemoryEA(m, 0, 9720480, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bW
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 9720488, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+532)), 0, 4))) = bx
	*I(p.Add(a, v(u(c))+536)) = bw
	*I(p.Add(a, v(u(c))+520)) = at
	au = at
	goto w
y:
	aA = aw - ax
	goto z
O:
	R = y
	z = n + 0
P:
	if R&255 == 32 {
		q = z
		goto i
	}
	if 4294967290 < u(base.I32_extend8_s(R)+-14) {
		q = z
		goto i
	}
	S = z + 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if aE != 0 {
		R = aE
		z = S
		goto P
	}
	q = S
	goto i
A:
	aB = 1
	aC = r + aB
	aD = n + aB
	if y == 32 {
		r = aC
		n = aD
		goto l
	}
	if 4294967290 < u(base.I32_extend8_s(y)+-14) {
		r = aC
		n = aD
		goto l
	}
	goto O
B:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bF == 16777343 {
		goto j
	}
	goto c
C:
	T = g
	U = 9720528
	aG = 16
Q:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aH != aI {
		goto R
	}
	aJ = 1
	aK = aG + -1
	if aK != 0 {
		T = T + aJ
		U = U + aJ
		aG = aK
		goto Q
	}
	aL = 0
S:
	if aL == 0 {
		goto j
	}
	V = g
	W = 9720544
	aM = 12
T:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aN != aO {
		goto U
	}
	aP = 1
	aQ = aM + -1
	if aQ != 0 {
		V = V + aP
		W = W + aP
		aM = aQ
		goto T
	}
	aR = 0
V:
	if aR != 0 {
		goto c
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if bE != 16777343 {
		goto c
	}
	goto j
R:
	aL = aH - aI
	goto S
U:
	aR = aN - aO
	goto V
D:
	bG = Fn9309(m, s, g, c+32, 256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if t == 0 {
		goto e
	}
	bI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 571, 1))) = b(bI)
	X = c + 570
	A = t
W:
	aS = 10
	aT = base.I32_div_u_s(A, aS)
	bJ = A - aT*aS | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(bJ)
	Y = X + -1
	if 9 < u(A) {
		X = Y
		A = aT
		goto W
	}
	bK = 37
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(bK)
	aU = c + 32
	bL = Fn9478(m, aU)
	a = m.M
	bM = Fn9472(m, aU+bL, Y)
	a = m.M
	goto e
M:
	bQ = Fn9465(m, l2, c+32)
	a = m.M
	d = c
	goto f
L:
	bT = Fn9465(m, l4, D)
	a = m.M
	e = d
	f = 0
	goto a
}
func Fn9710(m *base.Module, l0 int32) {
	a := m.M
	var aq, b, ar, as, at, au, aa, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, c, aF, aG, l, ab, aH, n, ac, aI, o, q, aJ, r, ad, f i
	var ae, s, af, t, aK, w, x, aL, y, z, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, d, a0, a1, A, ag, a2, C, ah i
	var a3, D, E, a4, F, ai, g, aj, G, ak, H, a5, K, L, a6, N i
	var O, a7, a8, a9, ba, bb, bc, bd, be, e, bf, bg, P, al, bh, Q i
	var am, bi, R, S, bj, T, an, h, ao, U, ap, V, bk, W, X, bl i
	var Y, Z, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, bx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = au, aw, az, aC, aM, aP, aR, aU, aX, a8, bb, bd, bm, bp, br, bt
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = i(*B(p.Add(a, base.MemoryEA(m, 0, 17697932, 1))))
	if ar != 0 {
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704440, 1))))
	if as != 0 {
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704441, 1))))
	if at&1 != 0 {
		goto b
	}
	au = 0
	aa = *I(p.Add(a, k[2]))
	av = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if av != 1 {
		goto h
	}
	if aa == -1 {
		goto c
	}
	aw = Fn9639(m, 17902020, 1536363, 59)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, k[2]))
	if ay == -1 {
		goto c
	}
	az = Fn8117(m, 17902020, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, k[2]))
	if aB == -1 {
		goto c
	}
	aC = Fn9639(m, 17902020, 1475708, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	c = Fn9626(m, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	ab = Fn64572(m, aG, 65536, l, l)
	a = m.M
	if ab == l {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 0
i:
	aH = *I(p.Add(a, u(c)))
	n = 0
	ac = Fn64572(m, aH, 2, n, n)
	a = m.M
	if ac == n {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 15018
j:
	aI = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, aI, 512, o, o)
	a = m.M
	if q == o {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 6
	*I(p.Add(a, u(q))) = 224781
k:
	aJ = *I(p.Add(a, u(c)))
	r = 0
	ad = Fn64572(m, aJ, 128, r, r)
	a = m.M
	if ad == r {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 2624
l:
	f = 26
m:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 1))))
	if ae == 47 {
		goto e
	}
	if ae == 92 {
		goto e
	}
	s = -1
	af = f + s
	if af != s {
		f = af
		goto m
	}
	t = s
n:
	aK = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aK, 64, w, w)
	a = m.M
	if x == w {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 25 - t
	*I(p.Add(a, u(x))) = t + 517038
o:
	aL = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aL, 256, y, y)
	a = m.M
	if z == y {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 18
	*I(p.Add(a, u(z))) = 158334
p:
	aM = Fn9627(m, c, 15018, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto q
	}
	bt = Fn9629(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
h:
	if aa == -1 {
		goto d
	}
	aR = Fn9639(m, 17902020, 1536309, 53)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, k[2]))
	if aT == -1 {
		goto d
	}
	aU = Fn8117(m, 17902020, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, k[2]))
	if aW == -1 {
		goto d
	}
	aX = Fn9639(m, 17902020, 1475708, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	d = Fn9626(m, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = 0
	ag = Fn64572(m, a1, 65536, A, A)
	a = m.M
	if ag == A {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 0
r:
	a2 = *I(p.Add(a, u(d)))
	C = 0
	ah = Fn64572(m, a2, 2, C, C)
	a = m.M
	if ah == C {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 10910
s:
	a3 = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, a3, 512, D, D)
	a = m.M
	if E == D {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 6
	*I(p.Add(a, u(E))) = 224781
t:
	a4 = *I(p.Add(a, u(d)))
	F = 0
	ai = Fn64572(m, a4, 128, F, F)
	a = m.M
	if ai == F {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 2629
u:
	g = 26
v:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if aj == 47 {
		goto f
	}
	if aj == 92 {
		goto f
	}
	G = -1
	ak = g + G
	if ak != G {
		g = ak
		goto v
	}
	H = G
w:
	a5 = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, a5, 64, K, K)
	a = m.M
	if L == K {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 25 - H
	*I(p.Add(a, u(L))) = H + 517038
x:
	a6 = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, a6, 256, N, N)
	a = m.M
	if O == N {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 18
	*I(p.Add(a, u(O))) = 158334
y:
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 262799
	*I(p.Add(a, v(u(b))+4)) = 17818768
	*I(p.Add(a, u(b))) = a7
	a8 = Fn9627(m, d, 10910, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto z
	}
	bd = Fn9629(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = Fn9626(m, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = 0
	al = Fn64572(m, bg, 65536, P, P)
	a = m.M
	if al == P {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 0
A:
	bh = *I(p.Add(a, u(e)))
	Q = 0
	am = Fn64572(m, bh, 2, Q, Q)
	a = m.M
	if am == Q {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 15016
B:
	bi = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, bi, 512, R, R)
	a = m.M
	if S == R {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 6
	*I(p.Add(a, u(S))) = 224781
C:
	bj = *I(p.Add(a, u(e)))
	T = 0
	an = Fn64572(m, bj, 128, T, T)
	a = m.M
	if an == T {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 2630
D:
	h = 26
E:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if ao == 47 {
		goto g
	}
	if ao == 92 {
		goto g
	}
	U = -1
	ap = h + U
	if ap != U {
		h = ap
		goto E
	}
	V = U
F:
	bk = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bk, 64, W, W)
	a = m.M
	if X == W {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 25 - V
	*I(p.Add(a, u(X))) = V + 517038
G:
	bl = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, bl, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 18
	*I(p.Add(a, u(Z))) = 158334
H:
	bm = Fn9627(m, e, 15016, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto I
	}
	br = Fn9629(m, e)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		goto b
	}
a:
	return
e:
	t = f
	goto n
q:
	aO = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn9629(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
f:
	H = g
	goto w
z:
	ba = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
g:
	V = h
	goto F
I:
	bo = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = Fn9629(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
}
func Fn9909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, ao, e, O, P, ap, aq, ar, Q, R, as, at, au, av, w, j i
	var S, aw, ax, x, ay, y, T, o, q, U, az, aA, aB, aC, aD, V i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, z, A, C, D, aO i
	var E, r, s, W, aP, aQ, aR, f, X, Y, Z, aa, ab, ac, g, F i
	var ad, ae, af, ag, ah, ai, d, aj, aS, aT, ak, aU, aV, aW, aX, aY i
	var aZ, al, a0, am, a1, a2, t, a3, an, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, G, be, l, bf, bg, bh, bi, bj, K, bk, L, N, bl i
	var bm, c i
	n = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 242, 1))) = b(n)
	*H(p.Add(a, v(u(l0))+240)) = h(n)
	O = 1
	*I(p.Add(a, v(u(l0))+80)) = O
	P = *I(p.Add(a, v(u(l0))+128))
	if P == n {
		goto n
	}
	ap = *I(p.Add(a, v(u(l0))+116))
	aq = Fn12008(m, l1, P, ap, 15)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		c = O
		goto a
	}
n:
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 84, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	w = n
	j = au
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+4+w)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 84, 4)))
	x = m.T0[ax].(func(*base.Module, i) i)(m, S)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if j != x {
		goto p
	}
	q = j
q:
	U = w + 4
	if U != 8 {
		w = U
		j = q
		goto o
	}
	*I(p.Add(a, v(u(l0))+176)) = q
	if q != 0 {
		goto r
	}
	az = *I(p.Add(a, v(u(l0))+116))
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 664, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	V = 1
	aE = Fn13022(m, l0+164, aC, az, 3, 7, V, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		c = 1
		goto a
	}
r:
	aG = *I(p.Add(a, v(u(l0))+128))
	aH = *I(p.Add(a, v(u(l0))+116))
	aI = Fn12049(m, aG, aH, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		c = 1
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+128))
	aL = *I(p.Add(a, v(u(l0))+116))
	Fn12050(m, aK, aL, 208778)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	aN = *I(p.Add(a, v(u(l0))+176))
	if aN != 0 {
		goto f
	}
	z = 0
	A = z
	C = z
	D = z
s:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k+A)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 98, 1))))
	if 18 < u(E) {
		goto g
	}
	if i(1)<<(uint(E)%32)&414848 == 0 {
		goto g
	}
	r = C + 1
	s = D
t:
	W = A + 4
	if W != 12 {
		A = W
		C = r
		D = s
		goto s
	}
	if s+r != 3 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+176)) = 2
	if s != 3 {
		goto v
	}
	aP = 1
	*B(p.Add(a, v(u(l0))+242)) = b(aP)
	c = 0
a:
	m.G0 = e + 16
	return c
b:
	return 0
p:
	y = 3
	if j == y {
		o = y
		goto c
	}
	if x == 3 {
		o = y
		goto c
	}
	switch j + -2 {
	case 0, 2:
		goto w
	default:
		o = 1
	}
c:
	q = o
	goto q
w:
	if (x+-2)&-3 != 0 {
		goto x
	}
	T = 4
y:
	o = T
	goto c
x:
	T = 1
	goto y
f:
	d = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 280, 4)))
	ak = m.T0[aT].(func(*base.Module, i) i)(m, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 116, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, ak)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 1 {
		c = d
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	if al == 24 {
		c = d
		goto a
	}
	if al == 102 {
		c = d
		goto a
	}
	a0 = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 280, 4)))
	t = m.T0[a2].(func(*base.Module, i) i)(m, am)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 236, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, an)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		c = d
		goto a
	}
	a8 = *I(p.Add(a, v(u(l0))+116))
	a9 = Fn9819(m, l1, t, a8+4, e+15)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto h
	}
	bb = *I(p.Add(a, v(u(l0))+116))
	bc = Fn9819(m, l1, t, bb+8, e+14)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(l0))+116))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 98, 1))))
	if 19 < u(l) {
		goto i
	}
	if i(1)<<(uint(l)%32)&949376 == 0 {
		goto i
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if bf != 0 {
		goto d
	}
	bg = i(*B(p.Add(a, v(u(e))+14)))
	if bg&1 != 0 {
		goto d
	}
e:
	if 19 < u(l) {
		c = d
		goto a
	}
	if i(1)<<(uint(l)%32)&949376 == 0 {
		c = d
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 98, 1))))
	if 19 < u(K) {
		c = d
		goto a
	}
	if i(1)<<(uint(K)%32)&949376 == 0 {
		c = d
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 98, 1))))
	if 19 < u(L) {
		c = d
		goto a
	}
	if i(1)<<(uint(L)%32)&949376 == 0 {
		c = d
		goto a
	}
	if l == 13 {
		c = d
		goto a
	}
	if K == 13 {
		c = d
		goto a
	}
	if L == 13 {
		c = d
		goto a
	}
	N = i(*B(p.Add(a, v(u(t))+98)))
	if 18 < u(N) {
		c = d
		goto a
	}
	if i(1)<<(uint(N)%32)&414848 != 0 {
		goto z
	}
	if N != 11 {
		c = d
		goto a
	}
	bl = 1
	*B(p.Add(a, v(u(l0))+242)) = b(bl)
	c = d
	goto a
g:
	r = C
	s = D + base.B2i32(E == 11)
	goto t
u:
	if r < 1 {
		goto f
	}
	aR = 1
	*B(p.Add(a, v(u(l0))+240)) = b(aR)
	f = l0 + 248
	X = k + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = 0
	*I(p.Add(a, v(u(f))+4)) = X
	*I(p.Add(a, u(f))) = k
	*I(p.Add(a, v(u(f))+16)) = l0
	Y = 4318
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4))) = Y
	*I(p.Add(a, v(u(f))+108)) = Y
	*I(p.Add(a, v(u(f))+12)) = 0
	*I(p.Add(a, v(u(f))+8)) = 4319
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 98, 1))))
	if 19 < u(aa) {
		goto j
	}
	if i(1)<<(uint(aa)%32)&949376 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(Z))+88)) = 2
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 98, 1))))
	if 19 < u(ac) {
		goto k
	}
	if i(1)<<(uint(ac)%32)&949376 == 0 {
		goto k
	}
	*I(p.Add(a, v(u(ab))+88)) = 2
k:
	g = l0 + 368
	F = *I(p.Add(a, v(u(l0))+116))
	ad = F + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = 0
	*I(p.Add(a, v(u(g))+4)) = ad
	*I(p.Add(a, u(g))) = F
	*I(p.Add(a, v(u(g))+16)) = l0
	ae = 4318
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4))) = ae
	*I(p.Add(a, v(u(g))+108)) = ae
	*I(p.Add(a, v(u(g))+12)) = 0
	*I(p.Add(a, v(u(g))+8)) = 4319
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 98, 1))))
	if 19 < u(ag) {
		goto l
	}
	if i(1)<<(uint(ag)%32)&949376 == 0 {
		goto l
	}
	*I(p.Add(a, v(u(af))+88)) = 2
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 98, 1))))
	if 19 < u(ai) {
		goto m
	}
	if i(1)<<(uint(ai)%32)&949376 == 0 {
		goto m
	}
	*I(p.Add(a, v(u(ah))+88)) = 2
m:
	c = 0
	goto a
v:
	aQ = 1
	*B(p.Add(a, v(u(l0))+241)) = b(aQ)
	c = 0
	goto a
h:
	c = 1
	goto a
d:
	*I(p.Add(a, v(u(l0))+176)) = 2
	goto e
i:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if bh != 1 {
		goto e
	}
	bi = i(*B(p.Add(a, v(u(e))+14)))
	if bi&1 == 0 {
		goto e
	}
	goto d
z:
	bm = 1
	*B(p.Add(a, v(u(l0))+241)) = b(bm)
	c = d
	goto a
}
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ah, c, f, ai, q, aj, ak, al, r, am, s, an, ao, t, ap i
	var aq, w, ar, as, at, au, x, av, aw, ax, ay, y, az, aA, g, aB i
	var aC, z, aD, aE, l, aF, aG, A, aH, aI, n, aJ, aK, aL, aM, C i
	var aN, aO, aP, aQ, aR, aS, D, aT, aU, aV, aW, e, aX, aY, E, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, bb, bc, bd, be i
	var bf, G, bg, bh, bi, bj, o, H, K, bk, bl, L, N, O, bm, bn i
	var P, Q, bo, R, S, bp, bq, br, bs, bt, T, bu, bv, U, bw, V i
	var bx, by, W, bz, bA, X, bB, bC, Y, bD, Z, aa, bE, ab, bF, bG i
	var ac, bH, bI, ad, bJ, bK, ae, bL, bM, af, bN i
	var h, bO, bP, bQ, bR, bS, ag, bT, bU j
	_, _, _, _, _ = aM, aX, a2, a4, a6
	d = 0
	h = 0
	ah = m.G0
	c = ah - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(d)
	*I(p.Add(a, v(u(c))+168)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+164)) = f
	*J(p.Add(a, v(u(c))+156)) = h
	*B(p.Add(a, v(u(c))+152)) = b(d)
	*I(p.Add(a, v(u(c))+148)) = d
	*I(p.Add(a, v(u(c))+144)) = f
	*J(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+124)) = f
	*J(p.Add(a, v(u(c))+116)) = h
	*B(p.Add(a, v(u(c))+112)) = b(d)
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+104)) = f
	*J(p.Add(a, v(u(c))+96)) = h
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	bO = m.T0[ak].(func(*base.Module, i) j)(m, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		U = d
		goto c
	}
	r = 0
	*B(p.Add(a, v(u(c))+92)) = b(r)
	*I(p.Add(a, v(u(c))+88)) = r
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	am = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 144, 4)))
	t = m.T0[ao].(func(*base.Module, i, i) i)(m, s, c+76)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 132, 4)))
	bP = m.T0[as].(func(*base.Module, i) j)(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 132, 4)))
	bQ = m.T0[aw].(func(*base.Module, i) j)(m, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+64)) = bQ
	ay = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 144, 4)))
	g = m.T0[aA].(func(*base.Module, i, i) i)(m, y, c+156)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 144, 4)))
	l = m.T0[aE].(func(*base.Module, i, i) i)(m, z, c+136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 144, 4)))
	n = m.T0[aI].(func(*base.Module, i, i) i)(m, A, c+116)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	aK = Fn11009(m, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aN = *I(p.Add(a, k[4]))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, C, aN, aK)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
	if aQ == 0 {
		goto b
	}
	aS = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 132, 4)))
	bR = m.T0[aU].(func(*base.Module, i) j)(m, D)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aW+384)), 0, 4)))
	aX = Fn27284(m, bP, c+24, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	bS = m.T0[a0].(func(*base.Module, i, i, i) j)(m, E, c+24, c+23)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn11009(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn11009(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn11009(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	switch a8 + -9 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	a9 = *I(p.Add(a, v(u(e))+1024))
	K = a9
g:
	L = K
	N = 0
h:
	O = 0
	if t == O {
		P = O
		goto i
	}
	bm = Fn11009(m, t)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = bm
i:
	*J(p.Add(a, v(u(c))+8)) = bS
	Q = 8
	ag = Fn11677(m, L+1184, e, g, l, n, N, bR, P, 0, c+Q, c+64, Q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	R = 0
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	S = *I(p.Add(a, v(u(e))+1764))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i, i, j))(m, S, l1, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aa = R
j:
	bE = i(*B(p.Add(a, v(u(c))+92)))
	if bE != 1 {
		goto k
	}
	ab = 0
	*I(p.Add(a, v(u(c))+88)) = ab
	*B(p.Add(a, v(u(c))+92)) = b(ab)
	bF = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bF)
	a = m.M
k:
	bG = i(*B(p.Add(a, v(u(c))+112)))
	if bG != 1 {
		goto l
	}
	ac = 0
	*I(p.Add(a, v(u(c))+108)) = ac
	*B(p.Add(a, v(u(c))+112)) = b(ac)
	bH = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, bH)
	a = m.M
l:
	bI = i(*B(p.Add(a, v(u(c))+132)))
	if bI != 1 {
		goto m
	}
	ad = 0
	*I(p.Add(a, v(u(c))+128)) = ad
	*B(p.Add(a, v(u(c))+132)) = b(ad)
	bJ = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bJ)
	a = m.M
m:
	bK = i(*B(p.Add(a, v(u(c))+152)))
	if bK != 1 {
		goto n
	}
	ae = 0
	*I(p.Add(a, v(u(c))+148)) = ae
	*B(p.Add(a, v(u(c))+152)) = b(ae)
	bL = *I(p.Add(a, v(u(c))+136))
	Fn9058(m, bL)
	a = m.M
n:
	bM = i(*B(p.Add(a, v(u(c))+172)))
	if bM != 1 {
		goto o
	}
	af = 0
	*I(p.Add(a, v(u(c))+168)) = af
	*B(p.Add(a, v(u(c))+172)) = b(af)
	bN = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bN)
	a = m.M
o:
	m.G0 = c + 176
	return aa
b:
	Z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	aa = Z
	goto j
c:
	bw = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if U&1 == 0 {
		goto p
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = V
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(V)
	bx = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, bx)
	a = m.M
p:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if by != 1 {
		goto q
	}
	W = 0
	*I(p.Add(a, v(u(c))+128)) = W
	*B(p.Add(a, v(u(c))+132)) = b(W)
	bz = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bz)
	a = m.M
q:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if bA != 1 {
		goto r
	}
	X = 0
	*I(p.Add(a, v(u(c))+148)) = X
	*B(p.Add(a, v(u(c))+152)) = b(X)
	bB = *I(p.Add(a, v(u(c))+136))
	Fn9058(m, bB)
	a = m.M
r:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))))
	if bC != 1 {
		goto s
	}
	Y = 0
	*I(p.Add(a, v(u(c))+168)) = Y
	*B(p.Add(a, v(u(c))+172)) = b(Y)
	bD = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bD)
	a = m.M
s:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	return 0
a:
	bs = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if bt != 1 {
		goto t
	}
	T = 0
	*I(p.Add(a, v(u(c))+88)) = T
	*B(p.Add(a, v(u(c))+92)) = b(T)
	bu = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, bu)
	a = m.M
	*J(p.Add(a, v(u(c))+76)) = 0
t:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	U = bv
	goto c
u:
	bk = Fn11009(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	L = H
	N = bk
	goto h
d:
	H = *I(p.Add(a, v(u(e))+1024))
	if o != 0 {
		goto u
	}
	K = H
	goto g
e:
	bf = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 144, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, G, c+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = bi
	goto d
f:
	ba = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 144, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, F, c+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = bd
	goto d
}
func Fn12098(m *base.Module, l0 int32) int64 {
	a := m.M
	var eb, c, ec, bs, ed, ee, ef, eg, eh, bt, ei, ej, ek, el, bu, em i
	var bv, en, eo, ay, ep, eq, er, bw, es, bx, et, eu, ev, ew, af, ex i
	var by, ey, bz, ez, eA, az, eB, eC, eD, bA, eE, eF, eG, eH, ag, eI i
	var bB, bC, bD, eJ, bE, eK, bF, aA, bG, eL, bH, eM, bI, bJ, eN, bK i
	var eO, eP, ah, eQ, eR, eS, ai, d, y, bL, eT, bM, bN, K, aB, t i
	var f, eU, bO, eV, bP, C, g, bQ, V, L, l, aC, aD, q, bR, bS i
	var aE, bT, aF, bU, aG, eW, eX, bV, bW, bX, bY, bZ, eY, x, b0, z i
	var b1, aj, b2, aH, eZ, b3, b4, e0, aI, e1, b5, O, b6, b7, aJ, ak i
	var e2, D, b8, aK, b9, ca, cb, cc, cd, ce, cf, aL, P, al, e3, cg i
	var ch, ci, e4, aM, cj, ck, cl, cm, aN, W, cn, e5, aO, aP, am, co i
	var aQ, cp, aR, aS, e6, an, cq, aT, cr, cs, ct, cu, cv, cw, aU, X i
	var Y, Q, cx, cy, e7, e8, cz, cA, ao, ap, aq, e9, fa, fb, aV, e i
	var E, cB, fc, cC, cD, N, aW, w, n, fd, cE, fe, cF, F, h, cG i
	var Z, ff, o, cH, aX, r, cI, cJ, aY, cK, aZ, cL, a0, fg, fh, cM i
	var cN, cO, cP, cQ, fi, G, cR, A, cS, a1, cT, a2, fj, cU, cV, cW i
	var fk, cX, aa, cY, fl, a3, a4, fm, H, cZ, a5, c0, c1, c2, c3, c4 i
	var c5, c6, a6, R, ar, fn, c7, c8, c9, fo, a7, da, db, dc, dd, ab i
	var fp, a8, as, a9, de, ba, bb, fq, bc, df, dg, dh, di, dj, dk, dl i
	var ac, S, dm, dn, fr, fs, do, dp, at, au, ft, dq, dr, bd, ds, dt i
	var du, dv, dw, dx, be, dy, fu, dz, bf, dA, T, dB, dC, bg, dD, bh i
	var dE, bi, fv, fw, bj, bk, dF, dG, bl, dH, fx, dI, bm, dJ, dK, fy i
	var fz, fA, dL, fB, fC, dM, fD, fE, fF, fG, dN, fH, fI, fJ, dO, dP i
	var fK, dQ, dR, fL, fM, dS, fN, dT, fO, dU, fP, fQ, fR, dV, fS, fT i
	var dW, fU, fV, dX, fW, fX, av, dY, fY, bn, dZ, bo, bp, d0, d1, aw j
	var d2, d3, ax, d4, fZ, ad, U, d5, d6, d7, bq, d8, d9, br, ae, ea j
	var s j
	_, _, _, _, _, _ = e3, e4, e9, ff, fn, fo
	eb = m.G0
	c = eb - 288
	m.G0 = c
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 84, 4)))
	ef = m.T0[ee].(func(*base.Module, i) i)(m, bs)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 2 {
		goto I
	}
	eh = *I(p.Add(a, v(u(l0))+116))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 4, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 84, 4)))
	ek = m.T0[ej].(func(*base.Module, i) i)(m, bt)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 2 {
		goto J
	}
I:
	bu = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = bu
	*I(p.Add(a, v(u(c))+184)) = 9
	*B(p.Add(a, v(u(c))+188)) = b(bu)
	*J(p.Add(a, v(u(c))+176)) = 1
	*I(p.Add(a, v(u(c))+192)) = c + 196
	em = *I(p.Add(a, v(u(l0))+116))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 152, 4)))
	ay = m.T0[eo].(func(*base.Module, i, i) i)(m, bv, c+176)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *I(p.Add(a, v(u(l0))+116))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 0, 4)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(er)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(bw)
	dW = 0
	if bw != 0 {
		s = dW
		goto b
	}
	es = m.G1
	bx = es + 384
	et = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 8964, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 72, 4)))
	if ev != 3 {
		goto K
	}
	ew = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ew)
	s = dW
b:
	m.G0 = c + 288
	return s
f:
	s = 0
	goto b
J:
	fC = *I(p.Add(a, v(u(l0))+116))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(fC)), 0, 4)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 132, 4)))
	ad = m.T0[fE].(func(*base.Module, i) j)(m, dM)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *I(p.Add(a, v(u(l0))+116))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 4, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 132, 4)))
	U = m.T0[fI].(func(*base.Module, i) j)(m, dN)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	dO = *I(p.Add(a, v(u(l0))+116))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 4)))
	fK = i(*B(p.Add(a, base.MemoryEA(m, v(u(dP)), 106, 1))))
	if fK != 0 {
		goto L
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 4, 4)))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(dR)
	if dR != 0 {
		s = 0
		goto b
	}
	d5 = 0
	if U != d5 {
		goto M
	}
	Fn12026(m, l0)
	a = m.M
	fL = m.ExcPending
	if fL == 0 {
		s = d5
		goto b
	}
a:
	return 0
K:
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(ay+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = fU
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	*J(p.Add(a, v(u(c))+120)) = fV
	af = 20
N:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ay+af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120+af)), 0, 4))) = ex
	by = af + 4
	if by != 56 {
		af = by
		goto N
	}
	*I(p.Add(a, v(u(c))+136)) = c + 140
	ey = *I(p.Add(a, v(u(l0))+116))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 4, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 152, 4)))
	az = m.T0[eA].(func(*base.Module, i, i) i)(m, bz, c+176)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(l0))+116))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 4, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(eD)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(bA)
	dX = 0
	if bA != 0 {
		s = dX
		goto b
	}
	eE = *I(p.Add(a, u(bx)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 8964, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 72, 4)))
	if eG == 3 {
		eH = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(eH)
		s = dX
		goto b
	}
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(az+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = fW
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = fX
	ag = 20
O:
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(az+ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64+ag)), 0, 4))) = eI
	bB = ag + 4
	if bB != 56 {
		ag = bB
		goto O
	}
	*I(p.Add(a, v(u(c))+80)) = c + 84
	bC = c + 176
	bD = 0
	eJ = Fn52040(m, c+120, c+64, bC, bD, bD)
	a = m.M
	bE = Fn28811(m, bC, 26, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if bE&2 == 0 {
		goto P
	}
	*I(p.Add(a, v(u(c))+176)) = 65
	bF = *I(p.Add(a, v(u(c))+192))
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4))) = 99
	aA = 4
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+aA)), 0, 4))) = 999999999
	bG = aA + 4
	if bG != 32 {
		aA = bG
		goto Q
	}
	*I(p.Add(a, v(u(c))+180)) = 0
P:
	if bE == 4 {
		goto R
	}
	eL = i(*B(p.Add(a, v(u(c))+188)))
	if eL != 1 {
		goto w
	}
	bH = *I(p.Add(a, v(u(c))+192))
	eM = *I(p.Add(a, v(u(c))+176))
	bI = 8
	bJ = 9
	eN = base.I32_div_s(eM+bI, bJ)
	bK = 2
	eO = *I(p.Add(a, v(u(c))+180))
	eP = base.I32_div_s(eO+bI, bJ)
	ah = bH
S:
	if u(bH+eN<<(uint(bK)%32)+eP<<(uint(bK)%32)) <= u(ah) {
		goto T
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if eQ == 0 {
		ah = ah + 4
		goto S
	}
w:
	ai = 0
	*I(p.Add(a, v(u(c))+28)) = ai
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(ai)
	*J(p.Add(a, v(u(c))+8)) = 1
	d = c + 8
	*I(p.Add(a, v(u(c))+24)) = c + 28
	y = c + 176
	bL = base.I32_div_s(i(1), i(9))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bM = 8
	bN = 9
	K = base.I32_div_s(eT+bM, bN)
	aB = *I(p.Add(a, u(y)))
	t = base.I32_div_s(aB+bM, bN)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch ai {
	case 0:
		goto U
	case 1, 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
		C = 0
	}
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bQ = f - t
	V = t + bL
	L = base.B2i32(f < V)
	if f < V {
		goto Y
	}
	l = ai
Z:
	if -1 < l+aB {
		goto aa
	}
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aC
	*B(p.Add(a, v(u(d))+12)) = b(aC)
	*J(p.Add(a, u(d))) = 1
	aq = aC
l:
	e9 = Fn28811(m, y, 30, aq)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = i(*B(p.Add(a, v(u(l0))+107)))
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = aV
	e = c + 232
	*I(p.Add(a, v(u(c))+248)) = c + 252
	*I(p.Add(a, v(u(c))+240)) = 9
	*B(p.Add(a, v(u(c))+244)) = b(aV)
	*J(p.Add(a, v(u(c))+232)) = 1
	E = c + 8
	cB = base.I32_div_s(i(1), i(9))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	cC = 8
	cD = 9
	N = base.I32_div_s(fc+cC, cD)
	aW = *I(p.Add(a, u(E)))
	w = base.I32_div_s(aW+cC, cD)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto ab
	case 1, 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	default:
		F = 0
	}
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cG = n - w
	Z = w + cB
	ff = base.B2i32(n < Z)
	if n < Z {
		goto af
	}
	o = aV
ag:
	if -1 < o+aW {
		goto ah
	}
	cH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = cH
	*B(p.Add(a, v(u(e))+12)) = b(cH)
	*J(p.Add(a, u(e))) = 1
m:
	if fb != 1 {
		goto ai
	}
	au = c + 232
	ft = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 1))))
	if ft != 0 {
		bo = 0
		goto n
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	dr = *I(p.Add(a, u(au)))
	if 1 <= dr {
		goto aj
	}
	dv = dq
	dZ = 0
ak:
	*J(p.Add(a, u(c))) = dZ
	dw = 0
	dx = *I(p.Add(a, v(u(au))+4))
	if dx < 1 {
		bf = dw
		goto o
	}
	be = dv
	dy = dx + 9
al:
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if fu == 0 {
		goto am
	}
	dA = 1
an:
	dK = dA
ao:
	fy = Fn28811(m, c+8, 30, dK)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if u(fy) < 2 {
		goto ap
	}
	fA = i(*B(p.Add(a, v(u(l0))+107)))
	if fA != 0 {
		goto aq
	}
	dL = 774777
ar:
	Fn13471(m, l0, dL)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
ap:
	fZ = *J(p.Add(a, u(c)))
	s = fZ
	goto b
T:
	eS = 0
	*B(p.Add(a, v(u(c))+188)) = b(eS)
	goto w
R:
	Fn12026(m, l0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto f
U:
	C = 10
	goto g
X:
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 1))))
	if eV != 0 {
		goto as
	}
	bP = 10
at:
	C = bP
	goto g
W:
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 1))))
	if eU != 0 {
		goto au
	}
	bO = 0
av:
	C = bO
	goto g
V:
	C = 5
	goto g
au:
	bO = 10
	goto av
as:
	bP = 0
	goto at
aa:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if f < V {
		goto aw
	}
	q = bL
ax:
	if d == y {
		bW = aD
		goto ay
	}
	if q < K {
		goto az
	}
	bR = q
aA:
	bS = 2
	aE = bR<<(uint(bS)%32) + t<<(uint(bS)%32)
	if aE < 1 {
		goto aB
	}
	bT = aE + aD
	aF = aE + g + -4
aC:
	bU = -4
	aG = bT + bU
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = eW
	if u(aD) < u(aG) {
		bT = aG
		aF = aF + bU
		goto aC
	}
aB:
	eX = i(*B(p.Add(a, v(u(y))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(eX)
	if f < t {
		goto aD
	}
	bV = t
aE:
	*I(p.Add(a, u(d))) = bV * 9
	bW = g
ay:
	if q <= K {
		goto aF
	}
	if f < V {
		goto aG
	}
	bX = V
aH:
	bY = (bX - (t + K)) << 2
	if bY == 0 {
		ao = L
		ap = l
		goto p
	}
	bZ = 2
	base.MemoryFill(m, g+t<<(uint(bZ)%32)+K<<(uint(bZ)%32), i(0), bY)
	ao = L
	ap = l
p:
	*I(p.Add(a, v(u(d))+4)) = ap
	aq = ao
	goto l
Y:
	l = bQ * 9
	goto Z
aw:
	q = bQ
	goto ax
az:
	bR = K
	goto aA
aD:
	bV = f
	goto aE
aF:
	eY = *I(p.Add(a, v(u(y))+4))
	if eY <= l {
		ao = L
		ap = l
		goto p
	}
	x = q + t
	b0 = x<<2 + -4
	z = g + b0
	b1 = q * 9
	if l != b1 {
		goto aI
	}
	aj = bW + b0
	if C == 5 {
		goto aJ
	}
	if C != 0 {
		goto c
	}
	b2 = K - q
	if b2 < 1 {
		goto c
	}
	aH = aj + b2<<2
aK:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if eZ != 0 {
		goto x
	}
	b3 = aH + -4
	if u(b3) <= u(aj) {
		goto c
	}
	aH = b3
	goto aK
aG:
	bX = f
	goto aH
i:
	if K <= q {
		goto q
	}
	if u(aB+16) < 17 {
		goto aL
	}
	b8 = x
aM:
	if l != 0 {
		goto aN
	}
	aK = b8
aO:
	if f <= aK {
		goto q
	}
	b9 = 2
	ca = aK << (uint(b9) % 32)
	cb = g + ca
	cc = cb + 4
	cd = f<<(uint(b9)%32) + g
	if u(cd) < u(cc) {
		goto aP
	}
	ce = cd
aQ:
	cf = (g^-1-ca+ce)&-4 + 4
	if cf == 0 {
		goto q
	}
	base.MemoryFill(m, cb, i(0), cf)
q:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if 999999999 < aL {
		goto aR
	}
	if aL != 0 {
		X = D
		Y = L
		Q = l
		goto d
	}
	aR = D
aS:
	if aR == g {
		goto aT
	}
	aS = aR + -4
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if e6 != 0 {
		X = aS
		Y = L
		Q = l
		goto d
	}
	aR = aS
	goto aS
y:
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = e2 + 1
	D = z
	goto i
x:
	if 1 <= x {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 1000000000
	D = z + 4
	goto i
aI:
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u((b1+(l^-1))<<2+i(k[5]))), 0, 4)))
	O = base.I32_div_s(e1, b5)
	b6 = 10
	b7 = base.I32_div_s(O, b6)
	aJ = O - b7*b6
	if C < aJ {
		goto aU
	}
	if C != 5 {
		ak = O
		goto r
	}
	if aJ != 5 {
		ak = O
		goto r
	}
	if b7&1 == 0 {
		ak = O
		goto r
	}
aU:
	ak = O + 10
r:
	*I(p.Add(a, u(z))) = (ak - aJ) * b5
	D = z
	goto i
c:
	if q != 0-t {
		D = z
		goto i
	}
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aI
	*B(p.Add(a, v(u(d))+12)) = b(aI)
	*J(p.Add(a, u(d))) = 1
	aq = aI
	goto l
aJ:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if 599999999 < b4 {
		goto x
	}
	if 99999999 < u(b4+-500000000) {
		goto c
	}
	if x < 1 {
		goto c
	}
	e0 = i(*B(p.Add(a, u(aj))))
	if e0&1 != 0 {
		goto y
	}
	goto c
aL:
	b8 = 1
	goto aM
aN:
	aK = x
	goto aO
aP:
	ce = cc
	goto aQ
d:
	cx = *I(p.Add(a, u(d)))
	cy = base.I32_rem_s(cx, i(9))
	if cy == 0 {
		goto z
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(cy<<2+i(k[5]))), 0, 4)))
	if e7 < e8 {
		goto z
	}
	*I(p.Add(a, u(d))) = cx + 1
z:
	cz = 0
	if cz < Q {
		goto aV
	}
	cA = cz
aW:
	ao = Y
	ap = cA
	goto p
aR:
	*I(p.Add(a, u(D))) = aL + -1000000000
	P = D + -4
aX:
	if u(P) < u(g) {
		goto aY
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	e3 = base.B2i32(999999998 < al)
	if 999999998 < al {
		goto aZ
	}
	cg = 1
a0:
	*I(p.Add(a, u(P))) = cg + al
	if 999999998 < al {
		P = P + -4
		goto aX
	}
	X = P + 0
	Y = L
	Q = l
	goto d
aY:
	ch = t << 2
	ci = q + -1
	e4 = base.B2i32(x < f)
	if x < f {
		goto a1
	}
	aM = ci
a2:
	cj = 0
	if cj < aM {
		goto a3
	}
	ck = cj
a4:
	cl = ck << 2
	cm = g + ch + cl
	if x < f {
		goto a5
	}
	aN = 1
a6:
	if 1 <= cl+ch {
		goto a7
	}
	am = cm
	co = aN
a8:
	if x < f {
		goto a9
	}
	aQ = ci * 9
ba:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 1
	cp = *I(p.Add(a, u(d)))
	if cp < f*9 {
		goto bb
	}
	X = am
	Y = 2
	Q = aQ
	goto d
aZ:
	cg = -999999999
	goto a0
a1:
	aM = q
	goto a2
a3:
	ck = aM
	goto a4
a5:
	aN = L
	goto a6
a7:
	W = cm
	cn = aN
bc:
	if u(g+f<<2) <= u(W) {
		aO = 2
		goto bd
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(W+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = e5
	aO = cn
bd:
	aP = W + -4
	if u(g) < u(aP) {
		W = aP
		cn = aO
		goto bc
	}
	am = aP
	co = aO
	goto a8
a9:
	aQ = l
	goto ba
bb:
	*I(p.Add(a, u(d))) = cp + 1
	X = am
	Y = co
	Q = aQ
	goto d
aT:
	an = 0
	*B(p.Add(a, v(u(d))+12)) = b(an)
	*I(p.Add(a, u(d))) = 1
	if an < l {
		goto be
	}
	cq = an
bf:
	*I(p.Add(a, v(u(d))+4)) = cq
	if q < 0 {
		aU = an
		goto A
	}
	aT = 0
	cr = 2
	cs = x << (uint(cr) % 32)
	ct = t << (uint(cr) % 32)
	cu = cs - ct
	if u(g-ct+cs) < u(cu) {
		goto bg
	}
	cv = cu
bh:
	cw = cv + 4
	if cw == 0 {
		aU = aT
		goto A
	}
	base.MemoryFill(m, g, i(0), cw)
	aU = aT
A:
	aq = aU
	goto l
be:
	cq = l
	goto bf
bg:
	cv = aT
	goto bh
aV:
	cA = Q
	goto aW
ab:
	F = 10
	goto h
ae:
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))))
	if fe != 0 {
		goto bi
	}
	cF = 10
bj:
	F = cF
	goto h
ad:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))))
	if fd != 0 {
		goto bk
	}
	cE = 0
bl:
	F = cE
	goto h
ac:
	F = 5
	goto h
bk:
	cE = 10
	goto bl
bi:
	cF = 0
	goto bj
ah:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if n < Z {
		goto bm
	}
	r = cB
bn:
	if e == E {
		cN = aX
		goto bo
	}
	if r < N {
		goto bp
	}
	cI = r
bq:
	cJ = 2
	aY = cI<<(uint(cJ)%32) + w<<(uint(cJ)%32)
	if aY < 1 {
		goto br
	}
	cK = aY + aX
	aZ = aY + h + -4
bs:
	cL = -4
	a0 = cK + cL
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = fg
	if u(aX) < u(a0) {
		cK = a0
		aZ = aZ + cL
		goto bs
	}
br:
	fh = i(*B(p.Add(a, v(u(E))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(fh)
	if n < w {
		goto bt
	}
	cM = w
bu:
	*I(p.Add(a, u(e))) = cM * 9
	cN = h
bo:
	if r <= N {
		goto bv
	}
	if n < Z {
		goto bw
	}
	cO = Z
bx:
	cP = (cO - (w + N)) << 2
	if cP == 0 {
		at = o
		goto s
	}
	cQ = 2
	base.MemoryFill(m, h+w<<(uint(cQ)%32)+N<<(uint(cQ)%32), i(0), cP)
	at = o
s:
	*I(p.Add(a, v(u(e))+4)) = at
	goto m
af:
	o = cG * 9
	goto ag
bm:
	r = cG
	goto bn
bp:
	cI = N
	goto bq
bt:
	cM = n
	goto bu
bv:
	fi = *I(p.Add(a, v(u(E))+4))
	if fi <= o {
		at = o
		goto s
	}
	G = r + w
	cR = G<<2 + -4
	A = h + cR
	cS = r * 9
	if o != cS {
		goto by
	}
	a1 = cN + cR
	if F == 5 {
		goto bz
	}
	if F != 0 {
		goto j
	}
	cT = N - r
	if cT < 1 {
		goto j
	}
	a2 = a1 + cT<<2
bA:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if fj != 0 {
		goto t
	}
	cU = a2 + -4
	if u(cU) <= u(a1) {
		goto j
	}
	a2 = cU
	goto bA
bw:
	cO = n
	goto bx
k:
	if N <= r {
		goto u
	}
	if u(aW+16) < 17 {
		goto bB
	}
	cZ = G
bC:
	if o != 0 {
		goto bD
	}
	a5 = cZ
bE:
	if n <= a5 {
		goto u
	}
	c0 = 2
	c1 = a5 << (uint(c0) % 32)
	c2 = h + c1
	c3 = c2 + 4
	c4 = n<<(uint(c0)%32) + h
	if u(c4) < u(c3) {
		goto bF
	}
	c5 = c4
bG:
	c6 = (h^-1-c1+c5)&-4 + 4
	if c6 == 0 {
		goto u
	}
	base.MemoryFill(m, c2, i(0), c6)
u:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if 999999999 < a6 {
		goto bH
	}
	if a6 != 0 {
		ac = H
		S = o
		goto e
	}
	ba = H
bI:
	if ba == h {
		goto bJ
	}
	bb = ba + -4
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if fq != 0 {
		ac = bb
		S = o
		goto e
	}
	ba = bb
	goto bI
bK:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = fm + 1
	H = A
	goto k
t:
	if 1 <= G {
		goto bK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 1000000000
	H = A + 4
	goto k
by:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u((cS+(o^-1))<<2+i(k[5]))), 0, 4)))
	aa = base.I32_div_s(fk, cX)
	cY = 10
	fl = base.I32_div_s(aa, cY)
	a3 = aa - fl*cY
	if F < a3 {
		goto bL
	}
	if F != 5 {
		a4 = aa
		goto B
	}
	if a3 != 5 {
		a4 = aa
		goto B
	}
bL:
	a4 = aa + 10
B:
	*I(p.Add(a, u(A))) = (a4 - a3) * cX
	H = A
	goto k
j:
	if r != 0-w {
		H = A
		goto k
	}
	cW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = cW
	*B(p.Add(a, v(u(e))+12)) = b(cW)
	*J(p.Add(a, u(e))) = 1
	goto m
bz:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if 599999999 < cV {
		goto t
	}
	if 99999999 < u(cV+-500000000) {
		goto j
	}
	goto t
bB:
	cZ = 1
	goto bC
bD:
	a5 = G
	goto bE
bF:
	c5 = c3
	goto bG
e:
	dm = *I(p.Add(a, u(e)))
	dn = base.I32_rem_s(dm, i(9))
	if dn == 0 {
		goto C
	}
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(dn<<2+i(k[5]))), 0, 4)))
	if fr < fs {
		goto C
	}
	*I(p.Add(a, u(e))) = dm + 1
C:
	do = 0
	if do < S {
		goto bM
	}
	dp = do
bN:
	at = dp
	goto s
bH:
	*I(p.Add(a, u(H))) = a6 + -1000000000
	R = H + -4
bO:
	if u(R) < u(h) {
		goto bP
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	fn = base.B2i32(999999998 < ar)
	if 999999998 < ar {
		goto bQ
	}
	c7 = 1
bR:
	*I(p.Add(a, u(R))) = c7 + ar
	if 999999998 < ar {
		R = R + -4
		goto bO
	}
	ac = R + 0
	S = o
	goto e
bP:
	c8 = w << 2
	c9 = r + -1
	fo = base.B2i32(G < n)
	if G < n {
		goto bS
	}
	a7 = c9
bT:
	da = 0
	if da < a7 {
		goto bU
	}
	db = da
bV:
	dc = db << 2
	dd = h + c8 + dc
	if 1 <= dc+c8 {
		goto bW
	}
	as = dd
bX:
	if G < n {
		goto bY
	}
	a9 = c9 * 9
bZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 1
	de = *I(p.Add(a, u(e)))
	if de < n*9 {
		goto b0
	}
	ac = as
	S = a9
	goto e
bQ:
	c7 = -999999999
	goto bR
bS:
	a7 = r
	goto bT
bU:
	db = a7
	goto bV
bW:
	ab = dd
b1:
	if u(h+n<<2) <= u(ab) {
		goto b2
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = fp
b2:
	a8 = ab + -4
	if u(h) < u(a8) {
		ab = a8
		goto b1
	}
	as = a8
	goto bX
bY:
	a9 = o
	goto bZ
b0:
	*I(p.Add(a, u(e))) = de + 1
	ac = as
	S = a9
	goto e
bJ:
	bc = 0
	*B(p.Add(a, v(u(e))+12)) = b(bc)
	*I(p.Add(a, u(e))) = 1
	if bc < o {
		goto b3
	}
	df = bc
b4:
	*I(p.Add(a, v(u(e))+4)) = df
	if r < 0 {
		goto D
	}
	dg = 2
	dh = G << (uint(dg) % 32)
	di = w << (uint(dg) % 32)
	dj = dh - di
	if u(h-di+dh) < u(dj) {
		goto b5
	}
	dk = dj
b6:
	dl = dk + 4
	if dl == 0 {
		goto D
	}
	base.MemoryFill(m, h, i(0), dl)
D:
	goto m
b3:
	df = o
	goto b4
b5:
	dk = 0
	goto b6
bM:
	dp = S
	goto bN
ai:
	T = c + 232
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	dC = *I(p.Add(a, u(T)))
	if dC < 1 {
		goto b7
	}
	bg = dB
	dD = dC + 9
	bp = 0
b8:
	if bp < -9223372036 {
		goto E
	}
	d0 = bp * 1000000000
	d1 = j(*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))))
	if d0 < d1|j(-9223372036854775807-1) {
		goto E
	}
	aw = d0 - d1
	bh = bg + 4
	dE = dD + -9
	if 9 < dE {
		bg = bh
		dD = dE
		bp = aw
		goto b8
	}
	bi = i(*B(p.Add(a, v(u(T))+12)))
	if bi != 0 {
		bj = bh
		bk = bi
		ax = aw
		goto F
	}
	if aw == j(-9223372036854775807-1) {
		d3 = 9223372036854775807
		goto G
	}
	bj = bh
	bk = bi
	ax = aw
F:
	if bk&1 != 0 {
		goto b9
	}
	d4 = 0 - ax
ca:
	*J(p.Add(a, u(c))) = d4
	dF = 0
	dG = *I(p.Add(a, v(u(T))+4))
	if dG < 1 {
		bm = dF
		goto v
	}
	bl = bj
	dH = dG + 9
cb:
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if fx == 0 {
		goto cc
	}
	dJ = 1
cd:
	dK = dJ
	goto ao
o:
	dA = bf
	goto an
n:
	*J(p.Add(a, u(c))) = bo
	bf = 2
	goto o
aj:
	bd = dq
	ds = dr + 9
	av = 0
ce:
	dY = -1
	if 18446744073 < v(av) {
		bo = dY
		goto n
	}
	fY = j(*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4))))
	bn = av*1000000000 + fY
	if v(bn) < v(av) {
		bo = dY
		goto n
	}
	dt = bd + 4
	du = ds + -9
	if 9 < du {
		bd = dt
		ds = du
		av = bn
		goto ce
	}
	dv = dt
	dZ = bn
	goto ak
am:
	dz = dy + -9
	if 9 < dz {
		be = be + 4
		dy = dz
		goto al
	}
	bf = dw
	goto o
v:
	dJ = bm
	goto cd
b7:
	fw = i(*B(p.Add(a, v(u(T))+12)))
	bj = dB
	bk = fw
	ax = 0
	goto F
G:
	*J(p.Add(a, u(c))) = d3
	bm = 2
	goto v
E:
	fv = i(*B(p.Add(a, v(u(T))+12)))
	if fv != 0 {
		goto cf
	}
	d2 = 9223372036854775807
cg:
	d3 = d2
	goto G
cf:
	d2 = j(-9223372036854775807 - 1)
	goto cg
b9:
	d4 = ax
	goto ca
ch:
	bm = dF
	goto v
cc:
	dI = dH + -9
	if 9 < dI {
		bl = bl + 4
		dH = dI
		goto cb
	}
	goto ch
aq:
	dL = 984066
	goto ar
L:
	fT = 1
	*B(p.Add(a, v(u(l0))+106)) = b(fT)
	goto f
M:
	d6 = 0
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(dP)), 107, 1))))
	dS = base.B2i32(ad < d6) & (fM ^ 1)
	if dS != 0 {
		goto ci
	}
	d7 = ad
cj:
	if ad != j(-9223372036854775807-1) {
		goto ck
	}
	bq = ad
cl:
	d8 = 0
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 107, 1))))
	dT = base.B2i32(U < d8) & (fN ^ 1)
	if dT != 0 {
		goto cm
	}
	d9 = U
cn:
	if U != j(-9223372036854775807-1) {
		goto co
	}
	br = U
cp:
	ae = base.I64_div_u_s(bq, br)
	if dS == dT {
		goto cq
	}
	if -1 < ae {
		goto cr
	}
	fO = i(*B(p.Add(a, v(u(l0))+107)))
	if fO != 0 {
		goto cs
	}
	dU = 774777
ct:
	Fn13471(m, l0, dU)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto f
ci:
	d7 = d6 - ad
	goto cj
ck:
	bq = d7
	goto cl
cm:
	d9 = d8 - U
	goto cn
co:
	br = d9
	goto cp
H:
	Fn13471(m, l0, dV)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto f
cq:
	if -1 < ae {
		s = ae
		goto b
	}
	fR = i(*B(p.Add(a, v(u(l0))+107)))
	if fR&1 != 0 {
		s = ae
		goto b
	}
	dV = 774777
	goto H
cr:
	ea = 0 - ae
	if v(bq) < v(br) {
		s = ea
		goto b
	}
	fQ = i(*B(p.Add(a, v(u(l0))+107)))
	if fQ&1 == 0 {
		s = ea
		goto b
	}
	dV = 984066
	goto H
cs:
	dU = 984066
	goto ct
}
func Fn15017(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var ba u
	a := m.M
	var bb, d, bc, bd, be, aa, bf, bg, K, bh, q, bi, bj, bk, bl, bm i
	var g, f, L, bn, bo, bp, bq, br, ab, bs, bt, ac, bu, bv, ad, bw i
	var bx, by, ae, bz, e, bA, bB, bC, bD, bE, af, bF, bG, bH, N, ag i
	var ah, ai, w, bI, aj, l, O, r, P, bJ, bK, o, bL, bM, ak, bN i
	var Q, bO, bP, bQ, bR, bS, bT, bU, al, am, bV, bW, bX, c, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ce i
	var ao, cf, cg, ch, ci, cj, x, ap, aq, ar, as, ck, cl, cm, at, au i
	var cn, co, av, R, cp, y, aw, cq, ax, ay, az, cr, cs, ct, aA, cu i
	var cv, aB, cw, cx, aC, cy, cz, cA, cB, aD, cC, aE, cD, cE, cF, aF i
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, aG, cQ, cR, cS, cT, cU i
	var cV, aH, cW, cX, cY, cZ, T, W, c0, z, aI, c1, aJ, c2, c3, c4 i
	var c5, c6, c7, c8, c9, s, da, db, dc, dd, de, df, dg, aK, dh, di i
	var dj, dk, dl, aL, dm, dn, do, dp, dq, dr, aM, ds, dt, du, dv, dw i
	var dx, t, aN, dy, aO, dz, aP, dA, dB, dC, dD, aQ, dE, aR, dF, dG i
	var dH, n i
	var dI, dJ, X, dK, dL, dM, Y, A, aS, dN, dO, aT, aU, dP, aV, Z j
	var aW, C, aX, aY, aZ, a0, dQ, dR, D, dS, dT, a1, E, a2, a3, a4 j
	var a5, a6, a7, dU, dV, F, dW, dX, a8, G, a9 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bi, bj, bt, bu, bD, bG, bH, bN, bS, bT, bY, b1, b8, cb, cc
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cC, cD, cE, cI, cL, cU, cX, cY, da, dd, dk, dn, do
	bb = m.G0
	d = bb - 64
	m.G0 = d
	if l2 != 0 {
		goto r
	}
	bc = Fn15008(m, l0, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		n = 1
		goto b
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if be != 0 {
		n = 0
		goto b
	}
	aa = 0
	Fn52178(m, 1205, aa, aa)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
s:
	n = 1
b:
	m.G0 = d + 64
	return n
t:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if bm == 0 {
		goto u
	}
	n = 0
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 0
	if l2 != -2 {
		goto v
	}
	bg = 0
	dI = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = dI
	dJ = *J(p.Add(a, k[6]))
	*J(p.Add(a, v(u(d))+24)) = dJ
w:
	bk = Fn15009(m, l0, l1, d+44)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto t
	}
	goto s
a:
	return 0
v:
	K = d + 24
	X = l2 * 1000000000
	bh = m.G0
	q = bh - 16
	m.G0 = q
	if X != -2 {
		goto x
	}
	bi = 0
	dK = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = dK
	dL = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = dL
y:
	m.G0 = q + 16
	goto w
x:
	bj = Fn9092(m, 0, q)
	a = m.M
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	Y = 10000000
	A = 100
	aS = base.I64_div_u_s(X, A)
	dN = j(*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))))
	dO = base.I64_div_u_s(dN, A)
	aT = dM*Y + aS + dO
	aU = base.I64_div_u_s(aT, Y)
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = aU
	dP = (aT-aU*Y)*A + (X - aS*A)
	*U(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4))) = u(dP)
	goto y
u:
	g = *I(p.Add(a, v(u(d))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 500, 4)))
	*I(p.Add(a, v(u(g))+16)) = L
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(g))+12)) = bn
	*I(p.Add(a, v(u(f))+500)) = g + 12
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 508, 2))))
	bp = *I(p.Add(a, v(u(g))+20))
	bq = i(j(bo) | j(i(1)<<(uint(bp)%32)))
	*H(p.Add(a, v(u(f))+508)) = h(bq)
	*I(p.Add(a, u(L))) = g
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if br&15 != 0 {
		goto z
	}
	ab = 0
	bs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if bs == ab {
		goto A
	}
z:
	bt = Fn9547(m, l0, 0)
	a = m.M
A:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ac
	bu = Fn9550(m, l0)
	a = m.M
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 536, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 204, 4)))
	if ad == ac {
		goto d
	}
	bw = m.T0[ad].(func(*base.Module, i) i)(m, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto d
	}
	by = *I(p.Add(a, v(u(f))+536))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 208, 4)))
	if ae == 0 {
		goto d
	}
	m.T0[ae].(func(*base.Module, i, i))(m, l0, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	e = f + 396
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if bA != 1 {
		goto B
	}
	bB = 0
	*B(p.Add(a, v(u(e))+80)) = b(bB)
	bC = *I(p.Add(a, v(u(e))+76))
	if bC != 0 {
		goto k
	}
e:
	bH = Fn9550(m, e)
	a = m.M
	N = 0
C:
	ag = N << 3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0+88+ag)), 0, 4)))
	ai = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0+84+ag)), 0, 4)))
	if w == ai {
		aj = ai
		goto D
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	aj = bI
D:
	if w == ah {
		goto E
	}
	O = w
	P = aj
	l = O
	r = P
F:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if bJ != 1 {
		goto G
	}
	bK = 0
	*B(p.Add(a, v(u(l))+32)) = b(bK)
	o = *I(p.Add(a, v(u(l))+28))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 536, 4)))
	bM = *I(p.Add(a, v(u(l))+20))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(bL+bM<<3)), 112, 8)))
	ak = o + 396
	bN = Fn52307(m, ak)
	a = m.M
	Q = *I(p.Add(a, v(u(o))+488))
	*I(p.Add(a, v(u(l))+16)) = Q
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, v(u(l))+12)) = bO
	*I(p.Add(a, v(u(o))+488)) = l + 12
	*I(p.Add(a, u(Q))) = l
	bP = i(*H(p.Add(a, v(u(o))+496)))
	bQ = *I(p.Add(a, v(u(l))+20))
	bR = i(j(bP) | j(i(1)<<(uint(bQ)%32)))
	*H(p.Add(a, v(u(o))+496)) = h(bR)
	bS = 528
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(528), 8)))))
	aW = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, o, i(528), 8))), base.Ui64(Z), base.Ui64(Z-aV|1152921504606846976)))
	if Z == aW {
		goto H
	}
	C = aW
I:
	ba++
	if ba&16383 == 0 {
		base.SpinRelax()
	}
	aX = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, o, i(528), 8))), base.Ui64(C), base.Ui64(C-aV|1152921504606846976)))
	if aX != C {
		C = aX
		goto I
	}
H:
	bT = Fn52308(m, ak)
	a = m.M
G:
	if r != 0 {
		goto J
	}
	al = 0
K:
	if base.B2i32(r == ah) == 0 {
		O = r
		P = al
		l = O
		r = P
		goto F
	}
E:
	am = N + 1
	if am != 3 {
		N = am
		goto C
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = bV
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = bW
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = bX
	c = l0 + 132
	bY = Fn9546(m, c)
	a = m.M
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if bZ == 0 {
		goto L
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = b0 + 1
M:
	b1 = Fn9522(m, l0+156, c)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+72))
	if b2 != 0 {
		goto M
	}
	b3 = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = b3 + -1
L:
	b4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(b4)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = g
	b5 = i(*B(p.Add(a, v(u(c))+80)))
	if b5 != 1 {
		goto N
	}
	b6 = 0
	*B(p.Add(a, v(u(c))+80)) = b(b6)
	b7 = *I(p.Add(a, v(u(c))+76))
	if b7 != 0 {
		goto l
	}
f:
	cc = Fn9550(m, c)
	a = m.M
	cd = i(*B(p.Add(a, v(u(f))+6)))
	if cd != 13 {
		goto m
	}
	ce = *I(p.Add(a, v(u(g))+20))
	if ce != 1 {
		goto m
	}
	ao = *I(p.Add(a, v(u(l0))+124))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 24, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, ao)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto O
	}
m:
	Fn15018(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aq = 0
P:
	ar = *I(p.Add(a, v(u(f))+536))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 204, 4)))
	if as == 0 {
		at = ar
		goto Q
	}
	ck = m.T0[as].(func(*base.Module, i) i)(m, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto R
	}
	cm = *I(p.Add(a, v(u(f))+536))
	at = cm
Q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 216, 4)))
	if au == 0 {
		goto n
	}
	cn = m.T0[au].(func(*base.Module, i) i)(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto n
	}
R:
	av = 0
	R = d + 48
	cp = m.G0
	y = cp - 16
	m.G0 = y
	aw = Fn9115(m, av, 1, y+8)
	a = m.M
	if aw == av {
		goto S
	}
	cq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cq+28)), 0, 4))) = aw
T:
	m.G0 = y + 16
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	D = 10000000
	dS = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))))
	dT = base.I64_div_u_s(dS, j(100))
	a1 = dR*D + dT + D
	E = base.I64_div_u_s(a1, D)
	*J(p.Add(a, v(u(d))+8)) = E
	ax = base.I32_wrap_i64(a1-E*D) * 100
	*I(p.Add(a, v(u(d))+16)) = ax
	a2 = *J(p.Add(a, v(u(d))+24))
	if a2 < E {
		goto c
	}
	a3 = E
	ay = aq
	az = ax
	a4 = a2
U:
	if a3 != a4 {
		goto V
	}
	cr = *I(p.Add(a, v(u(d))+32))
	if cr < az {
		goto c
	}
V:
	cs = *I(p.Add(a, v(u(l0))+124))
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))))
	aA = Fn14992(m, l0, cs, d+8, 0, ct<<4+14771088)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aA != 0 {
		s = aA
		goto g
	}
	cv = *I(p.Add(a, v(u(f))+536))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 216, 4)))
	if aB == 0 {
		goto h
	}
	cw = m.T0[aB].(func(*base.Module, i) i)(m, f)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto h
	}
	aC = *I(p.Add(a, v(u(l0))+124))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 20, 4)))
	cA = m.T0[cz].(func(*base.Module, i, i) i)(m, aC, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto h
	}
	aD = 4
	cC = Fn9546(m, l0)
	a = m.M
	aE = *I(p.Add(a, v(u(l0))+80))
	if aE != 0 {
		goto W
	}
	*I(p.Add(a, v(u(l0))+80)) = aD
	cD = Fn9517(m, l0+28)
	a = m.M
W:
	cE = Fn9550(m, l0)
	a = m.M
	if aE != 0 {
		goto c
	}
	s = aD
g:
	da = Fn9546(m, c)
	a = m.M
	db = *I(p.Add(a, v(u(c))+72))
	if db == 0 {
		goto X
	}
	dc = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = dc + 1
Y:
	dd = Fn9522(m, l0+156, c)
	a = m.M
	de = *I(p.Add(a, v(u(c))+72))
	if de != 0 {
		goto Y
	}
	df = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = df + -1
X:
	dg = 1
	*B(p.Add(a, v(u(c))+80)) = b(dg)
	aK = 0
	*I(p.Add(a, v(u(l0))+224)) = aK
	dh = i(*B(p.Add(a, v(u(c))+80)))
	if dh != 1 {
		goto Z
	}
	di = 0
	*B(p.Add(a, v(u(c))+80)) = b(di)
	dj = *I(p.Add(a, v(u(c))+76))
	if dj != 0 {
		goto o
	}
i:
	do = Fn9550(m, c)
	a = m.M
	if s == 1 {
		goto aa
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	Fn15002(m, f, l0, dp, 500, g)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 33, 1))))
	if dr != 1 {
		goto ab
	}
	aM = *I(p.Add(a, v(u(l0))+124))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 40, 4)))
	m.T0[dt].(func(*base.Module, i, i))(m, aM, l1+20)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = 0
	dv = *I(p.Add(a, u(g)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 4, 4)))
	m.T0[dw].(func(*base.Module, i))(m, g)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	t = 1
	switch s + -2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		n = t
		goto b
	}
k:
	bG = Fn9517(m, f+420)
	a = m.M
	goto e
B:
	bD = Fn9546(m, e)
	a = m.M
	bE = *I(p.Add(a, v(u(e))+72))
	af = bE + -1
	*I(p.Add(a, v(u(e))+72)) = af
	if af != 0 {
		goto e
	}
	bF = *I(p.Add(a, v(u(e))+76))
	if bF == 0 {
		goto e
	}
	goto k
J:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	al = bU
	goto K
l:
	cb = Fn9517(m, l0+156)
	a = m.M
	goto f
N:
	b8 = Fn9546(m, c)
	a = m.M
	b9 = *I(p.Add(a, v(u(c))+72))
	an = b9 + -1
	*I(p.Add(a, v(u(c))+72)) = an
	if an != 0 {
		goto f
	}
	ca = *I(p.Add(a, v(u(c))+76))
	if ca == 0 {
		goto f
	}
	goto l
O:
	x = 0
af:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0+84+x)), 0, 4)))
	if ap != 0 {
		goto ag
	}
	if x != 16 {
		x = x + 8
		goto af
	}
ag:
	aq = base.B2i32(ap != 0)
	goto P
n:
	c6 = *I(p.Add(a, v(u(l0))+124))
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))))
	c8 = Fn14992(m, l0, c6, d+24, 1, c7<<4+14771088)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	s = c8
	goto g
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = 0
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	aZ = 1000000000
	a0 = base.I64_div_u_s(aY, aZ)
	*J(p.Add(a, u(R))) = a0
	dQ = aY - a0*aZ
	*U(p.Add(a, v(u(R))+8)) = u(dQ)
	goto T
c:
	c2 = *I(p.Add(a, v(u(l0))+124))
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 26, 1))))
	c4 = Fn14992(m, l0, c2, d+24, 1, c3<<4+14771088)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	s = c4
	goto g
h:
	cF = *I(p.Add(a, v(u(f))+536))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 204, 4)))
	if aF == 0 {
		goto p
	}
	cG = m.T0[aF].(func(*base.Module, i) i)(m, g)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto p
	}
	cI = Fn9546(m, e)
	a = m.M
	cJ = *I(p.Add(a, v(u(e))+72))
	if cJ == 0 {
		goto ah
	}
	cK = *I(p.Add(a, v(u(e))+76))
	*I(p.Add(a, v(u(e))+76)) = cK + 1
ai:
	cL = Fn9522(m, f+420, e)
	a = m.M
	cM = *I(p.Add(a, v(u(e))+72))
	if cM != 0 {
		goto ai
	}
	cN = *I(p.Add(a, v(u(e))+76))
	*I(p.Add(a, v(u(e))+76)) = cN + -1
ah:
	cO = 1
	*B(p.Add(a, v(u(e))+80)) = b(cO)
	cP = *I(p.Add(a, v(u(f))+536))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 208, 4)))
	if aG == 0 {
		goto aj
	}
	m.T0[aG].(func(*base.Module, i, i))(m, l0, f)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
aj:
	cR = i(*B(p.Add(a, v(u(e))+80)))
	if cR != 1 {
		goto ak
	}
	cS = 0
	*B(p.Add(a, v(u(e))+80)) = b(cS)
	cT = *I(p.Add(a, v(u(e))+76))
	if cT != 0 {
		goto q
	}
j:
	cY = Fn9550(m, e)
	a = m.M
p:
	if ay&1 == 0 {
		goto al
	}
	Fn15018(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
al:
	T = 0
	W = d + 48
	c0 = m.G0
	z = c0 - 16
	m.G0 = z
	aI = Fn9115(m, T, 1, z+8)
	a = m.M
	if aI == T {
		goto am
	}
	c1 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c1+28)), 0, 4))) = aI
an:
	m.G0 = z + 16
	dV = *J(p.Add(a, v(u(d))+48))
	F = 10000000
	dW = j(*I(p.Add(a, v(u(d))+56)))
	dX = base.I64_div_u_s(dW, j(100))
	a8 = dV*F + dX + F
	G = base.I64_div_u_s(a8, F)
	*J(p.Add(a, v(u(d))+8)) = G
	aJ = base.I32_wrap_i64(a8-G*F) * 100
	*I(p.Add(a, v(u(d))+16)) = aJ
	a9 = *J(p.Add(a, v(u(d))+24))
	if G <= a9 {
		a3 = G
		ay = T
		az = aJ
		a4 = a9
		goto U
	}
	goto c
q:
	cX = Fn9517(m, f+420)
	a = m.M
	goto j
ak:
	cU = Fn9546(m, e)
	a = m.M
	cV = *I(p.Add(a, v(u(e))+72))
	aH = cV + -1
	*I(p.Add(a, v(u(e))+72)) = aH
	if aH != 0 {
		goto j
	}
	cW = *I(p.Add(a, v(u(e))+76))
	if cW == 0 {
		goto j
	}
	goto q
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = 0
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	a6 = 1000000000
	a7 = base.I64_div_u_s(a5, a6)
	*J(p.Add(a, u(W))) = a7
	dU = a5 - a7*a6
	*U(p.Add(a, v(u(W))+8)) = u(dU)
	goto an
o:
	dn = Fn9517(m, l0+156)
	a = m.M
	goto i
Z:
	dk = Fn9546(m, c)
	a = m.M
	dl = *I(p.Add(a, v(u(c))+72))
	aL = dl + -1
	*I(p.Add(a, v(u(c))+72)) = aL
	if aL != 0 {
		goto i
	}
	dm = *I(p.Add(a, v(u(c))+76))
	if dm == 0 {
		goto i
	}
	goto o
aa:
	dG = *I(p.Add(a, v(u(l1))+4))
	Fn15012(m, l0+84, dG, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+16)) = g
	n = aK
	goto b
ae:
	aP = *I(p.Add(a, v(u(l0))+124))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 16, 4)))
	dC = m.T0[dB].(func(*base.Module, i) i)(m, aP)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 3024 {
		goto ao
	}
	aQ = 0
	Fn52178(m, 3024, aQ, aQ)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	n = t
	goto b
ad:
	aO = 0
	Fn52178(m, 1205, aO, aO)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	n = t
	goto b
ac:
	aN = 0
	Fn52178(m, 1213, aN, aN)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	n = t
	goto b
ao:
	aR = 0
	Fn52178(m, 1317, aR, aR)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	n = t
	goto b
}
func Fn16369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aA, d, L, aB, N, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, O, aQ, aR, aS, aT, aU, aV, aW, P, aX, aY i
	var aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, a8, q, a9, Q, ba, bb i
	var R, bc, bd, z, be, T, U, f, h, V, c, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, A, bw, W, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, C, X i
	var bM, bN, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW, bX, bY, bZ, b0 i
	var b1, b2, D, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, l, cd, ce i
	var cf, Y, cg, ch, ci, cj, s, ck, cl, cm, cn, co, cp, cq, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, E, cr, al, cs, ct, cu i
	var g, cv, cw, F, am, t, cx, an, ao, ap, cy, aq, ar, as, cz, at i
	var o, w, cA, G, cB, cC, x, au, av, aw, H, cD, cE, cF, J, ax i
	var ay, az, cG, cH, y i
	var cI, cJ, cK j
	_, _, _ = aT, b4, cx
	K = 0
	aA = m.G0
	d = aA - 32
	m.G0 = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 320, 4)))
	if L == K {
		N = K
		goto j
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	N = aB
j:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 232, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = Fn14665(m, 0, base.B2i32(aE != 0), aG, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 472
	Fn52178(m, 1037, 1024, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	y = 1
d:
	m.G0 = d + 32
	return y
l:
	au = *I(p.Add(a, v(u(l2))+304))
	if au == 0 {
		goto m
	}
	base.MemoryFill(m, x, i(0), au)
m:
	av = *I(p.Add(a, v(u(l2))+356))
	aw = *I(p.Add(a, v(u(l2))+360))
	H = *I(p.Add(a, v(u(l2))+128))
	cD = i(*B(p.Add(a, v(u(l2))+432)))
	if cD&1 != 0 {
		goto n
	}
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	cF = cE | 1
	*B(p.Add(a, u(H))) = b(cF)
n:
	J = 0
	ax = aw & 7
	if ax == J {
		y = J
		goto d
	}
	if av != 0 {
		goto o
	}
	ay = 0
p:
	az = H + i(u(ay+aw)>>3)
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	cH = i(j(cG) | j(i(-1)<<(uint(ax)%32)))
	*B(p.Add(a, u(az))) = b(cH)
	y = J
	goto d
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 112, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 432, 4)))
	aO = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 352, 4)))
	O = m.T0[aP].(func(*base.Module, i, i) i)(m, e, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(e)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-148)), 0, 4)))
	P = l1 + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 60, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, P)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	n = Fn11138(m, d+16, 442414)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	a2 = Fn46402(m, aZ, n, d+15)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto q
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a7 {
		goto r
	}
	a8 = *I(p.Add(a, u(n)))
	Fn9058(m, a8)
	a = m.M
r:
	if a2 != 0 {
		goto c
	}
	q = 0
	*I(p.Add(a, v(u(l2))+396)) = q
	*I(p.Add(a, v(u(l2))+364)) = q
	*I(p.Add(a, v(u(l2))+304)) = q
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	Q = a9 ^ 1
	ba = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+-148)), 0, 4)))
	R = l1 + bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 112, 4)))
	z = m.T0[bd].(func(*base.Module, i) i)(m, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if T == U {
		ap = Q
		goto s
	}
	f = T
	h = Q
t:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = V + 32
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 256, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 2 {
		F = h
		goto u
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 68, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto v
	}
	bn = *I(p.Add(a, v(u(l2))+396))
	*I(p.Add(a, v(u(l2))+396)) = bn + 1
v:
	bo = *I(p.Add(a, u(c)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 60, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 17 {
		X = h
		goto w
	}
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 264, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto f
	}
	A = Fn11138(m, d+16, 238331)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto f
	}
	W = Fn46402(m, bu, A, d+31)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto x
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < bB {
		goto y
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bC)
	a = m.M
y:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if (W|bD)&1 != 0 {
		C = h
		goto g
	}
	bE = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 104, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG&7 == 0 {
		C = h
		goto g
	}
	bI = *I(p.Add(a, u(c)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 104, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	C = bK&7 + h
g:
	if W != 0 {
		goto c
	}
	X = C
w:
	bM = *I(p.Add(a, u(c)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 344, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		r = 31
		goto z
	}
	bQ = *I(p.Add(a, u(c)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 60, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	r = bS
z:
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(bU)
	bV = *I(p.Add(a, u(c)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 60, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 17 {
		goto h
	}
	bZ = *I(p.Add(a, u(c)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 264, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto i
	}
	D = Fn11138(m, d+16, 238331)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto i
	}
	b4 = Fn46402(m, b1, D, d+31)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto A
	}
	b9 = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < b9 {
		goto h
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, ca)
	a = m.M
h:
	cb = *I(p.Add(a, u(c)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 104, 4)))
	l = m.T0[cc].(func(*base.Module, i) i)(m, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, u(c)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 332, 4)))
	Y = m.T0[cf].(func(*base.Module, i) i)(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = i(*B(p.Add(a, v(u(d))+31)))
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 128, 4)))
	s = m.T0[cj].(func(*base.Module, i) i)(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, u(c)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 84, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	switch r + -16 {
	case 0, 8, 9, 10, 11, 12, 13, 14:
		goto B
	case 1:
		goto C
	default:
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	}
	ct = Fn16348(m, r)
	a = m.M
	cu = Fn11093(m, ct, l)
	a = m.M
	g = cu
b:
	cv = *I(p.Add(a, v(u(l2))+304))
	*I(p.Add(a, v(u(l2))+304)) = g + cv
	cw = *I(p.Add(a, v(u(l2))+364))
	*I(p.Add(a, v(u(l2))+364)) = cw + 1
	F = X
u:
	am = f + 4
	t = *I(p.Add(a, v(u(z))+4))
	cx = base.B2i32(f == t)
	if f == t {
		goto G
	}
	an = am
H:
	if f == t {
		goto I
	}
	ao = am
J:
	if ao != U {
		f = an
		h = F
		goto t
	}
	ap = F
s:
	cy = *I(p.Add(a, v(u(l2))+396))
	aq = cy + ap
	ar = 7
	*I(p.Add(a, v(u(l2))+360)) = aq & ar
	as = i(u(aq+ar) >> 3)
	*I(p.Add(a, v(u(l2))+356)) = as
	cz = *I(p.Add(a, v(u(l2))+304))
	at = cz + as
	if u(at) < u(O) {
		goto K
	}
	o = at
L:
	*I(p.Add(a, v(u(l2))+304)) = o
	*I(p.Add(a, v(u(l2))+308)) = o
	w = (aL + o + 8) & -8
	*I(p.Add(a, v(u(l2))+368)) = w
	if o == 0 {
		y = q
		goto d
	}
	cA = *I(p.Add(a, v(u(l2))+16))
	G = *I(p.Add(a, v(u(l2))+12))
	if u(cA-G) < u(w) {
		goto M
	}
	*I(p.Add(a, v(u(l2))+12)) = G + w
	x = G
N:
	*I(p.Add(a, v(u(l2))+128)) = x
	if x != 0 {
		goto l
	}
	goto c
a:
	return 0
q:
	a4 = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a5 {
		goto O
	}
	a6 = *I(p.Add(a, u(n)))
	Fn9058(m, a6)
	a = m.M
O:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
x:
	by = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < bz {
		goto P
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bA)
	a = m.M
P:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
A:
	b6 = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < b7 {
		goto Q
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, b8)
	a = m.M
Q:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
D:
	ad = 0
	ae = l - base.B2i32(s != ad) - base.B2i32(l != ad)&(cn^1)
	af = 65
	if u(ae) < u(af) {
		goto R
	}
	ag = af
S:
	ah = ag - s
	ai = 9
	aj = base.I32_div_s(ah, ai)
	ak = -9
	E = 2
	cr = *I(p.Add(a, base.MemoryEA(m, v(u((aj*ak+ah)<<(uint(E)%32)+i(k[7]))), 0, 4)))
	al = base.I32_div_s(s, ai)
	cs = *I(p.Add(a, base.MemoryEA(m, v(u((al*ak+s)<<(uint(E)%32)+i(k[7]))), 0, 4)))
	g = cr + (aj+al)<<(uint(E)%32) + cs
	goto b
C:
	if ch == 0 {
		goto T
	}
	g = i(u(l+7) >> 3)
	goto b
F:
	aa = 8
	ab = base.I32_div_s(Y+7, aa)
	if 4 < u(ab) {
		goto U
	}
	ac = ab
V:
	g = ac
	goto b
E:
	if Y < 256 {
		goto W
	}
	Z = 2
X:
	g = Z
	goto b
B:
	cp = Fn16348(m, r)
	a = m.M
	cq = Fn11093(m, cp, l)
	a = m.M
	g = cq
	goto b
W:
	Z = 1
	goto X
U:
	ac = aa
	goto V
T:
	g = i(u(l) >> 3)
	goto b
R:
	ag = ae
	goto S
G:
	an = f
	goto H
I:
	ao = t
	goto J
K:
	o = O
	goto L
M:
	cB = Fn52150(m, l2+8, w)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	x = cB
	goto N
o:
	ay = av<<3 + -8
	goto p
}
func Fn18292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, c, A, aB, t, O, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l i
	var aL, P, aM, aN, aO, Q, C, aP, aQ, aR, aS, R, aT, aU, S, aV i
	var aW, T, U, aX, e, V, D, W, E, X, Y, aY, Z, aa, ab, n i
	var w, aZ, a0, a1, ac, a2, d, ad, F, o, a3, a4, ae, a5, a6, a7 i
	var a8, a9, ba, af, ag, ah, q, G, bb, bc, r, bd, ai, f, aj, be i
	var bf, ak, bg, bh, x, s, y, bi, bj, al, bk, bl, bm, bn, bo, bp i
	var am, an, J, bq, br, ao, bs, bt, bu, bv, bw, bx, by, bz, ap, bA i
	var K, g, j, aq, bB, ar, bC, as, bD, z, at, au, av, aw, bE, L i
	var ax, bF, bG, bH, bI, bJ, bK, bL, ay, bM, bN, bO, bP, az, bQ, N i
	var k i
	aA = m.G0
	c = aA - 48
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	if A == O {
		goto m
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	aE = Fn9471(m, aC, aD)
	a = m.M
	if aE != 0 {
		goto n
	}
m:
	aF = *I(p.Add(a, u(t)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = aH
o:
	aL = m.G1
	P = aL + 384
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8964, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 72, 4)))
	if aO != 3 {
		goto p
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q == 0 {
		goto b
	}
f:
	k = 0
c:
	m.G0 = c + 48
	return k
n:
	aJ = Fn11996(m, A, t, l1)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		l = aJ
		goto o
	}
a:
	return 0
b:
	bO = *I(p.Add(a, v(u(l0))+44))
	bP = i(*B(p.Add(a, v(u(l0))+40)))
	if bP != 1 {
		goto q
	}
	az = 0
	*I(p.Add(a, v(u(l0))+36)) = az
	*B(p.Add(a, v(u(l0))+40)) = b(az)
	bQ = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bQ)
	a = m.M
q:
	N = 0
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	*I(p.Add(a, v(u(l0))+36)) = N
	*I(p.Add(a, v(u(l0))+28)) = N
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bO
	k = l0 + 24
	goto c
p:
	if l != 0 {
		goto r
	}
	C = *I(p.Add(a, v(u(l0))+44))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 13, 1))))
	if aP&32 != 0 {
		goto s
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 4 < u(aQ) {
		goto g
	}
	aR = Fn28750(m, l1, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto g
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	if R != 0 {
		goto f
	}
	goto b
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	V = *I(p.Add(a, v(u(l0))+44))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 88, 4)))
	if D != 1 {
		goto t
	}
	if e != 0 {
		goto u
	}
	n = 2
h:
	w = l0 + 160
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(n) < u(aZ) {
		d = V
		ad = D
		goto v
	}
	a0 = Fn28750(m, w, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto w
	}
	ac = *I(p.Add(a, v(u(l0))+44))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 88, 4)))
	d = ac
	ad = a2
v:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	o = F + n
	if u(ad) < 2 {
		goto x
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ae = m.T0[a4].(func(*base.Module, i, i, i, i) i)(m, d, 39, F, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 0 < ae {
		goto y
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 664, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a8
	Fn52178(m, 1815, 0, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	aV = Fn28755(m, l1, 878768, 4, 15078284, C, c+44)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto z
	}
	T = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	U = 0
	if T == U {
		goto b
	}
	k = U
	goto c
g:
	*I(p.Add(a, v(u(l1))+4)) = 4
	aT = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = 1280070990
	aU = *I(p.Add(a, u(l1)))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 1))) = b(S)
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	*I(p.Add(a, v(u(l1))+8)) = C
	k = l1
	goto c
z:
	aX = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
	k = l1
	goto c
t:
	n = (D + e) << 1
	goto h
u:
	W = *I(p.Add(a, u(l)))
	E = W
	X = e + 2
A:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Y)>>3))), 10044528, 1))))
	Z = 1
	aa = i(u(aY)>>(uint(Y&7)%32))&Z + X
	ab = E + Z
	if u(ab) < u(W+e) {
		E = ab
		X = aa
		goto A
	}
	n = aa
	goto h
B:
	*I(p.Add(a, v(u(l0))+164)) = L
	bM = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bM)
	bN = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+168)) = bN
	k = w
	goto c
w:
	ay = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ay)
	if ay != 0 {
		goto f
	}
	goto b
i:
	ax = *I(p.Add(a, u(P)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 1504, 4)))
	if u(bF) < u(L) {
		goto C
	}
	goto B
x:
	bz = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(o+-1)), 0, 1))) = b(bz)
	ap = o + -2
	if e == 0 {
		aw = ap
		goto D
	}
	bA = *I(p.Add(a, u(l)))
	K = e
	g = ap
E:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA+-1+K)), 0, 1))))
	if 38 < j {
		goto F
	}
	if j == 0 {
		goto G
	}
	if j != 26 {
		goto j
	}
	aq = g + -1
	bB = 23132
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(bB)
	z = aq
d:
	at = -1
	au = z + at
	av = K + at
	if av != 0 {
		K = av
		g = au
		goto E
	}
	aw = au
D:
	bE = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(bE)
	L = n
	goto i
y:
	af = F + ae
	if e == 0 {
		J = af
		goto k
	}
	ag = *I(p.Add(a, u(l)))
	ah = ag + e
	q = af
	G = ag
H:
	bb = *I(p.Add(a, v(u(d))+108))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 32, 4)))
	r = m.T0[bc].(func(*base.Module, i, i, i, i) i)(m, d, c+44, G, ah)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 0 < r {
		goto I
	}
	if 1 < u(r+3) {
		goto b
	}
	ai = 63
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = ai
	x = ai
	s = q
	y = 0 - r
e:
	bi = *I(p.Add(a, v(u(d))+108))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 36, 4)))
	al = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, d, x, s, o)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < al {
		goto J
	}
K:
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 664, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = bn
	Fn52178(m, 1815, 0, c+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
k:
	bq = *I(p.Add(a, v(u(d))+108))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 36, 4)))
	ao = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, d, 39, J, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 < ao {
		goto L
	}
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 664, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = bv
	Fn52178(m, 1815, 0, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
M:
	J = am
	goto k
J:
	am = s + al
	an = G + y
	if u(an) < u(ah) {
		q = am
		G = an
		goto H
	}
	goto M
I:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if 38 < f {
		goto N
	}
	if f != 0 {
		goto O
	}
	aj = 48
P:
	*I(p.Add(a, v(u(c))+44)) = aj
l:
	be = *I(p.Add(a, v(u(d))+108))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 36, 4)))
	ak = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, d, 92, q, o)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ak < 1 {
		goto K
	}
	bh = *I(p.Add(a, v(u(c))+44))
	x = bh
	s = q + ak
	y = r
	goto e
N:
	if f == 39 {
		goto l
	}
	if f != 92 {
		x = f
		s = q
		y = r
		goto e
	}
	goto l
O:
	if f != 26 {
		x = f
		s = q
		y = r
		goto e
	}
	aj = 90
	goto P
L:
	by = *I(p.Add(a, u(w)))
	L = J + ao - by
	goto i
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(j)
	z = g
	goto d
G:
	as = g + -1
	bD = 12380
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(bD)
	z = as
	goto d
F:
	if j == 39 {
		goto Q
	}
	if j != 92 {
		goto j
	}
Q:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(j)
	ar = g + -1
	bC = 92
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bC)
	z = ar
	goto d
C:
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 664, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn18164(m, l0, ax, bI)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	k = bK
	goto c
}
func Fn21930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, f, K, ar, L, y, as, at, au, z, av, aw, ax, ay, az i
	var aA, aB, A, aC, aD, aE, aF, aG, aH, N, aI, aJ, aK, l, b, aL i
	var o, O, C, aM, P, aN, aO, aP, aQ, aR, q, aS, aT, Q, D, aU i
	var R, aV, aW, aX, aY, S, aZ, a0, T, U, V, W, X, Y, Z, E i
	var aa, a1, F, a2, ab, a3, a4, r, a5, G, a6, a7, a8, d, a9, ba i
	var bb, s, ac, bc, bd, be, bf, g, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, ad, bq, ae, br, bs, bt, bu, bv, af, H, ag, bw, h, bx i
	var by, bz, ah, bA, ai, k, bB, e i
	var t, aj, bC, bD, ak, w, al, bE, bF, am, n, bG, bH, bI, an, ao j
	var x, bJ, bK, ap j
	_ = bo
	aq = m.G0
	c = aq - 32
	m.G0 = c
	f = l0 + 36
	K = Fn21918(m, l1, f, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if K != 0 {
		goto m
	}
	L = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1024, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 232, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 68, 1))))
	if au != L {
		goto n
	}
	z = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	m.T0[aw].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, y, 3127, f, z, z, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l1))+4))
	az = Fn16390(m, ay, 20000, c+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
b:
	m.G0 = c + 32
	return e
m:
	N = 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aJ = Fn16390(m, aI, 20000, c+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		e = N
		goto b
	}
	l = l0 + 28
	b = Fn21928(m, l1, l, K)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if b == 0 {
		e = N
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if O != 0 {
		Q = o
		D = O
		goto o
	}
	C = o + -14
	if 7 < u(C) {
		q = o
		goto h
	}
	if i(base.Ui32(i(245))>>(uint(C&255)%32))&1 == 0 {
		q = o
		goto h
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 10243676, 4)))
	P = b + aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, P, b, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto i
	}
	aR = *I(p.Add(a, v(u(l0))+20))
	q = aR
h:
	t = j(1) << (uint(base.I64_extend_i32_u(q)) % 64)
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if t&aj != 0 {
		goto i
	}
	aS = i(*B(p.Add(a, v(u(l0))+24)))
	if aS != 1 {
		goto p
	}
	bC = *J(p.Add(a, v(u(b))+16))
	ak = bC | t
q:
	*J(p.Add(a, v(u(b))+16)) = ak
	*J(p.Add(a, v(u(b))+24)) = t | aj
	aT = *I(p.Add(a, v(u(l0))+52))
	Q = q
	D = aT
o:
	if Q != 14 {
		goto f
	}
	if D != 1 {
		goto f
	}
	aU = i(*B(p.Add(a, v(u(l0))+24)))
	if aU&1 == 0 {
		goto f
	}
	R = 0
	aV = *I(p.Add(a, v(u(l1))+4))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	m.T0[aX].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, aV, 3614, f, l, R, l0)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		e = R
		goto b
	}
a:
	return 0
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if aB == 18 {
		e = L
		goto b
	}
	A = 0
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	m.T0[aD].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, y, 3127, f, A, A, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l1))+4))
	aG = Fn16390(m, aF, 20000, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	goto b
e:
	e = 0
	goto b
g:
	ai = *I(p.Add(a, v(u(l0))+20))
	switch ai + -14 {
	case 0:
		k = T
		goto c
	default:
		goto e
	case 2:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
w:
	bv = *I(p.Add(a, v(u(c))+20))
	if bv == 0 {
		goto g
	}
	af = 0
	H = af
	ag = af
x:
	bw = *I(p.Add(a, v(u(c))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bw+H)), 0, 4)))
	bx = i(*B(p.Add(a, v(u(l0))+24)))
	by = *I(p.Add(a, v(u(l0))+20))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	n = j(1) << (uint(base.I64_extend_i32_u(by)) % 64)
	if am&n != 0 {
		goto j
	}
	bz = *I(p.Add(a, v(u(h))+8))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 24, 8)))
	if bG&n != 0 {
		goto j
	}
	if bx == 0 {
		goto y
	}
	bH = *J(p.Add(a, v(u(h))+16))
	an = bH | n
z:
	*J(p.Add(a, v(u(h))+16)) = an
	*J(p.Add(a, v(u(h))+24)) = am | n
j:
	ah = ag + 1
	bA = *I(p.Add(a, v(u(c))+20))
	if u(ah) < u(bA) {
		H = H + 4
		ag = ah
		goto x
	}
	goto g
i:
	ae = 0
	br = *I(p.Add(a, v(u(l1))+4))
	bs = *I(p.Add(a, u(l0)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 4)))
	m.T0[bt].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, br, 3126, f, l, ae, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = ae
	goto b
p:
	bD = *J(p.Add(a, v(u(b))+16))
	ak = bD & (t ^ -1)
	goto q
f:
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = S
	*J(p.Add(a, v(u(c))+16)) = 0
	aZ = *I(p.Add(a, v(u(l1))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = a0
	T = b + 72
	U = b + 96
	V = b + 120
	W = b + 144
	X = b + 168
	Y = b + 192
	if D == S {
		goto g
	}
	Z = 0
	E = Z
	aa = Z
A:
	a1 = *I(p.Add(a, v(u(l0))+48))
	F = a1 + E
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ab = Fn20596(m, b, F, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = ab
	if ab != 0 {
		goto B
	}
	a4 = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	G = *I(p.Add(a, v(u(r))+4))
	if u(a5-G) < 56 {
		goto C
	}
	*I(p.Add(a, v(u(r))+4)) = G + 56
	d = G
D:
	if d == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b
	*I(p.Add(a, v(u(d))+4)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = 0
	*I(p.Add(a, u(d))) = 10243604
	a9 = *I(p.Add(a, v(u(l1))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	w = 0
	*J(p.Add(a, v(u(d))+16)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = w
	*I(p.Add(a, v(u(d))+32)) = ba
	*J(p.Add(a, v(u(d))+36)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+41)), 0, 8))) = w
E:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	Fn21926(m, b+32, c+28)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
B:
	s = *I(p.Add(a, v(u(l0))+20))
	al = j(1) << (uint(base.I64_extend_i32_u(s)) % 64)
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if al&bE != 0 {
		goto F
	}
	ac = *I(p.Add(a, v(u(c))+8))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 8)))
	if bF&al == 0 {
		goto G
	}
F:
	if 21 < u(s) {
		goto H
	}
	if i(1)<<(uint(s)%32)&4014080 != 0 {
		goto k
	}
H:
	bc = *I(p.Add(a, v(u(l1))+4))
	bd = *I(p.Add(a, u(l0)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	m.T0[be].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, bc, 3126, f, l, F, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
I:
	ad = aa + 1
	bq = *I(p.Add(a, v(u(l0))+52))
	if u(bq) <= u(ad) {
		goto w
	}
	E = E + 8
	aa = ad
	goto A
C:
	a6 = Fn52150(m, r, 56)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		d = a6
		goto D
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bo = Fn20608(m, c+12, c+8)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto I
k:
	bk = *I(p.Add(a, v(u(l1))+4))
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 20, 4)))
	m.T0[bm].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, bk, 3126, f, l, 0, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
G:
	switch s + -14 {
	case 0:
		g = T
	default:
		goto l
	case 2:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	}
d:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i) i)(m, g, b, ac)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto l
	}
	goto k
N:
	g = Y
	goto d
M:
	g = X
	goto d
L:
	g = W
	goto d
K:
	g = V
	goto d
J:
	g = U
	goto d
y:
	bI = *J(p.Add(a, v(u(h))+16))
	an = bI & (n ^ -1)
	goto z
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l0
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	x = j(1) << (uint(base.I64_extend_i32_u(ai)) % 64)
	if ao&x != 0 {
		goto e
	}
	bB = i(*B(p.Add(a, v(u(l0))+24)))
	if bB != 1 {
		goto O
	}
	bJ = *J(p.Add(a, v(u(b))+16))
	ap = bJ | x
P:
	*J(p.Add(a, v(u(b))+16)) = ap
	*J(p.Add(a, v(u(b))+24)) = ao | x
	goto e
v:
	k = Y
	goto c
u:
	k = X
	goto c
t:
	k = W
	goto c
s:
	k = V
	goto c
r:
	k = U
	goto c
O:
	bK = *J(p.Add(a, v(u(b))+16))
	ap = bK & (x ^ -1)
	goto P
}
func Fn22114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, g, l, ax, s, ay, az, aA, c, aB, aC, G, aD, H, aE, aF i
	var J, K, L, aG, N, aH, O, aI, P, Q, R, S, T, U, V, aJ i
	var W, X, f, n, aK, t, aL, aM, aN, d, Y, aO, aP, Z, aQ, aa i
	var aR, ab, ac, ad, ae, w, aS, aT, aU, aV, af, ag, ah, ai, aj, ak i
	var aW, x, al, aX, am, an, ao, aY, y, h, o, aZ, z, a0, a1, a2 i
	var e, a3, a4, ap, a5, aq, a6, ar, as, at, A, a7, a8, a9, ba, bb i
	var q, bc, C, bd, be, bf, j, bg, bh, bi, bj, bk, r, bl, D, bm i
	var bn, bo, k, bp, bq, br, au, av, E, bs, F i
	aw = m.G0
	g = aw - 16
	m.G0 = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(ax-s) < 312 {
		goto e
	}
	*I(p.Add(a, v(u(l))+4)) = s + 312
	c = s
f:
	if c != 0 {
		goto g
	}
	E = 312
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = E
	Fn52178(m, 1037, 1024, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	F = 0
c:
	m.G0 = g + 16
	return F
e:
	ay = Fn52150(m, l, 312)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		c = ay
		goto f
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = G
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aD
	if G != 0 {
		goto h
	}
	H = c
i:
	*I(p.Add(a, v(u(c))+4)) = H
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aF
	J = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+20)) = J
	K = c + 12
	if J != 0 {
		goto j
	}
	L = K
k:
	*I(p.Add(a, v(u(c))+16)) = L
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = N
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aH
	if N != 0 {
		goto l
	}
	O = c + 24
m:
	*I(p.Add(a, v(u(c))+28)) = O
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = P
	if P != 0 {
		goto n
	}
	Q = c + 36
o:
	*I(p.Add(a, v(u(c))+40)) = Q
	R = 48
	base.MemoryCopy(m, c+R, l0+R, i(262))
	*I(p.Add(a, v(u(c))+8)) = 0
	base.MemoryFill(m, c+132, i(0), i(33))
	S = 14814388
	*I(p.Add(a, u(c))) = S
	*I(p.Add(a, v(u(c))+12)) = S
	T = 0
	*I(p.Add(a, v(u(c))+20)) = T
	*I(p.Add(a, v(u(c))+16)) = K
	*I(p.Add(a, v(u(c))+4)) = c
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if V == T {
		F = c
		goto c
	}
	aJ = m.G1
	W = aJ + 380
	X = U
	f = V
p:
	n = *I(p.Add(a, v(u(l1))+12))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(aK-t) < 88 {
		goto q
	}
	*I(p.Add(a, v(u(n))+4)) = t + 88
	d = t
r:
	Y = 88
	if d == 0 {
		E = Y
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = Z
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aQ
	if Z != 0 {
		goto s
	}
	aa = d
t:
	*I(p.Add(a, v(u(d))+4)) = aa
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = ab
	ac = d + 12
	if ab != 0 {
		goto u
	}
	ad = ac
v:
	*I(p.Add(a, v(u(d))+16)) = ad
	ae = 24
	base.MemoryCopy(m, d+ae, f+ae, i(57))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if w == 0 {
		goto w
	}
	aS = *I(p.Add(a, v(u(l1))+12))
	aT = Fn9478(m, w)
	a = m.M
	aU = Fn52155(m, aS, w, aT+1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = aU
w:
	if l2 == 0 {
		goto d
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 301, 1))) = b(af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if ah == af {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	aj = ah
	ak = ag
x:
	if ai == 0 {
		goto y
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	x = aW + 18
	al = ai
z:
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aX)
	am = al + -1
	if am != 0 {
		x = x + 20
		al = am
		goto z
	}
y:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if ao != 0 {
		aj = ao
		ak = an
		goto x
	}
d:
	*I(p.Add(a, u(d))) = 14814388
	*I(p.Add(a, v(u(d))+8)) = 0
	*I(p.Add(a, v(u(d))+4)) = d
	aY = *I(p.Add(a, u(f)))
	y = aY
A:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if h == 0 {
		goto B
	}
	o = *I(p.Add(a, v(u(l1))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	z = *I(p.Add(a, v(u(o))+4))
	if u(aZ-z) < 88 {
		goto C
	}
	*I(p.Add(a, v(u(o))+4)) = z + 88
	e = z
D:
	if e == 0 {
		E = Y
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ap
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = a5
	if ap != 0 {
		goto E
	}
	aq = e
F:
	*I(p.Add(a, v(u(e))+4)) = aq
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = ar
	if ar != 0 {
		goto G
	}
	as = e + 12
H:
	*I(p.Add(a, v(u(e))+16)) = as
	at = 24
	base.MemoryCopy(m, e+at, h+at, i(57))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	if A == 0 {
		goto I
	}
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = Fn9478(m, A)
	a = m.M
	a9 = Fn52155(m, a7, A, a8+1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = a9
I:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	C = *I(p.Add(a, v(u(q))+4))
	if u(bc-C) < 8 {
		goto J
	}
	*I(p.Add(a, v(u(q))+4)) = C + 8
	j = C
K:
	if j != 0 {
		goto L
	}
	bg = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))) = 0
M:
	bj = *I(p.Add(a, u(y)))
	y = bj
	goto A
h:
	H = aC
	goto i
j:
	L = aE
	goto k
l:
	O = aG
	goto m
n:
	Q = aI
	goto o
q:
	aL = Fn52150(m, n, 88)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		d = aL
		goto r
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = aP
	goto t
u:
	ad = aR
	goto v
B:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	D = *I(p.Add(a, v(u(r))+4))
	if u(bl-D) < 8 {
		goto N
	}
	*I(p.Add(a, v(u(r))+4)) = D + 8
	k = D
O:
	if k != 0 {
		goto P
	}
	bp = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = 0
Q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if av != 0 {
		X = au
		f = av
		goto p
	}
	F = c
	goto c
C:
	a0 = Fn52150(m, o, 88)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		e = a0
		goto D
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aq = a4
	goto F
G:
	as = a6
	goto H
J:
	bd = Fn52150(m, q, 8)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		j = bd
		goto K
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = e
	bh = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = j
	bi = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = bi + 1
	goto M
N:
	bm = Fn52150(m, r, 8)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		k = bm
		goto O
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = d
	bq = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = k
	br = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = br + 1
	goto Q
}
func Fn23092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, a1, c, a2, a3, a4, V, a5, a6, a7, a8, a9, W, ba, bb, A i
	var bc, bd, be, C, bf, D, bg, X, bh, bi, bj, bk, Y, f, bl, Z i
	var aa, bm, ab, ac, ad, E, bn, d, bo, ae, af, ag, bp, ah, ai, aj i
	var ak, al, am, bq, F, br, an, ao, ap, G, bs, e, bt, aq, ar, as i
	var bu, at, au, av, aw, ax, ay, bv, K, bw, az, aA, bx, by, aB, aC i
	var bz, aD, L, aE, bA, bB, bC, aF, t, g, aG, k, bD, bE, aH, bF i
	var N, aI, bG, aJ, w, l, aK, n, bH, bI, aL, bJ, O, aM, bK, aN i
	var aO, bL, aP, P, aQ, bM, bN, x, aR, y, o, aS, q, bO, bP, aT i
	var bQ, Q, aU, bR, aV, z, r, aW, s, bS, bT, aX, bU, R, aY, bV i
	var aZ, a0, bW, bX, bY j
	_, _ = bg, bj
	T = 0
	a1 = m.G0
	c = a1 - 688
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = T
	aZ = 0
	*J(p.Add(a, v(u(c))+280)) = aZ
	*I(p.Add(a, v(u(c))+276)) = T
	*J(p.Add(a, v(u(c))+268)) = aZ
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	a3 = Fn47111(m, a2, l1, c+280)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	V = 1
	if a3 != 0 {
		x = V
		goto c
	}
	a5 = *I(p.Add(a, v(u(l0))+1028))
	a6 = Fn47108(m, a5, l1, c+268)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		x = V
		goto c
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+-48)), 0, 4)))
	W = l1 + a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	A = m.T0[bb].(func(*base.Module, i) i)(m, W)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if be < 0 {
		goto d
	}
	C = A
e:
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bf != 2 {
		Y = C
		goto f
	}
	D = c + 64
	bg = Fn9465(m, D, C)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 48, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, X, D)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Y = D
f:
	f = Fn11138(m, c+52, Y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(Z)
	a0 = 0
	*J(p.Add(a, v(u(c))+32)) = a0
	*J(p.Add(a, v(u(c))+24)) = 35184372097024
	aa = 18399584
	*I(p.Add(a, v(u(c))+20)) = aa
	*I(p.Add(a, v(u(c))+16)) = aa
	*I(p.Add(a, v(u(c))+12)) = Z
	*I(p.Add(a, v(u(c))+44)) = 4192
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 17901712, 4)))
	*I(p.Add(a, v(u(c))+48)) = bm
	*J(p.Add(a, v(u(c))+4)) = a0
	ab = c + 8
	ac = *I(p.Add(a, v(u(c))+280))
	ad = *I(p.Add(a, v(u(c))+284))
	if ac == ad {
		goto g
	}
	E = ac
h:
	base.MemoryFill(m, c+292, i(0), i(393))
	Fn50492(m, 1, f, E, c+292)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	d = Fn16235(m, 424, c+12, 9685386)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))))
	if u(ae+-5) < 4 {
		goto i
	}
	if ae != 15 {
		goto j
	}
i:
	af = i(*H(p.Add(a, v(u(c))+292)))
	ag = i(*H(p.Add(a, v(u(c))+296)))
	ai = af
	aj = ag
	ak = af + ag + 1
k:
	al = ak & 65535
	if al == 0 {
		goto l
	}
	base.MemoryCopy(m, d+26, c+298, al)
l:
	*H(p.Add(a, v(u(d))+20)) = h(ai)
	*H(p.Add(a, v(u(d))+24)) = h(aj)
	*I(p.Add(a, v(u(d))+420)) = 1220
	*I(p.Add(a, v(u(d))+416)) = 509695
	am = 0
	*I(p.Add(a, v(u(d))+16)) = am
	*J(p.Add(a, u(d))) = 4294967306
	bq = i(*H(p.Add(a, v(u(c))+294)))
	*H(p.Add(a, v(u(d))+22)) = h(bq)
	F = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(d))+8)) = F
	if F == am {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = d + 8
m:
	*I(p.Add(a, v(u(d))+12)) = ab
	*I(p.Add(a, v(u(c))+8)) = d
	br = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = br + 1
	an = E + 12
	if an != ad {
		E = an
		goto h
	}
g:
	ao = *I(p.Add(a, v(u(c))+268))
	ap = *I(p.Add(a, v(u(c))+272))
	if ao == ap {
		goto n
	}
	G = ao
o:
	base.MemoryFill(m, c+292, i(0), i(393))
	Fn50492(m, 2, f, G, c+292)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	e = Fn16235(m, 424, c+12, 9685386)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))))
	if u(aq+-5) < 4 {
		goto p
	}
	if aq != 15 {
		goto q
	}
p:
	ar = i(*H(p.Add(a, v(u(c))+292)))
	as = i(*H(p.Add(a, v(u(c))+296)))
	au = ar
	av = as
	aw = ar + as + 1
r:
	ax = aw & 65535
	if ax == 0 {
		goto s
	}
	base.MemoryCopy(m, e+26, c+298, ax)
s:
	*H(p.Add(a, v(u(e))+20)) = h(au)
	*H(p.Add(a, v(u(e))+24)) = h(av)
	*I(p.Add(a, v(u(e))+420)) = 1220
	*I(p.Add(a, v(u(e))+416)) = 509695
	ay = 0
	*I(p.Add(a, v(u(e))+16)) = ay
	*J(p.Add(a, u(e))) = 4294967306
	bv = i(*H(p.Add(a, v(u(c))+294)))
	*H(p.Add(a, v(u(e))+22)) = h(bv)
	K = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(e))+8)) = K
	if K == ay {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = e + 8
t:
	*I(p.Add(a, v(u(e))+12)) = ab
	*I(p.Add(a, v(u(c))+8)) = e
	bw = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = bw + 1
	az = G + 12
	if az != ap {
		G = az
		goto o
	}
n:
	bW = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aA = Fn15020(m, l0+776, c+4, bW)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(c))+12))
	if aN == 0 {
		goto u
	}
	aO = 0
	*I(p.Add(a, v(u(c))+12)) = aO
	bL = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+24)) = bL
	*I(p.Add(a, v(u(c))+36)) = aO
	aP = 18399584
	*I(p.Add(a, v(u(c))+20)) = aP
	*I(p.Add(a, v(u(c))+16)) = aP
	P = aN
v:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, P)
	a = m.M
	if aQ != 0 {
		P = aQ
		goto v
	}
u:
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bM {
		x = aA
		goto c
	}
	bN = *I(p.Add(a, u(f)))
	Fn9058(m, bN)
	a = m.M
	x = aA
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = c + 268
	aR = c + 292
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if o == 0 {
		goto w
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if o == aS {
		Q = o
		aU = y
		goto x
	}
	q = aS + -12
y:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+11)), 0, 1))))
	if -1 < bO {
		goto z
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, bP)
	a = m.M
z:
	if q != o {
		q = q + -12
		goto y
	}
	aT = *I(p.Add(a, u(aR)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	Q = bQ
	aU = aT
x:
	*I(p.Add(a, v(u(y))+4)) = o
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	Fn9018(m, Q, bR-Q)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+292)) = c + 280
	aV = c + 292
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if r == 0 {
		goto A
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if r == aW {
		R = r
		aY = z
		goto B
	}
	s = aW + -12
C:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+11)), 0, 1))))
	if -1 < bS {
		goto D
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bT)
	a = m.M
D:
	if s != r {
		s = s + -12
		goto C
	}
	aX = *I(p.Add(a, u(aV)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	R = bU
	aY = aX
B:
	*I(p.Add(a, v(u(z))+4)) = r
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	Fn9018(m, R, bV-R)
	a = m.M
A:
	m.G0 = c + 688
	return x
a:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 268
	aF = c + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if g == 0 {
		goto E
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if g == aG {
		N = g
		aI = t
		goto F
	}
	k = aG + -12
G:
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k+11)), 0, 1))))
	if -1 < bD {
		goto H
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, bE)
	a = m.M
H:
	if k != g {
		k = k + -12
		goto G
	}
	aH = *I(p.Add(a, u(aF)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	N = bF
	aI = aH
F:
	*I(p.Add(a, v(u(t))+4)) = g
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	Fn9018(m, N, bG-N)
	a = m.M
E:
	*I(p.Add(a, v(u(c))+12)) = c + 280
	aJ = c + 12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l == 0 {
		goto I
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if l == aK {
		O = l
		aM = w
		goto J
	}
	n = aK + -12
K:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+11)), 0, 1))))
	if -1 < bH {
		goto L
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, bI)
	a = m.M
L:
	if n != l {
		n = n + -12
		goto K
	}
	aL = *I(p.Add(a, u(aJ)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	O = bJ
	aM = aL
J:
	*I(p.Add(a, v(u(w))+4)) = l
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	Fn9018(m, O, bK-O)
	a = m.M
I:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	return 0
d:
	C = bd
	goto e
b:
	by = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aB == 0 {
		goto M
	}
	aC = 0
	*I(p.Add(a, v(u(c))+12)) = aC
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+24)) = bz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aC
	aD = 18399584
	*I(p.Add(a, v(u(c))+20)) = aD
	*I(p.Add(a, v(u(c))+16)) = aD
	L = aB
N:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, L)
	a = m.M
	if aE != 0 {
		L = aE
		goto N
	}
M:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bA {
		goto O
	}
	bB = *I(p.Add(a, u(f)))
	Fn9058(m, bB)
	a = m.M
O:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
j:
	bp = i(*H(p.Add(a, v(u(c))+296)))
	ah = i(*H(p.Add(a, v(u(c))+292)))
	ai = ah
	aj = bp
	ak = ah
	goto k
q:
	bu = i(*H(p.Add(a, v(u(c))+296)))
	at = i(*H(p.Add(a, v(u(c))+292)))
	au = at
	av = bu
	aw = at
	goto r
}
func Fn25886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, c, G, K, L, f, N, aw, O, ax, ay, P, Q, az, aA, aB i
	var R, S, e, n, T, aC, aD, aE, k, s, V, aF, aG, W, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, X, g, aU, aV, aW i
	var aX, aY, aZ, a0, Y, Z, t, aa, a1, a2, ab, a3, a4, a5, a6, a7 i
	var a8, a9, ba, o, w, x, bb, bc, y, bd, ac, ad, ae, be, af, ag i
	var bf, z, bg, d, ah, A, bh, ai, bi, bj, aj, bk, bl, bm, q, bn i
	var bo, bp, bq, br, bs, bt, bu, C, ak, bv, bw, bx, by, al, D, E i
	var bz, r, bA, bB, l i
	var bC, bD, bE, am, an, bF, bG, bH, ao, ap, aq, bI, bJ, F, ar, bK j
	var bL, bM, as, bN, at, au, bO, bP j
	_ = bk
	av = m.G0
	c = av - 128
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if G == 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(l2))+4))
	L = K + G<<2
	f = K
	N = 0
e:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = Fn25977(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(f)))
	if O != ay {
		goto j
	}
	P = f + 4
	if P != L {
		f = P
		goto e
	}
	if N&1 != 0 {
		goto f
	}
g:
	aA = *I(p.Add(a, v(u(l2))+8))
	if aA == 0 {
		goto d
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	R = c + 72
	S = c + 64
	e = aB
	n = 0
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 188, 4)))
	bE = m.T0[aD].(func(*base.Module, i) j)(m, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = *I(p.Add(a, u(e)))
	am = bE & 2305843009213693951
	if am&(am+-1) != 0 {
		goto l
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = s
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = an
	V = c + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = V
	*I(p.Add(a, v(u(c))+52)) = V
	*I(p.Add(a, v(u(c))+108)) = c + 124
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = 14890
	*I(p.Add(a, v(u(c))+120)) = s
	*I(p.Add(a, v(u(c))+116)) = 14891
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 308, 4)))
	bF = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bF
	bG = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, u(c))) = bG
	W = m.T0[aG].(func(*base.Module, i, i, i, i, i) i)(m, k, c+8, c+108, c, c+52)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto m
	}
	a9 = *I(p.Add(a, v(u(c))+60))
	if -1 < a9 {
		o = W
		goto c
	}
	ba = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, ba)
	a = m.M
	o = W
c:
	*I(p.Add(a, u(e))) = o
	w = o
n:
	x = Fn25662(m, l0, w, e, c+56)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	switch bc + -2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	q = *I(p.Add(a, u(e)))
	if q == w {
		C = n
		goto h
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 116, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 12 {
		C = n
		goto h
	}
	br = *I(p.Add(a, u(q)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 672, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	C = base.B2i32(bt == 14) | n
h:
	ak = *I(p.Add(a, u(e)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 224, 4)))
	m.T0[bw].(func(*base.Module, i))(m, ak)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(l2))+8))
	al = by
	D = e + 4
	E = C
q:
	bz = *I(p.Add(a, v(u(l2))+4))
	if D != bz+al<<2 {
		e = D
		n = E
		goto k
	}
	r = 0
	if E&1 == r {
		l = r
		goto b
	}
	Fn25920(m, c+56, l0, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if l2 == c+56 {
		l = r
		goto b
	}
	bB = *I(p.Add(a, v(u(l2))+8))
	if bB == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l2))+8)) = 0
r:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, u(l2))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = bP
	l = r
b:
	m.G0 = c + 128
	return l
d:
	l = 0
	goto b
f:
	Fn25920(m, c+56, l0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l2 == c+56 {
		goto g
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, u(l2))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = bD
	goto g
j:
	*I(p.Add(a, u(f))) = O
	Q = f + 4
	if Q != L {
		f = Q
		N = 1
		goto e
	}
	goto f
a:
	return 0
l:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 116, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 2 {
		goto s
	}
	aP = *I(p.Add(a, u(e)))
	g = aP
t:
	if l1 != 0 {
		goto u
	}
	F = 2305843009213693951
i:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = t
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ar
	aa = c + 56
	*I(p.Add(a, v(u(c))+52)) = aa
	*J(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+40)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = c + 52
	*I(p.Add(a, v(u(c))+120)) = t
	*I(p.Add(a, v(u(c))+116)) = 14892
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+108)) = 14893
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 308, 4)))
	bK = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, v(u(c))+24)) = bK
	bL = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+16)) = bL
	ab = m.T0[a2].(func(*base.Module, i, i, i, i, i) i)(m, g, c+24, c+124, c+16, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto v
	}
	a7 = *I(p.Add(a, v(u(c))+60))
	if -1 < a7 {
		o = ab
		goto c
	}
	a8 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a8)
	a = m.M
	o = ab
	goto c
m:
	aI = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if -1 < aJ {
		goto w
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	Fn9058(m, aK)
	a = m.M
w:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
s:
	aQ = *I(p.Add(a, u(k)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 672, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = *I(p.Add(a, u(e)))
	if aS == 19 {
		w = X
		goto n
	}
	g = X
	goto t
u:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 188, 4)))
	ao = m.T0[aV].(func(*base.Module, i) j)(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	if ao == ao&ap {
		F = ap
		goto i
	}
	aY = *I(p.Add(a, u(g)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 188, 4)))
	aq = m.T0[aZ].(func(*base.Module, i) j)(m, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	if aq == aq&bI {
		goto x
	}
	Z = l1
y:
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	F = bJ
	goto i
x:
	Z = Y
	goto y
v:
	a4 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if -1 < a5 {
		goto z
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	Fn9058(m, a6)
	a = m.M
z:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
p:
	bf = *I(p.Add(a, v(u(l2))+8))
	if bf == 0 {
		goto A
	}
	*I(p.Add(a, v(u(l2))+8)) = 0
A:
	z = Fn9798(m, 168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if z == 0 {
		goto B
	}
	as = 0
	d = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = as
	ah = 1
	*I(p.Add(a, v(u(d))+136)) = ah
	*B(p.Add(a, v(u(d))+132)) = b(ah)
	A = 0
	*I(p.Add(a, v(u(d))+128)) = A
	*I(p.Add(a, v(u(d))+112)) = A
	bh = 8
	*B(p.Add(a, v(u(d))+98)) = b(bh)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(A)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = as
	bN = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	at = bN * 21
	if base.I32_wrap_i64(j(v(at)>>32)) != 0 {
		goto C
	}
	ai = base.I32_wrap_i64(at)
D:
	*I(p.Add(a, v(u(d))+80)) = ai
	bi = 8
	*B(p.Add(a, v(u(d))+98)) = b(bi)
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(bj)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	au = 0
	*J(p.Add(a, v(u(d))+144)) = au
	aj = 1
	*I(p.Add(a, v(u(d))+80)) = aj
	*H(p.Add(a, v(u(d))+103)) = h(aj)
	*I(p.Add(a, u(d))) = 9756752
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = au
B:
	*I(p.Add(a, v(u(c))+32)) = z
	bk = Fn13924(m, l2, c+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bm)
	l = x
	goto b
o:
	y = e + 4
	bd = *I(p.Add(a, v(u(l2))+4))
	ac = *I(p.Add(a, v(u(l2))+8))
	ad = bd + ac<<2
	if y == ad {
		af = ac
		goto E
	}
	ae = ad - y
	if ae == 0 {
		goto F
	}
	base.MemoryCopy(m, e, y, ae)
F:
	be = *I(p.Add(a, v(u(l2))+8))
	af = be
E:
	ag = af + -1
	*I(p.Add(a, v(u(l2))+8)) = ag
	al = ag
	D = e
	E = n
	goto q
C:
	ai = -1
	goto D
}
func Fn26480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, an, d, V, W, ao, g, ap, aq, ar, as, at, au, o, H, av i
	var aw, ax, ay, h, az, aA, K, X, aB, aC, L, aD, aE, aF, q, x i
	var e, aG, aH, r, aI, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, aS i
	var aT, s, N, aU, aV, y, Y, aW, n, aX, aY, aZ, a0, a1, a2, z i
	var A, a3, a4, a5, t, a6, a7, O, a8, a9, ba, Z, bb, c, C, bc i
	var aa, bd, ab, P, be, bf, bg, bh, bi, bj, bk, bl, bm, D, bn, bo i
	var bp, bq, ac, br, ad, ae, bs, f, af, bt, Q, bu, bv, bw, E, bx i
	var ag, by, bz, bA, ah, bB, ai, bC, bD, F, R, bE, bF, bG, S, aj i
	var bH, ak, bI, bJ, bK, T, al, am, bL, bM, bN, w i
	var bO, bP j
	_ = az
	G = 0
	an = m.G0
	d = an - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, 0, 17704304, 4))) = G
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = V
	if l1&V == G {
		q = l0
		x = G
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 0
	if l0 != 0 {
		o = l0
		goto p
	}
	W = Fn9012(m, 9272)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = Fn24075(m, W, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 3380, 4))) = d + 24
	*I(p.Add(a, v(u(d))+24)) = g
	ar = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4))) = g
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4404, 1))) = b(as)
	at = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(at+380)), 0, 4))) = g + 12
	au = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 6204, 4))) = au
	o = g
p:
	H = 0
	av = Fn15883(m, o, H, H, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26788(m, o)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	h = 0
	az = Fn29149(m, o, 1, 889151, h, h, h, h, h, h, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = av | ax
	if K != 1 {
		goto r
	}
	X = 0
	Fn52178(m, 1105, X, X)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	Fn25074(m, o, 0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(d))+24))
	if L == 0 {
		q = o
		x = K
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, L)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = 0
	x = K
i:
	if l1&2 != 0 {
		goto s
	}
	e = l1
t:
	if e&256 == 0 {
		r = x
		goto u
	}
	aG = Fn16064(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = x | aG
u:
	if e&8192 == 0 {
		l = r
		goto d
	}
	aI = 0
	aJ = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if aJ&1 == aI {
		l = r
		goto d
	}
	aK = 0
	aL = i(*B(p.Add(a, k[8])))
	if aL&2 == aK {
		l = r
		goto d
	}
	aM = Fn16047(m, 17823484, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = r | aM
d:
	if e&4096 == 0 {
		s = l
		goto e
	}
	aO = 0
	aP = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	if aP&1 == aO {
		s = l
		goto e
	}
	aQ = 0
	aR = i(*B(p.Add(a, k[8])))
	if aR&2 == aQ {
		s = l
		goto e
	}
	aS = Fn16047(m, 17823484, 2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = l | aS
e:
	if e&512 == 0 {
		y = s
		goto v
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = N
	*I(p.Add(a, v(u(d))+24)) = 15016
	aU = Fn26360(m, N, d+24, 1, 8, d+23)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = s | aU
v:
	if e&3072 != 0 {
		goto w
	}
	c = q
	C = 1
j:
	if e&16388 == 0 {
		F = y
		R = C
		goto f
	}
	if e&16384 == 0 {
		goto k
	}
	if c == 0 {
		goto k
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if bc == 0 {
		goto x
	}
	aa = 0
	Fn52178(m, 1192, aa, aa)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
g:
	w = 1
b:
	m.G0 = d + 32
	return w & 1
q:
	aq = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, W, 9272)
	a = m.M
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
a:
	return 0
s:
	e = l1 | 16128
	goto t
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 0
	if q != 0 {
		z = q
		goto y
	}
	Y = Fn9012(m, 9272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = Fn24075(m, Y, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 3380, 4))) = d + 24
	*I(p.Add(a, v(u(d))+24)) = n
	aZ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+384)), 0, 4))) = n
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4404, 1))) = b(a0)
	a1 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a1+380)), 0, 4))) = n + 12
	a2 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 6204, 4))) = a2
	z = n
y:
	if e&1024 == 0 {
		t = 1
		goto h
	}
	A = 0
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(18379848), 4)))))
	if a3 == 1 {
		t = A
		goto h
	}
	a4 = Fn43742(m, 18376512, z, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		t = A
		goto h
	}
	*I(p.Add(a, u(l3))) = -1
	t = A
h:
	if e&2048 == 0 {
		goto l
	}
	a6 = Fn45853(m, z)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto l
	}
	*I(p.Add(a, u(l3))) = -1
l:
	O = *I(p.Add(a, v(u(d))+24))
	if O == 0 {
		c = z
		C = t
		goto j
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Z = 0
	bb = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4))) = Z
	c = Z
	C = t
	goto j
z:
	aY = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, Y, 9272)
	a = m.M
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
f:
	if e&16 == 0 {
		goto m
	}
	if c == 0 {
		goto m
	}
	Fn9751(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
m:
	if e&128 == 0 {
		S = F
		aj = R
		goto A
	}
	bF = Fn45254(m, c, i(u(e&16384)>>14))
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	S = bF | F
	aj = 0
A:
	if e&2097152 == 0 {
		goto n
	}
	bH = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 17901400, 4)))
	if ak == bH {
		goto n
	}
	Fn20574(m, ak)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
n:
	if e&64 != 0 {
		goto B
	}
	T = S
	al = aj
C:
	if e&524288 == 0 {
		goto D
	}
	am = 0
	Fn25074(m, c, am, am)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
D:
	bM = *I(p.Add(a, u(l3)))
	if bM == -1 {
		goto E
	}
	*I(p.Add(a, u(l3))) = al
E:
	if (base.B2i32(c == 0)|T)&1 != 0 {
		w = T
		goto b
	}
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(6288), 4)))))
	w = base.B2i32(bN != 0)
	goto b
k:
	if c != 0 {
		goto F
	}
	ai = 31536000
G:
	bC = Fn23894(m, c, l2, base.B2i32(e&32768 == 0), ai)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	F = bC | y
	R = C
	goto f
x:
	ab = 1
	P = c + 5852
	be = Fn23149(m, P, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		w = ab
		goto b
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1500, 4)))
	bh = Fn23894(m, c, l2, base.B2i32(e&32768 == 0), bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn23151(m, P, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		F = bh | y
		R = 0
		goto f
	}
	Fn23150(m, P, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = ab
	goto b
F:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if bm == 0 {
		goto c
	}
	if l2 == 0 {
		goto H
	}
	D = l2
I:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	bp = Fn23898(m, c, bn, bo, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto g
	}
	ac = *I(p.Add(a, u(D)))
	if ac != 0 {
		D = ac
		goto I
	}
c:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1500, 4)))
	ai = bB
	goto G
H:
	br = *I(p.Add(a, v(u(c))+48))
	if br == 0 {
		goto c
	}
	ad = 0
	ae = 9359917
	bs = m.G0
	f = bs - 432
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 416, 8))) = 0
	base.MemoryFill(m, f, i(0), i(413))
	Fn12245(m, f+20, ad, ae, ae)
	a = m.M
	*I(p.Add(a, v(u(f))+420)) = 4414
	*I(p.Add(a, v(u(f))+416)) = 512374
	af = 0
	*I(p.Add(a, v(u(f))+16)) = af
	*I(p.Add(a, v(u(f))+4)) = 1
	*I(p.Add(a, u(f))) = ad
	Fn15005(m, f+424, c+860, f)
	a = m.M
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 428, 4)))
	m.G0 = f + 432
	Q = *I(p.Add(a, v(u(c))+48))
	if bt != af {
		goto J
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = bv
	Fn52178(m, 1099, 0, d+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
J:
	if Q == 0 {
		goto c
	}
	E = Q
K:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1808, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	if u(ag+-8) < 3 {
		goto o
	}
	if ag == 6 {
		goto o
	}
	by = *I(p.Add(a, u(E)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = bz
	Fn52178(m, 1099, 0, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
o:
	ah = *I(p.Add(a, v(u(E))+8))
	if ah != 0 {
		E = ah
		goto K
	}
	goto c
B:
	bJ = Fn45856(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	T = bJ | S
	al = 0
	goto C
}
func Fn27347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, W, c, X, g, Y, x, Z, y, aa, ab, ac, ad, z, ae, af i
	var ag, ah, A, ai, aj, n, C, ak, al, am, an, ao, l, ap, aq, ar i
	var as, D, at, au, d, av, aw, ax, E, ay, az, F, aA, aB, f, aC i
	var aD, aE, aF, G, K, aG, aH, L, o, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, q, aR, aS, aT, N, aU, aV, r, aW, aX, aY, O, aZ, a0 i
	var P, a1, a2, a3, a4, a5, a6, a7, a8, a9, s, Q, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, R, bl, T, bm, t, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, w, U, bE i
	var bF, bG i
	var V, k, bH, bI, bJ j
	_, _, _, _ = ag, ar, a5, bz
	e = 0
	W = m.G0
	c = W - 288
	m.G0 = c
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4))) = l1
	*B(p.Add(a, v(u(c))+279)) = b(e)
	*B(p.Add(a, v(u(c))+278)) = b(e)
	*I(p.Add(a, v(u(c))+268)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4))) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, v(u(c))+256)) = 0
	*I(p.Add(a, v(u(c))+224)) = l0
	*B(p.Add(a, v(u(c))+220)) = b(e)
	*I(p.Add(a, v(u(c))+252)) = c + 256
	*I(p.Add(a, v(u(c))+248)) = c + 268
	*I(p.Add(a, v(u(c))+244)) = c + 280
	*I(p.Add(a, v(u(c))+240)) = c + 272
	*I(p.Add(a, v(u(c))+236)) = c + 278
	*I(p.Add(a, v(u(c))+232)) = c + 279
	*I(p.Add(a, v(u(c))+228)) = c + 284
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 320, 4)))
	if x == e {
		y = e
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	y = Z
g:
	*I(p.Add(a, v(u(c))+272)) = y
	aa = Fn43760(m, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(c))+272))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 192, 1))))
	if ad&4 == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 252, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, z, 66)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+284))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 56, 4)))
	Fn23142(m, A, ai, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+268))
	C = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 544, 4)))
	*I(p.Add(a, v(u(c))+268)) = ak
	if n == 0 {
		l = C
		goto i
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	m.T0[am].(func(*base.Module, i))(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, u(g)))
	l = ao
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 4))) = 0
	ap = *I(p.Add(a, v(u(l))+212))
	aq = *I(p.Add(a, v(u(l))+216))
	ar = Fn7950(m, c+256, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = *I(p.Add(a, u(g)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 220, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 224, 4)))
	d = Fn9782(m, c+208, at, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+284))
	Fn23936(m, aw, g, 1, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(E)
	*I(p.Add(a, v(u(c))+72)) = E
	V = 0
	*J(p.Add(a, v(u(c))+64)) = V
	*J(p.Add(a, u(c))) = V
	base.MemoryFill(m, c+12, i(0), i(49))
	base.MemoryFill(m, c+80, i(0), i(60))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = k
	ay = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 2))) = h(ay)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 8))) = k
	*J(p.Add(a, v(u(c))+144)) = k
	*J(p.Add(a, v(u(c))+172)) = k
	*J(p.Add(a, v(u(c))+192)) = k
	*I(p.Add(a, v(u(c))+140)) = c + 136
	az = 1
	*B(p.Add(a, v(u(c))+200)) = b(az)
	F = *I(p.Add(a, v(u(c))+268))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 412, 4)))
	f = m.T0[aB].(func(*base.Module, i) i)(m, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	aD = *I(p.Add(a, v(u(c))+284))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aF < 0 {
		goto j
	}
	G = d
k:
	K = *I(p.Add(a, v(u(c))+280))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = 1
	o = Fn14755(m, aD, G, aG, aH, c, L, L, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto l
	}
	R = 0
	*B(p.Add(a, v(u(l0))+20)) = b(base.B2i32(o != R))
	bl = *I(p.Add(a, v(u(c))+272))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 192, 4)))
	bm = i(u(T)>>12) & 1
	*B(p.Add(a, v(u(c))+278)) = b(bm)
	if o == R {
		goto m
	}
	if T&4096 != 0 {
		goto n
	}
m:
	t = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+268)) = f
	if t == 0 {
		goto o
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	m.T0[bo].(func(*base.Module, i))(m, t)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = i(*B(p.Add(a, v(u(l0))+20)))
	if bq == 0 {
		goto f
	}
d:
	bw = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bw {
		goto c
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
c:
	bz = Fn27348(m, c+220)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = i(*S(p.Add(a, v(u(c))+267)))
	if -1 < bB {
		goto p
	}
	bC = *I(p.Add(a, v(u(c))+256))
	bD = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
p:
	w = *I(p.Add(a, v(u(c))+268))
	U = 0
	*I(p.Add(a, v(u(c))+268)) = U
	if w == U {
		goto q
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	m.T0[bF].(func(*base.Module, i))(m, w)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
q:
	m.G0 = c + 288
	return
r:
	bd = 0
	*B(p.Add(a, v(u(l0))+20)) = b(bd)
	be = *I(p.Add(a, v(u(c))+284))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 5180, 4)))
	*B(p.Add(a, v(u(c))+279)) = b(base.B2i32(bf != 2))
	bg = *I(p.Add(a, v(u(c))+280))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 100, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 1))))
	bk = (bj ^ -1) & 1
	*B(p.Add(a, v(u(c))+278)) = b(bk)
	goto c
a:
	a4 = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn27348(m, c+220)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 267, 1))))
	if -1 < a7 {
		goto s
	}
	a8 = *I(p.Add(a, v(u(c))+256))
	a9 = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	Q = 0
	*I(p.Add(a, v(u(c))+268)) = Q
	if s == Q {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	m.T0[bb].(func(*base.Module, i))(m, s)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
t:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
b:
	return
h:
	q = *I(p.Add(a, v(u(c))+280))
	aR = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, u(c))) = 10282684
	aS = Fn23974(m, aR, q, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 544, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Fn14698(m, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 576, 4)))
	O = m.T0[aY].(func(*base.Module, i, i) i)(m, r, aV)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if O == 0 {
		goto r
	}
	a0 = *I(p.Add(a, v(u(q))+100))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 48, 4)))
	m.T0[a2].(func(*base.Module, i, i, i))(m, P, O, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
e:
	aN = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aO {
		goto u
	}
	aP = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
l:
	aJ = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto v
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
v:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto e
j:
	G = aE
	goto k
n:
	if f == 0 {
		goto d
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	m.T0[bu].(func(*base.Module, i))(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto d
f:
	br = *I(p.Add(a, v(u(c))+284))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 5180, 4)))
	*B(p.Add(a, v(u(c))+279)) = b(base.B2i32(bs != 2))
	goto d
o:
	if o != 0 {
		goto d
	}
	goto f
	goto f
}
func Fn29304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, U, e, f, aO, g, V, x, W, C, q, r, y, X, aP i
	var Y, aQ, aR, aS, aT, aU, Z, aV, aW, E, F, G, K, aa, ab, aX i
	var aY, L, ac, k, N, ad, ae, af, aZ, a0, s, a1, a2, O, ag, ah i
	var a3, a4, a5, ai, P, a6, aj, a7, z, a8, ak, a9, ba, bb, bc, A i
	var bd, be, bf, bg, bh, al, bi, bj, am, l, Q, an, ao, ap, bk, bl i
	var t, bm, bn, R, aq, ar, bo, bp, bq, as, S, br, at, bs, au, bt i
	var av, bu, bv, bw, bx, w, by, bz, bA, bB, bC, aw, bD, bE, bF, bG i
	var bH, bI, bJ, bK, n, ax, ay, az, bL, bM, bN, bO, aA, bP, bQ, bR i
	var bS, bT, aB, bU, bV, aC, bW, bX, aD, bY, bZ, aE, b0, o i
	var aF, aG, aH, T, aI, b1, aJ, aK, aL, aM, b2, b3, b4, b5 d
	var b6, b7, b8, b9, ca, cb j
	_, _ = bC, bH
	aN = m.G0
	c = aN - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(T, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b1 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b1, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aM = aL
g:
	if base.F64_lt(aM, aJ) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b2, b3) != 0 {
		x = V
		goto d
	}
	b4 = *D(p.Add(a, v(u(e))+8))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b4, b5) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != W {
		goto h
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		o = W
		goto a
	}
h:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto i
	}
	Z = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+Z) < u(aW) {
		o = Z
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aY
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aZ + a0*s
	a1 = *I(p.Add(a, u(ac)))
	a2 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a1 + a2*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a3 = *I(p.Add(a, u(ad)))
	if ah == a3 {
		ai = ag
		goto k
	}
	a4 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a4 != 0 {
		goto l
	}
	a5 = *I(p.Add(a, u(N)))
	ai = a5
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	a8 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = a8
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	a9 = *I(p.Add(a, v(u(c))+352))
	ba = *I(p.Add(a, v(u(c))+348))
	if a9 == ba {
		o = z
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+356))
	bc = Fn29994(m, 0-ab, bb, e, f, r)
	a = m.M
	if bc != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bd = 1
	*B(p.Add(a, v(u(c))+292)) = b(bd)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	be = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = be
	bf = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bf
	bg = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bg
	bh = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bh
	*I(p.Add(a, v(u(c))+264)) = l1
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b6
	al = y + 8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b7
	bi = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bj
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bl = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bk + bl*t
	bm = *I(p.Add(a, u(am)))
	bn = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bm + bn*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	bo = *I(p.Add(a, u(an)))
	if ar == bo {
		as = aq
		goto o
	}
	bp = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if bp != 0 {
		goto p
	}
	bq = *I(p.Add(a, u(Q)))
	as = bq
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bt = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bt
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bu = *I(p.Add(a, v(u(c))+248))
	bv = *I(p.Add(a, v(u(c))+244))
	if bu == bv {
		goto e
	}
	bw = *I(p.Add(a, v(u(c))+252))
	bx = Fn29994(m, 0-aa, bw, f, e, r)
	a = m.M
	if bx != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = by
	bz = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bz
	bA = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bA
	bB = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bB
	*I(p.Add(a, v(u(c))+160)) = l2
	b8 = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = b8
	b9 = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = b9
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bC = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aQ
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aP
	bD = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bD
	ca = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ca
	bE = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bE
	cb = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cb
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bG = *I(p.Add(a, u(q)))
	bH = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto r
	}
	bJ = *I(p.Add(a, u(q)))
	bK = *I(p.Add(a, v(u(q))+4))
	n = bJ + (bF - bG)
s:
	if n == bK {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bL+-58)&255) {
		goto b
	}
	bM = 49
	*B(p.Add(a, u(az))) = b(bM)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aM = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a6 + aj
	*I(p.Add(a, u(N))) = P
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a7 + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = br + at
	*I(p.Add(a, u(Q))) = S
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bs + at
	aq = S
	goto n
e:
	bX = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = bX + aD
	bY = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = bZ + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b0 + 1
	goto m
r:
	return 0
t:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 9, 1))))
	if bS != 0 {
		goto w
	}
	bT = *I(p.Add(a, v(u(c))+252))
	aB = 24
	*I(p.Add(a, v(u(c))+252)) = bT + aB
	bU = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bU + aB
	bV = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bV + aC
	Fn30113(m, c+228, aC)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bW + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bN != 0 {
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bO != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 245 < u((bP+-58)&255) {
		goto b
	}
	bQ = 48
	*B(p.Add(a, u(aA))) = b(bQ)
	goto b
}
func Fn32928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, bs, c, A, aM, bt, bu, bv, bw, C, e, bx, by, k, aN, af i
	var ag, g, f, bz, bA, bB, bC, bD, bE, aO, bF, bG, aP, bH, bI, aQ i
	var aR, bJ, bK, aS, aT, aU, ah, bL, aV, aW, ai, aX, bM, bN, bO, aY i
	var bP, bQ, aZ, a0, a1, bR, a2, bS, a3, L, bT, bU, bV, bW, aj, ak i
	var al, bX, n, bY, bZ, b0, b1, N, a4, a5, O, am, an, ao, b2, o i
	var b3, b4, b5, b6, P, a6, Q, ap, b7, b8, b9, ca, aq, ar, cb, q i
	var cc, cd, ce, cf, R, S, a7, a8, T, as, at, cg, r, ch, ci, cj i
	var ck, E, au, U, a9, av, F, cl, cm, s, cn, ba, co, cp, bb, cq i
	var cr, G, cs, ct, cu, cv, cw, cx, aw, bc, cy, bd, V, cz, cA, cB i
	var cC, ax, ay, az, cD, t, cE, cF, cG, cH, W, be, bf, X, aA, aB i
	var aC, cI, w, cJ, cK, cL, cM, Y, bg, Z, aD, cN, cO, cP, cQ, aE i
	var aF, cR, x, cS, cT, cU, cV, aa, ab, bh, bi, ac, aG, aH, cW, y i
	var cX, cY, cZ, c0, H, ad, aI, aJ, K, c1, c2, l, aK, c3, c4, c5 i
	var c6, bj, c7, bk, c8, c9, bl, bm, bn, bo, z, bp, da, bq, br, db i
	var h i
	var aL, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq j
	var dr, ds, dt, du, dv, dw, dx, dy, dz j
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP d
	ae = 0
	bs = m.G0
	c = bs - 224
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if A == ae {
		h = ae
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 96, 1))))
	if bt != 1 {
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = *I(p.Add(a, v(u(aM))+72))
	if bu == bv {
		goto u
	}
t:
	bw = Fn32994(m, l0)
	a = m.M
	if base.B2i32(bw == 2) == 0 {
		h = ae
		goto a
	}
u:
	C = 0
	e = c + 200
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aN = Fn32994(m, l0)
	a = m.M
	af = base.B2i32(aN == 2)
	ag = 0
	aL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aL
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 4)))
	f = *I(p.Add(a, v(u(k))+204))
	bz = *I(p.Add(a, v(u(k))+180))
	bA = *I(p.Add(a, v(u(k))+184))
	if bz|bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, u(k)))
	if bB != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bC = i(*B(p.Add(a, v(u(k))+169)))
	if bC != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bD = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bD
	bE = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bE
	aO = l3 + 64
	bF = Fn29296(m, bx, aO)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bF)
	bG = Fn29296(m, by, aO)
	a = m.M
	aP = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aP))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aP))
	*B(p.Add(a, v(u(e))+10)) = b(bG)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	aX = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 96, 1))))
	if bM != 1 {
		G = 0
		goto b
	}
	bN = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, v(u(aX))+72))
	if bN != bO {
		G = 0
		goto b
	}
	aY = 0
	bP = i(*B(p.Add(a, v(u(e))+8)))
	if bP&1 == aY {
		G = aY
		goto b
	}
	bQ = i(*B(p.Add(a, v(u(e))+10)))
	if bQ&1 != 0 {
		G = 0
		goto b
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dc
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = dd
	base.MemoryCopy(m, c+56, l2+24, i(144))
	aZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = aZ
	a0 = 1
	*I(p.Add(a, v(u(c))+128)) = a0
	if ai&a0 == aZ {
		goto y
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	a1 = 4
	*I(p.Add(a, v(u(c))+72)) = a1
	bR = i(*B(p.Add(a, v(u(e))+11)))
	if bR != 0 {
		goto z
	}
	a2 = a1
A:
	*I(p.Add(a, v(u(c))+56)) = a2
B:
	dg = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dg
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l3+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = di
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = dj
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l3+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dk
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(l3+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dl
	cq = 0
	*B(p.Add(a, v(u(c))+132)) = b(cq)
	dm = *J(p.Add(a, v(u(l3))+112))
	*J(p.Add(a, v(u(c))+96)) = dm
	dn = *J(p.Add(a, v(u(l3))+136))
	*J(p.Add(a, v(u(c))+160)) = dn
	Fn32933(m, l5, c+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto n
	}
	G = 1
b:
	cs = Fn32994(m, l0)
	a = m.M
	if base.B2i32(cs == 2) == 0 {
		h = C
		goto a
	}
	if A == 1 {
		goto C
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if ct != 1 {
		h = C
		goto a
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cu&1 == 0 {
		goto o
	}
	h = C
a:
	m.G0 = c + 224
	return h
v:
	aU = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aU))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bL = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bL)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aV = 1
E:
	if aN == 2 {
		goto F
	}
	aW = 1
G:
	*I(p.Add(a, u(e))) = aW
	goto e
w:
	bJ = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bJ
	bK = Fn29628(m, g, ag)
	a = m.M
	aS = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aS))
	*I(p.Add(a, v(u(e))+4)) = bK
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aT))
	goto e
x:
	bH = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bH
	bI = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bI
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aQ))
	aR = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aR))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aR))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aQ))
	goto e
D:
	aV = 3
	goto E
F:
	aW = aV
	goto G
y:
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = de
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = df
	bS = i(*B(p.Add(a, v(u(e))+11)))
	if bS != 1 {
		goto H
	}
	a3 = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT != 0 {
		goto I
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
I:
	bW = *I(p.Add(a, v(u(l1))+16))
	aj = bW + -24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bX = m.G0
	n = bX - 16
	m.G0 = n
	bY = Fn29296(m, ak, L)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	bZ = Fn29296(m, ak, aj)
	a = m.M
	if bZ != 0 {
		N = al
		goto f
	}
	b0 = Fn29296(m, L, aj)
	a = m.M
	if b0 != 0 {
		N = al
		goto f
	}
	dA = Fn30095(m, L, ak, a3)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dA
	dB = Fn30095(m, L, aj, a3)
	a = m.M
	*D(p.Add(a, u(n))) = dB
	b1 = Fn30049(m, n+8, n)
	a = m.M
	N = b1
f:
	m.G0 = n + 16
	a4 = 16
	a5 = c + a4
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b2 = m.G0
	o = b2 - a4
	m.G0 = o
	b3 = Fn29296(m, an, O)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	b4 = Fn29296(m, an, am)
	a = m.M
	if b4 != 0 {
		P = ao
		goto g
	}
	b5 = Fn29296(m, O, am)
	a = m.M
	if b5 != 0 {
		P = ao
		goto g
	}
	dC = Fn30095(m, O, an, a5)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dC
	dD = Fn30095(m, O, am, a5)
	a = m.M
	*D(p.Add(a, u(o))) = dD
	b6 = Fn30049(m, o+8, o)
	a = m.M
	P = b6
g:
	m.G0 = o + 16
	a6 = c + 16
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b7 = i(*B(p.Add(a, v(u(l1))+32)))
	if b7 != 0 {
		goto J
	}
	b8 = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, b8, l1+16)
	a = m.M
	b9 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b9)
J:
	ca = *I(p.Add(a, v(u(l1))+16))
	aq = ca + -24
	ar = 0
	cb = m.G0
	q = cb - 16
	m.G0 = q
	cc = Fn29296(m, aq, Q)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	cd = Fn29296(m, aq, ap)
	a = m.M
	if cd != 0 {
		R = ar
		goto h
	}
	ce = Fn29296(m, Q, ap)
	a = m.M
	if ce != 0 {
		R = ar
		goto h
	}
	dE = Fn30095(m, Q, aq, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dE
	dF = Fn30095(m, Q, ap, a6)
	a = m.M
	*D(p.Add(a, u(q))) = dF
	cf = Fn30049(m, q+8, q)
	a = m.M
	R = cf
h:
	m.G0 = q + 16
	au = N
	U = P
	a9 = 3
	av = R
K:
	F = c + 8
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
c:
	cl = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+72)) = cl
	cm = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+136)) = cm
	*I(p.Add(a, v(u(c))+4)) = a9
	s = c + 32
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = cn
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	co = base.B2i32(ba != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 1))) = b(co)
	if ba != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+40)) = 4
L:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 104, 4)))
	switch cp + -2 {
	case 0:
		goto M
	case 1:
		bb = 4
		goto q
	default:
	}
N:
	goto B
z:
	a2 = 3
	goto A
H:
	S = 0
	a7 = 16
	a8 = c + a7
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cg = m.G0
	r = cg - a7
	m.G0 = r
	ch = Fn29296(m, at, T)
	a = m.M
	if ch != 0 {
		E = S
		goto i
	}
	ci = Fn29296(m, at, as)
	a = m.M
	if ci != 0 {
		E = S
		goto i
	}
	cj = Fn29296(m, T, as)
	a = m.M
	if cj != 0 {
		E = S
		goto i
	}
	dG = Fn30095(m, T, at, a8)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dG
	dH = Fn30095(m, T, as, a8)
	a = m.M
	*D(p.Add(a, u(r))) = dH
	ck = Fn30049(m, r+8, r)
	a = m.M
	E = ck
i:
	m.G0 = r + 16
	au = E
	U = E
	a9 = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+104)) = bb
	goto N
M:
	bb = 1
	goto q
n:
	return 0
o:
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = do
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = dp
	base.MemoryCopy(m, c+56, l2+24, i(144))
	cx = *I(p.Add(a, u(k)))
	if u(cx) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	bc = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bc
U:
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = bl
	bm = base.B2i32(A != 1)
	if A != 1 {
		goto V
	}
	bn = bl
W:
	bo = l3 + bn
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(bo+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ds
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(bo+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dt
	z = l3 + bm*56
	du = *J(p.Add(a, base.MemoryEA(m, v(u(z+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = du
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = dv
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(z+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dw
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(z+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dx
	*I(p.Add(a, v(u(c))+128)) = 2
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = dy
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = dz
	if A != 1 {
		goto X
	}
	bp = c + 211
Y:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = 3
	*I(p.Add(a, v(u(c))+72)) = bq
	if da&1 != 0 {
		goto Z
	}
	br = 4
aa:
	*I(p.Add(a, v(u(c))+56)) = br
	Fn32933(m, l5, c+32)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto n
	}
	h = G | (bm&ai ^ 1)
	goto a
C:
	cv = i(*B(p.Add(a, v(u(e))+9)))
	if cv != 1 {
		h = C
		goto a
	}
	cw = i(*B(p.Add(a, v(u(e))+10)))
	if cw&1 != 0 {
		h = C
		goto a
	}
	goto o
R:
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = dr
	cy = i(*B(p.Add(a, v(u(e))+11)))
	if cy != 1 {
		goto ab
	}
	bd = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cz != 0 {
		goto ac
	}
	cA = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, cA, l1+16)
	a = m.M
	cB = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cB)
ac:
	cC = *I(p.Add(a, v(u(l1))+16))
	ax = cC + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cD = m.G0
	t = cD - 16
	m.G0 = t
	cE = Fn29296(m, ay, V)
	a = m.M
	if cE != 0 {
		W = az
		goto j
	}
	cF = Fn29296(m, ay, ax)
	a = m.M
	if cF != 0 {
		W = az
		goto j
	}
	cG = Fn29296(m, V, ax)
	a = m.M
	if cG != 0 {
		W = az
		goto j
	}
	dI = Fn30095(m, V, ay, bd)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dI
	dJ = Fn30095(m, V, ax, bd)
	a = m.M
	*D(p.Add(a, u(t))) = dJ
	cH = Fn30049(m, t+8, t)
	a = m.M
	W = cH
j:
	m.G0 = t + 16
	be = 16
	bf = c + be
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cI = m.G0
	w = cI - be
	m.G0 = w
	cJ = Fn29296(m, aB, X)
	a = m.M
	if cJ != 0 {
		Y = aC
		goto k
	}
	cK = Fn29296(m, aB, aA)
	a = m.M
	if cK != 0 {
		Y = aC
		goto k
	}
	cL = Fn29296(m, X, aA)
	a = m.M
	if cL != 0 {
		Y = aC
		goto k
	}
	dK = Fn30095(m, X, aB, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dK
	dL = Fn30095(m, X, aA, bf)
	a = m.M
	*D(p.Add(a, u(w))) = dL
	cM = Fn30049(m, w+8, w)
	a = m.M
	Y = cM
k:
	m.G0 = w + 16
	bg = c + 16
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cN = i(*B(p.Add(a, v(u(l1))+32)))
	if cN != 0 {
		goto ad
	}
	cO = *I(p.Add(a, v(u(l1))+12))
	Fn32985(m, l1, cO, l1+16)
	a = m.M
	cP = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cP)
ad:
	cQ = *I(p.Add(a, v(u(l1))+16))
	aE = cQ + -24
	aF = 0
	cR = m.G0
	x = cR - 16
	m.G0 = x
	cS = Fn29296(m, aE, Z)
	a = m.M
	if cS != 0 {
		aa = aF
		goto l
	}
	cT = Fn29296(m, aE, aD)
	a = m.M
	if cT != 0 {
		aa = aF
		goto l
	}
	cU = Fn29296(m, Z, aD)
	a = m.M
	if cU != 0 {
		aa = aF
		goto l
	}
	dM = Fn30095(m, Z, aE, bg)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dM
	dN = Fn30095(m, Z, aD, bg)
	a = m.M
	*D(p.Add(a, u(x))) = dN
	cV = Fn30049(m, x+8, x)
	a = m.M
	aa = cV
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ae:
	K = c + 8
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 17179869188
d:
	c1 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c1
	c2 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = c2
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if u(aK+-1) < 2 {
		goto af
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if 1 < u(c3+-1) {
		goto ag
	}
af:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+24)) = c4
ag:
	c5 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 1))) = b(c5)
	if aK != 3 {
		goto ah
	}
	*I(p.Add(a, v(u(l))+40)) = 4
ah:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	switch c6 + -2 {
	case 0:
		goto ai
	case 1:
		bj = 4
		goto s
	default:
	}
aj:
	c7 = *I(p.Add(a, v(u(c))+72))
	bk = 4
	c8 = *I(p.Add(a, v(u(c))+136))
	c9 = base.B2i32(c7 == bk) & base.B2i32(c8 == bk)
	*B(p.Add(a, v(u(c))+132)) = b(c9)
	goto U
S:
	bc = 4
	goto T
ab:
	ab = 0
	bh = 16
	bi = c + bh
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cW = m.G0
	y = cW - bh
	m.G0 = y
	cX = Fn29296(m, aH, ac)
	a = m.M
	if cX != 0 {
		H = ab
		goto m
	}
	cY = Fn29296(m, aH, aG)
	a = m.M
	if cY != 0 {
		H = ab
		goto m
	}
	cZ = Fn29296(m, ac, aG)
	a = m.M
	if cZ != 0 {
		H = ab
		goto m
	}
	dO = Fn30095(m, ac, aH, bi)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dO
	dP = Fn30095(m, ac, aG, bi)
	a = m.M
	*D(p.Add(a, u(y))) = dP
	c0 = Fn30049(m, y+8, y)
	a = m.M
	H = c0
m:
	m.G0 = y + 16
	ad = H
	aI = ab
	aJ = H
	goto ae
r:
	if aI*ad == -1 {
		goto ak
	}
	if aJ == -1 {
		goto al
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 8589934593
	goto d
ak:
	if ad == -1 {
		goto am
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 8589934593
	goto d
al:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4294967298
	goto d
am:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+104)) = bj
	goto aj
ai:
	bj = 1
	goto s
V:
	bn = 24
	goto W
X:
	bp = c + 223
	goto Y
Z:
	br = bq
	goto aa
}
func Fn39140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, q, P, e, f, r, Q, k, s, t, aC, aD, aE, R, aF i
	var aG, aH, aI, aJ, S, aK, aL, y, z, aM, aN, T, U, aO, A, C i
	var E, V, W, aP, aQ, F, X, g, G, Y, Z, aa, aR, aS, w, aT i
	var aU, H, ab, ac, aV, aW, aX, ad, K, aY, ae, aZ, x, a0, af, a1 i
	var a2, a3, a4, l, a5, a6, a7, a8, a9, ba, bb, ag, h, L, ah, ai i
	var aj, bc, bd, N, be, bf, ak, al, am, bg, bh, an, bi, ao, bj, bk i
	var ap, bl, aq, bm, bn, bo, bp, O, bq, br, bs, ar, bt, as, at, bu i
	var bv, bw, bx, by, bz, bA, bB, n, bC, bD, bE, bF, au, bG, bH, bI i
	var bJ, av, bK, bL, bM, bN, aw, bO, bP, bQ, bR, bS, ax, bT, bU, ay i
	var bV, bW, az, bX, bY, aA, bZ, o i
	var b0, b1, b2, b3, b4, b5, b6, b7 d
	var b8, b9 j
	_ = by
	aB = m.G0
	c = aB - 336
	m.G0 = c
	q = 1
	P = 24
	e = l1 + P
	f = l2 + P
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b0, b1) != 0 {
		r = q
		goto c
	}
	b2 = *D(p.Add(a, u(e)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b2, b3) != 0 {
		r = q
		goto c
	}
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b4, b5) != 0 {
		r = q
		goto c
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto a
	}
	Q = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != Q {
		goto f
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		o = Q
		goto a
	}
f:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto g
	}
	S = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+S) < u(aL) {
		o = S
		goto a
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	*I(p.Add(a, v(u(c))+328)) = y
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	T = aM + aN*44
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	A = T + 4
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = E
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aQ
	F = 0
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = F
	*I(p.Add(a, v(u(c))+300)) = F
	X = c + 328
	g = c + 308
	G = c + 304
	Y = c + 300
	Z = c + 316
	aa = c + 312
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aS = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aR + aS*w
	aT = *I(p.Add(a, u(X)))
	aU = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aT + aU*w + w
	H = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = H + w
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = H
	ab = H
j:
	ac = *I(p.Add(a, u(g)))
	aV = *I(p.Add(a, u(Y)))
	if ac == aV {
		ad = ab
		goto k
	}
	aW = Fn29510(m, W, ac, l1+w, f, t)
	a = m.M
	if aW != 0 {
		goto l
	}
	aX = *I(p.Add(a, u(G)))
	ad = aX
k:
	*I(p.Add(a, u(g))) = ad
	x = 1
	*B(p.Add(a, v(u(c))+296)) = b(x)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = y
	a0 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = a0
	Fn29670(m, c+284, x)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + 24
	Fn29670(m, c+284, 1)
	a = m.M
m:
	a1 = *I(p.Add(a, v(u(c))+304))
	a2 = *I(p.Add(a, v(u(c))+300))
	if a1 == a2 {
		o = x
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+308))
	a4 = Fn29510(m, 0-W, a3, e, f, t)
	a = m.M
	if a4 != 0 {
		o = x
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	a5 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a5)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = y
	a6 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = a6
	a7 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = a7
	a8 = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = a8
	a9 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = a9
	*I(p.Add(a, v(u(c))+248)) = l1
	ba = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bb
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	ag = c + 320
	h = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bd = *I(p.Add(a, v(u(l2))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bc + (l-bd)*N
	be = *I(p.Add(a, u(ag)))
	bf = *I(p.Add(a, v(u(l2))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = be + (l-bf)*N + ak
	al = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
n:
	am = *I(p.Add(a, u(h)))
	bg = *I(p.Add(a, u(ah)))
	if am == bg {
		goto d
	}
	bh = Fn29510(m, V, am+-24, l2+N, e, t)
	a = m.M
	if bh == 0 {
		goto d
	}
	an = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = an + -24
	*I(p.Add(a, u(L))) = an
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ai))) = bi + ao
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bj + ao
	goto n
a:
	m.G0 = c + 336
	return o
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	A = aO + U*24
	goto i
l:
	K = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = K + 24
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = aY + ae
	*I(p.Add(a, u(G))) = K
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aZ + ae
	ab = K
	goto j
o:
	o = 0
	goto a
p:
	ap = 1
	*B(p.Add(a, v(u(c))+224)) = b(ap)
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+216)) = E
	bl = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bl
	Fn30981(m, c+212, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+232)) = aq + -24
	Fn30981(m, c+212, 1)
	a = m.M
q:
	bm = *I(p.Add(a, v(u(c))+232))
	bn = *I(p.Add(a, v(u(c))+228))
	if bm == bn {
		goto e
	}
	bo = *I(p.Add(a, v(u(c))+236))
	bp = Fn29510(m, 0-V, bo+-24, f, e, t)
	a = m.M
	if bp != 0 {
		goto e
	}
	O = 0
	*B(p.Add(a, v(u(c))+208)) = b(O)
	*B(p.Add(a, v(u(c))+204)) = b(O)
	*I(p.Add(a, v(u(c))+200)) = C
	*I(p.Add(a, v(u(c))+196)) = E
	bq = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bq
	br = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = br
	bs = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = bs + ar
	bt = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bt + ar
	*I(p.Add(a, v(u(c))+176)) = l2
	as = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4))) = O
	at = -1
	*I(p.Add(a, v(u(c))+60)) = at
	*I(p.Add(a, v(u(c))+44)) = aF
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = aE
	bu = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = bu
	b8 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = b8
	bv = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bv
	b9 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = b9
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bx = *I(p.Add(a, u(s)))
	by = Fn38682(m, c+248, c+176, as, aC, t, s)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto r
	}
	bA = *I(p.Add(a, u(s)))
	bB = *I(p.Add(a, v(u(s))+4))
	n = bA + (bw - bx)
s:
	if n == bB {
		goto t
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	switch bC + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
b:
	n = n + 168
	goto s
d:
	bk = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(h))) = bk
	goto p
e:
	bW = *I(p.Add(a, v(u(c))+308))
	az = 24
	*I(p.Add(a, v(u(c))+308)) = bW + az
	bX = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bX + az
	bY = *I(p.Add(a, v(u(c))+316))
	aA = 1
	*I(p.Add(a, v(u(c))+316)) = bY + aA
	Fn29670(m, c+284, aA)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bZ + 1
	goto m
r:
	return 0
t:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 9, 1))))
	if bR != 0 {
		goto o
	}
	bS = *I(p.Add(a, v(u(c))+236))
	ax = -24
	*I(p.Add(a, v(u(c))+236)) = bS + ax
	bT = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bT + ax
	bU = *I(p.Add(a, v(u(c))+244))
	ay = 1
	*I(p.Add(a, v(u(c))+244)) = bU + ay
	Fn30981(m, c+212, ay)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bV + 1
	goto q
u:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bN != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if 245 < u((bO+-58)&255) {
		goto b
	}
	bP = 48
	*B(p.Add(a, v(u(aw))+1)) = b(bP)
	goto b
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	if 246 < u((bK+-58)&255) {
		goto x
	}
	bL = 49
	*B(p.Add(a, v(u(av))+1)) = b(bL)
x:
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(bM)
	goto b
v:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(n+104)), 0, 4)))
	au = bE + bF*44
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	bH = *I(p.Add(a, v(u(au))+28))
	if bG != bH {
		goto b
	}
	bI = *I(p.Add(a, u(k)))
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))) = b(bJ)
	goto b
}
func Fn39388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, o, R, e, f, q, S, y, r, s, aD, aE, aF, T, aG i
	var aH, aI, aJ, aK, U, aL, aM, V, aN, C, E, F, aO, aP, W, X i
	var aQ, G, K, L, Y, Z, aR, aS, t, aa, g, N, ab, ac, ad, aT i
	var aU, O, aV, aW, ae, af, ag, aX, aY, ah, aZ, ai, a0, a1, z, a2 i
	var aj, a3, a4, a5, a6, l, a7, a8, a9, ba, A, bb, bc, bd, ak, k i
	var P, al, am, an, be, bf, Q, bg, bh, ao, ap, bi, bj, aq, bk, ar i
	var bl, bm, as, bn, at, bo, bp, bq, br, w, bs, bt, bu, au, bv, bw i
	var av, bx, by, bz, bA, bB, bC, bD, bE, x, bF, aw, bG, bH, bI, bJ i
	var bK, ax, bL, bM, bN, bO, bP, ay, bQ, bR, az, bS, bT, aA, bU, bV i
	var aB, bW, n i
	var bX, bY, bZ, b0, b1, b2, b3, b4 d
	var b5, b6 j
	_, _ = bw, bB
	aC = m.G0
	c = aC - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, u(e)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bZ, b0) != 0 {
		q = o
		goto b
	}
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b2 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b1, b2) != 0 {
		q = o
		goto b
	}
	b3 = *D(p.Add(a, v(u(e))+8))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b3, b4) != 0 {
		q = o
		goto b
	}
	q = 0
b:
	if q != 0 {
		n = o
		goto a
	}
	S = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != S {
		goto h
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		n = S
		goto a
	}
h:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto i
	}
	U = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+U) < u(aM) {
		n = U
		goto a
	}
i:
	V = *I(p.Add(a, v(u(l1))+16))
	if -1 < V {
		goto j
	}
	C = T + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aP = *I(p.Add(a, v(u(l2))+12))
	W = aO + aP*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = W + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aS
	t = 0
	*I(p.Add(a, v(u(c))+276)) = t
	*I(p.Add(a, v(u(c))+272)) = t
	*I(p.Add(a, v(u(c))+268)) = t
	aa = c + 296
	g = c + 276
	N = c + 272
	ab = c + 268
	ac = c + 284
	ad = c + 280
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aU = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + (t-aU)*O
	aV = *I(p.Add(a, u(aa)))
	aW = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aV + (t-aW)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(ab)))
	if ag == aX {
		goto d
	}
	aY = Fn29510(m, Z, ag+-24, l1+O, f, s)
	a = m.M
	if aY == 0 {
		goto d
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = aZ + ai
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a0 + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	C = aN + V*24
	goto k
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	G = aQ + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a2 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a2
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a3 = *I(p.Add(a, v(u(c))+272))
	a4 = *I(p.Add(a, v(u(c))+268))
	if a3 == a4 {
		n = z
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+276))
	a6 = Fn29510(m, 0-Z, a5+-24, e, f, s)
	a = m.M
	if a6 != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	a7 = 1
	*B(p.Add(a, v(u(c))+244)) = b(a7)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	a8 = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = a8
	a9 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = a9
	*I(p.Add(a, v(u(c))+216)) = l1
	ba = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = ba + A
	bb = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bb + A
	bc = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bd
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bf = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + (l-bf)*Q
	bg = *I(p.Add(a, u(ak)))
	bh = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bg + (l-bh)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(al)))
	if ap == bi {
		goto e
	}
	bj = Fn29510(m, Y, ap+-24, l2+Q, e, s)
	a = m.M
	if bj == 0 {
		goto e
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bk + ar
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bl + ar
	goto q
d:
	a1 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a1
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bn = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bn
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bo = *I(p.Add(a, v(u(c))+200))
	bp = *I(p.Add(a, v(u(c))+196))
	if bo == bp {
		goto f
	}
	bq = *I(p.Add(a, v(u(c))+204))
	br = Fn29510(m, 0-Y, bq+-24, f, e, s)
	a = m.M
	if br != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bs = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bs
	bt = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bt
	bu = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = bu + au
	bv = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bv + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bw = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aG
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aF
	bx = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bx
	b5 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b5
	by = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = by
	b6 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = b6
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bA = *I(p.Add(a, u(r)))
	bB = Fn37211(m, c+216, c+144, c, aD, s, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto u
	}
	bD = *I(p.Add(a, u(r)))
	bE = *I(p.Add(a, v(u(r))+4))
	x = bD + (bz - bA)
v:
	if x == bE {
		goto w
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bF + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bK != 4 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if 247 < u((bL+-58)&255) {
		goto g
	}
	bM = 50
	*B(p.Add(a, u(ax))) = b(bM)
g:
	x = x + 144
	goto v
e:
	bm = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bm
	goto s
f:
	bT = *I(p.Add(a, v(u(c))+276))
	aA = -24
	*I(p.Add(a, v(u(c))+276)) = bT + aA
	bU = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bU + aA
	bV = *I(p.Add(a, v(u(c))+284))
	aB = 1
	*I(p.Add(a, v(u(c))+284)) = bV + aB
	Fn30981(m, c+252, aB)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bW + 1
	goto p
u:
	return 0
w:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 9, 1))))
	if bO != 0 {
		goto r
	}
	bP = *I(p.Add(a, v(u(c))+204))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bP + ay
	bQ = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bQ + ay
	bR = *I(p.Add(a, v(u(c))+212))
	az = 1
	*I(p.Add(a, v(u(c))+212)) = bR + az
	Fn30981(m, c+180, az)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bS + 1
	goto t
x:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))) = b(bJ)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bG+-58)&255) {
		goto c
	}
	bH = 50
	*B(p.Add(a, u(aw))) = b(bH)
	goto c
}
func Fn39407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, c, q, R, e, f, r, S, l, s, t, aE, T, aF, aG, aH i
	var aI, aJ, aK, aL, U, aM, aN, aO, aP, V, A, C, W, aQ, E, F i
	var G, X, Y, aR, aS, K, Z, g, L, aa, ab, ac, aT, aU, w, aV i
	var aW, N, ad, ae, aX, aY, aZ, af, O, a0, ag, a1, z, a2, ah, a3 i
	var a4, a5, a6, n, a7, a8, a9, ba, bb, bc, bd, ai, k, P, aj, ak i
	var al, be, bf, Q, bg, bh, am, an, ao, bi, bj, ap, bk, aq, bl, bm i
	var ar, bn, as, bo, bp, bq, br, x, bs, bt, bu, at, bv, bw, au, bx i
	var by, bz, bA, bB, bC, bD, bE, y, bF, av, bG, bH, aw, bI, bJ, ax i
	var bK, bL, bM, bN, ay, bO, bP, bQ, bR, bS, az, bT, bU, aA, bV, bW i
	var aB, bX, bY, aC, bZ, o i
	var b0, b1, b2, b3, b4, b5, b6, b7 d
	var b8, b9 j
	_, _ = bw, bB
	aD = m.G0
	c = aD - 320
	m.G0 = c
	q = 1
	R = 24
	e = l1 + R
	f = l2 + R
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b0, b1) != 0 {
		r = q
		goto c
	}
	b2 = *D(p.Add(a, u(e)))
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b2, b3) != 0 {
		r = q
		goto c
	}
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b4, b5) != 0 {
		r = q
		goto c
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto b
	}
	S = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aE = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aI != S {
		goto f
	}
	aJ = *I(p.Add(a, v(u(l1))+64))
	aK = *I(p.Add(a, v(u(l1))+68))
	if u(aJ+1) < u(aK) {
		o = S
		goto b
	}
f:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aL != 1 {
		goto g
	}
	U = 1
	aM = *I(p.Add(a, v(u(l2))+64))
	aN = *I(p.Add(a, v(u(l2))+68))
	if u(aM+U) < u(aN) {
		o = U
		goto b
	}
g:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+12))
	V = aO + aP*20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = C
	*I(p.Add(a, v(u(c))+312)) = A
	W = *I(p.Add(a, v(u(l2))+16))
	if -1 < W {
		goto h
	}
	E = T + 4
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+308)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+304)) = G
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aS
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aU = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + aU*w
	aV = *I(p.Add(a, u(Z)))
	aW = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aV + aW*w + w
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + w
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(aa)))
	if ae == aX {
		af = ad
		goto k
	}
	aY = Fn29510(m, Y, ae, l1+w, f, t)
	a = m.M
	if aY != 0 {
		goto l
	}
	aZ = *I(p.Add(a, u(L)))
	af = aZ
k:
	*I(p.Add(a, u(g))) = af
	z = 1
	*B(p.Add(a, v(u(c))+280)) = b(z)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	a2 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a2
	Fn29670(m, c+268, z)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	a3 = *I(p.Add(a, v(u(c))+288))
	a4 = *I(p.Add(a, v(u(c))+284))
	if a3 == a4 {
		o = z
		goto b
	}
	a5 = *I(p.Add(a, v(u(c))+292))
	a6 = Fn29510(m, 0-Y, a5, e, f, t)
	a = m.M
	if a6 != 0 {
		o = z
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(c))+264)) = b(n)
	a7 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a7)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a8 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a8
	a9 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a9
	ba = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = ba
	bb = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = bb
	*I(p.Add(a, v(u(c))+232)) = l1
	bc = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bd
	*I(p.Add(a, v(u(c))+220)) = n
	*I(p.Add(a, v(u(c))+216)) = n
	*I(p.Add(a, v(u(c))+212)) = n
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bf = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + (n-bf)*Q
	bg = *I(p.Add(a, u(ai)))
	bh = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bg + (n-bh)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(aj)))
	if ao == bi {
		goto d
	}
	bj = Fn29510(m, X, ao+-24, l2+Q, e, t)
	a = m.M
	if bj == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bk + aq
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bl + aq
	goto n
b:
	m.G0 = c + 320
	return o
h:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aQ + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = a0 + ag
	*I(p.Add(a, u(L))) = O
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = a1 + ag
	ad = O
	goto j
o:
	o = 0
	goto b
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bn
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bo = *I(p.Add(a, v(u(c))+216))
	bp = *I(p.Add(a, v(u(c))+212))
	if bo == bp {
		goto e
	}
	bq = *I(p.Add(a, v(u(c))+220))
	br = Fn29510(m, 0-X, bq+-24, f, e, t)
	a = m.M
	if br != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	bs = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bs
	bt = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bt
	bu = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bu + at
	bv = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bv + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bw = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aH
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aF
	bx = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bx
	b8 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b8
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = by
	b9 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b9
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bA = *I(p.Add(a, u(s)))
	bB = Fn38801(m, c+232, c+160, c, aE, t, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto r
	}
	bD = *I(p.Add(a, u(s)))
	bE = *I(p.Add(a, v(u(s))+4))
	y = bD + (bz - bA)
s:
	if y == bE {
		goto t
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bF + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
a:
	y = y + 160
	goto s
d:
	bm = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bm
	goto p
e:
	bW = *I(p.Add(a, v(u(c))+292))
	aB = 24
	*I(p.Add(a, v(u(c))+292)) = bW + aB
	bX = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+300))
	aC = 1
	*I(p.Add(a, v(u(c))+300)) = bY + aC
	Fn29670(m, c+268, aC)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bZ + 1
	goto m
r:
	return 0
t:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 9, 1))))
	if bR != 0 {
		goto o
	}
	bS = *I(p.Add(a, v(u(c))+220))
	az = -24
	*I(p.Add(a, v(u(c))+220)) = bS + az
	bT = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bT + az
	bU = *I(p.Add(a, v(u(c))+228))
	aA = 1
	*I(p.Add(a, v(u(c))+228)) = bU + aA
	Fn30981(m, c+196, aA)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bV + 1
	goto q
u:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	if bN != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 1))))
	if 245 < u((bO+-58)&255) {
		goto a
	}
	bP = 48
	*B(p.Add(a, v(u(ay))+1)) = b(bP)
	goto a
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))))
	if 246 < u((bK+-58)&255) {
		goto x
	}
	bL = 49
	*B(p.Add(a, v(u(ax))+1)) = b(bL)
x:
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(bM)
	goto a
v:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bH = *I(p.Add(a, v(u(av))+28))
	if bG != bH {
		goto a
	}
	aw = *I(p.Add(a, u(l)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 246 < u((bI+-58)&255) {
		goto a
	}
	bJ = 49
	*B(p.Add(a, u(aw))) = b(bJ)
	goto a
}
func Fn39476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, o, R, e, f, q, S, y, r, s, aD, T, aE, aF, aG i
	var aH, aI, aJ, aK, U, aL, aM, aN, aO, V, W, aP, C, E, F, X i
	var aQ, G, K, L, Y, Z, aR, aS, t, aa, g, N, ab, ac, ad, aT i
	var aU, O, aV, aW, ae, af, ag, aX, aY, ah, aZ, ai, a0, a1, z, a2 i
	var aj, a3, a4, a5, a6, l, a7, a8, a9, ba, A, bb, bc, bd, ak, k i
	var P, al, am, an, be, bf, Q, bg, bh, ao, ap, bi, bj, aq, bk, ar i
	var bl, bm, as, bn, at, bo, bp, bq, br, w, bs, bt, bu, au, bv, bw i
	var av, bx, by, bz, bA, bB, bC, bD, bE, x, bF, aw, bG, bH, bI, bJ i
	var bK, ax, bL, bM, bN, bO, bP, ay, bQ, bR, az, bS, bT, aA, bU, bV i
	var aB, bW, n i
	var bX, bY, bZ, b0, b1, b2, b3, b4 d
	var b5, b6 j
	_, _ = bw, bB
	aC = m.G0
	c = aC - 304
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, u(e)))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bZ, b0) != 0 {
		q = o
		goto b
	}
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b2 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b1, b2) != 0 {
		q = o
		goto b
	}
	b3 = *D(p.Add(a, v(u(e))+8))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b3, b4) != 0 {
		q = o
		goto b
	}
	q = 0
b:
	if q != 0 {
		n = o
		goto a
	}
	S = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != S {
		goto h
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		n = S
		goto a
	}
h:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto i
	}
	U = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+U) < u(aM) {
		n = U
		goto a
	}
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+12))
	V = aN + aO*44
	W = *I(p.Add(a, v(u(l1))+16))
	if -1 < W {
		goto j
	}
	C = V + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto l
	}
	G = T + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aS
	t = 0
	*I(p.Add(a, v(u(c))+276)) = t
	*I(p.Add(a, v(u(c))+272)) = t
	*I(p.Add(a, v(u(c))+268)) = t
	aa = c + 296
	g = c + 276
	N = c + 272
	ab = c + 268
	ac = c + 284
	ad = c + 280
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aU = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + (t-aU)*O
	aV = *I(p.Add(a, u(aa)))
	aW = *I(p.Add(a, v(u(l1))+60))
	ae = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aV + (t-aW)*O + ae
	af = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = af + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = af
n:
	ag = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(ab)))
	if ag == aX {
		goto d
	}
	aY = Fn29510(m, Z, ag+-24, l1+O, f, s)
	a = m.M
	if aY == 0 {
		goto d
	}
	ah = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ah + -24
	*I(p.Add(a, u(N))) = ah
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ac))) = aZ + ai
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a0 + ai
	goto n
a:
	m.G0 = c + 304
	return n
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	C = aP + W*24
	goto k
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	G = aQ + X*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a2 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a2
	Fn30981(m, c+252, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = aj
	*I(p.Add(a, v(u(c))+272)) = aj + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a3 = *I(p.Add(a, v(u(c))+272))
	a4 = *I(p.Add(a, v(u(c))+268))
	if a3 == a4 {
		n = z
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+276))
	a6 = Fn29510(m, 0-Z, a5+-24, e, f, s)
	a = m.M
	if a6 != 0 {
		n = z
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+248)) = b(l)
	a7 = 1
	*B(p.Add(a, v(u(c))+244)) = b(a7)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	a8 = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = a8
	a9 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = a9
	*I(p.Add(a, v(u(c))+216)) = l1
	ba = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = ba + A
	bb = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bb + A
	bc = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bd
	*I(p.Add(a, v(u(c))+204)) = l
	*I(p.Add(a, v(u(c))+200)) = l
	*I(p.Add(a, v(u(c))+196)) = l
	ak = c + 288
	k = c + 204
	P = c + 200
	al = c + 196
	am = c + 212
	an = c + 208
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bf = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + (l-bf)*Q
	bg = *I(p.Add(a, u(ak)))
	bh = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bg + (l-bh)*Q + A
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
q:
	ap = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(al)))
	if ap == bi {
		goto e
	}
	bj = Fn29510(m, Y, ap+-24, l2+Q, e, s)
	a = m.M
	if bj == 0 {
		goto e
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(am))) = bk + ar
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bl + ar
	goto q
d:
	a1 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a1
	goto o
r:
	n = 0
	goto a
s:
	as = 1
	*B(p.Add(a, v(u(c))+192)) = b(as)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bn = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bn
	Fn30981(m, c+180, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = at
	*I(p.Add(a, v(u(c))+200)) = at + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bo = *I(p.Add(a, v(u(c))+200))
	bp = *I(p.Add(a, v(u(c))+196))
	if bo == bp {
		goto f
	}
	bq = *I(p.Add(a, v(u(c))+204))
	br = Fn29510(m, 0-Y, bq+-24, f, e, s)
	a = m.M
	if br != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bs = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bs
	bt = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bt
	bu = *I(p.Add(a, v(u(c))+200))
	au = -24
	*I(p.Add(a, v(u(c))+156)) = bu + au
	bv = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bv + au
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bw = Fn35543(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aG
	*I(p.Add(a, v(u(c))+108)) = av
	*I(p.Add(a, v(u(c))+92)) = aE
	bx = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bx
	b5 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b5
	by = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = by
	b6 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = b6
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bA = *I(p.Add(a, u(r)))
	bB = Fn37211(m, c+216, c+144, c, aD, s, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto u
	}
	bD = *I(p.Add(a, u(r)))
	bE = *I(p.Add(a, v(u(r))+4))
	x = bD + (bz - bA)
v:
	if x == bE {
		goto w
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bF + -3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
c:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bK != 4 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if 247 < u((bL+-58)&255) {
		goto g
	}
	bM = 50
	*B(p.Add(a, u(ax))) = b(bM)
g:
	x = x + 144
	goto v
e:
	bm = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bm
	goto s
f:
	bT = *I(p.Add(a, v(u(c))+276))
	aA = -24
	*I(p.Add(a, v(u(c))+276)) = bT + aA
	bU = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bU + aA
	bV = *I(p.Add(a, v(u(c))+284))
	aB = 1
	*I(p.Add(a, v(u(c))+284)) = bV + aB
	Fn30981(m, c+252, aB)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bW + 1
	goto p
u:
	return 0
w:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 9, 1))))
	if bO != 0 {
		goto r
	}
	bP = *I(p.Add(a, v(u(c))+204))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bP + ay
	bQ = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = bQ + ay
	bR = *I(p.Add(a, v(u(c))+212))
	az = 1
	*I(p.Add(a, v(u(c))+212)) = bR + az
	Fn30981(m, c+180, az)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bS + 1
	goto t
x:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))) = b(bJ)
	goto c
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 247 < u((bG+-58)&255) {
		goto c
	}
	bH = 50
	*B(p.Add(a, u(aw))) = b(bH)
	goto c
}
func Fn39591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, T, e, f, aO, g, U, w, V, x, q, r, y, W, aP i
	var aQ, aR, aS, aT, aU, aV, X, aW, aX, aY, aZ, Y, C, E, Z, a0 i
	var F, G, K, aa, ab, a1, a2, L, ac, k, N, ad, ae, af, a3, a4 i
	var s, a5, a6, O, ag, ah, a7, a8, a9, ai, P, ba, aj, bb, z, bc i
	var ak, bd, be, bf, bg, n, bh, bi, bj, bk, bl, al, bm, bn, am, l i
	var Q, an, ao, ap, bo, bp, R, bq, br, aq, ar, as, bs, bt, at, bu i
	var au, bv, bw, av, bx, aw, by, bz, bA, bB, t, bC, bD, bE, ax, bF i
	var bG, ay, bH, bI, bJ, bK, bL, bM, bN, bO, A, bP, az, bQ, bR, aA i
	var bS, bT, bU, bV, bW, bX, aB, bY, bZ, aC, b0, b1, aD, b2, b3, aE i
	var b4, o i
	var aF, aG, aH, S, aI, b5, aJ, aK, aL, aM, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bG, bL
	aN = m.G0
	c = aN - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(S, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b5, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	U = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		w = U
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
		w = U
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		o = 1
		goto a
	}
	V = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != V {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = V
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	X = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+X) < u(aX) {
		o = X
		goto a
	}
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	Y = aY + aZ*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto k
	}
	F = W + 4
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = K
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a2
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a3 + a4*s
	a5 = *I(p.Add(a, u(ac)))
	a6 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a5 + a6*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a7 = *I(p.Add(a, u(ad)))
	if ah == a7 {
		ai = ag
		goto n
	}
	a8 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a8 != 0 {
		goto o
	}
	a9 = *I(p.Add(a, u(N)))
	ai = a9
n:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	bc = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bc
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	bd = *I(p.Add(a, v(u(c))+352))
	be = *I(p.Add(a, v(u(c))+348))
	if bd == be {
		o = z
		goto a
	}
	bf = *I(p.Add(a, v(u(c))+356))
	bg = Fn29994(m, 0-ab, bf, e, f, r)
	a = m.M
	if bg != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+296)) = b(n)
	bh = 1
	*B(p.Add(a, v(u(c))+292)) = b(bh)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bi = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bi
	bj = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bj
	bk = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bk
	bl = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bl
	*I(p.Add(a, v(u(c))+264)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = ca
	al = y + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = cb
	bm = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bn
	*I(p.Add(a, v(u(c))+252)) = n
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = n
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bp = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bo + (n-bp)*R
	bq = *I(p.Add(a, u(am)))
	br = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bq + (n-br)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bs = *I(p.Add(a, u(an)))
	if as == bs {
		goto e
	}
	bt = Fn29994(m, aa, as+-24, l2+R, e, r)
	a = m.M
	if bt == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bu + au
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + au
	goto q
a:
	m.G0 = c + 384
	return o
g:
	aM = S
	goto h
k:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = a0 + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = ba + aj
	*I(p.Add(a, u(N))) = P
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bb + aj
	ag = P
	goto m
r:
	o = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bx = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bx
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	by = *I(p.Add(a, v(u(c))+248))
	bz = *I(p.Add(a, v(u(c))+244))
	if by == bz {
		goto f
	}
	bA = *I(p.Add(a, v(u(c))+252))
	bB = Fn29994(m, 0-aa, bA+-24, f, e, r)
	a = m.M
	if bB != 0 {
		goto f
	}
	t = 0
	*B(p.Add(a, v(u(c))+192)) = b(t)
	*B(p.Add(a, v(u(c))+188)) = b(t)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bC = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bC
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bD
	bE = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bE + ax
	bF = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bF + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	cc = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cc
	cd = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cd
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bG = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aP
	bH = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bH
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ce
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bI
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cf
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bK = *I(p.Add(a, u(q)))
	bL = Fn39051(m, c+264, c+160, c, y, r, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto u
	}
	bN = *I(p.Add(a, u(q)))
	bO = *I(p.Add(a, v(u(q))+4))
	A = bN + (bJ - bK)
v:
	if A == bO {
		goto w
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 4)))
	switch bP + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	A = A + 160
	goto v
e:
	bw = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bw
	goto s
f:
	b1 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b2 + aD
	b3 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b3 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b4 + 1
	goto p
u:
	return 0
w:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	if bW != 0 {
		goto r
	}
	bX = *I(p.Add(a, v(u(c))+252))
	aB = -24
	*I(p.Add(a, v(u(c))+252)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bY + aB
	bZ = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bZ + aC
	Fn30283(m, c+228, aC)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b0 + 1
	goto t
y:
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bU)
	goto b
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bR = *I(p.Add(a, v(u(az))+28))
	if bQ != bR {
		goto b
	}
	aA = *I(p.Add(a, u(x)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn41405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ae, bs, c, A, aM, bt, bu, bv, bw, C, e, bx, by, k, aN, af i
	var ag, g, f, bz, bA, bB, bC, bD, bE, aO, bF, bG, aP, bH, bI, aQ i
	var aR, bJ, bK, aS, aT, aU, ah, bL, aV, aW, ai, aX, bM, bN, bO, aY i
	var bP, bQ, aZ, a0, a1, bR, a2, bS, a3, L, bT, bU, bV, aj, ak, al i
	var bW, n, bX, bY, bZ, b0, N, a4, a5, O, am, an, ao, b1, o, b2 i
	var b3, b4, b5, P, a6, Q, ap, b6, b7, b8, aq, ar, b9, q, ca, cb i
	var cc, cd, R, S, a7, a8, T, as, at, ce, r, cf, cg, ch, ci, E i
	var au, U, a9, av, F, cj, ck, s, cl, ba, cm, cn, bb, co, cp, G i
	var cq, cr, cs, ct, cu, cv, aw, bc, cw, bd, V, cx, cy, cz, ax, ay i
	var az, cA, t, cB, cC, cD, cE, W, be, bf, X, aA, aB, aC, cF, w i
	var cG, cH, cI, cJ, Y, bg, Z, aD, cK, cL, cM, aE, aF, cN, x, cO i
	var cP, cQ, cR, aa, ab, bh, bi, ac, aG, aH, cS, y, cT, cU, cV, cW i
	var H, ad, aI, aJ, K, cX, cY, l, aK, cZ, c0, c1, c2, bj, c3, bk i
	var c4, c5, bl, bm, bn, bo, z, bp, c6, bq, br, c7, h i
	var aL, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm j
	var dn, do, dp, dq, dr, ds, dt, du, dv j
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL d
	ae = 0
	bs = m.G0
	c = bs - 224
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if A == ae {
		h = ae
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 96, 1))))
	if bt != 1 {
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = *I(p.Add(a, v(u(aM))+72))
	if bu == bv {
		goto u
	}
t:
	bw = Fn32994(m, l0)
	a = m.M
	if base.B2i32(bw == 2) == 0 {
		h = ae
		goto a
	}
u:
	C = 0
	e = c + 200
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aN = Fn32994(m, l0)
	a = m.M
	af = base.B2i32(aN == 2)
	ag = 0
	aL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aL
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 4)))
	f = *I(p.Add(a, v(u(k))+204))
	bz = *I(p.Add(a, v(u(k))+180))
	bA = *I(p.Add(a, v(u(k))+184))
	if bz|bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, u(k)))
	if bB != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bC = i(*B(p.Add(a, v(u(k))+169)))
	if bC != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bD = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bD
	bE = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bE
	aO = l3 + 64
	bF = Fn29296(m, bx, aO)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bF)
	bG = Fn29296(m, by, aO)
	a = m.M
	aP = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aP))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aP))
	*B(p.Add(a, v(u(e))+10)) = b(bG)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	aX = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 96, 1))))
	if bM != 1 {
		G = 0
		goto b
	}
	bN = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, v(u(aX))+72))
	if bN != bO {
		G = 0
		goto b
	}
	aY = 0
	bP = i(*B(p.Add(a, v(u(e))+8)))
	if bP&1 == aY {
		G = aY
		goto b
	}
	bQ = i(*B(p.Add(a, v(u(e))+10)))
	if bQ&1 != 0 {
		G = 0
		goto b
	}
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = c8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = c9
	base.MemoryCopy(m, c+56, l2+24, i(144))
	aZ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = aZ
	a0 = 1
	*I(p.Add(a, v(u(c))+128)) = a0
	if ai&a0 == aZ {
		goto y
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	a1 = 4
	*I(p.Add(a, v(u(c))+72)) = a1
	bR = i(*B(p.Add(a, v(u(e))+11)))
	if bR != 0 {
		goto z
	}
	a2 = a1
A:
	*I(p.Add(a, v(u(c))+56)) = a2
B:
	dc = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dd
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l3+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = de
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = df
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dg
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dh
	co = 0
	*B(p.Add(a, v(u(c))+132)) = b(co)
	di = *J(p.Add(a, v(u(l3))+112))
	*J(p.Add(a, v(u(c))+96)) = di
	dj = *J(p.Add(a, v(u(l3))+136))
	*J(p.Add(a, v(u(c))+160)) = dj
	Fn41410(m, l4, c+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto n
	}
	G = 1
b:
	cq = Fn32994(m, l0)
	a = m.M
	if base.B2i32(cq == 2) == 0 {
		h = C
		goto a
	}
	if A == 1 {
		goto C
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cr != 1 {
		h = C
		goto a
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cs&1 == 0 {
		goto o
	}
	h = C
a:
	m.G0 = c + 224
	return h
v:
	aU = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aU))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bL = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bL)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aV = 1
E:
	if aN == 2 {
		goto F
	}
	aW = 1
G:
	*I(p.Add(a, u(e))) = aW
	goto e
w:
	bJ = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bJ
	bK = Fn29628(m, g, ag)
	a = m.M
	aS = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aS))
	*I(p.Add(a, v(u(e))+4)) = bK
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aT))
	goto e
x:
	bH = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bH
	bI = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bI
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aQ))
	aR = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aR))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aR))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aQ))
	goto e
D:
	aV = 3
	goto E
F:
	aW = aV
	goto G
y:
	da = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = da
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = db
	bS = i(*B(p.Add(a, v(u(e))+11)))
	if bS != 1 {
		goto H
	}
	a3 = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT != 0 {
		goto I
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
I:
	aj = *I(p.Add(a, v(u(l1))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bW = m.G0
	n = bW - 16
	m.G0 = n
	bX = Fn29296(m, ak, L)
	a = m.M
	if bX != 0 {
		N = al
		goto f
	}
	bY = Fn29296(m, ak, aj)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	bZ = Fn29296(m, L, aj)
	a = m.M
	if bZ != 0 {
		N = al
		goto f
	}
	dw = Fn30095(m, L, ak, a3)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dw
	dx = Fn30095(m, L, aj, a3)
	a = m.M
	*D(p.Add(a, u(n))) = dx
	b0 = Fn30049(m, n+8, n)
	a = m.M
	N = b0
f:
	m.G0 = n + 16
	a4 = 16
	a5 = c + a4
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b1 = m.G0
	o = b1 - a4
	m.G0 = o
	b2 = Fn29296(m, an, O)
	a = m.M
	if b2 != 0 {
		P = ao
		goto g
	}
	b3 = Fn29296(m, an, am)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	b4 = Fn29296(m, O, am)
	a = m.M
	if b4 != 0 {
		P = ao
		goto g
	}
	dy = Fn30095(m, O, an, a5)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dy
	dz = Fn30095(m, O, am, a5)
	a = m.M
	*D(p.Add(a, u(o))) = dz
	b5 = Fn30049(m, o+8, o)
	a = m.M
	P = b5
g:
	m.G0 = o + 16
	a6 = c + 16
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b6 = i(*B(p.Add(a, v(u(l1))+32)))
	if b6 != 0 {
		goto J
	}
	b7 = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, b7, l1+16)
	a = m.M
	b8 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b8)
J:
	aq = *I(p.Add(a, v(u(l1))+16))
	ar = 0
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	ca = Fn29296(m, aq, Q)
	a = m.M
	if ca != 0 {
		R = ar
		goto h
	}
	cb = Fn29296(m, aq, ap)
	a = m.M
	if cb != 0 {
		R = ar
		goto h
	}
	cc = Fn29296(m, Q, ap)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	dA = Fn30095(m, Q, aq, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dA
	dB = Fn30095(m, Q, ap, a6)
	a = m.M
	*D(p.Add(a, u(q))) = dB
	cd = Fn30049(m, q+8, q)
	a = m.M
	R = cd
h:
	m.G0 = q + 16
	au = N
	U = P
	a9 = 3
	av = R
K:
	F = c + 8
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 17179869188
c:
	cj = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+72)) = cj
	ck = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+136)) = ck
	*I(p.Add(a, v(u(c))+4)) = a9
	s = c + 32
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = cl
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	cm = base.B2i32(ba != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 1))) = b(cm)
	if ba != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+40)) = 4
L:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 104, 4)))
	switch cn + -2 {
	case 0:
		goto M
	case 1:
		bb = 4
		goto q
	default:
	}
N:
	goto B
z:
	a2 = 3
	goto A
H:
	S = 0
	a7 = 16
	a8 = c + a7
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ce = m.G0
	r = ce - a7
	m.G0 = r
	cf = Fn29296(m, at, T)
	a = m.M
	if cf != 0 {
		E = S
		goto i
	}
	cg = Fn29296(m, at, as)
	a = m.M
	if cg != 0 {
		E = S
		goto i
	}
	ch = Fn29296(m, T, as)
	a = m.M
	if ch != 0 {
		E = S
		goto i
	}
	dC = Fn30095(m, T, at, a8)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dC
	dD = Fn30095(m, T, as, a8)
	a = m.M
	*D(p.Add(a, u(r))) = dD
	ci = Fn30049(m, r+8, r)
	a = m.M
	E = ci
i:
	m.G0 = r + 16
	au = E
	U = E
	a9 = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+104)) = bb
	goto N
M:
	bb = 1
	goto q
n:
	return 0
o:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dk
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = dl
	base.MemoryCopy(m, c+56, l2+24, i(144))
	cv = *I(p.Add(a, u(k)))
	if u(cv) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	bc = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bc
U:
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = bl
	bm = base.B2i32(A != 1)
	if A != 1 {
		goto V
	}
	bn = bl
W:
	bo = l3 + bn
	do = *J(p.Add(a, base.MemoryEA(m, v(u(bo+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = do
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(bo+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dp
	z = l3 + bm*56
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(z+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(z+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = ds
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(z+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dt
	*I(p.Add(a, v(u(c))+128)) = 2
	du = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = du
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = dv
	if A != 1 {
		goto X
	}
	bp = c + 211
Y:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = 3
	*I(p.Add(a, v(u(c))+72)) = bq
	if c6&1 != 0 {
		goto Z
	}
	br = 4
aa:
	*I(p.Add(a, v(u(c))+56)) = br
	Fn41410(m, l4, c+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto n
	}
	h = G | (bm&ai ^ 1)
	goto a
C:
	ct = i(*B(p.Add(a, v(u(e))+9)))
	if ct != 1 {
		h = C
		goto a
	}
	cu = i(*B(p.Add(a, v(u(e))+10)))
	if cu&1 != 0 {
		h = C
		goto a
	}
	goto o
R:
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = dm
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = dn
	cw = i(*B(p.Add(a, v(u(e))+11)))
	if cw != 1 {
		goto ab
	}
	bd = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cx != 0 {
		goto ac
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
ac:
	ax = *I(p.Add(a, v(u(l1))+16))
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cA = m.G0
	t = cA - 16
	m.G0 = t
	cB = Fn29296(m, ay, V)
	a = m.M
	if cB != 0 {
		W = az
		goto j
	}
	cC = Fn29296(m, ay, ax)
	a = m.M
	if cC != 0 {
		W = az
		goto j
	}
	cD = Fn29296(m, V, ax)
	a = m.M
	if cD != 0 {
		W = az
		goto j
	}
	dE = Fn30095(m, V, ay, bd)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dE
	dF = Fn30095(m, V, ax, bd)
	a = m.M
	*D(p.Add(a, u(t))) = dF
	cE = Fn30049(m, t+8, t)
	a = m.M
	W = cE
j:
	m.G0 = t + 16
	be = 16
	bf = c + be
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cF = m.G0
	w = cF - be
	m.G0 = w
	cG = Fn29296(m, aB, X)
	a = m.M
	if cG != 0 {
		Y = aC
		goto k
	}
	cH = Fn29296(m, aB, aA)
	a = m.M
	if cH != 0 {
		Y = aC
		goto k
	}
	cI = Fn29296(m, X, aA)
	a = m.M
	if cI != 0 {
		Y = aC
		goto k
	}
	dG = Fn30095(m, X, aB, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dG
	dH = Fn30095(m, X, aA, bf)
	a = m.M
	*D(p.Add(a, u(w))) = dH
	cJ = Fn30049(m, w+8, w)
	a = m.M
	Y = cJ
k:
	m.G0 = w + 16
	bg = c + 16
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cK = i(*B(p.Add(a, v(u(l1))+32)))
	if cK != 0 {
		goto ad
	}
	cL = *I(p.Add(a, v(u(l1))+12))
	Fn33200(m, l1, cL, l1+16)
	a = m.M
	cM = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cM)
ad:
	aE = *I(p.Add(a, v(u(l1))+16))
	aF = 0
	cN = m.G0
	x = cN - 16
	m.G0 = x
	cO = Fn29296(m, aE, Z)
	a = m.M
	if cO != 0 {
		aa = aF
		goto l
	}
	cP = Fn29296(m, aE, aD)
	a = m.M
	if cP != 0 {
		aa = aF
		goto l
	}
	cQ = Fn29296(m, Z, aD)
	a = m.M
	if cQ != 0 {
		aa = aF
		goto l
	}
	dI = Fn30095(m, Z, aE, bg)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dI
	dJ = Fn30095(m, Z, aD, bg)
	a = m.M
	*D(p.Add(a, u(x))) = dJ
	cR = Fn30049(m, x+8, x)
	a = m.M
	aa = cR
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ae:
	K = c + 8
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 17179869188
d:
	cX = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = cX
	cY = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = cY
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if u(aK+-1) < 2 {
		goto af
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if 1 < u(cZ+-1) {
		goto ag
	}
af:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+24)) = c0
ag:
	c1 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 1))) = b(c1)
	if aK != 3 {
		goto ah
	}
	*I(p.Add(a, v(u(l))+40)) = 4
ah:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	switch c2 + -2 {
	case 0:
		goto ai
	case 1:
		bj = 4
		goto s
	default:
	}
aj:
	c3 = *I(p.Add(a, v(u(c))+72))
	bk = 4
	c4 = *I(p.Add(a, v(u(c))+136))
	c5 = base.B2i32(c3 == bk) & base.B2i32(c4 == bk)
	*B(p.Add(a, v(u(c))+132)) = b(c5)
	goto U
S:
	bc = 4
	goto T
ab:
	ab = 0
	bh = 16
	bi = c + bh
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cS = m.G0
	y = cS - bh
	m.G0 = y
	cT = Fn29296(m, aH, ac)
	a = m.M
	if cT != 0 {
		H = ab
		goto m
	}
	cU = Fn29296(m, aH, aG)
	a = m.M
	if cU != 0 {
		H = ab
		goto m
	}
	cV = Fn29296(m, ac, aG)
	a = m.M
	if cV != 0 {
		H = ab
		goto m
	}
	dK = Fn30095(m, ac, aH, bi)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dK
	dL = Fn30095(m, ac, aG, bi)
	a = m.M
	*D(p.Add(a, u(y))) = dL
	cW = Fn30049(m, y+8, y)
	a = m.M
	H = cW
m:
	m.G0 = y + 16
	ad = H
	aI = ab
	aJ = H
	goto ae
r:
	if aI*ad == -1 {
		goto ak
	}
	if aJ == -1 {
		goto al
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 8589934593
	goto d
ak:
	if ad == -1 {
		goto am
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 8589934593
	goto d
al:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4294967298
	goto d
am:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+104)) = bj
	goto aj
ai:
	bj = 1
	goto s
V:
	bn = 24
	goto W
X:
	bp = c + 223
	goto Y
Z:
	br = bq
	goto aa
}
func Fn42478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, c, P, ad, b, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, h, as, E, at, au, av, aw, ax, ay, az, aA, Q, s i
	var aB, aC, aD, aE, aF, l, aG, F, aH, aI, aJ, aK, aL, aM, aN, aO i
	var R, t, aP, aQ, aR, aS, aT, aU, aV, aW, aX, n, aY, o, G, aZ i
	var a0, q, H, a1, a2, a3, a4, a5 i
	var a6, K, L, T, U, V, W, e, a7, w, x, a8, a9, ba, bb, f d
	var bc, X, N, bd, y, z, be, bf, bg, bh, g, A, r, O, Y, Z d
	var aa, B, C, bi, ab, bj, bk, bl, bm d
	var bn, bo, bp, bq, br, bs j
	_, _, _, _, _, _ = aE, aF, aS, aT, aV, aX
	ac = m.G0
	c = ac - 32
	m.G0 = c
	P = Fn9012(m, 416)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	b = Fn41958(m, P, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10935812
	af = base.AtomicLoad32_8u(m, i(0), i(18374816))
	if af&1 != 0 {
		goto f
	}
	ag = Fn8947(m, 18374816)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	a6 = Fn41901(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18374808, 8))) = a6
	Fn8949(m, 18374816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = base.AtomicLoad32_8u(m, i(0), i(18374832))
	if ak&1 != 0 {
		goto g
	}
	al = Fn8947(m, 18374832)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374824, 8))) = 4614256656552045848
	Fn8949(m, 18374832)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	ao = base.AtomicLoad32_8u(m, i(0), i(18374848))
	if ao&1 != 0 {
		goto h
	}
	ap = Fn8947(m, 18374848)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374840, 8))) = 4618760256179416344
	Fn8949(m, 18374848)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	h = Fn9646(m, c+16, 99044)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	E = Fn42364(m, l1, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto i
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ay {
		goto j
	}
	az = *I(p.Add(a, u(h)))
	aA = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
j:
	Q = -6
	if u(Q) < u(E+Q) {
		goto k
	}
	s = Fn41819(m, c+16, -28)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 386547056877
	*I(p.Add(a, v(u(c))+4)) = 563567
	*I(p.Add(a, u(c))) = 242771
	Fn41820(m, s, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto l
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aX = 0
	K = *D(p.Add(a, base.MemoryEA(m, 0, 18374840, 8)))
	L = *D(p.Add(a, k[9]))
	T = base.F64_neg(base.F64_convert_i32_u(F))
	if 3 < u(E) {
		goto o
	}
	U = base.F64_add(base.F64_mul(L, d(128.87)), base.F64_mul(base.F64_div(K, d(251)), T))
	V = d(103.2669323)
	W = d(99.092)
p:
	n = b + 296
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = U
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 8))) = base.F64_div(V, d(1440))
	e = base.F64_mul(L, W)
	aY = m.G0
	o = aY - 16
	m.G0 = o
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto q
	}
	if u(G) < 1045430272 {
		f = e
		goto c
	}
	a7 = Fn11985(m, e, d(0), 0)
	a = m.M
	f = a7
c:
	m.G0 = o + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 8))) = f
	bc = *D(p.Add(a, k[10]))
	X = base.F64_mul(bc, d(0.5201612903225806))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 8))) = X
	N = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, v(u(b))+392)) = base.F64_mul(N, base.F64_mul(N, N))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 408, 8))) = base.F64_add(K, X)
	a0 = m.G0
	q = a0 - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto r
	}
	if u(H) < 1044816030 {
		g = d(1)
		goto d
	}
	bd = Fn11982(m, e, d(0))
	a = m.M
	g = bd
d:
	m.G0 = q + 16
	if base.F64_lt(base.F64_abs(g), d(1e-09)) != 0 {
		goto s
	}
	A = g
t:
	*D(p.Add(a, v(u(b))+384)) = A
	r = *D(p.Add(a, v(u(b))+48))
	O = *D(p.Add(a, v(u(b))+32))
	Y = base.F64_mul(f, base.F64_mul(f, O))
	*D(p.Add(a, v(u(b))+336)) = base.F64_mul(r, Y)
	*D(p.Add(a, v(u(b))+344)) = base.F64_mul(r, base.F64_mul(r, base.F64_mul(base.F64_sub(d(2), O), Y)))
	Z = base.F64_mul(A, base.F64_mul(A, O))
	*D(p.Add(a, v(u(b))+352)) = base.F64_mul(r, Z)
	aa = base.F64_mul(r, base.F64_sub(d(1), Z))
	*D(p.Add(a, v(u(b))+360)) = base.F64_add(base.F64_mul(aa, aa), d(-1))
	base.MemoryFill(m, n, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 4607182418800017408
	Fn42479(m, d(0), c+16, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	B = d(9)
u:
	if base.F64_le(B, d(81.0001)) != 0 {
		goto v
	}
	C = d(18)
w:
	if base.F64_le(C, d(72.0001)) == 0 {
		goto x
	}
	*J(p.Add(a, v(u(c))+16)) = 4611686018427387904
	Fn42479(m, C, c+16, n)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	C = base.F64_add(C, d(18))
	goto w
a:
	aW = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, P, 416)
	a = m.M
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
e:
	return 0
b:
	aU = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	aV = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
i:
	au = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto y
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto b
k:
	l = Fn9646(m, c+16, 332432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	F = Fn42364(m, l1, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto z
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aM {
		goto A
	}
	aN = *I(p.Add(a, u(l)))
	aO = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
A:
	if F < 1 {
		goto B
	}
	if u(E) < 4 {
		goto C
	}
	R = 233
D:
	if u(F) <= u(R) {
		goto n
	}
B:
	t = Fn41819(m, c+16, -29)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 386547056881
	*I(p.Add(a, v(u(c))+4)) = 563567
	*I(p.Add(a, u(c))) = 242771
	Fn41820(m, t, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto E
	}
	goto m
l:
	aD = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	aE = Fn8971(m, s+8)
	a = m.M
	aF = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto b
z:
	aI = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aJ {
		goto F
	}
	aK = *I(p.Add(a, u(l)))
	aL = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto b
C:
	R = 251
	goto D
E:
	aR = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 10891920
	aS = Fn8971(m, t+8)
	a = m.M
	aT = Fn8959(m, t)
	a = m.M
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto b
o:
	U = base.F64_add(base.F64_mul(L, d(129.3)), base.F64_mul(base.F64_div(K, d(233)), T))
	V = d(98.8841202)
	W = d(98.2)
	goto p
q:
	if !(u(G) < 2146435072) {
		f = base.F64_sub(e, e)
		goto c
	}
	aZ = Fn11984(m, e, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch aZ & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	a8 = Fn11985(m, x, w, 1)
	a = m.M
	f = a8
	goto c
I:
	bb = Fn11982(m, x, w)
	a = m.M
	f = base.F64_neg(bb)
	goto c
H:
	ba = Fn11985(m, x, w, 1)
	a = m.M
	f = base.F64_neg(ba)
	goto c
G:
	a9 = Fn11982(m, x, w)
	a = m.M
	f = a9
	goto c
r:
	if !(u(H) < 2146435072) {
		g = base.F64_sub(e, e)
		goto d
	}
	a1 = Fn11984(m, e, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch a1 & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	be = Fn11982(m, z, y)
	a = m.M
	g = be
	goto d
L:
	bh = Fn11985(m, z, y, 1)
	a = m.M
	g = bh
	goto d
K:
	bg = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(bg)
	goto d
J:
	bf = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(bf)
	goto d
s:
	A = d(1e-09)
	goto t
v:
	*J(p.Add(a, v(u(c))+16)) = 4616189618054758400
	Fn42479(m, B, c+16, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto e
	}
	B = base.F64_add(B, d(18))
	goto u
x:
	*J(p.Add(a, v(u(c))+16)) = 4607182418800017408
	Fn42479(m, d(90), c+16, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	*I(p.Add(a, u(b))) = 10935348
	bi = *D(p.Add(a, v(u(b))+296))
	ab = d(30)
	*D(p.Add(a, v(u(b))+296)) = base.F64_div(bi, ab)
	bj = *D(p.Add(a, v(u(b))+304))
	*D(p.Add(a, v(u(b))+304)) = base.F64_div(bj, d(60))
	bk = *D(p.Add(a, v(u(b))+312))
	*D(p.Add(a, v(u(b))+312)) = base.F64_div(bk, ab)
	bl = *D(p.Add(a, v(u(b))+320))
	*D(p.Add(a, v(u(b))+320)) = base.F64_div(bl, d(15))
	bm = *D(p.Add(a, v(u(b))+328))
	*D(p.Add(a, v(u(b))+328)) = base.F64_div(bm, d(45))
	m.G0 = c + 32
	return b
}
func Fn42670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ee, af, ef, eg, eh, ei, ej, ek, el, em, bV, cE, cF, be, aG, bf i
	var aq, aH, cG, bW, bX, cH, en, cI, aC, aD, aI, eo, aJ, bY, ep, eq i
	var aK, bZ, er, es, aL, b0, et, ar, aM, cJ, eu, aN, b1, ev, as, aO i
	var cK, ew, aP, b2, ex, ey, aQ, b3, ez, eA, aR, b4, eB, cL, bg, bh i
	var eC, aS, b5, eD, bi, b6, cM, cN, bj, aT, bk, eE, bl, b7, cO, cP i
	var bm, aU, bn, eF, bo, b8, cQ, cR, bp, aV, bq, eG, br, b9, cS, cT i
	var bs, aW, bt, eH, aX, ca, eI, at, aY, cU i
	var g, l, eJ, eK, eL, aZ, eM, cb, f, ag, ah, K, cc, L, cV, cW d
	var eN, eO, cX, cY, cd, ai, cZ, eP, c0, c1, eQ, h, aE, eR, eS, eT d
	var eU, bu, w, eV, bv, bw, eW, eX, eY, eZ, au, e0, bx, by, e1, e2 d
	var e3, e4, av, aj, ak, N, ce, O, c2, c3, e5, e6, c4, c5, cf, c d
	var e7, bz, bA, e8, e9, fa, fb, aw, al, am, P, cg, Q, c6, c7, fc d
	var fd, c8, c9, ch, ax, fe, bB, bC, ff, fg, fh, fi, ay, fj, bD, bE d
	var fk, fl, fm, fn, an, fo, fp, fq, fr, a0, ci, b, cj, da, R, db d
	var x, dc, dd, de, n, ck, bF, df, dg, a1, dh, cl, di, S, dj, y d
	var dk, dl, dm, o, cm, bG, dn, do, a2, dp, cn, fs, bH, bI, ft, fu d
	var fv, fw, az, aA, dq, dr, bJ, ds, dt, du, aF, e, dv, Z, dw, T d
	var dx, z, dy, dz, dA, q, co, bK, dB, dC, a3, a4, fx, fy, fz, a5 d
	var fA, cp, A, fB, fC, aa, dD, U, dE, B, dF, dG, dH, r, cq, bL d
	var dI, dJ, a6, ab, a7, fD, fE, fF, a8, fG, cr, C, fH, dK, ac, dL d
	var V, dM, E, dN, dO, dP, s, cs, bM, dQ, dR, a9, ad, fI, fJ, fK d
	var ba, fL, ct, F, fM, fN, ae, dS, W, dT, G, dU, dV, dW, t, cu d
	var bN, dX, dY, bb, fO, fP, fQ, bc, fR, cv, H, fS, fT, aB, fU, fV d
	var fW, fX, bd, dZ, fY, cw, fZ, ao, ap, X, cx, Y, d0, d1, f0, f1 d
	var d2, d3, cy, bO, d4 d
	var d5, cz, d6, d7, d8, bP, bQ, bR, d9, cA, bS, ea, cB, bT, eb, cC j
	var bU, ec, cD, ed j
	ee = m.G0
	af = ee - 16
	m.G0 = af
	ef = base.AtomicLoad32_8u(m, i(0), i(18375744))
	if ef&1 != 0 {
		goto F
	}
	eg = Fn8947(m, 18375744)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto g
	}
	if eg == 0 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375736, 8))) = 4609753056924675352
	Fn8949(m, 18375744)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto g
	}
F:
	ej = base.AtomicLoad32_8u(m, i(0), i(18375760))
	if ej&1 != 0 {
		goto G
	}
	ek = Fn8947(m, 18375760)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto g
	}
	if ek == 0 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375752, 8))) = 4614256656552045848
	Fn8949(m, 18375760)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto g
	}
G:
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_eq(l, l)&base.F64_eq(g, g) != 0 {
		goto Z
	}
	f = base.F64_add(g, l)
b:
	ag = base.F64_sqrt(base.F64_add(base.F64_mul(l, l), base.F64_mul(g, g)))
	d6 = base.I64_reinterpret_f64(ag)
	aq = base.I32_wrap_i64(j(v(d6)>>32)) & 2147483647
	if u(aq) < 1141899264 {
		goto aa
	}
	if base.F64_ne(ag, ag) != 0 {
		cd = ag
		goto x
	}
	ai = base.F64_copysign(d(1.5707963267948966), ag)
H:
	cZ = base.F64_abs(g)
	bW = base.F64_ge(l, d(0)) & base.F64_ge(l, cZ)
	if bW == 0 {
		goto ab
	}
	bX = 0
	aC = bX
	h = f
	aD = bX
	aI = bX
y:
	aE = *D(p.Add(a, base.MemoryEA(m, 0, 18375752, 8)))
	eo = m.G0
	aJ = eo - 16
	m.G0 = aJ
	bY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(bY) {
		goto ac
	}
	if u(bY) < 1044381696 {
		bu = h
		goto z
	}
	eR = Fn11988(m, h, d(0), 0)
	a = m.M
	bu = eR
z:
	m.G0 = aJ + 16
	w = base.F64_mul(bu, base.F64_div(aE, d(12)))
	eq = m.G0
	aK = eq - 16
	m.G0 = aK
	bZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(bZ) {
		goto ad
	}
	if u(bZ) < 1044816030 {
		au = d(1)
		goto h
	}
	eV = Fn11982(m, w, d(0))
	a = m.M
	au = eV
h:
	m.G0 = aK + 16
	es = m.G0
	aL = es - 16
	m.G0 = aL
	b0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(b0) {
		goto ae
	}
	if u(b0) < 1045430272 {
		av = w
		goto i
	}
	e0 = Fn11985(m, w, d(0), 0)
	a = m.M
	av = e0
i:
	m.G0 = aL + 16
	aj = base.F64_div(av, base.F64_add(au, d(-0.7071067811865475)))
	d7 = base.I64_reinterpret_f64(aj)
	ar = base.I32_wrap_i64(j(v(d7)>>32)) & 2147483647
	if u(ar) < 1141899264 {
		goto af
	}
	if base.F64_ne(aj, aj) != 0 {
		cf = aj
		goto A
	}
	c = base.F64_copysign(d(1.5707963267948966), aj)
I:
	eu = m.G0
	aN = eu - 16
	m.G0 = aN
	b1 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(b1) {
		goto ag
	}
	if u(b1) < 1044816030 {
		aw = d(1)
		goto j
	}
	e7 = Fn11982(m, c, d(0))
	a = m.M
	aw = e7
j:
	m.G0 = aN + 16
	al = base.F64_div(d(1), aw)
	d8 = base.I64_reinterpret_f64(al)
	as = base.I32_wrap_i64(j(v(d8)>>32)) & 2147483647
	if u(as) < 1141899264 {
		goto ah
	}
	if base.F64_ne(al, al) != 0 {
		ch = al
		goto B
	}
	ax = base.F64_copysign(d(1.5707963267948966), al)
J:
	ew = m.G0
	aP = ew - 16
	m.G0 = aP
	b2 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ax))>>32)) & 2147483647
	if 1072243195 < u(b2) {
		goto ai
	}
	if u(b2) < 1044816030 {
		ay = d(1)
		goto k
	}
	fe = Fn11982(m, ax, d(0))
	a = m.M
	ay = fe
k:
	m.G0 = aP + 16
	ey = m.G0
	aQ = ey - 16
	m.G0 = aQ
	b3 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(b3) {
		goto aj
	}
	if u(b3) < 1044816030 {
		an = d(1)
		goto l
	}
	fj = Fn11982(m, h, d(0))
	a = m.M
	an = fj
l:
	m.G0 = aQ + 16
	eA = m.G0
	aR = eA - 16
	m.G0 = aR
	b4 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ai))>>32)) & 2147483647
	if 1072243195 < u(b4) {
		goto ak
	}
	if u(b4) < 1044381696 {
		a0 = ai
		goto C
	}
	fo = Fn11988(m, ai, d(0), 0)
	a = m.M
	a0 = fo
C:
	m.G0 = aR + 16
	ci = base.F64_sub(d(1), base.F64_mul(base.F64_mul(base.F64_mul(a0, base.F64_mul(an, an)), a0), base.F64_sub(d(1), ay)))
	if base.F64_lt(ci, d(-1)) != 0 {
		b = d(-1)
		goto K
	}
	if base.F64_gt(ci, d(1)) == 0 {
		b = ci
		goto K
	}
	b = d(1)
K:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	switch cL + -4 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	cn = base.F64_mul(b, b)
	if base.F64_ge(cn, d(1)) != 0 {
		aA = d(0)
		goto an
	}
	eC = m.G0
	aS = eC - 16
	m.G0 = aS
	b5 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(b5) {
		goto ao
	}
	if u(b5) < 1045430272 {
		az = c
		goto m
	}
	fs = Fn11985(m, c, d(0), 0)
	a = m.M
	az = fs
m:
	m.G0 = aS + 16
	aA = base.F64_mul(az, base.F64_sqrt(base.F64_sub(d(1), cn)))
an:
	dq = d(1)
	dr = base.F64_add(base.F64_mul(aA, aA), cn)
	if base.F64_ge(dr, dq) != 0 {
		goto ap
	}
	bJ = base.F64_sqrt(base.F64_sub(dq, dr))
aq:
	if aC == 0 {
		goto ar
	}
	aF = bJ
	e = base.F64_neg(aA)
L:
	switch cL + -1 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
	fN = *D(p.Add(a, k[11]))
	ae = base.F64_neg(aF)
	bU = base.I64_reinterpret_f64(ae)
	br = base.I32_wrap_i64(j(v(bU)>>32)) & 2147483647
	if u(br) < 1072693248 {
		goto av
	}
	if br+-1072693248|base.I32_wrap_i64(bU) != 0 {
		goto aw
	}
	if -1 < bU {
		goto ax
	}
	dS = d(3.141592653589793)
ay:
	bb = dS
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(bb, fN)
	if base.F64_eq(b, b)&base.F64_eq(e, e) != 0 {
		goto az
	}
	H = base.F64_add(e, b)
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = H
a:
	fS = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(fS, d(0)) != 0 {
		goto aA
	}
	fT = *D(p.Add(a, v(u(l0))+320))
	aB = *D(p.Add(a, u(l5)))
	eH = m.G0
	aX = eH - 16
	m.G0 = aX
	ca = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aB))>>32)) & 2147483647
	if 1072243195 < u(ca) {
		goto aB
	}
	if u(ca) < 1044381696 {
		bd = aB
		goto D
	}
	fU = Fn11988(m, aB, d(0), 0)
	a = m.M
	bd = fU
D:
	m.G0 = aX + 16
	dZ = *D(p.Add(a, u(l1)))
	fY = *D(p.Add(a, v(u(l0))+304))
	cw = base.F64_div(fY, base.F64_sqrt(base.F64_add(fT, base.F64_mul(bd, bd))))
	fZ = *D(p.Add(a, v(u(l0))+312))
	ao = base.F64_div(base.F64_sqrt(base.F64_sub(base.F64_mul(dZ, dZ), base.F64_mul(cw, cw))), base.F64_mul(fZ, cw))
	ed = base.I64_reinterpret_f64(ao)
	at = base.I32_wrap_i64(j(v(ed)>>32)) & 2147483647
	if u(at) < 1141899264 {
		goto aC
	}
	if base.F64_ne(ao, ao) != 0 {
		cy = ao
		goto E
	}
	bO = base.F64_copysign(d(1.5707963267948966), ao)
M:
	if base.F64_lt(aB, d(0)) != 0 {
		goto aD
	}
	d4 = bO
aE:
	*D(p.Add(a, u(l5))) = d4
aA:
	m.G0 = af + 16
	return
g:
	return
Z:
	d5 = base.I64_reinterpret_f64(l)
	bV = base.I32_wrap_i64(j(v(d5) >> 32))
	cE = base.I32_wrap_i64(d5)
	if bV+-1072693248|cE == 0 {
		eJ = Fn11980(m, g)
		a = m.M
		f = eJ
		goto b
	}
	cF = i(u(bV)>>30) & 2
	cz = base.I64_reinterpret_f64(g)
	be = cF | base.I32_wrap_i64(j(v(cz)>>63))
	aG = base.I32_wrap_i64(j(v(cz)>>32)) & 2147483647
	if aG|base.I32_wrap_i64(cz) != 0 {
		goto aF
	}
	switch be {
	default:
		cb = g
	case 2:
		goto aG
	case 3:
		goto aH
	}
N:
	f = cb
	goto b
aF:
	bf = bV & 2147483647
	if bf|cE != 0 {
		goto aI
	}
	f = base.F64_copysign(d(1.5707963267948966), g)
	goto b
aH:
	f = d(-3.141592653589793)
	goto b
aG:
	f = d(3.141592653589793)
	goto b
aI:
	if bf != 2146435072 {
		goto aJ
	}
	if aG == 2146435072 {
		eK = *D(p.Add(a, base.MemoryEA(m, v(u(be<<3)), 9826144, 8)))
		f = eK
		goto b
	}
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(be<<3)), 9826176, 8)))
	cb = eM
	goto N
aJ:
	if aG == 2146435072 {
		goto aK
	}
	if u(aG) <= u(bf+67108864) {
		goto aL
	}
aK:
	f = base.F64_copysign(d(1.5707963267948966), g)
	goto b
aL:
	if cF == 0 {
		goto aM
	}
	if u(aG+67108864) < u(bf) {
		aZ = d(0)
		goto aN
	}
aM:
	eL = Fn11980(m, base.F64_abs(base.F64_div(g, l)))
	a = m.M
	aZ = eL
aN:
	switch be {
	default:
		cb = aZ
		goto N
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
	}
	f = base.F64_add(base.F64_add(aZ, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aP:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(aZ, d(-1.2246467991473532e-16)))
	goto b
aO:
	f = base.F64_neg(aZ)
	goto b
x:
	ai = cd
	goto H
aa:
	if 1071382527 < u(aq) {
		goto aQ
	}
	if 1044381696 <= u(aq) {
		K = ag
		aH = -1
		goto n
	}
	cd = ag
	goto x
n:
	cc = base.F64_mul(K, K)
	L = base.F64_mul(cc, cc)
	cV = base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cW = base.F64_mul(cc, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(aq) {
		goto aR
	}
	ai = base.F64_sub(K, base.F64_mul(K, base.F64_add(cV, cW)))
	goto H
aQ:
	ah = base.F64_abs(ag)
	if 1072889855 < u(aq) {
		goto aS
	}
	if 1072037887 < u(aq) {
		goto aT
	}
	K = base.F64_div(base.F64_add(base.F64_add(ah, ah), d(-1)), base.F64_add(ah, d(2)))
	aH = 0
	goto n
aS:
	if 1073971199 < u(aq) {
		goto aU
	}
	K = base.F64_div(base.F64_add(ah, d(-1.5)), base.F64_add(base.F64_mul(ah, d(1.5)), d(1)))
	aH = 2
	goto n
aT:
	K = base.F64_div(base.F64_add(ah, d(-1)), base.F64_add(ah, d(1)))
	aH = 1
	goto n
aU:
	K = base.F64_div(d(-1), ah)
	aH = 3
	goto n
aR:
	cG = aH << 3
	eN = *D(p.Add(a, base.MemoryEA(m, v(u(cG)), 9826080, 8)))
	eO = *D(p.Add(a, base.MemoryEA(m, v(u(cG)), 9826112, 8)))
	cX = base.F64_sub(eN, base.F64_sub(base.F64_sub(base.F64_mul(K, base.F64_add(cV, cW)), eO), K))
	if d6 < 0 {
		goto aV
	}
	cY = cX
aW:
	cd = cY
	goto x
aV:
	cY = base.F64_neg(cX)
	goto aW
ab:
	if base.F64_ge(g, d(0)) == 0 {
		goto aX
	}
	if base.F64_ge(g, base.F64_abs(l)) != 0 {
		cH = 0
		eP = *D(p.Add(a, base.MemoryEA(m, 0, 18375736, 8)))
		aC = 1
		h = base.F64_sub(f, eP)
		aD = cH
		aI = cH
		goto y
	}
aX:
	if base.F64_lt(l, d(0)) == 0 {
		goto O
	}
	if base.F64_le(cZ, base.F64_neg(l)) == 0 {
		goto O
	}
	en = 0
	c0 = *D(p.Add(a, base.MemoryEA(m, 0, 18375752, 8)))
	if base.F64_lt(f, d(0)) != 0 {
		goto aY
	}
	c1 = base.F64_neg(c0)
aZ:
	aC = en
	h = base.F64_add(f, c1)
	aD = 1
	aI = 0
	goto y
O:
	cI = 0
	eQ = *D(p.Add(a, base.MemoryEA(m, 0, 18375736, 8)))
	aC = cI
	h = base.F64_add(f, eQ)
	aD = cI
	aI = 1
	goto y
aY:
	c1 = c0
	goto aZ
ac:
	if !(u(bY) < 2146435072) {
		bu = base.F64_sub(h, h)
		goto z
	}
	ep = Fn11984(m, h, aJ)
	a = m.M
	eS = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	eT = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8)))
	eU = Fn11988(m, eS, eT, ep&1)
	a = m.M
	bu = eU
	goto z
ad:
	if !(u(bZ) < 2146435072) {
		au = base.F64_sub(w, w)
		goto h
	}
	er = Fn11984(m, w, aK)
	a = m.M
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	bw = *D(p.Add(a, u(aK)))
	switch er & 3 {
	default:
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	}
	eW = Fn11982(m, bw, bv)
	a = m.M
	au = eW
	goto h
a2:
	eZ = Fn11985(m, bw, bv, 1)
	a = m.M
	au = eZ
	goto h
a1:
	eY = Fn11982(m, bw, bv)
	a = m.M
	au = base.F64_neg(eY)
	goto h
a0:
	eX = Fn11985(m, bw, bv, 1)
	a = m.M
	au = base.F64_neg(eX)
	goto h
ae:
	if !(u(b0) < 2146435072) {
		av = base.F64_sub(w, w)
		goto i
	}
	et = Fn11984(m, w, aL)
	a = m.M
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8)))
	by = *D(p.Add(a, u(aL)))
	switch et & 3 {
	default:
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	}
	e1 = Fn11985(m, by, bx, 1)
	a = m.M
	av = e1
	goto i
a5:
	e4 = Fn11982(m, by, bx)
	a = m.M
	av = base.F64_neg(e4)
	goto i
a4:
	e3 = Fn11985(m, by, bx, 1)
	a = m.M
	av = base.F64_neg(e3)
	goto i
a3:
	e2 = Fn11982(m, by, bx)
	a = m.M
	av = e2
	goto i
A:
	c = cf
	goto I
af:
	if 1071382527 < u(ar) {
		goto a6
	}
	if 1044381696 <= u(ar) {
		N = aj
		aM = -1
		goto o
	}
	cf = aj
	goto A
o:
	ce = base.F64_mul(N, N)
	O = base.F64_mul(ce, ce)
	c2 = base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	c3 = base.F64_mul(ce, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(ar) {
		goto a7
	}
	c = base.F64_sub(N, base.F64_mul(N, base.F64_add(c2, c3)))
	goto I
a6:
	ak = base.F64_abs(aj)
	if 1072889855 < u(ar) {
		goto a8
	}
	if 1072037887 < u(ar) {
		goto a9
	}
	N = base.F64_div(base.F64_add(base.F64_add(ak, ak), d(-1)), base.F64_add(ak, d(2)))
	aM = 0
	goto o
a8:
	if 1073971199 < u(ar) {
		goto ba
	}
	N = base.F64_div(base.F64_add(ak, d(-1.5)), base.F64_add(base.F64_mul(ak, d(1.5)), d(1)))
	aM = 2
	goto o
a9:
	N = base.F64_div(base.F64_add(ak, d(-1)), base.F64_add(ak, d(1)))
	aM = 1
	goto o
ba:
	N = base.F64_div(d(-1), ak)
	aM = 3
	goto o
a7:
	cJ = aM << 3
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(cJ)), 9826080, 8)))
	e6 = *D(p.Add(a, base.MemoryEA(m, v(u(cJ)), 9826112, 8)))
	c4 = base.F64_sub(e5, base.F64_sub(base.F64_sub(base.F64_mul(N, base.F64_add(c2, c3)), e6), N))
	if d7 < 0 {
		goto bb
	}
	c5 = c4
bc:
	cf = c5
	goto A
bb:
	c5 = base.F64_neg(c4)
	goto bc
ag:
	if !(u(b1) < 2146435072) {
		aw = base.F64_sub(c, c)
		goto j
	}
	ev = Fn11984(m, c, aN)
	a = m.M
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	bA = *D(p.Add(a, u(aN)))
	switch ev & 3 {
	default:
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	}
	e8 = Fn11982(m, bA, bz)
	a = m.M
	aw = e8
	goto j
bf:
	fb = Fn11985(m, bA, bz, 1)
	a = m.M
	aw = fb
	goto j
be:
	fa = Fn11982(m, bA, bz)
	a = m.M
	aw = base.F64_neg(fa)
	goto j
bd:
	e9 = Fn11985(m, bA, bz, 1)
	a = m.M
	aw = base.F64_neg(e9)
	goto j
B:
	ax = ch
	goto J
ah:
	if 1071382527 < u(as) {
		goto bg
	}
	if 1044381696 <= u(as) {
		P = al
		aO = -1
		goto p
	}
	ch = al
	goto B
p:
	cg = base.F64_mul(P, P)
	Q = base.F64_mul(cg, cg)
	c6 = base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	c7 = base.F64_mul(cg, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, base.F64_add(base.F64_mul(Q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(as) {
		goto bh
	}
	ax = base.F64_sub(P, base.F64_mul(P, base.F64_add(c6, c7)))
	goto J
bg:
	am = base.F64_abs(al)
	if 1072889855 < u(as) {
		goto bi
	}
	if 1072037887 < u(as) {
		goto bj
	}
	P = base.F64_div(base.F64_add(base.F64_add(am, am), d(-1)), base.F64_add(am, d(2)))
	aO = 0
	goto p
bi:
	if 1073971199 < u(as) {
		goto bk
	}
	P = base.F64_div(base.F64_add(am, d(-1.5)), base.F64_add(base.F64_mul(am, d(1.5)), d(1)))
	aO = 2
	goto p
bj:
	P = base.F64_div(base.F64_add(am, d(-1)), base.F64_add(am, d(1)))
	aO = 1
	goto p
bk:
	P = base.F64_div(d(-1), am)
	aO = 3
	goto p
bh:
	cK = aO << 3
	fc = *D(p.Add(a, base.MemoryEA(m, v(u(cK)), 9826080, 8)))
	fd = *D(p.Add(a, base.MemoryEA(m, v(u(cK)), 9826112, 8)))
	c8 = base.F64_sub(fc, base.F64_sub(base.F64_sub(base.F64_mul(P, base.F64_add(c6, c7)), fd), P))
	if d8 < 0 {
		goto bl
	}
	c9 = c8
bm:
	ch = c9
	goto B
bl:
	c9 = base.F64_neg(c8)
	goto bm
ai:
	if !(u(b2) < 2146435072) {
		ay = base.F64_sub(ax, ax)
		goto k
	}
	ex = Fn11984(m, ax, aP)
	a = m.M
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	bC = *D(p.Add(a, u(aP)))
	switch ex & 3 {
	default:
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	}
	ff = Fn11982(m, bC, bB)
	a = m.M
	ay = ff
	goto k
bp:
	fi = Fn11985(m, bC, bB, 1)
	a = m.M
	ay = fi
	goto k
bo:
	fh = Fn11982(m, bC, bB)
	a = m.M
	ay = base.F64_neg(fh)
	goto k
bn:
	fg = Fn11985(m, bC, bB, 1)
	a = m.M
	ay = base.F64_neg(fg)
	goto k
aj:
	if !(u(b3) < 2146435072) {
		an = base.F64_sub(h, h)
		goto l
	}
	ez = Fn11984(m, h, aQ)
	a = m.M
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	bE = *D(p.Add(a, u(aQ)))
	switch ez & 3 {
	default:
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	}
	fk = Fn11982(m, bE, bD)
	a = m.M
	an = fk
	goto l
bs:
	fn = Fn11985(m, bE, bD, 1)
	a = m.M
	an = fn
	goto l
br:
	fm = Fn11982(m, bE, bD)
	a = m.M
	an = base.F64_neg(fm)
	goto l
bq:
	fl = Fn11985(m, bE, bD, 1)
	a = m.M
	an = base.F64_neg(fl)
	goto l
ak:
	if !(u(b4) < 2146435072) {
		a0 = base.F64_sub(ai, ai)
		goto C
	}
	eB = Fn11984(m, ai, aR)
	a = m.M
	fp = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	fq = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	fr = Fn11988(m, fp, fq, eB&1)
	a = m.M
	a0 = fr
	goto C
am:
	cl = *D(p.Add(a, k[11]))
	bQ = base.I64_reinterpret_f64(b)
	bh = base.I32_wrap_i64(j(v(bQ)>>32)) & 2147483647
	if u(bh) < 1072693248 {
		goto bt
	}
	if bh+-1072693248|base.I32_wrap_i64(bQ) != 0 {
		goto bu
	}
	if -1 < bQ {
		goto bv
	}
	di = d(3.141592653589793)
bw:
	a2 = di
s:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(a2, cl)
	if bW == 0 {
		goto bx
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(cl, c)
	goto a
al:
	cj = *D(p.Add(a, k[11]))
	bP = base.I64_reinterpret_f64(b)
	bg = base.I32_wrap_i64(j(v(bP)>>32)) & 2147483647
	if u(bg) < 1072693248 {
		goto by
	}
	if bg+-1072693248|base.I32_wrap_i64(bP) != 0 {
		goto bz
	}
	if -1 < bP {
		goto bA
	}
	da = d(3.141592653589793)
bB:
	a1 = da
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(cj, a1)
	if bW == 0 {
		goto bC
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(c, cj)
	goto a
by:
	if 1071644671 < u(bg) {
		goto bD
	}
	if u(bg) < 1012924417 {
		dg = d(1.5707963267948966)
		goto P
	}
	R = base.F64_mul(b, b)
	a1 = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto t
bz:
	a1 = base.F64_div(d(0), base.F64_sub(b, b))
	goto t
bA:
	da = d(0)
	goto bB
P:
	a1 = dg
	goto t
bD:
	if !(-1 < bP) {
		db = d(1)
		x = base.F64_mul(base.F64_add(b, db), d(0.5))
		dc = base.F64_sqrt(x)
		dd = base.F64_sub(d(1.5707963267948966), base.F64_add(dc, base.F64_add(base.F64_mul(dc, base.F64_div(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), db))), d(-6.123233995736766e-17))))
		a1 = base.F64_add(dd, dd)
		goto t
	}
	de = d(1)
	n = base.F64_mul(base.F64_sub(de, b), d(0.5))
	ck = base.F64_sqrt(n)
	bF = base.F64_reinterpret_i64(base.I64_reinterpret_f64(ck) & -4294967296)
	df = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), de)), ck), base.F64_div(base.F64_sub(n, base.F64_mul(bF, bF)), base.F64_add(ck, bF))), bF)
	dg = base.F64_add(df, df)
	goto P
bC:
	if aC == 0 {
		goto bE
	}
	if base.F64_lt(c, d(0)) != 0 {
		goto bF
	}
	dh = base.F64_neg(aE)
bG:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(c, dh)
	goto a
bE:
	if aD == 0 {
		goto bH
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(c, cj)
	goto a
bF:
	dh = aE
	goto bG
bH:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	goto a
bt:
	if 1071644671 < u(bh) {
		goto bI
	}
	if u(bh) < 1012924417 {
		do = d(1.5707963267948966)
		goto Q
	}
	S = base.F64_mul(b, b)
	a2 = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(S, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto s
bu:
	a2 = base.F64_div(d(0), base.F64_sub(b, b))
	goto s
bv:
	di = d(0)
	goto bw
Q:
	a2 = do
	goto s
bI:
	if !(-1 < bQ) {
		dj = d(1)
		y = base.F64_mul(base.F64_add(b, dj), d(0.5))
		dk = base.F64_sqrt(y)
		dl = base.F64_sub(d(1.5707963267948966), base.F64_add(dk, base.F64_add(base.F64_mul(dk, base.F64_div(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dj))), d(-6.123233995736766e-17))))
		a2 = base.F64_add(dl, dl)
		goto s
	}
	dm = d(1)
	o = base.F64_mul(base.F64_sub(dm, b), d(0.5))
	cm = base.F64_sqrt(o)
	bG = base.F64_reinterpret_i64(base.I64_reinterpret_f64(cm) & -4294967296)
	dn = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dm)), cm), base.F64_div(base.F64_sub(o, base.F64_mul(bG, bG)), base.F64_add(cm, bG))), bG)
	do = base.F64_add(dn, dn)
	goto Q
bx:
	if aC != 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_neg(c)
		goto a
	}
	if aD != 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(base.F64_neg(c), cl)
		goto a
	}
	if base.F64_lt(c, d(0)) != 0 {
		goto bJ
	}
	dp = base.F64_sub(aE, c)
bK:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = dp
	goto a
bJ:
	dp = base.F64_sub(base.F64_neg(c), aE)
	goto bK
ao:
	if !(u(b5) < 2146435072) {
		az = base.F64_sub(c, c)
		goto m
	}
	eD = Fn11984(m, c, aS)
	a = m.M
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	bI = *D(p.Add(a, u(aS)))
	switch eD & 3 {
	default:
	case 1:
		goto bL
	case 2:
		goto bM
	case 3:
		goto bN
	}
	ft = Fn11985(m, bI, bH, 1)
	a = m.M
	az = ft
	goto m
bN:
	fw = Fn11982(m, bI, bH)
	a = m.M
	az = base.F64_neg(fw)
	goto m
bM:
	fv = Fn11985(m, bI, bH, 1)
	a = m.M
	az = base.F64_neg(fv)
	goto m
bL:
	fu = Fn11982(m, bI, bH)
	a = m.M
	az = fu
	goto m
ap:
	bJ = d(0)
	goto aq
ar:
	ds = base.F64_neg(bJ)
	if aD != 0 {
		aF = base.F64_neg(aA)
		e = ds
		goto L
	}
	if aI != 0 {
		goto bO
	}
	dt = aA
bP:
	if aI != 0 {
		goto bQ
	}
	du = bJ
bR:
	aF = dt
	e = du
	goto L
bO:
	dt = ds
	goto bP
bQ:
	du = aA
	goto bR
au:
	dK = *D(p.Add(a, k[11]))
	ac = base.F64_neg(aF)
	bT = base.I64_reinterpret_f64(ac)
	bo = base.I32_wrap_i64(j(v(bT)>>32)) & 2147483647
	if u(bo) < 1072693248 {
		goto bS
	}
	if bo+-1072693248|base.I32_wrap_i64(bT) != 0 {
		goto bT
	}
	if -1 < bT {
		goto bU
	}
	dL = d(3.141592653589793)
bV:
	a9 = dL
u:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(a9, dK)
	ad = base.F64_neg(b)
	if base.F64_eq(e, e)&base.F64_eq(ad, ad) != 0 {
		goto bW
	}
	F = base.F64_add(ad, e)
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = F
	*D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8))) = dK
	fM = Fn42668(m, l4, af+8)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto g
	}
	*D(p.Add(a, u(l4))) = fM
	goto a
at:
	fC = *D(p.Add(a, k[11]))
	aa = base.F64_neg(aF)
	bS = base.I64_reinterpret_f64(aa)
	bl = base.I32_wrap_i64(j(v(bS)>>32)) & 2147483647
	if u(bl) < 1072693248 {
		goto bX
	}
	if bl+-1072693248|base.I32_wrap_i64(bS) != 0 {
		goto bY
	}
	if -1 < bS {
		goto bZ
	}
	dD = d(3.141592653589793)
b0:
	a6 = dD
v:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(a6, fC)
	ab = base.F64_neg(e)
	a7 = base.F64_neg(b)
	if base.F64_eq(a7, a7)&base.F64_eq(ab, ab) != 0 {
		goto b1
	}
	C = base.F64_add(ab, a7)
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = C
	*D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8))) = base.F64_neg(aE)
	fH = Fn42668(m, l4, af+8)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto g
	}
	*D(p.Add(a, u(l4))) = fH
	goto a
as:
	dv = *D(p.Add(a, k[11]))
	Z = base.F64_neg(aF)
	bR = base.I64_reinterpret_f64(Z)
	bi = base.I32_wrap_i64(j(v(bR)>>32)) & 2147483647
	if u(bi) < 1072693248 {
		goto b2
	}
	if bi+-1072693248|base.I32_wrap_i64(bR) != 0 {
		goto b3
	}
	if -1 < bR {
		goto b4
	}
	dw = d(3.141592653589793)
b5:
	a3 = dw
w:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(a3, dv)
	a4 = base.F64_neg(e)
	if base.F64_eq(a4, a4)&base.F64_eq(b, b) != 0 {
		goto b6
	}
	A = base.F64_add(b, a4)
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = A
	*D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8))) = base.F64_neg(dv)
	fB = Fn42668(m, l4, af+8)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto g
	}
	*D(p.Add(a, u(l4))) = fB
	goto a
b2:
	if 1071644671 < u(bi) {
		goto b7
	}
	if u(bi) < 1012924417 {
		dC = d(1.5707963267948966)
		goto R
	}
	T = base.F64_mul(Z, Z)
	a3 = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(Z, base.F64_div(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), Z), d(1.5707963267948966))
	goto w
b3:
	a3 = base.F64_div(d(0), base.F64_sub(Z, Z))
	goto w
b4:
	dw = d(0)
	goto b5
R:
	a3 = dC
	goto w
b7:
	if !(-1 < bR) {
		dx = d(1)
		z = base.F64_mul(base.F64_add(Z, dx), d(0.5))
		dy = base.F64_sqrt(z)
		dz = base.F64_sub(d(1.5707963267948966), base.F64_add(dy, base.F64_add(base.F64_mul(dy, base.F64_div(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dx))), d(-6.123233995736766e-17))))
		a3 = base.F64_add(dz, dz)
		goto w
	}
	dA = d(1)
	q = base.F64_mul(base.F64_sub(dA, Z), d(0.5))
	co = base.F64_sqrt(q)
	bK = base.F64_reinterpret_i64(base.I64_reinterpret_f64(co) & -4294967296)
	dB = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dA)), co), base.F64_div(base.F64_sub(q, base.F64_mul(bK, bK)), base.F64_add(co, bK))), bK)
	dC = base.F64_add(dB, dB)
	goto R
b6:
	d9 = base.I64_reinterpret_f64(a4)
	b6 = base.I32_wrap_i64(j(v(d9) >> 32))
	cM = base.I32_wrap_i64(d9)
	if b6+-1072693248|cM == 0 {
		fx = Fn11980(m, b)
		a = m.M
		A = fx
		goto f
	}
	cN = i(u(b6)>>30) & 2
	cA = base.I64_reinterpret_f64(b)
	bj = cN | base.I32_wrap_i64(j(v(cA)>>63))
	aT = base.I32_wrap_i64(j(v(cA)>>32)) & 2147483647
	if aT|base.I32_wrap_i64(cA) != 0 {
		goto b8
	}
	switch bj {
	default:
		cp = b
	case 2:
		goto b9
	case 3:
		goto ca
	}
S:
	A = cp
	goto f
b8:
	bk = b6 & 2147483647
	if bk|cM != 0 {
		goto cb
	}
	A = base.F64_copysign(d(1.5707963267948966), b)
	goto f
ca:
	A = d(-3.141592653589793)
	goto f
b9:
	A = d(3.141592653589793)
	goto f
cb:
	if bk != 2146435072 {
		goto cc
	}
	if aT == 2146435072 {
		fy = *D(p.Add(a, base.MemoryEA(m, v(u(bj<<3)), 9826144, 8)))
		A = fy
		goto f
	}
	fA = *D(p.Add(a, base.MemoryEA(m, v(u(bj<<3)), 9826176, 8)))
	cp = fA
	goto S
cc:
	if aT == 2146435072 {
		goto cd
	}
	if u(aT) <= u(bk+67108864) {
		goto ce
	}
cd:
	A = base.F64_copysign(d(1.5707963267948966), b)
	goto f
ce:
	if cN == 0 {
		goto cf
	}
	if u(aT+67108864) < u(bk) {
		a5 = d(0)
		goto cg
	}
cf:
	fz = Fn11980(m, base.F64_abs(base.F64_div(b, a4)))
	a = m.M
	a5 = fz
cg:
	switch bj {
	default:
		cp = a5
		goto S
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
	}
	A = base.F64_add(base.F64_add(a5, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto f
ci:
	A = base.F64_sub(d(3.141592653589793), base.F64_add(a5, d(-1.2246467991473532e-16)))
	goto f
ch:
	A = base.F64_neg(a5)
	goto f
bX:
	if 1071644671 < u(bl) {
		goto cj
	}
	if u(bl) < 1012924417 {
		dJ = d(1.5707963267948966)
		goto T
	}
	U = base.F64_mul(aa, aa)
	a6 = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(aa, base.F64_div(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), aa), d(1.5707963267948966))
	goto v
bY:
	a6 = base.F64_div(d(0), base.F64_sub(aa, aa))
	goto v
bZ:
	dD = d(0)
	goto b0
T:
	a6 = dJ
	goto v
cj:
	if !(-1 < bS) {
		dE = d(1)
		B = base.F64_mul(base.F64_add(aa, dE), d(0.5))
		dF = base.F64_sqrt(B)
		dG = base.F64_sub(d(1.5707963267948966), base.F64_add(dF, base.F64_add(base.F64_mul(dF, base.F64_div(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dE))), d(-6.123233995736766e-17))))
		a6 = base.F64_add(dG, dG)
		goto v
	}
	dH = d(1)
	r = base.F64_mul(base.F64_sub(dH, aa), d(0.5))
	cq = base.F64_sqrt(r)
	bL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(cq) & -4294967296)
	dI = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dH)), cq), base.F64_div(base.F64_sub(r, base.F64_mul(bL, bL)), base.F64_add(cq, bL))), bL)
	dJ = base.F64_add(dI, dI)
	goto T
b1:
	ea = base.I64_reinterpret_f64(a7)
	b7 = base.I32_wrap_i64(j(v(ea) >> 32))
	cO = base.I32_wrap_i64(ea)
	if b7+-1072693248|cO == 0 {
		fD = Fn11980(m, ab)
		a = m.M
		C = fD
		goto e
	}
	cP = i(u(b7)>>30) & 2
	cB = base.I64_reinterpret_f64(ab)
	bm = cP | base.I32_wrap_i64(j(v(cB)>>63))
	aU = base.I32_wrap_i64(j(v(cB)>>32)) & 2147483647
	if aU|base.I32_wrap_i64(cB) != 0 {
		goto ck
	}
	switch bm {
	default:
		cr = ab
	case 2:
		goto cl
	case 3:
		goto cm
	}
U:
	C = cr
	goto e
ck:
	bn = b7 & 2147483647
	if bn|cO != 0 {
		goto cn
	}
	C = base.F64_copysign(d(1.5707963267948966), ab)
	goto e
cm:
	C = d(-3.141592653589793)
	goto e
cl:
	C = d(3.141592653589793)
	goto e
cn:
	if bn != 2146435072 {
		goto co
	}
	if aU == 2146435072 {
		fE = *D(p.Add(a, base.MemoryEA(m, v(u(bm<<3)), 9826144, 8)))
		C = fE
		goto e
	}
	fG = *D(p.Add(a, base.MemoryEA(m, v(u(bm<<3)), 9826176, 8)))
	cr = fG
	goto U
co:
	if aU == 2146435072 {
		goto cp
	}
	if u(aU) <= u(bn+67108864) {
		goto cq
	}
cp:
	C = base.F64_copysign(d(1.5707963267948966), ab)
	goto e
cq:
	if cP == 0 {
		goto cr
	}
	if u(aU+67108864) < u(bn) {
		a8 = d(0)
		goto cs
	}
cr:
	fF = Fn11980(m, base.F64_abs(base.F64_div(ab, a7)))
	a = m.M
	a8 = fF
cs:
	switch bm {
	default:
		cr = a8
		goto U
	case 1:
		goto ct
	case 2:
		goto cu
	case 3:
	}
	C = base.F64_add(base.F64_add(a8, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto e
cu:
	C = base.F64_sub(d(3.141592653589793), base.F64_add(a8, d(-1.2246467991473532e-16)))
	goto e
ct:
	C = base.F64_neg(a8)
	goto e
bS:
	if 1071644671 < u(bo) {
		goto cv
	}
	if u(bo) < 1012924417 {
		dR = d(1.5707963267948966)
		goto V
	}
	V = base.F64_mul(ac, ac)
	a9 = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(ac, base.F64_div(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), ac), d(1.5707963267948966))
	goto u
bT:
	a9 = base.F64_div(d(0), base.F64_sub(ac, ac))
	goto u
bU:
	dL = d(0)
	goto bV
V:
	a9 = dR
	goto u
cv:
	if !(-1 < bT) {
		dM = d(1)
		E = base.F64_mul(base.F64_add(ac, dM), d(0.5))
		dN = base.F64_sqrt(E)
		dO = base.F64_sub(d(1.5707963267948966), base.F64_add(dN, base.F64_add(base.F64_mul(dN, base.F64_div(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dM))), d(-6.123233995736766e-17))))
		a9 = base.F64_add(dO, dO)
		goto u
	}
	dP = d(1)
	s = base.F64_mul(base.F64_sub(dP, ac), d(0.5))
	cs = base.F64_sqrt(s)
	bM = base.F64_reinterpret_i64(base.I64_reinterpret_f64(cs) & -4294967296)
	dQ = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dP)), cs), base.F64_div(base.F64_sub(s, base.F64_mul(bM, bM)), base.F64_add(cs, bM))), bM)
	dR = base.F64_add(dQ, dQ)
	goto V
bW:
	eb = base.I64_reinterpret_f64(e)
	b8 = base.I32_wrap_i64(j(v(eb) >> 32))
	cQ = base.I32_wrap_i64(eb)
	if b8+-1072693248|cQ == 0 {
		fI = Fn11980(m, ad)
		a = m.M
		F = fI
		goto d
	}
	cR = i(u(b8)>>30) & 2
	cC = base.I64_reinterpret_f64(ad)
	bp = cR | base.I32_wrap_i64(j(v(cC)>>63))
	aV = base.I32_wrap_i64(j(v(cC)>>32)) & 2147483647
	if aV|base.I32_wrap_i64(cC) != 0 {
		goto cw
	}
	switch bp {
	default:
		ct = ad
	case 2:
		goto cx
	case 3:
		goto cy
	}
W:
	F = ct
	goto d
cw:
	bq = b8 & 2147483647
	if bq|cQ != 0 {
		goto cz
	}
	F = base.F64_copysign(d(1.5707963267948966), ad)
	goto d
cy:
	F = d(-3.141592653589793)
	goto d
cx:
	F = d(3.141592653589793)
	goto d
cz:
	if bq != 2146435072 {
		goto cA
	}
	if aV == 2146435072 {
		fJ = *D(p.Add(a, base.MemoryEA(m, v(u(bp<<3)), 9826144, 8)))
		F = fJ
		goto d
	}
	fL = *D(p.Add(a, base.MemoryEA(m, v(u(bp<<3)), 9826176, 8)))
	ct = fL
	goto W
cA:
	if aV == 2146435072 {
		goto cB
	}
	if u(aV) <= u(bq+67108864) {
		goto cC
	}
cB:
	F = base.F64_copysign(d(1.5707963267948966), ad)
	goto d
cC:
	if cR == 0 {
		goto cD
	}
	if u(aV+67108864) < u(bq) {
		ba = d(0)
		goto cE
	}
cD:
	fK = Fn11980(m, base.F64_abs(base.F64_div(ad, e)))
	a = m.M
	ba = fK
cE:
	switch bp {
	default:
		ct = ba
		goto W
	case 1:
		goto cF
	case 2:
		goto cG
	case 3:
	}
	F = base.F64_add(base.F64_add(ba, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto d
cG:
	F = base.F64_sub(d(3.141592653589793), base.F64_add(ba, d(-1.2246467991473532e-16)))
	goto d
cF:
	F = base.F64_neg(ba)
	goto d
av:
	if 1071644671 < u(br) {
		goto cH
	}
	if u(br) < 1012924417 {
		dY = d(1.5707963267948966)
		goto X
	}
	W = base.F64_mul(ae, ae)
	bb = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(ae, base.F64_div(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, base.F64_add(base.F64_mul(W, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), ae), d(1.5707963267948966))
	goto r
aw:
	bb = base.F64_div(d(0), base.F64_sub(ae, ae))
	goto r
ax:
	dS = d(0)
	goto ay
X:
	bb = dY
	goto r
cH:
	if !(-1 < bU) {
		dT = d(1)
		G = base.F64_mul(base.F64_add(ae, dT), d(0.5))
		dU = base.F64_sqrt(G)
		dV = base.F64_sub(d(1.5707963267948966), base.F64_add(dU, base.F64_add(base.F64_mul(dU, base.F64_div(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(G, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dT))), d(-6.123233995736766e-17))))
		bb = base.F64_add(dV, dV)
		goto r
	}
	dW = d(1)
	t = base.F64_mul(base.F64_sub(dW, ae), d(0.5))
	cu = base.F64_sqrt(t)
	bN = base.F64_reinterpret_i64(base.I64_reinterpret_f64(cu) & -4294967296)
	dX = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), dW)), cu), base.F64_div(base.F64_sub(t, base.F64_mul(bN, bN)), base.F64_add(cu, bN))), bN)
	dY = base.F64_add(dX, dX)
	goto X
az:
	ec = base.I64_reinterpret_f64(b)
	b9 = base.I32_wrap_i64(j(v(ec) >> 32))
	cS = base.I32_wrap_i64(ec)
	if b9+-1072693248|cS == 0 {
		fO = Fn11980(m, e)
		a = m.M
		H = fO
		goto c
	}
	cT = i(u(b9)>>30) & 2
	cD = base.I64_reinterpret_f64(e)
	bs = cT | base.I32_wrap_i64(j(v(cD)>>63))
	aW = base.I32_wrap_i64(j(v(cD)>>32)) & 2147483647
	if aW|base.I32_wrap_i64(cD) != 0 {
		goto cI
	}
	switch bs {
	default:
		cv = e
	case 2:
		goto cJ
	case 3:
		goto cK
	}
Y:
	H = cv
	goto c
cI:
	bt = b9 & 2147483647
	if bt|cS != 0 {
		goto cL
	}
	H = base.F64_copysign(d(1.5707963267948966), e)
	goto c
cK:
	H = d(-3.141592653589793)
	goto c
cJ:
	H = d(3.141592653589793)
	goto c
cL:
	if bt != 2146435072 {
		goto cM
	}
	if aW == 2146435072 {
		fP = *D(p.Add(a, base.MemoryEA(m, v(u(bs<<3)), 9826144, 8)))
		H = fP
		goto c
	}
	fR = *D(p.Add(a, base.MemoryEA(m, v(u(bs<<3)), 9826176, 8)))
	cv = fR
	goto Y
cM:
	if aW == 2146435072 {
		goto cN
	}
	if u(aW) <= u(bt+67108864) {
		goto cO
	}
cN:
	H = base.F64_copysign(d(1.5707963267948966), e)
	goto c
cO:
	if cT == 0 {
		goto cP
	}
	if u(aW+67108864) < u(bt) {
		bc = d(0)
		goto cQ
	}
cP:
	fQ = Fn11980(m, base.F64_abs(base.F64_div(e, b)))
	a = m.M
	bc = fQ
cQ:
	switch bs {
	default:
		cv = bc
		goto Y
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
	}
	H = base.F64_add(base.F64_add(bc, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
cS:
	H = base.F64_sub(d(3.141592653589793), base.F64_add(bc, d(-1.2246467991473532e-16)))
	goto c
cR:
	H = base.F64_neg(bc)
	goto c
aB:
	if !(u(ca) < 2146435072) {
		bd = base.F64_sub(aB, aB)
		goto D
	}
	eI = Fn11984(m, aB, aX)
	a = m.M
	fV = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	fW = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	fX = Fn11988(m, fV, fW, eI&1)
	a = m.M
	bd = fX
	goto D
E:
	bO = cy
	goto M
aC:
	if 1071382527 < u(at) {
		goto cT
	}
	if 1044381696 <= u(at) {
		X = ao
		aY = -1
		goto q
	}
	cy = ao
	goto E
q:
	cx = base.F64_mul(X, X)
	Y = base.F64_mul(cx, cx)
	d0 = base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	d1 = base.F64_mul(cx, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(at) {
		goto cU
	}
	bO = base.F64_sub(X, base.F64_mul(X, base.F64_add(d0, d1)))
	goto M
cT:
	ap = base.F64_abs(ao)
	if 1072889855 < u(at) {
		goto cV
	}
	if 1072037887 < u(at) {
		goto cW
	}
	X = base.F64_div(base.F64_add(base.F64_add(ap, ap), d(-1)), base.F64_add(ap, d(2)))
	aY = 0
	goto q
cV:
	if 1073971199 < u(at) {
		goto cX
	}
	X = base.F64_div(base.F64_add(ap, d(-1.5)), base.F64_add(base.F64_mul(ap, d(1.5)), d(1)))
	aY = 2
	goto q
cW:
	X = base.F64_div(base.F64_add(ap, d(-1)), base.F64_add(ap, d(1)))
	aY = 1
	goto q
cX:
	X = base.F64_div(d(-1), ap)
	aY = 3
	goto q
cU:
	cU = aY << 3
	f0 = *D(p.Add(a, base.MemoryEA(m, v(u(cU)), 9826080, 8)))
	f1 = *D(p.Add(a, base.MemoryEA(m, v(u(cU)), 9826112, 8)))
	d2 = base.F64_sub(f0, base.F64_sub(base.F64_sub(base.F64_mul(X, base.F64_add(d0, d1)), f1), X))
	if ed < 0 {
		goto cY
	}
	d3 = d2
cZ:
	cy = d3
	goto E
cY:
	d3 = base.F64_neg(d2)
	goto cZ
aD:
	d4 = base.F64_neg(bO)
	goto aE
}
func Fn43152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, U, e, f, aN, g, V, x, W, C, q, r, y, X, aO i
	var aP, aQ, aR, aS, aT, aU, Y, aV, aW, aX, aY, Z, E, F, G, K i
	var aa, ab, aZ, a0, L, ac, k, N, ad, ae, af, a1, a2, s, a3, a4 i
	var O, ag, ah, a5, a6, a7, ai, P, a8, aj, a9, z, ba, ak, bb, bc i
	var bd, be, A, bf, bg, bh, bi, bj, al, bk, bl, am, l, Q, an, ao i
	var ap, bm, bn, t, bo, bp, R, aq, ar, bq, br, bs, as, S, bt, at i
	var bu, au, bv, av, bw, bx, by, bz, w, bA, bB, bC, bD, bE, aw, bF i
	var bG, bH, bI, bJ, bK, bL, bM, n, ax, ay, bN, bO, bP, bQ, az, bR i
	var bS, bT, bU, bV, aA, bW, bX, aB, bY, bZ, aC, b0, b1, aD, b2, o i
	var aE, aF, aG, T, aH, b3, aI, aJ, aK, aL, b4, b5, b6, b7 d
	var b8, b9, ca, cb, cc, cd j
	_, _ = bE, bJ
	aM = m.G0
	c = aM - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aN = m.G0
	g = aN - 16
	m.G0 = g
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aG
	if base.F64_lt(base.F64_sub(aF, aE), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(T, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b3 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b3, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aL = aK
g:
	if base.F64_lt(aL, aI) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b4, b5) != 0 {
		x = V
		goto d
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aO = *I(p.Add(a, v(u(l0))+8))
	aP = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != W {
		goto h
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		o = W
		goto a
	}
h:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto i
	}
	Y = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+Y) < u(aW) {
		o = Y
		goto a
	}
i:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aY = *I(p.Add(a, v(u(l1))+12))
	Z = aX + aY*20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a0
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ac)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a3 + a4*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ad)))
	if ah == a5 {
		ai = ag
		goto k
	}
	a6 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(N)))
	ai = a7
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	ba = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = ba
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+352))
	bc = *I(p.Add(a, v(u(c))+348))
	if bb == bc {
		o = z
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+356))
	be = Fn29994(m, 0-ab, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bf = 1
	*B(p.Add(a, v(u(c))+292)) = b(bf)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bg = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bg
	bh = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bh
	bi = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bi
	bj = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bj
	*I(p.Add(a, v(u(c))+264)) = l1
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b8
	al = y + 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b9
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bl
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(am)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bo + bp*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(an)))
	if ar == bq {
		as = aq
		goto o
	}
	br = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(Q)))
	as = bs
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bv = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bv
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+248))
	bx = *I(p.Add(a, v(u(c))+244))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+252))
	bz = Fn29994(m, 0-aa, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bA = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bA
	bB = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bB
	bC = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bC
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bD
	*I(p.Add(a, v(u(c))+160)) = l2
	ca = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ca
	cb = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cb
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bE = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aQ
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aO
	bF = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bF
	cc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cc
	bG = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bG
	cd = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cd
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, u(q)))
	bM = *I(p.Add(a, v(u(q))+4))
	n = bL + (bH - bI)
s:
	if n == bM {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 9, 1))) = b(bO)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aL = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a8 + aj
	*I(p.Add(a, u(N))) = P
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a9 + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bt + at
	*I(p.Add(a, u(Q))) = S
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bu + at
	aq = S
	goto n
e:
	bZ = *I(p.Add(a, v(u(c))+356))
	aC = 24
	*I(p.Add(a, v(u(c))+356)) = bZ + aC
	b0 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+364))
	aD = 1
	*I(p.Add(a, v(u(c))+364)) = b1 + aD
	Fn30113(m, c+332, aD)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b2 + 1
	goto m
r:
	return 0
t:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 9, 1))))
	if bU != 0 {
		goto w
	}
	bV = *I(p.Add(a, v(u(c))+252))
	aA = 24
	*I(p.Add(a, v(u(c))+252)) = bV + aA
	bW = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+260))
	aB = 1
	*I(p.Add(a, v(u(c))+260)) = bX + aB
	Fn30113(m, c+228, aB)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bY + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 245 < u((bR+-58)&255) {
		goto b
	}
	bS = 48
	*B(p.Add(a, u(az))) = b(bS)
	goto b
}
func Fn43164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, T, e, f, aO, g, U, w, V, x, q, r, y, W, aP i
	var aQ, aR, aS, aT, aU, aV, X, aW, aX, aY, aZ, Y, C, E, Z, a0 i
	var F, G, K, aa, ab, a1, a2, L, ac, k, N, ad, ae, af, a3, a4 i
	var s, a5, a6, O, ag, ah, a7, a8, a9, ai, P, ba, aj, bb, z, bc i
	var ak, bd, be, bf, bg, n, bh, bi, bj, bk, bl, al, bm, bn, am, l i
	var Q, an, ao, ap, bo, bp, R, bq, br, aq, ar, as, bs, bt, at, bu i
	var au, bv, bw, av, bx, aw, by, bz, bA, bB, t, bC, bD, bE, ax, bF i
	var bG, ay, bH, bI, bJ, bK, bL, bM, bN, bO, A, bP, az, bQ, bR, aA i
	var bS, bT, bU, bV, bW, bX, aB, bY, bZ, aC, b0, b1, aD, b2, b3, aE i
	var b4, o i
	var aF, aG, aH, S, aI, b5, aJ, aK, aL, aM, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bG, bL
	aN = m.G0
	c = aN - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aH
	if base.F64_lt(base.F64_sub(aG, aF), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aI = base.F64_sub(S, aH)
	if base.F64_lt(aI, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = base.F64_add(b5, aJ)
	if base.F64_gt(aK, aG) == 0 {
		goto c
	}
	aL = base.F64_add(aI, base.F64_add(aK, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aL, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aM = aL
h:
	if base.F64_lt(aM, aJ) != 0 {
		w = 1
		goto d
	}
c:
	U = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		w = U
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
		w = U
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		o = 1
		goto a
	}
	V = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != V {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = V
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	X = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+X) < u(aX) {
		o = X
		goto a
	}
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	Y = aY + aZ*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto k
	}
	F = W + 4
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+368)) = K
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a2
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a3 + a4*s
	a5 = *I(p.Add(a, u(ac)))
	a6 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a5 + a6*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a7 = *I(p.Add(a, u(ad)))
	if ah == a7 {
		ai = ag
		goto n
	}
	a8 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a8 != 0 {
		goto o
	}
	a9 = *I(p.Add(a, u(N)))
	ai = a9
n:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	bc = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bc
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	bd = *I(p.Add(a, v(u(c))+352))
	be = *I(p.Add(a, v(u(c))+348))
	if bd == be {
		o = z
		goto a
	}
	bf = *I(p.Add(a, v(u(c))+356))
	bg = Fn29994(m, 0-ab, bf, e, f, r)
	a = m.M
	if bg != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+296)) = b(n)
	bh = 1
	*B(p.Add(a, v(u(c))+292)) = b(bh)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bi = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bi
	bj = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bj
	bk = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bk
	bl = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bl
	*I(p.Add(a, v(u(c))+264)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = ca
	al = y + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = cb
	bm = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bn
	*I(p.Add(a, v(u(c))+252)) = n
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = n
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bp = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bo + (n-bp)*R
	bq = *I(p.Add(a, u(am)))
	br = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bq + (n-br)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bs = *I(p.Add(a, u(an)))
	if as == bs {
		goto e
	}
	bt = Fn29994(m, aa, as+-24, l2+R, e, r)
	a = m.M
	if bt == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bu + au
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bv + au
	goto q
a:
	m.G0 = c + 384
	return o
g:
	aM = S
	goto h
k:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = a0 + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = ba + aj
	*I(p.Add(a, u(N))) = P
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bb + aj
	ag = P
	goto m
r:
	o = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bx = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bx
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	by = *I(p.Add(a, v(u(c))+248))
	bz = *I(p.Add(a, v(u(c))+244))
	if by == bz {
		goto f
	}
	bA = *I(p.Add(a, v(u(c))+252))
	bB = Fn29994(m, 0-aa, bA+-24, f, e, r)
	a = m.M
	if bB != 0 {
		goto f
	}
	t = 0
	*B(p.Add(a, v(u(c))+192)) = b(t)
	*B(p.Add(a, v(u(c))+188)) = b(t)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bC = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bC
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bD
	bE = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bE + ax
	bF = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bF + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	cc = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cc
	cd = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cd
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bG = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aP
	bH = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bH
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ce
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bI
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cf
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bK = *I(p.Add(a, u(q)))
	bL = Fn39051(m, c+264, c+160, c, y, r, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto u
	}
	bN = *I(p.Add(a, u(q)))
	bO = *I(p.Add(a, v(u(q))+4))
	A = bN + (bJ - bK)
v:
	if A == bO {
		goto w
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 4)))
	switch bP + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	A = A + 160
	goto v
e:
	bw = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bw
	goto s
f:
	b1 = *I(p.Add(a, v(u(c))+356))
	aD = 24
	*I(p.Add(a, v(u(c))+356)) = b1 + aD
	b2 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b2 + aD
	b3 = *I(p.Add(a, v(u(c))+364))
	aE = 1
	*I(p.Add(a, v(u(c))+364)) = b3 + aE
	Fn30113(m, c+332, aE)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b4 + 1
	goto p
u:
	return 0
w:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	if bW != 0 {
		goto r
	}
	bX = *I(p.Add(a, v(u(c))+252))
	aB = -24
	*I(p.Add(a, v(u(c))+252)) = bX + aB
	bY = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bY + aB
	bZ = *I(p.Add(a, v(u(c))+260))
	aC = 1
	*I(p.Add(a, v(u(c))+260)) = bZ + aC
	Fn30283(m, c+228, aC)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b0 + 1
	goto t
y:
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bU)
	goto b
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bR = *I(p.Add(a, v(u(az))+28))
	if bQ != bR {
		goto b
	}
	aA = *I(p.Add(a, u(x)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
	goto b
}
func Fn43174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, U, e, f, aN, g, V, x, W, C, q, r, y, aO, aP i
	var X, aQ, aR, aS, aT, aU, Y, aV, aW, E, F, aX, aY, Z, G, K i
	var aa, ab, aZ, a0, L, ac, k, N, ad, ae, af, a1, a2, s, a3, a4 i
	var O, ag, ah, a5, a6, a7, ai, P, a8, aj, a9, z, ba, ak, bb, bc i
	var bd, be, A, bf, bg, bh, bi, bj, al, bk, bl, am, l, Q, an, ao i
	var ap, bm, bn, t, bo, bp, R, aq, ar, bq, br, bs, as, S, bt, at i
	var bu, au, bv, av, bw, bx, by, bz, w, bA, bB, bC, bD, bE, aw, bF i
	var bG, bH, bI, bJ, bK, bL, bM, n, ax, ay, bN, bO, bP, bQ, az, bR i
	var bS, bT, bU, bV, aA, bW, bX, aB, bY, bZ, aC, b0, b1, aD, b2, o i
	var aE, aF, aG, T, aH, b3, aI, aJ, aK, aL, b4, b5, b6, b7 d
	var b8, b9, ca, cb, cc, cd j
	_, _ = bE, bJ
	aM = m.G0
	c = aM - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aN = m.G0
	g = aN - 16
	m.G0 = g
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aG
	if base.F64_lt(base.F64_sub(aF, aE), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(T, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b3 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b3, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aL = aK
g:
	if base.F64_lt(aL, aI) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b4, b5) != 0 {
		x = V
		goto d
	}
	b6 = *D(p.Add(a, v(u(e))+8))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b6, b7) != 0 {
		x = V
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	W = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, u(l0)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aR != W {
		goto h
	}
	aS = *I(p.Add(a, v(u(l1))+64))
	aT = *I(p.Add(a, v(u(l1))+68))
	if u(aS+1) < u(aT) {
		o = W
		goto a
	}
h:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aU != 1 {
		goto i
	}
	Y = 1
	aV = *I(p.Add(a, v(u(l2))+64))
	aW = *I(p.Add(a, v(u(l2))+68))
	if u(aV+Y) < u(aW) {
		o = Y
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aY = *I(p.Add(a, v(u(l2))+12))
	Z = aX + aY*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a0
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ac = c + 376
	k = c + 356
	N = c + 352
	ad = c + 348
	ae = c + 364
	af = c + 360
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ac)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a3 + a4*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
j:
	ah = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ad)))
	if ah == a5 {
		ai = ag
		goto k
	}
	a6 = Fn29994(m, ab, ah, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(N)))
	ai = a7
k:
	*I(p.Add(a, u(k))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	ba = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = ba
	Fn30113(m, c+332, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+352))
	bc = *I(p.Add(a, v(u(c))+348))
	if bb == bc {
		o = z
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+356))
	be = Fn29994(m, 0-ab, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bf = 1
	*B(p.Add(a, v(u(c))+292)) = b(bf)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bg = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bg
	bh = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bh
	bi = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bi
	bj = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bj
	*I(p.Add(a, v(u(c))+264)) = l1
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b8
	al = y + 8
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b9
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bl
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(am)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bo + bp*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	aq = R
n:
	ar = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(an)))
	if ar == bq {
		as = aq
		goto o
	}
	br = Fn29994(m, aa, ar, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(Q)))
	as = bs
o:
	*I(p.Add(a, u(l))) = as
	au = 1
	*B(p.Add(a, v(u(c))+240)) = b(au)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bv = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bv
	Fn30113(m, c+228, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = av
	*I(p.Add(a, v(u(c))+248)) = av + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+248))
	bx = *I(p.Add(a, v(u(c))+244))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+252))
	bz = Fn29994(m, 0-aa, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bA = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bA
	bB = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bB
	bC = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bC
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bD
	*I(p.Add(a, v(u(c))+160)) = l2
	ca = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ca
	cb = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cb
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bE = Fn29995(m, c+32)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+52)) = aw
	*I(p.Add(a, v(u(c))+36)) = aQ
	*I(p.Add(a, v(u(c))+116)) = aw
	*I(p.Add(a, v(u(c))+100)) = aP
	bF = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bF
	cc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cc
	bG = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bG
	cd = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = cd
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, u(q)))
	bM = *I(p.Add(a, v(u(q))+4))
	n = bL + (bH - bI)
s:
	if n == bM {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto u
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay != 2 {
		goto v
	}
u:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 9, 1))) = b(bO)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aL = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a8 + aj
	*I(p.Add(a, u(N))) = P
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a9 + aj
	ag = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bt + at
	*I(p.Add(a, u(Q))) = S
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bu + at
	aq = S
	goto n
e:
	bZ = *I(p.Add(a, v(u(c))+356))
	aC = 24
	*I(p.Add(a, v(u(c))+356)) = bZ + aC
	b0 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+364))
	aD = 1
	*I(p.Add(a, v(u(c))+364)) = b1 + aD
	Fn30113(m, c+332, aD)
	a = m.M
	b2 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b2 + 1
	goto m
r:
	return 0
t:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 9, 1))))
	if bU != 0 {
		goto w
	}
	bV = *I(p.Add(a, v(u(c))+252))
	aA = 24
	*I(p.Add(a, v(u(c))+252)) = bV + aA
	bW = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bW + aA
	bX = *I(p.Add(a, v(u(c))+260))
	aB = 1
	*I(p.Add(a, v(u(c))+260)) = bX + aB
	Fn30113(m, c+228, aB)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bY + 1
	goto q
v:
	switch ax + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch ay + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bQ != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 245 < u((bR+-58)&255) {
		goto b
	}
	bS = 48
	*B(p.Add(a, u(az))) = b(bS)
	goto b
}
func Fn51905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, c, e, aA, aB, aC, aD, aE, l, n, P, Q, R, aF, q, T i
	var U, aG, aH, aI, aJ, aK, aL, V, aM, aN, aO, h, aP, aQ, aR, W i
	var aS, aT, X, aU, aV, r, aW, aX, aY, Y, aZ, a0, Z, a1, a2, aa i
	var a3, ab, a4, ac, a5, a6, s, a7, a8, a9, ad, ba, bb, ae, bc, bd i
	var af, t, w, x, be, bf, bg, bh, bi, bj, ag, bk, bl, bm, ah, bn i
	var bo, bp, bq, br, bs, bt, ai, bu, aj, bv, ak, bw, bx, by, bz, bA i
	var al, bB, bC, d, bD, bE, y, am, bF, z, an, f, ao, A, bG, bH i
	var bI, ap, g, bJ, C, D, bK, bL, E, aq, o, ar, F, as, G, bM i
	var H, K, bN, L, N, bO, bP, at, bQ, bR, au, bS, bT, O, bU, bV i
	var bW, bX, bY, bZ, av, aw, ax, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, ay, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj j
	_, _, _, _, _, _, _, _, _ = be, bg, bi, bl, bn, bq, b0, b3, b8
	az = m.G0
	c = az - 64
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	Fn51909(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, u(e)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto e
	}
	P = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	R = 0
	*I(p.Add(a, u(n))) = R
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = aF - P
	if Q == R {
		goto e
	}
	q = Q
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	a = m.M
	if T != 0 {
		q = T
		goto k
	}
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 140, 4)))
	cf = m.T0[aH].(func(*base.Module, i) j)(m, U)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, u(e)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 1432, 8))) = cf
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	V = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	cg = m.T0[aN].(func(*base.Module, i) j)(m, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = cg
	h = Fn51920(m, aL, c+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	aQ = *I(p.Add(a, u(e)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	W = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+-48)), 0, 4)))
	X = W + aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	r = m.T0[aV].(func(*base.Module, i) i)(m, X)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	aY = *I(p.Add(a, u(r)))
	Y = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+-48)), 0, 4)))
	Z = Y + a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 20, 4)))
	aa = m.T0[a2].(func(*base.Module, i) i)(m, Z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	a4 = *I(p.Add(a, v(u(aa))+4))
	ac = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 76, 4)))
	s = m.T0[a6].(func(*base.Module, i) i)(m, ac)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	ad = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 76, 4)))
	ae = m.T0[bb].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(t)
	*I(p.Add(a, v(u(c))+52)) = t
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	if ab < t {
		goto l
	}
	w = ab
m:
	if af < 0 {
		goto n
	}
	x = af
o:
	be = Fn28750(m, c+40, w+x+44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn28764(m, c+40, 1534354, 7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = Fn28764(m, c+40, 1534395, 10)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if aX < 0 {
		goto p
	}
	ag = r
q:
	Fn26873(m, aR, c+40, ag, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	bl = Fn28764(m, c+40, 1530195, 24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if a9 < 0 {
		goto r
	}
	ah = s
s:
	bn = Fn28764(m, c+40, ah, x)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	bp = *I(p.Add(a, v(u(c))+40))
	bq = Fn23156(m, c+24, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	aj = h + 16
	bv = i(*B(p.Add(a, v(u(c))+56)))
	if bv != 1 {
		goto t
	}
	ak = 0
	*I(p.Add(a, v(u(c))+52)) = ak
	*B(p.Add(a, v(u(c))+56)) = b(ak)
	bw = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bw)
	a = m.M
t:
	bx = *I(p.Add(a, u(e)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if bA < 0 {
		goto u
	}
	al = aj
v:
	bB = Fn51910(m, by, al, c+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto f
	}
	d = Fn9626(m, c+40)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = 0
	am = Fn64572(m, bE, 65536, y, y)
	a = m.M
	if am == y {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 1
w:
	bF = *I(p.Add(a, u(d)))
	z = 0
	an = Fn64572(m, bF, 2, z, z)
	a = m.M
	if an == z {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 13235
x:
	f = 46
y:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 1))))
	if ao == 47 {
		goto g
	}
	if ao == 92 {
		goto g
	}
	f = f + -1
	goto y
b:
	return 0
f:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	cc = *I(p.Add(a, u(ay)))
	cd = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < cd {
		goto z
	}
	ce = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ce)
	a = m.M
z:
	m.G0 = c + 64
	return base.B2i32(cb < cc)
A:
	b8 = Fn9629(m, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	goto f
a:
	b5 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < b6 {
		goto B
	}
	b7 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, b7)
	a = m.M
B:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto b
l:
	w = a4
	goto m
n:
	x = bd
	goto o
c:
	bs = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if bt != 1 {
		goto C
	}
	ai = 0
	*I(p.Add(a, v(u(c))+52)) = ai
	*B(p.Add(a, v(u(c))+56)) = b(ai)
	bu = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bu)
	a = m.M
C:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
p:
	ag = aY
	goto q
r:
	ah = a8
	goto s
u:
	al = bz
	goto v
g:
	A = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&309506080768 == 0 {
		g = A
		goto d
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 1))))
	if bG != 112 {
		g = A
		goto d
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 1))))
	if bH != 108 {
		g = A
		goto d
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	if bI == 95 {
		goto D
	}
	ap = 0
E:
	g = ap
d:
	if g == 0 {
		goto h
	}
	bJ = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, bJ, 512, C, C)
	a = m.M
	if D == C {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = g
	bK = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = bK
h:
	bL = *I(p.Add(a, u(d)))
	E = 0
	aq = Fn64572(m, bL, 128, E, E)
	a = m.M
	if aq == E {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 992
F:
	o = 42
G:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[15]))), 0, 1))))
	if ar == 47 {
		goto i
	}
	if ar == 92 {
		goto i
	}
	F = -1
	as = o + F
	if as != F {
		o = as
		goto G
	}
	G = F
H:
	bM = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, bM, 64, H, H)
	a = m.M
	if K == H {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 41 - G
	*I(p.Add(a, u(K))) = G + 507855
I:
	bN = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, bN, 256, L, L)
	a = m.M
	if N == L {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 10
	*I(p.Add(a, u(N))) = 1466707
J:
	bO = *I(p.Add(a, v(u(h))+16))
	bP = i(*S(p.Add(a, v(u(h))+27)))
	at = *I(p.Add(a, u(l1)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+-48)), 0, 4)))
	au = at + bR
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 20, 4)))
	O = m.T0[bT].(func(*base.Module, i) i)(m, au)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto j
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	bX = 0
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18389932, 4)))
	bZ = i(*S(p.Add(a, base.MemoryEA(m, 0, 18389943, 1))))
	if bP < bX {
		goto K
	}
	av = aj
L:
	*I(p.Add(a, v(u(c))+4)) = av
	*I(p.Add(a, u(c))) = 79223
	if bZ < 0 {
		goto M
	}
	aw = 18389932
N:
	*I(p.Add(a, v(u(c))+12)) = aw
	if bW < 0 {
		goto O
	}
	ax = O
P:
	*I(p.Add(a, v(u(c))+8)) = ax
	b0 = Fn9627(m, d, 13235, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto j
	}
	goto A
D:
	ap = 305676
	goto E
j:
	b2 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = Fn9629(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
i:
	G = o
	goto H
K:
	av = bO
	goto L
M:
	aw = bY
	goto N
O:
	ax = bV
	goto P
}
func Fn52032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, h, br, aq, A, q, R, C, D, bs, ar, x, S, bt, r, T i
	var E, U, as, at, au, av, aw, ax, y, F, c, ay, az, aA, aB, aC i
	var aD, aE, aF, G, s, V, aG, aH, H, W, aI, t, X, z, J, aJ i
	var aK, aL, aM, aN, aO, aP, Y, aQ, aR, aS, aT, aU, aV, Z, j, K i
	var L, aW, aa, aX, ab, ac, ad, w, ae, af, aY, f, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, g, aZ, l, a0, a1, a2, a3, a4, a5, ag i
	var N, a6, a7, a8, ah, ai, bE, bF, O, a9, ba, bb, bc, bd, aj, n i
	var be, bf, ak, P, al, am, bG, bg, Q, d, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, e, bh, bR, o, bi, bj, bk, bl, bm, bn, an, bo i
	var ao, ap, bS, bp, bT, bU i
	bq = m.G0
	h = bq - 16
	m.G0 = h
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	aq = 0 - br
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = aq
	A = 9
	q = base.I32_div_s(l3, A)
	R = -9
	C = q*R + l3
	D = 2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(C<<(uint(D)%32)+i(k[7]))), 0, 4)))
	ar = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(ar, A)
	S = x*R + ar
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(S<<(uint(D)%32)+i(k[7]))), 0, 4)))
	r = bt + x<<(uint(D)%32)
	T = l2 - l3
	E = base.I32_div_s(T, A)
	U = E*R + T
	as = *I(p.Add(a, base.MemoryEA(m, v(u(U<<(uint(D)%32)+i(k[7]))), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	au = *I(p.Add(a, u(l0)))
	av = au + 8
	aw = base.I32_rem_s(av, A)
	ax = av - aw
	if ax < 1 {
		s = ax
		V = at
		goto e
	}
	y = aw ^ -1 + au
	F = at
o:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if c != 0 {
		goto p
	}
	ay = F + 4
	az = 9
	if az < y+az {
		y = y + -9
		F = ay
		goto o
	}
	s = y + 0
	V = ay
e:
	aG = 2
	if s != 0-r {
		H = V
		W = aq
		aI = T
		goto q
	}
	aH = 0
	*I(p.Add(a, v(u(h))+8)) = aH
	H = h + 8
	W = aH
	aI = 1
q:
	t = bs + q<<(uint(aG)%32)
	X = as + E<<(uint(aG)%32)
	z = base.I32_div_s(s, i(9))
	J = z*-9 + s
	if s <= aI {
		goto r
	}
	aJ = 2
	aK = 0
	if aK < J {
		goto s
	}
	aL = aK
t:
	aM = 0
	if aM < U {
		goto u
	}
	aN = aM
v:
	aR = U
	aS = H + (z-E)<<(uint(aJ)%32) + aL + aN
	aT = E
	aU = as
	aV = aJ
w:
	j = l1
	K = aR
	L = aS
	aW = aT
	aa = aU
	aX = aV
x:
	if t < r {
		w = C
		ae = q
		af = t
		aY = 1
		goto y
	}
	if S == 0 {
		goto f
	}
	if t <= r {
		goto f
	}
	if q != x {
		goto z
	}
	ab = C
	ac = q
	ad = r
g:
	w = ab
	ae = ac
	af = ad
	aY = aX
y:
	if K == 0 {
		ag = j
		N = L
		goto A
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	switch K + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	default:
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2+i(k[5]))), 0, 4)))
	bD = base.I32_rem_s(f, bC)
	g = bD
b:
	aZ = 8
	l = g ^ W
	switch aa + -1 {
	case 0:
		a5 = l
		goto h
	case 1:
		a3 = l
		a4 = aZ
		goto i
	case 2:
		a0 = aZ
		a1 = 16
		a2 = l
		goto j
	case 3:
		goto J
	default:
	}
K:
	ag = j + aa
	N = L + 4
A:
	a6 = 2
	a7 = ae << (uint(a6) % 32)
	a8 = aW << (uint(a6) % 32)
	if a7+a8 < 1 {
		n = ag
		be = N
		goto L
	}
	ah = ag
	ai = N
M:
	bE = *I(p.Add(a, v(u(h))+8))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	O = bE ^ bF
	a9 = 24
	ba = 65280
	bb = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = O<<(uint(a9)%32) | O&ba<<(uint(bb)%32) | (i(u(O)>>(uint(bb)%32))&ba | i(u(O)>>(uint(a9)%32)))
	bc = 4
	bd = ah + bc
	aj = ai + bc
	if u(aj) < u(N+a8+a7) {
		ah = bd
		ai = aj
		goto M
	}
	n = bd
	be = aj
L:
	if w == 0 {
		an = n
		goto N
	}
	bf = w << 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bf+i(k[7]))), 0, 4)))
	if ae < q {
		goto O
	}
	P = C
P:
	if P <= w {
		Q = w
		goto k
	}
	al = bf + 11140304
	am = w
Q:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if bG != ak {
		Q = am
		goto k
	}
	bg = am + 1
	if P != bg {
		al = al + 4
		am = bg
		goto Q
	}
	Q = P
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	switch Q + -1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8:
		e = d
		goto a
	default:
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u((9-Q)<<2+i(k[5]))), 0, 4)))
	bQ = base.I32_div_s(d, bP)
	e = bQ
a:
	bh = 8
	bR = *I(p.Add(a, v(u(h))+8))
	o = bR ^ e
	switch ak + -1 {
	case 0:
		bn = o
		goto l
	case 1:
		bl = bh
		bm = o
		goto m
	case 2:
		bi = bh
		bj = 16
		bk = o
		goto n
	case 3:
		goto Z
	default:
	}
aa:
	an = n + ak
N:
	if af <= r {
		goto c
	}
	bo = l1 + t + X
	if u(bo) <= u(an) {
		goto c
	}
	ao = an
	ap = af + -1
ab:
	bS = *I(p.Add(a, v(u(h))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bS)
	if ap <= r {
		goto c
	}
	bp = ao + 1
	if u(bp) < u(bo) {
		ao = bp
		ap = ap + -1
		goto ab
	}
c:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	bU = bT ^ 128
	*B(p.Add(a, u(l1))) = b(bU)
	m.G0 = h + 16
	return aY
p:
	if 99999 < u(c) {
		goto ac
	}
	if 999 < u(c) {
		goto ad
	}
	if u(c) < 10 {
		goto ae
	}
	aA = 2
af:
	if u(c) < 100 {
		goto ag
	}
	aB = 3
ah:
	G = aB
d:
	s = G + y
	V = F
	goto e
ac:
	if 99999999 < u(c) {
		goto ai
	}
	if u(c) < 1000000 {
		goto aj
	}
	aD = 7
ak:
	if u(c) < 10000000 {
		goto al
	}
	aE = 8
am:
	G = aE
	goto d
ad:
	if u(c) < 10000 {
		goto an
	}
	aC = 5
ao:
	G = aC
	goto d
ae:
	aA = 1
	goto af
ag:
	aB = aA
	goto ah
an:
	aC = 4
	goto ao
ai:
	if u(c) < 1000000000 {
		goto ap
	}
	aF = 10
aq:
	G = aF
	goto d
aj:
	aD = 6
	goto ak
al:
	aE = aD
	goto am
ap:
	aF = 9
	goto aq
ar:
	Z = X - aQ
	if Z == 0 {
		goto as
	}
	base.MemoryFill(m, l1, W, Z)
as:
	j = l1 + Z
	K = J
	L = H
	aW = z
	aa = Y
	aX = aO
	goto x
r:
	aO = 0
	aP = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(J<<(uint(aP)%32)+i(k[7]))), 0, 4)))
	aQ = Y + z<<(uint(aP)%32)
	if aQ < X {
		goto ar
	}
	aR = J
	aS = H
	aT = z
	aU = Y
	aV = aO
	goto w
s:
	aL = 4
	goto t
u:
	aN = -4
	goto v
f:
	ab = S
	ac = x
	ad = t
	goto g
z:
	ab = 0
	ac = x + 1
	ad = t
	goto g
I:
	bB = base.I32_rem_u_s(f, i(100000000))
	g = bB
	goto b
H:
	bA = base.I32_rem_u_s(f, i(10000000))
	g = bA
	goto b
G:
	bz = base.I32_rem_u_s(f, i(1000000))
	g = bz
	goto b
F:
	by = base.I32_rem_u_s(f, i(100000))
	g = by
	goto b
E:
	bx = base.I32_rem_u_s(f, i(10000))
	g = bx
	goto b
D:
	bw = base.I32_rem_u_s(f, i(1000))
	g = bw
	goto b
C:
	bv = base.I32_rem_u_s(f, i(100))
	g = bv
	goto b
B:
	bu = base.I32_rem_u_s(f, i(10))
	g = bu
	goto b
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(a5)
	goto K
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))) = b(a3)
	a5 = i(u(l) >> (uint(a4) % 32))
	goto h
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))) = b(a2)
	a3 = i(u(l) >> (uint(a0) % 32))
	a4 = a1
	goto i
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))) = b(l)
	a0 = 16
	a1 = 24
	a2 = i(u(l) >> 8)
	goto j
O:
	P = 9
	goto P
R:
	bO = base.I32_div_u_s(d, i(100000000))
	e = bO
	goto a
S:
	bN = base.I32_div_u_s(d, i(10000000))
	e = bN
	goto a
T:
	bM = base.I32_div_u_s(d, i(1000000))
	e = bM
	goto a
U:
	bL = base.I32_div_u_s(d, i(100000))
	e = bL
	goto a
V:
	bK = base.I32_div_u_s(d, i(10000))
	e = bK
	goto a
W:
	bJ = base.I32_div_u_s(d, i(1000))
	e = bJ
	goto a
X:
	bI = base.I32_div_u_s(d, i(100))
	e = bI
	goto a
Y:
	bH = base.I32_div_u_s(d, i(10))
	e = bH
	goto a
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bn)
	goto aa
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(bm)
	bn = i(u(o) >> (uint(bl) % 32))
	goto l
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(bk)
	bl = bj
	bm = i(u(o) >> (uint(bi) % 32))
	goto m
Z:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))) = b(o)
	bi = 16
	bj = 24
	bk = i(u(o) >> 8)
	goto n
}
func Fn54054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, c, G, h, b, l, H, K, L, N, n, O, P, Q, f, R i
	var S, T, W, X, Y, Z, aa, ab, o, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, q, r, an, ao, ap, d, aq, ar, as, at, au, av i
	var aw, ax, s, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, t, w i
	var aJ, aK, aL, aM, g, aN, aO, aP, aQ, aR, aS, aT, x, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, y, z, a4, a5, a6, A, a7, C, a8 i
	var a9, e, D, ba, bb, bc, bd, E, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn j
	_, _, _, _, _, _, _, _, _, _, _ = O, ag, aj, an, aC, aF, aJ, aY, a4, a5, be
	F = m.G0
	c = F - 32
	m.G0 = c
	if l2 != 0 {
		goto k
	}
	bj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(336), 8)))))
	if v(bj) < 2 {
		goto k
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	h = G
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 348, 4)))
	if b == 0 {
		goto l
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	switch i(u(l)>>22) & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto d
	case 3:
		h = b
		goto c
	}
	if l&16777216 == 0 {
		h = b
		goto c
	}
	H = i(*B(p.Add(a, v(u(b))+33)))
	if H&8 == 0 {
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 320, 4)))
	if K != 0 {
		goto q
	}
	Fn58989(m, 113316, 512398, 364)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = c + 32
	return
k:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8))) = bn
	a8 = *I(p.Add(a, v(u(l1))+100))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 348, 4)))
	e = a9
m:
	if e == 0 {
		goto r
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	ba = i(*B(p.Add(a, v(u(e))+47)))
	if ba&1 == 0 {
		e = D
		goto m
	}
	bb = i(*B(p.Add(a, v(u(e))+33)))
	if bb&8 == 0 {
		goto e
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 320, 4)))
	if bc != 0 {
		goto s
	}
	Fn58989(m, 113316, 512398, 439)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 315
	*I(p.Add(a, v(u(c))+24)) = 512398
	bm = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = bm
	g = b + 472
	Fn58611(m, g, 0, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	aO = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+44)) = aO | 12582912
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(472), 4)))))
	if aP != 0 {
		goto t
	}
	aQ = 0
	base.AtomicStore32_8(m, b, i(477), aQ)
t:
	aR = 0
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if aS == aR {
		goto u
	}
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if aT != -268435456 {
		goto v
	}
u:
	x = 536870912
	aU = 0
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(x)))
	if aU < aV+x {
		goto w
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = *I(p.Add(a, v(u(b))+20))
	if l1 == aK {
		goto n
	}
	Fn58989(m, 414932, 512398, 407)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 399
	*I(p.Add(a, v(u(c))+24)) = 512398
	bl = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = bl
	d = b + 472
	Fn58611(m, d, 0, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+44)) = ar&-12582913 | 8388608
	Fn58161(m, b+356)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if at != 0 {
		goto x
	}
	au = 0
	base.AtomicStore32_8(m, b, i(477), au)
x:
	av = 0
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aw == av {
		goto y
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ax != -268435456 {
		goto z
	}
y:
	s = 536870912
	ay = 0
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(s)))
	if ay < az+s {
		goto A
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 382
	*I(p.Add(a, v(u(c))+24)) = 512398
	bk = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bk
	f = b + 472
	Fn58611(m, f, 0, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+32)) = S | 1024
	T = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+44)) = T&-12582913 | 8388608
	W = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, v(u(l1))+60)) = W | 4194304
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(472), 4)))))
	if X != 0 {
		goto B
	}
	Y = 0
	base.AtomicStore32_8(m, b, i(477), Y)
B:
	Z = 0
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if aa == Z {
		goto C
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if ab != -268435456 {
		goto D
	}
C:
	o = 536870912
	ac = 0
	ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(o)))
	if ac < ad+o {
		goto E
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4)))
	n = 0
	O = Fn54727(m, l1, b, l0, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn53922(m, l1, b, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = N
	goto c
i:
	ao = *I(p.Add(a, v(u(b))+20))
	if l1 == ao {
		goto n
	}
	Fn58989(m, 414932, 512398, 392)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
D:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if al == -536870912 {
		r = 536870912
		goto F
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if am == -805306368 {
		goto G
	}
	q = 1
H:
	r = q
F:
	an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(r)))
	goto i
E:
	af = base.AtomicLoad32_8u(m, b, i(476))
	if af != 1 {
		goto i
	}
	ag = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = ak + 1
	goto i
G:
	q = 536870912
	goto H
z:
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aH == -536870912 {
		w = 536870912
		goto I
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aI == -805306368 {
		goto J
	}
	t = 1
K:
	w = t
I:
	aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(w)))
	goto d
A:
	aB = base.AtomicLoad32_8u(m, b, i(476))
	if aB != 1 {
		goto d
	}
	aC = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = aG + 1
	goto d
J:
	t = 536870912
	goto K
h:
	return
j:
	A = *I(p.Add(a, v(u(b))+20))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	*I(p.Add(a, v(u(A))+60)) = a7 | 4194304
	C = *I(p.Add(a, v(u(b))+32))
	if C&8192 == 0 {
		h = b
		goto c
	}
	*I(p.Add(a, v(u(b))+32)) = C | 1024
	h = b
	goto c
L:
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = a6 + 1
	goto j
v:
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if a2 == -536870912 {
		z = 536870912
		goto M
	}
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if a3 == -805306368 {
		goto N
	}
	y = 1
O:
	z = y
M:
	a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(z)))
	goto j
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = base.AtomicLoad32_8u(m, b, i(476))
	if aX != 1 {
		goto j
	}
	aY = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(476), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	Fn57688(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto g
	}
	goto L
N:
	y = 536870912
	goto O
r:
	bi = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, v(u(l1))+60)) = bi & -4194305
	goto l
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn53922(m, l1, e, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	e = D
	goto m
s:
	E = 0
	be = Fn54727(m, l1, e, l0, E, E)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	goto e
	goto e
}
func Fn54118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, c, aG, C, aH, D, aI, E, X, f, g, Y, aJ, r, Z, aa i
	var s, aK, t, ab, ac, w, aL, x, ad, ae, af, y, aM, ag, h, d i
	var e, aN, F, L, aO, ah, ai, aj, N, O, G, n, o, H, ak, aP i
	var al, q, aQ, am, an, ao, P, aR, Q, aS, R, ap, aT, aU, aV, aW i
	var aq, aX, aY, T, ar, aZ, a0, a1, a2, as, a3, a4, a5, at, au, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl i
	var l, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, U, bD, av, V, bE, bF, bG, aw, W, bH, bI, bJ, bK, bL i
	var z, A, bM, bN, bO, K, ax, ay, az, bP, bQ, bR, bS, aA, bT, aB i
	var bU, bV, bW, bX, aC, bY, aD, bZ, b0, b1, b2, aE, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, cc, cd j
	_, _, _ = aH, bh, bn
	aF = m.G0
	c = aF - 64
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	aH = base.B2i32(C < 0)
	if C < 0 {
		goto o
	}
	D = C
p:
	if D < 1 {
		goto e
	}
	aI = *I(p.Add(a, u(l0)))
	if C < 0 {
		goto q
	}
	E = l0
r:
	X = E + D
	f = D
	g = E
s:
	Y = 0
	if g&3 == Y {
		goto h
	}
	if f == 0 {
		goto h
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aJ != 47 {
		goto t
	}
	n = g
	o = f
c:
	H = n
	ak = o
u:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aP != 47 {
		goto v
	}
	q = H
w:
	if q == 0 {
		goto e
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aQ == 47 {
		goto x
	}
	am = 1
	an = q + am
	ao = X - an
	if am <= ao {
		f = ao
		g = an
		goto s
	}
e:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < aR {
		goto y
	}
	Q = 0
	aS = *I(p.Add(a, u(l2)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(Q)
	*I(p.Add(a, v(u(l2))+4)) = Q
	T = Q
i:
	ar = Fn7955(m, c+48, l0, T, -1, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < a0 {
		goto z
	}
	a1 = *I(p.Add(a, u(l3)))
	a2 = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
z:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(l3))) = b6
	as = 8
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+as)), 0, 4))) = a3
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, u(l4)))
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(at)
	*I(p.Add(a, v(u(l4))+4)) = at
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = -1
	a6 = Fn54129(m, l3, 0, c+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = i(*S(p.Add(a, v(u(l3))+11)))
	if a8 < 0 {
		goto C
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = a9
	b7 = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = b7
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = -1
	bd = Fn54129(m, l3, 0, c+44)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	if bd == 0 {
		goto j
	}
	bf = *I(p.Add(a, v(u(c))+44))
	k = Fn7955(m, c+32, c+48, bf+3, -1, c+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	bh = Fn9696(m, c+48, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+28)) = -1
	bj = Fn54129(m, k, 1, c+28)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	if bj == 0 {
		goto k
	}
	bl = *I(p.Add(a, v(u(c))+28))
	l = Fn7955(m, c+16, c+48, bl+4, -1, c+63)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = Fn9696(m, c+48, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto E
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bx {
		goto k
	}
	by = *I(p.Add(a, u(l)))
	bz = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
k:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bA {
		goto j
	}
	bB = *I(p.Add(a, u(k)))
	bC = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
j:
	U = 0
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if av < U {
		goto F
	}
	V = av
G:
	if 4 <= u(V) {
		goto H
	}
	z = U
	A = -1
l:
	bM = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < bM {
		goto I
	}
	bN = *I(p.Add(a, v(u(c))+48))
	bO = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
I:
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(z)
	if a6 == 0 {
		goto J
	}
	K = *I(p.Add(a, v(u(c))+12))
	if u(K) < u(A) {
		goto K
	}
	ax = -1
L:
	if z != 0 {
		goto M
	}
	ay = -1
N:
	az = Fn7955(m, c+48, l3, K, ay, c+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = i(*S(p.Add(a, v(u(l4))+11)))
	if -1 < bQ {
		goto O
	}
	bR = *I(p.Add(a, u(l4)))
	bS = *I(p.Add(a, v(u(l4))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
O:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(l4))) = cb
	aA = 8
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(az+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+aA)), 0, 4))) = bT
	aB = Fn7955(m, c+48, l3, 0, K, c+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = i(*S(p.Add(a, v(u(l3))+11)))
	if -1 < bV {
		goto P
	}
	bW = *I(p.Add(a, u(l3)))
	bX = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
P:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, u(l3))) = cc
	aC = 8
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+aC)), 0, 4))) = bY
m:
	if l1 == 0 {
		goto Q
	}
	Fn54134(m, l3, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
Q:
	m.G0 = c + 64
	return
R:
	ap = Fn7955(m, c+48, l0, 0, P, c+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < aU {
		goto S
	}
	aV = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
S:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(l2))) = b5
	aq = 8
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aq)), 0, 4))) = aX
	if l1 == 0 {
		goto T
	}
	Fn54134(m, l2, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
T:
	T = P + 1
	goto i
o:
	D = aG
	goto p
q:
	E = aI
	goto r
x:
	if q == X {
		goto e
	}
	P = q - E
	if P != -1 {
		goto R
	}
	goto e
g:
	q = 0
	goto w
b:
	if h == 0 {
		goto g
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aN == 47 {
		O = d
		G = e
		goto n
	}
	if u(e) < 4 {
		O = d
		G = e
		goto n
	}
	F = d
	L = e
U:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ah = aO ^ 791621423
	ai = -2139062144
	if (16843008-ah|ah)&ai != ai {
		n = F
		o = L
		goto c
	}
	aj = F + 4
	N = L + -4
	if 3 < u(N) {
		F = aj
		L = N
		goto U
	}
	O = aj
	G = N
n:
	if G == 0 {
		goto g
	}
	n = O
	o = G
	goto c
h:
	h = base.B2i32(f != Y)
	d = g
	e = f
	goto b
t:
	r = f + -1
	Z = 0
	aa = base.B2i32(r != Z)
	s = g + 1
	if s&3 == Z {
		h = aa
		d = s
		e = r
		goto b
	}
	if r == 0 {
		h = aa
		d = s
		e = r
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aK == 47 {
		n = s
		o = r
		goto c
	}
	t = f + -2
	ab = 0
	ac = base.B2i32(t != ab)
	w = g + 2
	if w&3 == ab {
		h = ac
		d = w
		e = t
		goto b
	}
	if t == 0 {
		h = ac
		d = w
		e = t
		goto b
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aL == 47 {
		n = w
		o = t
		goto c
	}
	x = f + -3
	ad = 0
	ae = base.B2i32(x != ad)
	af = 3
	y = g + af
	if y&af == ad {
		h = ae
		d = y
		e = x
		goto b
	}
	if x == 0 {
		h = ae
		d = y
		e = x
		goto b
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aM == 47 {
		n = y
		o = x
		goto c
	}
	ag = f + -4
	h = base.B2i32(ag != 0)
	d = g + 4
	e = ag
	goto b
v:
	al = ak + -1
	if al != 0 {
		H = H + 1
		ak = al
		goto u
	}
	goto g
y:
	R = 0
	*B(p.Add(a, v(u(l2))+11)) = b(R)
	*B(p.Add(a, u(l2))) = b(R)
	T = R
	goto i
a:
	return
A:
	au = 0
	*B(p.Add(a, v(u(l4))+11)) = b(au)
	*B(p.Add(a, u(l4))) = b(au)
	goto B
C:
	ba = *I(p.Add(a, u(l3)))
	bb = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, c+48, ba, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto D
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	z = 1
	A = W + -4
	goto l
d:
	bI = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bJ {
		goto X
	}
	bK = *I(p.Add(a, v(u(c))+48))
	bL = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
f:
	bt = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bu {
		goto Y
	}
	bv = *I(p.Add(a, u(k)))
	bw = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto d
E:
	bp = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bq {
		goto Z
	}
	br = *I(p.Add(a, u(l)))
	bs = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto f
H:
	bE = Fn7963(m, c+48, V+-4, 4, 11153819)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	if bE != 0 {
		z = U
		A = -1
		goto l
	}
	bG = *I(p.Add(a, v(u(l3))+4))
	aw = i(*S(p.Add(a, v(u(l3))+11)))
	if aw < 0 {
		goto aa
	}
	W = aw
ab:
	if 3 < u(W) {
		goto W
	}
	Fn58989(m, 861469, 517148, 7453)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	goto V
F:
	V = bD
	goto G
aa:
	W = bG
	goto ab
J:
	if z == 0 {
		goto m
	}
	aD = Fn7955(m, c+48, l3, 0, A, c+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = i(*S(p.Add(a, v(u(l3))+11)))
	if -1 < b0 {
		goto ac
	}
	b1 = *I(p.Add(a, u(l3)))
	b2 = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
ac:
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(l3))) = cd
	aE = 8
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aD+aE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+aE)), 0, 4))) = b3
	goto m
K:
	ax = A - K
	goto L
M:
	ay = ax
	goto N
}
func Fn54188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, ah, ai, aj, ak, E, al, n, r, F, am j
	var an, c, ao, e, f, ap, G, aq, d, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH, K, aI, s, L, N i
	var aJ, t, O, aK, o, aL, q, aM, w, P, aN, Q, aO, aP, aQ, aR i
	var x, R, aS, T, aT, aU, aV, aW, U, V, aX, aY, aZ, W, a0, a1 i
	var X, g, a2, a3, a4, Y, h, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, Z, bh, bi, aa, bj, ab, bk, bl, bm, bn, bo, ac, bp i
	var bq, br, ad, bs, bt, bu, bv, bw, bx, by, bz, ae, y, bA, bB, bC i
	var bD, bE, bF, bG, bH, z, bI, bJ, bK, bL, bM, af, bN, bO, A, bP i
	var bQ, bR, C, bS, bT, bU, bV, bW, bX, ag, bY, bZ i
	_, _, _, _ = aQ, aV, bW, bY
	l = 0
	an = m.G0
	c = an - 768
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	ao = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+88)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	*I(p.Add(a, v(u(c))+40)) = f
	base.MemoryFill(m, c+44, i(0), i(40))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(f))+184)) = c + 40
	if l2 != 0 {
		goto i
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = G
	D = 0
	*J(p.Add(a, v(u(c))+24)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = G
	*J(p.Add(a, v(u(c))+8)) = D
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = Fn9646(m, c+432, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn54115(m, d, c+24, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto j
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aF {
		goto k
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
k:
	K = 0
	aI = *I(p.Add(a, v(u(c))+28))
	s = i(*S(p.Add(a, v(u(c))+35)))
	if s < K {
		goto l
	}
	L = s
m:
	if L == 0 {
		ae = K
		goto d
	}
	N = 0
	aJ = *I(p.Add(a, v(u(c))+12))
	t = i(*S(p.Add(a, v(u(c))+19)))
	if t < N {
		goto n
	}
	O = t
o:
	if O == 0 {
		ae = N
		goto d
	}
	aK = *I(p.Add(a, v(u(c))+8))
	if t < 0 {
		goto p
	}
	o = c + 8
q:
	aL = *I(p.Add(a, v(u(c))+24))
	if s < 0 {
		goto r
	}
	q = c + 24
s:
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if 1 < u(aM+-1) {
		U = q
		V = o
		goto t
	}
	w = Fn9478(m, o)
	a = m.M
	if w == 0 {
		goto u
	}
	base.MemoryCopy(m, c+432, o, w)
u:
	P = c + 432
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+w)), 0, 1))) = b(aN)
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 48, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, Q, P)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = Fn9478(m, q)
	a = m.M
	if x == 0 {
		goto v
	}
	base.MemoryCopy(m, c+96, q, x)
v:
	R = c + 96
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+x)), 0, 1))) = b(aS)
	T = *I(p.Add(a, k[17]))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 48, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, T, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = c + 96
	V = c + 432
t:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	aY = Fn46533(m, e, 4, U, V, 0, aX, 2, c+88)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto w
	}
	y = 0
	r = l
e:
	bA = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bA {
		goto x
	}
	bB = *I(p.Add(a, v(u(c))+8))
	bC = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
x:
	bD = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bD {
		goto y
	}
	bE = *I(p.Add(a, v(u(c))+24))
	bF = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
y:
	if y == 0 {
		goto f
	}
	F = r
z:
	bG = Fn46977(m, f, F, c+92)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+92))
	if bG|base.B2i32(z == 0) != 0 {
		goto f
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 108, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, z)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	A = m.T0[bO].(func(*base.Module, i) i)(m, af+4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if bR < 0 {
		goto A
	}
	C = A
B:
	bS = Fn9478(m, C)
	a = m.M
	bT = Fn59051(m, l0, C, bS+1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	ag = bT
C:
	bY = Fn46843(m, c+40)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto g
	}
	m.G0 = c + 768
	return ag
f:
	ag = 0
	goto C
b:
	bV = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = Fn46843(m, c+40)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto g
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
g:
	return 0
d:
	y = ae
	r = l
	goto e
c:
	y = Z ^ 1
	r = n
	goto e
a:
	bt = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bu {
		goto D
	}
	bv = *I(p.Add(a, v(u(c))+8))
	bw = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
D:
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bx {
		goto E
	}
	by = *I(p.Add(a, v(u(c))+24))
	bz = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, by, bz&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
i:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 304, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 100, 4)))
	ai = m.T0[aD].(func(*base.Module, i) j)(m, H+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	F = ai
	goto z
j:
	at = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < au {
		goto F
	}
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
l:
	L = aI
	goto m
n:
	O = aJ
	goto o
p:
	o = aK
	goto q
r:
	q = aL
	goto s
w:
	W = 0
	*I(p.Add(a, v(u(c))+4)) = W
	a0 = *I(p.Add(a, v(u(c))+24))
	a1 = i(*S(p.Add(a, v(u(c))+35)))
	if a1 < W {
		goto G
	}
	X = c + 24
H:
	g = Fn11138(m, c+432, X)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+8))
	a4 = i(*S(p.Add(a, v(u(c))+19)))
	if a4 < 0 {
		goto I
	}
	Y = c + 8
J:
	h = Fn11138(m, c+96, Y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto h
	}
	a6 = Fn46957(m, f, g, h, c+4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto K
	}
	be = *I(p.Add(a, v(u(c))+4))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bf {
		goto L
	}
	bg = *I(p.Add(a, u(h)))
	Fn9058(m, bg)
	a = m.M
L:
	Z = a6 | base.B2i32(be == 0)
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bh {
		goto M
	}
	bi = *I(p.Add(a, u(g)))
	Fn9058(m, bi)
	a = m.M
M:
	if Z == 0 {
		goto N
	}
	aa = *I(p.Add(a, v(u(c))+88))
	if aa != 0 {
		goto O
	}
	n = l
	goto c
G:
	X = a0
	goto H
h:
	bb = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bc {
		goto P
	}
	bd = *I(p.Add(a, u(g)))
	Fn9058(m, bd)
	a = m.M
P:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
I:
	Y = a3
	goto J
K:
	a8 = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a9 {
		goto Q
	}
	ba = *I(p.Add(a, u(h)))
	Fn9058(m, ba)
	a = m.M
Q:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto h
N:
	ab = *I(p.Add(a, v(u(c))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 304, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 100, 4)))
	E = m.T0[bq].(func(*base.Module, i) j)(m, ac+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+88))
	if ad == 0 {
		n = E
		goto c
	}
	Fn15025(m, e+776, 2, ad)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = E
	goto c
O:
	Fn15025(m, e+776, 2, aa)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = l
	goto c
A:
	C = bQ
	goto B
}
func Fn54190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, ah, ai, aj, ak, E, al, n, r, F, am j
	var an, c, ao, e, f, ap, G, aq, d, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH, K, aI, s, L, N i
	var aJ, t, O, aK, o, aL, q, aM, w, P, aN, Q, aO, aP, aQ, aR i
	var x, R, aS, T, aT, aU, aV, aW, U, V, aX, aY, aZ, W, a0, a1 i
	var X, g, a2, a3, a4, Y, h, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, Z, bh, bi, aa, bj, ab, bk, bl, bm, bn, bo, ac, bp i
	var bq, br, ad, bs, bt, bu, bv, bw, bx, by, bz, ae, y, bA, bB, bC i
	var bD, bE, bF, bG, bH, z, bI, bJ, bK, bL, bM, af, bN, bO, A, bP i
	var bQ, bR, C, bS, bT, bU, bV, bW, bX, ag, bY, bZ i
	_, _, _, _ = aQ, aV, bW, bY
	l = 0
	an = m.G0
	c = an - 768
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	ao = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+88)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	*I(p.Add(a, v(u(c))+40)) = f
	base.MemoryFill(m, c+44, i(0), i(40))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(f))+184)) = c + 40
	if l2 != 0 {
		goto i
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = G
	D = 0
	*J(p.Add(a, v(u(c))+24)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = G
	*J(p.Add(a, v(u(c))+8)) = D
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = Fn9646(m, c+432, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn54115(m, d, c+24, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto j
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aF {
		goto k
	}
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
k:
	K = 0
	aI = *I(p.Add(a, v(u(c))+28))
	s = i(*S(p.Add(a, v(u(c))+35)))
	if s < K {
		goto l
	}
	L = s
m:
	if L == 0 {
		ae = K
		goto d
	}
	N = 0
	aJ = *I(p.Add(a, v(u(c))+12))
	t = i(*S(p.Add(a, v(u(c))+19)))
	if t < N {
		goto n
	}
	O = t
o:
	if O == 0 {
		ae = N
		goto d
	}
	aK = *I(p.Add(a, v(u(c))+8))
	if t < 0 {
		goto p
	}
	o = c + 8
q:
	aL = *I(p.Add(a, v(u(c))+24))
	if s < 0 {
		goto r
	}
	q = c + 24
s:
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if 1 < u(aM+-1) {
		U = q
		V = o
		goto t
	}
	w = Fn9478(m, o)
	a = m.M
	if w == 0 {
		goto u
	}
	base.MemoryCopy(m, c+432, o, w)
u:
	P = c + 432
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+w)), 0, 1))) = b(aN)
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 48, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, Q, P)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = Fn9478(m, q)
	a = m.M
	if x == 0 {
		goto v
	}
	base.MemoryCopy(m, c+96, q, x)
v:
	R = c + 96
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+x)), 0, 1))) = b(aS)
	T = *I(p.Add(a, k[17]))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 48, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, T, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = c + 96
	V = c + 432
t:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	aY = Fn46533(m, e, 4, U, V, 0, aX, 2, c+88)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto w
	}
	y = 0
	r = l
e:
	bA = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bA {
		goto x
	}
	bB = *I(p.Add(a, v(u(c))+8))
	bC = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
x:
	bD = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bD {
		goto y
	}
	bE = *I(p.Add(a, v(u(c))+24))
	bF = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
y:
	if y == 0 {
		goto f
	}
	F = r
z:
	bG = Fn46977(m, f, F, c+92)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+92))
	if bG|base.B2i32(z == 0) != 0 {
		goto f
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 108, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, z)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	A = m.T0[bO].(func(*base.Module, i) i)(m, af+4)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if bR < 0 {
		goto A
	}
	C = A
B:
	bS = Fn9478(m, C)
	a = m.M
	bT = Fn59051(m, l0, C, bS+1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	ag = bT
C:
	bY = Fn46843(m, c+40)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto g
	}
	m.G0 = c + 768
	return ag
f:
	ag = 0
	goto C
b:
	bV = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = Fn46843(m, c+40)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto g
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
g:
	return 0
d:
	y = ae
	r = l
	goto e
c:
	y = Z ^ 1
	r = n
	goto e
a:
	bt = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bu {
		goto D
	}
	bv = *I(p.Add(a, v(u(c))+8))
	bw = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
D:
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bx {
		goto E
	}
	by = *I(p.Add(a, v(u(c))+24))
	bz = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, by, bz&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
i:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 144, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 60, 4)))
	ai = m.T0[aD].(func(*base.Module, i) j)(m, H+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	F = ai
	goto z
j:
	at = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < au {
		goto F
	}
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
l:
	L = aI
	goto m
n:
	O = aJ
	goto o
p:
	o = aK
	goto q
r:
	q = aL
	goto s
w:
	W = 0
	*I(p.Add(a, v(u(c))+4)) = W
	a0 = *I(p.Add(a, v(u(c))+24))
	a1 = i(*S(p.Add(a, v(u(c))+35)))
	if a1 < W {
		goto G
	}
	X = c + 24
H:
	g = Fn11138(m, c+432, X)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+8))
	a4 = i(*S(p.Add(a, v(u(c))+19)))
	if a4 < 0 {
		goto I
	}
	Y = c + 8
J:
	h = Fn11138(m, c+96, Y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto h
	}
	a6 = Fn46957(m, f, g, h, c+4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto K
	}
	be = *I(p.Add(a, v(u(c))+4))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bf {
		goto L
	}
	bg = *I(p.Add(a, u(h)))
	Fn9058(m, bg)
	a = m.M
L:
	Z = a6 | base.B2i32(be == 0)
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bh {
		goto M
	}
	bi = *I(p.Add(a, u(g)))
	Fn9058(m, bi)
	a = m.M
M:
	if Z == 0 {
		goto N
	}
	aa = *I(p.Add(a, v(u(c))+88))
	if aa != 0 {
		goto O
	}
	n = l
	goto c
G:
	X = a0
	goto H
h:
	bb = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bc {
		goto P
	}
	bd = *I(p.Add(a, u(g)))
	Fn9058(m, bd)
	a = m.M
P:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
I:
	Y = a3
	goto J
K:
	a8 = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a9 {
		goto Q
	}
	ba = *I(p.Add(a, u(h)))
	Fn9058(m, ba)
	a = m.M
Q:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto h
N:
	ab = *I(p.Add(a, v(u(c))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 304, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 100, 4)))
	E = m.T0[bq].(func(*base.Module, i) j)(m, ac+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+88))
	if ad == 0 {
		n = E
		goto c
	}
	Fn15025(m, e+776, 2, ad)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = E
	goto c
O:
	Fn15025(m, e+776, 2, aa)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = l
	goto c
A:
	C = bQ
	goto B
}
func Fn56387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, aW, V, l, aX, W, F, aY, aZ, a0, a1, a2, o, a3, w, G i
	var X, q, a4, Y, a5, f, a6, Z, a7, a8, a9, s, aa, ba, bb, ab i
	var bc, bd, be, ac, ad, K, ae, bf, bg, c, bh, bi, L, bj, bk, bl i
	var bm, af, N, bn, bo, bp, bq, br, t, x, ag, ah, ai, bs, r, aj i
	var bt, bu, ak, y, z, A, C, D, al, O, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, am, d, bE, bF, bG, bH, bI, bJ, bK, an, P, ao, ap i
	var bL, bM, aq, ar, bN, bO, bP, bQ, bR, bS, bT, bU, e, E, bV, bW i
	var bX, bY, bZ, as, at, au, av, b0, b1, b2, b3, aw, b4, b5, ax, b6 i
	var Q, ay, az, b7, b8, aA, b9, aB, ca, cb, aC, aD, cc, cd, ce, cf i
	var aE, aF i
	var aG, cg, aH, ch, ci, cj, ck, R, cl, cm, cn, co, cp, cq, cr, cs j
	var ct, n, aI, aJ, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU j
	var aV j
	_, _, _, _ = bc, bf, bI, bK
	T = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = l2
	aW = *I(p.Add(a, u(l0)))
	if aW != 0 {
		goto k
	}
	V = 0
	l = Fn59055(m, V, 1024, V)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	W = l + 16
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aG
	F = l + 24
	aY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aY
	*I(p.Add(a, u(W))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = l
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	a0 = aZ + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), u(a0))
l:
	*I(p.Add(a, u(l0))) = l
m:
	s = *I(p.Add(a, v(u(l0))+92))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	cg = j(*U(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4))))
	ba = *I(p.Add(a, v(u(aa))+20))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 48, 4)))
	ab = i(u(bb)>>1) & 15
	if ab != 0 {
		goto n
	}
	aH = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	K = base.I32_wrap_i64(j(v(aH) >> 32))
	ae = base.I32_wrap_i64(aH)
o:
	bf = 0
	bg = *I(p.Add(a, k[18]))
	ch = j(*U(p.Add(a, k[19])))
	ci = base.I64_rem_u_s(cg*1048577+base.I64_extend_i32_u(i(u(l1)>>6))^1653893711, ch)
	c = Fn53701(m, bg+base.I32_wrap_i64(ci)*9120)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *I(p.Add(a, v(u(s))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 24, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if bj == 0 {
		goto f
	}
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if bk == 9 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+80))
	Fn53503(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
f:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = af
	*I(p.Add(a, v(u(c))+80)) = af
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(l1)<<32 | base.I64_extend_i32_u(L)
	if L == -1 {
		goto g
	}
	N = Fn53374(m, L)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = N
	if N == 0 {
		goto g
	}
	Fn53504(m, N)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	bp = *I(p.Add(a, v(u(c))+80))
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bp, i(24), 4)))))
	*I(p.Add(a, v(u(c))+88)) = bq
g:
	*H(p.Add(a, v(u(c))+12)) = h(K)
	*I(p.Add(a, v(u(c))+8)) = ae
	br = i(u(K) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(br)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	x = *I(p.Add(a, v(u(c))+4))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = x<<(uint(ag)%32) | x&ah<<(uint(ai)%32) | (i(u(x)>>(uint(ai)%32))&ah | i(u(x)>>(uint(ag)%32)))
	bs = *I(p.Add(a, v(u(c))+64))
	r = *I(p.Add(a, v(u(c))+184))
	aj = *I(p.Add(a, u(c)))
	if u(aj+51200015) < 399999 {
		goto d
	}
	bt = *I(p.Add(a, k[20]))
	if aj == bt {
		goto d
	}
	bu = 0
	ak = *I(p.Add(a, k[21]))
	if ak == bu {
		goto d
	}
	base.MemoryFill(m, r, i(0), ak)
d:
	y = *I(p.Add(a, v(u(c))+4))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	D = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 34, 4))) = D<<(uint(z)%32) | D&A<<(uint(C)%32) | (i(u(D)>>(uint(C)%32))&A | i(u(D)>>(uint(z)%32)))
	if bs == 0 {
		goto p
	}
	al = i(*B(p.Add(a, v(u(c))+73)))
	if al != 0 {
		goto q
	}
	O = 0
r:
	if O == 0 {
		goto s
	}
	bv = *I(p.Add(a, v(u(c))+64))
	base.MemoryFill(m, bv, i(0), O)
s:
	bw = *I(p.Add(a, v(u(c))+64))
	bx = *I(p.Add(a, v(u(r))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4))) = bx
	by = *I(p.Add(a, v(u(c))+64))
	bz = *I(p.Add(a, v(u(r))+34))
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 34, 4))) = bz
	bA = *I(p.Add(a, v(u(c))+64))
	cj = *J(p.Add(a, v(u(r))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 16, 8))) = cj
p:
	bB = *I(p.Add(a, v(u(s))+24))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 20, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 48, 4)))
	am = 0
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8)))
	*J(p.Add(a, v(u(c))+232)) = ck + 1
	d = *I(p.Add(a, v(u(c))+184))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+46)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 38, 8))) = R
	bE = 4570949
	*H(p.Add(a, v(u(d))+24)) = h(bE)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+54)), 0, 8))) = R
	*H(p.Add(a, base.MemoryEA(m, v(u(d+62)), 0, 2))) = h(am)
	bF = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 51, 1))) = b(bF)
	bG = 2
	*B(p.Add(a, v(u(d))+39)) = b(bG)
	if bD&1 == am {
		goto t
	}
	bH = 128
	*B(p.Add(a, v(u(d))+42)) = b(bH)
	bI = 0
	cl = *J(p.Add(a, k[22]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 94, 8))) = cl
	cm = *J(p.Add(a, k[23]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+102)), 0, 8))) = cm
	cn = *J(p.Add(a, k[24]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+110)), 0, 8))) = cn
	bJ = i(*H(p.Add(a, k[25])))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+118)), 0, 2))) = h(bJ)
	an = 99
	P = 120
	ao = 112
	ap = -128
u:
	*B(p.Add(a, v(u(d))+41)) = b(P)
	bL = 2
	*B(p.Add(a, v(u(d))+43)) = b(bL)
	bM = 0
	aq = *I(p.Add(a, k[21]))
	ar = aq + ap
	if ar == bM {
		goto v
	}
	base.MemoryFill(m, d+P, i(0), ar)
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(d+aq+-11)), 0, 1))) = b(ao)
	bN = *I(p.Add(a, k[21]))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+bN+-9)), 0, 1))) = b(an)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn57541(m, t+64, bO, 2, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	Fn57541(m, t+12, -1, 4, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	Fn57541(m, t+8, -1, 4, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, v(u(s))+24))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8)))
	Fn57542(m, t+66, cs, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+184))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57541(m, e+12, -1, 4, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn57541(m, e+8, -1, 4, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, v(u(l0))+4))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8)))
	Fn57542(m, e+66, ct, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	as = 24
	at = 65280
	au = 8
	av = *I(p.Add(a, v(u(l0))+4))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	if b0&576 == 64 {
		goto c
	}
	b1 = *I(p.Add(a, v(u(av))+20))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 49, 1))))
	if b2&1 != 0 {
		goto c
	}
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 2))))
	if b3 != 0 {
		goto c
	}
	aw = *I(p.Add(a, v(u(c))+184))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 56, 8)))
	aI = 56
	aJ = 65280
	aK = 40
	aL = 16711680
	aM = 24
	aN = 4278190080
	aO = 8
	g = *J(p.Add(a, v(u(l0))+16))
	if v(g) <= v(n<<(uint(aI)%64)|n&aJ<<(uint(aK)%64)|(n&aL<<(uint(aM)%64)|n&aN<<(uint(aO)%64))|(j(v(n)>>(uint(aO)%64))&aN|j(v(n)>>(uint(aM)%64))&aL|(j(v(n)>>(uint(aK)%64))&aJ|j(v(n)>>(uint(aI)%64))))) {
		goto c
	}
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	*J(p.Add(a, v(u(aw))+56)) = g<<(uint(aP)%64) | g&aQ<<(uint(aR)%64) | (g&aS<<(uint(aT)%64) | g&aU<<(uint(aV)%64)) | (j(v(g)>>(uint(aV)%64))&aU | j(v(g)>>(uint(aT)%64))&aS | (j(v(g)>>(uint(aR)%64))&aQ | j(v(g)>>(uint(aP)%64))))
c:
	*I(p.Add(a, v(u(l0))+36)) = E<<(uint(as)%32) | E&at<<(uint(au)%32) | (i(u(E)>>(uint(au)%32))&at | i(u(E)>>(uint(as)%32)))
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	b5 = i(*B(p.Add(a, v(u(l0))+44)))
	if b5 != 0 {
		goto w
	}
	ax = -137
x:
	b6 = 0
	Q = *I(p.Add(a, k[21]))
	*I(p.Add(a, v(u(l0))+56)) = ax + Q
	if b4 < b6 {
		goto y
	}
	ay = 101
z:
	*I(p.Add(a, v(u(l0))+32)) = e + ay
	az = *I(p.Add(a, k[26]))
	if az != 100 {
		goto h
	}
	b7 = *I(p.Add(a, v(u(l0))+4))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 32, 1))))
	if b8&64 == 0 {
		goto h
	}
	aB = i(u(Q) >> 4)
A:
	*I(p.Add(a, v(u(l0))+60)) = aB
	ca = i(*B(p.Add(a, v(u(e))+40)))
	cb = i(*B(p.Add(a, v(u(e))+41)))
	aC = ca<<8 | cb
	if aC != 0 {
		goto B
	}
	aD = 0
C:
	*I(p.Add(a, v(u(l0))+48)) = aD
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 54, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	*I(p.Add(a, v(u(l0))+52)) = cc<<8 | cd
	ce = i(*S(p.Add(a, v(u(e))+42)))
	cf = 1
	*B(p.Add(a, v(u(l0))+84)) = b(cf)
	aE = 0
	*I(p.Add(a, v(u(l0))+80)) = aE
	if ce < aE {
		goto D
	}
	aF = 101
E:
	*I(p.Add(a, v(u(l0))+76)) = e + aF
	return
a:
	m.ExcPending = 0
	m.G0 = T
	Fn8954(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a1 = base.AtomicLoad32_8u(m, l0, i(100))
	if a1 != 0 {
		goto G
	}
	Fn58989(m, 1471153, 518209, 906)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	w = o + a3
	G = 0
	X = *I(p.Add(a, v(u(o))+20))
	if X == G {
		f = G
		goto i
	}
	q = X
H:
	if u(w) < u(q) {
		goto j
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if u(q+a4) < u(w) {
		goto j
	}
	f = q
i:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if w == f+a6 {
		goto e
	}
	Z = w - f
	*I(p.Add(a, v(u(f))+40)) = Z
	if o == f {
		goto e
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if Z != a7 {
		goto e
	}
	Fn59057(m, o, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	Fn59059(m, o)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
I:
	f = G
	goto i
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, o, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Y != 0 {
		q = Y
		goto H
	}
	goto I
n:
	bc = 0
	bd = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	ac = (bd | be<<16) & 131071
	if ac != 0 {
		goto J
	}
	ad = 147456
K:
	K = ad
	ae = i(512) << (uint(ab) % 32) & 130048
	goto o
J:
	ad = ac | 131072
	goto K
b:
	m.ExcPending = 0
	m.G0 = T
	Fn8954(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = i(512) << (uint(al) % 32)
	goto r
t:
	bK = 0
	co = *J(p.Add(a, k[27]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+117)), 0, 8))) = co
	cp = *J(p.Add(a, k[28]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+110)), 0, 8))) = cp
	cq = *J(p.Add(a, k[29]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+102)), 0, 8))) = cq
	cr = *J(p.Add(a, k[30]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 94, 8))) = cr
	an = 101
	P = 125
	ao = 116
	ap = -133
	goto u
F:
	return
w:
	ax = -132
	goto x
y:
	ay = 99
	goto z
h:
	aA = 100
	b9 = base.I32_div_u_s((aA-az)*Q, aA)
	aB = b9
	goto A
B:
	aD = e + aC
	goto C
D:
	aF = 99
	goto E
}
func Fn56839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, b, N, av, n, aw, x, ax, O, o, P, Q, y, ay, R, az i
	var d, aA, aB, aC, q, S, T, U, aD, aE, aF, e, aG, aH, aI, aJ i
	var aK, aL, g, z, aM, aN, V, A, aO, aP, W, X, Y, aQ, aR, Z i
	var aS, aT, aa, aU, aV, ab, aW, aX, C, aY, ac, r, ad, ae, D, aZ i
	var E, a0, a1, a2, c, a3, F, a4, af, s, ag, ah, G, a5, ai, a6 i
	var a7, a8, H, a9, aj, t, ak, al, K, ba, bb, h, bc, w, bd, be i
	var bf, bg, bh, am, bi, an, l, L, bj, bk, bl, ao, bm, ap, bn, aq i
	var ar, as, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, at j
	_, _ = aD, a6
	au = m.G0
	b = au - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = bE
	N = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 184, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 1))))
	x = 8
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 129, 1))))
	O = aw<<(uint(x)%32) | ax
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = O
	o = *I(p.Add(a, v(u(n))+124))
	P = 24
	Q = 65280
	y = o<<(uint(P)%32) | o&Q<<(uint(x)%32) | (i(u(o)>>(uint(x)%32))&Q | i(u(o)>>(uint(P)%32)))
	*I(p.Add(a, u(b))) = y
	if y == -1 {
		goto f
	}
	if u(O) <= 37 {
		goto g
	}
f:
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((ay+-1)&(n+124)) < 38 {
		goto h
	}
	if y == -1 {
		goto d
	}
	R = l2 + 8
i:
	az = *I(p.Add(a, v(u(l0))+4))
	d = Fn56794(m, l0, b, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if u(aB<<8|aC) < u(R) {
		goto c
	}
	q = *I(p.Add(a, v(u(d))+12))
	S = 24
	T = 65280
	U = 8
	aD = Fn56692(m, l3, q<<(uint(S)%32)|q&T<<(uint(U)%32)|(i(u(q)>>(uint(U)%32))&T|i(u(q)>>(uint(S)%32))))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l3)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	aH = i(*B(p.Add(a, v(u(e))+45)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))))
	if aG|aH|aI|aJ != 0 {
		goto j
	}
	X = 0
k:
	Y = *I(p.Add(a, u(l4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 22, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 23, 1))))
	if X != aQ<<8|aR {
		goto l
	}
	Z = Fn56697(m, l3, l2, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if Z == 65535 {
		goto c
	}
	f = Z
b:
	m.G0 = b + 32
	return f
m:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1468582, 339401, 1436)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = 65535
	a0 = Fn56691(m, l3, l0, av+1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		f = E
		goto b
	}
	a2 = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 184, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	F = 8
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 113, 1))))
	af = a3<<(uint(F)%32) | a4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = af
	s = *I(p.Add(a, v(u(c))+108))
	ag = 24
	ah = 65280
	G = s<<(uint(ag)%32) | s&ah<<(uint(F)%32) | (i(u(s)>>(uint(F)%32))&ah | i(u(s)>>(uint(ag)%32)))
	*I(p.Add(a, v(u(b))+24)) = G
	if G == -1 {
		goto v
	}
	if u(af) <= 37 {
		goto s
	}
v:
	a5 = *I(p.Add(a, k[21]))
	ai = c + 108
	if u((a5+-1)&ai) <= 37 {
		goto r
	}
	if G != -1 {
		goto e
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	bF = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+16)) = bF
	a6 = Fn56695(m, b+12, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = i(*B(p.Add(a, v(u(c))+112)))
	H = 8
	a9 = i(*B(p.Add(a, v(u(c))+113)))
	aj = a8<<(uint(H)%32) | a9
	t = *I(p.Add(a, v(u(c))+108))
	ak = 24
	al = 65280
	K = t<<(uint(ak)%32) | t&al<<(uint(H)%32) | (i(u(t)>>(uint(H)%32))&al | i(u(t)>>(uint(ak)%32)))
	if K == -1 {
		goto w
	}
	if u(aj) <= 37 {
		goto q
	}
w:
	ba = *I(p.Add(a, k[21]))
	if u((ba+-1)&ai) <= 37 {
		goto p
	}
	*J(p.Add(a, v(u(b))+24)) = base.I64_extend_i32_u(aj)<<32 | base.I64_extend_i32_u(K)
	if K != -1 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	f = E
	goto b
a:
	return 0
c:
	aX = i(*B(p.Add(a, v(u(d))+10)))
	C = 8
	aY = i(*B(p.Add(a, v(u(d))+11)))
	ac = aX<<(uint(C)%32) | aY
	r = *I(p.Add(a, v(u(d))+6))
	ad = 24
	ae = 65280
	D = r<<(uint(ad)%32) | r&ae<<(uint(C)%32) | (i(u(r)>>(uint(C)%32))&ae | i(u(r)>>(uint(ad)%32)))
	if D == -1 {
		goto x
	}
	if u(ac) <= 37 {
		goto u
	}
x:
	aZ = *I(p.Add(a, k[21]))
	if u((aZ+-1)&(d+6)) <= 37 {
		goto t
	}
	*I(p.Add(a, u(l4))) = 0
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(ac)<<32 | base.I64_extend_i32_u(D)
	if D != -1 {
		goto i
	}
	goto d
l:
	Fn56678(m, l4, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 22, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 23, 1))))
	if u(aU<<8|aV) < u(R) {
		goto c
	}
	ab = Fn56697(m, l3, l2, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ab != 65535 {
		f = ab
		goto b
	}
	goto c
j:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 1))))
	g = e + aK<<8 + aL
	z = 0
y:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	V = aM<<8 | aN
	if u(z) < u(V) {
		goto z
	}
	A = z
A:
	aO = i(*B(p.Add(a, v(u(g))+2)))
	aP = i(*B(p.Add(a, v(u(g))+3)))
	W = aO<<8 | aP
	if W != 0 {
		g = e + W
		z = A
		goto y
	}
	X = A
	goto k
z:
	A = V
	goto A
e:
	bb = *I(p.Add(a, v(u(l0))+4))
	h = Fn56794(m, l0, b+24, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	Fn54504(m, c+104, h, w)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn54503(m, c+120, h, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(h)
	if h == 0 {
		f = E
		goto b
	}
	bf = *I(p.Add(a, u(l3)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	Fn57541(m, h+12, bg, 4, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l4)))
	bi = 0
	an = *I(p.Add(a, k[21]))
	l = am & (bi - an)
	L = (am - l) & 65535
	bj = *I(p.Add(a, v(u(l3))+8))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 48, 4)))
	ao = i(u(bl)>>1) & 15
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if ao != 0 {
		goto B
	}
	ap = bm & 131071
C:
	if u(ap) <= u(L) {
		goto o
	}
	bG = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	bH = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	bI = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	bJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	at = bG<<24 | bH<<16 | bI<<8 | bJ
	bn = *I(p.Add(a, u(l3)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 184, 4)))
	ar = *I(p.Add(a, v(u(l3))+4))
	if 37 < u(L) {
		goto D
	}
	if at != 4294967295 {
		goto n
	}
D:
	as = aq + 39
	if u((an+-1)&as) <= 37 {
		goto m
	}
	Fn57541(m, as, base.I32_wrap_i64(at), 4, ar)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn57541(m, aq+43, L, 2, ar)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn56678(m, l4, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn56697(m, l3, l2, l4)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = br
	goto b
B:
	ap = i(512) << (uint(ao) % 32) & 130048
	goto C
}
func Fn56995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, f, h, T, w, x, V, l, y, W, z, X, Y, n i
	var Z, A, o, B, C, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var D, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, E, aw, ax i
	var ay, az, aA, aB, aC, aD, q, r, aE, F, s, G, H, K, c, t i
	var aF, d, aG, aH, aI, aJ, aK, aL, aM, L, aN, aO, N, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, g, O, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, P, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, Q, bB, bC, bD, bE, bF j
	_, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, aq, as, au, ay, aL, aU, aW, a3, a8, bn
	R = m.G0
	b = R - 80
	m.G0 = b
	S = m.G1
	f = l0 + 176
	h = 0
i:
	if u(h) < 5 {
		goto j
	}
k:
	T = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	if x == T {
		goto l
	}
	V = *I(p.Add(a, v(u(w))+64))
	l = V
	y = x * 136
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 4084
	*I(p.Add(a, v(u(b))+72)) = 512797
	bt = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = bt
	Fn58611(m, l, 0, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	z = y + -136
	if z != 0 {
		l = l + 136
		y = z
		goto m
	}
l:
	bu = Fn7923(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 4086
	*I(p.Add(a, v(u(b))+64)) = 512797
	bv = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(b))) = bv
	Fn52839(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		goto n
	}
	A = 0
o:
	o = A
	B = n
p:
	if o != 0 {
		goto q
	}
	C = f
r:
	e = B
s:
	if e == 0 {
		goto t
	}
	bw = Fn7923(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if bw-bu < 1000000001 {
		goto u
	}
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, l0, i(28))
	if ac != 1 {
		goto v
	}
	ad = 0
	base.AtomicStore32_8(m, l0, i(28), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = ah + 1
v:
	ai = Fn56859(m, b+52)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	D = Fn9143(m)
	a = m.M
	if D != 0 {
		goto w
	}
x:
	goto k
d:
	bp = *I(p.Add(a, k[31]))
	Fn56866(m, bp+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto y
	}
	P = Fn9143(m)
	a = m.M
	if P != 0 {
		goto z
	}
A:
	h = h + 1
	goto i
B:
	bn = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = bo + 1
	goto d
e:
	m.G0 = b + 80
	return
j:
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 4040
	*I(p.Add(a, v(u(b))+72)) = 512797
	by = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+40)) = by
	aB = Fn56865(m, aA+64, b+40)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S+516)), 0, 4))) = aB
	*I(p.Add(a, v(u(b))+56)) = 4041
	*I(p.Add(a, v(u(b))+52)) = 512797
	bz = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+32)) = bz
	Fn52839(m, l0, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == q {
		F = q
		goto C
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	F = aE
C:
	s = F
	G = r
	H = q
D:
	if s != 0 {
		goto E
	}
	K = f
F:
	c = G
	t = H
G:
	if c == 0 {
		goto H
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if aF&240 != 32 {
		g = t
		goto f
	}
	d = *I(p.Add(a, u(c)))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	Q = *J(p.Add(a, v(u(c))+20))
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aG))
	aH = base.AtomicLoad32_8u(m, d, i(28))
	if aH != 1 {
		goto I
	}
	aI = 0
	base.AtomicStore32_8(m, d, i(28), aI)
	aJ = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = aM + 1
I:
	L = *I(p.Add(a, k[31]))
	aN = Fn56934(m, L+98376, Q&4294967295*1048577+j(v(Q)>>32)^1653893711)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = 1045
	*I(p.Add(a, v(u(b))+72)) = 337767
	N = L + aN&511*96 + 72
	*I(p.Add(a, v(u(b))+60)) = N
	bB = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+24)) = bB
	Fn52839(m, N, b+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+68)) = 1046
	*I(p.Add(a, v(u(b))+64)) = 337767
	bC = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+16)) = bC
	Fn52839(m, d, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	bD = *J(p.Add(a, v(u(d))+104))
	if bA != bD {
		goto J
	}
	aR = Fn56996(m, c, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	a8 = Fn56864(m, b+60)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if (t|aR)&1 != 0 {
		goto K
	}
	g = 0
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if O != c {
		c = O
		t = g
		goto G
	}
	bd = *I(p.Add(a, v(u(c))+8))
	s = c
	G = bd
	H = g
	goto D
b:
	ax = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn56859(m, b+52)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
c:
	return
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = Z
	goto o
q:
	C = o + 8
	goto r
L:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	o = e
	B = aw
	goto p
u:
	au = Fn56996(m, e, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if E != e {
		e = E
		goto s
	}
	goto L
t:
	al = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(al))
	am = base.AtomicLoad32_8u(m, l0, i(28))
	if am != 1 {
		goto M
	}
	an = 0
	base.AtomicStore32_8(m, l0, i(28), an)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = ar + 1
M:
	as = Fn56859(m, b+52)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto e
w:
	ak = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+28)), 0, 4))) = D
	goto x
a:
	bj = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, bk+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto N
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto c
O:
	be = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(be))
	bf = base.AtomicLoad32_8u(m, l0, i(28))
	if bf != 1 {
		goto d
	}
	bg = 0
	base.AtomicStore32_8(m, l0, i(28), bg)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto B
E:
	K = s + 8
	goto F
h:
	goto O
H:
	aY = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aY))
	aZ = base.AtomicLoad32_8u(m, l0, i(28))
	if aZ != 1 {
		goto P
	}
	a0 = 0
	base.AtomicStore32_8(m, l0, i(28), a0)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = a4 + 1
P:
	a5 = *I(p.Add(a, k[31]))
	Fn56866(m, a5+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto Q
	}
	goto e
J:
	aW = Fn56864(m, b+60)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
g:
	aT = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = Fn56864(m, b+60)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
Q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ba = *I(p.Add(a, k[31]))
	bb = Fn56868(m, ba+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto h
	}
	g = 1
	goto f
N:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bs = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+28)), 0, 4))) = P
	goto A
}
func Fn57609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, c, n, g, x, a3, ao, a4, y, ap, a5, a6, s, z, aq, A i
	var a7, ar, B, d, a8, C, D, t, as, at, E, F, a9, au, av, aw i
	var ba, bb, bc, ax, G, H, bd, be, K, bf, ay, az, b, bg, aA, bh i
	var l, aB, h, q, L, aC, bi, N, aD, O, bj, e, bk, P, aE, Q i
	var aF, R, bl, aG, aH, aI, bm, aJ, S, T, bn, w, aK, bo, bp, U i
	var k, aL, bq, aM, V, W, br, f, aN, r, X, bs, Y, Z, aO, aP i
	var aa, o, bt, ab, aQ, aR, ac, ad, bu, aS, aT, ae, bv, bw, bx, aU i
	var af, ag, by, ah, ai, aV, aW, aX, bz, aj, bA, bB, aY, ak, al, bC i
	var bD, bE, bF, aZ, am, bG, an, a0, a1, bH, bI, bJ i
	var bK, bL, bM, bN, bO, bP, bQ, bR j
	_ = a3
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	x = n - g
	a3 = base.B2i32(n == g)
	if n == g {
		goto i
	}
	ao = x<<6 + -1
j:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, v(u(l0))+16))
	ap = a4 + y
	if ao != ap {
		aZ = g
		am = ap
		goto k
	}
	if u(y) < 256 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+16)) = y + -256
	*I(p.Add(a, v(u(l0))+4)) = g + 4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = a5
	Fn57654(m, l0, c+28)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	bD = *I(p.Add(a, v(u(l0))+16))
	bE = *I(p.Add(a, v(u(l0))+20))
	bF = *I(p.Add(a, v(u(l0))+4))
	aZ = bF
	am = bD + bE
k:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+i(u(am)>>6)&67108860)), 0, 4)))
	an = bG + am&255<<4
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bR
	a0 = 8
	a1 = l1 + a0
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an+a0)), 0, 4))) = bH
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, u(a1))) = 0
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4))) = bI
	bJ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bJ + 1
	m.G0 = c + 48
	return
i:
	ao = 0
	goto j
l:
	s = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	aq = s - z
	if u(aq) <= u(x) {
		goto m
	}
	A = Fn9012(m, 4096)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if s == n {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = A
	*I(p.Add(a, v(u(l0))+8)) = n + 4
	goto b
a:
	return
m:
	ay = 1
	if s == z {
		goto o
	}
	az = aq >> (uint(ay) % 32)
p:
	b = Fn57655(m, c+8, az, x>>2, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aA = Fn9012(m, 4096)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l == aB {
		goto q
	}
	w = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = aA
	aK = w + 4
	*I(p.Add(a, v(u(b))+8)) = aK
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = bo
	k = aK
r:
	aL = *I(p.Add(a, v(u(l0))+4))
	if U != aL {
		goto s
	}
	bM = *J(p.Add(a, u(b)))
	bq = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = bq
	*I(p.Add(a, v(u(b))+4)) = aL
	*J(p.Add(a, u(l0))) = bM
	bN = *J(p.Add(a, v(u(l0))+8))
	bO = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(l0))+8)) = bO
	*J(p.Add(a, v(u(b))+8)) = bN
	aM = *I(p.Add(a, v(u(b))+4))
	V = *I(p.Add(a, v(u(b))+8))
	if aM == V {
		goto t
	}
	*I(p.Add(a, v(u(b))+8)) = V + (aM-V+3)&-4
t:
	W = *I(p.Add(a, u(b)))
	if W == 0 {
		goto u
	}
	br = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, W, br-W)
	a = m.M
u:
	goto b
n:
	if g != z {
		K = g
		goto v
	}
	ar = 1
	if n == g {
		goto w
	}
	B = (s - g) >> (uint(ar) % 32)
x:
	d = Fn57655(m, c+28, B, i(u(B+3)>>2), l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	D = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+4))
	if D == t {
		aw = C
		goto y
	}
	as = D - t
	at = as
	E = C
	F = t
z:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = a9
	au = 4
	av = at + -4
	if av != 0 {
		at = av
		E = E + au
		F = F + au
		goto z
	}
	aw = C + as
y:
	*I(p.Add(a, v(u(l0))+8)) = aw
	*I(p.Add(a, v(u(d))+8)) = D
	bK = *J(p.Add(a, u(d)))
	ba = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(d))) = ba
	*I(p.Add(a, v(u(d))+4)) = t
	*J(p.Add(a, u(l0))) = bK
	bb = *I(p.Add(a, v(u(l0))+12))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = bc
	*I(p.Add(a, v(u(d))+12)) = bb
	ax = *I(p.Add(a, v(u(d))+4))
	G = *I(p.Add(a, v(u(d))+8))
	if ax == G {
		goto A
	}
	*I(p.Add(a, v(u(d))+8)) = G + (ax-G+3)&-4
A:
	H = *I(p.Add(a, u(d)))
	if H == 0 {
		goto B
	}
	bd = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, H, bd-H)
	a = m.M
B:
	be = *I(p.Add(a, v(u(l0))+4))
	K = be
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+-4)), 0, 4))) = A
	*I(p.Add(a, v(u(l0))+4)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = A
	Fn57654(m, l0, c+28)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
w:
	B = ar
	goto x
o:
	az = ay
	goto p
c:
	bB = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if aY == ak {
		goto C
	}
	*I(p.Add(a, v(u(b))+8)) = ak + (aY-ak+3)&-4
C:
	al = *I(p.Add(a, u(b)))
	if al == 0 {
		goto D
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, al, bC-al)
	a = m.M
D:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
e:
	bA = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if aj == 0 {
		goto E
	}
	Fn9018(m, aj, 4096)
	a = m.M
E:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
q:
	h = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, u(b)))
	if u(h) <= u(q) {
		goto F
	}
	L = l - h
	aC = 2
	bi = base.I32_div_s((h-q)>>(uint(aC)%32)+1, i(-2))
	N = h + bi<<(uint(aC)%32)
	if l == h {
		goto f
	}
	if L == 0 {
		goto f
	}
	base.MemoryCopy(m, N, h, L)
f:
	*I(p.Add(a, v(u(b))+4)) = N
	w = N + L
	goto d
F:
	aD = 1
	if l == q {
		goto G
	}
	O = (l - q) >> (uint(aD) % 32)
H:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = Fn57655(m, c+28, O, i(u(O)>>2), bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		aj = aA
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == h {
		aI = P
		goto I
	}
	aE = l - h
	Q = P
	aF = aE
	R = h
J:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = bl
	aG = 4
	aH = aF + -4
	if aH != 0 {
		Q = Q + aG
		aF = aH
		R = R + aG
		goto J
	}
	aI = P + aE
I:
	*I(p.Add(a, v(u(e))+8)) = l
	bL = *J(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = q
	*I(p.Add(a, v(u(e))+4)) = h
	*J(p.Add(a, u(b))) = bL
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = aB
	*I(p.Add(a, v(u(b))+12)) = bm
	aJ = *I(p.Add(a, v(u(e))+4))
	S = *I(p.Add(a, v(u(e))+8))
	if aJ == S {
		goto K
	}
	*I(p.Add(a, v(u(e))+8)) = S + (aJ-S+3)&-4
K:
	T = *I(p.Add(a, u(e)))
	if T == 0 {
		goto L
	}
	bn = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, T, bn-T)
	a = m.M
L:
	w = aI
	goto d
G:
	O = aD
	goto H
s:
	f = *I(p.Add(a, v(u(b))+4))
	aN = *I(p.Add(a, u(b)))
	if f == aN {
		goto M
	}
	ah = f
	ai = k
g:
	aV = -4
	aW = ah + aV
	*I(p.Add(a, v(u(b))+4)) = aW
	aX = U + aV
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = bz
	U = aX
	k = ai
	goto r
M:
	r = *I(p.Add(a, v(u(b))+12))
	if u(r) <= u(k) {
		goto N
	}
	X = 2
	bs = base.I32_div_s((r-k)>>(uint(X)%32)+1, X)
	Y = k + bs<<(uint(X)%32)
	Z = k - f
	aO = Y - Z
	if k == f {
		goto h
	}
	if Z == 0 {
		goto h
	}
	base.MemoryCopy(m, aO, f, Z)
h:
	*I(p.Add(a, v(u(b))+8)) = Y
	ah = aO
	ai = Y
	goto g
N:
	aP = 1
	if r == f {
		goto O
	}
	aa = (r - f) >> (uint(aP) % 32)
P:
	o = Fn57655(m, c+28, aa, i(u(aa+3)>>2), bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		aj = 0
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if k == f {
		ae = ab
		goto Q
	}
	aQ = k - f
	aR = aQ
	ac = ab
	ad = f
R:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bu
	aS = 4
	aT = aR + -4
	if aT != 0 {
		aR = aT
		ac = ac + aS
		ad = ad + aS
		goto R
	}
	ae = ab + aQ
Q:
	*I(p.Add(a, v(u(b))+8)) = ae
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(b))+12)) = bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(b))) = bw
	*I(p.Add(a, u(o))) = aN
	bx = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+40)) = r
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if aU == af {
		goto S
	}
	*I(p.Add(a, v(u(o))+8)) = af + (aU-af+3)&-4
S:
	ag = *I(p.Add(a, u(o)))
	if ag == 0 {
		goto T
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	Fn9018(m, ag, by-ag)
	a = m.M
T:
	ah = bx
	ai = ae
	goto g
O:
	aa = aP
	goto P
}
func Fn59214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, c, ap, h, L, aq, ar, as, at, k, au, N, av, aw, O, P i
	var ax, ay, x, Q, y, az, R, aA, aB, aC, o, aD, d, aE, e, z i
	var aF, S, aG, T, aH, l, V, aI, aJ, aK, aL, aM, W, X, aN, Y i
	var aO, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, n, aZ, Z, a0 i
	var a1, a2, aa, a3, a4, a5, a6, q, a7, A, a8, r, C, a9, ba, bb i
	var bc, bd, be, bf, bg, ab, ac, bh, s, ad, bi, bj, D, ae, af, bk i
	var E, bl, ag, ah, bm, bn, ai, bo, aj, bp, ak, bq, br, t, bs, bt i
	var bu, bv, al, bw, bx, g, am, F, by, bz, an, bA, w, bB, bC, G j
	var bD, K, bE, bF, bG j
	_, _, _, _, _, _ = aQ, bb, bf, bi, bm, bs
	ao = m.G0
	c = ao - 16
	m.G0 = c
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	aq = *I(p.Add(a, v(u(h))+28))
	if aq < L {
		goto r
	}
	bu = *J(p.Add(a, v(u(h))+32))
	al = bu + base.I64_extend_i32_s(L)
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = al
	k = Fn59221(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(N)
	*I(p.Add(a, u(l1))) = k
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if av == N {
		goto t
	}
	aw = 1
	*B(p.Add(a, v(u(l1))+4)) = b(aw)
	if k != 92 {
		R = k
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if O != -1 {
		x = 92
		Q = O
		goto u
	}
	P = Fn59221(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = P
	ay = *I(p.Add(a, u(l1)))
	x = ay
	Q = P
u:
	if Q != 69 {
		R = x
		goto j
	}
	y = 0
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 1))))
	if az&16 == y {
		t = y
		goto d
	}
	if x == -1 {
		t = y
		goto d
	}
b:
	br = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))) = b(br)
	m.G0 = c + 16
	return
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	bv = m.T0[as].(func(*base.Module, i) j)(m, h)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		al = bv
		goto s
	}
a:
	return
d:
	*B(p.Add(a, v(u(l0))+24)) = b(t)
	bs = Fn59221(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto q
t:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	if aA == 0 {
		goto v
	}
	aB = 0
	*B(p.Add(a, v(u(l0))+25)) = b(aB)
	goto b
j:
	if R != -1 {
		goto b
	}
	t = 0
	goto d
v:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 1))))
	if aC&4 == 0 {
		T = k
		goto k
	}
	o = k
w:
	if o == 35 {
		goto x
	}
	if o != -1 {
		e = o
		goto c
	}
	goto b
k:
	if T != 92 {
		goto b
	}
	aH = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	aI = *I(p.Add(a, v(u(l))+28))
	if aI < V {
		goto y
	}
	bw = *J(p.Add(a, v(u(l))+32))
	g = bw + base.I64_extend_i32_s(V)
z:
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	W = *I(p.Add(a, v(u(l0))+52))
	if W != -1 {
		Y = W
		goto A
	}
	X = Fn59221(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = X
	Y = X
A:
	aO = Fn60258(m, aM+2852, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto B
	}
	aQ = Fn59221(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 1
	*B(p.Add(a, v(u(l1))+4)) = b(aS)
	aT = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if am != 0 {
		goto f
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	by = *J(p.Add(a, v(u(f))+16))
	if F != by {
		goto f
	}
	bz = j(*I(p.Add(a, v(u(f))+28)))
	if F != bz {
		goto f
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = u(g)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aV = Fn60554(m, 24292, c+4, base.I32_wrap_i64(F), aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = aV
	an = j(*I(p.Add(a, v(u(c))+4)))
	if g != an {
		w = an
		goto C
	}
	Fn59216(m, l0, 66307)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bA = j(*I(p.Add(a, v(u(c))+4)))
	w = bA
C:
	bB = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+40)) = w - g + bB
	aY = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	G = w - bC
	if G < 0 {
		goto g
	}
	bD = j(*I(p.Add(a, v(u(n))+28)))
	if bD <= G {
		goto g
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	Z = base.I32_wrap_i64(G)
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ+Z<<1)), 0, 2))))
	if 56319 < u(a0) {
		goto g
	}
	*I(p.Add(a, v(u(n))+40)) = Z
	goto b
l:
	S = Fn59221(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = S
	o = S
	goto w
D:
	if u(e+-8234) < 4294967268 {
		goto b
	}
	if u(e+-8208) < 24 {
		goto b
	}
	goto l
m:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 11207952, 1))))
	if aF&4 != 0 {
		goto l
	}
	T = z
	goto k
c:
	if e < 0 {
		goto b
	}
	if 255 < u(e) {
		goto D
	}
	z = e
	goto m
x:
	aD = i(*B(p.Add(a, v(u(l0))+26)))
	if aD == 0 {
		z = 35
		goto m
	}
h:
	d = Fn59221(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if 132 < d {
		goto E
	}
	switch d + -10 {
	case 0, 3:
		e = d
		goto c
	case 1, 2:
		goto h
	default:
	}
	if d == -1 {
		e = d
		goto c
	}
	goto h
F:
	e = d
	goto c
E:
	if d == 8232 {
		e = d
		goto c
	}
	if d != 133 {
		goto h
	}
	goto F
y:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4)))
	bx = m.T0[aK].(func(*base.Module, i) j)(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = bx
	goto z
B:
	ab = *I(p.Add(a, v(u(l0))+52))
	if ab != -1 {
		s = ab
		goto G
	}
	ac = Fn59221(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = ac
	s = ac
G:
	if s == -1 {
		goto H
	}
	if s != 48 {
		ak = s
		goto n
	}
	ad = 0
	*I(p.Add(a, u(l1))) = ad
	bi = Fn59221(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = ad
I:
	ae = *I(p.Add(a, v(u(l0))+52))
	if ae != -1 {
		E = ae
		goto J
	}
	af = Fn59221(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = af
	E = af
J:
	if 4294967287 < u(E+-56) {
		goto K
	}
	if D != 0 {
		goto o
	}
	Fn59216(m, l0, 66307)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
o:
	bo = 1
	*B(p.Add(a, v(u(l1))+4)) = b(bo)
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = -1
	*I(p.Add(a, v(u(c))+4)) = f
	K = g - am
	if K < 0 {
		goto i
	}
	bE = j(*I(p.Add(a, v(u(f))+28)))
	if bE <= K {
		goto i
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aa = base.I32_wrap_i64(K)
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2+aa<<1)), 0, 2))))
	if 56319 < u(a3) {
		goto i
	}
	*I(p.Add(a, v(u(f))+40)) = aa
L:
	a5 = Fn60554(m, 24293, c+12, 2147483647, c+4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = a5
	q = *I(p.Add(a, v(u(c))+12))
	if q != 0 {
		goto M
	}
	Fn59216(m, l0, 66307)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	bF = *J(p.Add(a, v(u(l0))+40))
	bG = j(*I(p.Add(a, v(u(c))+12)))
	*J(p.Add(a, v(u(l0))+40)) = bF + bG
	goto b
g:
	Fn60583(m, n, w)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
i:
	Fn60583(m, f, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto L
M:
	A = *I(p.Add(a, v(u(c))+8))
	if A != q {
		goto N
	}
	a8 = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if C < 1 {
		goto p
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9+C<<1+-2)), 0, 2))))
	if 55295 < u(ba) {
		goto p
	}
	*I(p.Add(a, v(u(r))+40)) = C + -1
	goto e
N:
	if A == q+-1 {
		goto e
	}
	bd = *I(p.Add(a, v(u(l0))+8))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	bf = Fn60580(m, be, q+(A^-1))
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
p:
	bb = Fn60582(m, r)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
n:
	if ak != 81 {
		goto O
	}
	t = 1
	goto d
H:
	aj = Fn59221(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = aj
	ak = aj
	goto n
K:
	ag = *I(p.Add(a, u(l1)))
	ah = ag<<3 | E&7
	*I(p.Add(a, u(l1))) = ah
	if 255 < ah {
		goto P
	}
	bm = Fn59221(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
Q:
	ai = D + -1
	if ai != -3 {
		D = ai
		goto I
	}
	goto o
P:
	*I(p.Add(a, u(l1))) = ag & 536870911
	goto Q
O:
	bq = 1
	*B(p.Add(a, v(u(l0))+25)) = b(bq)
	goto b
}
func Fn59602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, ai, c, aj, w, x, A, ak, B, al, d, C, am, an, ao, ap i
	var l, aq, b, ar, D, as, E, at, au, av, aw, F, ax, G, ay, H i
	var az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, L, aP, aQ, aR, aS, aT, N, aU, aV, f, O, e, P, aW, aX i
	var aY, aZ, a0, Q, a1, a2, a3, a4, R, a5, n, o, S, a6, a7, a8 i
	var a9, ba, bb, T, bc, bd, be, bf, U, g, q, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, y, V, r, W, br, bs, bt, bu, X, bv i
	var bw, bx, by, bz, bA, Y, bB, bC, bD, bE, s, bF, bG, bH, bI, Z i
	var bJ, bK, bL, h, z, bM, bN, k i
	var bO, bP, aa, bQ, bR, ab, bS, bT, ac, bU, bV, ad, bW, bX, ae, bY j
	var bZ, af, b0, b1, ag, b2, b3, ah j
	_ = bz
	t = 0
	ai = m.G0
	c = ai - 544
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if t < aj {
		k = t
		goto b
	}
	if l3-l2 < 4 {
		k = t
		goto b
	}
	w = 0
l:
	x = c + w
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = 4294967295
	A = w + 180
	if A != 540 {
		w = A
		goto l
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	al = *I(p.Add(a, u(l6)))
	if B < al {
		h = B
		goto d
	}
	d = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	am = *I(p.Add(a, v(u(l1))+28))
	if am < C {
		goto n
	}
	bO = *J(p.Add(a, v(u(l1))+32))
	aa = bO + base.I64_extend_i32_u(C)
o:
	l = base.I32_wrap_i64(aa)
	if l3 <= l {
		h = d
		goto d
	}
	aq = base.I32_rem_u_s(d, i(3))
	b = c + aq*180
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	D = Fn59592(m, b, l1, ar, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D == 1 {
		goto c
	}
	if 2 <= D {
		goto p
	}
	f = d
	O = 1
	e = 0
q:
	P = *I(p.Add(a, v(u(l1))+40))
	aW = *I(p.Add(a, v(u(l1))+28))
	if aW < P {
		goto r
	}
	bU = *J(p.Add(a, v(u(l1))+32))
	ad = bU + base.I64_extend_i32_u(P)
s:
	if O^1|base.B2i32(l3 <= base.I32_wrap_i64(ad)) != 0 {
		goto f
	}
	a0 = base.I32_rem_u_s(f, i(3))
	Q = c + a0*180
	a1 = *I(p.Add(a, v(u(l0))+612))
	a2 = Fn59592(m, Q, l1, a1, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		goto g
	}
	if e == 0 {
		goto t
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 2 < a4 {
		goto g
	}
t:
	R = e + l
	a5 = base.I32_rem_u_s(f+1, i(3))
	n = 0
	o = l3 - R
e:
	S = *I(p.Add(a, v(u(l1))+40))
	a6 = *I(p.Add(a, v(u(l1))+28))
	if a6 < S {
		goto u
	}
	bW = *J(p.Add(a, v(u(l1))+32))
	ae = bW + base.I64_extend_i32_u(S)
v:
	ba = Fn60581(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+40))
	bc = *I(p.Add(a, v(u(l1))+28))
	if bc < T {
		goto w
	}
	bY = *J(p.Add(a, v(u(l1))+32))
	af = bY + base.I64_extend_i32_u(T)
x:
	U = base.I32_wrap_i64(af) - base.I32_wrap_i64(ae)
	g = U + n
	q = o - U
	if q < 1 {
		goto y
	}
	bg = Fn60585(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn60258(m, l0+156, ba)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		n = g
		o = q
		goto e
	}
	bk = Fn60258(m, l0+308, bg)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		n = g
		o = q
		goto e
	}
	bm = *I(p.Add(a, v(u(l0))+612))
	bn = Fn59592(m, c+a5*180, l1, bm, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend_i32_s(g+R))
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bn < 1 {
		n = g
		o = q
		goto e
	}
y:
	y = f + base.B2i32(e < 1)
	V = g + e
z:
	r = V
A:
	W = *I(p.Add(a, v(u(l1))+40))
	br = *I(p.Add(a, v(u(l1))+28))
	if br < W {
		goto B
	}
	b0 = *J(p.Add(a, v(u(l1))+32))
	ag = b0 + base.I64_extend_i32_u(W)
C:
	X = base.I32_wrap_i64(ag)
	if l3 <= X {
		goto h
	}
	bv = Fn60585(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn60258(m, l0+460, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto h
	}
	bz = Fn60581(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l1))+40))
	bB = *I(p.Add(a, v(u(l1))+28))
	if bB < Y {
		goto D
	}
	b2 = *J(p.Add(a, v(u(l1))+32))
	ah = b2 + base.I64_extend_i32_u(Y)
E:
	r = r - X + base.I32_wrap_i64(ah)
	goto A
b:
	m.G0 = c + 544
	return k
a:
	return 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if z < 1 {
		goto F
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+z<<2+-4)), 0, 4)))
	if bN < l3 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(l4))+4)) = z + -1
i:
	k = h + -1
	goto b
G:
	h = y
	goto d
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	bP = m.T0[ao].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aa = bP
	goto o
c:
	L = b + 20
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L+aP<<2)), 0, 4)))
	aR = *I(p.Add(a, v(u(b))+8))
	Fn60583(m, l1, base.I64_extend_i32_s(aQ+aR))
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(b))+12))
	N = aT << 2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+N+100)), 0, 4)))
	f = d + 1
	O = base.B2i32(aV < 3)
	e = aU
	goto q
p:
	E = *I(p.Add(a, v(u(l1))+40))
	at = *I(p.Add(a, v(u(l1))+28))
	if at < E {
		goto H
	}
	bQ = *J(p.Add(a, v(u(l1))+32))
	ab = bQ + base.I64_extend_i32_s(E)
I:
	if base.I64_extend_i32_s(l3) <= ab {
		goto c
	}
	F = 3
	ax = base.I32_rem_u_s(d+2, F)
	G = 180
	ay = base.I32_rem_u_s(d+1, F)
	H = c + ay*G
J:
	az = *I(p.Add(a, v(u(l0))+612))
	aA = Fn59592(m, H, l1, az, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 1 {
		goto j
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+12)) = aC
	K = *I(p.Add(a, v(u(l1))+40))
	aD = *I(p.Add(a, v(u(l1))+28))
	if aD < K {
		goto K
	}
	bS = *J(p.Add(a, v(u(l1))+32))
	ac = bS + base.I64_extend_i32_u(K)
L:
	if l3 <= base.I32_wrap_i64(ac) {
		goto c
	}
M:
	aH = *I(p.Add(a, v(u(l0))+612))
	aI = Fn59592(m, c+ax*G, l1, aH, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto N
	}
	aK = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = aK
	goto c
H:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	bR = m.T0[av].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ab = bR
	goto I
j:
	aN = Fn59593(m, b, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto J
	}
	goto c
K:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	bT = m.T0[aF].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = bT
	goto L
N:
	aL = Fn59593(m, H, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto M
	}
	goto j
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	bV = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = bV
	goto s
f:
	y = f
	V = e
	goto z
g:
	Fn60583(m, l1, base.I64_extend_i32_s(e+l))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
u:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	bX = m.T0[a8].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = bX
	goto v
w:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 4)))
	bZ = m.T0[be].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	af = bZ
	goto x
O:
	if r < 1 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if s < -1 {
		goto P
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if s < bF {
		Z = s
		goto Q
	}
P:
	bG = Fn60648(m, l4, s+1, l6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto k
	}
	bI = *I(p.Add(a, v(u(l4))+4))
	Z = bI
Q:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ+Z<<2)), 0, 4))) = r + l
	bK = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = bK + 1
k:
	bL = *I(p.Add(a, u(l6)))
	if bL < 1 {
		d = y
		goto m
	}
	goto G
B:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 4)))
	b1 = m.T0[bt].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = b1
	goto C
h:
	goto O
D:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 4)))
	b3 = m.T0[bD].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ah = b3
	goto E
F:
	if 0 < l3 {
		k = h
		goto b
	}
	goto i
	goto i
}
func Fn59606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, ai, c, aj, w, x, A, ak, B, al, d, C, am, an, ao, ap i
	var l, aq, b, ar, D, as, E, at, au, av, aw, F, ax, G, ay, H i
	var az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, L, aP, aQ, aR, aS, aT, N, aU, aV, f, O, e, P, aW, aX i
	var aY, aZ, a0, Q, a1, a2, a3, a4, R, a5, n, o, S, a6, a7, a8 i
	var a9, ba, bb, T, bc, bd, be, bf, U, g, q, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, y, V, r, W, br, bs, bt, bu, X, bv i
	var bw, bx, by, bz, bA, Y, bB, bC, bD, bE, s, bF, bG, bH, bI, Z i
	var bJ, bK, bL, h, z, bM, bN, k i
	var bO, bP, aa, bQ, bR, ab, bS, bT, ac, bU, bV, ad, bW, bX, ae, bY j
	var bZ, af, b0, b1, ag, b2, b3, ah j
	_ = bz
	t = 0
	ai = m.G0
	c = ai - 544
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if t < aj {
		k = t
		goto b
	}
	if l3-l2 < 4 {
		k = t
		goto b
	}
	w = 0
l:
	x = c + w
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = 4294967295
	A = w + 180
	if A != 540 {
		w = A
		goto l
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	al = *I(p.Add(a, u(l6)))
	if B < al {
		h = B
		goto d
	}
	d = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	am = *I(p.Add(a, v(u(l1))+28))
	if am < C {
		goto n
	}
	bO = *J(p.Add(a, v(u(l1))+32))
	aa = bO + base.I64_extend_i32_u(C)
o:
	l = base.I32_wrap_i64(aa)
	if l3 <= l {
		h = d
		goto d
	}
	aq = base.I32_rem_u_s(d, i(3))
	b = c + aq*180
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	D = Fn59592(m, b, l1, ar, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D == 1 {
		goto c
	}
	if 2 <= D {
		goto p
	}
	f = d
	O = 1
	e = 0
q:
	P = *I(p.Add(a, v(u(l1))+40))
	aW = *I(p.Add(a, v(u(l1))+28))
	if aW < P {
		goto r
	}
	bU = *J(p.Add(a, v(u(l1))+32))
	ad = bU + base.I64_extend_i32_u(P)
s:
	if O^1|base.B2i32(l3 <= base.I32_wrap_i64(ad)) != 0 {
		goto f
	}
	a0 = base.I32_rem_u_s(f, i(3))
	Q = c + a0*180
	a1 = *I(p.Add(a, v(u(l0))+612))
	a2 = Fn59592(m, Q, l1, a1, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		goto g
	}
	if e == 0 {
		goto t
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 2 < a4 {
		goto g
	}
t:
	R = e + l
	a5 = base.I32_rem_u_s(f+1, i(3))
	n = 0
	o = l3 - R
e:
	S = *I(p.Add(a, v(u(l1))+40))
	a6 = *I(p.Add(a, v(u(l1))+28))
	if a6 < S {
		goto u
	}
	bW = *J(p.Add(a, v(u(l1))+32))
	ae = bW + base.I64_extend_i32_u(S)
v:
	ba = Fn60581(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+40))
	bc = *I(p.Add(a, v(u(l1))+28))
	if bc < T {
		goto w
	}
	bY = *J(p.Add(a, v(u(l1))+32))
	af = bY + base.I64_extend_i32_u(T)
x:
	U = base.I32_wrap_i64(af) - base.I32_wrap_i64(ae)
	g = U + n
	q = o - U
	if q < 1 {
		goto y
	}
	bg = Fn60585(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn60258(m, l0+156, ba)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		n = g
		o = q
		goto e
	}
	bk = Fn60258(m, l0+308, bg)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		n = g
		o = q
		goto e
	}
	bm = *I(p.Add(a, v(u(l0))+612))
	bn = Fn59592(m, c+a5*180, l1, bm, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend_i32_s(g+R))
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bn < 1 {
		n = g
		o = q
		goto e
	}
y:
	y = f + base.B2i32(e < 1)
	V = g + e
z:
	r = V
A:
	W = *I(p.Add(a, v(u(l1))+40))
	br = *I(p.Add(a, v(u(l1))+28))
	if br < W {
		goto B
	}
	b0 = *J(p.Add(a, v(u(l1))+32))
	ag = b0 + base.I64_extend_i32_u(W)
C:
	X = base.I32_wrap_i64(ag)
	if l3 <= X {
		goto h
	}
	bv = Fn60585(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn60258(m, l0+460, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto h
	}
	bz = Fn60581(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l1))+40))
	bB = *I(p.Add(a, v(u(l1))+28))
	if bB < Y {
		goto D
	}
	b2 = *J(p.Add(a, v(u(l1))+32))
	ah = b2 + base.I64_extend_i32_u(Y)
E:
	r = r - X + base.I32_wrap_i64(ah)
	goto A
b:
	m.G0 = c + 544
	return k
a:
	return 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if z < 1 {
		goto F
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+z<<2+-4)), 0, 4)))
	if bN < l3 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(l4))+4)) = z + -1
i:
	k = h + -1
	goto b
G:
	h = y
	goto d
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	bP = m.T0[ao].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aa = bP
	goto o
c:
	L = b + 20
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L+aP<<2)), 0, 4)))
	aR = *I(p.Add(a, v(u(b))+8))
	Fn60583(m, l1, base.I64_extend_i32_s(aQ+aR))
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(b))+12))
	N = aT << 2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+N+100)), 0, 4)))
	f = d + 1
	O = base.B2i32(aV < 3)
	e = aU
	goto q
p:
	E = *I(p.Add(a, v(u(l1))+40))
	at = *I(p.Add(a, v(u(l1))+28))
	if at < E {
		goto H
	}
	bQ = *J(p.Add(a, v(u(l1))+32))
	ab = bQ + base.I64_extend_i32_s(E)
I:
	if base.I64_extend_i32_s(l3) <= ab {
		goto c
	}
	F = 3
	ax = base.I32_rem_u_s(d+2, F)
	G = 180
	ay = base.I32_rem_u_s(d+1, F)
	H = c + ay*G
J:
	az = *I(p.Add(a, v(u(l0))+612))
	aA = Fn59592(m, H, l1, az, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 1 {
		goto j
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+12)) = aC
	K = *I(p.Add(a, v(u(l1))+40))
	aD = *I(p.Add(a, v(u(l1))+28))
	if aD < K {
		goto K
	}
	bS = *J(p.Add(a, v(u(l1))+32))
	ac = bS + base.I64_extend_i32_u(K)
L:
	if l3 <= base.I32_wrap_i64(ac) {
		goto c
	}
M:
	aH = *I(p.Add(a, v(u(l0))+612))
	aI = Fn59592(m, c+ax*G, l1, aH, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto N
	}
	aK = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = aK
	goto c
H:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	bR = m.T0[av].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ab = bR
	goto I
j:
	aN = Fn59593(m, b, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto J
	}
	goto c
K:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	bT = m.T0[aF].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = bT
	goto L
N:
	aL = Fn59593(m, H, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto M
	}
	goto j
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	bV = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = bV
	goto s
f:
	y = f
	V = e
	goto z
g:
	Fn60583(m, l1, base.I64_extend_i32_s(e+l))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
u:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	bX = m.T0[a8].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = bX
	goto v
w:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 4)))
	bZ = m.T0[be].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	af = bZ
	goto x
O:
	if r < 1 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if s < -1 {
		goto P
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if s < bF {
		Z = s
		goto Q
	}
P:
	bG = Fn60648(m, l4, s+1, l6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto k
	}
	bI = *I(p.Add(a, v(u(l4))+4))
	Z = bI
Q:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ+Z<<2)), 0, 4))) = r + l
	bK = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = bK + 1
k:
	bL = *I(p.Add(a, u(l6)))
	if bL < 1 {
		d = y
		goto m
	}
	goto G
B:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 4)))
	b1 = m.T0[bt].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = b1
	goto C
h:
	goto O
D:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 4)))
	b3 = m.T0[bD].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ah = b3
	goto E
F:
	if 0 < l3 {
		k = h
		goto b
	}
	goto i
	goto i
}
func Fn59610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, ai, c, aj, w, x, A, ak, B, al, d, C, am, an, ao, ap i
	var l, aq, b, ar, D, as, E, at, au, av, aw, F, ax, G, ay, H i
	var az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, L, aP, aQ, aR, aS, aT, N, aU, aV, f, O, e, P, aW, aX i
	var aY, aZ, a0, Q, a1, a2, a3, a4, R, a5, n, o, S, a6, a7, a8 i
	var a9, ba, bb, T, bc, bd, be, bf, U, g, q, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, y, V, r, W, br, bs, bt, bu, X, bv i
	var bw, bx, by, bz, bA, Y, bB, bC, bD, bE, s, bF, bG, bH, bI, Z i
	var bJ, bK, bL, h, z, bM, bN, k i
	var bO, bP, aa, bQ, bR, ab, bS, bT, ac, bU, bV, ad, bW, bX, ae, bY j
	var bZ, af, b0, b1, ag, b2, b3, ah j
	_ = bz
	t = 0
	ai = m.G0
	c = ai - 544
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if t < aj {
		k = t
		goto b
	}
	if l3-l2 < 4 {
		k = t
		goto b
	}
	w = 0
l:
	x = c + w
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8))) = 4294967295
	A = w + 180
	if A != 540 {
		w = A
		goto l
	}
	Fn60583(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	al = *I(p.Add(a, u(l6)))
	if B < al {
		h = B
		goto d
	}
	d = 0
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	am = *I(p.Add(a, v(u(l1))+28))
	if am < C {
		goto n
	}
	bO = *J(p.Add(a, v(u(l1))+32))
	aa = bO + base.I64_extend_i32_u(C)
o:
	l = base.I32_wrap_i64(aa)
	if l3 <= l {
		h = d
		goto d
	}
	aq = base.I32_rem_u_s(d, i(3))
	b = c + aq*180
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	D = Fn59592(m, b, l1, ar, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D == 1 {
		goto c
	}
	if 2 <= D {
		goto p
	}
	f = d
	O = 1
	e = 0
q:
	P = *I(p.Add(a, v(u(l1))+40))
	aW = *I(p.Add(a, v(u(l1))+28))
	if aW < P {
		goto r
	}
	bU = *J(p.Add(a, v(u(l1))+32))
	ad = bU + base.I64_extend_i32_u(P)
s:
	if O^1|base.B2i32(l3 <= base.I32_wrap_i64(ad)) != 0 {
		goto f
	}
	a0 = base.I32_rem_u_s(f, i(3))
	Q = c + a0*180
	a1 = *I(p.Add(a, v(u(l0))+612))
	a2 = Fn59592(m, Q, l1, a1, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		goto g
	}
	if e == 0 {
		goto t
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 2 < a4 {
		goto g
	}
t:
	R = e + l
	a5 = base.I32_rem_u_s(f+1, i(3))
	n = 0
	o = l3 - R
e:
	S = *I(p.Add(a, v(u(l1))+40))
	a6 = *I(p.Add(a, v(u(l1))+28))
	if a6 < S {
		goto u
	}
	bW = *J(p.Add(a, v(u(l1))+32))
	ae = bW + base.I64_extend_i32_u(S)
v:
	ba = Fn60581(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+40))
	bc = *I(p.Add(a, v(u(l1))+28))
	if bc < T {
		goto w
	}
	bY = *J(p.Add(a, v(u(l1))+32))
	af = bY + base.I64_extend_i32_u(T)
x:
	U = base.I32_wrap_i64(af) - base.I32_wrap_i64(ae)
	g = U + n
	q = o - U
	if q < 1 {
		goto y
	}
	bg = Fn60585(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn60258(m, l0+156, ba)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		n = g
		o = q
		goto e
	}
	bk = Fn60258(m, l0+308, bg)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		n = g
		o = q
		goto e
	}
	bm = *I(p.Add(a, v(u(l0))+612))
	bn = Fn59592(m, c+a5*180, l1, bm, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn60583(m, l1, base.I64_extend_i32_s(g+R))
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bn < 1 {
		n = g
		o = q
		goto e
	}
y:
	y = f + base.B2i32(e < 1)
	V = g + e
z:
	r = V
A:
	W = *I(p.Add(a, v(u(l1))+40))
	br = *I(p.Add(a, v(u(l1))+28))
	if br < W {
		goto B
	}
	b0 = *J(p.Add(a, v(u(l1))+32))
	ag = b0 + base.I64_extend_i32_u(W)
C:
	X = base.I32_wrap_i64(ag)
	if l3 <= X {
		goto h
	}
	bv = Fn60585(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn60258(m, l0+460, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto h
	}
	bz = Fn60581(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l1))+40))
	bB = *I(p.Add(a, v(u(l1))+28))
	if bB < Y {
		goto D
	}
	b2 = *J(p.Add(a, v(u(l1))+32))
	ah = b2 + base.I64_extend_i32_u(Y)
E:
	r = r - X + base.I32_wrap_i64(ah)
	goto A
b:
	m.G0 = c + 544
	return k
a:
	return 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if z < 1 {
		goto F
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+z<<2+-4)), 0, 4)))
	if bN < l3 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(l4))+4)) = z + -1
i:
	k = h + -1
	goto b
G:
	h = y
	goto d
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	bP = m.T0[ao].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aa = bP
	goto o
c:
	L = b + 20
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L+aP<<2)), 0, 4)))
	aR = *I(p.Add(a, v(u(b))+8))
	Fn60583(m, l1, base.I64_extend_i32_s(aQ+aR))
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(b))+12))
	N = aT << 2
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+N+100)), 0, 4)))
	f = d + 1
	O = base.B2i32(aV < 3)
	e = aU
	goto q
p:
	E = *I(p.Add(a, v(u(l1))+40))
	at = *I(p.Add(a, v(u(l1))+28))
	if at < E {
		goto H
	}
	bQ = *J(p.Add(a, v(u(l1))+32))
	ab = bQ + base.I64_extend_i32_u(E)
I:
	if l3 <= base.I32_wrap_i64(ab) {
		goto c
	}
	F = 3
	ax = base.I32_rem_u_s(d+2, F)
	G = 180
	ay = base.I32_rem_u_s(d+1, F)
	H = c + ay*G
J:
	az = *I(p.Add(a, v(u(l0))+612))
	aA = Fn59592(m, H, l1, az, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 1 {
		goto j
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+12)) = aC
	K = *I(p.Add(a, v(u(l1))+40))
	aD = *I(p.Add(a, v(u(l1))+28))
	if aD < K {
		goto K
	}
	bS = *J(p.Add(a, v(u(l1))+32))
	ac = bS + base.I64_extend_i32_u(K)
L:
	if l3 <= base.I32_wrap_i64(ac) {
		goto c
	}
M:
	aH = *I(p.Add(a, v(u(l0))+612))
	aI = Fn59592(m, c+ax*G, l1, aH, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto N
	}
	aK = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = aK
	goto c
H:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	bR = m.T0[av].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ab = bR
	goto I
j:
	aN = Fn59593(m, b, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto J
	}
	goto c
K:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	bT = m.T0[aF].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = bT
	goto L
N:
	aL = Fn59593(m, H, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto M
	}
	goto j
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	bV = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = bV
	goto s
f:
	y = f
	V = e
	goto z
g:
	Fn60583(m, l1, base.I64_extend_i32_s(e+l))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
u:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	bX = m.T0[a8].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = bX
	goto v
w:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 4)))
	bZ = m.T0[be].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	af = bZ
	goto x
O:
	if r < 1 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if s < -1 {
		goto P
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if s < bF {
		Z = s
		goto Q
	}
P:
	bG = Fn60648(m, l4, s+1, l6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto k
	}
	bI = *I(p.Add(a, v(u(l4))+4))
	Z = bI
Q:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ+Z<<2)), 0, 4))) = r + l
	bK = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(l4))+4)) = bK + 1
k:
	bL = *I(p.Add(a, u(l6)))
	if bL < 1 {
		d = y
		goto m
	}
	goto G
B:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 40, 4)))
	b1 = m.T0[bt].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = b1
	goto C
h:
	goto O
D:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 4)))
	b3 = m.T0[bD].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ah = b3
	goto E
F:
	if 0 < l3 {
		k = h
		goto b
	}
	goto i
	goto i
}
func Fn60314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, c, bu, bv, bw, au, aa, bx, ab, by, av, O, z, aw, bz, ax i
	var P, bA, ay, az, ac, bB, ad, bC, aA, Q, A, aB, bD, aC, R, bE i
	var aD, ae, bF, aE, bG, af, bH, aF, bI, s, bJ, h, bK, bL, aG, bM i
	var aH, aI, e, bN, y, bO, aJ, bP, aK, bQ, bR, bS, bT, aL, bU, aM i
	var f, C, ag, aN, bV, aO, bW, aP, bX, aQ, aR, bY, bZ, b0, b1, b2 i
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aS, g, E, ah, aT, cd i
	var aU, ce, aV, cf, aW, aX, cg, ch, ci, cj, ck, aY, cl, aZ, cm, a0 i
	var cn, a1, a2, co, a3, a4, cp, a5, cq, cr, a6, cs, a7, ct, ai, aj i
	var S, ak, k, a8, F, al, U, l, a9, G, ba, bb, bc, bd, cu, cv i
	var cw, cx, cy, am, an, V, ao, n, be, J, ap, W, o, bf, K, bg i
	var bh, bi, bj, cz, cA, cB, cC, cD, aq, ar, X, as, q, bk, L, at i
	var Y, r, bl, N, bm, bn, bo, bp, bq, br, t, w, x, bs, cE, cF i
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU i
	var Z, cV d
	var cW, cX j
	_, _, _, _, _, _, _, _ = b3, cw, cB, cH, cK, cN, cR, cT
	bt = m.G0
	c = bt - 256
	m.G0 = c
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < bu {
		goto f
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if bv|bw != 0 {
		goto f
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	aa = base.I32_extend16_s(au)
	if au&17 != 0 {
		ab = 0
		goto m
	}
	if aa&2 == 0 {
		goto A
	}
	ab = l1 + 6
m:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if aa < 0 {
		goto B
	}
	av = aa >> 5
C:
	O = ab
	z = av
D:
	if -1 < z {
		goto E
	}
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if aw != 0 {
		ax = z
		P = aw
		goto n
	}
F:
	ay = 1
G:
	if ay == 0 {
		goto H
	}
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	ac = base.I32_extend16_s(az)
	if az&17 != 0 {
		ad = 0
		goto o
	}
	if ac&2 == 0 {
		goto I
	}
	ad = l2 + 6
o:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if ac < 0 {
		goto J
	}
	aA = ac >> 5
K:
	Q = ad
	A = aA
L:
	if -1 < A {
		goto M
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	if aB != 0 {
		aC = A
		R = aB
		goto p
	}
N:
	aD = 1
O:
	if aD != 0 {
		goto P
	}
H:
	*I(p.Add(a, u(l3))) = 1
f:
	m.G0 = c + 256
	return l0
A:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ab = bx
	goto m
P:
	ae = c + 200
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 1))) = b(bF)
	*I(p.Add(a, v(u(ae))+4)) = 40
	*I(p.Add(a, u(ae))) = c + 209
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = aE
	bG = *I(p.Add(a, v(u(c))+200))
	*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))) = b(aE)
	af = c + 144
	bH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 1))) = b(bH)
	*I(p.Add(a, v(u(af))+4)) = 40
	*I(p.Add(a, u(af))) = c + 153
	aF = 0
	*I(p.Add(a, v(u(c))+196)) = aF
	bI = *I(p.Add(a, v(u(c))+144))
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))) = b(aF)
	s = Fn59305(m, c+200, l1, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	h = Fn59305(m, c+144, l2, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, u(l3)))
	if 0 < bL {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bM = *I(p.Add(a, v(u(l2))+8))
	aH = i(*T(p.Add(a, v(u(l2))+4)))
	if aH < 0 {
		goto Q
	}
	aI = aH >> 5
R:
	if aI < 1 {
		goto S
	}
	e = Fn59475(m, 0, aG)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if e != -1 {
		goto T
	}
	*I(p.Add(a, u(l3))) = 1
b:
	cR = Fn59114(m, h)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto d
	}
	cT = Fn59114(m, s)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto d
	}
	goto f
B:
	av = by
	goto C
U:
	ay = 0
	goto G
n:
	if 127 < u(P&65535) {
		goto V
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(P)>>3)&8188)), 11477312, 4)))
	if i(u(bA)>>(uint(P)%32))&1 != 0 {
		O = O + 2
		z = ax
		goto D
	}
V:
	goto U
E:
	if z == 0 {
		goto F
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	ax = z + -1
	P = bz
	goto n
I:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ad = bB
	goto o
J:
	aA = bC
	goto K
W:
	aD = 0
	goto O
p:
	if 127 < u(R&65535) {
		goto X
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(R)>>3)&8188)), 11477312, 4)))
	if i(u(bE)>>(uint(R)%32))&1 != 0 {
		Q = Q + 2
		A = aC
		goto L
	}
X:
	goto W
M:
	if A == 0 {
		goto N
	}
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	aC = A + -1
	R = bD
	goto p
q:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 1))))
	if cP&1 == 0 {
		goto b
	}
	cQ = *I(p.Add(a, u(l3)))
	if 0 < cQ {
		goto b
	}
	*I(p.Add(a, u(l3))) = 7
	goto b
Y:
	cM = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cN = Fn59114(m, c+200)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto d
	}
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
d:
	return 0
a:
	cJ = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cK = Fn59114(m, c+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto d
	}
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto Y
c:
	bs = Fn60317(m, l0, w, t, l3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if x != 0 {
		goto q
	}
	cF = Fn60286(m, bs)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn60282(m, cF)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto q
r:
	t = bq
	w = br
	x = 1
	goto c
Z:
	*I(p.Add(a, u(l3))) = 1
	goto b
S:
	a1 = 8192
	a2 = Fn59476(m, a1, aG)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a3 = 1
	if a2 != -1 {
		t = a2
		w = a1
		x = a3
		goto c
	}
	a4 = 4106
	cp = *I(p.Add(a, u(s)))
	a5 = Fn59476(m, a4, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a5 != -1 {
		t = a5
		w = a4
		x = a3
		goto c
	}
	cr = *I(p.Add(a, u(s)))
	a6 = Fn59475(m, 0, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = 1
	if u(a6) < 76 {
		t = a7
		w = a6
		x = a7
		goto c
	}
	ct = *I(p.Add(a, u(s)))
	ai = 11514980
	aj = ct
aa:
	S = 256
	ak = ai
ab:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if k == 32 {
		goto g
	}
	if k == 45 {
		goto g
	}
	if k == 95 {
		goto g
	}
	if 4 < u((k+-9)&255) {
		goto ac
	}
g:
	S = S + 256
	ak = ak + 1
	goto ab
Q:
	aI = bM
	goto R
T:
	if e == 4101 {
		goto ad
	}
	y = e
ae:
	if y == 8192 {
		goto s
	}
	if u(y) < 76 {
		goto s
	}
	if 26 < u(y+-4096) {
		goto af
	}
s:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aJ = Fn59476(m, y, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aJ != -1 {
		bq = aJ
		br = y
		goto r
	}
	aK = e + -4098
	if 15 < u(aK) {
		goto t
	}
	if i(1)<<(uint(aK)%32)&49153 == 0 {
		goto t
	}
	bQ = *I(p.Add(a, u(h)))
	Z = Fn9454(m, bQ, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, u(c)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	if bT != 0 {
		goto e
	}
	if base.F64_ge(Z, d(0)) == 0 {
		goto e
	}
	if base.F64_le(Z, d(255)) == 0 {
		goto e
	}
	aL = base.I32_trunc_sat_f64_s(Z)
	if base.F64_ne(Z, base.F64_convert_i32_s(aL)) != 0 {
		goto e
	}
	t = aL
	w = e
	x = 1
	goto c
af:
	if 16394 < e {
		goto ag
	}
	if e == 12288 {
		goto ah
	}
	if e == 16384 {
		goto ai
	}
	if e != 16389 {
		goto u
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aM = bU
	f = 0
aj:
	C = aM
v:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if ag == 32 {
		goto ak
	}
	if ag != 0 {
		goto w
	}
	aN = 0
	if f == aN {
		aO = aN
		goto al
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+f+-1)), 0, 1))))
	aO = f - base.B2i32(bV == 32)
al:
	bW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 1))) = b(bW)
	aR = 1
am:
	if aR == 0 {
		goto x
	}
	bY = Fn60176(m, 2, c, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, u(l3)))
	if 0 < b0 {
		goto x
	}
	b1 = Fn60243(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn60237(m, b1, bY)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
ad:
	y = 8192
	goto ae
t:
	*I(p.Add(a, u(l3))) = 1
	goto b
e:
	*I(p.Add(a, u(l3))) = 1
	goto b
u:
	*I(p.Add(a, u(l3))) = 1
	goto b
an:
	if e == 16395 {
		goto Z
	}
	goto u
ao:
	aZ = 28673
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a0 = Fn59476(m, aZ, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if a0 != -1 {
		bq = a0
		br = aZ
		goto r
	}
	*I(p.Add(a, u(l3))) = 1
	goto b
ap:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aY = Fn59476(m, 4106, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aY == -1 {
		goto aq
	}
	t = aY
	w = 28672
	x = 1
	goto c
ai:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aS = cc
	g = 0
ar:
	E = aS
y:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ah == 32 {
		goto as
	}
	if ah != 0 {
		goto z
	}
	aT = 0
	if g == aT {
		aU = aT
		goto at
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+g+-1)), 0, 1))))
	aU = g - base.B2i32(cd == 32)
at:
	ce = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+aU)), 0, 1))) = b(ce)
	aX = 1
au:
	if aX != 0 {
		goto av
	}
	*I(p.Add(a, u(l3))) = 1
	goto b
x:
	*I(p.Add(a, u(l3))) = 1
	goto b
ah:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cV = Fn9454(m, b5, c+140)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*D(p.Add(a, u(c))) = cV
	b7 = *I(p.Add(a, v(u(c))+140))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 == 0 {
		goto aw
	}
	*I(p.Add(a, u(l3))) = 1
	goto b
ag:
	switch e + -28672 {
	case 0:
		goto ap
	case 1:
		goto ao
	default:
		goto an
	}
w:
	if f != 127 {
		goto ax
	}
	aR = 0
	goto am
ak:
	aP = C + 1
	if f == 0 {
		C = aP
		goto v
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1+f)), 0, 1))))
	if bX == 32 {
		C = aP
		goto v
	}
	goto w
ax:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(ag)
	aM = C + aQ
	f = f + aQ
	goto aj
aw:
	b9 = Fn60202(m, 12288, l3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn60316(m, l0, 24898, c, b9, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
av:
	Fn59485(m, c+140, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn60202(m, 16384, l3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn60316(m, l0, 24899, c+140, ch, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
z:
	if g != 127 {
		goto ay
	}
	aX = 0
	goto au
as:
	aV = E + 1
	if g == 0 {
		E = aV
		goto y
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1+g)), 0, 1))))
	if cf == 32 {
		E = aV
		goto y
	}
	goto z
ay:
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(ah)
	aS = E + aW
	g = g + aW
	goto ar
aq:
	*I(p.Add(a, u(l3))) = 1
	goto b
az:
	if bd != 0 {
		goto aA
	}
	cu = Fn60243(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn60272(m, cu, 0, 1114111)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
ac:
	if k == 0 {
		F = S
		goto aB
	}
	if u((k+-65)&255) < 26 {
		goto aC
	}
	a8 = k
aD:
	F = a8 + S
aB:
	al = aj
	U = 256
aE:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if l == 32 {
		goto h
	}
	if l == 45 {
		goto h
	}
	if l == 95 {
		goto h
	}
	if 4 < u((l+-9)&255) {
		goto aF
	}
h:
	al = al + 1
	U = U + 256
	goto aE
aC:
	a8 = k | 32
	goto aD
aF:
	if l == 0 {
		G = U
		goto aG
	}
	if u((l+-65)&255) < 26 {
		goto aH
	}
	a9 = l
aI:
	G = a9 + U
aG:
	if (G|F)&255 != 0 {
		goto aJ
	}
	bd = 0
aK:
	goto az
aH:
	a9 = l | 32
	goto aI
aJ:
	if F == G {
		goto aL
	}
	ba = 255
	bb = F&ba - G&ba
	if bb != 0 {
		bd = bb
		goto aK
	}
aL:
	bc = 8
	ai = ai + F>>(uint(bc)%32)
	aj = aj + G>>(uint(bc)%32)
	goto aa
aA:
	cy = *I(p.Add(a, u(s)))
	am = 11514984
	an = cy
aM:
	V = 256
	ao = am
aN:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if n == 32 {
		goto i
	}
	if n == 45 {
		goto i
	}
	if n == 95 {
		goto i
	}
	if 4 < u((n+-9)&255) {
		goto aO
	}
i:
	V = V + 256
	ao = ao + 1
	goto aN
aP:
	if bj != 0 {
		goto aQ
	}
	cz = Fn60243(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn60272(m, cz, 0, 127)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aO:
	if n == 0 {
		J = V
		goto aR
	}
	if u((n+-65)&255) < 26 {
		goto aS
	}
	be = n
aT:
	J = be + V
aR:
	ap = an
	W = 256
aU:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if o == 32 {
		goto j
	}
	if o == 45 {
		goto j
	}
	if o == 95 {
		goto j
	}
	if 4 < u((o+-9)&255) {
		goto aV
	}
j:
	ap = ap + 1
	W = W + 256
	goto aU
aS:
	be = n | 32
	goto aT
aV:
	if o == 0 {
		K = W
		goto aW
	}
	if u((o+-65)&255) < 26 {
		goto aX
	}
	bf = o
aY:
	K = bf + W
aW:
	if (K|J)&255 != 0 {
		goto aZ
	}
	bj = 0
a0:
	goto aP
aX:
	bf = o | 32
	goto aY
aZ:
	if J == K {
		goto a1
	}
	bg = 255
	bh = J&bg - K&bg
	if bh != 0 {
		bj = bh
		goto a0
	}
a1:
	bi = 8
	am = am + J>>(uint(bi)%32)
	an = an + K>>(uint(bi)%32)
	goto aM
aQ:
	cD = *I(p.Add(a, u(s)))
	aq = 11514990
	ar = cD
a2:
	X = 256
	as = aq
a3:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if q == 32 {
		goto k
	}
	if q == 45 {
		goto k
	}
	if q == 95 {
		goto k
	}
	if 4 < u((q+-9)&255) {
		goto a4
	}
k:
	X = X + 256
	as = as + 1
	goto a3
a5:
	if bp != 0 {
		goto a6
	}
	t = 1
	w = 8192
	x = 0
	goto c
a4:
	if q == 0 {
		L = X
		goto a7
	}
	if u((q+-65)&255) < 26 {
		goto a8
	}
	bk = q
a9:
	L = bk + X
a7:
	at = ar
	Y = 256
ba:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if r == 32 {
		goto l
	}
	if r == 45 {
		goto l
	}
	if r == 95 {
		goto l
	}
	if 4 < u((r+-9)&255) {
		goto bb
	}
l:
	at = at + 1
	Y = Y + 256
	goto ba
a8:
	bk = q | 32
	goto a9
bb:
	if r == 0 {
		N = Y
		goto bc
	}
	if u((r+-65)&255) < 26 {
		goto bd
	}
	bl = r
be:
	N = bl + Y
bc:
	if (N|L)&255 != 0 {
		goto bf
	}
	bp = 0
bg:
	goto a5
bd:
	bl = r | 32
	goto be
bf:
	if L == N {
		goto bh
	}
	bm = 255
	bn = L&bm - N&bm
	if bn != 0 {
		bp = bn
		goto bg
	}
bh:
	bo = 8
	aq = aq + L>>(uint(bo)%32)
	ar = ar + N>>(uint(bo)%32)
	goto a2
a6:
	*I(p.Add(a, u(l3))) = 1
	goto b
	goto d
}
func Fn65664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, S, T, o, F, as, U, at, V, au, W, av, aw, ax, l i
	var t, X, c, ay, az, aA, q, G, Y, aB, aC, aD, Z, H, w, r i
	var K, aE, aa, aF, aG, ab, ac, aH, aI, aJ, aK, aL, L, aM, ad, aN i
	var aO, aP, aQ, ae, d, aR, aS, N, h, aT, aU, aV, aW, aX, aY, af i
	var e, aZ, a0, ag, a1, a2, a3, O, ah, a4, a5, ai, a6, a7, aj, f i
	var a8, a9, ak, ba, bb, bc, s, bd, z, be, A, P, x, C, bf, bg i
	var Q, D, y, bh, bi, bj, bk, E, R, al, bl, bm, bn, n, am, g i
	var bo, bp, an, ao, bq, ap, br, bs, aq i
	var bt, bu, bv, bw, bx, by j
	_, _, _, _, _, _, _, _, _, _, _ = at, aw, ay, aR, aV, aX, aZ, a8, bl, bo, bs
	ar = m.G0
	b = ar - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = l1
	*I(p.Add(a, v(u(l0))+280)) = l1
	S = l1 + l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = S
	T = *I(p.Add(a, v(u(l0))+272))
	*I(p.Add(a, v(u(l0))+276)) = T
	if l2 == 0 {
		ap = T
		goto r
	}
	o = l1
	F = S
D:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if as != 60 {
		goto E
	}
	U = Fn65665(m, l0, b+120)
	a = m.M
	switch U + -67 {
	case 0:
		goto h
	case 1:
		goto F
	default:
	}
	if U != 256 {
		goto G
	}
	at = 0
	bt = *J(p.Add(a, base.MemoryEA(m, 0, 767080, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = bt
	bu = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bu
	bv = *J(p.Add(a, k[33]))
	*J(p.Add(a, v(u(l0))+8)) = bv
a:
	aq = 1
H:
	m.G0 = b + 128
	return aq
r:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if br != 0 {
		goto I
	}
	aq = 0
	goto H
J:
	bq = *I(p.Add(a, v(u(l0))+272))
	ap = bq
	goto r
h:
	an = *I(p.Add(a, v(u(l0))+284))
	ao = *I(p.Add(a, v(u(l0))+288))
	if u(an) < u(ao) {
		o = an
		F = ao
		goto D
	}
	goto J
j:
	if n == 62 {
		goto h
	}
	if 59 < n {
		goto K
	}
	if n == 33 {
		goto L
	}
	if n != 47 {
		goto k
	}
	g = 1494181
c:
	*I(p.Add(a, u(b))) = g
	bo = Fn9424(m, l0+8, 1440180, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto a
s:
	bn = Fn65665(m, l0, b+120)
	a = m.M
	n = bn
	goto j
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = o
	if u(F) <= u(o) {
		z = o
		goto t
	}
	s = o + 1
M:
	*I(p.Add(a, v(u(l0))+284)) = s
	if s == F {
		z = s
		goto t
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bd != 60 {
		s = s + 1
		goto M
	}
	z = s
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = z
	be = i(*B(p.Add(a, u(l0))))
	if be&2 != 0 {
		E = o
		R = z
		goto N
	}
	A = b + 120
	P = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if u(x) <= u(P) {
		D = P
		goto u
	}
	C = P
O:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 14720720, 1))))
	if bg&8 == 0 {
		D = C
		goto u
	}
	Q = C + 1
	*I(p.Add(a, u(A))) = Q
	if Q != x {
		C = Q
		goto O
	}
	D = x
u:
	if u(x) <= u(D) {
		goto v
	}
	y = x + -1
P:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 14720720, 1))))
	if bi&8 == 0 {
		goto v
	}
	*I(p.Add(a, v(u(A))+4)) = y
	if u(D) < u(y) {
		y = y + -1
		goto P
	}
v:
	bj = *I(p.Add(a, v(u(b))+124))
	bk = *I(p.Add(a, v(u(b))+120))
	E = bk
	R = bj
N:
	if E == R {
		goto h
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if al == 0 {
		goto h
	}
	bl = m.T0[al].(func(*base.Module, i, i, i) i)(m, l0, E, R-E)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto h
G:
	l = Fn65665(m, l0, b+120)
	a = m.M
	if l != 47 {
		goto Q
	}
	t = Fn65665(m, l0, b+120)
	a = m.M
	if t == 73 {
		goto R
	}
	if 59 < t {
		goto S
	}
	if t == 33 {
		goto T
	}
	if t != 47 {
		goto l
	}
	c = 1494181
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	ay = Fn9424(m, l0+8, 1440008, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
F:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if V == 0 {
		goto h
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	W = au + 9
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aw = m.T0[V].(func(*base.Module, i, i, i) i)(m, l0, W, av-W+-3)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto h
	}
b:
	return 0
R:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	bb = Fn65668(m, l0, ak, ba-ak)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb == 0 {
		goto s
	}
	goto a
Q:
	if l == 63 {
		goto U
	}
	if l != 33 {
		q = l
		G = 1
		goto V
	}
U:
	aA = Fn65665(m, l0, b+120)
	a = m.M
	q = aA
	G = base.B2i32(l == 33)
V:
	if q != 73 {
		goto W
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	aC = Fn65667(m, l0, Y, aB-Y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto a
	}
	Z = base.B2i32(l == 33)
	H = Fn65665(m, l0, b+120)
	a = m.M
	if H == 73 {
		goto m
	}
	if Z&base.B2i32(H == 83) == 0 {
		h = H
		goto i
	}
m:
	w = Fn65665(m, l0, b+112)
	a = m.M
	if w == 73 {
		goto X
	}
	if w != 61 {
		goto Y
	}
	r = Fn65665(m, l0, b+112)
	a = m.M
	if r == 83 {
		goto Z
	}
	if r != 73 {
		goto aa
	}
Z:
	*I(p.Add(a, v(u(l0))+4)) = 1
	K = *I(p.Add(a, v(u(b))+120))
	aE = *I(p.Add(a, v(u(b))+124))
	aa = aE - K
	aF = Fn65667(m, l0, K, aa)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if ab == 0 {
		goto ab
	}
	ac = *I(p.Add(a, v(u(b))+112))
	aH = *I(p.Add(a, v(u(b))+116))
	aI = m.T0[ab].(func(*base.Module, i, i, i) i)(m, l0, ac, aH-ac)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto a
	}
ab:
	aK = Fn65668(m, l0, K, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		goto n
	}
	goto a
ac:
	c = 1010098
	goto d
w:
	c = X
	goto d
l:
	X = 295590
	goto w
ad:
	if t == 256 {
		goto ac
	}
	goto l
T:
	c = 1494760
	goto d
S:
	switch t + -60 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto l
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		X = 767075
		goto w
	case 13:
		goto aj
	case 23:
		goto ak
	case 24:
		goto al
	default:
		goto ad
	}
	c = 1493825
	goto d
al:
	c = 766960
	goto d
ah:
	c = 777354
	goto d
ag:
	c = 1493887
	goto d
ae:
	c = 1494099
	goto d
af:
	c = 1494095
	goto d
ai:
	c = 1010111
	goto d
aj:
	c = 779042
	goto d
ak:
	c = 899512
	goto d
W:
	if 59 < q {
		goto am
	}
	if q == 33 {
		goto an
	}
	if q != 47 {
		goto o
	}
	f = 1494181
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = f
	a8 = Fn9424(m, l0+8, 1440207, b+96)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto a
i:
	if h != 47 {
		goto ao
	}
	if G != 0 {
		goto ap
	}
	aT = *I(p.Add(a, v(u(l0))+284))
	aU = Fn65665(m, l0, b+120)
	a = m.M
	if aU == 63 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+284)) = aT
	*I(p.Add(a, v(u(b))+48)) = 1494181
	aV = Fn9424(m, l0+8, 1440117, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
aq:
	h = N
	goto i
n:
	N = Fn65665(m, l0, b+120)
	a = m.M
	if N == 73 {
		goto m
	}
	if Z&base.B2i32(N == 83) != 0 {
		goto m
	}
	goto aq
aa:
	if 59 < r {
		goto ar
	}
	if r == 33 {
		goto as
	}
	if r != 47 {
		goto p
	}
	d = 1494181
f:
	*I(p.Add(a, v(u(b))+80)) = d
	aR = Fn9424(m, l0+8, 1440037, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
Y:
	if l != 33 {
		h = w
		goto i
	}
	if w == 83 {
		goto n
	}
	h = w
	goto i
X:
	*I(p.Add(a, v(u(l0))+4)) = 1
	L = *I(p.Add(a, v(u(b))+120))
	aM = *I(p.Add(a, v(u(b))+124))
	ad = aM - L
	aN = Fn65667(m, l0, L, ad)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto a
	}
	aP = Fn65668(m, l0, L, ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto a
	}
	goto n
at:
	d = 1010098
	goto f
y:
	d = ae
	goto f
p:
	ae = 295590
	goto y
au:
	if r == 256 {
		goto at
	}
	goto p
as:
	d = 1494760
	goto f
ar:
	switch r + -60 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto p
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		ae = 767075
		goto y
	case 13:
		goto aA
	case 23:
		goto aB
	case 24:
		goto aC
	default:
		goto au
	}
	d = 1493825
	goto f
aC:
	d = 766960
	goto f
ay:
	d = 777354
	goto f
ax:
	d = 1493887
	goto f
av:
	d = 1494099
	goto f
aw:
	d = 1494095
	goto f
az:
	d = 1010111
	goto f
aA:
	d = 779042
	goto f
aB:
	d = 899512
	goto f
aD:
	ai = 0
	a6 = Fn65668(m, l0, ai, ai)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		goto a
	}
	goto s
z:
	if l != 33 {
		n = O
		goto j
	}
	ah = 0
	a4 = Fn65668(m, l0, ah, ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		n = O
		goto j
	}
	goto a
x:
	ag = 0
	a1 = Fn65668(m, l0, ag, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto a
	}
	a3 = Fn65665(m, l0, b+120)
	a = m.M
	O = a3
	goto z
ao:
	if G != 0 {
		O = h
		goto z
	}
	if h == 63 {
		goto x
	}
	if 59 < h {
		goto aE
	}
	if h == 33 {
		goto aF
	}
	if h != 47 {
		goto q
	}
	e = 1494181
g:
	*I(p.Add(a, v(u(b))+64)) = e
	aZ = Fn9424(m, l0+8, 1440117, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
ap:
	if l != 33 {
		goto aD
	}
	*I(p.Add(a, v(u(b))+32)) = 1494181
	aX = Fn9424(m, l0+8, 1440180, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto a
aG:
	e = 1010098
	goto g
A:
	e = af
	goto g
q:
	af = 295590
	goto A
aH:
	if h == 256 {
		goto aG
	}
	goto q
aF:
	e = 1494760
	goto g
aE:
	switch h + -60 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto q
	case 7:
		goto aL
	case 8:
		goto aM
	case 9:
		af = 767075
		goto A
	case 13:
		goto aN
	case 23:
		goto aO
	case 24:
		goto aP
	default:
		goto aH
	}
	e = 1493825
	goto g
aP:
	e = 766960
	goto g
aL:
	e = 777354
	goto g
aK:
	e = 1493887
	goto g
aI:
	e = 1494099
	goto g
aJ:
	e = 1494095
	goto g
aM:
	e = 1010111
	goto g
aN:
	e = 779042
	goto g
aO:
	e = 899512
	goto g
aQ:
	f = 1010098
	goto e
B:
	f = aj
	goto e
o:
	aj = 295590
	goto B
aR:
	if q == 256 {
		goto aQ
	}
	goto o
an:
	f = 1494760
	goto e
am:
	switch q + -60 {
	case 0:
		goto aS
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto o
	case 7:
		goto aV
	case 8:
		goto aW
	case 9:
		aj = 767075
		goto B
	case 13:
		goto aX
	case 23:
		goto aY
	case 24:
		goto aZ
	default:
		goto aR
	}
	f = 1493825
	goto e
aZ:
	f = 766960
	goto e
aV:
	f = 777354
	goto e
aU:
	f = 1493887
	goto e
aS:
	f = 1494099
	goto e
aT:
	f = 1494095
	goto e
aW:
	f = 1010111
	goto e
aX:
	f = 779042
	goto e
aY:
	f = 899512
	goto e
a0:
	g = 1010098
	goto c
C:
	g = am
	goto c
k:
	am = 295590
	goto C
a1:
	if n == 256 {
		goto a0
	}
	goto k
L:
	g = 1494760
	goto c
K:
	switch n + -60 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
	case 4, 5, 6, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto k
	case 7:
		goto a5
	case 8:
		goto a6
	case 9:
		am = 767075
		goto C
	case 13:
		goto a7
	case 23:
		goto a8
	case 24:
		goto a9
	default:
		goto a1
	}
	g = 1493825
	goto c
a9:
	g = 766960
	goto c
a5:
	g = 777354
	goto c
a4:
	g = 1493887
	goto c
a2:
	g = 1494099
	goto c
a3:
	g = 1494095
	goto c
a6:
	g = 1010111
	goto c
a7:
	g = 779042
	goto c
a8:
	g = 899512
	goto c
I:
	bs = 0
	bw = *J(p.Add(a, base.MemoryEA(m, 0, 767080, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = bw
	bx = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bx
	by = *J(p.Add(a, k[33]))
	*J(p.Add(a, v(u(l0))+8)) = by
	goto a
}
func Fn66450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var q u
	a := m.M
	var ah, ai, c, n, aj, ak, z, al, am, A, an, ao, r, ap, aq, ar i
	var as, at, C, au, av, D, E, aw, F, ax, G, s, ay, az, aA, H i
	var aB, aC, aD, K, aE, L, aF, aG, aH, e, f, d, aI, o, aJ, aK i
	var N, aL, aM, t, O, aN, aO, aP, aQ, aR, P, aS, Q, R, S, T i
	var aT, V, aU, aV, w, W, aW, X, aX, Y, aY, aZ, g, a0, x, Z i
	var a1, a2, a3, a4, a5, aa, a6, ab, a7, a8, ac, a9, y, ba, bb, bc i
	var h, k, ad, bd, be, bf, bg, l, ae, bh, bi, bj, af, bk, bl, ag i
	var bm, bn, bo, bp, bq, br, bs i
	var bt j
	_, _ = aZ, a9
	ah = 0
	ai = m.G0
	c = ai - 144
	m.G0 = c
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n&aj != 0 {
		r = ah
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l3&1 != 0 {
		goto j
	}
	z = -1
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(n), base.Ui32(ak|n&z+al)))
	if am != n {
		r = 0
		goto e
	}
	if l2 == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if A == 0 {
		goto b
	}
	an = m.T0[A].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	r = 1
e:
	ap = base.AtomicLoad32_8u(m, i(0), i(23992980))
	if ap != 1 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 23992972, 4)))
	ar = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+376)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 68, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(at+aq<<2)), 0, 4)))
	if C != 0 {
		D = C
		goto m
	}
l:
	au = Fn66470(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = au
m:
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = E
	*I(p.Add(a, v(u(c))+116)) = D
	*I(p.Add(a, v(u(c))+112)) = E
	*J(p.Add(a, v(u(c))+104)) = -1
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	bt = Fn7923(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(F)
	*J(p.Add(a, v(u(c))+128)) = bt
	if l2 == F {
		s = l3
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if ax != 0 {
		goto o
	}
	G = l3
p:
	s = G
n:
	if r == 0 {
		H = s
		goto q
	}
	Fn66451(m, l0, c+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+116))
	Fn66448(m, l0, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = s | 1
q:
	aB = 0
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if aC&16 == aB {
		goto r
	}
	aD = *I(p.Add(a, v(u(c))+96))
	if aD == 14735700 {
		goto s
	}
	K = 6
t:
	Fn66452(m, l0, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
r:
	L = *I(p.Add(a, v(u(c))+116))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if aF == 0 {
		goto f
	}
	aG = i(*B(p.Add(a, v(u(L))+12)))
	if aG != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+84)) = 433598
	*I(p.Add(a, v(u(c))+80)) = 118079
	Fn66502(m, 3, 503593, 1973, 195844, c+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, v(u(c))+4)) = 41438
	*I(p.Add(a, u(c))) = 1419060
	Fn66502(m, 3, 503593, 1817, 195844, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*I(p.Add(a, v(u(c))+20)) = 433598
	*I(p.Add(a, v(u(c))+16)) = 118079
	Fn66502(m, 3, 503593, 2076, 195844, c+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*I(p.Add(a, v(u(c))+36)) = 433598
	*I(p.Add(a, v(u(c))+32)) = 118079
	Fn66502(m, 3, 503593, 2070, 195844, c+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*I(p.Add(a, v(u(c))+68)) = 476542
	*I(p.Add(a, v(u(c))+64)) = 206269
	Fn66502(m, 3, 503593, 2049, 195844, c+64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*I(p.Add(a, v(u(c))+52)) = 476513
	*I(p.Add(a, v(u(c))+48)) = 206269
	Fn66502(m, 3, 503593, 2002, 195844, c+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 144
	return
j:
	z = -3
	goto k
a:
	return
o:
	G = l3 | 2
	goto p
s:
	K = 4
	goto t
f:
	e = H
	f = 0
z:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	Fn66453(m, d, 320525)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+96))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if d&aJ != 0 {
		goto A
	}
	aK = *I(p.Add(a, v(u(o))+4))
	if e&1 != 0 {
		goto B
	}
	N = -1
C:
	aL = *I(p.Add(a, v(u(o))+8))
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(aK|N&d+aL)))
	if aM != d {
		h = e
		k = f
		goto d
	}
	t = *I(p.Add(a, v(u(c))+100))
	if t == 0 {
		l = d
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if O == 0 {
		l = d
		goto c
	}
	aN = m.T0[O].(func(*base.Module, i) i)(m, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		l = d
		goto c
	}
	Fn66451(m, l0, c+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+116))
	Fn66448(m, l0, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
g:
	h = e | 1
	k = 0
d:
	ad = *I(p.Add(a, v(u(c))+116))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	if bd == 0 {
		goto D
	}
	be = i(*B(p.Add(a, v(u(ad))+12)))
	if be == 0 {
		goto w
	}
D:
	bf = Fn66440(m, k, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = h
	f = bf
	goto z
c:
	ae = *I(p.Add(a, v(u(c))+116))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	if bh == 0 {
		goto E
	}
	bi = i(*B(p.Add(a, v(u(ae))+12)))
	if bi == 0 {
		goto v
	}
E:
	if l&16 == 0 {
		goto F
	}
	bj = *I(p.Add(a, v(u(c))+96))
	if bj == 14735700 {
		goto G
	}
	af = 7
H:
	Fn66452(m, l0, af)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
F:
	if l2 == 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(c))+100))
	if bl != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if ag == 0 {
		goto b
	}
	bm = m.T0[ag].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto u
	}
	goto b
A:
	if d&68 != 0 {
		goto I
	}
	P = Fn66454(m, 0, c+96, d, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if P == 0 {
		goto y
	}
	if e&1 != 0 {
		goto J
	}
	Q = 187
K:
	R = Q & d
	S = R | 4
	if d&1 != 0 {
		goto L
	}
	T = S
M:
	aT = *I(p.Add(a, v(u(c))+96))
	if aT == 14735700 {
		goto N
	}
	V = S
O:
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(V|P)))
	if aU == d {
		goto h
	}
	aV = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4))) = 0
	h = e
	k = f
	goto d
B:
	N = -3
	goto C
h:
	bb = *I(p.Add(a, v(u(c))+116))
	Fn66448(m, l0, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto g
I:
	w = e & 1
	if w != 0 {
		goto P
	}
	W = -1
Q:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if W&aW&d != 0 {
		goto R
	}
	if w != 0 {
		goto S
	}
	X = -66
T:
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(X&d|65)))
	if aX != d {
		h = e
		k = f
		goto d
	}
	Y = d & -256
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	*I(p.Add(a, v(u(Y))+28)) = aY + 256
U:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	aZ = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	a0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(g), base.Ui32(g&-66|1)))
	if g != a0 {
		goto U
	}
	x = *I(p.Add(a, v(u(c))+100))
	if x == 0 {
		l = g
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if Z == 0 {
		l = g
		goto c
	}
	a1 = m.T0[Z].(func(*base.Module, i) i)(m, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		l = g
		goto c
	}
	Fn66451(m, l0, c+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+116))
	Fn66448(m, l0, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
J:
	Q = 185
	goto K
L:
	T = R | 36
	goto M
N:
	V = T
	goto O
R:
	if d&64 != 0 {
		h = e
		k = f
		goto d
	}
	if w != 0 {
		goto V
	}
	aa = -69
W:
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(aa&d|68)))
	if a6 != d {
		h = e
		k = f
		goto d
	}
	ab = Fn66454(m, d&-256, c+96, d, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ab == 0 {
		goto x
	}
	a8 = *I(p.Add(a, v(u(c))+96))
	if a8 == 14735700 {
		goto X
	}
	ac = 0
i:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	a9 = 0
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(y), base.Ui32(y&187|(ac|ab|4))))
	if y != ba {
		goto i
	}
	goto h
P:
	W = -33
	goto Q
S:
	X = -68
	goto T
V:
	aa = -71
	goto W
X:
	ac = d << 5 & 32
	goto i
G:
	af = 5
	goto H
}
