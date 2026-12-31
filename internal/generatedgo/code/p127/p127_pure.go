package p127

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p126"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, b, aw, ax, ay, az, aA, aB, R, aC, aD, aE, aF, aG, S, e i
	var aH, aI, T, aJ, V, aK, aL, aM, C, f, aN, aO, aP, aQ, aR, aS i
	var W, X, aT, aU, g, aV, Y, D, aW, aX, aY, n, aZ, a0, E, d i
	var a1, a2, a3, a4, a5, Z, a6, F, a7, a8, a9, ba, bb, bc, o, h i
	var bd, aa, G, be, bf, bg, q, ab, ac, H, j, J, r, ad, ae, af i
	var ag, x, y, ah, ai, bh, aj, K, bi, bj, ak, bk, L, al, s, bl i
	var am, bm, bn, bo, an, bp, N, bq, br, bs, bt, bu, bv, bw, bx, l i
	var c, by, bz, bA, ao, bB, ap, O, aq, ar, bC, bD, z, bE, bF, bG i
	var bH, bI, bJ, P, bK, bL, bM, bN, t, bO, bP, bQ, bR, bS, bT, bU i
	var as, bV, bW, at, bX, w, au, bY, bZ, Q, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, A i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw, aA, aH, aL, aO, aT, aZ, bq, bJ, bP, bT, b7, cc, cg, ci
	av = m.G0
	b = av - 64
	m.G0 = b
	if l0 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	aw = Fn2576(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn1532(m, l0, 0, 166453, b+60)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn2578(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ay < 1 {
		goto p
	}
	aC = *I(p.Add(a, v(u(b))+60))
	Fn3504(m, R, base.B2i32(0 < aC))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(b))+60))
	S = base.B2i32(aE < 1)
q:
	if S != 0 {
		goto r
	}
	e = l2 & -24
s:
	aH = Fn2576(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l1 == 0 {
		goto t
	}
	T = Fn1531(m, l0, 0, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if T != 0 {
		C = T
		goto h
	}
	if e&32 == 0 {
		goto u
	}
t:
	V = Fn1531(m, l0, 0, 357324)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if V != 0 {
		C = V
		goto h
	}
u:
	aL = Fn2578(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
o:
	A = 1
d:
	m.G0 = b + 64
	return A
a:
	return 0
p:
	aF = Fn3503(m, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = base.B2i32(aF == 0)
	goto q
r:
	e = l2
	goto s
h:
	f = Fn1530(m, l0, C)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f != 0 {
		goto v
	}
	if e&4 != 0 {
		goto w
	}
	aO = Fn2580(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 530052, 163, 488233)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = C
	Fn2574(m, 14, 124, 173322, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
x:
	A = 0
	goto d
w:
	ci = Fn2578(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto x
v:
	W = 1
	X = e & 4
	aT = Fn2578(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = 0
y:
	if f != 0 {
		goto z
	}
	Y = -1
A:
	if Y <= g {
		A = W
		goto d
	}
	D = 0
	if f == D {
		n = D
		goto e
	}
	if g < 0 {
		n = D
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aW <= g {
		n = 0
		goto e
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+g<<2)), 0, 4)))
	n = aY
e:
	aZ = Fn2576(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	d = *I(p.Add(a, v(u(n))+4))
	a1 = Fn4030(m, 17636724, 460)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto b
	}
	a3 = 0
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17636728, 1))))
	if a4&1 == a3 {
		goto b
	}
	a5 = Fn9478(m, d)
	a = m.M
	Z = Fn9485(m, d, 46, a5+1)
	a = m.M
	if Z == 0 {
		goto B
	}
	F = Z - d
C:
	a7 = Fn4030(m, 17636732, 461)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto i
	}
	a9 = 0
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 17636736, 4)))
	if ba == a9 {
		goto i
	}
	bb = *I(p.Add(a, k[0]))
	Fn4011(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(17636720), i(0), 4)))))
	h = 0
D:
	if o != 0 {
		goto E
	}
	aa = -1
F:
	if h < aa {
		goto G
	}
	K = 0
H:
	bi = *I(p.Add(a, k[0]))
	Fn4015(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if K != 0 {
		l = K
		goto j
	}
i:
	if e&8 != 0 {
		goto I
	}
	ak = Fn1498(m, l0, E, 332432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ak != 0 {
		goto J
	}
	L = d
K:
	al = 0
	s = Fn1824(m, 0, L, al, al)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s != 0 {
		goto L
	}
	N = 110
k:
	bq = Fn1823(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 530052, 331, 253490)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = L
	*I(p.Add(a, v(u(b))+32)) = d
	Fn2574(m, 14, N, 173296, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
I:
	if X != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 530052, 276, 259212)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = d
	Fn2574(m, 14, 113, 173541, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	if e&W != 0 {
		goto l
	}
	b7 = Fn2580(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	A = -1
	goto d
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = aV
	goto A
l:
	cg = Fn2578(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = g + 1
	goto y
M:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = b9 + 1
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(17636740), i(0), 4))), u(ca))
	cb = *I(p.Add(a, k[0]))
	cc = Fn9550(m, cb+36)
	a = m.M
	cd = *I(p.Add(a, k[0]))
	Fn4018(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn4778(m, P)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto l
B:
	a6 = Fn9478(m, d)
	a = m.M
	F = a6
	goto C
j:
	c = Fn3730(m, 20, 530052, 437)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if c != 0 {
		goto N
	}
	w = 0
c:
	if w == 0 {
		goto m
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if au == 0 {
		goto m
	}
	m.T0[au].(func(*base.Module, i))(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
m:
	if c == 0 {
		goto O
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Q = bZ
n:
	Fn3734(m, Q, 530052, 499)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn3734(m, b1, 530052, 500)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn3734(m, c, 530052, 501)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
O:
	if X != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn2573(m, 530052, 286, 259212)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+56)) = -1
	*I(p.Add(a, v(u(b))+52)) = E
	*I(p.Add(a, v(u(b))+48)) = d
	Fn2574(m, 14, 109, 492900, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
P:
	K = q
	goto H
G:
	G = 0
	if o == G {
		q = G
		goto f
	}
	if h < 0 {
		q = G
		goto f
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if be <= h {
		q = 0
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+h<<2)), 0, 4)))
	q = bg
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if F != 0 {
		goto Q
	}
	aj = 0
R:
	if aj != 0 {
		h = h + 1
		goto D
	}
	goto P
E:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = bd
	goto F
Q:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if ac != 0 {
		goto S
	}
	ah = d
	ai = 0
T:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aj = ai - bh
	goto R
S:
	H = ab + 1
	j = d
	J = F + -1
	r = ac
U:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if r&255 != ad {
		x = j
		y = r
		goto g
	}
	if ad == 0 {
		x = j
		y = r
		goto g
	}
	if J == 0 {
		x = j
		y = r
		goto g
	}
	ae = 1
	af = j + ae
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ag != 0 {
		H = H + ae
		j = af
		J = J + -1
		r = ag
		goto U
	}
	x = af
	y = 0
g:
	ah = x
	ai = y & 255
	goto T
L:
	am = Fn1827(m, s, 86111)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if am != 0 {
		goto V
	}
	N = 112
	goto k
J:
	L = ak
	goto K
V:
	bn = Fn1827(m, s, 333230)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	an = Fn1579(m, s, d, am, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if an != 0 {
		l = an
		goto j
	}
	N = 0
	goto k
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	bz = Fn3747(m, d, 530052, 442)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bz
	ao = Fn3747(m, E, 530052, 443)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ap
	*I(p.Add(a, v(u(c))+8)) = ao
	O = *I(p.Add(a, v(u(c))+4))
	if O == ap {
		Q = O
		goto n
	}
	if ao == 0 {
		Q = O
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if aq != 0 {
		goto W
	}
	z = 0
X:
	bE = Fn4030(m, 17636732, 461)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		w = z
		goto c
	}
	bG = 0
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 17636736, 4)))
	if bH == bG {
		w = z
		goto c
	}
	bI = *I(p.Add(a, k[0]))
	bJ = Fn9546(m, bI+36)
	a = m.M
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(17636740), i(0), 4)))))
	if P != 0 {
		goto Y
	}
	bK = Fn4780(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	t = bK
Z:
	*I(p.Add(a, v(u(b))+60)) = t
	if t != 0 {
		goto aa
	}
	bO = *I(p.Add(a, k[0]))
	bP = Fn9550(m, bO+36)
	a = m.M
	as = 472
ab:
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 530052, as, 86013)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	Fn2574(m, 14, 524303, at, at)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	w = z
	goto c
W:
	ar = 1
	bC = m.T0[aq].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC < 1 {
		w = ar
		goto c
	}
	z = ar
	goto X
Y:
	bM = Fn4777(m, P)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	t = bM
	goto Z
aa:
	bQ = Fn4792(m, t, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto M
	}
	bS = *I(p.Add(a, k[0]))
	bT = Fn9550(m, bS+36)
	a = m.M
	Fn4778(m, t)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	as = 479
	goto ab
}
func Fn3952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, c, k, w, au, av, aw, O, ax, P, Q, R, ay, az, l, aA i
	var aB, aC, S, x, aD, aE, aF, aG, aH, T, V, aI, y, z, aJ, W i
	var aK, aL, X, aM, aN, A, aO, Y, Z, n, aP, o, aQ, aR, aa, aS i
	var aT, C, D, aU, aV, aW, ab, ac, aX, aY, aZ, ad, a0, a1, a2, a3 i
	var ae, E, a4, a5, a6, a7, a8, af, a9, ba, bb, bc, bd, be, ag, F i
	var d, e, ah, ai, bf, q, r, aj, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, f, ak, h, bp, bq, al, am, an, s, G, ao, br, bs, bt, bu i
	var H, bv, bw, bx, by, bz, bA, bB, bC, bD, K, bE, bF, bG, bH, bI i
	var bJ, bK, L, bL, bM, bN, N, ap, aq, bO, bP, bQ, bR, bS, bT, bU i
	var ar, bV, bW, bX, bY, t, bZ, b0, b1, b2, b3, b4, b5, b6, b7, as i
	var g i
	var b8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aH, aK, aV, br, bF, bK, bM, bO, bV, b0, b2, b5
	at = m.G0
	c = at - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if k != 0 {
		H = l1
		goto g
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = w
	*I(p.Add(a, v(u(c))+40)) = w
	au = i(*B(p.Add(a, u(l0))))
	if au&1 == w {
		goto p
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 529502, 959, 85654)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 15, 786691, O, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	g = -1
d:
	m.G0 = c + 48
	return g
g:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if bv == 0 {
		goto q
	}
	bw = *I(p.Add(a, v(u(l0))+40))
	bx = Fn4497(m, bw, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto b
	}
q:
	if l2 == 0 {
		goto h
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if bz&1 == 0 {
		goto h
	}
	bA = Fn3914(m, l0, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto b
	}
h:
	if H == 0 {
		goto i
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	bD = Fn9558(m, bC)
	a = m.M
	if bD == 0 {
		goto r
	}
	K = -1
	if l2 == 0 {
		g = K
		goto d
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if bE&1 == 0 {
		g = K
		goto d
	}
	bF = Fn3915(m, l0, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = K
	goto d
p:
	P = *I(p.Add(a, v(u(l0))+32))
	if P != 0 {
		af = P
		goto j
	}
	Q = *I(p.Add(a, v(u(l0))+28))
	if Q != 0 {
		ae = Q
		goto k
	}
	R = Fn1821(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = R
	if R == 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+40))
	l = Fn3934(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aC = Fn9558(m, aB)
	a = m.M
	if base.B2i32(aC == 0) == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if S == 0 {
		goto s
	}
	x = Fn3747(m, S, 529502, 989)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l))+12))
	aF = Fn9562(m, aE)
	a = m.M
	if x == 0 {
		goto b
	}
	y = x
	z = x
l:
	aJ = *I(p.Add(a, v(u(l0))+28))
	W = 2
	aK = Fn1826(m, aJ, W, W, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+24))
	if X != 0 {
		Z = X
		n = 0
		goto m
	}
	aM = *I(p.Add(a, v(u(l0))+28))
	aN = *I(p.Add(a, v(u(l0))+20))
	A = Fn1830(m, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if A != 0 {
		Z = A
		n = A
		goto m
	}
	Y = 0
	C = Y
	D = Y
n:
	aU = *I(p.Add(a, v(u(l0))+28))
	aV = Fn1823(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	ab = C
	ac = D
t:
	Fn3734(m, ab, 529502, 1019)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn3734(m, ac, 529502, 1020)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn3734(m, y, 529502, 1021)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+28))
	if ad != 0 {
		ae = ad
		goto k
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 529502, 1026, 85654)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(c))) = a2
	Fn2574(m, 15, 524325, 173533, c)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto b
	}
a:
	return 0
j:
	a9 = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l0, 9514512, c+44, c+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto u
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 529502, 1054, 85654)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+32)) = bd
	Fn2574(m, 15, 786693, 173533, c+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
k:
	E = Fn1827(m, ae, 85649)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = E
	if E != 0 {
		af = E
		goto j
	}
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 529502, 1038, 85654)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+16)) = a7
	Fn2574(m, 15, 524556, 268090, c+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
s:
	aG = *I(p.Add(a, v(u(l))+12))
	aH = Fn9562(m, aG)
	a = m.M
	T = 0
	V = Fn3578(m, 803062)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if V != 0 {
		y = T
		z = V
		goto l
	}
	y = T
	z = 150472
	goto l
m:
	aP = *I(p.Add(a, v(u(l0))+28))
	o = Fn1829(m, aP, Z, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if o == 0 {
		C = 0
		D = n
		goto n
	}
	aR = *I(p.Add(a, v(u(l0))+28))
	aa = 0
	aS = Fn1824(m, aR, o, aa, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		ab = o
		ac = n
		goto t
	}
	C = o
	D = n
	goto n
u:
	ag = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = ag
	F = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = F
	if F == 0 {
		goto e
	}
	d = F
	e = 0
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch ah + -1024 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	default:
	}
	if ah != 0 {
		f = e
		goto c
	}
	if e == 0 {
		goto e
	}
	ai = m.T0[e].(func(*base.Module, i) i)(m, ag)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	q = 16
	r = 2
F:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+q+-16)), 0, 4)))
	if aj == 0 {
		goto G
	}
	if 8388607 < u(aj) {
		goto b
	}
	q = q + 8
	r = r + 1
	goto F
e:
	bt = i(*B(p.Add(a, u(l0))))
	bu = bt | 1
	*B(p.Add(a, u(l0))) = b(bu)
	H = 0
	goto g
G:
	h = Fn3731(m, q, 529502, 1121)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = h
	if h == 0 {
		goto b
	}
	bq = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = bq
	al = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, u(h))) = al << 23 & 2139095040
	am = 1
	if u(am) < u(r) {
		goto H
	}
	an = am
I:
	s = 0
	G = an + -1
J:
	if G == 0 {
		goto K
	}
	ao = 8
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(ai+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+s+ao)), 0, 8))) = b8
	s = s + ao
	G = G + -1
	goto J
c:
	ak = d + 8
	*I(p.Add(a, v(u(c))+44)) = ak
	d = ak
	e = f
	goto v
B:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	f = bo
	goto c
A:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+84)) = bn
	f = e
	goto c
z:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+80)) = bm
	f = e
	goto c
C:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+68)) = bl
	f = e
	goto c
E:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+76)) = bk
	f = e
	goto c
D:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+72)) = bj
	f = e
	goto c
y:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+64)) = bi
	f = e
	goto c
x:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+60)) = bh
	f = e
	goto c
w:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+56)) = bg
	f = e
	goto c
H:
	an = r
	goto I
K:
	br = Fn2546(m, al, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
i:
	N = 0
	ap = l0 + 16
	aq = 1
	bO = *I(p.Add(a, v(u(l0))+12))
	bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4))), base.Ui32(aq)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = bP + aq
	bQ = i(*B(p.Add(a, u(l0))))
	bR = bQ | 2
	*B(p.Add(a, u(l0))) = b(bR)
	if k == 0 {
		t = N
		goto f
	}
	bS = *I(p.Add(a, v(u(c))+36))
	if bS != 1 {
		t = N
		goto f
	}
	bT = Fn3946(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		t = N
		goto f
	}
	ar = -1
	bV = *I(p.Add(a, v(u(l0))+12))
	bW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4))), base.Ui32(ar)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = bW + ar
	bX = i(*B(p.Add(a, u(l0))))
	bY = bX & 253
	*B(p.Add(a, u(l0))) = b(bY)
	t = 1
f:
	if H == 0 {
		goto o
	}
	bZ = *I(p.Add(a, v(u(l0))+4))
	b0 = Fn9562(m, bZ)
	a = m.M
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	b2 = Fn9562(m, b1)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+36))
	if b3 != 1 {
		goto o
	}
	b4 = *I(p.Add(a, v(u(l0))+40))
	b5 = Fn2406(m, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
o:
	b7 = *I(p.Add(a, v(u(c))+36))
	if t != 0 {
		goto L
	}
	as = b7
M:
	g = as
	goto d
r:
	bH = *I(p.Add(a, v(u(l0))+4))
	bI = Fn9564(m, bH)
	a = m.M
	if bI == 0 {
		goto i
	}
	bJ = *I(p.Add(a, v(u(k))+16))
	bK = Fn9562(m, bJ)
	a = m.M
	L = -1
	if l2 == 0 {
		g = L
		goto d
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if bL&1 == 0 {
		g = L
		goto d
	}
	bM = Fn3915(m, l0, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = L
	goto d
L:
	as = -1
	goto M
}
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, ar, c, G, H, as, at, au, av, aw, ax, r, ay, o, J, az i
	var aA, q, aB, aC, aD, aE, s, aF, aG, aH, t, aI, K, L, aJ, aK i
	var aL, aM, aN, aO, w, aP, f, x, aQ, aR, N, aS, aT, n, O, b i
	var aU, aV, aW, P, Q, R, d, aX, aY, aZ, e, a0, a1, a2, a3, a4 i
	var S, a5, T, a6, U, a7, a8, V, a9, ba, W, bb, bc, X, bd, be i
	var Y, y, bf, bg, bh, z, Z, bi, bj, bk, A, bl, bm, bn, bo, aa i
	var bp, ab, bq, ac, br, bs, bt, bu, bv, bw, bx, ad, by, bz, bA, bB i
	var ae, bC, bD, bE, bF, bG, af, bH, bI, bJ, bK, bL, ag, bM, bN, ah i
	var bO, bP, bQ, ai, bR, aj, bS, ak, bT, bU, bV, al, bW, am, bX, an i
	var bY, B, C, D, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca i
	var E, F, g, h, j, k, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, cn, ao, ap, co, aq i
	_, _ = bq, br
	l = 0
	ar = m.G0
	c = ar - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l
	*I(p.Add(a, v(u(c))+40)) = l
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = l
	*I(p.Add(a, v(u(c))+24)) = l
	if l0 == l {
		aq = l
		goto s
	}
	G = Fn3819(m, l1, 298090)
	a = m.M
	H = Fn3819(m, l1, 441262)
	a = m.M
	if G == 0 {
		goto d
	}
	as = Fn3853(m, G, c+36)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto d
	}
	if H == 0 {
		goto d
	}
	au = Fn3853(m, H, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto t
	}
d:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 530166, 83, 536498)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 786690, r, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = r
h:
	F = 0
	g = F
	h = E
	j = F
	k = F
b:
	cb = *I(p.Add(a, v(u(c))+36))
	Fn1363(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, v(u(c))+32))
	Fn1363(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(c))+28))
	Fn1363(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(c))+44))
	Fn1360(m, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, v(u(c))+40))
	Fn1360(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn4796(m, h, 1344)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn4796(m, k, 1344)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn4796(m, g, 1344)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ao = 0
	ap = j
u:
	Fn1420(m, ap)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aq = ao
s:
	m.G0 = c + 48
	return aq
t:
	o = 0
	if l2 == o {
		f = o
		x = o
		goto e
	}
	J = Fn3819(m, l1, 238667)
	a = m.M
	if J == 0 {
		goto v
	}
	az = Fn3822(m, J, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto i
	}
v:
	q = Fn3819(m, l1, 497850)
	a = m.M
	if q == 0 {
		goto j
	}
	aB = Fn3853(m, q, c+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 530166, 97, 536498)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 4, 786690, s, s)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		E = s
		goto h
	}
a:
	return 0
i:
	E = 0
	goto h
k:
	bZ = Fn4636(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn2573(m, 530166, 232, 536498)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn2574(m, 4, 171, 1558829, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = B
	h = C
	j = f
	k = D
	goto b
x:
	d = Fn4780(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn4563(m, d, l1, 14759280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		g = O
		h = b
		j = f
		k = d
		goto b
	}
	e = Fn4780(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn4563(m, e, l1, 14759328)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		g = e
		h = b
		j = f
		k = d
		goto b
	}
	a3 = *I(p.Add(a, v(u(c))+24))
	if a3 == 0 {
		goto f
	}
	if d != 0 {
		goto y
	}
	S = -1
z:
	if S != 0 {
		goto f
	}
	if e != 0 {
		goto A
	}
	T = -1
B:
	if T != 0 {
		goto f
	}
	if b != 0 {
		goto C
	}
	U = -1
D:
	if 1 < U {
		goto E
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 530166, 139, 536498)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 4, 786690, V, V)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
l:
	R = 0
	g = R
	h = P
	j = Q
	k = R
	goto b
e:
	aQ = *I(p.Add(a, v(u(c))+36))
	aR = *I(p.Add(a, v(u(c))+32))
	N = *I(p.Add(a, v(u(c))+28))
	aS = Fn4610(m, l0, aQ, aR, N)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		P = o
		Q = f
		goto l
	}
	n = 0
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = n
	*I(p.Add(a, v(u(c))+36)) = n
	if N == n {
		B = n
		C = n
		D = n
		goto k
	}
	O = 0
	b = Fn4780(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn4563(m, b, l1, 14759232)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto x
	}
	g = O
	h = b
	j = f
	k = 0
	goto b
j:
	aG = *I(p.Add(a, v(u(c))+24))
	if aG == 0 {
		f = 0
		x = q
		goto e
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = Fn1416(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	K = Fn3819(m, l1, 1070237)
	a = m.M
	L = Fn3819(m, l1, 1062390)
	a = m.M
	if K == 0 {
		goto g
	}
	aJ = Fn3853(m, K, c+44)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto g
	}
	if L == 0 {
		goto g
	}
	aL = Fn3853(m, L, c+40)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		f = t
		x = q
		goto e
	}
g:
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 530166, 111, 536498)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 786690, w, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = w
	Q = t
	goto l
c:
	if b != 0 {
		goto F
	}
	ai = -1
G:
	if ai != 0 {
		goto m
	}
	if d != 0 {
		goto H
	}
	aj = -1
I:
	if aj != 0 {
		goto m
	}
	if e != 0 {
		goto J
	}
	ak = -1
K:
	if ak == 0 {
		B = e
		C = b
		D = d
		goto k
	}
m:
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 530166, 223, 536498)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if b != 0 {
		goto L
	}
	al = -1
M:
	if d != 0 {
		goto N
	}
	am = -1
O:
	if e != 0 {
		goto P
	}
	an = -1
Q:
	*I(p.Add(a, v(u(c))+8)) = an
	*I(p.Add(a, v(u(c))+4)) = am
	*I(p.Add(a, u(c))) = al
	Fn2574(m, 4, 786691, 1559996, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
f:
	if b != 0 {
		goto R
	}
	ah = -1
S:
	if ah == 0 {
		goto c
	}
	bO = Fn4634(m, l0, b, d, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		g = e
		h = b
		j = f
		k = d
		goto b
	}
	goto c
y:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	S = a4
	goto z
A:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = a5
	goto B
E:
	if b != 0 {
		goto T
	}
	W = -1
U:
	if x != 0 {
		goto n
	}
	if W < 3 {
		goto n
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 530166, 149, 536498)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 4, 786690, X, X)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
C:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	U = a6
	goto D
T:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	W = ba
	goto U
n:
	if b != 0 {
		goto V
	}
	Y = -1
W:
	if Y != 2 {
		goto X
	}
	y = 0
	if b == y {
		z = y
		goto o
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bf <= y {
		z = 0
		goto o
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+0)), 0, 4)))
	z = bh
o:
	Z = 0
	if b == Z {
		A = Z
		goto p
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bi <= 1 {
		A = 0
		goto p
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+4)), 0, 4)))
	A = bk
p:
	bl = Fn4611(m, l0, z, A)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto Y
	}
	Fn2571(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2573(m, 530166, 158, 536498)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 4, 786691, aa, aa)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
X:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bA = Fn1358(m, bz)
	a = m.M
	if b != 0 {
		goto Z
	}
	ae = -1
aa:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bD = Fn4599(m, l0, bA, ae, bC, b, d, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto ab
	}
	Fn2571(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn2573(m, 530166, 190, 536498)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 4, 786691, af, af)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
V:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Y = be
	goto W
Y:
	if b == 0 {
		goto q
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ab == 0 {
		goto q
	}
	bq = Fn4787(m, b, ab+-1)
	a = m.M
q:
	if b == 0 {
		goto r
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ac == 0 {
		goto r
	}
	br = Fn4787(m, b, ac+-1)
	a = m.M
r:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bt = Fn1358(m, bs)
	a = m.M
	bu = Fn4733(m, l0, bt, 0, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 530166, 177, 536498)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 4, 786691, ad, ad)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
ab:
	bI = Fn4634(m, l0, b, d, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 530166, 199, 536498)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 4, 786691, ag, ag)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = e
	h = b
	j = f
	k = d
	goto b
Z:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ae = bB
	goto aa
R:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ah = bN
	goto S
F:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ai = bQ
	goto G
H:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aj = bR
	goto I
J:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = bS
	goto K
L:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	al = bV
	goto M
N:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	am = bW
	goto O
P:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	an = bX
	goto Q
w:
	b4 = *I(p.Add(a, v(u(c))+44))
	Fn1360(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, v(u(c))+40))
	Fn1360(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn4778(m, C)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn4778(m, D)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn4778(m, B)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ao = 1
	ap = f
	goto u
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, c, b, aw, R, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, S, aJ, aK, aL, aM, d, aN, T, U, V, aO, W, w, x, aP i
	var X, y, Y, z, aQ, A, Z, r, aR, aa, ab, C, ac, aS, ad, D i
	var aT, E, aU, aV, aW, aX, aY, aZ, a0, a1, ae, a2, a3, a4, af, a5 i
	var a6, a7, F, a8, a9, ba, bb, l, h, bc, ag, G, bd, be, bf, f i
	var bg, ah, s, bh, bi, bj, ai, bk, n, aj, k, ak, bl, al, H, bm i
	var bn, bo, e, o, bp, bq, am, K, br, an, bs, bt, L, t, bu, bv i
	var bw, bx, by, q, N, bz, ao, O, P, bA, bB, bC, g, bD, ap, bE i
	var aq, bF, bG, bH, bI, bJ, bK, bL, bM, ar, as, bN, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, at, b3, b4, b5, b6 i
	var au i
	var Q j
	av = m.G0
	c = av - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch l0 + -1 {
	case 0:
		goto h
	case 1:
		goto b
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	if l0 != 15 {
		goto b
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 140, 4)))
	bL = Fn5584(m, b, bJ, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto c
	}
b:
	au = 1
x:
	m.G0 = c + 16
	return au
c:
	au = 0
	goto x
i:
	Fn4991(m, o)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
j:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	if at == 0 {
		goto y
	}
	b3 = m.T0[at].(func(*base.Module, i) i)(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto c
	}
y:
	b5 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = b5 | 256
	goto b
k:
	b1 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = b1 | 128
	goto j
u:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	if ar == 0 {
		goto l
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	if as == 0 {
		goto l
	}
	bN = m.T0[as].(func(*base.Module, i) i)(m, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto c
	}
l:
	bP = *I(p.Add(a, v(u(b))+76))
	Fn4996(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(b))+80))
	Fn5015(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(b))+92))
	Fn1151(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(b))+96))
	Fn1151(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, v(u(b))+100))
	Fn4796(m, bX, 1660)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	Fn3734(m, bZ, 526274, 269)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
w:
	aK = Fn5569(m, b, 9490808, b+104, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto z
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, v(u(b))+72)) = aM | 1048576
z:
	d = Fn5370(m, b, 770, c+8, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = d
	if d == 0 {
		goto A
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	U = 1
	V = T | U
	*I(p.Add(a, v(u(b))+84)) = V
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if U <= aO {
		goto B
	}
	w = V
	x = 0
C:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aP < 1 {
		y = w
		Y = x
		goto D
	}
	X = w | 8
	*I(p.Add(a, v(u(b))+84)) = X
	y = X
	Y = x + 1
D:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aQ = base.B2i32(0 < z)
	if 0 < z {
		goto E
	}
	A = y
F:
	Z = Y + aQ
	if 1 < u(Z) {
		goto G
	}
	r = A
H:
	if 0 < z {
		goto I
	}
	if u(Z) < 2 {
		goto J
	}
I:
	*I(p.Add(a, v(u(b))+84)) = r
J:
	aR = *I(p.Add(a, v(u(d))+16))
	if aR < 1 {
		ab = r
		goto K
	}
	aa = r | 32
	*I(p.Add(a, v(u(b))+84)) = aa
	ab = aa
K:
	C = *I(p.Add(a, v(u(d))+12))
	if C == 0 {
		goto L
	}
	*I(p.Add(a, v(u(b))+84)) = ab | 64
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if 0 < ac {
		goto M
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	E = aS
m:
	*I(p.Add(a, v(u(b))+88)) = E & 32895
L:
	aU = *I(p.Add(a, u(d)))
	aV = *I(p.Add(a, v(u(b))+12))
	aW = Fn5021(m, aU, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(b))+84))
	if aY != 1 {
		goto n
	}
	aZ = *I(p.Add(a, u(d)))
	if aZ != 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+84)) = 3
n:
	if aW == 0 {
		goto o
	}
p:
	ae = Fn5370(m, b, 90, c+8, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = ae
	if ae != 0 {
		goto q
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a3 == -1 {
		goto q
	}
	a4 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = a4 | 128
q:
	af = Fn5370(m, b, 88, c+8, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = af
	if af != 0 {
		goto r
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a6 == -1 {
		goto r
	}
	a7 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = a7 | 128
r:
	F = Fn5370(m, b, 140, c+8, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = F
	if F != 0 {
		goto N
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a9 != -1 {
		goto O
	}
N:
	if F == 0 {
		goto s
	}
	ba = *I(p.Add(a, v(u(b))+92))
	if ba != 0 {
		goto s
	}
O:
	bb = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = bb | 128
s:
	l = *I(p.Add(a, v(u(b))+28))
	h = 0
P:
	if l != 0 {
		goto Q
	}
	ag = -1
R:
	if ag <= h {
		goto S
	}
	G = 0
	if l == G {
		f = G
		goto e
	}
	if h < 0 {
		f = G
		goto e
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bd <= h {
		f = 0
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+h<<2)), 0, 4)))
	f = bf
e:
	if f != 0 {
		goto T
	}
	ah = 0
U:
	s = Fn4149(m, ah)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if s != 857 {
		goto V
	}
	bi = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = bi | 4096
V:
	if f != 0 {
		goto W
	}
	ai = 0
X:
	if ai == 0 {
		goto d
	}
	if s == 90 {
		goto d
	}
	if s == 140 {
		goto d
	}
	if s == 770 {
		goto d
	}
	bk = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = bk | 512
S:
	n = *I(p.Add(a, v(u(b))+24))
	aj = 0
	k = aj
	ak = aj
Y:
	if n != 0 {
		goto Z
	}
	al = -1
aa:
	if al <= k {
		goto j
	}
	H = 0
	if n == H {
		e = H
		goto f
	}
	if k < 0 {
		e = H
		goto f
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bm <= k {
		e = 0
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+k<<2)), 0, 4)))
	e = bo
f:
	o = Fn5376(m, e, 771, c+12, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if o != 0 {
		goto ab
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if bq != -1 {
		goto k
	}
ab:
	if o == 0 {
		L = ak
		goto ac
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if am != 0 {
		an = am
		goto ad
	}
	K = Fn4780(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+100)) = K
	if K == 0 {
		goto i
	}
	an = K
ad:
	bs = Fn4792(m, an, o)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto i
	}
	L = o
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = L
	t = Fn5376(m, e, 141, c+12, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if t != 0 {
		goto ae
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if bv != -1 {
		goto k
	}
ae:
	if t == 0 {
		goto af
	}
	bw = Fn1030(m, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = bw
	Fn1154(m, t)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
ag:
	q = *I(p.Add(a, v(u(e))+20))
	N = 0
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = N
	if q != 0 {
		goto ai
	}
	ao = -1
aj:
	if ao <= N {
		goto ak
	}
	O = *I(p.Add(a, v(u(c))+12))
	P = 0
	if q == P {
		g = P
		goto g
	}
	if O < 0 {
		g = P
		goto g
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bA <= O {
		g = 0
		goto g
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+O<<2)), 0, 4)))
	g = bC
g:
	if g != 0 {
		goto al
	}
	ap = 0
am:
	if ap == 0 {
		goto t
	}
	if g != 0 {
		goto an
	}
	aq = 0
ao:
	bF = Fn4149(m, aq)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 771 {
		goto t
	}
	bH = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = bH | 512
ak:
	k = k + 1
	ak = L
	goto Y
h:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 32895
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = S
	*I(p.Add(a, v(u(b))+100)) = S
	*J(p.Add(a, v(u(b))+92)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = Q
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 14760772, 4)))
	*I(p.Add(a, v(u(b))+124)) = aJ
	goto b
v:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	if R == 0 {
		goto ap
	}
	ax = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
ap:
	az = *I(p.Add(a, v(u(b))+76))
	Fn4996(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(b))+80))
	Fn5015(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+92))
	Fn1151(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(b))+96))
	Fn1151(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(b))+100))
	Fn4796(m, aH, 1660)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto h
	}
a:
	return 0
o:
	a1 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = a1 | 128
	goto p
A:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a0 == -1 {
		goto p
	}
	goto o
B:
	W = T | 5
	*I(p.Add(a, v(u(b))+84)) = W
	w = W
	x = 1
	goto C
E:
	A = y | 16
	goto F
G:
	r = A | 2
	goto H
M:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = D
	if ac == 1 {
		E = D
		goto m
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 1, 1))))
	E = aT<<8 | D
	goto m
d:
	h = h + 1
	goto P
Q:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ag = bc
	goto R
T:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ah = bg
	goto U
W:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ai = base.B2i32(0 < bj)
	goto X
Z:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	al = bl
	goto aa
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = -1
	goto ag
t:
	bI = *I(p.Add(a, v(u(c))+12))
	N = bI + 1
	goto ah
ai:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ao = bz
	goto aj
al:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ap = base.B2i32(0 < bD)
	goto am
an:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aq = bE
	goto ao
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, c, aP, ae, q, aQ, aR, aS, aT, aU, P, g, e, l, aV, aW i
	var aX, aY, af, aZ, a0, ag, d, t, Q, a1, a2, a3, a4, ah, a5, a6 i
	var R, w, a7, a8, T, r, a9, ba, U, bb, bc, ai, bd, be, aj, x i
	var bf, D, bg, V, bh, bi, bj, bk, ak, bl, bm, bn, W, n, al, bo i
	var bp, bq, br, bs, bt, am, X, E, y, bu, an, ao, ap, f, aq, bv i
	var bw, ar, bx, as, at, Y, by, F, au, av, z, aw, bz, ax, bA, ay i
	var bB, bC, o, az, Z, aA, bD, bE, bF, bG, bH, h, G, bI, aB, aC i
	var aa, bJ, bK, bL, bM, ab, bN, H, aD, A, K, L, bO, bP, aE, aF i
	var bQ, s, bR, bS, N, bT, aG, O, ac, aH, bU, aI, aJ, aK, aL, bV i
	var bW, bX, bY, bZ, aM, b0, b1, aN, C, ad, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm j
	_, _, _, _, _, _ = aR, a9, bf, bh, bG, bS
	aO = m.G0
	c = aO - 224
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ae = aP & 74
	switch ae {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ae == 64 {
		q = 8
		goto d
	}
u:
	q = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aR = Fn7960(m, c+192, 10, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+192))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aU < 0 {
		goto w
	}
	P = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = P
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	l = P
j:
	if g != 0 {
		goto y
	}
	d = 0
	t = 1
k:
	if e != 0 {
		goto z
	}
	Q = 0
	if t == Q {
		w = Q
		goto e
	}
	h = Q
	G = l
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aB < 0 {
		goto A
	}
	aC = aB
B:
	if aC == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if 159 < aa-(c+16) {
		goto l
	}
	bJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bJ
	*I(p.Add(a, v(u(c))+12)) = aa + 4
l:
	bK = *I(p.Add(a, v(u(c))+188))
	bL = Fn8203(m, G, bK, l4, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bL
	ab = *I(p.Add(a, v(u(c))+12))
	if ab-(c+16) < 5 {
		goto c
	}
	bN = *I(p.Add(a, v(u(c))+212))
	H = i(*S(p.Add(a, v(u(c))+219)))
	if H < 0 {
		goto C
	}
	aD = H
D:
	if aD == 0 {
		goto c
	}
	A = ab + -4
	if c+16 == ab {
		s = H
		goto m
	}
	if u(A) <= u(c+16) {
		s = H
		goto m
	}
	K = c + 16
	L = A
E:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = bP
	*I(p.Add(a, u(L))) = bO
	aE = K + 4
	aF = L + -4
	if u(aE) < u(aF) {
		K = aE
		L = aF
		goto E
	}
	bQ = i(*B(p.Add(a, v(u(c))+219)))
	s = bQ
m:
	bR = *I(p.Add(a, v(u(c))+208))
	bS = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto F
	}
	N = c + 208
G:
	if u(A) <= u(c+16) {
		aK = N
		goto H
	}
	bT = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(s) < 0 {
		goto I
	}
	aG = s & 255
J:
	O = N
	ac = c + 16
K:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 125 < u((aH+-1)&255) {
		goto L
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bU != aH {
		goto M
	}
L:
	aI = O + base.B2i32(1 < N+aG-O)
	aJ = ac + 4
	if u(aJ) < u(A) {
		O = aI
		ac = aJ
		goto K
	}
	aK = aI
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto c
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(bV+-1) < u(aL) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	C = 1
	ad = 0
n:
	if h != 0 {
		goto O
	}
	if C != 0 {
		goto g
	}
h:
	cg = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < cg {
		goto P
	}
	ch = *I(p.Add(a, v(u(c))+192))
	ci = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
P:
	cj = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cj {
		goto Q
	}
	ck = *I(p.Add(a, v(u(c))+208))
	cl = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return ad
t:
	q = 0
	goto d
v:
	q = 16
	goto d
i:
	return 0
g:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cf | 2
	goto h
o:
	if C^base.B2i32(b6 == -1) != 0 {
		goto h
	}
	goto g
a:
	b8 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < b9 {
		goto R
	}
	ca = *I(p.Add(a, v(u(c))+192))
	cb = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
R:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cc {
		goto S
	}
	cd = *I(p.Add(a, v(u(c))+208))
	ce = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto i
w:
	P = aT
	goto x
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aV != aW {
		d = g
		t = 0
		goto k
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	af = m.T0[aY].(func(*base.Module, i) i)(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = base.B2i32(af == -1)
	if af == -1 {
		goto T
	}
	ag = g
U:
	d = ag
	t = a0
	goto k
T:
	ag = 0
	goto U
e:
	a7 = *I(p.Add(a, v(u(c))+188))
	a8 = *I(p.Add(a, v(u(c))+196))
	T = i(*S(p.Add(a, v(u(c))+203)))
	if T < 0 {
		goto V
	}
	r = T
W:
	if a7 != l+r {
		n = l
		goto X
	}
	if r < 1 {
		goto Y
	}
	a9 = Fn7960(m, c+192, r, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
Z:
	be = *I(p.Add(a, v(u(c))+200))
	aj = be&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+203)))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto aa
	}
	D = 10
ab:
	bg = *I(p.Add(a, v(u(c))+196))
	if x < 0 {
		goto ac
	}
	V = x
ad:
	if u(D) <= u(V) {
		goto ae
	}
	bh = Fn7960(m, c+192, D-V, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	bm = *I(p.Add(a, v(u(c))+192))
	bn = i(*S(p.Add(a, v(u(c))+203)))
	if bn < 0 {
		goto ag
	}
	W = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = W + r
	n = W
X:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if al != bo {
		goto ai
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = br
aj:
	X = base.I32_extend8_s(am)
	E = c + 188
	y = c + 8
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	an = c + 208
	ao = c + 12
	ap = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f != n {
		goto p
	}
	aq = X & 255
	bv = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if aq != bv {
		goto ak
	}
	ar = 43
al:
	*I(p.Add(a, u(E))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
am:
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = az
	Z = az
q:
	if Z != 0 {
		h = w
		G = n
		goto f
	}
	aA = *I(p.Add(a, v(u(d))+12))
	bD = *I(p.Add(a, v(u(d))+16))
	if aA != bD {
		goto an
	}
	bE = *I(p.Add(a, u(d)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	e = w
	l = n
	goto j
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a1 == a2 {
		goto ao
	}
	if t == 0 {
		h = e
		G = l
		goto f
	}
	w = e
	goto e
ao:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ah = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = base.B2i32(ah == -1)
	if ah == -1 {
		goto ap
	}
	R = e
aq:
	if t == a6 {
		h = R
		G = l
		goto f
	}
	w = R
	goto e
ap:
	R = 0
	goto aq
V:
	r = a8
	goto W
Y:
	U = r << 1
	if -1 < T {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = U
	bb = *I(p.Add(a, v(u(c))+192))
	ai = bb
as:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+U)), 0, 1))) = b(bd)
	goto Z
ar:
	bc = U & 126
	*B(p.Add(a, v(u(c))+203)) = b(bc)
	ai = c + 192
	goto as
ae:
	if -1 < x {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = aj
	bj = *I(p.Add(a, v(u(c))+192))
	ak = bj
au:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+D)), 0, 1))) = b(bl)
	goto af
aa:
	D = aj
	goto ab
ac:
	V = bg
	goto ad
at:
	bk = 10
	*B(p.Add(a, v(u(c))+203)) = b(bk)
	ak = c + 192
	goto au
ag:
	W = bm
	goto ah
ai:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = bt
	goto aj
p:
	if X != bu {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	if as < 0 {
		goto av
	}
	at = as
aw:
	if at == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 159 < Y-(c+16) {
		o = 0
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = by
	*I(p.Add(a, u(ao))) = Y + 4
	goto am
ak:
	bw = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if aq != bw {
		goto p
	}
	ar = 45
	goto al
b:
	Z = o
	goto q
r:
	F = -1
	au = Fn9462(m, ap, X, 26)
	a = m.M
	if au != 0 {
		goto ax
	}
	av = 9688042
ay:
	z = av - ap
	if 23 < z {
		o = F
		goto b
	}
	switch q + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	ay = 1
	*I(p.Add(a, u(E))) = f + ay
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bC + ay
	o = 0
	goto b
av:
	at = bx
	goto aw
ax:
	av = au
	goto ay
az:
	if q <= z {
		o = F
		goto b
	}
	goto s
aA:
	if z < 22 {
		goto s
	}
	if f == n {
		o = F
		goto b
	}
	if 2 < f-n {
		o = F
		goto b
	}
	aw = -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if bz != 48 {
		o = aw
		goto b
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ax
	*I(p.Add(a, u(E))) = f + 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bA)
	Z = ax
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aA + 1
	g = d
	e = w
	l = n
	goto j
A:
	aC = bI
	goto B
C:
	aD = bN
	goto D
F:
	N = bR
	goto G
I:
	aG = bT
	goto J
N:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bW != bX {
		C = 0
		ad = d
		goto n
	}
	bY = *I(p.Add(a, u(d)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 36, 4)))
	aM = m.T0[bZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = base.B2i32(aM == -1)
	if aM == -1 {
		goto aB
	}
	aN = d
aC:
	C = b1
	ad = aN
	goto n
aB:
	aN = 0
	goto aC
O:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if b2 == b3 {
		goto aD
	}
	if C == 0 {
		goto g
	}
	goto h
aD:
	b4 = *I(p.Add(a, u(h)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, c, aP, ae, q, aQ, aR, aS, aT, aU, P, g, e, l, aV, aW i
	var aX, aY, af, aZ, a0, ag, d, t, Q, a1, a2, a3, a4, ah, a5, a6 i
	var R, w, a7, a8, T, r, a9, ba, U, bb, bc, ai, bd, be, aj, x i
	var bf, D, bg, V, bh, bi, bj, bk, ak, bl, bm, bn, W, n, al, bo i
	var bp, bq, br, bs, bt, am, X, E, y, bu, an, ao, ap, f, aq, bv i
	var bw, ar, bx, as, at, Y, by, F, au, av, z, aw, bz, ax, bA, ay i
	var bB, bC, o, az, Z, aA, bD, bE, bF, bG, bH, h, G, bI, aB, aC i
	var aa, bJ, bK, bL, ab, bM, H, aD, A, K, L, bN, bO, aE, aF, bP i
	var s, bQ, bR, N, bS, aG, O, ac, aH, bT, aI, aJ, aK, aL, bU, bV i
	var bW, bX, bY, aM, bZ, b0, aN, C, ad, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm j
	_, _, _, _, _, _ = aR, a9, bf, bh, bG, bR
	aO = m.G0
	c = aO - 224
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ae = aP & 74
	switch ae {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ae == 64 {
		q = 8
		goto d
	}
u:
	q = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aR = Fn7960(m, c+192, 10, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+192))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aU < 0 {
		goto w
	}
	P = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = P
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	l = P
j:
	if g != 0 {
		goto y
	}
	d = 0
	t = 1
k:
	if e != 0 {
		goto z
	}
	Q = 0
	if t == Q {
		w = Q
		goto e
	}
	h = Q
	G = l
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aB < 0 {
		goto A
	}
	aC = aB
B:
	if aC == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if 159 < aa-(c+16) {
		goto l
	}
	bJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bJ
	*I(p.Add(a, v(u(c))+12)) = aa + 4
l:
	bK = *I(p.Add(a, v(u(c))+188))
	cl = Fn8206(m, G, bK, l4, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = cl
	ab = *I(p.Add(a, v(u(c))+12))
	if ab-(c+16) < 5 {
		goto c
	}
	bM = *I(p.Add(a, v(u(c))+212))
	H = i(*S(p.Add(a, v(u(c))+219)))
	if H < 0 {
		goto C
	}
	aD = H
D:
	if aD == 0 {
		goto c
	}
	A = ab + -4
	if c+16 == ab {
		s = H
		goto m
	}
	if u(A) <= u(c+16) {
		s = H
		goto m
	}
	K = c + 16
	L = A
E:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = bO
	*I(p.Add(a, u(L))) = bN
	aE = K + 4
	aF = L + -4
	if u(aE) < u(aF) {
		K = aE
		L = aF
		goto E
	}
	bP = i(*B(p.Add(a, v(u(c))+219)))
	s = bP
m:
	bQ = *I(p.Add(a, v(u(c))+208))
	bR = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto F
	}
	N = c + 208
G:
	if u(A) <= u(c+16) {
		aK = N
		goto H
	}
	bS = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(s) < 0 {
		goto I
	}
	aG = s & 255
J:
	O = N
	ac = c + 16
K:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 125 < u((aH+-1)&255) {
		goto L
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bT != aH {
		goto M
	}
L:
	aI = O + base.B2i32(1 < N+aG-O)
	aJ = ac + 4
	if u(aJ) < u(A) {
		O = aI
		ac = aJ
		goto K
	}
	aK = aI
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto c
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(bU+-1) < u(aL) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	C = 1
	ad = 0
n:
	if h != 0 {
		goto O
	}
	if C != 0 {
		goto g
	}
h:
	cf = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < cf {
		goto P
	}
	cg = *I(p.Add(a, v(u(c))+192))
	ch = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
P:
	ci = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < ci {
		goto Q
	}
	cj = *I(p.Add(a, v(u(c))+208))
	ck = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return ad
t:
	q = 0
	goto d
v:
	q = 16
	goto d
i:
	return 0
g:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ce | 2
	goto h
o:
	if C^base.B2i32(b5 == -1) != 0 {
		goto h
	}
	goto g
a:
	b7 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < b8 {
		goto R
	}
	b9 = *I(p.Add(a, v(u(c))+192))
	ca = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
R:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cb {
		goto S
	}
	cc = *I(p.Add(a, v(u(c))+208))
	cd = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto i
w:
	P = aT
	goto x
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aV != aW {
		d = g
		t = 0
		goto k
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	af = m.T0[aY].(func(*base.Module, i) i)(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = base.B2i32(af == -1)
	if af == -1 {
		goto T
	}
	ag = g
U:
	d = ag
	t = a0
	goto k
T:
	ag = 0
	goto U
e:
	a7 = *I(p.Add(a, v(u(c))+188))
	a8 = *I(p.Add(a, v(u(c))+196))
	T = i(*S(p.Add(a, v(u(c))+203)))
	if T < 0 {
		goto V
	}
	r = T
W:
	if a7 != l+r {
		n = l
		goto X
	}
	if r < 1 {
		goto Y
	}
	a9 = Fn7960(m, c+192, r, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
Z:
	be = *I(p.Add(a, v(u(c))+200))
	aj = be&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+203)))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto aa
	}
	D = 10
ab:
	bg = *I(p.Add(a, v(u(c))+196))
	if x < 0 {
		goto ac
	}
	V = x
ad:
	if u(D) <= u(V) {
		goto ae
	}
	bh = Fn7960(m, c+192, D-V, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	bm = *I(p.Add(a, v(u(c))+192))
	bn = i(*S(p.Add(a, v(u(c))+203)))
	if bn < 0 {
		goto ag
	}
	W = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = W + r
	n = W
X:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if al != bo {
		goto ai
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = br
aj:
	X = base.I32_extend8_s(am)
	E = c + 188
	y = c + 8
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	an = c + 208
	ao = c + 12
	ap = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f != n {
		goto p
	}
	aq = X & 255
	bv = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if aq != bv {
		goto ak
	}
	ar = 43
al:
	*I(p.Add(a, u(E))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
am:
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = az
	Z = az
q:
	if Z != 0 {
		h = w
		G = n
		goto f
	}
	aA = *I(p.Add(a, v(u(d))+12))
	bD = *I(p.Add(a, v(u(d))+16))
	if aA != bD {
		goto an
	}
	bE = *I(p.Add(a, u(d)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	e = w
	l = n
	goto j
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a1 == a2 {
		goto ao
	}
	if t == 0 {
		h = e
		G = l
		goto f
	}
	w = e
	goto e
ao:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ah = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = base.B2i32(ah == -1)
	if ah == -1 {
		goto ap
	}
	R = e
aq:
	if t == a6 {
		h = R
		G = l
		goto f
	}
	w = R
	goto e
ap:
	R = 0
	goto aq
V:
	r = a8
	goto W
Y:
	U = r << 1
	if -1 < T {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = U
	bb = *I(p.Add(a, v(u(c))+192))
	ai = bb
as:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+U)), 0, 1))) = b(bd)
	goto Z
ar:
	bc = U & 126
	*B(p.Add(a, v(u(c))+203)) = b(bc)
	ai = c + 192
	goto as
ae:
	if -1 < x {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = aj
	bj = *I(p.Add(a, v(u(c))+192))
	ak = bj
au:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+D)), 0, 1))) = b(bl)
	goto af
aa:
	D = aj
	goto ab
ac:
	V = bg
	goto ad
at:
	bk = 10
	*B(p.Add(a, v(u(c))+203)) = b(bk)
	ak = c + 192
	goto au
ag:
	W = bm
	goto ah
ai:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = bt
	goto aj
p:
	if X != bu {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	if as < 0 {
		goto av
	}
	at = as
aw:
	if at == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 159 < Y-(c+16) {
		o = 0
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = by
	*I(p.Add(a, u(ao))) = Y + 4
	goto am
ak:
	bw = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if aq != bw {
		goto p
	}
	ar = 45
	goto al
b:
	Z = o
	goto q
r:
	F = -1
	au = Fn9462(m, ap, X, 26)
	a = m.M
	if au != 0 {
		goto ax
	}
	av = 9688042
ay:
	z = av - ap
	if 23 < z {
		o = F
		goto b
	}
	switch q + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	ay = 1
	*I(p.Add(a, u(E))) = f + ay
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bC + ay
	o = 0
	goto b
av:
	at = bx
	goto aw
ax:
	av = au
	goto ay
az:
	if q <= z {
		o = F
		goto b
	}
	goto s
aA:
	if z < 22 {
		goto s
	}
	if f == n {
		o = F
		goto b
	}
	if 2 < f-n {
		o = F
		goto b
	}
	aw = -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if bz != 48 {
		o = aw
		goto b
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ax
	*I(p.Add(a, u(E))) = f + 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bA)
	Z = ax
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aA + 1
	g = d
	e = w
	l = n
	goto j
A:
	aC = bI
	goto B
C:
	aD = bM
	goto D
F:
	N = bQ
	goto G
I:
	aG = bS
	goto J
N:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bV != bW {
		C = 0
		ad = d
		goto n
	}
	bX = *I(p.Add(a, u(d)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 36, 4)))
	aM = m.T0[bY].(func(*base.Module, i) i)(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = base.B2i32(aM == -1)
	if aM == -1 {
		goto aB
	}
	aN = d
aC:
	C = b0
	ad = aN
	goto n
aB:
	aN = 0
	goto aC
O:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if b1 == b2 {
		goto aD
	}
	if C == 0 {
		goto g
	}
	goto h
aD:
	b3 = *I(p.Add(a, u(h)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 36, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aQ, c, aR, ag, r, aS, aT, aU, aV, aW, R, g, e, n, aX, aY i
	var aZ, a0, ah, a1, a2, ai, d, w, T, a3, a4, a5, a6, aj, a7, a8 i
	var U, x, a9, ba, V, s, bb, bc, W, bd, be, ak, bf, bg, al, y i
	var bh, E, bi, X, bj, bk, bl, bm, am, bn, bo, bp, Y, o, an, bq i
	var br, bs, bt, bu, bv, ao, Z, F, z, bw, ap, aq, ar, f, as, bx i
	var by, at, bz, au, av, aa, bA, G, aw, ax, A, ay, bB, az, bC, aA i
	var bD, bE, q, aB, ab, aC, bF, bG, bH, bI, bJ, l, K, bK, aD, aE i
	var ac, bL, bM, bN, bO, ad, bP, L, aF, C, N, O, bQ, bR, aG, aH i
	var bS, t, bT, bU, P, bV, aI, Q, ae, aJ, bW, aK, aL, aM, aN, bX i
	var bY, bZ, b0, b1, aO, b2, b3, aP, D, af, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co j
	_, _, _, _, _, _ = aT, bb, bh, bj, bI, bU
	aQ = m.G0
	c = aQ - 224
	m.G0 = c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ag = aR & 74
	switch ag {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ag == 64 {
		r = 8
		goto d
	}
u:
	r = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aT = Fn7960(m, c+192, 10, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(c))+192))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aW < 0 {
		goto w
	}
	R = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = R
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	n = R
j:
	if g != 0 {
		goto y
	}
	d = 0
	w = 1
k:
	if e != 0 {
		goto z
	}
	T = 0
	if w == T {
		x = T
		goto e
	}
	l = T
	K = n
f:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aD < 0 {
		goto A
	}
	aE = aD
B:
	if aE == 0 {
		goto l
	}
	ac = *I(p.Add(a, v(u(c))+12))
	if 159 < ac-(c+16) {
		goto l
	}
	bL = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bL
	*I(p.Add(a, v(u(c))+12)) = ac + 4
l:
	bM = *I(p.Add(a, v(u(c))+188))
	bN = Fn8209(m, K, bM, l4, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 2))) = h(bN)
	ad = *I(p.Add(a, v(u(c))+12))
	if ad-(c+16) < 5 {
		goto c
	}
	bP = *I(p.Add(a, v(u(c))+212))
	L = i(*S(p.Add(a, v(u(c))+219)))
	if L < 0 {
		goto C
	}
	aF = L
D:
	if aF == 0 {
		goto c
	}
	C = ad + -4
	if c+16 == ad {
		t = L
		goto m
	}
	if u(C) <= u(c+16) {
		t = L
		goto m
	}
	N = c + 16
	O = C
E:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(N))) = bR
	*I(p.Add(a, u(O))) = bQ
	aG = N + 4
	aH = O + -4
	if u(aG) < u(aH) {
		N = aG
		O = aH
		goto E
	}
	bS = i(*B(p.Add(a, v(u(c))+219)))
	t = bS
m:
	bT = *I(p.Add(a, v(u(c))+208))
	bU = base.B2i32(base.I32_extend8_s(t) < 0)
	if base.I32_extend8_s(t) < 0 {
		goto F
	}
	P = c + 208
G:
	if u(C) <= u(c+16) {
		aM = P
		goto H
	}
	bV = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(t) < 0 {
		goto I
	}
	aI = t & 255
J:
	Q = P
	ae = c + 16
K:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if 125 < u((aJ+-1)&255) {
		goto L
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if bW != aJ {
		goto M
	}
L:
	aK = Q + base.B2i32(1 < P+aI-Q)
	aL = ae + 4
	if u(aL) < u(C) {
		Q = aK
		ae = aL
		goto K
	}
	aM = aK
H:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if 125 < u((aN+-1)&255) {
		goto c
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(bX+-1) < u(aN) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	D = 1
	af = 0
n:
	if l != 0 {
		goto O
	}
	if D != 0 {
		goto g
	}
h:
	ci = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < ci {
		goto P
	}
	cj = *I(p.Add(a, v(u(c))+192))
	ck = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
P:
	cl = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cl {
		goto Q
	}
	cm = *I(p.Add(a, v(u(c))+208))
	cn = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return af
t:
	r = 0
	goto d
v:
	r = 16
	goto d
i:
	return 0
g:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ch | 2
	goto h
o:
	if D^base.B2i32(b8 == -1) != 0 {
		goto h
	}
	goto g
a:
	ca = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < cb {
		goto R
	}
	cc = *I(p.Add(a, v(u(c))+192))
	cd = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
R:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < ce {
		goto S
	}
	cf = *I(p.Add(a, v(u(c))+208))
	cg = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto i
w:
	R = aV
	goto x
y:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aX != aY {
		d = g
		w = 0
		goto k
	}
	aZ = *I(p.Add(a, u(g)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 36, 4)))
	ah = m.T0[a0].(func(*base.Module, i) i)(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = base.B2i32(ah == -1)
	if ah == -1 {
		goto T
	}
	ai = g
U:
	d = ai
	w = a2
	goto k
T:
	ai = 0
	goto U
e:
	a9 = *I(p.Add(a, v(u(c))+188))
	ba = *I(p.Add(a, v(u(c))+196))
	V = i(*S(p.Add(a, v(u(c))+203)))
	if V < 0 {
		goto V
	}
	s = V
W:
	if a9 != n+s {
		o = n
		goto X
	}
	if s < 1 {
		goto Y
	}
	bb = Fn7960(m, c+192, s, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
Z:
	bg = *I(p.Add(a, v(u(c))+200))
	al = bg&2147483647 + -1
	y = i(*S(p.Add(a, v(u(c))+203)))
	bh = base.B2i32(y < 0)
	if y < 0 {
		goto aa
	}
	E = 10
ab:
	bi = *I(p.Add(a, v(u(c))+196))
	if y < 0 {
		goto ac
	}
	X = y
ad:
	if u(E) <= u(X) {
		goto ae
	}
	bj = Fn7960(m, c+192, E-X, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
af:
	bo = *I(p.Add(a, v(u(c))+192))
	bp = i(*S(p.Add(a, v(u(c))+203)))
	if bp < 0 {
		goto ag
	}
	Y = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = Y + s
	o = Y
X:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if an != bq {
		goto ai
	}
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 36, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = bt
aj:
	Z = base.I32_extend8_s(ao)
	F = c + 188
	z = c + 8
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	ap = c + 208
	aq = c + 12
	ar = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if f != o {
		goto p
	}
	as = Z & 255
	bx = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if as != bx {
		goto ak
	}
	at = 43
al:
	*I(p.Add(a, u(F))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(at)
am:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aB
	ab = aB
q:
	if ab != 0 {
		l = x
		K = o
		goto f
	}
	aC = *I(p.Add(a, v(u(d))+12))
	bF = *I(p.Add(a, v(u(d))+16))
	if aC != bF {
		goto an
	}
	bG = *I(p.Add(a, u(d)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 40, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = d
	e = x
	n = o
	goto j
z:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a3 == a4 {
		goto ao
	}
	if w == 0 {
		l = e
		K = n
		goto f
	}
	x = e
	goto e
ao:
	a5 = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 36, 4)))
	aj = m.T0[a6].(func(*base.Module, i) i)(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = base.B2i32(aj == -1)
	if aj == -1 {
		goto ap
	}
	U = e
aq:
	if w == a8 {
		l = U
		K = n
		goto f
	}
	x = U
	goto e
ap:
	U = 0
	goto aq
V:
	s = ba
	goto W
Y:
	W = s << 1
	if -1 < V {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = W
	bd = *I(p.Add(a, v(u(c))+192))
	ak = bd
as:
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+W)), 0, 1))) = b(bf)
	goto Z
ar:
	be = W & 126
	*B(p.Add(a, v(u(c))+203)) = b(be)
	ak = c + 192
	goto as
ae:
	if -1 < y {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = al
	bl = *I(p.Add(a, v(u(c))+192))
	am = bl
au:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am+E)), 0, 1))) = b(bn)
	goto af
aa:
	E = al
	goto ab
ac:
	X = bi
	goto ad
at:
	bm = 10
	*B(p.Add(a, v(u(c))+203)) = b(bm)
	am = c + 192
	goto au
ag:
	Y = bo
	goto ah
ai:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ao = bv
	goto aj
p:
	if Z != bw {
		goto r
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 11, 1))))
	if au < 0 {
		goto av
	}
	av = au
aw:
	if av == 0 {
		goto r
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if 159 < aa-(c+16) {
		q = 0
		goto b
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bA
	*I(p.Add(a, u(aq))) = aa + 4
	goto am
ak:
	by = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if as != by {
		goto p
	}
	at = 45
	goto al
b:
	ab = q
	goto q
r:
	G = -1
	aw = Fn9462(m, ar, Z, 26)
	a = m.M
	if aw != 0 {
		goto ax
	}
	ax = 9688042
ay:
	A = ax - ar
	if 23 < A {
		q = G
		goto b
	}
	switch r + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	aA = 1
	*I(p.Add(a, u(F))) = f + aA
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bD)
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = bE + aA
	q = 0
	goto b
av:
	av = bz
	goto aw
ax:
	ax = aw
	goto ay
az:
	if r <= A {
		q = G
		goto b
	}
	goto s
aA:
	if A < 22 {
		goto s
	}
	if f == o {
		q = G
		goto b
	}
	if 2 < f-o {
		q = G
		goto b
	}
	ay = -1
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+ay)), 0, 1))))
	if bB != 48 {
		q = ay
		goto b
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = az
	*I(p.Add(a, u(F))) = f + 1
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bC)
	ab = az
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aC + 1
	g = d
	e = x
	n = o
	goto j
A:
	aE = bK
	goto B
C:
	aF = bP
	goto D
F:
	P = bT
	goto G
I:
	aI = bV
	goto J
N:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bY != bZ {
		D = 0
		af = d
		goto n
	}
	b0 = *I(p.Add(a, u(d)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 36, 4)))
	aO = m.T0[b1].(func(*base.Module, i) i)(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = base.B2i32(aO == -1)
	if aO == -1 {
		goto aB
	}
	aP = d
aC:
	D = b3
	af = aP
	goto n
aB:
	aP = 0
	goto aC
O:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if b4 == b5 {
		goto aD
	}
	if D == 0 {
		goto g
	}
	goto h
aD:
	b6 = *I(p.Add(a, u(l)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 36, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, l)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, c, aP, ae, q, aQ, aR, aS, aT, aU, P, g, e, l, aV, aW i
	var aX, aY, af, aZ, a0, ag, d, t, Q, a1, a2, a3, a4, ah, a5, a6 i
	var R, w, a7, a8, T, r, a9, ba, U, bb, bc, ai, bd, be, aj, x i
	var bf, D, bg, V, bh, bi, bj, bk, ak, bl, bm, bn, W, n, al, bo i
	var bp, bq, br, bs, bt, am, X, E, y, bu, an, ao, ap, f, aq, bv i
	var bw, ar, bx, as, at, Y, by, F, au, av, z, aw, bz, ax, bA, ay i
	var bB, bC, o, az, Z, aA, bD, bE, bF, bG, bH, h, G, bI, aB, aC i
	var aa, bJ, bK, bL, bM, ab, bN, H, aD, A, K, L, bO, bP, aE, aF i
	var bQ, s, bR, bS, N, bT, aG, O, ac, aH, bU, aI, aJ, aK, aL, bV i
	var bW, bX, bY, bZ, aM, b0, b1, aN, C, ad, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm j
	_, _, _, _, _, _ = aR, a9, bf, bh, bG, bS
	aO = m.G0
	c = aO - 224
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ae = aP & 74
	switch ae {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ae == 64 {
		q = 8
		goto d
	}
u:
	q = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aR = Fn7960(m, c+192, 10, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+192))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aU < 0 {
		goto w
	}
	P = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = P
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	l = P
j:
	if g != 0 {
		goto y
	}
	d = 0
	t = 1
k:
	if e != 0 {
		goto z
	}
	Q = 0
	if t == Q {
		w = Q
		goto e
	}
	h = Q
	G = l
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aB < 0 {
		goto A
	}
	aC = aB
B:
	if aC == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if 159 < aa-(c+16) {
		goto l
	}
	bJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bJ
	*I(p.Add(a, v(u(c))+12)) = aa + 4
l:
	bK = *I(p.Add(a, v(u(c))+188))
	bL = Fn8212(m, G, bK, l4, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bL
	ab = *I(p.Add(a, v(u(c))+12))
	if ab-(c+16) < 5 {
		goto c
	}
	bN = *I(p.Add(a, v(u(c))+212))
	H = i(*S(p.Add(a, v(u(c))+219)))
	if H < 0 {
		goto C
	}
	aD = H
D:
	if aD == 0 {
		goto c
	}
	A = ab + -4
	if c+16 == ab {
		s = H
		goto m
	}
	if u(A) <= u(c+16) {
		s = H
		goto m
	}
	K = c + 16
	L = A
E:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = bP
	*I(p.Add(a, u(L))) = bO
	aE = K + 4
	aF = L + -4
	if u(aE) < u(aF) {
		K = aE
		L = aF
		goto E
	}
	bQ = i(*B(p.Add(a, v(u(c))+219)))
	s = bQ
m:
	bR = *I(p.Add(a, v(u(c))+208))
	bS = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto F
	}
	N = c + 208
G:
	if u(A) <= u(c+16) {
		aK = N
		goto H
	}
	bT = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(s) < 0 {
		goto I
	}
	aG = s & 255
J:
	O = N
	ac = c + 16
K:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 125 < u((aH+-1)&255) {
		goto L
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bU != aH {
		goto M
	}
L:
	aI = O + base.B2i32(1 < N+aG-O)
	aJ = ac + 4
	if u(aJ) < u(A) {
		O = aI
		ac = aJ
		goto K
	}
	aK = aI
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto c
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(bV+-1) < u(aL) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	C = 1
	ad = 0
n:
	if h != 0 {
		goto O
	}
	if C != 0 {
		goto g
	}
h:
	cg = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < cg {
		goto P
	}
	ch = *I(p.Add(a, v(u(c))+192))
	ci = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
P:
	cj = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cj {
		goto Q
	}
	ck = *I(p.Add(a, v(u(c))+208))
	cl = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return ad
t:
	q = 0
	goto d
v:
	q = 16
	goto d
i:
	return 0
g:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cf | 2
	goto h
o:
	if C^base.B2i32(b6 == -1) != 0 {
		goto h
	}
	goto g
a:
	b8 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < b9 {
		goto R
	}
	ca = *I(p.Add(a, v(u(c))+192))
	cb = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
R:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cc {
		goto S
	}
	cd = *I(p.Add(a, v(u(c))+208))
	ce = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto i
w:
	P = aT
	goto x
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aV != aW {
		d = g
		t = 0
		goto k
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	af = m.T0[aY].(func(*base.Module, i) i)(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = base.B2i32(af == -1)
	if af == -1 {
		goto T
	}
	ag = g
U:
	d = ag
	t = a0
	goto k
T:
	ag = 0
	goto U
e:
	a7 = *I(p.Add(a, v(u(c))+188))
	a8 = *I(p.Add(a, v(u(c))+196))
	T = i(*S(p.Add(a, v(u(c))+203)))
	if T < 0 {
		goto V
	}
	r = T
W:
	if a7 != l+r {
		n = l
		goto X
	}
	if r < 1 {
		goto Y
	}
	a9 = Fn7960(m, c+192, r, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
Z:
	be = *I(p.Add(a, v(u(c))+200))
	aj = be&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+203)))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto aa
	}
	D = 10
ab:
	bg = *I(p.Add(a, v(u(c))+196))
	if x < 0 {
		goto ac
	}
	V = x
ad:
	if u(D) <= u(V) {
		goto ae
	}
	bh = Fn7960(m, c+192, D-V, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	bm = *I(p.Add(a, v(u(c))+192))
	bn = i(*S(p.Add(a, v(u(c))+203)))
	if bn < 0 {
		goto ag
	}
	W = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = W + r
	n = W
X:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if al != bo {
		goto ai
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = br
aj:
	X = base.I32_extend8_s(am)
	E = c + 188
	y = c + 8
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	an = c + 208
	ao = c + 12
	ap = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f != n {
		goto p
	}
	aq = X & 255
	bv = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if aq != bv {
		goto ak
	}
	ar = 43
al:
	*I(p.Add(a, u(E))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
am:
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = az
	Z = az
q:
	if Z != 0 {
		h = w
		G = n
		goto f
	}
	aA = *I(p.Add(a, v(u(d))+12))
	bD = *I(p.Add(a, v(u(d))+16))
	if aA != bD {
		goto an
	}
	bE = *I(p.Add(a, u(d)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	e = w
	l = n
	goto j
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a1 == a2 {
		goto ao
	}
	if t == 0 {
		h = e
		G = l
		goto f
	}
	w = e
	goto e
ao:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ah = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = base.B2i32(ah == -1)
	if ah == -1 {
		goto ap
	}
	R = e
aq:
	if t == a6 {
		h = R
		G = l
		goto f
	}
	w = R
	goto e
ap:
	R = 0
	goto aq
V:
	r = a8
	goto W
Y:
	U = r << 1
	if -1 < T {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = U
	bb = *I(p.Add(a, v(u(c))+192))
	ai = bb
as:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+U)), 0, 1))) = b(bd)
	goto Z
ar:
	bc = U & 126
	*B(p.Add(a, v(u(c))+203)) = b(bc)
	ai = c + 192
	goto as
ae:
	if -1 < x {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = aj
	bj = *I(p.Add(a, v(u(c))+192))
	ak = bj
au:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+D)), 0, 1))) = b(bl)
	goto af
aa:
	D = aj
	goto ab
ac:
	V = bg
	goto ad
at:
	bk = 10
	*B(p.Add(a, v(u(c))+203)) = b(bk)
	ak = c + 192
	goto au
ag:
	W = bm
	goto ah
ai:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = bt
	goto aj
p:
	if X != bu {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	if as < 0 {
		goto av
	}
	at = as
aw:
	if at == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 159 < Y-(c+16) {
		o = 0
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = by
	*I(p.Add(a, u(ao))) = Y + 4
	goto am
ak:
	bw = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if aq != bw {
		goto p
	}
	ar = 45
	goto al
b:
	Z = o
	goto q
r:
	F = -1
	au = Fn9462(m, ap, X, 26)
	a = m.M
	if au != 0 {
		goto ax
	}
	av = 9688042
ay:
	z = av - ap
	if 23 < z {
		o = F
		goto b
	}
	switch q + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	ay = 1
	*I(p.Add(a, u(E))) = f + ay
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bC + ay
	o = 0
	goto b
av:
	at = bx
	goto aw
ax:
	av = au
	goto ay
az:
	if q <= z {
		o = F
		goto b
	}
	goto s
aA:
	if z < 22 {
		goto s
	}
	if f == n {
		o = F
		goto b
	}
	if 2 < f-n {
		o = F
		goto b
	}
	aw = -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if bz != 48 {
		o = aw
		goto b
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ax
	*I(p.Add(a, u(E))) = f + 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bA)
	Z = ax
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aA + 1
	g = d
	e = w
	l = n
	goto j
A:
	aC = bI
	goto B
C:
	aD = bN
	goto D
F:
	N = bR
	goto G
I:
	aG = bT
	goto J
N:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bW != bX {
		C = 0
		ad = d
		goto n
	}
	bY = *I(p.Add(a, u(d)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 36, 4)))
	aM = m.T0[bZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = base.B2i32(aM == -1)
	if aM == -1 {
		goto aB
	}
	aN = d
aC:
	C = b1
	ad = aN
	goto n
aB:
	aN = 0
	goto aC
O:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if b2 == b3 {
		goto aD
	}
	if C == 0 {
		goto g
	}
	goto h
aD:
	b4 = *I(p.Add(a, u(h)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, c, aP, ae, q, aQ, aR, aS, aT, aU, P, g, e, l, aV, aW i
	var aX, aY, af, aZ, a0, ag, d, t, Q, a1, a2, a3, a4, ah, a5, a6 i
	var R, w, a7, a8, T, r, a9, ba, U, bb, bc, ai, bd, be, aj, x i
	var bf, D, bg, V, bh, bi, bj, bk, ak, bl, bm, bn, W, n, al, bo i
	var bp, bq, br, bs, bt, am, X, E, y, bu, an, ao, ap, f, aq, bv i
	var bw, ar, bx, as, at, Y, by, F, au, av, z, aw, bz, ax, bA, ay i
	var bB, bC, o, az, Z, aA, bD, bE, bF, bG, bH, h, G, bI, aB, aC i
	var aa, bJ, bK, bL, bM, ab, bN, H, aD, A, K, L, bO, bP, aE, aF i
	var bQ, s, bR, bS, N, bT, aG, O, ac, aH, bU, aI, aJ, aK, aL, bV i
	var bW, bX, bY, bZ, aM, b0, b1, aN, C, ad, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm j
	_, _, _, _, _, _ = aR, a9, bf, bh, bG, bS
	aO = m.G0
	c = aO - 224
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ae = aP & 74
	switch ae {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ae == 64 {
		q = 8
		goto d
	}
u:
	q = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aR = Fn7960(m, c+192, 10, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+192))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aU < 0 {
		goto w
	}
	P = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = P
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	l = P
j:
	if g != 0 {
		goto y
	}
	d = 0
	t = 1
k:
	if e != 0 {
		goto z
	}
	Q = 0
	if t == Q {
		w = Q
		goto e
	}
	h = Q
	G = l
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aB < 0 {
		goto A
	}
	aC = aB
B:
	if aC == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if 159 < aa-(c+16) {
		goto l
	}
	bJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bJ
	*I(p.Add(a, v(u(c))+12)) = aa + 4
l:
	bK = *I(p.Add(a, v(u(c))+188))
	bL = Fn8215(m, G, bK, l4, q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = bL
	ab = *I(p.Add(a, v(u(c))+12))
	if ab-(c+16) < 5 {
		goto c
	}
	bN = *I(p.Add(a, v(u(c))+212))
	H = i(*S(p.Add(a, v(u(c))+219)))
	if H < 0 {
		goto C
	}
	aD = H
D:
	if aD == 0 {
		goto c
	}
	A = ab + -4
	if c+16 == ab {
		s = H
		goto m
	}
	if u(A) <= u(c+16) {
		s = H
		goto m
	}
	K = c + 16
	L = A
E:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = bP
	*I(p.Add(a, u(L))) = bO
	aE = K + 4
	aF = L + -4
	if u(aE) < u(aF) {
		K = aE
		L = aF
		goto E
	}
	bQ = i(*B(p.Add(a, v(u(c))+219)))
	s = bQ
m:
	bR = *I(p.Add(a, v(u(c))+208))
	bS = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto F
	}
	N = c + 208
G:
	if u(A) <= u(c+16) {
		aK = N
		goto H
	}
	bT = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(s) < 0 {
		goto I
	}
	aG = s & 255
J:
	O = N
	ac = c + 16
K:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 125 < u((aH+-1)&255) {
		goto L
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bU != aH {
		goto M
	}
L:
	aI = O + base.B2i32(1 < N+aG-O)
	aJ = ac + 4
	if u(aJ) < u(A) {
		O = aI
		ac = aJ
		goto K
	}
	aK = aI
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto c
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(bV+-1) < u(aL) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	C = 1
	ad = 0
n:
	if h != 0 {
		goto O
	}
	if C != 0 {
		goto g
	}
h:
	cg = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < cg {
		goto P
	}
	ch = *I(p.Add(a, v(u(c))+192))
	ci = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
P:
	cj = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cj {
		goto Q
	}
	ck = *I(p.Add(a, v(u(c))+208))
	cl = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return ad
t:
	q = 0
	goto d
v:
	q = 16
	goto d
i:
	return 0
g:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cf | 2
	goto h
o:
	if C^base.B2i32(b6 == -1) != 0 {
		goto h
	}
	goto g
a:
	b8 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < b9 {
		goto R
	}
	ca = *I(p.Add(a, v(u(c))+192))
	cb = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
R:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cc {
		goto S
	}
	cd = *I(p.Add(a, v(u(c))+208))
	ce = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto i
w:
	P = aT
	goto x
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aV != aW {
		d = g
		t = 0
		goto k
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	af = m.T0[aY].(func(*base.Module, i) i)(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = base.B2i32(af == -1)
	if af == -1 {
		goto T
	}
	ag = g
U:
	d = ag
	t = a0
	goto k
T:
	ag = 0
	goto U
e:
	a7 = *I(p.Add(a, v(u(c))+188))
	a8 = *I(p.Add(a, v(u(c))+196))
	T = i(*S(p.Add(a, v(u(c))+203)))
	if T < 0 {
		goto V
	}
	r = T
W:
	if a7 != l+r {
		n = l
		goto X
	}
	if r < 1 {
		goto Y
	}
	a9 = Fn7960(m, c+192, r, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
Z:
	be = *I(p.Add(a, v(u(c))+200))
	aj = be&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+203)))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto aa
	}
	D = 10
ab:
	bg = *I(p.Add(a, v(u(c))+196))
	if x < 0 {
		goto ac
	}
	V = x
ad:
	if u(D) <= u(V) {
		goto ae
	}
	bh = Fn7960(m, c+192, D-V, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	bm = *I(p.Add(a, v(u(c))+192))
	bn = i(*S(p.Add(a, v(u(c))+203)))
	if bn < 0 {
		goto ag
	}
	W = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = W + r
	n = W
X:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if al != bo {
		goto ai
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = br
aj:
	X = base.I32_extend8_s(am)
	E = c + 188
	y = c + 8
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	an = c + 208
	ao = c + 12
	ap = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f != n {
		goto p
	}
	aq = X & 255
	bv = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if aq != bv {
		goto ak
	}
	ar = 43
al:
	*I(p.Add(a, u(E))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
am:
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = az
	Z = az
q:
	if Z != 0 {
		h = w
		G = n
		goto f
	}
	aA = *I(p.Add(a, v(u(d))+12))
	bD = *I(p.Add(a, v(u(d))+16))
	if aA != bD {
		goto an
	}
	bE = *I(p.Add(a, u(d)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	e = w
	l = n
	goto j
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a1 == a2 {
		goto ao
	}
	if t == 0 {
		h = e
		G = l
		goto f
	}
	w = e
	goto e
ao:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ah = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = base.B2i32(ah == -1)
	if ah == -1 {
		goto ap
	}
	R = e
aq:
	if t == a6 {
		h = R
		G = l
		goto f
	}
	w = R
	goto e
ap:
	R = 0
	goto aq
V:
	r = a8
	goto W
Y:
	U = r << 1
	if -1 < T {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = U
	bb = *I(p.Add(a, v(u(c))+192))
	ai = bb
as:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+U)), 0, 1))) = b(bd)
	goto Z
ar:
	bc = U & 126
	*B(p.Add(a, v(u(c))+203)) = b(bc)
	ai = c + 192
	goto as
ae:
	if -1 < x {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = aj
	bj = *I(p.Add(a, v(u(c))+192))
	ak = bj
au:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+D)), 0, 1))) = b(bl)
	goto af
aa:
	D = aj
	goto ab
ac:
	V = bg
	goto ad
at:
	bk = 10
	*B(p.Add(a, v(u(c))+203)) = b(bk)
	ak = c + 192
	goto au
ag:
	W = bm
	goto ah
ai:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = bt
	goto aj
p:
	if X != bu {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	if as < 0 {
		goto av
	}
	at = as
aw:
	if at == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 159 < Y-(c+16) {
		o = 0
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = by
	*I(p.Add(a, u(ao))) = Y + 4
	goto am
ak:
	bw = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if aq != bw {
		goto p
	}
	ar = 45
	goto al
b:
	Z = o
	goto q
r:
	F = -1
	au = Fn9462(m, ap, X, 26)
	a = m.M
	if au != 0 {
		goto ax
	}
	av = 9688042
ay:
	z = av - ap
	if 23 < z {
		o = F
		goto b
	}
	switch q + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	ay = 1
	*I(p.Add(a, u(E))) = f + ay
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bC + ay
	o = 0
	goto b
av:
	at = bx
	goto aw
ax:
	av = au
	goto ay
az:
	if q <= z {
		o = F
		goto b
	}
	goto s
aA:
	if z < 22 {
		goto s
	}
	if f == n {
		o = F
		goto b
	}
	if 2 < f-n {
		o = F
		goto b
	}
	aw = -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if bz != 48 {
		o = aw
		goto b
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ax
	*I(p.Add(a, u(E))) = f + 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bA)
	Z = ax
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aA + 1
	g = d
	e = w
	l = n
	goto j
A:
	aC = bI
	goto B
C:
	aD = bN
	goto D
F:
	N = bR
	goto G
I:
	aG = bT
	goto J
N:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bW != bX {
		C = 0
		ad = d
		goto n
	}
	bY = *I(p.Add(a, u(d)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 36, 4)))
	aM = m.T0[bZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = base.B2i32(aM == -1)
	if aM == -1 {
		goto aB
	}
	aN = d
aC:
	C = b1
	ad = aN
	goto n
aB:
	aN = 0
	goto aC
O:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if b2 == b3 {
		goto aD
	}
	if C == 0 {
		goto g
	}
	goto h
aD:
	b4 = *I(p.Add(a, u(h)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, c, aP, ae, q, aQ, aR, aS, aT, aU, P, g, e, l, aV, aW i
	var aX, aY, af, aZ, a0, ag, d, t, Q, a1, a2, a3, a4, ah, a5, a6 i
	var R, w, a7, a8, T, r, a9, ba, U, bb, bc, ai, bd, be, aj, x i
	var bf, D, bg, V, bh, bi, bj, bk, ak, bl, bm, bn, W, n, al, bo i
	var bp, bq, br, bs, bt, am, X, E, y, bu, an, ao, ap, f, aq, bv i
	var bw, ar, bx, as, at, Y, by, F, au, av, z, aw, bz, ax, bA, ay i
	var bB, bC, o, az, Z, aA, bD, bE, bF, bG, bH, h, G, bI, aB, aC i
	var aa, bJ, bK, bL, ab, bM, H, aD, A, K, L, bN, bO, aE, aF, bP i
	var s, bQ, bR, N, bS, aG, O, ac, aH, bT, aI, aJ, aK, aL, bU, bV i
	var bW, bX, bY, aM, bZ, b0, aN, C, ad, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm j
	_, _, _, _, _, _ = aR, a9, bf, bh, bG, bR
	aO = m.G0
	c = aO - 224
	m.G0 = c
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ae = aP & 74
	switch ae {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8:
		goto v
	default:
	}
	if ae == 64 {
		q = 8
		goto d
	}
u:
	q = 10
d:
	Fn8201(m, c+208, l3, c+223)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	aR = Fn7960(m, c+192, 10, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+192))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if aU < 0 {
		goto w
	}
	P = c + 192
x:
	*I(p.Add(a, v(u(c))+188)) = P
	*I(p.Add(a, v(u(c))+12)) = c + 16
	*I(p.Add(a, v(u(c))+8)) = 0
	g = l1
	e = l2
	l = P
j:
	if g != 0 {
		goto y
	}
	d = 0
	t = 1
k:
	if e != 0 {
		goto z
	}
	Q = 0
	if t == Q {
		w = Q
		goto e
	}
	h = Q
	G = l
f:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if aB < 0 {
		goto A
	}
	aC = aB
B:
	if aC == 0 {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+12))
	if 159 < aa-(c+16) {
		goto l
	}
	bJ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bJ
	*I(p.Add(a, v(u(c))+12)) = aa + 4
l:
	bK = *I(p.Add(a, v(u(c))+188))
	cl = Fn8218(m, G, bK, l4, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = cl
	ab = *I(p.Add(a, v(u(c))+12))
	if ab-(c+16) < 5 {
		goto c
	}
	bM = *I(p.Add(a, v(u(c))+212))
	H = i(*S(p.Add(a, v(u(c))+219)))
	if H < 0 {
		goto C
	}
	aD = H
D:
	if aD == 0 {
		goto c
	}
	A = ab + -4
	if c+16 == ab {
		s = H
		goto m
	}
	if u(A) <= u(c+16) {
		s = H
		goto m
	}
	K = c + 16
	L = A
E:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, u(K))) = bO
	*I(p.Add(a, u(L))) = bN
	aE = K + 4
	aF = L + -4
	if u(aE) < u(aF) {
		K = aE
		L = aF
		goto E
	}
	bP = i(*B(p.Add(a, v(u(c))+219)))
	s = bP
m:
	bQ = *I(p.Add(a, v(u(c))+208))
	bR = base.B2i32(base.I32_extend8_s(s) < 0)
	if base.I32_extend8_s(s) < 0 {
		goto F
	}
	N = c + 208
G:
	if u(A) <= u(c+16) {
		aK = N
		goto H
	}
	bS = *I(p.Add(a, v(u(c))+212))
	if base.I32_extend8_s(s) < 0 {
		goto I
	}
	aG = s & 255
J:
	O = N
	ac = c + 16
K:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 125 < u((aH+-1)&255) {
		goto L
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bT != aH {
		goto M
	}
L:
	aI = O + base.B2i32(1 < N+aG-O)
	aJ = ac + 4
	if u(aJ) < u(A) {
		O = aI
		ac = aJ
		goto K
	}
	aK = aI
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if 125 < u((aL+-1)&255) {
		goto c
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(bU+-1) < u(aL) {
		goto c
	}
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
c:
	if d != 0 {
		goto N
	}
	C = 1
	ad = 0
n:
	if h != 0 {
		goto O
	}
	if C != 0 {
		goto g
	}
h:
	cf = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < cf {
		goto P
	}
	cg = *I(p.Add(a, v(u(c))+192))
	ch = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
P:
	ci = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < ci {
		goto Q
	}
	cj = *I(p.Add(a, v(u(c))+208))
	ck = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
Q:
	m.G0 = c + 224
	return ad
t:
	q = 0
	goto d
v:
	q = 16
	goto d
i:
	return 0
g:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ce | 2
	goto h
o:
	if C^base.B2i32(b5 == -1) != 0 {
		goto h
	}
	goto g
a:
	b7 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < b8 {
		goto R
	}
	b9 = *I(p.Add(a, v(u(c))+192))
	ca = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
R:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cb {
		goto S
	}
	cc = *I(p.Add(a, v(u(c))+208))
	cd = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto i
w:
	P = aT
	goto x
y:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if aV != aW {
		d = g
		t = 0
		goto k
	}
	aX = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	af = m.T0[aY].(func(*base.Module, i) i)(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = base.B2i32(af == -1)
	if af == -1 {
		goto T
	}
	ag = g
U:
	d = ag
	t = a0
	goto k
T:
	ag = 0
	goto U
e:
	a7 = *I(p.Add(a, v(u(c))+188))
	a8 = *I(p.Add(a, v(u(c))+196))
	T = i(*S(p.Add(a, v(u(c))+203)))
	if T < 0 {
		goto V
	}
	r = T
W:
	if a7 != l+r {
		n = l
		goto X
	}
	if r < 1 {
		goto Y
	}
	a9 = Fn7960(m, c+192, r, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
Z:
	be = *I(p.Add(a, v(u(c))+200))
	aj = be&2147483647 + -1
	x = i(*S(p.Add(a, v(u(c))+203)))
	bf = base.B2i32(x < 0)
	if x < 0 {
		goto aa
	}
	D = 10
ab:
	bg = *I(p.Add(a, v(u(c))+196))
	if x < 0 {
		goto ac
	}
	V = x
ad:
	if u(D) <= u(V) {
		goto ae
	}
	bh = Fn7960(m, c+192, D-V, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	bm = *I(p.Add(a, v(u(c))+192))
	bn = i(*S(p.Add(a, v(u(c))+203)))
	if bn < 0 {
		goto ag
	}
	W = c + 192
ah:
	*I(p.Add(a, v(u(c))+188)) = W + r
	n = W
X:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if al != bo {
		goto ai
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = br
aj:
	X = base.I32_extend8_s(am)
	E = c + 188
	y = c + 8
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 223, 1))))
	an = c + 208
	ao = c + 12
	ap = 9688016
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f != n {
		goto p
	}
	aq = X & 255
	bv = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 24, 1))))
	if aq != bv {
		goto ak
	}
	ar = 43
al:
	*I(p.Add(a, u(E))) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
am:
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = az
	Z = az
q:
	if Z != 0 {
		h = w
		G = n
		goto f
	}
	aA = *I(p.Add(a, v(u(d))+12))
	bD = *I(p.Add(a, v(u(d))+16))
	if aA != bD {
		goto an
	}
	bE = *I(p.Add(a, u(d)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 40, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	e = w
	l = n
	goto j
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if a1 == a2 {
		goto ao
	}
	if t == 0 {
		h = e
		G = l
		goto f
	}
	w = e
	goto e
ao:
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	ah = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = base.B2i32(ah == -1)
	if ah == -1 {
		goto ap
	}
	R = e
aq:
	if t == a6 {
		h = R
		G = l
		goto f
	}
	w = R
	goto e
ap:
	R = 0
	goto aq
V:
	r = a8
	goto W
Y:
	U = r << 1
	if -1 < T {
		goto ar
	}
	*I(p.Add(a, v(u(c))+196)) = U
	bb = *I(p.Add(a, v(u(c))+192))
	ai = bb
as:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+U)), 0, 1))) = b(bd)
	goto Z
ar:
	bc = U & 126
	*B(p.Add(a, v(u(c))+203)) = b(bc)
	ai = c + 192
	goto as
ae:
	if -1 < x {
		goto at
	}
	*I(p.Add(a, v(u(c))+196)) = aj
	bj = *I(p.Add(a, v(u(c))+192))
	ak = bj
au:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+D)), 0, 1))) = b(bl)
	goto af
aa:
	D = aj
	goto ab
ac:
	V = bg
	goto ad
at:
	bk = 10
	*B(p.Add(a, v(u(c))+203)) = b(bk)
	ak = c + 192
	goto au
ag:
	W = bm
	goto ah
ai:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = bt
	goto aj
p:
	if X != bu {
		goto r
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	if as < 0 {
		goto av
	}
	at = as
aw:
	if at == 0 {
		goto r
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if 159 < Y-(c+16) {
		o = 0
		goto b
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = by
	*I(p.Add(a, u(ao))) = Y + 4
	goto am
ak:
	bw = i(*B(p.Add(a, base.MemoryEA(m, 9688016, 25, 1))))
	if aq != bw {
		goto p
	}
	ar = 45
	goto al
b:
	Z = o
	goto q
r:
	F = -1
	au = Fn9462(m, ap, X, 26)
	a = m.M
	if au != 0 {
		goto ax
	}
	av = 9688042
ay:
	z = av - ap
	if 23 < z {
		o = F
		goto b
	}
	switch q + -8 {
	case 0, 2:
		goto az
	default:
	case 8:
		goto aA
	}
s:
	ay = 1
	*I(p.Add(a, u(E))) = f + ay
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = bC + ay
	o = 0
	goto b
av:
	at = bx
	goto aw
ax:
	av = au
	goto ay
az:
	if q <= z {
		o = F
		goto b
	}
	goto s
aA:
	if z < 22 {
		goto s
	}
	if f == n {
		o = F
		goto b
	}
	if 2 < f-n {
		o = F
		goto b
	}
	aw = -1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if bz != 48 {
		o = aw
		goto b
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = ax
	*I(p.Add(a, u(E))) = f + 1
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9688016, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(bA)
	Z = ax
	goto q
an:
	*I(p.Add(a, v(u(d))+12)) = aA + 1
	g = d
	e = w
	l = n
	goto j
A:
	aC = bI
	goto B
C:
	aD = bM
	goto D
F:
	N = bQ
	goto G
I:
	aG = bS
	goto J
N:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if bV != bW {
		C = 0
		ad = d
		goto n
	}
	bX = *I(p.Add(a, u(d)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 36, 4)))
	aM = m.T0[bY].(func(*base.Module, i) i)(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = base.B2i32(aM == -1)
	if aM == -1 {
		goto aB
	}
	aN = d
aC:
	C = b0
	ad = aN
	goto n
aB:
	aN = 0
	goto aC
O:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if b1 == b2 {
		goto aD
	}
	if C == 0 {
		goto g
	}
	goto h
aD:
	b3 = *I(p.Add(a, u(h)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 36, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dP, b, d, dQ, ab, a1, a2, a3, a4, a5, o, q, ac, ad, a6, a7 i
	var a8, a9, ba, bb, ae, e, bc, bd, be, bf, bg, r, s, af, ag, bh i
	var bi, bj, bk, bl, bm, ah, h, bn, bo, bp, bq, br, t, w, ai, aj i
	var bs, bt, bu, bv, bw, bx, x, by, bz, bA, bB, bC, y, z, ak, al i
	var bD, bE, bF, bG, bH, bI, am, bJ, bK, bL, bM, bN, A, C, an, ao i
	var bO, bP, bQ, bR, bS, bT, ap, j, k, l, aq, bU, bV, bW, bX, bY i
	var D, E, ar, as, bZ, b0, b1, b2, b3, b4, at, b5, b6, b7, b8, b9 i
	var F, G, au, av, ca, cb, cc, cd, ce, cf, aw, cg, ch, ci, cj, ck i
	var H, J, ax, ay, cl, cm, cn, co, cp, cq, az, cr, cs, ct, cu, cv i
	var K, L, aA, aB, cw, cx, cy, cz, cA, cB, aC, f, cC, cD, cE, cF i
	var cG, N, O, aD, aE, cH, cI, cJ, cK, cL, cM, aF, g, cN, cO, cP i
	var cQ, cR, P, Q, aG, aH, cS, cT, cU, cV, cW, cX, R, cY, cZ, c0 i
	var c1, c2, S, T, aI, aJ, c3, c4, c5, c6, c7, c8, aK, c9, da, db i
	var dc, dd, U, V, aL, aM, de, df, dg, dh, di, dj, aN, dk, dl, dm i
	var aO, n, aP, aQ, aR, aS, aT, dn, do, dp, dq, dr, W, X, aU, aV i
	var ds, dt, du, dv, dw, dx, aW, Y, aX, dy, dz, dA, dB, dC, dD, Z i
	var aa, aY, aZ, dE, dF, dG, dH, dI, dJ, a0, dK, dL, dM, dN, dO, c i
	dP = m.G0
	b = dP - 80
	m.G0 = b
	d = 1
	dQ = base.I32_div_s(l1-l0, i(72))
	switch dQ {
	case 0, 1:
		c = d
		goto a
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	default:
	}
	f = l0 + 72
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 1))))
	if (cD|cF)&255 == 0 {
		goto c
	}
	cG = 1
	N = cD
	O = cF
	aD = cC + cG
	aE = cE + cG
aa:
	cH = base.I32_extend8_s(N)
	cI = base.I32_extend8_s(O)
	if cI <= cH {
		goto ab
	}
	cJ = 1
	if O&255 != 95 {
		aF = cJ
		goto G
	}
	if N&255 == 45 {
		goto s
	}
	aF = cJ
G:
	g = l0 + 144
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))))
	cP = *I(p.Add(a, u(f)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))))
	if (cO|cQ)&255 == 0 {
		goto d
	}
	cR = 1
	P = cO
	Q = cQ
	aG = cN + cR
	aH = cP + cR
ac:
	cS = base.I32_extend8_s(P)
	cT = base.I32_extend8_s(Q)
	if cT <= cS {
		goto ad
	}
	cU = 1
	if Q&255 != 95 {
		R = cU
		goto H
	}
	if P&255 == 45 {
		goto t
	}
	R = cU
H:
	if aF != 0 {
		goto ae
	}
	if R == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, f, i(72))
	base.MemoryCopy(m, f, g, i(72))
	base.MemoryCopy(m, g, b+8, i(72))
	cY = *I(p.Add(a, u(f)))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))))
	c0 = *I(p.Add(a, u(l0)))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 1))))
	if (cZ|c1)&255 == 0 {
		goto e
	}
	c2 = 1
	S = cZ
	T = c1
	aI = cY + c2
	aJ = c0 + c2
af:
	c3 = base.I32_extend8_s(S)
	c4 = base.I32_extend8_s(T)
	if c4 <= c3 {
		goto ag
	}
	c5 = 1
	if T&255 != 95 {
		aK = c5
		goto I
	}
	if S&255 == 45 {
		goto u
	}
	aK = c5
I:
	if aK == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, f, i(72))
	base.MemoryCopy(m, f, b+8, i(72))
b:
	dk = l0 + 216
	if dk == l1 {
		c = d
		goto a
	}
	dl = 0
	aO = g
	aP = dk
	aR = dl
	aT = dl
	dm = aO
	n = aP
	aQ = aR
	aS = aT
ah:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 1))))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 1))))
	if (do|dq)&255 == 0 {
		goto f
	}
	dr = 1
	W = do
	X = dq
	aU = dn + dr
	aV = dp + dr
ai:
	ds = base.I32_extend8_s(W)
	dt = base.I32_extend8_s(X)
	if dt <= ds {
		goto aj
	}
	du = 1
	if X&255 != 95 {
		aW = du
		goto J
	}
	if W&255 == 45 {
		goto v
	}
	aW = du
J:
	if aW == 0 {
		dM = aS
		goto K
	}
	base.MemoryCopy(m, b+8, n, i(72))
	Y = aQ
ak:
	aX = l0 + Y
	base.MemoryCopy(m, aX+216, aX+144, i(72))
	if Y != -144 {
		goto al
	}
	dK = l0
am:
	base.MemoryCopy(m, dK, b+8, i(72))
	dL = aS + 1
	if dL != 8 {
		dM = dL
		goto K
	}
	c = base.B2i32(n+72 == l1)
a:
	m.G0 = b + 80
	return c
Z:
	j = l0 + 72
	k = l0 + 144
	l = l0 + 216
	Fn9775(m, l0, j, k, l)
	a = m.M
	aq = l1 + -72
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 1))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	if (bV|bX)&255 == 0 {
		goto g
	}
	bY = 1
	D = bV
	E = bX
	ar = bU + bY
	as = bW + bY
an:
	bZ = base.I32_extend8_s(D)
	b0 = base.I32_extend8_s(E)
	if b0 <= bZ {
		goto ao
	}
	b1 = 1
	if E&255 != 95 {
		at = b1
		goto L
	}
	if D&255 == 45 {
		goto w
	}
	at = b1
L:
	if at == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, l, i(72))
	base.MemoryCopy(m, l, aq, i(72))
	base.MemoryCopy(m, aq, b+8, i(72))
	b5 = *I(p.Add(a, u(l)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if (b6|b8)&255 == 0 {
		goto h
	}
	b9 = 1
	F = b6
	G = b8
	au = b5 + b9
	av = b7 + b9
ap:
	ca = base.I32_extend8_s(F)
	cb = base.I32_extend8_s(G)
	if cb <= ca {
		goto aq
	}
	cc = 1
	if G&255 != 95 {
		aw = cc
		goto M
	}
	if F&255 == 45 {
		goto x
	}
	aw = cc
M:
	if aw == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, k, i(72))
	base.MemoryCopy(m, k, l, i(72))
	base.MemoryCopy(m, l, b+8, i(72))
	cg = *I(p.Add(a, u(k)))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if (ch|cj)&255 == 0 {
		goto i
	}
	ck = 1
	H = ch
	J = cj
	ax = cg + ck
	ay = ci + ck
ar:
	cl = base.I32_extend8_s(H)
	cm = base.I32_extend8_s(J)
	if cm <= cl {
		goto as
	}
	cn = 1
	if J&255 != 95 {
		az = cn
		goto N
	}
	if H&255 == 45 {
		goto y
	}
	az = cn
N:
	if az == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, j, i(72))
	base.MemoryCopy(m, j, k, i(72))
	base.MemoryCopy(m, k, b+8, i(72))
	cr = *I(p.Add(a, u(j)))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 1))))
	if (cs|cu)&255 == 0 {
		goto j
	}
	cv = 1
	K = cs
	L = cu
	aA = cr + cv
	aB = ct + cv
at:
	cw = base.I32_extend8_s(K)
	cx = base.I32_extend8_s(L)
	if cx <= cw {
		goto au
	}
	cy = 1
	if L&255 != 95 {
		aC = cy
		goto O
	}
	if K&255 == 45 {
		goto z
	}
	aC = cy
O:
	if aC == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, j, i(72))
	base.MemoryCopy(m, j, b+8, i(72))
	c = d
	goto a
Y:
	Fn9775(m, l0, l0+72, l0+144, l1+-72)
	a = m.M
	c = d
	goto a
X:
	e = l0 + 72
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if (bd|bf)&255 == 0 {
		goto k
	}
	bg = 1
	r = bd
	s = bf
	af = bc + bg
	ag = be + bg
av:
	bh = base.I32_extend8_s(r)
	bi = base.I32_extend8_s(s)
	if bi <= bh {
		goto aw
	}
	bj = 1
	if s&255 != 95 {
		ah = bj
		goto P
	}
	if r&255 == 45 {
		goto A
	}
	ah = bj
P:
	h = l1 + -72
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	bp = *I(p.Add(a, u(e)))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if (bo|bq)&255 == 0 {
		goto l
	}
	br = 1
	t = bo
	w = bq
	ai = bn + br
	aj = bp + br
ax:
	bs = base.I32_extend8_s(t)
	bt = base.I32_extend8_s(w)
	if bt <= bs {
		goto ay
	}
	bu = 1
	if w&255 != 95 {
		x = bu
		goto Q
	}
	if t&255 == 45 {
		goto B
	}
	x = bu
Q:
	if ah != 0 {
		goto az
	}
	if x == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, e, i(72))
	base.MemoryCopy(m, e, h, i(72))
	base.MemoryCopy(m, h, b+8, i(72))
	by = *I(p.Add(a, u(e)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	bA = *I(p.Add(a, u(l0)))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	if (bz|bB)&255 == 0 {
		goto m
	}
	bC = 1
	y = bz
	z = bB
	ak = by + bC
	al = bA + bC
aA:
	bD = base.I32_extend8_s(y)
	bE = base.I32_extend8_s(z)
	if bE <= bD {
		goto aB
	}
	bF = 1
	if z&255 != 95 {
		am = bF
		goto R
	}
	if y&255 == 45 {
		goto C
	}
	am = bF
R:
	if am == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, e, i(72))
	base.MemoryCopy(m, e, b+8, i(72))
	c = d
	goto a
W:
	ab = l1 + -72
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if (a2|a4)&255 == 0 {
		goto n
	}
	a5 = 1
	o = a2
	q = a4
	ac = a1 + a5
	ad = a3 + a5
aC:
	a6 = base.I32_extend8_s(o)
	a7 = base.I32_extend8_s(q)
	if a7 <= a6 {
		goto aD
	}
	a8 = 1
	if q&255 != 95 {
		ae = a8
		goto S
	}
	if o&255 == 45 {
		goto D
	}
	ae = a8
S:
	if ae == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, ab, i(72))
	base.MemoryCopy(m, ab, b+8, i(72))
	c = d
	goto a
n:
	ae = 0
	goto S
D:
	a9 = 1
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if (ba|bb)&255 != 0 {
		o = ba
		q = bb
		ac = ac + a9
		ad = ad + a9
		goto aC
	}
	goto n
aD:
	if a6 <= a7 {
		goto D
	}
	if q&255 != 45 {
		goto n
	}
	if o&255 != 95 {
		goto n
	}
	goto D
k:
	ah = 0
	goto P
A:
	bk = 1
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if (bl|bm)&255 != 0 {
		r = bl
		s = bm
		af = af + bk
		ag = ag + bk
		goto av
	}
	goto k
aw:
	if bh <= bi {
		goto A
	}
	if s&255 != 45 {
		goto k
	}
	if r&255 != 95 {
		goto k
	}
	goto A
l:
	x = 0
	goto Q
B:
	bv = 1
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if (bw|bx)&255 != 0 {
		t = bw
		w = bx
		ai = ai + bv
		aj = aj + bv
		goto ax
	}
	goto l
ay:
	if bs <= bt {
		goto B
	}
	if w&255 != 45 {
		goto l
	}
	if t&255 != 95 {
		goto l
	}
	goto B
az:
	if x == 0 {
		goto aE
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, h, i(72))
	base.MemoryCopy(m, h, b+8, i(72))
	c = d
	goto a
m:
	am = 0
	goto R
C:
	bG = 1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if (bH|bI)&255 != 0 {
		y = bH
		z = bI
		ak = ak + bG
		al = al + bG
		goto aA
	}
	goto m
aB:
	if bD <= bE {
		goto C
	}
	if z&255 != 45 {
		goto m
	}
	if y&255 != 95 {
		goto m
	}
	goto C
aE:
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, e, i(72))
	base.MemoryCopy(m, e, b+8, i(72))
	bJ = *I(p.Add(a, u(h)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	bL = *I(p.Add(a, u(e)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if (bK|bM)&255 == 0 {
		goto o
	}
	bN = 1
	A = bK
	C = bM
	an = bJ + bN
	ao = bL + bN
aF:
	bO = base.I32_extend8_s(A)
	bP = base.I32_extend8_s(C)
	if bP <= bO {
		goto aG
	}
	bQ = 1
	if C&255 != 95 {
		ap = bQ
		goto T
	}
	if A&255 == 45 {
		goto E
	}
	ap = bQ
T:
	if ap == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, b+8, e, i(72))
	base.MemoryCopy(m, e, h, i(72))
	base.MemoryCopy(m, h, b+8, i(72))
	c = d
	goto a
o:
	ap = 0
	goto T
E:
	bR = 1
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if (bS|bT)&255 != 0 {
		A = bS
		C = bT
		an = an + bR
		ao = ao + bR
		goto aF
	}
	goto o
aG:
	if bO <= bP {
		goto E
	}
	if C&255 != 45 {
		goto o
	}
	if A&255 != 95 {
		goto o
	}
	goto E
g:
	at = 0
	goto L
w:
	b2 = 1
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if (b3|b4)&255 != 0 {
		D = b3
		E = b4
		ar = ar + b2
		as = as + b2
		goto an
	}
	goto g
ao:
	if bZ <= b0 {
		goto w
	}
	if E&255 != 45 {
		goto g
	}
	if D&255 != 95 {
		goto g
	}
	goto w
h:
	aw = 0
	goto M
x:
	cd = 1
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if (ce|cf)&255 != 0 {
		F = ce
		G = cf
		au = au + cd
		av = av + cd
		goto ap
	}
	goto h
aq:
	if ca <= cb {
		goto x
	}
	if G&255 != 45 {
		goto h
	}
	if F&255 != 95 {
		goto h
	}
	goto x
i:
	az = 0
	goto N
y:
	co = 1
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if (cp|cq)&255 != 0 {
		H = cp
		J = cq
		ax = ax + co
		ay = ay + co
		goto ar
	}
	goto i
as:
	if cl <= cm {
		goto y
	}
	if J&255 != 45 {
		goto i
	}
	if H&255 != 95 {
		goto i
	}
	goto y
j:
	aC = 0
	goto O
z:
	cz = 1
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if (cA|cB)&255 != 0 {
		K = cA
		L = cB
		aA = aA + cz
		aB = aB + cz
		goto at
	}
	goto j
au:
	if cw <= cx {
		goto z
	}
	if L&255 != 45 {
		goto j
	}
	if K&255 != 95 {
		goto j
	}
	goto z
c:
	aF = 0
	goto G
s:
	cK = 1
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if (cL|cM)&255 != 0 {
		N = cL
		O = cM
		aD = aD + cK
		aE = aE + cK
		goto aa
	}
	goto c
ab:
	if cH <= cI {
		goto s
	}
	if O&255 != 45 {
		goto c
	}
	if N&255 != 95 {
		goto c
	}
	goto s
d:
	R = 0
	goto H
t:
	cV = 1
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if (cW|cX)&255 != 0 {
		P = cW
		Q = cX
		aG = aG + cV
		aH = aH + cV
		goto ac
	}
	goto d
ad:
	if cS <= cT {
		goto t
	}
	if Q&255 != 45 {
		goto d
	}
	if P&255 != 95 {
		goto d
	}
	goto t
ae:
	if R == 0 {
		goto aH
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, g, i(72))
	base.MemoryCopy(m, g, b+8, i(72))
	goto b
e:
	aK = 0
	goto I
u:
	c6 = 1
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if (c7|c8)&255 != 0 {
		S = c7
		T = c8
		aI = aI + c6
		aJ = aJ + c6
		goto af
	}
	goto e
ag:
	if c3 <= c4 {
		goto u
	}
	if T&255 != 45 {
		goto e
	}
	if S&255 != 95 {
		goto e
	}
	goto u
aH:
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, f, i(72))
	base.MemoryCopy(m, f, b+8, i(72))
	c9 = *I(p.Add(a, u(g)))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))))
	db = *I(p.Add(a, u(f)))
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 1))))
	if (da|dc)&255 == 0 {
		goto p
	}
	dd = 1
	U = da
	V = dc
	aL = c9 + dd
	aM = db + dd
aI:
	de = base.I32_extend8_s(U)
	df = base.I32_extend8_s(V)
	if df <= de {
		goto aJ
	}
	dg = 1
	if V&255 != 95 {
		aN = dg
		goto U
	}
	if U&255 == 45 {
		goto F
	}
	aN = dg
U:
	if aN == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, f, i(72))
	base.MemoryCopy(m, f, g, i(72))
	base.MemoryCopy(m, g, b+8, i(72))
	goto b
p:
	aN = 0
	goto U
F:
	dh = 1
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if (di|dj)&255 != 0 {
		U = di
		V = dj
		aL = aL + dh
		aM = aM + dh
		goto aI
	}
	goto p
aJ:
	if de <= df {
		goto F
	}
	if V&255 != 45 {
		goto p
	}
	if U&255 != 95 {
		goto p
	}
	goto F
aK:
	c = 1
	goto a
K:
	dN = 72
	dO = n + dN
	if dO != l1 {
		aO = n
		aP = dO
		aR = aQ + dN
		aT = dM
		dm = aO
		n = aP
		aQ = aR
		aS = aT
		goto ah
	}
	goto aK
f:
	aW = 0
	goto J
v:
	dv = 1
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if (dw|dx)&255 != 0 {
		W = dw
		X = dx
		aU = aU + dv
		aV = aV + dv
		goto ai
	}
	goto f
aj:
	if ds <= dt {
		goto v
	}
	if X&255 != 45 {
		goto f
	}
	if W&255 != 95 {
		goto f
	}
	goto v
aL:
	dK = l0 + dy + 216
	goto am
al:
	dy = Y + -72
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 1))))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aX+72)), 0, 4)))
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 1))))
	if (dA|dC)&255 == 0 {
		goto q
	}
	dD = 1
	Z = dA
	aa = dC
	aY = dz + dD
	aZ = dB + dD
aM:
	dE = base.I32_extend8_s(Z)
	dF = base.I32_extend8_s(aa)
	if dF <= dE {
		goto aN
	}
	dG = 1
	if aa&255 != 95 {
		a0 = dG
		goto V
	}
	if Z&255 == 45 {
		goto r
	}
	a0 = dG
V:
	if a0 != 0 {
		Y = dy
		goto ak
	}
	goto aL
q:
	a0 = 0
	goto V
r:
	dH = 1
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if (dI|dJ)&255 != 0 {
		Z = dI
		aa = dJ
		aY = aY + dH
		aZ = aZ + dH
		goto aM
	}
	goto q
aN:
	if dE <= dF {
		goto r
	}
	if aa&255 != 45 {
		goto q
	}
	if Z&255 != 95 {
		goto q
	}
	goto r
	goto r
}
func Fn13249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, D, e, o, E, aF, F, G, aG, aH, H, aI, K, aJ, aK i
	var aL, aM, L, N, O, aN, aO, aP, aQ, aR, aS, aT, aU, P, Q, aV i
	var aW, aX, aY, aZ, w, R, a0, a1, a2, a3, a4, x, T, a5, a6, a7 i
	var a8, a9, ba, V, bb, bc, y, W, bd, be, X, Y, bf, bg, bh, bi i
	var bj, bk, bl, h, bm, bn, bo, bp, bq, br, bs, bt, Z, aa, bu, bv i
	var bw, bx, by, ab, ac, bz, ad, ae, af, bA, ag, ah, bB, ai, bC, q i
	var bD, aj, bE, bF, bG, ak, al, am, z, r, bH, bI, l, s, an, bJ i
	var bK, bL, bM, bN, ao, bO, bP, bQ, ap, bR, bS, bT, bU, f, aq, A i
	var bV, bW, bX, ar, bY, bZ, b0, b1, b2, as, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, at, ch, au, ci, cj, ck, av, aw i
	var cl, cm, cn, co, cp, ax, cq, cr, cs, C, ct, n, t, ay, cu, cv i
	var cw, cx, cy, az, cz, cA, cB, aA, cC, cD, cE, cF, g, aB, aC, cG i
	var cH, d, cI, aD, cJ, cK i
	var cL, cM, cN, cO j
	aE = m.G0
	c = aE - 112
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 0
	*I(p.Add(a, v(u(c))+88)) = l1
	*I(p.Add(a, v(u(c))+96)) = 9975944
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	*B(p.Add(a, v(u(c))+92)) = b(E)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = aF
	if E != 1 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if F == 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+100)) = F
l:
	*I(p.Add(a, v(u(l1))+v(k[2]))) = c + 96
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if G == 0 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	Fn13124(m, l0, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+152)) = G
	d = 0
b:
	cI = i(*B(p.Add(a, v(u(c))+92)))
	if cI != 1 {
		goto n
	}
	aD = *I(p.Add(a, v(u(c))+88))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 6944, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 4, 4)))
	*I(p.Add(a, v(u(aD))+v(k[2]))) = cK
n:
	m.G0 = c + 112
	return d
c:
	d = 1
	goto b
h:
	cs = 1
	*B(p.Add(a, v(u(l0))+103)) = b(cs)
	C = 0
	ct = *I(p.Add(a, v(u(l0))+128))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 20, 4)))
	t = *I(p.Add(a, v(u(l0))+148))
	if t == C {
		goto o
	}
	ay = 0
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 396, 4)))
	if cu != 5 {
		g = ay
		goto d
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 496, 1))))
	if cv != 0 {
		goto p
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 496, 1))))
	if cw != 1 {
		g = ay
		goto d
	}
p:
	cx = *I(p.Add(a, v(u(t))+156))
	aB = base.B2i32(cx == 0)
q:
	if aB == 0 {
		d = C
		goto b
	}
	aC = 1
	*B(p.Add(a, v(u(l0))+105)) = b(aC)
	cG = *I(p.Add(a, v(u(l0))+156))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 24, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 1688, 1))) = b(aC)
	d = C
	goto b
a:
	co = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if cp != 1 {
		goto r
	}
	ax = *I(p.Add(a, v(u(c))+88))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 6944, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4)))
	*I(p.Add(a, v(u(ax))+v(k[2]))) = cr
r:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	return 0
m:
	H = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1164, 1))))
	if aI != 0 {
		goto s
	}
	K = 4
t:
	aJ = *I(p.Add(a, v(u(o))+16))
	aK = *I(p.Add(a, v(u(o))+12))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))))
	if aL != 0 {
		L = H
		goto u
	}
	aM = *I(p.Add(a, v(u(l1))+1016))
	L = aM
u:
	N = 1
	O = Fn23984(m, l1, l0, aK, aJ, l2, K, L, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = O
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 72, 4)))
	if aP == 3 {
		d = N
		goto b
	}
	if 1 < u(O) {
		goto v
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 493, 1))))
	if aQ != 1 {
		goto i
	}
	aR = Fn23985(m, l1, l0, e+32, c+76, c+84, c+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto c
	}
	aT = *I(p.Add(a, v(u(c))+80))
	if aT != 2 {
		goto w
	}
	aU = 1
	*B(p.Add(a, v(u(l0))+124)) = b(aU)
w:
	P = *I(p.Add(a, v(u(c))+76))
	if P == 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 116, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 1 {
		goto x
	}
	aZ = *I(p.Add(a, v(u(c))+76))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 156, 4)))
	if R != 0 {
		goto y
	}
	a0 = *I(p.Add(a, v(u(w))+56))
	a1 = *I(p.Add(a, v(u(l1))+v(k[3])))
	*I(p.Add(a, v(u(c))+52)) = a1
	*I(p.Add(a, v(u(c))+48)) = a0
	Fn52178(m, 1054, 0, c+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
s:
	K = H
	goto t
f:
	bC = *I(p.Add(a, v(u(l1))+1024))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 460, 4)))
	if q == 0 {
		goto j
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 468, 4)))
	bE = *I(p.Add(a, v(u(l0))+128))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 468, 4)))
	if aj != bG {
		goto j
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 196, 1))))
	al = base.I32_extend8_s(aj)
	if al < ak {
		goto z
	}
	am = al
A:
	*B(p.Add(a, v(u(q))+196)) = b(am)
j:
	z = 0
	r = *I(p.Add(a, v(u(c))+108))
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if r != bH {
		goto B
	}
	bI = *I(p.Add(a, v(u(l0))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 20, 4)))
	s = *I(p.Add(a, v(u(l0))+148))
	if s == 0 {
		goto C
	}
	an = 0
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 396, 4)))
	if bJ != 5 {
		f = an
		goto e
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 496, 1))))
	if bK != 0 {
		goto D
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 496, 1))))
	if bL != 1 {
		f = an
		goto e
	}
D:
	bM = *I(p.Add(a, v(u(s))+156))
	aq = base.B2i32(bM == 0)
E:
	if aq == 0 {
		d = z
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 105, 1))) = b(bV)
	bW = *I(p.Add(a, u(A)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 280, 4)))
	ar = m.T0[bX].(func(*base.Module, i) i)(m, A)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 116, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, ar)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 1 {
		d = z
		goto b
	}
	as = *I(p.Add(a, u(l2)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 280, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, as)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 156, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 24, 4)))
	b9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 1688, 1))) = b(b9)
	d = z
	goto b
v:
	ae = *I(p.Add(a, v(u(l0))+144))
	if ae == 0 {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 168, 4)))
	if af == 0 {
		goto f
	}
	bA = *I(p.Add(a, v(u(l0))+128))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 20, 4)))
	if ag == 0 {
		goto f
	}
	if af == ag {
		goto f
	}
	ah = Fn13240(m, l0, l1, c+108, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ai = 0
	if ah < ai {
		goto c
	}
	if ah == 0 {
		d = ai
		goto b
	}
	goto f
i:
	ac = Fn13240(m, l0, l1, c+108, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ad = 0
	if ac < ad {
		goto c
	}
	if ac != 0 {
		goto f
	}
	d = ad
	goto b
x:
	a8 = *I(p.Add(a, v(u(c))+80))
	if a8 != 2 {
		goto g
	}
	a9 = *I(p.Add(a, v(u(e))+364))
	ba = *I(p.Add(a, v(u(c))+84))
	V = a9 + ba<<2
	*I(p.Add(a, v(u(c))+76)) = V
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 111, 1))))
	if bc&8 == 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(l1))+1024))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 76, 4)))
	if e != W {
		goto F
	}
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 920, 8)))
	cM = *J(p.Add(a, v(u(y))+912))
	cN = j(*U(p.Add(a, base.MemoryEA(m, v(u(W)), 468, 4))))
	if j(v(cL|(cM^-1))>>(uint(cN)%64))&1 == 0 {
		goto g
	}
F:
	bd = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, v(u(c))+64)) = bd
	Fn52178(m, 3594, 0, c+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
y:
	Fn13124(m, l0, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(l0))+144)) = a4
	x = 0
	T = *I(p.Add(a, v(u(w))+148))
	if T == x {
		d = x
		goto b
	}
	a5 = *I(p.Add(a, v(u(l0))+128))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 20, 4)))
	Fn13244(m, l1, T, a6, l0, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = x
	goto b
g:
	X = 1
	Y = Fn9798(m, 164)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if Y == 0 {
		d = X
		goto b
	}
	bg = *I(p.Add(a, v(u(l0))+128))
	bh = *I(p.Add(a, v(u(c))+76))
	bi = *I(p.Add(a, v(u(l0))+132))
	bj = *I(p.Add(a, v(u(l0))+136))
	bk = *I(p.Add(a, v(u(l0))+140))
	bl = *I(p.Add(a, v(u(c))+80))
	h = Fn13049(m, Y, bg, bh, bi, bj, bk, base.B2i32(bl == 2))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+72)) = h
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 103, 1))))
	if bn != 0 {
		ab = h
		goto G
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 495, 1))))
	bp = 0
	*B(p.Add(a, v(u(e))+495)) = b(bp)
	bq = *I(p.Add(a, u(h)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 44, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, h, l1, c+72)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		d = X
		goto b
	}
	Z = 1
	aa = *I(p.Add(a, v(u(c))+72))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 544, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i) i)(m, aa, Z)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		d = Z
		goto b
	}
	*B(p.Add(a, v(u(e))+495)) = b(bo)
	by = *I(p.Add(a, v(u(c))+72))
	ab = by
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ab
	d = 0
	goto b
z:
	am = ak
	goto A
B:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if ca&-2 != 2 {
		goto H
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	cc = *I(p.Add(a, v(u(l1))+v(k[3])))
	*I(p.Add(a, v(u(c))+4)) = cc
	*I(p.Add(a, u(c))) = cb
	Fn52178(m, 1054, 0, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
e:
	aq = f
	goto E
C:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 396, 4)))
	if bN == 5 {
		goto I
	}
	ao = 0
	bO = *I(p.Add(a, v(u(l1))+1024))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 97, 1))))
	if bP != 1 {
		f = ao
		goto e
	}
	bQ = *I(p.Add(a, v(u(l))+140))
	if bQ == 0 {
		f = ao
		goto e
	}
I:
	ap = 0
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 496, 1))))
	if bR != 1 {
		f = ap
		goto e
	}
	bS = *I(p.Add(a, v(u(l))+156))
	if bS != 0 {
		f = ap
		goto e
	}
	bT = *I(p.Add(a, v(u(l1))+1024))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 460, 4)))
	f = base.B2i32(bU == 0)
	goto e
H:
	Fn13124(m, l0, r)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = i(*B(p.Add(a, v(u(l0))+208)))
	if cf != 1 {
		goto h
	}
	cg = *I(p.Add(a, v(u(l0))+152))
	at = *I(p.Add(a, v(u(l0))+144))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	ci = *I(p.Add(a, v(u(l0))+140))
	cj = Fn15189(m, l1, cg+444, ch, au, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	av = cj & 15
	*I(p.Add(a, v(u(l0))+204)) = av
	if av != 0 {
		goto h
	}
	aw = *I(p.Add(a, v(u(l1))+v(k[4])))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 60, 4)))
	cm = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = au
	*I(p.Add(a, v(u(c))+28)) = cm
	*I(p.Add(a, v(u(c))+24)) = cl
	*I(p.Add(a, v(u(c))+20)) = aw + 100
	*I(p.Add(a, v(u(c))+16)) = 752849
	Fn52178(m, 1143, 0, c+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
d:
	aB = g
	goto q
o:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 396, 4)))
	if cy == 5 {
		goto J
	}
	az = 0
	cz = *I(p.Add(a, v(u(l1))+1024))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 97, 1))))
	if cA != 1 {
		g = az
		goto d
	}
	cB = *I(p.Add(a, v(u(n))+140))
	if cB == 0 {
		g = az
		goto d
	}
J:
	aA = 0
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 496, 1))))
	if cC != 1 {
		g = aA
		goto d
	}
	cD = *I(p.Add(a, v(u(n))+156))
	if cD != 0 {
		g = aA
		goto d
	}
	cE = *I(p.Add(a, v(u(l1))+1024))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 460, 4)))
	g = base.B2i32(cF == 0)
	goto d
}
func Fn15180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, c, n, a0, a1, a2, a3, a4, aq, aa, a5, a6, ar, a7, a8, a9 i
	var ba, bb, bc, as, d, at, bd, be, bf, bg, ab, r, bh, k, au, av i
	var s, bi, bj, bk, o, q, bl, A, aw, bm, bn, ac, C, e, bo, ad i
	var ax, bp, ay, bq, br, D, E, G, az, bs, H, aA, t, K, L, l i
	var N, bt, w, aB, aC, bu, aD, aE, ae, bv, bw, O, aF, aG, aH, bx i
	var aI, aJ, af, aK, by, bz, bA, ag, P, ah, aL, aM, aN, bB, bC, h i
	var Q, bD, R, bE, S, aO, T, U, ai, x, bF, aj, bG, bH, aP, aQ i
	var ak, aR, al, aS, y, g, z, V, bI, W, bJ, aT, aU, X, bK, am i
	var bL, aV, Y, bM, Z, bN, bO, an, ao, bP, bQ, aW, ap, bR i
	var bS, bT, bU j
	var aX, aY, bV f
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	n = Fn9012(m, 60)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(a1)
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, u(c))) = n
	a2 = Fn15512(m, n+8, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto r
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 8))) = bT
	*J(p.Add(a, v(u(l1))+36)) = 0
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 1))) = b(a6)
	ar = l1 + 44
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+52)), 0, 4))) = a7
	*I(p.Add(a, u(ar))) = 0
	a8 = 1
	*B(p.Add(a, v(u(c))+8)) = b(a8)
	a9 = Fn12247(m, c+15, a2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn12247(m, c+14, n+20)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	as = 1
	*I(p.Add(a, v(u(n))+4)) = i(u(a9^bb<<(uint(as)%32)) >> (uint(as) % 32))
	d = *I(p.Add(a, u(c)))
	at = d + 8
	bd = Fn12247(m, c+15, at)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn12247(m, c+14, d+20)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ab = 1
	r = i(u(bd^bf<<(uint(ab)%32)) >> (uint(ab) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = r
	aX = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bh = *I(p.Add(a, v(u(l0))+12))
	aY = base.F32_convert_i32_u(bh + ab)
	k = *I(p.Add(a, v(u(l0))+4))
	if k == 0 {
		goto s
	}
	if base.F32_lt(base.F32_mul(aX, base.F32_convert_i32_u(k)), aY) == 0 {
		h = k
		goto e
	}
s:
	au = k<<1 | (base.B2i32(u(k) < 3) | base.B2i32(k&(k+-1) != 0))
	av = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aY, aX)))
	if u(av) < u(au) {
		goto t
	}
	s = av
u:
	if s == 1 {
		o = k
		q = 2
		goto f
	}
	if s&(s+-1) != 0 {
		goto v
	}
	o = k
	q = s
f:
	if u(o) < u(q) {
		e = q
		goto w
	}
	if u(o) <= u(q) {
		goto b
	}
	bl = *I(p.Add(a, v(u(l0))+12))
	bV = *F(p.Add(a, v(u(l0))+16))
	A = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(bl), bV)))
	if u(o) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(o)) {
		goto g
	}
	if u(A) < 2 {
		goto x
	}
	aw = i(1) << (uint(32-base.I32_clz(A+-1)) % 32)
y:
	ac = aw
z:
	if u(ac) < u(q) {
		goto A
	}
	C = ac
B:
	if u(o) <= u(C) {
		goto b
	}
	if C == 0 {
		goto C
	}
	e = C
w:
	if u(e) < 1073741824 {
		goto D
	}
	Fn9770(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	a4 = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = aq
	if aa == aq {
		goto E
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if a5 != 1 {
		goto F
	}
	Fn15499(m, aa+8)
	a = m.M
F:
	Fn9018(m, aa, 60)
	a = m.M
E:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
c:
	bQ = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = aW
	if ap == aW {
		goto G
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if bR != 1 {
		goto H
	}
	Fn15499(m, ap+8)
	a = m.M
H:
	Fn9018(m, ap, 60)
	a = m.M
G:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
e:
	Q = base.I32_popcnt(h)
	if 1 < u(Q) {
		goto I
	}
	R = (h + -1) & r
h:
	bE = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bE+R<<2)), 0, 4)))
	if S != 0 {
		goto J
	}
	y = Q
	g = h
	z = 0
i:
	V = *I(p.Add(a, v(u(d))+4))
	if 1 < u(y) {
		goto K
	}
	W = V & (g + -1)
j:
	if z != 0 {
		goto L
	}
	bJ = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, u(d))) = bJ
	*I(p.Add(a, v(u(l0))+8)) = d
	aT = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+W<<2)), 0, 4))) = l0 + 8
	aU = *I(p.Add(a, u(d)))
	if aU == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if 1 < u(y) {
		goto M
	}
	am = X & (g + -1)
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+am<<2)), 0, 4))) = d
d:
	bO = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = bO + 1
	an = 0
	*I(p.Add(a, u(c))) = an
	ao = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = an
	if ao == an {
		goto N
	}
	bP = i(*B(p.Add(a, v(u(c))+8)))
	if bP != 1 {
		goto O
	}
	Fn15499(m, ao+8)
	a = m.M
O:
	Fn9018(m, ao, 60)
	a = m.M
N:
	m.G0 = c + 16
	return
t:
	s = au
	goto u
v:
	bi = Fn7927(m, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = *I(p.Add(a, v(u(l0))+4))
	o = bk
	q = bi
	goto f
b:
	bC = *I(p.Add(a, v(u(l0))+4))
	h = bC
	goto e
C:
	aM = *I(p.Add(a, u(l0)))
	aN = 0
	*I(p.Add(a, u(l0))) = aN
	if aM == aN {
		goto P
	}
	bB = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, aM, bB<<2)
	a = m.M
P:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto b
g:
	bm = Fn7927(m, A)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	ac = bm
	goto z
x:
	aw = A
	goto y
A:
	C = q
	goto B
D:
	ad = e << 2
	ax = Fn9012(m, ad)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	ay = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = ax
	if ay == 0 {
		D = ax
		goto Q
	}
	bq = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, ay, bq<<2)
	a = m.M
	br = *I(p.Add(a, u(l0)))
	D = br
Q:
	*I(p.Add(a, v(u(l0))+4)) = e
	if ad == 0 {
		goto R
	}
	base.MemoryFill(m, D, i(0), ad)
R:
	E = *I(p.Add(a, v(u(l0))+8))
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	az = base.I32_popcnt(e)
	if 1 < u(az) {
		goto S
	}
	H = G & (e + -1)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(D+H<<2)), 0, 4))) = l0 + 8
	aA = *I(p.Add(a, u(E)))
	if aA == 0 {
		goto b
	}
	t = D
	K = E
	L = H
	l = aA
T:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if 1 < u(az) {
		goto U
	}
	w = N & (e + -1)
m:
	if w != L {
		goto V
	}
	ag = t
	P = l
	ah = L
n:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aL != 0 {
		t = ag
		K = P
		L = ah
		l = aL
		goto T
	}
	goto b
S:
	if u(G) < u(e) {
		H = G
		goto l
	}
	bs = base.I32_rem_u_s(G, e)
	H = bs
	goto l
U:
	if u(N) < u(e) {
		w = N
		goto m
	}
	bt = base.I32_rem_u_s(N, e)
	w = bt
	goto m
V:
	aB = w << 2
	aC = t + aB
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if bu == 0 {
		goto W
	}
	aD = *I(p.Add(a, u(l)))
	if aD != 0 {
		goto X
	}
	aI = 0
	aJ = l
	af = t
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aI
	aK = af + aB
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = bz
	bA = *I(p.Add(a, u(aK)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = l
	ag = af
	P = K
	ah = L
	goto n
X:
	aE = aD
	ae = l
Z:
	bv = Fn15110(m, l+8, aE+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if bv != 0 {
		goto aa
	}
	aG = O
	aH = ae
ab:
	bx = *I(p.Add(a, u(l0)))
	aI = aG
	aJ = aH
	af = bx
	goto Y
W:
	*I(p.Add(a, u(aC))) = K
	ag = t
	P = l
	ah = w
	goto n
ac:
	aG = 0
	aH = O
	goto ab
aa:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aF != 0 {
		aE = aF
		ae = O
		goto Z
	}
	goto ac
I:
	if u(r) < u(h) {
		R = r
		goto h
	}
	bD = base.I32_rem_u_s(r, h)
	R = bD
	goto h
J:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aO == 0 {
		y = Q
		g = h
		z = S
		goto i
	}
	T = 0
	U = S
	ai = aO
ad:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if 1 < u(Q) {
		goto ae
	}
	aj = x & (h + -1)
o:
	if aj != R {
		al = U
		goto p
	}
	if x != r {
		aP = 0
		goto af
	}
	bG = Fn15110(m, ai+8, at)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	aP = bG
af:
	aQ = base.B2i32(aP != T&1)
	if T&aQ != 0 {
		al = U
		goto p
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if aR != 0 {
		T = T | aQ
		U = ak
		ai = aR
		goto ad
	}
	al = ak
p:
	aS = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_popcnt(aS)
	g = aS
	z = al
	goto i
ae:
	if u(x) < u(h) {
		aj = x
		goto o
	}
	bF = base.I32_rem_u_s(x, h)
	aj = bF
	goto o
K:
	if u(V) < u(g) {
		W = V
		goto j
	}
	bI = base.I32_rem_u_s(V, g)
	W = bI
	goto j
L:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(d))) = bL
	*I(p.Add(a, u(z))) = d
	aV = *I(p.Add(a, u(d)))
	if aV == 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if 1 < u(y) {
		goto ag
	}
	Z = Y & (g + -1)
q:
	if Z == W {
		goto d
	}
	bN = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bN+Z<<2)), 0, 4))) = d
	goto d
M:
	if u(X) < u(g) {
		am = X
		goto k
	}
	bK = base.I32_rem_u_s(X, g)
	am = bK
	goto k
ag:
	if u(Y) < u(g) {
		Z = Y
		goto q
	}
	bM = base.I32_rem_u_s(Y, g)
	Z = bM
	goto q
}
func Fn15207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bz, c, bA, l, d, e, aC, aD, f, j, bB, G, bC, aE, bD, H i
	var bE, aF, bF, n, bG, o, aG, aH, aI, K, aJ, bH, aK, ad, ae, bI i
	var bJ, L, bK, aL, bL, N, bM, aM, bN, q, bO, r, aN, aO, aP, O i
	var aQ, af, ag, ah, bP, ai, aR, s, aS, P, bQ, Q, bR, aT, bS, R i
	var bT, aU, bU, t, bV, w, aV, aW, aX, T, aY, bW, aZ, aj, a0, a1 i
	var ak, x, g, y, a2, bX, a3, bY, a4, a5, U, V, al, a6, am, a7 i
	var W, X, bZ, Y, b0, a8, b1, Z, b2, a9, b3, z, b4, A, ba, bb i
	var bc, aa, bd, an, b5, ao, be, bf, ap, C, h, D, bg, b6, bh, b7 i
	var bi, bj, ab, ac, k, bk, b8, bl, bm, b9, E, ca, bn, cb, cc, aq i
	var ar, cd, ce, F, bo, as, bp, at, au, cf, bq, br, bs, av, bt, aw i
	var ax, cg, bu, bv, bw, ay, bx, az, aA, ch, by, aB i
	_, _, _, _, _, _, _, _, _ = bC, bE, bK, bM, bR, bT, b0, b2, ce
	bz = m.G0
	c = bz - 16
	m.G0 = c
	if l0 == 0 {
		aB = l0
		goto d
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if bA&1 == 0 {
		aB = l0
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = *I(p.Add(a, u(l3)))
	aC = e + 4
	if d == aC {
		goto l
	}
	aD = 40
	f = l + aD
	j = d + aD
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	bC = base.B2i32(G < 0)
	if G < 0 {
		goto m
	}
	aE = f
n:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	bE = base.B2i32(H < 0)
	if H < 0 {
		goto o
	}
	aF = j
p:
	bF = *I(p.Add(a, v(u(j))+4))
	if H < 0 {
		goto q
	}
	n = H
r:
	bG = *I(p.Add(a, v(u(f))+4))
	if G < 0 {
		goto s
	}
	o = G
t:
	if u(n) < u(o) {
		goto u
	}
	aG = o
v:
	aH = Fn9463(m, aE, aF, aG)
	a = m.M
	if aH != 0 {
		K = aH
		goto e
	}
	if o == n {
		K = 0
		goto e
	}
	if u(o) < u(n) {
		goto w
	}
	aI = 1
x:
	K = aI
e:
	aJ = 0
	if -1 < base.I32_extend8_s(base.B2i32(aJ < K)-base.B2i32(K < aJ)) {
		goto y
	}
l:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d == bH {
		an = d
		goto z
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aK != 0 {
		goto A
	}
	ad = d
B:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if ad == bI {
		ad = ae
		goto B
	}
	am = ae
C:
	a7 = 40
	W = am + a7
	X = l + a7
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	b0 = base.B2i32(Y < 0)
	if Y < 0 {
		goto D
	}
	a8 = W
E:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	b2 = base.B2i32(Z < 0)
	if Z < 0 {
		goto F
	}
	a9 = X
G:
	b3 = *I(p.Add(a, v(u(X))+4))
	if Z < 0 {
		goto H
	}
	z = Z
I:
	b4 = *I(p.Add(a, v(u(W))+4))
	if Y < 0 {
		goto J
	}
	A = Y
K:
	if u(z) < u(A) {
		goto L
	}
	ba = A
M:
	bb = Fn9463(m, a8, a9, ba)
	a = m.M
	if bb != 0 {
		aa = bb
		goto f
	}
	if A == z {
		aa = 0
		goto f
	}
	if u(A) < u(z) {
		goto N
	}
	bc = 1
O:
	aa = bc
f:
	bd = 0
	if -1 < base.I32_extend8_s(base.B2i32(bd < aa)-base.B2i32(aa < bd)) {
		goto P
	}
	an = am
z:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b5 == 0 {
		bl = d
		bm = d
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = an
	k = an + 4
a:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bk != 0 {
		F = bk
		goto g
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bl = b8
	bm = k
Q:
	Fn15352(m, c, e, l+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto R
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4))) = E
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if bn == 0 {
		goto S
	}
	*I(p.Add(a, u(e))) = bn
S:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn13373(m, cb, E)
	a = m.M
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = cc + 1
	aq = 0
	*I(p.Add(a, u(c))) = aq
	ar = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = aq
	if ar == aq {
		goto T
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if cd != 1 {
		goto U
	}
	ce = Fn15513(m, ar+16)
	a = m.M
U:
	Fn9018(m, ar, 52)
	a = m.M
T:
	F = E
g:
	*I(p.Add(a, v(u(l3))+4)) = F
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if bo == 0 {
		goto V
	}
	as = bo
W:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if bp != 0 {
		as = bp
		goto W
	}
	bq = as
X:
	*I(p.Add(a, v(u(l3))+4)) = bq
	br = *I(p.Add(a, u(l1)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	if bs == 0 {
		goto Y
	}
	av = bs
Z:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if bt != 0 {
		av = bt
		goto Z
	}
	bu = av
aa:
	*I(p.Add(a, u(l1))) = bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	if bw == 0 {
		goto ab
	}
	ay = bw
ac:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if bx != 0 {
		ay = bx
		goto ac
	}
	by = ay
ad:
	*I(p.Add(a, u(l2))) = by
	aB = 0
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aB)
	m.G0 = c + 16
	return
P:
	ao = e + 4
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if be != 0 {
		goto ae
	}
	ab = ao
	ac = ao
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = ab
	k = ac
	goto a
A:
	al = aK
af:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if a6 != 0 {
		al = a6
		goto af
	}
	am = al
	goto C
y:
	bJ = *I(p.Add(a, u(j)))
	L = i(*S(p.Add(a, v(u(j))+11)))
	bK = base.B2i32(L < 0)
	if L < 0 {
		goto ag
	}
	aL = j
ah:
	bL = *I(p.Add(a, u(f)))
	N = i(*S(p.Add(a, v(u(f))+11)))
	bM = base.B2i32(N < 0)
	if N < 0 {
		goto ai
	}
	aM = f
aj:
	bN = *I(p.Add(a, v(u(f))+4))
	if N < 0 {
		goto ak
	}
	q = N
al:
	bO = *I(p.Add(a, v(u(j))+4))
	if L < 0 {
		goto am
	}
	r = L
an:
	if u(q) < u(r) {
		goto ao
	}
	aN = r
ap:
	aO = Fn9463(m, aL, aM, aN)
	a = m.M
	if aO != 0 {
		O = aO
		goto h
	}
	if r == q {
		O = 0
		goto h
	}
	if u(r) < u(q) {
		goto aq
	}
	aP = 1
ar:
	O = aP
h:
	aQ = 0
	if base.I32_extend8_s(base.B2i32(aQ < O)-base.B2i32(O < aQ)) <= -1 {
		goto as
	}
	F = d
	goto g
m:
	aE = bB
	goto n
o:
	aF = bD
	goto p
q:
	n = bF
	goto r
s:
	o = bG
	goto t
u:
	aG = n
	goto v
w:
	aI = -1
	goto x
as:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if af != 0 {
		goto at
	}
	ag = d
au:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != bP {
		ag = ah
		goto au
	}
	s = ah
av:
	aS = d + 4
	if s == aC {
		aZ = af
		goto aw
	}
	P = s + 40
	bQ = *I(p.Add(a, u(f)))
	Q = i(*S(p.Add(a, v(u(f))+11)))
	bR = base.B2i32(Q < 0)
	if Q < 0 {
		goto ax
	}
	aT = f
ay:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	bT = base.B2i32(R < 0)
	if R < 0 {
		goto az
	}
	aU = P
aA:
	bU = *I(p.Add(a, v(u(P))+4))
	if R < 0 {
		goto aB
	}
	t = R
aC:
	bV = *I(p.Add(a, v(u(f))+4))
	if Q < 0 {
		goto aD
	}
	w = Q
aE:
	if u(t) < u(w) {
		goto aF
	}
	aV = w
aG:
	aW = Fn9463(m, aT, aU, aV)
	a = m.M
	if aW != 0 {
		T = aW
		goto i
	}
	if w == t {
		T = 0
		goto i
	}
	if u(w) < u(t) {
		goto aH
	}
	aX = 1
aI:
	T = aX
i:
	aY = 0
	if -1 < base.I32_extend8_s(base.B2i32(aY < T)-base.B2i32(T < aY)) {
		goto aJ
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aZ = bW
aw:
	if aZ != 0 {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	k = aS
	goto a
ag:
	aL = bJ
	goto ah
ai:
	aM = bL
	goto aj
ak:
	q = bN
	goto al
am:
	r = bO
	goto an
ao:
	aN = q
	goto ap
aq:
	aP = -1
	goto ar
at:
	ai = af
aL:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aR != 0 {
		ai = aR
		goto aL
	}
	s = ai
	goto av
aJ:
	aj = e + 4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if a0 != 0 {
		goto aM
	}
	U = aj
	V = aj
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = U
	k = V
	goto a
ax:
	aT = bQ
	goto ay
az:
	aU = bS
	goto aA
aB:
	t = bU
	goto aC
aD:
	w = bV
	goto aE
aF:
	aV = t
	goto aG
aH:
	aX = -1
	goto aI
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	k = s
	goto a
aM:
	a1 = l + 40
	x = aj
	y = a0
	ak = x
	g = y
j:
	a2 = g + 40
	bX = Fn15126(m, a1, a2)
	a = m.M
	if -1 < base.I32_extend8_s(bX) {
		goto aN
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a3 != 0 {
		x = g
		y = a3
		ak = x
		g = y
		goto j
	}
	U = g
	V = g
	goto c
aO:
	U = g
	V = a4
	goto c
aN:
	bY = Fn15126(m, a2, a1)
	a = m.M
	if -1 < base.I32_extend8_s(bY) {
		U = g
		V = ak
		goto c
	}
	a4 = g + 4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if a5 != 0 {
		x = a4
		y = a5
		ak = x
		g = y
		goto j
	}
	goto aO
D:
	a8 = bZ
	goto E
F:
	a9 = b1
	goto G
H:
	z = b3
	goto I
J:
	A = b4
	goto K
L:
	ba = z
	goto M
N:
	bc = -1
	goto O
ae:
	bf = l + 40
	C = ao
	D = be
	ap = C
	h = D
k:
	bg = h + 40
	b6 = Fn15126(m, bf, bg)
	a = m.M
	if -1 < base.I32_extend8_s(b6) {
		goto aP
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bh != 0 {
		C = h
		D = bh
		ap = C
		h = D
		goto k
	}
	ab = h
	ac = h
	goto b
aQ:
	ab = h
	ac = bi
	goto b
aP:
	b7 = Fn15126(m, bg, bf)
	a = m.M
	if -1 < base.I32_extend8_s(b7) {
		ab = h
		ac = ap
		goto b
	}
	bi = h + 4
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bj != 0 {
		C = bi
		D = bj
		ap = C
		h = D
		goto k
	}
	goto aQ
R:
	return
V:
	at = F
aR:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if at != cf {
		at = au
		goto aR
	}
	bq = au
	goto X
Y:
	aw = br
aS:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if aw != cg {
		aw = ax
		goto aS
	}
	bu = ax
	goto aa
ab:
	az = bv
aT:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if az != ch {
		az = aA
		goto aT
	}
	by = aA
	goto ad
}
func Fn15997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, d, f, af, ag, ah, ai, aj, ak, al, o, am, an, z, ao i
	var ap, aq, ar, as, q, at, au, A, av, aw, ax, ay, az, w, aA, aB i
	var l, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, C, aM, aN, g, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, D, E, F, G, K, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, L, N, O, P, Q, bk, bl, bm, bn, R, T, bo i
	var bp, bq, s, r, n, V, e, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, W, bF, X, bG, bH, bI, Y, bJ, t, x, y i
	var Z, aa, ab, ac, bK, bL, bM, bN, bO, bP, bQ, bR, ad i
	var bS, bT, bU, bV, bW, bX, bY j
	_, _, _, _, _, _, _, _, _, _ = ak, am, an, ao, aq, ar, at, au, av, ax
	ae = m.G0
	c = ae - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	f = c - (l2+140)&-16
	m.G0 = f
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17707652, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(af)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = -1677723649
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 4504, 1))))
	if ai != 1 {
		goto f
	}
	aj = base.AtomicLoad32_8u(m, i(0), i(17926724))
	if aj != 1 {
		goto f
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17907328, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o, i(132), 4))), base.Ui32(i(1))))
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if z != 0 {
		goto j
	}
	ao = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(132), 4))), base.Ui32(i(1))))
b:
	az = 0
	w = *I(p.Add(a, k[5]))
	if w == az {
		goto d
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aA == 0 {
		goto d
	}
	aB = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = aB & -67108897
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	l = Fn9646(m, c+36, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Fn28725(m, l, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto k
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto l
	}
	aJ = *I(p.Add(a, u(l)))
	aK = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
l:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 5820, 4)))
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 1))) = b(aM)
	aN = *I(p.Add(a, v(u(c))+48))
	g = aN
m:
	aO = *I(p.Add(a, v(u(c))+52))
	if g == aO {
		goto n
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aP < 0 {
		goto o
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aQ
	bT = *J(p.Add(a, u(g)))
	*J(p.Add(a, v(u(c))+24)) = bT
p:
	aU = i(*S(p.Add(a, v(u(c))+35)))
	if aU < 0 {
		goto q
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aV
	bU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bU
r:
	aZ = Fn28724(m, c+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto s
	}
	ba = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ba {
		goto t
	}
	bb = *I(p.Add(a, v(u(c))+8))
	bc = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
t:
	switch aZ + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
e:
	bg = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bg {
		goto x
	}
	bh = *I(p.Add(a, v(u(c))+24))
	bi = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
x:
	g = g + 12
	goto m
g:
	ay = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ay | 1073743872
	goto b
f:
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(132), 4))), base.Ui32(i(1))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if A != 0 {
		goto y
	}
	av = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(132), 4))), base.Ui32(i(1))))
	goto b
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(132), 4))), base.Ui32(i(1))))
	if ap != 0 {
		goto g
	}
	goto b
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	ax = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(132), 4))), base.Ui32(i(1))))
	if aw == 0 {
		goto b
	}
	goto g
d:
	if l2 == 0 {
		goto z
	}
	bl = *I(p.Add(a, v(u(l0))+732))
	bm = Fn52157(m, bl, l1, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+712)) = l2
	*I(p.Add(a, v(u(l0))+708)) = bm
	if u(l2) <= 19 {
		goto A
	}
	s = l1
	r = l2
h:
	n = -60
B:
	if n == 0 {
		goto C
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+n+61)), 0, 1))) = b(V)
	if V != 0 {
		n = n + 1
		goto B
	}
C:
	e = f + n
	br = *I(p.Add(a, v(u(l0))+740))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+62)), 0, 4))) = br
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+66)), 0, 8))) = bY
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+74)), 0, 1))) = b(bs)
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 76, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e+75)), 0, 2))) = h(bv)
	bx = *I(p.Add(a, k[7]))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+77)), 0, 1))) = b(by)
	bz = *I(p.Add(a, v(u(l0))+744))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+78)), 0, 2))) = h(bA)
	bB = *I(p.Add(a, u(d)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 76, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e+83)), 0, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+82)), 0, 1))) = b(r)
	W = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e+91)), 0, 2))) = h(W)
	bF = i(u(bD) >> 16)
	*H(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 2))) = h(bF)
	X = r + -8
	if X == W {
		goto D
	}
	base.MemoryCopy(m, e+93, s+8, X)
D:
	bG = *I(p.Add(a, v(u(l0))+684))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	bJ = Fn9478(m, Y)
	a = m.M
	t = r + n + 86
	x = bJ
	y = Y
E:
	Z = f + t
	if x == 0 {
		goto F
	}
	aa = -1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+aa)), 0, 1))) = b(ab)
	ac = 1
	if ab != 0 {
		t = t + ac
		x = x + aa
		y = y + ac
		goto E
	}
G:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bM = Fn28736(m, bL+5216, f, t)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		ad = 1
		goto H
	}
	bO = *I(p.Add(a, u(d)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 148, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ad = bQ
H:
	m.G0 = c + 80
	return ad
c:
	bj = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = c + 48
	L = c + 76
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		goto I
	}
	Fn14958(m, N, O)
	a = m.M
	P = *I(p.Add(a, u(L)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn9018(m, Q, bk-Q)
	a = m.M
I:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
a:
	return 0
k:
	aE = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aF {
		goto J
	}
	aG = *I(p.Add(a, u(l)))
	aH = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto c
n:
	*I(p.Add(a, v(u(c))+24)) = c + 48
	D = c + 24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto K
	}
	Fn14958(m, E, F)
	a = m.M
	G = *I(p.Add(a, u(D)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, K, a9-K)
	a = m.M
K:
	goto d
o:
	aR = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, c+24, aR, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto p
i:
	a5 = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < a6 {
		goto L
	}
	a7 = *I(p.Add(a, v(u(c))+24))
	a8 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
q:
	aW = *I(p.Add(a, v(u(c))+24))
	aX = *I(p.Add(a, v(u(c))+28))
	Fn7948(m, c+8, aW, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto i
	}
	goto r
s:
	a1 = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < a2 {
		goto M
	}
	a3 = *I(p.Add(a, v(u(c))+8))
	a4 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto i
u:
	bf = 1
	*B(p.Add(a, v(u(C))+48)) = b(bf)
	goto e
v:
	be = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = be | 32
	goto e
w:
	bd = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = bd | 67108864
	goto e
z:
	bo = *I(p.Add(a, v(u(l0))+728))
	Fn52328(m, bo, 21)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(l0))+728))
	s = bq
	r = 20
	goto h
A:
	if l2 == 0 {
		goto N
	}
	base.MemoryCopy(m, c+48, l1, l2)
N:
	R = 20
	T = R - l2
	if T == 0 {
		goto O
	}
	base.MemoryFill(m, c+48+l2, i(0), T)
O:
	s = c + 48
	r = R
	goto h
F:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+-1)), 0, 1))) = b(bK)
	goto G
}
func Fn17589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, c, au, bn, bo, e, bp, b, av, bq, n, br, aw, ax, K, z i
	var bs, ac, bt, ay, A, g, bu, az, bv, aA, aB, aC, bw, bx, o, by i
	var s, L, aD, aE, ad, bz, aF, N, aG, bA, ae, bB, bC, aH, aI, bD i
	var aJ, l, bE, aK, bF, w, bG, bH, aL, aM, af, bI, O, bJ, bK, aN i
	var bL, bM, ag, bN, bO, aO, P, bP, k, aP, aQ, t, aR, aS, C, bQ i
	var aT, bR, aU, aV, bS, bT, bU, bV, bW, ah, ai, aj, aW, aX, Q, ak i
	var bX, bY, aY, aZ, bZ, b0, b1, a0, D, a1, a2, R, b2, b3, b4, b5 i
	var al, a3, a4, a5, a6, T, b6, b7, b8, b9, am, a7, a8, q, r, ca i
	var V, W, d, X, cb, x, a9, ba, cc, y, bb, Y, cd, an, E, ce i
	var ao, cf, Z, cg, G, bc, ch, aa, ci, ap, cj, ab i
	var bd, be f
	var ck, bf, cl, cm, bg, aq, cn, bh, ar, co, bi, bj, cp, as, bk, bl j
	var cq, at j
	bm = m.G0
	c = bm - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	au = 1
	if 100 < u(l2) {
		ab = au
		goto e
	}
	bn = Fn17635(m, l3, c+12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		ab = au
		goto e
	}
	e = Fn17636(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if b != 0 {
		goto v
	}
	A = 0
d:
	g = Fn9012(m, 12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l1
	*I(p.Add(a, v(u(g))+4)) = e
	az = 0
	*I(p.Add(a, u(g))) = az
	bd = *F(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	bv = *I(p.Add(a, v(u(l3))+12))
	be = base.F32_convert_i32_u(bv + 1)
	if b == az {
		goto w
	}
	if base.F32_lt(base.F32_mul(bd, base.F32_convert_i32_u(b)), be) == 0 {
		s = b
		L = A
		goto f
	}
w:
	aA = b<<1 | (base.B2i32(u(b) < 3) | base.B2i32(b&(b+-1) != 0))
	aB = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(be, bd)))
	if u(aB) < u(aA) {
		goto x
	}
	aC = aB
y:
	Fn17588(m, l3, aC)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto z
	}
	o = *I(p.Add(a, v(u(l3))+4))
	if o&(o+-1) != 0 {
		goto A
	}
	s = o
	L = (o + -1) & e
f:
	aD = *I(p.Add(a, u(l3)))
	aE = aD + L<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if ad != 0 {
		goto B
	}
	bz = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, u(g))) = bz
	*I(p.Add(a, v(u(l3))+8)) = g
	*I(p.Add(a, u(aE))) = l3 + 8
	aF = *I(p.Add(a, u(g)))
	if aF == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = s + -1
	if s&aG != 0 {
		goto C
	}
	ae = N & aG
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+ae<<2)), 0, 4))) = g
h:
	bC = *I(p.Add(a, v(u(l3))+12))
	*I(p.Add(a, v(u(l3))+12)) = bC + 1
D:
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if aH != 3 {
		a0 = aH
		goto E
	}
	aI = 358430
	bD = m.G0
	aJ = 32
	l = bD - aJ
	m.G0 = l
	bE = Fn9478(m, aI)
	a = m.M
	aK = l + 24
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = bf
	*I(p.Add(a, u(aK))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = bf
	bF = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 30, 2))) = h(bF)
	*J(p.Add(a, v(u(l))+8)) = base.I64_extend_i32_u(bE)
	Fn17639(m, l+4, l1, l+8)
	a = m.M
	w = *I(p.Add(a, v(u(l))+4))
	m.G0 = l + aJ
	bG = *I(p.Add(a, v(u(l1))+16))
	bH = *I(p.Add(a, u(l1)))
	if w == bG+bH*48 {
		goto b
	}
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 46, 2))))
	if aL&1024 == 0 {
		goto b
	}
	cl = j(*S(p.Add(a, v(u(w))+45)))
	cm = *J(p.Add(a, v(u(w))+24))
	aM = aL & 4096
	if aM != 0 {
		goto F
	}
	bg = cm
G:
	af = base.I32_wrap_i64(bg)
	if af == 0 {
		goto b
	}
	bI = *I(p.Add(a, v(u(w))+40))
	if aM != 0 {
		goto H
	}
	O = bI
I:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bJ != 35 {
		goto b
	}
	if af == 1 {
		goto J
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1, 1))))
	if bK != 47 {
		goto b
	}
J:
	aN = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 0
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aq
	Fn17595(m, c+16, O, af)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, u(aN)))
	if bM == 0 {
		goto K
	}
	ag = c + 16
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if bN == 0 {
		goto L
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	Fn9058(m, bO)
	a = m.M
L:
	aO = *I(p.Add(a, v(u(ag))+4))
	if aO == 0 {
		goto b
	}
	Fn9018(m, aO, 1)
	a = m.M
b:
	b1 = i(*H(p.Add(a, v(u(l1))+22)))
	a0 = b1
E:
	D = 0
	switch a0&65535 + -3 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		q = D
	}
c:
	r = Fn17635(m, l3, c+12)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if r == 0 {
		ab = q
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	W = *I(p.Add(a, u(r)))
	d = *I(p.Add(a, v(u(l3))+4))
	X = base.I32_popcnt(d)
	if 1 < u(X) {
		goto O
	}
	x = (d + -1) & V
j:
	a9 = *I(p.Add(a, u(l3)))
	ba = a9 + x<<2
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	y = cc
P:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if bb != r {
		y = bb
		goto P
	}
	if y == l3+8 {
		goto Q
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if 1 < u(X) {
		goto R
	}
	an = Y & (d + -1)
k:
	if an == x {
		Z = W
		goto S
	}
Q:
	if W == 0 {
		goto T
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if 1 < u(X) {
		goto U
	}
	ao = E & (d + -1)
l:
	if ao == x {
		G = E
		bc = W
		goto m
	}
T:
	*I(p.Add(a, u(ba))) = 0
	cf = *I(p.Add(a, u(r)))
	Z = cf
S:
	if Z != 0 {
		goto V
	}
	ap = 0
n:
	*I(p.Add(a, u(y))) = ap
	*I(p.Add(a, u(r))) = 0
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, v(u(l3))+12)) = cj + -1
	Fn9018(m, r, 12)
	a = m.M
	ab = q
e:
	m.G0 = c + 48
	return ab
a:
	return 0
v:
	av = base.I32_popcnt(b)
	if 1 < u(av) {
		goto W
	}
	n = (b + -1) & e
o:
	br = *I(p.Add(a, u(l3)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(br+n<<2)), 0, 4)))
	if aw == 0 {
		A = n
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ax == 0 {
		A = n
		goto d
	}
	K = ax
X:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if z == e {
		goto Y
	}
	if 1 < u(av) {
		goto Z
	}
	ac = z & (b + -1)
p:
	if ac == n {
		goto q
	}
	A = n
	goto d
W:
	if u(e) < u(b) {
		n = e
		goto o
	}
	bq = base.I32_rem_u_s(e, b)
	n = bq
	goto o
aa:
	A = n
	goto d
q:
	ay = *I(p.Add(a, u(K)))
	if ay != 0 {
		K = ay
		goto X
	}
	goto aa
Y:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if bt == l1 {
		goto D
	}
	goto q
Z:
	if u(z) < u(b) {
		ac = z
		goto p
	}
	bs = base.I32_rem_u_s(z, b)
	ac = bs
	goto p
z:
	bx = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 12)
	a = m.M
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
x:
	aC = aA
	goto y
A:
	if !(u(o) <= u(e)) {
		s = o
		L = e
		goto f
	}
	by = base.I32_rem_u_s(e, o)
	s = o
	L = by
	goto f
B:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(g))) = bB
	*I(p.Add(a, u(ad))) = g
	goto h
C:
	if u(N) < u(s) {
		ae = N
		goto i
	}
	bA = base.I32_rem_u_s(N, s)
	ae = bA
	goto i
F:
	bg = 21 - cl
	goto G
H:
	O = w + 24
	goto I
K:
	P = c + 16
	bP = m.G0
	k = bP - 32
	m.G0 = k
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if aP == 0 {
		Q = l0
		goto r
	}
	aQ = *I(p.Add(a, v(u(P))+12))
	t = l0
	aR = aP
	aS = aQ
	C = aQ
ab:
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 22, 2))))
	switch bQ&7 + -3 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
g:
	Q = 0
r:
	m.G0 = k + 32
	ak = c + 16
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	if bX == 0 {
		goto ae
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	Fn9058(m, bY)
	a = m.M
ae:
	aY = *I(p.Add(a, v(u(ak))+4))
	if aY == 0 {
		goto af
	}
	Fn9018(m, aY, 1)
	a = m.M
af:
	if Q == 0 {
		goto b
	}
	aZ = 1
	bZ = Fn17589(m, l0, Q, l2+aZ, l3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		q = aZ
		goto c
	}
	goto b
s:
	aW = 24
	aX = C + aW
	if aX != aj+ai*aW {
		t = ah
		aR = ai
		aS = aj
		C = aX
		goto ab
	}
	Q = ah
	goto r
ad:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 8)))
	if ar == -1 {
		goto g
	}
	co = *J(p.Add(a, u(t)))
	if v(co) <= v(ar) {
		goto g
	}
	bW = *I(p.Add(a, v(u(t))+16))
	ah = bW + base.I32_wrap_i64(ar)*24
	ai = aR
	aj = aS
	goto s
ac:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = cn
	bR = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))) = h(bR)
	if aT != 0 {
		goto ag
	}
	aU = 10036784
ah:
	*I(p.Add(a, v(u(k))+16)) = aU
	Fn17639(m, k+28, t, k)
	a = m.M
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	bS = *I(p.Add(a, v(u(t))+16))
	bT = *I(p.Add(a, u(t)))
	if aV == bS+bT*48 {
		goto g
	}
	bU = *I(p.Add(a, v(u(P))+16))
	bV = *I(p.Add(a, v(u(P))+12))
	ah = aV + 24
	ai = bU
	aj = bV
	goto s
ag:
	aU = aT
	goto ah
t:
	q = 1
	goto c
N:
	bk = j(*U(p.Add(a, u(l1))))
	if bk == 0 {
		q = D
		goto c
	}
	a5 = *I(p.Add(a, v(u(l1))+16))
	a6 = a5
	T = a5
	bl = bk
ai:
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(T+22)), 0, 2))))
	if 1 < u((b6+-3)&65535) {
		am = a6
		at = bl
		goto aj
	}
	b7 = Fn17589(m, l0, T, l2+1, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto t
	}
	b9 = *I(p.Add(a, v(u(l1))+16))
	cq = *J(p.Add(a, u(l1)))
	am = b9
	at = cq
aj:
	a7 = 24
	a8 = T + a7
	if a8 != am+base.I32_wrap_i64(at)*a7 {
		a6 = am
		T = a8
		bl = at
		goto ai
	}
	q = D
	goto c
M:
	bi = j(*U(p.Add(a, u(l1))))
	if bi == 0 {
		q = D
		goto c
	}
	a1 = *I(p.Add(a, v(u(l1))+16))
	a2 = a1
	R = a1
	bj = bi
ak:
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+46)), 0, 2))))
	if 1 < u((b2+-3)&65535) {
		al = a2
		as = bj
		goto al
	}
	b3 = Fn17589(m, l0, R+24, l2+1, l3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto t
	}
	b5 = *I(p.Add(a, v(u(l1))+16))
	cp = *J(p.Add(a, u(l1)))
	al = b5
	as = cp
al:
	a3 = 48
	a4 = R + a3
	if a4 != al+base.I32_wrap_i64(as)*a3 {
		a2 = al
		R = a4
		bj = as
		goto ak
	}
	q = D
	goto c
O:
	if u(V) < u(d) {
		x = V
		goto j
	}
	cb = base.I32_rem_u_s(V, d)
	x = cb
	goto j
m:
	if 1 < u(X) {
		goto am
	}
	aa = G & (d + -1)
u:
	if aa == x {
		ap = bc
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+aa<<2)), 0, 4))) = y
	ci = *I(p.Add(a, u(r)))
	ap = ci
	goto n
R:
	if u(Y) < u(d) {
		an = Y
		goto k
	}
	cd = base.I32_rem_u_s(Y, d)
	an = cd
	goto k
U:
	if u(E) < u(d) {
		ao = E
		goto l
	}
	ce = base.I32_rem_u_s(E, d)
	ao = ce
	goto l
V:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = cg
	bc = Z
	goto m
am:
	if u(G) < u(d) {
		aa = G
		goto u
	}
	ch = base.I32_rem_u_s(G, d)
	aa = ch
	goto u
}
func Fn18677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, aw, b, g, ax, ay, e, az, O, P, Q, r, s, aA, R, T i
	var t, aB, w, U, V, x, aC, W, y, z, aD, aE, aF, A, f, h i
	var X, B, Y, Z, C, D, aa, aG, ab, ac, ad, ae, E, aH, af, ag i
	var ah, ai, d, aI, aj, ak, F, G, al, aJ, am, an, aK, ao, aL, aM i
	var aN, ap, H, aq, K, aO, ar, L, N, aP, c, aQ, aR, aS, as, k i
	var at, aT, aU, aV, aW, aX, aY, aZ, a0, a1, l, a2, au, a3, av, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, n, bD, bE, bF, bG, bH, o, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	_, _, _ = aY, a2, a4
	q = 0
	aw = m.G0
	b = aw - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = q
	*J(p.Add(a, u(b))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if g < 1 {
		A = q
		f = q
		goto e
	}
	if u(g) < 1073741824 {
		goto h
	}
	Fn18678(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bH = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if o == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9018(m, o, bI-o)
	a = m.M
j:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	return
e:
	h = *I(p.Add(a, v(u(l1))+64))
	if h < 1 {
		goto f
	}
	X = 2
	B = h << (uint(X) % 32)
	Y = *I(p.Add(a, v(u(l1))+60))
	Z = *I(p.Add(a, v(u(b))+8))
	if (Z-f)>>(uint(X)%32) < h {
		goto k
	}
	C = f
	D = Y
	aa = B
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aG
	ab = 4
	ac = C + ab
	ad = aa + -4
	if ad != 0 {
		C = ac
		D = D + ab
		aa = ad
		goto l
	}
	*I(p.Add(a, v(u(b))+4)) = ac
f:
	c = Fn9646(m, l0, 1431543)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(b))+4))
	aS = *I(p.Add(a, u(b)))
	as = 1
	k = aS
m:
	if k == aR {
		goto n
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if as&1 == 0 {
		goto o
	}
	Fn13480(m, b+12, at)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aU {
		goto p
	}
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
p:
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, u(c))) = bL
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aX
g:
	as = 0
	k = k + 4
	goto m
h:
	ay = *I(p.Add(a, v(u(l1))+76))
	e = Fn18679(m, b+12, g, 0, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	P = g << 2
	Q = P
	r = ay
	s = O
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aA
	R = 4
	T = Q + -4
	if T != 0 {
		Q = T
		r = r + R
		s = s + R
		goto q
	}
	*I(p.Add(a, v(u(e))+8)) = O + P
	t = 0
	*I(p.Add(a, v(u(b))+4)) = t
	aB = *I(p.Add(a, v(u(e))+4))
	w = *I(p.Add(a, u(b)))
	U = aB + w
	V = t - w
	if V == t {
		goto r
	}
	base.MemoryCopy(m, U, w, V)
r:
	x = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(e))+4)) = x
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*I(p.Add(a, v(u(e))+8)) = x
	aC = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(e))+12)) = aC
	*I(p.Add(a, u(e))) = x
	*I(p.Add(a, u(b))) = U
	*J(p.Add(a, v(u(b))+4)) = bJ
	W = *I(p.Add(a, v(u(e))+4))
	y = *I(p.Add(a, v(u(e))+8))
	if W == y {
		goto s
	}
	*I(p.Add(a, v(u(e))+8)) = y + (W-y+3)&-4
s:
	z = *I(p.Add(a, u(e)))
	if z == 0 {
		goto t
	}
	aD = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, z, aD-z)
	a = m.M
t:
	aE = *I(p.Add(a, u(b)))
	aF = *I(p.Add(a, v(u(b))+4))
	A = aE
	f = aF
	goto e
k:
	ae = (f - A) >> 2
	E = ae + h
	if u(E) < 1073741824 {
		goto u
	}
	Fn18678(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
u:
	af = Z - A
	ag = af >> 1
	if u(E) < u(ag) {
		goto v
	}
	ah = E
w:
	if u(af) < 2147483644 {
		goto x
	}
	ai = 1073741823
y:
	d = Fn18679(m, b+12, ai, ae, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ak = aj + B
	F = Y
	G = aj
	al = B
z:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = aJ
	am = 4
	an = al + -4
	if an != 0 {
		F = F + am
		G = G + am
		al = an
		goto z
	}
	*I(p.Add(a, v(u(d))+8)) = ak
	aK = *I(p.Add(a, v(u(b))+4))
	ao = aK - f
	if ao == 0 {
		goto A
	}
	base.MemoryCopy(m, ak, f, ao)
A:
	aL = *I(p.Add(a, v(u(d))+8))
	aM = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(d))+8)) = aL + (aM - f)
	*I(p.Add(a, v(u(b))+4)) = f
	aN = *I(p.Add(a, v(u(d))+4))
	ap = *I(p.Add(a, u(b)))
	H = f - ap
	aq = aN - H
	if H == 0 {
		goto B
	}
	base.MemoryCopy(m, aq, ap, H)
B:
	K = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(d))+4)) = K
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*I(p.Add(a, v(u(d))+8)) = K
	aO = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(d))+12)) = aO
	*I(p.Add(a, u(d))) = K
	*I(p.Add(a, u(b))) = aq
	*J(p.Add(a, v(u(b))+4)) = bK
	ar = *I(p.Add(a, v(u(d))+4))
	L = *I(p.Add(a, v(u(d))+8))
	if ar == L {
		goto C
	}
	*I(p.Add(a, v(u(d))+8)) = L + (ar-L+3)&-4
C:
	N = *I(p.Add(a, u(d)))
	if N == 0 {
		goto D
	}
	aP = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, N, aP-N)
	a = m.M
D:
	goto f
v:
	ah = ag
	goto w
x:
	ai = ah
	goto y
E:
	bE = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < bE {
		goto g
	}
	bF = *I(p.Add(a, v(u(b))+12))
	bG = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
	goto g
n:
	be = *I(p.Add(a, u(l1)))
	switch be + -1 {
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
c:
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto J
	}
	*I(p.Add(a, v(u(b))+4)) = n
	bD = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, bD-n)
	a = m.M
J:
	m.G0 = b + 32
	return
b:
	ba = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bb {
		goto K
	}
	bc = *I(p.Add(a, u(c)))
	bd = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
o:
	aY = Fn7953(m, c, 1535252, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	Fn13480(m, b+12, at)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	a2 = base.B2i32(l < 0)
	if l < 0 {
		goto L
	}
	au = b + 12
M:
	a3 = *I(p.Add(a, v(u(b))+16))
	if l < 0 {
		goto N
	}
	av = l
O:
	a4 = Fn7953(m, c, au, av)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto E
	}
	a6 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < a7 {
		goto P
	}
	a8 = *I(p.Add(a, v(u(b))+12))
	a9 = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
L:
	au = a1
	goto M
N:
	av = a3
	goto O
Q:
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bz {
		goto R
	}
	bA = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
R:
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, u(c))) = bS
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bC
	goto c
d:
	bv = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bw {
		goto S
	}
	bx = *I(p.Add(a, u(c)))
	by = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
I:
	Fn7974(m, b+12, 1528899, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	goto Q
G:
	Fn7974(m, b+12, 1528907, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bq {
		goto T
	}
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
T:
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, u(c))) = bQ
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bt
	goto c
H:
	Fn7974(m, b+12, 1528915, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bl {
		goto U
	}
	bm = *I(p.Add(a, u(c)))
	bn = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
U:
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, u(c))) = bP
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bo
	goto c
F:
	Fn7974(m, b+12, 1528873, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto d
	}
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bg {
		goto V
	}
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
V:
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, u(c))) = bO
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bj
	goto c
}
func Fn18717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, t, G, q, H, K, L, N, O, P, f, Q, R, T, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, g, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, h, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, x, be, n, bf, y, r i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, o, bs, s, bt i
	var bu, z, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, e, bH i
	var bI, bJ, w i
	var bK, bL, A, bM, C, E, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	var bX, bY j
	var bZ, b0 d
	_ = H
	F = m.G0
	c = F - 192
	m.G0 = c
	t = c + 96
	G = m.G0
	q = G - 16
	m.G0 = q
	if t == 0 {
		goto j
	}
	H = Fn9092(m, 0, q)
	a = m.M
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bK
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	L = base.I32_div_s(K, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.I64_extend_i32_s(L)
j:
	m.G0 = q + 16
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	A = 1000000
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	C = bL*A + bM
	E = base.I64_div_u_s(C, A)
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14841504, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i, i, j))(m, 14841504, c+152, E)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	bN = C - E*1000000
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = u(bN)
	*I(p.Add(a, v(u(c))+96)) = 10838068
	*I(p.Add(a, v(u(c))+100)) = 0
	base.MemoryCopy(m, c+104, c+152, i(40))
	*I(p.Add(a, v(u(c))+144)) = 12
	f = Fn9646(m, c+76, 469186)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(c))+96))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	V = m.T0[T].(func(*base.Module, i) i)(m, c+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	X = Fn28845(m, l1, f, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(f)))
	af = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	if X != 0 {
		w = 1
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	m.T0[ah].(func(*base.Module, i, i))(m, c+56, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 4))) = aj
	*I(p.Add(a, v(u(c))+76)) = 9823728
	*I(p.Add(a, v(u(c))+80)) = 0
	bP = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+84)) = bP
	g = Fn9646(m, c+56, 389993)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+76))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, c+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	ap = Fn28845(m, l1, g, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < av {
		goto l
	}
	aw = *I(p.Add(a, u(g)))
	ax = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
l:
	if ap != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+56)) = 10035608
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+64)) = bZ
	h = Fn9646(m, c+40, 375604)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+56))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, c+56)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	aD = Fn28845(m, l1, h, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aJ {
		goto m
	}
	aK = *I(p.Add(a, u(h)))
	aL = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
m:
	if aD != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+40)) = 9971128
	bS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))))
	*J(p.Add(a, v(u(c))+48)) = bS
	k = Fn9646(m, c+24, 482589)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(c))+40))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, c+40)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	aR = Fn28845(m, l1, k, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto h
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aX {
		goto n
	}
	aY = *I(p.Add(a, u(k)))
	aZ = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
n:
	if aR != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+24)) = 10035608
	b0 = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+32)) = b0
	l = Fn9646(m, c+12, 142078)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+24))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 24, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, c+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto i
	}
	a5 = Fn28845(m, l1, l, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto i
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bb {
		goto o
	}
	bc = *I(p.Add(a, u(l)))
	bd = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
o:
	x = 1
	if a5 != 0 {
		e = x
		goto b
	}
	be = *I(p.Add(a, v(u(l0))+24))
	bV = j(*U(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))))
	n = Fn9646(m, c+12, 459321)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	y = 16
	r = Fn52206(m, y, y)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto p
	}
	if r == 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = bV
	*I(p.Add(a, u(r))) = 9823668
	*I(p.Add(a, v(u(r))+4)) = 0
q:
	bi = Fn28845(m, l1, n, r)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto r
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bo {
		goto s
	}
	bp = *I(p.Add(a, u(n)))
	bq = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
s:
	if bi != 0 {
		e = x
		goto b
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	o = Fn9646(m, c+12, 377318)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	s = Fn52206(m, 12, 16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto t
	}
	if s == 0 {
		goto u
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 1))) = b(br)
	*I(p.Add(a, u(s))) = 9755492
	*I(p.Add(a, v(u(s))+4)) = 0
u:
	z = Fn28845(m, l1, o, s)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto v
	}
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bE {
		e = z
		goto b
	}
	bF = *I(p.Add(a, u(o)))
	bG = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
	e = z
b:
	bH = i(*S(p.Add(a, v(u(c))+95)))
	if -1 < bH {
		w = e
		goto e
	}
	bI = *I(p.Add(a, v(u(c))+84))
	bJ = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
	w = e
e:
	m.G0 = c + 192
	return w
c:
	return 0
d:
	Z = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto w
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto c
a:
	bA = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < bB {
		goto x
	}
	bC = *I(p.Add(a, v(u(c))+84))
	bD = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto c
f:
	ar = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < as {
		goto y
	}
	at = *I(p.Add(a, u(g)))
	au = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
g:
	aF = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aG {
		goto z
	}
	aH = *I(p.Add(a, u(h)))
	aI = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
h:
	aT = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aU {
		goto A
	}
	aV = *I(p.Add(a, u(k)))
	aW = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
i:
	a7 = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a8 {
		goto B
	}
	a9 = *I(p.Add(a, u(l)))
	ba = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bk = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bl {
		goto C
	}
	bm = *I(p.Add(a, u(n)))
	bn = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bw = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bx {
		goto D
	}
	by = *I(p.Add(a, u(o)))
	bz = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
}
func Fn20524(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, c, f, aA, L, aB, aC, aD, aE, aF, N, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, O, aQ, aR, P, s, Q, aS, aT, R, aU, aV i
	var aW, t, g, T, aX, aY, aZ, a0, a1, V, a2, a3, a4, d, n, a5 i
	var a6, W, a7, o, w, X, x, y, z, q, Y, Z, a8, aa, A, ab i
	var C, D, E, r, ac, ad, a9, ae, ba, F, bb, af, bc, bd, ag, be i
	var h, ah, ai, bf, aj, ak, bg, bh, bi, bj, bk, bl, e, al, bm, l i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, G, bw, bx, by, bz, bA, bB i
	var am, an, bC, bD, bE, bF, bG, bH, bI, ao, bJ, bK, bL, bM, bN, ap i
	var bO, bP, bQ, bR, H, bS, bT, bU, bV, bW, aq, ar, bX, bY, bZ, b0 i
	var b1, b2, b3, as, at, au, av, K, b4, aw, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg i
	var ax, ay, ch, ci, cj, ck, cl, cm j
	_, _, _, _, _, _, _, _, _ = bi, bo, bz, bC, bF, bK, bU, bX, b0
	az = m.G0
	c = az - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = f
	aA = m.G1
	L = *I(p.Add(a, base.MemoryEA32(m, u(aA+544), 0, 4)))
	if L == 0 {
		goto m
	}
	aB = *I(p.Add(a, base.MemoryEA32(m, u(f), 6208, 6212)))
	*I(p.Add(a, base.MemoryEA32(m, u(L), 520, 524))) = aB
m:
	*I(p.Add(a, base.MemoryEA32(m, u(f), 3380, 3384))) = c + 4
	aC = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18400900, 18400901))))
	if aC != 0 {
		goto n
	}
	Fn25078(m, f, 1041, 0, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = 1
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 16, 17))) = b(aE)
	aF = *I(p.Add(a, v(u(c))+4))
	N = Fn24124(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(N), 12, 16)))
	Fn28731(m, aH+5216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(N))+12))
	*I(p.Add(a, base.MemoryEA32(m, u(aJ), 5216, 5220))) = 0
	aK = *I(p.Add(a, v(u(c))+4))
	Fn24123(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
o:
	ce = *I(p.Add(a, k[8]))
	cf = *I(p.Add(a, base.MemoryEA32(m, u(ce), 92, 96)))
	m.T0[cf].(func(*base.Module))(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	m.G0 = c + 96
	return 0
n:
	aM = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(aM+384), 0, 4))) = f
	aN = 1
	*B(p.Add(a, base.MemoryEA32(m, u(f), 4404, 4405))) = b(aN)
	aO = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(aO+380), 0, 4))) = f + 12
	aP = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(f), 6204, 6208))) = aP
	O = *I(p.Add(a, k[9]))
	aQ = *I(p.Add(a, v(u(c))+4))
	Fn20544(m, O, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+4))
	s = 0
	*B(p.Add(a, base.MemoryEA32(m, u(P), 6232, 6233))) = b(s)
	*B(p.Add(a, v(u(P))+1716)) = b(s)
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(14844664), 4)))))
	aS = i(*B(p.Add(a, k[10])))
	if aS != 1 {
		goto p
	}
	aT = 4207
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(aT))
p:
	R = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	if R == 0 {
		goto q
	}
	aU = *I(p.Add(a, v(u(c))+4))
	aV = m.T0[R].(func(*base.Module, i) i)(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = aV
g:
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 16, 17))) = b(K)
	b4 = *I(p.Add(a, v(u(c))+4))
	aw = Fn24124(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(aw), 12, 16)))
	Fn28731(m, b6+5216)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(aw))+12))
	*I(p.Add(a, base.MemoryEA32(m, u(b8), 5216, 5220))) = 0
	b9 = *I(p.Add(a, v(u(c))+4))
	Fn24123(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(c))+4))
	Fn20548(m, O, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(Q))
	goto o
b:
	return 0
a:
	cd = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(Q))
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto b
q:
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 92, 96))) = t
	*I(p.Add(a, base.MemoryEA32(m, u(t), 3380, 3384))) = c + 92
	g = *I(p.Add(a, base.MemoryEA32(m, u(t), 4260, 4264)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	if T == 71225 {
		goto h
	}
	aX = *I(p.Add(a, k[11]))
	aY = *I(p.Add(a, base.MemoryEA32(m, u(g), 12, 16)))
	if 4 < u(aY) {
		V = T
		goto r
	}
	aZ = Fn28750(m, g, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto h
	}
	a1 = *I(p.Add(a, u(g)))
	V = a1
r:
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, base.MemoryEA32(m, u(V), 0, 4))) = 1953460066
	a2 = *I(p.Add(a, u(g)))
	a3 = 0
	*B(p.Add(a, base.MemoryEA32(m, u(a2), 4, 5))) = b(a3)
	*I(p.Add(a, v(u(g))+8)) = aX
h:
	a4 = *I(p.Add(a, v(u(c))+92))
	d = *I(p.Add(a, base.MemoryEA32(m, u(a4), 4260, 4264)))
	n = 9359917
	a5 = *I(p.Add(a, k[11]))
	a6 = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 76, 77))))
	if a6 != 1 {
		goto s
	}
	W = 0
	*I(p.Add(a, v(u(d))+72)) = W
	*B(p.Add(a, v(u(d))+76)) = b(W)
	a7 = *I(p.Add(a, v(u(d))+60))
	Fn9058(m, a7)
	a = m.M
s:
	o = 0
	*B(p.Add(a, v(u(d))+76)) = b(o)
	*I(p.Add(a, v(u(d))+72)) = o
	*I(p.Add(a, v(u(d))+64)) = o
	*I(p.Add(a, v(u(d))+60)) = 9359917
	*I(p.Add(a, v(u(d))+68)) = a5
	w = Fn9478(m, n)
	a = m.M
	if w == o {
		goto t
	}
	X = 95
	if u(w) < u(X) {
		goto u
	}
	x = X
v:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 196, 200))) = x
	y = n
	z = x
	q = d + 100
w:
	if z == 0 {
		goto x
	}
	Y = i(*B(p.Add(a, base.MemoryEA32(m, u(y), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(q), 0, 1))) = b(Y)
	Z = 1
	if Y != 0 {
		y = y + Z
		z = z + -1
		q = q + Z
		goto w
	}
i:
	A = Fn9478(m, n)
	a = m.M
	if A == 0 {
		goto y
	}
	ab = 255
	if u(A) < u(ab) {
		goto z
	}
	C = ab
A:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 820, 824))) = C
	D = C
	E = n
	r = d + 564
B:
	if D == 0 {
		goto C
	}
	ac = i(*B(p.Add(a, base.MemoryEA32(m, u(E), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))) = b(ac)
	ad = 1
	if ac != 0 {
		D = D + -1
		E = E + ad
		r = r + ad
		goto B
	}
j:
	ba = 1
	*B(p.Add(a, base.MemoryEA32(m, u(d), 853, 854))) = b(ba)
	*I(p.Add(a, v(u(d))+824)) = 2147483647
	F = *I(p.Add(a, base.MemoryEA32(m, u(d), 872, 876)))
	if F == 0 {
		goto k
	}
	bb = *I(p.Add(a, base.MemoryEA32(m, u(F), 4260, 4264)))
	if bb != d {
		goto k
	}
	af = 1
	base.AtomicStore32_8(m, F, i(9081), af)
	bc = *I(p.Add(a, v(u(d))+872))
	base.AtomicStore32_8(m, bc, i(9082), af)
k:
	bd = *I(p.Add(a, v(u(c))+92))
	ag = Fn24124(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+92))
	ah = *I(p.Add(a, base.MemoryEA32(m, u(h), 12, 16)))
	ai = *I(p.Add(a, base.MemoryEA32(m, u(h), 1620, 1624)))
	*I(p.Add(a, base.MemoryEA32(m, u(ah), 12, 16))) = ai
	*I(p.Add(a, base.MemoryEA32(m, u(ah), 16, 20))) = ai
	bf = *I(p.Add(a, base.MemoryEA32(m, u(ag), 8, 12)))
	*I(p.Add(a, v(u(ag))+8)) = bf | 131072
	aj = *I(p.Add(a, base.MemoryEA32(m, u(h), 5844, 5848)))
	ak = *I(p.Add(a, v(u(h))+1628))
	*I(p.Add(a, base.MemoryEA32(m, u(aj), 232, 236))) = ak
	*I(p.Add(a, base.MemoryEA32(m, u(aj), 236, 240))) = ak
	bg = i(*B(p.Add(a, k[10])))
	if bg != 1 {
		goto D
	}
	bh = *I(p.Add(a, k[12]))
	if bh == -1 {
		e = h
		goto E
	}
	bi = Fn9639(m, 17902020, 1559235, 57)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(c))+92))
	e = bl
E:
	al = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1680, 1681))))
	bm = 0
	*B(p.Add(a, v(u(e))+1680)) = b(bm)
	ax = *J(p.Add(a, v(u(e))+1440))
	*J(p.Add(a, v(u(e))+1440)) = ax & -262145
	ay = ax & 262144
	l = Fn11138(m, c+8, 1493643)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	bo = Fn46667(m, e, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto F
	}
	bt = i(*S(p.Add(a, base.MemoryEA32(m, u(l), 11, 12))))
	if -1 < bt {
		goto G
	}
	bu = *I(p.Add(a, u(l)))
	Fn9058(m, bu)
	a = m.M
G:
	*J(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = 10283192
	bv = *I(p.Add(a, v(u(c))+92))
	G = Fn20525(m, bv, c+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	bx = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, base.MemoryEA32(m, u(bx), 6224, 6228))) = 4096
	by = *I(p.Add(a, k[12]))
	if by == -1 {
		goto e
	}
	bz = Fn9639(m, 17902020, 1513775, 45)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = *I(p.Add(a, k[12]))
	if bB == -1 {
		goto e
	}
	if G != 0 {
		goto H
	}
	am = 304564
I:
	if G != 0 {
		goto J
	}
	an = 10
K:
	bC = Fn9639(m, 17902020, am, an)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	bE = *I(p.Add(a, k[12]))
	if bE == -1 {
		goto e
	}
	bF = Fn9639(m, 17902020, 9359890, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	Fn22860(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
e:
	*B(p.Add(a, v(u(e))+1680)) = b(al)
	if ay == 0 {
		goto L
	}
	ck = *J(p.Add(a, v(u(e))+1440))
	*J(p.Add(a, v(u(e))+1440)) = ck | 262144
L:
	if G != 0 {
		goto l
	}
D:
	ao = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
	if ao == 0 {
		goto M
	}
	bJ = *I(p.Add(a, k[12]))
	if bJ == -1 {
		ap = ao
		goto N
	}
	bK = Fn9639(m, 17902020, 1559553, 60)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+12))
	ap = bN
N:
	*I(p.Add(a, v(u(c))+88)) = 11996
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(c))+8)) = 10212904
	bO = *I(p.Add(a, v(u(l0))+8))
	bP = Fn9055(m, 74000)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = bO
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+12)) = bP
	*J(p.Add(a, v(u(c))+16)) = 0
	base.MemoryFill(m, c+32, i(0), i(52))
	bR = *I(p.Add(a, v(u(c))+92))
	H = Fn20525(m, bR, c+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	bT = *I(p.Add(a, k[12]))
	if bT == -1 {
		goto f
	}
	bU = Fn9639(m, 17902020, 1522309, 48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	bW = *I(p.Add(a, k[12]))
	if bW == -1 {
		goto f
	}
	if H != 0 {
		goto O
	}
	aq = 304564
P:
	if H != 0 {
		goto Q
	}
	ar = 10
R:
	bX = Fn9639(m, 17902020, aq, ar)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	bZ = *I(p.Add(a, k[12]))
	if bZ == -1 {
		goto f
	}
	b0 = Fn9639(m, 17902020, 9359890, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	Fn22860(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
f:
	*I(p.Add(a, v(u(c))+8)) = 10212904
	au = *I(p.Add(a, v(u(c))+12))
	av = 0
	*I(p.Add(a, v(u(c))+12)) = av
	if au == av {
		goto S
	}
	Fn9058(m, au)
	a = m.M
S:
	if H != 0 {
		goto l
	}
M:
	K = 0
	goto g
t:
	aa = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 196, 200))) = aa
	*B(p.Add(a, v(u(d))+100)) = b(aa)
	goto i
u:
	x = w
	goto v
x:
	a8 = 0
	*B(p.Add(a, base.MemoryEA32(m, u(q), 0, 1))) = b(a8)
	goto i
y:
	ae = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 820, 824))) = ae
	*B(p.Add(a, v(u(d))+564)) = b(ae)
	goto j
z:
	C = A
	goto A
C:
	a9 = 0
	*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))) = b(a9)
	goto j
l:
	K = 1
	goto g
c:
	bI = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA32(m, u(e), 1680, 1681))) = b(al)
	if ay == 0 {
		goto T
	}
	cj = *J(p.Add(a, v(u(e))+1440))
	*J(p.Add(a, v(u(e))+1440)) = cj | 262144
T:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
F:
	bq = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*S(p.Add(a, base.MemoryEA32(m, u(l), 11, 12))))
	if -1 < br {
		goto U
	}
	bs = *I(p.Add(a, u(l)))
	Fn9058(m, bs)
	a = m.M
U:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto c
H:
	am = 304506
	goto I
J:
	an = 12
	goto K
d:
	b3 = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12))) = 10212904
	as = *I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16)))
	at = 0
	*I(p.Add(a, v(u(c))+12)) = at
	if as == at {
		goto V
	}
	Fn9058(m, as)
	a = m.M
V:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
O:
	aq = 304506
	goto P
Q:
	ar = 12
	goto R
}
func Fn22305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aI u
	a := m.M
	var aJ, aK, c, n, aL, P, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, d, aZ, a0, Q, R, T, a1, a2, a3, e, a4, a5, V i
	var W, X, a6, a7, a8, f, a9, ba, Y, Z, aa, bb, bc, bd, g, be i
	var bf, ab, ac, ad, bg, bh, bi, bj, bk, ae, af, ag, bl, bm, bn, h i
	var bo, bp, ah, ai, aj, bq, br, bs, l, bt, bu, ak, al, am, bv, bw i
	var y, bx, by, bz, an, ao, ap, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var z, r, bJ, A, bK, bL, aq, bM, bN, bO, bP, bQ, bR, bS, ar, bT i
	var bU, bV, bW, C, bX, bY, bZ, D, b0, as, b1, b2, b3, b4, b5, b6 i
	var at, s, au, b7, b8, b9, ca, cb, av, cc, cd, ce, cf, aw, o, cg i
	var ax, E, ay, F, ch, ci, q, cj, t, ck, az, cl, aA, cm, cn, aB i
	var co, aC, cp, cq, G, H, w, aD, K, cr, aE, cs, aF, aG, ct, cu i
	var cv, cw, cx, cy, aH, L, N, cz, cA, cB, x, cC, cD, cE, cF, cG i
	var O i
	var cH, cI, cJ, cK, cL, cM, cN j
	_, _, _, _, _, _, _ = aN, bE, ci, ck, cC, cE, cG
	aJ = 0
	aK = m.G0
	c = aK - 528
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l1
	*B(p.Add(a, v(u(c))+59)) = b(aJ)
	n = l0 + 304
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aL&15 != 0 {
		goto z
	}
	P = 0
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aM == P {
		goto A
	}
z:
	aN = Fn9547(m, n, 0)
	a = m.M
A:
	if l2 != 0 {
		goto B
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if aO != 0 {
		goto e
	}
	aP = *I(p.Add(a, v(u(l0))+104))
	if aP != 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(l0))+132))
	if aQ == 0 {
		goto C
	}
e:
	aR = Fn22952(m, l1, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto c
	}
C:
	aT = *I(p.Add(a, v(u(l0))+48))
	if aT != 0 {
		goto f
	}
	aU = *I(p.Add(a, v(u(l0))+76))
	if aU != 0 {
		goto f
	}
	aV = *I(p.Add(a, v(u(l0))+20))
	if aV == 0 {
		goto D
	}
f:
	aW = Fn22952(m, l1, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto c
	}
D:
	aY = *I(p.Add(a, v(u(l0))+160))
	if aY == 0 {
		goto E
	}
	d = l0 + 140
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if aZ == 0 {
		goto F
	}
	a0 = *I(p.Add(a, v(u(d))+12))
	Fn9621(m, d, a0)
	a = m.M
	Q = 0
	*I(p.Add(a, v(u(d))+12)) = Q
	R = *I(p.Add(a, v(u(d))+4))
	if R == Q {
		goto g
	}
	T = R << 2
	if T == 0 {
		goto g
	}
	a1 = *I(p.Add(a, u(d)))
	base.MemoryFill(m, a1, i(0), T)
g:
	*I(p.Add(a, v(u(d))+20)) = 0
F:
	a2 = 1
	*B(p.Add(a, v(u(c))+59)) = b(a2)
E:
	a3 = *I(p.Add(a, v(u(l0))+104))
	if a3 == 0 {
		goto G
	}
	e = l0 + 84
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if a4 == 0 {
		goto H
	}
	a5 = *I(p.Add(a, v(u(e))+12))
	Fn9621(m, e, a5)
	a = m.M
	V = 0
	*I(p.Add(a, v(u(e))+12)) = V
	W = *I(p.Add(a, v(u(e))+4))
	if W == V {
		goto h
	}
	X = W << 2
	if X == 0 {
		goto h
	}
	a6 = *I(p.Add(a, u(e)))
	base.MemoryFill(m, a6, i(0), X)
h:
	*I(p.Add(a, v(u(e))+20)) = 0
H:
	a7 = 1
	*B(p.Add(a, v(u(c))+59)) = b(a7)
G:
	a8 = *I(p.Add(a, v(u(l0))+132))
	if a8 == 0 {
		goto I
	}
	f = l0 + 112
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if a9 == 0 {
		goto J
	}
	ba = *I(p.Add(a, v(u(f))+12))
	Fn9621(m, f, ba)
	a = m.M
	Y = 0
	*I(p.Add(a, v(u(f))+12)) = Y
	Z = *I(p.Add(a, v(u(f))+4))
	if Z == Y {
		goto i
	}
	aa = Z << 2
	if aa == 0 {
		goto i
	}
	bb = *I(p.Add(a, u(f)))
	base.MemoryFill(m, bb, i(0), aa)
i:
	*I(p.Add(a, v(u(f))+20)) = 0
J:
	bc = 1
	*B(p.Add(a, v(u(c))+59)) = b(bc)
I:
	bd = *I(p.Add(a, v(u(l0))+76))
	if bd == 0 {
		goto K
	}
	g = l0 + 56
	be = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if be == 0 {
		goto L
	}
	bf = *I(p.Add(a, v(u(g))+12))
	Fn9622(m, g, bf)
	a = m.M
	ab = 0
	*I(p.Add(a, v(u(g))+12)) = ab
	ac = *I(p.Add(a, v(u(g))+4))
	if ac == ab {
		goto j
	}
	ad = ac << 2
	if ad == 0 {
		goto j
	}
	bg = *I(p.Add(a, u(g)))
	base.MemoryFill(m, bg, i(0), ad)
j:
	*I(p.Add(a, v(u(g))+20)) = 0
L:
	bh = 1
	*B(p.Add(a, v(u(c))+59)) = b(bh)
K:
	bi = *I(p.Add(a, v(u(l0))+20))
	if bi == 0 {
		goto M
	}
	bj = *I(p.Add(a, v(u(l0))+20))
	if bj == 0 {
		goto N
	}
	bk = *I(p.Add(a, v(u(l0))+12))
	Fn9622(m, l0, bk)
	a = m.M
	ae = 0
	*I(p.Add(a, v(u(l0))+12)) = ae
	af = *I(p.Add(a, v(u(l0))+4))
	if af == ae {
		goto k
	}
	ag = af << 2
	if ag == 0 {
		goto k
	}
	bl = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, bl, i(0), ag)
k:
	*I(p.Add(a, v(u(l0))+20)) = 0
N:
	bm = 1
	*B(p.Add(a, v(u(c))+59)) = b(bm)
M:
	bn = *I(p.Add(a, v(u(l0))+48))
	if bn == 0 {
		goto O
	}
	h = l0 + 28
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if bo == 0 {
		goto P
	}
	bp = *I(p.Add(a, v(u(h))+12))
	Fn9622(m, h, bp)
	a = m.M
	ah = 0
	*I(p.Add(a, v(u(h))+12)) = ah
	ai = *I(p.Add(a, v(u(h))+4))
	if ai == ah {
		goto l
	}
	aj = ai << 2
	if aj == 0 {
		goto l
	}
	bq = *I(p.Add(a, u(h)))
	base.MemoryFill(m, bq, i(0), aj)
l:
	*I(p.Add(a, v(u(h))+20)) = 0
P:
	br = 1
	*B(p.Add(a, v(u(c))+59)) = b(br)
O:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if bs == 0 {
		goto Q
	}
	l = l0 + 196
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if bt == 0 {
		goto R
	}
	bu = *I(p.Add(a, v(u(l))+12))
	Fn9621(m, l, bu)
	a = m.M
	ak = 0
	*I(p.Add(a, v(u(l))+12)) = ak
	al = *I(p.Add(a, v(u(l))+4))
	if al == ak {
		goto m
	}
	am = al << 2
	if am == 0 {
		goto m
	}
	bv = *I(p.Add(a, u(l)))
	base.MemoryFill(m, bv, i(0), am)
m:
	*I(p.Add(a, v(u(l))+20)) = 0
R:
	bw = 1
	*B(p.Add(a, v(u(c))+59)) = b(bw)
Q:
	y = 0
	bx = *I(p.Add(a, v(u(l0))+20))
	if bx == y {
		x = y
		goto n
	}
	by = *I(p.Add(a, v(u(l0))+20))
	if by == 0 {
		goto S
	}
	bz = *I(p.Add(a, v(u(l0))+12))
	Fn9622(m, l0, bz)
	a = m.M
	an = 0
	*I(p.Add(a, v(u(l0))+12)) = an
	ao = *I(p.Add(a, v(u(l0))+4))
	if ao == an {
		goto o
	}
	ap = ao << 2
	if ap == 0 {
		goto o
	}
	bA = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, bA, i(0), ap)
o:
	*I(p.Add(a, v(u(l0))+20)) = 0
S:
	bB = 1
	*B(p.Add(a, v(u(c))+59)) = b(bB)
	x = y
n:
	cC = Fn9550(m, n)
	a = m.M
	cD = i(*B(p.Add(a, v(u(c))+59)))
	if cD != 1 {
		O = x
		goto p
	}
	cE = Fn22249(m, l0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	O = x
p:
	m.G0 = c + 528
	return O
c:
	cG = Fn9550(m, n)
	a = m.M
	O = 1
	goto p
B:
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+48)) = c + 59
	*I(p.Add(a, v(u(c))+44)) = c + 60
	bC = Fn22308(m, c+44, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	bE = Fn9559(m, 17820816, 0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l2
	bF = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = bF
	cH = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+24)) = cH
	Fn22977(m, c+72, c+24)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = m.G1
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+384)), 0, 4)))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = 10267480
	*I(p.Add(a, v(u(c))+504)) = 13286
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 8))) = 0
	r = Fn9012(m, 20)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		C = z
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = 10267796
	*I(p.Add(a, v(u(r))+8)) = 13287
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = c + 512
	*I(p.Add(a, v(u(c))+496)) = r
	A = 0
	bK = Fn22968(m, c+72, bI, c+496, 1, A, A, A)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto q
	}
	if bK == 0 {
		goto T
	}
	aq = 0
	*B(p.Add(a, v(u(c))+480)) = b(aq)
	D = aq
r:
	*B(p.Add(a, v(u(c))+492)) = b(D)
	b0 = *I(p.Add(a, v(u(c))+508))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	if as == 0 {
		goto U
	}
	b1 = *I(p.Add(a, v(u(c))+496))
	m.T0[as].(func(*base.Module, i))(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto V
	}
U:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 523, 1))))
	if -1 < b4 {
		goto W
	}
	b5 = *I(p.Add(a, v(u(c))+512))
	b6 = *I(p.Add(a, v(u(c))+520))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+496)) = 0
	at = i(*B(p.Add(a, v(u(c))+492)))
	if at != 0 {
		goto X
	}
	s = c + 496
Y:
	au = s + 8
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, u(au))) = 0
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 4))) = b7
	*J(p.Add(a, v(u(c))+512)) = cL
	b8 = i(*S(p.Add(a, v(u(c))+507)))
	if -1 < b8 {
		av = at
		goto Z
	}
	b9 = *I(p.Add(a, v(u(c))+496))
	ca = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
	cb = i(*B(p.Add(a, v(u(c))+492)))
	av = cb
Z:
	if av&1 == 0 {
		goto s
	}
	cc = i(*S(p.Add(a, v(u(c))+491)))
	if -1 < cc {
		goto s
	}
	cd = *I(p.Add(a, v(u(c))+480))
	ce = *I(p.Add(a, v(u(c))+488))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
s:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = cf
	cM = *J(p.Add(a, v(u(c))+512))
	*J(p.Add(a, v(u(c))+32)) = cM
	aw = 17820816
aa:
	aI++
	if aI&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	ax = 0
	E = o & 2147483647
	if E == 1 {
		goto ab
	}
	ay = o + -1
ac:
	if E == 2147483647 {
		goto ad
	}
	F = ay
ae:
	ch = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(0), 4))), base.Ui32(o), base.Ui32(F)))
	if o != ch {
		goto aa
	}
	if F != 0 {
		goto t
	}
	if cg != 0 {
		goto af
	}
	if -1 < o {
		goto t
	}
af:
	ci = Fn9368(m, aw, E)
	a = m.M
t:
	q = 0
	cj = *I(p.Add(a, v(u(c))+36))
	t = i(*S(p.Add(a, v(u(c))+43)))
	ck = base.B2i32(t < q)
	if t < q {
		goto ag
	}
	az = t
ah:
	if az == 0 {
		goto u
	}
	cl = *I(p.Add(a, v(u(c))+32))
	if t < q {
		goto ai
	}
	aA = c + 32
aj:
	cm = Fn22308(m, c+44, aA)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto u
	}
	aB = 0
	L = aB
	N = aB
v:
	cz = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < cz {
		goto ak
	}
	cA = *I(p.Add(a, v(u(c))+32))
	cB = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
ak:
	if N == 0 {
		goto c
	}
	x = L
	goto n
b:
	return 0
w:
	L = aH
	N = 1
	goto v
al:
	aH = 1
	goto w
a:
	cv = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < cw {
		goto am
	}
	cx = *I(p.Add(a, v(u(c))+32))
	cy = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
d:
	bX = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(C) {
		goto an
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
ao:
	D = 1
	goto r
q:
	bR = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	if ar == 0 {
		goto ap
	}
	bT = *I(p.Add(a, v(u(c))+496))
	m.T0[ar].(func(*base.Module, i))(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto aq
	}
ap:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 523, 1))))
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	C = bW
	goto d
T:
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 523, 1))))
	if !(bM < 0) {
		bN = *I(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 4))) = bN
		cI = *J(p.Add(a, v(u(c))+512))
		*J(p.Add(a, v(u(c))+480)) = cI
		D = 1
		goto r
	}
	bO = *I(p.Add(a, v(u(c))+512))
	bP = *I(p.Add(a, v(u(c))+516))
	Fn7948(m, c+480, bO, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto q
	}
	goto ao
aq:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		C = z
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
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	s = c + 480
	goto Y
ab:
	ay = ax
	goto ac
ad:
	F = ax
	goto ae
u:
	co = i(*B(p.Add(a, v(u(c))+59)))
	if co != 0 {
		aH = q
		goto w
	}
	if l3 == 0 {
		goto ar
	}
	aC = *I(p.Add(a, v(u(c))+60))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 1756, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 52, 4)))
	G = 3615
	H = 0
	w = -40
as:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[13]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[14]))), 0, 4)))
	if G < K {
		goto x
	}
	if aD+K <= G {
		goto x
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4)))
	aE = 2
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr+(G-K)<<(uint(aE)%32)+H<<(uint(aE)%32))), 0, 4)))
	aG = cs
at:
	*I(p.Add(a, u(c))) = l2
	Fn25222(m, aC, 1, 3615, aG, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	L = q
	N = 1
	goto v
ag:
	az = cj
	goto ah
ai:
	aA = cl
	goto aj
ar:
	*I(p.Add(a, v(u(c))+16)) = l2
	Fn52178(m, 3615, 0, c+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto al
y:
	aG = 433701
	goto at
x:
	aF = w + 4
	if aF != 0 {
		H = aD + H
		w = aF
		goto as
	}
	goto y
	goto y
}
func Fn22551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, ak, c, N, al, am, an, ao, ap, aq, z, s, ar, A, C, as i
	var at, t, O, D, au, E, w, av, F, G, aw, ax, x, n, K, ay i
	var az, P, L, Q, aA, aB, aC, aD, e, f, g, aE, aF, aG, aH, aI i
	var aJ, aK, R, aL, aM, aN, T, aO, aP, aQ, aR, aS, aT, aU, U, aV i
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, a6, a7, X, a8 i
	var a9, ba, bb, Y, bc, bd, be, bf, Z, aa, bg, bh, l, o, d, bi i
	var bj, ab, bk, ac, ad, bl, bm, bn, bo, bp, bq, ae, br, bs, bt, bu i
	var af, ag, bv, bw, bx, by, ah, bz, bA, bB, bC, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, q, bN, bO, bP, bQ, bR, ai, bS, bT, bU, y i
	var aj i
	var bV, bW, bX j
	_, _, _, _, _, _, _, _ = aR, aW, a4, a9, bC, bF, bI, bL
	r = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 24, 4))) = r
	*I(p.Add(a, v(u(l6))+4)) = l5
	*I(p.Add(a, u(l6))) = l4
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 36, 1))) = b(r)
	N = 1
	*B(p.Add(a, v(u(l6))+28)) = b(N)
	*I(p.Add(a, v(u(l6))+20)) = l2
	*I(p.Add(a, v(u(l6))+16)) = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(N)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1576, 4)))
	*I(p.Add(a, v(u(l2))+20)) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 372, 4)))
	ao = Fn22552(m, l1, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l6))+32)) = ao
	aq = *I(p.Add(a, u(l4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 372, 4)))
	s = z << 2
	if u(s) < u(z) {
		D = 0
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, v(u(l1))+4))
	C = (s + 7) & -8
	if u(ar-A) < u(C) {
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = A + C
	t = A
o:
	O = 0
	if t == O {
		D = O
		goto g
	}
	if z == 0 {
		goto h
	}
	if s == 0 {
		goto h
	}
	base.MemoryFill(m, t, i(0), s)
h:
	D = t
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 52, 4))) = D
	au = *I(p.Add(a, u(l4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 376, 4)))
	w = E * 20
	if u(w) < u(E) {
		n = r
		goto i
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	G = (w + 7) & -8
	if u(av-F) < u(G) {
		goto p
	}
	*I(p.Add(a, v(u(l1))+4)) = F + G
	x = F
q:
	if x == 0 {
		n = r
		goto i
	}
	if E == 0 {
		goto j
	}
	if w == 0 {
		goto j
	}
	base.MemoryFill(m, x, i(0), w)
j:
	n = x
i:
	*I(p.Add(a, v(u(l6))+8)) = n
	K = 1
	ay = *I(p.Add(a, v(u(l6))+32))
	if ay == 0 {
		y = K
		goto d
	}
	if n == 0 {
		y = K
		goto d
	}
	az = *I(p.Add(a, v(u(l6))+52))
	if az == 0 {
		y = K
		goto d
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	aj = l0 + i(k[15])
	L = l0 + 6936
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if Q == P {
		goto k
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aA == 0 {
		goto k
	}
	Fn20658(m, c+32, L, 0, 141361, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
k:
	aC = m.G1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 160, 4)))
	e = aD
	f = n
	g = 0
r:
	aE = *I(p.Add(a, u(l4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 372, 4)))
	if u(g) < u(aF) {
		goto s
	}
	aG = i(*B(p.Add(a, v(u(c))+32)))
	if aG&1 == 0 {
		goto t
	}
	aH = *I(p.Add(a, v(u(c))+36))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aJ = i(*B(p.Add(a, v(u(c))+34)))
	aK = i(*B(p.Add(a, v(u(c))+33)))
	if aK != 0 {
		goto u
	}
	R = 2
v:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 10214465, 1))))
	Fn20663(m, aH, aI, aJ, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto w
	}
t:
	*I(p.Add(a, v(u(l6))+12)) = f
	y = 0
d:
	m.G0 = c + 48
	return y
b:
	return 0
n:
	as = Fn52150(m, l1, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	t = as
	goto o
p:
	aw = Fn52150(m, l1, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	x = aw
	goto q
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if T == 0 {
		goto l
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aO == 0 {
		goto l
	}
	Fn20658(m, c+16, L, 1, 0, 128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	aR = Fn21535(m, c+16, 37170, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if base.I32_wrap_i64(j(v(l3)>>(uint(base.I64_extend_i32_u(g))%64)))&1 != 0 {
		goto x
	}
	aT = i(*B(p.Add(a, v(u(c))+16)))
	if aT&1 == 0 {
		goto y
	}
	aU = *I(p.Add(a, v(u(c))+20))
	U = 0
	Fn20661(m, aU, 418215, 383293, 5, U, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
y:
	aW = Fn14572(m, c+16, 381747, 420242)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	q = f
c:
	bN = i(*B(p.Add(a, v(u(c))+16)))
	if bN&1 == 0 {
		goto z
	}
	bO = *I(p.Add(a, v(u(c))+20))
	bP = *I(p.Add(a, v(u(c))+24))
	bQ = i(*B(p.Add(a, v(u(c))+18)))
	bR = i(*B(p.Add(a, v(u(c))+17)))
	if bR != 0 {
		goto A
	}
	ai = 2
B:
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 10214465, 1))))
	Fn20663(m, bO, bP, bQ, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto C
	}
z:
	e = e + 112
	f = q
	g = g + 1
	goto r
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	R = 3
	goto v
e:
	bK = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = Fn10058(m, c+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
a:
	bH = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = Fn10058(m, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto e
x:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 220, 4)))
	aZ = Fn20624(m, l0, aY, g, 4, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto D
	}
	a1 = i(*B(p.Add(a, v(u(c))+16)))
	if a1&1 == 0 {
		goto E
	}
	a2 = *I(p.Add(a, v(u(c))+20))
	V = 0
	Fn20661(m, a2, 418215, 383293, 5, V, V)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
E:
	a4 = Fn14572(m, c+16, 381747, 76932)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = f
	goto c
D:
	W = i(*B(p.Add(a, v(u(c))+16)))
	a6 = i(*B(p.Add(a, v(u(e))+4)))
	if a6&128 == 0 {
		goto F
	}
	if W&1 == 0 {
		goto G
	}
	a7 = *I(p.Add(a, v(u(c))+20))
	X = 0
	Fn20661(m, a7, 418215, 383293, 5, X, X)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
G:
	a9 = Fn14572(m, c+16, 381747, 55149)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = f
	goto c
F:
	if W&1 == 0 {
		goto H
	}
	bb = *I(p.Add(a, v(u(c))+20))
	Y = 0
	Fn20661(m, bb, 418215, 369366, 4, Y, Y)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
H:
	bd = *I(p.Add(a, v(u(l6))+52))
	be = *I(p.Add(a, v(u(l6))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+be<<2)), 0, 4))) = f
	bf = *I(p.Add(a, v(u(e))+52))
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = Z
	*J(p.Add(a, u(c))) = 0
	aa = *I(p.Add(a, u(aj)))
	if aa == Z {
		goto m
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bg == 0 {
		goto m
	}
	Fn20658(m, c, L, 0, 105894, 128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	l = bf
	o = 0
	d = f
I:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1394, 1))))
	if bj&1 != 0 {
		goto J
	}
	ab = 12
K:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(e+ab)), 0, 4)))
	if u(o) < u(bk) {
		goto L
	}
	ac = *I(p.Add(a, v(u(l6))+24))
	ad = 1
	*I(p.Add(a, v(u(l6))+24)) = ac + ad
	bl = *I(p.Add(a, v(u(l6))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+ac<<2)), 0, 4))) = g
	bm = i(*B(p.Add(a, u(c))))
	if bm&ad == 0 {
		q = d
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+4))
	bo = *I(p.Add(a, v(u(c))+8))
	bp = i(*B(p.Add(a, v(u(c))+2)))
	bq = i(*B(p.Add(a, v(u(c))+1)))
	if bq != 0 {
		goto M
	}
	ae = 2
N:
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 10214465, 1))))
	Fn20663(m, bn, bo, bp, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto O
	}
	q = d
	goto c
P:
	l = l + 24
	o = o + 1
	d = d + 20
	goto I
f:
	bE = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn10058(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
L:
	*H(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 2))) = h(o)
	bu = *I(p.Add(a, v(u(l6))+24))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(bu)
	af = 12
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+af)), 0, 4))) = ag
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+21)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(bv)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l+af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = base.I32_rotl(bw, i(16))
	bx = *I(p.Add(a, v(u(e))+12))
	if u(bx) <= u(o) {
		ah = 0
		goto Q
	}
	by = *I(p.Add(a, v(u(e))+4))
	ah = i(u(by)>>10) & 1
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = ah
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+18)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+10)), 0, 2))) = h(bz)
	bA = Fn11142(m, l0, ag)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	bC = Fn17265(m, c, bA)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto f
	}
	goto P
J:
	ab = 16
	goto K
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ae = 3
	goto N
C:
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
A:
	ai = 3
	goto B
}
func Fn24126(m *base.Module, l0 int32) int32 {
	var e u
	a := m.M
	var bW, r, bX, bY, bZ, b0, ak, s, b1, al, b2, b3, b4, t, b5, am i
	var b6, b7, b8, b9, ca, f, an, ao, ap, cb, D, aq, cc, cd, ce, cf i
	var cg, ch, ci, cj, ck, cl, ar, E, cm, as, F, cn, at, co, au, av i
	var aw, ax, cp, cq, ay, G, cr, az, H, cs, aA, ct, aB, aC, aD, aE i
	var aF, w, cu, cv, cw, cx, K, cy, cz, cA, cB, cC, aG, aH, aI, cD i
	var L, aJ, cE, aK, aL, N, aM, aN, cF, cG, y, aO, aP, aQ, O, P i
	var aR, aS, Q, cH, aT, aU, R, T, cI, aV, W, aW, aX, aY, cJ, cK i
	var cL, aZ, x, a0, a1, a2, a3, a4, cM, cN, cO, cP, a5, a6, a7, cQ i
	var X, a8, a9, ba, bb, cR, Y, bc, bd, be, bf, cS, Z, bg, bh, bi i
	var bj, cT, aa, bk, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 i
	var c6, c7, c8, c9, da, bl, bm, ab, bn, bo, bp, ac, bq, ad, br, db i
	var dc, dd, de, bs, df, dg, dh, bt, q, bu, di, dj, dk, bv, bw, bx i
	var z, by, bz, bA, bB, g, dl, bC, dm, ae, bD, dn, do, dp, dq, dr i
	var ds, dt, A, du, dv, dw, bE, bF, af, bG, dx, dy, dz, dA, bH, dB i
	var dC, bI, dD, dE, ag, bJ, dF, dG, dH, bK, bL, bM, dI, dJ, dK, h i
	var bN, bO, bP, dL, ah, bQ, dM, dN, bR, bS, ai, aj, c, d, C, l i
	var n, o, bT i
	var dO, bU, bV j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b3, b4, b7, b8, cc, cd, ce, cf, cg, ch, ci, cj, co, ct, cx, cB
	_, _, _, _, _, _, _, _, _, _, _ = cC, cK, cM, cO, cU, cY, c7, dq, ds, dJ, dO
	bW = m.G0
	r = bW - 16
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 10283480
	*I(p.Add(a, u(l0))) = 10283424
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9261, 1))))
	if bX != 1 {
		goto j
	}
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	dO = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, bY, i(520), 8))), base.Ui64(j(1))))
j:
	bZ = *I(p.Add(a, v(u(l0))+v(k[16])))
	if bZ == 4 {
		goto k
	}
	Fn24123(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto l
	}
k:
	ak = *I(p.Add(a, v(u(l0))+v(k[17])))
	if ak == 0 {
		goto m
	}
	Fn9058(m, ak)
	a = m.M
m:
	*J(p.Add(a, v(u(l0))+v(k[18]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[17]))) = 0
	s = l0 + 3128
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if b1&15 != 0 {
		goto n
	}
	al = 0
	b2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(al), base.Ui32(i(10))))
	if b2 == al {
		goto o
	}
n:
	b3 = Fn9547(m, s, 0)
	a = m.M
o:
	b4 = Fn9550(m, s)
	a = m.M
	t = l0 + 3156
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if b5&15 != 0 {
		goto p
	}
	am = 0
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(am), base.Ui32(i(10))))
	if b6 == am {
		goto q
	}
p:
	b7 = Fn9547(m, t, 0)
	a = m.M
q:
	b8 = Fn9550(m, t)
	a = m.M
	b9 = *I(p.Add(a, v(u(l0))+1072))
	Fn9058(m, b9)
	a = m.M
	*J(p.Add(a, v(u(l0))+1072)) = 0
	ca = *I(p.Add(a, v(u(l0))+v(k[19])))
	f = ca + 220
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if an == 0 {
		goto r
	}
	ao = 0
	*I(p.Add(a, u(f))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = ao
	ap = 18399584
	*I(p.Add(a, v(u(f))+8)) = ap
	*I(p.Add(a, v(u(f))+4)) = ap
	cb = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+12)) = cb
	D = an
s:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if aq != 0 {
		D = aq
		goto s
	}
r:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3268)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3184)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3212)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3240)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[21]))), 0, 4)))
	bR = l0 + i(k[22])
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if ck == 0 {
		goto b
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 12, 4)))
	if cl == 0 {
		goto b
	}
	ai = l0 + i(k[23])
	ar = l0 + 4456
t:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cm = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ar, i(0), 4))), base.Ui32(E), base.Ui32(E|-2147483648)))
	if E != cm {
		goto t
	}
	as = l0 + 4452
u:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[24]))), 0, 4)))
	cn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, as, i(0), 4))), base.Ui32(F), base.Ui32(F+1)))
	if F != cn {
		goto u
	}
	at = 2147483647
	co = Fn9368(m, as, at)
	a = m.M
	au = *I(p.Add(a, u(ai)))
	if au&at == 0 {
		goto b
	}
	av = au
v:
	aw = 0
	Fn9503(m, ar, aw, av, aw)
	a = m.M
	ax = *I(p.Add(a, u(ai)))
	if ax&2147483647 != 0 {
		av = ax
		goto v
	}
b:
	bS = l0 + i(k[25])
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	if cp == 0 {
		goto c
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 12, 4)))
	if cq == 0 {
		goto c
	}
	aj = l0 + i(k[26])
	ay = l0 + 9168
w:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cr = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ay, i(0), 4))), base.Ui32(G), base.Ui32(G|-2147483648)))
	if G != cr {
		goto w
	}
	az = l0 + 9164
x:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[27]))), 0, 4)))
	cs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, az, i(0), 4))), base.Ui32(H), base.Ui32(H+1)))
	if H != cs {
		goto x
	}
	aA = 2147483647
	ct = Fn9368(m, az, aA)
	a = m.M
	aB = *I(p.Add(a, u(aj)))
	if aB&aA == 0 {
		goto c
	}
	aC = aB
y:
	aD = 0
	Fn9503(m, ay, aD, aC, aD)
	a = m.M
	aE = *I(p.Add(a, u(aj)))
	if aE&2147483647 != 0 {
		aC = aE
		goto y
	}
c:
	aF = *I(p.Add(a, v(u(l0))+1184))
	if aF == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8256, 4)))
	if w == 0 {
		goto d
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if -1 < cu {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = 0
	cv = *I(p.Add(a, v(u(w))+8))
	Fn9058(m, cv)
	a = m.M
z:
	Fn9018(m, w, 136)
	a = m.M
d:
	cw = *I(p.Add(a, v(u(l0))+v(k[28])))
	if cw == 0 {
		goto A
	}
	cx = Fn9546(m, 17711184)
	a = m.M
	K = Fn45246(m, 18381576, l0+4512)
	a = m.M
	if K == 0 {
		goto e
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 400, 4)))
	cA = *I(p.Add(a, v(u(l0))+v(k[29])))
	if cz != cA {
		goto e
	}
	cB = Fn45247(m, 18381576, K)
	a = m.M
e:
	cC = Fn9550(m, 17711184)
	a = m.M
A:
	c = l0 + i(k[30])
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aG == 0 {
		goto B
	}
	aH = 0
	*I(p.Add(a, u(c))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aH
	aI = 18399584
	*I(p.Add(a, v(u(c))+8)) = aI
	*I(p.Add(a, v(u(c))+4)) = aI
	cD = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = cD
	L = aG
C:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, L)
	a = m.M
	if aJ != 0 {
		L = aJ
		goto C
	}
B:
	aK = *I(p.Add(a, v(u(l0))+v(k[31])))
	if aK == 0 {
		goto D
	}
	Fn9058(m, aK)
	a = m.M
D:
	*I(p.Add(a, v(u(l0))+v(k[16]))) = 5
	d = l0 + i(k[32])
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	aL = *I(p.Add(a, v(u(d))+8))
	N = *I(p.Add(a, v(u(d))+4))
	aM = (aL - N) >> 2
	if u(aM) < 3 {
		O = aL
		P = N
		aR = aM
		goto E
	}
	aN = N
F:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	Fn9018(m, cF, 4096)
	a = m.M
	cG = *I(p.Add(a, v(u(d))+4))
	y = cG + 4
	*I(p.Add(a, v(u(d))+4)) = y
	aO = *I(p.Add(a, v(u(d))+8))
	aP = 2
	aQ = (aO - y) >> (uint(aP) % 32)
	if u(aP) < u(aQ) {
		aN = y
		goto F
	}
	O = aO
	P = y
	aR = aQ
E:
	switch aR + -1 {
	case 0:
		aS = 256
		goto f
	case 1:
		goto G
	default:
	}
H:
	if P == O {
		goto g
	}
	Q = P
I:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9018(m, cH, 4096)
	a = m.M
	aT = Q + 4
	if aT != O {
		Q = aT
		goto I
	}
	aU = *I(p.Add(a, v(u(d))+4))
	R = *I(p.Add(a, v(u(d))+8))
	if aU == R {
		goto g
	}
	*I(p.Add(a, v(u(d))+8)) = R + (aU-R+3)&-4
g:
	T = *I(p.Add(a, u(d)))
	if T == 0 {
		goto J
	}
	cI = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, T, cI-T)
	a = m.M
J:
	C = l0 + i(k[33])
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if aV == 0 {
		goto K
	}
	W = aV
L:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9018(m, W, 16)
	a = m.M
	if aW != 0 {
		W = aW
		goto L
	}
K:
	aX = *I(p.Add(a, u(C)))
	aY = 0
	*I(p.Add(a, u(C))) = aY
	if aX == aY {
		goto M
	}
	cJ = *I(p.Add(a, v(u(C))+4))
	Fn9018(m, aX, cJ<<2)
	a = m.M
M:
	cK = Fn24092(m, l0+9084)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l0))+v(k[34])))
	if aZ == 0 {
		goto N
	}
	x = aZ
O:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	a1 = 0
	*I(p.Add(a, v(u(x))+12)) = a1
	a2 = *I(p.Add(a, u(x)))
	if a0 == a1 {
		goto P
	}
	Fn9058(m, a0)
	a = m.M
P:
	Fn9058(m, x)
	a = m.M
	if a2 != 0 {
		x = a2
		goto O
	}
N:
	a3 = *I(p.Add(a, v(u(l0))+v(k[35])))
	a4 = 0
	*I(p.Add(a, v(u(l0))+v(k[35]))) = a4
	if a3 == a4 {
		goto Q
	}
	Fn9058(m, a3)
	a = m.M
Q:
	cM = Fn20592(m, l0+9000)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn20592(m, l0+8988)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	l = l0 + i(k[36])
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if a5 == 0 {
		goto R
	}
	a6 = 0
	*I(p.Add(a, u(l))) = a6
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = a6
	a7 = 18399584
	*I(p.Add(a, v(u(l))+8)) = a7
	*I(p.Add(a, v(u(l))+4)) = a7
	cQ = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+12)) = cQ
	X = a5
S:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Fn9058(m, X)
	a = m.M
	if a8 != 0 {
		X = a8
		goto S
	}
R:
	n = l0 + i(k[37])
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if a9 == 0 {
		goto T
	}
	ba = 0
	*I(p.Add(a, u(n))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = ba
	bb = 18399584
	*I(p.Add(a, v(u(n))+8)) = bb
	*I(p.Add(a, v(u(n))+4)) = bb
	cR = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(n))+12)) = cR
	Y = a9
U:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	if bc != 0 {
		Y = bc
		goto U
	}
T:
	o = l0 + i(k[38])
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bd == 0 {
		goto V
	}
	be = 0
	*I(p.Add(a, u(o))) = be
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))) = be
	bf = 18399584
	*I(p.Add(a, v(u(o))+8)) = bf
	*I(p.Add(a, v(u(o))+4)) = bf
	cS = *I(p.Add(a, v(u(o))+16))
	*I(p.Add(a, v(u(o))+12)) = cS
	Z = bd
W:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
	if bg != 0 {
		Z = bg
		goto W
	}
V:
	bh = *I(p.Add(a, u(c)))
	if bh == 0 {
		goto X
	}
	bi = 0
	*I(p.Add(a, u(c))) = bi
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = bi
	bj = 18399584
	*I(p.Add(a, v(u(c))+8)) = bj
	*I(p.Add(a, v(u(c))+4)) = bj
	cT = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = cT
	aa = bh
Y:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
	if bk != 0 {
		aa = bk
		goto Y
	}
X:
	cU = Fn20673(m, l0+6936)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = l0 + 6912
	Fn24094(m, r+12)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn24095(m, l0+6900)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn24096(m, l0+6592)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = i(*S(p.Add(a, v(u(l0))+v(k[39]))))
	if -1 < c0 {
		goto Z
	}
	c1 = *I(p.Add(a, v(u(l0))+v(k[40])))
	c2 = *I(p.Add(a, v(u(l0))+v(k[41])))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
Z:
	c3 = *I(p.Add(a, v(u(l0))+v(k[42])))
	if -1 < c3 {
		goto aa
	}
	c4 = *I(p.Add(a, v(u(l0))+v(k[43])))
	Fn9058(m, c4)
	a = m.M
aa:
	c5 = *I(p.Add(a, v(u(l0))+v(k[44])))
	if -1 < c5 {
		goto ab
	}
	c6 = *I(p.Add(a, v(u(l0))+v(k[45])))
	Fn9058(m, c6)
	a = m.M
ab:
	c7 = Fn24097(m, l0+6388)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *I(p.Add(a, v(u(l0))+v(k[46])))
	if -1 < c9 {
		goto ac
	}
	da = *I(p.Add(a, v(u(l0))+v(k[47])))
	Fn9058(m, da)
	a = m.M
ac:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[48]))), 32, 4)))
	if bl == 0 {
		goto h
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 24, 4)))
	if bm == 0 {
		goto h
	}
	ab = bm
ad:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	Fn9018(m, ab, 32)
	a = m.M
	if bn != 0 {
		ab = bn
		goto ad
	}
h:
	bU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[49]))), 0, 8))) = bU
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[50]))), 0, 8))) = bU
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[51]))), 32, 4)))
	if bo == 0 {
		goto i
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 24, 4)))
	if bp == 0 {
		goto i
	}
	ac = bp
ae:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	Fn9018(m, ac, 32)
	a = m.M
	if bq != 0 {
		ac = bq
		goto ae
	}
i:
	bV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[52]))), 0, 8))) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[53]))), 0, 8))) = bV
	ad = *I(p.Add(a, v(u(l0))+v(k[19])))
	br = 0
	*I(p.Add(a, v(u(l0))+v(k[19]))) = br
	if ad == br {
		goto af
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 4, 4)))
	m.T0[dc].(func(*base.Module, i))(m, ad)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
af:
	de = i(*B(p.Add(a, v(u(l0))+v(k[54]))))
	if de != 1 {
		goto ag
	}
	bs = 0
	*I(p.Add(a, v(u(l0))+v(k[55]))) = bs
	*B(p.Add(a, v(u(l0))+v(k[54]))) = b(bs)
	df = *I(p.Add(a, v(u(l0))+v(k[56])))
	Fn9058(m, df)
	a = m.M
	*J(p.Add(a, v(u(l0))+v(k[56]))) = 0
ag:
	dg = *I(p.Add(a, v(u(l0))+v(k[57])))
	if -1 < dg {
		goto ah
	}
	dh = *I(p.Add(a, v(u(l0))+v(k[58])))
	Fn9058(m, dh)
	a = m.M
ah:
	bt = *I(p.Add(a, v(u(l0))+v(k[59])))
	if bt == 0 {
		goto ai
	}
	q = bt
aj:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 19, 1))))
	if -1 < di {
		goto ak
	}
	dj = *I(p.Add(a, v(u(q))+8))
	dk = *I(p.Add(a, v(u(q))+16))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
ak:
	Fn9058(m, q)
	a = m.M
	if bu != 0 {
		q = bu
		goto aj
	}
ai:
	bv = *I(p.Add(a, v(u(l0))+v(k[60])))
	bw = 0
	*I(p.Add(a, v(u(l0))+v(k[60]))) = bw
	if bv == bw {
		goto al
	}
	Fn9058(m, bv)
	a = m.M
al:
	bx = *I(p.Add(a, v(u(l0))+v(k[61])))
	if bx == 0 {
		goto am
	}
	z = bx
an:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn24229(m, z+8)
	a = m.M
	Fn9058(m, z)
	a = m.M
	if by != 0 {
		z = by
		goto an
	}
am:
	bz = *I(p.Add(a, v(u(l0))+v(k[62])))
	bA = 0
	*I(p.Add(a, v(u(l0))+v(k[62]))) = bA
	if bz == bA {
		goto ao
	}
	Fn9058(m, bz)
	a = m.M
ao:
	bT = l0 + i(k[63])
	bB = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	*I(p.Add(a, u(bT))) = bB
	if g == bB {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10269072
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	if dl != 1 {
		goto aq
	}
	bC = 0
	*I(p.Add(a, v(u(g))+32)) = bC
	*B(p.Add(a, v(u(g))+36)) = b(bC)
	dm = *I(p.Add(a, v(u(g))+20))
	Fn9058(m, dm)
	a = m.M
aq:
	Fn9018(m, g, 76)
	a = m.M
ap:
	ae = *I(p.Add(a, v(u(l0))+v(k[64])))
	bD = 0
	*I(p.Add(a, v(u(l0))+v(k[64]))) = bD
	if ae == bD {
		goto ar
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	m.T0[do].(func(*base.Module, i))(m, ae)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
ar:
	dq = Fn15630(m, l0+3384)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = Fn24101(m, l0+3304)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+3092))
	if A == 0 {
		goto as
	}
	*I(p.Add(a, v(u(l0))+3096)) = A
	du = *I(p.Add(a, v(u(l0))+3100))
	Fn9018(m, A, du-A)
	a = m.M
as:
	dv = *I(p.Add(a, v(u(l0))+1276))
	Fn24113(m, l0+1264, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+1264))
	bF = 0
	*I(p.Add(a, v(u(l0))+1264)) = bF
	if bE == bF {
		goto at
	}
	Fn9058(m, bE)
	a = m.M
at:
	af = *I(p.Add(a, v(u(l0))+1176))
	bG = 0
	*I(p.Add(a, v(u(l0))+1176)) = bG
	if af == bG {
		goto au
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, af)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
au:
	dA = i(*B(p.Add(a, v(u(l0))+1172)))
	if dA != 1 {
		goto av
	}
	bH = 0
	*I(p.Add(a, v(u(l0))+1168)) = bH
	*B(p.Add(a, v(u(l0))+1172)) = b(bH)
	dB = *I(p.Add(a, v(u(l0))+1156))
	Fn9058(m, dB)
	a = m.M
	*J(p.Add(a, v(u(l0))+1156)) = 0
av:
	dC = i(*B(p.Add(a, v(u(l0))+1056)))
	if dC != 1 {
		goto aw
	}
	bI = 0
	*I(p.Add(a, v(u(l0))+1052)) = bI
	*B(p.Add(a, v(u(l0))+1056)) = b(bI)
	dD = *I(p.Add(a, v(u(l0))+1040))
	Fn9058(m, dD)
	a = m.M
	*J(p.Add(a, v(u(l0))+1040)) = 0
aw:
	Fn24103(m, l0+1028)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+1020))
	bJ = 0
	*I(p.Add(a, v(u(l0))+1020)) = bJ
	if ag == bJ {
		goto ax
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 4, 4)))
	m.T0[dG].(func(*base.Module, i))(m, ag)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
ax:
	bK = l0 + 896
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	*I(p.Add(a, u(bK))) = bL
	if bM == bL {
		goto ay
	}
	dI = Fn15014(m, bM)
	a = m.M
	Fn9018(m, dI, 20)
	a = m.M
ay:
	dJ = Fn14986(m, l0+776)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	h = l0 + 84
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bN == 0 {
		goto az
	}
	bO = 0
	*I(p.Add(a, u(h))) = bO
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = bO
	bP = 18399584
	*I(p.Add(a, v(u(h))+8)) = bP
	*I(p.Add(a, v(u(h))+4)) = bP
	dL = *I(p.Add(a, v(u(h))+16))
	*I(p.Add(a, v(u(h))+12)) = dL
	ah = bN
aA:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn9058(m, ah)
	a = m.M
	if bQ != 0 {
		ah = bQ
		goto aA
	}
az:
	dM = *I(p.Add(a, v(u(l0))+28))
	if -1 < dM {
		goto aB
	}
	dN = *I(p.Add(a, v(u(l0))+32))
	Fn9058(m, dN)
	a = m.M
aB:
	m.G0 = r + 16
	return l0
l:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*I(p.Add(a, v(u(d))+16)) = aS
	goto H
G:
	aS = 512
	goto f
}
func Fn25535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, f, n, g, c, o, q, r, s, t, w, d, x, y i
	var z, h, A, B, j, C, D, E, F, k, G, H, J, K i
	_, _, _ = y, C, E
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = f
	if f == e {
		goto b
	}
	Fn13779(m, b+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+24))
	if g == 0 {
		goto b
	}
	c = g
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	d = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	y = Fn25536(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	E = Fn13780(m, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+24))
	if k != 0 {
		c = k
		goto c
	}
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 32
		return J
	}
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	*I(p.Add(a, v(u(b))+12)) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	*I(p.Add(a, v(u(b))+16)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if h != 0 {
		goto f
	}
	j = b + 16
g:
	*I(p.Add(a, v(u(b))+20)) = j
	C = Fn25534(m, b+12, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	j = B
	goto g
}
func Fn25536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, r, g, k, d, ak, al, A, C, am, an, ao, e, D, ap i
	var aq, ar, s, E, as, F, at, l, n, au, av, G, aw, t, ax, ay i
	var az, aA, aB, aC, H, aD, aE, aF, aG, K, o, L, f, aH, aI, N i
	var aJ, aK, aL, q, aM, aN, aO, aP, O, P, w, aQ, aR, aS, aT, aU i
	var aV, Q, aW, aX, R, aY, aZ, S, h, a0, a1, T, U, x, a2, a3 i
	var a4, a5, a6, a7, V, a8, a9, W, ba, bb, X, bc, bd, Y, y, be i
	var bf, bg, bh, bi, bj, Z, bk, bl, aa, z, bm, bn, bo, bp, bq, br i
	var ab, bs, bt, bu, bv, bw, bx, c i
	var ac, ad, ae, af, ag, ah, ai j
	aj = m.G0
	b = aj - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = l0 + 32
	r = b + 68
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ac = 32
	ad = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.I64_extend_i32_u(k)<<(uint(ac)%64) | ad
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(r))) = base.I64_extend_i32_u(d)<<(uint(ac)%64) | ad
	if d == k {
		goto d
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	A = 2
	C = ak + al<<(uint(A)%32)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d)>>6)&67108860)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+d&255<<(uint(A)%32))), 0, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 109, 1))))
	if ao != 1 {
		s = d
		goto c
	}
	e = d + 1
h:
	if k == e {
		goto i
	}
	D = 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(e)>>6)&67108860)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+e&255<<2)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 109, 1))))
	if ar != D {
		goto j
	}
	e = e + D
	goto h
k:
	E = *I(p.Add(a, v(u(b))+72))
	as = *I(p.Add(a, v(u(b))+84))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	if E == F {
		goto l
	}
	at = *I(p.Add(a, v(u(b))+68))
	l = E
	n = at
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	G = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au+av<<(uint(G)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aw+l&255<<(uint(G)%32))), 0, 4)))
	if t == 0 {
		K = l
		o = n
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ae = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = ae
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 300, 4)))
	*J(p.Add(a, v(u(b))+32)) = ae
	if az != 0 {
		goto o
	}
	H = 6
p:
	aD = m.T0[aC].(func(*base.Module, i, i, i, i) i)(m, t, b+32, H, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	aF = *I(p.Add(a, v(u(b))+68))
	aG = *I(p.Add(a, v(u(b))+72))
	K = aG
	o = aF
n:
	L = *I(p.Add(a, v(u(b))+80))
	f = K + 1
q:
	if L == f {
		q = L
		goto r
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	N = 2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH+aI<<(uint(N)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+f&255<<(uint(N)%32))), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 109, 1))))
	if aL != 0 {
		f = f + 1
		goto q
	}
	q = f + 0
r:
	*I(p.Add(a, v(u(b))+72)) = q
	if q != F {
		l = q
		n = o
		goto m
	}
l:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if aM == 0 {
		goto s
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	aO = Fn25537(m, aN, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto e
	}
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if O != 0 {
		goto t
	}
	P = l0 + 568
u:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if w == 0 {
		goto f
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	af = 4294967632
	*J(p.Add(a, v(u(b))+68)) = af
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 300, 4)))
	*J(p.Add(a, v(u(b))+24)) = af
	if aS != 0 {
		goto v
	}
	Q = 6
w:
	aW = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, w, b+24, Q, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
e:
	c = 1
b:
	m.G0 = b + 96
	return c
d:
	goto k
c:
	*I(p.Add(a, v(u(r))+4)) = s
	goto d
j:
	s = e + 0
	goto c
i:
	s = k
	goto c
f:
	R = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(b))+56)) = R
	aY = *I(p.Add(a, v(u(l0))+160))
	*I(p.Add(a, v(u(b))+60)) = aY
	aZ = *I(p.Add(a, v(u(l0))+164))
	if R != 0 {
		goto x
	}
	S = b + 60
y:
	*I(p.Add(a, v(u(b))+64)) = S
	h = 1
	a0 = Fn25534(m, b+56, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		c = h
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+300))
	if T != 0 {
		goto z
	}
	U = l0 + 572
A:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if x == 0 {
		goto B
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = 4294967632
	*J(p.Add(a, v(u(b))+68)) = ag
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 300, 4)))
	*J(p.Add(a, v(u(b))+16)) = ag
	if a4 != 0 {
		goto C
	}
	V = 6
D:
	a8 = m.T0[a7].(func(*base.Module, i, i, i, i) i)(m, x, b+16, V, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		c = h
		goto b
	}
B:
	W = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, v(u(b))+44)) = W
	ba = *I(p.Add(a, v(u(l0))+144))
	*I(p.Add(a, v(u(b))+48)) = ba
	bb = *I(p.Add(a, v(u(l0))+148))
	if W != 0 {
		goto E
	}
	X = b + 48
F:
	*I(p.Add(a, v(u(b))+52)) = X
	bc = Fn25534(m, b+44, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		c = h
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	if Y == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if y == 0 {
		z = Y
		goto G
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ah = 4294967632
	*J(p.Add(a, v(u(b))+68)) = ah
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = ah
	if bg != 0 {
		goto H
	}
	Z = 6
I:
	bk = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, y, b+8, Z, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		c = h
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+352))
	if aa == 0 {
		goto g
	}
	z = aa
G:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bo = m.T0[bn].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = 4294967632
	*J(p.Add(a, v(u(b))+68)) = ai
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 300, 4)))
	*J(p.Add(a, u(b))) = ai
	if bo != 0 {
		goto J
	}
	ab = 6
K:
	bs = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, z, b, ab, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		c = h
		goto b
	}
g:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 16, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		c = bw
		goto b
	}
a:
	return 0
o:
	H = 5
	goto p
t:
	P = O + 532
	goto u
v:
	Q = 5
	goto w
x:
	S = aZ
	goto y
z:
	U = T + 540
	goto A
C:
	V = 5
	goto D
E:
	X = bb
	goto F
H:
	Z = 5
	goto I
J:
	ab = 5
	goto K
}
func Fn25537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, h, j, g, k, l, c, n, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
		d = 0
		goto a
	}
	b = e
b:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b&255<<(uint(g)%32))), 0, 4)))
	c = Fn25538(m, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c != 0 {
		d = c
		goto a
	}
	if f+-1 != b {
		b = b + 1
		goto b
	}
	d = c
a:
	return d
c:
	return 0
}
func Fn25538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, n, f, o, q, r, c, s, t, w, x, y, z i
	var g, A, B, d i
	var h j
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	if e == 0 {
		goto b
	}
	l = Fn25537(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	f = *I(p.Add(a, v(u(l0))+144))
	if f == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+172))
	if o != 0 {
		goto d
	}
	q = Fn25535(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = *I(p.Add(a, v(u(l0))+56))
	if c != 0 {
		goto e
	}
	d = 0
	goto c
a:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	*J(p.Add(a, u(b))) = h
	if w != 0 {
		goto f
	}
	g = 6
g:
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, b, g, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
f:
	g = 5
	goto g
}
func Fn27107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, c, L, ai, aj, ak, al, am, A, an, ao, ap, aq, N, r, ar i
	var as, f, s, O, at, au, av, aw, ax, ay, az, P, aA, g, Q, R i
	var T, aB, h, C, t, aC, aD, l, aE, aF, n, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV, aW, W, aX, aY i
	var w, aZ, a0, a1, D, a2, a3, a4, E, a5, a6, F, a7, a8, a9, ba i
	var X, bb, Y, bc, bd, be, Z, bf, bg, bh, bi, aa, bj, bk, ab, bl i
	var bm, bn, x, y, bo, bp, bq, br, bs, bt, bu, bv, z, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, G, bG, bH, ac, bI, bJ, o, bK, bL i
	var bM, bN, H, bO, ad, bP, bQ, bR, bS, ae, af, bT, bU, bV, bW, d i
	var bX, K, bY, q, bZ, b0, e i
	var b1, b2, b3, b4, b5, b6, b7, ag j
	_, _, _, _ = bK, bM, bV, bZ
	ah = m.G0
	c = ah - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 10282188
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4)))
	if ai == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+20)) = 780495
	*I(p.Add(a, v(u(c))+16)) = 911582
	Fn52178(m, 1845, 0, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = 1
c:
	m.G0 = c + 112
	return e
n:
	ak = *I(p.Add(a, v(u(L))+164))
	if ak == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+4)) = 780477
	*I(p.Add(a, u(c))) = 779356
	Fn52178(m, 1845, 0, c)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		e = 1
		goto c
	}
b:
	return 0
o:
	am = 0
	b1 = *J(p.Add(a, base.MemoryEA(m, 0, 14770312, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4316, 8))) = b1
	A = *I(p.Add(a, v(u(l1))+v(k[65])))
	if A == am {
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 108, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(ap))
p:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 628, 4))) = 10
	r = 1
	*I(p.Add(a, v(u(l2))+544)) = r
	*J(p.Add(a, v(u(l2))+436)) = 11
	ar = Fn23974(m, l1, l2, N, c+108)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		e = r
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, v(u(l2))+100))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1800, 4)))
	if O == 0 {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	if at == 0 {
		g = s
		goto f
	}
	au = i(*B(p.Add(a, v(u(f))+138)))
	if au&8 != 0 {
		g = s
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1056, 4))) = f + 148
	av = Fn22118(m, O, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		e = r
		goto c
	}
	ax = *I(p.Add(a, v(u(l2))+100))
	g = ax
f:
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 320, 4)))
	if T == Q {
		h = Q
		goto r
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	h = aB
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 332, 4)))
	t = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, v(u(c))+60)) = t
	base.MemoryFill(m, c+64, i(0), i(40))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, v(u(c))+104)) = aC
	*I(p.Add(a, v(u(t))+184)) = c + 60
	*I(p.Add(a, v(u(c))+56)) = 0
	if C != 0 {
		goto s
	}
	aD = *I(p.Add(a, v(u(l2))+12))
	l = Fn11138(m, c+44, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l2))+16))
	n = Fn11138(m, c+32, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto j
	}
	aH = Fn46958(m, t, l, n, c+56)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto t
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aR {
		goto u
	}
	aS = *I(p.Add(a, u(n)))
	Fn9058(m, aS)
	a = m.M
u:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aT {
		goto v
	}
	aU = *I(p.Add(a, u(l)))
	Fn9058(m, aU)
	a = m.M
v:
	V = 1
	if aH != 0 {
		q = V
		goto d
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	switch aV + -1 {
	case 0, 2:
		goto w
	default:
		w = 0
	}
k:
	aZ = *I(p.Add(a, v(u(l0))+16))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 136, 8)))
	a0 = *I(p.Add(a, v(u(c))+56))
	a1 = *I(p.Add(a, v(u(l2))+100))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	Fn14698(m, D)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 600, 4)))
	E = m.T0[a4].(func(*base.Module, i, i, i) i)(m, D, base.I32_wrap_i64(j(v(b5&134217728)>>27)), a0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	b6 = *J(p.Add(a, base.MemoryEA(m, 0, 14770328, 8)))
	*J(p.Add(a, v(u(l1))+v(k[66]))) = b6
	F = *I(p.Add(a, v(u(l1))+v(k[65])))
	if F == a6 {
		goto x
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 108, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, F)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(a9))
x:
	X = 0
	*I(p.Add(a, v(u(l1))+v(k[67]))) = X
	if E == X {
		goto y
	}
	bb = *I(p.Add(a, v(u(l2))+100))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 48, 4)))
	m.T0[bd].(func(*base.Module, i, i, i))(m, Y, E, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = E
e:
	bK = Fn28317(m, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn28315(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	H = o
z:
	if C != 0 {
		goto g
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 193, 1))))
	if bO&16 == 0 {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 308, 4)))
	if ad == 0 {
		goto g
	}
	m.T0[ad].(func(*base.Module, i))(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	bQ = *I(p.Add(a, v(u(l1))+64))
	if bQ == 0 {
		af = H
		goto A
	}
	bR = Fn23836(m, l1+6388, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto B
	}
	ae = H
C:
	af = ae
A:
	if w == 0 {
		goto D
	}
	Fn15036(m, w, 9)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
D:
	if af == 0 {
		goto E
	}
	q = 1
d:
	bZ = Fn46843(m, c+60)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	e = q
	goto c
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	if ay != 0 {
		goto F
	}
	az = i(*B(p.Add(a, v(u(f))+138)))
	if az&8 == 0 {
		g = s
		goto f
	}
F:
	P = 0
	Fn52178(m, 1505, P, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	e = r
	goto c
a:
	bU = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn46843(m, c+60)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto b
s:
	aP = *I(p.Add(a, u(g)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 544, 4)))
	*I(p.Add(a, v(u(c))+56)) = aQ
	w = 0
	goto k
j:
	aM = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto G
	}
	aO = *I(p.Add(a, u(l)))
	Fn9058(m, aO)
	a = m.M
G:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
t:
	aJ = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aK {
		goto H
	}
	aL = *I(p.Add(a, u(n)))
	Fn9058(m, aL)
	a = m.M
H:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto j
w:
	aW = *I(p.Add(a, v(u(l2))+100))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 1808, 4)))
	b4 = j(*U(p.Add(a, v(u(l1))+1500)))
	aX = Fn15027(m, l1+776, W, 10, b4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		q = V
		goto d
	}
	w = W
	goto k
y:
	Z = *I(p.Add(a, v(u(l0))+16))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 139, 1))))
	if bf&16 == 0 {
		z = 1
		goto h
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 156, 4)))
	if bg == 0 {
		goto I
	}
	bh = *I(p.Add(a, v(u(l2))+100))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 1800, 4)))
	aa = *I(p.Add(a, v(u(c))+56))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 348, 4)))
	ab = m.T0[bk].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	bn = *I(p.Add(a, u(ab)))
	x = 0
	y = bn
J:
	if y == bm {
		z = 1
		goto h
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 132, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo+i(u(x)>>3))), 0, 1))))
	if i(u(bp)>>(uint(x&7)%32))&1 == 0 {
		goto K
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	br = Fn46705(m, l1, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto i
	}
K:
	x = x + 1
	y = y + 4
	goto J
i:
	o = 1
	goto e
h:
	if z == 0 {
		goto l
	}
	if C != 0 {
		goto l
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 193, 1))))
	if bw&16 == 0 {
		goto m
	}
	bx = *I(p.Add(a, v(u(l1))+1028))
	by = *I(p.Add(a, v(u(c))+56))
	bz = Fn46964(m, bx, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto i
	}
m:
	bB = *I(p.Add(a, v(u(l1))+1032))
	bC = *I(p.Add(a, v(u(l1))+1036))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	bE = Fn26993(m, l1, 0, bB, bC, i(u(bD&4096)>>12))
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	G = 1
	if bE != 0 {
		o = G
		goto e
	}
	bG = Fn28316(m, l1, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		o = G
		goto e
	}
	ac = 0
	bI = Fn28313(m, l1, ac)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		H = ac
		goto z
	}
	o = G
	goto e
I:
	bt = *I(p.Add(a, v(u(c))+56))
	bu = Fn46704(m, l1, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	z = bu ^ 1
	goto h
l:
	if z == 0 {
		goto i
	}
	goto m
B:
	ae = 1
	goto C
E:
	*J(p.Add(a, v(u(l1))+v(k[68]))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if !(2 <= u(bX+-3)) {
		q = 0
		goto d
	}
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = ag
	K = 0
	*I(p.Add(a, v(u(d))+588)) = K
	*B(p.Add(a, v(u(d))+76)) = b(K)
	*I(p.Add(a, v(u(d))+72)) = 1
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = bY
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = ag
	q = K
	goto d
}
func Fn27486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, c, t, ak, al, bc, bd, am, z, be, bf, bg, an, ao, ap, aq i
	var O, P, A, Q, ar, R, as, at, bh, bi, bj, bk, bl, bm, au, bn i
	var bo, bp, S, w, C, f, bq, br, av, aw, bs, bt, bu, g, ax, bv i
	var bw, bx, T, ay, by, az, bz, U, V, bA, bB, aA, bC, d, bD, bE i
	var aB, bF, bG, bH, bI, bJ, bK, W, x, D, h, bL, bM, aC, aD, bN i
	var bO, bP, l, aE, bQ, bR, bS, X, aF, bT, aG, bU, Y, Z, bV, bW i
	var aH, bX, E, aI, bY, bZ, b0, b1, b2, b3, b4, b5, e, aJ, b6, aa i
	var F, b7, b8, b9, ca, ab, aK, aL, aM, cb, cc, cd, ce, aN, aO, cf i
	var cg, aP, ch, ci, aQ, ac, y, G, n, cj, ck, aR, aS, cl, cm, cn i
	var o, aT, co, cp, cq, ad, aU, cr, aV, cs, ae, af, ct, cu, aW, cv i
	var ag, aX, cw, cx, cy, cz, cA, cB, ah, aY, q, cC, cD, aZ, cE, cF i
	var cG, H, cH, cI, cJ, cK, ai, a0, r, cL, cM, a1, cN, cO, cP, K i
	var cQ, aj, a2, s, cR, cS, a3, cT, cU, cV, L, cW, cX, a4, cY, N i
	var a5, a6, a7, a8, a9, ba, cZ j
	bb = m.G0
	c = bb - 320
	m.G0 = c
	if l0 == 0 {
		goto p
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if ak == al {
		aq = 0
		goto q
	}
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	am = 0
	z = ak
r:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bc+bd<<2+i(u(z)>>6)&67108860)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+z&255<<2)), 0, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 109, 1))))
	an = 1
	ao = am + (bg ^ an)
	ap = z + an
	if al != ap {
		am = ao
		z = ap
		goto r
	}
	aq = ao
q:
	if t != aq {
		goto s
	}
	if t == 0 {
		goto b
	}
	O = t + -1
	P = 8
	A = 0
t:
	Q = A + 1
	if u(t) <= u(Q) {
		goto i
	}
	ar = O
	R = P
u:
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	at = *I(p.Add(a, v(u(l0))+4))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(at+A<<3)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(at+R)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 112, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 32, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i) i)(m, as, bh, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto v
	}
	au = ar + -1
	if au == 0 {
		goto i
	}
	ar = au
	R = R + 8
	goto u
c:
	m.G0 = c + 320
	return N
s:
	a4 = 0
	Fn52178(m, 1353, a4, a4)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	N = 1
	goto c
j:
	cW = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(c))+32)) = cW
	Fn52178(m, 1060, 0, c+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	N = 1
	goto c
b:
	N = 0
	goto c
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l1
	S = c + 72
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	a5 = 32
	a6 = base.I64_extend_i32_u(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = base.I64_extend_i32_u(C)<<(uint(a5)%64) | a6
	f = *I(p.Add(a, v(u(w))+4))
	*J(p.Add(a, u(S))) = base.I64_extend_i32_u(f)<<(uint(a5)%64) | a6
	if f == C {
		goto k
	}
	bq = *I(p.Add(a, u(w)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	av = 2
	aw = bq + br<<(uint(av)%32)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(u(f)>>6)&67108860)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+f&255<<(uint(av)%32))), 0, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 109, 1))))
	if bu != 1 {
		T = f
		goto e
	}
	g = f + 1
w:
	if C == g {
		goto x
	}
	ax = 1
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(u(g)>>6)&67108860)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+g&255<<2)), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 109, 1))))
	if bx != ax {
		goto y
	}
	g = g + ax
	goto w
i:
	if Q != t {
		O = O + -1
		P = P + 8
		A = Q
		goto t
	}
	goto b
v:
	bn = *I(p.Add(a, v(u(l0))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+A<<3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bo
	Fn52178(m, 1060, 0, c+48)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		N = 1
		goto c
	}
a:
	return 0
z:
	ay = *I(p.Add(a, v(u(c))+76))
	by = *I(p.Add(a, v(u(c))+88))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	if ay == az {
		goto b
	}
	bz = *I(p.Add(a, v(u(c))+72))
	U = ay
	V = bz
A:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	aA = 2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bA+bB<<(uint(aA)%32)+i(u(U)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(bC+U&255<<(uint(aA)%32))), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 280, 4)))
	aB = m.T0[bE].(func(*base.Module, i) i)(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 116, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, aB)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 1 {
		goto B
	}
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))) = b(bK)
B:
	*I(p.Add(a, v(u(c))+68)) = l1
	W = c + 52
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	a7 = 32
	a8 = base.I64_extend_i32_u(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = base.I64_extend_i32_u(D)<<(uint(a7)%64) | a8
	h = *I(p.Add(a, v(u(x))+4))
	*J(p.Add(a, u(W))) = base.I64_extend_i32_u(h)<<(uint(a7)%64) | a8
	if h == D {
		goto l
	}
	bL = *I(p.Add(a, u(x)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aC = 2
	aD = bL + bM<<(uint(aC)%32)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aD+i(u(h)>>6)&67108860)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+h&255<<(uint(aC)%32))), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 109, 1))))
	if bP != 1 {
		X = h
		goto f
	}
	l = h + 1
C:
	if D == l {
		goto D
	}
	aE = 1
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aD+i(u(l)>>6)&67108860)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+l&255<<2)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 109, 1))))
	if bS != aE {
		goto E
	}
	l = l + aE
	goto C
k:
	goto z
e:
	*I(p.Add(a, v(u(S))+4)) = T
	goto k
y:
	T = g + 0
	goto e
x:
	T = C
	goto e
F:
	aF = *I(p.Add(a, v(u(c))+56))
	bT = *I(p.Add(a, v(u(c))+68))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 4)))
	if aF == aG {
		goto g
	}
	bU = *I(p.Add(a, v(u(c))+52))
	Y = aF
	Z = bU
G:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	aH = 2
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bV+bW<<(uint(aH)%32)+i(u(Y)>>6)&67108860)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bX+Y&255<<(uint(aH)%32))), 0, 4)))
	if d == E {
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 112, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 32, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i) i)(m, aI, bY, bZ)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto m
	}
	if l2 == 0 {
		goto j
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))))
	if b4 != 0 {
		e = d
		goto H
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 64, 1))))
	if b5 != 1 {
		goto j
	}
	e = E
H:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if aJ != 0 {
		aa = aJ
		goto I
	}
	b6 = *I(p.Add(a, v(u(e))+56))
	aa = b6
I:
	F = 0
J:
	if F == 0 {
		goto K
	}
	*I(p.Add(a, v(u(c))+20)) = aa
	*I(p.Add(a, v(u(c))+16)) = F
	b7 = Fn9423(m, c+112, 192, 173040, c+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ab = b7
L:
	aK = *I(p.Add(a, k[11]))
	aL = c + 112
	aM = aL + ab
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 12, 4)))
	cd = m.T0[cc].(func(*base.Module, i, i, i) i)(m, aK, aL, aM)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if u(cd) < 65 {
		aQ = ab
		goto M
	}
	aN = c + 112
	aO = *I(p.Add(a, k[11]))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 108, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	aP = m.T0[cg].(func(*base.Module, i, i, i, i) i)(m, aO, aN, aM, 64)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aN+aP)), 0, 1))) = b(ci)
	aQ = aP
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = l1
	ac = c + 92
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	a9 = 32
	ba = base.I64_extend_i32_u(y)
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8))) = base.I64_extend_i32_u(G)<<(uint(a9)%64) | ba
	n = *I(p.Add(a, v(u(y))+4))
	*J(p.Add(a, u(ac))) = base.I64_extend_i32_u(n)<<(uint(a9)%64) | ba
	if n == G {
		goto n
	}
	cj = *I(p.Add(a, u(y)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	aR = 2
	aS = cj + ck<<(uint(aR)%32)
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(n)>>6)&67108860)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+n&255<<(uint(aR)%32))), 0, 4)))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 109, 1))))
	if cn != 1 {
		ad = n
		goto h
	}
	o = n + 1
N:
	if G == o {
		goto O
	}
	aT = 1
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(o)>>6)&67108860)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+o&255<<2)), 0, 4)))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 109, 1))))
	if cq != aT {
		goto P
	}
	o = o + aT
	goto N
l:
	goto F
f:
	*I(p.Add(a, v(u(W))+4)) = X
	goto l
E:
	X = l + 0
	goto f
D:
	X = D
	goto f
g:
	cQ = *I(p.Add(a, v(u(c))+76))
	aj = *I(p.Add(a, v(u(c))+72))
	a2 = *I(p.Add(a, v(u(c))+84))
	s = cQ + 1
Q:
	if a2 == s {
		L = a2
		goto R
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	a3 = 2
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cR+cS<<(uint(a3)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT+s&255<<(uint(a3)%32))), 0, 4)))
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 109, 1))))
	if cV != 0 {
		s = s + 1
		goto Q
	}
	L = s + 0
R:
	*I(p.Add(a, v(u(c))+76)) = L
	if L != az {
		U = L
		V = aj
		goto A
	}
	goto b
m:
	cK = *I(p.Add(a, v(u(c))+56))
	ai = *I(p.Add(a, v(u(c))+52))
	a0 = *I(p.Add(a, v(u(c))+64))
	r = cK + 1
S:
	if a0 == r {
		K = a0
		goto T
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	a1 = 2
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cL+cM<<(uint(a1)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN+r&255<<(uint(a1)%32))), 0, 4)))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 109, 1))))
	if cP != 0 {
		r = r + 1
		goto S
	}
	K = r + 0
T:
	*I(p.Add(a, v(u(c))+56)) = K
	if K != aG {
		Y = K
		Z = ai
		goto G
	}
	goto g
U:
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+76)), 0, 1))) = b(cH)
	cZ = *J(p.Add(a, v(u(e))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+68)), 0, 8))) = cZ
	cI = *I(p.Add(a, k[11]))
	Fn13055(m, e+56, c+112, aQ, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto m
K:
	*I(p.Add(a, u(c))) = aa
	b9 = Fn9423(m, c+112, 192, 173028, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ab = b9
	goto L
V:
	aU = *I(p.Add(a, v(u(c))+96))
	cr = *I(p.Add(a, v(u(c))+108))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 4)))
	if aU == aV {
		goto d
	}
	cs = *I(p.Add(a, v(u(c))+92))
	ae = aU
	af = cs
W:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	aW = 2
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ct+cu<<(uint(aW)%32)+i(u(ae)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(cv+ae&255<<(uint(aW)%32))), 0, 4)))
	if ag == e {
		goto o
	}
	aX = *I(p.Add(a, k[11]))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 56, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 112, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 32, 4)))
	cz = m.T0[cy].(func(*base.Module, i, i, i) i)(m, aX, cw, c+112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto o
	}
	F = F + 1
	goto J
n:
	goto V
h:
	*I(p.Add(a, v(u(ac))+4)) = ad
	goto n
P:
	ad = o + 0
	goto h
O:
	ad = G
	goto h
d:
	goto U
o:
	if ag == d {
		goto d
	}
	cB = *I(p.Add(a, v(u(c))+96))
	ah = *I(p.Add(a, v(u(c))+92))
	aY = *I(p.Add(a, v(u(c))+104))
	q = cB + 1
X:
	if aY == q {
		H = aY
		goto Y
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	aZ = 2
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cC+cD<<(uint(aZ)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+q&255<<(uint(aZ)%32))), 0, 4)))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 109, 1))))
	if cG != 0 {
		q = q + 1
		goto X
	}
	H = q + 0
Y:
	*I(p.Add(a, v(u(c))+96)) = H
	if H != aV {
		ae = H
		af = ah
		goto W
	}
	goto d
	goto d
}
func Fn42058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cd, b, ce, cf, cg, ch, ci, cj, ck, cl, cm, Q, aY, cn, co, R i
	var aZ, cp, cq, S, a0, cr, cs, T, a1, ct, a2, br, bs, ak, U, al i
	var cu, V, a3, cv, cw, W, a4, cx, am, cy, cz, cA, cB, cC, an, bt i
	var a5, bu, bv, ao, X, ap, aq, cD, cE, cF, cG, cH, ar, a6, as, cI i
	var cJ, cK, cL, cM, a7, cN, Y, a8, cO, at, cP, cQ, cR, cS, cT, au i
	var cU, cV, cW, cX, cY, av, cZ, Z, a9, c0, c1, aa, ba, c2, c3, ab i
	var bb, c4, c5 i
	var c6, bw, g, c7, aw, ax, c8, c9, da, db, F, dc, ay, az, dd, de d
	var df, dg, G, n, dh, aA, aB, di, dj, dk, dl, H, bx, dm, dn, aC d
	var aD, do, dp, dq, dr, c, by, ac, ds, dt, du, ad, dv, bc, o, aE d
	var bd, q, dw, aF, aG, dx, dy, dz, dA, K, dB, aH, aI, dC, dD, dE d
	var dF, e, r, bz, bA, bB, A, bC, s, bD, bE, bF, h, be, aJ, bG d
	var bH, ae, bf, bI, bJ, af, dG, dH, dI, ag, dJ, bg, t, bh, w, bK d
	var bL, C, bM, x, bN, bO, bP, k, bi, aK, bQ, bR, ah, bj, bk, aL d
	var bl, bS, bT, bm, P, dK, dL, dM, dN, aM, bU, bV, dO, y, bW, bX d
	var bY, E, bZ, z, b0, b1, b2, l, bn, aN, b3, b4, ai, bo, b5, f d
	var b6, aj, dP, aO, aP, dQ, dR, dS, dT, L, aQ, dU, aR, aS, dV, dW d
	var dX, dY, N, b7, dZ, aT, aU, d0, d1, d2, d3, O, d4, b8, b9, ca d
	var d5 d
	var cb, bp, d6, aV, cc, bq, d7, aW, d8, d9, ea, aX j
	_, _, _, _, _, _, _, _, _, _ = cB, cC, cG, cH, cL, cM, cS, cT, cX, cY
	cd = m.G0
	b = cd - 32
	m.G0 = b
	ce = base.AtomicLoad32_8u(m, i(0), i(18372624))
	if ce&1 != 0 {
		goto s
	}
	cf = Fn8947(m, 18372624)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372616, 8))) = 4609753056924675352
	Fn8949(m, 18372624)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
s:
	ci = base.AtomicLoad32_8u(m, i(0), i(18372640))
	if ci&1 != 0 {
		goto t
	}
	cj = Fn8947(m, 18372640)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372632, 8))) = 4614256656552045848
	Fn8949(m, 18372640)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
t:
	c6 = *D(p.Add(a, base.MemoryEA(m, 0, 18372616, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cm = m.G0
	Q = cm - 16
	m.G0 = Q
	aY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aY) {
		goto E
	}
	if u(aY) < 1045430272 {
		F = g
		goto d
	}
	c7 = Fn11985(m, g, d(0), 0)
	a = m.M
	F = c7
d:
	m.G0 = Q + 16
	co = m.G0
	R = co - 16
	m.G0 = R
	aZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aZ) {
		goto F
	}
	if u(aZ) < 1044816030 {
		G = d(1)
		goto e
	}
	dc = Fn11982(m, g, d(0))
	a = m.M
	G = dc
e:
	m.G0 = R + 16
	n = base.F64_sub(d(-0.3489497672625068), bw)
	cq = m.G0
	S = cq - 16
	m.G0 = S
	a0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(a0) {
		goto G
	}
	if u(a0) < 1044816030 {
		H = d(1)
		goto f
	}
	dh = Fn11982(m, n, d(0))
	a = m.M
	H = dh
f:
	m.G0 = S + 16
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(g), c6)), d(1e-10)) == 0 {
		goto H
	}
	bx = d(0)
	if base.F64_lt(g, bx) == 0 {
		bh = bx
		goto u
	}
	dm = *D(p.Add(a, base.MemoryEA(m, 0, 18372632, 8)))
	aE = dm
	bd = math.Float64frombits(v(0x7ff0000000000000))
I:
	if base.F64_gt(aE, d(1.8226184385618593)) == 0 {
		bh = aE
		goto u
	}
	q = base.F64_add(bw, d(1.9198621771937625))
	cu = m.G0
	V = cu - 16
	m.G0 = V
	a3 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(a3) {
		goto J
	}
	if u(a3) < 1044816030 {
		K = d(1)
		goto g
	}
	dw = Fn11982(m, q, d(0))
	a = m.M
	K = dw
g:
	m.G0 = V + 16
	cw = m.G0
	W = cw - 16
	m.G0 = W
	a4 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(a4) {
		goto K
	}
	if u(a4) < 1045430272 {
		e = q
		goto h
	}
	dB = Fn11985(m, q, d(0), 0)
	a = m.M
	e = dB
h:
	m.G0 = W + 16
	r = base.F64_add(base.F64_mul(F, d(-0.3420201433256687)), base.F64_mul(K, base.F64_mul(G, d(0.9396926207859084))))
	bz = base.F64_abs(r)
	if base.F64_gt(bz, d(1)) == 0 {
		goto L
	}
	if base.F64_gt(bz, d(1.000000001)) == 0 {
		goto M
	}
	am = Fn41819(m, b+16, -20)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 446676598903
	*I(p.Add(a, v(u(b))+4)) = 583640
	*I(p.Add(a, u(b))) = 246766
	Fn41820(m, am, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto N
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	if !(u(aY) < 2146435072) {
		F = base.F64_sub(g, g)
		goto d
	}
	cn = Fn11984(m, g, Q)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	ax = *D(p.Add(a, u(Q)))
	switch cn & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	c8 = Fn11985(m, ax, aw, 1)
	a = m.M
	F = c8
	goto d
Q:
	db = Fn11982(m, ax, aw)
	a = m.M
	F = base.F64_neg(db)
	goto d
P:
	da = Fn11985(m, ax, aw, 1)
	a = m.M
	F = base.F64_neg(da)
	goto d
O:
	c9 = Fn11982(m, ax, aw)
	a = m.M
	F = c9
	goto d
F:
	if !(u(aZ) < 2146435072) {
		G = base.F64_sub(g, g)
		goto e
	}
	cp = Fn11984(m, g, R)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	az = *D(p.Add(a, u(R)))
	switch cp & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	dd = Fn11982(m, az, ay)
	a = m.M
	G = dd
	goto e
T:
	dg = Fn11985(m, az, ay, 1)
	a = m.M
	G = dg
	goto e
S:
	df = Fn11982(m, az, ay)
	a = m.M
	G = base.F64_neg(df)
	goto e
R:
	de = Fn11985(m, az, ay, 1)
	a = m.M
	G = base.F64_neg(de)
	goto e
G:
	if !(u(a0) < 2146435072) {
		H = base.F64_sub(n, n)
		goto f
	}
	cr = Fn11984(m, n, S)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	aB = *D(p.Add(a, u(S)))
	switch cr & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	di = Fn11982(m, aB, aA)
	a = m.M
	H = di
	goto f
W:
	dl = Fn11985(m, aB, aA, 1)
	a = m.M
	H = dl
	goto f
V:
	dk = Fn11982(m, aB, aA)
	a = m.M
	H = base.F64_neg(dk)
	goto f
U:
	dj = Fn11985(m, aB, aA, 1)
	a = m.M
	H = base.F64_neg(dj)
	goto f
v:
	P = base.F64_mul(bm, d(0.5))
	cN = m.G0
	Y = cN - 16
	m.G0 = Y
	a8 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(P))>>32)) & 2147483647
	if 1072243195 < u(a8) {
		goto X
	}
	if u(a8) < 1044381696 {
		aM = P
		goto q
	}
	dK = Fn11988(m, P, d(0), 0)
	a = m.M
	aM = dK
q:
	m.G0 = Y + 16
	bU = Fn9793(m, aM, d(0.6305584488127469))
	a = m.M
	bV = base.F64_mul(base.F64_sub(d(1.8151424220741028), bm), d(0.5))
	if base.F64_lt(bV, d(0)) == 0 {
		goto Y
	}
	at = Fn41819(m, b+16, -20)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860561
	*I(p.Add(a, v(u(b))+4)) = 583640
	*I(p.Add(a, u(b))) = 246766
	Fn41820(m, at, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto Z
	}
	goto m
w:
	as = Fn41819(m, b+16, -20)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860557
	*I(p.Add(a, v(u(b))+4)) = 583640
	*I(p.Add(a, u(b))) = 246766
	Fn41820(m, as, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto aa
	}
	goto m
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bl
	if base.F64_lt(aL, d(0)) == 0 {
		a7 = a6
		bS = bj
		bT = bk
		bm = aL
		goto v
	}
	goto w
u:
	w = base.F64_mul(base.F64_add(base.F64_mul(G, H), F), d(0.7071067811865476))
	bK = base.F64_abs(w)
	if base.F64_gt(bK, d(1)) == 0 {
		goto ab
	}
	if base.F64_gt(bK, d(1.000000001)) == 0 {
		goto ac
	}
	aq = Fn41819(m, b+16, -20)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 446676598916
	*I(p.Add(a, v(u(b))+4)) = 583640
	*I(p.Add(a, u(b))) = 246766
	Fn41820(m, aq, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto ad
	}
	goto m
H:
	cs = m.G0
	T = cs - 16
	m.G0 = T
	a1 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(a1) {
		goto ae
	}
	if u(a1) < 1045430272 {
		c = n
		goto i
	}
	dn = Fn11985(m, n, d(0), 0)
	a = m.M
	c = dn
i:
	m.G0 = T + 16
	by = base.F64_div(F, G)
	ac = base.F64_mul(base.F64_sub(by, H), d(0.7071067811865476))
	if base.F64_eq(ac, ac)&base.F64_eq(c, c) != 0 {
		goto af
	}
	o = base.F64_add(c, ac)
b:
	aE = o
	bd = by
	goto I
ae:
	if !(u(a1) < 2146435072) {
		c = base.F64_sub(n, n)
		goto i
	}
	ct = Fn11984(m, n, T)
	a = m.M
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	aD = *D(p.Add(a, u(T)))
	switch ct & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	do = Fn11985(m, aD, aC, 1)
	a = m.M
	c = do
	goto i
ai:
	dr = Fn11982(m, aD, aC)
	a = m.M
	c = base.F64_neg(dr)
	goto i
ah:
	dq = Fn11985(m, aD, aC, 1)
	a = m.M
	c = base.F64_neg(dq)
	goto i
ag:
	dp = Fn11982(m, aD, aC)
	a = m.M
	c = dp
	goto i
af:
	cb = base.I64_reinterpret_f64(ac)
	a2 = base.I32_wrap_i64(j(v(cb) >> 32))
	br = base.I32_wrap_i64(cb)
	if a2+-1072693248|br == 0 {
		ds = Fn11980(m, c)
		a = m.M
		o = ds
		goto b
	}
	bs = i(u(a2)>>30) & 2
	bp = base.I64_reinterpret_f64(c)
	ak = bs | base.I32_wrap_i64(j(v(bp)>>63))
	U = base.I32_wrap_i64(j(v(bp)>>32)) & 2147483647
	if U|base.I32_wrap_i64(bp) != 0 {
		goto aj
	}
	switch ak {
	default:
		bc = c
	case 2:
		goto ak
	case 3:
		goto al
	}
x:
	o = bc
	goto b
aj:
	al = a2 & 2147483647
	if al|br != 0 {
		goto am
	}
	o = base.F64_copysign(d(1.5707963267948966), c)
	goto b
al:
	o = d(-3.141592653589793)
	goto b
ak:
	o = d(3.141592653589793)
	goto b
am:
	if al != 2146435072 {
		goto an
	}
	if U == 2146435072 {
		dt = *D(p.Add(a, base.MemoryEA(m, v(u(ak<<3)), 9826144, 8)))
		o = dt
		goto b
	}
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(ak<<3)), 9826176, 8)))
	bc = dv
	goto x
an:
	if U == 2146435072 {
		goto ao
	}
	if u(U) <= u(al+67108864) {
		goto ap
	}
ao:
	o = base.F64_copysign(d(1.5707963267948966), c)
	goto b
ap:
	if bs == 0 {
		goto aq
	}
	if u(U+67108864) < u(al) {
		ad = d(0)
		goto ar
	}
aq:
	du = Fn11980(m, base.F64_abs(base.F64_div(c, ac)))
	a = m.M
	ad = du
ar:
	switch ak {
	default:
		bc = ad
		goto x
	case 1:
		goto as
	case 2:
		goto at
	case 3:
	}
	o = base.F64_add(base.F64_add(ad, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
at:
	o = base.F64_sub(d(3.141592653589793), base.F64_add(ad, d(-1.2246467991473532e-16)))
	goto b
as:
	o = base.F64_neg(ad)
	goto b
J:
	if !(u(a3) < 2146435072) {
		K = base.F64_sub(q, q)
		goto g
	}
	cv = Fn11984(m, q, V)
	a = m.M
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aG = *D(p.Add(a, u(V)))
	switch cv & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	dx = Fn11982(m, aG, aF)
	a = m.M
	K = dx
	goto g
aw:
	dA = Fn11985(m, aG, aF, 1)
	a = m.M
	K = dA
	goto g
av:
	dz = Fn11982(m, aG, aF)
	a = m.M
	K = base.F64_neg(dz)
	goto g
au:
	dy = Fn11985(m, aG, aF, 1)
	a = m.M
	K = base.F64_neg(dy)
	goto g
K:
	if !(u(a4) < 2146435072) {
		e = base.F64_sub(q, q)
		goto h
	}
	cx = Fn11984(m, q, W)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aI = *D(p.Add(a, u(W)))
	switch cx & 3 {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	}
	dC = Fn11985(m, aI, aH, 1)
	a = m.M
	e = dC
	goto h
az:
	dF = Fn11982(m, aI, aH)
	a = m.M
	e = base.F64_neg(dF)
	goto h
ay:
	dE = Fn11985(m, aI, aH, 1)
	a = m.M
	e = base.F64_neg(dE)
	goto h
ax:
	dD = Fn11982(m, aI, aH)
	a = m.M
	e = dD
	goto h
y:
	bI = d(0.8165004367468637)
	bJ = d(1.2070912152156872)
	bt = 1
	if base.F64_eq(bd, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		a6 = bt
		bj = aE
		bk = bI
		aL = bf
		bl = bJ
		goto r
	}
	af = base.F64_add(base.F64_mul(bd, d(0.9396926207859084)), base.F64_mul(K, d(0.3420201433256687)))
	if base.F64_eq(af, af)&base.F64_eq(e, e) != 0 {
		goto aA
	}
	t = base.F64_add(e, af)
c:
	a6 = bt
	bj = t
	bk = bI
	aL = bf
	bl = bJ
	goto r
L:
	aV = base.I64_reinterpret_f64(r)
	an = base.I32_wrap_i64(j(v(aV)>>32)) & 2147483647
	if u(an) < 1072693248 {
		goto aB
	}
	if an+-1072693248|base.I32_wrap_i64(aV) != 0 {
		goto aC
	}
	if -1 < aV {
		goto aD
	}
	bB = d(3.141592653589793)
aE:
	ae = bB
n:
	bf = ae
	goto y
M:
	if base.F64_lt(r, d(0)) != 0 {
		goto aF
	}
	bA = d(1)
aG:
	bf = bA
	goto y
N:
	cA = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 10891920
	cB = Fn8971(m, am+8)
	a = m.M
	cC = Fn8959(m, am)
	a = m.M
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto a
aF:
	bA = d(-1)
	goto aG
aB:
	if 1071644671 < u(an) {
		goto aH
	}
	if u(an) < 1012924417 {
		bH = d(1.5707963267948966)
		goto z
	}
	A = base.F64_mul(r, r)
	ae = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(r, base.F64_div(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), r), d(1.5707963267948966))
	goto n
aC:
	ae = base.F64_div(d(0), base.F64_sub(r, r))
	goto n
aD:
	bB = d(0)
	goto aE
z:
	ae = bH
	goto n
aH:
	if !(-1 < aV) {
		bC = d(1)
		s = base.F64_mul(base.F64_add(r, bC), d(0.5))
		bD = base.F64_sqrt(s)
		bE = base.F64_sub(d(1.5707963267948966), base.F64_add(bD, base.F64_add(base.F64_mul(bD, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bC))), d(-6.123233995736766e-17))))
		ae = base.F64_add(bE, bE)
		goto n
	}
	bF = d(1)
	h = base.F64_mul(base.F64_sub(bF, r), d(0.5))
	be = base.F64_sqrt(h)
	aJ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(be) & -4294967296)
	bG = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bF)), be), base.F64_div(base.F64_sub(h, base.F64_mul(aJ, aJ)), base.F64_add(be, aJ))), aJ)
	bH = base.F64_add(bG, bG)
	goto z
aA:
	cc = base.I64_reinterpret_f64(af)
	a5 = base.I32_wrap_i64(j(v(cc) >> 32))
	bu = base.I32_wrap_i64(cc)
	if a5+-1072693248|bu == 0 {
		dG = Fn11980(m, e)
		a = m.M
		t = dG
		goto c
	}
	bv = i(u(a5)>>30) & 2
	bq = base.I64_reinterpret_f64(e)
	ao = bv | base.I32_wrap_i64(j(v(bq)>>63))
	X = base.I32_wrap_i64(j(v(bq)>>32)) & 2147483647
	if X|base.I32_wrap_i64(bq) != 0 {
		goto aI
	}
	switch ao {
	default:
		bg = e
	case 2:
		goto aJ
	case 3:
		goto aK
	}
A:
	t = bg
	goto c
aI:
	ap = a5 & 2147483647
	if ap|bu != 0 {
		goto aL
	}
	t = base.F64_copysign(d(1.5707963267948966), e)
	goto c
aK:
	t = d(-3.141592653589793)
	goto c
aJ:
	t = d(3.141592653589793)
	goto c
aL:
	if ap != 2146435072 {
		goto aM
	}
	if X == 2146435072 {
		dH = *D(p.Add(a, base.MemoryEA(m, v(u(ao<<3)), 9826144, 8)))
		t = dH
		goto c
	}
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(ao<<3)), 9826176, 8)))
	bg = dJ
	goto A
aM:
	if X == 2146435072 {
		goto aN
	}
	if u(X) <= u(ap+67108864) {
		goto aO
	}
aN:
	t = base.F64_copysign(d(1.5707963267948966), e)
	goto c
aO:
	if bv == 0 {
		goto aP
	}
	if u(X+67108864) < u(ap) {
		ag = d(0)
		goto aQ
	}
aP:
	dI = Fn11980(m, base.F64_abs(base.F64_div(e, af)))
	a = m.M
	ag = dI
aQ:
	switch ao {
	default:
		bg = ag
		goto A
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
	}
	t = base.F64_add(base.F64_add(ag, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
aS:
	t = base.F64_sub(d(3.141592653589793), base.F64_add(ag, d(-1.2246467991473532e-16)))
	goto c
aR:
	t = base.F64_neg(ag)
	goto c
ab:
	aW = base.I64_reinterpret_f64(w)
	ar = base.I32_wrap_i64(j(v(aW)>>32)) & 2147483647
	if u(ar) < 1072693248 {
		goto aT
	}
	if ar+-1072693248|base.I32_wrap_i64(aW) != 0 {
		goto aU
	}
	if -1 < aW {
		goto aV
	}
	bL = d(3.141592653589793)
aW:
	ah = bL
o:
	a6 = 0
	bj = bh
	bk = d(1.8226184385618593)
	aL = ah
	bl = d(-1.2070912152156872)
	goto r
ac:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = -4615256962135081328
	if base.F64_lt(w, d(0)) != 0 {
		goto w
	}
	a7 = 0
	bS = bh
	bT = d(1.8226184385618593)
	bm = d(1)
	goto v
ad:
	cF = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = 10891920
	cG = Fn8971(m, aq+8)
	a = m.M
	cH = Fn8959(m, aq)
	a = m.M
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(d7)
		m.ExcPending = 1
	}
	goto a
aT:
	if 1071644671 < u(ar) {
		goto aX
	}
	if u(ar) < 1012924417 {
		bR = d(1.5707963267948966)
		goto B
	}
	C = base.F64_mul(w, w)
	ah = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(w, base.F64_div(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), w), d(1.5707963267948966))
	goto o
aU:
	ah = base.F64_div(d(0), base.F64_sub(w, w))
	goto o
aV:
	bL = d(0)
	goto aW
B:
	ah = bR
	goto o
aX:
	if !(-1 < aW) {
		bM = d(1)
		x = base.F64_mul(base.F64_add(w, bM), d(0.5))
		bN = base.F64_sqrt(x)
		bO = base.F64_sub(d(1.5707963267948966), base.F64_add(bN, base.F64_add(base.F64_mul(bN, base.F64_div(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bM))), d(-6.123233995736766e-17))))
		ah = base.F64_add(bO, bO)
		goto o
	}
	bP = d(1)
	k = base.F64_mul(base.F64_sub(bP, w), d(0.5))
	bi = base.F64_sqrt(k)
	aK = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bi) & -4294967296)
	bQ = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bP)), bi), base.F64_div(base.F64_sub(k, base.F64_mul(aK, aK)), base.F64_add(bi, aK))), aK)
	bR = base.F64_add(bQ, bQ)
	goto B
aa:
	cK = i(m.ExcTag)
	d8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 10891920
	cL = Fn8971(m, as+8)
	a = m.M
	cM = Fn8959(m, as)
	a = m.M
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(d8)
		m.ExcPending = 1
	}
	goto a
X:
	if !(u(a8) < 2146435072) {
		aM = base.F64_sub(P, P)
		goto q
	}
	cO = Fn11984(m, P, Y)
	a = m.M
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	dN = Fn11988(m, dL, dM, cO&1)
	a = m.M
	aM = dN
	goto q
Y:
	dO = Fn9793(m, bV, d(0.6305584488127469))
	a = m.M
	y = base.F64_div(base.F64_add(bU, dO), d(1.27246578267089))
	bW = base.F64_abs(y)
	if base.F64_gt(bW, d(1)) == 0 {
		goto aY
	}
	if base.F64_gt(bW, d(1.000000001)) == 0 {
		goto aZ
	}
	au = Fn41819(m, b+16, -20)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729750
	*I(p.Add(a, v(u(b))+4)) = 583640
	*I(p.Add(a, u(b))) = 246766
	Fn41820(m, au, b)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a0
	}
	goto m
Z:
	cR = i(m.ExcTag)
	d9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 10891920
	cS = Fn8971(m, at+8)
	a = m.M
	cT = Fn8959(m, at)
	a = m.M
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(d9)
		m.ExcPending = 1
	}
	goto a
C:
	b5 = base.F64_mul(bU, d(1.8972474256746104))
	f = base.F64_mul(base.F64_sub(bT, bS), d(0.6305584488127469))
	if base.F64_lt(base.F64_abs(f), bo) == 0 {
		aQ = b5
		goto a1
	}
	if a7 != 0 {
		goto a2
	}
	b6 = base.F64_neg(f)
a3:
	aj = base.F64_add(b6, bo)
	cZ = m.G0
	Z = cZ - 16
	m.G0 = Z
	a9 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aj))>>32)) & 2147483647
	if 1072243195 < u(a9) {
		goto a4
	}
	if u(a9) < 1044816030 {
		L = d(1)
		goto j
	}
	dP = Fn11982(m, aj, d(0))
	a = m.M
	L = dP
j:
	m.G0 = Z + 16
	aQ = base.F64_div(b5, L)
a1:
	c1 = m.G0
	aa = c1 - 16
	m.G0 = aa
	ba = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ba) {
		goto a5
	}
	if u(ba) < 1045430272 {
		N = f
		goto k
	}
	dU = Fn11985(m, f, d(0), 0)
	a = m.M
	N = dU
k:
	m.G0 = aa + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(N, aQ)
	if a7 != 0 {
		goto a6
	}
	b7 = aQ
a7:
	c3 = m.G0
	ab = c3 - 16
	m.G0 = ab
	bb = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bb) {
		goto a8
	}
	if u(bb) < 1044816030 {
		O = d(1)
		goto l
	}
	dZ = Fn11982(m, f, d(0))
	a = m.M
	O = dZ
l:
	m.G0 = ab + 16
	d4 = *D(p.Add(a, u(l5)))
	b8 = base.F64_add(base.F64_mul(b7, O), d4)
	*D(p.Add(a, u(l5))) = b8
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if c5 != 1 {
		goto a9
	}
	b9 = *D(p.Add(a, u(l4)))
	ca = d(0.6969152303867837)
	*D(p.Add(a, u(l4))) = base.F64_sub(base.F64_mul(b8, d(-0.7171535133114361)), base.F64_mul(b9, ca))
	d5 = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_sub(base.F64_mul(b9, d(0.7171535133114361)), base.F64_mul(d5, ca))
a9:
	m.G0 = b + 32
	return
aY:
	aX = base.I64_reinterpret_f64(y)
	av = base.I32_wrap_i64(j(v(aX)>>32)) & 2147483647
	if u(av) < 1072693248 {
		goto ba
	}
	if av+-1072693248|base.I32_wrap_i64(aX) != 0 {
		goto bb
	}
	if -1 < aX {
		goto bc
	}
	bY = d(3.141592653589793)
bd:
	ai = bY
p:
	bo = ai
	goto C
aZ:
	if base.F64_lt(y, d(0)) != 0 {
		goto be
	}
	bX = d(1)
bf:
	bo = bX
	goto C
a0:
	cW = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = 10891920
	cX = Fn8971(m, au+8)
	a = m.M
	cY = Fn8959(m, au)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto a
be:
	bX = d(-1)
	goto bf
ba:
	if 1071644671 < u(av) {
		goto bg
	}
	if u(av) < 1012924417 {
		b4 = d(1.5707963267948966)
		goto D
	}
	E = base.F64_mul(y, y)
	ai = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(y, base.F64_div(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), y), d(1.5707963267948966))
	goto p
bb:
	ai = base.F64_div(d(0), base.F64_sub(y, y))
	goto p
bc:
	bY = d(0)
	goto bd
D:
	ai = b4
	goto p
bg:
	if !(-1 < aX) {
		bZ = d(1)
		z = base.F64_mul(base.F64_add(y, bZ), d(0.5))
		b0 = base.F64_sqrt(z)
		b1 = base.F64_sub(d(1.5707963267948966), base.F64_add(b0, base.F64_add(base.F64_mul(b0, base.F64_div(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bZ))), d(-6.123233995736766e-17))))
		ai = base.F64_add(b1, b1)
		goto p
	}
	b2 = d(1)
	l = base.F64_mul(base.F64_sub(b2, y), d(0.5))
	bn = base.F64_sqrt(l)
	aN = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bn) & -4294967296)
	b3 = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), b2)), bn), base.F64_div(base.F64_sub(l, base.F64_mul(aN, aN)), base.F64_add(bn, aN))), aN)
	b4 = base.F64_add(b3, b3)
	goto D
a2:
	b6 = f
	goto a3
a4:
	if !(u(a9) < 2146435072) {
		L = base.F64_sub(aj, aj)
		goto j
	}
	c0 = Fn11984(m, aj, Z)
	a = m.M
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	aP = *D(p.Add(a, u(Z)))
	switch c0 & 3 {
	default:
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	}
	dQ = Fn11982(m, aP, aO)
	a = m.M
	L = dQ
	goto j
bj:
	dT = Fn11985(m, aP, aO, 1)
	a = m.M
	L = dT
	goto j
bi:
	dS = Fn11982(m, aP, aO)
	a = m.M
	L = base.F64_neg(dS)
	goto j
bh:
	dR = Fn11985(m, aP, aO, 1)
	a = m.M
	L = base.F64_neg(dR)
	goto j
a5:
	if !(u(ba) < 2146435072) {
		N = base.F64_sub(f, f)
		goto k
	}
	c2 = Fn11984(m, f, aa)
	a = m.M
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	aS = *D(p.Add(a, u(aa)))
	switch c2 & 3 {
	default:
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	}
	dV = Fn11985(m, aS, aR, 1)
	a = m.M
	N = dV
	goto k
bm:
	dY = Fn11982(m, aS, aR)
	a = m.M
	N = base.F64_neg(dY)
	goto k
bl:
	dX = Fn11985(m, aS, aR, 1)
	a = m.M
	N = base.F64_neg(dX)
	goto k
bk:
	dW = Fn11982(m, aS, aR)
	a = m.M
	N = dW
	goto k
a6:
	b7 = base.F64_neg(aQ)
	goto a7
a8:
	if !(u(bb) < 2146435072) {
		O = base.F64_sub(f, f)
		goto l
	}
	c4 = Fn11984(m, f, ab)
	a = m.M
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	aU = *D(p.Add(a, u(ab)))
	switch c4 & 3 {
	default:
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	}
	d0 = Fn11982(m, aU, aT)
	a = m.M
	O = d0
	goto l
bp:
	d3 = Fn11985(m, aU, aT, 1)
	a = m.M
	O = d3
	goto l
bo:
	d2 = Fn11982(m, aU, aT)
	a = m.M
	O = base.F64_neg(d2)
	goto l
bn:
	d1 = Fn11985(m, aU, aT, 1)
	a = m.M
	O = base.F64_neg(d1)
	goto l
}
func Fn43326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, T, e, f, aR, g, U, y, V, q, r, s, z, W, aS i
	var aT, aU, aV, aW, aX, aY, X, aZ, a0, a1, a2, Y, Z, a3, E, F i
	var G, aa, a4, K, L, N, ab, ac, a5, a6, t, ad, k, O, ae, af i
	var ag, a7, a8, P, a9, ba, ah, ai, aj, bb, bc, ak, bd, al, be, bf i
	var A, bg, am, bh, bi, bj, bk, n, bl, bm, bn, bo, C, bp, an, bq i
	var br, ao, l, Q, ap, aq, ar, bs, bt, R, bu, bv, as, at, bw, bx i
	var au, by, av, bz, bA, aw, bB, ax, bC, bD, bE, bF, w, bG, bH, bI i
	var ay, bJ, bK, az, bL, bM, bN, bO, bP, bQ, bR, bS, x, bT, aA, bU i
	var bV, aB, bW, bX, bY, aC, bZ, b0, aD, b1, b2, b3, b4, b5, aE, b6 i
	var b7, aF, b8, b9, aG, ca, cb, aH, cc, o i
	var aI, aJ, aK, S, aL, cd, aM, aN, aO, aP, ce, cf, cg, ch d
	var ci, cj, ck, cl, cm, cn j
	_, _ = bK, bP
	aQ = m.G0
	c = aQ - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aK
	if base.F64_lt(base.F64_sub(aJ, aI), d(6.283185307179586)) == 0 {
		goto d
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aL = base.F64_sub(S, aK)
	if base.F64_lt(aL, d(6.283185307179586)) == 0 {
		goto d
	}
	cd = Fn29993(m, g+8, g)
	a = m.M
	aM = *D(p.Add(a, v(u(g))+8))
	aN = base.F64_add(cd, aM)
	if base.F64_gt(aN, aJ) == 0 {
		goto d
	}
	aO = base.F64_add(aL, base.F64_add(aN, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aO, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aP = aO
j:
	if base.F64_lt(aP, aM) != 0 {
		y = 1
		goto e
	}
d:
	U = 1
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ce, cf) != 0 {
		y = U
		goto e
	}
	cg = *D(p.Add(a, v(u(e))+8))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cg, ch) != 0 {
		y = U
		goto e
	}
	y = 0
e:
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
	W = *I(p.Add(a, v(u(l0))+12))
	aS = *I(p.Add(a, v(u(l0))+8))
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = *I(p.Add(a, u(l0)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aV != V {
		goto k
	}
	aW = *I(p.Add(a, v(u(l1))+64))
	aX = *I(p.Add(a, v(u(l1))+68))
	if u(aW+1) < u(aX) {
		o = V
		goto a
	}
k:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aY != 1 {
		goto l
	}
	X = 1
	aZ = *I(p.Add(a, v(u(l2))+64))
	a0 = *I(p.Add(a, v(u(l2))+68))
	if u(aZ+X) < u(a0) {
		o = X
		goto a
	}
l:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	a2 = *I(p.Add(a, v(u(l1))+12))
	Y = a1 + a2*44
	Z = *I(p.Add(a, v(u(l1))+16))
	if -1 < Z {
		goto m
	}
	E = Y + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto o
	}
	K = W + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a6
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
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a7 + (t-a8)*P
	a9 = *I(p.Add(a, u(ad)))
	ba = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a9 + (t-ba)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	bb = *I(p.Add(a, u(ae)))
	if aj == bb {
		goto f
	}
	bc = Fn29994(m, ac, aj+-24, l1+P, f, s)
	a = m.M
	if bc == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bd + al
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aP = S
	goto j
m:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	E = a3 + Z*24
	goto n
o:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	K = a4 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bg = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bg
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bh = *I(p.Add(a, v(u(c))+336))
	bi = *I(p.Add(a, v(u(c))+332))
	if bh == bi {
		o = A
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+340))
	bk = Fn29994(m, 0-ac, bj+-24, e, f, s)
	a = m.M
	if bk != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bl = 1
	*B(p.Add(a, v(u(c))+276)) = b(bl)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bm = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bm
	bn = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bn
	*I(p.Add(a, v(u(c))+248)) = l1
	bo = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bo + C
	bp = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bp + C
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ci
	an = z + 8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cj
	bq = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bq
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = br
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bt = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bs + (n-bt)*R
	bu = *I(p.Add(a, u(ao)))
	bv = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bu + (n-bv)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bw = *I(p.Add(a, u(ap)))
	if at == bw {
		goto g
	}
	bx = Fn29994(m, ab, at+-24, l2+R, e, s)
	a = m.M
	if bx == 0 {
		goto g
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = by + av
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bz + av
	goto t
f:
	bf = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bf
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bB = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bB
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bC = *I(p.Add(a, v(u(c))+232))
	bD = *I(p.Add(a, v(u(c))+228))
	if bC == bD {
		goto h
	}
	bE = *I(p.Add(a, v(u(c))+236))
	bF = Fn29994(m, 0-ab, bE+-24, f, e, s)
	a = m.M
	if bF != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bG = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bG
	bH = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bH
	bI = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bI + ay
	bJ = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bJ + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	ck = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ck
	cl = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cl
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bK = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aU
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aS
	bL = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bL
	cm = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cm
	bM = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bM
	cn = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cn
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bO = *I(p.Add(a, u(r)))
	bP = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto x
	}
	bR = *I(p.Add(a, u(r)))
	bS = *I(p.Add(a, v(u(r))+4))
	x = bR + (bN - bO)
y:
	if x == bS {
		goto z
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bT + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch bY + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	x = x + 144
	goto y
g:
	bA = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bA
	goto v
h:
	b9 = *I(p.Add(a, v(u(c))+340))
	aG = -24
	*I(p.Add(a, v(u(c))+340)) = b9 + aG
	ca = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = ca + aG
	cb = *I(p.Add(a, v(u(c))+348))
	aH = 1
	*I(p.Add(a, v(u(c))+348)) = cb + aH
	Fn30283(m, c+316, aH)
	a = m.M
	cc = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cc + 1
	goto s
x:
	return 0
z:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 9, 1))))
	if b4 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, v(u(c))+236))
	aE = -24
	*I(p.Add(a, v(u(c))+236)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b6 + aE
	b7 = *I(p.Add(a, v(u(c))+244))
	aF = 1
	*I(p.Add(a, v(u(c))+244)) = b7 + aF
	Fn30283(m, c+212, aF)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b8 + 1
	goto w
A:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))))
	if 247 < u((bW+-58)&255) {
		goto b
	}
	bX = 50
	*B(p.Add(a, v(u(aB))+2)) = b(bX)
	goto b
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bU+-58)&255) {
		goto b
	}
	bV = 50
	*B(p.Add(a, u(aA))) = b(bV)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 6, 1))))
	if 247 < u((b1+-58)&255) {
		goto c
	}
	b2 = 50
	*B(p.Add(a, v(u(aD))+6)) = b(b2)
	goto c
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 247 < u((bZ+-58)&255) {
		goto c
	}
	b0 = 50
	*B(p.Add(a, u(aC))) = b(b0)
	goto c
}
func Fn43328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, T, e, f, aR, g, U, y, V, q, r, s, z, aS, aT i
	var aU, aV, aW, aX, aY, aZ, W, a0, a1, a2, a3, X, Y, a4, E, F i
	var G, a5, a6, Z, aa, a7, K, L, N, ab, ac, a8, a9, t, ad, k i
	var O, ae, af, ag, ba, bb, P, bc, bd, ah, ai, aj, be, bf, ak, bg i
	var al, bh, bi, A, bj, am, bk, bl, bm, bn, n, bo, bp, bq, br, C i
	var bs, an, bt, bu, ao, l, Q, ap, aq, ar, bv, bw, R, bx, by, as i
	var at, bz, bA, au, bB, av, bC, bD, aw, bE, ax, bF, bG, bH, bI, w i
	var bJ, bK, bL, ay, bM, bN, az, bO, bP, bQ, bR, bS, bT, bU, bV, x i
	var bW, aA, bX, bY, aB, bZ, b0, b1, aC, b2, b3, aD, b4, b5, b6, b7 i
	var b8, aE, b9, ca, aF, cb, cc, aG, cd, ce, aH, cf, o i
	var aI, aJ, aK, S, aL, cg, aM, aN, aO, aP, ch, ci, cj, ck d
	var cl, cm, cn, co, cp, cq j
	_, _ = bN, bS
	aQ = m.G0
	c = aQ - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aK
	if base.F64_lt(base.F64_sub(aJ, aI), d(6.283185307179586)) == 0 {
		goto d
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aL = base.F64_sub(S, aK)
	if base.F64_lt(aL, d(6.283185307179586)) == 0 {
		goto d
	}
	cg = Fn29993(m, g+8, g)
	a = m.M
	aM = *D(p.Add(a, v(u(g))+8))
	aN = base.F64_add(cg, aM)
	if base.F64_gt(aN, aJ) == 0 {
		goto d
	}
	aO = base.F64_add(aL, base.F64_add(aN, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aO, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aP = aO
j:
	if base.F64_lt(aP, aM) != 0 {
		y = 1
		goto e
	}
d:
	U = 1
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ch, ci) != 0 {
		y = U
		goto e
	}
	cj = *D(p.Add(a, v(u(e))+8))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cj, ck) != 0 {
		y = U
		goto e
	}
	y = 0
e:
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
	aS = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, v(u(l0))+8))
	aU = *I(p.Add(a, v(u(l0))+4))
	aV = *I(p.Add(a, u(l0)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aW != V {
		goto k
	}
	aX = *I(p.Add(a, v(u(l1))+64))
	aY = *I(p.Add(a, v(u(l1))+68))
	if u(aX+1) < u(aY) {
		o = V
		goto a
	}
k:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aZ != 1 {
		goto l
	}
	W = 1
	a0 = *I(p.Add(a, v(u(l2))+64))
	a1 = *I(p.Add(a, v(u(l2))+68))
	if u(a0+W) < u(a1) {
		o = W
		goto a
	}
l:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l1))+12))
	X = a2 + a3*44
	Y = *I(p.Add(a, v(u(l1))+16))
	if -1 < Y {
		goto m
	}
	E = X + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a6 = *I(p.Add(a, v(u(l2))+12))
	Z = a5 + a6*44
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
	a8 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a9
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
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bb = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ba + (t-bb)*P
	bc = *I(p.Add(a, u(ad)))
	bd = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bc + (t-bd)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(ae)))
	if aj == be {
		goto f
	}
	bf = Fn29994(m, ac, aj+-24, l1+P, f, s)
	a = m.M
	if bf == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bg + al
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bh + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aP = S
	goto j
m:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	E = a4 + Y*24
	goto n
o:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	K = a7 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bj = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bj
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bk = *I(p.Add(a, v(u(c))+336))
	bl = *I(p.Add(a, v(u(c))+332))
	if bk == bl {
		o = A
		goto a
	}
	bm = *I(p.Add(a, v(u(c))+340))
	bn = Fn29994(m, 0-ac, bm+-24, e, f, s)
	a = m.M
	if bn != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bo = 1
	*B(p.Add(a, v(u(c))+276)) = b(bo)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bp = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bp
	bq = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bq
	*I(p.Add(a, v(u(c))+248)) = l1
	br = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = br + C
	bs = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bs + C
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cl
	an = z + 8
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cm
	bt = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bt
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bu
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bw = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bv + (n-bw)*R
	bx = *I(p.Add(a, u(ao)))
	by = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bx + (n-by)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bz = *I(p.Add(a, u(ap)))
	if at == bz {
		goto g
	}
	bA = Fn29994(m, ab, at+-24, l2+R, e, s)
	a = m.M
	if bA == 0 {
		goto g
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bB + av
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bC + av
	goto t
f:
	bi = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bi
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bE = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bE
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bF = *I(p.Add(a, v(u(c))+232))
	bG = *I(p.Add(a, v(u(c))+228))
	if bF == bG {
		goto h
	}
	bH = *I(p.Add(a, v(u(c))+236))
	bI = Fn29994(m, 0-ab, bH+-24, f, e, s)
	a = m.M
	if bI != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bJ = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bJ
	bK = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bK
	bL = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bL + ay
	bM = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bM + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cn = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cn
	co = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = co
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bN = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aV
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aT
	bO = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bO
	cp = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cp
	bP = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bP
	cq = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cq
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bR = *I(p.Add(a, u(r)))
	bS = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto x
	}
	bU = *I(p.Add(a, u(r)))
	bV = *I(p.Add(a, v(u(r))+4))
	x = bU + (bQ - bR)
y:
	if x == bV {
		goto z
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bW + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch b1 + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	x = x + 144
	goto y
g:
	bD = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bD
	goto v
h:
	cc = *I(p.Add(a, v(u(c))+340))
	aG = -24
	*I(p.Add(a, v(u(c))+340)) = cc + aG
	cd = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = cd + aG
	ce = *I(p.Add(a, v(u(c))+348))
	aH = 1
	*I(p.Add(a, v(u(c))+348)) = ce + aH
	Fn30283(m, c+316, aH)
	a = m.M
	cf = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cf + 1
	goto s
x:
	return 0
z:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 9, 1))))
	if b7 != 0 {
		goto u
	}
	b8 = *I(p.Add(a, v(u(c))+236))
	aE = -24
	*I(p.Add(a, v(u(c))+236)) = b8 + aE
	b9 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b9 + aE
	ca = *I(p.Add(a, v(u(c))+244))
	aF = 1
	*I(p.Add(a, v(u(c))+244)) = ca + aF
	Fn30283(m, c+212, aF)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = cb + 1
	goto w
A:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))))
	if 247 < u((bZ+-58)&255) {
		goto b
	}
	b0 = 50
	*B(p.Add(a, v(u(aB))+2)) = b(b0)
	goto b
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bX+-58)&255) {
		goto b
	}
	bY = 50
	*B(p.Add(a, u(aA))) = b(bY)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 6, 1))))
	if 247 < u((b4+-58)&255) {
		goto c
	}
	b5 = 50
	*B(p.Add(a, v(u(aD))+6)) = b(b5)
	goto c
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 247 < u((b2+-58)&255) {
		goto c
	}
	b3 = 50
	*B(p.Add(a, u(aC))) = b(b3)
	goto c
}
func Fn43376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, c, T, e, f, aR, g, U, y, V, q, r, s, z, aS, aT i
	var W, aU, aV, aW, aX, aY, X, aZ, a0, Y, a1, E, F, G, a2, a3 i
	var Z, aa, a4, K, L, N, ab, ac, a5, a6, t, ad, k, O, ae, af i
	var ag, a7, a8, P, a9, ba, ah, ai, aj, bb, bc, ak, bd, al, be, bf i
	var A, bg, am, bh, bi, bj, bk, n, bl, bm, bn, bo, C, bp, an, bq i
	var br, ao, l, Q, ap, aq, ar, bs, bt, R, bu, bv, as, at, bw, bx i
	var au, by, av, bz, bA, aw, bB, ax, bC, bD, bE, bF, w, bG, bH, bI i
	var ay, bJ, bK, az, bL, bM, bN, bO, bP, bQ, bR, bS, x, bT, aA, bU i
	var bV, aB, bW, bX, bY, aC, bZ, b0, aD, b1, b2, b3, b4, b5, aE, b6 i
	var b7, aF, b8, b9, aG, ca, cb, aH, cc, o i
	var aI, aJ, aK, S, aL, cd, aM, aN, aO, aP, ce, cf, cg, ch d
	var ci, cj, ck, cl, cm, cn j
	_, _ = bK, bP
	aQ = m.G0
	c = aQ - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aR = m.G0
	g = aR - 16
	m.G0 = g
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aI
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aK
	if base.F64_lt(base.F64_sub(aJ, aI), d(6.283185307179586)) == 0 {
		goto d
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aL = base.F64_sub(S, aK)
	if base.F64_lt(aL, d(6.283185307179586)) == 0 {
		goto d
	}
	cd = Fn29993(m, g+8, g)
	a = m.M
	aM = *D(p.Add(a, v(u(g))+8))
	aN = base.F64_add(cd, aM)
	if base.F64_gt(aN, aJ) == 0 {
		goto d
	}
	aO = base.F64_add(aL, base.F64_add(aN, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aO, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aP = aO
j:
	if base.F64_lt(aP, aM) != 0 {
		y = 1
		goto e
	}
d:
	U = 1
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ce, cf) != 0 {
		y = U
		goto e
	}
	cg = *D(p.Add(a, v(u(e))+8))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cg, ch) != 0 {
		y = U
		goto e
	}
	y = 0
e:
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
	aS = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+4))
	aU = *I(p.Add(a, u(l0)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aV != V {
		goto k
	}
	aW = *I(p.Add(a, v(u(l1))+64))
	aX = *I(p.Add(a, v(u(l1))+68))
	if u(aW+1) < u(aX) {
		o = V
		goto a
	}
k:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aY != 1 {
		goto l
	}
	X = 1
	aZ = *I(p.Add(a, v(u(l2))+64))
	a0 = *I(p.Add(a, v(u(l2))+68))
	if u(aZ+X) < u(a0) {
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
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	Z = a2 + a3*44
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
	a5 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a6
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
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a7 + (t-a8)*P
	a9 = *I(p.Add(a, u(ad)))
	ba = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a9 + (t-ba)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	bb = *I(p.Add(a, u(ae)))
	if aj == bb {
		goto f
	}
	bc = Fn29994(m, ac, aj+-24, l1+P, f, s)
	a = m.M
	if bc == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bd + al
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aP = S
	goto j
m:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	E = a1 + Y*24
	goto n
o:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	K = a4 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bg = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bg
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bh = *I(p.Add(a, v(u(c))+336))
	bi = *I(p.Add(a, v(u(c))+332))
	if bh == bi {
		o = A
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+340))
	bk = Fn29994(m, 0-ac, bj+-24, e, f, s)
	a = m.M
	if bk != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bl = 1
	*B(p.Add(a, v(u(c))+276)) = b(bl)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bm = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bm
	bn = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bn
	*I(p.Add(a, v(u(c))+248)) = l1
	bo = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bo + C
	bp = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bp + C
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ci
	an = z + 8
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cj
	bq = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bq
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = br
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bt = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bs + (n-bt)*R
	bu = *I(p.Add(a, u(ao)))
	bv = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bu + (n-bv)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bw = *I(p.Add(a, u(ap)))
	if at == bw {
		goto g
	}
	bx = Fn29994(m, ab, at+-24, l2+R, e, s)
	a = m.M
	if bx == 0 {
		goto g
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = by + av
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bz + av
	goto t
f:
	bf = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bf
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bB = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bB
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bC = *I(p.Add(a, v(u(c))+232))
	bD = *I(p.Add(a, v(u(c))+228))
	if bC == bD {
		goto h
	}
	bE = *I(p.Add(a, v(u(c))+236))
	bF = Fn29994(m, 0-ab, bE+-24, f, e, s)
	a = m.M
	if bF != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bG = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bG
	bH = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bH
	bI = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bI + ay
	bJ = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bJ + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	ck = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ck
	cl = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cl
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bK = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aU
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aT
	bL = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bL
	cm = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cm
	bM = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bM
	cn = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cn
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bO = *I(p.Add(a, u(r)))
	bP = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto x
	}
	bR = *I(p.Add(a, u(r)))
	bS = *I(p.Add(a, v(u(r))+4))
	x = bR + (bN - bO)
y:
	if x == bS {
		goto z
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bT + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch bY + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	x = x + 144
	goto y
g:
	bA = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bA
	goto v
h:
	b9 = *I(p.Add(a, v(u(c))+340))
	aG = -24
	*I(p.Add(a, v(u(c))+340)) = b9 + aG
	ca = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = ca + aG
	cb = *I(p.Add(a, v(u(c))+348))
	aH = 1
	*I(p.Add(a, v(u(c))+348)) = cb + aH
	Fn30283(m, c+316, aH)
	a = m.M
	cc = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cc + 1
	goto s
x:
	return 0
z:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 9, 1))))
	if b4 != 0 {
		goto u
	}
	b5 = *I(p.Add(a, v(u(c))+236))
	aE = -24
	*I(p.Add(a, v(u(c))+236)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b6 + aE
	b7 = *I(p.Add(a, v(u(c))+244))
	aF = 1
	*I(p.Add(a, v(u(c))+244)) = b7 + aF
	Fn30283(m, c+212, aF)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b8 + 1
	goto w
A:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))))
	if 247 < u((bW+-58)&255) {
		goto b
	}
	bX = 50
	*B(p.Add(a, v(u(aB))+2)) = b(bX)
	goto b
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bU+-58)&255) {
		goto b
	}
	bV = 50
	*B(p.Add(a, u(aA))) = b(bV)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 6, 1))))
	if 247 < u((b1+-58)&255) {
		goto c
	}
	b2 = 50
	*B(p.Add(a, v(u(aD))+6)) = b(b2)
	goto c
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 247 < u((bZ+-58)&255) {
		goto c
	}
	b0 = 50
	*B(p.Add(a, u(aC))) = b(b0)
	goto c
}
func Fn45392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, d, U, R, k, aG, T, V, A, W, aH, X, l, Y, aI, Z i
	var aJ, aK, aL, n, aa, ab, aM, aN, ac, ad, aO, aP, ae, af, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, c, a2, a3, C, a4, a5 i
	var a6, a7, a8, a9, D, ba, bb, bc, bd, be, bf, E, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ag, f, o i
	var F, q, h, bx, G, by, ah, bz, H, bA, ai, bB, r, bC, s, aj i
	var ak, al, K, am, an, bD, L, bE, ao, bF, N, bG, ap, bH, t, bI i
	var w, aq, ar, as, O, at, au, av, bJ, P, Q, e, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, g, bZ, b0, b1, b2 i
	var b3, b4, b5, b6, b7, b8, b9, aw, ax, ca, x, ay, cb, az, aA, aB i
	var cc, cd, aC, ce, cf, aD, cg, ch, ci, cj, ck, cl, cm, cn, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aE i
	var y, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, z, cN, cO, cP j
	_, _, _, _, _, _, _ = aM, aO, aQ, by, bA, bE, bG
	aF = m.G0
	d = aF - 112
	m.G0 = d
	U = 4
	R = l0 + U
	k = Fn9646(m, d+U, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = l0 + 8
	V = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if V == 0 {
		goto e
	}
	A = V
	W = T
k:
	aH = Fn15126(m, A+16, k)
	a = m.M
	X = base.I32_extend8_s(aH)
	if X < 0 {
		goto l
	}
	l = A
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(X)>>29)&4)), 0, 4)))
	if Y != 0 {
		A = Y
		W = l
		goto k
	}
	if l == T {
		goto e
	}
	aI = Fn15126(m, k, l+16)
	a = m.M
	if -1 < base.I32_extend8_s(aI) {
		Z = l
		goto n
	}
e:
	Z = T
n:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aJ {
		goto o
	}
	aK = *I(p.Add(a, u(k)))
	aL = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
o:
	n = l0 + 8
	if Z != n {
		aE = 1
		goto p
	}
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 4))) = aa
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+73)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d+89)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 8))) = y
	*J(p.Add(a, v(u(d))+68)) = y
	*J(p.Add(a, v(u(d))+84)) = y
	*B(p.Add(a, v(u(d))+64)) = b(base.B2i32(l2 != aa))
	ab = d + 68
	if l2 == 0 {
		goto q
	}
	aM = Fn7951(m, ab, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
q:
	ac = d + 84
	ad = 0
	*B(p.Add(a, v(u(d))+80)) = b(base.B2i32(l3 != ad))
	if l3 == ad {
		goto r
	}
	aO = Fn7951(m, ac, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
r:
	ae = d + 100
	af = 0
	*B(p.Add(a, v(u(d))+96)) = b(base.B2i32(l4 != af))
	if l4 == af {
		goto s
	}
	aQ = Fn7951(m, ae, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
s:
	c = Fn9646(m, d+4, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	a3 = i(*B(p.Add(a, v(u(d))+64)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(a3)
	C = c + 16
	a4 = i(*S(p.Add(a, v(u(d))+79)))
	if a4 < 0 {
		goto t
	}
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = cE
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = a5
u:
	a9 = i(*B(p.Add(a, v(u(d))+80)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(a9)
	D = c + 32
	ba = i(*S(p.Add(a, v(u(d))+95)))
	if ba < 0 {
		goto v
	}
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = cF
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = bb
w:
	bf = i(*B(p.Add(a, v(u(d))+96)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(bf)
	E = c + 48
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if bg < 0 {
		goto x
	}
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = cG
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = bh
y:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ag != 0 {
		goto z
	}
	P = n
	Q = n
d:
	e = Fn9012(m, 76)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto A
	}
	cM = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = cM
	z = 0
	*J(p.Add(a, u(c))) = z
	b8 = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(b8)
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(C))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = cN
	b9 = i(*B(p.Add(a, v(u(c))+28)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 1))) = b(b9)
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = cO
	aw = 24
	ax = c + 8
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aw)), 0, 4))) = ca
	x = 0
	*I(p.Add(a, u(ax))) = x
	ay = c + aw
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, u(ay))) = x
	az = 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e+az)), 0, 4))) = cb
	aA = 56
	aB = c + az
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aA)), 0, 4))) = cc
	*I(p.Add(a, u(aB))) = x
	*J(p.Add(a, u(D))) = z
	cd = i(*B(p.Add(a, v(u(c))+44)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 1))) = b(cd)
	aC = c + aA
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 4))) = ce
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = cP
	*I(p.Add(a, u(aC))) = x
	*J(p.Add(a, u(E))) = z
	*J(p.Add(a, u(e))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = P
	cf = *I(p.Add(a, u(R)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	if aD == x {
		goto B
	}
	*I(p.Add(a, u(R))) = aD
B:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn13373(m, cg, e)
	a = m.M
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = ch + 1
C:
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ci {
		goto D
	}
	cj = *I(p.Add(a, v(u(c))+48))
	ck = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
D:
	cl = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < cl {
		goto E
	}
	cm = *I(p.Add(a, v(u(c))+32))
	cn = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
E:
	co = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < co {
		goto F
	}
	cp = *I(p.Add(a, v(u(c))+16))
	cq = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
F:
	cr = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < cr {
		goto G
	}
	cs = *I(p.Add(a, u(c)))
	ct = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
G:
	cu = i(*S(p.Add(a, v(u(d))+111)))
	if -1 < cu {
		goto H
	}
	cv = *I(p.Add(a, v(u(d))+100))
	cw = *I(p.Add(a, v(u(d))+108))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
H:
	cx = i(*S(p.Add(a, v(u(d))+95)))
	if -1 < cx {
		goto I
	}
	cy = *I(p.Add(a, v(u(d))+84))
	cz = *I(p.Add(a, v(u(d))+92))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
I:
	cA = i(*S(p.Add(a, v(u(d))+79)))
	if -1 < cA {
		goto J
	}
	cB = *I(p.Add(a, v(u(d))+68))
	cC = *I(p.Add(a, v(u(d))+76))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
J:
	aE = 0
p:
	m.G0 = d + 112
	return aE
a:
	return 0
l:
	l = W
	goto m
b:
	aS = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < aT {
		goto K
	}
	aU = *I(p.Add(a, v(u(d))+100))
	aV = *I(p.Add(a, v(u(d))+108))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
K:
	aW = i(*S(p.Add(a, v(u(d))+95)))
	if -1 < aW {
		goto L
	}
	aX = *I(p.Add(a, v(u(d))+84))
	aY = *I(p.Add(a, v(u(d))+92))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
L:
	aZ = i(*S(p.Add(a, v(u(d))+79)))
	if -1 < aZ {
		goto M
	}
	a0 = *I(p.Add(a, v(u(d))+68))
	a1 = *I(p.Add(a, v(u(d))+76))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
c:
	bY = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	g = d + 64
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if -1 < bZ {
		goto N
	}
	b0 = *I(p.Add(a, v(u(g))+36))
	b1 = *I(p.Add(a, v(u(g))+44))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
N:
	b2 = i(*S(p.Add(a, v(u(g))+31)))
	if -1 < b2 {
		goto O
	}
	b3 = *I(p.Add(a, v(u(g))+20))
	b4 = *I(p.Add(a, v(u(g))+28))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
O:
	b5 = i(*S(p.Add(a, v(u(g))+15)))
	if -1 < b5 {
		goto P
	}
	b6 = *I(p.Add(a, v(u(g))+4))
	b7 = *I(p.Add(a, v(u(g))+12))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto a
f:
	bt = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bu {
		goto Q
	}
	bv = *I(p.Add(a, u(c)))
	bw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto c
t:
	a6 = *I(p.Add(a, v(u(d))+68))
	a7 = *I(p.Add(a, v(u(d))+72))
	Fn7948(m, C, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	goto u
g:
	bp = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bq {
		goto R
	}
	br = *I(p.Add(a, v(u(c))+16))
	bs = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, br, bs&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto f
v:
	bc = *I(p.Add(a, v(u(d))+84))
	bd = *I(p.Add(a, v(u(d))+88))
	Fn7948(m, D, bc, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto g
	}
	goto w
x:
	bi = *I(p.Add(a, v(u(d))+100))
	bj = *I(p.Add(a, v(u(d))+104))
	Fn7948(m, E, bi, bj)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		goto y
	}
	bl = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bm {
		goto S
	}
	bn = *I(p.Add(a, v(u(c))+32))
	bo = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto g
z:
	o = ag
	q = n
	f = o
	F = q
h:
	h = f + 16
	bx = *I(p.Add(a, u(c)))
	G = i(*S(p.Add(a, v(u(c))+11)))
	by = base.B2i32(G < 0)
	if G < 0 {
		goto T
	}
	ah = c
U:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	bA = base.B2i32(H < 0)
	if H < 0 {
		goto V
	}
	ai = h
W:
	bB = *I(p.Add(a, v(u(h))+4))
	if H < 0 {
		goto X
	}
	r = H
Y:
	bC = *I(p.Add(a, v(u(c))+4))
	if G < 0 {
		goto Z
	}
	s = G
aa:
	if u(r) < u(s) {
		goto ab
	}
	aj = s
ac:
	ak = Fn9463(m, ah, ai, aj)
	a = m.M
	if ak != 0 {
		K = ak
		goto i
	}
	if s == r {
		K = 0
		goto i
	}
	if u(s) < u(r) {
		goto ad
	}
	al = 1
ae:
	K = al
i:
	am = 0
	if -1 < base.I32_extend8_s(base.B2i32(am < K)-base.B2i32(K < am)) {
		goto af
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if an != 0 {
		o = an
		q = f
		f = o
		F = q
		goto h
	}
	P = f
	Q = f
	goto d
ag:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bJ != 0 {
		goto C
	}
	P = f
	Q = F
	goto d
af:
	bD = *I(p.Add(a, u(h)))
	L = i(*S(p.Add(a, v(u(h))+11)))
	bE = base.B2i32(L < 0)
	if L < 0 {
		goto ah
	}
	ao = h
ai:
	bF = *I(p.Add(a, u(c)))
	N = i(*S(p.Add(a, v(u(c))+11)))
	bG = base.B2i32(N < 0)
	if N < 0 {
		goto aj
	}
	ap = c
ak:
	bH = *I(p.Add(a, v(u(c))+4))
	if N < 0 {
		goto al
	}
	t = N
am:
	bI = *I(p.Add(a, v(u(h))+4))
	if L < 0 {
		goto an
	}
	w = L
ao:
	if u(t) < u(w) {
		goto ap
	}
	aq = w
aq:
	ar = Fn9463(m, ao, ap, aq)
	a = m.M
	if ar != 0 {
		O = ar
		goto j
	}
	if w == t {
		O = 0
		goto j
	}
	if u(w) < u(t) {
		goto ar
	}
	as = 1
as:
	O = as
j:
	at = 0
	if -1 < base.I32_extend8_s(base.B2i32(at < O)-base.B2i32(O < at)) {
		goto ag
	}
	au = f + 4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if av != 0 {
		o = av
		q = au
		f = o
		F = q
		goto h
	}
	P = f
	Q = au
	goto d
T:
	ah = bx
	goto U
V:
	ai = bz
	goto W
X:
	r = bB
	goto Y
Z:
	s = bC
	goto aa
ab:
	aj = r
	goto ac
ad:
	al = -1
	goto ae
ah:
	ao = bD
	goto ai
aj:
	ap = bF
	goto ak
al:
	t = bH
	goto am
an:
	w = bI
	goto ao
ap:
	aq = t
	goto aq
ar:
	as = -1
	goto as
A:
	bL = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bM {
		goto at
	}
	bN = *I(p.Add(a, v(u(c))+48))
	bO = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
at:
	bP = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bP {
		goto au
	}
	bQ = *I(p.Add(a, v(u(c))+32))
	bR = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
au:
	bS = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bS {
		goto av
	}
	bT = *I(p.Add(a, v(u(c))+16))
	bU = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
av:
	bV = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bV {
		goto aw
	}
	bW = *I(p.Add(a, u(c)))
	bX = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto c
}
func Fn45612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ai, q, aj, c, N, ak, al, am, an, ao, O, ap, aq, ar, as, at i
	var P, au, av, aw, r, s, l, Q, t, ax, R, ay, T, U, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, V, n, aN, W i
	var aO, aP, aQ, aR, aS, aT, X, Y, d, aU, aV, w, Z, aW, x, aa i
	var e, ab, y, aX, aY, aZ, ac, g, a0, z, A, a1, a2, C, ad, o i
	var ae, D, af, E, a3, F, G, a4, K, L, a5, a6, a7, a8, a9, ba i
	var bb, bc, ag, f, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, ah, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 j
	_, _, _, _, _ = aN, aO, a5, a8, bI
	ai = l6
	q = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	*H(p.Add(a, v(u(l0))+4)) = h(q)
	*I(p.Add(a, u(l0))) = q
	N = l0 + 16
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if ak < q {
		goto o
	}
	bT = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = bT
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = al
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l4
	O = l0 + 32
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if ap < 0 {
		goto q
	}
	bU = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = bU
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = aq
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(ai)
	P = Fn28615(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = P
	if P != 0 {
		goto s
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	r = 13117
	s = 0
	l = -40
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[14]))), 0, 4)))
	if r < t {
		goto e
	}
	if Q+t <= r {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	R = 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+(r-t)<<(uint(R)%32)+s<<(uint(R)%32))), 0, 4)))
	U = ay
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1465872
	m.T0[aA].(func(*base.Module, i, i, i, i, i))(m, l2, 1, 13117, U, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
f:
	m.G0 = c + 80
	return l0
o:
	am = *I(p.Add(a, u(l3)))
	an = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, N, am, an)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto p
	}
g:
	return 0
h:
	bK = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bK {
		goto v
	}
	bL = *I(p.Add(a, v(u(c))+64))
	bM = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
v:
	*B(p.Add(a, v(u(l0))+4)) = b(ah)
	bN = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bN {
		goto w
	}
	bO = *I(p.Add(a, v(u(c))+16))
	bP = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
w:
	bQ = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bQ {
		goto f
	}
	bR = *I(p.Add(a, v(u(c))+32))
	bS = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
	goto f
x:
	bI = Fn9629(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto g
	}
	ah = 1
	goto h
y:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bF {
		goto z
	}
	bG = *I(p.Add(a, u(f)))
	bH = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
z:
	ah = base.B2i32(bf == 0)
	goto h
i:
	bB = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < bC {
		goto A
	}
	bD = *I(p.Add(a, v(u(l0))+16))
	bE = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto g
q:
	ar = *I(p.Add(a, u(l5)))
	as = *I(p.Add(a, v(u(l5))+4))
	Fn7948(m, O, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto i
	}
	goto r
b:
	bx = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < by {
		goto B
	}
	bz = *I(p.Add(a, v(u(l0))+32))
	bA = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto i
s:
	aC = 1
	*B(p.Add(a, v(u(l0))+5)) = b(aC)
	aD = i(*S(p.Add(a, v(u(l3))+11)))
	if aD < 0 {
		goto C
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = aE
	bV = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = bV
D:
	aI = i(*S(p.Add(a, v(u(l5))+11)))
	if aI < 0 {
		goto E
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aJ
	bW = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bW
F:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	aN = base.B2i32(n < 0)
	if n < 0 {
		goto G
	}
	W = n
H:
	if W != 0 {
		goto I
	}
	aO = Fn9646(m, c+64, l2+8333)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
j:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if X < 0 {
		goto J
	}
	Y = X
K:
	if Y == 0 {
		goto L
	}
	d = Fn9626(m, c+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = 0
	Z = Fn64572(m, aV, 65536, w, w)
	a = m.M
	if Z == w {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 1
M:
	aW = *I(p.Add(a, u(d)))
	x = 0
	aa = Fn64572(m, aW, 2, x, x)
	a = m.M
	if aa == x {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 13405
N:
	e = 21
O:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[69]))), 0, 1))))
	if ab == 47 {
		goto k
	}
	if ab == 92 {
		goto k
	}
	e = e + -1
	goto O
P:
	U = 433701
	goto u
e:
	T = l + 4
	if T != 0 {
		s = Q + s
		l = T
		goto t
	}
	goto P
C:
	aF = *I(p.Add(a, u(l3)))
	aG = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, c+32, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto D
l:
	bt = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bu {
		goto Q
	}
	bv = *I(p.Add(a, v(u(c))+32))
	bw = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto b
E:
	aK = *I(p.Add(a, u(l5)))
	aL = *I(p.Add(a, v(u(l5))+4))
	Fn7948(m, c+16, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto l
	}
	goto F
c:
	bp = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bq {
		goto R
	}
	br = *I(p.Add(a, v(u(c))+16))
	bs = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, br, bs&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto l
I:
	if n < 0 {
		goto S
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aQ
	bX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bX
	goto j
G:
	W = V
	goto H
S:
	aR = *I(p.Add(a, v(u(c))+16))
	Fn7948(m, c+64, aR, V)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	goto j
a:
	bl = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bm {
		goto T
	}
	bn = *I(p.Add(a, v(u(c))+64))
	bo = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto c
L:
	ba = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, v(u(c))+32))
	bc = i(*S(p.Add(a, v(u(c))+43)))
	if bc < 0 {
		goto U
	}
	ag = c + 32
V:
	f = Fn9646(m, c+48, ag)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = i(*B(p.Add(a, v(u(l0))+44)))
	bf = Fn45850(m, l1, ba, l2, 0, 1, f, l4, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto W
	}
	goto y
J:
	Y = aT
	goto K
k:
	y = 0
	if e != 0 {
		g = y
		goto d
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[70]))), 0, 1))))
	if aX != 112 {
		g = y
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[71]))), 0, 1))))
	if aY != 108 {
		g = y
		goto d
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[72]))), 0, 1))))
	if aZ == 95 {
		goto X
	}
	ac = 0
Y:
	g = ac
d:
	if g == 0 {
		goto m
	}
	a0 = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, a0, 512, z, z)
	a = m.M
	if A == z {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	a1 = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = a1
m:
	a2 = *I(p.Add(a, u(d)))
	C = 0
	ad = Fn64572(m, a2, 128, C, C)
	a = m.M
	if ad == C {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 74
Z:
	o = 37
aa:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[73]))), 0, 1))))
	if ae == 47 {
		goto n
	}
	if ae == 92 {
		goto n
	}
	D = -1
	af = o + D
	if af != D {
		o = af
		goto aa
	}
	E = D
ab:
	a3 = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, a3, 64, F, F)
	a = m.M
	if G == F {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 36 - E
	*I(p.Add(a, u(G))) = E + 505684
ac:
	a4 = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, a4, 256, K, K)
	a = m.M
	if L == K {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 12
	*I(p.Add(a, u(L))) = 97361
ad:
	a5 = Fn9627(m, d, 13405, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto ae
	}
	goto x
X:
	ac = 305676
	goto Y
ae:
	a7 = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn9629(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
n:
	E = o
	goto ab
U:
	ag = bb
	goto V
W:
	bh = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bi {
		goto af
	}
	bj = *I(p.Add(a, u(f)))
	bk = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
}
func Fn53015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, b, aj, z, ak, al, am, an, ao, ap, r, aq, A, ar, as, at i
	var s, C, D, au, av, aw, ax, ay, az, aA, aB, l, t, aC, E, aD i
	var F, G, H, aE, aF, aG, aH, aI, J, c, d, g, aJ, aK, aL, K i
	var aM, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, aW, N, aX, O, w i
	var P, aY, aZ, a0, a1, a2, a3, a4, Q, a5, R, a6, S, a7, n, a8 i
	var T, a9, ba, bb, bc, bd, be, bf, bg, bh, x, bi, bj, V, W, bk i
	var X, bl, Y, bm, bn, bo, bp, bq, br, bs, h, y, Z, aa, ab, bt i
	var bu, bv, bw, k, bx, by, bz, bA, ac, o, bB, bC, bD, bE, e, f i
	var bF, bG, ad, ae, af, ag, bH, bI, bJ, bK, bL, bM, bN, bO, ah, q i
	var bP, bQ i
	var bR j
	_, _ = aM, aR
	ai = m.G0
	b = ai - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 500, 4)))
	if ak != 91118598 {
		goto n
	}
	al = Fn52798(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if z != ao {
		goto o
	}
	ap = *I(p.Add(a, v(u(l0))+504))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	Fn52818(m, r, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+504))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if ar != 0 {
		s = A
		goto p
	}
	Fn52891(m, l0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+504))
	s = at
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	if D&8192 == 0 {
		goto q
	}
	au = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 204, 4)))
	*I(p.Add(a, v(u(b))+96)) = aw
	Fn52877(m, l1, 2, 1814, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	q = -3
d:
	Fn52819(m, r)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	m.G0 = b + 112
	return q
e:
	if g&1 != 0 {
		goto s
	}
	ah = -3
t:
	q = ah
	goto d
o:
	Fn58989(m, 1439630, 518332, 18425)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 842062, 518332, 18424)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	bK = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn52819(m, r)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto u
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
q:
	if D&1048576 == 0 {
		goto v
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 204, 4)))
	*I(p.Add(a, v(u(b))+80)) = aA
	Fn52877(m, l1, 2, 1812, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
v:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4))) = 416839
	t = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	if t == 0 {
		goto j
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 33, 1))))
	if aC&4 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l))+216)) = 9359917
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if E != 0 {
		G = E
		goto w
	}
	aD = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	if F == 0 {
		goto i
	}
	G = F
w:
	H = -3
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(6288), 4)))))
	if aE == 0 {
		q = H
		goto d
	}
	aF = *I(p.Add(a, v(u(l0))+508))
	Fn24151(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = H
	goto d
j:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	*I(p.Add(a, v(u(l))+220)) = 2
	aI = m.G1
	J = aI + 384
	c = t
	d = -1
	g = 1
x:
	if c == 0 {
		goto f
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if aJ&1 != 0 {
		e = d
		f = g
		goto c
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if aK&128 != 0 {
		goto g
	}
	aL = i(*B(p.Add(a, v(u(c))+33)))
	if aL&4 != 0 {
		goto g
	}
	K = 0
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, K, i(18514324), 4))), base.Ui32(i(1))))
	aN = *I(p.Add(a, v(u(l0))+504))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 12, 4)))
	aP = Fn54492(m, c, aO, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514324), 4))), base.Ui32(i(1))))
	if aP != 0 {
		goto g
	}
	aS = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+64)) = aS
	Fn25222(m, l1, 1, 1034, 1316021, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	e = d
	f = 0
c:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	c = bF
	d = e
	g = f
	goto x
f:
	bG = *I(p.Add(a, v(u(l0))+504))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 220, 4))) = aH
	*I(p.Add(a, v(u(ad))+216)) = 9359917
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if ae != 0 {
		ag = ae
		goto y
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if af == 0 {
		goto e
	}
	ag = af
y:
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(6288), 4)))))
	if bH == 0 {
		goto e
	}
	bI = *I(p.Add(a, v(u(l0))+508))
	Fn24151(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto e
g:
	L = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = c
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	aV = Fn54278(m, c, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+504))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	if aV != 0 {
		goto z
	}
	O = 0
A:
	*I(p.Add(a, v(u(N))+16)) = aX&-5 | O
	w = *I(p.Add(a, v(u(l0))+504))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if P&4 != 0 {
		goto B
	}
	aY = *I(p.Add(a, v(u(w))+8))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 33, 1))))
	if aZ&4 == 0 {
		goto C
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	a1 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+16)) = a1
	Fn25222(m, a0, 1, 180, 466545, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
z:
	O = 4
	goto A
B:
	*I(p.Add(a, v(u(w))+16)) = P | 1
	Q = *I(p.Add(a, v(u(l0))+504))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	*I(p.Add(a, v(u(Q))+16)) = a5 | 96
	R = *I(p.Add(a, v(u(l0))+504))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	*I(p.Add(a, v(u(R))+16)) = a6 & -130945
	S = *I(p.Add(a, v(u(l0))+504))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	*I(p.Add(a, v(u(S))+16)) = a7 & -134217729
	n = *I(p.Add(a, v(u(l0))+504))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 2, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4))) = 5
	a9 = *I(p.Add(a, v(u(n))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 2, 4))) = T
	ba = *I(p.Add(a, v(u(n))+12))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 264, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18403132, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18403152, 4)))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, bb, bc)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = i(*B(p.Add(a, v(u(c))+33)))
	if bg&16 == 0 {
		goto D
	}
	bh = *I(p.Add(a, v(u(l0))+504))
	x = Fn58373(m, bh, b+108, b+104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if x != 10 {
		h = x
		goto h
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bj&512 == 0 {
		h = x
		goto h
	}
	V = 10
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if u(W) < u(d) {
		y = V
		goto l
	}
	bk = *I(p.Add(a, v(u(b))+104))
	if u(bk) < u(W-d) {
		y = V
		goto l
	}
	X = *I(p.Add(a, v(u(l0))+504))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	*I(p.Add(a, v(u(X))+16)) = bl | 134217728
	Y = 0
	*I(p.Add(a, v(u(b))+108)) = Y
	*I(p.Add(a, v(u(b))+104)) = Y
	bm = *I(p.Add(a, v(u(l0))+504))
	bn = Fn58373(m, bm, b+108, b+104)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	h = bn
h:
	if h == 12 {
		goto f
	}
	y = h
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if Z != 0 {
		ab = Z
		goto E
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if aa == 0 {
		goto F
	}
	ab = aa
E:
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(6288), 4)))))
	if bt != 0 {
		goto f
	}
F:
	if y == 10 {
		k = g
		goto G
	}
	bu = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+48)) = bu
	Fn25222(m, l1, 1, 1034, 1316021, b+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn53974(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = 0
G:
	bx = *I(p.Add(a, v(u(l0))+504))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 100, 4)))
	if c != bz {
		goto H
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	e = bA
	f = k
	goto c
C:
	a3 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(b))) = a3
	Fn25222(m, l1, 1, 159, 176310, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = d
	f = g
	goto c
D:
	bp = *I(p.Add(a, v(u(l0))+504))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	br = Fn58127(m, bp, c, bq, 1, b+108)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = br
	goto h
H:
	ac = *I(p.Add(a, v(u(c))+32))
	if ac&34816 != 0 {
		e = d
		f = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if o == d {
		e = d
		f = k
		goto c
	}
	if ac&4096 == 0 {
		goto m
	}
	if u(o) < u(d) {
		goto m
	}
	bB = *I(p.Add(a, v(u(b))+104))
	if u(o-d) <= u(bB) {
		e = d
		f = k
		goto c
	}
m:
	bC = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+36)) = o
	*I(p.Add(a, v(u(b))+32)) = bC
	Fn25222(m, l1, 1, 1034, 1114080, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn53974(m, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto k
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = 0
	goto t
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, d, Y, Z, e, C, c, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, D, ao, ap, E, aq, F, ar, G, l, as, n i
	var f, at, au, H, av, K, o, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, L, aG, aH, aI, N, aJ, O, P, aK, aL, Q, R, aM, q, aN i
	var aO, aP, h, S, aQ, aR, aS, aT, aU, aV, r, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, T, a6, a7, a8, a9, t, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, w, bj, V, bk, x, bl, bm, y, z, bn, bo, bp i
	var bq, br, bs, A, bt, bu, bv, bw, bx, by, s, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, W, bJ, g i
	var bK, bL j
	_, _, _, _, _ = aX, bl, bq, bD, bF
	X = m.G0
	d = X - 48
	m.G0 = d
	Fn52817(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	aa = *I(p.Add(a, v(u(C))+4))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 49, 1))))
	if ab&128 == 0 {
		goto p
	}
	if e == 3 {
		g = 131
		goto b
	}
i:
	W = 0
	Fn52818(m, c, W)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = W
b:
	m.G0 = d + 48
	return g
a:
	return 0
p:
	if l2 != 1 {
		goto c
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 500, 4)))
	bK = m.T0[ad].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if bK&34359738368 != 0 {
		goto c
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if af == 1 {
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if ag&4 == 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1640, 4)))
	if ah != 1 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17818748, 4)))
	aj = *I(p.Add(a, v(u(l1))+1072))
	ak = Fn44786(m, ai, aj, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(l1))+1024))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	D = 2
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an<<(uint(D)%32))), 17905329, 1))))
	if ao&D == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 1369079
	Fn52178(m, 1665, 0, d+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = 170
	goto b
c:
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if E != 1 {
		goto j
	}
	if 9 < u(e) {
		goto q
	}
	if i(1)<<(uint(e)%32)&568 != 0 {
		goto f
	}
q:
	if e == 40 {
		goto f
	}
	if e == 45 {
		goto f
	}
	if l2 != 1 {
		goto r
	}
	if e == 1 {
		goto s
	}
r:
	switch e + -7 {
	case 0, 3:
		goto f
	case 1, 2:
		goto j
	default:
	}
	if e == 2 {
		goto f
	}
j:
	F = *I(p.Add(a, v(u(l0))+504))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	G = 1
	*I(p.Add(a, v(u(F))+16)) = ar | G
	l = *I(p.Add(a, v(u(l0))+504))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = as & -9
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 196, 1))) = b(n)
	*I(p.Add(a, v(u(l))+48)) = n
	f = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 304, 1))) = b(n)
	*B(p.Add(a, v(u(f))+197)) = b(n)
	at = i(*B(p.Add(a, v(u(f))+228)))
	if at != G {
		K = f
		goto t
	}
	au = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+16)) = au&-97 | 64
	H = 0
	*I(p.Add(a, v(u(f))+232)) = H
	*B(p.Add(a, v(u(f))+228)) = b(H)
	av = *I(p.Add(a, v(u(l0))+504))
	K = av
t:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 324, 4)))
	switch aw + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
d:
	if l2 != 1 {
		goto w
	}
	P = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = P
	aK = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 116, 4))) = P
k:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4)))
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l0))+32))
	aM = m.G0
	q = aM - 16
	m.G0 = q
	Fn14679(m, l1, Q, R, q+8)
	a = m.M
	aN = i(*B(p.Add(a, v(u(c))+225)))
	if aN != 0 {
		goto l
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if aO&24 == 0 {
		goto l
	}
	Fn14679(m, l1, 1, R, q+8)
	a = m.M
l:
	aP = 1
	*B(p.Add(a, v(u(c))+225)) = b(aP)
	m.G0 = q + 16
	h = *I(p.Add(a, v(u(l0))+504))
	if l2 != 0 {
		goto h
	}
	S = 5
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 412, 1))))
	if aR != 0 {
		r = S
		goto m
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 281, 1))))
	if aS != 0 {
		r = S
		goto m
	}
	aT = *I(p.Add(a, v(u(c))+220))
	if aT != 3 {
		goto h
	}
	aU = *I(p.Add(a, v(u(h))+116))
	if aU != 5 {
		goto h
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if aV&24 == 0 {
		goto h
	}
	r = 2
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4))) = r
h:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	if aW == 5 {
		goto n
	}
	if e != 32 {
		goto g
	}
	aX = 0
	aY = *I(p.Add(a, k[74]))
	aZ = *I(p.Add(a, k[75]))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, l1, aY)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if a2 != 1 {
		goto g
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if a3&8 == 0 {
		goto g
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6329, 1))))
	if a4 == 0 {
		goto g
	}
	a5 = *I(p.Add(a, v(u(l0))+504))
	T = Fn58093(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if T == 10 {
		goto g
	}
	a7 = Fn52799(m, T, 0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = a7
	goto b
f:
	Fn52877(m, l1, 1, 1836, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	g = 165
	goto b
s:
	Fn52877(m, l1, 1, 1874, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = 187
	goto b
x:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 1083040, 518332, 18997)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn52819(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 1))) = b(bh)
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	w = bi + -1
	*I(p.Add(a, v(u(c))+280)) = w
	bj = i(*B(p.Add(a, v(u(c))+239)))
	if bj != 1 {
		y = w
		goto o
	}
	V = *I(p.Add(a, v(u(c))+264))
	if V == 0 {
		goto A
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6321, 1))))
	if bk != 0 {
		y = w
		goto o
	}
A:
	x = 0
	*B(p.Add(a, v(u(c))+239)) = b(x)
	*I(p.Add(a, v(u(c))+240)) = x
	bl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, x, i(18426988), 4))), base.Ui32(i(1))))
	bm = *I(p.Add(a, v(u(c))+280))
	y = bm
o:
	if y != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4))) = 0
	z = *I(p.Add(a, v(u(l0))+504))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	*I(p.Add(a, v(u(z))+16)) = bn & -17
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if bo&24 != 0 {
		goto B
	}
	bp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(bp) < 2 {
		goto e
	}
	bq = Fn53021(m, z, l1, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
e:
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	g = 0
	goto b
v:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if aF == 0 {
		goto d
	}
	if l2 == 2 {
		N = o
		goto C
	}
	L = *I(p.Add(a, v(u(c))+264))
	if L == 0 {
		goto d
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(6288), 4)))))
	if aG == 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(l0))+504))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	N = aI
C:
	Fn58471(m, N, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+448))
	if O == 0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+448)) = O + -1
	goto d
u:
	if l2 != 0 {
		goto d
	}
	if E != 0 {
		goto d
	}
	if e != 49 {
		goto d
	}
	ax = i(*B(p.Add(a, v(u(o))+49)))
	if ax&32 == 0 {
		goto D
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	az = *I(p.Add(a, v(u(l0))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aB
	Fn52877(m, ay, 2, 1814, d+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = 155
	goto b
D:
	Fn58466(m, o, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	*I(p.Add(a, v(u(c))+448)) = aE + 1
	goto k
w:
	if l2 == 2 {
		goto z
	}
	goto k
n:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 1))) = b(t)
	ba = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = ba + t
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(t) < u(bb) {
		goto i
	}
	bc = *I(p.Add(a, v(u(l0))+504))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 116, 4)))
	if bd != 5 {
		goto E
	}
	be = *I(p.Add(a, v(u(l0))+544))
	if be == 5 {
		goto i
	}
E:
	bf = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+428)) = bf + 1
	goto i
g:
	a9 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+284)) = a9 + 1
	goto n
B:
	bs = *I(p.Add(a, v(u(c))+220))
	if 1 < bs {
		goto e
	}
	A = *I(p.Add(a, v(u(c))+72))
	if A == 1 {
		goto x
	}
	if A == 0 {
		goto e
	}
	if A&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = 19159
	*I(p.Add(a, v(u(d))+40)) = 518332
	bL = *J(p.Add(a, v(u(d))+40))
	*J(p.Add(a, v(u(d))+8)) = bL
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, bt+440, d+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, k[76]))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 64, 4)))
	Fn57913(m, bw, c+72, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = 0
	s = *I(p.Add(a, k[76]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(440), 4))), u(by))
	bz = base.AtomicLoad32_8u(m, s, i(468))
	if bz != 1 {
		goto e
	}
	bA = 0
	base.AtomicStore32_8(m, s, i(468), bA)
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 444, 4)))
	Fn57688(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	bE = *I(p.Add(a, k[77]))
	*I(p.Add(a, k[77])) = bE + 1
	goto e
}
func Fn58043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bZ, e, aR, c, aS, aT, b0, n, z, aa, b1, aU, aV, b2, b3, aW i
	var ab, aX, b4, b5, ac, aY, b6, b7, b8, b9, ad, aZ, ca, cb, a0, a1 i
	var A, a2, a3, C, h, cc, cd, ce, a4, cf, a5, cg, a6, ch, D, ae i
	var ci, cj, a7, a8, ck, cl, a9, ba, cm, E, af, cn, co, bb, F, ag i
	var bc, bd, cp, ah, be, ai, aj, ak, al, am, k, cq, bf, cr, cs, ct i
	var cu, bg, cv, bh, cw, bi, cx, G, an, cy, cz, bj, bk, cA, cB, bl i
	var bm, cC, K, ao, cD, cE, bn, L, ap, aq, ar, q, as, r, bo, cF i
	var s, cG, cH, l, cI, o, cJ, cK, cL, bp, cM, bq, cN, br, cO, N i
	var at, cP, cQ, bs, bt, cR, cS, bu, bv, cT, O, au, cU, cV, bw, P i
	var av, cW, d, bx, cX, aw, by, f, bz, cY, cZ, c0, t, c1, ax, bA i
	var bB, ay, c2, c3, az, aA, Q, c4, c5, bC, c6, c7, c8, aB, c9, da i
	var R, db, dc, dd, de, df, dg, dh, S, di, T, dj, dk, dl, dm, dn i
	var do, dp, dq, dr, ds, dt, bD, aC, du, w, V, W, X, bE, dv, aD i
	var bF, aE, aF, aG, bG, bH, bI, x, dw, dx, aH, bJ, aI, dy, dz, aJ i
	var aK, aL, dA, dB, dC, dD, Y, dE, bK, dF, dG, dH, dI, dJ, dK, dL i
	var dM, dN, dO, dP, dQ, dR, bL, bM, dS, aM, dT, dU, dV, dW, bN i
	var aN, y, dX, bO, dY, g, bP, bQ, bR, bS, bT, bU, bV, aO, dZ, bW j
	var d0, aP, Z, aQ, bX, d1, d2, d3, bY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, df, dj, dl, dn, dp, ds, dB, dF, dH, dK, dQ, dT, dV
	bZ = m.G0
	e = bZ - 160
	m.G0 = e
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if aR == 0 {
		goto v
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c == 0 {
		goto w
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if aS == 0 {
		goto x
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	b0 = *I(p.Add(a, v(u(l1))+36))
	if aT != b0 {
		goto y
	}
	n = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = n
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aU = *I(p.Add(a, v(u(l1))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 320, 4)))
	if aV == n {
		A = n
		goto c
	}
	b2 = *I(p.Add(a, v(u(l1))+36))
	if aU == b2 {
		A = n
		goto c
	}
	b3 = i(*H(p.Add(a, v(u(l1))+8)))
	aW = b3 & 1023
	if aW == 0 {
		A = n
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 52, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	b4 = *I(p.Add(a, v(u(l1))+44))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 60, 4)))
	ac = 0
z:
	if aX == 0 {
		goto j
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b5+ac*12)), 0, 4)))
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 2))))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	b8 = *I(p.Add(a, v(u(ab))+4))
	b9 = *I(p.Add(a, v(u(aY))+4))
	ad = b8
	aZ = aX
A:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cb = Fn53905(m, ca, b6&1023, base.B2i32(b9&8192 != 0))
	a = m.M
	if cb == 0 {
		goto B
	}
	a2 = 1
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(a2)
	a3 = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	if C == a3 {
		bc = a3
		goto D
	}
	h = *I(p.Add(a, v(u(c))+100))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 64, 4)))
	a4 = ce + cc*24
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
	if cf&64 == 0 {
		goto E
	}
	a5 = -1
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	a6 = cg & 1023
	if a6 == 0 {
		F = a5
		goto d
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	D = ch
	ae = 0
F:
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 2))))
	if ci&4095 != 0 {
		goto k
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if cj != a4 {
		goto k
	}
	ag = ae
l:
	bc = ag
D:
	bd = i(*H(p.Add(a, v(u(l1))+8)))
	if bd&1023 != 0 {
		goto G
	}
	bH = n
	bI = C
	bX = 0
	x = 0
H:
	if bI == 0 {
		goto m
	}
	dw = i(*B(p.Add(a, u(l4))))
	if dw != 1 {
		goto m
	}
	dx = i(*B(p.Add(a, v(u(c))+49)))
	if dx&2 == 0 {
		goto I
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	d1 = j(*U(p.Add(a, v(u(aH))+28)))
	if v(base.I64_extend_i32_u(bJ)+8) <= v(d1) {
		aJ = aH
		aK = bJ
		goto n
	}
	aI = Fn59052(m, l2, 8)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if aI != 0 {
		goto J
	}
	aL = 0
K:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	dB = Fn54762(m, c, aL)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	d2 = Fn54804(m, c, dA+x*96, aL)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bL = x + 1
	bY = d2
L:
	bM = 0
	Fn54758(m, l3, c, bY, bM, bM)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aM = bL
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = aM
	bN = aM
N:
	m.G0 = e + 160
	return bN
b:
	bN = -1
	goto N
O:
	dV = Fn59015(m, R)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
P:
	dT = Fn59015(m, S)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
m:
	aM = x
	goto M
Q:
	dQ = Fn59015(m, Y)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
y:
	Fn58989(m, 414805, 506572, 486)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn58989(m, 37170, 506572, 478)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 418209, 506572, 477)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 434337, 506572, 476)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = A
	goto C
R:
	A = 0
	goto c
j:
	a1 = ac + 1
	if a1 != aW {
		ac = a1
		goto z
	}
	goto R
B:
	a0 = aZ + -1
	if a0 != 0 {
		ad = ad + b7
		aZ = a0
		goto A
	}
	goto j
S:
	ag = af
	goto l
d:
	ag = F
	goto l
E:
	a8 = -1
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 47, 1))))
	if cl&4 != 0 {
		goto T
	}
	a9 = 10
U:
	ba = i(u(ck)>>(uint(a9)%32)) & 1023
	if ba == 0 {
		F = a8
		goto d
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	E = cm
	af = 0
V:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if a4 != cn {
		goto W
	}
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 2))))
	if co&4095 == 0 {
		goto S
	}
W:
	bb = af + 1
	if ba != bb {
		E = E + 12
		af = bb
		goto V
	}
	F = a8
	goto d
k:
	a7 = ae + 1
	if a6 != a7 {
		D = D + 12
		ae = a7
		goto F
	}
	F = a5
	goto d
T:
	a9 = 20
	goto U
G:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ah = 0
	be = bd
	ai = cp
	aj = ah
	ak = C
	aN = 0
	al = ah
	am = ah
X:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 100, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 60, 4)))
	bf = am * 12
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq+bf)), 0, 4)))
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u(cr)), 12, 2))))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 64, 4)))
	bg = cu + cs&1023*24
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 1))))
	if cv&64 == 0 {
		goto Y
	}
	bh = -1
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	bi = cw & 1023
	if bi == 0 {
		L = bh
		goto e
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	G = cx
	an = 0
Z:
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 2))))
	if cy&4095 != 0 {
		goto o
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if cz != bg {
		goto o
	}
	ap = an
p:
	if ai != 0 {
		goto aa
	}
	aD = be
	bF = 0
	aE = aj
	aF = ak
	aQ = aN
	aG = al
ab:
	bG = am + 1
	if u(bG) < u(aD&1023) {
		be = aD
		ai = bF
		aj = aE
		ak = aF
		aN = aQ
		al = aG
		am = bG
		goto X
	}
	bH = aE
	bI = aF
	bX = aQ
	x = aG
	goto H
ac:
	ap = ao
	goto p
e:
	ap = L
	goto p
Y:
	bk = -1
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 47, 1))))
	if cB&4 != 0 {
		goto ad
	}
	bl = 10
ae:
	bm = i(u(cA)>>(uint(bl)%32)) & 1023
	if bm == 0 {
		L = bk
		goto e
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	K = cC
	ao = 0
af:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bg != cD {
		goto ag
	}
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 2))))
	if cE&4095 == 0 {
		goto ac
	}
ag:
	bn = ao + 1
	if bm != bn {
		K = K + 12
		ao = bn
		goto af
	}
	L = bk
	goto e
o:
	bj = an + 1
	if bi != bj {
		G = G + 12
		an = bj
		goto Z
	}
	L = bh
	goto e
ad:
	bl = 20
	goto ae
aa:
	aq = 28
	ar = ai
	q = aj
	as = ak
	y = aN
	r = al
	bo = 0
ah:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	s = cF + aq
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+13)), 0, 1))))
	if cG&32 != 0 {
		w = ar
		V = q
		W = as
		Z = y
		X = r
		goto h
	}
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-28)), 0, 2))))
	if cH != ap {
		w = ar
		V = q
		W = as
		Z = y
		X = r
		goto h
	}
	l = *I(p.Add(a, v(u(c))+100))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 60, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(cI+bf)), 0, 4)))
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 2))))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 64, 4)))
	bp = cL + cJ&1023*24
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if cM&64 == 0 {
		goto ai
	}
	bq = -1
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	br = cN & 1023
	if br == 0 {
		P = bq
		goto f
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	N = cO
	at = 0
aj:
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+8)), 0, 2))))
	if cP&4095 != 0 {
		goto q
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if cQ != bp {
		goto q
	}
	av = at
r:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	d = cW + r*96
	bx = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = bx
	*I(p.Add(a, u(d))) = av & 65535
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = dX
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4))) = cX
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 8))) = bO
	*B(p.Add(a, v(u(d))+32)) = b(bx)
	aw = d + 28
	by = *I(p.Add(a, v(u(o))+4))
	f = base.I32_wrap_i64(bO)
	if f != -1 {
		goto ak
	}
	if by&256 == 0 {
		goto s
	}
	goto b
al:
	dv = i(*H(p.Add(a, v(u(l1))+8)))
	aD = dv
	bF = w
	aE = V
	aF = W
	aQ = Z
	aG = X
	goto ab
h:
	bE = bo + 1
	if u(bE) < u(w) {
		aq = aq + 96
		ar = w
		q = V
		as = W
		y = Z
		r = X
		bo = bE
		goto ah
	}
	goto al
am:
	av = au
	goto r
f:
	av = P
	goto r
ai:
	bt = -1
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 47, 1))))
	if cS&4 != 0 {
		goto an
	}
	bu = 10
ao:
	bv = i(u(cR)>>(uint(bu)%32)) & 1023
	if bv == 0 {
		P = bt
		goto f
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	O = cT
	au = 0
ap:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if bp != cU {
		goto aq
	}
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+8)), 0, 2))))
	if cV&4095 == 0 {
		goto am
	}
aq:
	bw = au + 1
	if bv != bw {
		O = O + 12
		au = bw
		goto ap
	}
	P = bt
	goto f
q:
	bs = at + 1
	if br != bs {
		N = N + 12
		at = bs
		goto aj
	}
	P = bq
	goto f
an:
	bu = 20
	goto ao
s:
	t = Fn58062(m, o)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if u(t) <= u(f) {
		goto ar
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4)))
	bB = (t + 7) & -8
	dY = j(*U(p.Add(a, v(u(ax))+28)))
	if v(base.I64_extend_i32_u(bA)+base.I64_extend_i32_u(bB)) <= v(dY) {
		az = ax
		aA = bA
		goto t
	}
	ay = Fn59052(m, l2, t)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if ay != 0 {
		goto as
	}
	Q = 0
at:
	if f == 0 {
		goto au
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	base.MemoryCopy(m, Q, c4, f)
au:
	c5 = i(*B(p.Add(a, v(u(o))+11)))
	bC = base.I32_rem_u_s(c5&31, i(5))
	if bC != 1 {
		goto av
	}
	c6 = *I(p.Add(a, v(u(o))+4))
	if c6&2147418112 == 4128768 {
		goto b
	}
av:
	Fn58083(m, bC, Q+f, t-f)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = t
	c8 = 0
	*B(p.Add(a, v(u(d))+32)) = b(c8)
	*I(p.Add(a, v(u(d))+28)) = Q
ar:
	aB = *I(p.Add(a, v(u(c))+320))
	if aB == 0 {
		aC = q
		aP = y
		goto i
	}
	c9 = i(*H(p.Add(a, u(d))))
	if c9 != bc {
		aC = q
		aP = y
		goto i
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8)))
	bP = 56
	bQ = 65280
	bR = 40
	bS = 16711680
	bT = 24
	bU = 4278190080
	bV = 8
	aO = g<<(uint(bP)%64) | g&bQ<<(uint(bR)%64) | (g&bS<<(uint(bT)%64) | g&bU<<(uint(bV)%64)) | (j(v(g)>>(uint(bV)%64))&bU | j(v(g)>>(uint(bT)%64))&bS | (j(v(g)>>(uint(bR)%64))&bQ | j(v(g)>>(uint(bP)%64))))
	if aO != 0 {
		goto aw
	}
	R = Fn52838(m, e+8, 1, 12779)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150416
	dc = Fn9639(m, R+4, 1081785, 32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto ax
	}
	goto O
ak:
	bz = *I(p.Add(a, v(u(o))+8))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cZ = Fn54296(m, by, i(u(bz)>>24)&31, i(u(bz)>>8)&65535, f, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if u(cZ) < u(f) {
		goto b
	}
	goto s
a:
	return 0
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 4))) = aA + bB
	Q = az + aA
	goto at
as:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	az = ay
	aA = c3
	goto t
i:
	du = *I(p.Add(a, v(u(aa))+24))
	w = du
	V = aC
	W = aB
	Z = aP
	X = r + 1
	goto h
aw:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 44, 4)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(dh)), 280, 8)))
	if v(bW) <= v(aO) {
		goto ay
	}
	S = Fn52838(m, e+8, 1, 12780)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 11150416
	T = S + 4
	dj = Fn9639(m, T, 1518168, 31)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto g
	}
	dl = Fn8127(m, T, bW+-1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto g
	}
	dn = Fn9639(m, T, 1523956, 11)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto g
	}
	dp = Fn54262(m, T, c+20)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto g
	}
	goto P
ax:
	de = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	df = Fn59015(m, R)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
ay:
	bD = 1
	*B(p.Add(a, u(l4))) = b(bD)
	aC = bD
	aP = aO
	goto i
g:
	dr = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ds = Fn59015(m, S)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto a
I:
	if bH&1 != 0 {
		bL = x
		bY = bX
		goto L
	}
	Y = Fn52838(m, e+8, 1, 12781)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150416
	bK = Y + 4
	dF = Fn9639(m, bK, 1523522, 67)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto u
	}
	dH = Fn54262(m, bK, c+20)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto u
	}
	goto Q
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4))) = aK + 8
	aL = aJ + aK
	goto K
J:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 4)))
	aJ = aI
	aK = dz
	goto n
u:
	dJ = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dK = Fn59015(m, Y)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	{
		m.ExcTag = u(dJ)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto a
}
func Fn59560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, bd, b, F, n, be, x, bf, G, bg, ab, ac, g, y, bh, bi i
	var ad, ae, d, h, bj, bk, af, ag, K, ah, ai, aj, ak, al, am, L i
	var an, ao, ap, aq, ar, as, at, N, au, av, aw, ax, ay, az, O, aA i
	var aB, aC, aD, aE, aF, P, bl, bm, o, bn, bo, aG, aH, bp, aI, aJ i
	var aK, bq, br, Q, bs, R, aL, aM, z, bt, bu, bv, S, T, A, bw i
	var aN, U, bx, by, aO, bz, bA, bB, aP, bC, V, B, C, D, aQ, bD i
	var aR, bE, aS, q, r, W, aT, bF, aU, bG, s, aV, X, aW, bH, bI i
	var c, t, aX, Y, bJ, aY, bK, bL, bM, aZ, bN, Z, bO, k, w, bP i
	var bQ, bR, bS, a0, bT, E, a1, aa, l, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd i
	var e, ce, cf, cg, ch j
	_, _, _ = b0, b3, b6
	f = 0
	bd = m.G0
	b = bd - 192
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l1
	e = 0
	*J(p.Add(a, v(u(l0))+136)) = e
	F = 11255756
	*I(p.Add(a, v(u(l0))+132)) = F
	*I(p.Add(a, v(u(l0))+128)) = f
	*J(p.Add(a, v(u(l0))+120)) = e
	n = 11255816
	*I(p.Add(a, v(u(l0))+116)) = n
	*J(p.Add(a, v(u(l0))+108)) = e
	*I(p.Add(a, v(u(l0))+104)) = F
	*I(p.Add(a, v(u(l0))+100)) = f
	*J(p.Add(a, v(u(l0))+92)) = e
	*I(p.Add(a, v(u(l0))+88)) = n
	*I(p.Add(a, v(u(l0))+84)) = f
	*J(p.Add(a, v(u(l0))+76)) = e
	*I(p.Add(a, v(u(l0))+72)) = n
	*J(p.Add(a, v(u(l0))+64)) = e
	*I(p.Add(a, v(u(l0))+60)) = F
	*I(p.Add(a, v(u(l0))+56)) = f
	*J(p.Add(a, v(u(l0))+48)) = e
	*I(p.Add(a, v(u(l0))+44)) = n
	*I(p.Add(a, v(u(l0))+40)) = f
	*J(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+28)) = n
	*I(p.Add(a, v(u(l0))+24)) = f
	*J(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+12)) = n
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, u(l0))) = e
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f < be {
		goto j
	}
	x = Fn60469(m, l1, 140454, 0, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4))) = x
	G = -1
	bg = *I(p.Add(a, u(l2)))
	if 0 < bg {
		g = G
		goto d
	}
	if x != 0 {
		goto q
	}
	*I(p.Add(a, u(l2))) = 1
	g = G
d:
	y = Fn60469(m, l1, 111612, 0, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+172)) = y
	bi = *I(p.Add(a, u(l2)))
	if 0 < bi {
		goto f
	}
	if y != 0 {
		goto r
	}
	*I(p.Add(a, u(l2))) = 1
	d = -1
k:
	h = Fn60471(m, l1, 392301, 0, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *I(p.Add(a, u(l2)))
	if 0 < bk {
		goto f
	}
	af = 1
	if h == 0 {
		P = af
		goto l
	}
	ag = 11255488
	if h == ag {
		goto m
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	ah = i(*H(p.Add(a, base.MemoryEA(m, 11255488, 0, 2))))
	if K == ah {
		goto s
	}
	ap = K
	aq = ah
t:
	ar = 65535
	as = ap&ar - aq&ar
u:
	if as == 0 {
		P = af
		goto l
	}
	at = 11255510
	if h == at {
		goto n
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	au = i(*H(p.Add(a, base.MemoryEA(m, 11255510, 0, 2))))
	if N == au {
		goto v
	}
	aC = N
	aD = au
w:
	aE = 65535
	aF = aC&aE - aD&aE
x:
	if aF != 0 {
		goto y
	}
	P = 2
l:
	*I(p.Add(a, v(u(l0))+4)) = P
y:
	bl = Fn60471(m, l1, 311492, 0, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = bl
	o = Fn60469(m, l1, 538467, 0, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+168)) = o
	bo = *I(p.Add(a, u(l2)))
	if 0 < bo {
		goto z
	}
	*I(p.Add(a, v(u(b))+164)) = 0
	aG = b + 164
	if l2 == 0 {
		goto A
	}
	aH = 0
	bp = *I(p.Add(a, u(l2)))
	if aH < bp {
		z = aH
		goto o
	}
	if o != 0 {
		goto B
	}
	aM = 1
C:
	*I(p.Add(a, u(l2))) = aM
A:
	z = 0
o:
	bt = Fn60051(m, 24479, 24480, 0, 4, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto g
	}
	*I(p.Add(a, u(l0))) = bt
	base.MemoryFill(m, b+52, i(0), i(112))
	*I(p.Add(a, v(u(b))+44)) = -1
	*J(p.Add(a, v(u(b))+36)) = 0
	*I(p.Add(a, v(u(b))+32)) = 11533112
	Fn60468(m, l1, 96854, b+52, b+32, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto h
	}
	S = b + 16
	T = b + 32
	A = 0
	bw = *I(p.Add(a, u(l2)))
	if A < bw {
		B = A
		C = A
		D = A
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	U = aN & 268435455
	switch i(u(aN)>>28) + -8 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	*I(p.Add(a, u(l2))) = 17
F:
	V = 0
	B = V
	C = V
	D = V
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = D
	*I(p.Add(a, v(u(S))+4)) = C
	*I(p.Add(a, u(S))) = B
	aQ = 0
	bD = *I(p.Add(a, u(l2)))
	if aQ < bD {
		goto p
	}
	aR = *I(p.Add(a, v(u(b))+24))
	bE = *I(p.Add(a, v(u(b))+20))
	aS = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+36))
	r = aQ
G:
	if aR <= r {
		goto H
	}
	if aS == 0 {
		goto I
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS+r<<1)), 0, 2))))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if W < aT {
		aU = W
		goto J
	}
	bF = *I(p.Add(a, v(u(q))+28))
	aU = W - aT + bF
J:
	s = aU | 1610612736
K:
	aV = b + 12
	if s&-268435456 != 1610612736 {
		goto L
	}
	X = s & 268435455
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if aW <= X {
		goto M
	}
	bH = *I(p.Add(a, v(u(q))+24))
	c = bH + X<<1
N:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if t&64512 == 56320 {
		goto O
	}
	if t == 0 {
		aY = c
		goto P
	}
	aX = c
Q:
	Y = aX + 2
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	if bJ != 0 {
		aX = Y
		goto Q
	}
	aY = Y
P:
	k = c
	w = (aY - c) >> 1
c:
	if aV == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = w
R:
	if k != 0 {
		goto S
	}
	*I(p.Add(a, u(l2))) = 17
S:
	bP = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4))) = k
	*I(p.Add(a, v(u(b))+180)) = r
	bQ = *I(p.Add(a, v(u(b))+184))
	*I(p.Add(a, v(u(b))+8)) = bQ
	bR = *I(p.Add(a, v(u(b))+180))
	*I(p.Add(a, v(u(b))+4)) = bR
	Fn60059(m, b+188, bP, b+8, b+4, 5, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto h
	}
	a0 = 1
	bT = *I(p.Add(a, u(l2)))
	if bT < a0 {
		r = r + a0
		goto G
	}
p:
	Fn60451(m, b+52, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto T
	}
z:
	if o == 0 {
		goto f
	}
	Fn60451(m, o, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto U
	}
f:
	if y == 0 {
		goto V
	}
	Fn60451(m, y, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto W
	}
V:
	if x == 0 {
		goto j
	}
	Fn60451(m, x, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto X
	}
j:
	m.G0 = b + 192
	return l0
a:
	return 0
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	if ab&-268435456 != 1879048192 {
		*I(p.Add(a, u(l2))) = 17
		g = G
		goto d
	}
	ac = 4
	g = ab << (uint(ac) % 32) >> (uint(ac) % 32)
	goto d
e:
	b5 = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = Fn59340(m, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
r:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	if ad&-268435456 != 1879048192 {
		*I(p.Add(a, u(l2))) = 17
		d = -1
		goto k
	}
	ae = 4
	d = ad << (uint(ae) % 32) >> (uint(ae) % 32)
	goto k
b:
	b2 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = Fn59340(m, b+172)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto e
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto e
m:
	as = 0
	goto u
s:
	ai = ag
	aj = K
	ak = h
Y:
	if aj&65535 == 0 {
		goto m
	}
	al = 2
	am = ak + al
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	an = ai + al
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if L == ao {
		ai = an
		aj = L
		ak = am
		goto Y
	}
	ap = L
	aq = ao
	goto t
n:
	aF = 0
	goto x
v:
	av = at
	aw = N
	ax = h
Z:
	if aw&65535 == 0 {
		goto n
	}
	ay = 2
	az = ax + ay
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	aA = av + ay
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if O == aB {
		av = aA
		aw = O
		ax = az
		goto Z
	}
	aC = O
	aD = aB
	goto w
g:
	bZ = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = Fn59340(m, b+168)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto b
B:
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4)))
	if aJ&-268435456 != -536870912 {
		R = aI
		aL = aI
		goto aa
	}
	aK = aJ & 268435455
	if aK != 0 {
		goto ab
	}
	Q = 11533096
ac:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = Q + 4
	aL = bs
aa:
	if aG == 0 {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aL
ad:
	if R != 0 {
		z = R
		goto o
	}
	aM = 17
	goto C
ab:
	bq = *I(p.Add(a, v(u(o))+4))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 24, 4)))
	Q = br + aK<<2
	goto ac
h:
	bW = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60451(m, b+52, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto ae
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto g
E:
	bA = *I(p.Add(a, v(u(T))+4))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	aP = bB + U<<1
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	B = aP + 2
	C = 0
	D = bC
	goto i
D:
	if U == 0 {
		goto F
	}
	bx = *I(p.Add(a, v(u(T))+4))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	aO = by + U<<2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	B = 0
	C = aO + 4
	D = bz
	goto i
H:
	E = 4
	*I(p.Add(a, v(u(l0))+140)) = E
	*I(p.Add(a, v(u(l0))+128)) = E
	*I(p.Add(a, v(u(l0))+96)) = d
	*I(p.Add(a, v(u(l0))+80)) = g
	*I(p.Add(a, v(u(l0))+52)) = d
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	*I(p.Add(a, v(u(l0))+16)) = z
	a1 = 1
	*I(p.Add(a, v(u(l0))+124)) = d << (uint(a1) % 32)
	aa = 2
	l = d << (uint(aa) % 32)
	*I(p.Add(a, v(u(l0))+112)) = l
	*I(p.Add(a, v(u(l0))+100)) = l
	*I(p.Add(a, v(u(l0))+84)) = l
	*I(p.Add(a, v(u(l0))+68)) = l
	*I(p.Add(a, v(u(l0))+56)) = l
	*I(p.Add(a, v(u(l0))+40)) = l
	a2 = aR + a1
	*I(p.Add(a, v(u(l0))+20)) = a2
	a3 = z + a2*g<<(uint(aa)%32)
	*I(p.Add(a, v(u(l0))+32)) = a3
	a4 = g * d << (uint(E) % 32)
	a5 = a3 + a4
	*I(p.Add(a, v(u(l0))+48)) = a5
	a6 = l * d << (uint(aa) % 32)
	a7 = a5 + a6
	*I(p.Add(a, v(u(l0))+64)) = a7
	a8 = d << (uint(E) % 32)
	a9 = a7 + a8
	*I(p.Add(a, v(u(l0))+76)) = a9
	ba = a9 + a4
	*I(p.Add(a, v(u(l0))+92)) = ba
	bb = ba + a6
	*I(p.Add(a, v(u(l0))+108)) = bb
	bc = bb + a8
	*I(p.Add(a, v(u(l0))+120)) = bc
	*I(p.Add(a, v(u(l0))+136)) = bc + d<<5
	goto p
I:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bE+r<<2)), 0, 4)))
	s = bG
	goto K
L:
	aZ = 0
	if 268435455 < u(s) {
		k = aZ
		w = aZ
		goto c
	}
	if s != 0 {
		goto af
	}
	Z = 11533088
ag:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	k = Z + 4
	w = bO
	goto c
M:
	bI = *I(p.Add(a, v(u(q))+8))
	c = bI + (X-aW)<<1
	goto N
O:
	if !(57326 < u(t)) {
		k = c + 2
		w = t & 1023
		goto c
	}
	if !(57342 < u(t)) {
		bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
		k = c + 4
		w = t<<16 | bK + 537985024
		goto c
	}
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	k = c + 6
	w = bL<<16 | bM
	goto c
af:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Z = bN + s<<2
	goto ag
T:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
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
}
func Fn60837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, R, S, ap, aq, ar, d, q, T, as, t, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, V, aJ, W, X i
	var aK, e, aL, aM, w, Y, aN, x, Z, g, aa, y, aO, aP, aQ, ab i
	var l, aR, z, A, aS, aT, C, ac, r, ad, D, ae, E, aU, F, G i
	var aV, K, L, aW, aX, aY, aZ, a0, a1, a2, a3, a4, af, a5, a6, ag i
	var f, a7, n, ah, N, a8, a9, ba, bb, ai, O, bc, bd, be, bf, s i
	var bg, P, aj, ak, o, al, Q, am, bh, bi, bj, an j
	_, _, _, _, _, _ = ay, aD, aY, a1, a3, ba
	ao = m.G0
	c = ao - 18560
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 152, 8)))
	P = -1
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(S)), 304, 4))))
	if v(aj) < 64 {
		goto i
	}
	ak = P
j:
	if bg != ak {
		goto k
	}
	s = 0
b:
	m.G0 = c + 18560
	return s
k:
	switch l1 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		s = 131
		goto b
	}
i:
	ak = P<<(uint(aj)%64) ^ P
	goto j
m:
	ar = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = o
	al = -1
	*J(p.Add(a, v(u(c))+72)) = al
	*J(p.Add(a, v(u(c))+64)) = o
	*J(p.Add(a, v(u(c))+56)) = 9223372036854775807
	*J(p.Add(a, v(u(c))+48)) = al
	base.MemoryFill(m, c+104, i(0), i(100))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4))) = 0
	*J(p.Add(a, v(u(c))+728)) = 0
	*J(p.Add(a, v(u(c))+204)) = 72057594037928960
	base.MemoryFill(m, c+212, i(0), i(514))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 740, 4))) = 52
	base.MemoryFill(m, c+744, i(0), i(56))
	base.MemoryFill(m, c+824, i(0), i(52))
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+896)), 0, 8))) = Q
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 1))) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 1))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 920, 4))) = q
	*B(p.Add(a, v(u(c))+884)) = b(q)
	*J(p.Add(a, v(u(c))+876)) = 4294967295
	*J(p.Add(a, v(u(c))+888)) = Q
	*J(p.Add(a, v(u(c))+908)) = Q
	base.MemoryFill(m, c+928, i(0), i(17632))
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4316, 4))) = T
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4320, 4)))
	*I(p.Add(a, v(u(d))+v(k[78]))) = 36571
	t = *I(p.Add(a, v(u(d))+v(k[65])))
	if t == T {
		goto n
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 108, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(3300), 4))), u(av))
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6096, 4))) = 0
	base.MemoryFill(m, c+40, i(0), i(18512))
	am = -1
	*J(p.Add(a, v(u(c))+72)) = am
	*J(p.Add(a, v(u(c))+48)) = am
	ax = 1
	*B(p.Add(a, v(u(c))+211)) = b(ax)
	*I(p.Add(a, v(u(c))+168)) = 16
	*J(p.Add(a, v(u(c))+160)) = 1125865547366392
	*J(p.Add(a, v(u(c))+152)) = 520192
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18552, 4))) = 35970
	*J(p.Add(a, v(u(c))+56)) = 9223372036854775807
	*J(p.Add(a, v(u(c))+736)) = 86234939392
	*J(p.Add(a, v(u(c))+200)) = 4398051000384
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 14887500, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 14887536, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i) i)(m, d, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = bh
	aD = 0
	aE = *I(p.Add(a, k[79]))
	aF = *I(p.Add(a, k[80]))
	aG = m.T0[aF].(func(*base.Module, i, i) i)(m, d, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+732)) = 17820760
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18556, 4))) = aI
	V = Fn60832(m, l0, d, c+32, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = 0
	X = base.B2i32(V != W)
	if V == W {
		goto e
	}
	aK = i(*B(p.Add(a, v(u(c))+212)))
	if aK&1 == 0 {
		goto e
	}
	e = Fn9626(m, c+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	Y = Fn64572(m, aM, 65536, w, w)
	a = m.M
	if Y == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 2
o:
	aN = *I(p.Add(a, u(e)))
	x = 0
	Z = Fn64572(m, aN, 2, x, x)
	a = m.M
	if Z == x {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 10755
p:
	g = 25
q:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[81]))), 0, 1))))
	if aa == 47 {
		goto f
	}
	if aa == 92 {
		goto f
	}
	g = g + -1
	goto q
l:
	ap = Fn61103(m, R)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		s = ap
		goto b
	}
a:
	return 0
c:
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 252, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i) i)(m, l0, 8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+v(k[78]))) = as
	ai = 0
	*I(p.Add(a, v(u(d))+v(k[66]))) = ai
	O = *I(p.Add(a, v(u(d))+v(k[65])))
	if O == ai {
		goto r
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 108, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, O)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(3300), 4))), u(be))
r:
	*I(p.Add(a, v(u(d))+v(k[67]))) = 0
	s = N
	goto b
e:
	N = X
	goto c
f:
	y = 0
	if g != 0 {
		l = y
		goto d
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[82]))), 0, 1))))
	if aO != 112 {
		l = y
		goto d
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[83]))), 0, 1))))
	if aP != 108 {
		l = y
		goto d
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[84]))), 0, 1))))
	if aQ == 95 {
		goto s
	}
	ab = 0
t:
	l = ab
d:
	if l == 0 {
		goto g
	}
	aR = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, aR, 512, z, z)
	a = m.M
	if A == z {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l
	aS = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aS
g:
	aT = *I(p.Add(a, u(e)))
	C = 0
	ac = Fn64572(m, aT, 128, C, C)
	a = m.M
	if ac == C {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 1334
u:
	r = 40
v:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[85]))), 0, 1))))
	if ad == 47 {
		goto h
	}
	if ad == 92 {
		goto h
	}
	D = -1
	ae = r + D
	if ae != D {
		r = ae
		goto v
	}
	E = D
w:
	aU = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, aU, 64, F, F)
	a = m.M
	if G == F {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 39 - E
	*I(p.Add(a, u(G))) = E + 511425
x:
	aV = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aV, 256, K, K)
	a = m.M
	if L == K {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 14
	*I(p.Add(a, u(L))) = 141346
y:
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+496)), 0, 4)))
	bi = *J(p.Add(a, v(u(c))+v(k[86])))
	*J(p.Add(a, v(u(c))+4)) = bi
	*I(p.Add(a, u(c))) = aX
	aY = Fn9627(m, e, 10755, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto z
	}
	a3 = Fn9629(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+200))
	if af&1048576 != 0 {
		ag = X
		goto A
	}
	*I(p.Add(a, v(u(c))+200)) = af & -1310721
	a5 = Fn60832(m, l0, d, c+32, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ag = base.B2i32(a5 != 0)
A:
	if ag != 0 {
		N = 1
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if a7 != 3 {
		goto B
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = n
	*I(p.Add(a, v(u(f))+588)) = n
	*B(p.Add(a, v(u(f))+76)) = b(n)
	*H(p.Add(a, v(u(f))+68)) = h(n)
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = an
	*I(p.Add(a, v(u(f))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = n
B:
	ah = 0
	*B(p.Add(a, v(u(d))+v(k[87]))) = b(ah)
	N = ah
	goto c
s:
	ab = 305676
	goto t
z:
	a0 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn9629(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
h:
	E = r
	goto w
}
func Fn63446(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, c, aI, O, P, aJ, aK, aL, aM, A, Q, aN, aO, aP, R i
	var aQ, aR, aS, aT, aU, aV, aW, aX, T, aY, aZ, a0, a1, a2, t, l i
	var a3, w, n, a4, a5, a6, a7, a8, a9, U, V, W, d, ba, X, Y i
	var Z, g, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, e, B, C, aa i
	var bl, ab, bm, ac, o, D, bn, E, bo, ad, ae, af, F, bp, ag, ah i
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, q, G, ai, bA, aj, ak i
	var bB, bC, al, am, H, h, r, an, ao, bD, ap, aq, ar, bE, as, at i
	var au, av, f, bF, bG, bH, bI, bJ, bK, aw, bL, bM, ax, x, K, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ay i
	var b3, b4, b5, b6, b7, b8, y, s, az, aA, L, aB, b9, N, aC, ca i
	var aD, cb, cc, cd, ce, cf i
	var z, cg, ch, ci, aE, cj, ck, cl, cm, aF, cn, co, aG, cp, cq, cr j
	_, _, _, _, _ = bj, bW, b0, b5, cd
	aH = m.G0
	b = aH - 48
	m.G0 = b
	c = Fn9012(m, 44)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = z
	*I(p.Add(a, v(u(c))+4)) = 15048372
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = z
	*I(p.Add(a, u(c))) = 11562572
	O = c + 36
	*I(p.Add(a, v(u(c))+8)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = z
	P = c + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, 13504, b+4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aL != 0 {
		goto k
	}
	Q = A
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = Q
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, 21772, b+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+40)) = 0
e:
	bY = *I(p.Add(a, k[88]))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, A)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+40))
	if aD == 0 {
		goto n
	}
	cb = *I(p.Add(a, v(u(b))+44))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 8, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, aD)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto o
	}
n:
	m.G0 = b + 48
	return c
d:
	return 0
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b8 = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = P
	y = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if s == 0 {
		goto p
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if s == az {
		N = s
		aC = y
		goto q
	}
	aA = az
r:
	L = aA + -24
	Fn63449(m, L)
	a = m.M
	if L != s {
		aA = L
		goto r
	}
	aB = *I(p.Add(a, u(b)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	N = b9
	aC = aB
q:
	*I(p.Add(a, v(u(y))+4)) = s
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	Fn9018(m, N, ca-N)
	a = m.M
p:
	Fn9018(m, c, 44)
	a = m.M
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto d
k:
	Q = 0
	goto l
a:
	b2 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if ay == 0 {
		goto s
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto t
	}
s:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto b
m:
	R = *I(p.Add(a, v(u(b))+40))
	if R == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+36)) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, b+36)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto e
	}
u:
	aT = *I(p.Add(a, v(u(b))+36))
	aU = *I(p.Add(a, v(u(b))+40))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, aT)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
	T = 0
	*I(p.Add(a, v(u(b))+32)) = T
	*I(p.Add(a, v(u(b))+28)) = T
	aY = *I(p.Add(a, v(u(b))+36))
	aZ = *I(p.Add(a, v(u(b))+40))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i) i)(m, aY, b+32, b+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(b))+32))
	l = Fn9014(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+28))
	n = Fn9014(m, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	if t == 0 {
		goto v
	}
	base.MemoryFill(m, l, i(0), t)
v:
	if w == 0 {
		goto w
	}
	base.MemoryFill(m, n, i(0), w)
w:
	a5 = *I(p.Add(a, v(u(b))+36))
	a6 = *I(p.Add(a, v(u(b))+40))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i, i, i) i)(m, a5, l, t, n, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 != 0 {
		goto x
	}
	U = *I(p.Add(a, v(u(b))+32))
	V = 256
	if u(U) < u(V) {
		goto y
	}
	W = V
z:
	d = Fn9782(m, b+4, l, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(b))+28))
	Y = 1024
	if u(X) < u(Y) {
		goto A
	}
	Z = Y
B:
	g = Fn9782(m, b+16, n, Z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto C
	}
	e = *I(p.Add(a, v(u(c))+24))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(B) <= u(e) {
		goto D
	}
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ch
	C = 8
	aa = d + C
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 4))) = bl
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = ci
	ab = g + C
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = bm
	aE = 0
	*J(p.Add(a, u(d))) = aE
	ac = 0
	*I(p.Add(a, u(aa))) = ac
	*I(p.Add(a, u(ab))) = ac
	*J(p.Add(a, u(g))) = aE
	K = e + 24
i:
	*I(p.Add(a, v(u(c))+24)) = K
	bN = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < bN {
		goto E
	}
	bO = *I(p.Add(a, u(g)))
	bP = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
E:
	bQ = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bQ {
		goto F
	}
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
F:
	Fn9016(m, n)
	a = m.M
	Fn9016(m, l)
	a = m.M
	bT = *I(p.Add(a, v(u(b))+36))
	bU = *I(p.Add(a, v(u(b))+40))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, bT)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto u
G:
	q = ah + D
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = cm
	aF = 0
	*J(p.Add(a, u(d))) = aF
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 8))) = cn
	G = 8
	ai = d + G
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 4))) = bA
	aj = 0
	*I(p.Add(a, u(ai))) = aj
	ak = g + G
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(q+20)), 0, 4))) = bB
	bC = base.I32_div_s(D, i(-24))
	al = 24
	am = q + bC*al
	H = q + al
	if o == e {
		ax = B
		x = o
		goto H
	}
	h = o
	r = am
I:
	co = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = co
	an = 8
	ao = h + an
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+an)), 0, 4))) = bD
	aG = 0
	*J(p.Add(a, u(h))) = aG
	ap = 0
	*I(p.Add(a, u(ao))) = ap
	aq = 20
	ar = h + aq
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+aq)), 0, 4))) = bE
	as = 12
	at = h + as
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+as)), 0, 8))) = cp
	*J(p.Add(a, u(at))) = aG
	*I(p.Add(a, u(ar))) = ap
	au = 24
	av = h + au
	if av != e {
		h = av
		r = r + au
		goto I
	}
	f = o
J:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < bF {
		goto K
	}
	bG = *I(p.Add(a, v(u(f))+12))
	bH = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
K:
	bI = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bI {
		goto L
	}
	bJ = *I(p.Add(a, u(f)))
	bK = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
L:
	aw = f + 24
	if aw != e {
		f = aw
		goto J
	}
	bL = *I(p.Add(a, v(u(c))+28))
	bM = *I(p.Add(a, v(u(c))+20))
	ax = bL
	x = bM
H:
	*I(p.Add(a, v(u(c))+28)) = ah + ag
	*I(p.Add(a, v(u(c))+24)) = H
	*I(p.Add(a, v(u(c))+20)) = am
	if x == 0 {
		K = H
		goto i
	}
	Fn9018(m, x, ax-x)
	a = m.M
	K = H
	goto i
h:
	bz = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, l)
	a = m.M
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
c:
	by = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, n)
	a = m.M
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto h
f:
	bg = *I(p.Add(a, v(u(b))+36))
	bh = *I(p.Add(a, v(u(b))+40))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, bg)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto e
x:
	Fn9016(m, n)
	a = m.M
	Fn9016(m, l)
	a = m.M
	goto f
y:
	W = U
	goto z
C:
	bc = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bd {
		goto M
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bf = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, be, bf&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto c
A:
	Z = X
	goto B
D:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	D = e - o
	bn = base.I32_div_s(D, i(24))
	E = bn + 1
	if u(E) < 178956971 {
		goto N
	}
	Fn63447(m)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		goto g
	}
j:
	br = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < bs {
		goto O
	}
	bt = *I(p.Add(a, v(u(d))+12))
	bu = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
O:
	bv = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bv {
		goto P
	}
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto c
N:
	ad = base.I32_div_s(B-o, i(24))
	ae = ad << 1
	if u(E) < u(ae) {
		goto Q
	}
	af = E
R:
	if u(ad) < 89478485 {
		goto S
	}
	F = 178956970
T:
	if u(F) < 178956971 {
		goto U
	}
	Fn9770(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto j
	}
	goto g
U:
	ag = F * 24
	ah = Fn9012(m, ag)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto j
	}
	goto G
Q:
	af = ae
	goto R
S:
	F = af
	goto T
t:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ae, af, q, ag, E, ah, ai, aj, e, S, ak, al, am, r, an i
	var F, ao, ap, aq, f, T, ar, as, at, s, au, G, av, aw, ax, g i
	var U, ay, az, aA, t, aB, K, aC, aD, aE, k, V, W, aF, aG, aH i
	var w, aI, L, aJ, aK, aL, c, X, x, Y, aM, aN, y, aO, N, aP i
	var aQ, aR, l, Z, aa, aS, aT, aU, z, aV, O, aW, aX, aY, n, ab i
	var ac, aZ, d i
	var A, C, D, P, ad, Q, R j
	o = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
		d = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d
	return 0
i:
	aT = m.G1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+380)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	O = *I(p.Add(a, v(u(z))+4))
	if u(aV-O) < 376 {
		goto j
	}
	*I(p.Add(a, v(u(z))+4)) = O + 376
	n = O
k:
	ab = 0
	if n == ab {
		d = ab
		goto a
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 8))) = R
	ac = 0
	*I(p.Add(a, v(u(n))+12)) = ac
	*J(p.Add(a, v(u(n))+4)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 372, 4))) = ac
	*I(p.Add(a, v(u(n))+40)) = 834032
	*I(p.Add(a, u(n))) = 11574724
	aZ = 1
	*H(p.Add(a, v(u(n))+48)) = h(aZ)
	*I(p.Add(a, v(u(n))+36)) = 11574940
	*I(p.Add(a, v(u(n))+16)) = n + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 8))) = R
	d = n
	goto a
h:
	aM = m.G1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+380)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	N = *I(p.Add(a, v(u(y))+4))
	if u(aO-N) < 1328 {
		goto l
	}
	*I(p.Add(a, v(u(y))+4)) = N + 1328
	l = N
m:
	Z = 0
	if l == Z {
		d = Z
		goto a
	}
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 8))) = Q
	aa = 0
	*I(p.Add(a, v(u(l))+12)) = aa
	*J(p.Add(a, v(u(l))+4)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1324, 4))) = aa
	*I(p.Add(a, v(u(l))+40)) = 768133
	*I(p.Add(a, u(l))) = 11574588
	aS = 1
	*H(p.Add(a, v(u(l))+48)) = h(aS)
	*I(p.Add(a, v(u(l))+36)) = 11547572
	*I(p.Add(a, v(u(l))+16)) = l + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 8))) = Q
	d = l
	goto a
g:
	aG = m.G1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	L = *I(p.Add(a, v(u(w))+4))
	if u(aI-L) < 1832 {
		goto n
	}
	*I(p.Add(a, v(u(w))+4)) = L + 1832
	c = L
o:
	X = 0
	if c == X {
		d = X
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = x
	ad = 0
	*J(p.Add(a, v(u(c))+24)) = ad
	*I(p.Add(a, v(u(c))+12)) = x
	*J(p.Add(a, v(u(c))+4)) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = x
	*I(p.Add(a, v(u(c))+40)) = 826985
	*I(p.Add(a, u(c))) = 11574516
	Y = 1
	*H(p.Add(a, v(u(c))+48)) = h(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = x
	*I(p.Add(a, v(u(c))+540)) = 768133
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(Y)
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	d = c
	goto a
f:
	az = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	K = *I(p.Add(a, v(u(t))+4))
	if u(aB-K) < 696 {
		goto p
	}
	*I(p.Add(a, v(u(t))+4)) = K + 696
	k = K
q:
	V = 0
	if k == V {
		d = V
		goto a
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 8))) = P
	W = 0
	*I(p.Add(a, v(u(k))+12)) = W
	*J(p.Add(a, v(u(k))+4)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 692, 4))) = W
	*I(p.Add(a, v(u(k))+40)) = 931491
	*I(p.Add(a, u(k))) = 11574452
	aF = 1
	*H(p.Add(a, v(u(k))+48)) = h(aF)
	*I(p.Add(a, v(u(k))+36)) = 11574884
	*I(p.Add(a, v(u(k))+16)) = k + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(k+28)), 0, 8))) = P
	d = k
	goto a
e:
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+380)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	G = *I(p.Add(a, v(u(s))+4))
	if u(au-G) < 64 {
		goto r
	}
	*I(p.Add(a, v(u(s))+4)) = G + 64
	g = G
s:
	U = 0
	if g == U {
		d = U
		goto a
	}
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = D
	*I(p.Add(a, v(u(g))+12)) = 0
	*J(p.Add(a, v(u(g))+4)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = D
	ay = 1
	*B(p.Add(a, v(u(g))+52)) = b(ay)
	*I(p.Add(a, v(u(g))+44)) = 965097
	*I(p.Add(a, u(g))) = 11574652
	*I(p.Add(a, v(u(g))+40)) = 11574828
	*I(p.Add(a, v(u(g))+16)) = g + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 8))) = D
	d = g
	goto a
d:
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+380)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	F = *I(p.Add(a, v(u(r))+4))
	if u(an-F) < 64 {
		goto t
	}
	*I(p.Add(a, v(u(r))+4)) = F + 64
	f = F
u:
	T = 0
	if f == T {
		d = T
		goto a
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 8))) = C
	*I(p.Add(a, v(u(f))+12)) = 0
	*J(p.Add(a, v(u(f))+4)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = C
	ar = 1
	*B(p.Add(a, v(u(f))+52)) = b(ar)
	*I(p.Add(a, v(u(f))+44)) = 964796
	*I(p.Add(a, u(f))) = 11574376
	*I(p.Add(a, v(u(f))+40)) = 11565980
	*I(p.Add(a, v(u(f))+16)) = f + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = C
	d = f
	goto a
c:
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	E = *I(p.Add(a, v(u(q))+4))
	if u(ag-E) < 64 {
		goto v
	}
	*I(p.Add(a, v(u(q))+4)) = E + 64
	e = E
w:
	S = 0
	if e == S {
		d = S
		goto a
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = A
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = A
	ak = 1
	*B(p.Add(a, v(u(e))+52)) = b(ak)
	*I(p.Add(a, v(u(e))+44)) = 967186
	*I(p.Add(a, u(e))) = 11574304
	*I(p.Add(a, v(u(e))+40)) = 11549156
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = A
	d = e
	goto a
v:
	ah = Fn52150(m, q, 64)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		e = ah
		goto w
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
t:
	ao = Fn52150(m, r, 64)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		f = ao
		goto u
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	av = Fn52150(m, s, 64)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		g = av
		goto s
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = Fn52150(m, t, 696)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		k = aC
		goto q
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aJ = Fn52150(m, w, 1832)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		c = aJ
		goto o
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aP = Fn52150(m, y, 1328)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		l = aP
		goto m
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aW = Fn52150(m, z, 376)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		n = aW
		goto k
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var aL u
	a := m.M
	var aM, b, x, aN, c, d, aO, aP, ai, aQ, aR, aS, aT, aU, f, D i
	var aV, aW, aX, aY, aZ, a0, a1, E, F, aj, G, a2, ak, al, am, q i
	var a3, a4, a5, y, g, an, a6, a7, a8, a9, ba, bb, l, ao, ap, z i
	var H, bc, bd, be, bf, K, L, bg, bh, aq, ar, bi, bj, as, at, r i
	var N, au, av, aw, n, ax, ay, A, O, bk, bl, bm, bn, P, Q, bo i
	var R, bp, e, bq, br, T, az, bs, V, aA, h, aB, W, bt, bu, bv i
	var aC, o, bw, X, Y, bx, by, Z, aD, C, aE, aa, aF, ab, bz, ac i
	var ad, bA, ae, af, bB, bC, aG, aH, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, s, t, bY i
	var aI, ag, aJ, ah, bZ, b0, b1, b2, b3, aK, b4, b5, b6, b7, b8, b9 i
	var w i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj j
	_, _, _, _, _, _ = bD, bG, bN, bT, b0, b6
	aM = m.G0
	b = aM - 64
	m.G0 = b
	x = 1
	if l1 == 0 {
		w = x
		goto b
	}
	if l2 == 0 {
		w = x
		goto b
	}
	aN = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 23988224, 4)))
	if c == aN {
		w = x
		goto b
	}
	d = Fn9646(m, b+12, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = Fn9563(m, 23988188, 0)
	a = m.M
	if aP != 0 {
		goto n
	}
	ai = 23988188
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = ai
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aQ < 0 {
		goto p
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = aR
	ca = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(b))+24)) = ca
q:
	*I(p.Add(a, v(u(b))+36)) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(D) <= u(f) {
		goto r
	}
	aV = i(*S(p.Add(a, v(u(b))+35)))
	if aV < 0 {
		goto s
	}
	cb = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = cb
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = aW
t:
	a1 = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = a1
	R = f + 16
u:
	*I(p.Add(a, v(u(c))+4)) = R
	bp = *I(p.Add(a, u(c)))
	e = Fn9626(m, b+44)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = 0
	az = Fn64572(m, br, 65536, T, T)
	a = m.M
	if az == T {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 3
v:
	bs = *I(p.Add(a, u(e)))
	V = 0
	aA = Fn64572(m, bs, 2, V, V)
	a = m.M
	if aA == V {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 14013
w:
	h = 60
x:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[89]))), 0, 1))))
	if aB == 47 {
		goto g
	}
	if aB == 92 {
		goto g
	}
	h = h + -1
	goto x
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 64
	return w
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = aH
	w = 0
	goto b
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto y
c:
	b5 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	if b5 == 0 {
		goto B
	}
	m.ExcPending = 1
	goto d
C:
	bT = Fn9629(m, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bV = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bV {
		goto D
	}
	bW = *I(p.Add(a, v(u(b))+24))
	bX = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
D:
	s = *I(p.Add(a, v(u(b))+40))
	if s == 0 {
		goto e
	}
E:
	aL++
	if aL&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aI = 0
	ag = t & 2147483647
	if ag == 1 {
		goto F
	}
	aJ = t + -1
G:
	if ag == 2147483647 {
		goto H
	}
	ah = aJ
I:
	bZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(t), base.Ui32(ah)))
	if t != bZ {
		goto E
	}
	if ah != 0 {
		goto e
	}
	if bY != 0 {
		goto J
	}
	if -1 < t {
		goto e
	}
J:
	b0 = Fn9368(m, s, ag)
	a = m.M
e:
	b1 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < b1 {
		goto K
	}
	b2 = *I(p.Add(a, u(d)))
	b3 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
K:
	aK = Fn9012(m, 4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	goto A
i:
	bP = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bQ {
		goto L
	}
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto c
n:
	ai = 0
	goto o
j:
	bM = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = Fn22857(m, b+40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto i
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto i
p:
	aS = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, b+24, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	goto q
a:
	bI = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bJ {
		goto M
	}
	bK = *I(p.Add(a, v(u(b))+24))
	bL = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto j
r:
	E = *I(p.Add(a, u(c)))
	F = f - E
	aj = F >> 4
	G = aj + 1
	if u(G) < 268435456 {
		goto N
	}
	Fn65056(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto h
s:
	aX = *I(p.Add(a, v(u(b))+24))
	aY = *I(p.Add(a, v(u(b))+28))
	Fn7948(m, f, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto t
	}
	a0 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	ak = D - E
	al = ak >> 3
	if u(G) < u(al) {
		goto O
	}
	am = G
P:
	if u(ak) < 2147483632 {
		goto Q
	}
	q = 268435455
R:
	if q == 0 {
		y = 0
		goto k
	}
	if u(q) < 268435456 {
		goto S
	}
	Fn9770(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto h
k:
	*I(p.Add(a, v(u(b))+44)) = y
	g = y + F
	*I(p.Add(a, v(u(b))+52)) = g
	an = y + q<<4
	*I(p.Add(a, v(u(b))+56)) = an
	*I(p.Add(a, v(u(b))+48)) = g
	a6 = i(*S(p.Add(a, v(u(b))+35)))
	if a6 < 0 {
		goto T
	}
	cd = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = cd
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = a7
	as = l1
	at = D
	r = E
	N = F
	au = aj
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = as
	av = g - au<<4
	if N == 0 {
		goto V
	}
	base.MemoryCopy(m, av, r, N)
V:
	*I(p.Add(a, u(c))) = av
	aw = g + 16
	*I(p.Add(a, v(u(c))+4)) = aw
	*I(p.Add(a, v(u(c))+8)) = an
	*I(p.Add(a, v(u(b))+48)) = r
	*I(p.Add(a, v(u(b))+52)) = r
	*I(p.Add(a, v(u(b))+56)) = at
	*I(p.Add(a, v(u(b))+44)) = r
	n = b + 44
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ax == ay {
		goto W
	}
	A = ay
X:
	O = A + -16
	*I(p.Add(a, v(u(n))+8)) = O
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(A+-5)), 0, 1))))
	if bk <= -1 {
		goto Y
	}
	P = O
Z:
	if ax != P {
		A = P
		goto X
	}
W:
	Q = *I(p.Add(a, u(n)))
	if Q == 0 {
		goto aa
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Fn9018(m, Q, bo-Q)
	a = m.M
aa:
	R = aw
	goto u
O:
	am = al
	goto P
Q:
	q = am
	goto R
S:
	a4 = Fn9012(m, q<<4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	y = a4
	goto k
T:
	a8 = *I(p.Add(a, v(u(b))+24))
	a9 = *I(p.Add(a, v(u(b))+28))
	Fn7948(m, g, a8, a9)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		bh = *I(p.Add(a, v(u(c))+4))
		aq = *I(p.Add(a, u(c)))
		ar = bh - aq
		bi = *I(p.Add(a, v(u(c))+8))
		bj = *I(p.Add(a, v(u(b))+36))
		as = bj
		at = bi
		r = aq
		N = ar
		au = ar >> 4
		goto U
	}
	bb = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 44
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ao == ap {
		goto ab
	}
	z = ap
ac:
	H = z + -16
	*I(p.Add(a, v(u(l))+8)) = H
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+-5)), 0, 1))))
	if bc <= -1 {
		goto ad
	}
	K = H
ae:
	if ao != K {
		z = K
		goto ac
	}
ab:
	L = *I(p.Add(a, u(l)))
	if L == 0 {
		goto af
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9018(m, L, bg-L)
	a = m.M
af:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
ad:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(z+-8)), 0, 4)))
	Fn9018(m, bd, be&2147483647)
	a = m.M
	bf = *I(p.Add(a, v(u(l))+8))
	K = bf
	goto ae
Y:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 4)))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
	bn = *I(p.Add(a, v(u(n))+8))
	P = bn
	goto Z
g:
	W = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&140737493073920 == 0 {
		o = W
		goto f
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[90]))), 0, 1))))
	if bt != 112 {
		o = W
		goto f
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[91]))), 0, 1))))
	if bu != 108 {
		o = W
		goto f
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[92]))), 0, 1))))
	if bv == 95 {
		goto ag
	}
	aC = 0
ah:
	o = aC
f:
	if o == 0 {
		goto l
	}
	bw = *I(p.Add(a, u(e)))
	X = 0
	Y = Fn64572(m, bw, 512, X, X)
	a = m.M
	if Y == X {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = o
	bx = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = bx
l:
	by = *I(p.Add(a, u(e)))
	Z = 0
	aD = Fn64572(m, by, 128, Z, Z)
	a = m.M
	if aD == Z {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 64
ai:
	C = 56
aj:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[92]))), 0, 1))))
	if aE == 47 {
		goto m
	}
	if aE == 92 {
		goto m
	}
	aa = -1
	aF = C + aa
	if aF != aa {
		C = aF
		goto aj
	}
	ab = aa
ak:
	bz = *I(p.Add(a, u(e)))
	ac = 0
	ad = Fn64572(m, bz, 64, ac, ac)
	a = m.M
	if ad == ac {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 55 - ab
	*I(p.Add(a, u(ad))) = ab + 510085
al:
	bA = *I(p.Add(a, u(e)))
	ae = 0
	af = Fn64572(m, bA, 256, ae, ae)
	a = m.M
	if af == ae {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 6
	*I(p.Add(a, u(af))) = 291969
am:
	bB = *I(p.Add(a, u(d)))
	bC = i(*S(p.Add(a, v(u(d))+11)))
	if bC < 0 {
		goto an
	}
	aG = d
ao:
	*I(p.Add(a, v(u(b))+4)) = aG
	aH = (R-bp)>>4 + -1
	*I(p.Add(a, u(b))) = aH
	bD = Fn9627(m, e, 14013, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto ap
	}
	goto C
ag:
	aC = 305676
	goto ah
ap:
	bF = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bG = Fn9629(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
m:
	ab = C
	goto ak
an:
	aG = bB
	goto ao
F:
	aJ = aI
	goto G
H:
	ah = aI
	goto I
B:
	m.G0 = b
	b6 = Fn9042(m, i(cj))
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
	w = x
	goto b
z:
	return 0
}
func Fn65911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, O, e, c, b2, aD, ad, aE, b3, ae, aF, aG, aH, aI, af, P i
	var Q, b4, R, x, S, aJ, aK, aL, aM, ag, aN, aO, aP, ah, aQ, aR i
	var b5, b6, ai, aj, k, aS, aT, aU, aV, aW, aX, ak, b7, T, aY, aZ i
	var V, al, am, b8, b9, y, a0, a1, a2, an, a3, a4, a5, ao, a6, a7 i
	var a8, ca, z, a9, ba, W, cb, bb, X, Y, ap, bc, cc, bd, be, aq i
	var bf, bg, ar, A, bh, bi, bj, as, Z, C, bk, bl, at, bm, bn, bo i
	var bp, d, bq, f, au, D, av, cd, ce, br, bs, aa, bt, aw, bu, bv i
	var bw, ax, cf, cg, E, bx, ab, by, bz, bA, l, bB, bC, bD, bE, bF i
	var F, n, ch, ci, bG, ay, o, cj, ck, bH, g, ac, bI, bJ, bK, bL i
	var bM, q, bN, bO, bP, bQ, bR, G, r, cl, cm, bS, az, s, cn, co i
	var bT, aA, bU, K, t, cp, cq, bV, aB, w, cr, cs, bW, h, L, bX i
	var aC, bY i
	var bZ, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, N, b0 j
	b1 = m.G0
	O = b1 - 256
	m.G0 = O
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aD = i(1) << (uint(b2) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aD) < u(c-ad) {
		goto l
	}
	aE = ad
m:
	b3 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aH = 5
	if u(aG) < u(aH) {
		goto n
	}
	aI = aH
o:
	bZ = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+40))
	Q = *I(p.Add(a, v(u(l0))+92))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b4 != 0 {
		goto p
	}
	R = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	V = x
	al = P
	am = Q
d:
	if u(c) <= u(V) {
		goto r
	}
	b8 = *I(p.Add(a, v(u(l0))+4))
	b9 = *I(p.Add(a, v(u(l0))+36))
	y = V
s:
	a0 = R + y&7<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(b8+8+y)), 0, 8)))
	cA = *J(p.Add(a, v(u(l0))+80))
	cB = j(v(cz*-3523014627271114752^cA) >> (uint(base.I64_extend_i32_u(56-b9)) % 64))
	*U(p.Add(a, u(a0))) = u(cB)
	a2 = i(u(a1)>>3) & 536870880
	an = al + a2
	a3 = 31
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a4&a3 == 1 {
		goto t
	}
	a5 = 0
u:
	ao = a5 + (a4+-1)&31
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a1)
	a6 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a2<<(uint(a6)%32)+ao<<(uint(a6)%32))), 0, 4))) = y
	a7 = y + 1
	if u(a7) < u(c) {
		y = a7
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	a8 = R + c&7<<2
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cD = j(v(cC*-3523014627271114752^bZ) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(a8))) = u(cD)
	z = ca
v:
	if b3 != 0 {
		goto w
	}
	a9 = aE
x:
	ba = aF + ae
	W = e + ae
	cb = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cb + z
	bb = i(u(z)>>3) & 536870880
	X = P + bb
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ap = 36
	bc = 0
y:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(X+ap+-8)), 0, 4)))
	bd = cc ^ z&255*16843009
	be = -2139062144
	aq = bc<<4 | i(u((bd|be+-16843009|bd)&be*2113665)>>28)
	bf = ap + -4
	if 7 < u(bf) {
		ap = bf
		bc = aq
		goto y
	}
	bg = Q + bb<<2
	if aq == -1 {
		C = 0
		goto a
	}
	ar = i(1) << (uint(aI) % 32)
	N = base.I64_extend_i32_u(base.I32_rotr(aq^-1, Y))
	A = 0
z:
	if N == 0 {
		goto A
	}
	bh = base.I32_ctz(base.I32_wrap_i64(N))
B:
	bi = (bh + Y) & 31
	if bi == 0 {
		as = ar
		Z = A
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg+bi<<2)), 0, 4)))
	if u(bj) < u(a9) {
		C = A
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O+A<<2)), 0, 4))) = bj
	as = ar + -1
	Z = A + 1
C:
	b0 = (N + -1) & N
	if b0 == 0 {
		C = Z
		goto a
	}
	if as != 0 {
		ar = as
		N = b0
		A = Z
		goto z
	}
	C = Z
a:
	bk = 31
	if Y&bk == 1 {
		goto D
	}
	bl = 0
E:
	at = bl + (Y+-1)&31
	*B(p.Add(a, u(X))) = b(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+at)), 0, 1))) = b(z)
	bm = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bm + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bg+at<<2)), 0, 4))) = bm
	if C != 0 {
		goto F
	}
	aC = 3
e:
	m.G0 = O + 256
	return aC
l:
	aE = c - aD
	goto m
n:
	aI = aG
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cE*-3523014627271114752^bZ) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = P
		aj = Q
		goto G
	}
	S = 0
H:
	aJ = x + S
	aK = R + aJ&7<<2
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+S)), 0, 8)))
	cu = *J(p.Add(a, v(u(l0))+80))
	cv = j(v(ct*-3523014627271114752^cu) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aK))) = u(cv)
	aM = i(u(aL)>>3) & 536870880
	ag = P + aM
	aN = 31
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aO&aN == 1 {
		goto I
	}
	aP = 0
J:
	ah = aP + (aO+-1)&31
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aL)
	aQ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+aM<<(uint(aQ)%32)+ah<<(uint(aQ)%32))), 0, 4))) = aJ
	aR = S + 1
	if aR != 96 {
		S = aR
		goto H
	}
	b5 = *I(p.Add(a, v(u(l0))+40))
	b6 = *I(p.Add(a, v(u(l0))+92))
	ai = b5
	aj = b6
G:
	k = c + -32
	aS = 1
	aT = l1 + aS
	aU = e + k
	aV = aT - aU + aS
	aW = 8
	if u(aV) < u(aW) {
		goto K
	}
	aX = aW
L:
	if u(aT) < u(aU) {
		goto M
	}
	ak = aX
N:
	if u(k+ak) <= u(k) {
		V = k
		al = ai
		am = aj
		goto d
	}
	b7 = *I(p.Add(a, v(u(l0))+36))
	cw = *J(p.Add(a, v(u(l0))+80))
	T = k
	aY = ak
O:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8)))
	cy = j(v(cx*-3523014627271114752^cw) >> (uint(base.I64_extend_i32_u(56-b7)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(R+T&7<<2)), 0, 4))) = u(cy)
	aZ = aY + -1
	if aZ != 0 {
		T = T + 1
		aY = aZ
		goto O
	}
	V = k
	al = ai
	am = aj
	goto d
I:
	aP = aN
	goto J
K:
	aX = aV
	goto L
M:
	ak = 0
	goto N
t:
	a5 = a3
	goto u
w:
	a9 = ad
	goto x
A:
	bh = 0
	goto B
D:
	bl = bk
	goto E
F:
	bn = -3
	bo = 4
	bp = 3
	d = l1 + bo
	bq = l2 + bn
	f = bp
	au = 0
P:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(O+au<<2)), 0, 4)))
	if u(D) < u(ae) {
		goto Q
	}
	av = e + D
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(av+f+-3)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bn+f)), 0, 4)))
	if cd != ce {
		L = f
		goto b
	}
	if u(l1) < u(bq) {
		goto R
	}
	K = av
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aB = K
		w = t
		goto f
	}
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cp != cq {
		aB = K
		w = t
		goto f
	}
	bV = 2
	aB = K + bV
	w = t + bV
f:
	if u(l2) <= u(w) {
		bW = w
		goto T
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bW = w + base.B2i32(cr == cs)
T:
	h = bW - l1
c:
	if u(h) <= u(f) {
		L = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bp - D
	if l1+h == l2 {
		aC = h
		goto e
	}
	L = h
b:
	bX = au + 1
	if bX != C {
		f = L
		au = bX
		goto P
	}
	aC = L
	goto e
U:
	h = i(u(base.I32_ctz(bs^br)) >> 3)
	goto c
Q:
	ax = aF + D
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cf != cg {
		L = f
		goto b
	}
	E = ax + 4
	bx = d + (ba - E)
	if u(bx) < u(l2) {
		goto V
	}
	ab = l2
W:
	by = ab + -3
	if u(by) <= u(d) {
		F = E
		n = d
		goto g
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bz != bA {
		goto X
	}
	bY = 8
	l = 0
Y:
	bB = l1 + bY + l
	if u(by) <= u(bB) {
		goto Z
	}
	bC = l + 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ax+bY+l)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	if bD == bE {
		l = bC
		goto Y
	}
	g = i(u(base.I32_ctz(bE^bD))>>3) + bC
h:
	if E+g != ba {
		bU = g
		goto aa
	}
	ac = d + g
	bI = l2 + -3
	if u(ac) < u(bI) {
		goto ab
	}
	G = W
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		az = G
		s = r
		goto i
	}
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if cl != cm {
		az = G
		s = r
		goto i
	}
	bS = 2
	az = G + bS
	s = r + bS
i:
	if u(l2) <= u(s) {
		bT = s
		goto ad
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bT = s + base.B2i32(cn == co)
ad:
	aA = bT - ac
j:
	bU = aA + g
aa:
	h = bU + 4
	goto c
R:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if br != bs {
		goto U
	}
	aa = 0
ae:
	bt = e + bo + D + aa
	aw = d + aa
	if u(bq) <= u(aw) {
		K = bt
		t = aw
		goto S
	}
	bu = aa + 4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if bv == bw {
		aa = bu
		goto ae
	}
	h = i(u(base.I32_ctz(bw^bv))>>3) + bu
	goto c
X:
	g = i(u(base.I32_ctz(bA^bz)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ay = F
		o = n
		goto k
	}
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ch != ci {
		ay = F
		o = n
		goto k
	}
	bG = 2
	ay = F + bG
	o = n + bG
k:
	if u(ab) <= u(o) {
		bH = o
		goto af
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bH = o + base.B2i32(cj == ck)
af:
	g = bH - d
	goto h
V:
	ab = bx
	goto W
Z:
	bF = 4
	F = E + l + bF
	n = d + l + bF
	goto g
ag:
	aA = i(u(base.I32_ctz(bK^bJ)) >> 3)
	goto j
ab:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bJ != bK {
		goto ag
	}
	bL = 4
	bM = d + g
	q = 0
ah:
	bN = bM + bL + q
	if u(bI) <= u(bN) {
		goto ai
	}
	bO = q + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(W+bL+q)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if bP == bQ {
		q = bO
		goto ah
	}
	aA = i(u(base.I32_ctz(bQ^bP))>>3) + bO
	goto j
ai:
	bR = 4
	G = W + q + bR
	r = bM + q + bR
	goto ac
}
func Fn65914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, O, e, c, b2, aD, ad, aE, b3, ae, aF, aG, aH, aI, af, P i
	var Q, b4, R, x, S, aJ, aK, aL, aM, ag, aN, aO, aP, ah, aQ, aR i
	var b5, b6, ai, aj, k, aS, aT, aU, aV, aW, aX, ak, b7, T, aY, aZ i
	var V, al, am, b8, b9, y, a0, a1, a2, an, a3, a4, a5, ao, a6, a7 i
	var a8, ca, z, a9, ba, W, cb, bb, X, Y, ap, bc, cc, bd, be, aq i
	var bf, bg, ar, A, bh, bi, bj, as, Z, C, bk, bl, at, bm, bn, bo i
	var bp, d, bq, f, au, D, av, cd, ce, br, bs, aa, bt, aw, bu, bv i
	var bw, ax, cf, cg, E, bx, ab, by, bz, bA, l, bB, bC, bD, bE, bF i
	var F, n, ch, ci, bG, ay, o, cj, ck, bH, g, ac, bI, bJ, bK, bL i
	var bM, q, bN, bO, bP, bQ, bR, G, r, cl, cm, bS, az, s, cn, co i
	var bT, aA, bU, K, t, cp, cq, bV, aB, w, cr, cs, bW, h, L, bX i
	var aC, bY i
	var bZ, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, N, b0 j
	b1 = m.G0
	O = b1 - 256
	m.G0 = O
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - e
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aD = i(1) << (uint(b2) % 32)
	ad = *I(p.Add(a, v(u(l0))+16))
	if u(aD) < u(c-ad) {
		goto l
	}
	aE = ad
m:
	b3 = *I(p.Add(a, v(u(l0))+24))
	ae = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aH = 5
	if u(aG) < u(aH) {
		goto n
	}
	aI = aH
o:
	bZ = *J(p.Add(a, v(u(l0))+80))
	af = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+40))
	Q = *I(p.Add(a, v(u(l0))+92))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b4 != 0 {
		goto p
	}
	R = l0 + 44
	x = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-x) {
		goto q
	}
	V = x
	al = P
	am = Q
d:
	if u(c) <= u(V) {
		goto r
	}
	b8 = *I(p.Add(a, v(u(l0))+4))
	b9 = *I(p.Add(a, v(u(l0))+36))
	y = V
s:
	a0 = R + y&7<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(b8+8+y)), 0, 8)))
	cA = *J(p.Add(a, v(u(l0))+80))
	cB = j(v(cz*-3523014627193847808^cA) >> (uint(base.I64_extend_i32_u(56-b9)) % 64))
	*U(p.Add(a, u(a0))) = u(cB)
	a2 = i(u(a1)>>3) & 536870880
	an = al + a2
	a3 = 31
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if a4&a3 == 1 {
		goto t
	}
	a5 = 0
u:
	ao = a5 + (a4+-1)&31
	*B(p.Add(a, u(an))) = b(ao)
	*B(p.Add(a, base.MemoryEA(m, v(u(an+ao)), 0, 1))) = b(a1)
	a6 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(am+a2<<(uint(a6)%32)+ao<<(uint(a6)%32))), 0, 4))) = y
	a7 = y + 1
	if u(a7) < u(c) {
		y = a7
		goto s
	}
r:
	*I(p.Add(a, v(u(l0))+28)) = c
	a8 = R + c&7<<2
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 8, 8)))
	cD = j(v(cC*-3523014627193847808^bZ) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(a8))) = u(cD)
	z = ca
v:
	if b3 != 0 {
		goto w
	}
	a9 = aE
x:
	ba = aF + ae
	W = e + ae
	cb = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cb + z
	bb = i(u(z)>>3) & 536870880
	X = P + bb
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	ap = 36
	bc = 0
y:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(X+ap+-8)), 0, 4)))
	bd = cc ^ z&255*16843009
	be = -2139062144
	aq = bc<<4 | i(u((bd|be+-16843009|bd)&be*2113665)>>28)
	bf = ap + -4
	if 7 < u(bf) {
		ap = bf
		bc = aq
		goto y
	}
	bg = Q + bb<<2
	if aq == -1 {
		C = 0
		goto a
	}
	ar = i(1) << (uint(aI) % 32)
	N = base.I64_extend_i32_u(base.I32_rotr(aq^-1, Y))
	A = 0
z:
	if N == 0 {
		goto A
	}
	bh = base.I32_ctz(base.I32_wrap_i64(N))
B:
	bi = (bh + Y) & 31
	if bi == 0 {
		as = ar
		Z = A
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg+bi<<2)), 0, 4)))
	if u(bj) < u(a9) {
		C = A
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O+A<<2)), 0, 4))) = bj
	as = ar + -1
	Z = A + 1
C:
	b0 = (N + -1) & N
	if b0 == 0 {
		C = Z
		goto a
	}
	if as != 0 {
		ar = as
		N = b0
		A = Z
		goto z
	}
	C = Z
a:
	bk = 31
	if Y&bk == 1 {
		goto D
	}
	bl = 0
E:
	at = bl + (Y+-1)&31
	*B(p.Add(a, u(X))) = b(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+at)), 0, 1))) = b(z)
	bm = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bm + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bg+at<<2)), 0, 4))) = bm
	if C != 0 {
		goto F
	}
	aC = 3
e:
	m.G0 = O + 256
	return aC
l:
	aE = c - aD
	goto m
n:
	aI = aG
	goto o
p:
	*I(p.Add(a, v(u(l0))+28)) = c
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = base.I32_wrap_i64(j(v(cE*-3523014627193847808^bZ) >> (uint(base.I64_extend_i32_u(56-af)) % 64)))
	goto v
q:
	if 4294967199 < u(x) {
		ai = P
		aj = Q
		goto G
	}
	S = 0
H:
	aJ = x + S
	aK = R + aJ&7<<2
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(e+8+x+S)), 0, 8)))
	cu = *J(p.Add(a, v(u(l0))+80))
	cv = j(v(ct*-3523014627193847808^cu) >> (uint(base.I64_extend_i32_u(56-af)) % 64))
	*U(p.Add(a, u(aK))) = u(cv)
	aM = i(u(aL)>>3) & 536870880
	ag = P + aM
	aN = 31
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aO&aN == 1 {
		goto I
	}
	aP = 0
J:
	ah = aP + (aO+-1)&31
	*B(p.Add(a, u(ag))) = b(ah)
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(aL)
	aQ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+aM<<(uint(aQ)%32)+ah<<(uint(aQ)%32))), 0, 4))) = aJ
	aR = S + 1
	if aR != 96 {
		S = aR
		goto H
	}
	b5 = *I(p.Add(a, v(u(l0))+40))
	b6 = *I(p.Add(a, v(u(l0))+92))
	ai = b5
	aj = b6
G:
	k = c + -32
	aS = 1
	aT = l1 + aS
	aU = e + k
	aV = aT - aU + aS
	aW = 8
	if u(aV) < u(aW) {
		goto K
	}
	aX = aW
L:
	if u(aT) < u(aU) {
		goto M
	}
	ak = aX
N:
	if u(k+ak) <= u(k) {
		V = k
		al = ai
		am = aj
		goto d
	}
	b7 = *I(p.Add(a, v(u(l0))+36))
	cw = *J(p.Add(a, v(u(l0))+80))
	T = k
	aY = ak
O:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8)))
	cy = j(v(cx*-3523014627193847808^cw) >> (uint(base.I64_extend_i32_u(56-b7)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(R+T&7<<2)), 0, 4))) = u(cy)
	aZ = aY + -1
	if aZ != 0 {
		T = T + 1
		aY = aZ
		goto O
	}
	V = k
	al = ai
	am = aj
	goto d
I:
	aP = aN
	goto J
K:
	aX = aV
	goto L
M:
	ak = 0
	goto N
t:
	a5 = a3
	goto u
w:
	a9 = ad
	goto x
A:
	bh = 0
	goto B
D:
	bl = bk
	goto E
F:
	bn = -3
	bo = 4
	bp = 3
	d = l1 + bo
	bq = l2 + bn
	f = bp
	au = 0
P:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(O+au<<2)), 0, 4)))
	if u(D) < u(ae) {
		goto Q
	}
	av = e + D
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(av+f+-3)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bn+f)), 0, 4)))
	if cd != ce {
		L = f
		goto b
	}
	if u(l1) < u(bq) {
		goto R
	}
	K = av
	t = l1
S:
	if u(l2+-1) <= u(t) {
		aB = K
		w = t
		goto f
	}
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cp != cq {
		aB = K
		w = t
		goto f
	}
	bV = 2
	aB = K + bV
	w = t + bV
f:
	if u(l2) <= u(w) {
		bW = w
		goto T
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bW = w + base.B2i32(cr == cs)
T:
	h = bW - l1
c:
	if u(h) <= u(f) {
		L = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bp - D
	if l1+h == l2 {
		aC = h
		goto e
	}
	L = h
b:
	bX = au + 1
	if bX != C {
		f = L
		au = bX
		goto P
	}
	aC = L
	goto e
U:
	h = i(u(base.I32_ctz(bs^br)) >> 3)
	goto c
Q:
	ax = aF + D
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cf != cg {
		L = f
		goto b
	}
	E = ax + 4
	bx = d + (ba - E)
	if u(bx) < u(l2) {
		goto V
	}
	ab = l2
W:
	by = ab + -3
	if u(by) <= u(d) {
		F = E
		n = d
		goto g
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bz != bA {
		goto X
	}
	bY = 8
	l = 0
Y:
	bB = l1 + bY + l
	if u(by) <= u(bB) {
		goto Z
	}
	bC = l + 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ax+bY+l)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	if bD == bE {
		l = bC
		goto Y
	}
	g = i(u(base.I32_ctz(bE^bD))>>3) + bC
h:
	if E+g != ba {
		bU = g
		goto aa
	}
	ac = d + g
	bI = l2 + -3
	if u(ac) < u(bI) {
		goto ab
	}
	G = W
	r = ac
ac:
	if u(l2+-1) <= u(r) {
		az = G
		s = r
		goto i
	}
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if cl != cm {
		az = G
		s = r
		goto i
	}
	bS = 2
	az = G + bS
	s = r + bS
i:
	if u(l2) <= u(s) {
		bT = s
		goto ad
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bT = s + base.B2i32(cn == co)
ad:
	aA = bT - ac
j:
	bU = aA + g
aa:
	h = bU + 4
	goto c
R:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if br != bs {
		goto U
	}
	aa = 0
ae:
	bt = e + bo + D + aa
	aw = d + aa
	if u(bq) <= u(aw) {
		K = bt
		t = aw
		goto S
	}
	bu = aa + 4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if bv == bw {
		aa = bu
		goto ae
	}
	h = i(u(base.I32_ctz(bw^bv))>>3) + bu
	goto c
X:
	g = i(u(base.I32_ctz(bA^bz)) >> 3)
	goto h
g:
	if u(ab+-1) <= u(n) {
		ay = F
		o = n
		goto k
	}
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if ch != ci {
		ay = F
		o = n
		goto k
	}
	bG = 2
	ay = F + bG
	o = n + bG
k:
	if u(ab) <= u(o) {
		bH = o
		goto af
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bH = o + base.B2i32(cj == ck)
af:
	g = bH - d
	goto h
V:
	ab = bx
	goto W
Z:
	bF = 4
	F = E + l + bF
	n = d + l + bF
	goto g
ag:
	aA = i(u(base.I32_ctz(bK^bJ)) >> 3)
	goto j
ab:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bJ != bK {
		goto ag
	}
	bL = 4
	bM = d + g
	q = 0
ah:
	bN = bM + bL + q
	if u(bI) <= u(bN) {
		goto ai
	}
	bO = q + 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(W+bL+q)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if bP == bQ {
		q = bO
		goto ah
	}
	aA = i(u(base.I32_ctz(bQ^bP))>>3) + bO
	goto j
ai:
	bR = 4
	G = W + q + bR
	r = bM + q + bR
	goto ac
}
func Fn66375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var bk u
	a := m.M
	var bl, d, o, K, bm, bn, ao, bo, bp, bq, br, ap, f, z, q, aq i
	var Y, ar, Z, bs, as, bt, bu, L, bv, bw, aa, at, bx, by, au, bz i
	var bA, bB, c, y, av, bC, bD, aw, bE, ax, bF, bG, N, bH, ay, bI i
	var bJ, az, O, bK, aA, bL, bM, A, ab, ac, bN, C, bO, bP, g, bQ i
	var aB, bR, aC, aD, aE, aF, P, aG, r, bS, bT, bU, bV, ad, bW, aH i
	var Q, ae, af, aI, bX, R, bY, bZ, aJ, ag, b0, D, b1, b2, k, b3 i
	var aK, b4, aL, aM, aN, aO, S, aP, E, b5, ah, aQ, aR, b6, aS, b7 i
	var ai, b8, b9, aT, aj, ca, cb, s, cc, aU, cd, aV, aW, aX, aY, T i
	var aZ, ak, F, a0, ce, l, a1, W, cf, a2, t, cg, a3, ch, a4, a5 i
	var a6, a7, G, ci, n, e, cj, a8, ck, cl, cm, al, cn, co, am, a9 i
	var cp, cq, ba, cr, cs, ct, w, bb, cu, cv, x, cw, cx, cy, cz, cA i
	var cB, cC, X, cD, cE, bc, bd, be, bf, cF, cG, cH, cI, bg, bh, an i
	var bi, cJ, cK i
	var bj, cL, cM, cN, cO, cP j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, by, bz, bQ, bR, b3, b4, cc, cd, cg, ch, cq, cr, cH
	bl = m.G0
	d = bl - 32
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = i(*B(p.Add(a, u(l0))))
	if K&1 == 0 {
		f = o
		z = K
		goto g
	}
	if o == 0 {
		f = o
		z = K
		goto g
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bm != 0 {
		f = o
		z = K
		goto g
	}
	bn = *I(p.Add(a, u(l0)))
	ao = bn + -1
	if ao == 0 {
		goto t
	}
	Fn66379(m, ao)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
t:
	bp = 4
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(bp)))
	if bq&-7 != 0 {
		goto u
	}
	Fn66381(m, o)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
u:
	bj = 0
	*J(p.Add(a, u(l0))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = bj
	ap = 0
	f = ap
	z = ap
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == 0 {
		goto h
	}
	aq = 0
	Y = base.B2i32(z&1 == aq) | base.B2i32(f == aq)
	if Y != 0 {
		goto v
	}
	ar = *I(p.Add(a, u(l0)))
	Z = ar + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = Z
	if Z == 0 {
		goto w
	}
	Fn66449(m, ar+27)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	as = Z + l2<<3
	bt = 568
	cL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, as, i(568), 8)))))
	cM = cL + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, as, i(568), 8))), v(cM))
w:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	if bu == 2 {
		goto x
	}
	c = f
i:
	y = *I(p.Add(a, v(u(l1))+4))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if av != 3 {
		aT = av
		goto j
	}
	bC = 4
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if bD&-3 != bC {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))))
	switch aw {
	case 0:
		A = c
		ab = c
		ac = c
		goto k
	case 1:
		az = c
		O = c
		goto l
	case 2:
		N = c
		goto m
	case 3:
		goto y
	default:
	}
	ad = d + 24
	bW = m.G0
	aH = bW - 48
	Q = i(*B(p.Add(a, v(u(c))+9)))
	if Q == 0 {
		ag = c
		goto z
	}
	ae = c
	af = aH
	aI = Q
A:
	bk++
	if bk&8191 == 0 {
		base.SpinRelax()
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bX<<2+ae+8)), 0, 4)))
	bY = 4
	bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4)))))
	if bZ&-3 != bY {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = R
	aJ = aI + -1
	if aJ != 0 {
		ae = R
		af = af + 4
		aI = aJ
		goto A
	}
	ag = R
z:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 11, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b0<<2+ag+8)), 0, 4)))
	b1 = 4
	b2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4)))))
	if b2&-3 != b1 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))))
	if u(k) < 6 {
		goto e
	}
	b3 = base.B2i32(u(k) < 187)
	if u(k) < 187 {
		goto B
	}
	aK = 12
C:
	b4 = base.B2i32(u(k) < 67)
	if u(k) < 67 {
		goto D
	}
	aL = aK
E:
	if u(k) < 187 {
		goto F
	}
	aM = -753673
G:
	if u(k) < 67 {
		goto H
	}
	aN = aM
I:
	aO = i(j(k<<(uint(aL)%32)) + j(aN))
	S = *I(p.Add(a, u(D)))
	if aO == S {
		goto e
	}
	aP = aO - S
	if u(aP) < u(y) {
		goto J
	}
	E = y
K:
	*I(p.Add(a, u(D))) = E + S
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = D + S + 9
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = E
	b5 = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = b5 + E
	if Q == 0 {
		goto n
	}
	ah = aH
	aQ = Q
L:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(aR))) = b6 + E
	aS = aQ + -1
	if aS != 0 {
		ah = ah + 4
		aQ = aS
		goto L
	}
n:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	ai = b7
M:
	if ai == 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(d))+24))
	F = ai
	a0 = b8
N:
	if F == 0 {
		n = F
		e = c
		goto d
	}
	ce = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, a0, ce, F)
	n = F
	e = c
d:
	cj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = cj + n
	a8 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a8 - n
	if a8 != n {
		goto O
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	if Y != 0 {
		goto P
	}
	bh = e
Q:
	an = *I(p.Add(a, v(u(d))+20))
	if an == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4))) = bh
	bi = an
R:
	Fn66380(m, bi)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto S
	}
h:
	m.G0 = d + 32
	return
b:
	return
f:
	bg = *I(p.Add(a, v(u(d))+20))
	if bg == 0 {
		goto h
	}
	bi = bg
	goto R
T:
	*I(p.Add(a, v(u(l0))+8)) = bf
	if Y == 0 {
		bh = bf
		goto Q
	}
	*J(p.Add(a, u(l0))) = 1
	goto f
c:
	cG = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cH = Fn66369(m, d+20)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto b
O:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	switch cm + -2 {
	case 0:
		goto U
	case 1:
		X = e
		goto o
	default:
		w = e
	}
p:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	if 4 < u(bb) {
		goto V
	}
	if bb != 1 {
		goto q
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 1))))
	if u(cv) < 5 {
		goto q
	}
V:
	x = Fn9012(m, 36)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = w
	cx = 3
	*B(p.Add(a, v(u(x))+8)) = b(cx)
	cy = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(x))) = cy
	cz = 1
	*B(p.Add(a, v(u(x))+11)) = b(cz)
	cA = 0
	*H(p.Add(a, v(u(x))+9)) = h(cA)
	X = x
o:
	cD = *I(p.Add(a, v(u(l1))+4))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cN = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = cN
	cO = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = cO
	bc = base.I32_div_u_s(cE, i(10))
	bd = bc - cD
	if u(bc) < u(bd) {
		goto W
	}
	be = bd
X:
	bf = Fn66386(m, X, d+8, be)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	goto T
P:
	*J(p.Add(a, u(l0))) = 1
	goto f
Y:
	ck = a1 << 1
	*B(p.Add(a, u(l0))) = b(ck)
	if q == 0 {
		goto f
	}
	cl = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, l0+l+1, cl, q)
	goto f
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	l = i(u(base.I32_extend8_s(z)) >> 1)
	a1 = l + q
	if u(q) <= u(15-l) {
		goto Y
	}
	W = Fn66244(m, a1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	a2 = W + 9
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 1))))
	if l == 0 {
		goto Z
	}
	base.MemoryCopy(m, a2, l0+1, l)
Z:
	cg = base.B2i32(u(t) < 187)
	if u(t) < 187 {
		goto aa
	}
	a3 = -753673
ab:
	ch = base.B2i32(u(t) < 67)
	if u(t) < 67 {
		goto ac
	}
	a4 = a3
ad:
	if u(t) < 187 {
		goto ae
	}
	a5 = 12
af:
	if u(t) < 67 {
		goto ag
	}
	a6 = a5
ah:
	a7 = i(j(a4-l) + j(t<<(uint(a6)%32)))
	if u(a7) < u(q) {
		goto ai
	}
	G = q
aj:
	if G == 0 {
		goto ak
	}
	ci = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, a2+l, ci, G)
ak:
	*I(p.Add(a, u(W))) = G + l
	n = G
	e = W
	goto d
x:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bv = 4
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if bw&-3 != bv {
		goto al
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	at = 1
	bx = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), base.Ui32(at)))
	if bx != at {
		goto am
	}
	by = Fn66377(m, aa+12)
	a = m.M
	Fn9018(m, aa, 36)
	a = m.M
am:
	Fn9018(m, f, 20)
	a = m.M
	c = L
	goto i
al:
	au = 4
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(au)))
	bA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(au)))
	if bA&-7 != 0 {
		c = L
		goto i
	}
	Fn66381(m, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	c = L
	goto i
j:
	aj = 0
	if u(aT&255) < 6 {
		n = aj
		e = c
		goto d
	}
	ca = 4
	cb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if cb&-3 != ca {
		n = aj
		e = c
		goto d
	}
	s = i(*B(p.Add(a, v(u(c))+8)))
	cc = base.B2i32(u(s) < 187)
	if u(s) < 187 {
		goto an
	}
	aU = 12
ao:
	cd = base.B2i32(u(s) < 67)
	if u(s) < 67 {
		goto ap
	}
	aV = aU
aq:
	if u(s) < 187 {
		goto ar
	}
	aW = -753673
as:
	if u(s) < 67 {
		goto at
	}
	aX = aW
au:
	aY = i(j(s<<(uint(aV)%32)) + j(aX))
	T = *I(p.Add(a, u(c)))
	if aY == T {
		n = aj
		e = c
		goto d
	}
	aZ = aY - T
	if u(y) < u(aZ) {
		goto av
	}
	ak = aZ
aw:
	*I(p.Add(a, u(c))) = ak + T
	F = ak
	a0 = c + T + 9
	goto N
a:
	b9 = i(*B(p.Add(a, v(u(c))+8)))
	aT = b9
	goto j
k:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bN<<2+A+8)), 0, 4)))
	bO = 4
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4)))))
	if bP&-3 != bO {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if u(g) < 6 {
		goto a
	}
	bQ = base.B2i32(u(g) < 187)
	if u(g) < 187 {
		goto ax
	}
	aB = 12
ay:
	bR = base.B2i32(u(g) < 67)
	if u(g) < 67 {
		goto az
	}
	aC = aB
aA:
	if u(g) < 187 {
		goto aB
	}
	aD = -753673
aC:
	if u(g) < 67 {
		goto aD
	}
	aE = aD
aE:
	aF = i(j(g<<(uint(aC)%32)) + j(aE))
	P = *I(p.Add(a, u(C)))
	if aF == P {
		goto a
	}
	aG = aF - P
	if u(aG) < u(y) {
		goto aF
	}
	r = y
aG:
	*I(p.Add(a, u(C))) = r + P
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = C + P + 9
	switch aw {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto aH
	}
aI:
	bV = *I(p.Add(a, u(A)))
	*I(p.Add(a, u(A))) = bV + r
	ai = r
	goto M
l:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bK<<2+O+8)), 0, 4)))
	bL = 4
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aA, i(4), 4)))))
	if bM&-3 != bL {
		goto a
	}
	A = aA
	ab = az
	ac = O
	goto k
m:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bH<<2+N+8)), 0, 4)))
	bI = 4
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ay, i(4), 4)))))
	if bJ&-3 != bI {
		goto a
	}
	az = N
	O = ay
	goto l
y:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bE<<2+c+8)), 0, 4)))
	bF = 4
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(4), 4)))))
	if bG&-3 != bF {
		goto a
	}
	N = ax
	goto m
ax:
	aB = 6
	goto ay
az:
	aC = 3
	goto aA
aB:
	aD = -3721
	goto aC
aD:
	aE = -25
	goto aE
aF:
	r = aG
	goto aG
r:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = bU + r
	goto aI
s:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = bT + r
	goto r
aH:
	bS = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bS + r
	goto s
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 0
	goto n
B:
	aK = 6
	goto C
D:
	aL = 3
	goto E
F:
	aM = -3721
	goto G
H:
	aN = -25
	goto I
J:
	E = aP
	goto K
an:
	aU = 6
	goto ao
ap:
	aV = 3
	goto aq
ar:
	aW = -3721
	goto as
at:
	aX = -25
	goto au
av:
	ak = y
	goto aw
aa:
	a3 = -3721
	goto ab
ac:
	a4 = -25
	goto ad
ae:
	a5 = 6
	goto af
ag:
	a6 = 3
	goto ah
ai:
	G = a7
	goto aj
U:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cn = 4
	co = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if co&-3 != cn {
		goto aJ
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	a9 = 1
	cp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), base.Ui32(a9)))
	if cp != a9 {
		goto aK
	}
	cq = Fn66377(m, am+12)
	a = m.M
	Fn9018(m, am, 36)
	a = m.M
aK:
	Fn9018(m, e, 20)
	a = m.M
aL:
	w = al
	goto p
aM:
	Fn66381(m, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	w = al
	goto p
aJ:
	ba = 4
	cr = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, al, i(4), 4))), base.Ui32(ba)))
	cs = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(ba)))
	if cs&-7 == 0 {
		goto aM
	}
	goto aL
q:
	cB = Fn66390(m, w)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	X = cB
	goto o
W:
	be = 0
	goto X
S:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
