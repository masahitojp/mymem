package p102

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p101"
	"sync/atomic"
	p "unsafe"
)

func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aD, d, r, D, aE, s, aF, aG, e, ab, aH, aI, aJ, aK, ac, aL i
	var aM, ad, aN, aO, aP, ae, aQ, aR, af, aS, ag, aT, aU, aV, aW, E i
	var aX, aY, ah, aZ, a0, a1, a2, ai, a3, a4, a5, a6, a7, aj, ak, al i
	var t, am, j, an, ao, F, a8, a9, l, ba, ap, bb, bc, bd, be, aq i
	var bf, f, bg, G, bh, bi, bj, w, k, bk, J, K, bl, bm, L, bn i
	var ar, bo, bp, N, bq, as, n, O, at, au, P, av, Q, R, x, aw i
	var S, y, ax, ay, z, br, bs, T, A, az, U, o, aA, bt, g, bu i
	var q, V, bv, W, C, X, bw, Y, Z, bx, by, aa, bz, bA, bB, bC i
	var bD, bE, aB, aC, bF, bG, c i
	_, _, _ = a3, bj, bC
	aD = m.G0
	d = aD - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	D = i(*B(p.Add(a, u(l2))))
	if D == 0 {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aE == 0 {
		goto e
	}
j:
	s = 0
	if r == s {
		e = s
		goto k
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r+aF&8)), 16, 4)))
	e = aG
k:
	switch D {
	case 0:
		goto l
	case 1:
		t = D
		am = s
		goto f
	case 2:
		goto m
	default:
		c = s
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	}
a:
	m.G0 = d + 16
	return c
e:
	c = 0
	goto a
f:
	j = 0
	an = d + 12
	if l0 == j {
		f = j
		goto c
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ao == 0 {
		f = j
		goto c
	}
	F = *I(p.Add(a, v(u(l2))+16))
	if F == 0 {
		f = j
		goto c
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 1))))
	if a8&2 == 0 {
		f = j
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	l = ao + a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ba != 0 {
		f = j
		goto c
	}
	if l1 == 0 {
		goto q
	}
	ap = *I(p.Add(a, v(u(l))+4))
	if ap == 0 {
		goto r
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bc = *I(p.Add(a, u(l)))
	base.MemoryCopy(m, bb, bc, ap)
r:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	be = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, u(l1))) = bd + be
q:
	aq = 1
	if an == 0 {
		f = aq
		goto c
	}
	bf = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bf
	f = aq
c:
	if f < 0 {
		c = j
		goto a
	}
	if f == 0 {
		goto s
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c = bg
	goto a
p:
	aj = 1
	ak = i(u(l4)>>11) & aj
	if ak != 0 {
		goto t
	}
	al = aj
u:
	t = al
	am = ak
	goto f
n:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	c = a6
	goto a
m:
	ae = -1
	if l3 == ae {
		goto v
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	Fn2573(m, 530751, 123, 493071)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	af = 0
	Fn2574(m, 13, 230, af, af)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = ae
	goto a
o:
	ac = -1
	if l3 == ac {
		goto w
	}
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Fn2573(m, 530751, 112, 493071)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	ad = 0
	Fn2574(m, 13, 230, ad, ad)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = ac
	goto a
l:
	ab = *I(p.Add(a, v(u(l2))+8))
	if ab == 0 {
		goto x
	}
	aH = Fn1125(m, l0, l1, ab, l3, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	goto a
x:
	aJ = Fn1126(m, l0, l1, l2, l3, l4)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		c = aJ
		goto a
	}
b:
	return 0
w:
	aO = Fn1126(m, l0, l1, l2, -1, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	c = aO
	goto a
v:
	if e == 0 {
		goto y
	}
	ag = 0
	aT = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 6, l0, l2, ag)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		c = ag
		goto a
	}
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aW = *I(p.Add(a, v(u(l2))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aV+aW)), 0, 4)))
	if E < 0 {
		goto g
	}
	aX = *I(p.Add(a, v(u(l2))+12))
	if aX <= E {
		goto g
	}
	aY = *I(p.Add(a, v(u(l2))+8))
	ah = aY + E*20
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	a1 = Fn1125(m, aZ+a0, l1, ah, -1, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	c = a1
	goto a
g:
	if e == 0 {
		c = 0
		goto a
	}
	ai = 0
	a3 = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 7, l0, l2, ai)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = ai
	goto a
t:
	al = 2
	goto u
s:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = G
	if e == G {
		goto z
	}
	bh = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 6, l0, l2, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		c = G
		goto a
	}
z:
	bj = base.B2i32(l3 == -1)
	if l3 == -1 {
		goto A
	}
	w = l4
B:
	if l3 == -1 {
		goto C
	}
	k = l3
D:
	bk = *I(p.Add(a, v(u(l2))+8))
	J = bk
	K = 0
E:
	bl = *I(p.Add(a, v(u(l2))+12))
	if bl <= K {
		goto F
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = Fn1195(m, bm, J, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if L == 0 {
		goto e
	}
	ar = -1
	bo = *I(p.Add(a, u(l0)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	N = Fn1125(m, bo+bp, 0, L, -1, w)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if N == -1 {
		c = ar
		goto a
	}
	as = *I(p.Add(a, v(u(d))+12))
	if as^2147483647 < N {
		c = ar
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = as + N
	J = J + 20
	K = K + 1
	goto E
A:
	w = l4 & -193
	goto B
C:
	k = 16
	goto D
F:
	n = *I(p.Add(a, v(u(d))+12))
	if 0 <= n {
		goto G
	}
	S = -1
H:
	if l1 == 0 {
		goto d
	}
	if S == -1 {
		goto d
	}
	y = *I(p.Add(a, v(u(d))+12))
	if t != 0 {
		goto I
	}
	ax = 0
J:
	ay = w&192 | ax
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 30 < k {
		goto K
	}
	br = ay | k&31
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(br)
	g = z + 1
L:
	if t != 2 {
		goto M
	}
	bu = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(bu)
	X = g + 1
h:
	*I(p.Add(a, u(l1))) = X
	bw = *I(p.Add(a, v(u(l2))+8))
	Y = bw
	Z = 0
N:
	bx = *I(p.Add(a, v(u(l2))+12))
	if bx <= Z {
		goto O
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = Fn1195(m, by, Y, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if aa == 0 {
		goto e
	}
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bC = Fn1125(m, bA+bB, l1, aa, -1, w)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	Y = Y + 20
	Z = Z + 1
	goto N
G:
	if k < 31 {
		P = 1
		goto P
	}
	O = k
	at = 1
Q:
	au = at + 1
	if 127 < u(O) {
		O = i(u(O) >> 7)
		at = au
		goto Q
	}
	P = au
P:
	if t != 2 {
		goto R
	}
	x = P + 3
i:
	if x < n^2147483647 {
		goto S
	}
	aw = -1
T:
	S = aw
	goto H
R:
	av = P + 1
	if u(n) < 128 {
		x = av
		goto i
	}
	Q = n
	R = av
U:
	if Q < 1 {
		x = R
		goto i
	}
	Q = i(u(Q) >> 8)
	R = R + 1
	goto U
S:
	aw = x + n
	goto T
d:
	c = S
	goto a
I:
	ax = 32
	goto J
K:
	bs = ay | 31
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bs)
	T = k
	A = 0
V:
	if 0 < T {
		goto W
	}
	az = z + A
	U = k
	o = 0
X:
	if A+o < 1 {
		goto Y
	}
	if o != 0 {
		goto Z
	}
	aA = 0
aa:
	bt = U&127 | aA
	*B(p.Add(a, base.MemoryEA(m, v(u(az+o)), 0, 1))) = b(bt)
	U = i(u(U) >> 7)
	o = o + -1
	goto X
W:
	T = i(u(T) >> 7)
	A = A + 1
	goto V
Y:
	g = az + 1
	goto L
Z:
	aA = -128
	goto aa
M:
	if y < 128 {
		goto ab
	}
	q = 0
	V = y
ac:
	if V == 0 {
		goto ad
	}
	q = q + 1
	V = i(u(V) >> 8)
	goto ac
ab:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
	X = g + 1
	goto h
ad:
	bv = q | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(bv)
	W = y
	C = q
ae:
	if !(C < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 1))) = b(W)
		W = i(u(W) >> 8)
		C = C + -1
		goto ae
	}
	X = g + q + 1
	goto h
O:
	if am != 0 {
		bE = 0
		aB = *I(p.Add(a, u(l1)))
		*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))) = h(bE)
		*I(p.Add(a, u(l1))) = aB + 2
	}
	if e == 0 {
		goto d
	}
	aC = 0
	bF = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, 7, l0, l2, aC)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF == 0 {
		c = aC
		goto a
	}
	goto d
	goto d
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bL, d, n, C, aT, bM, aU, f, D, ai, k, t, c, aV, aj, aW i
	var aX, aY, aZ, s, a0, g, w, bN, a1, ak, bO, bP, bQ, P, al, bR i
	var bS, bT, Q, bU, bV, bW, bX, a2, bY, am, a3, a4, an, a5, ao, ap i
	var R, a6, j, aq, a7, a8, ar, a9, as, at, S, ba, E, bb, bc, T i
	var bZ, b0, au, U, bd, av, F, be, b1, o, b2, G, aw, b3, ax, V i
	var ay, bf, bg, bh, W, b4, b5, az, X, bi, aA, J, bj, b6, q, b7 i
	var K, aB, b8, aC, Y, aD, b9, bk, ca, aE, cb, bl, x, cc, bm, aF i
	var cd, ce, cf, Z, cg, ch, ci, bn, y, cj, aa, ck, z, L, cl, bo i
	var aG, cm, cn, co, ab, cp, cq, cr, cs, ct, bp, cu, cv, aH, ac, cw i
	var bq, br, bs, bt, cx, cy, cz, aI, ad, cA, bu, cB, cC, cD, cE, bv i
	var cF, bw, l, cG, cH, cI, cJ, bx, cK, aJ, by, bz, aK, bA, aL, aM i
	var ae, bB, A, bC, bD, af, cL, cM, aN, ag, bE, aO, N, bF, cN, r i
	var cO, O, aP, cP, aQ, ah, aR, cQ, cR, cS, cT, cU, cV, bG, bH, cW i
	var cX, cY, cZ, bI, c0, aS, c1, c2, c3, bJ, c4, bK, e i
	_, _, _ = cg, cC, cT
	bL = m.G0
	d = bL - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if n&4096 == 0 {
		C = l0
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	C = d + 4
p:
	if n&24 == 0 {
		goto q
	}
	aT = -1
	if l3 != aT {
		e = aT
		goto b
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = bM
	D = n & 192
r:
	ai = l4 & n & 2048
	if ai != 0 {
		goto s
	}
	k = 1
t:
	t = l4 & -193
	if n&6 == 0 {
		goto u
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != 0 {
		goto v
	}
	e = 0
b:
	m.G0 = d + 16
	return e
q:
	if l3 == -1 {
		goto w
	}
	aU = l4 & 192
x:
	f = l3
	D = aU
	goto r
w:
	aU = 0
	goto x
s:
	k = 2
	goto t
c:
	if ai == 0 {
		goto y
	}
	c3 = 0
	bJ = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 2))) = h(c3)
	*I(p.Add(a, u(l1))) = bJ + 2
	if aj != 0 {
		c4 = 0
		bK = *I(p.Add(a, u(l1)))
		*H(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 2))) = h(c4)
		*I(p.Add(a, u(l1))) = bK + 2
	}
y:
	e = bf
	goto b
d:
	Fn3734(m, y, 530751, 456)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn3734(m, aS, 530751, 457)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
u:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bv = m.T0[cE].(func(*base.Module) i)(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if n&16 == 0 {
		goto z
	}
	bw = 0
	l = Fn1123(m, C, bw, bv, -1, t)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if l != 0 {
		goto A
	}
	cH = i(*B(p.Add(a, u(l2))))
	if cH&1 != 0 {
		e = bw
		goto b
	}
	Fn2571(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn2573(m, 530751, 350, 493088)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bx = 0
	Fn2574(m, 13, 222, bx, bx)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
B:
	e = -1
	goto b
v:
	aV = 0
	aj = n & 16
	aW = base.B2i32(aj == aV) & base.B2i32(f != -1)
	if aW != 0 {
		goto C
	}
	aX = aV
D:
	aY = n & 2
	if aY != 0 {
		goto E
	}
	aZ = 16
F:
	if aW != 0 {
		goto G
	}
	s = aZ
H:
	a0 = 0
	g = a0
	w = a0
I:
	if c != 0 {
		goto J
	}
	a1 = -1
K:
	if a1 <= w {
		goto L
	}
	ak = 0
	if c == ak {
		P = ak
		goto e
	}
	if w < 0 {
		P = ak
		goto e
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bO <= w {
		P = 0
		goto e
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+w<<2)), 0, 4)))
	P = bQ
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = P
	al = -1
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bS = m.T0[bR].(func(*base.Module) i)(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Q = Fn1123(m, d, 0, bS, -1, t)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if Q == -1 {
		e = al
		goto b
	}
	if Q^2147483647 < g {
		e = al
		goto b
	}
	if Q != 0 {
		goto h
	}
	bV = i(*B(p.Add(a, u(l2))))
	if bV&1 != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn2573(m, 530751, 309, 493088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a2 = 0
	Fn2574(m, 13, 222, a2, a2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = al
	goto b
C:
	aX = D
	goto D
E:
	aZ = 17
	goto F
G:
	s = f
	goto H
L:
	if 0 <= g {
		goto M
	}
	j = -1
N:
	if j == -1 {
		e = -1
		goto b
	}
	if aj != 0 {
		goto O
	}
	if l1 != 0 {
		bf = j
		goto i
	}
	e = j
	goto b
J:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a1 = bN
	goto K
a:
	return 0
h:
	g = Q + g
	w = w + 1
	goto I
M:
	if s < 31 {
		an = 1
		goto P
	}
	am = s
	a3 = 1
Q:
	a4 = a3 + 1
	if 127 < u(am) {
		am = i(u(am) >> 7)
		a3 = a4
		goto Q
	}
	an = a4
P:
	if k != 2 {
		goto R
	}
	R = an + 3
j:
	if R < g^2147483647 {
		goto S
	}
	a6 = -1
T:
	j = a6
	goto N
R:
	a5 = an + 1
	if u(g) < 128 {
		R = a5
		goto j
	}
	ao = g
	ap = a5
U:
	if ao < 1 {
		R = ap
		goto j
	}
	ao = i(u(ao) >> 8)
	ap = ap + 1
	goto U
S:
	a6 = R + g
	goto T
i:
	if k != 0 {
		goto V
	}
	bg = 0
W:
	bh = aX&192 | bg
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 30 < s {
		goto X
	}
	b4 = bh | s&31
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(b4)
	q = W + 1
Y:
	if k != 2 {
		goto Z
	}
	b7 = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(b7)
	aD = q + 1
k:
	*I(p.Add(a, u(l1))) = aD
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bk = m.T0[b9].(func(*base.Module) i)(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aE
	if aY == aE {
		goto aa
	}
	if c != 0 {
		goto ab
	}
	bl = -1
ac:
	if 1 < bl {
		goto ad
	}
aa:
	x = aE
ae:
	if c != 0 {
		goto af
	}
	bm = -1
ag:
	if bm <= x {
		goto c
	}
	aF = 0
	if c == aF {
		Z = aF
		goto f
	}
	if x < 0 {
		Z = aF
		goto f
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cd <= x {
		Z = 0
		goto f
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+x<<2)), 0, 4)))
	Z = cf
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = Z
	cg = Fn1123(m, d+12, l1, bk, -1, t)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	x = x + 1
	goto ae
O:
	if 0 <= j {
		goto ah
	}
	E = -1
ai:
	if l1 == 0 {
		e = E
		goto b
	}
	if E == -1 {
		e = E
		goto b
	}
	if k != 0 {
		goto aj
	}
	bb = 0
ak:
	bc = D&192 | bb
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 30 < f {
		goto al
	}
	bZ = bc | f&31
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(bZ)
	o = T + 1
am:
	if k != 2 {
		goto an
	}
	b2 = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(b2)
	ay = o + 1
l:
	*I(p.Add(a, u(l1))) = ay
	bf = E
	goto i
ah:
	if f < 31 {
		ar = 1
		goto ao
	}
	aq = f
	a7 = 1
ap:
	a8 = a7 + 1
	if 127 < u(aq) {
		aq = i(u(aq) >> 7)
		a7 = a8
		goto ap
	}
	ar = a8
ao:
	if k != 2 {
		goto aq
	}
	S = ar + 3
m:
	if S < j^2147483647 {
		goto ar
	}
	ba = -1
as:
	E = ba
	goto ai
aq:
	a9 = ar + 1
	if u(j) < 128 {
		S = a9
		goto m
	}
	as = j
	at = a9
at:
	if as < 1 {
		S = at
		goto m
	}
	as = i(u(as) >> 8)
	at = at + 1
	goto at
ar:
	ba = S + j
	goto as
aj:
	bb = 32
	goto ak
al:
	b0 = bc | 31
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(b0)
	au = f
	U = 0
au:
	if 0 < au {
		goto av
	}
	bd = T + U
	av = f
	F = 0
aw:
	if U+F < 1 {
		goto ax
	}
	if F != 0 {
		goto ay
	}
	be = 0
az:
	b1 = av&127 | be
	*B(p.Add(a, base.MemoryEA(m, v(u(bd+F)), 0, 1))) = b(b1)
	av = i(u(av) >> 7)
	F = F + -1
	goto aw
av:
	au = i(u(au) >> 7)
	U = U + 1
	goto au
ax:
	o = bd + 1
	goto am
ay:
	be = -128
	goto az
an:
	if j < 128 {
		goto aA
	}
	G = 0
	aw = j
aB:
	if aw == 0 {
		goto aC
	}
	G = G + 1
	aw = i(u(aw) >> 8)
	goto aB
aA:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(j)
	ay = o + 1
	goto l
aC:
	b3 = G | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(b3)
	ax = j
	V = G
aD:
	if !(V < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(o+V)), 0, 1))) = b(ax)
		ax = i(u(ax) >> 8)
		V = V + -1
		goto aD
	}
	ay = o + G + 1
	goto l
V:
	bg = 32
	goto W
X:
	b5 = bh | 31
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(b5)
	az = s
	X = 0
aE:
	if 0 < az {
		goto aF
	}
	bi = W + X
	aA = s
	J = 0
aG:
	if X+J < 1 {
		goto aH
	}
	if J != 0 {
		goto aI
	}
	bj = 0
aJ:
	b6 = aA&127 | bj
	*B(p.Add(a, base.MemoryEA(m, v(u(bi+J)), 0, 1))) = b(b6)
	aA = i(u(aA) >> 7)
	J = J + -1
	goto aG
aF:
	az = i(u(az) >> 7)
	X = X + 1
	goto aE
aH:
	q = bi + 1
	goto Y
aI:
	bj = -128
	goto aJ
Z:
	if g < 128 {
		goto aK
	}
	K = 0
	aB = g
aL:
	if aB == 0 {
		goto aM
	}
	K = K + 1
	aB = i(u(aB) >> 8)
	goto aL
aK:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(g)
	aD = q + 1
	goto k
aM:
	b8 = K | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(b8)
	aC = g
	Y = K
aN:
	if !(Y < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(q+Y)), 0, 1))) = b(aC)
		aC = i(u(aC) >> 8)
		Y = Y + -1
		goto aN
	}
	aD = q + K + 1
	goto k
ad:
	if c != 0 {
		goto aO
	}
	bn = -1
aP:
	y = Fn3730(m, bn*12, 530751, 414)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	aa = Fn3730(m, g, 530751, 417)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aa != 0 {
		goto aQ
	}
	aS = 0
	goto d
ab:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bl = cb
	goto ac
af:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bm = cc
	goto ag
aO:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bn = ci
	goto aP
aQ:
	*I(p.Add(a, v(u(d))+8)) = aa
	z = 0
	L = y
aR:
	if c != 0 {
		goto aS
	}
	bo = -1
aT:
	if bo <= z {
		goto aU
	}
	aG = 0
	if c == aG {
		ab = aG
		goto g
	}
	if z < 0 {
		ab = aG
		goto g
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cm <= z {
		ab = 0
		goto g
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+z<<2)), 0, 4)))
	ab = co
g:
	cp = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = cp
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ab
	cq = Fn1123(m, d+12, d+8, bk, -1, t)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L+4)), 0, 4))) = cq
	cs = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 4))) = cs
	z = z + 1
	L = L + 12
	goto aR
aU:
	if c != 0 {
		goto aV
	}
	bp = -1
aW:
	Fn9451(m, y, bp, 12, 365)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(d))+8)) = cv
	aH = 0
	ac = y
aX:
	if c != 0 {
		goto aY
	}
	bq = -1
aZ:
	br = *I(p.Add(a, v(u(d))+8))
	if bq <= aH {
		goto a0
	}
	bs = ac + 4
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	if bt == 0 {
		goto a1
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	base.MemoryCopy(m, br, cx, bt)
a1:
	cy = *I(p.Add(a, v(u(d))+8))
	cz = *I(p.Add(a, u(bs)))
	*I(p.Add(a, v(u(d))+8)) = cy + cz
	aH = aH + 1
	ac = ac + 12
	goto aX
aS:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bo = cl
	goto aT
aV:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bp = ct
	goto aW
a0:
	*I(p.Add(a, u(l1))) = br
	if n&4 == 0 {
		aS = aa
		goto d
	}
	aI = y + 8
	ad = 0
a2:
	if c != 0 {
		goto a3
	}
	bu = -1
a4:
	if bu <= ad {
		aS = aa
		goto d
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	cC = Fn4799(m, c, ad, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aI = aI + 12
	ad = ad + 1
	goto a2
aY:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bq = cw
	goto aZ
a3:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bu = cA
	goto a4
z:
	bH = Fn1123(m, C, l1, bv, f, D|t)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bH != 0 {
		e = bH
		goto b
	}
	cX = i(*B(p.Add(a, u(l2))))
	if cX&1 != 0 {
		e = 0
		goto b
	}
	Fn2571(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn2573(m, 530751, 371, 493088)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bI = 0
	Fn2574(m, 13, 222, bI, bI)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto B
A:
	if 0 <= l {
		goto a5
	}
	A = -1
a6:
	if l1 == 0 {
		e = A
		goto b
	}
	if A == -1 {
		e = A
		goto b
	}
	if k != 0 {
		goto a7
	}
	bC = 0
a8:
	bD = D&192 | bC
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 30 < f {
		goto a9
	}
	cL = bD | f&31
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(cL)
	r = af + 1
ba:
	if k != 2 {
		goto bb
	}
	cO = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(cO)
	aR = r + 1
n:
	*I(p.Add(a, u(l1))) = aR
	cQ = *I(p.Add(a, v(u(l2))+16))
	cR = m.T0[cQ].(func(*base.Module) i)(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn1123(m, C, l1, cR, -1, t)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if ai == 0 {
		e = A
		goto b
	}
	cV = 0
	bG = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 2))) = h(cV)
	*I(p.Add(a, u(l1))) = bG + 2
	e = A
	goto b
a5:
	if f < 31 {
		aK = 1
		goto bc
	}
	aJ = f
	by = 1
bd:
	bz = by + 1
	if 127 < u(aJ) {
		aJ = i(u(aJ) >> 7)
		by = bz
		goto bd
	}
	aK = bz
bc:
	if k != 2 {
		goto be
	}
	ae = aK + 3
o:
	if ae < l^2147483647 {
		goto bf
	}
	bB = -1
bg:
	A = bB
	goto a6
be:
	bA = aK + 1
	if u(l) < 128 {
		ae = bA
		goto o
	}
	aL = l
	aM = bA
bh:
	if aL < 1 {
		ae = aM
		goto o
	}
	aL = i(u(aL) >> 8)
	aM = aM + 1
	goto bh
bf:
	bB = ae + l
	goto bg
a7:
	bC = 32
	goto a8
a9:
	cM = bD | 31
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(cM)
	aN = f
	ag = 0
bi:
	if 0 < aN {
		goto bj
	}
	bE = af + ag
	aO = f
	N = 0
bk:
	if ag+N < 1 {
		goto bl
	}
	if N != 0 {
		goto bm
	}
	bF = 0
bn:
	cN = aO&127 | bF
	*B(p.Add(a, base.MemoryEA(m, v(u(bE+N)), 0, 1))) = b(cN)
	aO = i(u(aO) >> 7)
	N = N + -1
	goto bk
bj:
	aN = i(u(aN) >> 7)
	ag = ag + 1
	goto bi
bl:
	r = bE + 1
	goto ba
bm:
	bF = -128
	goto bn
bb:
	if l < 128 {
		goto bo
	}
	O = 0
	aP = l
bp:
	if aP == 0 {
		goto bq
	}
	O = O + 1
	aP = i(u(aP) >> 8)
	goto bp
bo:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(l)
	aR = r + 1
	goto n
bq:
	cP = O | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(cP)
	aQ = l
	ah = O
br:
	if !(ah < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(r+ah)), 0, 1))) = b(aQ)
		aQ = i(u(aQ) >> 8)
		ah = ah + -1
		goto br
	}
	aR = r + O + 1
	goto n
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ak, b, e, al, am, g, E, F, an, ao, q, ap, aq, ar, as, at i
	var G, au, av, aw, ax, H, ay, az, aA, J, aB, K, r, j, L, N i
	var O, aC, aD, aE, aF, s, P, Q, aG, aH, aI, aJ, aK, aL, aM, k i
	var aN, aO, aP, aQ, R, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var T, a2, a3, t, w, a4, U, a5, x, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, l, n, bi, V, h, W, y, bj, X, Y, Z i
	var aa, z, A, o, d, bk, bl, bm, bn, ab, bo, C, ac, ad, bp, bq i
	var ae, D, br, bs, bt, bu, bv, bw, bx, by, af, bz, bA, ag, bB, bC i
	var bD, ah, bE, bF, bG, bH, bI, bJ, bK, bL, ai, bM, bN, bO, bP, bQ i
	var bR, f, bS, bT, bU, bV, bW, bX, aj, bY, bZ, b0, b1, c i
	_, _ = bg, bC
	ak = m.G0
	b = ak - 192
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if e != 0 {
		goto q
	}
	g = 0
r:
	E = i(*S(p.Add(a, u(l3))))
	F = E & 255
	if F != 0 {
		goto s
	}
	an = *I(p.Add(a, v(u(l3))+4))
	if an == 1 {
		goto g
	}
s:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ao != 0 {
		goto t
	}
	q = 1
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	if ap&q == 0 {
		c = q
		goto c
	}
	if l6 != 0 {
		goto u
	}
	aq = Fn4284(m, l0, l2, l4, l5, l7)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
u:
	as = Fn1278(m, l0, 1861826)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		goto b
	}
	c = q
c:
	m.G0 = b + 192
	return c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l7
	*I(p.Add(a, v(u(b))+100)) = l0
	*I(p.Add(a, v(u(b))+104)) = l2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e+al&8)), 16, 4)))
	g = am
	goto r
b:
	c = 0
	goto c
d:
	c = 1
	goto c
h:
	if o == 5 {
		goto v
	}
	if A == 0 {
		goto w
	}
	bk = Fn1278(m, l0, A)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 1 {
		goto b
	}
	bm = Fn1278(m, l0, 1028868)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm < 1 {
		goto b
	}
w:
	switch o + -1 {
	case 0:
		goto x
	case 1, 9:
		goto y
	case 2, 3:
		goto z
	case 4, 6, 7, 8, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21:
		goto A
	case 5:
		goto B
	case 15, 16:
		goto i
	case 22:
		goto C
	case 23:
		goto D
	default:
	}
	if o == -3 {
		goto i
	}
A:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	bQ = Fn4277(m, l0, d, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = bQ
e:
	if f == 0 {
		goto b
	}
	bS = Fn1278(m, l0, 9359890)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if 1 <= bS {
		goto d
	}
	c = 0
	goto c
j:
	z = Y
	A = 0
	o = Z
	d = aa
	goto h
k:
	if h&-9 == 258 {
		goto E
	}
	y = h
F:
	if 30 < u(y) {
		X = 1426752
		goto G
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 9583328, 4)))
	X = bj
G:
	z = V
	A = X
	o = h
	d = W
	goto h
f:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	if bi&8 == 0 {
		Y = l1
		Z = l
		aa = n
		goto j
	}
	V = l1
	h = l
	W = n
	goto k
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = E
	bg = Fn1302(m, l0, 1573141, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
I:
	if l6 != 0 {
		goto J
	}
	aV = Fn4284(m, l0, l2, l4, l5, l7)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto b
	}
J:
	if l4|l5 == 0 {
		goto l
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	if aX&2 == 0 {
		goto K
	}
	aY = Fn1278(m, l0, 1555716)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 1 {
		goto b
	}
l:
	if g == 0 {
		goto L
	}
	T = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, 8, l1, l3, b+100)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	switch T {
	case 0:
		c = T
		goto c
	default:
	case 2:
		goto d
	}
L:
	a3 = *I(p.Add(a, v(u(l3))+8))
	t = 0
	w = a3
M:
	a4 = *I(p.Add(a, v(u(l3))+12))
	if a4 <= t {
		goto N
	}
	U = 0
	a5 = *I(p.Add(a, u(l1)))
	x = Fn1195(m, a5, w, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if x == 0 {
		c = U
		goto c
	}
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	a9 = Fn4285(m, l0, a7+a8, l2+2, x, l7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		c = U
		goto c
	}
	t = t + 1
	w = w + 20
	goto M
O:
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, v(u(l3))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aL+aM)), 0, 4)))
	if k < 0 {
		goto P
	}
	aN = *I(p.Add(a, v(u(l3))+12))
	if k < aN {
		goto Q
	}
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = k
	aO = Fn1302(m, l0, 1572358, b+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = base.B2i32(0 < aO)
	goto c
R:
	if l6 != 0 {
		s = e
		goto S
	}
	aD = Fn4284(m, l0, l2, l4, l5, l7)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l3))+16))
	s = aF
S:
	if s == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if P == 0 {
		goto m
	}
	Q = m.T0[P].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, 9359917, l7)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	switch Q {
	case 0:
		c = Q
		goto c
	default:
		goto d
	case 2:
		goto T
	}
n:
	aw = Fn4284(m, l0, l2, l4, l5, l7)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	if e == 0 {
		goto o
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if H == 0 {
		goto o
	}
	ay = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l3, l2, l7)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto d
	}
	c = 0
	goto c
g:
	G = *I(p.Add(a, v(u(l3))+8))
	if G == 0 {
		goto n
	}
	au = Fn4285(m, l0, l1, l2, G, l7)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto d
t:
	switch F {
	case 0:
		goto g
	case 1, 6:
		goto I
	case 2:
		goto O
	default:
		goto H
	case 4:
		goto R
	case 5:
		goto n
	}
a:
	return 0
o:
	aA = i(*B(p.Add(a, u(l3))))
	if aA == 5 {
		J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
		l = aB & -257
		n = J
		goto f
	}
	K = 1
	r = *I(p.Add(a, v(u(l3))+4))
	if r == K {
		l = K
		n = 0
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != -4 {
		l = r
		n = j
		goto f
	}
	L = j + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	O = *I(p.Add(a, u(j)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	if aC&16 == 0 {
		V = L
		h = O
		W = N
		goto k
	}
	Y = L
	Z = O
	aa = N
	goto j
m:
	if l5 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l5
	aJ = Fn1302(m, l0, 1561934, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 1 {
		goto b
	}
	goto d
T:
	aH = Fn1278(m, l0, 9359890)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 1 {
		goto b
	}
	goto d
Q:
	aQ = *I(p.Add(a, v(u(l3))+8))
	R = aQ + k*20
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aT = Fn4285(m, l0, aR+aS, l2, R, l7)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto b
	}
	goto d
K:
	a0 = Fn1278(m, l0, 9359890)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 1 {
		goto b
	}
	goto l
N:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	if bb&2 == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = 9359917
	*I(p.Add(a, v(u(b))+80)) = l2
	bc = Fn1302(m, l0, 1555686, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = 0
		goto c
	}
U:
	if g == 0 {
		goto d
	}
	be = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, 9, l1, l3, b+100)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto b
	}
	goto d
E:
	y = h & 10
	goto F
i:
	bW = Fn1278(m, l0, 9359890)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 1 {
		c = 0
		goto c
	}
	aj = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bZ = *I(p.Add(a, u(d)))
	b0 = Fn4271(m, l0, bY, bZ, l2, aj)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 < 1 {
		c = aj
		goto c
	}
	goto d
v:
	bU = Fn1278(m, l0, 1574286)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU < 1 {
		c = 0
		goto c
	}
	goto d
z:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bG != 3 {
		goto V
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = bH & 7
	bI = Fn1302(m, l0, 9330850, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI < 1 {
		goto b
	}
p:
	ai = *I(p.Add(a, u(d)))
	if ai < 1 {
		goto d
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bN = Fn1257(m, l0, bM, ai, l2+2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 1 <= bN {
		goto d
	}
	c = 0
	goto c
B:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bz = Fn4149(m, af)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ag = Fn4141(m, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn4148(m, b+112, 80, af, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ag != 0 {
		goto W
	}
	ah = 9359917
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = b + 112
	bE = Fn1302(m, l0, 1422313, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = base.B2i32(0 < bE)
	goto e
D:
	bx = Fn1037(m, l0, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto e
C:
	bv = Fn1054(m, l0, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = bv
	goto e
y:
	ae = 0
	D = Fn5298(m, ae, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if D == 0 {
		c = ae
		goto c
	}
	bs = Fn1278(m, l0, D)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn3734(m, D, 524952, 398)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	f = base.B2i32(0 < bs)
	goto e
x:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ab != -1 {
		C = ab
		goto Y
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	C = bo
Y:
	if C != 0 {
		goto Z
	}
	ac = 919137
aa:
	if C == -1 {
		goto ab
	}
	ad = ac
ac:
	bp = Fn1278(m, l0, ad)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = base.B2i32(0 < bp)
	goto e
Z:
	ac = 912091
	goto aa
ab:
	ad = 776442
	goto ac
W:
	ah = ag
	goto X
V:
	bK = Fn1278(m, l0, 9359890)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK < 1 {
		goto b
	}
	goto p
	goto p
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, y, b, j, o, z, A, C, D, E, q, k, F, e, l, G i
	var r, H, J, K, L, s, d, c, N, t, O, P, n, Q, R, S i
	var f, T, U, V, w, W, X, x, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, g i
	h = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if o&128 == h {
		q = h
		k = o
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	A = m.T0[z].(func(*base.Module) i)(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	q = E
	k = D
f:
	if k&64 != 0 {
		e = h
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	e = F
g:
	if j&4096 == 0 {
		l = l1
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	l = b + 76
h:
	if j&6 == 0 {
		goto i
	}
	if e == 0 {
		goto c
	}
	if k&4 == 0 {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = G
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l2
	if j&2 != 0 {
		goto k
	}
	r = 950108
l:
	*I(p.Add(a, v(u(b))+56)) = r
	H = Fn1302(m, l0, 1555692, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 <= H {
		goto c
	}
b:
	g = 0
d:
	m.G0 = b + 80
	return g
a:
	return 0
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	ae = m.T0[ad].(func(*base.Module) i)(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn4283(m, l0, l, l2, ae, e, q, 0, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
	goto d
c:
	s = l2 + 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = 0
m:
	if d != 0 {
		goto n
	}
	t = -1
o:
	if t <= c {
		goto p
	}
	if c == 0 {
		goto q
	}
	O = Fn1278(m, l0, 9359890)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto b
	}
q:
	n = 0
	if d == n {
		f = n
		goto e
	}
	if c < 0 {
		f = n
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Q <= c {
		f = 0
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+c<<2)), 0, 4)))
	f = S
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	U = m.T0[T].(func(*base.Module) i)(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	W = Fn4283(m, l0, b+72, s, U, w, w, 1, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = 0
		goto d
	}
	c = c + 1
	goto m
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = e
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l2
	K = Fn1302(m, l0, 9324965, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		goto b
	}
	goto c
k:
	r = 785449
	goto l
p:
	if c != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = s
	if d != 0 {
		goto s
	}
	x = 776447
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = x
	Y = Fn1302(m, l0, 1861226, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto b
	}
r:
	aa = i(*B(p.Add(a, u(l4))))
	if aa&2 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l2
	ab = Fn1302(m, l0, 1555686, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		goto b
	}
u:
	g = 1
	goto d
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = N
	goto o
s:
	x = 748977
	goto t
}
func Fn12377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, c, ai, aj, a8, a9, ak, D, ba, al, bb, bc, bd, E, am, be i
	var an, ao, bf, bg, ap, bh, bi, bj, aq, bk, bl, bm, bn, ar, bo, bp i
	var as, bq, at, br, bs, au, av, bt, aw, ax, ay, bu, bv, F, bw, G i
	var az, t, bx, K, o, by, aA, L, aB, N, O, P, bz, Q, aC, R i
	var aD, S, aE, aF, aG, bA, aH, T, U, V, bB, bC, aI, bD, bE, l i
	var bF, bG, bH, bI, w, bJ, W, bK, bL, bM, d, aJ, aK, X, x, aL i
	var y, bN, Y, bO, bP, bQ, e, aM, Z, aN, bR, bS, bT, bU, bV, bW i
	var aO, bX, bY, bZ, aP, b0, b1, z, b2, aQ, b3, b4, aa, aR, aS, aT i
	var b5, b6, b7, b8, aU, n, aV, b9, ab, ca, q, ac, cb, cc, ad, g i
	var aW, aX, cd, ce, aY, aZ, a0, cf, a1, cg, ch, ci, cj, ck, ae, a2 i
	var cl, cm, a3, cn, co, a4, cp, cq, cr, cs, ct, af, cu, a5, cv, cw i
	var ag, cx, cy, cz, cA, cB, A, C i
	var cC, f, r, a6, s, ah, cD j
	_, _, _, _, _, _, _ = bb, bc, bk, bl, bx, cv, cw
	a7 = m.G0
	c = a7 - 64
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	aj = *I(p.Add(a, v(u(l1))+1024))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1022, 1))))
	if a8&2 == 0 {
		goto m
	}
	a9 = *I(p.Add(a, v(u(aj))+4))
	if a9 != 102 {
		goto n
	}
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 36, 4)))
	if D == 0 {
		E = ak
		goto o
	}
	ba = *I(p.Add(a, v(u(l1))+v(k[0])))
	if D == ba {
		goto p
	}
	al = l1 + 3240
	bb = Fn9546(m, al)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[0]))) = D
	bc = Fn9550(m, al)
	a = m.M
p:
	bd = *I(p.Add(a, v(u(l0))+160))
	E = bd
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+48)) = 9975944
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(am)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = be
	if am != 1 {
		goto q
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if an == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+52)) = an
r:
	*I(p.Add(a, v(u(l1))+v(k[1]))) = c + 48
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	ap = 0
	bh = Fn15145(m, l1, 262144, bf, bg, ap, ap)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto s
	}
	bj = *I(p.Add(a, v(u(l1))+v(k[0])))
	if ai == bj {
		goto t
	}
	aq = l1 + 3240
	bk = Fn9546(m, aq)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[0]))) = ai
	bl = Fn9550(m, aq)
	a = m.M
t:
	as = 1
	bq = i(*B(p.Add(a, v(u(c))+44)))
	if bq != as {
		goto u
	}
	at = *I(p.Add(a, v(u(c))+40))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6944, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	*I(p.Add(a, v(u(at))+v(k[1]))) = bs
u:
	if bh != 0 {
		C = as
		goto e
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+48)) = 9975944
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(av)
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = bt
	if av != 1 {
		goto v
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if aw == 0 {
		goto w
	}
	*I(p.Add(a, v(u(c))+52)) = aw
w:
	*I(p.Add(a, v(u(l1))+v(k[1]))) = c + 48
v:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6348, 4)))
	if ax != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 0
y:
	G = *I(p.Add(a, v(u(l0))+164))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	t = *I(p.Add(a, v(u(G))+12))
	if t == 0 {
		goto h
	}
	bx = 10776204
	K = *I(p.Add(a, v(u(G))+8))
	o = 0
	by = *I(p.Add(a, base.MemoryEA(m, 10776204, 4, 4)))
	if u(by) <= u(t+-1) {
		l = o
		goto c
	}
	aA = *I(p.Add(a, k[2]))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aA+t<<2+-4)), 0, 4)))
	aB = L & 255
	if aB != 0 {
		goto z
	}
	S = K
	aE = L
A:
	aF = i(u(aE) >> 16)
	if aF == 823 {
		l = o
		goto c
	}
	aG = aF << 4
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 10793792, 4)))
	aH = S - K
	T = S
	U = t - aH
	V = bA + aH
B:
	if U != 0 {
		goto C
	}
	l = aG + 10793792
c:
	if l == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+32)) = az
	Fn52178(m, 1630, 0, c+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
D:
	z = 1
f:
	b2 = i(*B(p.Add(a, v(u(c))+44)))
	if b2 != 1 {
		goto E
	}
	aQ = *I(p.Add(a, v(u(c))+40))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 6944, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	*I(p.Add(a, v(u(aQ))+v(k[1]))) = b4
E:
	if z != 0 {
		goto d
	}
	aa = *I(p.Add(a, v(u(l0))+128))
	aR = *I(p.Add(a, v(u(l0))+168))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 1340, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 4)))
	if aa == aT {
		goto F
	}
	b5 = *I(p.Add(a, v(u(aR))+240))
	*I(p.Add(a, v(u(c))+12)) = aa
	*I(p.Add(a, v(u(c))+8)) = aT
	*I(p.Add(a, v(u(c))+4)) = b5
	*I(p.Add(a, u(c))) = 849189
	Fn52178(m, 1318, 0, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
d:
	C = 1
e:
	m.G0 = c + 64
	return C
s:
	bm = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bn != 1 {
		goto G
	}
	ar = *I(p.Add(a, v(u(c))+40))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 6944, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	*I(p.Add(a, v(u(ar))+v(k[1]))) = bp
G:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
a:
	return 0
H:
	*I(p.Add(a, v(u(l0))+172)) = aO
	z = base.B2i32(aO == 0)
	goto f
b:
	bY = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bZ != 1 {
		goto I
	}
	aP = *I(p.Add(a, v(u(c))+40))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 6944, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	*I(p.Add(a, v(u(aP))+v(k[1]))) = b1
I:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
J:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 216, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(bI)
	w = *I(p.Add(a, v(u(l1))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	W = *I(p.Add(a, v(u(w))+4))
	if u(bJ-W) < 1840 {
		goto K
	}
	*I(p.Add(a, v(u(w))+4)) = W + 1840
	d = W
L:
	aJ = 1
	if d == 0 {
		z = aJ
		goto f
	}
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))) = b(aK)
	*I(p.Add(a, v(u(d))+96)) = aK
	*J(p.Add(a, v(u(d))+88)) = 0
	base.MemoryFill(m, d, i(0), i(84))
	base.MemoryFill(m, d+104, i(0), i(84))
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1724, 4))) = X
	*H(p.Add(a, v(u(d))+204)) = h(X)
	*I(p.Add(a, v(u(d))+200)) = X
	*J(p.Add(a, v(u(d))+192)) = -1
	base.MemoryFill(m, d+208, i(0), i(1514))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 8))) = f
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1752)), 0, 1))) = b(x)
	*J(p.Add(a, v(u(d))+1744)) = f
	*J(p.Add(a, v(u(d))+1736)) = 2199023256064
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1772)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1780)), 0, 1))) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1784, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1792)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1797)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1808, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1816)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1824)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1832)), 0, 1))) = b(x)
	aL = 18399584
	*I(p.Add(a, v(u(d))+1728)) = aL
	*I(p.Add(a, v(u(d))+1732)) = aL
	*I(p.Add(a, v(u(d))+1760)) = x
	*I(p.Add(a, v(u(d))+1756)) = 4192
	y = *I(p.Add(a, v(u(l1))+12))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Y = *I(p.Add(a, v(u(y))+4))
	if u(bN-Y) < 592 {
		goto M
	}
	*I(p.Add(a, v(u(y))+4)) = Y + 592
	e = Y
N:
	if e == 0 {
		z = aJ
		goto f
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = r
	*J(p.Add(a, v(u(e))+20)) = 2199023256064
	aM = 18399584
	*I(p.Add(a, v(u(e))+16)) = aM
	*I(p.Add(a, v(u(e))+12)) = aM
	Z = 0
	*I(p.Add(a, v(u(e))+8)) = Z
	*J(p.Add(a, u(e))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = r
	*I(p.Add(a, v(u(e))+40)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 1))) = b(Z)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = r
	base.MemoryFill(m, e+96, i(0), i(69))
	base.MemoryFill(m, e+168, i(0), i(68))
	a6 = *J(p.Add(a, base.MemoryEA(m, 0, 9912664, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 8))) = a6
	*J(p.Add(a, v(u(e))+236)) = a6
	base.MemoryFill(m, e+256, i(0), i(137))
	base.MemoryFill(m, e+396, i(0), i(65))
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+480)), 0, 1))) = b(aN)
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+472)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 464, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e+496)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e+504)), 0, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(e+512)), 0, 1))) = b(aN)
	base.MemoryFill(m, e+516, i(0), i(69))
	*I(p.Add(a, v(u(d))+232)) = 9359917
	*I(p.Add(a, u(d))) = e
	bR = i(*B(p.Add(a, v(u(l0))+105)))
	if bR != 1 {
		goto O
	}
	bS = 1
	*B(p.Add(a, v(u(d))+1688)) = b(bS)
O:
	bT = 1
	*B(p.Add(a, v(u(d))+1691)) = b(bT)
	*I(p.Add(a, v(u(d))+44)) = l1
	ah = *J(p.Add(a, k[3]))
	*J(p.Add(a, v(u(e))+204)) = ah
	*J(p.Add(a, v(u(e))+196)) = ah
	*J(p.Add(a, v(u(e))+188)) = ah
	bU = *I(p.Add(a, v(u(l0))+168))
	bV = *I(p.Add(a, v(u(l0))+80))
	bW = *I(p.Add(a, v(u(l0))+56))
	aO = Fn23216(m, bU, l1, bV, bW, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto H
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 20, 4)))
	F = Fn23186(m, ax, bu, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = F
	if F != 0 {
		goto J
	}
	goto y
h:
	*I(p.Add(a, v(u(c))+20)) = az
	*I(p.Add(a, v(u(c))+16)) = 849189
	Fn52178(m, 1305, 0, c+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	goto D
z:
	N = K
	O = L
	P = aB
P:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 10806960, 1))))
	if u(Q) < u(P) {
		l = o
		goto c
	}
	if u(i(u(O)>>8)&255) < u(Q) {
		l = o
		goto c
	}
	aC = N + 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aA+(i(u(O)>>16)-P+Q)<<2)), 0, 4)))
	aD = R & 255
	if aD != 0 {
		N = aC
		O = R
		P = aD
		goto P
	}
	S = aC
	aE = R
	goto A
Q:
	l = o
	goto c
C:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aI = 1
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 10806960, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 10806960, 1))))
	if bD == bE {
		T = T + aI
		U = U + -1
		V = V + aI
		goto B
	}
	goto Q
K:
	bK = Fn52150(m, w, 1840)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		d = bK
		goto L
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bO = Fn52150(m, y, 592)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		e = bO
		goto N
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if ag == 0 {
		goto R
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 240, 4)))
	m.T0[cy].(func(*base.Module, i))(m, ag)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(l0))+172))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cB)), 44, 4))) = 0
R:
	A = 0
	*I(p.Add(a, v(u(l0))+112)) = A
	*I(p.Add(a, v(u(l0))+84)) = A
	*I(p.Add(a, v(u(l0))+168)) = A
	C = A
	goto e
S:
	af = *I(p.Add(a, v(u(c))+40))
	if af == 0 {
		goto g
	}
	cu = *I(p.Add(a, v(u(l1))+v(k[0])))
	if af == cu {
		goto T
	}
	a5 = l1 + 3240
	cv = Fn9546(m, a5)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[0]))) = af
	cw = Fn9550(m, a5)
	a = m.M
T:
	goto g
F:
	b7 = Fn12002(m, l0, l1, aa)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto d
	}
	aU = *I(p.Add(a, v(u(l0))+128))
	if aU == 0 {
		goto U
	}
	n = 0
	aV = aU
V:
	b9 = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b9+n<<2)), 0, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 98, 1))))
	if ca != 243 {
		ae = aV
		goto W
	}
	q = aS
X:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if u(n) < u(ac) {
		goto i
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if u(cb+ac) <= u(n) {
		goto i
	}
	cc = *I(p.Add(a, v(u(q))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(cc+(n-ac)<<2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	switch g + -245 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9:
		goto Y
	case 1:
		goto j
	default:
	}
	if 15 < u(g) {
		goto k
	}
	if i(1)<<(uint(g)%32)&831 != 0 {
		goto j
	}
	if g != 15 {
		goto k
	}
Y:
	*I(p.Add(a, v(u(c))+56)) = 4
	aW = 0
	*I(p.Add(a, v(u(c))+48)) = aW
	*B(p.Add(a, v(u(c))+44)) = b(aW)
	*I(p.Add(a, v(u(c))+40)) = g
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 84, 4)))
	*I(p.Add(a, v(u(c))+52)) = aX
	aZ = aX + 12
Z:
	a0 = 1
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if cf&4096 != 0 {
		goto aa
	}
	a1 = 3
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = a1
	cg = *I(p.Add(a, u(ab)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 56, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i, i) i)(m, ab, l1, c+40)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		C = a0
		goto e
	}
	ck = *I(p.Add(a, v(u(l0))+128))
	ae = ck
W:
	a2 = n + 1
	if u(a2) < u(ae) {
		n = a2
		aV = ae
		goto V
	}
U:
	cl = *I(p.Add(a, v(u(l1))+1024))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 1022, 1))))
	if cm&2 == 0 {
		goto g
	}
	a3 = *I(p.Add(a, v(u(l0))+168))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 252, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 260, 4)))
	a4 = 0
	cp = Fn15145(m, l1, 262144, cn, co, a4, a4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto d
	}
	cr = *I(p.Add(a, v(u(l0))+168))
	cs = Fn23224(m, cr, l1, c+40)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto S
	}
	goto d
l:
	*I(p.Add(a, v(u(c))+52)) = 15078284
	aZ = 15078296
	goto Z
k:
	*I(p.Add(a, v(u(c))+56)) = 5
	aY = 0
	*I(p.Add(a, v(u(c))+48)) = aY
	*B(p.Add(a, v(u(c))+44)) = b(aY)
	*I(p.Add(a, v(u(c))+40)) = g
	goto l
j:
	*I(p.Add(a, v(u(c))+56)) = 5
	*I(p.Add(a, v(u(c))+48)) = 0
	*I(p.Add(a, v(u(c))+40)) = g
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 106, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(ce)
	goto l
i:
	cd = *I(p.Add(a, v(u(q))+12))
	q = cd
	goto X
aa:
	a1 = a0
	goto ab
}
func Fn15166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, c, aB, aC, aD, aa, by, aE, aF, bz, bA, bB, bC, bD, bE, aG i
	var bF, aH, bG, bH, bI, bJ, bK, ab, ac, o, ad, F, G, bL, bM, bN i
	var bO, d, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, b4, b5, b6, b7, b8, b9, ca, aI, aJ, cb, aK, aL, cc, cd, ce i
	var cf, e, cg, ch, ci, aM, cj, ck, ae, af, H, aN, ag, cl, aO, cm i
	var aP, aQ, cn, co, aR, cp, cq, cr, aS, cs, ct, cu, cv, cw, cx, cy i
	var cz, cA, cB, cC, cD, cE, cF, cG, s, t, w, K, aT, aU, cH, cI i
	var L, aV, cJ, q, cK, aW, cL, cM, cN, cO, ah, ai, h, aX, aY, cP i
	var cQ, x, cR, cS, cT, cU, cV, aj, ak, N, aZ, al, cW, a0, cX, a1 i
	var a2, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, f, c9, a3, da i
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq i
	var dr, ds, dt, du, a4, am, dv, a5, a6, dw, dx, dy, dz, dA, dB, dC i
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS i
	var dT, dU, dV, dW, dX, dY, a7, an, dZ, a8, a9, ba, ao, d0, bb, bc i
	var d1, d2, d3, d4, g, d5, d6, d7, d8, d9, n, ea, eb, y, ec, z i
	var O, P, l, Q, ed, A, bd, be, ee, C, bf, R, ef, ap, T, eg i
	var aq, eh, ar, as, V, ei, W, ej, at, bg, ek, el, em, en, eo, ep i
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF i
	var eG, eH, eI, X, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU i
	var eV, eW, eX, eY, bh, bi, Y, D, bj, au, eZ, bk, e0, av, bl, e1 i
	var e2, Z, E, bm, aw, e3, bn, e4, ax, bo, e5, e6, e7, e8, e9, fa i
	var ay, bp, fb, fc, fd, fe, r, ff, bq, fg, az, fh, fi, aA, br, bs i
	var fj, fk, fl, fm, fn, bt, fo, fp, fq, bu, fr, bv, fs, ft, fu, fv j
	var bw, fw j
	_, _ = by, em
	bx = m.G0
	c = bx - 12224
	m.G0 = c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	aC = 1
	*I(p.Add(a, v(u(l0))+v(k[4]))) = aC
	aD = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = aC
	aa = 0
t:
	by = Fn12388(m, c+176+aa)
	a = m.M
	aE = aa + 1200
	if aE != 12000 {
		aa = aE
		goto t
	}
	aF = Fn16234(m, l0, c+176, c+175)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if aF == 0 {
		goto u
	}
	aA = base.B2i32(aF != 1)
g:
	*I(p.Add(a, v(u(l0))+1640)) = aD
	if aB != 2 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+v(k[4]))) = 2
v:
	m.G0 = c + 12224
	return aA
b:
	fi = i(m.ExcTag)
	fw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = aD
	if aB != 2 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
w:
	{
		m.ExcTag = u(fi)
		m.ExcVals[0] = v(fw)
		m.ExcPending = 1
	}
	return 0
u:
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(bA)
	*I(p.Add(a, v(u(c))+164)) = 2
	*I(p.Add(a, v(u(c))+160)) = l0
	bB = Fn15792(m, c+160, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	if bB != 0 {
		goto x
	}
	Fn16220(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
y:
	ay = 1
	bp = 0
z:
	fb = i(*B(p.Add(a, v(u(c))+168)))
	if fb != 1 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12180, 4))) = 9969724
	fc = *I(p.Add(a, v(u(c))+160))
	Fn15035(m, fc+776, c+12180)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto B
	}
A:
	if ay|bp != 0 {
		aA = ay
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if u(ff+-3) < 2 {
		goto C
	}
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 608, 8))) = bw
	bq = 0
	*I(p.Add(a, v(u(r))+588)) = bq
	*B(p.Add(a, v(u(r))+76)) = b(bq)
	*I(p.Add(a, v(u(r))+72)) = 1
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 628, 4)))
	*I(p.Add(a, v(u(r))+624)) = fg
	*J(p.Add(a, base.MemoryEA(m, v(u(r+616)), 0, 8))) = bw
C:
	az = 0
	Fn16222(m, l0, 44, l1, az, az)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	aA = az
	goto g
c:
	e6 = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if e7 != 1 {
		goto D
	}
	*I(p.Add(a, v(u(c))+136)) = 9969724
	e8 = *I(p.Add(a, v(u(c))+160))
	Fn15035(m, e8+776, c+136)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(e6)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto b
x:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+148)) = bE
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+156)) = aG
	bF = *I(p.Add(a, v(u(l1))+4))
	if aG != 0 {
		goto F
	}
	aH = c + 148
G:
	*I(p.Add(a, v(u(c))+152)) = aH
	bG = Fn15059(m, l0, c+148)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	if bG == 0 {
		goto H
	}
	Fn16220(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	goto y
F:
	aH = bF
	goto G
H:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7476, 4)))
	*I(p.Add(a, v(u(c))+144)) = 0
	*J(p.Add(a, v(u(c))+136)) = 0
	Fn15062(m, c+136)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ab = l2
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if o == 0 {
		goto I
	}
	ad = *I(p.Add(a, v(u(c))+136))
	F = *I(p.Add(a, v(u(c))+140))
	if ad == F {
		aK = ad
		aL = F
		goto J
	}
	G = ad
K:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	d = Fn15509(m, c+12180, bL, bM, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn15110(m, G, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto L
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < b2 {
		goto M
	}
	b3 = *I(p.Add(a, v(u(d))+24))
	b4 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
M:
	b5 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < b5 {
		goto N
	}
	b6 = *I(p.Add(a, v(u(d))+12))
	b7 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
N:
	b8 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < b8 {
		goto O
	}
	b9 = *I(p.Add(a, u(d)))
	ca = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
O:
	if bQ != 0 {
		aJ = G
		goto P
	}
	aI = G + 36
	if aI != F {
		G = aI
		goto K
	}
	aJ = F
P:
	cb = *I(p.Add(a, v(u(c))+140))
	aK = aJ
	aL = cb
J:
	if aK == aL {
		ab = ac
		goto h
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	e = Fn15509(m, c+12180, cc, cd, ce, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+120)) = 0
	Fn15514(m, e, c+120)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	ci = *I(p.Add(a, v(u(l0))+1024))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 1024, 1))))
	if aM != 1 {
		goto Q
	}
	cj = *I(p.Add(a, v(u(l0))+1756))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 52, 4)))
	ae = 3628
	af = 0
	H = -40
R:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[5]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[6]))), 0, 4)))
	if ae < ag {
		goto i
	}
	if aN+ag <= ae {
		goto i
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 4)))
	aO = 2
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+(ae-ag)<<(uint(aO)%32)+af<<(uint(aO)%32))), 0, 4)))
	aQ = cm
S:
	cn = *I(p.Add(a, v(u(c))+120))
	co = i(*S(p.Add(a, v(u(c))+131)))
	if co < 0 {
		goto T
	}
	aR = c + 120
U:
	*I(p.Add(a, u(c))) = aR
	Fn25222(m, l0, 1, 3628, aQ, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto e
	}
V:
	eN = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < eN {
		goto W
	}
	eO = *I(p.Add(a, v(u(c))+120))
	eP = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, eO, eP&2147483647)
	a = m.M
W:
	eQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < eQ {
		goto X
	}
	eR = *I(p.Add(a, v(u(e))+24))
	eS = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, eR, eS&2147483647)
	a = m.M
X:
	eT = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < eT {
		goto Y
	}
	eU = *I(p.Add(a, v(u(e))+12))
	eV = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, eU, eV&2147483647)
	a = m.M
Y:
	eW = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < eW {
		goto Z
	}
	eX = *I(p.Add(a, u(e)))
	eY = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, eX, eY&2147483647)
	a = m.M
Z:
	if aM != 0 {
		ab = ac
		goto h
	}
	bh = 0
aa:
	bi = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12180, 4))) = c + 136
	bs = c + i(k[7])
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if D == bi {
		goto ab
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if D == bj {
		av = D
		bl = Y
		goto ac
	}
	au = bj + -36
ad:
	eZ = Fn15513(m, au)
	a = m.M
	if D != eZ {
		au = au + -36
		goto ad
	}
	bk = *I(p.Add(a, u(bs)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	av = e0
	bl = bk
ac:
	*I(p.Add(a, v(u(Y))+4)) = D
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	Fn9018(m, av, e1-av)
	a = m.M
ab:
	ay = base.B2i32(o != bi)
	bp = bh
	goto z
a:
	e2 = i(m.ExcTag)
	fu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12176, 4))) = c + 136
	br = c + i(k[8])
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if E == 0 {
		goto ae
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if E == bm {
		ax = E
		bo = Z
		goto af
	}
	aw = bm + -36
ag:
	e3 = Fn15513(m, aw)
	a = m.M
	if E != e3 {
		aw = aw + -36
		goto ag
	}
	bn = *I(p.Add(a, u(br)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	ax = e4
	bo = bn
af:
	*I(p.Add(a, v(u(Z))+4)) = E
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	Fn9018(m, ax, e5-ax)
	a = m.M
ae:
	{
		m.ExcTag = u(e2)
		m.ExcVals[0] = v(fu)
		m.ExcPending = 1
	}
	goto c
I:
	s = 0
	t = l1
d:
	if s&1 != 0 {
		goto j
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if K == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aT != 0 {
		L = K
		aV = aT
		goto ah
	}
	aU = Fn26123(m, l0, K)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	L = aU
	aV = cI
ah:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	q = Fn15790(m, cJ, aV, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if q != 0 {
		goto ai
	}
	aW = 0
	cL = *I(p.Add(a, u(L)))
	cM = *I(p.Add(a, v(u(L))+8))
	cN = Fn15156(m, l0, aW, cL, cM, aW, 3523)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	s = cN
	t = w
	goto d
L:
	bS = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bT {
		goto aj
	}
	bU = *I(p.Add(a, v(u(d))+24))
	bV = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
aj:
	bW = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bW {
		goto ak
	}
	bX = *I(p.Add(a, v(u(d))+12))
	bY = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
ak:
	bZ = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bZ {
		goto al
	}
	b0 = *I(p.Add(a, u(d)))
	b1 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto a
e:
	cu = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < cv {
		goto am
	}
	cw = *I(p.Add(a, v(u(c))+120))
	cx = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
am:
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < cy {
		goto an
	}
	cz = *I(p.Add(a, v(u(e))+24))
	cA = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, cz, cA&2147483647)
	a = m.M
an:
	cB = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < cB {
		goto ao
	}
	cC = *I(p.Add(a, v(u(e))+12))
	cD = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
ao:
	cE = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cE {
		goto ap
	}
	cF = *I(p.Add(a, u(e)))
	cG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
Q:
	cq = *I(p.Add(a, v(u(c))+120))
	cr = i(*S(p.Add(a, v(u(c))+131)))
	if cr < 0 {
		goto aq
	}
	aS = c + 120
ar:
	*I(p.Add(a, v(u(c))+16)) = aS
	Fn52178(m, 3628, 0, c+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	Fn16220(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto e
	}
	goto V
as:
	aQ = 433701
	goto S
i:
	aP = H + 4
	if aP != 0 {
		af = aN + af
		H = aP
		goto R
	}
	goto as
T:
	aR = cn
	goto U
aq:
	aS = cq
	goto ar
j:
	eI = i(*B(p.Add(a, v(u(c))+175)))
	X = 0
	eJ = Fn16223(m, l0, eI, X, X, X, 1, X)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bh = eJ
	goto aa
f:
	ey = i(m.ExcTag)
	ft = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ez = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < ez {
		goto at
	}
	eA = *I(p.Add(a, v(u(g))+24))
	eB = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, eA, eB&2147483647)
	a = m.M
at:
	eC = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < eC {
		goto au
	}
	eD = *I(p.Add(a, v(u(g))+12))
	eE = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, eD, eE&2147483647)
	a = m.M
au:
	eF = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < eF {
		goto av
	}
	eG = *I(p.Add(a, u(g)))
	eH = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, eG, eH&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(ey)
		m.ExcVals[0] = v(ft)
		m.ExcPending = 1
	}
	goto a
ai:
	ah = l2
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aX = 0
	aY = base.B2i32(h != aX)
	if h == aX {
		s = aY
		t = w
		goto d
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	cQ = *I(p.Add(a, u(h)))
	x = Fn15790(m, cP, cQ, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if x != 0 {
		goto aw
	}
	cS = *I(p.Add(a, v(u(l0))+1024))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 1024, 1))))
	if cT != 1 {
		goto ax
	}
	cU = *I(p.Add(a, v(u(l0))+1756))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 52, 4)))
	aj = 3523
	ak = 0
	N = -40
ay:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(k[5]))), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(k[6]))), 0, 4)))
	if aj < al {
		goto l
	}
	if aZ+al <= aj {
		goto l
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	a0 = 2
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW+(aj-al)<<(uint(a0)%32)+ak<<(uint(a0)%32))), 0, 4)))
	a2 = cX
az:
	cY = *I(p.Add(a, u(h)))
	cZ = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(c))+36)) = cZ
	*I(p.Add(a, v(u(c))+32)) = cY
	Fn25222(m, l0, 1, 3523, a2, c+32)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ah = ai
	goto k
aw:
	c4 = *I(p.Add(a, v(u(l0))+v(k[0])))
	c5 = *I(p.Add(a, u(h)))
	c6 = *I(p.Add(a, v(u(h))+4))
	c7 = *I(p.Add(a, v(u(h))+8))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	f = Fn15509(m, c+12180, c5, c6, c7, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a3 = 1
	da = Fn15662(m, c4, f, 17821784, 0, a3, a3)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto aA
	}
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < dm {
		goto aB
	}
	dn = *I(p.Add(a, v(u(f))+24))
	do = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, dn, do&2147483647)
	a = m.M
aB:
	dp = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < dp {
		goto aC
	}
	dq = *I(p.Add(a, v(u(f))+12))
	dr = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, dq, dr&2147483647)
	a = m.M
aC:
	ds = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ds {
		goto aD
	}
	dt = *I(p.Add(a, u(f)))
	du = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, dt, du&2147483647)
	a = m.M
aD:
	if da != 0 {
		s = aY
		t = w
		goto d
	}
	fm = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, v(u(c))+128)) = fm
	fn = *J(p.Add(a, u(h)))
	*J(p.Add(a, v(u(c))+120)) = fn
	a4 = c + 104
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	if am != 0 {
		goto aE
	}
	bt = 0
aF:
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8))) = bt | base.I64_extend_i32_u(am)
	fo = j(*U(p.Add(a, v(u(q))+4)))
	a5 = *I(p.Add(a, u(q)))
	if a5 != 0 {
		goto aG
	}
	a6 = 9359917
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 8))) = fo<<32 | base.I64_extend_i32_u(a6)
	dw = Fn16262(m, l0, bJ, c+120, c+104, 0, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto aI
	}
	dy = *I(p.Add(a, u(h)))
	dz = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(c))+68)) = dz
	*I(p.Add(a, v(u(c))+64)) = dy
	Fn52178(m, 3531, 0, c+64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	s = 1
	t = w
	goto d
ax:
	c1 = *I(p.Add(a, u(h)))
	c2 = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(c))+52)) = c2
	*I(p.Add(a, v(u(c))+48)) = c1
	Fn52178(m, 3523, 0, c+48)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	s = 1
	t = w
	goto d
aJ:
	a2 = 433701
	goto az
l:
	a1 = N + 4
	if a1 != 0 {
		ak = aZ + ak
		N = a1
		goto ay
	}
	goto aJ
aA:
	dc = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < dd {
		goto aK
	}
	de = *I(p.Add(a, v(u(f))+24))
	df = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, de, df&2147483647)
	a = m.M
aK:
	dg = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < dg {
		goto aL
	}
	dh = *I(p.Add(a, v(u(f))+12))
	di = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, dh, di&2147483647)
	a = m.M
aL:
	dj = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < dj {
		goto aM
	}
	dk = *I(p.Add(a, u(f)))
	dl = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, dk, dl&2147483647)
	a = m.M
aM:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto a
aE:
	dv = Fn9478(m, am)
	a = m.M
	bt = base.I64_extend_i32_u(dv) << 32
	goto aF
aG:
	a6 = a5
	goto aH
aI:
	Fn15072(m, c+12180, x)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn15072(m, c+88, q)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto m
	}
	dD = Fn15068(m, c+12180, c+88, c+72, c+12216)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto aN
	}
	if dD != 0 {
		goto aO
	}
	dN = 0
	dO = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 12, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12216, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dP+dQ*272)), 20, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 126, 1))) = b(base.B2i32(dR != dN))
aO:
	dS = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < dS {
		goto aP
	}
	dT = *I(p.Add(a, v(u(c))+88))
	dU = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, dT, dU&2147483647)
	a = m.M
aP:
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	if -1 < dV {
		goto aQ
	}
	dW = *I(p.Add(a, v(u(c))+v(k[7])))
	dX = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
aQ:
	dY = *I(p.Add(a, v(u(c))+v(k[10])))
	a7 = c + 88
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	if an != 0 {
		goto aR
	}
	bu = 0
aS:
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = bu | base.I64_extend_i32_u(an)
	fr = j(*U(p.Add(a, v(u(x))+4)))
	a8 = *I(p.Add(a, u(x)))
	if a8 != 0 {
		goto aT
	}
	a9 = 9359917
aU:
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 8))) = fr<<32 | base.I64_extend_i32_u(a9)
	ba = c + 72
	ao = *I(p.Add(a, v(u(q))+48))
	if ao != 0 {
		goto aV
	}
	bv = 0
aW:
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = bv | base.I64_extend_i32_u(ao)
	fs = j(*U(p.Add(a, v(u(q))+4)))
	bb = *I(p.Add(a, u(q)))
	if bb != 0 {
		goto aX
	}
	bc = 9359917
aY:
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8))) = fs<<32 | base.I64_extend_i32_u(bc)
	d1 = *I(p.Add(a, v(u(c))+72))
	d2 = *I(p.Add(a, v(u(c))+76))
	d3 = *I(p.Add(a, v(u(c))+80))
	d4 = *I(p.Add(a, v(u(c))+84))
	g = Fn15509(m, c+12180, d1, d2, d3, d4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, 0, 17822320, 4)))
	Fn15089(m, c+12216, d6, g)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto f
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12220, 4)))
	d9 = *I(p.Add(a, v(u(c))+v(k[11])))
	n = d9
aZ:
	if n == d8 {
		goto a0
	}
	ea = Fn15067(m, n+44, c+88)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto f
	}
	if ea == 0 {
		goto a1
	}
	y = *I(p.Add(a, k[12]))
	ec = m.G0
	z = ec - 16
	m.G0 = z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	P = *I(p.Add(a, u(n)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Q = base.I32_popcnt(l)
	if 1 < u(Q) {
		goto a2
	}
	A = (l + -1) & O
n:
	bd = *I(p.Add(a, u(y)))
	be = bd + A<<2
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	C = ee
a3:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bf != n {
		C = bf
		goto a3
	}
	if C == y+8 {
		goto a4
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(Q) {
		goto a5
	}
	ap = R & (l + -1)
o:
	if ap == A {
		ar = P
		goto a6
	}
a4:
	if P == 0 {
		goto a7
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if 1 < u(Q) {
		goto a8
	}
	aq = T & (l + -1)
p:
	if aq == A {
		as = P
		goto q
	}
a7:
	*I(p.Add(a, u(be))) = 0
	eh = *I(p.Add(a, u(n)))
	ar = eh
a6:
	if ar != 0 {
		as = ar
		goto q
	}
	at = 0
r:
	*I(p.Add(a, u(C))) = at
	bg = 0
	*I(p.Add(a, u(n))) = bg
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	*I(p.Add(a, v(u(y))+12)) = ek + -1
	el = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))) = b(el)
	*I(p.Add(a, v(u(z))+8)) = y
	*I(p.Add(a, v(u(z))+4)) = bg
	Fn15106(m, z+8, n)
	a = m.M
	m.G0 = z + 16
	em = Fn16263(m, l0, dY, c+72, c+88, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto f
	}
a0:
	eo = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	if -1 < eo {
		goto a9
	}
	ep = *I(p.Add(a, v(u(g))+24))
	eq = *I(p.Add(a, v(u(g))+32))
	Fn9018(m, ep, eq&2147483647)
	a = m.M
a9:
	er = i(*S(p.Add(a, v(u(g))+23)))
	if -1 < er {
		goto ba
	}
	es = *I(p.Add(a, v(u(g))+12))
	et = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, es, et&2147483647)
	a = m.M
ba:
	eu = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < eu {
		goto bb
	}
	ev = *I(p.Add(a, u(g)))
	ew = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ev, ew&2147483647)
	a = m.M
bb:
	ah = ai
	goto k
m:
	dJ = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12191, 1))))
	if -1 < dK {
		goto bc
	}
	dL = *I(p.Add(a, v(u(c))+v(k[7])))
	dM = *I(p.Add(a, v(u(c))+v(k[9])))
	Fn9018(m, dL, dM&2147483647)
	a = m.M
bc:
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
	goto a
aN:
	dF = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < dG {
		goto bd
	}
	dH = *I(p.Add(a, v(u(c))+88))
	dI = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, dH, dI&2147483647)
	a = m.M
bd:
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto m
aR:
	dZ = Fn9478(m, an)
	a = m.M
	bu = base.I64_extend_i32_u(dZ) << 32
	goto aS
aT:
	a9 = a8
	goto aU
aV:
	d0 = Fn9478(m, ao)
	a = m.M
	bv = base.I64_extend_i32_u(d0) << 32
	goto aW
aX:
	bc = bb
	goto aY
a1:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	n = ex
	goto aZ
a2:
	if u(O) < u(l) {
		A = O
		goto n
	}
	ed = base.I32_rem_u_s(O, l)
	A = ed
	goto n
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if 1 < u(Q) {
		goto be
	}
	W = V & (l + -1)
s:
	if W == A {
		at = as
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+W<<2)), 0, 4))) = C
	ej = *I(p.Add(a, u(n)))
	at = ej
	goto r
a5:
	if u(R) < u(l) {
		ap = R
		goto o
	}
	ef = base.I32_rem_u_s(R, l)
	ap = ef
	goto o
a8:
	if u(T) < u(l) {
		aq = T
		goto p
	}
	eg = base.I32_rem_u_s(T, l)
	aq = eg
	goto p
be:
	if u(V) < u(l) {
		W = V
		goto s
	}
	ei = base.I32_rem_u_s(V, l)
	W = ei
	goto s
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16031(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var H, br, c, K, bs, bt, bu, ae, af, ag, ah, ai, d, bv, bw, bx i
	var by, aj, bz, bA, bB, bC, ak, s, bD, bE, al, bF, am, an, bG, ao i
	var ap, bH, bI, bJ, aq, bK, bL, bM, bN, ar, bO, bP, bQ, bR, as, at i
	var au, av, aw, ax, ay, az, bS, aA, bT, bU, bV, bW, aB, aC, aD, aE i
	var aF, aG, aH, bX, aI, bY, bZ, b0, b1, b2, aJ, b3, b4, b5, b6, b7 i
	var aK, b8, b9, ca, cb, cc, h, aL, aM, aN, cd, ce, cf, cg, ch, ci i
	var cj, ck, cl, l, aO, aP, aQ, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var n, aR, aS, aT, cv, cw, cx, cy, cz, cA, cB, cC, cD, o, aU, aV i
	var aW, cE, cF, cG, cH, cI, cJ, cK, cL, aX, aY, aZ, cM, cN, cO, cP i
	var cQ, t, w, L, cR, cS, cT, cU, cV, cW, f, cX, a0, cY, cZ, c0 i
	var c1, x, y, N, c2, c3, c4, c5, c6, c7, g, c8, a1, a2, c9, da i
	var db, dc, z, A, O, dd, de, df, dg, dh, di, q, a3, dj, dk, dl i
	var dm, C, D, P, dn, do, dp, dq, dr, ds, E, a4, dt, du, dv, dw i
	var dx, a5, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, a6, dI, F, dJ i
	var dK, dL, a7, a8, e, dM, dN, Q, a9, dO, R, ba, dP, S, bb, G i
	var bc, T, bd, V, dQ, W, X, dR, Y, Z, dS, dT, dU, dV, dW, dX i
	var dY, aa, r, ab, dZ, d0, d1, d2, d3, d4, be, bf, d5, d6, d7, d8 i
	var bg, d9, ea i
	var bh, bi, bj, bk, ac, bl, bm, eb, bn, ad, bo, bp, ec, ed, ee, ef j
	var eg, bq, eh, ei, ej, ek j
	_, _, _, _, _, _, _, _, _, _, _ = bQ, bV, b0, b5, ca, dv, dA, dS, dV, dX, d1
	H = 0
	br = m.G0
	c = br - 1856
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 1))))
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 14840792, 4)))
	ae = 342332
	af = 8
	ag = Fn15140(m, c+640, bt, bu, ae, af, ae, af)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 1))) = b(H)
	*I(p.Add(a, v(u(c))+120)) = 9970296
	*I(p.Add(a, v(u(c))+124)) = H
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if ah == H {
		goto j
	}
	*I(p.Add(a, v(u(c))+124)) = ah
j:
	*I(p.Add(a, v(u(l1))+v(k[1]))) = c + 120
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = bh
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = ai
	*J(p.Add(a, v(u(c))+64)) = bh
	*I(p.Add(a, v(u(c))+108)) = ai
	d = Fn24009(m, l1, ag, c+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	F = 343405
e:
	dJ = *I(p.Add(a, v(u(l1))+v(k[1])))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[1]))) = dK
	dL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if dL != 0 {
		goto g
	}
	a7 = 0
	a8 = F
l:
	e = Fn9626(m, c+24)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = 0
	a9 = Fn64572(m, dN, 65536, Q, Q)
	a = m.M
	if a9 == Q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = 1
m:
	dO = *I(p.Add(a, u(e)))
	R = 0
	ba = Fn64572(m, dO, 2, R, R)
	a = m.M
	if ba == R {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = 13483
n:
	dP = *I(p.Add(a, u(e)))
	S = 0
	bb = Fn64572(m, dP, 128, S, S)
	a = m.M
	if bb == S {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8))) = 1162
o:
	G = 23
p:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[13]))), 0, 1))))
	if bc == 47 {
		goto h
	}
	if bc == 92 {
		goto h
	}
	T = -1
	bd = G + T
	if bd != T {
		G = bd
		goto p
	}
	V = T
q:
	dQ = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, dQ, 64, W, W)
	a = m.M
	if X == W {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 22 - V
	*I(p.Add(a, u(X))) = V + 513464
r:
	dR = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, dR, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 8
	*I(p.Add(a, u(Z))) = 40934
s:
	*I(p.Add(a, v(u(c))+8)) = a8
	*I(p.Add(a, v(u(c))+4)) = c + 128
	*I(p.Add(a, u(c))) = 342326
	dS = Fn9627(m, e, 13483, c)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto t
	}
	dX = Fn9629(m, e)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if a7 == 0 {
		goto g
	}
	aa = 1
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 288, 4))) = ab
	*I(p.Add(a, v(u(r))+260)) = ab
	*I(p.Add(a, v(u(r))+220)) = ab
	dZ = *I(p.Add(a, u(r)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 480, 4)))
	d1 = m.T0[d0].(func(*base.Module, i) i)(m, r)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *I(p.Add(a, v(u(d))+4))
	Fn14731(m, d3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bf = aa
u:
	Fn24010(m, l1, c+64)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bg = bf
v:
	*B(p.Add(a, v(u(l1))+v(k[14]))) = b(bs)
	d9 = *I(p.Add(a, v(u(c))+68))
	if -1 < d9 {
		goto w
	}
	ea = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, ea)
	a = m.M
w:
	m.G0 = c + 1856
	return bg
a:
	d6 = i(m.ExcTag)
	ek = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if -1 < d7 {
		goto x
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	Fn9058(m, d8)
	a = m.M
x:
	{
		m.ExcTag = u(d6)
		m.ExcVals[0] = v(ek)
		m.ExcPending = 1
	}
	return 0
g:
	be = 1
	if d == 0 {
		bg = be
		goto v
	}
	bf = be
	goto u
k:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 100, 4)))
	bx = Fn28112(m, 17822512, l1, bw, 9970064)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		F = 477846
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 260, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i) i)(m, aj, 35)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ak = 476565
	if bB != 0 {
		F = ak
		goto e
	}
	s = *I(p.Add(a, v(u(d))+4))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 476, 4)))
	al = m.T0[bE].(func(*base.Module, i, i) i)(m, s, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 260, 4))) = am
	if al != 0 {
		goto y
	}
	an = 2
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 288, 4))) = an
	if al != 0 {
		F = ak
		goto e
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	*I(p.Add(a, v(u(d))+168)) = bG
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 304, 4)))
	if ap == 0 {
		goto A
	}
	bH = *I(p.Add(a, v(u(d))+56))
	bI = *I(p.Add(a, v(u(ao))+128))
	base.MemoryCopy(m, bH, bI, ap)
A:
	bi = 1000000
	bj = base.I64_div_u_s(l2, bi)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1840, 8))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1848, 8))) = l2 - bj*bi
	bJ = *I(p.Add(a, v(u(d))+48))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 144, 4)))
	m.T0[bL].(func(*base.Module, i, i))(m, aq, c+1840)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(d))+48))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 24, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, i, i, i) i)(m, ar, l4, l5, K)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if l3 == 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+56)) = 2
	as = 0
	*B(p.Add(a, v(u(c))+52)) = b(as)
	*I(p.Add(a, v(u(c))+32)) = as
	*J(p.Add(a, v(u(c))+24)) = 0
	bk = 3020399000000
	if v(l6) < v(bk) {
		goto C
	}
	ac = bk
D:
	bl = 1000000
	bm = base.I64_div_u_s(ac, bl)
	eb = ac - bm*bl
	*U(p.Add(a, v(u(c))+48)) = u(eb)
	at = base.I32_wrap_i64(bm)
	au = 3600
	av = base.I32_div_u_s(at, au)
	*I(p.Add(a, v(u(c))+36)) = av
	aw = at - av*au
	ax = 65535
	ay = 60
	az = base.I32_div_u_s(aw&ax, ay)
	*I(p.Add(a, v(u(c))+40)) = az
	*I(p.Add(a, v(u(c))+44)) = (aw - az*ay) & ax
	bS = *I(p.Add(a, v(u(d))+48))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 8, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 44, 4)))
	bV = m.T0[bU].(func(*base.Module, i, i, i) i)(m, aA, c+24, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+56)) = 2
	bn = 3020399000000
	if v(l7) < v(bn) {
		goto E
	}
	ad = bn
F:
	bo = 1000000
	bp = base.I64_div_u_s(ad, bo)
	ec = ad - bp*bo
	*U(p.Add(a, v(u(c))+48)) = u(ec)
	aB = base.I32_wrap_i64(bp)
	aC = 3600
	aD = base.I32_div_u_s(aB, aC)
	*I(p.Add(a, v(u(c))+36)) = aD
	aE = aB - aD*aC
	aF = 65535
	aG = 60
	aH = base.I32_div_u_s(aE&aF, aG)
	*I(p.Add(a, v(u(c))+40)) = aH
	*I(p.Add(a, v(u(c))+44)) = (aE - aH*aG) & aF
	bX = *I(p.Add(a, v(u(d))+48))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 12, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 44, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i, i) i)(m, aI, c+24, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(d))+48))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 16, 4)))
	ed = *J(p.Add(a, v(u(l1))+v(k[15])))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 32, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, j, i) i)(m, aJ, ed, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(d))+48))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 20, 4)))
	ee = *J(p.Add(a, v(u(l1))+v(k[16])))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, j, i) i)(m, aK, ee, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
G:
	aX = *I(p.Add(a, v(u(d))+48))
	aY = *I(p.Add(a, v(u(l1))+1072))
	if aY == 0 {
		f = aX
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 24, 4)))
	cM = *I(p.Add(a, v(u(l1))+1076))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 24, 4)))
	cP = m.T0[cO].(func(*base.Module, i, i, i, i) i)(m, aZ, aY, cM, K)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(d))+48))
	if cP != 0 {
		f = t
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if L == 0 {
		goto H
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	cT = cR & (cS ^ -1)
	*B(p.Add(a, u(L))) = b(cT)
	cU = *I(p.Add(a, v(u(d))+48))
	f = cU
b:
	cX = i(*B(p.Add(a, v(u(l1))+v(k[17]))))
	if cX != 1 {
		g = f
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	ef = *J(p.Add(a, v(u(l1))+v(k[18])))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 32, 4)))
	c0 = m.T0[cZ].(func(*base.Module, i, j, i) i)(m, a0, ef, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(d))+48))
	if c0 != 0 {
		g = x
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if N == 0 {
		goto I
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	c4 = c2 & (c3 ^ -1)
	*B(p.Add(a, u(N))) = b(c4)
	c5 = *I(p.Add(a, v(u(d))+48))
	g = c5
c:
	c8 = *I(p.Add(a, v(u(l1))+v(k[19])))
	if c8 == 0 {
		q = g
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	a2 = *I(p.Add(a, v(u(l1))+v(k[20])))
	if a2 != 0 {
		goto J
	}
	bq = 0
K:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 32, 4)))
	db = m.T0[da].(func(*base.Module, i, j, i) i)(m, a1, bq, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(d))+48))
	if db != 0 {
		q = z
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if O == 0 {
		goto L
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	df = dd & (de ^ -1)
	*B(p.Add(a, u(O))) = b(df)
	dg = *I(p.Add(a, v(u(d))+48))
	q = dg
d:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	eh = j(*U(p.Add(a, base.MemoryEA(m, 0, 17711180, 4))))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 32, 4)))
	dl = m.T0[dk].(func(*base.Module, i, j, i) i)(m, a3, eh, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(d))+48))
	if dl != 0 {
		E = C
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if P == 0 {
		goto M
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 106, 1))))
	dp = dn & (do ^ -1)
	*B(p.Add(a, u(P))) = b(dp)
	dq = *I(p.Add(a, v(u(d))+48))
	E = dq
f:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 24, 4)))
	dv = m.T0[du].(func(*base.Module, i, i, i, i) i)(m, a4, l9, l10, K)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *I(p.Add(a, v(u(d))+48))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 44, 4)))
	ei = j(*U(p.Add(a, v(u(l1))+v(k[21]))))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 32, 4)))
	dA = m.T0[dz].(func(*base.Module, i, j, i) i)(m, a5, ei, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *I(p.Add(a, v(u(d))+4))
	dD = *I(p.Add(a, v(u(d))+56))
	dE = Fn14820(m, dC, dD)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *I(p.Add(a, v(u(l1))+v(k[1])))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[1]))) = dH
	if dE != 0 {
		goto N
	}
	aa = 0
	goto i
y:
	an = am
	goto z
B:
	cc = *I(p.Add(a, v(u(d))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4)))
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if aM == aL {
		goto O
	}
	aN = aM + aL
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	cf = cd | ce
	*B(p.Add(a, u(aN))) = b(cf)
P:
	cl = *I(p.Add(a, v(u(d))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 12, 4)))
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if aP == aO {
		goto Q
	}
	aQ = aP + aO
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	co = cm | cn
	*B(p.Add(a, u(aQ))) = b(co)
R:
	cu = *I(p.Add(a, v(u(d))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 16, 4)))
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aS == aR {
		goto S
	}
	aT = aS + aR
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	cx = cv | cw
	*B(p.Add(a, u(aT))) = b(cx)
T:
	cD = *I(p.Add(a, v(u(d))+48))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 20, 4)))
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aV == aU {
		goto U
	}
	aW = aV + aU
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	cG = cE | cF
	*B(p.Add(a, u(aW))) = b(cG)
V:
	goto G
C:
	ac = l6
	goto D
E:
	ad = l7
	goto F
O:
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if cg != 1 {
		goto W
	}
	ch = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(ch)
	ci = m.G1
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci+384)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = ck
W:
	goto P
Q:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if cp != 1 {
		goto X
	}
	cq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(cq)
	cr = m.G1
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr+384)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = ct
X:
	goto R
S:
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if cy != 1 {
		goto Y
	}
	cz = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 17, 1))) = b(cz)
	cA = m.G1
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+384)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = cC
Y:
	goto T
U:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if cH != 1 {
		goto Z
	}
	cI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))) = b(cI)
	cJ = m.G1
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+384)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = cL
Z:
	goto V
H:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if cV != 1 {
		f = t
		goto b
	}
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(cW)
	f = t
	goto b
I:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if c6 != 1 {
		g = x
		goto c
	}
	c7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 17, 1))) = b(c7)
	g = x
	goto c
J:
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	bq = eg
	goto K
L:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 1))))
	if dh != 1 {
		q = z
		goto d
	}
	di = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 17, 1))) = b(di)
	q = z
	goto d
M:
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 1))))
	if dr != 1 {
		E = C
		goto f
	}
	ds = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 17, 1))) = b(ds)
	E = C
	goto f
N:
	a6 = 1
	dI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if dI != 0 {
		aa = a6
		goto i
	}
	a7 = a6
	a8 = 478409
	goto l
h:
	V = G
	goto q
t:
	dU = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dV = Fn9629(m, e)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	{
		m.ExcTag = u(dU)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto a
}
func Fn18083(m *base.Module, l0 int32) int32 {
	a := m.M
	var bi, e, c, d, ad, bj, bk, ae, bl, bm, af, bn, D, E, bo, ag i
	var bp, bq, F, br, w, g, bs, ah, bt, bu, bv, bw, bx, by, ai, bz i
	var bA, bB, bC, bD, bE, aj, bF, bG, bH, bI, bJ, bK, bL, ak, al, bM i
	var bN, bO, bP, G, bQ, am, K, bR, an, bS, bT, bU, bV, ao, bW, bX i
	var bY, bZ, b0, b1, b2, b3, L, b4, ap, b5, b6, b7, b8, b9, N, O i
	var ca, aq, cb, cc, cd, ce, ar, cf, cg, ch, ci, as, cj, ck, cl, cm i
	var cn, at, co, cp, cq, cr, cs, ct, cu, cv, au, cw, cx, cy, cz, av i
	var cA, cB, cC, cD, cE, aw, cF, cG, cH, cI, cJ, cK, f, cL, cM, ax i
	var ay, cN, cO, cP, cQ, cR, cS, cT, cU, P, cV, cW, az, Q, cX, cY i
	var aA, cZ, aB, c0, c1, R, aC, c2, x, S, c3, c4, aD, aE, c5, c6 i
	var c7, c8, k, c9, da, aF, aG, db, aH, dc, T, dd, de, l, aI, df i
	var y, dg, dh, di, dj, dk, aJ, U, dl, aK, dm, dn, do, dp, n, dq i
	var V, dr, ds, dt, aL, aM, aN, W, du, aO, dv, dw, dx, aP, dy, aQ i
	var dz, dA, o, X, dB, Y, aR, dC, aS, aT i
	var Z, aa, z, ab, q, dD, aU, aV, dE, aW, dF, A, dG, aX, aY, dH j
	var dI, dJ, r, aZ, a0, a1, a2, a3, C, a4, ac, a5, s, a6, a7, dK j
	var a8, a9, ba, bb, bc, dL, bd, be, bf, dM, bg, dN, t, bh, dO, dP j
	_, _, _, _ = cS, c7, dm, dv
	bi = m.G0
	e = bi - 64
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-96)), 0, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8)))
	if Z == 0 {
		goto d
	}
	ad = c + -20
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bj != 0 {
		goto r
	}
	z = Z
	D = 0
s:
	E = 0
	ab = 1
t:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bo+E)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 4)))
	F = m.T0[bq].(func(*base.Module, i) i)(m, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if F == 0 {
		q = z
		w = D
		g = F
		goto i
	}
	if z != ab {
		E = E + 4
		ab = ab + 1
		goto t
	}
	q = z
	w = D
	g = F
i:
	bs = *I(p.Add(a, u(ad)))
	switch bs {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if w|g != 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 92, 4)))
	m.T0[bH].(func(*base.Module, i, i, j))(m, aj, bF, q+1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bJ = Fn17674(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	f = bJ
c:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if cM&4096 != 0 {
		goto w
	}
	ax = cL
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-84)), 0, 4))) = ax
	ay = 0
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if cN&1 == ay {
		aT = ay
		goto y
	}
f:
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = bf
	cO = *I(p.Add(a, v(u(l0))+12))
	cP = *I(p.Add(a, v(u(l0))+40))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+-96)), 0, 4)))
	Fn18088(m, e+12, cO, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = Fn17593(m, e+12, e+40)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto z
	}
	Q = e + 12
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if cX == 0 {
		goto A
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	Fn9058(m, cY)
	a = m.M
A:
	aA = *I(p.Add(a, v(u(Q))+4))
	if aA == 0 {
		goto B
	}
	Fn9018(m, aA, 1)
	a = m.M
B:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aB = *I(p.Add(a, v(u(l0))+64))
	if 0 < cZ-aB {
		R = aB
		goto C
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = *I(p.Add(a, v(u(l0))+64))
	R = c1
C:
	*I(p.Add(a, v(u(l0))+64)) = R + 1
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(aC)
	c2 = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = c2 + -1
	bg = 0
	x = *I(p.Add(a, v(u(l0))+40))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x+-76)), 0, 4)))
	if S == aC {
		t = bg
		goto j
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 1))))
	if c3 != 1 {
		t = bg
		goto j
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(c4+-8)), 0, 8)))
	t = dN
j:
	aD = x + -104
	*I(p.Add(a, v(u(l0))+40)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x+-72)), 0, 4)))
	if aE == 0 {
		goto D
	}
	c5 = Fn17561(m, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	Fn9058(m, c5)
	a = m.M
D:
	c7 = Fn17614(m, aD)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if S == 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+40))
	c9 = *I(p.Add(a, v(u(l0))+36))
	if k == c9 {
		goto e
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-3)), 0, 1))))
	if da != 1 {
		goto e
	}
	aF = k + -72
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aG != 0 {
		l = aG
		goto E
	}
	db = *I(p.Add(a, v(u(l0))+20))
	if db != 0 {
		goto F
	}
	aH = Fn9012(m, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = aH
	*I(p.Add(a, v(u(l0))+24)) = aH
F:
	T = Fn9060(m, 1, 24)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	de = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 22, 2))) = h(de)
	*I(p.Add(a, u(aF))) = T
	l = T
E:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aI = base.I32_wrap_i64(bh)
	if aI == 0 {
		goto k
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	y = 0
G:
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(df+y)), 0, 8)))
	if dO != t {
		goto H
	}
	dg = base.I32_div_s(y, i(24))
	dh = *I(p.Add(a, u(l0)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 108, 4)))
	m.T0[di].(func(*base.Module, i, j, j))(m, l0, base.I64_extend_i32_s(dg), bh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if dk&1 == 0 {
		goto l
	}
	aJ = *I(p.Add(a, v(u(l0))+20))
	if aJ != 0 {
		aK = aJ
		goto I
	}
	U = Fn9012(m, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = U
	*I(p.Add(a, v(u(l0))+24)) = U
	aK = U
I:
	dm = Fn17982(m, l, t, aK)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	do = *I(p.Add(a, v(u(l0))+64))
	dp = *I(p.Add(a, v(u(l0))+60))
	n = do + -1
J:
	if n+1 == dp {
		goto l
	}
	*I(p.Add(a, v(u(l0))+64)) = n
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dq != 47 {
		n = n + -1
		goto J
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-80)), 0, 4))) = 11
	V = Fn17685(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	dt = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 22, 2))))
	if dt&4096 != 0 {
		goto K
	}
	aL = ds
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-84)), 0, 4))) = aL
	Y = 0
m:
	aR = e + 40
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	Fn9058(m, dC)
	a = m.M
	aS = *I(p.Add(a, v(u(aR))+4))
	if aS == 0 {
		goto M
	}
	Fn9018(m, aS, 1)
	a = m.M
M:
	aT = Y
y:
	m.G0 = e + 64
	return aT
d:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if bL == 0 {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+-76)), 0, 4)))
	if ak == 0 {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+-104)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 20, 4)))
	dD = m.T0[bN].(func(*base.Module, i, i) j)(m, al, ak)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	if aU == 0 {
		goto n
	}
	bP = *I(p.Add(a, v(u(d))+108))
	G = bP
	aV = aU
N:
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if dE == dD {
		goto g
	}
	aW = aV + -1
	if aW == 0 {
		goto n
	}
	G = G + 8
	aV = aW
	goto N
r:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	aa = Z + -1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bk+base.I32_wrap_i64(aa)<<2)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	af = m.T0[bm].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if base.B2i32(aa == 0) == 0 {
		z = aa
		D = af
		goto s
	}
	q = 0
	w = af
	g = 1
	goto i
a:
	return 0
v:
	if w&g != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 92, 4)))
	m.T0[bB].(func(*base.Module, i, i, j))(m, ai, bz, q+1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bD = Fn17674(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = bD
	goto c
u:
	if g != 0 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 92, 4)))
	m.T0[bv].(func(*base.Module, i, i, j))(m, ah, bt, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bx = Fn17674(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto c
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 144, 4)))
	m.T0[cH].(func(*base.Module, i, i, j))(m, aw, cF+base.I32_wrap_i64(be)<<2, bd)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 24
	cJ = Fn17664(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	f = cJ
	goto c
h:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	if ct == 0 {
		goto f
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(cu+cv<<2)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, au)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 156, 4)))
	m.T0[cB].(func(*base.Module, i))(m, av)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 25
	cD = Fn17666(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	f = cD
	goto c
n:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 124, 4)))
	m.T0[cp].(func(*base.Module, i, i))(m, at, 19)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 19
	cr = Fn17659(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = cr
	goto c
g:
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	if dF == 0 {
		goto f
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	if bQ == 0 {
		goto p
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	if v(A+dG) <= v(A) {
		goto p
	}
	am = c + -68
	K = base.I32_wrap_i64(A) << 2
	aX = A
O:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bR+K)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 8, 4)))
	bU = m.T0[bT].(func(*base.Module, i) i)(m, an)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto P
	}
	aY = aX + 1
	dH = *J(p.Add(a, v(u(d))+136))
	dI = *J(p.Add(a, v(u(d))+128))
	if !(v(dH+dI) <= v(aY)) {
		K = K + 4
		aX = aY
		goto O
	}
p:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if b3 == 0 {
		goto q
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8)))
	if v(r) < v(r+aZ) {
		goto Q
	}
	bd = aZ
	be = r
	goto o
P:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bW = *I(p.Add(a, u(am)))
	bX = *I(p.Add(a, v(u(d))+128))
	dJ = *J(p.Add(a, v(u(d))+136))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 140, 4)))
	m.T0[bZ].(func(*base.Module, i, i, j))(m, ao, bW+bX<<2, dJ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 23
	b1 = Fn17662(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = b1
	goto c
q:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4)))
	if b9 == 0 {
		goto h
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 8)))
	if v(C) < v(C+a4) {
		goto R
	}
	bb = a4
	bc = C
S:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 148, 4)))
	m.T0[ch].(func(*base.Module, i, i, j))(m, ar, cf+base.I32_wrap_i64(bc)<<2, bb)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 21
T:
	cm = Fn17665(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = cm
	goto c
Q:
	L = base.I32_wrap_i64(r) << 2
	a0 = r
U:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b4+L)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, ap)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto q
	}
	a1 = a0 + 1
	a2 = *J(p.Add(a, v(u(d))+160))
	a3 = *J(p.Add(a, v(u(d))+152))
	if v(a2+a3) <= v(a1) {
		bd = a2
		be = a3
		goto o
	}
	L = L + 4
	a0 = a1
	goto U
V:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	dL = *J(p.Add(a, v(u(d))+176))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 152, 4)))
	m.T0[ck].(func(*base.Module, i, j, j))(m, as, a5, s-dL)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 22
	goto T
R:
	N = 0
	ac = C
	a5 = 0
W:
	O = base.I32_wrap_i64(ac) << 2
	s = ac
X:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ca+O)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, aq)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto Y
	}
	if N&1 != 0 {
		goto V
	}
	a6 = *J(p.Add(a, v(u(d))+176))
	a7 = s + 1
	dK = *J(p.Add(a, v(u(d))+184))
	if v(a7) < v(dK+a6) {
		N = 1
		ac = a7
		a5 = s - a6
		goto W
	}
	goto h
Z:
	if N&1 != 0 {
		goto h
	}
	bb = a9
	bc = ba
	goto S
Y:
	a8 = s + 1
	a9 = *J(p.Add(a, v(u(d))+184))
	ba = *J(p.Add(a, v(u(d))+176))
	if v(a8) < v(a9+ba) {
		O = O + 4
		s = a8
		goto X
	}
	goto Z
w:
	ax = f
	goto x
e:
	dz = *I(p.Add(a, v(u(l0))+64))
	dA = *I(p.Add(a, v(u(l0))+60))
	o = dz + -1
aa:
	X = 1
	if o+X == dA {
		Y = X
		goto m
	}
	*I(p.Add(a, v(u(l0))+64)) = o
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dB != 47 {
		o = o + -1
		goto aa
	}
	Y = X
	goto m
b:
	dx = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aP = e + 40
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	Fn9058(m, dy)
	a = m.M
	aQ = *I(p.Add(a, v(u(aP))+4))
	if aQ == 0 {
		goto ab
	}
	Fn9018(m, aQ, 1)
	a = m.M
ab:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
z:
	cU = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	P = e + 12
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if cV == 0 {
		goto ac
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	Fn9058(m, cW)
	a = m.M
ac:
	az = *I(p.Add(a, v(u(P))+4))
	if az == 0 {
		goto ad
	}
	Fn9018(m, az, 1)
	a = m.M
ad:
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto b
k:
	aN = *I(p.Add(a, v(u(l0))+20))
	if aN != 0 {
		aO = aN
		goto ae
	}
	W = Fn9012(m, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = W
	*I(p.Add(a, v(u(l0))+24)) = W
	aO = W
ae:
	dv = Fn17982(m, l, t, aO)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	goto e
H:
	aM = y + 24
	if aI*24 != aM {
		y = aM
		goto G
	}
	goto k
K:
	aL = V
	goto L
}
func Fn19052(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var C, ad, t, k, R, ae, af, T, ag, ah, w, x, U, E, l, y d
	var ai, n, g d
	var aO, c, aP, aQ, aR, aj, aS, aT, aU, aV, aW, aX, aY, aZ, a0, V i
	var a1, a2, a3, a4, a5, a6, q, a7, a8, a9, ba, bb, r, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, W, bn, ak, bo, bp, bq, al, br i
	var bs, F, bt, am, bu, an, bv, bw, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, e, bX, bY, bZ, b0, b1, b2, b3, b4, G, b5, b6, X, H i
	var b7, ao, o, b8, s, b9, ap, K, ca, cb, z, cc, A, L, aq, cd i
	var ar, ce, as, cf, cg, at, au, ch, N, ci, av, cj, aw, ck, Y, cl i
	var ax, cm, cn, co, ay, cp, cq, O, cr, az, cs, aA, ct, cu, cv, cw i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM i
	var cN, aB, aC, aD, cO, cP, cQ, cR, h, Z, aE, aF, P, aG, aa, cS i
	var aH, cT, cU, cV, cW, ab, cX, aI, cY, cZ, c0, aJ, c1, c2, Q, c3 i
	var aK, c4, aL, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh i
	var di, dj, dk i
	var dl, dm, dn, do, aM, dp, dq, dr, ds, ac, aN, dt, du j
	var dv f
	_, _, _, _, _, _, _, _, _, _, _ = a4, a9, bt, bv, b8, cc, ci, cr, ct, c3, c5
	C = d(0)
	aO = m.G0
	c = aO - 608
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 188, 4)))
	dl = m.T0[aQ].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(l1)))
	if dl != 0 {
		goto p
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 132, 4)))
	dm = m.T0[aS].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if dm == 0 {
		goto q
	}
	ad = d(1)
r:
	g = ad
b:
	m.G0 = c + 608
	return g
a:
	return d(0)
p:
	t = d(1)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 2 {
		w = C
		x = t
		goto c
	}
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 672, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 1 {
		w = C
		x = t
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	if V == 0 {
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 176, 4)))
	if a1 != 0 {
		goto h
	}
	U = C
	E = t
	e = V
i:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 116, 4)))
	bZ = m.T0[bY].(func(*base.Module, i) i)(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 2 {
		goto f
	}
	b1 = *I(p.Add(a, u(e)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 672, 4)))
	b3 = m.T0[b2].(func(*base.Module, i) i)(m, e)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 19 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = 0
	G = c + 72
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aM
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	X = e + 164
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if H == b6 {
		goto s
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	o = *I(p.Add(a, v(u(c))+68))
	b8 = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	s = o
u:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if -1 < o {
		goto v
	}
	ap = b9
w:
	if s != ap {
		goto k
	}
	if s < 1 {
		goto k
	}
	K = Fn52206(m, s<<3, 16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	if K == 0 {
		X = H
		goto j
	}
	cb = *I(p.Add(a, v(u(c))+76))
	z = *I(p.Add(a, v(u(c))+68))
	cc = base.B2i32(z < 0)
	if z < 0 {
		goto x
	}
	A = z
y:
	if A == 0 {
		goto z
	}
	L = 0
	aq = A
A:
	cd = *I(p.Add(a, v(u(c))+72))
	if z < 0 {
		goto B
	}
	ar = G
C:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ar+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 4))) = ce
	as = aq + -1
	if as != 0 {
		L = L + 4
		aq = as
		goto A
	}
z:
	if -1 < z {
		goto D
	}
	cf = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, cf)
	a = m.M
D:
	*I(p.Add(a, v(u(c))+80)) = s << 1
	*I(p.Add(a, v(u(c))+68)) = -1
	*I(p.Add(a, v(u(c))+72)) = K
	aB = K + A<<2
	aC = A
E:
	*I(p.Add(a, v(u(c))+76)) = aC + 1
	aD = aB
F:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = cO
	X = H
	goto j
q:
	ad = d(0)
	goto r
c:
	U = w
	E = x
	e = l1
	goto i
h:
	a2 = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 668, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(l1))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 668, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l1))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 116, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 1 {
		goto l
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 116, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, r)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 1 {
		goto l
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 4))) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = bl
	*I(p.Add(a, v(u(c))+68)) = 2
	*I(p.Add(a, v(u(c))+64)) = c + 596
	k = Fn19053(m, l0, c+64, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if base.F64_ge(k, d(0)) == 0 {
		goto G
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if W == 0 {
		g = k
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if bn == 0 {
		g = k
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 244, 4)))
	if ak == 0 {
		g = k
		goto b
	}
	Fn13480(m, c+580, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(c))+580))
	bq = i(*S(p.Add(a, v(u(c))+591)))
	*D(p.Add(a, v(u(c))+40)) = k
	if bq < 0 {
		goto H
	}
	al = c + 580
I:
	*I(p.Add(a, v(u(c))+32)) = al
	Fn18676(m, c+64, 1570556, c+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto m
	}
	bs = *I(p.Add(a, v(u(c))+64))
	F = i(*S(p.Add(a, v(u(c))+75)))
	bt = base.B2i32(F < 0)
	if F < 0 {
		goto J
	}
	am = c + 64
K:
	bu = *I(p.Add(a, v(u(c))+68))
	if F < 0 {
		goto L
	}
	an = F
M:
	bv = Fn9639(m, ak+56, am, an)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto N
	}
	bR = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bR {
		goto O
	}
	bS = *I(p.Add(a, v(u(c))+64))
	bT = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
O:
	bU = i(*S(p.Add(a, v(u(c))+591)))
	if -1 < bU {
		g = k
		goto b
	}
	bV = *I(p.Add(a, v(u(c))+580))
	bW = *I(p.Add(a, v(u(c))+588))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
	g = k
	goto b
G:
	U = k
	E = t
	e = l1
	goto i
l:
	bF = *I(p.Add(a, u(q)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 116, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, q)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto P
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4)))
	R = Fn19054(m, l0, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ae = d(1)
	if base.F64_lt(R, ae) != 0 {
		goto Q
	}
	af = ae
R:
	w = R
	x = af
	goto c
H:
	al = bp
	goto I
m:
	bB = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 591, 1))))
	if -1 < bC {
		goto S
	}
	bD = *I(p.Add(a, v(u(c))+580))
	bE = *I(p.Add(a, v(u(c))+588))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
N:
	bx = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < by {
		goto T
	}
	bz = *I(p.Add(a, v(u(c))+64))
	bA = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto m
J:
	am = bs
	goto K
L:
	an = bu
	goto M
P:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 116, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 1 {
		w = C
		x = t
		goto c
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	T = Fn19054(m, l0, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ag = d(1)
	if base.F64_lt(T, ag) != 0 {
		goto U
	}
	ah = ag
V:
	w = T
	x = ah
	goto c
Q:
	af = R
	goto R
U:
	ah = T
	goto V
f:
	cP = *I(p.Add(a, u(e)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 188, 4)))
	ds = m.T0[cQ].(func(*base.Module, i) j)(m, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = 4096
	*I(p.Add(a, v(u(c))+580)) = c + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 8))) = 0
	h = c + 580
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aE = 7
	aF = Z + aE
	P = i(-2) << (uint(aF&aE) % 32)
	aG = *I(p.Add(a, u(h)))
	if Z != 0 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aG
X:
	*I(p.Add(a, v(u(h))+8)) = 0
	*B(p.Add(a, v(u(h))+11)) = b(P)
g:
	cS = *I(p.Add(a, v(u(c))+584))
	aH = i(u(cS+31)>>3) & 536870908
	if aH == 0 {
		goto Y
	}
	cT = *I(p.Add(a, v(u(c))+580))
	base.MemoryFill(m, cT, i(0), aH)
Y:
	ac = ds & 2305843009213693951
	aN = ac & (0 - ac)
	cU = *I(p.Add(a, u(e)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 164, 4)))
	dv = m.T0[cV].(func(*base.Module, i, i, j, j, i, d) f)(m, e, l0, aN, aN^ac, c+580, d(1000))
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ai = base.F64_promote_f32(dv)
	if base.F64_lt(E, ai) != 0 {
		goto Z
	}
	n = ai
aa:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if ab == 0 {
		g = n
		goto b
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if cX == 0 {
		g = n
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 244, 4)))
	if aI == 0 {
		g = n
		goto b
	}
	Fn13480(m, c+52, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, v(u(c))+52))
	c0 = i(*S(p.Add(a, v(u(c))+63)))
	*D(p.Add(a, v(u(c))+8)) = n
	if c0 < 0 {
		goto ab
	}
	aJ = c + 52
ac:
	*I(p.Add(a, u(c))) = aJ
	Fn18676(m, c+596, 1570614, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto n
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 607, 1))))
	c3 = base.B2i32(Q < 0)
	if Q < 0 {
		goto ad
	}
	aK = c + 596
ae:
	c4 = *I(p.Add(a, v(u(c))+600))
	if Q < 0 {
		goto af
	}
	aL = Q
ag:
	c5 = Fn9639(m, aI+56, aK, aL)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto ah
	}
	df = i(*S(p.Add(a, v(u(c))+607)))
	if -1 < df {
		goto ai
	}
	dg = *I(p.Add(a, v(u(c))+596))
	dh = *I(p.Add(a, v(u(c))+604))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
ai:
	di = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < di {
		g = n
		goto b
	}
	dj = *I(p.Add(a, v(u(c))+52))
	dk = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
	g = n
	goto b
d:
	cM = *I(p.Add(a, v(u(c))+68))
	if -1 < cM {
		goto aj
	}
	cN = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, cN)
	a = m.M
aj:
	if base.F64_ge(l, d(0)) != 0 {
		g = y
		goto b
	}
	goto f
ak:
	cG = i(*S(p.Add(a, v(u(c))+591)))
	if -1 < cG {
		goto al
	}
	cH = *I(p.Add(a, v(u(c))+580))
	cI = *I(p.Add(a, v(u(c))+588))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
al:
	cJ = i(*S(p.Add(a, v(u(c))+607)))
	if -1 < cJ {
		goto am
	}
	cK = *I(p.Add(a, v(u(c))+596))
	cL = *I(p.Add(a, v(u(c))+604))
	Fn9018(m, cK, cL&2147483647)
	a = m.M
am:
	y = l
	goto d
e:
	cD = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if -1 < cE {
		goto an
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	Fn9058(m, cF)
	a = m.M
an:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
s:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	N = *I(p.Add(a, v(u(c))+68))
	ci = base.B2i32(N < 0)
	if N < 0 {
		goto ao
	}
	av = N
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = av
	cj = *I(p.Add(a, v(u(c))+72))
	if N < 0 {
		goto aq
	}
	aw = G
ar:
	*I(p.Add(a, v(u(c))+580)) = aw
	l = Fn19053(m, l0, c+580, l2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	if base.F64_ge(l, d(0)) == 0 {
		y = U
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if Y == 0 {
		y = l
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cl == 0 {
		y = l
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 244, 4)))
	if ax == 0 {
		y = l
		goto d
	}
	Fn13480(m, c+596, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto e
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 4)))
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 607, 1))))
	*D(p.Add(a, v(u(c))+24)) = l
	if co < 0 {
		goto as
	}
	ay = c + 596
at:
	*I(p.Add(a, v(u(c))+16)) = ay
	Fn18676(m, c+580, 1570556, c+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto o
	}
	cq = *I(p.Add(a, v(u(c))+580))
	O = i(*S(p.Add(a, v(u(c))+591)))
	cr = base.B2i32(O < 0)
	if O < 0 {
		goto au
	}
	az = c + 580
av:
	cs = *I(p.Add(a, v(u(c))+584))
	if O < 0 {
		goto aw
	}
	aA = O
ax:
	ct = Fn9639(m, ax+56, az, aA)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto ay
	}
	goto ak
k:
	cg = *I(p.Add(a, v(u(c))+72))
	if o < 0 {
		goto az
	}
	at = G
aA:
	au = at + s<<2
	if o < 0 {
		aB = au
		aC = ao
		goto E
	}
	*I(p.Add(a, v(u(c))+68)) = o + 1
	aD = au
	goto F
t:
	s = ao
	goto u
v:
	ap = 4
	goto w
x:
	A = cb
	goto y
B:
	ar = cd
	goto C
az:
	at = cg
	goto aA
ao:
	av = ch
	goto ap
aq:
	aw = cj
	goto ar
as:
	ay = cn
	goto at
o:
	cz = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 607, 1))))
	if -1 < cA {
		goto aB
	}
	cB = *I(p.Add(a, v(u(c))+596))
	cC = *I(p.Add(a, v(u(c))+604))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
aB:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto e
ay:
	cv = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 591, 1))))
	if -1 < cw {
		goto aC
	}
	cx = *I(p.Add(a, v(u(c))+580))
	cy = *I(p.Add(a, v(u(c))+588))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto o
au:
	az = cq
	goto av
aw:
	aA = cs
	goto ax
W:
	aa = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aG + i(u(Z+31)>>(uint(aa)%32))&536870908 + -4
	switch i(u(aF)>>(uint(aa)%32)) & aa {
	default:
		goto X
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
	}
	*I(p.Add(a, v(u(h))+8)) = -16777216
	*B(p.Add(a, v(u(h))+10)) = b(P)
	goto g
aE:
	*I(p.Add(a, v(u(h))+8)) = -256
	*B(p.Add(a, v(u(h))+9)) = b(P)
	goto g
aD:
	*I(p.Add(a, v(u(h))+8)) = -1
	*B(p.Add(a, v(u(h))+8)) = b(P)
	goto g
Z:
	n = E
	goto aa
ab:
	aJ = cZ
	goto ac
n:
	db = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < dc {
		goto aF
	}
	dd = *I(p.Add(a, v(u(c))+52))
	de = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, dd, de&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
ah:
	c7 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 607, 1))))
	if -1 < c8 {
		goto aG
	}
	c9 = *I(p.Add(a, v(u(c))+596))
	da = *I(p.Add(a, v(u(c))+604))
	Fn9018(m, c9, da&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(c7)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto n
ad:
	aK = c2
	goto ae
af:
	aL = c4
	goto ag
}
func Fn19184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, a4, a5, z, a6, R, a7, a8, a9, l, r, ba, bb, bc, bd, be i
	var bf, bg, ax, bh, A, bi, S, bj, bk, bl, e, s, bm, bn, bo, bp i
	var bq, br, bs, C, bt, T, bu, bv, bw, c, bx, ay, by, bz, az, aA i
	var bA, U, bB, bC, bD, bE, q, E, aB, F, bF, V, bG, bH, bI, f i
	var bJ, t, bK, bL, aC, aD, bM, bN, bO, bP, G, aE, K, bQ, W, bR i
	var bS, bT, g, bU, w, bV, bW, aF, aG, bX, bY, bZ, b0, X, Y, b1 i
	var aH, aI, L, b2, Z, b3, b4, b5, k, x, b6, b7, b8, b9, aa, ca i
	var cb, ab, cc, N, cd, ce, cf, cg, O, ch, ci, aJ, aK, cj, P, ck i
	var cl, cm, cn, ac, co, cp, cq, cr, aL, cs, ct, aM, cu, cv, cw, cx i
	var cy, ad, cz, cA, cB, cC, aN, aO, ae, cD, cE, cF, cG i
	var aP, af, ag, ah, aQ, ai, y, aj, aR, ak, cH, cI, cJ, cK, al, am j
	var aS, an, ao, ap, aT, aq, ar, as, aU, at j
	var Q, aV, aW, aX, au, n, cL, av, aY, aZ, a0, cM, a1, a2, a3, cN d
	var aw d
	_, _, _ = cu, cB, cF
	o = m.G0
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 36, 4)))
	if a5 != 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	R = *I(p.Add(a, v(u(z))+4))
	if u(a6-R) < 136 {
		goto h
	}
	*I(p.Add(a, v(u(z))+4)) = R + 136
	l = R
i:
	if l == 0 {
		goto j
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4))) = r
	*I(p.Add(a, v(u(l))+48)) = r
	aP = 0
	*J(p.Add(a, v(u(l))+40)) = aP
	af = 1
	*J(p.Add(a, v(u(l))+32)) = af
	*J(p.Add(a, v(u(l))+24)) = af
	*J(p.Add(a, v(u(l))+4)) = aP
	ba = 255
	*B(p.Add(a, v(u(l))+3)) = b(ba)
	*I(p.Add(a, v(u(l))+104)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = af
	*H(p.Add(a, base.MemoryEA(m, v(u(l+108)), 0, 2))) = h(r)
	bb = i(*B(p.Add(a, v(u(l))+2)))
	bc = bb & 252
	*B(p.Add(a, v(u(l))+2)) = b(bc)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4))) = 11359
	*I(p.Add(a, v(u(l))+96)) = 0
	bd = 21
	*B(p.Add(a, u(l))) = b(bd)
	*J(p.Add(a, v(u(l))+16)) = 0
	base.MemoryFill(m, l+56, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l
	be = *I(p.Add(a, v(u(l1))+12))
	bf = Fn13925(m, l1, be, l, 0, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+124))
	*I(p.Add(a, v(u(l0))+124)) = bf
	if ax != 0 {
		ae = ax
		goto b
	}
c:
	return
b:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, ae)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
g:
	bh = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	S = *I(p.Add(a, v(u(A))+4))
	if u(bi-S) < 136 {
		goto k
	}
	*I(p.Add(a, v(u(A))+4)) = S + 136
	e = S
l:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = s
	ag = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = ag
	ah = 0
	*J(p.Add(a, v(u(e))+80)) = ah
	*J(p.Add(a, v(u(e))+72)) = ag
	*J(p.Add(a, v(u(e))+64)) = ag
	aQ = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = aQ
	*I(p.Add(a, v(u(e))+48)) = s
	*J(p.Add(a, v(u(e))+40)) = ah
	ai = 1
	*J(p.Add(a, v(u(e))+32)) = ai
	*J(p.Add(a, v(u(e))+24)) = ai
	*J(p.Add(a, v(u(e))+16)) = aQ
	*J(p.Add(a, v(u(e))+4)) = ah
	bm = 255
	*B(p.Add(a, v(u(e))+3)) = b(bm)
	*I(p.Add(a, v(u(e))+104)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = ai
	*H(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 2))) = h(s)
	bn = i(*B(p.Add(a, v(u(e))+2)))
	bo = bn & 252
	*B(p.Add(a, v(u(e))+2)) = b(bo)
	bp = 4
	*B(p.Add(a, u(e))) = b(bp)
	*I(p.Add(a, v(u(e))+96)) = bh
	*I(p.Add(a, v(u(e))+100)) = l0 + 16
	bq = *I(p.Add(a, v(u(l0))+88))
	if bq != 3 {
		goto d
	}
	br = *I(p.Add(a, v(u(l0))+92))
	bs = *I(p.Add(a, v(u(l0))+104))
	if br|bs == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l1))+12))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	T = *I(p.Add(a, v(u(C))+4))
	if u(bt-T) < 136 {
		goto m
	}
	*I(p.Add(a, v(u(C))+4)) = T + 136
	c = T
n:
	if c != 0 {
		goto o
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	aA = bx & -3
p:
	bA = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bA)
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = U
	*H(p.Add(a, v(u(c))+120)) = h(U)
	*J(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, v(u(c))+104)) = 1
	*I(p.Add(a, v(u(c))+96)) = e
	bB = i(*B(p.Add(a, v(u(e))+3)))
	*B(p.Add(a, v(u(c))+3)) = b(bB)
	bC = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+4)) = bC
	bD = i(*B(p.Add(a, v(u(e))+2)))
	bE = bD&2 | aA
	*B(p.Add(a, v(u(c))+2)) = b(bE)
	q = *I(p.Add(a, v(u(c))+96))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 8)))
	if base.F64_ge(Q, d(0)) == U {
		au = d(-1)
		goto e
	}
	cH = *J(p.Add(a, v(u(c))+112))
	aV = base.F64_convert_i64_u(cH)
	if base.F64_le(Q, aV) != 0 {
		au = d(0)
		goto e
	}
	cI = *J(p.Add(a, v(u(c))+104))
	aW = base.F64_convert_i64_u(cI)
	if base.F64_gt(Q, aW) != 0 {
		goto q
	}
	aX = Q
r:
	au = base.F64_sub(aX, aV)
e:
	*D(p.Add(a, v(u(c))+56)) = au
	n = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 8)))
	if base.F64_lt(n, d(0)) == 0 {
		goto s
	}
	cL = *D(p.Add(a, v(u(q))+64))
	*D(p.Add(a, v(u(c))+64)) = cL
	aw = d(-1e+12)
f:
	*D(p.Add(a, v(u(c))+72)) = aw
	E = c
t:
	aB = *I(p.Add(a, v(u(l0))+92))
	if aB != 0 {
		goto u
	}
	G = E
v:
	aE = *I(p.Add(a, v(u(l0))+104))
	if aE != 0 {
		goto w
	}
	X = G
x:
	Y = *I(p.Add(a, v(u(l0))+12))
	b1 = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4))) = b1
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(Y))+120))
	if aI == 0 {
		goto y
	}
	L = *I(p.Add(a, v(u(l1))+12))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Z = *I(p.Add(a, v(u(L))+4))
	if u(b2-Z) < 136 {
		goto z
	}
	*I(p.Add(a, v(u(L))+4)) = Z + 136
	k = Z
A:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4))) = x
	ar = -4436860832214679552
	*J(p.Add(a, v(u(k))+88)) = ar
	as = 0
	*J(p.Add(a, v(u(k))+80)) = as
	*J(p.Add(a, v(u(k))+72)) = ar
	*J(p.Add(a, v(u(k))+64)) = ar
	aU = -4616189618054758400
	*J(p.Add(a, v(u(k))+56)) = aU
	*I(p.Add(a, v(u(k))+48)) = x
	*J(p.Add(a, v(u(k))+40)) = as
	at = 1
	*J(p.Add(a, v(u(k))+32)) = at
	*J(p.Add(a, v(u(k))+24)) = at
	*J(p.Add(a, v(u(k))+16)) = aU
	*J(p.Add(a, v(u(k))+4)) = as
	b6 = 255
	*B(p.Add(a, v(u(k))+3)) = b(b6)
	*I(p.Add(a, v(u(k))+104)) = x
	*H(p.Add(a, base.MemoryEA(m, v(u(k+108)), 0, 2))) = h(x)
	b7 = i(*B(p.Add(a, v(u(k))+2)))
	b8 = b7 & 252
	*B(p.Add(a, v(u(k))+2)) = b(b8)
	*I(p.Add(a, v(u(k))+96)) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 8))) = at
	*I(p.Add(a, v(u(k))+100)) = aI
	*I(p.Add(a, v(u(k))+104)) = X
	b9 = 23
	*B(p.Add(a, u(k))) = b(b9)
	ab = k
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = ab
	cc = *I(p.Add(a, v(u(l0))+120))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 16, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, N)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 1 {
		ac = N
		goto C
	}
	O = N
D:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	aJ = 2
	aK = *I(p.Add(a, v(u(O))+36))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ch+ci<<(uint(aJ)%32)+i(u(aK)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(cj+aK&255<<(uint(aJ)%32))), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cm = m.T0[cl].(func(*base.Module, i) i)(m, P)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 1 {
		O = P
		goto D
	}
	ac = P
C:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, ac)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l0))+120))
	if u(cq+-2) < 3 {
		aM = 0
		goto E
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 300, 4)))
	aM = ct
E:
	cu = Fn27403(m, aL, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(l1))+12))
	cx = Fn13925(m, l1, cw, ab, aM, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+124))
	*I(p.Add(a, v(u(l0))+124)) = cx
	if ad == 0 {
		goto F
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
F:
	aN = *I(p.Add(a, v(u(l0))+120))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 8))) = 0
	if aO == 0 {
		goto c
	}
	ae = aO
	goto b
h:
	a7 = Fn52150(m, z, 136)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		l = a7
		goto i
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	bj = Fn52150(m, A, 136)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		e = bj
		goto l
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = e
	goto t
m:
	bu = Fn52150(m, C, 136)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		c = bu
		goto n
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ay)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = y
	aj = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = aj
	*J(p.Add(a, v(u(c))+80)) = y
	*J(p.Add(a, v(u(c))+72)) = aj
	*J(p.Add(a, v(u(c))+64)) = aj
	aR = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = aR
	*I(p.Add(a, v(u(c))+48)) = ay
	*J(p.Add(a, v(u(c))+40)) = y
	ak = 1
	*J(p.Add(a, v(u(c))+32)) = ak
	*J(p.Add(a, v(u(c))+24)) = ak
	*J(p.Add(a, v(u(c))+16)) = aR
	*J(p.Add(a, v(u(c))+4)) = y
	by = 255
	*B(p.Add(a, v(u(c))+3)) = b(by)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = y
	bz = i(*B(p.Add(a, v(u(c))+2)))
	az = bz & -4
	*B(p.Add(a, v(u(c))+2)) = b(az)
	aA = az
	goto p
q:
	aX = aW
	goto r
s:
	av = *D(p.Add(a, v(u(q))+56))
	if base.F64_lt(av, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = n
		aw = n
		goto f
	}
	cJ = *J(p.Add(a, v(u(c))+104))
	aY = base.F64_div(base.F64_convert_i64_u(cJ), av)
	aZ = d(1)
	if base.F64_lt(aY, aZ) != 0 {
		goto G
	}
	a0 = aZ
H:
	cM = *D(p.Add(a, v(u(q))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(a0, base.F64_sub(cM, n)), n)
	cK = *J(p.Add(a, v(u(c))+112))
	a1 = base.F64_div(base.F64_convert_i64_u(cK), av)
	a2 = d(1)
	if base.F64_lt(a1, a2) != 0 {
		goto I
	}
	a3 = a2
J:
	cN = *D(p.Add(a, v(u(q))+64))
	aw = base.F64_add(base.F64_mul(a3, base.F64_sub(cN, n)), n)
	goto f
G:
	a0 = aY
	goto H
I:
	a3 = a1
	goto J
u:
	F = *I(p.Add(a, v(u(l1))+12))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	V = *I(p.Add(a, v(u(F))+4))
	if u(bF-V) < 136 {
		goto K
	}
	*I(p.Add(a, v(u(F))+4)) = V + 136
	f = V
L:
	if f != 0 {
		goto M
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	aD = bJ & -3
N:
	bM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 1))) = b(bM)
	*I(p.Add(a, v(u(f))+100)) = aB
	*I(p.Add(a, v(u(f))+96)) = E
	bN = 29
	*B(p.Add(a, u(f))) = b(bN)
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	bP = bO&2 | aD
	*B(p.Add(a, v(u(f))+2)) = b(bP)
	G = f
	goto v
K:
	bG = Fn52150(m, F, 136)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		f = bG
		goto L
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4))) = t
	al = -4436860832214679552
	*J(p.Add(a, v(u(f))+88)) = al
	am = 0
	*J(p.Add(a, v(u(f))+80)) = am
	*J(p.Add(a, v(u(f))+72)) = al
	*J(p.Add(a, v(u(f))+64)) = al
	aS = -4616189618054758400
	*J(p.Add(a, v(u(f))+56)) = aS
	*I(p.Add(a, v(u(f))+48)) = t
	*J(p.Add(a, v(u(f))+40)) = am
	an = 1
	*J(p.Add(a, v(u(f))+32)) = an
	*J(p.Add(a, v(u(f))+24)) = an
	*J(p.Add(a, v(u(f))+16)) = aS
	*J(p.Add(a, v(u(f))+4)) = am
	bK = 255
	*B(p.Add(a, v(u(f))+3)) = b(bK)
	*I(p.Add(a, v(u(f))+104)) = t
	*H(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 2))) = h(t)
	bL = i(*B(p.Add(a, v(u(f))+2)))
	aC = bL & -4
	*B(p.Add(a, v(u(f))+2)) = b(aC)
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = an
	aD = aC
	goto N
w:
	K = *I(p.Add(a, v(u(l1))+12))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	W = *I(p.Add(a, v(u(K))+4))
	if u(bQ-W) < 136 {
		goto O
	}
	*I(p.Add(a, v(u(K))+4)) = W + 136
	g = W
P:
	if g != 0 {
		goto Q
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	aG = bU & -3
R:
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 1))) = b(bX)
	*I(p.Add(a, v(u(g))+100)) = aE
	*I(p.Add(a, v(u(g))+96)) = G
	bY = 29
	*B(p.Add(a, u(g))) = b(bY)
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))))
	b0 = bZ&2 | aG
	*B(p.Add(a, v(u(g))+2)) = b(b0)
	X = g
	goto x
O:
	bR = Fn52150(m, K, 136)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		g = bR
		goto P
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4))) = w
	ao = -4436860832214679552
	*J(p.Add(a, v(u(g))+88)) = ao
	ap = 0
	*J(p.Add(a, v(u(g))+80)) = ap
	*J(p.Add(a, v(u(g))+72)) = ao
	*J(p.Add(a, v(u(g))+64)) = ao
	aT = -4616189618054758400
	*J(p.Add(a, v(u(g))+56)) = aT
	*I(p.Add(a, v(u(g))+48)) = w
	*J(p.Add(a, v(u(g))+40)) = ap
	aq = 1
	*J(p.Add(a, v(u(g))+32)) = aq
	*J(p.Add(a, v(u(g))+24)) = aq
	*J(p.Add(a, v(u(g))+16)) = aT
	*J(p.Add(a, v(u(g))+4)) = ap
	bV = 255
	*B(p.Add(a, v(u(g))+3)) = b(bV)
	*I(p.Add(a, v(u(g))+104)) = w
	*H(p.Add(a, base.MemoryEA(m, v(u(g+108)), 0, 2))) = h(w)
	bW = i(*B(p.Add(a, v(u(g))+2)))
	aF = bW & -4
	*B(p.Add(a, v(u(g))+2)) = b(aF)
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = aq
	aG = aF
	goto R
y:
	aa = 0
	ca = Fn25262(m, l1, Y, aH, aa, aa, aa, X)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ab = ca
	goto B
z:
	b3 = Fn52150(m, L, 136)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		k = b3
		goto A
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var aJ, aK, X, aL, c, aM, aN, Y, aO, aP, aQ, aR, Z, aS, aT, aU i
	var r, aV, aa, E, aW, ab, F, aX, aY, ac, aZ, s, a0, ad, a1, ae i
	var af, G, t, a2, a3, w, a4, ag, ah, a5, K, a6, a7, a8, L, a9 i
	var ba, bb, bc, x, bd, be, bf, N, O, ai, bg, bh, bi, aj, P, ak i
	var y, Q, bj, al, bk, bl, bm, bn, R, f, bo, bp, am, an, ao, ap i
	var bq, aq, br, ar, n, as, at, g, o, au, bs, bt, bu, av, z, bv i
	var bw, d, aw, S, bx, ax, by, A, bz, ay, bA, az, bB, bC, aA, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aB, bN, bO, bP, bQ, C, bR i
	var T, bS, bT, bU, k, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, V, aC, cb, cc, cd, ce, W, aD, cf, cg, ch i
	var ci i
	var aE, cj, ck, cl, cm, cn, aF, q, aG, e, l, aH, co, aI, cp, cq j
	var cr, cs, ct, cu j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, a0, bb, be, bo, bI, bK, b2, b5, b8, cd, ch
	aJ = l11
	aK = l15
	X = 0
	aL = m.G0
	c = aL - 384
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = X
	*I(p.Add(a, v(u(l0))+28)) = l5
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l16
	*I(p.Add(a, v(u(l0))+8)) = X
	*I(p.Add(a, u(l0))) = 10117420
	*I(p.Add(a, v(u(l0))+4)) = l1
	aM = Fn20682(m, l0+40, l6, l7, l8, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	Y = Fn20682(m, l0+392, l3, l7, l8, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 8))) = l8
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = aE
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = aP
	aQ = *I(p.Add(a, v(u(l0))+408))
	aR = *I(p.Add(a, v(u(l0))+396))
	if -1 < aR {
		goto l
	}
	Z = aQ
m:
	aS = Fn14411(m, c+32, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto i
	}
	aU = *I(p.Add(a, v(u(l0))+404))
	r = *I(p.Add(a, v(u(l0))+396))
	aV = base.B2i32(r < 0)
	if r < 0 {
		goto n
	}
	aa = r
o:
	if aa == 0 {
		goto i
	}
	E = l0 + 400
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if r < 0 {
		goto p
	}
	ab = E
q:
	F = ab
r:
	aX = Fn16606(m, c+32, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = F + 80
	aZ = *I(p.Add(a, v(u(l0))+400))
	s = *I(p.Add(a, v(u(l0))+396))
	a0 = base.B2i32(s < 0)
	if s < 0 {
		goto s
	}
	ad = E
t:
	a1 = *I(p.Add(a, v(u(l0))+404))
	if s < 0 {
		goto u
	}
	ae = s
v:
	if ac != ad+ae*80 {
		F = ac
		goto r
	}
i:
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+736)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 8))) = cj
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(l0+728)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+368)), 0, 8))) = ck
	*I(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	cl = *J(p.Add(a, v(u(l0))+720))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8))) = cl
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	G = *I(p.Add(a, u(l10)))
	if af == G {
		goto j
	}
	t = af - G
	a2 = base.I32_div_s(t, i(40))
	if u(a2) < 107374183 {
		goto w
	}
	Fn13951(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 384
	return l0
c:
	ca = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aC = 0
	*I(p.Add(a, v(u(l0))+28)) = aC
	if V == aC {
		goto x
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, V)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto k
	}
x:
	W = *I(p.Add(a, v(u(l0))+24))
	aD = 0
	*I(p.Add(a, v(u(l0))+24)) = aD
	if W == aD {
		goto y
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, W)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto k
	}
y:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
k:
	return 0
d:
	b7 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = Fn13942(m, aM)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto c
a:
	b4 = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = Fn13942(m, Y)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto d
l:
	Z = 4
	goto m
n:
	aa = aU
	goto o
p:
	ab = aW
	goto q
s:
	ad = aZ
	goto t
u:
	ae = a1
	goto v
z:
	x = *I(p.Add(a, v(u(c))+20))
	if x == 0 {
		goto A
	}
	*I(p.Add(a, v(u(c))+24)) = x
	bd = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, x, bd-x)
	a = m.M
A:
	be = Fn13942(m, c+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l10))+4))
	O = *I(p.Add(a, u(l10)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1256)), 0, 4))) = 0
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1248)), 0, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1240, 8))) = aF
	ai = l0 + 1240
	bg = base.I32_div_s(N-O, i(40))
	bh = Fn19327(m, ai, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto g
	}
	if base.B2i32(O == N)|bh != 0 {
		goto B
	}
	aj = l0 + 1248
	P = O
C:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1252, 4)))
	y = *I(p.Add(a, v(u(l0))+1244))
	if y < 0 {
		goto D
	}
	Q = y
E:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4)))
	if -1 < y {
		goto F
	}
	al = bj
G:
	if Q != al {
		R = ak
		f = y
		goto H
	}
	bk = Fn19327(m, ai, Q<<1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto g
	}
	if bk != 0 {
		goto I
	}
	bm = *I(p.Add(a, v(u(l0))+1252))
	bn = *I(p.Add(a, v(u(l0))+1244))
	R = bm
	f = bn
H:
	bo = base.B2i32(f < 0)
	if f < 0 {
		goto J
	}
	*I(p.Add(a, v(u(l0))+1244)) = f + 1
K:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if f < 0 {
		goto L
	}
	am = aj
M:
	if f < 0 {
		goto N
	}
	an = f
O:
	ao = 40
	base.MemoryCopy(m, am+an*ao, P, ao)
I:
	ap = P + 40
	if ap != N {
		P = ap
		goto C
	}
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1420, 4))) = 0
	*J(p.Add(a, v(u(l0))+1412)) = 0
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+1408)) = bq
	aq = l0 + 1408
	Fn16611(m, aq, 128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8))) = q
	ar = -1
	*I(p.Add(a, v(u(l0))+1424)) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 8))) = q
	n = 0
	*H(p.Add(a, v(u(l0))+1492)) = h(n)
	*I(p.Add(a, v(u(l0))+1488)) = n
	*I(p.Add(a, v(u(l0))+1484)) = l12
	as = 1
	*B(p.Add(a, v(u(l0))+1482)) = b(as)
	*B(p.Add(a, v(u(l0))+1481)) = b(aJ)
	*B(p.Add(a, v(u(l0))+1480)) = b(aK)
	*B(p.Add(a, v(u(l0))+1472)) = b(n)
	*I(p.Add(a, v(u(l0))+1468)) = n
	*I(p.Add(a, v(u(l0))+1464)) = 15060140
	*J(p.Add(a, v(u(l0))+1456)) = q
	*D(p.Add(a, v(u(l0))+1448)) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1440)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1504)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1512)), 0, 4))) = n
	if u(l12+ar) < 2 {
		goto P
	}
	at = l14
Q:
	*I(p.Add(a, v(u(l0))+1476)) = at
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1830)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 8))) = aG
	base.MemoryFill(m, l0+1936, i(0), i(52))
	base.MemoryFill(m, l0+1840, i(0), i(72))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2032, 4))) = g
	*B(p.Add(a, v(u(l0))+1996)) = b(g)
	*J(p.Add(a, v(u(l0))+1988)) = 4294967295
	e = 0
	*J(p.Add(a, v(u(l0))+2000)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2008)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2016)), 0, 1))) = b(g)
	*J(p.Add(a, v(u(l0))+2020)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2028)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2056, 8))) = e
	*J(p.Add(a, v(u(l0))+2044)) = e
	*B(p.Add(a, v(u(l0))+2040)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2064)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2072)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2384, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2390)), 0, 8))) = e
	base.MemoryFill(m, l0+2496, i(0), i(52))
	base.MemoryFill(m, l0+2400, i(0), i(72))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2588)), 0, 1))) = b(o)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2580, 8))) = l
	*J(p.Add(a, v(u(l0))+2548)) = 4294967295
	*J(p.Add(a, v(u(l0))+2560)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2568)), 0, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2576)), 0, 1))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2622)), 0, 8))) = l
	*I(p.Add(a, v(u(l0))+2592)) = o
	*B(p.Add(a, v(u(l0))+2556)) = b(o)
	*J(p.Add(a, v(u(l0))+2604)) = l
	*B(p.Add(a, v(u(l0))+2600)) = b(o)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 8, 4)))
	switch au {
	case 0:
		goto f
	case 1:
		goto R
	default:
	}
	*I(p.Add(a, v(u(c))+8)) = 14814388
	*I(p.Add(a, v(u(c))+16)) = 0
	bu = m.G1
	av = *I(p.Add(a, v(u(l13))+4))
	*I(p.Add(a, v(u(c))+12)) = c + 8
	z = av
S:
	if z != av+au<<2 {
		goto T
	}
	bv = Fn9798(m, 200)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto h
	}
	aH = 0
	d = Fn12990(m, bv)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = aH
	aw = 1
	*I(p.Add(a, v(u(d))+136)) = aw
	*B(p.Add(a, v(u(d))+132)) = b(aw)
	S = 0
	*I(p.Add(a, v(u(d))+128)) = S
	*I(p.Add(a, v(u(d))+112)) = S
	bx = 8
	*B(p.Add(a, v(u(d))+98)) = b(bx)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(S)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = aH
	co = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aI = co * 21
	if base.I32_wrap_i64(j(v(aI)>>32)) != 0 {
		goto U
	}
	ax = base.I32_wrap_i64(aI)
V:
	*I(p.Add(a, v(u(d))+80)) = ax
	*I(p.Add(a, u(d))) = 9762024
	by = 8
	*B(p.Add(a, v(u(d))+98)) = b(by)
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(A)
	*B(p.Add(a, v(u(d))+104)) = b(A)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	bz = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = bz
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(A)
	ay = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(d))+172)) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = A
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+192)) = d + 188
	bA = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(d))) = 9761284
	if ay != 0 {
		goto W
	}
	az = d + 164
X:
	*I(p.Add(a, v(u(d))+168)) = az
	*I(p.Add(a, v(u(d))+184)) = 0
	*I(p.Add(a, v(u(l0))+1488)) = d
	bB = 1
	*B(p.Add(a, v(u(d))+103)) = b(bB)
	Fn10081(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto h
	}
	aA = *I(p.Add(a, v(u(l0))+1488))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 248, 4)))
	m.T0[bE].(func(*base.Module, i))(m, aA)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto h
	}
	goto f
e:
	ba = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn13942(m, c+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
j:
	a6 = Fn18652(m, l0+752, c+32, c+20, l9)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto Y
	}
	goto z
w:
	w = Fn9012(m, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+20)) = w
	*I(p.Add(a, v(u(c))+28)) = w + t
	ag = t + -40
	ah = 40
	a5 = base.I32_rem_u_s(ag, ah)
	K = ag - a5 + ah
	if K == 0 {
		goto Z
	}
	base.MemoryCopy(m, w, G, K)
Z:
	*I(p.Add(a, v(u(c))+24)) = w + K
	goto j
Y:
	a8 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if L == 0 {
		goto aa
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, L, a9-L)
	a = m.M
aa:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto e
g:
	b1 = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = Fn18653(m, a6)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
D:
	Q = ak
	goto E
F:
	al = 4
	goto G
J:
	*I(p.Add(a, v(u(l0))+1252)) = R + 1
	goto K
L:
	am = bp
	goto M
N:
	an = R
	goto O
b:
	bY = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1244, 4)))
	if -1 < bZ {
		goto ab
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1248, 4)))
	Fn9058(m, b0)
	a = m.M
ab:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto g
P:
	at = as
	goto Q
R:
	bs = *I(p.Add(a, v(u(l13))+4))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	*I(p.Add(a, v(u(l0))+1488)) = bt
	goto f
ac:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bu+380)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	T = *I(p.Add(a, v(u(C))+4))
	if u(bR-T) < 8 {
		goto ad
	}
	*I(p.Add(a, v(u(C))+4)) = T + 8
	k = T
ae:
	if k != 0 {
		goto af
	}
	bV = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4))) = 0
ag:
	z = z + 4
	goto S
h:
	bH = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = Fn18643(m, l0+2056)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = Fn18643(m, l0+1496)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1472, 1))))
	if bM != 1 {
		goto ah
	}
	aB = 0
	*I(p.Add(a, v(u(l0))+1468)) = aB
	*B(p.Add(a, v(u(l0))+1472)) = b(aB)
	bN = *I(p.Add(a, v(u(l0))+1456))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, v(u(l0))+1456)) = 0
ah:
	bO = *I(p.Add(a, v(u(l0))+1416))
	if bO == 0 {
		goto ai
	}
	Fn14374(m, aq, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
ai:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto b
T:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	goto ac
U:
	ax = -1
	goto V
W:
	az = bA
	goto X
ad:
	bS = Fn52150(m, C, 8)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		k = bS
		goto ae
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = bG
	bW = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4))) = k
	*I(p.Add(a, v(u(c))+12)) = k
	bX = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = bX + 1
	goto ag
}
func Fn23992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, a0, c, a1, a2, a3, a4, a5, V, a6, a7, a8, a9, ba, q, W i
	var X, Y, bb, Z, bc, bd, be, bf, h, bg, aa, ab, ac, ad, z, bh i
	var bi, bj, ae, af, A, ag, r, s, t, ah, bk, ai, aj, ak, e, al i
	var am, an, bl, ao, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var ap, by, C, bz, bA, aq, bB, bC, bD, bE, ar, bF, bG, D, bH, bI i
	var bJ, bK, bL, L, bM, bN, as, bO, bP, bQ, at, bR, au, bS, bT, av i
	var aw, bU, ax, bV, bW, bX, bY, ay, bZ, az, o, N, aA, b0, d, b1 i
	var aB, aC, aD, b2, b3, g, w, aE, b4, b5, aF, b6, b7, aG, b8, b9 i
	var ca, aH, cb, aI, cc, aJ, aK, cd, ce, cf, cg, O, P, ch, ci, cj i
	var aL, ck, l, cl, cm, cn, co, aM, aN, cp, cq, Q, cr, cs, ct, cu i
	var cv, cw, aO, cx, cy, cz, cA, cB, aP, cC, cD, cE, cF, aQ, cG, cH i
	var R, cI, cJ, aR, cK, aS, aT, cL, cM, cN, cO, cP, cQ, aU, cR, cS i
	var cT, cU, cV, cW, cX, cY, cZ, aV, c0, S, c1, aW, c2, T, c3, aX i
	var x, E, c4, F, aY, y, G, c5 i
	var H, c6, c7, c8, c9, da, f, db, n, aZ, U, dc, dd, de, df, dg j
	var dh, di j
	_, _, _, _, _, _, _ = a5, be, bX, cE, cN, cP, cT
	K = 0
	a0 = m.G0
	c = a0 - 416
	m.G0 = c
	if l2 == K {
		h = K
		goto i
	}
	a1 = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if a2 != 0 {
		goto r
	}
	a3 = *I(p.Add(a, k[22]))
	a4 = Fn9478(m, l2)
	a = m.M
	if a3 != a4 {
		goto j
	}
	a5 = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a6 = *I(p.Add(a, k[23]))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 112, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 32, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i) i)(m, V, a6, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	if a9 != 0 {
		goto j
	}
r:
	q = a1
s:
	W = 192
	X = c + W + q
	if q == W {
		goto t
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(Y)
	if Y != 0 {
		q = q + 1
		goto s
	}
u:
	Z = *I(p.Add(a, k[24]))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 108, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 48, 4)))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, Z, c+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	h = c + 192
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 0
	*B(p.Add(a, v(u(c))+176)) = b(base.B2i32(l3 != 0))
	if l3 == 0 {
		goto v
	}
	aa = K
	ab = 264
w:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ab)), 0, 4)))
	*I(p.Add(a, v(u(c))+180)) = ac
	ae = aa
	af = ac
	A = 0
x:
	ag = 0
	r = af
	s = ag
	t = ag
y:
	if A != 0 {
		goto z
	}
	if r == 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r+ae)), 0, 4)))
	*I(p.Add(a, v(u(c))+180)) = ah
	e = r
	al = t
	am = ah
A:
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 8))) = H
	*I(p.Add(a, v(u(c))+144)) = 10830916
	*J(p.Add(a, v(u(c))+132)) = H
	*I(p.Add(a, v(u(c))+128)) = 10830796
	an = 0
	*I(p.Add(a, v(u(c))+124)) = an
	*I(p.Add(a, v(u(c))+120)) = 10830876
	*I(p.Add(a, v(u(c))+104)) = 10830836
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if l3 == an {
		goto B
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bm = *I(p.Add(a, v(u(e))+20))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 112, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 32, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, ao, l3, bm)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		T = s
		goto h
	}
B:
	if h == 0 {
		goto C
	}
	br = *I(p.Add(a, v(u(e))+12))
	bs = Fn9471(m, br, h)
	a = m.M
	if bs != 0 {
		T = s
		goto h
	}
C:
	if l6 != 0 {
		goto k
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 452, 1))))
	if bt&1 != 0 {
		goto k
	}
	Fn28153(m, c+104, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn15190(m, l0, 1, c+104)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
k:
	if bl == 0 {
		goto D
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 76, 4)))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 240, 8)))
	c7 = *J(p.Add(a, v(u(e))+48))
	*J(p.Add(a, v(u(ap))+240)) = c6 | c7
D:
	Fn28153(m, c+104, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	C = s
E:
	bz = *I(p.Add(a, v(u(c))+108))
	bA = *I(p.Add(a, v(u(c))+116))
	if bz != bA {
		goto F
	}
	aq = *I(p.Add(a, v(u(c))+168))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		T = C
		goto h
	}
F:
	ar = *I(p.Add(a, v(u(c))+168))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 24, 4)))
	D = m.T0[bG].(func(*base.Module, i, i) i)(m, ar, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+100)) = D
	if D == 0 {
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 116, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, D)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 1 {
		goto l
	}
	L = *I(p.Add(a, v(u(c))+100))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 156, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	as = *I(p.Add(a, v(u(e))+80))
	if as != 0 {
		goto G
	}
	at = 0
H:
	if bN == 1 {
		goto I
	}
	if at == 0 {
		R = C
		goto m
	}
I:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 532, 1))))
	if bR != 1 {
		goto l
	}
	*I(p.Add(a, v(u(L))+144)) = e
l:
	if C&1 != 0 {
		goto J
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	av = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+bT<<(uint(av)%32)+i(u(aw)>>6)&67108860)), 0, 4)))
	ax = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU+aw&255<<(uint(av)%32))), 0, 4))) = ax
	g = ax
K:
	if l6 == 0 {
		l = g
		goto c
	}
	w = *I(p.Add(a, v(u(c))+108))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 1))))
	if aE != 1 {
		goto L
	}
	b4 = *I(p.Add(a, v(u(c))+164))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	aF = b5 + 20
M:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if b6 != 0 {
		l = g
		goto c
	}
	b7 = *I(p.Add(a, v(u(e))+144))
	aG = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	if base.B2i32(b7 != aG)&base.B2i32(b8 == aG) != 0 {
		l = g
		goto c
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1070, 1))))
	if b9&1 != 0 {
		l = g
		goto c
	}
	ca = *I(p.Add(a, v(u(e))+120))
	if ca != 0 {
		l = g
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aE == 0 {
		goto N
	}
	cb = *I(p.Add(a, v(u(c))+164))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	O = cc
	P = aI + 444
n:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4)))
	ci = Fn15189(m, l0, P, O, aH, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aL = ci & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 204, 4))) = aL
	if aL == 0 {
		goto O
	}
	ck = *I(p.Add(a, v(u(c))+100))
	l = ck
c:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 188, 4)))
	dd = m.T0[cm].(func(*base.Module, i) j)(m, l)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 76, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 240, 8)))
	*J(p.Add(a, v(u(aM))+240)) = de | dd
	aN = *I(p.Add(a, v(u(c))+168))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 28, 4)))
	Q = m.T0[cq].(func(*base.Module, i) i)(m, aN)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if Q == 0 {
		goto P
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	ct = *I(p.Add(a, v(u(l0))+1012))
	Fn28159(m, cs, Q, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	R = 1
m:
	Fn28154(m, c+104)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	C = R
	goto E
j:
	h = l2
	goto i
f:
	return 0
t:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(bb)
	goto u
e:
	aY = c + 172
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	if y == 0 {
		goto Q
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if G == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = G
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, G, c5-G)
	a = m.M
R:
	Fn9018(m, y, 12)
	a = m.M
Q:
	*I(p.Add(a, v(u(aY))+12)) = 0
	m.G0 = c + 416
	return F
b:
	F = 1
	goto e
a:
	c3 = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = c + 172
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	if x == 0 {
		goto S
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if E == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = E
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, E, c4-E)
	a = m.M
T:
	Fn9018(m, x, 12)
	a = m.M
S:
	*I(p.Add(a, v(u(aX))+12)) = 0
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto f
U:
	ad = 0
	*I(p.Add(a, v(u(c))+180)) = ad
	z = Fn9012(m, 12)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = 0
	*J(p.Add(a, u(z))) = 0
	*I(p.Add(a, v(u(c))+184)) = z
	bi = *I(p.Add(a, v(u(l1))+336))
	Fn23993(m, c+172, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = 92
	af = ad
	A = z
	goto x
v:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 594, 1))))
	if bg == 1 {
		goto U
	}
	aa = 92
	ab = 268
	goto w
h:
	r = am
	s = T
	t = al
	goto y
g:
	if s&1 == 0 {
		goto V
	}
	F = 0
	goto e
z:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ai = *I(p.Add(a, u(A)))
	if t == (bk-ai)>>2 {
		goto g
	}
	aj = t + 1
	*I(p.Add(a, v(u(c))+188)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+t<<2)), 0, 4)))
	if ak == 0 {
		goto g
	}
	e = ak
	al = aj
	am = r
	goto A
G:
	bO = *I(p.Add(a, v(u(L))+140))
	bP = Fn23988(m, bO, as)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	at = bP
	goto H
J:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	bX = Fn12335(m, l4, c+100)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	bZ = *I(p.Add(a, v(u(l4))+4))
	az = bW - bV + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = bZ + az
	*I(p.Add(a, v(u(c))+408)) = l4
	*I(p.Add(a, v(u(c))+404)) = ay + -1
	*I(p.Add(a, v(u(c))+400)) = l4
	*I(p.Add(a, v(u(c))+396)) = ay
	*I(p.Add(a, v(u(c))+392)) = l4
	c8 = *J(p.Add(a, v(u(c))+408))
	*J(p.Add(a, v(u(c))+72)) = c8
	c9 = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, v(u(c))+64)) = c9
	da = *J(p.Add(a, v(u(c))+392))
	*J(p.Add(a, v(u(c))+56)) = da
	o = c + 80
	N = c + 72
	aA = c + 64
	b0 = m.G0
	d = b0 - 96
	m.G0 = d
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if b1 != aB {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = f
	*J(p.Add(a, u(o))) = f
o:
	m.G0 = d + 96
	b2 = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, u(l5))) = l4
	*I(p.Add(a, v(u(l5))+4)) = b2 + az
	b3 = *I(p.Add(a, v(u(c))+100))
	g = b3
	goto K
W:
	aC = base.I32_wrap_i64(j(v(f) >> 32))
	if aB == aC {
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = f
		db = *J(p.Add(a, u(N)))
		*J(p.Add(a, u(o))) = db
		goto o
	}
	n = *J(p.Add(a, u(N)))
	aZ = 32
	U = *J(p.Add(a, u(aA)))
	aD = base.I32_wrap_i64(j(v(U) >> (uint(aZ) % 64)))
	if base.I32_wrap_i64(j(v(n)>>(uint(aZ)%64)))+1 != aD {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = n
	*J(p.Add(a, v(u(d))+16)) = n
	*J(p.Add(a, v(u(d))+8)) = f
	Fn24037(m, d+64, d+16, d+8)
	a = m.M
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = f
	dc = *J(p.Add(a, v(u(d))+64))
	*J(p.Add(a, u(o))) = dc
	goto o
X:
	if aD+1 == aC {
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = n
		*J(p.Add(a, v(u(d))+32)) = n
		*J(p.Add(a, v(u(d))+24)) = f
		Fn24038(m, d+64, d+32, d+24)
		a = m.M
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = n
	*J(p.Add(a, v(u(d))+72)) = f
	*J(p.Add(a, v(u(d))+56)) = n
	*J(p.Add(a, v(u(d))+48)) = U
	*J(p.Add(a, v(u(d))+40)) = f
	Fn24039(m, d+64, d+56, d+48, d+40)
	a = m.M
	goto p
O:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 60, 4)))
	*I(p.Add(a, v(u(c))+44)) = aH
	*I(p.Add(a, v(u(c))+40)) = cG
	*I(p.Add(a, v(u(c))+36)) = aQ + 100
	*I(p.Add(a, v(u(c))+32)) = 752849
	Fn52178(m, 1142, 0, c+32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
L:
	aF = w + 16
	goto M
N:
	aJ = w + 444
	aK = *I(p.Add(a, v(u(w))+12))
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	if aK != cd {
		O = aK
		P = aJ
		goto n
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 196, 4)))
	O = cg
	P = aJ
	goto n
P:
	cv = *I(p.Add(a, v(u(l0))+1016))
	if cv == 0 {
		goto q
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if cw == 0 {
		goto q
	}
	aO = *I(p.Add(a, v(u(c))+100))
	*J(p.Add(a, v(u(c))+80)) = 4294967680
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 300, 4)))
	df = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+24)) = df
	cz = m.T0[cy].(func(*base.Module, i, i, i, i) i)(m, aO, c+24, 1, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto b
	}
q:
	*I(p.Add(a, v(u(c))+80)) = 0
	cB = *I(p.Add(a, v(u(l0))+1012))
	*I(p.Add(a, v(u(c))+84)) = cB
	aP = *I(p.Add(a, v(u(c))+100))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 8))) = 4294967668
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 300, 4)))
	dg = *J(p.Add(a, v(u(c))+408))
	*J(p.Add(a, v(u(c))+16)) = dg
	cE = m.T0[cD].(func(*base.Module, i, i, i, i) i)(m, aP, c+16, 6, c+80)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	R = 1
	goto m
V:
	if l3 == 0 {
		goto Y
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if cJ != 0 {
		goto Z
	}
Y:
	aR = 0
	Fn52178(m, 1096, aR, aR)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
Z:
	aS = 0
	*B(p.Add(a, v(u(c))+120)) = b(aS)
	*I(p.Add(a, v(u(c))+116)) = aS
	*I(p.Add(a, v(u(c))+112)) = 15060140
	*J(p.Add(a, v(u(c))+104)) = 0
	if h == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(c))+80)) = h
	aT = 0
	cL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cM = Fn9478(m, h)
	a = m.M
	*B(p.Add(a, v(u(c))+96)) = b(aT)
	*I(p.Add(a, v(u(c))+92)) = aT
	*I(p.Add(a, v(u(c))+88)) = cL
	*I(p.Add(a, v(u(c))+84)) = cM
	cN = Fn28763(m, c+104, c+80)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto d
	}
	cP = Fn9813(m, c+104, 46)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto d
	}
aa:
	*I(p.Add(a, v(u(c))+80)) = l3
	aU = 0
	cR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cS = Fn9478(m, l3)
	a = m.M
	*B(p.Add(a, v(u(c))+96)) = b(aU)
	*I(p.Add(a, v(u(c))+92)) = aU
	*I(p.Add(a, v(u(c))+88)) = cR
	*I(p.Add(a, v(u(c))+84)) = cS
	cT = Fn28763(m, c+104, c+80)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto d
	}
	cV = Fn11009(m, c+104)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = cV
	Fn52178(m, 1051, 0, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto d
	}
	S = 1
	c1 = i(*B(p.Add(a, v(u(c))+120)))
	if c1 != S {
		F = S
		goto e
	}
	aW = 0
	*I(p.Add(a, v(u(c))+116)) = aW
	*B(p.Add(a, v(u(c))+120)) = b(aW)
	c2 = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, c2)
	a = m.M
	F = S
	goto e
d:
	cY = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if cZ != 1 {
		goto ab
	}
	aV = 0
	*I(p.Add(a, v(u(c))+116)) = aV
	*B(p.Add(a, v(u(c))+120)) = b(aV)
	c0 = *I(p.Add(a, v(u(c))+104))
	Fn9058(m, c0)
	a = m.M
ab:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
}
func Fn24986(m *base.Module, l0 int32) int32 {
	a := m.M
	var bi, e, c, d, ad, bj, bk, ae, bl, bm, af, bn, D, E, bo, ag i
	var bp, bq, F, br, w, g, bs, ah, bt, bu, bv, bw, bx, by, ai, bz i
	var bA, bB, bC, bD, bE, aj, bF, bG, bH, bI, bJ, bK, bL, ak, al, bM i
	var bN, bO, bP, G, bQ, am, K, bR, an, bS, bT, bU, bV, ao, bW, bX i
	var bY, bZ, b0, b1, b2, b3, L, b4, ap, b5, b6, b7, b8, b9, N, O i
	var ca, aq, cb, cc, cd, ce, ar, cf, cg, ch, ci, as, cj, ck, cl, cm i
	var cn, at, co, cp, cq, cr, cs, ct, cu, cv, au, cw, cx, cy, cz, av i
	var cA, cB, cC, cD, cE, aw, cF, cG, cH, cI, cJ, cK, f, cL, cM, ax i
	var ay, cN, cO, cP, cQ, cR, cS, cT, cU, P, cV, cW, az, Q, cX, cY i
	var aA, cZ, aB, c0, c1, R, aC, c2, x, S, c3, c4, aD, aE, c5, c6 i
	var c7, c8, k, c9, da, aF, aG, db, aH, dc, T, dd, de, l, aI, df i
	var y, dg, dh, di, dj, dk, aJ, U, dl, aK, dm, dn, do, dp, n, dq i
	var V, dr, ds, dt, aL, aM, aN, W, du, aO, dv, dw, dx, aP, dy, aQ i
	var dz, dA, o, X, dB, Y, aR, dC, aS, aT i
	var Z, aa, z, ab, q, dD, aU, aV, dE, aW, dF, A, dG, aX, aY, dH j
	var dI, dJ, r, aZ, a0, a1, a2, a3, C, a4, ac, a5, s, a6, a7, dK j
	var a8, a9, ba, bb, bc, dL, bd, be, bf, dM, bg, dN, t, bh, dO, dP j
	_, _, _, _ = cS, c7, dm, dv
	bi = m.G0
	e = bi - 64
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-96)), 0, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 8)))
	if Z == 0 {
		goto d
	}
	ad = c + -20
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bj != 0 {
		goto r
	}
	z = Z
	D = 0
s:
	E = 0
	ab = 1
t:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bo+E)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 4)))
	F = m.T0[bq].(func(*base.Module, i) i)(m, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if F == 0 {
		q = z
		w = D
		g = F
		goto i
	}
	if z != ab {
		E = E + 4
		ab = ab + 1
		goto t
	}
	q = z
	w = D
	g = F
i:
	bs = *I(p.Add(a, u(ad)))
	switch bs {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if w|g != 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 92, 4)))
	m.T0[bH].(func(*base.Module, i, i, j))(m, aj, bF, q+1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bJ = Fn17674(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	f = bJ
c:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 2))))
	if cM&4096 != 0 {
		goto w
	}
	ax = cL
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-84)), 0, 4))) = ax
	ay = 0
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if cN&1 == ay {
		aT = ay
		goto y
	}
f:
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = bf
	cO = *I(p.Add(a, v(u(l0))+12))
	cP = *I(p.Add(a, v(u(l0))+40))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+-96)), 0, 4)))
	Fn18088(m, e+12, cO, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = Fn17593(m, e+12, e+40)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto z
	}
	Q = e + 12
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if cX == 0 {
		goto A
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	Fn9058(m, cY)
	a = m.M
A:
	aA = *I(p.Add(a, v(u(Q))+4))
	if aA == 0 {
		goto B
	}
	Fn9018(m, aA, 1)
	a = m.M
B:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aB = *I(p.Add(a, v(u(l0))+64))
	if 0 < cZ-aB {
		R = aB
		goto C
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = *I(p.Add(a, v(u(l0))+64))
	R = c1
C:
	*I(p.Add(a, v(u(l0))+64)) = R + 1
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(aC)
	c2 = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = c2 + -1
	bg = 0
	x = *I(p.Add(a, v(u(l0))+40))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x+-76)), 0, 4)))
	if S == aC {
		t = bg
		goto j
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 1))))
	if c3 != 1 {
		t = bg
		goto j
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(c4+-8)), 0, 8)))
	t = dN
j:
	aD = x + -104
	*I(p.Add(a, v(u(l0))+40)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x+-72)), 0, 4)))
	if aE == 0 {
		goto D
	}
	c5 = Fn17561(m, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	Fn9058(m, c5)
	a = m.M
D:
	c7 = Fn17614(m, aD)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if S == 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+40))
	c9 = *I(p.Add(a, v(u(l0))+36))
	if k == c9 {
		goto e
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-3)), 0, 1))))
	if da != 1 {
		goto e
	}
	aF = k + -72
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aG != 0 {
		l = aG
		goto E
	}
	db = *I(p.Add(a, v(u(l0))+20))
	if db != 0 {
		goto F
	}
	aH = Fn9012(m, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = aH
	*I(p.Add(a, v(u(l0))+24)) = aH
F:
	T = Fn9060(m, 1, 24)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	de = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 22, 2))) = h(de)
	*I(p.Add(a, u(aF))) = T
	l = T
E:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aI = base.I32_wrap_i64(bh)
	if aI == 0 {
		goto k
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	y = 0
G:
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(df+y)), 0, 8)))
	if dO != t {
		goto H
	}
	dg = base.I32_div_s(y, i(24))
	dh = *I(p.Add(a, u(l0)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 108, 4)))
	m.T0[di].(func(*base.Module, i, j, j))(m, l0, base.I64_extend_i32_s(dg), bh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if dk&1 == 0 {
		goto l
	}
	aJ = *I(p.Add(a, v(u(l0))+20))
	if aJ != 0 {
		aK = aJ
		goto I
	}
	U = Fn9012(m, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = U
	*I(p.Add(a, v(u(l0))+24)) = U
	aK = U
I:
	dm = Fn17982(m, l, t, aK)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	do = *I(p.Add(a, v(u(l0))+64))
	dp = *I(p.Add(a, v(u(l0))+60))
	n = do + -1
J:
	if n+1 == dp {
		goto l
	}
	*I(p.Add(a, v(u(l0))+64)) = n
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if dq != 47 {
		n = n + -1
		goto J
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-80)), 0, 4))) = 11
	V = Fn17685(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	dt = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 22, 2))))
	if dt&4096 != 0 {
		goto K
	}
	aL = ds
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+-84)), 0, 4))) = aL
	Y = 0
m:
	aR = e + 40
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	Fn9058(m, dC)
	a = m.M
	aS = *I(p.Add(a, v(u(aR))+4))
	if aS == 0 {
		goto M
	}
	Fn9018(m, aS, 1)
	a = m.M
M:
	aT = Y
y:
	m.G0 = e + 64
	return aT
d:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if bL == 0 {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+-76)), 0, 4)))
	if ak == 0 {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+-104)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 20, 4)))
	dD = m.T0[bN].(func(*base.Module, i, i) j)(m, al, ak)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	if aU == 0 {
		goto n
	}
	bP = *I(p.Add(a, v(u(d))+108))
	G = bP
	aV = aU
N:
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if dE == dD {
		goto g
	}
	aW = aV + -1
	if aW == 0 {
		goto n
	}
	G = G + 8
	aV = aW
	goto N
r:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	aa = Z + -1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bk+base.I32_wrap_i64(aa)<<2)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	af = m.T0[bm].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if base.B2i32(aa == 0) == 0 {
		z = aa
		D = af
		goto s
	}
	q = 0
	w = af
	g = 1
	goto i
a:
	return 0
v:
	if w&g != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 92, 4)))
	m.T0[bB].(func(*base.Module, i, i, j))(m, ai, bz, q+1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bD = Fn17674(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = bD
	goto c
u:
	if g != 0 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 92, 4)))
	m.T0[bv].(func(*base.Module, i, i, j))(m, ah, bt, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 17
	bx = Fn17674(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto c
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 144, 4)))
	m.T0[cH].(func(*base.Module, i, i, j))(m, aw, cF+base.I32_wrap_i64(be)<<2, bd)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 24
	cJ = Fn17664(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	f = cJ
	goto c
h:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	if ct == 0 {
		goto f
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(cu+cv<<2)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, au)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 156, 4)))
	m.T0[cB].(func(*base.Module, i))(m, av)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 25
	cD = Fn17666(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	f = cD
	goto c
n:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 124, 4)))
	m.T0[cp].(func(*base.Module, i, i))(m, at, 19)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 19
	cr = Fn17659(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = cr
	goto c
g:
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(c+-64)), 0, 8)))
	if dF == 0 {
		goto f
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	if bQ == 0 {
		goto p
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	if v(A+dG) <= v(A) {
		goto p
	}
	am = c + -68
	K = base.I32_wrap_i64(A) << 2
	aX = A
O:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bR+K)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 8, 4)))
	bU = m.T0[bT].(func(*base.Module, i) i)(m, an)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto P
	}
	aY = aX + 1
	dH = *J(p.Add(a, v(u(d))+136))
	dI = *J(p.Add(a, v(u(d))+128))
	if !(v(dH+dI) <= v(aY)) {
		K = K + 4
		aX = aY
		goto O
	}
p:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if b3 == 0 {
		goto q
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8)))
	if v(r) < v(r+aZ) {
		goto Q
	}
	bd = aZ
	be = r
	goto o
P:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	bW = *I(p.Add(a, u(am)))
	bX = *I(p.Add(a, v(u(d))+128))
	dJ = *J(p.Add(a, v(u(d))+136))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 140, 4)))
	m.T0[bZ].(func(*base.Module, i, i, j))(m, ao, bW+bX<<2, dJ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 23
	b1 = Fn17662(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = b1
	goto c
q:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4)))
	if b9 == 0 {
		goto h
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 8)))
	if v(C) < v(C+a4) {
		goto R
	}
	bb = a4
	bc = C
S:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 148, 4)))
	m.T0[ch].(func(*base.Module, i, i, j))(m, ar, cf+base.I32_wrap_i64(bc)<<2, bb)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 21
T:
	cm = Fn17665(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = cm
	goto c
Q:
	L = base.I32_wrap_i64(r) << 2
	a0 = r
U:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b4+L)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, ap)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto q
	}
	a1 = a0 + 1
	a2 = *J(p.Add(a, v(u(d))+160))
	a3 = *J(p.Add(a, v(u(d))+152))
	if v(a2+a3) <= v(a1) {
		bd = a2
		be = a3
		goto o
	}
	L = L + 4
	a0 = a1
	goto U
V:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+-100)), 0, 4)))
	dL = *J(p.Add(a, v(u(d))+176))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 152, 4)))
	m.T0[ck].(func(*base.Module, i, j, j))(m, as, a5, s-dL)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-80)), 0, 4))) = 22
	goto T
R:
	N = 0
	ac = C
	a5 = 0
W:
	O = base.I32_wrap_i64(ac) << 2
	s = ac
X:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c+-68)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ca+O)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, aq)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto Y
	}
	if N&1 != 0 {
		goto V
	}
	a6 = *J(p.Add(a, v(u(d))+176))
	a7 = s + 1
	dK = *J(p.Add(a, v(u(d))+184))
	if v(a7) < v(dK+a6) {
		N = 1
		ac = a7
		a5 = s - a6
		goto W
	}
	goto h
Z:
	if N&1 != 0 {
		goto h
	}
	bb = a9
	bc = ba
	goto S
Y:
	a8 = s + 1
	a9 = *J(p.Add(a, v(u(d))+184))
	ba = *J(p.Add(a, v(u(d))+176))
	if v(a8) < v(a9+ba) {
		O = O + 4
		s = a8
		goto X
	}
	goto Z
w:
	ax = f
	goto x
e:
	dz = *I(p.Add(a, v(u(l0))+64))
	dA = *I(p.Add(a, v(u(l0))+60))
	o = dz + -1
aa:
	X = 1
	if o+X == dA {
		Y = X
		goto m
	}
	*I(p.Add(a, v(u(l0))+64)) = o
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if dB != 47 {
		o = o + -1
		goto aa
	}
	Y = X
	goto m
b:
	dx = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aP = e + 40
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	Fn9058(m, dy)
	a = m.M
	aQ = *I(p.Add(a, v(u(aP))+4))
	if aQ == 0 {
		goto ab
	}
	Fn9018(m, aQ, 1)
	a = m.M
ab:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
z:
	cU = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	P = e + 12
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if cV == 0 {
		goto ac
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	Fn9058(m, cW)
	a = m.M
ac:
	az = *I(p.Add(a, v(u(P))+4))
	if az == 0 {
		goto ad
	}
	Fn9018(m, az, 1)
	a = m.M
ad:
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto b
k:
	aN = *I(p.Add(a, v(u(l0))+20))
	if aN != 0 {
		aO = aN
		goto ae
	}
	W = Fn9012(m, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = W
	*I(p.Add(a, v(u(l0))+24)) = W
	aO = W
ae:
	dv = Fn17982(m, l, t, aO)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	goto e
H:
	aM = y + 24
	if aI*24 != aM {
		y = aM
		goto G
	}
	goto k
K:
	aL = V
	goto L
}
func Fn25133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, aR, c, aS, d, n, aT, Z, z, aU, aV, aa, ab, aW, aX, aY i
	var aZ, a0, ac, ad, a1, a2, a3, a4, a5, a6, a7, a8, a9, ae, ba, bb i
	var af, bc, bd, e, be, bf, bg, bh, bi, bj, ag, A, ah, bk, ai, aj i
	var C, bl, ak, D, bm, al, bn, bo, bp, bq, br, am, E, bs, o, bt i
	var bu, bv, bw, bx, F, by, an, G, bz, ao, bA, bB, bC, bD, bE, bF i
	var bG, bH, ap, bI, bJ, bK, bL, q, aq, ar, bM, w, x, bN, as, bO i
	var r, H, bP, bQ, bR, at, au, bS, av, aw, bT, K, ax, L, y, ay i
	var N, bU, bV, bW, az, O, l, s, P, Q, R, bX, T, bY, bZ, b0 i
	var g, aA, b1, aB, b2, b3, b4, b5, b6, b7, b8, b9, ca, t, cb, cc i
	var cd, V, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, h, cq i
	var cr, aC, W, cs, aD, ct, cu, aE, cv, cw, cx, aF, X, cy, cz, cA i
	var cB, cC, cD, cE, aG, cF, cG, cH, aH, cI, cJ, cK, cL, cM, cN, cO i
	var cP, cQ, cR, cS, aI, aJ, cT, cU, cV, cW, cX, f, cY, cZ, c0, c1 i
	var c2, aK, c3, c4, c5, c6, c7, c8, c9, da, aL, db, dc, dd, de, df i
	var dg, dh, di, aM, dj, dk, dl, aN i
	var aO, dm, dn, do, dp, dq, aP, dr, ds, dt, du, dv, dw, aQ, dx, dy j
	var dz, dA, dB j
	_, _, _, _ = aZ, cL, cO, cR
	Y = 0
	aR = m.G0
	c = aR - 1344
	m.G0 = c
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 68, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1340, 4))) = Y
	aO = 0
	*J(p.Add(a, v(u(c))+1332)) = aO
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(c))+1328)) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1320)), 0, 4))) = Y
	*J(p.Add(a, v(u(c))+1312)) = aO
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if Z != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1304)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+1296)) = 0
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1288)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+1280)) = 0
f:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	a4 = Fn26501(m, d, l1, n, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		f = 1
		goto b
	}
	a6 = *I(p.Add(a, v(u(l1))+1016))
	a7 = *I(p.Add(a, v(u(l1))+1012))
	*J(p.Add(a, v(u(l1))+1012)) = 4294967297
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 460, 4)))
	if a8 != 0 {
		goto v
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 464, 4)))
	if a9 == 0 {
		goto w
	}
v:
	ae = 1
	ba = Fn26502(m, d, l1, a3&ae)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		f = ae
		goto b
	}
	af = 1
	bc = Fn26503(m, d, l1, 8, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		f = af
		goto b
	}
w:
	e = n
x:
	if e == 0 {
		goto y
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 495, 1))))
	if be != 1 {
		goto j
	}
	bf = i(*B(p.Add(a, v(u(e))+488)))
	if bf != 0 {
		goto z
	}
	bg = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(c))+68)) = 915684
	*I(p.Add(a, v(u(c))+64)) = bg
	Fn52178(m, 1288, 0, c+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	f = 1
b:
	cY = i(*B(p.Add(a, v(u(c))+1280)))
	if cY&1 == 0 {
		goto A
	}
	cZ = *I(p.Add(a, v(u(c))+1284))
	c0 = *I(p.Add(a, v(u(c))+1288))
	c1 = i(*B(p.Add(a, v(u(c))+1282)))
	c2 = i(*B(p.Add(a, v(u(c))+1281)))
	if c2 != 0 {
		goto B
	}
	aK = 2
C:
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aK)), 10214465, 1))))
	Fn20663(m, cZ, c0, c1, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto D
	}
A:
	c6 = i(*B(p.Add(a, v(u(c))+1296)))
	if c6&1 == 0 {
		goto E
	}
	c7 = *I(p.Add(a, v(u(c))+1300))
	c8 = *I(p.Add(a, v(u(c))+1304))
	c9 = i(*B(p.Add(a, v(u(c))+1298)))
	da = i(*B(p.Add(a, v(u(c))+1297)))
	if da != 0 {
		goto F
	}
	aL = 2
G:
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 10214465, 1))))
	Fn20663(m, c7, c8, c9, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto H
	}
E:
	de = i(*B(p.Add(a, v(u(c))+1312)))
	if de&1 == 0 {
		goto I
	}
	df = *I(p.Add(a, v(u(c))+1316))
	dg = *I(p.Add(a, v(u(c))+1320))
	dh = i(*B(p.Add(a, v(u(c))+1314)))
	di = i(*B(p.Add(a, v(u(c))+1313)))
	if di != 0 {
		goto J
	}
	aM = 2
K:
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(aM)), 10214465, 1))))
	Fn20663(m, df, dg, dh, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto L
	}
I:
	m.G0 = c + 1344
	return f
M:
	if cI != 0 {
		f = aH
		goto b
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 598, 1))))
	if cU != 1 {
		goto N
	}
	cV = 1
	*B(p.Add(a, v(u(l0))+24)) = b(cV)
N:
	cW = *I(p.Add(a, v(u(d))+524))
	cX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 24, 1))) = b(cX)
	f = 0
	goto b
O:
	aI = 0
	*I(p.Add(a, v(u(l0))+20)) = aI
	aJ = 1
	if l == aI {
		f = aJ
		goto b
	}
	dB = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = dB
	cT = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = cT
	*I(p.Add(a, v(u(l1))+8)) = R
	*I(p.Add(a, v(u(l1))+20)) = Q
	*I(p.Add(a, v(u(l1))+12)) = P
	f = aJ
	goto b
g:
	cQ = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cR = Fn10058(m, c+1312)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto d
	}
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
d:
	return 0
e:
	cN = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = Fn10058(m, c+1296)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto g
	}
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto g
t:
	aN = l1 + i(k[25])
	z = l1 + 6936
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aU != 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1304)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+1296)) = 0
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1288)), 0, 4))) = ad
	*J(p.Add(a, v(u(c))+1280)) = 0
	if ac == ad {
		goto f
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if a1 == 0 {
		goto f
	}
	Fn20658(m, c+1280, z, 0, 123816, 128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	goto f
P:
	Fn20658(m, c+1312, z, 1, 0, 128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1304)), 0, 4))) = ab
	*J(p.Add(a, v(u(c))+1296)) = 0
	if aa == ab {
		goto u
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aW == 0 {
		goto h
	}
	Fn20658(m, c+1296, z, 1, 276381, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	aY = i(*B(p.Add(a, v(u(c))+1296)))
	if aY&1 == 0 {
		goto h
	}
	dm = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4))))
	aZ = Fn20667(m, c+1296, 1499119, dm)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	goto h
a:
	cK = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = Fn10058(m, c+1280)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto e
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto e
y:
	bB = *I(p.Add(a, v(u(l0))+16))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 97, 1))))
	if bC != 0 {
		goto k
	}
	bD = i(*B(p.Add(a, v(u(l0))+26)))
	if bD != 0 {
		goto i
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	if bE == 0 {
		goto Q
	}
	bF = Fn27439(m, l1, d, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto k
	}
	bH = i(*B(p.Add(a, v(u(l0))+26)))
	if bH != 0 {
		goto i
	}
Q:
	ap = *I(p.Add(a, v(u(d))+236))
	do = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 1112, 8)))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8)))
	bI = *I(p.Add(a, v(u(ap))+228))
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 1440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8))) = do | dp | dq
l:
	b4 = *I(p.Add(a, v(u(d))+456))
	if u(b4) < 2 {
		goto R
	}
	b5 = *I(p.Add(a, v(u(d))+336))
	b6 = Fn23986(m, l1, b5, d+256)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto c
	}
R:
	b8 = *I(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 912, 8))) = 0
	b9 = Fn26504(m, d, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	t = 1
	if b9 != 0 {
		f = t
		goto b
	}
	cb = Fn26513(m, d, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		f = t
		goto b
	}
	cd = *I(p.Add(a, v(u(d))+144))
	if cd == 0 {
		goto S
	}
	V = Fn12388(m, c+80)
	a = m.M
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 100, 4))) = ce
	cf = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, v(u(V))+20)) = cf
	cg = Fn25504(m, d, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		f = t
		goto b
	}
	dv = *J(p.Add(a, v(u(d))+364))
	*J(p.Add(a, v(u(c))+72)) = dv
	ci = *I(p.Add(a, v(u(d))+144))
	dw = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = dw
	cj = Fn26511(m, l1, c+8, V, d+32, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		f = t
		goto b
	}
S:
	*I(p.Add(a, v(u(l1))+1012)) = a7
	*I(p.Add(a, v(u(l1))+1016)) = a6
	cl = *I(p.Add(a, v(u(d))+76))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 8, 4)))
	if cm == 0 {
		goto T
	}
	cn = Fn24005(m, l1, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		f = t
		goto b
	}
T:
	cp = 1
	*B(p.Add(a, v(u(d))+500)) = b(cp)
	h = n
U:
	if h == 0 {
		goto V
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 492, 1))))
	if cq != 1 {
		goto m
	}
	cr = *I(p.Add(a, v(u(h))+144))
	if cr == 0 {
		aD = h
		goto W
	}
	aC = h
X:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 184, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	if cs != 0 {
		aC = W
		goto X
	}
	aD = W
W:
	ct = *I(p.Add(a, v(u(l0))+16))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 4)))
	aE = Fn23930(m, aD, cu, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if aE == 0 {
		goto m
	}
	Fn23932(m, h, 915684, aE)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
j:
	bA = *I(p.Add(a, u(e)))
	e = bA
	goto x
z:
	bi = *I(p.Add(a, v(u(e))+144))
	if bi == 0 {
		al = e
		goto n
	}
	bj = *I(p.Add(a, v(u(e))+432))
	if bj == 2 {
		goto Y
	}
	C = 1
o:
	if u(C) <= 1 {
		goto Z
	}
	dn = *J(p.Add(a, v(u(e))+12))
	*J(p.Add(a, v(u(c))+48)) = dn
	Fn52178(m, 1395, 0, c+48)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
n:
	bn = Fn27498(m, l1, e, al)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto aa
	}
	bp = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(c))+20)) = 915684
	*I(p.Add(a, v(u(c))+16)) = bp
	Fn52178(m, 1288, 0, c+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
Z:
	ak = e
ab:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	if bm != 0 {
		ak = D
		goto ab
	}
	al = D
	goto n
Y:
	ag = *I(p.Add(a, v(u(e))+184))
	if ag == 0 {
		C = 0
		goto o
	}
	A = ag
	ah = 0
ac:
	bk = Fn28174(m, A)
	a = m.M
	ai = bk + ah
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aj != 0 {
		A = aj
		ah = ai
		goto ac
	}
	C = ai
	goto o
aa:
	br = *I(p.Add(a, v(u(e))+144))
	if br == 0 {
		o = e
		goto ad
	}
	am = e
ae:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 184, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4)))
	if bs != 0 {
		am = E
		goto ae
	}
	o = E
ad:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 22, 1))))
	if bv&32 == 0 {
		goto af
	}
	bw = *I(p.Add(a, v(u(o))+16))
	*I(p.Add(a, v(u(c))+32)) = bw
	Fn52178(m, 1031, 0, c+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
af:
	F = o
ag:
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 495, 1))) = b(by)
	an = *I(p.Add(a, v(u(F))+196))
	if an != 0 {
		F = an
		goto ag
	}
	G = o
ah:
	bz = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 492, 1))) = b(bz)
	ao = *I(p.Add(a, v(u(G))+196))
	if ao != 0 {
		G = ao
		goto ah
	}
	goto j
i:
	bK = *I(p.Add(a, v(u(d))+312))
	bL = *I(p.Add(a, v(u(d))+308))
	if bK == bL {
		goto p
	}
	q = d + 304
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if aq == ar {
		goto p
	}
	bM = *I(p.Add(a, u(q)))
	w = aq
	x = bM
ai:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	as = 2
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(x+bN<<(uint(as)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bO+w&255<<(uint(as)%32))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	if H == 0 {
		goto q
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1688, 1))))
	if bP != 0 {
		goto q
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 472, 1))))
	if bQ != 1 {
		goto aj
	}
	bR = 1
	*B(p.Add(a, v(u(H))+1688)) = b(bR)
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	if at == 0 {
		K = x
		goto r
	}
	bS = i(*B(p.Add(a, v(u(r))+472)))
	av = bS
	aw = at
ak:
	Fn26500(m, aw, av&1)
	a = m.M
	bT = *I(p.Add(a, u(q)))
	K = bT
r:
	ax = w + 1
	if ar != ax {
		w = ax
		x = K
		goto ai
	}
p:
	L = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, v(u(l1))+v(k[26])))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if ay == 3 {
		az = 0
		goto al
	}
	N = *I(p.Add(a, v(u(y))+8))
	if L != N {
		goto am
	}
	az = 0
al:
	O = 0
	l = O
	s = L
	P = O
	Q = az
	R = O
an:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	T = *I(p.Add(a, v(u(s))+4))
	if u(bX-T) < 24 {
		goto ao
	}
	*I(p.Add(a, v(u(s))+4)) = T + 24
	g = T
ap:
	if g == 0 {
		goto O
	}
	aP = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = aP
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = aP
	*I(p.Add(a, u(g))) = 10740084
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 540, 4))) = g
	b1 = *I(p.Add(a, v(u(d))+524))
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 28, 4))) = g
	aB = *I(p.Add(a, v(u(d))+236))
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 1112, 8)))
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8)))
	b2 = *I(p.Add(a, v(u(aB))+228))
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(b2)), 1440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8))) = (dr|ds|dt)&-268566657 | 268435584
	*I(p.Add(a, v(u(d))+512)) = c + 1328
	if l == aA {
		goto l
	}
	du = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = du
	b3 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = b3
	*I(p.Add(a, v(u(l1))+8)) = R
	*I(p.Add(a, v(u(l1))+20)) = Q
	*I(p.Add(a, v(u(l1))+12)) = P
	goto l
k:
	bJ = 1
	*B(p.Add(a, v(u(l0))+26)) = b(bJ)
	goto i
aj:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	if au == 0 {
		K = x
		goto r
	}
	av = 0
	aw = au
	goto ak
am:
	*I(p.Add(a, v(u(l1))+12)) = N
	bU = *I(p.Add(a, v(u(l1))+8))
	bV = *I(p.Add(a, v(u(y))+4))
	*I(p.Add(a, v(u(l1))+8)) = bV
	bW = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ay
	l = y
	s = N
	P = L
	Q = bW
	R = bU
	goto an
ao:
	bY = Fn52150(m, s, 24)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		g = bY
		goto ap
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aF = 0
	*B(p.Add(a, v(u(d))+500)) = b(aF)
	X = *I(p.Add(a, v(u(d))+540))
	if X == aF {
		goto aq
	}
	cy = *I(p.Add(a, v(u(l0))+16))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 64, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 20, 4)))
	cC = m.T0[cB].(func(*base.Module, i, i, i, i) i)(m, X, l1, d+32, cz)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto c
	}
aq:
	Fn23257(m, l1, d, c+1312)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aQ = -1
	dx = j(*U(p.Add(a, v(u(d))+456)))
	*J(p.Add(a, v(u(d))+448)) = aQ<<(uint(dx)%64) ^ aQ
	aG = *I(p.Add(a, v(u(d))+512))
	if aG == 0 {
		goto s
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	if cF == 0 {
		goto s
	}
	cG = Fn26520(m, d, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		goto c
	}
s:
	*I(p.Add(a, v(u(d))+512)) = 0
	aH = 1
	cI = Fn26521(m, d, l1, aH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto M
m:
	cx = *I(p.Add(a, u(h)))
	h = cx
	goto U
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aK = 3
	goto C
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aL = 3
	goto G
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aM = 3
	goto K
}
func Fn26175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, c, aL, aM, R, b, q, r, f, bI, S, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, T, aN, B, U, V, W, X, Y, bT, bU, bV i
	var bW, bX, bY, bZ, aO, C, aP, b0, aQ, aR, b1, b2, b3, b4, b5, b6 i
	var aS, aT, aU, D, Z, aa, ab, ac, ad, b7, b8, b9, ca, cb, cc, cd i
	var aV, j, ce, cf, cg, ch, ci, cj, ck, aW, aX, ae, k, af, ag, aY i
	var aZ, ah, s, a0, cl, cm, cn, co, cp, cq, ai, cr, a1, a2, aj, a3 i
	var cs, ct, cu, cv, cw, cx, cy, a4, E, ak, al, am, a5, an, cz, a6 i
	var a7, ao, a8, t, a9, cA, cB, cC, cD, cE, cF, ap, cG, ba, bb, aq i
	var bc, cH, cI, cJ, cK, cL, cM, bd, w, be, ar, as, bf, bg, bh, bi i
	var bj, at, bk, bl, cN, cO, cP, cQ, cR, cS, au, cT, bm, bn, d, av i
	var cU, F, cV, bo, bp, cW, bq, br, cX, cY, cZ, c0, c1, c2, bs, bt i
	var aw, G, ax, ay, az, c3, bu, bv, c4, c5, c6, c7, c8, c9, g, da i
	var bw, db, bx, dc, dd, de, df, dg, x, by, dh, di, dj, dk, dl, dm i
	var dn, do, h, dp, dq, dr, ds, dt, l, du, dv, dw, dx, dy, dz, bz i
	var aA, dA, dB, dC, dD, dE, dF, n, bA, aB, dG, dH, dI, dJ, dK, dL i
	var aC, H, J, dM, dN, bB, y, dO, dP, dQ, dR, dS, dT, bC, K, dU i
	var dV, dW, dX, dY, dZ, aD, aE, d0, o, aF, bD, aG, d1, d2, d3, d4 i
	var d5, d6, z, L, aH, d7, d8, d9, ea, eb, ec, bE, aI, ed, ee, ef i
	var eg, eh, ei, A, N, O, ej, ek, aJ, P, el, em, en, eo, ep, eq i
	var bF, Q, er, es, et, eu, ev, ew, e, ex, bG, ey, bH, ez, eA, eB i
	var eC i
	_, _, _ = cr, cG, cT
	aK = l0
	c = l1
	aL = l2
	aM = l3
j:
	R = c + -4
	b = aK
	q = aL
	r = aM
c:
	f = (c - b) >> 2
	switch f {
	case 0, 1:
		goto b
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	if 23 < f {
		goto o
	}
	T = b + 4
	aN = base.B2i32(b == c) | base.B2i32(T == c)
	if r&1 == 0 {
		goto p
	}
	if aN != 0 {
		goto b
	}
	U = T
	W = b
	Y = 0
	B = U
	V = W
	X = Y
q:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bV = Fn9694(m, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn9694(m, bT)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9471(m, bV, bX)
	a = m.M
	if -1 < bZ {
		goto r
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = X
s:
	aP = b + C
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP+4)), 0, 4))) = b0
	if C != 0 {
		goto t
	}
	aS = b
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aO
r:
	aT = 4
	aU = B + aT
	if aU != c {
		U = aU
		W = B
		Y = X + aT
		B = U
		V = W
		X = Y
		goto q
	}
b:
	return
l:
	Fn26178(m, b, b+4, c+-4)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
n:
	Fn26177(m, b, b+4, b+8, b+12, c+-4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	return
m:
	Fn26176(m, b, b+4, b+8, c+-4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return
k:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = c + -4
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bK = Fn9694(m, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9694(m, bI)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn9471(m, bK, bM)
	a = m.M
	if -1 < bO {
		goto b
	}
	bP = *I(p.Add(a, u(b)))
	bQ = *I(p.Add(a, u(S)))
	*I(p.Add(a, u(b))) = bQ
	*I(p.Add(a, u(S))) = bP
	return
a:
	return
o:
	if q != 0 {
		goto v
	}
	if b == c {
		goto b
	}
	ae = i(u(f+-2) >> 1)
	k = ae
w:
	if ae < k {
		goto f
	}
	af = 2
	ag = b + k<<(uint(af)%32)
	aY = 1
	aZ = k << (uint(aY) % 32)
	ah = aZ | aY
	s = b + ah<<(uint(af)%32)
	a0 = aZ + af
	if f <= a0 {
		aj = s
		a3 = ah
		goto x
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	cm = *I(p.Add(a, u(s)))
	cn = Fn9694(m, cm)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn9694(m, cl)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ai = Fn9471(m, cn, cp)
	a = m.M
	cr = base.B2i32(ai < 0)
	if ai < 0 {
		goto y
	}
	a1 = s
z:
	if ai < 0 {
		goto A
	}
	a2 = ah
B:
	aj = a1
	a3 = a2
x:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cu = Fn9694(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9694(m, cs)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn9471(m, cu, cw)
	a = m.M
	if cy < 0 {
		goto f
	}
	a4 = *I(p.Add(a, u(ag)))
	ak = aj
	am = a3
	an = ag
	E = ak
	al = am
	a5 = an
C:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = cz
	if ae < al {
		goto D
	}
	a6 = 1
	a7 = al << (uint(a6) % 32)
	ao = a7 | a6
	a8 = 2
	t = b + ao<<(uint(a8)%32)
	a9 = a7 + a8
	if f <= a9 {
		aq = t
		bc = ao
		goto E
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	cB = *I(p.Add(a, u(t)))
	cC = Fn9694(m, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9694(m, cA)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ap = Fn9471(m, cC, cE)
	a = m.M
	cG = base.B2i32(ap < 0)
	if ap < 0 {
		goto F
	}
	ba = t
G:
	if ap < 0 {
		goto H
	}
	bb = ao
I:
	aq = ba
	bc = bb
E:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cI = Fn9694(m, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn9694(m, a4)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn9471(m, cI, cK)
	a = m.M
	if -1 < cM {
		ak = aq
		am = bc
		an = E
		E = ak
		al = am
		a5 = an
		goto C
	}
D:
	*I(p.Add(a, u(E))) = a4
f:
	if k != 0 {
		k = k + -1
		goto w
	}
	bd = c
	w = f
J:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ar = b
	as = 0
K:
	bf = 1
	bg = as << (uint(bf) % 32)
	bh = bg | bf
	bi = 2
	bj = ar + as<<(uint(bi)%32)
	at = bj + 4
	bk = bg + bi
	if bk < w {
		goto L
	}
	d = at
	av = bh
M:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = cU
	if av <= i(u(w+-2)>>1) {
		ar = d
		as = av
		goto K
	}
	F = bd + -4
	if d != F {
		goto N
	}
	*I(p.Add(a, u(d))) = be
d:
	if 2 < w {
		bd = F
		w = w + -1
		goto J
	}
	goto b
p:
	if aN != 0 {
		goto b
	}
	Z = T
	ab = b
	ad = b + -4
	D = Z
	aa = ab
	ac = ad
O:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	b9 = Fn9694(m, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn9694(m, b7)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn9471(m, b9, cb)
	a = m.M
	if -1 < cd {
		goto P
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	j = ac
Q:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 4))) = ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	cg = Fn9694(m, aV)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9694(m, cf)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9471(m, cg, ci)
	a = m.M
	if ck < 0 {
		j = j + -4
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4))) = aV
P:
	aW = 4
	aX = D + aW
	if aX != c {
		Z = aX
		ab = D
		ad = ac + aW
		D = Z
		aa = ab
		ac = ad
		goto O
	}
	goto b
R:
	aS = aR + 4
	goto u
t:
	aQ = C + -4
	aR = aQ + b
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	b2 = Fn9694(m, aO)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9694(m, b1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn9471(m, b2, b4)
	a = m.M
	if b6 < 0 {
		C = aQ
		goto s
	}
	goto R
v:
	g = b + f<<1&-4
	if u(f) < 129 {
		goto S
	}
	Fn26178(m, b, g, R)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bw = g + -4
	Fn26178(m, b+4, bw, c+-8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bx = g + 4
	Fn26178(m, b+8, bx, c+-12)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn26178(m, bw, g, bx)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(b))) = df
	*I(p.Add(a, u(g))) = de
T:
	x = q + -1
	by = r & 1
	if by != 0 {
		goto g
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	dj = Fn9694(m, di)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn9694(m, dh)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn9471(m, dj, dl)
	a = m.M
	if dn < 0 {
		goto g
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	h = *I(p.Add(a, u(b)))
	dp = Fn9694(m, h)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn9694(m, do)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn9471(m, dp, dr)
	a = m.M
	if dt < 0 {
		goto U
	}
	l = b + 4
V:
	if u(c) <= u(l) {
		n = l
		goto h
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	dv = Fn9694(m, h)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn9694(m, du)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = Fn9471(m, dv, dx)
	a = m.M
	if -1 < dz {
		l = l + 4
		goto V
	}
	n = l
h:
	if u(c) <= u(n) {
		aC = c
		goto W
	}
	bA = c
X:
	aB = bA + -4
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	dH = Fn9694(m, h)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn9694(m, dG)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn9471(m, dH, dJ)
	a = m.M
	if dL < 0 {
		bA = aB
		goto X
	}
	aC = aB
W:
	if u(aC) <= u(n) {
		aD = n
		goto Y
	}
	H = n
	J = aC
Z:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(H))) = dN
	*I(p.Add(a, u(J))) = dM
	bB = H
aa:
	y = bB + 4
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	dP = Fn9694(m, h)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn9694(m, dO)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn9471(m, dP, dR)
	a = m.M
	if -1 < dT {
		bB = y
		goto aa
	}
	bC = J
ab:
	K = bC + -4
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	dV = Fn9694(m, h)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn9694(m, dU)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = Fn9471(m, dV, dX)
	a = m.M
	if dZ < 0 {
		bC = K
		goto ab
	}
	if u(y) < u(K) {
		H = y
		J = K
		goto Z
	}
	aD = y
Y:
	aE = aD + -4
	if b == aE {
		goto ac
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	*I(p.Add(a, u(b))) = d0
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = h
	b = aD
	q = x
	r = 0
	goto c
y:
	a1 = s + 4
	goto z
A:
	a2 = a0
	goto B
F:
	ba = t + 4
	goto G
H:
	bb = a9
	goto I
L:
	bl = bj + 8
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cP = Fn9694(m, cO)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn9694(m, cN)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	au = Fn9471(m, cP, cR)
	a = m.M
	cT = base.B2i32(au < 0)
	if au < 0 {
		goto ad
	}
	bm = bh
ae:
	if au < 0 {
		goto af
	}
	bn = at
ag:
	d = bn
	av = bm
	goto M
ad:
	bm = bk
	goto ae
af:
	bn = bl
	goto ag
N:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(d))) = cV
	*I(p.Add(a, u(F))) = be
	bo = 2
	bp = (d - b + 4) >> (uint(bo) % 32)
	if bp < bo {
		goto d
	}
	cW = *I(p.Add(a, u(d)))
	bq = i(u(bp+-2) >> 1)
	br = b + bq<<2
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	cY = Fn9694(m, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn9694(m, cW)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn9471(m, cY, c0)
	a = m.M
	if -1 < c2 {
		goto d
	}
	bs = *I(p.Add(a, u(d)))
	aw = d
	ax = br
	az = bq
	bt = aw
	G = ax
	ay = az
ah:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = c3
	if ay == 0 {
		goto ai
	}
	bu = i(u(ay+-1) >> 1)
	bv = b + bu<<2
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	c5 = Fn9694(m, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn9694(m, bs)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn9471(m, c5, c7)
	a = m.M
	if c9 < 0 {
		aw = G
		ax = bv
		az = bu
		bt = aw
		G = ax
		ay = az
		goto ah
	}
ai:
	*I(p.Add(a, u(G))) = bs
	goto d
S:
	Fn26178(m, g, b, R)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto T
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aF = 0
aj:
	bD = 4
	aG = aF + bD
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+aF+bD)), 0, 4)))
	d2 = Fn9694(m, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = Fn9694(m, o)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9471(m, d2, d4)
	a = m.M
	if d6 < 0 {
		aF = aG
		goto aj
	}
	z = b + aG
	if aG != 4 {
		goto ak
	}
	L = c
al:
	if u(L) <= u(z) {
		A = L
		goto i
	}
	aH = L + -4
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	d8 = Fn9694(m, d7)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn9694(m, o)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn9471(m, d8, ea)
	a = m.M
	if 0 <= ec {
		L = aH
		goto al
	}
	A = aH
i:
	if u(z) < u(A) {
		goto am
	}
	e = z + -4
an:
	if b == e {
		goto ao
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(b))) = ex
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	if u(z) < u(A) {
		goto e
	}
	bG = Fn26179(m, b, e)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bH = e + 4
	ez = Fn26179(m, bH, c)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto ap
	}
	if bG == 0 {
		aK = b
		c = e
		aL = x
		aM = r
		goto j
	}
	goto b
U:
	bz = b
aq:
	aA = bz + 4
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	dB = Fn9694(m, h)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn9694(m, dA)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn9471(m, dB, dD)
	a = m.M
	if 0 <= dF {
		bz = aA
		goto aq
	}
	n = aA
	goto h
ak:
	bE = c
ar:
	aI = bE + -4
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	ee = Fn9694(m, ed)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9694(m, o)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn9471(m, ee, eg)
	a = m.M
	if -1 < ei {
		bE = aI
		goto ar
	}
	A = aI
	goto i
am:
	N = A
	O = z
as:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(O))) = ek
	*I(p.Add(a, u(N))) = ej
	aJ = O
at:
	P = aJ + 4
	el = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	em = Fn9694(m, el)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9694(m, o)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = Fn9471(m, em, eo)
	a = m.M
	if eq < 0 {
		aJ = P
		goto at
	}
	bF = N
au:
	Q = bF + -4
	er = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	es = Fn9694(m, er)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn9694(m, o)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn9471(m, es, eu)
	a = m.M
	if -1 < ew {
		bF = Q
		goto au
	}
	if u(P) < u(Q) {
		N = Q
		O = P
		goto as
	}
	e = aJ + 0
	goto an
e:
	Fn26175(m, b, e, x, by)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b = e + 4
	q = x
	r = 0
	goto c
ap:
	if bG != 0 {
		b = bH
		q = x
		goto c
	}
	goto e
	goto e
}
func Fn40990(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, k i
	var ak, al, am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax, ay i
	var az, n, aA, aB, aC, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1 i
	var a2, a3, a4, a5, a6, a7, r, a8, a9, ba, bb, bc, bd, be, bf, s i
	var bg, bh, bi, bj, t, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, L, bw, N, g, bx, O, by, e, bz, w, f, x, bA, P, Q i
	var R, y, bB, bC, bD, bE, bF, bG, bH, bI, z, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, A, bR, bS, bT, bU, bV, bW, bX, bY, B, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, b8, C, b9, ca, cb, cc, cd, ce, cf, cg i
	var E, ch, ci, cj, ck, cl, cm, cn, co, cp, F, cq, cr, cs, ct, G i
	var cu, cv, cw, cx, H, cy, cz, cA, cB, cC, cD, S, cE, T, h, cF i
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV i
	var cW, cX, cY, cZ i
	var c0, c1, c2, c3, c4, c5, c6, K, c7, U, V, c8, c9, da, db, dc d
	var c d
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds j
	var dt, du, dv j
	_, _, _, _ = aV, aY, cS, cU
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	switch Z {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	H = Fn9036(m, 20)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn29284(m, H, l1, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto g
	}
	Fn9040(m, H, 10755152, 16196)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9040(m, k, 10755152, 16196)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9040(m, l, 10755152, 16196)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9040(m, n, 10755152, 16196)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9040(m, o, 10755152, 16196)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 48
	return c
l:
	cS = Fn35000(m, b)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn35000(m, b+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	c = c2
	goto c
m:
	Fn9040(m, q, 10755152, 16196)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9040(m, r, 10755152, 16196)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9040(m, s, 10755152, 16196)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9040(m, t, 10755152, 16196)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn9040(m, y, 10755152, 16196)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9040(m, z, 10755152, 16196)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9040(m, A, 10755152, 16196)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn9040(m, B, 10755152, 16196)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9040(m, C, 10755152, 16196)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9040(m, E, 10755152, 16196)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9040(m, F, 10755152, 16196)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn9040(m, G, 10755152, 16196)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn40998(m, b+24, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn40998(m, b, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	S = 8
	cE = m.G0
	T = 16
	h = cE - T
	m.G0 = h
	db = *D(p.Add(a, base.MemoryEA(m, v(u(l0+S)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = db
	dc = Fn41005(m, b+24, b, h+S)
	a = m.M
	m.G0 = h + T
	c = dc
	goto c
z:
	G = Fn9036(m, 20)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn29284(m, G, l1, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto A
	}
	goto x
B:
	F = Fn9036(m, 20)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn29284(m, F, l1, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto C
	}
	goto w
b:
	Fn40997(m, l1, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = *I(p.Add(a, u(l1)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 12, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	switch bq + -1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	default:
		goto z
	}
e:
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	switch ad + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	default:
	}
	t = Fn9036(m, 20)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn29284(m, t, l1, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto R
	}
	goto p
a:
	return d(0)
P:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	s = Fn9036(m, 20)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn29284(m, s, l1, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto S
	}
	goto o
O:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	switch a6 + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	r = Fn9036(m, 20)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn29284(m, r, l1, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto T
	}
	goto n
N:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	switch aO + -1 {
	case 0:
		goto U
	case 1, 2, 4, 5, 6:
		goto b
	case 3:
		goto V
	default:
	}
	q = Fn9036(m, 20)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn29284(m, q, l1, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto W
	}
	goto m
Q:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	o = Fn9036(m, 20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn29284(m, o, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto X
	}
	goto k
M:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	switch ay + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	n = Fn9036(m, 20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn29284(m, n, l1, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto Y
	}
	goto j
L:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch aq + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	l = Fn9036(m, 20)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn29284(m, l, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto Z
	}
	goto i
K:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	switch ah + -1 {
	case 0:
		goto y
	case 1, 2, 4, 5, 6:
		goto b
	case 3:
		goto aa
	default:
	}
	k = Fn9036(m, 20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn29284(m, k, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto ab
	}
	goto h
aa:
	c0 = Fn40991(m, l0, l2, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = c0
	goto c
ab:
	am = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
Z:
	au = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
Y:
	aC = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
X:
	aK = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, o)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
V:
	Fn40992(m, b+24, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn40992(m, b, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	c2 = Fn40993(m, l0, b+24, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto ac
	}
	goto l
U:
	c1 = Fn40991(m, l0, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = c1
	goto c
d:
	aX = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = Fn35000(m, b+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
ac:
	aU = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn35000(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto d
W:
	a2 = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, q)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
T:
	ba = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto a
S:
	bi = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto a
R:
	bm = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, t)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto a
I:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 12, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, l2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	switch cn + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
		goto B
	}
H:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	switch cf + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	E = Fn9036(m, 20)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn29284(m, E, l1, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto ad
	}
	goto v
G:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 12, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	switch b5 + -1 {
	case 0:
		goto ae
	case 1, 2, 4, 5, 6:
		goto b
	case 3:
		goto af
	default:
	}
	C = Fn9036(m, 20)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn29284(m, C, l1, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto ag
	}
	goto u
J:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 12, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	switch bX + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	B = Fn9036(m, 20)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn29284(m, B, l1, l2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto ah
	}
	goto t
F:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	switch bP + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	A = Fn9036(m, 20)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn29284(m, A, l1, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto ai
	}
	goto s
E:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 12, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	switch bH + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	z = Fn9036(m, 20)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn29284(m, z, l1, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto aj
	}
	goto r
D:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	switch bu + -1 {
	case 0:
		goto ak
	case 1, 2, 4, 5, 6:
		goto b
	case 3:
		goto al
	default:
	}
	y = Fn9036(m, 20)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn29284(m, y, l1, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto am
	}
	goto q
al:
	Fn40345(m, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c5
	O = 24
	by = m.G0
	e = by - 16
	m.G0 = e
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	w = *I(p.Add(a, v(u(l2))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	c6 = Fn41006(m, l1, w)
	a = m.M
	f = w + O
	x = w
	K = c6
an:
	if f != bz {
		goto ao
	}
	R = x
ap:
	c8 = Fn41005(m, l1, R, b+O)
	a = m.M
	m.G0 = e + 16
	c = c8
	goto c
ak:
	L = 8
	bw = m.G0
	N = 16
	g = bw - N
	m.G0 = g
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = c3
	c4 = Fn41005(m, l1, l2, g+L)
	a = m.M
	m.G0 = g + N
	c = c4
	goto c
ao:
	c7 = Fn41006(m, l1, f)
	a = m.M
	*D(p.Add(a, u(e))) = c7
	bA = Fn29370(m, e, e+8)
	a = m.M
	if bA != 0 {
		R = f
		goto ap
	}
	U = *D(p.Add(a, u(e)))
	P = base.F64_lt(U, K)
	if P != 0 {
		goto aq
	}
	Q = x
ar:
	if P != 0 {
		goto as
	}
	V = K
at:
	f = f + 24
	x = Q
	K = V
	goto an
aq:
	Q = f
	goto ar
as:
	V = U
	goto at
am:
	bD = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, y)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto a
aj:
	bL = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
ai:
	bT = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, A)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto a
ah:
	b1 = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, B)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto a
af:
	da = Fn40993(m, l0, l1, l2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	c = da
	goto c
ae:
	c9 = Fn40996(m, l1, l2, l0+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c = c9
	goto c
ag:
	cb = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, C)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
ad:
	cj = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, E)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
C:
	cs = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, F)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto a
A:
	cw = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, G)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
g:
	cA = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, H)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn41134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, ai, a, A, aj, ak, B, C, al, am, E, F, an, ao, g, ap i
	var aq, ar, G, H, as, at, au, K, L, av, aw, ax, ay, az, aA, N i
	var O, aB, aC, aD, P, Q, aE, R, c, S, aF, aG, h, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var T, k, a0, U, l, a1, V, n, a2, W, o, a3, X, q, a4, Y i
	var r, a5, Z, s, a6, aa, t, a7, ab, w, a8, ac, x, a9, ad, y i
	var ba, ae, z i
	var f, af, ag, bb, bc, bd j
	var be, bf, ah d
	e = 0
	f = 0
	ai = m.G0
	a = ai - 176
	m.G0 = a
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = af
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ag
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = af
	A = l0 + 16
	bb = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bb
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	be = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bf = *D(p.Add(b, u(A)))
	ah = base.F64_mul(base.F64_add(be, bf), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ah
	bc = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bc
	*D(p.Add(b, v(u(a))+112)) = ah
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn41317(m, a+144, a+112, l1, a+100, a+88, a+76)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn41318(m, a+144, a+112, l2, a+64, a+52, a+40)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto e
	}
	if u(C-B) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	al = *I(p.Add(b, v(u(a))+44))
	am = *I(p.Add(b, v(u(a))+40))
	if u(al-am) < 61 {
		goto b
	}
	E = a + 8
	Fn29288(m, E)
	b = m.M
	Fn41325(m, E, a+76)
	b = m.M
	F = a + 40
	an = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ao = *I(p.Add(b, u(F)))
	g = ao
h:
	if g != an {
		goto i
	}
	Fn41321(m, a+8, a+76, a+40, l3, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	G = a + 64
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn32323(m, a+52, a+76, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn41325(m, L, a+76)
	b = m.M
	Fn41321(m, a+8, a+76, a+64, l3, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41321(m, a+8, a+76, a+52, l3, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto f
	}
	N = a + 100
	O = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(N)), 4, 4)))
	aC = *I(p.Add(b, u(N)))
	if u((aB-aC)>>2) < u(O) {
		P = 0
		goto m
	}
	aD = Fn32320(m, a+88, a+40, O, l3)
	b = m.M
	P = aD
m:
	if P == 0 {
		goto n
	}
	Q = 8
	aE = m.G0
	R = 32
	c = aE - R
	m.G0 = c
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(c))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 4))) = a + Q
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(b, v(u(c))+20)) = c + Q
	Fn29462(m, c+16)
	b = m.M
	m.G0 = c + R
	S = a + 40
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(S)), 4, 4)))
	aG = *I(p.Add(b, u(S)))
	h = aG
o:
	if h != aF {
		goto p
	}
	Fn41321(m, a+8, a+100, a+40, l3, l4)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn41321(m, a+8, a+88, a+40, l3, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto c
	}
	Fn41321(m, a+144, a+100, a+64, l3, l4)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
q:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u(aS-aT) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u(aU-aV) < 61 {
		goto d
	}
	Fn41321(m, a+112, a+88, a+52, l3, l4)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	a5 = m.G0
	Z = 16
	s = a5 - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 40
	Fn32309(m, s+12)
	b = m.M
	m.G0 = s + Z
	a6 = m.G0
	aa = 16
	t = a6 - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 52
	Fn32309(m, t+12)
	b = m.M
	m.G0 = t + aa
	a7 = m.G0
	ab = 16
	w = a7 - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 64
	Fn32309(m, w+12)
	b = m.M
	m.G0 = w + ab
	a8 = m.G0
	ac = 16
	x = a8 - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 76
	Fn32159(m, x+12)
	b = m.M
	m.G0 = x + ac
	a9 = m.G0
	ad = 16
	y = a9 - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 88
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ad
	ba = m.G0
	ae = 16
	z = ba - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 100
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + ae
	m.G0 = a + 176
	return
a:
	aY = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aZ = m.G0
	T = 16
	k = aZ - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 40
	Fn32309(m, k+12)
	b = m.M
	m.G0 = k + T
	a0 = m.G0
	U = 16
	l = a0 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 52
	Fn32309(m, l+12)
	b = m.M
	m.G0 = l + U
	a1 = m.G0
	V = 16
	n = a1 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 64
	Fn32309(m, n+12)
	b = m.M
	m.G0 = n + V
	a2 = m.G0
	W = 16
	o = a2 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 76
	Fn32159(m, o+12)
	b = m.M
	m.G0 = o + W
	a3 = m.G0
	X = 16
	q = a3 - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 88
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + X
	a4 = m.G0
	Y = 16
	r = a4 - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 100
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + Y
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	return
b:
	Fn41322(m, a+76, a+40, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
i:
	ap = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn29477(m, a+8, ap)
	b = m.M
	g = g + 4
	goto h
l:
	Fn41322(m, a+76, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41322(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
n:
	Fn41322(m, a+100, a+40, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn41322(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
p:
	aH = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn29477(m, a+8, aH)
	b = m.M
	h = h + 4
	goto o
c:
	Fn41322(m, a+100, a+64, l4)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto q
d:
	Fn41322(m, a+88, a+52, l4)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var f, ak, a, B, C, al, am, c, E, F, an, ao, G, H, ap, aq i
	var h, ar, as, at, K, L, au, av, aw, N, O, ax, ay, az, aA, aB i
	var aC, P, Q, aD, aE, aF, R, S, aG, T, e, U, aH, aI, k, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, V, l, a2, W, n, a3, X, o, a4, Y, q, a5, Z, r i
	var a6, aa, s, a7, ab, t, a8, ac, w, a9, ad, x, ba, ae, y, bb i
	var af, z, bc, ag, A i
	var g, bd, ah, be, ai, bf j
	var bg, bh, aj d
	f = 0
	g = 0
	ak = m.G0
	a = ak - 176
	m.G0 = a
	B = l0 + 8
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bd
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ah
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ah
	C = l0 + 24
	be = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = be
	bg = *D(p.Add(b, u(B)))
	bh = *D(p.Add(b, u(C)))
	aj = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aj
	ai = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ai
	*J(p.Add(b, v(u(a))+112)) = ai
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = aj
	*I(p.Add(b, v(u(a))+108)) = f
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = f
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = f
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = f
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = f
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = f
	*J(p.Add(b, v(u(a))+40)) = g
	Fn41317(m, a+144, a+112, l1, a+100, a+88, a+76)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn41318(m, a+144, a+112, l2, a+64, a+52, a+40)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto e
	}
	if u(F-E) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	an = *I(p.Add(b, v(u(a))+44))
	ao = *I(p.Add(b, v(u(a))+40))
	if u(an-ao) < 61 {
		goto b
	}
	G = a + 8
	Fn29288(m, G)
	b = m.M
	Fn41325(m, G, a+76)
	b = m.M
	H = a + 40
	ap = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	aq = *I(p.Add(b, u(H)))
	h = aq
h:
	if h != ap {
		goto i
	}
	Fn41324(m, a+8, a+76, a+40, c, l4)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	K = a + 64
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn32323(m, a+52, a+76, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn41325(m, O, a+76)
	b = m.M
	Fn41324(m, a+8, a+76, a+64, c, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41324(m, a+8, a+76, a+52, c, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto f
	}
	P = a + 100
	Q = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(Q) {
		R = 0
		goto m
	}
	aF = Fn32320(m, a+88, a+40, Q, c)
	b = m.M
	R = aF
m:
	if R == 0 {
		goto n
	}
	S = 8
	aG = m.G0
	T = 32
	e = aG - T
	m.G0 = e
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(e))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 4))) = a + S
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(b, v(u(e))+20)) = e + S
	Fn29462(m, e+16)
	b = m.M
	m.G0 = e + T
	U = a + 40
	aH = *I(p.Add(b, base.MemoryEA(m, v(u(U)), 4, 4)))
	aI = *I(p.Add(b, u(U)))
	k = aI
o:
	if k != aH {
		goto p
	}
	Fn41324(m, a+8, a+100, a+40, c, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn41324(m, a+8, a+88, a+40, c, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto c
	}
	Fn41324(m, a+144, a+100, a+64, c, l4)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
q:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto d
	}
	Fn41324(m, a+112, a+88, a+52, c, l4)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	a7 = m.G0
	ab = 16
	t = a7 - ab
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 40
	Fn32309(m, t+12)
	b = m.M
	m.G0 = t + ab
	a8 = m.G0
	ac = 16
	w = a8 - ac
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 52
	Fn32309(m, w+12)
	b = m.M
	m.G0 = w + ac
	a9 = m.G0
	ad = 16
	x = a9 - ad
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 64
	Fn32309(m, x+12)
	b = m.M
	m.G0 = x + ad
	ba = m.G0
	ae = 16
	y = ba - ae
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 76
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ae
	bb = m.G0
	af = 16
	z = bb - af
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 88
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + af
	bc = m.G0
	ag = 16
	A = bc - ag
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 100
	Fn32159(m, A+12)
	b = m.M
	m.G0 = A + ag
	m.G0 = a + 176
	return
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	V = 16
	l = a1 - V
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 40
	Fn32309(m, l+12)
	b = m.M
	m.G0 = l + V
	a2 = m.G0
	W = 16
	n = a2 - W
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 52
	Fn32309(m, n+12)
	b = m.M
	m.G0 = n + W
	a3 = m.G0
	X = 16
	o = a3 - X
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 64
	Fn32309(m, o+12)
	b = m.M
	m.G0 = o + X
	a4 = m.G0
	Y = 16
	q = a4 - Y
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 76
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + Y
	a5 = m.G0
	Z = 16
	r = a5 - Z
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 88
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + Z
	a6 = m.G0
	aa = 16
	s = a6 - aa
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 100
	Fn32159(m, s+12)
	b = m.M
	m.G0 = s + aa
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return
b:
	Fn41322(m, a+76, a+40, l4)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
i:
	ar = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn29477(m, a+8, ar)
	b = m.M
	h = h + 4
	goto h
l:
	Fn41322(m, a+76, a+64, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41322(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
n:
	Fn41322(m, a+100, a+40, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn41322(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
p:
	aJ = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn29477(m, a+8, aJ)
	b = m.M
	k = k + 4
	goto o
c:
	Fn41322(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto q
d:
	Fn41322(m, a+88, a+52, l4)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn41134(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn43374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, b, aB, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, N i
	var aN, aO, aP, aQ, O, aR, aS, aT, aU, P, aV, aW, aX, aY, h, Q i
	var aZ, a0, a1, a2, R, a3, a4, a5, a6, S, a7, a8, a9, ba, k, T i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, U, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, c, l, V, bN, bO, bP, n, W, bQ i
	var bR, bS, o, X, bT, bU, bV, q, Y, bW, bX, bY, r, Z, bZ, b0 i
	var b1, s, aa, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, t, ch, ci, ab, cj, ck, ac, cl, w, ad, cm, cn, co, cp i
	var ae, cq, cr, cs, ct, af, ag, ah, cu, cv, x, cw, ai, aj, ak, cx i
	var cy, al, cz, cA, cB, cC, cD, cE, cF, am, cG, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, y, an, cT, cU, cV, z, ao, cW, cX i
	var cY, A, ap, cZ, c0, c1, c2, c3, c4, c5, aq, c6, c7, c8, B, ar i
	var c9, da, db, C, as, dc, dd, de, E, at, df, dg, dh, F, au, di i
	var dj, dk, G, av, dl, dm, dn, H, aw, do, dp, dq, f, J, ax, dr i
	var ds, dt, K, ay, du, dv, dw, L, az, dx, dy, dz, g i
	var dA, dB, dC, dD, dE, dF d
	var dG, dH j
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 7 {
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 7 {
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
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dA, dB, b+28, b+24, b+20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	Fn30428(m, l2, b+16, b+12, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	dC = *D(p.Add(a, v(u(l0))+8))
	dD = *D(p.Add(a, v(u(l0))+16))
	Fn30431(m, dC, dD, b+16, b+12, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(b))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto k
	}
	h = 2
i:
	Q = *I(p.Add(a, v(u(b))+8))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto l
	}
	k = 2
j:
	if h == k {
		goto m
	}
	T = Fn9036(m, 4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 10888952
	Fn9040(m, T, 10888808, 3542)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	return g
f:
	J = *I(p.Add(a, v(u(b))+20))
	ax = 0
	*I(p.Add(a, v(u(b))+20)) = ax
	if J == ax {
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
	K = *I(p.Add(a, v(u(b))+24))
	ay = 0
	*I(p.Add(a, v(u(b))+24)) = ay
	if K == ay {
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
	L = *I(p.Add(a, v(u(b))+28))
	az = 0
	*I(p.Add(a, v(u(b))+28)) = az
	if L == az {
		g = f
		goto d
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, L)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = f
	goto d
b:
	c8 = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ar = 0
	*I(p.Add(a, v(u(b))+8)) = ar
	if B == ar {
		goto q
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	m.T0[da].(func(*base.Module, i))(m, B)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	as = 0
	*I(p.Add(a, v(u(b))+12)) = as
	if C == as {
		goto r
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 4, 4)))
	m.T0[dd].(func(*base.Module, i))(m, C)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	at = 0
	*I(p.Add(a, v(u(b))+16)) = at
	if E == at {
		goto s
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	m.T0[dg].(func(*base.Module, i))(m, E)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
s:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	au = 0
	*I(p.Add(a, v(u(b))+20)) = au
	if F == au {
		goto t
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	m.T0[dj].(func(*base.Module, i))(m, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
t:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	av = 0
	*I(p.Add(a, v(u(b))+24)) = av
	if G == av {
		goto u
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	m.T0[dm].(func(*base.Module, i))(m, G)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
u:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	aw = 0
	*I(p.Add(a, v(u(b))+28)) = aw
	if H == aw {
		goto v
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	m.T0[dp].(func(*base.Module, i))(m, H)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
v:
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
a:
	return 0
w:
	aq = Fn9036(m, 4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = 10888952
	Fn9040(m, aq, 10888808, 3542)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	goto g
h:
	b5 = *I(p.Add(a, u(l1)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 12, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 7 {
		goto x
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i, i) i)(m, l0, l2, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	g = cb
	goto d
k:
	O = *I(p.Add(a, v(u(b))+24))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, O)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		h = 1
		goto i
	}
	P = *I(p.Add(a, v(u(b))+28))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	h = 0 - aX
	goto i
l:
	R = *I(p.Add(a, v(u(b))+12))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 40, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, R)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		k = 1
		goto j
	}
	S = *I(p.Add(a, v(u(b))+16))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, S)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	k = 0 - a9
	goto j
m:
	switch h {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto w
	}
n:
	goto a
e:
	l = *I(p.Add(a, v(u(b))+8))
	V = 0
	*I(p.Add(a, v(u(b))+8)) = V
	if l == V {
		goto B
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	m.T0[bO].(func(*base.Module, i))(m, l)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
B:
	n = *I(p.Add(a, v(u(b))+12))
	W = 0
	*I(p.Add(a, v(u(b))+12)) = W
	if n == W {
		goto C
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4)))
	m.T0[bR].(func(*base.Module, i))(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
C:
	o = *I(p.Add(a, v(u(b))+16))
	X = 0
	*I(p.Add(a, v(u(b))+16)) = X
	if o == X {
		goto D
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	m.T0[bU].(func(*base.Module, i))(m, o)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
D:
	q = *I(p.Add(a, v(u(b))+20))
	Y = 0
	*I(p.Add(a, v(u(b))+20)) = Y
	if q == Y {
		goto E
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	m.T0[bX].(func(*base.Module, i))(m, q)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
E:
	r = *I(p.Add(a, v(u(b))+24))
	Z = 0
	*I(p.Add(a, v(u(b))+24)) = Z
	if r == Z {
		goto F
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, r)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
F:
	s = *I(p.Add(a, v(u(b))+28))
	aa = 0
	*I(p.Add(a, v(u(b))+28)) = aa
	if s == aa {
		g = c
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	m.T0[b3].(func(*base.Module, i))(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = c
	goto d
y:
	bH = *I(p.Add(a, v(u(b))+28))
	bI = *I(p.Add(a, v(u(b))+16))
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bL = m.T0[bK].(func(*base.Module, i, i, i) i)(m, l0, bH, bI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	c = bL
	goto e
A:
	bp = *I(p.Add(a, v(u(b))+28))
	bq = *I(p.Add(a, v(u(b))+16))
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i) i)(m, l0, bp, bq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	U = 1
	if bt != 0 {
		c = U
		goto e
	}
	bv = *I(p.Add(a, v(u(b))+24))
	bw = *I(p.Add(a, v(u(b))+12))
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = m.T0[by].(func(*base.Module, i, i, i) i)(m, l0, bv, bw)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 0 {
		c = U
		goto e
	}
	bB = *I(p.Add(a, v(u(b))+20))
	bC = *I(p.Add(a, v(u(b))+8))
	bD = *I(p.Add(a, u(l0)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, l0, bB, bC)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	c = bF
	goto e
z:
	bd = *I(p.Add(a, v(u(b))+28))
	be = *I(p.Add(a, v(u(b))+16))
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i) i)(m, l0, bd, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		c = 1
		goto e
	}
	bj = *I(p.Add(a, v(u(b))+24))
	bk = *I(p.Add(a, v(u(b))+12))
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i) i)(m, l0, bj, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	c = bn
	goto e
x:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 7 {
		goto G
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = t
	*I(p.Add(a, v(u(b))+24)) = t
	*I(p.Add(a, v(u(b))+20)) = t
	Fn30428(m, l2, b+28, b+24, b+20)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dE, dF, b+28, b+24, b+20)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(b))+20))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 40, 4)))
	ac = m.T0[ck].(func(*base.Module, i) i)(m, ab)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	w = 0
	if ac == w {
		af = w
		goto H
	}
	ad = *I(p.Add(a, v(u(b))+24))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 40, 4)))
	co = m.T0[cn].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	if co == 0 {
		ag = w
		ah = 1
		goto I
	}
	ae = *I(p.Add(a, v(u(b))+28))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 40, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, ae)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	af = cs ^ 1
H:
	ag = af
	ah = 0
I:
	cu = *I(p.Add(a, u(l1)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 12, 4)))
	x = m.T0[cv].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	if 6 < u(x) {
		f = 0
		goto f
	}
	ai = i(1) << (uint(x) % 32)
	if ai&18 != 0 {
		goto J
	}
	if ai&36 != 0 {
		goto K
	}
	aj = 0
	if i(1)<<(uint(x)%32)&72 == aj {
		f = aj
		goto f
	}
	if ac == 0 {
		goto L
	}
	ak = Fn9036(m, 4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 10888952
	Fn9040(m, ak, 10888808, 3542)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	goto g
G:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	c4 = m.T0[c3].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	g = c4
	goto d
c:
	cS = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	an = 0
	*I(p.Add(a, v(u(b))+20)) = an
	if y == an {
		goto M
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 4, 4)))
	m.T0[cU].(func(*base.Module, i))(m, y)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
M:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ao = 0
	*I(p.Add(a, v(u(b))+24)) = ao
	if z == ao {
		goto N
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 4)))
	m.T0[cX].(func(*base.Module, i))(m, z)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
N:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ap = 0
	*I(p.Add(a, v(u(b))+28)) = ap
	if A == ap {
		goto O
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 4, 4)))
	m.T0[c0].(func(*base.Module, i))(m, A)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
O:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
L:
	cN = *I(p.Add(a, v(u(b))+20))
	cO = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i) i)(m, l0, l1, cN)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	f = cQ
	goto f
K:
	if ah != 0 {
		goto P
	}
	am = Fn9036(m, 4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 10888952
	Fn9040(m, am, 10888808, 3542)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	goto g
J:
	if ag != 0 {
		goto Q
	}
	al = Fn9036(m, 4)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 10888952
	Fn9040(m, al, 10888808, 3542)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	goto g
Q:
	cB = *I(p.Add(a, v(u(b))+28))
	cC = *I(p.Add(a, u(l0)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	cE = m.T0[cD].(func(*base.Module, i, i, i) i)(m, l0, l1, cB)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	f = cE
	goto f
P:
	cI = *I(p.Add(a, v(u(b))+24))
	cJ = *I(p.Add(a, u(l0)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cL = m.T0[cK].(func(*base.Module, i, i, i) i)(m, l0, l1, cI)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	f = cL
	goto f
	goto a
}
func Fn43451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, b, aB, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, N i
	var aN, aO, aP, aQ, O, aR, aS, aT, aU, P, aV, aW, aX, aY, h, Q i
	var aZ, a0, a1, a2, R, a3, a4, a5, a6, S, a7, a8, a9, ba, k, T i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, U, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, c, l, V, bN, bO, bP, n, W, bQ i
	var bR, bS, o, X, bT, bU, bV, q, Y, bW, bX, bY, r, Z, bZ, b0 i
	var b1, s, aa, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, t, ch, ci, ab, cj, ck, ac, cl, w, ad, cm, cn, co, cp i
	var ae, cq, cr, cs, ct, af, ag, ah, cu, cv, x, cw, ai, aj, ak, cx i
	var cy, al, cz, cA, cB, cC, cD, cE, cF, am, cG, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, y, an, cT, cU, cV, z, ao, cW, cX i
	var cY, A, ap, cZ, c0, c1, c2, c3, c4, c5, aq, c6, c7, c8, B, ar i
	var c9, da, db, C, as, dc, dd, de, E, at, df, dg, dh, F, au, di i
	var dj, dk, G, av, dl, dm, dn, H, aw, do, dp, dq, f, J, ax, dr i
	var ds, dt, K, ay, du, dv, dw, L, az, dx, dy, dz, g i
	var dA, dB, dC, dD, dE, dF d
	var dG, dH j
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 7 {
		goto h
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 7 {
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
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dA, dB, b+28, b+24, b+20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	Fn30428(m, l2, b+16, b+12, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	dC = *D(p.Add(a, v(u(l0))+8))
	dD = *D(p.Add(a, v(u(l0))+16))
	Fn30431(m, dC, dD, b+16, b+12, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(b))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto k
	}
	h = 2
i:
	Q = *I(p.Add(a, v(u(b))+8))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto l
	}
	k = 2
j:
	if h == k {
		goto m
	}
	T = Fn9036(m, 4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 10888952
	Fn9040(m, T, 10888808, 3542)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	return g
f:
	J = *I(p.Add(a, v(u(b))+20))
	ax = 0
	*I(p.Add(a, v(u(b))+20)) = ax
	if J == ax {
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
	K = *I(p.Add(a, v(u(b))+24))
	ay = 0
	*I(p.Add(a, v(u(b))+24)) = ay
	if K == ay {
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
	L = *I(p.Add(a, v(u(b))+28))
	az = 0
	*I(p.Add(a, v(u(b))+28)) = az
	if L == az {
		g = f
		goto d
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, L)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = f
	goto d
b:
	c8 = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ar = 0
	*I(p.Add(a, v(u(b))+8)) = ar
	if B == ar {
		goto q
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	m.T0[da].(func(*base.Module, i))(m, B)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	as = 0
	*I(p.Add(a, v(u(b))+12)) = as
	if C == as {
		goto r
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 4, 4)))
	m.T0[dd].(func(*base.Module, i))(m, C)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	at = 0
	*I(p.Add(a, v(u(b))+16)) = at
	if E == at {
		goto s
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	m.T0[dg].(func(*base.Module, i))(m, E)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
s:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	au = 0
	*I(p.Add(a, v(u(b))+20)) = au
	if F == au {
		goto t
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	m.T0[dj].(func(*base.Module, i))(m, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
t:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	av = 0
	*I(p.Add(a, v(u(b))+24)) = av
	if G == av {
		goto u
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	m.T0[dm].(func(*base.Module, i))(m, G)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
u:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	aw = 0
	*I(p.Add(a, v(u(b))+28)) = aw
	if H == aw {
		goto v
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	m.T0[dp].(func(*base.Module, i))(m, H)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
v:
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
a:
	return 0
w:
	aq = Fn9036(m, 4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = 10888952
	Fn9040(m, aq, 10888808, 3542)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	goto g
h:
	b5 = *I(p.Add(a, u(l1)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 12, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 7 {
		goto x
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i, i) i)(m, l0, l2, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	g = cb
	goto d
k:
	O = *I(p.Add(a, v(u(b))+24))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, O)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		h = 1
		goto i
	}
	P = *I(p.Add(a, v(u(b))+28))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	h = 0 - aX
	goto i
l:
	R = *I(p.Add(a, v(u(b))+12))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 40, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, R)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		k = 1
		goto j
	}
	S = *I(p.Add(a, v(u(b))+16))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, S)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	k = 0 - a9
	goto j
m:
	switch h {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto w
	}
n:
	goto a
e:
	l = *I(p.Add(a, v(u(b))+8))
	V = 0
	*I(p.Add(a, v(u(b))+8)) = V
	if l == V {
		goto B
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	m.T0[bO].(func(*base.Module, i))(m, l)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
B:
	n = *I(p.Add(a, v(u(b))+12))
	W = 0
	*I(p.Add(a, v(u(b))+12)) = W
	if n == W {
		goto C
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4)))
	m.T0[bR].(func(*base.Module, i))(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
C:
	o = *I(p.Add(a, v(u(b))+16))
	X = 0
	*I(p.Add(a, v(u(b))+16)) = X
	if o == X {
		goto D
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	m.T0[bU].(func(*base.Module, i))(m, o)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
D:
	q = *I(p.Add(a, v(u(b))+20))
	Y = 0
	*I(p.Add(a, v(u(b))+20)) = Y
	if q == Y {
		goto E
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	m.T0[bX].(func(*base.Module, i))(m, q)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
E:
	r = *I(p.Add(a, v(u(b))+24))
	Z = 0
	*I(p.Add(a, v(u(b))+24)) = Z
	if r == Z {
		goto F
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, r)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
F:
	s = *I(p.Add(a, v(u(b))+28))
	aa = 0
	*I(p.Add(a, v(u(b))+28)) = aa
	if s == aa {
		g = c
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	m.T0[b3].(func(*base.Module, i))(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = c
	goto d
y:
	bH = *I(p.Add(a, v(u(b))+28))
	bI = *I(p.Add(a, v(u(b))+16))
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bL = m.T0[bK].(func(*base.Module, i, i, i) i)(m, l0, bH, bI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	c = bL
	goto e
A:
	bp = *I(p.Add(a, v(u(b))+28))
	bq = *I(p.Add(a, v(u(b))+16))
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i) i)(m, l0, bp, bq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	U = 1
	if bt != 0 {
		c = U
		goto e
	}
	bv = *I(p.Add(a, v(u(b))+24))
	bw = *I(p.Add(a, v(u(b))+12))
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = m.T0[by].(func(*base.Module, i, i, i) i)(m, l0, bv, bw)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 0 {
		c = U
		goto e
	}
	bB = *I(p.Add(a, v(u(b))+20))
	bC = *I(p.Add(a, v(u(b))+8))
	bD = *I(p.Add(a, u(l0)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, l0, bB, bC)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	c = bF
	goto e
z:
	bd = *I(p.Add(a, v(u(b))+28))
	be = *I(p.Add(a, v(u(b))+16))
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i) i)(m, l0, bd, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		c = 1
		goto e
	}
	bj = *I(p.Add(a, v(u(b))+24))
	bk = *I(p.Add(a, v(u(b))+12))
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i) i)(m, l0, bj, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	c = bn
	goto e
x:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 7 {
		goto G
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = t
	*I(p.Add(a, v(u(b))+24)) = t
	*I(p.Add(a, v(u(b))+20)) = t
	Fn30428(m, l2, b+28, b+24, b+20)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dE, dF, b+28, b+24, b+20)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(b))+20))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 40, 4)))
	ac = m.T0[ck].(func(*base.Module, i) i)(m, ab)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	w = 0
	if ac == w {
		af = w
		goto H
	}
	ad = *I(p.Add(a, v(u(b))+24))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 40, 4)))
	co = m.T0[cn].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	if co == 0 {
		ag = w
		ah = 1
		goto I
	}
	ae = *I(p.Add(a, v(u(b))+28))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 40, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, ae)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	af = cs ^ 1
H:
	ag = af
	ah = 0
I:
	cu = *I(p.Add(a, u(l1)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 12, 4)))
	x = m.T0[cv].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	if 6 < u(x) {
		f = 0
		goto f
	}
	ai = i(1) << (uint(x) % 32)
	if ai&18 != 0 {
		goto J
	}
	if ai&36 != 0 {
		goto K
	}
	aj = 0
	if i(1)<<(uint(x)%32)&72 == aj {
		f = aj
		goto f
	}
	if ac == 0 {
		goto L
	}
	ak = Fn9036(m, 4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 10888952
	Fn9040(m, ak, 10888808, 3542)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	goto g
G:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	c4 = m.T0[c3].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	g = c4
	goto d
c:
	cS = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	an = 0
	*I(p.Add(a, v(u(b))+20)) = an
	if y == an {
		goto M
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 4, 4)))
	m.T0[cU].(func(*base.Module, i))(m, y)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
M:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ao = 0
	*I(p.Add(a, v(u(b))+24)) = ao
	if z == ao {
		goto N
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 4)))
	m.T0[cX].(func(*base.Module, i))(m, z)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
N:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ap = 0
	*I(p.Add(a, v(u(b))+28)) = ap
	if A == ap {
		goto O
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 4, 4)))
	m.T0[c0].(func(*base.Module, i))(m, A)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
O:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
L:
	cN = *I(p.Add(a, v(u(b))+20))
	cO = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i) i)(m, l0, l1, cN)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	f = cQ
	goto f
K:
	if ah != 0 {
		goto P
	}
	am = Fn9036(m, 4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 10888952
	Fn9040(m, am, 10888808, 3542)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	goto g
J:
	if ag != 0 {
		goto Q
	}
	al = Fn9036(m, 4)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 10888952
	Fn9040(m, al, 10888808, 3542)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	goto g
Q:
	cB = *I(p.Add(a, v(u(b))+28))
	cC = *I(p.Add(a, u(l0)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	cE = m.T0[cD].(func(*base.Module, i, i, i) i)(m, l0, l1, cB)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	f = cE
	goto f
P:
	cI = *I(p.Add(a, v(u(b))+24))
	cJ = *I(p.Add(a, u(l0)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cL = m.T0[cK].(func(*base.Module, i, i, i) i)(m, l0, l1, cI)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	f = cL
	goto f
	goto a
}
func Fn46319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var au, c, av, aw, V, ax, ay, az, aA, l, aB, aC, n, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, W i
	var e, aV, aW, w, X, aX, x, Y, aY, y, Z, s, aa, z, ab, A i
	var aZ, C, D, a0, E, F, a1, a2, a3, a4, a5, a6, a7, a8, ac, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, ad, bw, bx, by, bz, bA, bB, o, bC, bD i
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, q, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, af, f, cr, cs, G, ag, ct, K, ah, cu, L, ai, t i
	var aj, N, ak, O, cv, P, Q, cw, R, T, cx, cy, cz, cA, cB, cC i
	var cD, cE, al, cF, cG, cH, cI, cJ, cK, cL, am, cM, cN, cO, cP, cQ i
	var cR, cS, an, cT, cU, cV, cW, cX, cY, ao, r, cZ, c0, c1, c2, c3 i
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, d, di i
	var g, dj, ap, aq, dk, ar, as, dl, dm, dn i
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD j
	var dE, dF, at, dG j
	_, _, _, _, _, _ = a1, a4, a7, cx, cA, cD
	au = m.G0
	c = au - 48
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+-48)), 0, 4)))
	V = l2 + aw
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 24, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, V, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	l = Fn11138(m, c+32, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	n = Fn11138(m, c+20, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	m.T0[aF].(func(*base.Module, i, i, i))(m, l2, l, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto i
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aN {
		goto j
	}
	aO = *I(p.Add(a, u(n)))
	Fn9058(m, aO)
	a = m.M
j:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aP {
		goto k
	}
	aQ = *I(p.Add(a, u(l)))
	Fn9058(m, aQ)
	a = m.M
k:
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	dr = Fn46674(m, dq)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 216, 4)))
	m.T0[aT].(func(*base.Module, i, j))(m, l2, dr)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if u(W) < 3 {
		goto l
	}
	e = Fn9626(m, c+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	X = Fn64572(m, aW, 65536, w, w)
	a = m.M
	if X == w {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 1
m:
	aX = *I(p.Add(a, u(e)))
	x = 0
	Y = Fn64572(m, aX, 2, x, x)
	a = m.M
	if Y == x {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 10004
n:
	aY = *I(p.Add(a, u(e)))
	y = 0
	Z = Fn64572(m, aY, 128, y, y)
	a = m.M
	if Z == y {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 134
o:
	s = 31
p:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[27]))), 0, 1))))
	if aa == 47 {
		goto d
	}
	if aa == 92 {
		goto d
	}
	z = -1
	ab = s + z
	if ab != z {
		s = ab
		goto p
	}
	A = z
q:
	aZ = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, aZ, 64, C, C)
	a = m.M
	if D == C {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 30 - A
	*I(p.Add(a, u(D))) = A + 505053
r:
	a0 = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, a0, 256, E, E)
	a = m.M
	if F == E {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 17
	*I(p.Add(a, u(F))) = 267165
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 263571
	a1 = Fn9627(m, e, 10004, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto t
	}
	a7 = Fn9629(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ac = 1
u:
	a9 = *I(p.Add(a, u(l2)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 200, 4)))
	m.T0[ba].(func(*base.Module, i, i))(m, l2, ac)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l8 == 0 {
		goto v
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 1))))
	if bc != 1 {
		goto w
	}
v:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	be = Fn46320(m, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, u(l2)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 184, 4)))
	m.T0[bh].(func(*base.Module, i, i))(m, l2, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
w:
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 8)))
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 248, 4)))
	m.T0[bk].(func(*base.Module, i, j))(m, l2, dt)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 25, 1))))
	if bm != 1 {
		goto x
	}
	du = *J(p.Add(a, v(u(l0))+1432))
	bn = *I(p.Add(a, u(l2)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 144, 4)))
	m.T0[bo].(func(*base.Module, i, j))(m, l2, du)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 88, 4)))
	m.T0[br].(func(*base.Module, i, i))(m, l2, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, u(l2)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 80, 4)))
	m.T0[bu].(func(*base.Module, i, i))(m, l2, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
x:
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 112, 8)))
	if dv == 0 {
		goto y
	}
	ad = *I(p.Add(a, v(u(l0))+1764))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if l8 == 0 {
		goto z
	}
	bA = i(*B(p.Add(a, v(u(l7))+96)))
	if bA != 0 {
		goto e
	}
z:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	o = Fn11138(m, c+32, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, u(l2)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 72, 4)))
	m.T0[bE].(func(*base.Module, i, i))(m, l2, o)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto A
	}
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cf {
		goto e
	}
	cg = *I(p.Add(a, u(o)))
	Fn9058(m, cg)
	a = m.M
e:
	ch = *I(p.Add(a, u(l2)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 116, 4)))
	m.T0[ci].(func(*base.Module, i, i))(m, l2, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(l7))+112))
	cl = *I(p.Add(a, u(l2)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 112, 4)))
	m.T0[cm].(func(*base.Module, i, i))(m, l2, ck)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, u(l2)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 132, 4)))
	m.T0[cp].(func(*base.Module, i, i))(m, l2, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 120, 4)))
	if u(af) < 20 {
		goto B
	}
	f = Fn9626(m, c+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = 0
	ag = Fn64572(m, cs, 65536, G, G)
	a = m.M
	if ag == G {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 1
C:
	ct = *I(p.Add(a, u(f)))
	K = 0
	ah = Fn64572(m, ct, 2, K, K)
	a = m.M
	if ah == K {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 10004
D:
	cu = *I(p.Add(a, u(f)))
	L = 0
	ai = Fn64572(m, cu, 128, L, L)
	a = m.M
	if ai == L {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 250
E:
	t = 31
F:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[27]))), 0, 1))))
	if aj == 47 {
		goto f
	}
	if aj == 92 {
		goto f
	}
	N = -1
	ak = t + N
	if ak != N {
		t = ak
		goto F
	}
	O = N
G:
	cv = *I(p.Add(a, u(f)))
	P = 0
	Q = Fn64572(m, cv, 64, P, P)
	a = m.M
	if Q == P {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 30 - O
	*I(p.Add(a, u(Q))) = O + 505053
H:
	cw = *I(p.Add(a, u(f)))
	R = 0
	T = Fn64572(m, cw, 256, R, R)
	a = m.M
	if T == R {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 23
	*I(p.Add(a, u(T))) = 449045
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 263571
	cx = Fn9627(m, f, 10004, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto J
	}
	cD = Fn9629(m, f)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	al = 1
K:
	cF = *I(p.Add(a, u(l2)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 128, 4)))
	m.T0[cG].(func(*base.Module, i, i))(m, l2, al)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, u(l2)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 100, 4)))
	m.T0[cJ].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 156, 4)))
	cM = i(*B(p.Add(a, v(u(l7))+96)))
	if cM != 0 {
		goto L
	}
	m.T0[am].(func(*base.Module, i, i))(m, l2, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	dB = *J(p.Add(a, v(u(l7))+72))
	cO = *I(p.Add(a, u(l2)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 152, 4)))
	m.T0[cP].(func(*base.Module, i, j))(m, l2, dB)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
M:
	cS = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 172, 4)))
	cT = i(*B(p.Add(a, v(u(l7))+97)))
	if cT != 0 {
		goto N
	}
	m.T0[an].(func(*base.Module, i, i))(m, l2, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	dC = *J(p.Add(a, v(u(l7))+80))
	cV = *I(p.Add(a, u(l2)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 168, 4)))
	m.T0[cW].(func(*base.Module, i, j))(m, l2, dC)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
b:
	ao = *I(p.Add(a, v(u(l7))+52))
	if ao == 0 {
		goto g
	}
	r = Fn11138(m, c+32, ao)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *I(p.Add(a, u(l2)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 240, 4)))
	m.T0[c1].(func(*base.Module, i, i))(m, l2, r)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto O
	}
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < c6 {
		goto g
	}
	c7 = *I(p.Add(a, u(r)))
	Fn9058(m, c7)
	a = m.M
g:
	c8 = *I(p.Add(a, v(u(l0))+1736))
	dE = j(*U(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))))
	c9 = *I(p.Add(a, u(l2)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 256, 4)))
	m.T0[da].(func(*base.Module, i, j))(m, l2, dE)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, v(u(l0))+1752))
	dF = j(*U(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4))))
	dd = *I(p.Add(a, u(l2)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 264, 4)))
	m.T0[de].(func(*base.Module, i, j))(m, l2, dF)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = Fn25106(m, l1, c+32)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto P
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if di != 3 {
		goto Q
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = g
	*I(p.Add(a, v(u(d))+588)) = g
	*B(p.Add(a, v(u(d))+76)) = b(g)
	*H(p.Add(a, v(u(d))+68)) = h(g)
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = at
	*I(p.Add(a, v(u(d))+72)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = g
Q:
	dj = 0
	*B(p.Add(a, v(u(l0))+v(k[28]))) = b(dj)
P:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if ap != 0 {
		as = ap
		goto R
	}
	aq = *I(p.Add(a, v(u(l0))+1744))
	dk = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if aq != 0 {
		goto S
	}
	ar = dk
T:
	as = ar
R:
	dG = j(*U(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))))
	dl = *I(p.Add(a, u(l2)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 272, 4)))
	m.T0[dm].(func(*base.Module, i, j))(m, l2, dG)
	a = m.M
	dn = m.ExcPending
	if dn == 0 {
		m.G0 = c + 48
		return
	}
a:
	return
c:
	aK = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aL {
		goto U
	}
	aM = *I(p.Add(a, u(l)))
	Fn9058(m, aM)
	a = m.M
U:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto a
i:
	aH = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aI {
		goto V
	}
	aJ = *I(p.Add(a, u(n)))
	Fn9058(m, aJ)
	a = m.M
V:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto c
l:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 11021288, 4)))
	ac = a6
	goto u
d:
	A = s
	goto q
t:
	a3 = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = Fn9629(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
y:
	dx = *J(p.Add(a, v(u(l7))+88))
	if dx == 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+1764))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto h
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	q = Fn11138(m, c+32, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto h
	}
	bP = *I(p.Add(a, u(l2)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 72, 4)))
	m.T0[bQ].(func(*base.Module, i, i))(m, l2, q)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto W
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bV {
		goto X
	}
	bW = *I(p.Add(a, u(q)))
	Fn9058(m, bW)
	a = m.M
X:
	bX = *I(p.Add(a, u(l2)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 116, 4)))
	m.T0[bY].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, u(l2)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 132, 4)))
	m.T0[b1].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, u(l2)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 156, 4)))
	m.T0[b4].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, u(l2)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 172, 4)))
	m.T0[b7].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, u(l2)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 100, 4)))
	m.T0[ca].(func(*base.Module, i, i))(m, l2, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dz = *J(p.Add(a, v(u(l7))+88))
	cc = *I(p.Add(a, u(l2)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 96, 4)))
	m.T0[cd].(func(*base.Module, i, j))(m, l2, dz)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
A:
	bG = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bH {
		goto Y
	}
	bI = *I(p.Add(a, u(o)))
	Fn9058(m, bI)
	a = m.M
Y:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto a
W:
	bS = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bT {
		goto Z
	}
	bU = *I(p.Add(a, u(q)))
	Fn9058(m, bU)
	a = m.M
Z:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
B:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 11021300, 4)))
	al = cC
	goto K
f:
	O = t
	goto G
J:
	cz = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = Fn9629(m, f)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto a
L:
	m.T0[am].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto M
N:
	m.T0[an].(func(*base.Module, i, i))(m, l2, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
O:
	c3 = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < c4 {
		goto aa
	}
	c5 = *I(p.Add(a, u(r)))
	Fn9058(m, c5)
	a = m.M
aa:
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
S:
	ar = aq
	goto T
}
func Fn48078(m *base.Module) {
	a := m.M
	var W, X, c, g, Y, Q, Z, aa, ab, d, ac, l, e, ad, ae, n i
	var af, ag, R, o, ah, ai, T, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, q, az, aA, U, r, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, s, aT i
	var aU, V, t, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, w, bd, x, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, y, bq, z, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, A, bD, C, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, D, bQ, bR, bS, bT, bU, bV, bW, E, bX, bY, bZ, b0, b1 i
	var b2, b3, F, b4, b5, b6, b7, b8, b9, ca, G, cb, cc, cd, ce, cf i
	var cg, ch, K, ci, O, cj, ck, cl, cm, cn, co, L, cp, cq, cr, cs i
	var ct, cu, cv, N, cw, cx, cy, cz, cA, cB, cC, f, cD, cE, cF, cG i
	var cH, cI, cJ, cK i
	var cL, cM, P, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 j
	_, _ = aa, ad
	W = 0
	X = m.G0
	c = X - 48
	m.G0 = c
	g = Fn11139(m, 18388636, 24, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388636, 4))) = g
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18388640, 8))) = -9223371933775560686
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))) = b(Q)
	cL = *J(p.Add(a, k[29]))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = cL
	Z = i(*H(p.Add(a, k[30])))
	*H(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 2))) = h(Z)
	cM = *J(p.Add(a, k[31]))
	*J(p.Add(a, u(g))) = cM
	aa = Fn9255(m, 19351, Q, 1024)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = Fn9012(m, 84)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = P
	*I(p.Add(a, v(u(d))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(d))+20)) = d + 24
	*I(p.Add(a, v(u(d))+32)) = d + 36
	l = d + 44
	base.MemoryFill(m, l, i(0), i(38))
	*I(p.Add(a, u(d))) = 11029792
	e = d + 4
	ad = Fn12400(m, d+8, 18388636)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = Fn11138(m, c+36, 895551)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, k[32]))
	if ag != 0 {
		goto l
	}
	R = 9359917
m:
	o = Fn11138(m, c+12, R)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	Fn48047(m, c+24, 405052, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	T = 0
	Fn48023(m, e, T, n, c+24, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto n
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, au)
	a = m.M
o:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < av {
		goto p
	}
	aw = *I(p.Add(a, u(o)))
	Fn9058(m, aw)
	a = m.M
p:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ax {
		goto q
	}
	ay = *I(p.Add(a, u(n)))
	Fn9058(m, ay)
	a = m.M
q:
	q = Fn11138(m, c+36, 1011877)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, k[32]))
	if aA != 0 {
		goto r
	}
	U = 9359917
s:
	r = Fn11138(m, c+12, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	Fn48047(m, c+24, 405256, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	Fn48023(m, e, 1, q, c+24, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto t
	}
	aN = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aN {
		goto u
	}
	aO = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aO)
	a = m.M
u:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, u(r)))
	Fn9058(m, aQ)
	a = m.M
v:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aR {
		goto w
	}
	aS = *I(p.Add(a, u(q)))
	Fn9058(m, aS)
	a = m.M
w:
	s = Fn11138(m, c+36, 930565)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, k[32]))
	if aU != 0 {
		goto x
	}
	V = 9359917
y:
	t = Fn11138(m, c+12, V)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	Fn48047(m, c+24, 405247, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto h
	}
	Fn48023(m, e, 2, s, c+24, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	a7 = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < a7 {
		goto A
	}
	a8 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a8)
	a = m.M
A:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a9 {
		goto B
	}
	ba = *I(p.Add(a, u(t)))
	Fn9058(m, ba)
	a = m.M
B:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bb {
		goto C
	}
	bc = *I(p.Add(a, u(s)))
	Fn9058(m, bc)
	a = m.M
C:
	w = Fn11138(m, c+36, 929411)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	x = Fn11138(m, c+24, 323792)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto i
	}
	Fn48023(m, e, 3, w, x, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto D
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bm {
		goto E
	}
	bn = *I(p.Add(a, u(x)))
	Fn9058(m, bn)
	a = m.M
E:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bo {
		goto F
	}
	bp = *I(p.Add(a, u(w)))
	Fn9058(m, bp)
	a = m.M
F:
	y = Fn11138(m, c+36, 914071)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	z = Fn11138(m, c+24, 373077)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto j
	}
	Fn48023(m, e, 4, y, z, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto G
	}
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bz {
		goto H
	}
	bA = *I(p.Add(a, u(z)))
	Fn9058(m, bA)
	a = m.M
H:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bB {
		goto I
	}
	bC = *I(p.Add(a, u(y)))
	Fn9058(m, bC)
	a = m.M
I:
	A = Fn11138(m, c+36, 914038)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	C = Fn11138(m, c+24, 372972)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto k
	}
	Fn48023(m, e, 5, A, C, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto J
	}
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bM {
		goto K
	}
	bN = *I(p.Add(a, u(C)))
	Fn9058(m, bN)
	a = m.M
K:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bO {
		goto L
	}
	bP = *I(p.Add(a, u(A)))
	Fn9058(m, bP)
	a = m.M
L:
	D = Fn11138(m, c+36, 307588)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn25388(m, l, D)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto M
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bV {
		goto N
	}
	bW = *I(p.Add(a, u(D)))
	Fn9058(m, bW)
	a = m.M
N:
	E = Fn11138(m, c+36, 458619)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn25388(m, l, E)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto O
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b2 {
		goto P
	}
	b3 = *I(p.Add(a, u(E)))
	Fn9058(m, b3)
	a = m.M
P:
	F = Fn11138(m, c+36, 458956)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn25388(m, l, F)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto Q
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < b9 {
		goto R
	}
	ca = *I(p.Add(a, u(F)))
	Fn9058(m, ca)
	a = m.M
R:
	G = Fn11138(m, c+36, 455897)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn25388(m, l, G)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto S
	}
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cg {
		goto T
	}
	ch = *I(p.Add(a, u(G)))
	Fn9058(m, ch)
	a = m.M
T:
	K = Fn11138(m, c+36, 1418250)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	O = d + 56
	Fn25388(m, O, K)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto U
	}
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cn {
		goto V
	}
	co = *I(p.Add(a, u(K)))
	Fn9058(m, co)
	a = m.M
V:
	L = Fn11138(m, c+36, 1433050)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn25388(m, O, L)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto W
	}
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < cu {
		goto X
	}
	cv = *I(p.Add(a, u(L)))
	Fn9058(m, cv)
	a = m.M
X:
	N = Fn11138(m, c+36, 1418161)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn25388(m, O, N)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto Y
	}
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < cJ {
		goto Z
	}
	cK = *I(p.Add(a, u(N)))
	Fn9058(m, cK)
	a = m.M
Z:
	*I(p.Add(a, base.MemoryEA(m, 0, 18388648, 4))) = d
	m.G0 = c + 48
	return
b:
	return
a:
	cB = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11029840
	cC = m.G0
	f = cC - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11028624
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 75, 1))))
	if -1 < cD {
		goto aa
	}
	cE = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, cE)
	a = m.M
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d + 56
	Fn23093(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d + 44
	Fn23093(m, f+12)
	a = m.M
	cF = *I(p.Add(a, v(u(e))+32))
	Fn46651(m, d+32, cF)
	a = m.M
	cG = *I(p.Add(a, v(u(e))+20))
	Fn46652(m, d+20, cG)
	a = m.M
	*I(p.Add(a, u(e))) = 11028864
	cH = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < cH {
		goto ab
	}
	cI = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, cI)
	a = m.M
ab:
	m.G0 = f + 16
	Fn9018(m, d, 84)
	a = m.M
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto b
c:
	aq = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ar {
		goto ac
	}
	as = *I(p.Add(a, u(n)))
	Fn9058(m, as)
	a = m.M
ac:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
l:
	R = 323968
	goto m
d:
	an = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ao {
		goto ad
	}
	ap = *I(p.Add(a, u(o)))
	Fn9058(m, ap)
	a = m.M
ad:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto c
n:
	ak = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < al {
		goto ae
	}
	am = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, am)
	a = m.M
ae:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto d
e:
	aK = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aL {
		goto af
	}
	aM = *I(p.Add(a, u(q)))
	Fn9058(m, aM)
	a = m.M
af:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
r:
	U = 323968
	goto s
f:
	aH = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aI {
		goto ag
	}
	aJ = *I(p.Add(a, u(r)))
	Fn9058(m, aJ)
	a = m.M
ag:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto e
t:
	aE = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aF {
		goto ah
	}
	aG = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aG)
	a = m.M
ah:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto f
g:
	a4 = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a5 {
		goto ai
	}
	a6 = *I(p.Add(a, u(s)))
	Fn9058(m, a6)
	a = m.M
ai:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
x:
	V = 323968
	goto y
h:
	a1 = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a2 {
		goto aj
	}
	a3 = *I(p.Add(a, u(t)))
	Fn9058(m, a3)
	a = m.M
aj:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto g
z:
	aY = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aZ {
		goto ak
	}
	a0 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a0)
	a = m.M
ak:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto h
i:
	bj = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bk {
		goto al
	}
	bl = *I(p.Add(a, u(w)))
	Fn9058(m, bl)
	a = m.M
al:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
D:
	bg = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bh {
		goto am
	}
	bi = *I(p.Add(a, u(x)))
	Fn9058(m, bi)
	a = m.M
am:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto i
j:
	bw = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bx {
		goto an
	}
	by = *I(p.Add(a, u(y)))
	Fn9058(m, by)
	a = m.M
an:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto a
G:
	bt = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bu {
		goto ao
	}
	bv = *I(p.Add(a, u(z)))
	Fn9058(m, bv)
	a = m.M
ao:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto j
k:
	bJ = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bK {
		goto ap
	}
	bL = *I(p.Add(a, u(A)))
	Fn9058(m, bL)
	a = m.M
ap:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
J:
	bG = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bH {
		goto aq
	}
	bI = *I(p.Add(a, u(C)))
	Fn9058(m, bI)
	a = m.M
aq:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto k
M:
	bS = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bT {
		goto ar
	}
	bU = *I(p.Add(a, u(D)))
	Fn9058(m, bU)
	a = m.M
ar:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto a
O:
	bZ = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b0 {
		goto as
	}
	b1 = *I(p.Add(a, u(E)))
	Fn9058(m, b1)
	a = m.M
as:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
Q:
	b6 = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < b7 {
		goto at
	}
	b8 = *I(p.Add(a, u(F)))
	Fn9058(m, b8)
	a = m.M
at:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
S:
	cd = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ce {
		goto au
	}
	cf = *I(p.Add(a, u(G)))
	Fn9058(m, cf)
	a = m.M
au:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
U:
	ck = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cl {
		goto av
	}
	cm = *I(p.Add(a, u(K)))
	Fn9058(m, cm)
	a = m.M
av:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
W:
	cr = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < cs {
		goto aw
	}
	ct = *I(p.Add(a, u(L)))
	Fn9058(m, ct)
	a = m.M
aw:
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
Y:
	cy = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < cz {
		goto ax
	}
	cA = *I(p.Add(a, u(N)))
	Fn9058(m, cA)
	a = m.M
ax:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
}
func Fn48376(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, c, T, g, U, V, W, X, Y, Z, aa, ab, h, ac, k i
	var ad, d, e, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, l i
	var ap, aq, n, ar, L, as, P, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, o, aK, q, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, r, aX, s, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, t, ba, w, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, x, bn, y, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, z, bA, A, bB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, bL, bM, B, bN, C, bO, N, O, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, D, b0, E, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, F, cd, G, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, H, cq, K, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, Q i
	var cB, cC, cD, cE, cF, cG, cH, cI i
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY j
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 j
	_, _, _, _ = V, cA, cD, cE
	R = m.G0
	b = R - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11043200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 11043132
	*I(p.Add(a, u(c))) = 11043008
	g = Fn11138(m, b+100, 129088)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn12400(m, c+24, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto o
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto p
	}
	ab = *I(p.Add(a, u(g)))
	Fn9058(m, ab)
	a = m.M
p:
	h = Fn11138(m, b+100, 967009)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = Fn11138(m, b+88, 778036)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	d = c + 8
	e = c + 48
	f = c + 60
	Fn46625(m, d, 0, h, k, e, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto q
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < al {
		goto r
	}
	am = *I(p.Add(a, u(k)))
	Fn9058(m, am)
	a = m.M
r:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < an {
		goto s
	}
	ao = *I(p.Add(a, u(h)))
	Fn9058(m, ao)
	a = m.M
s:
	l = Fn11138(m, b+100, 930682)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, 20, 16043876, 4)))
	n = Fn11138(m, b+60, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	L = Fn12957(m, n, 0, 1534093, 34)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	P = L + 8
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = at
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = cM
	*J(p.Add(a, u(L))) = 0
	*I(p.Add(a, u(P))) = 0
	Fn46625(m, d, 1, l, b+72, e, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto t
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aF)
	a = m.M
u:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto v
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
v:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto w
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
w:
	o = Fn11138(m, b+100, 964959)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 872041)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	Fn46625(m, d, 2, o, q, e, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto x
	}
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto y
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
y:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aV {
		goto z
	}
	aW = *I(p.Add(a, u(o)))
	Fn9058(m, aW)
	a = m.M
z:
	r = Fn11138(m, b+100, 985045)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 871573)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	Fn46625(m, d, 3, r, s, e, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto A
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto B
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
B:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a8 {
		goto C
	}
	a9 = *I(p.Add(a, u(r)))
	Fn9058(m, a9)
	a = m.M
C:
	t = Fn11138(m, b+100, 887615)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 872773)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	Fn46625(m, d, 4, t, w, e, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto D
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto E
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
E:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bl {
		goto F
	}
	bm = *I(p.Add(a, u(t)))
	Fn9058(m, bm)
	a = m.M
F:
	x = Fn11138(m, b+100, 914151)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 874227)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto i
	}
	Fn46625(m, d, 5, x, y, e, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto G
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto H
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
H:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < by {
		goto I
	}
	bz = *I(p.Add(a, u(x)))
	Fn9058(m, bz)
	a = m.M
I:
	z = Fn11138(m, b+100, 798041)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	A = Fn11138(m, b, 766470)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto j
	}
	Fn46625(m, d, 6, z, A, e, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto J
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bJ {
		goto K
	}
	bK = *I(p.Add(a, u(A)))
	Fn9058(m, bK)
	a = m.M
K:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto L
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
L:
	B = Fn11138(m, b+100, 966515)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	C = Fn11138(m, b+60, 1439473)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto k
	}
	N = c + 72
	O = c + 84
	Fn46625(m, d, 0, B, C, N, O)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto M
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bW {
		goto N
	}
	bX = *I(p.Add(a, u(C)))
	Fn9058(m, bX)
	a = m.M
N:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bY {
		goto O
	}
	bZ = *I(p.Add(a, u(B)))
	Fn9058(m, bZ)
	a = m.M
O:
	D = Fn11138(m, b+100, 929505)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	E = Fn11138(m, b+60, 1433302)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto l
	}
	Fn46625(m, d, 1, D, E, N, O)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto P
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b9 {
		goto Q
	}
	ca = *I(p.Add(a, u(E)))
	Fn9058(m, ca)
	a = m.M
Q:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cb {
		goto R
	}
	cc = *I(p.Add(a, u(D)))
	Fn9058(m, cc)
	a = m.M
R:
	F = Fn11138(m, b+100, 964934)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	G = Fn11138(m, b+60, 1436963)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto m
	}
	Fn46625(m, d, 2, F, G, N, O)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto S
	}
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cm {
		goto T
	}
	cn = *I(p.Add(a, u(G)))
	Fn9058(m, cn)
	a = m.M
T:
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < co {
		goto U
	}
	cp = *I(p.Add(a, u(F)))
	Fn9058(m, cp)
	a = m.M
U:
	H = Fn11138(m, b+100, 964915)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	K = Fn11138(m, b+60, 1437999)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto n
	}
	Fn46625(m, d, 0, H, K, c+96, c+108)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto V
	}
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cF {
		goto W
	}
	cG = *I(p.Add(a, u(K)))
	Fn9058(m, cG)
	a = m.M
W:
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cH {
		goto X
	}
	cI = *I(p.Add(a, u(H)))
	Fn9058(m, cI)
	a = m.M
X:
	m.G0 = b + 112
	return c
b:
	return 0
a:
	cz = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cA = 11043196
	Q = *I(p.Add(a, base.MemoryEA(m, 11043196, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Q
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-60)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, 11043196, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cB)), 0, 4))) = cC
	cD = Fn46627(m, c+160)
	a = m.M
	cE = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto b
o:
	X = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Y {
		goto Y
	}
	Z = *I(p.Add(a, u(g)))
	Fn9058(m, Z)
	a = m.M
Y:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
c:
	ai = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto Z
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
Z:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto a
q:
	af = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ag {
		goto aa
	}
	ah = *I(p.Add(a, u(k)))
	Fn9058(m, ah)
	a = m.M
aa:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto c
d:
	aB = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aC {
		goto ab
	}
	aD = *I(p.Add(a, u(l)))
	Fn9058(m, aD)
	a = m.M
ab:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
e:
	ay = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto ac
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
ac:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto d
t:
	av = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aw {
		goto ad
	}
	ax = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, ax)
	a = m.M
ad:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto e
f:
	aQ = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto ae
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
ae:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
x:
	aN = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aO {
		goto af
	}
	aP = *I(p.Add(a, u(q)))
	Fn9058(m, aP)
	a = m.M
af:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto f
g:
	a3 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a4 {
		goto ag
	}
	a5 = *I(p.Add(a, u(r)))
	Fn9058(m, a5)
	a = m.M
ag:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
A:
	a0 = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a1 {
		goto ah
	}
	a2 = *I(p.Add(a, u(s)))
	Fn9058(m, a2)
	a = m.M
ah:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto g
h:
	bg = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bh {
		goto ai
	}
	bi = *I(p.Add(a, u(t)))
	Fn9058(m, bi)
	a = m.M
ai:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
D:
	bd = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < be {
		goto aj
	}
	bf = *I(p.Add(a, u(w)))
	Fn9058(m, bf)
	a = m.M
aj:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto h
i:
	bt = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bu {
		goto ak
	}
	bv = *I(p.Add(a, u(x)))
	Fn9058(m, bv)
	a = m.M
ak:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
G:
	bq = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < br {
		goto al
	}
	bs = *I(p.Add(a, u(y)))
	Fn9058(m, bs)
	a = m.M
al:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto i
j:
	bG = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto am
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
am:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto a
J:
	bD = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bE {
		goto an
	}
	bF = *I(p.Add(a, u(A)))
	Fn9058(m, bF)
	a = m.M
an:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto j
k:
	bT = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bU {
		goto ao
	}
	bV = *I(p.Add(a, u(B)))
	Fn9058(m, bV)
	a = m.M
ao:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
M:
	bQ = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bR {
		goto ap
	}
	bS = *I(p.Add(a, u(C)))
	Fn9058(m, bS)
	a = m.M
ap:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto k
l:
	b6 = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b7 {
		goto aq
	}
	b8 = *I(p.Add(a, u(D)))
	Fn9058(m, b8)
	a = m.M
aq:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
P:
	b3 = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b4 {
		goto ar
	}
	b5 = *I(p.Add(a, u(E)))
	Fn9058(m, b5)
	a = m.M
ar:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto l
m:
	cj = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ck {
		goto as
	}
	cl = *I(p.Add(a, u(F)))
	Fn9058(m, cl)
	a = m.M
as:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
S:
	cg = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < ch {
		goto at
	}
	ci = *I(p.Add(a, u(G)))
	Fn9058(m, ci)
	a = m.M
at:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto m
n:
	cw = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cx {
		goto au
	}
	cy = *I(p.Add(a, u(H)))
	Fn9058(m, cy)
	a = m.M
au:
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
V:
	ct = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cu {
		goto av
	}
	cv = *I(p.Add(a, u(K)))
	Fn9058(m, cv)
	a = m.M
av:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto n
}
func Fn50135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, b, c, az, d, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, G, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, h, aY i
	var aZ, k, a0, H, a1, K, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, l, bm, L, bn, N, bo i
	var bp, bq, br, bs, bt, bu, n, bv, O, bw, P, bx, by, bz, bA, bB i
	var bC, bD, o, bE, Q, bF, R, bG, bH, bI, bJ, bK, bL, bM, bN, q i
	var bO, T, bP, U, bQ, bR, bS, bT, bU, bV, bW, bX, r, bY, V, bZ i
	var W, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, cw, cx, cy, cz, A, cA, X, Y, e, B, Z, cB, cC, aa, cD i
	var cE, cF, cG, s, cH, ab, cI, ac, cJ, cK, cL, cM, cN, cO, cP, ad i
	var t, cQ, ae, af, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 i
	var C, c3, ag, ah, f, D, ai, c4, c5, aj, c6, c7, c8, c9, w, da i
	var ak, db, al, dc, dd, de, df, dg, dh, di, am, x, dj, an, ao, dk i
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, E, dw, ap, aq, g i
	var F, ar, dx, dy, as, dz, dA, dB, dC, y, dD, at, dE, au, dF, dG i
	var dH, dI, dJ, dK, dL, av, z, dM, aw, ax, dN, dO, dP, dQ, dR, dS i
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 i
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0, bm, bv, bE, bO, bY, cm, cH, cJ, cQ, cR, cZ, da, dc, dj, dk
	_, _, _, _, _, _, _, _, _ = ds, dD, dF, dM, dN, dP, dT, d0, d2
	ay = m.G0
	b = ay - 176
	m.G0 = b
	c = Fn23158(m, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	d = c + 8
	aA = Fn9639(m, d, 1509327, 20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9639(m, aA, 1547932, 12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 60, 4)))
	d4 = m.T0[aF].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn8127(m, aC, d4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9639(m, aH, 1536637, 3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9639(m, aJ, 1547852, 15)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 60, 4)))
	d5 = m.T0[aO].(func(*base.Module, i) j)(m, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn8127(m, aL, d5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9639(m, aQ, 1536637, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9639(m, aS, 1544644, 8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 68, 4)))
	h = m.T0[aX].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	a0 = base.B2i32(k < 0)
	if k < 0 {
		goto h
	}
	H = h
i:
	a1 = *I(p.Add(a, v(u(h))+4))
	if k < 0 {
		goto j
	}
	K = k
k:
	a2 = Fn9639(m, aU, H, K)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9639(m, a2, 1536772, 2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9639(m, a4, 1546208, 23)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d6 = *J(p.Add(a, v(u(l0))+40))
	a8 = Fn8127(m, a6, d6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9639(m, a8, 1536772, 2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9639(m, ba, 1539898, 10)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(l0))+48))
	bf = Fn8119(m, bc, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn9639(m, bf, 1536772, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn9639(m, bh, 1548341, 20)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l0))+64))
	l = i(*S(p.Add(a, v(u(l0))+75)))
	bm = base.B2i32(l < 0)
	if l < 0 {
		goto l
	}
	L = l0 + 64
m:
	bn = *I(p.Add(a, v(u(l0))+68))
	if l < 0 {
		goto n
	}
	N = l
o:
	bo = Fn9639(m, bj, L, N)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9639(m, bo, 1536772, 2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9639(m, bq, 1544430, 10)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l0))+76))
	n = i(*S(p.Add(a, v(u(l0))+87)))
	bv = base.B2i32(n < 0)
	if n < 0 {
		goto p
	}
	O = l0 + 76
q:
	bw = *I(p.Add(a, v(u(l0))+80))
	if n < 0 {
		goto r
	}
	P = n
s:
	bx = Fn9639(m, bs, O, P)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn9639(m, bx, 1536772, 2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn9639(m, bz, 1537651, 11)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+88))
	o = i(*S(p.Add(a, v(u(l0))+99)))
	bE = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	Q = l0 + 88
u:
	bF = *I(p.Add(a, v(u(l0))+92))
	if o < 0 {
		goto v
	}
	R = o
w:
	bG = Fn9639(m, bB, Q, R)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9639(m, bG, 1536772, 2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9639(m, bI, 1512649, 10)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn46547(m, b+16, l0+100)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	bO = base.B2i32(q < 0)
	if q < 0 {
		goto x
	}
	T = b + 16
y:
	bP = *I(p.Add(a, v(u(b))+20))
	if q < 0 {
		goto z
	}
	U = q
A:
	bQ = Fn9639(m, bK, T, U)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	bS = Fn9639(m, bQ, 1536772, 2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	bU = Fn9639(m, bS, 1528814, 18)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	Fn46547(m, b+4, l0+132)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bX = *I(p.Add(a, v(u(b))+4))
	r = i(*S(p.Add(a, v(u(b))+15)))
	bY = base.B2i32(r < 0)
	if r < 0 {
		goto B
	}
	V = b + 4
C:
	bZ = *I(p.Add(a, v(u(b))+8))
	if r < 0 {
		goto D
	}
	W = r
E:
	b0 = Fn9639(m, bU, V, W)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b2 = Fn9639(m, b0, 1536772, 2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = Fn9639(m, b2, 1547945, 23)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	d7 = *J(p.Add(a, v(u(l0))+56))
	b6 = Fn8127(m, b4, d7)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = Fn9639(m, b6, 1536637, 3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = Fn9639(m, b8, 1547868, 20)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	cc = Fn8127(m, ca, d8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ce = Fn9639(m, cc, 1536637, 3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = Fn9639(m, ce, 1538452, 10)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ci = *I(p.Add(a, v(u(l0))+176))
	cj = *I(p.Add(a, v(u(l0))+172))
	ck = Fn8123(m, cg, (ci-cj)>>2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	cm = Fn9639(m, ck, 1529200, 3)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	cu = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < cu {
		goto F
	}
	cv = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, cv)
	a = m.M
F:
	cw = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cw {
		goto G
	}
	cx = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cx)
	a = m.M
G:
	cy = *I(p.Add(a, u(l0)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 204, 4)))
	A = m.T0[cz].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if X == Y {
		goto H
	}
	e = X
I:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if B != 0 {
		goto J
	}
	Z = 0
K:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+-20)), 0, 4)))
	aa = Z + cC
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	m.T0[cE].(func(*base.Module, i, i))(m, aa, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	cG = *I(p.Add(a, v(u(b))+16))
	s = i(*S(p.Add(a, v(u(b))+27)))
	cH = base.B2i32(s < 0)
	if s < 0 {
		goto L
	}
	ab = b + 16
M:
	cI = *I(p.Add(a, v(u(b))+20))
	if s < 0 {
		goto N
	}
	ac = s
O:
	cJ = Fn9639(m, d, ab, ac)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto e
	}
	cO = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cO {
		goto P
	}
	cP = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cP)
	a = m.M
P:
	ad = e + 4
	t = *I(p.Add(a, v(u(A))+4))
	cQ = base.B2i32(e == t)
	if e == t {
		goto Q
	}
	ae = ad
R:
	if e == t {
		goto S
	}
	af = ad
T:
	if af != Y {
		e = ae
		goto I
	}
H:
	cR = Fn9639(m, d, 1529186, 2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn9639(m, d, 1538440, 11)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *I(p.Add(a, v(u(l0))+200))
	cW = *I(p.Add(a, v(u(l0))+196))
	cX = Fn8123(m, cT, (cV-cW)>>2)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn9639(m, cX, 1529200, 3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *I(p.Add(a, u(l0)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 212, 4)))
	C = m.T0[c2].(func(*base.Module, i) i)(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if ag == ah {
		goto U
	}
	f = ag
V:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if D != 0 {
		goto W
	}
	ai = 0
X:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4+-20)), 0, 4)))
	aj = ai + c5
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	m.T0[c7].(func(*base.Module, i, i))(m, aj, b+16)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto f
	}
	c9 = *I(p.Add(a, v(u(b))+16))
	w = i(*S(p.Add(a, v(u(b))+27)))
	da = base.B2i32(w < 0)
	if w < 0 {
		goto Y
	}
	ak = b + 16
Z:
	db = *I(p.Add(a, v(u(b))+20))
	if w < 0 {
		goto aa
	}
	al = w
ab:
	dc = Fn9639(m, d, ak, al)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto f
	}
	dh = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < dh {
		goto ac
	}
	di = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, di)
	a = m.M
ac:
	am = f + 4
	x = *I(p.Add(a, v(u(C))+4))
	dj = base.B2i32(f == x)
	if f == x {
		goto ad
	}
	an = am
ae:
	if f == x {
		goto af
	}
	ao = am
ag:
	if ao != ah {
		f = an
		goto V
	}
U:
	dk = Fn9639(m, d, 1529186, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn9639(m, d, 1538278, 17)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, v(u(l0))+224))
	dp = *I(p.Add(a, v(u(l0))+220))
	dq = Fn8123(m, dm, (do-dp)>>2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn9639(m, dq, 1529200, 3)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, u(l0)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 224, 4)))
	E = m.T0[dv].(func(*base.Module, i) i)(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if ap == aq {
		goto ah
	}
	g = ap
ai:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if F != 0 {
		goto aj
	}
	ar = 0
ak:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+-20)), 0, 4)))
	as = ar + dy
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 4)))
	m.T0[dA].(func(*base.Module, i, i))(m, as, b+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto g
	}
	dC = *I(p.Add(a, v(u(b))+16))
	y = i(*S(p.Add(a, v(u(b))+27)))
	dD = base.B2i32(y < 0)
	if y < 0 {
		goto al
	}
	at = b + 16
am:
	dE = *I(p.Add(a, v(u(b))+20))
	if y < 0 {
		goto an
	}
	au = y
ao:
	dF = Fn9639(m, d, at, au)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto g
	}
	dK = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < dK {
		goto ap
	}
	dL = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, dL)
	a = m.M
ap:
	av = g + 4
	z = *I(p.Add(a, v(u(E))+4))
	dM = base.B2i32(g == z)
	if g == z {
		goto aq
	}
	aw = av
ar:
	if g == z {
		goto as
	}
	ax = av
at:
	if ax != aq {
		g = aw
		goto ai
	}
ah:
	dN = Fn9639(m, d, 1529186, 2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn9639(m, d, 10484, 2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn23159(m, b+16, c+12, b+4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < dV {
		goto au
	}
	dW = *I(p.Add(a, u(l1)))
	Fn9058(m, dW)
	a = m.M
au:
	ef = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(l1))) = ef
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = dX
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	dY = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < dY {
		goto av
	}
	dZ = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, dZ)
	a = m.M
av:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	d0 = Fn8423(m, c+16)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto d
	}
	d2 = Fn8075(m, c+64)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto d
	}
	m.G0 = b + 176
	return
a:
	dS = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dT = Fn23160(m, c)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto d
	}
	{
		m.ExcTag = u(dS)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
d:
	return
h:
	H = aZ
	goto i
j:
	K = a1
	goto k
l:
	L = bl
	goto m
n:
	N = bn
	goto o
p:
	O = bu
	goto q
r:
	P = bw
	goto s
t:
	Q = bD
	goto u
v:
	R = bF
	goto w
c:
	cr = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < cs {
		goto aw
	}
	ct = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ct)
	a = m.M
aw:
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto a
x:
	T = bN
	goto y
z:
	U = bP
	goto A
b:
	co = i(m.ExcTag)
	d9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < cp {
		goto ax
	}
	cq = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, cq)
	a = m.M
ax:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(d9)
		m.ExcPending = 1
	}
	goto c
B:
	V = bX
	goto C
D:
	W = bZ
	goto E
e:
	cL = i(m.ExcTag)
	eb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < cM {
		goto ay
	}
	cN = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cN)
	a = m.M
ay:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(eb)
		m.ExcPending = 1
	}
	goto a
J:
	Z = B + 4
	goto K
L:
	ab = cG
	goto M
N:
	ac = cI
	goto O
Q:
	ae = e
	goto R
S:
	af = t
	goto T
f:
	de = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	df = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < df {
		goto az
	}
	dg = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, dg)
	a = m.M
az:
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	goto a
W:
	ai = D + 4
	goto X
Y:
	ak = c9
	goto Z
aa:
	al = db
	goto ab
ad:
	an = f
	goto ae
af:
	ao = x
	goto ag
g:
	dH = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < dI {
		goto aA
	}
	dJ = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, dJ)
	a = m.M
aA:
	{
		m.ExcTag = u(dH)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	goto a
aj:
	ar = F + 32
	goto ak
al:
	at = dC
	goto am
an:
	au = dE
	goto ao
aq:
	aw = g
	goto ar
as:
	ax = z
	goto at
}
func Fn51278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, c, D, al, am, E, an, ao, ap, aq, ar, as, F, at, au, av i
	var aw, ax, G, ay, az, aA, aB, H, d, K, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, A, L, e, N, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, C, O, f, P, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, Q, R, g, T, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var V, bi, bj, bk, l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, bA, bB, bC, n, bD, bE, bF, bG, bH, W, bI, bJ i
	var bK, X, bL, bM, o, bN, bO, bP, bQ, bR, Y, bS, bT, bU, Z, bV i
	var bW, bX, aa, bY, bZ, b0, x, b1, b2, b3, b4, h, ab, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, q, r, ce, cf, cg, ch, ci, ac, cj, ck i
	var cl, ad, cm, cn, s, co, cp, cq, cr, cs, ae, ct, cu, cv, af, cw i
	var cx, t, cy, cz, cA, cB, cC, ag, cD, cE, cF, ah, cG, cH, ai, w i
	var cI, cJ, cK, cL, cM, aj, cN, cO, cP, y, cQ, cR, z i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 j
	var c8, c9, da, db, dc, dd, de, df, dg, dh j
	_ = bp
	ak = m.G0
	c = ak - 32
	m.G0 = c
	D = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	cS = m.T0[ao].(func(*base.Module, i) j)(m, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if base.I32_wrap_i64(cS) != 1 {
		z = D
		goto c
	}
	aq = Fn48760(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		z = D
		goto c
	}
	Fn47992(m, c+20, l1, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = l0 + 148
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if -1 < at {
		goto o
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, au)
	a = m.M
o:
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = cT
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 4))) = av
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 24, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	cU = m.T0[az].(func(*base.Module, i) j)(m, G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = u(cU)
	aB = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if K == 0 {
		goto p
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aC&aD == 0 {
		goto d
	}
i:
	A = H
	L = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = L
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 68, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if N == 0 {
		goto r
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aN&aO == 0 {
		goto e
	}
j:
	C = A
	O = 0
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = O
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if P == 0 {
		goto t
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aY&aZ == 0 {
		goto f
	}
k:
	Q = C
	R = 0
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = R
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 84, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if T == 0 {
		goto v
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if a9&ba == 0 {
		goto g
	}
l:
	V = 0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = V
	cZ = Fn48554(m, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+128)) = cZ
	c0 = Fn47993(m, l1, 7)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = c0
	c1 = Fn47993(m, l1, 13)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = c1
	l = Fn11138(m, c+8, 9359917)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 11, l)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto m
	}
	bn = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 236, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto x
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bx {
		goto y
	}
	by = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, by)
	a = m.M
y:
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bz {
		goto z
	}
	bA = *I(p.Add(a, u(l)))
	Fn9058(m, bA)
	a = m.M
z:
	bB = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if bB != 0 {
		goto A
	}
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(bC) < 80021 {
		goto n
	}
A:
	n = Fn11138(m, c+8, 9359917)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 35, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto B
	}
	W = l0 + 196
	bI = i(*S(p.Add(a, v(u(l0))+207)))
	if -1 < bI {
		goto C
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, bJ)
	a = m.M
C:
	c5 = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = c5
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 4))) = bK
	X = 0
	*B(p.Add(a, v(u(c))+20)) = b(X)
	*B(p.Add(a, v(u(c))+31)) = b(X)
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bL {
		goto D
	}
	bM = *I(p.Add(a, u(n)))
	Fn9058(m, bM)
	a = m.M
D:
	o = Fn11138(m, c+8, 9359917)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 36, o)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto E
	}
	Y = l0 + 208
	bS = i(*S(p.Add(a, v(u(l0))+219)))
	if -1 < bS {
		goto F
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, bT)
	a = m.M
F:
	c7 = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = c7
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 4))) = bU
	Z = 0
	*B(p.Add(a, v(u(c))+20)) = b(Z)
	*B(p.Add(a, v(u(c))+31)) = b(Z)
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bV {
		goto n
	}
	bW = *I(p.Add(a, u(o)))
	Fn9058(m, bW)
	a = m.M
n:
	Fn47992(m, c+20, l1, 4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = l0 + 136
	bY = i(*S(p.Add(a, v(u(l0))+147)))
	if -1 < bY {
		goto G
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, bZ)
	a = m.M
G:
	c8 = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = c8
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 4))) = b0
	x = 0
	b1 = i(*B(p.Add(a, k[33])))
	if b1 != 0 {
		goto H
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(b2) < 80013 {
		q = x
		goto b
	}
H:
	b3 = *I(p.Add(a, u(l1)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 136, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ab == 0 {
		goto I
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if b5&b6 == 0 {
		goto h
	}
	q = x
b:
	*I(p.Add(a, v(u(l0))+160)) = q
	r = Fn11138(m, c+8, 9359917)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 15, r)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto J
	}
	ac = l0 + 232
	cj = i(*S(p.Add(a, v(u(l0))+243)))
	if -1 < cj {
		goto K
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn9058(m, ck)
	a = m.M
K:
	db = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = db
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 4))) = cl
	ad = 0
	*B(p.Add(a, v(u(c))+20)) = b(ad)
	*B(p.Add(a, v(u(c))+31)) = b(ad)
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < cm {
		goto L
	}
	cn = *I(p.Add(a, u(r)))
	Fn9058(m, cn)
	a = m.M
L:
	s = Fn11138(m, c+8, 9359917)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 16, s)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto M
	}
	ae = l0 + 244
	ct = i(*S(p.Add(a, v(u(l0))+255)))
	if -1 < ct {
		goto N
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn9058(m, cu)
	a = m.M
N:
	dd = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = dd
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 4))) = cv
	af = 0
	*B(p.Add(a, v(u(c))+20)) = b(af)
	*B(p.Add(a, v(u(c))+31)) = b(af)
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < cw {
		goto O
	}
	cx = *I(p.Add(a, u(s)))
	Fn9058(m, cx)
	a = m.M
O:
	t = Fn11138(m, c+8, 9359917)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 19, t)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto P
	}
	ag = l0 + 264
	cD = i(*S(p.Add(a, v(u(l0))+275)))
	if -1 < cD {
		goto Q
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	Fn9058(m, cE)
	a = m.M
Q:
	df = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = df
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 4))) = cF
	ah = 0
	*B(p.Add(a, v(u(c))+20)) = b(ah)
	*B(p.Add(a, v(u(c))+31)) = b(ah)
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < cG {
		goto R
	}
	cH = *I(p.Add(a, u(t)))
	Fn9058(m, cH)
	a = m.M
R:
	ai = 20
	w = Fn11138(m, c+8, 9359917)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn48761(m, c+ai, l1, ai, w)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto S
	}
	aj = l0 + 276
	cN = i(*S(p.Add(a, v(u(l0))+287)))
	if -1 < cN {
		goto T
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	Fn9058(m, cO)
	a = m.M
T:
	dh = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = dh
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 4))) = cP
	y = 0
	*B(p.Add(a, v(u(c))+20)) = b(y)
	*B(p.Add(a, v(u(c))+31)) = b(y)
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cQ {
		z = y
		goto c
	}
	cR = *I(p.Add(a, u(w)))
	Fn9058(m, cR)
	a = m.M
	z = y
c:
	m.G0 = c + 32
	return z
a:
	return 0
d:
	aI = *I(p.Add(a, u(d)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 52, 4)))
	cV = m.T0[aJ].(func(*base.Module, i) j)(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	A = aM
	L = base.I32_wrap_i64(cV)
	goto q
p:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aE != 1 {
		goto U
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if aF != 0 {
		goto i
	}
	goto d
U:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 1690, 1))))
	if aH != 0 {
		goto i
	}
	goto d
e:
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 52, 4)))
	cW = m.T0[aU].(func(*base.Module, i) j)(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 4)))
	C = aX
	O = base.I32_wrap_i64(cW)
	goto s
r:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if aP != 1 {
		goto V
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if aQ != 0 {
		goto j
	}
	goto e
V:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 1690, 1))))
	if aS != 0 {
		goto j
	}
	goto e
f:
	a4 = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 52, 4)))
	cX = m.T0[a5].(func(*base.Module, i) j)(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 48, 4)))
	Q = a8
	R = base.I32_wrap_i64(cX)
	goto u
t:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if a0 != 1 {
		goto W
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if a1 != 0 {
		goto k
	}
	goto f
W:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 1690, 1))))
	if a3 != 0 {
		goto k
	}
	goto f
g:
	bf = *I(p.Add(a, u(g)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 52, 4)))
	cY = m.T0[bg].(func(*base.Module, i) j)(m, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = base.I32_wrap_i64(cY)
	goto w
v:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bb != 1 {
		goto X
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))))
	if bc != 0 {
		goto l
	}
	goto g
X:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 1690, 1))))
	if be != 0 {
		goto l
	}
	goto g
m:
	bu = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bv {
		goto Y
	}
	bw = *I(p.Add(a, u(l)))
	Fn9058(m, bw)
	a = m.M
Y:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
x:
	br = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bs {
		goto Z
	}
	bt = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bt)
	a = m.M
Z:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto m
B:
	bF = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bG {
		goto aa
	}
	bH = *I(p.Add(a, u(n)))
	Fn9058(m, bH)
	a = m.M
aa:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
E:
	bP = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bQ {
		goto ab
	}
	bR = *I(p.Add(a, u(o)))
	Fn9058(m, bR)
	a = m.M
ab:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
h:
	cb = *I(p.Add(a, u(h)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 52, 4)))
	c9 = m.T0[cc].(func(*base.Module, i) j)(m, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	q = base.I32_wrap_i64(c9)
	goto b
I:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if b7 != 1 {
		goto ac
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))))
	if b8 == 0 {
		goto h
	}
	q = x
	goto b
ac:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 1690, 1))))
	if ca != 0 {
		q = x
		goto b
	}
	goto h
J:
	cg = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < ch {
		goto ad
	}
	ci = *I(p.Add(a, u(r)))
	Fn9058(m, ci)
	a = m.M
ad:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
M:
	cq = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < cr {
		goto ae
	}
	cs = *I(p.Add(a, u(s)))
	Fn9058(m, cs)
	a = m.M
ae:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto a
P:
	cA = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < cB {
		goto af
	}
	cC = *I(p.Add(a, u(t)))
	Fn9058(m, cC)
	a = m.M
af:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
S:
	cK = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cL {
		goto ag
	}
	cM = *I(p.Add(a, u(w)))
	Fn9058(m, cM)
	a = m.M
ag:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn53380(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, c, a0, d, a1, a2, y, a3, l, a4, a5, F, a6, R, a7, a8 i
	var ac, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, G, z, ad, S, bj i
	var ae, af, T, ag, ah, ai, bk, bl, aj, A, e, V, bm, bn, bo, bp i
	var bq, br, bs, bt, bu, bv, ak, al, bw, f, am, W, C, bx, an, ao i
	var ap, aq, by, ar, X, as, bz, bA, at, au, av, aw, ax, D, bB, bC i
	var bD, ay, bE, K, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, E, bS, bT, bU, az, bV, L, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, b5, b6, b7, b8, b9, q, ca, n, cb, cc, cd, ce, cf, cg, ch i
	var aA, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, r, aB, ct, aC i
	var aD, aE, aF, cu, aG, Y, aH, cv, aI, cw, cx, cy, aJ, cz, cA, s i
	var cB, g, cC, cD, aK, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO i
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, Z i
	var c4, aL, aa, N, O, P, t, w, x, aM, c5, aN, aO, aP, c6, c7 i
	var c8, c9, da, aQ, db, dc, dd, aR, de, df, ab, aS, aT, dg, dh, aU i
	var aV, aW, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv i
	var dw, dx, dy, dz, dA, dB, Q i
	var dC, aX, dD, o, dE, dF, dG, dH, aY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a4, a7, ba, bc, bf, br, bC, bF, bH, bJ, bL, bN, bQ, bT, bW, bY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b0, b2, b4, b7, cb, ce, cg, cj, cl, cn, cp, cr, cC, cF, cH, cL
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cP, cR, cV, cZ, c1, dc, dm, dq, ds, du, dx, dA, dE
	aZ = m.G0
	c = aZ - 544
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if a0 == 1 {
		goto m
	}
	d = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 14862276, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a2
	y = Fn9209(m, a1, 67108864, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = y
	l = l0 + 4
	if y != -1 {
		goto n
	}
	a4 = Fn57611(m, 1, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = Fn52838(m, c+336, 2, 12093)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150336
	R = F + 4
	a7 = Fn9639(m, R, 1496506, 13)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a9 = Fn9478(m, ac)
	a = m.M
	ba = Fn9639(m, R, ac, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bc = Fn9639(m, R, 1015733, 61)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	dA = Fn59015(m, F)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Q = 11
g:
	m.G0 = c + 544
	return Q
h:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = V
	*J(p.Add(a, v(u(c))+532)) = 0
	*I(p.Add(a, v(u(c))+516)) = V
	*B(p.Add(a, v(u(c))+512)) = b(V)
	*J(p.Add(a, v(u(c))+504)) = 4294967808
	bm = *I(p.Add(a, v(u(l0))+4))
	bn = *I(p.Add(a, v(u(l0))+12))
	bo = Fn57618(m, c+504, bm, bn, e, z)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 10 {
		goto o
	}
	bq = *I(p.Add(a, v(u(l0))+12))
	br = Fn57604(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+54)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+55)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+57)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 1))))
	al = Fn53292(m, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = c + 496
	am = 16
	W = ak << 8
	C = bv | (bu<<(uint(am)%32) | bt<<24) | W
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+502)), 0, 1))))
	an = i(u(C)>>6) & 15
	if an != 0 {
		goto p
	}
	ao = 16384
q:
	ap = ao & 130560
	aq = bx<<(uint(am)%32)&-131072 | ap
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ar = i(u(C)>>1) & 15
	if ar != 0 {
		goto r
	}
	X = aq & 16645632
	as = ap
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(X)
	bz = i(u(X) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+502)), 0, 1))) = b(bz)
	*I(p.Add(a, u(f))) = as | by&-131072
	bA = *I(p.Add(a, u(f)))
	at = bA & 131071
	au = ak & 64
	if au != 0 {
		goto t
	}
	av = 4
u:
	aw = at * av
	if v(base.I64_extend_i32_u(aw)) <= v(o) {
		goto j
	}
	if au == 0 {
		goto v
	}
	ax = at * 6
	if v(base.I64_extend_i32_u(ax)) <= v(o) {
		goto j
	}
	D = Fn52838(m, c+336, 1, 12094)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150416
	bC = Fn9639(m, D+4, 1522459, 28)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	ay = Fn53084(m, D, l)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	K = ay + 4
	bF = Fn9639(m, K, 1509986, 9)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bH = Fn8127(m, K, o)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	bJ = Fn9639(m, K, 1511513, 21)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	bL = Fn8123(m, K, ax)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = Fn53381(m, ay, 1508999)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	dx = Fn59015(m, D)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn58989(m, 0, 512239, 2536)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = 0
	A = *I(p.Add(a, v(u(c))+336))
	if A == aj {
		e = aj
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4))) = A - S
	e = A
	goto h
m:
	Fn58989(m, 293589, 512239, 2454)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	aX = 0
	dD = Fn9101(m, y, aX, 1)
	a = m.M
	o = Fn9101(m, y, aX, 2)
	a = m.M
	dE = Fn9101(m, y, dD, 0)
	a = m.M
	if o == -1 {
		goto x
	}
	bh = 0
	bi = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	G = *I(p.Add(a, k[34]))
	z = G << (uint(bi) % 32)
	ad = i(j(z) + j(G))
	S = Fn9055(m, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if S == 0 {
		e = bh
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 4))) = S + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 4))) = ad + -1
	ae = c + 336
	af = c + 504
	T = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if u(T) < u(z) {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ah = (ag + G + -1) & (0 - G)
	ai = ah - ag
	if u(T-z) < u(ai) {
		goto k
	}
	*I(p.Add(a, u(ae))) = ah
	*I(p.Add(a, u(af))) = T - ai
k:
	goto w
f:
	be = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = Fn59015(m, F)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto a
x:
	Fn58989(m, 1075812, 512239, 2476)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	du = Fn59015(m, E)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn58989(m, 0, 512239, 2544)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ds = Fn59017(m, q)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dq = Fn59017(m, cX)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 1465372, 512239, 2608)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*I(p.Add(a, v(u(c))+320)) = aa
	*J(p.Add(a, v(u(c))+336)) = base.I64_extend_i32_u(C)
	dk = Fn53385(m, c+160, c+320, l, c+336)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn59015(m, dk)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn58989(m, 0, 512239, 2587)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 795263, 512239, 2501)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if al == b9 {
		goto D
	}
	q = Fn52838(m, c+336, 1, 12095)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 156, 4))) = 2549
	*I(p.Add(a, v(u(q))+152)) = 512239
	*I(p.Add(a, u(q))) = 11200404
	n = q + 4
	cb = Fn9639(m, n, 1513337, 17)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto d
	}
	cd = *I(p.Add(a, v(u(d))+20))
	ce = Fn8119(m, n, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto d
	}
	cg = Fn9639(m, n, 1522373, 36)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ci = Fn9478(m, aA)
	a = m.M
	cj = Fn9639(m, n, aA, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto d
	}
	cl = Fn9639(m, n, 1512837, 7)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	cn = Fn8119(m, n, al)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto d
	}
	cp = Fn9639(m, n, 1508999, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	goto z
p:
	ao = i(512) << (uint(an) % 32)
	goto q
r:
	X = aq | 131072
	as = i(512) << (uint(ar) % 32) & 130048
	goto s
t:
	av = 7
	goto u
v:
	E = Fn52838(m, c+336, 1, 12094)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150416
	bT = Fn9639(m, E+4, 1522459, 28)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	az = Fn53084(m, E, l)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto e
	}
	L = az + 4
	bW = Fn9639(m, L, 1509986, 9)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	bY = Fn8127(m, L, o)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	b0 = Fn9639(m, L, 1511513, 21)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	b2 = Fn8123(m, L, aw)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	b4 = Fn53381(m, az, 1508999)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	goto y
c:
	bP = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn59015(m, D)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto a
e:
	b6 = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = Fn59015(m, E)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
D:
	r = c + 328
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+334)), 0, 1))))
	aC = i(u(aB)>>6) & 15
	if aC != 0 {
		goto E
	}
	aD = 16384
F:
	aE = aD & 130560
	aF = ct<<16&-131072 | aE
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aG = i(u(aB)>>1) & 15
	if aG != 0 {
		goto G
	}
	Y = aF & 16645632
	aH = aE
H:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(Y)
	cv = i(u(Y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+334)), 0, 1))) = b(cv)
	*I(p.Add(a, u(r))) = aH | cu&-131072
	aI = *I(p.Add(a, u(f)))
	cw = *I(p.Add(a, u(r)))
	if (aI^cw)&131071 != 0 {
		goto I
	}
	cx = i(*H(p.Add(a, v(u(f))+4)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+502)), 0, 1))))
	aJ = 16
	cz = i(*H(p.Add(a, v(u(r))+4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+334)), 0, 1))))
	if (cx|cy<<(uint(aJ)%32)^(cz|cA<<(uint(aJ)%32)))&262143 == 0 {
		goto J
	}
I:
	s = Fn52838(m, c+336, 1, 12096)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4))) = 2559
	*I(p.Add(a, v(u(s))+152)) = 512239
	*I(p.Add(a, u(s))) = 11200404
	g = s + 4
	cC = Fn9639(m, g, 1522559, 16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cE = Fn9478(m, aK)
	a = m.M
	cF = Fn9639(m, g, aK, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	cH = Fn9639(m, g, 1520761, 15)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	cJ = Fn53382(m, s, f)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = Fn9639(m, g, 1018524, 8)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+320)) = base.I64_extend_i32_u(C)
	cN = Fn53383(m, cJ, c+320)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = Fn9639(m, g, 113780, 33)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	cR = Fn9639(m, g, 1520856, 11)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = Fn53382(m, cN, r)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	cV = Fn9639(m, g, 1018524, 8)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	dH = j(*U(p.Add(a, v(u(d))+112)))
	*J(p.Add(a, v(u(c))+312)) = dH
	cX = Fn53383(m, cT, c+312)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	cZ = Fn9639(m, g, 1508699, 2)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto A
d:
	m.ExcPending = 0
	m.G0 = c
	cr = Fn59017(m, q)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = i(512) << (uint(aC) % 32)
	goto F
G:
	Y = aF | 131072
	aH = i(512) << (uint(aG) % 32) & 130048
	goto H
J:
	c3 = *I(p.Add(a, v(u(d))+112))
	Z = c3&-16385 | W&16384
	*I(p.Add(a, v(u(d))+112)) = Z
	c4 = i(*B(p.Add(a, k[35])))
	if c4 != 1 {
		aa = Z
		goto K
	}
	aL = Z&-8193 | W&8192
	*I(p.Add(a, v(u(d))+112)) = aL
	aa = aL
K:
	if aa != C {
		goto C
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e+50)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 62, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+46)), 0, 4)))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, v(u(d))+92)) = P<<(uint(t)%32) | P&w<<(uint(x)%32) | (i(u(P)>>(uint(x)%32))&w | i(u(P)>>(uint(t)%32)))
	*I(p.Add(a, v(u(d))+108)) = N<<(uint(t)%32) | N&w<<(uint(x)%32) | (i(u(N)>>(uint(x)%32))&w | i(u(N)>>(uint(t)%32)))
	aM = O<<(uint(t)%32) | O&w<<(uint(x)%32) | (i(u(O)>>(uint(x)%32))&w | i(u(O)>>(uint(t)%32)))
	if aM == -1 {
		goto B
	}
	*I(p.Add(a, v(u(d))+104)) = aM
	c5 = i(*B(p.Add(a, k[35])))
	if c5 != 1 {
		goto l
	}
	aN = e + aI&131071
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 2))))
	aP = 8
	switch (aO<<(uint(aP)%32)|i(u(aO)>>(uint(aP)%32)))&65535 + -14 {
	case 0, 2:
		goto L
	default:
	}
l:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-c7)
	a = m.M
	c8 = i(*B(p.Add(a, v(u(d))+113)))
	if c8&32 == 0 {
		goto i
	}
	c9 = i(*B(p.Add(a, k[35])))
	if c9 != 0 {
		goto i
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
	if da == 1 {
		goto i
	}
	aQ = Fn53384(m, c+8, 1, 12098, l)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = 11150416
	dc = Fn59015(m, aQ)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Q = 11
	goto g
b:
	m.ExcPending = 0
	m.G0 = c
	c1 = Fn59017(m, s)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 27, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 209, 1))) = b(c6)
	goto l
i:
	aR = 10
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if de != 0 {
		Q = aR
		goto g
	}
	df = 0
	ab = *I(p.Add(a, k[34]))
	if u(ab) < 32769 {
		goto M
	}
	aS = 4194304
N:
	if u(ab) < 16385 {
		goto O
	}
	aT = aS
P:
	dg = base.I32_div_u_s(aT, ab)
	dh = *I(p.Add(a, u(f)))
	aU = dh & 131071
	aV = dg * aU
	if v(o) < v(base.I64_extend_i32_u(aV)) {
		goto Q
	}
	aY = base.I64_extend_i32_u(df - aV)
R:
	aW = base.I32_div_u_s(base.I32_wrap_i64(aY&o), aU)
	*I(p.Add(a, v(u(l0))+24)) = aW
	di = *I(p.Add(a, v(u(d))+88))
	*I(p.Add(a, v(u(d))+88)) = di + aW
	Q = aR
	goto g
M:
	aS = 2097152
	goto N
O:
	aT = 1048576
	goto P
Q:
	aY = 4294967295
	goto R
}
func Fn54869(m *base.Module, l0 int32) int32 {
	a := m.M
	var af, aM, ag, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	var aX, c, K, d, w, e, L, ah, N, O, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, ai, P, bc, aj, ak, al, Q, am i
	var an, ao, ap, q, f, l, o, bd, R, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, x, br, bs, r, bt, bu, bv, bw, bx, by i
	var bz, bA, S, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, T, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, bU, aq, bV, bW, ar, as, bX, bY, y i
	var at, bZ, U, au, b0, av, b1, b2, V, z, aw, ax, ay, s, W, b3 i
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, az, g, aA, aB, aC, X, Y, n, cl, aD, cm, cn, aE, co, aF i
	var cp, cq, Z, cr, aG, cs, ct, cu, cv, t, cw, cx, A, cy, k, aa i
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO i
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, C, c0, aH, c1, c2 i
	var c3, c4, c5, c6, c7, c8, aI, ab, ac, c9, ad, aJ, da, D, db, dc i
	var E, dd, de, df, dg, dh, F, di, dj, G, dk, ae, dl, dm, aK, dn i
	var do, dp, dq, dr, ds, dt, du, dv, dw, aL i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, aZ, a1, a3, a5, a8, ba, bf, bh, bj, bm, bp, bu, bC, bE, bG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, bM, bO, bR, b4, b6, b8, ca, cc, ce, ch, cj, cs, cu, cw, cA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cD, cF, cI, cK, cM, cO, cQ, cS, cV, cX, c1, c4, c7, df, dl, do
	_, _, _ = dq, dt, dv
	af = 0
	aX = m.G0
	c = aX - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aM = Fn9101(m, K, af, 1)
	a = m.M
	ag = Fn9101(m, K, af, 2)
	a = m.M
	aN = Fn9101(m, K, aM, 0)
	a = m.M
	if ag == -1 {
		goto u
	}
	d = c + 76
	w = c + 64
	e = 1024
v:
	if 65536 < u(e) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	L = e << 6
	ah = 65
w:
	N = ah + -1
	if v(ag) < v(base.I64_extend_i32_u(L)) {
		L = L - e
		ah = N
		goto w
	}
	O = Fn52838(m, c+72, 3, 12230)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150376
	aZ = Fn9639(m, d, 1027718, 10)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	a1 = Fn8119(m, d, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	a3 = Fn9639(m, d, 1027672, 19)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a5 = Fn8123(m, d, N)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	ba = Fn59015(m, O)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = 0
	P = Fn9055(m, 66048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if P == 0 {
		f = ai
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = P + 1
	*I(p.Add(a, v(u(c))+20)) = 66047
	aj = 65536
	ak = c + 72
	al = c + 20
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if u(Q) < u(aj) {
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	an = (am + 511) & -512
	ao = an - am
	if u(Q-aj) < u(ao) {
		goto m
	}
	*I(p.Add(a, u(ak))) = an
	*I(p.Add(a, u(al))) = Q - ao
m:
	ap = 0
	q = *I(p.Add(a, v(u(c))+72))
	if q == ap {
		f = ap
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q+-8)), 0, 4))) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4))) = q - P
	f = q
l:
	l = ai
	o = 0
x:
	if u(o) < u(N) {
		goto y
	}
	if f == 0 {
		goto z
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	Fn9058(m, f-bd)
	a = m.M
z:
	R = Fn52838(m, c+72, 3, 12234)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150376
	bf = Fn9639(m, d, 1543238, 11)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	bh = Fn8119(m, d, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	bj = Fn9639(m, d, 1026917, 26)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	bl = *I(p.Add(a, v(u(c))+68))
	bm = Fn8123(m, d, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto f
	}
	cw = Fn59015(m, R)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	A = 0
A:
	if 3 < u(A) {
		goto B
	}
	cy = *I(p.Add(a, v(u(c))+60))
	k = cy
n:
	if k == w {
		goto C
	}
	aa = Fn52838(m, c+72, 3, 12235)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150376
	cA = Fn9639(m, d, 1028134, 9)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	cD = Fn8119(m, d, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = Fn9639(m, d, 1546812, 27)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	cI = Fn8123(m, d, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	cK = Fn9639(m, d, 1089853, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	cM = Fn8123(m, d, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	cO = Fn9639(m, d, 1476966, 2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = Fn8119(m, d, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = Fn9639(m, d, 1475708, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	cX = Fn59015(m, aa)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, v(u(k))+20))
	if cZ != l-A {
		goto D
	}
	C = Fn52838(m, c+72, 3, 12236)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150376
	aH = C + 4
	c1 = Fn9639(m, aH, 1028010, 13)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto o
	}
	c3 = *I(p.Add(a, v(u(k))+16))
	c4 = Fn8119(m, aH, c3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto o
	}
	df = Fn59015(m, C)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	dh = *I(p.Add(a, v(u(k))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = dh
	F = *I(p.Add(a, v(u(c))+64))
	if F == 0 {
		goto E
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn54871(m, di)
	a = m.M
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn54871(m, dj)
	a = m.M
	Fn9058(m, F)
	a = m.M
E:
	aL = 10
F:
	m.G0 = c + 224
	return aL
k:
	aL = 39
	goto F
u:
	G = Fn52838(m, c+72, 1, 12229)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150416
	ae = G + 4
	dl = Fn9639(m, ae, 1497224, 37)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto i
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	dn = Fn9478(m, aK)
	a = m.M
	do = Fn9639(m, ae, aK, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto i
	}
	dq = Fn9639(m, ae, 1498852, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto i
	}
	dv = Fn59015(m, G)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	goto k
B:
	E = *I(p.Add(a, v(u(c))+64))
	if E == 0 {
		goto G
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn54871(m, dd)
	a = m.M
	de = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn54871(m, de)
	a = m.M
	Fn9058(m, E)
	a = m.M
G:
	e = e << 1
	goto v
a:
	da = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if D == 0 {
		goto H
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn54871(m, db)
	a = m.M
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn54871(m, dc)
	a = m.M
	Fn9058(m, D)
	a = m.M
H:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
c:
	return 0
e:
	a7 = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn59015(m, O)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
y:
	x = 0
	*I(p.Add(a, v(u(c))+56)) = x
	*J(p.Add(a, v(u(c))+48)) = 0
	*I(p.Add(a, v(u(c))+32)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	*J(p.Add(a, v(u(c))+20)) = 4294967808
	br = *I(p.Add(a, v(u(l0))+4))
	bs = *I(p.Add(a, v(u(l0))+8))
	r = Fn57617(m, c+20, br, bs, f, base.I64_extend_i32_u(o*e), e, x, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = base.B2i32(r == 105)
	if r == 105 {
		goto g
	}
	if r == 10 {
		goto g
	}
	if r != 101 {
		goto I
	}
	bv = Fn57581(m, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == -1 {
		goto g
	}
	bx = *I(p.Add(a, v(u(l0))+4))
	by = *I(p.Add(a, v(u(l0))+8))
	bz = Fn57617(m, c+20, bx, by, f, base.I64_extend_i32_u(e), 65536, 0, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 10 {
		goto g
	}
	S = Fn52838(m, c+72, 3, 12231)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 11150376
	bC = Fn9639(m, d, 1547442, 11)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto j
	}
	bE = Fn9639(m, d, 1027530, 8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto j
	}
	bG = Fn8123(m, d, o)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto j
	}
	cu = Fn59015(m, S)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	t = l
h:
	l = t
	o = o + 1
	goto x
f:
	bo = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn59015(m, R)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
J:
	cs = Fn59015(m, T)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	t = l
	goto h
g:
	bT = 0
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if e != bU&131071 {
		ar = bT
		goto K
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(aq)
	*I(p.Add(a, v(u(c))+84)) = 18514668
	*I(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(aq)
	*I(p.Add(a, v(u(c))+72)) = 11152092
	bV = Fn59031(m, c+72)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ar = bV ^ 1
K:
	if r == 105 {
		goto L
	}
	as = 0
	bX = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	y = (bX | bY<<16) & 131071
	if 16384 < u(y) {
		V = as
		goto p
	}
	if u(y) < u(e) {
		V = as
		goto p
	}
	at = c + 18
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if y != 0 {
		goto M
	}
	U = 147456
N:
	*H(p.Add(a, v(u(c))+16)) = h(U)
	au = 16
	b0 = i(u(bZ<<(uint(au)%32)&16515072|U) >> (uint(au) % 32))
	*B(p.Add(a, u(at))) = b(b0)
	*I(p.Add(a, v(u(c))+12)) = e
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(av)
	*I(p.Add(a, v(u(c))+80)) = f
	*B(p.Add(a, v(u(c))+76)) = b(av)
	*I(p.Add(a, v(u(c))+72)) = 11152092
	*I(p.Add(a, v(u(c))+84)) = c + 12
	b1 = Fn59031(m, c+72)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	V = b1 ^ 1
p:
	if ar|V != 1 {
		t = l
		goto h
	}
L:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 34, 4)))
	aw = 24
	ax = 65280
	ay = 8
	s = z<<(uint(aw)%32) | z&ax<<(uint(ay)%32) | (i(u(z)>>(uint(ay)%32))&ax | i(u(z)>>(uint(aw)%32)))
	if s == 0 {
		t = l
		goto h
	}
	W = Fn52838(m, c+72, 3, 12233)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 11150376
	b4 = Fn9639(m, d, 1028024, 13)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	b6 = Fn8119(m, d, s)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	b8 = Fn9639(m, d, 1027529, 9)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	ca = Fn8123(m, d, o)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	cc = Fn9639(m, d, 1027706, 11)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	ce = Fn8119(m, d, e)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto d
	}
	cj = Fn59015(m, W)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+64))
	if az == 0 {
		X = w
		Y = w
		goto q
	}
	g = az
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(aA) <= u(s) {
		goto O
	}
	aB = *I(p.Add(a, u(g)))
	if aB != 0 {
		g = aB
		goto r
	}
	X = g
	Y = g
q:
	n = Fn9055(m, 24)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if n != 0 {
		goto P
	}
	aD = Fn9036(m, 4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 9706628
	Fn9040(m, aD, 9706744, 3542)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	T = Fn52838(m, c+72, 3, 12232)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 11150376
	bM = Fn9639(m, d, 1027508, 19)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto s
	}
	bO = Fn8123(m, d, o)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto s
	}
	goto J
j:
	bI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn59015(m, S)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
s:
	bQ = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = Fn59015(m, T)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
M:
	U = y | 131072
	goto N
d:
	cg = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = Fn59015(m, W)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
t:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	aG = 1
	*I(p.Add(a, v(u(Z))+20)) = cr + aG
	t = l + aG
	goto h
Q:
	X = g
	Y = g + 4
	goto q
O:
	if !(u(aA) < u(s)) {
		Z = g
		goto t
	}
	aC = *I(p.Add(a, v(u(g))+4))
	if aC != 0 {
		g = aC
		goto r
	}
	goto Q
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = n
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = aE
	*I(p.Add(a, v(u(n))+16)) = s
	*I(p.Add(a, v(u(n))+8)) = X
	co = *I(p.Add(a, v(u(c))+60))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if aF == aE {
		goto R
	}
	*I(p.Add(a, v(u(c))+60)) = aF
R:
	cp = *I(p.Add(a, v(u(c))+64))
	Fn13373(m, cp, n)
	a = m.M
	cq = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+68)) = cq + 1
	Z = n
	goto t
C:
	A = A + 1
	goto A
b:
	cU = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = Fn59015(m, aa)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
D:
	aI = *I(p.Add(a, v(u(k))+4))
	if aI != 0 {
		goto S
	}
	ab = k
T:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if base.B2i32(ab == c9) == 0 {
		ab = ac
		goto T
	}
	k = ac
	goto n
o:
	c6 = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c7 = Fn59015(m, C)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
S:
	ad = aI
U:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if aJ != 0 {
		ad = aJ
		goto U
	}
	k = ad
	goto n
i:
	ds = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = Fn59015(m, G)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
}
func Fn55709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, c, Q, R, d, al, a9, ba, bb, bc, am, bd, be, bf, bg, an i
	var bh, bi, ao, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, X, Y, bt i
	var bu, bv, bw, bx, Z, by, r, s, ap, bz, g, aq, ar, bA, bB, as i
	var at, n, aa, bC, au, bD, av, t, aw, bE, ax, bF, S, bG, C, h i
	var w, bH, ay, bI, bJ, az, bK, aA, bL, bM, aB, ab, aC, bN, D, E i
	var T, bO, bP, bQ, bR, aD, bS, bT, bU, aE, bV, bW, bX, bY, aF, bZ i
	var b0, b1, b2, aG, b3, aH, b4, b5, b6, ac, b7, b8, ad, b9, ca, l i
	var cb, cc, aI, cd, ce, aJ, cf, F, cg, aK, x, ch, ci, cj, ck, cl i
	var cm, cn, co, ae, cp, cq, aL, cr, cs, ct, cu, aM, aN, cv, cw, cx i
	var aO, cy, cz, cA, cB, af, cC, cD, aP, cE, cF, cG, cH, aQ, cI, cJ i
	var cK, ag, cL, cM, cN, aR, cO, cP, cQ, cR, aS, o, cS, aT, cT, V i
	var ah, ai, aU, aV, cU, cV, cW, cX, G, aW, cY, aX, cZ, aY, c0, aZ i
	var c1, y, z, e, f, c2, c3, q, c4, c5, c6, W, aj, c7, c8, c9 i
	var da, db, dc, dd, de, df, dg, a0, dh, a1, di, a2, dj, dk, dl, dm i
	var dn, do, dp, A, H, K, dq, dr, ds, L, dt, du, N i
	var dv, dw, O, a3, a4, ak, dx, a5, a6, dy, a7, dz, dA, P j
	_, _, _, _, _, _, _, _, _ = bK, cp, cV, c8, da, dc, df, do, dt
	a8 = m.G0
	c = a8 - 288
	m.G0 = c
	Q = l0 + 180
	R = l0 + l1*52
	d = R + 248
	al = Fn55554(m, Q, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if al != 0 {
		N = al
		goto e
	}
	ba = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))) = b(ba)
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(R+256)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 4))) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = 8589934616
	bc = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(c))+128)) = bc
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 8))) = dv
	am = R + 264
	Fn55514(m, c+128, am, c+72, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	*I(p.Add(a, v(u(l2))+40)) = bg
	an = 0
	bh = *I(p.Add(a, u(l2)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	ao = m.T0[bi].(func(*base.Module, i, i, i) i)(m, l2, an, an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ao != 0 {
		N = ao
		goto e
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 37, 1))))
	if bk != 1 {
		goto h
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6933, 1))))
	if bl != 1 {
		goto u
	}
	bm = 0
	*B(p.Add(a, v(u(l0))+v(k[36]))) = b(bm)
	bn = Fn55704(m, l0, d, l2, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	X = bn
v:
	if X != 0 {
		N = X
		goto e
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	bt = *I(p.Add(a, v(u(l2))+12))
	Fn55625(m, Y, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 88, 4)))
	dw = Fn7923(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l0))+v(k[37])))
	if bx == 5 {
		goto w
	}
	Z = c + 132
	by = m.G4
	r = bv
	O = dw
	s = 0
x:
	*I(p.Add(a, v(u(c))+24)) = 0
	ap = Fn55566(m, Q, d, c+28, c+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ap != 0 {
		L = ap
		goto c
	}
	g = *I(p.Add(a, v(u(c))+28))
	if g == 0 {
		goto y
	}
	aq = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+64)) = aq
	ar = 0
	bA = *I(p.Add(a, v(u(d))+4))
	if u(g) < u(bA) {
		as = ar
		goto z
	}
	bB = *I(p.Add(a, v(u(d))+32))
	as = bB
z:
	at = *I(p.Add(a, v(u(l0))+v(k[37])))
	n = *I(p.Add(a, v(u(l0))+v(k[38])))
	aa = Fn55632(m, n, g, aq, as)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = aa
	if aa != 0 {
		goto A
	}
	au = 0
B:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	if bD == 3 {
		goto C
	}
	av = 1
D:
	t = ar
	aw = au
E:
	if at == 3 {
		goto F
	}
	bE = *I(p.Add(a, v(u(c))+60))
	C = bE
	h = aw
G:
	w = i(*B(p.Add(a, v(u(d))+24)))
	if w != 0 {
		goto H
	}
	bH = *I(p.Add(a, v(u(n))+68))
	aA = bH
I:
	switch aA + -2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		D = t
		E = w
	}
f:
	T = *I(p.Add(a, v(u(c))+60))
	bO = i(*B(p.Add(a, v(u(d))+24)))
	if bO != 1 {
		goto L
	}
	bP = 0
	*B(p.Add(a, v(u(c))+59)) = b(bP)
	bQ = *I(p.Add(a, v(u(d))+32))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	if bQ == bR {
		aF = T
		goto l
	}
	aD = Fn55710(m, l0, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aD == 0 {
		goto m
	}
	e = aD
	f = h
b:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	Fn55461(m, Q, e, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	q = e
i:
	c4 = i(*B(p.Add(a, v(u(d))+37)))
	if c4 != 1 {
		A = q
		H = r
		P = O
		K = s
		goto g
	}
	c5 = *I(p.Add(a, v(u(c))+28))
	a7 = Fn7923(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	W = base.I32_div_u_s(c5*100, r)
	if u(s+20) <= u(W) {
		goto M
	}
	if u(W) <= u(s) {
		A = q
		H = r
		P = O
		K = s
		goto g
	}
	if a7-O < 5000000001 {
		A = q
		H = r
		P = O
		K = s
		goto g
	}
M:
	aj = Fn52838(m, c+128, 3, 13458)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150376
	c8 = Fn9639(m, Z, 1538188, 16)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto j
	}
	da = Fn8119(m, Z, W)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto j
	}
	dc = Fn9639(m, Z, 1317484, 12)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto j
	}
	do = Fn59015(m, aj)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	A = q
	H = r
	P = a7
	K = W
g:
	if A != 0 {
		L = A
		goto c
	}
	dq = *I(p.Add(a, v(u(l0))+v(k[37])))
	if dq != 5 {
		r = H
		O = P
		s = K
		goto x
	}
w:
	dr = Fn55710(m, l0, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	N = dr
e:
	m.G0 = c + 288
	return N
a:
	return 0
u:
	bp = *I(p.Add(a, v(u(l0))+v(k[37])))
	if bp != 2 {
		goto h
	}
	bq = i(*B(p.Add(a, v(u(l0))+v(k[39]))))
	if bq&1 != 0 {
		goto h
	}
	br = Fn55706(m, l0, d, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = br
	goto v
c:
	dt = Fn55710(m, l0, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	N = L
	goto e
y:
	a0 = Fn55710(m, l0, d)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if a0 != 0 {
		L = a0
		goto c
	}
	a1 = Fn55704(m, l0, d, l2, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if a1 != 0 {
		L = a1
		goto c
	}
	a2 = Fn55585(m, l0, d, l2, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if a2 != 0 {
		L = a2
		goto c
	}
	dk = *I(p.Add(a, v(u(Y))+88))
	dA = Fn7923(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn55704(m, l0, d, l2, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	A = dm
	H = dk
	P = dA
	K = 0
	goto g
A:
	au = aa + 24
	goto B
C:
	av = 64
	goto D
F:
	ax = 0
	bF = *I(p.Add(a, v(u(c))+64))
	S = Fn55632(m, n, g, bF, ax)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = S
	if S == 0 {
		q = ax
		goto i
	}
	C = S
	h = S + 24
	goto G
k:
	aC = Fn55710(m, l0, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aC != 0 {
		e = aC
		f = h
		goto b
	}
	D = 0
	E = ab
	goto f
H:
	ay = *I(p.Add(a, v(u(n))+68))
	bI = *I(p.Add(a, v(u(d))+32))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 60, 4)))
	if bI == bJ {
		aA = ay
		goto I
	}
	az = 0
	if ay&-2 != 2 {
		ab = az
		goto k
	}
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	ab = az
	goto k
n:
	if aB == 0 {
		D = t
		E = w
		goto f
	}
	if w == 0 {
		D = t
		E = w
		goto f
	}
	if u(t) < u(av) {
		D = t
		E = w
		goto f
	}
	ab = 1
	goto k
K:
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	aB = base.B2i32(bM == 1)
	goto n
J:
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	aB = base.B2i32(u(bL+-1) < 2)
	goto n
l:
	bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aF, i(0), 4)))))
	if 1 < u(bZ+-5) {
		goto N
	}
	b0 = i(*B(p.Add(a, v(u(c))+59)))
	if b0 != 0 {
		goto O
	}
	b1 = Fn55710(m, l0, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ac = b1
P:
	if ac == 0 {
		goto Q
	}
	e = ac
	f = h
	goto b
m:
	bU = *I(p.Add(a, v(u(l0))+v(k[38])))
	aE = Fn55640(m, bU, T, c+59)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aE != 0 {
		e = aE
		f = h
		goto b
	}
	bW = 1
	*B(p.Add(a, v(u(d))+24)) = b(bW)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	*I(p.Add(a, v(u(d))+32)) = bX
	bY = *I(p.Add(a, v(u(c))+60))
	aF = bY
	goto l
L:
	bT = 0
	*B(p.Add(a, v(u(c))+59)) = b(bT)
	goto m
d:
	if y == 0 {
		t = D + 1
		aw = z
		goto E
	}
	e = y
	f = z
	goto b
o:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, v(u(d))+48)) = c1 + F
	y = aZ
	z = l
	goto d
p:
	cI = Fn57616(m, 0, aQ, ak)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto R
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	aS = 128
	o = c + aS
	cS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(cS)
	aT = ag + -120
	if 89 < u(aT) {
		goto S
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aT<<2)), 11141184, 4)))
	V = o
	ah = cT
	ai = 127
T:
	if ai == 0 {
		goto U
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aU)
	aV = 1
	if aU != 0 {
		V = V + aV
		ah = ah + aV
		ai = ai + -1
		goto T
	}
q:
	cW = i(*B(p.Add(a, u(o))))
	if cW == 0 {
		goto V
	}
	cX = Fn9471(m, o, 276951)
	a = m.M
	if cX != 0 {
		goto r
	}
V:
	G = 0
W:
	aW = o + G
	if 127 == G {
		goto X
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[40]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(cY)
	aX = G + 1
	if aX != 14 {
		G = aX
		goto W
	}
r:
	*I(p.Add(a, v(u(c))+8)) = o
	*I(p.Add(a, v(u(c))+4)) = ag
	*I(p.Add(a, u(c))) = cK
	aY = 1024
	Fn52178(m, aY, 0, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	y = aY
	z = l
	goto d
Y:
	cD = *I(p.Add(a, v(u(c))+140))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	if aP == 0 {
		goto Z
	}
	cE = *I(p.Add(a, v(u(c))+128))
	m.T0[aP].(func(*base.Module, i))(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto aa
	}
Z:
	if aN != 0 {
		y = aN
		z = l
		goto d
	}
	cH = *I(p.Add(a, v(u(d))+28))
	aQ = cH
	goto p
Q:
	Fn55628(m, n, g, c+64)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	af = 0
	cC = *I(p.Add(a, v(u(c))+64))
	if cC == af {
		q = af
		goto i
	}
	y = af
	z = h
	goto d
N:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, v(u(c))+52)) = b7
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	*I(p.Add(a, v(u(c))+48)) = b8
	a3 = 0
	*J(p.Add(a, v(u(c))+40)) = a3
	*J(p.Add(a, v(u(c))+32)) = a3
	ad = Fn55623(m, n, g, c+64, c+60, c+40, c+52, c+48, c+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *I(p.Add(a, v(u(c))+60))
	l = ca + 24
	if ad != 0 {
		goto s
	}
	cb = *I(p.Add(a, v(u(c))+64))
	if cb == 0 {
		goto s
	}
	cc = i(*B(p.Add(a, v(u(d))+38)))
	aI = Fn55555(m, Q, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aI != 0 {
		e = aI
		f = l
		goto b
	}
	ce = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(d))+8)) = ce
	*I(p.Add(a, v(u(d))+4)) = g
	if base.B2i32(at != 4)|E != 0 {
		goto ab
	}
	aJ = Fn55708(m, l0, d, l, 1, l2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aJ != 0 {
		e = aJ
		f = l
		goto b
	}
ab:
	F = *I(p.Add(a, v(u(c))+48))
	if F != 0 {
		goto ac
	}
	y = 0
	z = l
	goto d
O:
	base.MemoryCopy(m, c+128, h, i(136))
	aG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = aG
	*I(p.Add(a, v(u(c))+168)) = g
	b3 = 1
	*B(p.Add(a, v(u(c))+150)) = b(b3)
	aH = Fn55708(m, l0, d, c+128, aG, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn55710(m, l0, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aH != 0 {
		e = aH
		f = h
		goto b
	}
	ac = b5
	goto P
s:
	if ad != 0 {
		e = ad
		f = l
		goto b
	}
	q = 0
	goto i
ac:
	cg = *I(p.Add(a, v(u(l0))+v(k[38])))
	aK = *I(p.Add(a, v(u(c))+52))
	a4 = *J(p.Add(a, v(u(c))+32))
	x = *I(p.Add(a, v(u(c))+60))
	ak = *J(p.Add(a, v(u(c))+40))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(R+256)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = ch
	dx = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = dx
	*J(p.Add(a, v(u(c))+76)) = 21474836532
	*J(p.Add(a, v(u(c))+112)) = ak
	*I(p.Add(a, v(u(c))+104)) = F
	ci = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(c))+72)) = ci
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 68, 4)))
	*I(p.Add(a, v(u(c))+84)) = cj
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 4)))
	*I(p.Add(a, v(u(c))+100)) = ck
	a5 = *J(p.Add(a, v(u(x))+24))
	if v(a5) < v(a4) {
		goto ad
	}
	a6 = a5
ae:
	*J(p.Add(a, v(u(c))+120)) = a6
	cl = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(c))+68)) = cl
	Fn55526(m, c+72, am, c+68, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+40)) = 0
	cn = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(l2))+20)) = cn
	co = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(l2))+16)) = co
	ae = *I(p.Add(a, v(u(c))+84))
	cp = base.B2i32(ae == 4)
	if ae == 4 {
		goto af
	}
	cq = *I(p.Add(a, v(u(x))+56))
	if cq != -1 {
		aL = 104
		goto ag
	}
af:
	aL = 105
ag:
	if aK == 0 {
		goto ah
	}
	cr = *I(p.Add(a, u(l2)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 4, 4)))
	ct = m.T0[cs].(func(*base.Module, i, i, i) i)(m, l2, aK, F)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aZ = ct
	goto o
ad:
	a6 = a4
	goto ae
ah:
	aM = *I(p.Add(a, v(u(d))+28))
	if aM != -1 {
		aQ = aM
		goto p
	}
	*I(p.Add(a, v(u(c))+140)) = 9916788
	*I(p.Add(a, v(u(c))+136)) = 23477
	aN = Fn55588(m, l0, d, x, aL, 0, c+128)
	a = m.M
	cv = m.ExcPending
	if cv == 0 {
		goto Y
	}
	cw = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	if aO == 0 {
		goto ai
	}
	cy = *I(p.Add(a, v(u(c))+128))
	m.T0[aO].(func(*base.Module, i))(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto aj
	}
ai:
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
aj:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cL = i(*B(p.Add(a, v(u(d))+36)))
	if cL != 1 {
		goto t
	}
	cM = *I(p.Add(a, v(u(l2))+40))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	aR = cM | cN
	*I(p.Add(a, v(u(l2))+40)) = aR
	if ae == 4 {
		goto t
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	*I(p.Add(a, v(u(l2))+40)) = cO | aR
t:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	*I(p.Add(a, v(u(l2))+24)) = cP
	cQ = Fn55589(m, l0, l2, d, F, 0, ak)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aZ = cQ
	goto o
S:
	cV = Fn9475(m, ag, o, aS)
	a = m.M
	goto q
U:
	cU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(cU)
	goto q
X:
	cZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(cZ)
	goto r
j:
	de = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	df = Fn59015(m, aj)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto a
}
func Fn56250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bW, e, bX, bY, ap, bZ, k, o, b0, b1, r, aq, b2, ar, b3, as i
	var at, au, av, aw, E, s, ax, W, b4, b5, ay, az, b6, aA, b7, aB i
	var aC, aD, aE, F, aF, b8, b9, aG, ca, aH, cb, aI, t, aJ, aK, cc i
	var cd, ce, cf, cg, ch, q, ci, cj, w, aL, ck, aM, cl, aN, aO, aP i
	var aQ, aR, G, x, aS, X, cm, cn, aT, aU, co, aV, cp, aW, aX, aY i
	var aZ, K, a0, cq, cr, a1, cs, a2, ct, a3, y, a4, a5, cu, cv, L i
	var cw, cx, cy, cz, cA, a6, cB, cC, cD, g, cE, cF, cG, cH, cI, cJ i
	var cK, cL, cM, cN, z, a7, cO, A, cP, cQ, cR, Y, cS, cT, cU, cV i
	var cW, cX, cY, cZ, c, a8, a9, c0, c1, c2, c3, ba, c4, c5, N, c6 i
	var c7, c8, c9, bb, l, da, bc, db, bd, be, O, dc, Z, dd, de, P i
	var bf, bg, bh, bi, df, C, dg, bj, aa, bk, bl, dh, di, dj, ab, bm i
	var ac, ad, Q, dk, dl, bn, dm, ae, af, bo, bp, d, R, ag, ah, dn i
	var do, dp, bq, br, bs, D, bt, bu, dq, bv, dr, ds, dt, du, dv, dw i
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM i
	var dN, bw, dO, dP, bx, dQ, dR, by, dS, dT, dU, h, dV, bz, dW, bA i
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, f, d6, bB, bC, bD, ai, bE i
	var bF, bG, d7, bH, d8, d9, aj, ak, bI, ea, eb, ec, ed, ee, ef, eg i
	var eh, ei, ej, ek, el, bJ, em, bK, en, eo, ep, eq, er, es, al, et i
	var bL, eu, bM, ev, ew, ex, ey, ez, eA, am, eB, eC, eD, eE, eF, eG i
	var eH, bN, eI, eJ, an, bO, eK, eL, eM, bP, T, eN, eO, eP, n, eQ i
	var eR, eS, eT, eU, eV, bQ, eW, eX, bR, eY, bS, bT, eZ, bU, e0, e1 i
	var V i
	var ao, e2, bV, e3, e4, e5 j
	_, _, _, _, _, _ = cG, cK, dz, dI, eR, eW
	bW = m.G0
	e = bW - 208
	m.G0 = e
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	if ao&4405294268416 == 0 {
		goto s
	}
	if ao&268435456 == 0 {
		goto t
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 244, 4)))
	switch bY + -1 {
	case 0, 2:
		V = 0
		goto f
	default:
	}
t:
	if ao&536870912 != 0 {
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	*I(p.Add(a, v(u(ap))+116)) = 5
	k = l0 + 552
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 248, 4)))
	if b0 != 0 {
		goto u
	}
	r = 1
v:
	aq = *I(p.Add(a, v(u(o))+20))
	b2 = *I(p.Add(a, v(u(o))+136))
	ar = i(u(b2+31)>>3) & 536870908
	if ar == 0 {
		goto w
	}
	b3 = *I(p.Add(a, v(u(o))+132))
	base.MemoryFill(m, b3, i(0), ar)
w:
	as = *I(p.Add(a, u(o)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if at == 0 {
		goto x
	}
	au = aq * r
	av = at
	aw = as
	E = 0
	s = 1
y:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 72, 4)))
	if 1 < u(ax+-5) {
		goto z
	}
	if r == 0 {
		t = s
		goto c
	}
	W = 0
A:
	b4 = *I(p.Add(a, v(u(k))+12))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 132, 4)))
	ay = E + W
	az = b5 + i(u(ay)>>3)
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	aA = 1
	b7 = i(j(b6) | j(aA<<(uint(ay&7)%32)))
	*B(p.Add(a, u(az))) = b(b7)
	aB = W + aA
	if r != aB {
		W = aB
		goto A
	}
	t = s
c:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	if aK != 0 {
		av = aK
		aw = aJ
		E = E + r
		s = t
		goto y
	}
x:
	cc = *I(p.Add(a, v(u(l0))+8))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 1800, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 664, 4)))
	m.T0[cg].(func(*base.Module, i, i, i))(m, l0, ce, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(k))+12))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 248, 4)))
	if ci != 0 {
		goto B
	}
	w = 1
C:
	aL = *I(p.Add(a, v(u(q))+20))
	ck = *I(p.Add(a, v(u(q))+136))
	aM = i(u(ck+31)>>3) & 536870908
	if aM == 0 {
		goto D
	}
	cl = *I(p.Add(a, v(u(q))+132))
	base.MemoryFill(m, cl, i(0), aM)
D:
	aN = *I(p.Add(a, u(q)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if aO == 0 {
		goto E
	}
	aP = aL * w
	aQ = aO
	aR = aN
	G = 0
	x = 1
F:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 72, 4)))
	if 1 < u(aS+-5) {
		goto G
	}
	if w == 0 {
		y = x
		goto d
	}
	X = 0
H:
	cm = *I(p.Add(a, v(u(k))+12))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 132, 4)))
	aT = G + X
	aU = cn + i(u(aT)>>3)
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	aV = 1
	cp = i(j(co) | j(aV<<(uint(aT&7)%32)))
	*B(p.Add(a, u(aU))) = b(cp)
	aW = X + aV
	if w != aW {
		X = aW
		goto H
	}
	y = x
d:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	if a5 != 0 {
		aQ = a5
		aR = a4
		G = G + w
		x = y
		goto F
	}
E:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 16, 4)))
	L = m.T0[cv].(func(*base.Module, i, i) i)(m, k, e+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, u(l0)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 664, 4)))
	m.T0[cy].(func(*base.Module, i, i, i))(m, l0, cd, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 116, 4))) = bZ
	if L < 1 {
		goto I
	}
	if L == 1037 {
		goto J
	}
	a6 = 0
K:
	cB = *I(p.Add(a, u(l0)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 48, 4)))
	m.T0[cC].(func(*base.Module, i, i, i))(m, l0, L, a6)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
I:
	V = base.B2i32(L != 0)
f:
	m.G0 = e + 208
	return V
k:
	V = 0
	goto f
s:
	g = *I(p.Add(a, v(u(l2))+60))
	if g == 0 {
		goto k
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 344, 4)))
	cG = m.T0[cF].(func(*base.Module, i) i)(m, l3)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 348, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if cM == 0 {
		goto l
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	z = 0
	a7 = cN
L:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = z << 2
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+A)), 0, 4)))
	*I(p.Add(a, v(u(l0))+504)) = cP
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(a7+A)), 0, 4)))
	*I(p.Add(a, v(u(l2))+60)) = cQ
	Fn56006(m, l0, z)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	Y = *I(p.Add(a, v(u(l2))+60))
	if Y == 0 {
		goto m
	}
	cS = *I(p.Add(a, v(u(g))+8))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+A+-4)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	m.T0[cV].(func(*base.Module, i, i))(m, Y, cT)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
m:
	e2 = *J(p.Add(a, v(u(l2))+72))
	bV = e2 & 412334097589
	if bV == 0 {
		goto g
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if cX != 0 {
		goto g
	}
	if bV != 16777216 {
		goto M
	}
	cY = Fn56169(m, l2)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto g
	}
M:
	c = *I(p.Add(a, v(u(l2))+60))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	if a8 == 0 {
		goto N
	}
	Fn9058(m, a8)
	a = m.M
N:
	a9 = Fn9055(m, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if a9 == 0 {
		goto O
	}
	*I(p.Add(a, v(u(c))+160)) = a9
	c1 = *I(p.Add(a, v(u(l0))+504))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 4, 4)))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c2)), 49, 2))))
	if c3&4128 == 0 {
		goto P
	}
g:
	ba = *I(p.Add(a, v(u(g))+8))
	c4 = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+A)), 0, 4))) = c4
	bS = ba
Q:
	bT = z + 1
	eZ = *I(p.Add(a, v(u(l0))+572))
	if u(bT) < u(eZ) {
		z = bT
		a7 = bS
		goto L
	}
	bU = 0
R:
	*I(p.Add(a, v(u(l2))+60)) = g
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 4)))
	*I(p.Add(a, v(u(l0))+504)) = e1
	V = bU
	goto f
u:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 264, 4)))
	r = b1
	goto v
z:
	aC = 1
	aD = s ^ aC | base.B2i32(aq == 0) | base.B2i32(ax != 3)
	aE = aD & s
	if aD&aC != 0 {
		t = aE
		goto c
	}
	if au == 0 {
		t = aE
		goto c
	}
	F = E
	aF = au
S:
	b8 = *I(p.Add(a, v(u(k))+12))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 132, 4)))
	aG = b9 + i(u(F)>>3)
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	aH = 1
	cb = i(j(ca) | j(aH<<(uint(F&7)%32)))
	*B(p.Add(a, u(aG))) = b(cb)
	aI = aF + -1
	if aI != 0 {
		F = F + aH
		aF = aI
		goto S
	}
	t = 0
	goto c
a:
	return 0
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 264, 4)))
	w = cj
	goto C
G:
	aX = 1
	aY = x ^ aX | base.B2i32(aL == 0) | base.B2i32(aS != 3)
	aZ = aY & x
	if aY&aX != 0 {
		y = aZ
		goto d
	}
	if aP == 0 {
		y = aZ
		goto d
	}
	K = G
	a0 = aP
T:
	cq = *I(p.Add(a, v(u(k))+12))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 132, 4)))
	a1 = cr + i(u(K)>>3)
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	a2 = 1
	ct = i(j(cs) | j(a2<<(uint(K&7)%32)))
	*B(p.Add(a, u(a1))) = b(ct)
	a3 = a0 + -1
	if a3 != 0 {
		K = K + a2
		a0 = a3
		goto T
	}
	y = 0
	goto d
J:
	a6 = 1024
	goto K
l:
	bU = 1
	goto R
U:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 4)))
	h = Fn55152(m, e+32, D, dx, R, bu, dw, dv, du, l1, dt, ds, dr, c+96, bv&1, dq, ah, br, dE, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		n = bv
		goto b
	}
	bz = Fn55170(m, h)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		n = h
		goto b
	}
	if bz != 10 {
		f = bz
		goto h
	}
	bA = 10
	dX = i(*B(p.Add(a, v(u(c))+56)))
	if dX != 1 {
		f = bA
		goto h
	}
	dY = *I(p.Add(a, v(u(c))+68))
	dZ = *I(p.Add(a, v(u(c))+72))
	if dY == dZ {
		f = bA
		goto h
	}
	d0 = *I(p.Add(a, v(u(c))+4))
	d1 = *I(p.Add(a, v(u(l0))+504))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 4, 4)))
	d3 = *I(p.Add(a, v(u(c))+160))
	d4 = Fn58157(m, d0, d2, l1, d3)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		n = h
		goto b
	}
	f = d4
h:
	if d == 0 {
		goto V
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if d6 == 0 {
		goto W
	}
	bB = *I(p.Add(a, v(u(d))+4))
	bC = *I(p.Add(a, u(d)))
	if bB == 0-bC {
		goto X
	}
	bD = 0
	ai = bD
	bE = bD
	bF = bB
	bG = bC
Y:
	d7 = *I(p.Add(a, v(u(d))+8))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d7+ai)), 0, 4)))
	if bH == 0 {
		aj = bF
		ak = bG
		goto Z
	}
	Fn9058(m, bH)
	a = m.M
	d8 = *I(p.Add(a, v(u(d))+4))
	d9 = *I(p.Add(a, u(d)))
	aj = d8
	ak = d9
Z:
	bI = bE + 1
	if u(bI) < u(ak+aj) {
		ai = ai + 4
		bE = bI
		bF = aj
		bG = ak
		goto Y
	}
X:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	Fn9058(m, ea)
	a = m.M
	eb = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, eb)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
W:
	ec = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < ec {
		goto aa
	}
	ed = *I(p.Add(a, v(u(d))+36))
	ee = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, ed, ee&2147483647)
	a = m.M
aa:
	ef = i(*S(p.Add(a, v(u(d))+35)))
	if -1 < ef {
		goto ab
	}
	eg = *I(p.Add(a, v(u(d))+24))
	eh = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, eg, eh&2147483647)
	a = m.M
ab:
	ei = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ei {
		goto ac
	}
	ej = *I(p.Add(a, v(u(d))+12))
	ek = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ej, ek&2147483647)
	a = m.M
ac:
	Fn9058(m, d)
	a = m.M
	el = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(el)), 400, 4))) = ag
V:
	if 54 < f {
		goto ad
	}
	if f != 10 {
		goto ae
	}
	bQ = 0
af:
	*I(p.Add(a, v(u(D))+220)) = bt
	eW = Fn55154(m, h)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(g))+8))
	eY = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(bR+A)), 0, 4))) = eY
	if bQ != 0 {
		goto l
	}
	bS = bR
	goto Q
O:
	by = Fn9036(m, 4)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = 9706628
	Fn9040(m, by, 9706744, 3542)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	c5 = *I(p.Add(a, v(u(c))+68))
	N = *I(p.Add(a, v(u(c))+72))
	if c5 != N {
		bb = 1
		l = N
		goto ag
	}
	c6 = i(*B(p.Add(a, v(u(l2))+73)))
	if c6&64 == 0 {
		P = N
		goto i
	}
	c7 = Fn56199(m, l1, l2, N)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *I(p.Add(a, v(u(c))+72))
	bb = c7
	l = c9
ag:
	if bb == 0 {
		P = l
		goto i
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if da&1023 == 0 {
		P = l
		goto i
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 400, 4)))
	if bc != 0 {
		goto ah
	}
	be = 0
ai:
	O = Fn9055(m, 56)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if O == 0 {
		goto aj
	}
	base.MemoryFill(m, O, i(0), i(56))
	Z = 0
	Fn52865(m, l1, l, O, Z, Z, Z)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, v(u(c))+72))
	ae = O
	af = de
	bo = be
	bp = 0
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 400, 4))) = ae
	d = ae
	R = af
	ag = bo
	ah = bp
n:
	dn = *I(p.Add(a, v(u(c))+68))
	if dn != R {
		br = l1
		goto al
	}
	do = *I(p.Add(a, v(u(l0))+8))
	dp = *I(p.Add(a, v(u(l2))+56))
	if dp != 0 {
		goto am
	}
	bq = l1
an:
	br = bq
al:
	bs = *I(p.Add(a, v(u(l0))+504))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 220, 4)))
	bu = i(*B(p.Add(a, v(u(c))+56)))
	if bu != 1 {
		goto o
	}
	if bt == 2 {
		goto o
	}
	*I(p.Add(a, v(u(D))+220)) = 2
o:
	dq = *I(p.Add(a, v(u(c))+160))
	bv = i(*B(p.Add(a, v(u(c))+140)))
	dr = *I(p.Add(a, v(u(c))+88))
	ds = *I(p.Add(a, v(u(c))+76))
	dt = *I(p.Add(a, v(u(c))+92))
	du = *I(p.Add(a, v(u(c))+20))
	dv = *I(p.Add(a, v(u(c))+16))
	dw = *I(p.Add(a, v(u(c))+12))
	dx = *I(p.Add(a, v(u(bs))+4))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 264, 4)))
	dz = 0
	dA = *I(p.Add(a, base.MemoryEA(m, 0, 14845404, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, 0, 14845424, 4)))
	dC = m.T0[dB].(func(*base.Module, i, i) i)(m, dy, dA)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	dF = *I(p.Add(a, v(u(l0))+504))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 12, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 264, 4)))
	dI = 0
	dJ = *I(p.Add(a, base.MemoryEA(m, 0, 14845448, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, 0, 14845468, 4)))
	dL = m.T0[dK].(func(*base.Module, i, i) i)(m, dH, dJ)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto ao
	}
	goto U
aj:
	bx = Fn9036(m, 4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = 9706628
	Fn9040(m, bx, 9706744, 3542)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bw = Fn9036(m, 4)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4))) = 9706628
	Fn9040(m, bw, 9706744, 3542)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = 0
	bg = *I(p.Add(a, v(u(l2))+52))
	if bg != 0 {
		goto aq
	}
	bh = 0
	d = bh
	R = P
	ag = bf
	ah = bh
	goto n
ah:
	db = *I(p.Add(a, v(u(c))+68))
	if db == l {
		goto ar
	}
	bd = 0
as:
	be = bd
	goto ai
ar:
	bd = bc
	goto as
aq:
	bi = 0
	df = *I(p.Add(a, v(u(l2))+56))
	if df != 0 {
		d = bi
		R = P
		ag = bf
		ah = bi
		goto n
	}
	C = Fn9055(m, 56)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if C == 0 {
		goto ap
	}
	base.MemoryFill(m, C, i(0), i(56))
	bj = *I(p.Add(a, v(u(c))+60))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	e3 = j(*U(p.Add(a, v(u(aa))+28)))
	if v(base.I64_extend_i32_u(bk)+16) <= v(e3) {
		ab = aa
		bm = bg
		ac = bk
		goto at
	}
	bl = Fn59052(m, bj, 12)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 40, 4)))
	dj = *I(p.Add(a, v(u(l2))+52))
	ab = bl
	bm = dj
	ac = di
at:
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = ad
	Q = ab + ac
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4))) = ac + 16
	e4 = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 8))) = e4
	dk = *I(p.Add(a, v(u(c))+72))
	Fn52865(m, l1, dk, C, Q, ad, ad)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+72))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 400, 4)))
	ae = C
	af = bn
	bo = dm
	bp = Q
	goto ak
am:
	bq = do
	goto an
ao:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eT = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(eT)), 296, 4))) = 10
	eU = *I(p.Add(a, v(u(l0))+504))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eV)), 300, 4))) = 0
	bQ = 1
	goto af
b:
	eQ = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	eR = Fn55154(m, n)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	{
		m.ExcTag = u(eQ)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto a
au:
	bN = 0
	eI = *I(p.Add(a, v(u(l0))+504))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 304, 4)))
	if an == -1 {
		T = bN
		goto j
	}
	bO = *I(p.Add(a, v(u(l2))+16))
	if bO == 0 {
		T = bN
		goto j
	}
	if an != 0 {
		goto av
	}
	eK = *I(p.Add(a, v(u(l2))+12))
	T = eK
j:
	eN = *I(p.Add(a, v(u(l0))+4))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 204, 4)))
	Fn14733(m, l1, T, 0, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		n = h
		goto b
	}
	goto e
p:
	eC = *I(p.Add(a, v(u(l0))+4))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 204, 4)))
	eE = *I(p.Add(a, v(u(l0))+504))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 4, 4)))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(eF)), 48, 1))))
	Fn56200(m, f, eD, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		n = h
		goto b
	}
	goto e
ae:
	if f == 19 {
		goto au
	}
	goto p
ad:
	if f == 55 {
		goto aw
	}
	if f != 60 {
		goto p
	}
	bJ = *I(p.Add(a, v(u(l0))+504))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 12, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 304, 4)))
	if bK != -1 {
		goto ax
	}
	al = 762230
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = al
	Fn52178(m, 1799, 0, e)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		n = h
		goto b
	}
	goto e
aw:
	bL = *I(p.Add(a, v(u(l0))+504))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 304, 4)))
	if bM != -1 {
		goto ay
	}
	am = 762230
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = am
	Fn52178(m, 1712, 0, e+16)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		n = h
		goto b
	}
	goto e
ax:
	en = *I(p.Add(a, v(u(l2))+16))
	if en == 0 {
		eo = *I(p.Add(a, v(u(bJ))+4))
		ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 100, 4)))
		eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 12, 4)))
		al = eq
		goto q
	}
	er = *I(p.Add(a, v(u(l2))+12))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er+bK*112)), 56, 4)))
	al = es
	goto q
ay:
	ev = *I(p.Add(a, v(u(l2))+16))
	if ev == 0 {
		ew = *I(p.Add(a, v(u(bL))+4))
		ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 100, 4)))
		ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 12, 4)))
		am = ey
		goto r
	}
	ez = *I(p.Add(a, v(u(l2))+12))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez+bM*112)), 56, 4)))
	am = eA
	goto r
av:
	eL = *I(p.Add(a, v(u(l2))+12))
	eM = *I(p.Add(a, v(u(c))+20))
	if u(bO) < u(eM) {
		goto az
	}
	bP = 0
aA:
	T = eL + an*112 + bP
	goto j
az:
	bP = -112
	goto aA
}
func Fn60578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bB, cV, b, cW, bC, bD, bE, K, aQ, bF, bG, ap, W, bH, k, L i
	var aR, w, cX, bI, cY, bJ, cZ, c0, bK, c1, bL, aS, D, c, bM, c2 i
	var bN, aT, c3, bO, aU, c4, bP, bQ, bR, c5, aV, c6, bS, c7, bT, n i
	var aW, aX, aY, X, aq, c8, bU, bV, c9, da, z, E, aZ, ar, bW, as i
	var Y, bX, a0, Z, o, N, F, at, j, bY, db, bZ, dc, b0, dd, de i
	var b1, df, b2, a1, a2, d, b3, dg, b4, a3, dh, b5, a4, di, b6, b7 i
	var b8, dj, a5, dk, b9, dl, ca, q, a6, a7, a8, aa, a9, dm, dn, au i
	var av, aw, do, ba, ax, bb, cb, cc, bc, ab, ac, ay, O, l, P, az i
	var x, aA, cd, dp, ce, dq, cf, dr, ds, cg, dt, ch, bd, e, ci, du i
	var cj, be, dv, ck, bf, dw, cl, cm, cn, dx, bg, dy, co, dz, cp, r i
	var bh, bi, bj, ad, aB, dA, cq, dB, dC, A, G, cr, aC, Q, R, T i
	var U, V, ae, aD, af, y, bk, cs, dD, dE, dF, dG, bl, f, ct, dH i
	var cu, bm, dI, cv, bn, dJ, cw, cx, cy, dK, bo, dL, cz, dM, cA, s i
	var bp, bq, br, cB, cC, cD, dN, bs, aE, aF, aG, cE, aH, ag, ah, ai i
	var aj, ak, al, am, aI, aJ, C, dO, dP, dQ, dR, bt, J, g, cF, dS i
	var cG, bu, dT, cH, bv, dU, cI, cJ, cK, dV, bw, dW, cL, dX, cM, t i
	var bx, by, bz, cN, cO, cP, dY, bA, aK, aL, aM, cQ, aN, aO, aP, an i
	var cR, cS, cT, cU, ao i
	bB = 0
	cV = m.G0
	b = cV - 16
	m.G0 = b
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if bB < cW {
		ao = bB
		goto j
	}
	bC = 0
	if l1 < bC {
		goto g
	}
	if l4 < -1 {
		goto g
	}
	bD = 0
	if base.B2i32(l3 == bD)&base.B2i32(l4 != bD) != 0 {
		goto g
	}
	bE = 0
	if base.B2i32(l0 == bE)&base.B2i32(l1 != bE) != 0 {
		goto g
	}
	if 1114111 < l5 {
		goto g
	}
	if l5&-2048 != 55296 {
		goto H
	}
g:
	*I(p.Add(a, u(l7))) = 1
	ao = bC
j:
	m.G0 = b + 16
	return ao
H:
	if l6 == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
I:
	K = l0 + l1<<1
	if -1 < l4 {
		goto J
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	bF = 0
	if l1 == bF {
		goto t
	}
	if aQ&255 == 0 {
		goto t
	}
	bG = 0
	ap = bG
	W = aQ
	bH = l3
	k = l0
	L = bG
K:
	aR = ap + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aR
	w = W & 255
	if base.I32_extend8_s(W) < 0 {
		goto L
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(w)
	z = k + 2
	E = L
k:
	aZ = 0
	ar = *I(p.Add(a, v(u(b))+12))
	bW = l3 + ar
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	if as == aZ {
		aH = ar
		ag = as
		ah = z
		ai = E
		aj = aZ
		goto o
	}
	if u(z) < u(K) {
		ap = ar
		W = as
		bH = bW
		k = z
		L = E
		goto K
	}
	aH = ar
	ag = as
	ah = z
	ai = E
	aj = aZ
o:
	if ag&255 == 0 {
		aN = ah
		aO = ai
		aP = aj
		goto p
	}
	ak = aH
	al = ag
	am = ai
	aI = aj
M:
	aJ = ak + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aJ
	if base.I32_extend8_s(al) < 0 {
		goto N
	}
	aK = aJ
	aL = am
	aM = aI + 1
u:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aK)), 0, 1))))
	if cQ != 0 {
		ak = aK
		al = cQ
		am = aL
		aI = aM
		goto M
	}
	aN = ah
	aO = aL
	aP = aM
p:
	if l6 == 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = aO
O:
	an = (aN-l0)>>1 + aP
	if l2 == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = an
P:
	if an < 0 {
		goto q
	}
	cR = *I(p.Add(a, u(l7)))
	if 0 < cR {
		goto q
	}
	if l1 <= an {
		goto Q
	}
	cS = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+an<<1)), 0, 2))) = h(cS)
	if cR == -124 {
		cU = cS
		goto v
	}
q:
	ao = l0
	goto j
w:
	*I(p.Add(a, u(l7))) = 10
	ao = 0
	goto j
t:
	cE = 0
	aH = bF
	ag = aQ
	ah = l0
	ai = cE
	aj = cE
	goto o
J:
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = Y
	bX = base.I32_div_u_s(l4, i(3))
	if u(l1) < u(bX) {
		goto R
	}
	a0 = bX
S:
	if u(a0) < 3 {
		ab = Y
		ac = l0
		ay = Y
		goto T
	}
	Z = a0
	o = l0
	N = 0
x:
	F = *I(p.Add(a, v(u(b))+8))
	at = F + 1
	*I(p.Add(a, v(u(b))+8)) = at
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+F)), 0, 1))))
	if base.I32_extend8_s(j) < 0 {
		goto U
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(j)
y:
	au = o + 2
	av = N
	aw = Z
z:
	if 1 < aw {
		Z = aw + -1
		o = au
		N = av
		goto x
	}
	do = *I(p.Add(a, v(u(b))+8))
	ba = do
	ax = au
	bb = av
V:
	cb = (K - ax) >> 1
	cc = base.I32_div_s(l4-ba, i(3))
	if cb < cc {
		goto W
	}
	bc = cc
X:
	if 2 < bc {
		Z = bc
		o = ax
		N = bb
		goto x
	}
	ab = ba
	ac = ax
	ay = bb
T:
	if l4 <= ab {
		Q = ab
		R = ac
		T = ay
		U = Y
		goto l
	}
	if u(K) <= u(ac) {
		Q = ab
		R = ac
		T = ay
		U = Y
		goto l
	}
	O = ab
	l = ac
	P = ay
Y:
	az = O + 1
	*I(p.Add(a, v(u(b))+8)) = az
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+O)), 0, 1))))
	aA = base.I32_extend8_s(x)
	if aA < 0 {
		goto Z
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(aA)
	A = l + 2
	G = P
m:
	cr = 0
	aC = *I(p.Add(a, v(u(b))+8))
	if l4 <= aC {
		Q = aC
		R = A
		T = G
		U = cr
		goto l
	}
	if u(A) < u(K) {
		O = aC
		l = A
		P = G
		goto Y
	}
	Q = aC
	R = A
	T = G
	U = cr
l:
	if l4 <= Q {
		aN = R
		aO = T
		aP = U
		goto p
	}
	V = Q
	ae = T
	aD = U
aa:
	af = V + 1
	*I(p.Add(a, v(u(b))+8)) = af
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+V)), 0, 1))))
	bk = base.I32_extend8_s(y)
	if bk < 0 {
		goto ab
	}
	aE = af
	aF = ae
	aG = aD + 1
A:
	if aE < l4 {
		V = aE
		ae = aF
		aD = aG
		goto aa
	}
	aN = R
	aO = aF
	aP = aG
	goto p
L:
	if W&240 != 224 {
		goto ac
	}
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w&15)), 1081431, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aR)), 0, 1))))
	if i(u(cX)>>(uint(i(u(bI)>>5))%32))&1 == 0 {
		goto r
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+2)), 0, 1))))
	bJ = (cY ^ -128) & 255
	if !(63 < u(bJ)) {
		cZ = bI&63<<6 | w<<12 | bJ
		*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(cZ)
		*I(p.Add(a, v(u(b))+12)) = ap + 3
		z = k + 2
		E = L
		goto k
	}
r:
	aS = b + 12
	D = -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if 244 < w {
		n = c
		goto a
	}
	if c == D {
		n = c
		goto a
	}
	if w < 240 {
		goto ad
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(bM)>>4))), 11534732, 1))))
	bN = w & 7
	if i(u(c2)>>(uint(bN)%32))&1 == 0 {
		n = c
		goto a
	}
	aT = c + 1
	if aT != D {
		goto ae
	}
	n = D
a:
	aW = -1
	aX = n
B:
	*I(p.Add(a, u(aS))) = aX
	aY = aW
af:
	if -1 < aY {
		X = aY
		aq = L
		goto ag
	}
	if l5 < 0 {
		goto w
	}
	X = l5
	aq = L + 1
ag:
	if 65535 < u(X) {
		goto ah
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(X)
	z = k + 2
	E = aq
	goto k
ac:
	if 29 < u((W+62)&255) {
		goto r
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aR)), 0, 1))))
	bK = (c0 ^ -128) & 255
	if 63 < u(bK) {
		goto r
	}
	c1 = w<<6&1984 | bK
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(c1)
	bL = 2
	*I(p.Add(a, v(u(b))+12)) = ap + bL
	z = k + bL
	E = L
	goto k
ad:
	if w < 224 {
		goto ai
	}
	bQ = w & 15
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 1081431, 1))))
	if i(u(c5)>>(uint(i(u(bR)>>5))%32))&1 == 0 {
		n = c
		goto a
	}
	aV = c + 1
	if aV == D {
		n = D
		goto a
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aV)), 0, 1))))
	bS = (c6 ^ -128) & 255
	if 63 < u(bS) {
		n = aV
		goto a
	}
	aW = bR<<6&4032 | bQ<<12 | bS
	aX = c + 2
	goto B
ae:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aT)), 0, 1))))
	bO = c3 ^ 128
	if 63 < u(bO) {
		n = aT
		goto a
	}
	aU = c + 2
	if aU == D {
		n = D
		goto a
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aU)), 0, 1))))
	bP = (c4 ^ -128) & 255
	if 63 < u(bP) {
		n = aU
		goto a
	}
	aW = bO<<6 | bP | (bM<<12&258048 | bN<<18)
	aX = c + 3
	goto B
ai:
	if w < 194 {
		n = c
		goto a
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	bT = (c7 ^ -128) & 255
	if 63 < u(bT) {
		n = c
		goto a
	}
	*I(p.Add(a, u(aS))) = c + 1
	aY = w<<6 + bT + -12288
	goto af
ah:
	c8 = i(u(X)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(c8)
	bU = k + 2
	if !(u(bU) < u(K)) {
		bV = *I(p.Add(a, v(u(b))+12))
		c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bV)), 0, 1))))
		aH = bV
		ag = c9
		ah = bU
		ai = aq
		aj = 1
		goto o
	}
	da = X&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))) = h(da)
	z = k + 4
	E = aq
	goto k
s:
	*I(p.Add(a, u(l7))) = 10
	ao = 0
	goto j
R:
	a0 = l1
	goto S
U:
	if j&240 != 224 {
		goto aj
	}
	bY = F + 2
	if l4 <= bY {
		goto h
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(j&15)), 1081431, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+at)), 0, 1))))
	if i(u(db)>>(uint(i(u(bZ)>>5))%32))&1 == 0 {
		goto h
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bY)), 0, 1))))
	b0 = (dc ^ -128) & 255
	if !(63 < u(b0)) {
		dd = bZ&63<<6 | j<<12 | b0
		*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(dd)
		*I(p.Add(a, v(u(b))+8)) = F + 3
		goto y
	}
h:
	if 65535 < l5 {
		goto C
	}
	if 240 <= u(j) {
		goto C
	}
	a1 = Z
ak:
	a2 = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if 244 < j {
		q = d
		goto b
	}
	if d == l4 {
		q = d
		goto b
	}
	if j < 240 {
		goto al
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(b3)>>4))), 11534732, 1))))
	b4 = j & 7
	if i(u(dg)>>(uint(b4)%32))&1 == 0 {
		q = d
		goto b
	}
	a3 = d + 1
	if a3 != l4 {
		goto am
	}
	q = l4
b:
	a6 = -1
	a7 = q
D:
	*I(p.Add(a, u(a2))) = a7
	a8 = a6
an:
	if -1 < a8 {
		aa = a8
		a9 = N
		goto ao
	}
	if l5 < 0 {
		goto s
	}
	aa = l5
	a9 = N + 1
ao:
	if 65535 < u(aa) {
		goto ap
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(aa)
	au = o + 2
	av = a9
	aw = a1
	goto z
aj:
	if u((j+32)&255) < 226 {
		goto h
	}
	if at == l4 {
		goto h
	}
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+at)), 0, 1))))
	b1 = (de ^ -128) & 255
	if 63 < u(b1) {
		goto h
	}
	df = j<<6&1984 | b1
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(df)
	*I(p.Add(a, v(u(b))+8)) = F + 2
	goto y
aq:
	*I(p.Add(a, v(u(b))+8)) = F
	ba = F
	ax = o
	bb = N
	goto V
C:
	b2 = Z + -1
	if b2 == 0 {
		goto aq
	}
	a1 = b2
	goto ak
al:
	if j < 224 {
		goto ar
	}
	b7 = j & 15
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 1081431, 1))))
	if i(u(dj)>>(uint(i(u(b8)>>5))%32))&1 == 0 {
		q = d
		goto b
	}
	a5 = d + 1
	if a5 == l4 {
		q = l4
		goto b
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+a5)), 0, 1))))
	b9 = (dk ^ -128) & 255
	if 63 < u(b9) {
		q = a5
		goto b
	}
	a6 = b8<<6&4032 | b7<<12 | b9
	a7 = d + 2
	goto D
am:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+a3)), 0, 1))))
	b5 = dh ^ 128
	if 63 < u(b5) {
		q = a3
		goto b
	}
	a4 = d + 2
	if a4 == l4 {
		q = l4
		goto b
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+a4)), 0, 1))))
	b6 = (di ^ -128) & 255
	if 63 < u(b6) {
		q = a4
		goto b
	}
	a6 = b5<<6 | b6 | (b3<<12&258048 | b4<<18)
	a7 = d + 3
	goto D
ar:
	if j < 194 {
		q = d
		goto b
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	ca = (dl ^ -128) & 255
	if 63 < u(ca) {
		q = d
		goto b
	}
	*I(p.Add(a, u(a2))) = d + 1
	a8 = j<<6 + ca + -12288
	goto an
ap:
	dm = aa&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))) = h(dm)
	dn = i(u(aa)>>10) + -10304
	*H(p.Add(a, u(o))) = h(dn)
	au = o + 4
	av = a9
	aw = a1
	goto z
W:
	bc = cb
	goto X
Z:
	if aA&-16 != -32 {
		goto as
	}
	cd = O + 2
	if l4 <= cd {
		goto i
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(x&15)), 1081431, 1))))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+az)), 0, 1))))
	if i(u(dp)>>(uint(i(u(ce)>>5))%32))&1 == 0 {
		goto i
	}
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+cd)), 0, 1))))
	cf = (dq ^ -128) & 255
	if !(63 < u(cf)) {
		dr = ce&63<<6 | x<<12 | cf
		*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(dr)
		*I(p.Add(a, v(u(b))+8)) = O + 3
		A = l + 2
		G = P
		goto m
	}
i:
	bd = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if 244 < x {
		r = e
		goto c
	}
	if e == l4 {
		r = e
		goto c
	}
	if x < 240 {
		goto at
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ci)>>4))), 11534732, 1))))
	cj = x & 7
	if i(u(du)>>(uint(cj)%32))&1 == 0 {
		r = e
		goto c
	}
	be = e + 1
	if be != l4 {
		goto au
	}
	r = l4
c:
	bh = -1
	bi = r
E:
	*I(p.Add(a, u(bd))) = bi
	bj = bh
av:
	if -1 < bj {
		ad = bj
		aB = P
		goto aw
	}
	if l5 < 0 {
		goto s
	}
	ad = l5
	aB = P + 1
aw:
	if 65535 < u(ad) {
		goto ax
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(ad)
	A = l + 2
	G = aB
	goto m
as:
	if u((aA+32)&255) < 226 {
		goto i
	}
	if az == l4 {
		goto i
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+az)), 0, 1))))
	cg = (ds ^ -128) & 255
	if 63 < u(cg) {
		goto i
	}
	dt = x<<6&1984 | cg
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(dt)
	ch = 2
	*I(p.Add(a, v(u(b))+8)) = O + ch
	A = l + ch
	G = P
	goto m
at:
	if x < 224 {
		goto ay
	}
	cm = x & 15
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 1081431, 1))))
	if i(u(dx)>>(uint(i(u(cn)>>5))%32))&1 == 0 {
		r = e
		goto c
	}
	bg = e + 1
	if bg == l4 {
		r = l4
		goto c
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bg)), 0, 1))))
	co = (dy ^ -128) & 255
	if 63 < u(co) {
		r = bg
		goto c
	}
	bh = cn<<6&4032 | cm<<12 | co
	bi = e + 2
	goto E
au:
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+be)), 0, 1))))
	ck = dv ^ 128
	if 63 < u(ck) {
		r = be
		goto c
	}
	bf = e + 2
	if bf == l4 {
		r = l4
		goto c
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bf)), 0, 1))))
	cl = (dw ^ -128) & 255
	if 63 < u(cl) {
		r = bf
		goto c
	}
	bh = ck<<6 | cl | (ci<<12&258048 | cj<<18)
	bi = e + 3
	goto E
ay:
	if x < 194 {
		r = e
		goto c
	}
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	cp = (dz ^ -128) & 255
	if 63 < u(cp) {
		r = e
		goto c
	}
	*I(p.Add(a, u(bd))) = e + 1
	bj = x<<6 + cp + -12288
	goto av
ax:
	dA = i(u(ad)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(dA)
	cq = l + 2
	if !(u(cq) < u(K)) {
		dB = *I(p.Add(a, v(u(b))+8))
		Q = dB
		R = cq
		T = aB
		U = 1
		goto l
	}
	dC = ad&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))) = h(dC)
	A = l + 4
	G = aB
	goto m
ab:
	if bk&-16 != -32 {
		goto az
	}
	cs = V + 2
	if l4 <= cs {
		goto f
	}
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(y&15)), 1081431, 1))))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+af)), 0, 1))))
	if i(u(dD)>>(uint(i(u(dE)>>5))%32))&1 == 0 {
		goto f
	}
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3+cs)), 0, 1))))
	if -65 < dF {
		goto f
	}
	bs = V + 3
aA:
	*I(p.Add(a, v(u(b))+8)) = bs
	aE = bs
	aF = ae
	aG = aD + 1
	goto A
f:
	bl = b + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if 244 < y {
		s = f
		goto d
	}
	if f == l4 {
		s = f
		goto d
	}
	if y < 240 {
		goto aB
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ct)>>4))), 11534732, 1))))
	cu = y & 7
	if i(u(dH)>>(uint(cu)%32))&1 == 0 {
		s = f
		goto d
	}
	bm = f + 1
	if bm != l4 {
		goto aC
	}
	s = l4
d:
	bp = -1
	bq = s
F:
	*I(p.Add(a, u(bl))) = bq
	br = bp
aD:
	if -1 < br {
		cB = br
		cC = ae
		goto aE
	}
	if l5 < 0 {
		goto s
	}
	cB = l5
	cC = ae + 1
aE:
	if u(cB) < 65536 {
		goto aF
	}
	cD = 2
aG:
	dN = *I(p.Add(a, v(u(b))+8))
	aE = dN
	aF = cC
	aG = cD + aD
	goto A
az:
	if u((bk+32)&255) < 226 {
		goto f
	}
	if af == l4 {
		goto f
	}
	dG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3+af)), 0, 1))))
	if -65 < dG {
		goto f
	}
	bs = V + 2
	goto aA
aB:
	if y < 224 {
		goto aH
	}
	cx = y & 15
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 1081431, 1))))
	if i(u(dK)>>(uint(i(u(cy)>>5))%32))&1 == 0 {
		s = f
		goto d
	}
	bo = f + 1
	if bo == l4 {
		s = l4
		goto d
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bo)), 0, 1))))
	cz = (dL ^ -128) & 255
	if 63 < u(cz) {
		s = bo
		goto d
	}
	bp = cy<<6&4032 | cx<<12 | cz
	bq = f + 2
	goto F
aC:
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bm)), 0, 1))))
	cv = dI ^ 128
	if 63 < u(cv) {
		s = bm
		goto d
	}
	bn = f + 2
	if bn == l4 {
		s = l4
		goto d
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bn)), 0, 1))))
	cw = (dJ ^ -128) & 255
	if 63 < u(cw) {
		s = bn
		goto d
	}
	bp = cv<<6 | cw | (ct<<12&258048 | cu<<18)
	bq = f + 3
	goto F
aH:
	if y < 194 {
		s = f
		goto d
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	cA = (dM ^ -128) & 255
	if 63 < u(cA) {
		s = f
		goto d
	}
	*I(p.Add(a, u(bl))) = f + 1
	br = y<<6 + cA + -12288
	goto aD
aF:
	cD = 1
	goto aG
N:
	C = al & 255
	if al&240 != 224 {
		goto aI
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(C&15)), 1081431, 1))))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aJ)), 0, 1))))
	if i(u(dO)>>(uint(i(u(dP)>>5))%32))&1 == 0 {
		goto n
	}
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3+2+ak)), 0, 1))))
	if -65 < dQ {
		goto n
	}
	bA = ak + 3
aJ:
	*I(p.Add(a, v(u(b))+12)) = bA
	aK = bA
	aL = am
	aM = aI + 1
	goto u
n:
	bt = b + 12
	J = -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if 244 < C {
		t = g
		goto e
	}
	if g == J {
		t = g
		goto e
	}
	if C < 240 {
		goto aK
	}
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(cF)>>4))), 11534732, 1))))
	cG = C & 7
	if i(u(dS)>>(uint(cG)%32))&1 == 0 {
		t = g
		goto e
	}
	bu = g + 1
	if bu != J {
		goto aL
	}
	t = J
e:
	bx = -1
	by = t
G:
	*I(p.Add(a, u(bt))) = by
	bz = bx
aM:
	if -1 < bz {
		cN = bz
		cO = am
		goto aN
	}
	if l5 < 0 {
		goto w
	}
	cN = l5
	cO = am + 1
aN:
	if u(cN) < 65536 {
		goto aO
	}
	cP = 2
aP:
	dY = *I(p.Add(a, v(u(b))+12))
	aK = dY
	aL = cO
	aM = cP + aI
	goto u
aI:
	if 29 < u((al+62)&255) {
		goto n
	}
	dR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3+aJ)), 0, 1))))
	if -65 < dR {
		goto n
	}
	bA = ak + 2
	goto aJ
aK:
	if C < 224 {
		goto aQ
	}
	cJ = C & 15
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 1081431, 1))))
	if i(u(dV)>>(uint(i(u(cK)>>5))%32))&1 == 0 {
		t = g
		goto e
	}
	bw = g + 1
	if bw == J {
		t = J
		goto e
	}
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bw)), 0, 1))))
	cL = (dW ^ -128) & 255
	if 63 < u(cL) {
		t = bw
		goto e
	}
	bx = cK<<6&4032 | cJ<<12 | cL
	by = g + 2
	goto G
aL:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bu)), 0, 1))))
	cH = dT ^ 128
	if 63 < u(cH) {
		t = bu
		goto e
	}
	bv = g + 2
	if bv == J {
		t = J
		goto e
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bv)), 0, 1))))
	cI = (dU ^ -128) & 255
	if 63 < u(cI) {
		t = bv
		goto e
	}
	bx = cH<<6 | cI | (cF<<12&258048 | cG<<18)
	by = g + 3
	goto G
aQ:
	if C < 194 {
		t = g
		goto e
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	cM = (dX ^ -128) & 255
	if 63 < u(cM) {
		t = g
		goto e
	}
	*I(p.Add(a, u(bt))) = g + 1
	bz = C<<6 + cM + -12288
	goto aM
aO:
	cP = 1
	goto aP
v:
	*I(p.Add(a, u(l7))) = cU
	goto q
Q:
	if an == l1 {
		goto aR
	}
	cT = 15
aS:
	cU = cT
	goto v
aR:
	cT = -124
	goto aS
}
func Fn66386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var K u
	a := m.M
	var bT, c, X, e, al, A, am, bU, bV, bW, aK, aL, C, L, bX, bY i
	var aM, Y, an, aN, bZ, aO, aP, g, b0, b1, b2, o, b3, aQ, b4, aR i
	var aS, aT, aU, aV, aW, ao, aX, b5, aY, b6, aZ, d, N, Z, b7, a0 i
	var a1, aa, a2, b8, a3, D, ap, ab, b9, q, ca, a4, cb, a5, a6, a7 i
	var aq, E, a8, cc, ac, a9, cd, ce, cf, cg, ch, O, ar, n, as, r i
	var ba, bb, bc, f, bd, at, au, s, ci, cj, ck, be, cl, cm, cn, bf i
	var co, t, cp, bg, bh, bi, cq, bj, bk, bl, av, cr, bm, cs, bn, k i
	var aw, ax, ad, ct, ay, bo, ae, cu, bp, af, cv, cw, cx, az, bq, aA i
	var cy, br, cz, cA, cB, ag, P, Q, F, bs, l, cC, cD, cE, cF, cG i
	var bt, cH, bu, cI, cJ, cK, cL, cM, cN, w, aB, R, cO, cP, cQ, G i
	var aC, aD, bv, bw, S, aE, T, aF, bx, aG, ah, cR, x, cS, by, cT i
	var bz, bA, bB, bC, y, z, bD, bE, ai, cU, V, bF, aj, aH, cV, cW i
	var bG, bH, W, cX, cY, cZ, c0, ak, bI, bJ, bK, bL, bM, bN, bO, c1 i
	var c2, aI i
	var c3, c4, c5, bP, c6, c7, c8, c9, bQ, bR, aJ, da, bS, db j
	_, _, _, _, _, _ = b6, ca, cb, cs, cS, cT
	bT = m.G0
	c = bT - 128
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if X == 0 {
		aI = l0
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e != 0 {
		goto i
	}
	C = 0
	L = l0
e:
	bX = 4
	bY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4)))))
	aM = C + base.B2i32(bY&-3 == bX)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = aM
	if u(e) <= u(C) {
		g = L
		goto j
	}
	Y = L
	an = C<<2 + (c + 68) + 4
	aN = e - C
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = Y
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bZ<<2+Y+8)), 0, 4)))
	aP = aN + -1
	if aP != 0 {
		Y = aO
		an = an + 4
		aN = aP
		goto k
	}
	g = aO
j:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	b1 = i(*B(p.Add(a, v(u(g))+10)))
	if u(b0-b1) <= 5 {
		goto l
	}
	aB = l0
m:
	bR = *J(p.Add(a, u(l1)))
	R = Fn9012(m, 36)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 10, 1))) = b(cP)
	cQ = 3
	*H(p.Add(a, v(u(R))+8)) = h(cQ)
	*I(p.Add(a, v(u(R))+4)) = 4
	if v(bR) < 4294967296 {
		ak = R
		bI = e
		bJ = aB
		goto f
	}
	G = R
	aC = e
	aD = aB
	aJ = bR
n:
	bv = 0
	bw = base.I32_wrap_i64(aJ)
	S = base.I32_wrap_i64(j(v(aJ) >> 32))
	aE = G + 12
	T = S
	aF = bv
	bx = bv
	aG = bw
o:
	ah = Fn66244(m, T+l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = ah
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 1))))
	cS = base.B2i32(u(x) < 187)
	if u(x) < 187 {
		goto p
	}
	by = 12
q:
	cT = base.B2i32(u(x) < 67)
	if u(x) < 67 {
		goto r
	}
	bz = by
s:
	if u(x) < 187 {
		goto t
	}
	bA = -753673
u:
	if u(x) < 67 {
		goto v
	}
	bB = bA
w:
	bC = i(j(x<<(uint(bz)%32)) + j(bB))
	if u(bC) < u(T) {
		goto x
	}
	y = T
y:
	*I(p.Add(a, u(ah))) = y
	if y == 0 {
		goto z
	}
	base.MemoryCopy(m, ah+9, aG, y)
z:
	z = y + bx
	bD = aF + 1
	bE = T - y
	if bE == 0 {
		goto A
	}
	if aF != 5 {
		aE = aE + 4
		T = bE
		aF = bD
		bx = z
		aG = aG + y
		goto o
	}
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))) = b(bD)
	*I(p.Add(a, u(G))) = z
	if S != z {
		goto B
	}
	bL = G
	bM = aC
	bN = aD
	bO = S
C:
	*I(p.Add(a, v(u(c))+56)) = 2
	*I(p.Add(a, v(u(c))+52)) = bL
	db = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+24)) = db
	c1 = Fn66383(m, c+68, bN, bM, bO, c+24)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aI = c1
d:
	m.G0 = c + 128
	return aI
i:
	al = 0
	A = l0
	am = c + 72
D:
	K++
	if K&8191 == 0 {
		base.SpinRelax()
	}
	bU = 4
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4)))))
	if bV&-3 != bU {
		C = al
		L = A
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = A
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bW<<2+A+8)), 0, 4)))
	aL = al + 1
	if e != aL {
		al = aL
		A = aK
		am = am + 4
		goto D
	}
	C = e
	L = aK
	goto e
l:
	if u(e) < u(aM) {
		d = g
		N = 0
		goto E
	}
	b2 = *I(p.Add(a, u(g)))
	o = Fn9012(m, 36)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b2
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 4
	aQ = 32
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g+aQ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+aQ)), 0, 4))) = b4
	aR = 24
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(g+aR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+aR)), 0, 8))) = c3
	aS = 16
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(g+aS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+aS)), 0, 8))) = c4
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = c5
	aT = i(*B(p.Add(a, v(u(g))+10)))
	aU = i(*B(p.Add(a, v(u(g))+11)))
	if aT == aU {
		goto F
	}
	aV = 2
	aW = aT << (uint(aV) % 32)
	ao = g + 12 + aW
	aX = aU<<(uint(aV)%32) - aW
G:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aY = 4
	b6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b5, i(4), 4))), base.Ui32(aY)))
	aZ = aX + -4
	if aZ != 0 {
		ao = ao + aY
		aX = aZ
		goto G
	}
F:
	d = o
	N = 1
E:
	bP = *J(p.Add(a, u(l1)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 1))))
	if Z == 0 {
		goto g
	}
	b7 = 0
	*B(p.Add(a, v(u(d))+10)) = b(b7)
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	a1 = a0 - Z
	*B(p.Add(a, v(u(d))+11)) = b(a1)
	if a0 == Z {
		goto g
	}
	aa = d + 12
	a2 = a1
H:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa+Z<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = b8
	a3 = a2 + -1
	if a3 != 0 {
		aa = aa + 4
		a2 = a3
		goto H
	}
g:
	D = base.I32_wrap_i64(j(v(bP) >> 32))
	ap = base.I32_wrap_i64(bP)
I:
	ab = Fn66244(m, D+l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))))
	ca = base.B2i32(u(q) < 187)
	if u(q) < 187 {
		goto J
	}
	a4 = 12
K:
	cb = base.B2i32(u(q) < 67)
	if u(q) < 67 {
		goto L
	}
	a5 = a4
M:
	if u(q) < 187 {
		goto N
	}
	a6 = -753673
O:
	if u(q) < 67 {
		goto P
	}
	a7 = a6
Q:
	aq = i(j(q<<(uint(a5)%32)) + j(a7))
	if u(aq) < u(D) {
		goto R
	}
	E = D
S:
	*I(p.Add(a, u(ab))) = E
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	cc = a8 + 1
	*B(p.Add(a, v(u(d))+11)) = b(cc)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12+a8<<2)), 0, 4))) = ab
	if E == 0 {
		goto T
	}
	base.MemoryCopy(m, ab+9, ap, E)
T:
	ac = D - E
	a9 = ap + E
	if u(D) <= u(aq) {
		goto U
	}
	cd = i(*B(p.Add(a, v(u(d))+11)))
	if cd&255 != 6 {
		D = ac
		ap = a9
		goto I
	}
U:
	*J(p.Add(a, u(l1))) = base.I64_extend_i32_u(ac)<<32 | base.I64_extend_i32_u(a9)
	if ac != 0 {
		goto V
	}
	ce = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ce + X
	*I(p.Add(a, v(u(c))+64)) = N
	*I(p.Add(a, v(u(c))+60)) = d
	c6 = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+8)) = c6
	cf = Fn66383(m, c+68, l0, e, X, c+8)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		aI = cf
		goto d
	}
a:
	return 0
J:
	a4 = 6
	goto K
L:
	a5 = 3
	goto M
N:
	a6 = -3721
	goto O
P:
	a7 = -25
	goto Q
R:
	E = aq
	goto S
V:
	ch = *I(p.Add(a, u(d)))
	O = X - ac
	*I(p.Add(a, u(d))) = ch + O
	if e == 0 {
		F = d
		bs = N
		goto W
	}
	ar = N
	n = d
	as = e<<2 + (c + 68) + -4
	r = e
	ba = N
X:
	bb = r + -1
	bc = c + 72 + bb<<2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	bd = *I(p.Add(a, v(u(c))+68))
	switch ar {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		ag = ar
		P = n
		Q = ba
	}
c:
	if 1 < r {
		ar = ag
		n = P
		as = as + -4
		r = bb
		ba = Q
		goto X
	}
	F = P
	bs = Q
W:
	switch bs {
	default:
		w = F
	case 1:
		goto ab
	case 2:
		goto ac
	}
b:
	*I(p.Add(a, v(u(c))+68)) = e + 1
	aB = w
	goto m
Z:
	Fn66384(m, c+120, f, base.B2i32(r <= bd), n, O)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	cB = *I(p.Add(a, v(u(c))+120))
	bQ = *J(p.Add(a, v(u(c))+120))
	*U(p.Add(a, u(bc))) = u(bQ)
	ag = base.I32_wrap_i64(j(v(bQ) >> 32))
	P = cB
	Q = cA
	goto c
Y:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = cx + O
	if r < 2 {
		w = f
		goto b
	}
	az = as
	bq = r
ad:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, u(aA))) = cy + O
	br = bq + -1
	if 1 < u(br) {
		az = az + -4
		bq = br
		goto ad
	}
	w = aA
	goto b
aa:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	au = i(*B(p.Add(a, v(u(f))+10)))
	if u(at-au) < 6 {
		goto ae
	}
	s = Fn9012(m, 36)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 4
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))))
	if cj != 3 {
		be = 0
		goto af
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))))
	be = ck + 1
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = n
	cl = 3
	*B(p.Add(a, v(u(s))+8)) = b(cl)
	cm = *I(p.Add(a, u(n)))
	cn = 256
	*H(p.Add(a, v(u(s))+10)) = h(cn)
	*B(p.Add(a, v(u(s))+9)) = b(be)
	*I(p.Add(a, u(s))) = cm
	bf = 2
	ag = bf
	P = s
	Q = bf
	goto c
ae:
	if r <= bd {
		k = f
		aw = 0
		goto ag
	}
	co = *I(p.Add(a, u(f)))
	t = Fn9012(m, 36)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = co
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 4
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = c7
	bg = 16
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(f+bg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+bg)), 0, 8))) = c8
	bh = 24
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(f+bh)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+bh)), 0, 8))) = c9
	bi = 32
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(f+bi)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+bi)), 0, 4))) = cq
	if au == at {
		goto ah
	}
	bj = 2
	bk = au << (uint(bj) % 32)
	bl = at<<(uint(bj)%32) - bk
	av = f + 12 + bk
ai:
	K++
	if K&16383 == 0 {
		base.SpinRelax()
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bm = 4
	cs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, cr, i(4), 4))), base.Ui32(bm)))
	bn = bl + -4
	if bn != 0 {
		bl = bn
		av = av + bm
		goto ai
	}
ah:
	k = t
	aw = 1
ag:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	ad = i(*B(p.Add(a, v(u(k))+10)))
	if ad != 0 {
		goto aj
	}
	af = ax
h:
	cv = af + 1
	*B(p.Add(a, v(u(k))+11)) = b(cv)
	cw = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = cw + O
	*I(p.Add(a, base.MemoryEA(m, v(u(k+af&255<<2)), 12, 4))) = n
	ag = aw
	P = k
	Q = aw
	goto c
aj:
	ct = 0
	*B(p.Add(a, v(u(k))+10)) = b(ct)
	ay = ax - ad
	if ax == ad {
		af = ay
		goto h
	}
	bo = ay
	ae = k + 12
ak:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ad<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = cu
	bp = bo + -1
	if bp != 0 {
		bo = bp
		ae = ae + 4
		goto ak
	}
	af = ay
	goto h
ab:
	cL = 4
	cM = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(cL)))
	if cM&-7 != 0 {
		w = F
		goto b
	}
	Fn66381(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	w = F
	goto b
ac:
	l = Fn9012(m, 36)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = F
	*I(p.Add(a, v(u(l))+12)) = l0
	cD = 3
	*B(p.Add(a, v(u(l))+8)) = b(cD)
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cF = 512
	*H(p.Add(a, v(u(l))+10)) = h(cF)
	cG = i(*B(p.Add(a, v(u(l0))+9)))
	bt = cG + 1
	*B(p.Add(a, v(u(l))+9)) = b(bt)
	cH = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l))) = cE + cH
	if !(12 <= u(bt&255)) {
		w = l
		goto b
	}
	bu = Fn66385(m, l)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 9, 1))))
	if u(cJ) < 12 {
		w = bu
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = 486381
	*I(p.Add(a, v(u(c))+16)) = 89749
	Fn66502(m, 3, 516136, 280, 195844, c+16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))) = b(bK)
	*I(p.Add(a, u(ak))) = bK
	bL = ak
	bM = bI
	bN = bJ
	bO = 0
	goto C
al:
	Fn12960(m, 202978)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	by = 6
	goto q
r:
	bz = 3
	goto s
t:
	bA = -3721
	goto u
v:
	bB = -25
	goto w
x:
	y = bC
	goto y
B:
	if u(S) < u(z) {
		goto al
	}
	*I(p.Add(a, v(u(l1))+4)) = S - z
	*I(p.Add(a, u(l1))) = z + bw
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = G
	da = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+32)) = da
	ai = Fn66383(m, c+68, aD, aC, z, c+32)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 9, 1))))
	if V != 0 {
		goto am
	}
	bH = 1
an:
	*I(p.Add(a, v(u(c))+68)) = bH
	bS = *J(p.Add(a, u(l1)))
	W = Fn9012(m, 36)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 10, 1))) = b(cY)
	cZ = 3
	*H(p.Add(a, v(u(W))+8)) = h(cZ)
	*I(p.Add(a, v(u(W))+4)) = 4
	if 4294967296 <= v(bS) {
		G = W
		aC = V
		aD = ai
		aJ = bS
		goto n
	}
	ak = W
	bI = V
	bJ = ai
	goto f
am:
	bF = V
	aj = ai
	aH = c + 72
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = aj
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 11, 1))))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV<<2+aj+8)), 0, 4)))
	bG = bF + -1
	if bG != 0 {
		bF = bG
		aj = cW
		aH = aH + 4
		goto ao
	}
	bH = V + 1
	goto an
}
