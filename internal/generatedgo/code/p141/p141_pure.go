package p141

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p140"
	"sync/atomic"
	p "unsafe"
)

func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, c, aG, aH, aI, aJ, o, aK, Y, Z, q, aL, aa, aM, ab, aN i
	var aO, r, aP, aQ, f, s, t, w, aR, ac, aS, aT, g, x, ad, ae i
	var aU, aV, aW, y, aX, j, aY, aZ, af, ag, a0, a1, a2, k, a3, a4 i
	var z, ah, ai, a5, a6, a7, aj, a8, ak, A, a9, ba, bb, al, C, D i
	var bc, E, am, bd, an, ao, be, bf, bg, F, ap, bh, bi, G, bj, l i
	var J, bk, aq, bl, ar, n, bm, bn, K, bo, L, bp, bq, as, N, br i
	var bs, bt, at, bu, bv, bw, au, bx, av, O, aw, ax, ay, by, P, bz i
	var bA, Q, bB, az, aA, aB, R, bC, bD, S, aC, T, U, bE, bF, V i
	var bG, bH, e, bI, bJ, bK, bL, bM, W, bN, bO, bP, bQ, bR, bS, bT i
	var X, bU, bV, bW, bX, bY, bZ, b0, b1, aD, b2, b3, aE, b4, d i
	aF = m.G0
	c = aF - 16
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 4)))
	if aG == 0 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 916, 4)))
	if aH == 0 {
		goto l
	}
k:
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 522350, 1893, 388164)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, 786691, o, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 16
	return d
l:
	Y = c + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(Z) < 2 {
		ab = 0
		goto m
	}
	q = *I(p.Add(a, u(l1)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aa = aL << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aa
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = Z + -2
	*I(p.Add(a, u(l1))) = q + 2
	*I(p.Add(a, u(Y))) = aa | aM
	ab = 1
m:
	if ab != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 522350, 1899, 388164)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 50, 159, r, r)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		d = r
		goto b
	}
a:
	return 0
n:
	if l2&2048 != 0 {
		goto o
	}
	aQ = *I(p.Add(a, v(u(l0))+636))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = aQ
	t = l0 + 612
	w = l0 + 628
p:
	if s == 0 {
		goto e
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if f == aR {
		goto q
	}
	s = s + -1
	t = t + 4
	w = w + 2
	goto p
r:
	Fn2571(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn2573(m, 522350, 1908, 388164)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = 0
	Fn863(m, l0, 50, 159, aE, aE)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = ac
	goto b
s:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	bp = *I(p.Add(a, v(u(l0))+936))
	if bp != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 716, 4))) = f
f:
	au = *I(p.Add(a, v(u(l0))+4))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 848, 4)))
	av = bx + 1
	O = 16
u:
	aw = av + -1
	if aw != 0 {
		goto v
	}
	P = 0
w:
	if P != 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 522350, 2000, 388164)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 47, 108, Q, Q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = Q
	goto b
e:
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 522350, 1971, 388164)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	K = 0
	Fn863(m, l0, 47, 108, K, K)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = K
	goto b
q:
	*H(p.Add(a, v(u(l0))+914)) = h(f)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+608)) = n
	if f != 0 {
		goto s
	}
	goto e
o:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ac
	aS = *I(p.Add(a, v(u(l1))+4))
	if aS != 0 {
		goto r
	}
	aT = *I(p.Add(a, v(u(l0))+636))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = l0 + 628
	ad = aT + 1
y:
	ae = ad + -1
	if ae == 0 {
		goto z
	}
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if g != aU {
		x = x + 2
		ad = ae
		goto y
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 522350, 1918, 388164)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 47, 108, y, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = y
	goto b
z:
	j = c + 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 18, 2))))
	switch aZ & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if af != 0 {
		goto D
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = a0
	a1 = *I(p.Add(a, v(u(ag))+388))
	k = a1
c:
	*I(p.Add(a, u(c))) = k
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, v(u(c))+4))
	z = a4
	ah = a3 + 1
E:
	ai = ah + -1
	if ai == 0 {
		goto g
	}
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	if g != a5 {
		z = z + 2
		ah = ai
		goto E
	}
	a6 = Fn502(m, l0, g, 131076)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto g
	}
	aj = 772
	a8 = *I(p.Add(a, v(u(l0))+4))
	ak = Fn495(m, a8, g)
	a = m.M
	if ak != 0 {
		goto F
	}
	ap = 0
G:
	if ap != 0 {
		goto H
	}
g:
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 522350, 1933, 388164)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 47, 108, G, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = G
	goto b
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 9370446
	k = 1
	goto c
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 9370444
	k = 1
	goto c
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 9370444
	k = 2
	goto c
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = af
	a2 = *I(p.Add(a, v(u(l0))+2128))
	k = a2
	goto c
H:
	*H(p.Add(a, v(u(l0))+914)) = h(g)
	l = l0 + 612
	J = 0
I:
	bk = *I(p.Add(a, v(u(l0))+636))
	if u(bk) <= u(J) {
		goto J
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aq == 0 {
		goto K
	}
	Fn3229(m, aq)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, u(l))) = 0
K:
	l = l + 4
	J = J + 1
	goto I
F:
	A = 0
	a9 = *I(p.Add(a, v(u(l0))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 116, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	al = ak + bb&8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	if C < A {
		F = A
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	if D < 0 {
		F = A
		goto h
	}
	if D != 0 {
		goto L
	}
	E = 1
M:
	if C == 0 {
		ao = E
		goto N
	}
	am = 0
	bd = Fn934(m, l0, aj, C)
	a = m.M
	if bd < am {
		goto O
	}
	an = E
P:
	ao = an
N:
	be = *I(p.Add(a, v(u(l0))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 116, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 1))))
	if bg&8 == 0 {
	}
	F = 1 & ao
h:
	ap = F
	goto G
L:
	bc = Fn934(m, l0, aj, D)
	a = m.M
	E = base.B2i32(bc < 1)
	goto M
O:
	an = am
	goto P
J:
	ar = 0
	*I(p.Add(a, v(u(l0))+608)) = ar
	*I(p.Add(a, v(u(l0))+636)) = ar
	d = 1
	goto b
t:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 716, 4)))
	if f == bq {
		goto f
	}
	as = 0
	N = Fn457(m, L, as)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if N != 0 {
		goto Q
	}
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 522350, 1989, 388164)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	at = 0
	Fn863(m, l0, 80, 524308, at, at)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = as
	goto b
Q:
	bv = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 716, 4))) = f
	*I(p.Add(a, v(u(l0))+1880)) = N
	goto f
x:
	az = c + 4
	aA = 0
	aB = *I(p.Add(a, v(u(l1))+4))
	if u(aB) < 2 {
		T = aA
		goto i
	}
	R = *I(p.Add(a, u(l1)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	S = bC<<8 | bD
	if aB+-2 != S {
		T = aA
		goto i
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	aC = R + 2
	*I(p.Add(a, u(l1))) = aC + S
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = S
	*I(p.Add(a, u(az))) = aC
	T = 1
i:
	if T == 0 {
		goto R
	}
	U = *I(p.Add(a, v(u(c))+8))
	if U != 0 {
		goto S
	}
R:
	Fn2571(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2573(m, 522350, 2006, 388164)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	V = 0
	Fn863(m, l0, 50, 159, V, V)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = V
	goto b
T:
	P = ax + ay + -56
	goto w
v:
	ax = *I(p.Add(a, v(u(au))+844))
	ay = O + 40
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax+O)), 0, 2))))
	if by != f {
		av = aw
		O = ay
		goto u
	}
	goto T
S:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 1))))
	if bH != 0 {
		goto U
	}
	e = Fn3230(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if e == 0 {
		goto V
	}
	bJ = Fn3222(m, e, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto W
	}
V:
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 522350, 2014, 388164)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	W = 0
	Fn863(m, l0, 80, 296, W, W)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn3229(m, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = W
	goto b
j:
	aD = 1
	*B(p.Add(a, v(u(l0))+913)) = b(aD)
	d = aD
	goto b
X:
	*I(p.Add(a, v(u(l0))+916)) = e
	goto j
d:
	d = 0
	goto b
U:
	bZ = *I(p.Add(a, v(u(c))+4))
	b0 = Fn175(m, l0, n, bZ, U, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto j
	}
	goto d
W:
	bP = *I(p.Add(a, v(u(c))+4))
	bQ = Fn569(m, e, bP, U)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if 0 < bQ {
		goto Y
	}
	Fn2571(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn2573(m, 522350, 2022, 388164)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 47, 306, X, X)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn3229(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = X
	goto b
Y:
	bW = Fn174(m, l0, n, e, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto X
	}
	Fn3229(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, at, b, S, T, au, av, U, V, W, X, h, aw, ax, q, ay i
	var Y, az, Z, aA, aB, r, aC, aD, s, t, w, x, aE, aF, aa, aG i
	var aH, y, aI, aJ, aK, z, aL, A, aM, k, aN, ab, aO, ac, aP, aQ i
	var ad, d, aR, aS, aT, C, aU, ae, aV, aW, af, D, aX, l, aY, ag i
	var aZ, ah, a0, a1, ai, a2, a3, E, a4, F, a5, a6, G, a7, aj, a8 i
	var a9, H, ba, n, j, ak, al, am, bb, bc, c, bd, be, bf, bg, an i
	var bh, bi, bj, bk, bl, J, bm, ao, bn, bo, ap, K, bp, bq, L, br i
	var N, bs, bt, O, P, aq, bu, bv, Q, bw, bx, by, ar, e, bz, bA i
	var R, bB, f, g, bC, bD, bE, as i
	o = 0
	at = m.G0
	b = at - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = o
	*I(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+12)) = o
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 1))))
	if av&8 != 0 {
		goto d
	}
	U = *I(p.Add(a, u(T)))
	if U < 772 {
		goto d
	}
	if U == 65536 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if V == 0 {
		goto i
	}
	W = V + -1
	X = *I(p.Add(a, u(l1)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if u(h) <= u(W) {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 531317, 1218, 315951)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 50, 282, q, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = q
b:
	f = 0
	g = e
c:
	bC = *I(p.Add(a, v(u(b))+28))
	Fn3734(m, bC, 531317, 1322)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn3229(m, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = g
k:
	m.G0 = b + 32
	return as
g:
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 531317, 1300, 315951)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 50, 159, R, R)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = c
	g = R
	goto c
d:
	A = b + 16
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(aM) < 3 {
		ad = 0
		goto l
	}
	k = *I(p.Add(a, u(l1)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ab = aN << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = ab
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	ac = aO<<8 | ab
	*I(p.Add(a, u(A))) = ac
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	*I(p.Add(a, u(A))) = ac | aP
	*I(p.Add(a, u(l1))) = k + 3
	aQ = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aQ + -3
	ad = 1
l:
	if ad == 0 {
		goto m
	}
	d = *I(p.Add(a, v(u(l1))+4))
	aR = *I(p.Add(a, v(u(b))+16))
	if d == aR {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 531317, 1243, 315951)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 50, 159, C, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = C
	goto b
j:
	*I(p.Add(a, v(u(l1))+4)) = W - h
	Y = X + 1
	*I(p.Add(a, u(l1))) = Y + h
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if az == 0 {
		goto o
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2292, 4)))
	if Z != 0 {
		goto p
	}
	if h == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 531317, 1224, 315951)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 50, 282, r, r)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		e = r
		goto b
	}
a:
	return 0
o:
	if h == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 531317, 1235, 315951)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = 0
	Fn863(m, l0, 50, 282, z, z)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = z
	goto b
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2296, 4)))
	if aD != h {
		goto h
	}
	s = Y
	t = Z
	w = h
	x = 0
q:
	if w == 0 {
		goto r
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aa = 1
	s = s + aa
	t = t + aa
	w = w + -1
	x = aE ^ aF | x
	goto q
h:
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 531317, 1229, 315951)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 50, 282, y, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = y
	goto b
r:
	if x&255 == 0 {
		goto d
	}
	goto h
n:
	if d == 0 {
		as = 1
		goto k
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 116, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 1))))
	if aW&8 != 0 {
		n = d
		j = d
		goto f
	}
	af = *I(p.Add(a, u(ae)))
	if af < 772 {
		n = d
		j = d
		goto f
	}
	if af == 65536 {
		n = d
		j = d
		goto f
	}
	D = b + 12
	aX = *I(p.Add(a, v(u(l1))+4))
	if u(aX) < 3 {
		ai = 0
		goto s
	}
	l = *I(p.Add(a, u(l1)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	ag = aY << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ag
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	ah = aZ<<8 | ag
	*I(p.Add(a, u(D))) = ah
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	*I(p.Add(a, u(D))) = ah | a0
	*I(p.Add(a, u(l1))) = l + 3
	a1 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = a1 + -3
	ai = 1
s:
	if ai != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 531317, 1264, 315951)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 50, 159, E, E)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = E
	goto b
f:
	*I(p.Add(a, v(u(l1))+4)) = n - j
	ak = *I(p.Add(a, u(l1)))
	al = ak + j
	*I(p.Add(a, u(l1))) = al
	*I(p.Add(a, v(u(b))+8)) = ak
	am = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 560, 4)))
	c = Fn5633(m, am, b+8, j, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	be = *I(p.Add(a, v(u(b))+8))
	if be == al {
		goto v
	}
u:
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 531317, 1283, 315951)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	an = 0
	Fn863(m, l0, 50, 159, an, an)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = c
	g = am
	goto c
t:
	F = *I(p.Add(a, v(u(b))+12))
	if F != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 531317, 1269, 315951)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 50, 349, G, G)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = G
	goto b
w:
	aj = *I(p.Add(a, v(u(l1))+4))
	if u(F) <= u(aj) {
		n = aj
		j = F
		goto f
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 531317, 1277, 315951)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = 0
	Fn863(m, l0, 50, 159, H, H)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = H
	goto b
v:
	bi = Fn3226(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 531317, 1288, 315951)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	J = 0
	Fn863(m, l0, 80, 239, J, J)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = c
	g = J
	goto c
x:
	ao = *I(p.Add(a, v(u(l0))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 116, 4)))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 1))))
	if bo&8 != 0 {
		goto e
	}
	ap = *I(p.Add(a, u(ao)))
	if ap < 772 {
		goto e
	}
	if ap == 65536 {
		goto e
	}
	K = *I(p.Add(a, v(u(l1))+4))
	if K == d-j+-3 {
		goto y
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 531317, 1295, 315951)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = 0
	Fn863(m, l0, 50, 271, L, L)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = c
	g = L
	goto c
e:
	ar = 1
	if l2 == 0 {
		f = c
		g = ar
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = ar
	goto b
y:
	if u(K) < 2 {
		goto g
	}
	N = *I(p.Add(a, u(l1)))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	O = bs<<8 | bt
	if K+-2 != O {
		goto g
	}
	P = 0
	*I(p.Add(a, v(u(l1))+4)) = P
	aq = N + 2
	*I(p.Add(a, v(u(b))+20)) = aq
	*I(p.Add(a, v(u(b))+24)) = O
	*I(p.Add(a, u(l1))) = aq + O
	bu = Fn715(m, l0, b+20, 65536, b+28, P, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		f = c
		g = P
		goto c
	}
	Q = 0
	bw = *I(p.Add(a, v(u(b))+28))
	bx = Fn717(m, l0, 65536, bw, Q, Q, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		f = c
		g = Q
		goto c
	}
	goto e
	goto e
}
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, as, l, n, S, at, au, T, av, aw, ax, z, ay, A, U, V i
	var az, C, aA, aB, D, aC, h, aD, aE, aF, E, aG, aH, aI, d, aJ i
	var aK, aL, aM, F, aN, W, aO, b, aP, c, aQ, aR, aS, G, aT, k i
	var aU, aV, H, aW, J, r, aX, X, Y, Z, w, o, K, L, aa, aY i
	var N, aZ, a0, a1, ab, ac, a2, a3, a4, q, a5, x, a6, a7, a8, a9 i
	var O, ba, bb, bc, bd, be, P, bf, s, Q, ad, y, bg, bh, bi, bj i
	var ae, bk, bl, bm, bn, bo, bp, bq, af, br, ag, j, ah, bs, bt, bu i
	var bv, bw, bx, by, bz, bA, ai, bB, bC, bD, bE, bF, aj, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, ak, bP, bQ, bR, bS, al, bT, am, bU, bV i
	var an, bW, e, f, g, bX, ao, ap, aq, ar, bY, bZ, b0, t i
	_ = aY
	R = 0
	as = m.G0
	l = as - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = R
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if n != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 526117, 287, 355077)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 16, 786690, T, T)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = R
c:
	m.G0 = l + 16
	return t
j:
	if S != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 526117, 291, 355077)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 16, 125, z, z)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		t = z
		goto c
	}
a:
	return 0
k:
	A = 0
	U = *I(p.Add(a, v(u(l4))+12))
	if U == A {
		C = A
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if V == 0 {
		C = A
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	C = i(u(az^-1)>>2) & 1
e:
	if C != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 526117, 296, 355077)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 16, 159, D, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = D
	goto c
l:
	h = Fn1893(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 526117, 302, 355077)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 16, 524330, E, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	t = E
	goto c
m:
	aH = Fn1365(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = aH
	d = Fn1365(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = d
	aK = *I(p.Add(a, u(h)))
	if aK == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
n:
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 526117, 308, 355077)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 16, 524291, F, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = 0
	e = F
	f = W
	g = W
b:
	Fn1894(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ao = 0
	ap = e
	aq = f
	ar = g
p:
	Fn1420(m, ar)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn1360(m, aq)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn1360(m, ap)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = ao
	goto c
o:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 4)))
	b = Fn1416(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if b == 0 {
		goto q
	}
	c = Fn1365(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
q:
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 526117, 315, 355077)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 16, 524291, G, G)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = G
	f = 0
	g = b
	goto b
r:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if k != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 526117, 320, 355077)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 16, 524304, H, H)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = H
	f = c
	g = b
	goto b
s:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	r = J + -1
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if aX&4 == 0 {
		goto t
	}
	X = *I(p.Add(a, v(u(k))+8))
	Y = 0
	if Y < X {
		goto u
	}
	Z = Y
v:
	w = 0
	o = w
	K = w
	L = w
	aa = w
w:
	if Z == o {
		goto x
	}
	aY = base.B2i32(r == o)
	if r == o {
		goto y
	}
	N = aa
z:
	aZ = *I(p.Add(a, u(k)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+K)), 0, 4)))
	a1 = Fn1357(m, a0)
	a = m.M
	if r == o {
		goto A
	}
	ab = 0
B:
	o = o + 1
	K = K + 4
	L = (N^-1)&32 + L + ab
	aa = N
	goto w
f:
	a6 = Fn1374(m, l0, x, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 526117, 331, 355077)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 16, 524291, O, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = O
	f = c
	g = b
	goto b
d:
	if l1<<3 <= q {
		x = l1
		goto f
	}
	a5 = base.I32_div_s(q+7, i(8))
	x = a5
	goto f
t:
	if J != 0 {
		goto D
	}
	q = 0
	goto d
u:
	Z = X
	goto v
x:
	if J != 0 {
		goto E
	}
	ac = 0
F:
	q = ac
	goto d
y:
	N = -1
	goto z
A:
	ab = a1
	goto B
E:
	ac = L
	goto F
D:
	a2 = *I(p.Add(a, u(k)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+r<<2)), 0, 4)))
	a4 = Fn1357(m, a3)
	a = m.M
	q = a4 + r<<5
	goto d
C:
	if x<<3 <= q {
		goto g
	}
	bb = Fn1477(m, c, c, 8-q&7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 526117, 336, 355077)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 16, 524291, P, P)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = P
	f = c
	g = b
	goto b
g:
	s = 0
	Q = s
	ad = 10
G:
	if base.B2i32(l2 == s)|base.B2i32(l3 == s) == 0 {
		goto H
	}
	y = 0
	bg = Fn2101(m, l4, b, l+12, h, l0, x, y, y, y, y)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 526117, 343, 355077)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = 0
	Fn2574(m, 16, 524330, ae, ae)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l))+12))
	e = bl
	f = c
	g = b
	goto b
h:
	Fn2571(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn2573(m, 526117, 392, 355077)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 16, 176, an, an)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = j
	f = c
	g = b
	goto b
i:
	bs = *I(p.Add(a, u(h)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 92, 4)))
	bu = Fn1460(m, d, bs, bt, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto J
	}
	bw = *I(p.Add(a, v(u(n))+92))
	bx = Fn1456(m, d, d, S, bw, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto K
	}
J:
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 526117, 364, 355077)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ai = 0
	Fn2574(m, 16, 524291, ai, ai)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = j
	f = c
	g = b
	goto b
I:
	ag = *I(p.Add(a, v(u(l))+12))
	j = ag
	ah = ag
	goto i
H:
	bm = *I(p.Add(a, u(h)))
	bn = Fn1369(m, bm, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		j = Q
		ah = l2
		goto i
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 526117, 350, 355077)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 16, 524291, af, af)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = Q
	f = c
	g = b
	goto b
K:
	bC = Fn1442(m, d, d, c, k)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto L
	}
	Fn2571(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2573(m, 526117, 368, 355077)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aj = 0
	Fn2574(m, 16, 524291, aj, aj)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	e = j
	f = c
	g = b
	goto b
L:
	bH = *I(p.Add(a, v(u(n))+92))
	bI = Fn1460(m, d, d, bH, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto M
	}
	bK = *I(p.Add(a, v(u(n))+92))
	bL = Fn1455(m, d, d, ah, bK, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto N
	}
M:
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 526117, 377, 355077)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 16, 524291, ak, ak)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	e = j
	f = c
	g = b
	goto b
N:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if base.B2i32(bQ == 0) == 0 {
		ao = h
		ap = j
		aq = c
		ar = b
		goto p
	}
	if base.B2i32(l2 != s)&base.B2i32(l3 != s) == 0 {
		goto O
	}
	Fn2571(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn2573(m, 526117, 387, 355077)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	al = 0
	Fn2574(m, 16, 157, al, al)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = j
	f = c
	g = b
	goto b
O:
	am = ad + -1
	if am != 0 {
		Q = j
		ad = am
		goto G
	}
	goto h
	goto h
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, h, j, k, ad, z, ae, A, af, C, ag, ah, ab, g, s, t i
	var w, x, aa, D, c, ai, E, aj, F, ak, G, H, al, am, l, an i
	var ao, ap, aq, ar, n, as, at, au, av, aw, o, ax, ay, az, aA, aB i
	var q, J, d, aC, K, aD, L, aE, N, O, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, ac, aV, P, e, aW, Q i
	var R, aX, f, S, aY, b, T, U, aZ, V, a0, W, r, a1, a2, a3 i
	var a4, a5, X, a6, a7, a8, a9, ba, Y, bb, bc, bd, be, bf, Z i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 24
	j = 65280
	k = 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l2))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, v(u(l2))+4))
	C = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4)))
	ab = ah >> 1
	g = l2
	s = y<<(uint(h)%32) | y&j<<(uint(k)%32) | (i(u(y)>>(uint(k)%32))&j | i(u(y)>>(uint(h)%32))) ^ ad
	t = z<<(uint(h)%32) | z&j<<(uint(k)%32) | (i(u(z)>>(uint(k)%32))&j | i(u(z)>>(uint(h)%32))) ^ ae
	w = A<<(uint(h)%32) | A&j<<(uint(k)%32) | (i(u(A)>>(uint(k)%32))&j | i(u(A)>>(uint(h)%32))) ^ af
	x = C<<(uint(h)%32) | C&j<<(uint(k)%32) | (i(u(C)>>(uint(k)%32))&j | i(u(C)>>(uint(h)%32))) ^ ag
	aa = ab + -1
	for {
		D = 14
		c = 1020
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(D)%32))&c)), 9478416, 4)))
		E = 22
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>(uint(E)%32))&c)), 9477392, 4)))
		F = 6
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(F)%32))&c)), 9475344, 4)))
		G = 255
		H = 2
		al = *I(p.Add(a, base.MemoryEA(m, v(u(t&G<<(uint(H)%32))), 9476368, 4)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
		l = ai ^ aj ^ ak ^ al ^ am
		an = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>(uint(D)%32))&c)), 9478416, 4)))
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(E)%32))&c)), 9477392, 4)))
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(F)%32))&c)), 9475344, 4)))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(w&G<<(uint(H)%32))), 9476368, 4)))
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
		n = an ^ ao ^ ap ^ aq ^ ar
		as = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(D)%32))&c)), 9478416, 4)))
		at = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(E)%32))&c)), 9477392, 4)))
		au = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>(uint(F)%32))&c)), 9475344, 4)))
		av = *I(p.Add(a, base.MemoryEA(m, v(u(x&G<<(uint(H)%32))), 9476368, 4)))
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4)))
		o = as ^ at ^ au ^ av ^ aw
		ax = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(D)%32))&c)), 9478416, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(E)%32))&c)), 9477392, 4)))
		az = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(F)%32))&c)), 9475344, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(s&G<<(uint(H)%32))), 9476368, 4)))
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
		q = ax ^ ay ^ az ^ aA ^ aB
		if aa == 0 {
			break
		}
		J = 14
		d = 1020
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(J)%32))&d)), 9478416, 4)))
		K = 22
		aD = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(K)%32))&d)), 9477392, 4)))
		L = 6
		aE = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(L)%32))&d)), 9475344, 4)))
		N = 255
		O = 2
		aF = *I(p.Add(a, base.MemoryEA(m, v(u(n&N<<(uint(O)%32))), 9476368, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 4)))
		aH = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(J)%32))&d)), 9478416, 4)))
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(K)%32))&d)), 9477392, 4)))
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(L)%32))&d)), 9475344, 4)))
		aK = *I(p.Add(a, base.MemoryEA(m, v(u(o&N<<(uint(O)%32))), 9476368, 4)))
		aL = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(J)%32))&d)), 9478416, 4)))
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(K)%32))&d)), 9477392, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(L)%32))&d)), 9475344, 4)))
		aP = *I(p.Add(a, base.MemoryEA(m, v(u(q&N<<(uint(O)%32))), 9476368, 4)))
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
		aR = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(J)%32))&d)), 9478416, 4)))
		aS = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(K)%32))&d)), 9477392, 4)))
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(L)%32))&d)), 9475344, 4)))
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(l&N<<(uint(O)%32))), 9476368, 4)))
		ac = g + 32
		aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
		g = ac
		s = aC ^ aD ^ aE ^ aF ^ aG
		t = aH ^ aI ^ aJ ^ aK ^ aL
		w = aM ^ aN ^ aO ^ aP ^ aQ
		x = aR ^ aS ^ aT ^ aU ^ aV
		aa = aa + -1
		continue
		break
	}
	P = 14
	e = 1020
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(P)%32))&e)), 9476370, 1))))
	Q = 16
	R = 22
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(R)%32))&e)), 9475347, 1))))
	f = 24
	S = 6
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(S)%32))&e)), 9477393, 1))))
	b = 8
	T = 255
	U = 2
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&T<<(uint(U)%32))), 9478416, 1))))
	V = l2 + ab<<5
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = aW<<(uint(Q)%32) | aX<<(uint(f)%32) | aY<<(uint(b)%32) | aZ ^ a0
	r = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = W<<(uint(f)%32) | W&r<<(uint(b)%32) | (i(u(W)>>(uint(b)%32))&r | i(u(W)>>(uint(f)%32)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(P)%32))&e)), 9476370, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(R)%32))&e)), 9475347, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(S)%32))&e)), 9477393, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&T<<(uint(U)%32))), 9478416, 1))))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(V+4)), 0, 4)))
	X = a1<<(uint(Q)%32) | a2<<(uint(f)%32) | a3<<(uint(b)%32) | a4 ^ a5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = X<<(uint(f)%32) | X&r<<(uint(b)%32) | (i(u(X)>>(uint(b)%32))&r | i(u(X)>>(uint(f)%32)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(P)%32))&e)), 9476370, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(R)%32))&e)), 9475347, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(S)%32))&e)), 9477393, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&T<<(uint(U)%32))), 9478416, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(V+b)), 0, 4)))
	Y = a6<<(uint(Q)%32) | a7<<(uint(f)%32) | a8<<(uint(b)%32) | a9 ^ ba
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = Y<<(uint(f)%32) | Y&r<<(uint(b)%32) | (i(u(Y)>>(uint(b)%32))&r | i(u(Y)>>(uint(f)%32)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(P)%32))&e)), 9476370, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(R)%32))&e)), 9475347, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(S)%32))&e)), 9477393, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&T<<(uint(U)%32))), 9478416, 1))))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(V+12)), 0, 4)))
	Z = bb<<(uint(Q)%32) | bc<<(uint(f)%32) | bd<<(uint(b)%32) | be ^ bf
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = Z<<(uint(f)%32) | Z&r<<(uint(b)%32) | (i(u(Z)>>(uint(b)%32))&r | i(u(Z)>>(uint(f)%32)))
	return
}
func Fn3611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dK, c, am, an, n, o, q, D, d, W, dL, E, dM, F, e, ao i
	var ap, aq, ar, as, at, au, X, av, aw, Y, ax, ay, az, aA, aB, aC i
	var aD, aE, r, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, G, H, aX, dN, aY, dO, ah, dP, dQ, dR, dS i
	var aZ, a0, a1, J, a2, f, a3, dT, a4, a5, a6, dU, a7, a8, a9, dV i
	var ba, bb, bc, dW, bd, be, bf, bg, dX, bh, bi, bj, bk, dY, bl, bm i
	var bn, dZ, bo, bp, K, g, bq, Z, br, bs, bt, bu, bv, bw, aa, bx i
	var by, ab, bz, bA, bB, bC, bD, bE, bF, bG, s, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, L, N, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf i
	var ac, ad, t, O, k, l, P, cg, w, d0, x, d1, Q, d2, R, d3 i
	var ch, h, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, d4, ae, d5, af, cS, d6, cT, d7, ai, d8 i
	var d9, ea, eb, S, aj, y, ec, z, ed, T, ee, U, ef, ak, j, cU i
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da i
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq i
	var dr, ds, dt, V, du, eg, al, eh, ag, dv, ei, dw, dx, ej, dy, dz i
	var dA, dB, ek, dC, dD, el, dE, dF, em, dG, A, C, dH, en, dI, eo i
	var dJ, ep, eq, er, es i
	dK = m.G0
	c = dK - 16
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	an = *I(p.Add(a, u(l6)))
	if l7 == 0 {
		goto n
	}
	n = am
	o = an
	q = 0
	D = l2
o:
	d = l1 + q
	W = l0 + q
	if D < 8 {
		goto p
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = dL ^ o
	E = 4
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(W+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = dM ^ n
	F = 8
	e = c + F
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ap = *I(p.Add(a, u(e)))
	aq = 252645135
	ar = (i(u(ao)>>(uint(E)%32)) ^ ap) & aq
	as = ar<<(uint(E)%32) ^ ao
	at = 65535
	au = ar ^ ap
	X = 16
	av = as&at ^ i(u(au)>>(uint(X)%32))
	aw = av ^ as
	Y = 2
	ax = av<<(uint(X)%32) ^ au
	ay = 858993459
	az = (i(u(aw)>>(uint(Y)%32)) ^ ax) & ay
	aA = az ^ ax
	aB = az<<(uint(Y)%32) ^ aw
	aC = 16711935
	aD = (i(u(aA)>>(uint(F)%32)) ^ aB) & aC
	aE = aD ^ aB
	r = 1
	aF = aD<<(uint(F)%32) ^ aA
	aG = 1431655765
	aH = (i(u(aE)>>(uint(r)%32)) ^ aF) & aG
	*I(p.Add(a, u(e))) = aH ^ aF
	*I(p.Add(a, v(u(e))+4)) = aH<<(uint(r)%32) ^ aE
	Fn3607(m, e, l3, r)
	a = m.M
	Fn3607(m, e, l4, 0)
	a = m.M
	Fn3607(m, e, l5, r)
	a = m.M
	aI = *I(p.Add(a, v(u(e))+4))
	aJ = *I(p.Add(a, u(e)))
	aK = (i(u(aI)>>(uint(r)%32)) ^ aJ) & aG
	aL = aK ^ aJ
	aM = aK<<(uint(r)%32) ^ aI
	aN = (i(u(aL)>>(uint(F)%32)) ^ aM) & aC
	aO = aN ^ aM
	aP = aN<<(uint(F)%32) ^ aL
	aQ = (i(u(aO)>>(uint(Y)%32)) ^ aP) & ay
	aR = aQ<<(uint(Y)%32) ^ aO
	aS = aQ ^ aP
	aT = aR&at ^ i(u(aS)>>(uint(X)%32))
	aU = aT ^ aR
	aV = aT<<(uint(X)%32) ^ aS
	aW = (i(u(aU)>>(uint(E)%32)) ^ aV) & aq
	*I(p.Add(a, u(e))) = aW ^ aV
	*I(p.Add(a, v(u(e))+4)) = aW<<(uint(E)%32) ^ aU
	G = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	H = *I(p.Add(a, v(u(c))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(H)
	aX = 24
	dN = i(u(H) >> (uint(aX) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+7)), 0, 1))) = b(dN)
	aY = 16
	dO = i(u(H) >> (uint(aY) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))) = b(dO)
	ah = 8
	dP = i(u(H) >> (uint(ah) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))) = b(dP)
	dQ = i(u(G) >> (uint(aX) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(dQ)
	dR = i(u(G) >> (uint(aY) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(dR)
	dS = i(u(G) >> (uint(ah) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(dS)
	n = H
	o = G
	q = q + ah
	D = D + -8
	goto o
a:
	m.G0 = c + 16
	return
n:
	ac = am
	ad = an
	t = 0
	O = l2
q:
	k = l1 + t
	l = l0 + t
	if O < 8 {
		goto r
	}
	P = 4
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cg
	w = 1
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+w)), 0, 1))))
	x = 8
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Q = 2
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+Q)), 0, 1))))
	R = 16
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+3)), 0, 1))))
	ch = d0<<(uint(x)%32) | d1 | d2<<(uint(R)%32) | d3<<24
	*I(p.Add(a, v(u(c))+8)) = ch
	h = c + x
	ci = 0
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ck = *I(p.Add(a, u(h)))
	cl = 252645135
	cm = (i(u(cj)>>(uint(P)%32)) ^ ck) & cl
	cn = cm<<(uint(P)%32) ^ cj
	co = 65535
	cp = cm ^ ck
	cq = cn&co ^ i(u(cp)>>(uint(R)%32))
	cr = cq ^ cn
	cs = cq<<(uint(R)%32) ^ cp
	ct = 858993459
	cu = (i(u(cr)>>(uint(Q)%32)) ^ cs) & ct
	cv = cu ^ cs
	cw = cu<<(uint(Q)%32) ^ cr
	cx = 16711935
	cy = (i(u(cv)>>(uint(x)%32)) ^ cw) & cx
	cz = cy ^ cw
	cA = cy<<(uint(x)%32) ^ cv
	cB = 1431655765
	cC = (i(u(cz)>>(uint(w)%32)) ^ cA) & cB
	*I(p.Add(a, u(h))) = cC ^ cA
	*I(p.Add(a, v(u(h))+4)) = cC<<(uint(w)%32) ^ cz
	Fn3607(m, h, l5, ci)
	a = m.M
	Fn3607(m, h, l4, w)
	a = m.M
	Fn3607(m, h, l3, ci)
	a = m.M
	cD = *I(p.Add(a, v(u(h))+4))
	cE = *I(p.Add(a, u(h)))
	cF = (i(u(cD)>>(uint(w)%32)) ^ cE) & cB
	cG = cF ^ cE
	cH = cF<<(uint(w)%32) ^ cD
	cI = (i(u(cG)>>(uint(x)%32)) ^ cH) & cx
	cJ = cI ^ cH
	cK = cI<<(uint(x)%32) ^ cG
	cL = (i(u(cJ)>>(uint(Q)%32)) ^ cK) & ct
	cM = cL<<(uint(Q)%32) ^ cJ
	cN = cL ^ cK
	cO = cM&co ^ i(u(cN)>>(uint(R)%32))
	cP = cO ^ cM
	cQ = cO<<(uint(R)%32) ^ cN
	cR = (i(u(cP)>>(uint(P)%32)) ^ cQ) & cl
	*I(p.Add(a, u(h))) = cR ^ cQ
	*I(p.Add(a, v(u(h))+4)) = cR<<(uint(P)%32) ^ cP
	d4 = *I(p.Add(a, v(u(c))+12))
	ae = d4 ^ ac
	*B(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 1))) = b(ae)
	d5 = *I(p.Add(a, v(u(c))+8))
	af = d5 ^ ad
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(af)
	cS = 24
	d6 = i(u(ae) >> (uint(cS) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(d6)
	cT = 16
	d7 = i(u(ae) >> (uint(cT) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+6)), 0, 1))) = b(d7)
	ai = 8
	d8 = i(u(ae) >> (uint(ai) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+5)), 0, 1))) = b(d8)
	d9 = i(u(af) >> (uint(cS) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+3)), 0, 1))) = b(d9)
	ea = i(u(af) >> (uint(cT) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 1))) = b(ea)
	eb = i(u(af) >> (uint(ai) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+1)), 0, 1))) = b(eb)
	ac = cg
	ad = ch
	t = t + ai
	O = O + -8
	goto q
p:
	if l2 != q {
		goto s
	}
	aZ = 24
	a0 = 16
	a1 = 8
	b8 = i(u(o) >> (uint(a0) % 32))
	b9 = i(u(o) >> (uint(aZ) % 32))
	ca = i(u(o) >> (uint(a1) % 32))
	cb = n
	cc = o
	cd = i(u(n) >> (uint(aZ) % 32))
	ce = i(u(n) >> (uint(a0) % 32))
	cf = i(u(n) >> (uint(a1) % 32))
t:
	*B(p.Add(a, v(u(l6))+7)) = b(cd)
	*B(p.Add(a, v(u(l6))+6)) = b(ce)
	*B(p.Add(a, v(u(l6))+5)) = b(cf)
	*B(p.Add(a, v(u(l6))+4)) = b(cb)
	*B(p.Add(a, v(u(l6))+3)) = b(b9)
	*B(p.Add(a, v(u(l6))+2)) = b(b8)
	*B(p.Add(a, v(u(l6))+1)) = b(ca)
	*B(p.Add(a, u(l6))) = b(cc)
	goto a
s:
	J = W + D
	a2 = W + (l2 - q + -8)
	f = 0
	switch D + -1 {
	case 0:
		bl = f
		bm = J
		bn = f
		goto b
	case 1:
		bh = J
		bi = f
		bj = f
		goto c
	case 2:
		bd = J
		be = f
		bf = f
		goto d
	case 3:
		ba = J
		bb = f
		goto e
	case 4:
		a7 = J
		a8 = f
		goto f
	case 5:
		a4 = f
		a5 = 8
		goto g
	case 6:
		goto u
	default:
		bo = f
		bp = f
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bp ^ n
	*I(p.Add(a, v(u(c))+8)) = bo ^ o
	K = 8
	g = c + K
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Z = 4
	br = *I(p.Add(a, u(g)))
	bs = 252645135
	bt = (i(u(bq)>>(uint(Z)%32)) ^ br) & bs
	bu = bt<<(uint(Z)%32) ^ bq
	bv = 65535
	bw = bt ^ br
	aa = 16
	bx = bu&bv ^ i(u(bw)>>(uint(aa)%32))
	by = bx ^ bu
	ab = 2
	bz = bx<<(uint(aa)%32) ^ bw
	bA = 858993459
	bB = (i(u(by)>>(uint(ab)%32)) ^ bz) & bA
	bC = bB ^ bz
	bD = bB<<(uint(ab)%32) ^ by
	bE = 16711935
	bF = (i(u(bC)>>(uint(K)%32)) ^ bD) & bE
	bG = bF ^ bD
	s = 1
	bH = bF<<(uint(K)%32) ^ bC
	bI = 1431655765
	bJ = (i(u(bG)>>(uint(s)%32)) ^ bH) & bI
	*I(p.Add(a, u(g))) = bJ ^ bH
	*I(p.Add(a, v(u(g))+4)) = bJ<<(uint(s)%32) ^ bG
	Fn3607(m, g, l3, s)
	a = m.M
	Fn3607(m, g, l4, 0)
	a = m.M
	Fn3607(m, g, l5, s)
	a = m.M
	bK = *I(p.Add(a, v(u(g))+4))
	bL = *I(p.Add(a, u(g)))
	bM = (i(u(bK)>>(uint(s)%32)) ^ bL) & bI
	bN = bM ^ bL
	bO = bM<<(uint(s)%32) ^ bK
	bP = (i(u(bN)>>(uint(K)%32)) ^ bO) & bE
	bQ = bP ^ bO
	bR = bP<<(uint(K)%32) ^ bN
	bS = (i(u(bQ)>>(uint(ab)%32)) ^ bR) & bA
	bT = bS<<(uint(ab)%32) ^ bQ
	bU = bS ^ bR
	bV = bT&bv ^ i(u(bU)>>(uint(aa)%32))
	bW = bV ^ bT
	bX = bV<<(uint(aa)%32) ^ bU
	bY = (i(u(bW)>>(uint(Z)%32)) ^ bX) & bs
	*I(p.Add(a, u(g))) = bY ^ bX
	*I(p.Add(a, v(u(g))+4)) = bY<<(uint(Z)%32) ^ bW
	L = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(L)
	N = *I(p.Add(a, v(u(c))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(N)
	bZ = 24
	b0 = i(u(N) >> (uint(bZ) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+7)), 0, 1))) = b(b0)
	b1 = 16
	b2 = i(u(N) >> (uint(b1) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))) = b(b2)
	b3 = 8
	b4 = i(u(N) >> (uint(b3) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))) = b(b4)
	b5 = i(u(L) >> (uint(bZ) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(b5)
	b6 = i(u(L) >> (uint(b1) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(b6)
	b7 = i(u(L) >> (uint(b3) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(b7)
	b8 = b6
	b9 = b5
	ca = b7
	cb = N
	cc = L
	cd = b0
	ce = b2
	cf = b4
	goto t
b:
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm+-1)), 0, 1))))
	bo = bn | dZ
	bp = bl
	goto v
c:
	bk = bh + -1
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	bl = bj
	bm = bk
	bn = dY<<8 | bi
	goto b
d:
	bg = bd + -1
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	bh = bg
	bi = dX<<16 | bf
	bj = be
	goto c
e:
	bc = ba + -1
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	bd = bc
	be = bb
	bf = dW << 24
	goto d
f:
	a9 = a7 + -1
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	ba = a9
	bb = a8 | dV
	goto e
g:
	a6 = a2 + a5 + -1
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	a7 = a6
	a8 = dU<<8 | a4
	goto f
u:
	a3 = 7
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+a3)), 0, 1))))
	a4 = dT << 16
	a5 = a3
	goto g
r:
	if l2 != t {
		goto w
	}
	A = ac
	C = ad
h:
	*B(p.Add(a, v(u(l6))+4)) = b(A)
	*B(p.Add(a, u(l6))) = b(C)
	dH = 24
	en = i(u(A) >> (uint(dH) % 32))
	*B(p.Add(a, v(u(l6))+7)) = b(en)
	dI = 16
	eo = i(u(A) >> (uint(dI) % 32))
	*B(p.Add(a, v(u(l6))+6)) = b(eo)
	dJ = 8
	ep = i(u(A) >> (uint(dJ) % 32))
	*B(p.Add(a, v(u(l6))+5)) = b(ep)
	eq = i(u(C) >> (uint(dH) % 32))
	*B(p.Add(a, v(u(l6))+3)) = b(eq)
	er = i(u(C) >> (uint(dI) % 32))
	*B(p.Add(a, v(u(l6))+2)) = b(er)
	es = i(u(C) >> (uint(dJ) % 32))
	*B(p.Add(a, v(u(l6))+1)) = b(es)
	goto a
w:
	S = 4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aj
	y = 1
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+y)), 0, 1))))
	z = 8
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	T = 2
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+T)), 0, 1))))
	U = 16
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+3)), 0, 1))))
	ak = ec<<(uint(z)%32) | ed | ee<<(uint(U)%32) | ef<<24
	*I(p.Add(a, v(u(c))+8)) = ak
	j = c + z
	cU = 0
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	cW = *I(p.Add(a, u(j)))
	cX = 252645135
	cY = (i(u(cV)>>(uint(S)%32)) ^ cW) & cX
	cZ = cY<<(uint(S)%32) ^ cV
	c0 = 65535
	c1 = cY ^ cW
	c2 = cZ&c0 ^ i(u(c1)>>(uint(U)%32))
	c3 = c2 ^ cZ
	c4 = c2<<(uint(U)%32) ^ c1
	c5 = 858993459
	c6 = (i(u(c3)>>(uint(T)%32)) ^ c4) & c5
	c7 = c6 ^ c4
	c8 = c6<<(uint(T)%32) ^ c3
	c9 = 16711935
	da = (i(u(c7)>>(uint(z)%32)) ^ c8) & c9
	db = da ^ c8
	dc = da<<(uint(z)%32) ^ c7
	dd = 1431655765
	de = (i(u(db)>>(uint(y)%32)) ^ dc) & dd
	*I(p.Add(a, u(j))) = de ^ dc
	*I(p.Add(a, v(u(j))+4)) = de<<(uint(y)%32) ^ db
	Fn3607(m, j, l5, cU)
	a = m.M
	Fn3607(m, j, l4, y)
	a = m.M
	Fn3607(m, j, l3, cU)
	a = m.M
	df = *I(p.Add(a, v(u(j))+4))
	dg = *I(p.Add(a, u(j)))
	dh = (i(u(df)>>(uint(y)%32)) ^ dg) & dd
	di = dh ^ dg
	dj = dh<<(uint(y)%32) ^ df
	dk = (i(u(di)>>(uint(z)%32)) ^ dj) & c9
	dl = dk ^ dj
	dm = dk<<(uint(z)%32) ^ di
	dn = (i(u(dl)>>(uint(T)%32)) ^ dm) & c5
	do = dn<<(uint(T)%32) ^ dl
	dp = dn ^ dm
	dq = do&c0 ^ i(u(dp)>>(uint(U)%32))
	dr = dq ^ do
	ds = dq<<(uint(U)%32) ^ dp
	dt = (i(u(dr)>>(uint(S)%32)) ^ ds) & cX
	*I(p.Add(a, u(j))) = dt ^ ds
	*I(p.Add(a, v(u(j))+4)) = dt<<(uint(S)%32) ^ dr
	V = k + O
	du = k + (l2 - t + -8)
	eg = *I(p.Add(a, v(u(c))+12))
	al = eg ^ ac
	eh = *I(p.Add(a, v(u(c))+8))
	ag = eh ^ ad
	switch O + -1 {
	case 0:
		dG = V
	case 1:
		dE = V
		goto i
	case 2:
		dC = V
		goto j
	case 3:
		dA = V
		goto k
	case 4:
		dy = V
		goto l
	case 5:
		dw = 8
		goto m
	case 6:
		goto x
	default:
		A = aj
		C = ak
		goto h
	}
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(dG+-1)), 0, 1))) = b(ag)
	A = aj
	C = ak
	goto h
i:
	dF = dE + -1
	em = i(u(ag) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 1))) = b(em)
	dG = dF
	goto y
j:
	dD = dC + -1
	el = i(u(ag) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 1))) = b(el)
	dE = dD
	goto i
k:
	dB = dA + -1
	ek = i(u(ag) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 1))) = b(ek)
	dC = dB
	goto j
l:
	dz = dy + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 1))) = b(al)
	dA = dz
	goto k
m:
	dx = du + dw + -1
	ej = i(u(al) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 1))) = b(ej)
	dy = dx
	goto l
x:
	dv = 7
	ei = i(u(al) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(du+dv)), 0, 1))) = b(ei)
	dw = dv
	goto m
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, T, b, U, n, V, l, W, X, x, Y, y, o, Z, aa, ab i
	var z, ac, g, ad, ae, af, q, ag, ah, A, ai, aj, ak, al, am, C i
	var an, ao, ap, aq, ar, D, as, E, r, at, au, F, av, aw, G, ax i
	var ay, az, s, aA, aB, aC, aD, aE, aF, aG, aH, t, aI, aJ, aK, w i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, c, aV, aW, aX, K, aY i
	var aZ, a0, a1, L, a2, a3, N, a4, O, h, a5, P, a6, a7, a8, a9 i
	var Q, ba, bb, bc, R, bd, d, e, f, be, bf, bg, bh, bi i
	var S, bj, bk j
	k = 0
	T = m.G0
	b = T - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = l1
	*I(p.Add(a, v(u(b))+212)) = k
	*I(p.Add(a, v(u(b))+208)) = k
	*I(p.Add(a, v(u(b))+204)) = k
	if l5 != 0 {
		goto h
	}
	n = 0
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 4)))
	if l != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 525348, 161, 33849)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 13, 217, x, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = k
b:
	e = 0
	f = d
c:
	be = *I(p.Add(a, v(u(b))+212))
	Fn3736(m, be, f, 525348, 285)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(b))+204))
	Fn3736(m, e, bg, 525348, 286)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(b))+208))
	m.G0 = b + 224
	return bi
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	n = U
	goto i
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if y != 0 {
		goto k
	}
	o = *I(p.Add(a, v(u(l5))+20))
	if o == 0 {
		goto l
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if Z&49648 != 0 {
		goto m
	}
l:
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 525348, 173, 33849)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 13, 217, z, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	d = 0
	goto b
a:
	return 0
e:
	c = Fn1124(m, l4, b+212, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if 0 < c {
		goto n
	}
	*I(p.Add(a, v(u(b))+208)) = 0
	Fn2571(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn2573(m, 525348, 256, 33849)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 13, 786691, K, K)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = 0
	f = 0
	goto c
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	if E == 0 {
		goto f
	}
	r = m.T0[E].(func(*base.Module, i, i, i, i, i, i) i)(m, l5, l0, l4, l1, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if r != 1 {
		goto o
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(b))+208)) = au
	goto d
m:
	g = b + 160
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = 128
	*I(p.Add(a, v(u(g))+8)) = b + 32
	*I(p.Add(a, v(u(g))+4)) = 5
	*I(p.Add(a, u(g))) = 459334
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = S
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+196)), 0, 4))) = ad
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+188)), 0, 8))) = bj
	bk = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+180)) = bk
	ae = Fn3362(m, o, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 1 {
		goto d
	}
	q = *I(p.Add(a, v(u(b))+176))
	if q != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 525348, 185, 33849)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 13, 198, A, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
p:
	if l1 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+12)) = b + 32
	aj = Fn1197(m, b+220, b+12, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 525348, 193, 33849)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 13, 786691, C, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
g:
	if l2 == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+12)) = b + 32
	ao = Fn1197(m, b+216, b+12, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 525348, 202, 33849)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 13, 786691, D, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
f:
	if n != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 525348, 229, 33849)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 217, s, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = s
	goto b
o:
	F = 0
	if F < r {
		goto r
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 525348, 220, 33849)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 13, 524294, G, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = F
	goto b
r:
	if r != 2 {
		goto e
	}
	goto f
q:
	aB = *I(p.Add(a, v(u(l))+8))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aE = Fn4172(m, b+32, aD, aC)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525348, 240, 33849)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 13, 198, t, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = t
	goto b
s:
	aJ = *I(p.Add(a, v(u(l))+8))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 1))))
	if aK&4 != 0 {
		goto t
	}
	w = -1
u:
	if l1 == 0 {
		goto v
	}
	aL = *I(p.Add(a, v(u(b))+32))
	aM = Fn4136(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn1200(m, l1, aM, w, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		d = 0
		goto b
	}
v:
	if l2 == 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(b))+32))
	aR = Fn4136(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn1200(m, l2, aR, w, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = 0
		goto b
	}
	goto e
t:
	w = 5
	goto u
n:
	aZ = *I(p.Add(a, v(u(b))+212))
	a0 = Fn3063(m, l5, 0, b+204, aZ, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto w
	}
	L = 0
	*I(p.Add(a, v(u(b))+208)) = L
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 525348, 262, 33849)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 13, 524294, N, N)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = L
	f = c
	goto c
w:
	O = *I(p.Add(a, v(u(b))+204))
	*I(p.Add(a, v(u(b))+208)) = O
	h = Fn3730(m, O, 525348, 266)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+212))
	if P == 0 {
		goto x
	}
	if h != 0 {
		goto y
	}
x:
	*I(p.Add(a, v(u(b))+208)) = 0
	e = h
	f = c
	goto c
y:
	a6 = Fn3063(m, l5, h, b+208, P, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+208)) = 0
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 525348, 274, 33849)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 13, 524294, Q, Q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = h
	f = c
	goto c
z:
	bb = *I(p.Add(a, v(u(b))+208))
	Fn1074(m, l3, h, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	R = 0
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, v(u(l3))+12)) = R | bd&-16 | 8
	e = R
	f = c
	goto c
}
func Fn15049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, aW, D, E, aX, V, W, aY, aZ, X, cq, cr, a0, l, k, a1 i
	var Y, Z, a2, a3, aa, cs, ct, a4, t, w, a5, ab, ac, a6, a7, ad i
	var cu, cv, a8, a9, F, G, ba, ae, af, bb, bc, ag, cw, cx, bd, J i
	var be, ah, ai, bf, bg, aj, cy, cz, bh, h, n, bi, x, y, cA, K i
	var bj, bk, bl, cB, cC, ak, cD, r, bm, cE, bn, bo, cF, bp, bq, cG i
	var e, j, z, A, B, cH, L, br, bs, bt, cI, cJ, al, cK, s, bu i
	var cL, bv, bw, cM, bx, by, cN, bz, N, O, bA, am, an, bB, bC, ao i
	var cO, cP, bD, d, P, bE, ap, aq, bF, bG, ar, cQ, cR, bH, Q, bI i
	var as, at, bJ, bK, au, cS, cT, bL, R, bM, av, aw, bN, bO, ax, cU i
	var cV, bP, o, b, bQ, ay, az, bR, bS, aA, cW, cX, bT, c, bU, aB i
	var aC, bV, bW, aD, cY, cZ, bX, bY, bZ, aE, aF, b0, b1, aG, c0, c1 i
	var b2, b3, aH, aI, b4, b5, aJ, c2, c3, b6, b7, b8, b9, aK, C, aL i
	var aM, aN, aO, aP, q, S, ca, aQ, aR, cb, cc, aS, c4, c5, cd, T i
	var ce, cf, cg, U, ch, aT, aU, ci, cj, aV, c6, c7, ck, cl, cm, cn i
	var co, cp, f i
	g = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		f = g
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	bQ = 26
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 2))))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 2))))
	if u(ay) < u(az) {
		goto l
	}
	bR = az
m:
	bS = Fn9463(m, o+bQ, b+bQ, bR)
	a = m.M
	if bS != 0 {
		goto n
	}
	aA = az - ay
o:
	if aA != 0 {
		bT = aA
		goto p
	}
	cW = *I(p.Add(a, u(b)))
	cX = *I(p.Add(a, u(o)))
	bT = cW - cX
p:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bU = 26
	aB = i(*H(p.Add(a, v(u(o))+20)))
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))))
	if u(aB) < u(aC) {
		goto q
	}
	bV = aC
r:
	bW = Fn9463(m, c+bU, o+bU, bV)
	a = m.M
	if bW != 0 {
		goto s
	}
	aD = aC - aB
t:
	if aD != 0 {
		bX = aD
		goto u
	}
	cY = *I(p.Add(a, u(o)))
	cZ = *I(p.Add(a, u(c)))
	bX = cY - cZ
u:
	bY = i(u(bX) >> 31)
	if i(u(bT)>>31) != 0 {
		goto v
	}
	if bY == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = c
	bZ = 26
	aE = i(*H(p.Add(a, v(u(b))+20)))
	aF = i(*H(p.Add(a, v(u(c))+20)))
	if u(aE) < u(aF) {
		goto w
	}
	b0 = aF
x:
	b1 = Fn9463(m, c+bZ, b+bZ, b0)
	a = m.M
	if b1 != 0 {
		goto y
	}
	aG = aF - aE
z:
	if aG != 0 {
		b2 = aG
		goto A
	}
	c0 = *I(p.Add(a, u(b)))
	c1 = *I(p.Add(a, u(c)))
	b2 = c0 - c1
A:
	if i(u(b2)>>31) == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = c
b:
	b7 = l0 + 12
	if b7 == l1 {
		f = g
		goto a
	}
	b8 = 8
	aK = l0 + b8
	aL = b7
	aN = b8
	aP = 0
	b9 = aK
	C = aL
	aM = aN
	aO = aP
B:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	ca = 26
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 2))))
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 2))))
	if u(aQ) < u(aR) {
		goto C
	}
	cb = aR
D:
	cc = Fn9463(m, q+ca, S+ca, cb)
	a = m.M
	if cc != 0 {
		goto E
	}
	aS = aR - aQ
F:
	if aS != 0 {
		cd = aS
		goto G
	}
	c4 = *I(p.Add(a, u(S)))
	c5 = *I(p.Add(a, u(q)))
	cd = c4 - c5
G:
	if i(u(cd)>>31) == 0 {
		cn = aO
		goto g
	}
	T = aM
	ce = S
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+T+4)), 0, 4))) = ce
	if T != 0 {
		goto I
	}
	cl = l0
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = q
	cm = aO + 1
	if cm != 8 {
		cn = cm
		goto g
	}
	return base.B2i32(C+4 == l1)
a:
	return f
k:
	e = l0 + 4
	j = l0 + 8
	z = l0 + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cH = Fn15047(m, A, B)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	br = Fn15047(m, L, A)
	a = m.M
	if cH != 0 {
		goto K
	}
	if br != 0 {
		goto L
	}
	s = L
c:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cL = Fn15047(m, bu, s)
	a = m.M
	if cL == 0 {
		goto e
	}
	*I(p.Add(a, u(j))) = bu
	*I(p.Add(a, u(z))) = s
	bv = *I(p.Add(a, u(j)))
	bw = *I(p.Add(a, u(e)))
	cM = Fn15047(m, bv, bw)
	a = m.M
	if cM == 0 {
		goto e
	}
	*I(p.Add(a, u(e))) = bv
	*I(p.Add(a, u(j))) = bw
	bx = *I(p.Add(a, u(e)))
	by = *I(p.Add(a, u(l0)))
	cN = Fn15047(m, bx, by)
	a = m.M
	if cN == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = bx
	*I(p.Add(a, u(e))) = by
e:
	bz = l1 + -4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bA = 26
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 2))))
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 2))))
	if u(am) < u(an) {
		goto M
	}
	bB = an
N:
	bC = Fn9463(m, N+bA, O+bA, bB)
	a = m.M
	if bC != 0 {
		goto O
	}
	ao = an - am
P:
	if ao != 0 {
		bD = ao
		goto Q
	}
	cO = *I(p.Add(a, u(O)))
	cP = *I(p.Add(a, u(N)))
	bD = cO - cP
Q:
	if i(u(bD)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, u(z))) = N
	*I(p.Add(a, u(bz))) = O
	d = *I(p.Add(a, u(z)))
	P = *I(p.Add(a, u(j)))
	bE = 26
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 2))))
	if u(ap) < u(aq) {
		goto R
	}
	bF = aq
S:
	bG = Fn9463(m, d+bE, P+bE, bF)
	a = m.M
	if bG != 0 {
		goto T
	}
	ar = aq - ap
U:
	if ar != 0 {
		bH = ar
		goto V
	}
	cQ = *I(p.Add(a, u(P)))
	cR = *I(p.Add(a, u(d)))
	bH = cQ - cR
V:
	if i(u(bH)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, u(z))) = P
	*I(p.Add(a, u(j))) = d
	Q = *I(p.Add(a, u(e)))
	bI = 26
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 2))))
	at = i(*H(p.Add(a, v(u(d))+20)))
	if u(as) < u(at) {
		goto W
	}
	bJ = at
X:
	bK = Fn9463(m, d+bI, Q+bI, bJ)
	a = m.M
	if bK != 0 {
		goto Y
	}
	au = at - as
Z:
	if au != 0 {
		bL = au
		goto aa
	}
	cS = *I(p.Add(a, u(Q)))
	cT = *I(p.Add(a, u(d)))
	bL = cS - cT
aa:
	if i(u(bL)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = Q
	*I(p.Add(a, v(u(l0))+4)) = d
	R = *I(p.Add(a, u(l0)))
	bM = 26
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 2))))
	aw = i(*H(p.Add(a, v(u(d))+20)))
	if u(av) < u(aw) {
		goto ab
	}
	bN = aw
ac:
	bO = Fn9463(m, d+bM, R+bM, bN)
	a = m.M
	if bO != 0 {
		goto ad
	}
	ax = aw - av
ae:
	if ax != 0 {
		bP = ax
		goto af
	}
	cU = *I(p.Add(a, u(R)))
	cV = *I(p.Add(a, u(d)))
	bP = cU - cV
af:
	if i(u(bP)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = R
	*I(p.Add(a, u(l0))) = d
	return 1
j:
	h = l0 + 4
	n = l0 + 8
	bi = l1 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cA = Fn15047(m, x, y)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bj = Fn15047(m, K, x)
	a = m.M
	if cA != 0 {
		goto ag
	}
	if bj != 0 {
		goto ah
	}
	r = K
d:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	cE = Fn15047(m, bm, r)
	a = m.M
	if cE == 0 {
		goto f
	}
	*I(p.Add(a, u(n))) = bm
	*I(p.Add(a, u(bi))) = r
	bn = *I(p.Add(a, u(n)))
	bo = *I(p.Add(a, u(h)))
	cF = Fn15047(m, bn, bo)
	a = m.M
	if cF == 0 {
		goto f
	}
	*I(p.Add(a, u(h))) = bn
	*I(p.Add(a, u(n))) = bo
	bp = *I(p.Add(a, u(h)))
	bq = *I(p.Add(a, u(l0)))
	cG = Fn15047(m, bp, bq)
	a = m.M
	if cG == 0 {
		goto f
	}
	*I(p.Add(a, u(l0))) = bp
	*I(p.Add(a, u(h))) = bq
f:
	return 1
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	a1 = 26
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 2))))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 2))))
	if u(Y) < u(Z) {
		goto ai
	}
	a2 = Z
aj:
	a3 = Fn9463(m, l+a1, k+a1, a2)
	a = m.M
	if a3 != 0 {
		goto ak
	}
	aa = Z - Y
al:
	if aa != 0 {
		a4 = aa
		goto am
	}
	cs = *I(p.Add(a, u(k)))
	ct = *I(p.Add(a, u(l)))
	a4 = cs - ct
am:
	t = l1 + -4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a5 = 26
	ab = i(*H(p.Add(a, v(u(l))+20)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 2))))
	if u(ab) < u(ac) {
		goto an
	}
	a6 = ac
ao:
	a7 = Fn9463(m, w+a5, l+a5, a6)
	a = m.M
	if a7 != 0 {
		goto ap
	}
	ad = ac - ab
aq:
	if ad != 0 {
		a8 = ad
		goto ar
	}
	cu = *I(p.Add(a, u(l)))
	cv = *I(p.Add(a, u(w)))
	a8 = cu - cv
ar:
	a9 = i(u(a8) >> 31)
	if i(u(a4)>>31) != 0 {
		goto as
	}
	if a9 == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, u(t))) = l
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	ba = 26
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 2))))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 2))))
	if u(ae) < u(af) {
		goto at
	}
	bb = af
au:
	bc = Fn9463(m, F+ba, G+ba, bb)
	a = m.M
	if bc != 0 {
		goto av
	}
	ag = af - ae
aw:
	if ag != 0 {
		bd = ag
		goto ax
	}
	cw = *I(p.Add(a, u(G)))
	cx = *I(p.Add(a, u(F)))
	bd = cw - cx
ax:
	if i(u(bd)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, u(l0))) = F
	return 1
h:
	aW = l1 + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aX = 26
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 2))))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 2))))
	if u(V) < u(W) {
		goto ay
	}
	aY = W
az:
	aZ = Fn9463(m, D+aX, E+aX, aY)
	a = m.M
	if aZ != 0 {
		goto aA
	}
	X = W - V
aB:
	if X != 0 {
		a0 = X
		goto aC
	}
	cq = *I(p.Add(a, u(E)))
	cr = *I(p.Add(a, u(D)))
	a0 = cq - cr
aC:
	if i(u(a0)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, u(l0))) = D
	*I(p.Add(a, u(aW))) = E
	return 1
ay:
	aY = V
	goto az
aA:
	X = aZ
	goto aB
ai:
	a2 = Y
	goto aj
ak:
	aa = a3
	goto al
an:
	a6 = ab
	goto ao
ap:
	ad = a7
	goto aq
as:
	if a9 == 0 {
		goto aD
	}
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(t))) = k
	return 1
at:
	bb = ae
	goto au
av:
	ag = bc
	goto aw
aD:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = l
	J = *I(p.Add(a, u(t)))
	be = 26
	ah = i(*H(p.Add(a, v(u(k))+20)))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 2))))
	if u(ah) < u(ai) {
		goto aE
	}
	bf = ai
aF:
	bg = Fn9463(m, J+be, k+be, bf)
	a = m.M
	if bg != 0 {
		goto aG
	}
	aj = ai - ah
aH:
	if aj != 0 {
		bh = aj
		goto aI
	}
	cy = *I(p.Add(a, u(k)))
	cz = *I(p.Add(a, u(J)))
	bh = cy - cz
aI:
	if i(u(bh)>>31) == 0 {
		f = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = J
	*I(p.Add(a, u(t))) = k
	return 1
aE:
	bf = ah
	goto aF
aG:
	aj = bg
	goto aH
ag:
	if bj == 0 {
		goto aJ
	}
	*I(p.Add(a, u(l0))) = K
aK:
	*I(p.Add(a, u(n))) = y
	r = y
	goto d
ah:
	*I(p.Add(a, u(h))) = K
	*I(p.Add(a, u(n))) = x
	bk = *I(p.Add(a, u(h)))
	bl = *I(p.Add(a, u(l0)))
	cB = Fn15047(m, bk, bl)
	a = m.M
	if cB == 0 {
		r = x
		goto d
	}
	*I(p.Add(a, u(l0))) = bk
	*I(p.Add(a, u(h))) = bl
	cC = *I(p.Add(a, u(n)))
	r = cC
	goto d
aJ:
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, u(h))) = y
	ak = *I(p.Add(a, u(n)))
	cD = Fn15047(m, ak, y)
	a = m.M
	if cD == 0 {
		r = ak
		goto d
	}
	*I(p.Add(a, u(h))) = ak
	goto aK
K:
	if br == 0 {
		goto aL
	}
	*I(p.Add(a, u(l0))) = L
aM:
	*I(p.Add(a, u(j))) = B
	s = B
	goto c
L:
	*I(p.Add(a, u(e))) = L
	*I(p.Add(a, u(j))) = A
	bs = *I(p.Add(a, u(e)))
	bt = *I(p.Add(a, u(l0)))
	cI = Fn15047(m, bs, bt)
	a = m.M
	if cI == 0 {
		s = A
		goto c
	}
	*I(p.Add(a, u(l0))) = bs
	*I(p.Add(a, u(e))) = bt
	cJ = *I(p.Add(a, u(j)))
	s = cJ
	goto c
aL:
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, u(e))) = B
	al = *I(p.Add(a, u(j)))
	cK = Fn15047(m, al, B)
	a = m.M
	if cK == 0 {
		s = al
		goto c
	}
	*I(p.Add(a, u(e))) = al
	goto aM
M:
	bB = am
	goto N
O:
	ao = bC
	goto P
R:
	bF = ap
	goto S
T:
	ar = bG
	goto U
W:
	bJ = as
	goto X
Y:
	au = bK
	goto Z
ab:
	bN = av
	goto ac
ad:
	ax = bO
	goto ae
l:
	bR = ay
	goto m
n:
	aA = bS
	goto o
q:
	bV = aB
	goto r
s:
	aD = bW
	goto t
v:
	if bY == 0 {
		goto aN
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, u(l0))) = c
	goto b
w:
	b0 = aE
	goto x
y:
	aG = b1
	goto z
aN:
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = o
	b3 = 26
	aH = i(*H(p.Add(a, v(u(b))+20)))
	aI = i(*H(p.Add(a, v(u(c))+20)))
	if u(aH) < u(aI) {
		goto aO
	}
	b4 = aI
aP:
	b5 = Fn9463(m, c+b3, b+b3, b4)
	a = m.M
	if b5 != 0 {
		goto aQ
	}
	aJ = aI - aH
aR:
	if aJ != 0 {
		b6 = aJ
		goto aS
	}
	c2 = *I(p.Add(a, u(b)))
	c3 = *I(p.Add(a, u(c)))
	b6 = c2 - c3
aS:
	if i(u(b6)>>31) == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, v(u(l0))+4)) = c
	goto b
aO:
	b4 = aH
	goto aP
aQ:
	aJ = b5
	goto aR
aT:
	f = 1
	goto a
g:
	co = 4
	cp = C + co
	if cp != l1 {
		aK = C
		aL = cp
		aN = aM + co
		aP = cn
		b9 = aK
		C = aL
		aM = aN
		aO = aP
		goto B
	}
	goto aT
C:
	cb = aQ
	goto D
E:
	aS = cc
	goto F
aU:
	cl = cg + 4
	goto J
I:
	cf = T + -4
	cg = cf + l0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	ch = 26
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 2))))
	aU = i(*H(p.Add(a, v(u(q))+20)))
	if u(aT) < u(aU) {
		goto aV
	}
	ci = aU
aW:
	cj = Fn9463(m, q+ch, U+ch, ci)
	a = m.M
	if cj != 0 {
		goto aX
	}
	aV = aU - aT
aY:
	if aV != 0 {
		ck = aV
		goto aZ
	}
	c6 = *I(p.Add(a, u(U)))
	c7 = *I(p.Add(a, u(q)))
	ck = c6 - c7
aZ:
	if i(u(ck)>>31) != 0 {
		T = cf
		ce = U
		goto H
	}
	goto aU
aV:
	ci = aT
	goto aW
aX:
	aV = cj
	goto aY
}
func Fn15970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a1, b, a2, a3, a4, o, c, a5, a6, a7, A, a8, a9, C, q, ba i
	var r, bb, bc, D, bd, be, E, ar, F, bf, as, at, h, bg, au, bh i
	var d, bi, bj, G, av, bk, H, aw, ax, bl, K, L, bm, bn, N, ay i
	var s, az, O, aA, aB, aC, P, bo, Q, R, bp, aD, S, bq, T, br i
	var bs, U, bt, aE, aF, l, bu, aG, bv, bw, bx, by, bz, t, bA, g i
	var bB, bC, aH, w, bD, bE, bF, e, bG, bH, V, aI, bI, W, aJ, aK i
	var bJ, X, Y, bK, bL, Z, aL, x, aM, aa, aN, aO, aP, ab, bM, ac i
	var ad, bN, aQ, ae, bO, af, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var aR, y, bZ, b0, b1, f, b2, b3, ag, aS, b4, ah, aT, aU, b5, ai i
	var aj, b6, b7, ak, aV, z, aW, al, aX, aY, aZ, am, b8, an, ao, b9 i
	var a0, ap, ca, aq, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, n i
	var ct, cu, cv j
	_, _, _, _, _, _, _, _, _ = bv, by, bR, bU, cd, cg, ck, cn, cr
	a1 = m.G0
	b = a1 - 64
	m.G0 = b
	a2 = Fn24124(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 5216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	switch a5 + 1 {
	case 0, 1:
		n = 0
		goto c
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
b:
	n = 1
c:
	m.G0 = b + 64
	return n
a:
	return 0
u:
	cr = Fn9629(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
f:
	Fn5659(m, g)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
v:
	cn = Fn9629(m, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn3734(m, w, 510905, 2516)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto f
w:
	ck = Fn9629(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn3734(m, y, 510905, 2530)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto f
g:
	n = 0
	goto c
t:
	bc = *I(p.Add(a, v(u(o))+12))
	if bc != 4 {
		goto b
	}
	D = 0
	if c == D {
		E = D
		goto h
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bd != 0 {
		E = D
		goto h
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1968, 4)))
	E = be
h:
	if E != 0 {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if ar == 0 {
		goto i
	}
	F = 0
	if c == F {
		h = F
		goto d
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bf != 0 {
		h = F
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 4)))
	if as == 0 {
		goto x
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 708, 4)))
	if at != 0 {
		h = at
		goto d
	}
x:
	h = 0
d:
	if h != 0 {
		goto y
	}
	au = 1451717
z:
	bh = Fn9471(m, ar, au)
	a = m.M
	if bh == 0 {
		goto i
	}
	d = Fn9626(m, b+48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	av = Fn64572(m, bj, 65536, G, G)
	a = m.M
	if av == G {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 3
A:
	bk = *I(p.Add(a, u(d)))
	H = 0
	aw = Fn64572(m, bk, 2, H, H)
	a = m.M
	if aw == H {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 10289
B:
	ax = 441699
	bl = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, bl, 1024, K, K)
	a = m.M
	if L == K {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ax
	bm = Fn9478(m, ax)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = bm
C:
	bn = *I(p.Add(a, u(d)))
	N = 0
	ay = Fn64572(m, bn, 128, N, N)
	a = m.M
	if ay == N {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 2502
D:
	s = 43
E:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[0]))), 0, 1))))
	if az == 47 {
		goto j
	}
	if az == 92 {
		goto j
	}
	O = -1
	aA = s + O
	if aA != O {
		s = aA
		goto E
	}
	aB = O
F:
	aC = aB + 510906
	P = 0
	bo = *I(p.Add(a, u(d)))
	Q = Fn64572(m, bo, 64, P, P)
	a = m.M
	if Q == P {
		goto G
	}
	if aC != 0 {
		goto H
	}
	R = 9359917
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	bp = Fn9478(m, R)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = bp
G:
	aD = 304661
	S = 0
	bq = *I(p.Add(a, u(d)))
	T = Fn64572(m, bq, 256, S, S)
	a = m.M
	if T == S {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aD
	br = Fn9478(m, aD)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = br
J:
	bs = *I(p.Add(a, v(u(l1))+56))
	U = 0
	if c == U {
		l = U
		goto e
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if bt != 0 {
		l = U
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 4)))
	if aE == 0 {
		goto K
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 708, 4)))
	if aF != 0 {
		l = aF
		goto e
	}
K:
	l = 0
e:
	if l != 0 {
		goto L
	}
	aG = 1451717
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = aG
	*I(p.Add(a, v(u(b))+32)) = bs
	bv = Fn9627(m, d, 10289, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto N
	}
	goto u
s:
	a7 = *I(p.Add(a, v(u(o))+12))
	if a7 != 4 {
		goto b
	}
	A = 0
	if c == A {
		C = A
		goto k
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if a8 != 0 {
		C = A
		goto k
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1968, 4)))
	C = a9
k:
	if C != 0 {
		goto b
	}
	q = Fn290(m, c)
	a = m.M
	if q == 0 {
		r = q
		goto l
	}
	ba = Fn5418(m, q)
	a = m.M
	if ba != 0 {
		r = q
		goto l
	}
	r = 0
l:
	if r == 0 {
		n = 1
		goto c
	}
	Fn5659(m, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
r:
	a6 = *I(p.Add(a, v(u(o))+12))
	n = base.B2i32(a6 != 4)
	goto c
i:
	t = Fn290(m, c)
	a = m.M
	if t == 0 {
		g = t
		goto m
	}
	bA = Fn5418(m, t)
	a = m.M
	if bA != 0 {
		g = t
		goto m
	}
	g = 0
m:
	if g == 0 {
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if bB == 0 {
		goto n
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	aH = 0
	w = Fn5412(m, bC, aH, aH)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l1))+60))
	bF = Fn9471(m, bE, w)
	a = m.M
	if bF == 0 {
		goto O
	}
	e = Fn9626(m, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = 0
	aI = Fn64572(m, bH, 65536, V, V)
	a = m.M
	if aI == V {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 3
P:
	bI = *I(p.Add(a, u(e)))
	W = 0
	aJ = Fn64572(m, bI, 2, W, W)
	a = m.M
	if aJ == W {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 10290
Q:
	aK = 441699
	bJ = *I(p.Add(a, u(e)))
	X = 0
	Y = Fn64572(m, bJ, 1024, X, X)
	a = m.M
	if Y == X {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aK
	bK = Fn9478(m, aK)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = bK
R:
	bL = *I(p.Add(a, u(e)))
	Z = 0
	aL = Fn64572(m, bL, 128, Z, Z)
	a = m.M
	if aL == Z {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 2515
S:
	x = 43
T:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[0]))), 0, 1))))
	if aM == 47 {
		goto o
	}
	if aM == 92 {
		goto o
	}
	aa = -1
	aN = x + aa
	if aN != aa {
		x = aN
		goto T
	}
	aO = aa
U:
	aP = aO + 510906
	ab = 0
	bM = *I(p.Add(a, u(e)))
	ac = Fn64572(m, bM, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto V
	}
	if aP != 0 {
		goto W
	}
	ad = 9359917
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = ad
	bN = Fn9478(m, ad)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = bN
V:
	aQ = 304661
	ae = 0
	bO = *I(p.Add(a, u(e)))
	af = Fn64572(m, bO, 256, ae, ae)
	a = m.M
	if af == ae {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = aQ
	bP = Fn9478(m, aQ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = bP
Y:
	bQ = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = w
	*I(p.Add(a, v(u(b))+16)) = bQ
	bR = Fn9627(m, e, 10290, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto Z
	}
	goto v
y:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	au = bg
	goto z
N:
	bx = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = Fn9629(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
j:
	aB = s
	goto F
H:
	R = aC
	goto I
L:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aG = bu
	goto M
n:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if bX == 0 {
		goto p
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	aR = 0
	y = Fn5412(m, bY, aR, aR)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, v(u(l1))+64))
	b1 = Fn9471(m, b0, y)
	a = m.M
	if b1 == 0 {
		goto aa
	}
	f = Fn9626(m, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = 0
	aS = Fn64572(m, b3, 65536, ag, ag)
	a = m.M
	if aS == ag {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 3
ab:
	b4 = *I(p.Add(a, u(f)))
	ah = 0
	aT = Fn64572(m, b4, 2, ah, ah)
	a = m.M
	if aT == ah {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 10291
ac:
	aU = 441699
	b5 = *I(p.Add(a, u(f)))
	ai = 0
	aj = Fn64572(m, b5, 1024, ai, ai)
	a = m.M
	if aj == ai {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = aU
	b6 = Fn9478(m, aU)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = b6
ad:
	b7 = *I(p.Add(a, u(f)))
	ak = 0
	aV = Fn64572(m, b7, 128, ak, ak)
	a = m.M
	if aV == ak {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = 2529
ae:
	z = 43
af:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[0]))), 0, 1))))
	if aW == 47 {
		goto q
	}
	if aW == 92 {
		goto q
	}
	al = -1
	aX = z + al
	if aX != al {
		z = aX
		goto af
	}
	aY = al
ag:
	aZ = aY + 510906
	am = 0
	b8 = *I(p.Add(a, u(f)))
	an = Fn64572(m, b8, 64, am, am)
	a = m.M
	if an == am {
		goto ah
	}
	if aZ != 0 {
		goto ai
	}
	ao = 9359917
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = ao
	b9 = Fn9478(m, ao)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = b9
ah:
	a0 = 304661
	ap = 0
	ca = *I(p.Add(a, u(f)))
	aq = Fn64572(m, ca, 256, ap, ap)
	a = m.M
	if aq == ap {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = a0
	cb = Fn9478(m, a0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = cb
ak:
	cc = *I(p.Add(a, v(u(l1))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	*I(p.Add(a, u(b))) = cc
	cd = Fn9627(m, f, 10291, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto al
	}
	goto w
O:
	Fn3734(m, w, 510905, 2520)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto n
Z:
	bT = i(m.ExcTag)
	cu = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
o:
	aO = x
	goto U
W:
	ad = aP
	goto X
p:
	Fn5659(m, g)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto g
aa:
	Fn3734(m, y, 510905, 2534)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
al:
	cf = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cg = Fn9629(m, f)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
q:
	aY = z
	goto ag
ai:
	ao = aZ
	goto aj
}
func Fn17827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, c, z, A, s, C, Z, aa, ab, ac, ad, ae, af, ag, D, f i
	var o, t, ah, g, E, F, ai, G, H, aj, ak, al, am, K, an, ao i
	var w, ap, d, L, h, aq, k, ar, as, at, au, av, N, aw, ax, ay i
	var az, aA, l, aB, O, aC, P, aD, aE, aF, x, aG, aH, aI, aJ, n i
	var aK, Q, aL, R, aM, aN, aO, y, aP, aQ, aR, T, aS, aT, q, U i
	var aU, V, W, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, e, bl, bm i
	var bn, r i
	var bo, X, bp, bq, br, bs j
	_, _ = aB, aK
	Y = m.G0
	c = Y - 64
	m.G0 = c
	if l1 == l2 {
		r = l1
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if z == 93 {
		r = l1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	A = l1 + 1
	if A == l2 {
		goto i
	}
	if z != 91 {
		goto i
	}
	s = 0
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	switch C + -58 {
	case 0:
		goto n
	case 1, 2:
		f = l1
		o = s
		t = s
		goto j
	case 3:
		goto o
	default:
	}
	if C == 46 {
		goto p
	}
	D = s
q:
	f = l1
	o = 0
	t = D
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = ah & 1008
	E = base.I32_extend8_s(o)
	if E < 0 {
		goto r
	}
	F = o & 255
s:
	if F != 0 {
		d = f
		goto e
	}
	if g == 64 {
		goto k
	}
	if g == 512 {
		goto k
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	K = ai
t:
	if -1 < E {
		goto u
	}
	*I(p.Add(a, v(u(c))+52)) = 1
	an = *I(p.Add(a, v(u(c))+48))
	w = an
v:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(ap)
	*B(p.Add(a, u(w))) = b(K)
	d = f + 1
e:
	if d == l2 {
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if L == 93 {
		goto l
	}
	h = d + 1
	if h == l2 {
		goto f
	}
	if L != 45 {
		goto f
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aq == 93 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	k = d + 2
	if k == l2 {
		goto g
	}
	ar = i(*B(p.Add(a, u(h))))
	if ar != 91 {
		goto g
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if as != 46 {
		goto g
	}
	at = Fn17862(m, l0, d+3, l2, c+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	q = at
h:
	U = c + 56
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aU
	V = 0
	*I(p.Add(a, u(U))) = V
	W = c + 40
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aV
	bo = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = bo
	X = 0
	*J(p.Add(a, v(u(c))+48)) = X
	bp = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+32)) = X
	*J(p.Add(a, u(c))) = bp
	Fn17866(m, l3, c+16, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto w
	}
	bc = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bc {
		goto x
	}
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
x:
	bf = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bf {
		goto y
	}
	bg = *I(p.Add(a, v(u(c))+16))
	bh = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
y:
	bi = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bi {
		goto z
	}
	bj = *I(p.Add(a, v(u(c))+32))
	bk = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
z:
	e = q
b:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bl {
		r = e
		goto d
	}
	bm = *I(p.Add(a, v(u(c))+48))
	bn = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
	r = e
d:
	m.G0 = c + 64
	return r
a:
	a8 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < a9 {
		goto A
	}
	ba = *I(p.Add(a, v(u(c))+48))
	bb = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	return 0
i:
	D = 0
	goto q
p:
	ad = Fn17862(m, l0, l1+2, l2, c+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+52))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	f = ad
	o = ag
	t = af
	goto j
n:
	ab = Fn17861(m, l0, l1+2, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	goto b
o:
	Z = Fn17860(m, l0, l1+2, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
	goto b
r:
	F = t
	goto s
k:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G != 92 {
		K = G
		goto t
	}
	H = f + 1
	if g != 512 {
		goto B
	}
	aj = Fn17863(m, l0, H, l2, c+48, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = aj
	goto e
B:
	al = Fn17864(m, l0, H, l2, c+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
	goto e
u:
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))) = b(ao)
	w = c + 48
	goto v
c:
	a4 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a5 {
		goto C
	}
	a6 = *I(p.Add(a, v(u(c))+32))
	a7 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
m:
	aS = 0
	*B(p.Add(a, v(u(c))+33)) = b(aS)
	*B(p.Add(a, v(u(c))+32)) = b(T)
	aT = 1
	*B(p.Add(a, v(u(c))+43)) = b(aT)
	q = k
	goto h
l:
	aJ = *I(p.Add(a, v(u(c))+52))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	aK = base.B2i32(n < 0)
	if n < 0 {
		goto D
	}
	Q = n
E:
	switch Q {
	case 0:
		e = d
		goto b
	case 1:
		goto F
	default:
	}
	aO = *I(p.Add(a, v(u(c))+48))
	if n < 0 {
		goto G
	}
	y = c + 48
H:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	Fn17865(m, l3, aP, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = d
	goto b
f:
	aA = *I(p.Add(a, v(u(c))+52))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	aB = base.B2i32(l < 0)
	if l < 0 {
		goto I
	}
	O = l
J:
	switch O {
	case 0:
		e = d
		goto b
	case 1:
		goto K
	default:
	}
	aF = *I(p.Add(a, v(u(c))+48))
	if l < 0 {
		goto L
	}
	x = c + 48
M:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	Fn17865(m, l3, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = d
	goto b
g:
	if g == 64 {
		goto N
	}
	if g != 512 {
		av = i(*B(p.Add(a, u(h))))
		T = av
		goto m
	}
N:
	N = i(*B(p.Add(a, u(h))))
	if N != 92 {
		T = N
		goto m
	}
	if g != 512 {
		goto O
	}
	aw = Fn17863(m, l0, k, l2, c+32, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	q = aw
	goto h
O:
	ay = Fn17864(m, l0, k, l2, c+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	q = ay
	goto h
K:
	aC = *I(p.Add(a, v(u(c))+48))
	if l < 0 {
		goto P
	}
	P = c + 48
Q:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	Fn17826(m, l3, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = d
	goto b
I:
	O = aA
	goto J
P:
	P = aC
	goto Q
L:
	x = aF
	goto M
F:
	aL = *I(p.Add(a, v(u(c))+48))
	if n < 0 {
		goto R
	}
	R = c + 48
S:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	Fn17826(m, l3, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = d
	goto b
D:
	Q = aJ
	goto E
R:
	R = aL
	goto S
G:
	y = aO
	goto H
w:
	aX = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aY {
		goto T
	}
	aZ = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
T:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < a1 {
		goto U
	}
	a2 = *I(p.Add(a, v(u(c))+16))
	a3 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto c
}
func Fn19009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, ap, bf, bg, aq, c, ar, o, as, B, at, C, E, bh, F i
	var bi, bj, f, bk, q, au, G, av, H, K, bl, L, N, r, O, bm i
	var P, aw, Q, ax, R, S, bn, T, ay, az, aA, U, V, bo, e, aB i
	var g, W, X, aC, Y, Z, bp, h, aD, bq, br, aE, aF, aG, aH, bs i
	var bt, aI, bu, aa, aJ, ab, aK, ac, ad, bv, ae, k i
	var bw, aL, aM, bx, s, t, w, aN, x, aO, aP, aQ d
	var aR, by, af, bz, aS, aT, aU, bA, aV, ag, aW, aX, aY, bB, aZ, ah j
	var ai, y, l, aj, a0, a1, n, ak, z, A, a2, a3, al, a4, a5, a6 j
	var am, a7, an, bC, a8, a9, ba, bD, bE, bF, bG, bH, bI, bJ, bK, ao j
	var bb, bc, bd j
	_, _ = bk, bq
	be = m.G0
	b = be - 240
	m.G0 = b
	ap = 1
	if l2 == 0 {
		k = ap
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bf == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
h:
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = bw
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = bg
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	c = l1 + 80
	if aq == c {
		goto i
	}
	ar = l0 + 72
	o = aq
	aR = 0
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if as == 0 {
		goto k
	}
	B = as
l:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if at != 0 {
		B = at
		goto l
	}
	F = B
m:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 8)))
	af = by + aR
	if F != c {
		o = F
		aR = af
		goto j
	}
	if base.B2i32(af == 0) == 0 {
		goto n
	}
i:
	bz = *J(p.Add(a, v(u(l1))+24))
	if bz == 0 {
		goto o
	}
	aL = d(1)
p:
	*D(p.Add(a, v(u(l0))+16)) = aL
	k = 0
a:
	m.G0 = b + 240
	return k
n:
	aS = *J(p.Add(a, v(u(l1))+24))
	aM = base.F64_convert_i64_u(aS + af)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(aS), aM)
	bi = Fn19007(m, ar, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	if bi != 0 {
		k = ap
		goto a
	}
	aT = 0
	f = *I(p.Add(a, v(u(l1))+76))
	bk = base.B2i32(f == c)
	if f == c {
		ag = aT
		goto q
	}
	aU = aT
	q = f
r:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if au == 0 {
		goto s
	}
	G = au
t:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if av != 0 {
		G = av
		goto t
	}
	L = G
u:
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 8)))
	aV = bA + aU
	if L != c {
		aU = aV
		q = L
		goto r
	}
	ag = aV
q:
	if l2 == 1 {
		z = ag
		goto b
	}
	aW = 1
	aX = ag << (uint(aW) % 64)
	aY = base.I64_extend_i32_u(l2 + -1)
	bB = base.I64_div_u_s(aX, aY)
	aZ = bB + aW
	if v(aX) < v(aY) {
		z = aZ
		goto b
	}
	ah = aZ
	N = 0
	ai = 0
v:
	y = j(v(ah+ai) >> 1)
	if f == c {
		goto e
	}
	l = 0
	r = f
	O = 1
w:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 8)))
	if base.B2i32(l == 0) == 0 {
		goto x
	}
	a1 = 0
	P = O
y:
	if u(P) <= u(l2) {
		goto z
	}
	n = ah
	ak = y
A:
	if v(n) <= v(ak+1) {
		z = n
		goto b
	}
	if u(N) < 9 {
		ah = n
		N = N + 1
		ai = ak
		goto v
	}
	z = n
b:
	ay = 0
	if f == c {
		k = ay
		goto a
	}
	az = b + 188
	aA = b + 132
	U = b + 20
	V = b + 76
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	A = 0
	e = f
	a2 = A
	a3 = A
	aB = bo
	g = f + 16
	al = A
	a4 = A
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if W == 0 {
		goto C
	}
	X = W
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aC != 0 {
		X = aC
		goto D
	}
	h = X
E:
	aD = aB + -1
	a5 = 1
	a6 = al + a5
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	a7 = am + a3
	an = a2 + base.I64_extend_i32_u(base.B2i32(am == a5))
	bq = base.B2i32(h == c)
	if h == c {
		goto c
	}
	br = *I(p.Add(a, v(u(l0))+80))
	if u(aD) <= u(l2+(br^-1)) {
		goto c
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8)))
	a8 = am + a4
	if v(z) < v(bC+a8) {
		goto c
	}
	bb = an
	aa = W
	aJ = g
	bc = a6
	bd = a8
F:
	if aa == 0 {
		goto G
	}
	ab = aa
H:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aK != 0 {
		ab = aK
		goto H
	}
	ae = ab
I:
	if ae != c {
		e = ae
		a2 = bb
		a3 = a7
		aB = aD
		g = aJ
		al = bc
		a4 = bd
		goto B
	}
	k = ay
	goto a
k:
	C = o
J:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != bh {
		C = E
		goto J
	}
	F = E
	goto m
o:
	aL = d(0)
	goto p
d:
	return 0
s:
	H = q
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != bl {
		H = K
		goto K
	}
	L = K
	goto u
e:
	n = y
	ak = ai
	goto A
x:
	bm = base.B2i32(v(y) < v(aj+l))
	if v(y) < v(aj+l) {
		goto L
	}
	a0 = l
M:
	a1 = a0
	P = O + bm
	goto y
L:
	a0 = 0
	goto M
z:
	aw = *I(p.Add(a, v(u(r))+4))
	if aw == 0 {
		goto N
	}
	Q = aw
O:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ax != 0 {
		Q = ax
		goto O
	}
	T = Q
P:
	if T != c {
		l = a1 + aj
		r = T
		O = P
		goto w
	}
	goto e
N:
	R = r
Q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != bn {
		R = S
		goto Q
	}
	T = S
	goto P
R:
	k = 1
	goto a
C:
	Y = e
S:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if Y != bp {
		Y = Z
		goto S
	}
	h = Z
	goto E
c:
	if base.B2i32(al == 0) == 0 {
		goto T
	}
	ba = 1
U:
	aF = b + 64
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = bD
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = bE
	base.MemoryCopy(m, V, g+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = V
	aG = b + 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, u(b))) = bG
	aH = 36
	base.MemoryCopy(m, U, e+aH, aH)
	bH = *J(p.Add(a, u(aF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = bH
	*I(p.Add(a, v(u(b))+16)) = U
	bI = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = bI
	base.MemoryCopy(m, aA, V, i(36))
	bJ = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = bJ
	bK = *J(p.Add(a, u(aG)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = bK
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = aA
	base.MemoryCopy(m, az, U, i(36))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8))) = ba
	*D(p.Add(a, v(u(b))+224)) = base.F64_div(base.F64_convert_i64_u(a7), aM)
	*I(p.Add(a, v(u(b))+184)) = az
	bs = Fn19008(m, ar, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	if bs != 0 {
		goto R
	}
	if h == c {
		goto V
	}
	aI = h + 16
W:
	bu = *I(p.Add(a, v(u(e))+4))
	ao = 0
	bb = ao
	aa = bu
	aJ = aI
	bc = ao
	bd = ao
	goto F
T:
	bx = *D(p.Add(a, v(u(l1))+8))
	s = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), bx)), base.F64_convert_i64_u(an))
	a9 = base.I64_reinterpret_f64(s)
	aE = base.I32_wrap_i64(j(v(a9)>>52)) & 2047
	if 1074 < u(aE) {
		aP = s
		goto f
	}
	if 1021 < u(aE) {
		goto X
	}
	aQ = base.F64_mul(s, d(0))
Y:
	ba = a6 - an + base.I64_trunc_sat_f64_u(aQ)
	goto U
f:
	aQ = aP
	goto Y
X:
	t = base.F64_abs(s)
	w = base.F64_sub(base.F64_add(base.F64_add(t, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), t)
	if base.F64_gt(w, d(0.5)) == 0 {
		goto Z
	}
	x = base.F64_add(base.F64_add(t, w), d(-1))
g:
	if a9 < 0 {
		goto aa
	}
	aO = x
ab:
	aP = aO
	goto f
Z:
	aN = base.F64_add(t, w)
	if base.F64_le(w, d(-0.5)) == 0 {
		x = aN
		goto g
	}
	x = base.F64_add(aN, d(1))
	goto g
aa:
	aO = base.F64_neg(x)
	goto ab
V:
	aI = g
	goto W
G:
	ac = e
ac:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ac != bv {
		ac = ad
		goto ac
	}
	ae = ad
	goto I
}
func Fn22241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, ax, c, H, s, K, t, L, N, O, P, Q, ay, az, l, n i
	var R, aA, w, T, aB, aC, U, V, x, W, X, Y, y, Z, aD, aa i
	var z, d, ab, ac, aE, ad, ae, aF, aG, af, aH, ag, aI, ah, aJ, aK i
	var aL, aM, ai, aN, aO, aP, aQ, aj, aR, ak, aS, aT, aU, aV, aW, al i
	var e, g, aX, aY, aZ, A, a0, a1, am, C, a2, a3, a4, a5, a6, a7 i
	var a8, a9, o, an, ao, ap, ba, q, aq, ar, bb, as, D, at, au, av i
	var E, aw, f i
	var r, bc, bd, F, be, bf, bg, G, bh, bi, bj, bk j
	_, _, _ = aJ, aL, aN
	h = 0
	ax = m.G0
	c = ax - 1328
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1320, 4))) = H
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1308)), 0, 1))) = b(h)
	*J(p.Add(a, v(u(c))+1300)) = 0
	*J(p.Add(a, v(u(c))+1292)) = 2199023256064
	s = 18399584
	*I(p.Add(a, v(u(c))+1288)) = s
	*I(p.Add(a, v(u(c))+1284)) = s
	*I(p.Add(a, v(u(c))+1280)) = h
	*I(p.Add(a, v(u(c))+1316)) = h
	*I(p.Add(a, v(u(c))+1312)) = 4192
	*I(p.Add(a, v(u(c))+1272)) = h
	base.MemoryFill(m, c+752, i(0), i(512))
	base.MemoryFill(m, c+240, i(0), i(512))
	K = 1
	*B(p.Add(a, v(u(c))+239)) = b(K)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = r
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = t
	*J(p.Add(a, v(u(c))+56)) = r
	*J(p.Add(a, v(u(c))+48)) = 1
	*I(p.Add(a, v(u(c))+44)) = K
	*J(p.Add(a, v(u(c))+36)) = 8589934592
	L = 9359917
	*I(p.Add(a, v(u(c))+24)) = L
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = 488210
	*J(p.Add(a, v(u(c))+112)) = 4294967305
	*J(p.Add(a, v(u(c))+104)) = r
	*I(p.Add(a, v(u(c))+96)) = L
	*I(p.Add(a, v(u(c))+92)) = t
	*I(p.Add(a, v(u(c))+88)) = 214899
	N = c + 239
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = N
	*I(p.Add(a, v(u(c))+100)) = c + 1272
	base.MemoryFill(m, c+160, i(0), i(72))
	base.MemoryFill(m, c+120, i(0), i(36))
	*I(p.Add(a, v(u(c))+184)) = 1
	O = H << 2
	P = (O + 51) & -8
	if P == 0 {
		l = O
		n = s
		goto f
	}
	Q = Fn52150(m, c+1280, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	az = *I(p.Add(a, u(l1)))
	l = az << 2
	n = Q
f:
	R = l + 4
	if R == 0 {
		goto h
	}
	base.MemoryFill(m, n, i(0), R)
h:
	*I(p.Add(a, v(u(c))+1276)) = n
	if l == 0 {
		goto i
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, n, aA, l)
i:
	w = 0
	T = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))) = b(T)
	aB = Fn52367(m, c+1320, c+1276, c+16, w, w, T, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto j
	}
	U = 1
	V = *I(p.Add(a, v(u(c))+1280))
	if V == 0 {
		f = U
		goto b
	}
	x = V
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	if W != 0 {
		x = W
		goto k
	}
	f = U
b:
	m.G0 = c + 1328
	return f
l:
	*I(p.Add(a, k[1])) = l0
	f = ap
	goto b
g:
	au = 1
	av = *I(p.Add(a, v(u(c))+1280))
	if av == 0 {
		f = au
		goto b
	}
	E = av
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if aw != 0 {
		E = aw
		goto m
	}
	f = au
	goto b
a:
	bb = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4)))
	if as == 0 {
		goto n
	}
	D = as
o:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if at != 0 {
		D = at
		goto o
	}
n:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	return 0
j:
	X = 0
	*B(p.Add(a, k[2])) = b(X)
	Y = *I(p.Add(a, v(u(c))+1280))
	if Y == X {
		goto p
	}
	*I(p.Add(a, v(u(c))+1280)) = 0
	y = Y
q:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if Z != 0 {
		y = Z
		goto q
	}
p:
	aD = i(*B(p.Add(a, v(u(c))+239)))
	*B(p.Add(a, k[3])) = b(aD)
	aa = *I(p.Add(a, v(u(c))+1272))
	if aa != 0 {
		ah = aa
		goto r
	}
	z = c + 240
	d = 0
s:
	ab = z + d
	if 510 == d {
		goto t
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(ac)
	if ac != 0 {
		d = d + 1
		goto s
	}
u:
	if d == 0 {
		goto c
	}
	ad = z + d
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+-1)), 0, 1))))
	if ae == 0 {
		goto d
	}
	if ae == 47 {
		goto d
	}
	aF = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aF)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+1)), 0, 1))) = b(aG)
c:
	af = c + 240
	aH = *I(p.Add(a, k[5]))
	ag = Fn52134(m, af, af, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1272)) = ag
	ah = ag
r:
	aJ = Fn52138(m, c+752, ah)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn52236(m, 18401024, c+752, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ai = 18401024
	aN = Fn52138(m, ai, ai)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn52070(m, c+752, 253149, 18401024, 357425, 68)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto v
	}
	f = 1
	goto b
t:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+d)), 0, 1))) = b(aE)
	goto u
d:
	goto c
v:
	aj = Fn9646(m, c+4, c+752)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = l0 + 336
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 347, 1))))
	if -1 < aS {
		goto w
	}
	aT = *I(p.Add(a, v(u(l0))+336))
	aU = *I(p.Add(a, v(u(l0))+344))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
w:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = bc
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aj+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 4))) = aV
	aW = *I(p.Add(a, v(u(l0))+340))
	al = i(*S(p.Add(a, v(u(l0))+347)))
	if al < 0 {
		goto x
	}
	e = al
y:
	g = Fn14961(m, c+4, e+7, c+1327)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aZ < 0 {
		goto z
	}
	A = g
A:
	if e == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	a0 = *I(p.Add(a, v(u(l0))+336))
	a1 = i(*S(p.Add(a, v(u(l0))+347)))
	if a1 < 0 {
		goto B
	}
	am = ak
C:
	base.MemoryCopy(m, A, am, e)
e:
	C = A + e
	a2 = 0
	a3 = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = a3
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 7, 1))) = b(a2)
	a4 = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+3)), 0, 4))) = a4
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 359, 1))))
	if -1 < a5 {
		goto D
	}
	a6 = *I(p.Add(a, v(u(l0))+348))
	a7 = *I(p.Add(a, v(u(l0))+356))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
D:
	bd = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+348)), 0, 8))) = bd
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+356)), 0, 4))) = a8
	*I(p.Add(a, v(u(l0))+328)) = 0
	a9 = m.G0
	o = a9 - 32
	an = o + 16
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = F
	ao = o + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = F
	be = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 8))) = be
	bf = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 8))) = bf
	bg = *J(p.Add(a, u(ao)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+320)), 0, 8))) = bg
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = ap
	ba = m.G0
	q = ba - 32
	aq = q + 16
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = G
	ar = q + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = G
	bh = *J(p.Add(a, v(u(q))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+360)), 0, 8))) = bh
	bi = *J(p.Add(a, u(aq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = bi
	bj = *J(p.Add(a, u(ar)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+376)), 0, 8))) = bj
	goto l
x:
	e = aW
	goto y
z:
	A = aY
	goto A
B:
	am = a0
	goto C
}
func Fn23157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, c, Y, Z, aa, r, ab, d, ac, ad, ae, k, af, g, l, ag i
	var s, t, f, ah, ai, n, w, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, x, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, o, y i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, z, aV, aW, aX, aY, aZ, A, a0, a1, C, a2, a3, q, a4, a5 i
	var a6, a7, a8, D, a9, ba, E, bb, F, bc, G, H, K, bd, L, be i
	var bf, bg, bh, bi, N, bj, bk, bl, bm, O, bn, bo, bp, bq, br, P i
	var bs, bt, bu, Q, bv, bw, R, bx, by, T, bz, h, U, bA, V, W i
	var bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ j
	_, _, _, _, _, _, _, _, _, _, _, _ = aq, as, aF, aP, aR, aT, aV, bh, bj, bo, bA, bC
	X = m.G0
	c = X - 192
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < Y {
		goto g
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
	Z = *I(p.Add(a, u(l2)))
	r = Z
h:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ab)
	d = Fn23158(m, c+44)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 192, 4)))
	k = m.T0[ae].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = d + 8
	l = d + 12
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	s = *I(p.Add(a, u(k)))
	t = s
	f = s
i:
	if t != ag {
		goto j
	}
	Fn23159(m, c+24, l, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if n < 0 {
		goto k
	}
	w = n
l:
	if -1 < n {
		goto m
	}
	aj = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aj)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	Fn23159(m, c+24, l, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*S(p.Add(a, v(u(l2))+11)))
	if -1 < al {
		goto o
	}
	am = *I(p.Add(a, u(l2)))
	Fn9058(m, am)
	a = m.M
o:
	bE = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(l2))) = bE
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = an
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = 10274716
	*I(p.Add(a, u(d))) = 10274676
	*I(p.Add(a, v(u(d))+12)) = 10275044
	*I(p.Add(a, v(u(d))+8)) = 10274696
	ao = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < ao {
		goto p
	}
	ap = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, ap)
	a = m.M
p:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aq = Fn8423(m, d+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn8075(m, d+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = c + 192
	return
g:
	aa = 0
	*B(p.Add(a, v(u(l2))+11)) = b(aa)
	r = l2
	goto h
d:
	return
a:
	bB = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn23160(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto d
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 60, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = x + 32
	if aw != 1 {
		goto q
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 1 {
		goto e
	}
q:
	Fn23159(m, c+24, l, c+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if o < 0 {
		goto r
	}
	y = o
s:
	if -1 < o {
		goto t
	}
	aE = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aE)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	aF = Fn9639(m, g, 1553880, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
u:
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 60, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 2 {
		goto c
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	switch aN + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
c:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(z)
	*I(p.Add(a, v(u(c))+36)) = z
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	aV = Fn28750(m, c+24, 193)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 120, 4)))
	bG = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+1432)) = bG
	if x != 0 {
		goto y
	}
	A = 0
z:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+-48)), 0, 4)))
	C = A + a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 20, 4)))
	q = m.T0[a3].(func(*base.Module, i) i)(m, C)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	a7 = *I(p.Add(a, u(e)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+-48)), 0, 4)))
	D = e + a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 20, 4)))
	E = m.T0[ba].(func(*base.Module, i) i)(m, D)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if a6 < 0 {
		goto A
	}
	F = q
B:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if G < 0 {
		goto C
	}
	H = G
D:
	K = 0
	Fn26823(m, l0, c+24, F, H, K, K)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+1432)) = bF
	L = *I(p.Add(a, v(u(c))+24))
	be = Fn9478(m, L)
	a = m.M
	bf = Fn9639(m, g, L, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = Fn9639(m, bf, 1555618, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	N = 0
	*B(p.Add(a, v(u(c))+20)) = b(N)
	*I(p.Add(a, v(u(c))+16)) = N
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*J(p.Add(a, v(u(c))+4)) = 0
	bj = Fn28750(m, c+4, 64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+12)) = bl
	Fn23155(m, l0, e, c+4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	O = *I(p.Add(a, v(u(c))+4))
	bn = Fn9478(m, O)
	a = m.M
	bo = Fn9639(m, g, O, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	bw = i(*B(p.Add(a, v(u(c))+20)))
	if bw != 1 {
		goto E
	}
	R = 0
	*I(p.Add(a, v(u(c))+16)) = R
	*B(p.Add(a, v(u(c))+20)) = b(R)
	bx = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bx)
	a = m.M
E:
	by = i(*B(p.Add(a, v(u(c))+40)))
	if by != 1 {
		goto e
	}
	T = 0
	*I(p.Add(a, v(u(c))+36)) = T
	*B(p.Add(a, v(u(c))+40)) = b(T)
	bz = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bz)
	a = m.M
e:
	h = *I(p.Add(a, v(u(k))+4))
	U = f + 4
	bA = base.B2i32(f == h)
	if f == h {
		goto F
	}
	V = U
G:
	if f == h {
		goto H
	}
	W = U
I:
	t = V
	f = W
	goto i
k:
	w = ai
	goto l
r:
	y = aD
	goto s
x:
	aT = Fn9639(m, g, 1529566, 6)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
w:
	aR = Fn9639(m, g, 1529589, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
v:
	aP = Fn9639(m, g, 1531839, 3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
b:
	bt = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if bu != 1 {
		goto J
	}
	Q = 0
	*I(p.Add(a, v(u(c))+36)) = Q
	*B(p.Add(a, v(u(c))+40)) = b(Q)
	bv = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bv)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
J:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
y:
	A = e
	goto z
A:
	F = a5
	goto B
C:
	H = bc
	goto D
f:
	bq = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if br != 1 {
		goto K
	}
	P = 0
	*I(p.Add(a, v(u(c))+16)) = P
	*B(p.Add(a, v(u(c))+20)) = b(P)
	bs = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bs)
	a = m.M
	*J(p.Add(a, v(u(c))+4)) = 0
K:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
F:
	V = h
	goto G
H:
	W = f
	goto I
}
func Fn25458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, c, r, s, P, Q, aj, ak, o, al, am, A, R, C, an, S i
	var ao, T, ap, aq, ar, U, as, V, D, q, at, au, W, X, av, Y i
	var aw, ax, ay, az, aA, aB, aC, Z, aa, aD, ab, t, aE, E, aF, aG i
	var aH, e, F, d, aI, ac, aJ, aK, aL, ad, aM, w, aN, G, aO, aP i
	var aQ, l, aR, aS, aT, x, K, aU, aV, aW, aX, g, ae, aY, aZ, a0 i
	var a1, y, a2, L, a3, a4, a5, n, a6, a7, a8, z, a9, N, ba, bb i
	var bc, O, bd, af, be, bf, bg, bh, f i
	var ag, ah, bi j
	_ = av
	ai = m.G0
	c = ai - 176
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if P == Q {
		C = 1
		goto c
	}
	aj = *I(p.Add(a, v(u(s))+32))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	o = P
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<2+i(u(o)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+o&255<<2)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 109, 1))))
	if Q+-1 == o {
		C = A
		goto c
	}
	R = 1
	if A&R != 0 {
		o = o + R
		goto g
	}
	C = A
c:
	if C&1 != 0 {
		goto d
	}
	an = *I(p.Add(a, v(u(r))+52))
	*I(p.Add(a, v(u(r))+52)) = an | 33554432
	S = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	if ao != S {
		goto d
	}
	T = 0
	Fn52178(m, 4112, T, T)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = S
b:
	m.G0 = c + 176
	return f
d:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 324, 4)))
	if aq == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 154276
	Fn52178(m, 1235, 0, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	f = 1
	goto b
a:
	return 0
i:
	bd = *I(p.Add(a, v(u(l0))+12))
	af = 0
	be = Fn20766(m, O, bd, af, 10757808, 14776152, af, 1, c+28)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+164)) = be
	bg = Fn20767(m, l1+32, c+164)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = bg
	goto b
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if U == V {
		goto f
	}
	D = U
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	base.MemoryCopy(m, c+28, q, i(48))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = W
	if W != 0 {
		goto k
	}
	X = c + 76
l:
	*I(p.Add(a, v(u(c))+80)) = X
	base.MemoryCopy(m, c+88, q+60, i(73))
	av = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aw = *I(p.Add(a, v(u(c))+32))
	ax = *I(p.Add(a, k[8]))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 112, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, Y, aw, ax)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto m
	}
	Z = 4108
n:
	aa = 0
	Fn52178(m, Z, aa, aa)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
f:
	t = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	E = *I(p.Add(a, v(u(t))+4))
	if u(aE-E) < 136 {
		goto o
	}
	*I(p.Add(a, v(u(t))+4)) = E + 136
	e = E
p:
	F = 1
	if e == 0 {
		f = F
		goto b
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = d
	*B(p.Add(a, v(u(e))+40)) = b(d)
	*I(p.Add(a, v(u(e))+36)) = d
	*I(p.Add(a, v(u(e))+12)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 1))) = b(d)
	*B(p.Add(a, v(u(e))+104)) = b(d)
	*B(p.Add(a, v(u(e))+100)) = b(d)
	*I(p.Add(a, v(u(e))+96)) = d
	*I(p.Add(a, v(u(e))+68)) = d
	*B(p.Add(a, v(u(e))+64)) = b(d)
	*I(p.Add(a, v(u(e))+48)) = 14814388
	ag = 0
	*J(p.Add(a, v(u(e))+80)) = ag
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 1))) = b(d)
	*I(p.Add(a, v(u(e))+128)) = d
	*I(p.Add(a, v(u(e))+52)) = e + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(e+85)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, 0, 10757800, 8)))
	*J(p.Add(a, v(u(e))+120)) = ah
	*J(p.Add(a, v(u(e))+112)) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(d)
	*B(p.Add(a, v(u(c))+168)) = b(d)
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
	*J(p.Add(a, v(u(c))+8)) = bi
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 14814320, 4)))
	ac = 8
	aJ = Fn16371(m, e, l0, aI, ac, d, d, 545, d, d, 10757800, d, d, d, d, d, d, d, c+ac, 4, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		f = F
		goto b
	}
	aL = m.G1
	ad = aL + 380
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	G = *I(p.Add(a, v(u(w))+4))
	if u(aN-G) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(w))+4)) = G + 8
	l = G
r:
	if l == 0 {
		f = F
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = e
	aR = *I(p.Add(a, v(u(l1))+112))
	*I(p.Add(a, u(l))) = aR
	aS = *I(p.Add(a, v(u(l1))+116))
	if aS != l1+112 {
		goto s
	}
	*I(p.Add(a, v(u(l1))+116)) = l
s:
	*I(p.Add(a, v(u(l1))+112)) = l
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	*I(p.Add(a, v(u(l1))+120)) = aT + 1
	*I(p.Add(a, v(u(c))+28)) = 14814388
	*I(p.Add(a, v(u(c))+36)) = 0
	x = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(c))+32)) = c + 28
	if u(aU-K) < 24 {
		goto t
	}
	*I(p.Add(a, v(u(x))+4)) = K + 24
	g = K
u:
	ae = 1
	if g == 0 {
		f = ae
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	aY = 257
	*H(p.Add(a, u(g))) = h(aY)
	aZ = 0
	a0 = *I(p.Add(a, k[8]))
	*I(p.Add(a, v(u(g))+4)) = a0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))) = b(aZ)
	a1 = *I(p.Add(a, u(ad)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	L = *I(p.Add(a, v(u(y))+4))
	if u(a2-L) < 8 {
		goto v
	}
	*I(p.Add(a, v(u(y))+4)) = L + 8
	n = L
w:
	if n != 0 {
		goto x
	}
	a6 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = 0
	f = ae
	goto b
k:
	X = au
	goto l
y:
	ab = *I(p.Add(a, u(D)))
	if ab != V {
		D = ab
		goto j
	}
	goto f
m:
	aC = i(*B(p.Add(a, v(u(c))+68)))
	if aC&1 == 0 {
		goto y
	}
	Z = 4109
	goto n
o:
	aF = Fn52150(m, t, 136)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		e = aF
		goto p
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aO = Fn52150(m, w, 8)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		l = aO
		goto r
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = Fn52150(m, x, 24)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		g = aV
		goto u
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = Fn52150(m, y, 8)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		n = a3
		goto w
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = g
	a7 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = n
	*I(p.Add(a, v(u(c))+32)) = n
	a8 = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+36)) = a8 + 1
	z = *I(p.Add(a, v(u(l0))+12))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	N = *I(p.Add(a, v(u(z))+4))
	if u(a9-N) < 88 {
		goto z
	}
	*I(p.Add(a, v(u(z))+4)) = N + 88
	O = N
A:
	if O != 0 {
		goto i
	}
	goto e
z:
	ba = Fn52150(m, z, 88)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		O = ba
		goto A
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, g, R, T, U, V, W, X, Y, Z, aa, t, ab, ac, ad i
	var ae, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq, ar i
	var f, as, y, d, at, au, av, h, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, z, aF, A, aG, aH, aI, aJ, aK, aL, aM, aN, C, D, E, F i
	var G, K, aO, aP, aQ, aR, aS, aT, L, aU, l, n, aV, aW, aX, N i
	var aY, aZ, a0, o, O, a1, P, a2, a3, a4, a5, a6, a7, a8, q, a9 i
	var ba, bb, bc, bd, e i
	var be, r, bf, s j
	_ = aw
	Q = m.G0
	c = Q - 256
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if R != 1 {
		goto e
	}
	T = *I(p.Add(a, v(u(l0))+40))
	if T != 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 301640
	*I(p.Add(a, u(c))) = 869114
	Fn52178(m, 1221, 0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 256
	return e
c:
	aV = *I(p.Add(a, v(u(g))+8))
	aW = Fn15143(m, l1, l, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 9976000
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 9976296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 8))) = 0
	aY = *I(p.Add(a, v(u(l1))+1024))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 1042, 1))))
	if aZ == N {
		goto g
	}
	o = c + 172
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if O == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = O
i:
	*I(p.Add(a, v(u(l1))+v(k[9]))) = o
j:
	a1 = i(*B(p.Add(a, v(u(l1))+1395)))
	P = 1
	a2 = a1 & P
	*B(p.Add(a, v(u(g))+97)) = b(a2)
	a3 = i(*B(p.Add(a, v(u(l0))+200)))
	if a3 != P {
		goto k
	}
	a4 = Fn25605(m, l0, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = a4
l:
	a9 = *I(p.Add(a, v(u(l1))+1024))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 1042, 1))))
	if ba != 0 {
		goto m
	}
	bb = i(*B(p.Add(a, v(u(l1))+1434)))
	if bb&96 == 0 {
		e = q
		goto b
	}
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[9]))) = bd
	e = q
	goto b
n:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	aH = i(*H(p.Add(a, v(u(d))+22)))
	aI = *I(p.Add(a, v(u(d))+28))
	if aI == 0 {
		goto o
	}
	s = 0
	*J(p.Add(a, u(d))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = s
o:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	aJ = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < aJ {
		goto p
	}
	aK = *I(p.Add(a, u(f)))
	aL = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
p:
	if base.B2i32(aG == 0)&base.B2i32(aH&65535 == 3) == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+132)) = 1506014
	*I(p.Add(a, v(u(c))+128)) = 301592
	Fn52178(m, 1221, 0, c+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = 1
	goto b
r:
	aE = *I(p.Add(a, v(u(g))+972))
	if aE == 1 {
		goto s
	}
	z = 2
t:
	aF = *I(p.Add(a, v(u(l0))+64))
	if aF != 0 {
		goto u
	}
	A = 512
v:
	l = z | A
	n = g + 972
	goto c
e:
	al = *I(p.Add(a, v(u(l0))+68))
	if al == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 151756
	*I(p.Add(a, v(u(c))+160)) = 301592
	Fn52178(m, 1221, 0, c+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = 1
	goto b
f:
	V = *I(p.Add(a, v(u(l0))+108))
	W = *I(p.Add(a, v(u(l0))+104))
	if V == W {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 281327
	*I(p.Add(a, v(u(c))+96)) = 301625
	Fn52178(m, 1221, 0, c+96)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		e = 1
		goto b
	}
a:
	return 0
x:
	Y = *I(p.Add(a, v(u(l0))+140))
	Z = *I(p.Add(a, v(u(l0))+136))
	if Y == Z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 154927
	*I(p.Add(a, v(u(c))+80)) = 301625
	Fn52178(m, 1221, 0, c+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 1
	goto b
y:
	t = 1
	ab = i(*B(p.Add(a, v(u(l0))+60)))
	if ab != t {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 409656
	*I(p.Add(a, v(u(c))+16)) = 301625
	Fn52178(m, 1221, 0, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = t
	goto b
z:
	ad = *I(p.Add(a, v(u(l0))+36))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if ae == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 758411
	*I(p.Add(a, v(u(c))+64)) = 301625
	Fn52178(m, 1221, 0, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = 1
	goto b
A:
	ag = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if u(ah) < 2 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 209077
	*I(p.Add(a, v(u(c))+32)) = 301625
	Fn52178(m, 1221, 0, c+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 1
	goto b
B:
	w = 1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1042, 1))))
	if aj != w {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 381678
	*I(p.Add(a, v(u(c))+48)) = 301625
	Fn52178(m, 1221, 0, c+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = w
	goto b
w:
	x = 1
	an = *I(p.Add(a, v(u(l0))+64))
	if an != x {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = 435713
	*I(p.Add(a, v(u(c))+112)) = 301592
	Fn52178(m, 1221, 0, c+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = x
	goto b
C:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if ap == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 1507716
	*I(p.Add(a, v(u(c))+144)) = 301592
	Fn52178(m, 1221, 0, c+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = 1
	goto b
D:
	ar = *I(p.Add(a, v(u(l0))+44))
	f = Fn9646(m, c+172, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	d = Fn17578(m, c+184, y, 1024, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if av < 0 {
		goto E
	}
	h = f
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = h
	*I(p.Add(a, v(u(c))+248)) = h
	aw = Fn24843(m, d, c+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto G
	}
	goto n
d:
	aA = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		goto H
	}
	aC = *I(p.Add(a, u(f)))
	aD = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
E:
	h = au
	goto F
G:
	ay = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if az == 0 {
		goto I
	}
	r = 0
	*J(p.Add(a, u(d))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = r
I:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto d
s:
	z = 10
	goto t
u:
	A = 0
	goto v
q:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 972, 4)))
	if aN == 1 {
		goto J
	}
	C = 2
K:
	D = i(*B(p.Add(a, v(u(l0))+60)))
	if D != 0 {
		goto L
	}
	E = 512
M:
	F = C | E
	G = g + 972
	if D == 0 {
		l = F
		n = G
		goto c
	}
	K = Fn24176(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 80, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, K, 128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto N
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706312, 1))))
	if aT&1 != 0 {
		l = F
		n = G
		goto c
	}
N:
	L = 0
	Fn52178(m, 3948, L, L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = 1
	goto b
J:
	C = 10
	goto K
L:
	E = 0
	goto M
g:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
	if a0&96 == 0 {
		goto j
	}
	o = c + 184
	goto h
k:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a7 = Fn25614(m, l0, l1, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	q = a7
	goto l
}
func Fn26025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, bH, bI, aP, R, S, aQ, bJ, bK, l, bL, T, z, F, s i
	var U, V, n, aR, bM, bN, aS, aT, W, X, aU, bO, bP, bQ, Y, aV i
	var bR, bS, b, d, A, aW, aX, G, t, Z, bT, H, aY, aZ, bU, bV i
	var bW, aa, ab, a0, bX, bY, bZ, b0, b1, a1, b2, a2, ac, ad, a3, b3 i
	var b4, ae, B, b5, af, ag, a4, b6, b7, b8, b9, ah, ai, a5, ca, cb i
	var cc, cd, aj, ak, a6, ce, cf, c, e, C, a7, a8, K, w, al, cg i
	var L, a9, ba, ch, ci, cj, am, an, bb, ck, cl, cm, cn, co, bc, cp i
	var bd, ao, ap, be, cq, cr, aq, D, cs, ar, as, bf, ct, cu, cv, cw i
	var at, au, bg, cx, cy, cz, cA, av, aw, bh, cB, cC, ax, cD, cE, bi i
	var ay, az, bj, cF, cG, x, bk, k, aA, bl, bm, aB, bn, bo, aC, bp i
	var o, N, g, y, aD, q, h, bq, br, bs, bt, bu, aE, aF, r, aG i
	var aH, aI, aJ, aK, cH, cI, bv, aL, bw, bx, aM, O, by, E, cJ, bz i
	var bA, cK, aN, bB, aO, bC, bD, bE, bF, f i
	var bG j
	P = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		f = P
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	N = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	if g == y {
		goto l
	}
	aD = base.B2i32(g < y)
m:
	q = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	if y == h {
		goto n
	}
	bq = base.B2i32(y < h)
o:
	if bq != 0 {
		goto p
	}
	if aD == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = y
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+20)) = N
	*I(p.Add(a, v(u(l0))+12)) = o
	if g == h {
		goto q
	}
	br = base.B2i32(g < h)
r:
	if br != 1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l0))+12)) = q
	*I(p.Add(a, v(u(l0))+4)) = o
b:
	bt = l0 + 24
	if bt == l1 {
		f = P
		goto a
	}
	bu = 16
	aF = l0 + bu
	aG = bt
	aI = bu
	aK = 0
	aE = aF
	r = aG
	aH = aI
	aJ = aK
s:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	bv = *I(p.Add(a, u(r)))
	aL = *I(p.Add(a, u(aE)))
	if bv == aL {
		goto t
	}
	bw = base.B2i32(bv < aL)
u:
	if bw != 1 {
		bD = aJ
		goto g
	}
	bG = *J(p.Add(a, u(r)))
	bx = base.I32_wrap_i64(j(v(bG) >> 32))
	aM = base.I32_wrap_i64(bG)
	O = aH
	by = aL
v:
	E = l0 + O
	*I(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 4))) = by
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(E+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+12)), 0, 4))) = cJ
	if O != 0 {
		goto w
	}
	aO = l0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4))) = bx
	*I(p.Add(a, u(aO))) = aM
	bC = aJ + 1
	if bC != 8 {
		bD = bC
		goto g
	}
	return base.B2i32(r+8 == l1)
a:
	return f
k:
	c = l0 + 8
	e = l0 + 16
	C = l0 + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = *I(p.Add(a, u(e)))
	w = *I(p.Add(a, u(c)))
	if K == w {
		goto y
	}
	al = base.B2i32(K < w)
z:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	if w == L {
		goto A
	}
	a9 = base.B2i32(w < L)
B:
	if a9 != 0 {
		goto C
	}
	if al == 0 {
		D = a7
		goto c
	}
	*I(p.Add(a, u(c))) = K
	*I(p.Add(a, u(e))) = w
	ba = *I(p.Add(a, v(u(c))+4))
	ch = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+4)) = ch
	*I(p.Add(a, v(u(e))+4)) = ba
	ci = *I(p.Add(a, v(u(c))+4))
	cj = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, u(l0)))
	if am == an {
		goto D
	}
	bb = base.B2i32(am < an)
E:
	if bb != 1 {
		D = ba
		goto c
	}
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(c))) = an
	ck = *I(p.Add(a, v(u(l0))+4))
	cl = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l0))+4)) = cl
	*I(p.Add(a, v(u(c))+4)) = ck
	cm = *I(p.Add(a, v(u(e))+4))
	D = cm
c:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ar = *I(p.Add(a, u(C)))
	as = *I(p.Add(a, u(e)))
	if ar == as {
		goto F
	}
	bf = base.B2i32(ar < as)
G:
	if bf != 1 {
		goto e
	}
	*I(p.Add(a, u(e))) = ar
	*I(p.Add(a, u(C))) = as
	ct = *I(p.Add(a, v(u(e))+4))
	cu = *I(p.Add(a, v(u(C))+4))
	*I(p.Add(a, v(u(e))+4)) = cu
	*I(p.Add(a, v(u(C))+4)) = ct
	cv = *I(p.Add(a, v(u(e))+4))
	cw = *I(p.Add(a, v(u(c))+4))
	at = *I(p.Add(a, u(e)))
	au = *I(p.Add(a, u(c)))
	if at == au {
		goto H
	}
	bg = base.B2i32(at < au)
I:
	if bg != 1 {
		goto e
	}
	*I(p.Add(a, u(c))) = at
	*I(p.Add(a, u(e))) = au
	cx = *I(p.Add(a, v(u(c))+4))
	cy = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+4)) = cy
	*I(p.Add(a, v(u(e))+4)) = cx
	cz = *I(p.Add(a, v(u(c))+4))
	cA = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, u(l0)))
	if av == aw {
		goto J
	}
	bh = base.B2i32(av < aw)
K:
	if bh != 1 {
		goto e
	}
	*I(p.Add(a, u(l0))) = av
	*I(p.Add(a, u(c))) = aw
	cB = *I(p.Add(a, v(u(l0))+4))
	cC = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l0))+4)) = cC
	*I(p.Add(a, v(u(c))+4)) = cB
e:
	ax = l1 + -4
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	bi = l1 + -8
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	az = *I(p.Add(a, v(u(l0))+24))
	if ay == az {
		goto L
	}
	bj = base.B2i32(ay < az)
M:
	if bj != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = ay
	*I(p.Add(a, u(bi))) = az
	cF = *I(p.Add(a, v(u(l0))+28))
	cG = *I(p.Add(a, u(ax)))
	*I(p.Add(a, v(u(l0))+28)) = cG
	*I(p.Add(a, u(ax))) = cF
	x = *I(p.Add(a, v(u(l0))+28))
	bk = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, v(u(l0))+24))
	aA = *I(p.Add(a, v(u(l0))+16))
	if k == aA {
		goto N
	}
	bl = base.B2i32(k < aA)
O:
	if bl != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = aA
	*I(p.Add(a, v(u(l0))+16)) = k
	*I(p.Add(a, v(u(l0))+28)) = bk
	*I(p.Add(a, v(u(l0))+20)) = x
	bm = *I(p.Add(a, v(u(l0))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	if k == aB {
		goto P
	}
	bn = base.B2i32(k < aB)
Q:
	if bn != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = aB
	*I(p.Add(a, v(u(l0))+8)) = k
	*I(p.Add(a, v(u(l0))+20)) = bm
	*I(p.Add(a, v(u(l0))+12)) = x
	bo = *I(p.Add(a, v(u(l0))+4))
	aC = *I(p.Add(a, u(l0)))
	if k == aC {
		goto R
	}
	bp = base.B2i32(k < aC)
S:
	if bp != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aC
	*I(p.Add(a, u(l0))) = k
	*I(p.Add(a, v(u(l0))+12)) = bo
	*I(p.Add(a, v(u(l0))+4)) = x
	return 1
j:
	b = l0 + 8
	d = l0 + 16
	A = l1 + -8
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	G = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, u(b)))
	if G == t {
		goto T
	}
	Z = base.B2i32(G < t)
U:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, u(l0)))
	if t == H {
		goto V
	}
	aY = base.B2i32(t < H)
W:
	if aY != 0 {
		goto X
	}
	if Z == 0 {
		B = aW
		goto d
	}
	*I(p.Add(a, u(b))) = G
	*I(p.Add(a, u(d))) = t
	aZ = *I(p.Add(a, v(u(b))+4))
	bU = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(b))+4)) = bU
	*I(p.Add(a, v(u(d))+4)) = aZ
	bV = *I(p.Add(a, v(u(b))+4))
	bW = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, u(b)))
	ab = *I(p.Add(a, u(l0)))
	if aa == ab {
		goto Y
	}
	a0 = base.B2i32(aa < ab)
Z:
	if a0 != 1 {
		B = aZ
		goto d
	}
	*I(p.Add(a, u(l0))) = aa
	*I(p.Add(a, u(b))) = ab
	bX = *I(p.Add(a, v(u(l0))+4))
	bY = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+4)) = bY
	*I(p.Add(a, v(u(b))+4)) = bX
	bZ = *I(p.Add(a, v(u(d))+4))
	B = bZ
d:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	af = *I(p.Add(a, u(A)))
	ag = *I(p.Add(a, u(d)))
	if af == ag {
		goto aa
	}
	a4 = base.B2i32(af < ag)
ab:
	if a4 != 1 {
		goto f
	}
	*I(p.Add(a, u(d))) = af
	*I(p.Add(a, u(A))) = ag
	b6 = *I(p.Add(a, v(u(d))+4))
	b7 = *I(p.Add(a, v(u(A))+4))
	*I(p.Add(a, v(u(d))+4)) = b7
	*I(p.Add(a, v(u(A))+4)) = b6
	b8 = *I(p.Add(a, v(u(d))+4))
	b9 = *I(p.Add(a, v(u(b))+4))
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, u(b)))
	if ah == ai {
		goto ac
	}
	a5 = base.B2i32(ah < ai)
ad:
	if a5 != 1 {
		goto f
	}
	*I(p.Add(a, u(b))) = ah
	*I(p.Add(a, u(d))) = ai
	ca = *I(p.Add(a, v(u(b))+4))
	cb = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(b))+4)) = cb
	*I(p.Add(a, v(u(d))+4)) = ca
	cc = *I(p.Add(a, v(u(b))+4))
	cd = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, u(l0)))
	if aj == ak {
		goto ae
	}
	a6 = base.B2i32(aj < ak)
af:
	if a6 != 1 {
		goto f
	}
	*I(p.Add(a, u(l0))) = aj
	*I(p.Add(a, u(b))) = ak
	ce = *I(p.Add(a, v(u(l0))+4))
	cf = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+4)) = cf
	*I(p.Add(a, v(u(b))+4)) = ce
f:
	return 1
i:
	l = l1 + -4
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = l1 + -8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	if F == s {
		goto ag
	}
	U = base.B2i32(F < s)
ah:
	V = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, u(l0)))
	if s == n {
		goto ai
	}
	aR = base.B2i32(s < n)
aj:
	if aR != 0 {
		goto ak
	}
	if U == 0 {
		f = P
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, u(z))) = s
	bM = *I(p.Add(a, v(u(l0))+12))
	bN = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(l0))+12)) = bN
	*I(p.Add(a, u(l))) = bM
	aS = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, u(l0)))
	if W == X {
		goto al
	}
	aU = base.B2i32(W < X)
am:
	if aU != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = X
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, v(u(l0))+12)) = aT
	*I(p.Add(a, v(u(l0))+4)) = aS
	return 1
h:
	Q = l1 + -4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aP = l1 + -8
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	S = *I(p.Add(a, u(l0)))
	if R == S {
		goto an
	}
	aQ = base.B2i32(R < S)
ao:
	if aQ != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, u(l0))) = R
	*I(p.Add(a, u(aP))) = S
	bJ = *I(p.Add(a, v(u(l0))+4))
	bK = *I(p.Add(a, u(Q)))
	*I(p.Add(a, v(u(l0))+4)) = bK
	*I(p.Add(a, u(Q))) = bJ
	return 1
an:
	aQ = base.B2i32(bH < bI)
	goto ao
ag:
	U = base.B2i32(bL < T)
	goto ah
ak:
	if U == 0 {
		goto ap
	}
	*I(p.Add(a, u(l0))) = F
	*I(p.Add(a, u(z))) = n
	bO = *I(p.Add(a, v(u(l0))+4))
	bP = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(l0))+4)) = bP
	*I(p.Add(a, u(l))) = bO
	return 1
ai:
	aR = base.B2i32(T < V)
	goto aj
al:
	aU = base.B2i32(aS < aT)
	goto am
ap:
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+12)) = V
	*I(p.Add(a, v(u(l0))+4)) = T
	bQ = *I(p.Add(a, u(l)))
	Y = *I(p.Add(a, u(z)))
	if Y == n {
		goto aq
	}
	aV = base.B2i32(Y < n)
ar:
	if aV != 1 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = Y
	*I(p.Add(a, u(z))) = n
	bR = *I(p.Add(a, v(u(l0))+12))
	bS = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(l0))+12)) = bS
	*I(p.Add(a, u(l))) = bR
	return 1
aq:
	aV = base.B2i32(bQ < V)
	goto ar
T:
	Z = base.B2i32(aW < aX)
	goto U
X:
	if Z == 0 {
		goto as
	}
	*I(p.Add(a, u(l0))) = G
	*I(p.Add(a, u(d))) = H
	b0 = *I(p.Add(a, v(u(l0))+4))
	b1 = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(l0))+4)) = b1
	ae = b0
at:
	*I(p.Add(a, v(u(d))+4)) = ae
	B = ae
	goto d
V:
	aY = base.B2i32(aX < bT)
	goto W
Y:
	a0 = base.B2i32(bV < bW)
	goto Z
as:
	*I(p.Add(a, u(l0))) = t
	*I(p.Add(a, u(b))) = H
	a1 = *I(p.Add(a, v(u(l0))+4))
	b2 = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+4)) = b2
	*I(p.Add(a, v(u(b))+4)) = a1
	a2 = *I(p.Add(a, v(u(d))+4))
	ac = *I(p.Add(a, u(d)))
	ad = *I(p.Add(a, u(b)))
	if ac == ad {
		goto au
	}
	a3 = base.B2i32(ac < ad)
av:
	if a3 != 1 {
		B = a2
		goto d
	}
	*I(p.Add(a, u(b))) = ac
	*I(p.Add(a, u(d))) = ad
	b3 = *I(p.Add(a, v(u(b))+4))
	b4 = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(b))+4)) = b4
	ae = b3
	goto at
au:
	a3 = base.B2i32(a2 < a1)
	goto av
aa:
	a4 = base.B2i32(b5 < B)
	goto ab
ac:
	a5 = base.B2i32(b8 < b9)
	goto ad
ae:
	a6 = base.B2i32(cc < cd)
	goto af
y:
	al = base.B2i32(a7 < a8)
	goto z
C:
	if al == 0 {
		goto aw
	}
	*I(p.Add(a, u(l0))) = K
	*I(p.Add(a, u(e))) = L
	cn = *I(p.Add(a, v(u(l0))+4))
	co = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l0))+4)) = co
	aq = cn
ax:
	*I(p.Add(a, v(u(e))+4)) = aq
	D = aq
	goto c
A:
	a9 = base.B2i32(a8 < cg)
	goto B
D:
	bb = base.B2i32(ci < cj)
	goto E
aw:
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(c))) = L
	bc = *I(p.Add(a, v(u(l0))+4))
	cp = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l0))+4)) = cp
	*I(p.Add(a, v(u(c))+4)) = bc
	bd = *I(p.Add(a, v(u(e))+4))
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, u(c)))
	if ao == ap {
		goto ay
	}
	be = base.B2i32(ao < ap)
az:
	if be != 1 {
		D = bd
		goto c
	}
	*I(p.Add(a, u(c))) = ao
	*I(p.Add(a, u(e))) = ap
	cq = *I(p.Add(a, v(u(c))+4))
	cr = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+4)) = cr
	aq = cq
	goto ax
ay:
	be = base.B2i32(bd < bc)
	goto az
F:
	bf = base.B2i32(cs < D)
	goto G
H:
	bg = base.B2i32(cv < cw)
	goto I
J:
	bh = base.B2i32(cz < cA)
	goto K
L:
	bj = base.B2i32(cD < cE)
	goto M
N:
	bl = base.B2i32(x < bk)
	goto O
P:
	bn = base.B2i32(x < bm)
	goto Q
R:
	bp = base.B2i32(x < bo)
	goto S
l:
	aD = base.B2i32(o < N)
	goto m
p:
	if aD == 0 {
		goto aA
	}
	*I(p.Add(a, v(u(l0))+16)) = h
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l0))+20)) = q
	*I(p.Add(a, v(u(l0))+4)) = o
	goto b
n:
	bq = base.B2i32(N < q)
	goto o
q:
	br = base.B2i32(o < q)
	goto r
aA:
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, v(u(l0))+12)) = q
	*I(p.Add(a, v(u(l0))+4)) = N
	if g == h {
		goto aB
	}
	bs = base.B2i32(g < h)
aC:
	if bs != 1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = h
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+20)) = q
	*I(p.Add(a, v(u(l0))+12)) = o
	goto b
aB:
	bs = base.B2i32(o < q)
	goto aC
aD:
	f = 1
	goto a
g:
	bE = 8
	bF = r + bE
	if bF != l1 {
		aF = r
		aG = bF
		aI = aH + bE
		aK = bD
		aE = aF
		r = aG
		aH = aI
		aJ = aK
		goto s
	}
	goto aD
t:
	bw = base.B2i32(cH < cI)
	goto u
aE:
	aO = l0 + bA + 8
	goto x
w:
	bz = -8
	bA = O + bz
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(E+bz)), 0, 4)))
	if aN == aM {
		goto aF
	}
	bB = base.B2i32(aM < aN)
aG:
	if bB != 0 {
		O = bA
		by = aN
		goto v
	}
	goto aE
aF:
	bB = base.B2i32(bx < cK)
	goto aG
}
func Fn26521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, aB, aC, L, A, N, O, aD, n, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, P, aR, Q, g, R, aS, aT, aU, S i
	var T, aV, e, t, C, aW, U, aX, w, d, V, aY, aZ, a0, a1, W i
	var D, a2, a3, a4, o, a5, a6, X, Y, Z, a7, a8, a9, x, ba, f i
	var aa, ab, E, q, ac, ad, ae, af, ag, ah, y, bb, bc, bd, be, bf i
	var bg, r, bh, ai, bi, bj, bk, bl, aj, ak, bm, al, F, am, s, bn i
	var an, bo, bp, bq, br, ao, ap, bs, aq, G, ar, as, bt, bu, bv, at i
	var k, bw, au, bx, av, by, bz, bA, bB, bC, aw, K, bD, bE, ax, bF i
	var bG, bH, bI, z i
	var ay, l, bJ, bK, az j
	_ = aP
	aA = m.G0
	c = aA - 160
	m.G0 = c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if aB == 0 {
		goto q
	}
	Fn26562(m, l0, l0+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if L == 0 {
		goto h
	}
	A = L
r:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = O
	*I(p.Add(a, v(u(c))+8)) = N
	if N == O {
		goto i
	}
	Fn13779(m, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	n = *I(p.Add(a, v(u(c))+8))
	if n == 0 {
		goto i
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 76, 4))) = aH
	aJ = *I(p.Add(a, u(n)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn26521(m, aL, l1, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	aP = Fn13780(m, c+8)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto s
	}
a:
	return 0
c:
	m.G0 = c + 160
	return z
j:
	z = 0
	goto c
b:
	z = 1
	goto c
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 76, 4))) = l0
	Q = 1
	g = l0 + 304
	R = 0
	aS = Fn26563(m, l0, l1, g, Q, R, l0+568, R)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		z = Q
		goto c
	}
	Fn26564(m, l0, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if S == T {
		goto t
	}
	aV = *I(p.Add(a, u(g)))
	e = 0
	t = S
	C = aV
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	U = 2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C+aW<<(uint(U)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aX+t&255<<(uint(U)%32))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 520, 4)))
	if d == 0 {
		X = e
		Y = C
		goto v
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = 0
	aY = *I(p.Add(a, v(u(w))+56))
	if aY == V {
		goto w
	}
	*J(p.Add(a, v(u(d))+64)) = j(1) << (uint(base.I64_extend_i32_u(e)) % 64)
	aZ = *I(p.Add(a, v(u(d))+8))
	a0 = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+56)) = aZ - a0
	o = e + 1
d:
	a5 = Fn25719(m, d, o)
	a = m.M
	a6 = *I(p.Add(a, u(g)))
	X = a5
	Y = a6
v:
	Z = t + 1
	if T != Z {
		e = X
		t = Z
		C = Y
		goto u
	}
t:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	if base.I32_wrap_i64(ay)&1 != 0 {
		goto k
	}
	a7 = *I(p.Add(a, v(u(l0))+156))
	if a7 != 0 {
		goto k
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if a8&1 == 0 {
		goto e
	}
k:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 1))))
	if a9&32 == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+156))
	if x != 0 {
		goto l
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if ba&1 != 0 {
		goto l
	}
	az = ay & 1
x:
	if az == 0 {
		goto e
	}
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = as
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+8)) = as
	bt = Fn17249(m, c+8, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
e:
	if l2 == 0 {
		goto f
	}
	bv = *I(p.Add(a, v(u(l0))+440))
	if bv == 0 {
		goto f
	}
	at = *I(p.Add(a, v(u(l0))+344))
	if at == 0 {
		goto f
	}
	k = at
y:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	au = *I(p.Add(a, v(u(k))+56))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if au != 0 {
		goto z
	}
	av = bx
A:
	by = Fn25159(m, l1, bw, l0, av)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		z = 1
		goto c
	}
	bA = *I(p.Add(a, v(u(k))+100))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 1804, 1))))
	if bB != 1 {
		goto g
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 472, 1))))
	if bC != 0 {
		goto g
	}
	aw = k
B:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 524, 4)))
	if K == 0 {
		goto C
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 472, 1))))
	if bD == 0 {
		aw = K
		goto B
	}
g:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 212, 4)))
	if ax != 0 {
		k = ax
		goto y
	}
f:
	bF = *I(p.Add(a, v(u(l0))+524))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	if bG != 0 {
		goto j
	}
	bH = Fn26565(m, l0, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto j
	}
	goto b
i:
	P = *I(p.Add(a, u(A)))
	if P != 0 {
		A = P
		goto r
	}
	goto h
w:
	a1 = i(*B(p.Add(a, v(u(w))+60)))
	if a1 != 1 {
		o = e
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 524, 4)))
	if W == 0 {
		o = e
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 520, 4)))
	if D == 0 {
		o = e
		goto d
	}
	a2 = *I(p.Add(a, v(u(d))+8))
	a3 = *I(p.Add(a, v(u(d))+4))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	*I(p.Add(a, v(u(D))+56)) = a2 + (a3 ^ -1) + a4
	o = e
	goto d
l:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 1))) = b(f)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = l
	*J(p.Add(a, v(u(c))+120)) = 35184372097024
	aa = 18399584
	*I(p.Add(a, v(u(c))+116)) = aa
	*I(p.Add(a, v(u(c))+112)) = aa
	*I(p.Add(a, v(u(c))+108)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = f
	*I(p.Add(a, v(u(c))+140)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 8))) = l
	ab = c + 92
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = l
	*J(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, v(u(c))+40)) = l
	*J(p.Add(a, v(u(c))+24)) = -1
	*I(p.Add(a, v(u(c))+20)) = f
	*H(p.Add(a, v(u(c))+16)) = h(f)
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, v(u(c))+76)) = l
	*I(p.Add(a, v(u(c))+100)) = c + 96
	E = c + 108
	*I(p.Add(a, v(u(c))+36)) = E
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+72)) = E
	*I(p.Add(a, v(u(c))+12)) = l0
	q = *I(p.Add(a, v(u(l0))+172))
	if q == f {
		goto m
	}
	if u(q) <= u(x) {
		goto D
	}
	*J(p.Add(a, u(ab))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = c + 152
m:
	bd = Fn17250(m, c+8, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto n
	}
	Fn17263(m, c+8, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto n
	}
	s = *I(p.Add(a, v(u(c))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 172, 4)))
	if bn == 0 {
		goto o
	}
	an = *I(p.Add(a, v(u(c))+96))
	if an == 0 {
		goto o
	}
	bo = *I(p.Add(a, v(u(s))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4))) = an
	bp = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(s))+164)) = bp
	bq = *I(p.Add(a, v(u(s))+156))
	br = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(s))+156)) = bq + br
o:
	ao = *I(p.Add(a, v(u(c))+108))
	if ao == 0 {
		goto E
	}
	ap = 0
	*I(p.Add(a, v(u(c))+108)) = ap
	bs = *I(p.Add(a, v(u(c))+124))
	*I(p.Add(a, v(u(c))+120)) = bs
	*I(p.Add(a, v(u(c))+132)) = ap
	aq = 18399584
	*I(p.Add(a, v(u(c))+116)) = aq
	*I(p.Add(a, v(u(c))+112)) = aq
	G = ao
F:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, G)
	a = m.M
	if ar != 0 {
		G = ar
		goto F
	}
E:
	if bd != 0 {
		goto b
	}
	bK = *J(p.Add(a, v(u(l0))+552))
	az = bK & 1
	goto x
D:
	ac = x - q
	ad = l0 + 160
	if x == q {
		y = ad
		goto G
	}
	ae = ac
	af = ad
H:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = ae + -1
	if ah != 0 {
		ae = ah
		af = ag
		goto H
	}
	y = ag
G:
	*I(p.Add(a, v(u(l0))+156)) = ac
	bb = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, v(u(l0))+164)) = y
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(c))+96)) = bc
	*I(p.Add(a, u(y))) = 0
	*I(p.Add(a, v(u(c))+92)) = q
	*I(p.Add(a, v(u(c))+100)) = bb
	goto m
n:
	bg = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	if bh == 0 {
		goto p
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if ai == 0 {
		goto p
	}
	bi = *I(p.Add(a, v(u(r))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4))) = ai
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(r))+164)) = bj
	bk = *I(p.Add(a, v(u(r))+156))
	bl = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(r))+156)) = bk + bl
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if aj == 0 {
		goto I
	}
	ak = 0
	*I(p.Add(a, v(u(c))+108)) = ak
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, v(u(c))+120)) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = ak
	al = 18399584
	*I(p.Add(a, v(u(c))+116)) = al
	*I(p.Add(a, v(u(c))+112)) = al
	F = aj
J:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if am != 0 {
		F = am
		goto J
	}
I:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
z:
	av = au
	goto A
C:
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 598, 1))) = b(bE)
	goto g
}
func Fn26653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, ad, b, ae, af, ag, ah, ai, aj, ak, al, am, q, an, ao i
	var ap, aq, ar, as, r, s, at, au, t, av, aw, ax, ay, az, aA, w i
	var x, aB, aC, aD, aE, aF, aG, y, aH, z, aI, aJ, aK, aL, A, aM i
	var aN, aO, d, aP, aQ, aR, aS, aT, C, aU, aV, aW, aX, aY, E, aZ i
	var a0, G, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, H, bo, bp, bq, e, br, bs i
	var bt, bu, bv, bw, bx, by, bz, g, bA, bB, bC, K, L, bD, bE, bF i
	var bG, bH, bI, bJ, h, N, O, k, l, P, Q, R, bK, S, bL, bM i
	var bN, bO, T, n, V, bP, W, bQ, bR, o, X, bS, bT, Y, Z, bU i
	var bV, aa, bW, bX, bY, bZ, b0, b1 i
	var b2 f
	var ab, b3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ap, ar, aD, aF, aI, aK, aN, bt, bv, bF, bH, bL, bN, bQ, bW
	_ = b0
	ac = m.G0
	c = ac - 80
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 1024, 4)))
	ae = Fn28764(m, l1, 1531658, 29)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 592, 4)))
	ah = Fn26654(m, l1, 0, 1021212, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(b))+576))
	ak = Fn26654(m, l1, ah, 1020747, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(b))+580))
	q = Fn26654(m, l1, ak, 1020953, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(b))+584))
	if ao == 0 {
		r = q
		goto d
	}
	if q == 0 {
		goto e
	}
	ap = Fn28764(m, l1, 1553880, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = Fn28764(m, l1, 1017016, 26)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	r = 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 600, 4)))
	at = Fn26625(m, l1, r, 1020761, 13, s, base.B2i32(s != 0))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 604, 4)))
	av = Fn26625(m, l1, at, 1020668, 22, t, base.B2i32(t != 0))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 668, 4)))
	az = Fn26625(m, l1, av, 1020825, 20, ax, base.B2i32(ay != 0))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+612))
	x = Fn26625(m, l1, az, 1020732, 14, w, i(u(w^-1)>>31))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(b))+660))
	if aC == 0 {
		d = x
		goto b
	}
	if x == 0 {
		goto f
	}
	aD = Fn28764(m, l1, 1553880, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	aF = Fn28764(m, l1, 1536560, 26)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = 1
	aH = *I(p.Add(a, v(u(b))+660))
	if aH != y {
		goto g
	}
	z = 1
	aI = Fn28764(m, l1, 1089314, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = z
b:
	aP = *I(p.Add(a, v(u(b))+588))
	aQ = Fn26654(m, l1, d, 1021182, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *J(p.Add(a, v(u(b))+616))
	aS = Fn26625(m, l1, aQ, 1020862, 16, base.I32_wrap_i64(ab), base.B2i32(ab != 0))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 672, 4)))
	aU = Fn26625(m, l1, aS, 1020995, 22, base.B2i32(C == 2), base.B2i32(C != 0))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 4)))
	aX = Fn26654(m, l1, aU, 1021158, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 740, 4)))
	aZ = Fn26625(m, l1, aX, 1020846, 15, E, base.B2i32(E != 0))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+652))
	a1 = Fn26625(m, l1, aZ, 1021039, 12, base.B2i32(G == 2), base.B2i32(G != 0))
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(b))+700))
	a4 = Fn26654(m, l1, a1, 1021226, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(b))+704))
	a7 = Fn26654(m, l1, a4, 1021131, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(b))+696))
	ba = Fn26654(m, l1, a7, 1020807, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(b))+712))
	bd = Fn26654(m, l1, ba, 1021052, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(b))+716))
	bg = Fn26654(m, l1, bd, 1021110, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(b))+692))
	bj = Fn26654(m, l1, bg, 1020691, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(b))+708))
	bm = Fn26654(m, l1, bj, 1020975, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+656))
	bo = Fn26625(m, l1, bm, 1020775, 31, base.B2i32(H == 2), base.B2i32(H != 0))
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(b))+720))
	e = Fn26654(m, l1, bo, 1021018, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(b))+724))
	switch bs + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		g = e
	}
c:
	bA = *I(p.Add(a, v(u(b))+732))
	bB = Fn26654(m, l1, g, 1021085, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+680))
	L = Fn26625(m, l1, bB, 1020708, 23, base.B2i32(K == 2), base.B2i32(K != 0))
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(b))+664))
	if bE == 0 {
		o = L
		goto j
	}
	if L == 0 {
		goto k
	}
	bF = Fn28764(m, l1, 1553880, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
k:
	bH = Fn28764(m, l1, 1554763, 22)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 764, 4)))
	h = *I(p.Add(a, v(u(b))+756))
	if h < 0 {
		goto l
	}
	N = h
m:
	if N == 0 {
		goto n
	}
	O = b + 760
	k = 0
	l = k
	P = i(u(h) >> 31)
	Q = k
	R = k
o:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if P&1 != 0 {
		goto p
	}
	S = O
q:
	b3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(S+l)), 0, 4))))
	if R&1 == 0 {
		goto r
	}
	bL = Fn28764(m, l1, 1553880, 2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
r:
	bN = Fn28765(m, l1, b3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	T = 1
	n = *I(p.Add(a, v(u(b))+756))
	V = Q + T
	bP = *I(p.Add(a, v(u(b))+764))
	if n < 0 {
		goto s
	}
	W = n
t:
	if u(V) < u(W) {
		l = l + 4
		P = i(u(n) >> 31)
		Q = V
		R = T
		goto o
	}
n:
	bQ = Fn28764(m, l1, 1475599, 2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	o = 1
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 744, 4)))
	if X == 0 {
		Y = o
		goto u
	}
	bS = Fn26654(m, l1, o, 1536455, X)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Y = bS
u:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 748, 4)))
	bU = Fn26625(m, l1, Y, 1536503, 32, Z, base.B2i32(Z != 0))
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+684))
	bW = Fn26625(m, l1, bU, 1020919, 33, base.B2i32(aa == 2), base.B2i32(aa != 0))
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = i(*B(p.Add(a, v(u(b))+650)))
	if bY != 1 {
		goto v
	}
	bZ = *I(p.Add(a, v(u(b))+640))
	b0 = Fn26654(m, l1, 0, 881405, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
v:
	m.G0 = c + 80
	return 1
a:
	return 0
g:
	b2 = *F(p.Add(a, v(u(b))+608))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = base.F64_promote_f32(b2)
	aK = Fn9423(m, c+16, 64, 359404, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = c + 16
	aM = Fn9478(m, A)
	a = m.M
	aN = Fn28764(m, l1, A, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = y
	goto b
i:
	bx = *I(p.Add(a, v(u(b))+728))
	by = Fn26654(m, l1, e, 1020879, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	g = by
	goto c
h:
	if e == 0 {
		goto w
	}
	bt = Fn28764(m, l1, 1553880, 2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
w:
	bv = Fn28764(m, l1, 878742, 30)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	g = 1
	goto c
l:
	N = bJ
	goto m
p:
	S = bK
	goto q
s:
	W = bP
	goto t
}
func Fn35872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aC, c, L, aD, aE, aF, aG, N, aH, aI, s, t, aJ, aK, O, w i
	var x, P, Q, aL, aM, y, R, d, z, S, T, U, f, A, aN, aO i
	var aP, aQ, C, V, W, aR, aS, aT, X, D, aU, Y, aV, o, aW, Z i
	var aa, E, aX, aY, aZ, a0, ab, q, a1, a2, a3, a4, a5, a6, a7, ac i
	var e, F, ad, ae, af, a8, a9, g, ba, bb, G, ag, ah, bc, bd, be i
	var ai, K, bf, aj, bg, ak, bh, al, bi, bj, bk, bl, bm, bn, bo, bp i
	var am, an, bq, br, k, bs, bt, bu, bv, l, bw, ao, bx, by, bz, bA i
	var bB, ap, aq, bC, ar, r, bD, as, bE, bF, at, au, av, bG, bH, aw i
	var ax, bI, bJ, ay, bK, bL, az, bM, bN, aA, bO, bP, aB, bQ, n i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ j
	_, _, _ = bw, bA, bD
	aC = m.G0
	c = aC - 416
	m.G0 = c
	L = 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aD != L {
		goto f
	}
	aE = *I(p.Add(a, v(u(l2))+64))
	aF = *I(p.Add(a, v(u(l2))+68))
	if u(aE+1) < u(aF) {
		n = L
		goto b
	}
f:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aG != 1 {
		goto g
	}
	N = 1
	aH = *I(p.Add(a, v(u(l5))+64))
	aI = *I(p.Add(a, v(u(l5))+68))
	if u(aH+N) < u(aI) {
		n = N
		goto b
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+408)) = t
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aK = *I(p.Add(a, v(u(l5))+12))
	O = aJ + aK*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = x
	*I(p.Add(a, v(u(c))+400)) = w
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+396)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = aM
	y = 0
	*I(p.Add(a, v(u(c))+388)) = y
	*I(p.Add(a, v(u(c))+384)) = y
	*I(p.Add(a, v(u(c))+380)) = y
	R = c + 408
	d = c + 388
	z = c + 384
	S = c + 380
	T = c + 396
	U = c + 392
	f = 24
	A = l5 + f
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aO = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aN + aO*f
	aP = *I(p.Add(a, u(R)))
	aQ = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aP + aQ*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
h:
	W = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, u(S)))
	if W == aR {
		X = V
		goto i
	}
	aS = Fn29994(m, Q, W, l2+f, A, l9)
	a = m.M
	if aS != 0 {
		goto j
	}
	aT = *I(p.Add(a, u(z)))
	X = aT
i:
	*I(p.Add(a, u(d))) = X
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = s
	*I(p.Add(a, v(u(c))+368)) = t
	aW = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aW
	Fn30113(m, c+364, o)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+384)) = Z + aa
	E = l2 + aa
	Fn30113(m, c+364, 1)
	a = m.M
k:
	aX = *I(p.Add(a, v(u(c))+384))
	aY = *I(p.Add(a, v(u(c))+380))
	if aX == aY {
		n = o
		goto b
	}
	aZ = *I(p.Add(a, v(u(c))+388))
	a0 = Fn29994(m, 0-Q, aZ, E, A, l9)
	a = m.M
	if a0 != 0 {
		n = o
		goto b
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = bR
	ab = l8 + 8
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = bS
	q = 0
	*B(p.Add(a, v(u(c))+328)) = b(q)
	a1 = 1
	*B(p.Add(a, v(u(c))+324)) = b(a1)
	*I(p.Add(a, v(u(c))+320)) = s
	*I(p.Add(a, v(u(c))+316)) = t
	a2 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = a2
	a3 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a3
	a4 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = a4
	a5 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = a5
	*I(p.Add(a, v(u(c))+296)) = l2
	a6 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+292)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = a7
	*I(p.Add(a, v(u(c))+284)) = q
	*I(p.Add(a, v(u(c))+280)) = q
	*I(p.Add(a, v(u(c))+276)) = q
	ac = c + 400
	e = c + 284
	F = c + 280
	ad = c + 276
	ae = c + 292
	af = c + 288
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a8 + a9*g
	ba = *I(p.Add(a, u(ac)))
	bb = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = ba + bb*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ag = G
l:
	ah = *I(p.Add(a, u(e)))
	bc = *I(p.Add(a, u(ad)))
	if ah == bc {
		ai = ag
		goto m
	}
	bd = Fn29994(m, P, ah, l5+g, E, l9)
	a = m.M
	if bd != 0 {
		goto n
	}
	be = *I(p.Add(a, u(F)))
	ai = be
m:
	*I(p.Add(a, u(e))) = ai
	ak = 1
	*B(p.Add(a, v(u(c))+272)) = b(ak)
	*I(p.Add(a, v(u(c))+268)) = x
	*I(p.Add(a, v(u(c))+264)) = w
	bh = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bh
	Fn30113(m, c+260, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = al
	*I(p.Add(a, v(u(c))+280)) = al + 24
	Fn30113(m, c+260, 1)
	a = m.M
o:
	bi = *I(p.Add(a, v(u(c))+280))
	bj = *I(p.Add(a, v(u(c))+276))
	if bi == bj {
		goto c
	}
	bk = *I(p.Add(a, v(u(c))+284))
	bl = Fn29994(m, 0-P, bk, A, E, l9)
	a = m.M
	if bl != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+12))
	bn = *I(p.Add(a, v(u(l5))+12))
	if bm != bn {
		goto a
	}
	bo = *I(p.Add(a, v(u(l2))+16))
	bp = *I(p.Add(a, v(u(l5))+16))
	if bo != bp {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	am = *I(p.Add(a, v(u(c))+292))
	an = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto q
	}
	if an < am {
		goto d
	}
q:
	if an < am {
		goto a
	}
e:
	bJ = *I(p.Add(a, v(u(c))+284))
	ay = 24
	*I(p.Add(a, v(u(c))+284)) = bJ + ay
	bK = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bK + ay
	bL = *I(p.Add(a, v(u(c))+292))
	az = 1
	*I(p.Add(a, v(u(c))+292)) = bL + az
	Fn30113(m, c+260, az)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bM + 1
	goto o
b:
	m.G0 = c + 416
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aU + Y
	*I(p.Add(a, u(z))) = D
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aV + Y
	V = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = bf + aj
	*I(p.Add(a, u(F))) = K
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bg + aj
	ag = K
	goto l
c:
	bN = *I(p.Add(a, v(u(c))+388))
	aA = 24
	*I(p.Add(a, v(u(c))+388)) = bN + aA
	bO = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bO + aA
	bP = *I(p.Add(a, v(u(c))+396))
	aB = 1
	*I(p.Add(a, v(u(c))+396)) = bP + aB
	Fn30113(m, c+364, aB)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bQ + 1
	goto k
a:
	bT = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bT
	bU = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = bU
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = x
	*I(p.Add(a, v(u(c))+212)) = w
	bs = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bs
	bt = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+204)) = bt
	bu = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bu
	bv = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bv
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bw = Fn29995(m, c+64)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+84)) = ao
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ao
	*I(p.Add(a, v(u(c))+132)) = l3
	bx = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bx
	bV = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bV
	by = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = by
	bW = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bW
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bA = Fn35739(m, c+296, c+192, l, l8, l9, l10)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto s
	}
	ap = 8
	aq = c + ap
	bC = m.G0
	ar = 16
	r = bC - ar
	m.G0 = r
	Fn35752(m, r+ap, l10)
	a = m.M
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = bX
	bD = Fn35753(m, aq, bz)
	a = m.M
	m.G0 = r + ar
	as = *I(p.Add(a, v(u(l10))+4))
	bE = *I(p.Add(a, v(u(l10))+16))
	bF = *I(p.Add(a, v(u(l10))+20))
	at = bE + bF
	au = base.I32_div_u_s(at, i(25))
	av = as + au<<2
	bG = *I(p.Add(a, v(u(l10))+8))
	if bG != as {
		goto t
	}
	aw = 0
u:
	*I(p.Add(a, v(u(c))+4)) = aw
	*I(p.Add(a, u(c))) = av
	bY = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bY
	bZ = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bZ
	ax = Fn35751(m, c+16)
	a = m.M
	if ax == 0 {
		goto v
	}
	bI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bI)
v:
	if ax != 0 {
		goto r
	}
	goto e
d:
	bq = *I(p.Add(a, v(u(c))+288))
	br = *I(p.Add(a, v(u(c))+392))
	if bq == br+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
s:
	return 0
t:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = bH + (at-au*25)*160
	goto u
}
func Fn38346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ay, c, L, az, aA, aB, aC, N, aD, aE, aF, aG, O, P, s, t i
	var aH, aI, Q, w, x, R, S, aJ, aK, y, T, d, z, U, V, W i
	var g, A, aL, aM, aN, aO, C, X, Y, aP, aQ, aR, Z, D, aS, aa i
	var aT, q, aU, ab, ac, E, aV, aW, aX, aY, ad, r, aZ, a0, a1, a2 i
	var a3, a4, a5, ae, e, F, af, ag, ah, a6, a7, k, a8, a9, G, ai i
	var aj, ba, bb, bc, ak, K, bd, al, be, am, bf, an, bg, bh, bi, bj i
	var bk, bl, bm, bn, ao, ap, bo, bp, l, bq, br, bs, bt, n, bu, aq i
	var bv, bw, bx, by, bz, bA, bB, bC, ar, bD, f, bE, as, at, bF, bG i
	var bH, bI, bJ, bK, bL, au, bM, bN, av, bO, bP, aw, bQ, bR, ax, bS i
	var o i
	var bT, bU, bV, bW, bX, bY j
	_, _ = bu, bz
	ay = m.G0
	c = ay - 400
	m.G0 = c
	L = 1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if az != L {
		goto g
	}
	aA = *I(p.Add(a, v(u(l2))+64))
	aB = *I(p.Add(a, v(u(l2))+68))
	if u(aA+1) < u(aB) {
		o = L
		goto b
	}
g:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aC != 1 {
		goto h
	}
	N = 1
	aD = *I(p.Add(a, v(u(l5))+64))
	aE = *I(p.Add(a, v(u(l5))+68))
	if u(aD+N) < u(aE) {
		o = N
		goto b
	}
h:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aG = *I(p.Add(a, v(u(l2))+12))
	O = 20
	P = aF + aG*O
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = t
	*I(p.Add(a, v(u(c))+392)) = s
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aI = *I(p.Add(a, v(u(l5))+12))
	Q = aH + aI*O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = x
	*I(p.Add(a, v(u(c))+384)) = w
	R = *I(p.Add(a, u(l5)))
	S = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aK
	y = 0
	*I(p.Add(a, v(u(c))+372)) = y
	*I(p.Add(a, v(u(c))+368)) = y
	*I(p.Add(a, v(u(c))+364)) = y
	T = c + 392
	d = c + 372
	z = c + 368
	U = c + 364
	V = c + 380
	W = c + 376
	g = 24
	A = l5 + g
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aM = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aL + aM*g
	aN = *I(p.Add(a, u(T)))
	aO = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aN + aO*g + g
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	X = C
i:
	Y = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, u(U)))
	if Y == aP {
		Z = X
		goto j
	}
	aQ = Fn29994(m, S, Y, l2+g, A, l9)
	a = m.M
	if aQ != 0 {
		goto k
	}
	aR = *I(p.Add(a, u(z)))
	Z = aR
j:
	*I(p.Add(a, u(d))) = Z
	q = 1
	*B(p.Add(a, v(u(c))+360)) = b(q)
	*I(p.Add(a, v(u(c))+356)) = t
	*I(p.Add(a, v(u(c))+352)) = s
	aU = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aU
	Fn30113(m, c+348, q)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+368)) = ab + ac
	E = l2 + ac
	Fn30113(m, c+348, 1)
	a = m.M
l:
	aV = *I(p.Add(a, v(u(c))+368))
	aW = *I(p.Add(a, v(u(c))+364))
	if aV == aW {
		o = q
		goto b
	}
	aX = *I(p.Add(a, v(u(c))+372))
	aY = Fn29994(m, 0-S, aX, E, A, l9)
	a = m.M
	if aY != 0 {
		o = q
		goto b
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bT
	ad = l8 + 8
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = bU
	r = 0
	*B(p.Add(a, v(u(c))+312)) = b(r)
	aZ = 1
	*B(p.Add(a, v(u(c))+308)) = b(aZ)
	*I(p.Add(a, v(u(c))+304)) = t
	*I(p.Add(a, v(u(c))+300)) = s
	a0 = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = a0
	a1 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = a1
	a2 = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = a2
	a3 = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = a3
	*I(p.Add(a, v(u(c))+280)) = l2
	a4 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = a5
	*I(p.Add(a, v(u(c))+268)) = r
	*I(p.Add(a, v(u(c))+264)) = r
	*I(p.Add(a, v(u(c))+260)) = r
	ae = c + 384
	e = c + 268
	F = c + 264
	af = c + 260
	ag = c + 276
	ah = c + 272
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l5))+56))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a6 + a7*k
	a8 = *I(p.Add(a, u(ae)))
	a9 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = a8 + a9*k + k
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ai = G
m:
	aj = *I(p.Add(a, u(e)))
	ba = *I(p.Add(a, u(af)))
	if aj == ba {
		ak = ai
		goto n
	}
	bb = Fn29994(m, R, aj, l5+k, E, l9)
	a = m.M
	if bb != 0 {
		goto o
	}
	bc = *I(p.Add(a, u(F)))
	ak = bc
n:
	*I(p.Add(a, u(e))) = ak
	am = 1
	*B(p.Add(a, v(u(c))+256)) = b(am)
	*I(p.Add(a, v(u(c))+252)) = x
	*I(p.Add(a, v(u(c))+248)) = w
	bf = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bf
	Fn30113(m, c+244, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = an
	*I(p.Add(a, v(u(c))+264)) = an + 24
	Fn30113(m, c+244, 1)
	a = m.M
p:
	bg = *I(p.Add(a, v(u(c))+264))
	bh = *I(p.Add(a, v(u(c))+260))
	if bg == bh {
		goto d
	}
	bi = *I(p.Add(a, v(u(c))+268))
	bj = Fn29994(m, 0-R, bi, A, E, l9)
	a = m.M
	if bj != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bk = *I(p.Add(a, v(u(l2))+12))
	bl = *I(p.Add(a, v(u(l5))+12))
	if bk != bl {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+16))
	bn = *I(p.Add(a, v(u(l5))+16))
	if bm != bn {
		goto a
	}
	if l6 == 0 {
		goto q
	}
	ao = *I(p.Add(a, v(u(c))+276))
	ap = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto r
	}
	if ap < ao {
		goto e
	}
r:
	if ap < ao {
		goto a
	}
f:
	bL = *I(p.Add(a, v(u(c))+268))
	au = 24
	*I(p.Add(a, v(u(c))+268)) = bL + au
	bM = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bM + au
	bN = *I(p.Add(a, v(u(c))+276))
	av = 1
	*I(p.Add(a, v(u(c))+276)) = bN + av
	Fn30113(m, c+244, av)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bO + 1
	goto p
b:
	m.G0 = c + 400
	return o
k:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aa = 1
	*I(p.Add(a, u(V))) = aS + aa
	*I(p.Add(a, u(z))) = D
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = aT + aa
	X = D
	goto i
s:
	o = 0
	goto b
o:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	al = 1
	*I(p.Add(a, u(ag))) = bd + al
	*I(p.Add(a, u(F))) = K
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = be + al
	ai = K
	goto m
d:
	bP = *I(p.Add(a, v(u(c))+372))
	aw = 24
	*I(p.Add(a, v(u(c))+372)) = bP + aw
	bQ = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bQ + aw
	bR = *I(p.Add(a, v(u(c))+380))
	ax = 1
	*I(p.Add(a, v(u(c))+380)) = bR + ax
	Fn30113(m, c+348, ax)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bS + 1
	goto l
a:
	bV = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bV
	bW = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bW
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = x
	*I(p.Add(a, v(u(c))+196)) = w
	bq = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bq
	br = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = br
	bs = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bs
	bt = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bt
	*I(p.Add(a, v(u(c))+176)) = l5
	n = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 2))) = h(l)
	*I(p.Add(a, v(u(n))+24)) = -1
	*B(p.Add(a, v(u(n))+20)) = b(l)
	*I(p.Add(a, v(u(n))+16)) = l
	bu = Fn29995(m, c+48)
	a = m.M
	aq = -1
	*I(p.Add(a, v(u(c))+68)) = aq
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = aq
	*I(p.Add(a, v(u(c))+116)) = l3
	bv = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bv
	bX = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bX
	bw = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bw
	bY = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bY
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	by = *I(p.Add(a, u(l10)))
	bz = Fn29978(m, c+280, c+176, n, l8, l9, l10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto t
	}
	bB = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+12)) = bB
	bC = *I(p.Add(a, u(l10)))
	*I(p.Add(a, v(u(c))+8)) = bC + (bx - by)
	ar = c + 8
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	f = bD
u:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if f == bE {
		goto v
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if as == 2 {
		goto w
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	if at != 2 {
		goto x
	}
w:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37903(m, bF)
	a = m.M
c:
	f = f + 160
	goto u
e:
	bo = *I(p.Add(a, v(u(c))+272))
	bp = *I(p.Add(a, v(u(c))+376))
	if bo == bp+1 {
		goto f
	}
	goto a
q:
	if l7 == 0 {
		goto a
	}
	goto e
t:
	return 0
y:
	if bK != 0 {
		goto s
	}
	goto f
v:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 9, 1))))
	goto y
x:
	switch as + -1 {
	case 0, 2:
		goto z
	default:
	}
	switch at + -1 {
	case 0, 2:
	default:
		goto c
	}
z:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if bG != 0 {
		goto c
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 4)))
	if bH != 0 {
		goto c
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37978(m, bI)
	a = m.M
	goto c
}
func Fn39373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, R, e, f, q, S, x, r, s, aC, T, aD, U, aE i
	var aF, aG, aH, aI, V, aJ, aK, A, C, W, aL, E, F, G, X, Y i
	var aM, aN, K, Z, g, L, aa, ab, ac, aO, aP, t, aQ, aR, N, ad i
	var ae, aS, aT, aU, af, O, aV, ag, aW, y, aX, ah, aY, aZ, a0, a1 i
	var l, a2, a3, a4, a5, a6, a7, a8, ai, k, P, aj, ak, al, a9, ba i
	var Q, bb, bc, am, an, ao, bd, be, ap, bf, aq, bg, bh, ar, bi, as i
	var bj, bk, bl, bm, w, bn, bo, bp, at, bq, br, au, bs, bt, bu, bv i
	var bw, bx, by, bz, z, bA, av, bB, bC, aw, bD, bE, bF, bG, bH, bI i
	var ax, bJ, bK, ay, bL, bM, az, bN, bO, aA, bP, n i
	var bQ, bR, bS, bT, bU, bV, bW, bX d
	var bY, bZ j
	_, _ = br, bw
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bQ, bR) != 0 {
		q = o
		goto b
	}
	bS = *D(p.Add(a, u(e)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bS, bT) != 0 {
		q = o
		goto b
	}
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bV = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bU, bV) != 0 {
		q = o
		goto b
	}
	bW = *D(p.Add(a, v(u(e))+8))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bW, bX) != 0 {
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != S {
		goto f
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = S
		goto a
	}
f:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto g
	}
	V = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+V) < u(aK) {
		n = V
		goto a
	}
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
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
	aM = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aN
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
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aP = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aO + aP*t
	aQ = *I(p.Add(a, u(Z)))
	aR = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aQ + aR*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, u(aa)))
	if ae == aS {
		af = ad
		goto k
	}
	aT = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aT != 0 {
		goto l
	}
	aU = *I(p.Add(a, u(L)))
	af = aU
k:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	aX = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aX
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	aY = *I(p.Add(a, v(u(c))+288))
	aZ = *I(p.Add(a, v(u(c))+284))
	if aY == aZ {
		n = y
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+292))
	a1 = Fn29510(m, 0-Y, a0, e, f, s)
	a = m.M
	if a1 != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	a2 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a2)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a3 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a3
	a4 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a4
	a5 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a5
	a6 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a6
	*I(p.Add(a, v(u(c))+232)) = l1
	a7 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a8
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ba = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a9 + (l-ba)*Q
	bb = *I(p.Add(a, u(ai)))
	bc = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bb + (l-bc)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bd = *I(p.Add(a, u(aj)))
	if ao == bd {
		goto d
	}
	be = Fn29510(m, X, ao+-24, l2+Q, e, s)
	a = m.M
	if be == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bf + aq
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bg + aq
	goto n
a:
	m.G0 = c + 320
	return n
h:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aL + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aV + ag
	*I(p.Add(a, u(L))) = O
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aW + ag
	ad = O
	goto j
o:
	n = 0
	goto a
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bi = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bi
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bj = *I(p.Add(a, v(u(c))+216))
	bk = *I(p.Add(a, v(u(c))+212))
	if bj == bk {
		goto e
	}
	bl = *I(p.Add(a, v(u(c))+220))
	bm = Fn29510(m, 0-X, bl+-24, f, e, s)
	a = m.M
	if bm != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	bn = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bn
	bo = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bo
	bp = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bp + at
	bq = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bq + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	br = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aD
	bs = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bs
	bY = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bY
	bt = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bt
	bZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bZ
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bv = *I(p.Add(a, u(r)))
	bw = Fn38801(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto r
	}
	by = *I(p.Add(a, u(r)))
	bz = *I(p.Add(a, v(u(r))+4))
	z = by + (bu - bv)
s:
	if z == bz {
		goto t
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	switch bA + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	z = z + 160
	goto s
d:
	bh = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bh
	goto p
e:
	bM = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bM + az
	bN = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bN + az
	bO = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bO + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bP + 1
	goto m
r:
	return 0
t:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 9, 1))))
	if bH != 0 {
		goto o
	}
	bI = *I(p.Add(a, v(u(c))+220))
	ax = -24
	*I(p.Add(a, v(u(c))+220)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bJ + ax
	bK = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bK + ay
	Fn30981(m, c+196, ay)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bL + 1
	goto q
v:
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bF)
	goto c
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bC = *I(p.Add(a, v(u(av))+28))
	if bB != bC {
		goto c
	}
	aw = *I(p.Add(a, u(x)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 246 < u((bD+-58)&255) {
		goto c
	}
	bE = 49
	*B(p.Add(a, u(aw))) = b(bE)
	goto c
}
func Fn39459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, R, e, f, q, S, x, r, s, aC, T, aD, aE, aF i
	var aG, aH, aI, aJ, U, aK, aL, aM, aN, V, A, C, W, aO, E, F i
	var G, X, Y, aP, aQ, K, Z, g, L, aa, ab, ac, aR, aS, t, aT i
	var aU, N, ad, ae, aV, aW, aX, af, O, aY, ag, aZ, y, a0, ah, a1 i
	var a2, a3, a4, l, a5, a6, a7, a8, a9, ba, bb, ai, k, P, aj, ak i
	var al, bc, bd, Q, be, bf, am, an, ao, bg, bh, ap, bi, aq, bj, bk i
	var ar, bl, as, bm, bn, bo, bp, w, bq, br, bs, at, bt, bu, au, bv i
	var bw, bx, by, bz, bA, bB, bC, z, bD, av, bE, bF, aw, bG, bH, bI i
	var bJ, bK, bL, ax, bM, bN, ay, bO, bP, az, bQ, bR, aA, bS, n i
	var bT, bU, bV, bW, bX, bY, bZ, b0 d
	var b1, b2 j
	_, _ = bu, bz
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto b
	}
	bV = *D(p.Add(a, u(e)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto b
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bY = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, v(u(e))+8))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bZ, b0) != 0 {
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != S {
		goto f
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = S
		goto a
	}
f:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto g
	}
	U = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+U) < u(aL) {
		n = U
		goto a
	}
g:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aN = *I(p.Add(a, v(u(l1))+12))
	V = aM + aN*20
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
	aP = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aQ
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
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aS = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aR + aS*t
	aT = *I(p.Add(a, u(Z)))
	aU = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aT + aU*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aV = *I(p.Add(a, u(aa)))
	if ae == aV {
		af = ad
		goto k
	}
	aW = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aW != 0 {
		goto l
	}
	aX = *I(p.Add(a, u(L)))
	af = aX
k:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	a0 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a0
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	a1 = *I(p.Add(a, v(u(c))+288))
	a2 = *I(p.Add(a, v(u(c))+284))
	if a1 == a2 {
		n = y
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+292))
	a4 = Fn29510(m, 0-Y, a3, e, f, s)
	a = m.M
	if a4 != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	a5 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a5)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a6 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a6
	a7 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a7
	a8 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a8
	a9 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a9
	*I(p.Add(a, v(u(c))+232)) = l1
	ba = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bb
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bd = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bc + (l-bd)*Q
	be = *I(p.Add(a, u(ai)))
	bf = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = be + (l-bf)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bg = *I(p.Add(a, u(aj)))
	if ao == bg {
		goto d
	}
	bh = Fn29510(m, X, ao+-24, l2+Q, e, s)
	a = m.M
	if bh == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bi + aq
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + aq
	goto n
a:
	m.G0 = c + 320
	return n
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aO + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aY + ag
	*I(p.Add(a, u(L))) = O
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aZ + ag
	ad = O
	goto j
o:
	n = 0
	goto a
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bl = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bl
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bm = *I(p.Add(a, v(u(c))+216))
	bn = *I(p.Add(a, v(u(c))+212))
	if bm == bn {
		goto e
	}
	bo = *I(p.Add(a, v(u(c))+220))
	bp = Fn29510(m, 0-X, bo+-24, f, e, s)
	a = m.M
	if bp != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	bq = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bq
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = br
	bs = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bs + at
	bt = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bt + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bu = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aD
	bv = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bv
	b1 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b1
	bw = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bw
	b2 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b2
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	by = *I(p.Add(a, u(r)))
	bz = Fn38801(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto r
	}
	bB = *I(p.Add(a, u(r)))
	bC = *I(p.Add(a, v(u(r))+4))
	z = bB + (bx - by)
s:
	if z == bC {
		goto t
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	switch bD + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	z = z + 160
	goto s
d:
	bk = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bk
	goto p
e:
	bP = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bQ + az
	bR = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bR + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bS + 1
	goto m
r:
	return 0
t:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 9, 1))))
	if bK != 0 {
		goto o
	}
	bL = *I(p.Add(a, v(u(c))+220))
	ax = -24
	*I(p.Add(a, v(u(c))+220)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bM + ax
	bN = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bN + ay
	Fn30981(m, c+196, ay)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bO + 1
	goto q
v:
	bI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bI)
	goto c
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bF = *I(p.Add(a, v(u(av))+28))
	if bE != bF {
		goto c
	}
	aw = *I(p.Add(a, u(x)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 246 < u((bG+-58)&255) {
		goto c
	}
	bH = 49
	*B(p.Add(a, u(aw))) = b(bH)
	goto c
}
func Fn39794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, c, aN, aO, aP, o, aQ, R, aR, aS, aT, aU, l, S, T, U i
	var V, W, z, A, X, f, q, aV, Y, aW, r, Z, C, aa, ab, ac i
	var aX, aY, aZ, a0, e, ad, ae, af, a1, a2, E, a3, ag, s, F, G i
	var K, g, t, a4, a5, a6, a7, a8, ah, a9, ba, L, bb, ai, bc, aj i
	var bd, be, N, ak, bf, bg, al, am, an, bh, O, ao, bi, k, bj, bk i
	var bl, bm, ap, n, aq, bn, bo, bp, bq, br, bs, bt, bu, P, bv, bw i
	var ar, as, at, bx, by, bz, au, av, bA, aw, bB, bC, ax, ay, az, aA i
	var aB, Q, aC, bD, aD i
	var bE, bF, w, aE, aF, x, aG, aH, bG, bH, bI, bJ, bK, bL, bM, bN j
	var bO, bP, bQ j
	var bR, bS, bT, bU, aI, aJ, bV, bW, aK, aL, y, bX, bY d
	_, _ = a9, bv
	aM = m.G0
	c = aM - 272
	m.G0 = c
	if l1 != 1 {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, u(l0)))
	o = aO
j:
	if o == aP {
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(o+-220)), 0, 4)))
	if aQ != aN {
		goto c
	}
	R = o + -240
	*I(p.Add(a, v(u(l0))+4)) = R
	o = R
	goto j
d:
	m.G0 = c + 272
	return aD
k:
	S = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, u(l0)))
	U = base.I32_div_s(S-T, i(240))
	if u(U) <= u(l) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S+-228)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(T+l*240)), 8, 4))) = U + -1
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	W = V + -24
	z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V+-20)), 0, 4)))
	if z == A {
		goto m
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+-16)), 0, 8))) = bE
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 8))) = bF
m:
	X = l0 + 100
	f = c + 192
	q = l
n:
	aV = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, u(l0)))
	aW = base.I32_div_s(aV-Y, i(240))
	if u(q) < u(aW) {
		goto o
	}
	*I(p.Add(a, v(u(l0))+24)) = -1
	aD = 1
	goto d
e:
	aD = 0
	goto d
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != -1 {
		goto k
	}
	goto e
c:
	aR = *I(p.Add(a, v(u(l0))+36))
	Fn39891(m, l0+32, aR+-28)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+48))
	Fn39890(m, l0+44, aT+-80)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		*I(p.Add(a, v(u(l0))+24)) = -1
		goto e
	}
a:
	return 0
o:
	r = Y + q*240
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	C = 24
	aa = *I(p.Add(a, v(u(r))+28))
	ab = aa * C
	ac = Z*C - ab
	aX = base.I32_div_s(ac, C)
	if Z == aa {
		goto b
	}
	aY = *I(p.Add(a, v(u(r))+20))
	aZ = *I(p.Add(a, v(u(r))+4))
	a0 = *I(p.Add(a, u(W)))
	e = c + 168
	w = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = w
	*J(p.Add(a, v(u(e))+32)) = w
	ad = -1
	*I(p.Add(a, v(u(e))+16)) = ad
	aE = -1
	*J(p.Add(a, v(u(e))+8)) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = w
	*J(p.Add(a, v(u(e))+56)) = w
	ae = 10841320
	*I(p.Add(a, v(u(e))+24)) = ae
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = aF
	*J(p.Add(a, v(u(e))+72)) = aE
	*I(p.Add(a, v(u(e))+48)) = ae
	af = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 2))) = h(af)
	*I(p.Add(a, v(u(e))+92)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(af)
	Fn30813(m, c+192)
	a = m.M
	*J(p.Add(a, u(e))) = aF
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 10841320
	E = a0 + ab
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bR
	bS = *D(p.Add(a, v(u(E))+8))
	*D(p.Add(a, v(u(c))+152)) = bS
	a3 = base.I32_div_s(a2-a1, i(104))
	ag = 0
	s = E + 32
	F = ac + -24
	G = ag
	K = ag
	g = a3
	t = 1
p:
	if F != 0 {
		goto q
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if a4 == 0 {
		L = g
		goto r
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 1))))
	if a5 != 0 {
		ah = g
		goto s
	}
	a6 = *I(p.Add(a, v(u(l0))+104))
	a7 = *I(p.Add(a, v(u(l0))+100))
	a8 = base.I32_div_s(a6-a7, i(104))
	ah = a8
s:
	a9 = Fn30808(m, X, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = ah
r:
	bb = *I(p.Add(a, v(u(l0))+104))
	ai = *I(p.Add(a, v(u(l0))+100))
	bc = base.I32_div_s(bb-ai, i(104))
	if u(bc) <= u(L) {
		goto b
	}
	aj = ai + L*104
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 88, 1))))
	if bd != 0 {
		goto b
	}
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 97, 1))) = b(be)
b:
	q = q + 1
	goto n
q:
	*I(p.Add(a, v(u(c))+120)) = 10841320
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*D(p.Add(a, v(u(c))+128)) = bT
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = bU
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+112)) = c + 144
	*J(p.Add(a, v(u(c))+104)) = 0
	N = c + 112
	ak = c + 104
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 8)))
	bg = *I(p.Add(a, u(N)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 8)))
	if base.F64_lt(aI, aJ) != 0 {
		goto t
	}
	al = 0
u:
	if base.F64_gt(aI, aJ) != 0 {
		goto v
	}
	am = al
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = am
	Fn30814(m, N, ak)
	a = m.M
	an = 0
	bh = *I(p.Add(a, v(u(c))+104))
	if bh != 0 {
		n = an
		goto f
	}
	O = c + 112
	ao = 0
	bi = m.G0
	k = bi - 16
	m.G0 = k
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bV
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 8)))
	*D(p.Add(a, u(k))) = bW
	bl = Fn29370(m, k+8, k)
	a = m.M
	if bl == ao {
		ap = ao
		goto x
	}
	bm = Fn30815(m, O)
	a = m.M
	ap = bm
x:
	m.G0 = k + 16
	if ap == 0 {
		n = an
		goto f
	}
	*J(p.Add(a, v(u(c))+104)) = -420906795107
	n = 1
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if aq == 0 {
		au = g
		goto y
	}
	bn = *I(p.Add(a, v(u(c))+104))
	bo = *I(p.Add(a, u(e)))
	if bn != bo {
		goto g
	}
	if 10 < u(aq) {
		goto g
	}
	bp = *I(p.Add(a, v(u(c))+108))
	bq = *I(p.Add(a, v(u(c))+172))
	if bp == bq {
		ay = g
		goto h
	}
g:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 1))))
	if br != 0 {
		P = g
		goto z
	}
	bs = *I(p.Add(a, v(u(l0))+104))
	bt = *I(p.Add(a, v(u(l0))+100))
	bu = base.I32_div_s(bs-bt, i(104))
	P = bu
z:
	bv = Fn30808(m, X, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = 9221120237041090560
	*J(p.Add(a, v(u(c))+40)) = x
	*J(p.Add(a, v(u(c))+32)) = x
	ar = -1
	*I(p.Add(a, v(u(c))+16)) = ar
	aG = -1
	*J(p.Add(a, v(u(c))+8)) = aG
	*J(p.Add(a, v(u(c))+64)) = x
	*J(p.Add(a, v(u(c))+56)) = x
	as = 10841320
	*I(p.Add(a, v(u(c))+24)) = as
	aH = 0
	*J(p.Add(a, v(u(c))+80)) = aH
	*J(p.Add(a, v(u(c))+72)) = aG
	*I(p.Add(a, v(u(c))+48)) = as
	at = 0
	*H(p.Add(a, v(u(c))+96)) = h(at)
	*I(p.Add(a, v(u(c))+92)) = ar
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(at)
	Fn30813(m, c+24)
	a = m.M
	*J(p.Add(a, u(c))) = aH
	bG = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = bG
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = bI
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bJ
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bK
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = bL
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = bM
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = bN
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 2))) = h(bx)
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = by
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = bO
	bz = *I(p.Add(a, v(u(c))+248))
	if bz != 0 {
		ay = P
		goto h
	}
	au = P
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = K
	*I(p.Add(a, v(u(c))+180)) = aY
	*I(p.Add(a, v(u(c))+176)) = aZ
	*I(p.Add(a, v(u(c))+240)) = G
	*I(p.Add(a, v(u(c))+252)) = aX
	av = -1
	*I(p.Add(a, v(u(c))+184)) = av
	*B(p.Add(a, v(u(c))+256)) = b(n)
	if (n|(t^av))&1 != 0 {
		aw = t
		goto A
	}
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 1))) = b(bA)
	aw = 0
A:
	bB = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, u(e))) = bB
	bC = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, v(u(c))+172)) = bC
	ax = c + 144
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aK
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aL
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = aL
	*D(p.Add(a, v(u(f))+32)) = aK
	Fn30812(m, f, c+120)
	a = m.M
	aA = au
	aB = aw
B:
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = bQ
	Q = 1
	aC = G + Q
	*I(p.Add(a, v(u(c))+244)) = aC
	bD = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bD + Q
	s = s + 24
	F = F + -24
	G = aC
	K = K + (n ^ Q)
	g = aA
	t = aB
	goto p
t:
	al = -1
	goto u
v:
	am = 1
	goto w
h:
	az = c + 120
	y = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, bX) == 0 {
		goto C
	}
	*D(p.Add(a, v(u(f))+8)) = y
C:
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(y, bY) == 0 {
		goto D
	}
	*D(p.Add(a, v(u(f))+32)) = y
D:
	Fn30828(m, f, az)
	a = m.M
	aA = ay
	aB = t
	goto B
}
func Fn40448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c, o, R, e, f, q, S, aK, T, r, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, U, aU, aV, aW, aX, V, W, aY, C, E, F, aZ i
	var a0, X, Y, a1, G, K, L, Z, aa, a2, a3, s, ab, g, N, ac i
	var ad, ae, a4, a5, O, a6, a7, af, ag, ah, a8, a9, ai, ba, aj, bb i
	var bc, y, bd, ak, be, bf, bg, bh, l, bi, bj, bk, bl, z, bm, bn i
	var bo, al, k, P, am, an, ao, bp, bq, Q, br, bs, ap, aq, bt, bu i
	var ar, bv, as, bw, bx, at, by, au, bz, bA, bB, bC, t, bD, bE, bF i
	var av, bG, w, bH, aw, bI, bJ, bK, ax, x, bL, bM, ay, A, bN, az i
	var bO, bP, aA, aB, aC, bQ, bR, aD, aE, bS, bT, aF, bU, bV, aG, bW i
	var bX, aH, bY, bZ, aI, b0, n i
	var b1, b2, b3, b4, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd j
	_, _ = bH, bN
	aJ = m.G0
	c = aJ - 336
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b1, b2) != 0 {
		q = o
		goto b
	}
	b3 = *D(p.Add(a, u(e)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b3, b4) != 0 {
		q = o
		goto b
	}
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b5, b6) != 0 {
		q = o
		goto b
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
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
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, v(u(l0))+8))
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, u(l0)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aQ != S {
		goto f
	}
	aR = *I(p.Add(a, v(u(l1))+64))
	aS = *I(p.Add(a, v(u(l1))+68))
	if u(aR+1) < u(aS) {
		n = S
		goto a
	}
f:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aT != 1 {
		goto g
	}
	U = 1
	aU = *I(p.Add(a, v(u(l2))+64))
	aV = *I(p.Add(a, v(u(l2))+68))
	if u(aU+U) < u(aV) {
		n = U
		goto a
	}
g:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aX = *I(p.Add(a, v(u(l1))+12))
	V = aW + aX*44
	W = *I(p.Add(a, v(u(l1))+16))
	if -1 < W {
		goto h
	}
	C = V + 4
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+328)) = F
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l2))+12))
	X = aZ + a0*44
	Y = *I(p.Add(a, v(u(l2))+16))
	if -1 < Y {
		goto j
	}
	G = X + 4
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = L
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = a3
	s = 0
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = s
	*I(p.Add(a, v(u(c))+300)) = s
	ab = c + 328
	g = c + 308
	N = c + 304
	ac = c + 300
	ad = c + 316
	ae = c + 312
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = a4 + (s-a5)*O
	a6 = *I(p.Add(a, u(ab)))
	a7 = *I(p.Add(a, v(u(l1))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a6 + (s-a7)*O + af
	ag = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ag
l:
	ah = *I(p.Add(a, u(g)))
	a8 = *I(p.Add(a, u(ac)))
	if ah == a8 {
		goto c
	}
	a9 = Fn29510(m, aa, ah+-24, l1+O, f, r)
	a = m.M
	if a9 == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ai + -24
	*I(p.Add(a, u(N))) = ai
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = ba + aj
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bb + aj
	goto l
a:
	m.G0 = c + 336
	return n
h:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	C = aY + W*24
	goto i
j:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	G = a1 + Y*24
	goto k
m:
	y = 1
	*B(p.Add(a, v(u(c))+296)) = b(y)
	*I(p.Add(a, v(u(c))+292)) = E
	*I(p.Add(a, v(u(c))+288)) = F
	bd = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = bd
	Fn30981(m, c+284, y)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = ak
	*I(p.Add(a, v(u(c))+304)) = ak + -24
	Fn30981(m, c+284, 1)
	a = m.M
n:
	be = *I(p.Add(a, v(u(c))+304))
	bf = *I(p.Add(a, v(u(c))+300))
	if be == bf {
		n = y
		goto a
	}
	bg = *I(p.Add(a, v(u(c))+308))
	bh = Fn29510(m, 0-aa, bg+-24, e, f, r)
	a = m.M
	if bh != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	bi = 1
	*B(p.Add(a, v(u(c))+276)) = b(bi)
	*I(p.Add(a, v(u(c))+272)) = E
	*I(p.Add(a, v(u(c))+268)) = F
	bj = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = bj
	bk = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bk
	*I(p.Add(a, v(u(c))+248)) = l1
	bl = *I(p.Add(a, v(u(c))+304))
	z = -24
	*I(p.Add(a, v(u(c))+260)) = bl + z
	bm = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bm + z
	bn = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bo
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	al = c + 320
	k = c + 236
	P = c + 232
	am = c + 228
	an = c + 244
	ao = c + 240
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bq = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bp + (l-bq)*Q
	br = *I(p.Add(a, u(al)))
	bs = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = br + (l-bs)*Q + z
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + z
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ap
o:
	aq = *I(p.Add(a, u(k)))
	bt = *I(p.Add(a, u(am)))
	if aq == bt {
		goto d
	}
	bu = Fn29510(m, Z, aq+-24, l2+Q, e, r)
	a = m.M
	if bu == 0 {
		goto d
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(P))) = ar
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	as = 1
	*I(p.Add(a, u(an))) = bv + as
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = bw + as
	goto o
c:
	bc = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = bc
	goto m
p:
	n = 0
	goto a
q:
	at = 1
	*B(p.Add(a, v(u(c))+224)) = b(at)
	*I(p.Add(a, v(u(c))+220)) = K
	*I(p.Add(a, v(u(c))+216)) = L
	by = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = by
	Fn30981(m, c+212, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = au
	*I(p.Add(a, v(u(c))+232)) = au + -24
	Fn30981(m, c+212, 1)
	a = m.M
r:
	bz = *I(p.Add(a, v(u(c))+232))
	bA = *I(p.Add(a, v(u(c))+228))
	if bz == bA {
		goto e
	}
	bB = *I(p.Add(a, v(u(c))+236))
	bC = Fn29510(m, 0-Z, bB+-24, f, e, r)
	a = m.M
	if bC != 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, v(u(c))+208)) = b(t)
	*B(p.Add(a, v(u(c))+204)) = b(t)
	*I(p.Add(a, v(u(c))+200)) = K
	*I(p.Add(a, v(u(c))+196)) = L
	bD = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bD
	bE = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bE
	bF = *I(p.Add(a, v(u(c))+232))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bF + av
	bG = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bG + av
	*I(p.Add(a, v(u(c))+176)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bH = Fn35543(m, c+64)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+84)) = aw
	*I(p.Add(a, v(u(c))+68)) = aP
	*I(p.Add(a, v(u(c))+140)) = aw
	*I(p.Add(a, v(u(c))+124)) = aN
	bI = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bI
	b9 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b9
	bJ = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = bJ
	ca = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = ca
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	ax = c + 8
	x = Fn40694(m, c+248, c+176, w, aL, r, T)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto s
	}
	bM = m.G0
	ay = 16
	A = bM - ay
	m.G0 = A
	Fn35556(m, A+8, x)
	a = m.M
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = cb
	bN = Fn35557(m, ax, bK)
	a = m.M
	m.G0 = A + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aA = bO + bP
	aB = base.I32_div_u_s(aA, i(28))
	aC = az + aB<<2
	bQ = *I(p.Add(a, v(u(x))+8))
	if bQ != az {
		goto t
	}
	aD = 0
u:
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, u(c))) = aC
	cc = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = cc
	cd = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cd
	aE = Fn35555(m, c+16)
	a = m.M
	if aE == 0 {
		goto v
	}
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(bS)
v:
	if aE != 0 {
		goto p
	}
	bT = *I(p.Add(a, v(u(c))+236))
	aF = -24
	*I(p.Add(a, v(u(c))+236)) = bT + aF
	bU = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bU + aF
	bV = *I(p.Add(a, v(u(c))+244))
	aG = 1
	*I(p.Add(a, v(u(c))+244)) = bV + aG
	Fn30981(m, c+212, aG)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bW + 1
	goto r
d:
	bx = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bx
	goto q
e:
	bX = *I(p.Add(a, v(u(c))+308))
	aH = -24
	*I(p.Add(a, v(u(c))+308)) = bX + aH
	bY = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bY + aH
	bZ = *I(p.Add(a, v(u(c))+316))
	aI = 1
	*I(p.Add(a, v(u(c))+316)) = bZ + aI
	Fn30981(m, c+284, aI)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = b0 + 1
	goto n
s:
	return 0
t:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = bR + (aA-aB*28)*144
	goto u
}
func Fn40930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, T, e, f, aV, g, U, x, V, aW, W, q, y, aX, aY i
	var X, aZ, a0, a1, a2, a3, Y, a4, a5, C, E, a6, a7, Z, aa, a8 i
	var F, G, K, ab, ac, a9, ba, L, ad, k, N, ae, af, ag, bb, bc i
	var r, bd, be, O, ah, ai, bf, bg, bh, aj, P, bi, ak, bj, z, bk i
	var al, bl, bm, bn, bo, n, bp, bq, br, bs, bt, am, bu, bv, an, l i
	var Q, ao, ap, aq, bw, bx, R, by, bz, ar, as, at, bA, bB, au, bC i
	var av, bD, bE, aw, bF, ax, bG, bH, bI, bJ, s, bK, bL, bM, ay, bN i
	var t, bO, az, bP, bQ, bR, aA, w, bS, bT, aB, A, bU, aC, bV, bW i
	var aD, aE, aF, bX, bY, aG, aH, bZ, b0, aI, b1, b2, aJ, b3, b4, aK i
	var b5, b6, aL, b7, o i
	var aM, aN, aO, S, aP, b8, aQ, aR, aS, aT, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci, cj, ck, cl j
	_, _ = bO, bU
	aU = m.G0
	c = aU - 416
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aO
	if base.F64_lt(base.F64_sub(aN, aM), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aP = base.F64_sub(S, aO)
	if base.F64_lt(aP, d(6.283185307179586)) == 0 {
		goto b
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = base.F64_add(b8, aQ)
	if base.F64_gt(aR, aN) == 0 {
		goto b
	}
	aS = base.F64_add(aP, base.F64_add(aR, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aS, S)), d(3.141592653589793)) != 0 {
		goto f
	}
	aT = aS
g:
	if base.F64_lt(aT, aQ) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = U
		goto c
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
		x = U
		goto c
	}
	x = 0
c:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	W = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aX = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aZ = *I(p.Add(a, u(l0)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a0 != V {
		goto h
	}
	a1 = *I(p.Add(a, v(u(l1))+64))
	a2 = *I(p.Add(a, v(u(l1))+68))
	if u(a1+1) < u(a2) {
		o = V
		goto a
	}
h:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a3 != 1 {
		goto i
	}
	Y = 1
	a4 = *I(p.Add(a, v(u(l2))+64))
	a5 = *I(p.Add(a, v(u(l2))+68))
	if u(a4+Y) < u(a5) {
		o = Y
		goto a
	}
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = E
	*I(p.Add(a, v(u(c))+408)) = C
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	a7 = *I(p.Add(a, v(u(l2))+12))
	Z = a6 + a7*44
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto j
	}
	F = Z + 4
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+396)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = ba
	L = 0
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = L
	*I(p.Add(a, v(u(c))+380)) = L
	ad = c + 408
	k = c + 388
	N = c + 384
	ae = c + 380
	af = c + 396
	ag = c + 392
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bc = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*r
	bd = *I(p.Add(a, u(ad)))
	be = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bd + be*r + r
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + r
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
l:
	ai = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(ae)))
	if ai == bf {
		aj = ah
		goto m
	}
	bg = Fn29994(m, ac, ai, l1+r, f, q)
	a = m.M
	if bg != 0 {
		goto n
	}
	bh = *I(p.Add(a, u(N)))
	aj = bh
m:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+376)) = b(z)
	*I(p.Add(a, v(u(c))+372)) = E
	*I(p.Add(a, v(u(c))+368)) = C
	bk = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = bk
	Fn30113(m, c+364, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = al
	*I(p.Add(a, v(u(c))+384)) = al + 24
	Fn30113(m, c+364, 1)
	a = m.M
o:
	bl = *I(p.Add(a, v(u(c))+384))
	bm = *I(p.Add(a, v(u(c))+380))
	if bl == bm {
		o = z
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+388))
	bo = Fn29994(m, 0-ac, bn, e, f, q)
	a = m.M
	if bo != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+328)) = b(n)
	bp = 1
	*B(p.Add(a, v(u(c))+324)) = b(bp)
	*I(p.Add(a, v(u(c))+320)) = E
	*I(p.Add(a, v(u(c))+316)) = C
	bq = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = bq
	br = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = br
	bs = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = bs
	bt = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bt
	*I(p.Add(a, v(u(c))+296)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = ce
	bu = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+292)) = bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = bv
	*I(p.Add(a, v(u(c))+284)) = n
	*I(p.Add(a, v(u(c))+280)) = n
	*I(p.Add(a, v(u(c))+276)) = n
	an = c + 400
	l = c + 284
	Q = c + 280
	ao = c + 276
	ap = c + 292
	aq = c + 288
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bx = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bw + (n-bx)*R
	by = *I(p.Add(a, u(an)))
	bz = *I(p.Add(a, v(u(l2))+60))
	ar = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = by + (n-bz)*R + ar
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + ar
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
p:
	at = *I(p.Add(a, u(l)))
	bA = *I(p.Add(a, u(ao)))
	if at == bA {
		goto d
	}
	bB = Fn29994(m, ab, at+-24, l2+R, e, q)
	a = m.M
	if bB == 0 {
		goto d
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	av = 1
	*I(p.Add(a, u(ap))) = bC + av
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bD + av
	goto p
a:
	m.G0 = c + 416
	return o
f:
	aT = S
	goto g
j:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	F = a8 + aa*24
	goto k
n:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bi + ak
	*I(p.Add(a, u(N))) = P
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bj + ak
	ah = P
	goto l
q:
	o = 0
	goto a
r:
	aw = 1
	*B(p.Add(a, v(u(c))+272)) = b(aw)
	*I(p.Add(a, v(u(c))+268)) = G
	*I(p.Add(a, v(u(c))+264)) = K
	bF = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bF
	Fn30283(m, c+260, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = ax
	*I(p.Add(a, v(u(c))+280)) = ax + -24
	Fn30283(m, c+260, 1)
	a = m.M
s:
	bG = *I(p.Add(a, v(u(c))+280))
	bH = *I(p.Add(a, v(u(c))+276))
	if bG == bH {
		goto e
	}
	bI = *I(p.Add(a, v(u(c))+284))
	bJ = Fn29994(m, 0-ab, bI+-24, f, e, q)
	a = m.M
	if bJ != 0 {
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+224)) = b(s)
	*B(p.Add(a, v(u(c))+220)) = b(s)
	*I(p.Add(a, v(u(c))+216)) = G
	*I(p.Add(a, v(u(c))+212)) = K
	bK = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bK
	bL = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bL
	bM = *I(p.Add(a, v(u(c))+280))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bM + ay
	bN = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bN + ay
	*I(p.Add(a, v(u(c))+192)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = cg
	t = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 2))) = h(s)
	*I(p.Add(a, v(u(t))+24)) = -1
	*B(p.Add(a, v(u(t))+20)) = b(s)
	*I(p.Add(a, v(u(t))+16)) = s
	bO = Fn29995(m, c+64)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+84)) = az
	*I(p.Add(a, v(u(c))+68)) = aZ
	*I(p.Add(a, v(u(c))+148)) = az
	*I(p.Add(a, v(u(c))+132)) = aY
	bP = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bP
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = ch
	bQ = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bQ
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = ci
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aA = c + 8
	w = Fn40846(m, c+296, c+192, t, y, q, W)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto t
	}
	bT = m.G0
	aB = 16
	A = bT - aB
	m.G0 = A
	Fn35752(m, A+8, w)
	a = m.M
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = cj
	bU = Fn35753(m, aA, bR)
	a = m.M
	m.G0 = A + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aD = bV + bW
	aE = base.I32_div_u_s(aD, i(25))
	aF = aC + aE<<2
	bX = *I(p.Add(a, v(u(w))+8))
	if bX != aC {
		goto u
	}
	aG = 0
v:
	*I(p.Add(a, v(u(c))+4)) = aG
	*I(p.Add(a, u(c))) = aF
	ck = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = ck
	cl = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cl
	aH = Fn35751(m, c+16)
	a = m.M
	if aH == 0 {
		goto w
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(bZ)
w:
	if aH != 0 {
		goto q
	}
	b0 = *I(p.Add(a, v(u(c))+284))
	aI = -24
	*I(p.Add(a, v(u(c))+284)) = b0 + aI
	b1 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = b1 + aI
	b2 = *I(p.Add(a, v(u(c))+292))
	aJ = 1
	*I(p.Add(a, v(u(c))+292)) = b2 + aJ
	Fn30283(m, c+260, aJ)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b3 + 1
	goto s
d:
	bE = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bE
	goto r
e:
	b4 = *I(p.Add(a, v(u(c))+388))
	aK = 24
	*I(p.Add(a, v(u(c))+388)) = b4 + aK
	b5 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = b5 + aK
	b6 = *I(p.Add(a, v(u(c))+396))
	aL = 1
	*I(p.Add(a, v(u(c))+396)) = b6 + aL
	Fn30113(m, c+364, aL)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = b7 + 1
	goto o
t:
	return 0
u:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = bY + (aD-aE*25)*160
	goto v
}
func Fn40964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, T, e, f, aV, g, U, x, V, aW, W, q, y, X, aX i
	var aY, aZ, a0, a1, a2, a3, Y, a4, a5, a6, a7, Z, C, E, aa, a8 i
	var F, G, K, ab, ac, a9, ba, L, ad, k, N, ae, af, ag, bb, bc i
	var r, bd, be, O, ah, ai, bf, bg, bh, aj, P, bi, ak, bj, z, bk i
	var al, bl, bm, bn, bo, n, bp, bq, br, bs, bt, am, bu, bv, an, l i
	var Q, ao, ap, aq, bw, bx, R, by, bz, ar, as, at, bA, bB, au, bC i
	var av, bD, bE, aw, bF, ax, bG, bH, bI, bJ, s, bK, bL, bM, ay, bN i
	var t, bO, az, bP, bQ, bR, aA, w, bS, bT, aB, A, bU, aC, bV, bW i
	var aD, aE, aF, bX, bY, aG, aH, bZ, b0, aI, b1, b2, aJ, b3, b4, aK i
	var b5, b6, aL, b7, o i
	var aM, aN, aO, S, aP, b8, aQ, aR, aS, aT, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci, cj, ck, cl j
	_, _ = bO, bU
	aU = m.G0
	c = aU - 416
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aO
	if base.F64_lt(base.F64_sub(aN, aM), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aP = base.F64_sub(S, aO)
	if base.F64_lt(aP, d(6.283185307179586)) == 0 {
		goto b
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = base.F64_add(b8, aQ)
	if base.F64_gt(aR, aN) == 0 {
		goto b
	}
	aS = base.F64_add(aP, base.F64_add(aR, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aS, S)), d(3.141592653589793)) != 0 {
		goto f
	}
	aT = aS
g:
	if base.F64_lt(aT, aQ) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = U
		goto c
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
		x = U
		goto c
	}
	x = 0
c:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	W = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, v(u(l0))+8))
	aY = *I(p.Add(a, v(u(l0))+4))
	aZ = *I(p.Add(a, u(l0)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a0 != V {
		goto h
	}
	a1 = *I(p.Add(a, v(u(l1))+64))
	a2 = *I(p.Add(a, v(u(l1))+68))
	if u(a1+1) < u(a2) {
		o = V
		goto a
	}
h:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a3 != 1 {
		goto i
	}
	Y = 1
	a4 = *I(p.Add(a, v(u(l2))+64))
	a5 = *I(p.Add(a, v(u(l2))+68))
	if u(a4+Y) < u(a5) {
		o = Y
		goto a
	}
i:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	a7 = *I(p.Add(a, v(u(l1))+12))
	Z = a6 + a7*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = E
	*I(p.Add(a, v(u(c))+408)) = C
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto j
	}
	F = X + 4
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+396)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = ba
	L = 0
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = L
	*I(p.Add(a, v(u(c))+380)) = L
	ad = c + 408
	k = c + 388
	N = c + 384
	ae = c + 380
	af = c + 396
	ag = c + 392
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bc = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*r
	bd = *I(p.Add(a, u(ad)))
	be = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bd + be*r + r
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + r
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
l:
	ai = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(ae)))
	if ai == bf {
		aj = ah
		goto m
	}
	bg = Fn29994(m, ac, ai, l1+r, f, q)
	a = m.M
	if bg != 0 {
		goto n
	}
	bh = *I(p.Add(a, u(N)))
	aj = bh
m:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+376)) = b(z)
	*I(p.Add(a, v(u(c))+372)) = E
	*I(p.Add(a, v(u(c))+368)) = C
	bk = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = bk
	Fn30113(m, c+364, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = al
	*I(p.Add(a, v(u(c))+384)) = al + 24
	Fn30113(m, c+364, 1)
	a = m.M
o:
	bl = *I(p.Add(a, v(u(c))+384))
	bm = *I(p.Add(a, v(u(c))+380))
	if bl == bm {
		o = z
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+388))
	bo = Fn29994(m, 0-ac, bn, e, f, q)
	a = m.M
	if bo != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+328)) = b(n)
	bp = 1
	*B(p.Add(a, v(u(c))+324)) = b(bp)
	*I(p.Add(a, v(u(c))+320)) = E
	*I(p.Add(a, v(u(c))+316)) = C
	bq = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = bq
	br = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = br
	bs = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = bs
	bt = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bt
	*I(p.Add(a, v(u(c))+296)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = ce
	bu = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+292)) = bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = bv
	*I(p.Add(a, v(u(c))+284)) = n
	*I(p.Add(a, v(u(c))+280)) = n
	*I(p.Add(a, v(u(c))+276)) = n
	an = c + 400
	l = c + 284
	Q = c + 280
	ao = c + 276
	ap = c + 292
	aq = c + 288
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bx = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bw + (n-bx)*R
	by = *I(p.Add(a, u(an)))
	bz = *I(p.Add(a, v(u(l2))+60))
	ar = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = by + (n-bz)*R + ar
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + ar
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
p:
	at = *I(p.Add(a, u(l)))
	bA = *I(p.Add(a, u(ao)))
	if at == bA {
		goto d
	}
	bB = Fn29994(m, ab, at+-24, l2+R, e, q)
	a = m.M
	if bB == 0 {
		goto d
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	av = 1
	*I(p.Add(a, u(ap))) = bC + av
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bD + av
	goto p
a:
	m.G0 = c + 416
	return o
f:
	aT = S
	goto g
j:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	F = a8 + aa*24
	goto k
n:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bi + ak
	*I(p.Add(a, u(N))) = P
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bj + ak
	ah = P
	goto l
q:
	o = 0
	goto a
r:
	aw = 1
	*B(p.Add(a, v(u(c))+272)) = b(aw)
	*I(p.Add(a, v(u(c))+268)) = G
	*I(p.Add(a, v(u(c))+264)) = K
	bF = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bF
	Fn30283(m, c+260, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = ax
	*I(p.Add(a, v(u(c))+280)) = ax + -24
	Fn30283(m, c+260, 1)
	a = m.M
s:
	bG = *I(p.Add(a, v(u(c))+280))
	bH = *I(p.Add(a, v(u(c))+276))
	if bG == bH {
		goto e
	}
	bI = *I(p.Add(a, v(u(c))+284))
	bJ = Fn29994(m, 0-ab, bI+-24, f, e, q)
	a = m.M
	if bJ != 0 {
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+224)) = b(s)
	*B(p.Add(a, v(u(c))+220)) = b(s)
	*I(p.Add(a, v(u(c))+216)) = G
	*I(p.Add(a, v(u(c))+212)) = K
	bK = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bK
	bL = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bL
	bM = *I(p.Add(a, v(u(c))+280))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bM + ay
	bN = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bN + ay
	*I(p.Add(a, v(u(c))+192)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = cg
	t = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 2))) = h(s)
	*I(p.Add(a, v(u(t))+24)) = -1
	*B(p.Add(a, v(u(t))+20)) = b(s)
	*I(p.Add(a, v(u(t))+16)) = s
	bO = Fn29995(m, c+64)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+84)) = az
	*I(p.Add(a, v(u(c))+68)) = aZ
	*I(p.Add(a, v(u(c))+148)) = az
	*I(p.Add(a, v(u(c))+132)) = aX
	bP = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bP
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = ch
	bQ = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bQ
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = ci
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aA = c + 8
	w = Fn40846(m, c+296, c+192, t, y, q, W)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto t
	}
	bT = m.G0
	aB = 16
	A = bT - aB
	m.G0 = A
	Fn35752(m, A+8, w)
	a = m.M
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = cj
	bU = Fn35753(m, aA, bR)
	a = m.M
	m.G0 = A + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aD = bV + bW
	aE = base.I32_div_u_s(aD, i(25))
	aF = aC + aE<<2
	bX = *I(p.Add(a, v(u(w))+8))
	if bX != aC {
		goto u
	}
	aG = 0
v:
	*I(p.Add(a, v(u(c))+4)) = aG
	*I(p.Add(a, u(c))) = aF
	ck = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = ck
	cl = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = cl
	aH = Fn35751(m, c+16)
	a = m.M
	if aH == 0 {
		goto w
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(bZ)
w:
	if aH != 0 {
		goto q
	}
	b0 = *I(p.Add(a, v(u(c))+284))
	aI = -24
	*I(p.Add(a, v(u(c))+284)) = b0 + aI
	b1 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = b1 + aI
	b2 = *I(p.Add(a, v(u(c))+292))
	aJ = 1
	*I(p.Add(a, v(u(c))+292)) = b2 + aJ
	Fn30283(m, c+260, aJ)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b3 + 1
	goto s
d:
	bE = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bE
	goto r
e:
	b4 = *I(p.Add(a, v(u(c))+388))
	aK = 24
	*I(p.Add(a, v(u(c))+388)) = b4 + aK
	b5 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = b5 + aK
	b6 = *I(p.Add(a, v(u(c))+396))
	aL = 1
	*I(p.Add(a, v(u(c))+396)) = b6 + aL
	Fn30113(m, c+364, aL)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = b7 + 1
	goto o
t:
	return 0
u:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = bY + (aD-aE*25)*160
	goto v
}
func Fn42457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, f, aE, a3, c, a4, a5, a6, a7, a8, x, a9, ba, bb, bc, n i
	var bd, aF, be, bf, bg, bh, bi, bj, bk, bl, o, bm, E, ap, bn, bo i
	var bp, bq, br, bs, bt, bu, q, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, V, bF, bG, bH, bI, bJ, bK, W, bL, bM, bN, bO, bP, bQ, bR i
	var bS, bT, F, aq, bU, bV, bW, G, ar, bX, as, bY, H, at, bZ, b0 i
	var K, au, b1, b2, L, av, b3, b4, N, aw, b5, b6, O, ax, b7, b8 i
	var P, ay, b9, ca, Q, az, cb, cc, R, aA, cd i
	var aG, ce, cf, cg, ch, ci, cj j
	var ck, cl, g, e, cm, X, Y, cn, co, cp, cq, h, T, aH, cr, Z d
	var aa, cs, ct, cu, cv, k, aB, aI, cw, aJ, aK, aL, cx, cy, aM, cz d
	var ab, ac, cA, cB, cC, cD, l, cE, ad, ae, cF, cG, cH, cI, r, aC d
	var aN, cJ, aO, aP, aQ, cK, cL, cM, aR, af, cN, aD, s, cO, cP, ag d
	var ah, cQ, cR, cS, cT, t, cU, aS, aT, aU, aV, cV, cW, cX, aW, ai d
	var y, cY, cZ, c0, c1, aj, z, c2, c3, c4, c5, ak, A, c6, c7, c8 d
	var c9, U, da, al, am, db, dc, dd, de, w, df, dg, aX, aY, an, dh d
	var aZ, a0, di, C, dj, dk, dl, dm, ao, dn, a1 d
	_, _, _ = bO, bP, bR
	a2 = m.G0
	f = a2 - 32
	m.G0 = f
	aE = Fn9012(m, 344)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto q
	}
	c = Fn41958(m, aE, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10933928
	a5 = base.AtomicLoad32_8u(m, i(0), i(18374656))
	if a5&1 != 0 {
		goto n
	}
	a6 = Fn8947(m, 18374656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374648, 8))) = 4605249457297304856
	Fn8949(m, 18374656)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
n:
	x = c + 296
	a9 = base.AtomicLoad32_8u(m, i(0), i(18374672))
	if a9&1 != 0 {
		goto o
	}
	ba = Fn8947(m, 18374672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374664, 8))) = 4609753056924675352
	Fn8949(m, 18374672)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
o:
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = aG
	n = Fn9646(m, f+16, 1071258)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aF = Fn41899(m, l1, n, x)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto r
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bj {
		goto s
	}
	bk = *I(p.Add(a, u(n)))
	bl = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
s:
	o = Fn9646(m, f+16, 1062904)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	E = c + 304
	ap = Fn41899(m, l1, o, E)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto t
	}
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bs {
		goto u
	}
	bt = *I(p.Add(a, u(o)))
	bu = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
u:
	if aF&ap != 0 {
		goto p
	}
	q = Fn9646(m, f+16, 140893)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn41898(m, l1, q)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto v
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bC {
		goto w
	}
	bD = *I(p.Add(a, u(q)))
	bE = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
w:
	if bw != 0 {
		goto p
	}
	if aF != 0 {
		goto x
	}
	*J(p.Add(a, u(x))) = 4629841154425225216
x:
	if ap != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4631530004285489152
i:
	g = *D(p.Add(a, u(x)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if base.F64_lt(base.F64_abs(base.F64_add(g, e)), d(1e-10)) == 0 {
		goto y
	}
	W = Fn41819(m, f+16, -21)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 377957122230
	*I(p.Add(a, v(u(f))+4)) = 567197
	*I(p.Add(a, u(f))) = 247105
	Fn41820(m, W, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bT = m.G0
	F = bT - 16
	m.G0 = F
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto A
	}
	if u(aq) < 1045430272 {
		h = g
		goto c
	}
	cm = Fn11985(m, g, d(0), 0)
	a = m.M
	h = cm
c:
	m.G0 = F + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = h
	T = *D(p.Add(a, v(u(c))+32))
	bV = base.F64_ne(T, d(0))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 1))) = b(bV)
	aH = base.F64_abs(base.F64_sub(g, e))
	bW = m.G0
	G = bW - 16
	m.G0 = G
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto B
	}
	if u(ar) < 1044816030 {
		k = d(1)
		goto d
	}
	cr = Fn11982(m, g, d(0))
	a = m.M
	k = cr
d:
	m.G0 = G + 16
	if base.F64_eq(T, d(0)) != 0 {
		goto C
	}
	*D(p.Add(a, v(u(c))+24)) = base.F64_sqrt(T)
	aB = d(1)
	aI = base.F64_div(k, base.F64_sqrt(base.F64_sub(aB, base.F64_mul(base.F64_mul(T, h), h))))
	as = c + 24
	cw = *D(p.Add(a, u(x)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	aK = base.F64_mul(h, aJ)
	aL = d(0.5)
	cx = Fn9793(m, base.F64_div(base.F64_sub(aB, aK), base.F64_add(aK, aB)), base.F64_mul(aJ, aL))
	a = m.M
	cy = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), cw), aL))
	a = m.M
	aM = base.F64_div(cy, cx)
	if base.F64_ge(aH, d(1e-10)) == 0 {
		af = h
		goto D
	}
	bY = m.G0
	H = bY - 16
	m.G0 = H
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto E
	}
	if u(at) < 1045430272 {
		l = e
		goto e
	}
	cz = Fn11985(m, e, d(0), 0)
	a = m.M
	l = cz
e:
	m.G0 = H + 16
	b0 = m.G0
	K = b0 - 16
	m.G0 = K
	au = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(au) {
		goto F
	}
	if u(au) < 1044816030 {
		r = d(1)
		goto f
	}
	cE = Fn11982(m, e, d(0))
	a = m.M
	r = cE
f:
	m.G0 = K + 16
	aC = d(1)
	aN = Fn9283(m, base.F64_div(aI, base.F64_div(r, base.F64_sqrt(base.F64_sub(aC, base.F64_mul(l, base.F64_mul(T, l)))))))
	a = m.M
	*D(p.Add(a, v(u(c))+312)) = aN
	cJ = *D(p.Add(a, u(E)))
	aO = *D(p.Add(a, u(as)))
	aP = base.F64_mul(l, aO)
	aQ = d(0.5)
	cK = Fn9793(m, base.F64_div(base.F64_sub(aC, aP), base.F64_add(aP, aC)), base.F64_mul(aO, aQ))
	a = m.M
	cL = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), cJ), aQ))
	a = m.M
	cM = Fn9283(m, base.F64_div(aM, base.F64_div(cL, cK)))
	a = m.M
	aR = base.F64_div(aN, cM)
	*D(p.Add(a, v(u(c))+312)) = aR
	af = aR
D:
	cN = Fn9793(m, aM, base.F64_neg(af))
	a = m.M
	aD = base.F64_div(base.F64_mul(aI, cN), af)
	*D(p.Add(a, v(u(c))+328)) = aD
	*D(p.Add(a, v(u(c))+320)) = aD
	s = *D(p.Add(a, v(u(c))+80))
	cO = *D(p.Add(a, base.MemoryEA(m, 0, 18374664, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(s), cO)), d(1e-10)) != 0 {
		aW = d(0)
		goto G
	}
	b2 = m.G0
	L = b2 - 16
	m.G0 = L
	av = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(av) {
		goto H
	}
	if u(av) < 1045430272 {
		t = s
		goto g
	}
	cP = Fn11985(m, s, d(0), 0)
	a = m.M
	t = cP
g:
	m.G0 = L + 16
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	aS = d(1)
	aT = *D(p.Add(a, u(as)))
	aU = base.F64_mul(t, aT)
	aV = d(0.5)
	cV = Fn9793(m, base.F64_div(base.F64_sub(aS, aU), base.F64_add(aU, aS)), base.F64_mul(aT, aV))
	a = m.M
	cW = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), cU), aV))
	a = m.M
	cX = Fn9793(m, base.F64_div(cW, cV), af)
	a = m.M
	aW = cX
G:
	*D(p.Add(a, v(u(c))+320)) = base.F64_mul(aD, aW)
I:
	*I(p.Add(a, u(c))) = 10933464
	m.G0 = f + 32
	return c
b:
	bS = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, aE, 344)
	a = m.M
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
q:
	return 0
a:
	bQ = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	bR = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto b
r:
	bf = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bg {
		goto J
	}
	bh = *I(p.Add(a, u(n)))
	bi = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
t:
	bo = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bp {
		goto K
	}
	bq = *I(p.Add(a, u(o)))
	br = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
p:
	if ap != 0 {
		goto i
	}
	ck = *D(p.Add(a, u(x)))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ck
	V = Fn9646(m, f+16, 1077510)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn41910(m, l1, V)
	a = m.M
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < bI {
		goto L
	}
	bJ = *I(p.Add(a, u(V)))
	bK = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
L:
	if bG != bH {
		goto i
	}
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8)))
	*D(p.Add(a, v(u(c))+80)) = cl
	goto i
v:
	by = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bz {
		goto M
	}
	bA = *I(p.Add(a, u(q)))
	bB = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
z:
	bN = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 10891920
	bO = Fn8971(m, W+8)
	a = m.M
	bP = Fn8959(m, W)
	a = m.M
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
A:
	if !(u(aq) < 2146435072) {
		h = base.F64_sub(g, g)
		goto c
	}
	bU = Fn11984(m, g, F)
	a = m.M
	X = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	Y = *D(p.Add(a, u(F)))
	switch bU & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	cn = Fn11985(m, Y, X, 1)
	a = m.M
	h = cn
	goto c
P:
	cq = Fn11982(m, Y, X)
	a = m.M
	h = base.F64_neg(cq)
	goto c
O:
	cp = Fn11985(m, Y, X, 1)
	a = m.M
	h = base.F64_neg(cp)
	goto c
N:
	co = Fn11982(m, Y, X)
	a = m.M
	h = co
	goto c
B:
	if !(u(ar) < 2146435072) {
		k = base.F64_sub(g, g)
		goto d
	}
	bX = Fn11984(m, g, G)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	aa = *D(p.Add(a, u(G)))
	switch bX & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	cs = Fn11982(m, aa, Z)
	a = m.M
	k = cs
	goto d
S:
	cv = Fn11985(m, aa, Z, 1)
	a = m.M
	k = cv
	goto d
R:
	cu = Fn11982(m, aa, Z)
	a = m.M
	k = base.F64_neg(cu)
	goto d
Q:
	ct = Fn11985(m, aa, Z, 1)
	a = m.M
	k = base.F64_neg(ct)
	goto d
C:
	ai = *D(p.Add(a, base.MemoryEA(m, 0, 18374648, 8)))
	if base.F64_ge(aH, d(1e-10)) != 0 {
		goto T
	}
	y = base.F64_add(base.F64_mul(g, d(0.5)), ai)
	b4 = m.G0
	N = b4 - 16
	m.G0 = N
	aw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(y))>>32)) & 2147483647
	if 1072243195 < u(aw) {
		goto U
	}
	if u(aw) < 1044381696 {
		aj = y
		goto j
	}
	cY = Fn11988(m, y, d(0), 0)
	a = m.M
	aj = cY
j:
	m.G0 = N + 16
	aY = aj
	an = h
V:
	dh = Fn9793(m, aY, an)
	a = m.M
	aZ = base.F64_div(base.F64_mul(k, dh), an)
	*D(p.Add(a, v(u(c))+328)) = aZ
	a0 = *D(p.Add(a, v(u(c))+80))
	di = *D(p.Add(a, base.MemoryEA(m, 0, 18374664, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(a0), di)), d(1e-10)) != 0 {
		a1 = d(0)
		goto W
	}
	C = base.F64_add(base.F64_mul(a0, d(0.5)), ai)
	cc = m.G0
	R = cc - 16
	m.G0 = R
	aA = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aA) {
		goto X
	}
	if u(aA) < 1044381696 {
		ao = C
		goto k
	}
	dj = Fn11988(m, C, d(0), 0)
	a = m.M
	ao = dj
k:
	m.G0 = R + 16
	dn = Fn9793(m, ao, base.F64_neg(an))
	a = m.M
	a1 = base.F64_mul(aZ, dn)
W:
	*D(p.Add(a, v(u(c))+320)) = a1
	goto I
E:
	if !(u(at) < 2146435072) {
		l = base.F64_sub(e, e)
		goto e
	}
	bZ = Fn11984(m, e, H)
	a = m.M
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ac = *D(p.Add(a, u(H)))
	switch bZ & 3 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	}
	cA = Fn11985(m, ac, ab, 1)
	a = m.M
	l = cA
	goto e
aa:
	cD = Fn11982(m, ac, ab)
	a = m.M
	l = base.F64_neg(cD)
	goto e
Z:
	cC = Fn11985(m, ac, ab, 1)
	a = m.M
	l = base.F64_neg(cC)
	goto e
Y:
	cB = Fn11982(m, ac, ab)
	a = m.M
	l = cB
	goto e
F:
	if !(u(au) < 2146435072) {
		r = base.F64_sub(e, e)
		goto f
	}
	b1 = Fn11984(m, e, K)
	a = m.M
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	ae = *D(p.Add(a, u(K)))
	switch b1 & 3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	}
	cF = Fn11982(m, ae, ad)
	a = m.M
	r = cF
	goto f
ad:
	cI = Fn11985(m, ae, ad, 1)
	a = m.M
	r = cI
	goto f
ac:
	cH = Fn11982(m, ae, ad)
	a = m.M
	r = base.F64_neg(cH)
	goto f
ab:
	cG = Fn11985(m, ae, ad, 1)
	a = m.M
	r = base.F64_neg(cG)
	goto f
H:
	if !(u(av) < 2146435072) {
		t = base.F64_sub(s, s)
		goto g
	}
	b3 = Fn11984(m, s, L)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ah = *D(p.Add(a, u(L)))
	switch b3 & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	cQ = Fn11985(m, ah, ag, 1)
	a = m.M
	t = cQ
	goto g
ag:
	cT = Fn11982(m, ah, ag)
	a = m.M
	t = base.F64_neg(cT)
	goto g
af:
	cS = Fn11985(m, ah, ag, 1)
	a = m.M
	t = base.F64_neg(cS)
	goto g
ae:
	cR = Fn11982(m, ah, ag)
	a = m.M
	t = cR
	goto g
T:
	z = base.F64_add(base.F64_mul(e, d(0.5)), ai)
	b6 = m.G0
	O = b6 - 16
	m.G0 = O
	ax = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(z))>>32)) & 2147483647
	if 1072243195 < u(ax) {
		goto ah
	}
	if u(ax) < 1044381696 {
		ak = z
		goto l
	}
	c2 = Fn11988(m, z, d(0), 0)
	a = m.M
	ak = c2
l:
	m.G0 = O + 16
	A = base.F64_add(base.F64_mul(g, d(0.5)), ai)
	b8 = m.G0
	P = b8 - 16
	m.G0 = P
	ay = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(ay) {
		goto ai
	}
	if u(ay) < 1044381696 {
		U = A
		goto m
	}
	c6 = Fn11988(m, A, d(0), 0)
	a = m.M
	U = c6
m:
	m.G0 = P + 16
	ca = m.G0
	Q = ca - 16
	m.G0 = Q
	az = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(az) {
		goto aj
	}
	if u(az) < 1044816030 {
		w = d(1)
		goto h
	}
	da = Fn11982(m, e, d(0))
	a = m.M
	w = da
h:
	m.G0 = Q + 16
	df = Fn9283(m, base.F64_div(ak, U))
	a = m.M
	dg = Fn9283(m, base.F64_div(k, w))
	a = m.M
	aX = base.F64_div(dg, df)
	*D(p.Add(a, v(u(c))+312)) = aX
	aY = U
	an = aX
	goto V
U:
	if !(u(aw) < 2146435072) {
		aj = base.F64_sub(y, y)
		goto j
	}
	b5 = Fn11984(m, y, N)
	a = m.M
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	c1 = Fn11988(m, cZ, c0, b5&1)
	a = m.M
	aj = c1
	goto j
ah:
	if !(u(ax) < 2146435072) {
		ak = base.F64_sub(z, z)
		goto l
	}
	b7 = Fn11984(m, z, O)
	a = m.M
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	c5 = Fn11988(m, c3, c4, b7&1)
	a = m.M
	ak = c5
	goto l
ai:
	if !(u(ay) < 2146435072) {
		U = base.F64_sub(A, A)
		goto m
	}
	b9 = Fn11984(m, A, P)
	a = m.M
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	c9 = Fn11988(m, c7, c8, b9&1)
	a = m.M
	U = c9
	goto m
aj:
	if !(u(az) < 2146435072) {
		w = base.F64_sub(e, e)
		goto h
	}
	cb = Fn11984(m, e, Q)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	am = *D(p.Add(a, u(Q)))
	switch cb & 3 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	}
	db = Fn11982(m, am, al)
	a = m.M
	w = db
	goto h
am:
	de = Fn11985(m, am, al, 1)
	a = m.M
	w = de
	goto h
al:
	dd = Fn11982(m, am, al)
	a = m.M
	w = base.F64_neg(dd)
	goto h
ak:
	dc = Fn11985(m, am, al, 1)
	a = m.M
	w = base.F64_neg(dc)
	goto h
X:
	if !(u(aA) < 2146435072) {
		ao = base.F64_sub(C, C)
		goto k
	}
	cd = Fn11984(m, C, R)
	a = m.M
	dk = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	dm = Fn11988(m, dk, dl, cd&1)
	a = m.M
	ao = dm
	goto k
}
func Fn43141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, R, e, f, q, S, x, r, s, aC, T, aD, U, aE i
	var aF, aG, aH, aI, V, aJ, aK, A, C, W, aL, E, F, G, X, Y i
	var aM, aN, K, Z, g, L, aa, ab, ac, aO, aP, t, aQ, aR, N, ad i
	var ae, aS, aT, aU, af, O, aV, ag, aW, y, aX, ah, aY, aZ, a0, a1 i
	var l, a2, a3, a4, a5, a6, a7, a8, ai, k, P, aj, ak, al, a9, ba i
	var Q, bb, bc, am, an, ao, bd, be, ap, bf, aq, bg, bh, ar, bi, as i
	var bj, bk, bl, bm, w, bn, bo, bp, at, bq, br, au, bs, bt, bu, bv i
	var bw, bx, by, bz, z, bA, av, bB, bC, aw, bD, bE, bF, bG, bH, bI i
	var ax, bJ, bK, ay, bL, bM, az, bN, bO, aA, bP, n i
	var bQ, bR, bS, bT, bU, bV, bW, bX d
	var bY, bZ j
	_, _ = br, bw
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bQ, bR) != 0 {
		q = o
		goto b
	}
	bS = *D(p.Add(a, u(e)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bS, bT) != 0 {
		q = o
		goto b
	}
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bV = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bU, bV) != 0 {
		q = o
		goto b
	}
	bW = *D(p.Add(a, v(u(e))+8))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bW, bX) != 0 {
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != S {
		goto f
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = S
		goto a
	}
f:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto g
	}
	V = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+V) < u(aK) {
		n = V
		goto a
	}
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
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
	aM = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aN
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
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aP = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aO + aP*t
	aQ = *I(p.Add(a, u(Z)))
	aR = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aQ + aR*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, u(aa)))
	if ae == aS {
		af = ad
		goto k
	}
	aT = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aT != 0 {
		goto l
	}
	aU = *I(p.Add(a, u(L)))
	af = aU
k:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	aX = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aX
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	aY = *I(p.Add(a, v(u(c))+288))
	aZ = *I(p.Add(a, v(u(c))+284))
	if aY == aZ {
		n = y
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+292))
	a1 = Fn29510(m, 0-Y, a0, e, f, s)
	a = m.M
	if a1 != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	a2 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a2)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a3 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a3
	a4 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a4
	a5 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a5
	a6 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a6
	*I(p.Add(a, v(u(c))+232)) = l1
	a7 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a8
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ba = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a9 + (l-ba)*Q
	bb = *I(p.Add(a, u(ai)))
	bc = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bb + (l-bc)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bd = *I(p.Add(a, u(aj)))
	if ao == bd {
		goto d
	}
	be = Fn29510(m, X, ao+-24, l2+Q, e, s)
	a = m.M
	if be == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bf + aq
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bg + aq
	goto n
a:
	m.G0 = c + 320
	return n
h:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aL + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aV + ag
	*I(p.Add(a, u(L))) = O
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aW + ag
	ad = O
	goto j
o:
	n = 0
	goto a
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bi = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bi
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bj = *I(p.Add(a, v(u(c))+216))
	bk = *I(p.Add(a, v(u(c))+212))
	if bj == bk {
		goto e
	}
	bl = *I(p.Add(a, v(u(c))+220))
	bm = Fn29510(m, 0-X, bl+-24, f, e, s)
	a = m.M
	if bm != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	bn = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bn
	bo = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bo
	bp = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bp + at
	bq = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bq + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	br = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aD
	bs = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bs
	bY = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bY
	bt = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bt
	bZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bZ
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bv = *I(p.Add(a, u(r)))
	bw = Fn38801(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto r
	}
	by = *I(p.Add(a, u(r)))
	bz = *I(p.Add(a, v(u(r))+4))
	z = by + (bu - bv)
s:
	if z == bz {
		goto t
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	switch bA + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	z = z + 160
	goto s
d:
	bh = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bh
	goto p
e:
	bM = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bM + az
	bN = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bN + az
	bO = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bO + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bP + 1
	goto m
r:
	return 0
t:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 9, 1))))
	if bH != 0 {
		goto o
	}
	bI = *I(p.Add(a, v(u(c))+220))
	ax = -24
	*I(p.Add(a, v(u(c))+220)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bJ + ax
	bK = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bK + ay
	Fn30981(m, c+196, ay)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bL + 1
	goto q
v:
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bF)
	goto c
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bC = *I(p.Add(a, v(u(av))+28))
	if bB != bC {
		goto c
	}
	aw = *I(p.Add(a, u(x)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 246 < u((bD+-58)&255) {
		goto c
	}
	bE = 49
	*B(p.Add(a, u(aw))) = b(bE)
	goto c
}
func Fn43193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, R, e, f, q, S, x, r, s, aC, T, aD, aE, aF i
	var aG, aH, aI, aJ, U, aK, aL, aM, aN, V, A, C, W, aO, E, F i
	var G, X, Y, aP, aQ, K, Z, g, L, aa, ab, ac, aR, aS, t, aT i
	var aU, N, ad, ae, aV, aW, aX, af, O, aY, ag, aZ, y, a0, ah, a1 i
	var a2, a3, a4, l, a5, a6, a7, a8, a9, ba, bb, ai, k, P, aj, ak i
	var al, bc, bd, Q, be, bf, am, an, ao, bg, bh, ap, bi, aq, bj, bk i
	var ar, bl, as, bm, bn, bo, bp, w, bq, br, bs, at, bt, bu, au, bv i
	var bw, bx, by, bz, bA, bB, bC, z, bD, av, bE, bF, aw, bG, bH, bI i
	var bJ, bK, bL, ax, bM, bN, ay, bO, bP, az, bQ, bR, aA, bS, n i
	var bT, bU, bV, bW, bX, bY, bZ, b0 d
	var b1, b2 j
	_, _ = bu, bz
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto b
	}
	bV = *D(p.Add(a, u(e)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto b
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bY = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, v(u(e))+8))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bZ, b0) != 0 {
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != S {
		goto f
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = S
		goto a
	}
f:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto g
	}
	U = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+U) < u(aL) {
		n = U
		goto a
	}
g:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aN = *I(p.Add(a, v(u(l1))+12))
	V = aM + aN*20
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
	aP = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aQ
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
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aS = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aR + aS*t
	aT = *I(p.Add(a, u(Z)))
	aU = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aT + aU*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
j:
	ae = *I(p.Add(a, u(g)))
	aV = *I(p.Add(a, u(aa)))
	if ae == aV {
		af = ad
		goto k
	}
	aW = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aW != 0 {
		goto l
	}
	aX = *I(p.Add(a, u(L)))
	af = aX
k:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	a0 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a0
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	a1 = *I(p.Add(a, v(u(c))+288))
	a2 = *I(p.Add(a, v(u(c))+284))
	if a1 == a2 {
		n = y
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+292))
	a4 = Fn29510(m, 0-Y, a3, e, f, s)
	a = m.M
	if a4 != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	a5 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a5)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a6 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a6
	a7 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a7
	a8 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a8
	a9 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a9
	*I(p.Add(a, v(u(c))+232)) = l1
	ba = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bb
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bd = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bc + (l-bd)*Q
	be = *I(p.Add(a, u(ai)))
	bf = *I(p.Add(a, v(u(l2))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = be + (l-bf)*Q + am
	an = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = an
n:
	ao = *I(p.Add(a, u(k)))
	bg = *I(p.Add(a, u(aj)))
	if ao == bg {
		goto d
	}
	bh = Fn29510(m, X, ao+-24, l2+Q, e, s)
	a = m.M
	if bh == 0 {
		goto d
	}
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + -24
	*I(p.Add(a, u(P))) = ap
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bi + aq
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + aq
	goto n
a:
	m.G0 = c + 320
	return n
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	E = aO + W*24
	goto i
l:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aY + ag
	*I(p.Add(a, u(L))) = O
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aZ + ag
	ad = O
	goto j
o:
	n = 0
	goto a
p:
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = G
	bl = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bl
	Fn30981(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bm = *I(p.Add(a, v(u(c))+216))
	bn = *I(p.Add(a, v(u(c))+212))
	if bm == bn {
		goto e
	}
	bo = *I(p.Add(a, v(u(c))+220))
	bp = Fn29510(m, 0-X, bo+-24, f, e, s)
	a = m.M
	if bp != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = G
	bq = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bq
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = br
	bs = *I(p.Add(a, v(u(c))+216))
	at = -24
	*I(p.Add(a, v(u(c))+172)) = bs + at
	bt = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bt + at
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bu = Fn29511(m, c+32)
	a = m.M
	au = -1
	*I(p.Add(a, v(u(c))+52)) = au
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = au
	*I(p.Add(a, v(u(c))+100)) = aD
	bv = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bv
	b1 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b1
	bw = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bw
	b2 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b2
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	by = *I(p.Add(a, u(r)))
	bz = Fn38801(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto r
	}
	bB = *I(p.Add(a, u(r)))
	bC = *I(p.Add(a, v(u(r))+4))
	z = bB + (bx - by)
s:
	if z == bC {
		goto t
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(z+32)), 0, 4)))
	switch bD + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	z = z + 160
	goto s
d:
	bk = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bk
	goto p
e:
	bP = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bQ + az
	bR = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bR + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bS + 1
	goto m
r:
	return 0
t:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 9, 1))))
	if bK != 0 {
		goto o
	}
	bL = *I(p.Add(a, v(u(c))+220))
	ax = -24
	*I(p.Add(a, v(u(c))+220)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bM + ax
	bN = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bN + ay
	Fn30981(m, c+196, ay)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bO + 1
	goto q
v:
	bI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(bI)
	goto c
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 32, 4)))
	bF = *I(p.Add(a, v(u(av))+28))
	if bE != bF {
		goto c
	}
	aw = *I(p.Add(a, u(x)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 246 < u((bG+-58)&255) {
		goto c
	}
	bH = 49
	*B(p.Add(a, u(aw))) = b(bH)
	goto c
}
func Fn44900(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, d, aX, z, ai, aY, c, aj, ak, aZ, a0, al, a1, s, A, am i
	var C, D, E, t, an, ao, a2, ap, F, aq, G, K, L, w, ar, as i
	var a3, at, a4, N, a5, au, a6, a7, a8, a9, ba, bb, o, bc, bd, av i
	var be, bf, bg, aw, bh, ax, bi, bj, bk, bl, ay, az, bm, O, bn, bo i
	var bp, bq, P, br, bs, bt, Q, bu, x, bv, bw, aA, bx, R, by, bz i
	var bA, q, bB, S, bC, bD, bE, bF, bG, aB, aC, aD, aE, bH, bI, e i
	var bJ, bK, T, aF, bL, W, aG, g, aH, X, bM, bN, bO, aI, l, bP i
	var Y, Z, bQ, bR, aa, aJ, y, aK, ab, aL, ac, bS, ad, ae, bT, af i
	var ag, bU, bV, bW, bX, bY, bZ, b0, aM, f, b1, n, b2, aN, b3, aO i
	var b4, b5, b6, b7, b8, r, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var ci, cj, aP, ah, ck, cl, aQ, cm, aR, aS, aT, aU, cn, co, cp, aV j
	_, _, _, _, _, _, _, _, _, _ = bj, bq, bs, bt, bw, bU, bX, bZ, b5, b8
	aW = m.G0
	d = aW - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = l0
	aX = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aX+544)), 0, 4)))
	if z != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4500, 4))) = 29
	*I(p.Add(a, v(u(l0))+3380)) = d + 28
m:
	c = *I(p.Add(a, v(u(l0))+v(k[10])))
	aj = 228328
	ak = 61366
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if a0 != 1 {
		goto n
	}
	al = 0
	*I(p.Add(a, v(u(c))+72)) = al
	*B(p.Add(a, v(u(c))+76)) = b(al)
	a1 = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, a1)
	a = m.M
n:
	s = 0
	*B(p.Add(a, v(u(c))+76)) = b(s)
	*I(p.Add(a, v(u(c))+72)) = s
	*I(p.Add(a, v(u(c))+64)) = s
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = aZ
	A = Fn9478(m, aj)
	a = m.M
	if A == s {
		goto o
	}
	am = 95
	if u(A) < u(am) {
		goto p
	}
	C = am
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = C
	D = aj
	E = C
	t = c + 100
r:
	if E == 0 {
		goto s
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(an)
	ao = 1
	if an != 0 {
		D = D + ao
		E = E + -1
		t = t + ao
		goto r
	}
e:
	F = Fn9478(m, ak)
	a = m.M
	if F == 0 {
		goto t
	}
	aq = 255
	if u(F) < u(aq) {
		goto u
	}
	G = aq
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = G
	K = G
	L = ak
	w = c + 564
w:
	if K == 0 {
		goto x
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ar)
	as = 1
	if ar != 0 {
		K = K + -1
		L = L + as
		w = w + as
		goto w
	}
f:
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(a4)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if N == 0 {
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4260, 4)))
	if a5 != c {
		goto g
	}
	au = 1
	base.AtomicStore32_8(m, N, i(9081), au)
	a6 = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, a6, i(9082), au)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4))) = 128
	a7 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+384)), 0, 4))) = l0
	a8 = 1
	*B(p.Add(a, v(u(l0))+v(k[11]))) = b(a8)
	a9 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+380)), 0, 4))) = l0 + 12
	ba = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[12]))) = ba
	bb = m.G0
	o = bb - 16
	m.G0 = o
y:
	bc = Fn9091(m, o, 0)
	a = m.M
	if bc != 0 {
		goto y
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	cj = *J(p.Add(a, u(o)))
	aP = 0
	*J(p.Add(a, v(u(l0))+v(k[13]))) = aP
	ah = ci + cj*1000000
	*J(p.Add(a, v(u(l0))+v(k[14]))) = ah
	ck = *J(p.Add(a, v(u(l0))+v(k[15])))
	cl = *J(p.Add(a, v(u(l0))+v(k[16])))
	if ck|cl == aP {
		goto z
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[15]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = aQ
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 8))) = cm
	aU = aQ
A:
	bd = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bd+544)), 0, 4)))
	if av == 0 {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 2192, 8))) = aU
B:
	m.G0 = o + 16
	be = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18380684, 1))) = b(be)
	bf = *I(p.Add(a, v(u(d))+28))
	bg = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 5172, 2))) = h(bg)
	aw = 17710972
	bh = i(*B(p.Add(a, base.MemoryEA(m, 17710972, 0, 1))))
	if bh&15 != 0 {
		goto C
	}
	ax = 0
	bi = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if bi == ax {
		goto D
	}
C:
	bj = Fn9547(m, aw, 0)
	a = m.M
D:
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380685, 1))))
	if bk != 0 {
		goto b
	}
	bl = m.G1
	ay = bl + 384
E:
	az = *I(p.Add(a, v(u(d))+28))
	if az != 0 {
		O = az
		goto F
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	O = bm
F:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	m.T0[bo].(func(*base.Module, i, i, i, i, i, i, i, i))(m, O, 17711000, 17710972, 14770784, 0, 414694, 504396, 801)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	P = i(*B(p.Add(a, k[19])))
	br = i(*B(p.Add(a, k[20])))
	if br != 0 {
		x = P
		goto c
	}
	if P&1 != 0 {
		x = P
		goto c
	}
G:
	bs = Fn9520(m, 17711000, 17710972, 0)
	a = m.M
	bt = 0
	Q = i(*B(p.Add(a, k[19])))
	bu = i(*B(p.Add(a, k[20])))
	if bu != 0 {
		x = Q
		goto c
	}
	if Q&1 == 0 {
		goto G
	}
	x = Q
c:
	bv = 0
	*B(p.Add(a, k[20])) = b(bv)
	if x&1 != 0 {
		goto b
	}
	bw = Fn9550(m, 17710972)
	a = m.M
	aA = *I(p.Add(a, v(u(d))+28))
	if aA != 0 {
		R = aA
		goto H
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	R = bx
H:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 4)))
	m.T0[bz].(func(*base.Module, i, i, i, i, i))(m, R, 0, 414694, 504396, 808)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(d))+28))
	bB = 0
	cn = *J(p.Add(a, k[21]))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4316, 8))) = cn
	S = *I(p.Add(a, v(u(q))+v(k[22])))
	if S == bB {
		aB = q
		goto I
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 108, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, S)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(3300), 4))), u(bE))
	bG = *I(p.Add(a, v(u(d))+28))
	aB = bG
I:
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 6096, 4))) = aC
	aD = *I(p.Add(a, k[23]))
	*B(p.Add(a, v(u(d))+12)) = b(aC)
J:
	aE = Fn44893(m, aD, aB, d+12)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aE != 0 {
		goto K
	}
	bI = i(*B(p.Add(a, v(u(d))+12)))
	if bI&1 == 0 {
		goto J
	}
K:
	co = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aD, i(8), 8))), v(co))
	if aE == 0 {
		goto h
	}
	e = Fn9626(m, d+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = 0
	aF = Fn64572(m, bK, 65536, T, T)
	a = m.M
	if aF == T {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 2
L:
	bL = *I(p.Add(a, u(e)))
	W = 0
	aG = Fn64572(m, bL, 2, W, W)
	a = m.M
	if aG == W {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 10384
M:
	g = 36
N:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[24]))), 0, 1))))
	if aH == 47 {
		goto i
	}
	if aH == 92 {
		goto i
	}
	g = g + -1
	goto N
l:
	ai = 29
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4500, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 2184, 4))) = ai
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, v(u(z))+520)) = aY
	*I(p.Add(a, v(u(l0))+3380)) = d + 28
	goto m
o:
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = ap
	*B(p.Add(a, v(u(c))+100)) = b(ap)
	goto e
p:
	C = A
	goto q
s:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(a2)
	goto e
t:
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = at
	*B(p.Add(a, v(u(c))+564)) = b(at)
	goto f
u:
	G = F
	goto v
x:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(a3)
	goto f
z:
	aR = 1000000
	aS = base.I64_div_u_s(ah, aR)
	aT = base.I64_extend32_s(aS)
	*J(p.Add(a, v(u(l0))+v(k[17]))) = aT
	*J(p.Add(a, v(u(l0))+v(k[18]))) = ah - aS*aR
	aU = aT
	goto A
b:
	b8 = Fn9550(m, 17710972)
	a = m.M
	r = *I(p.Add(a, v(u(d))+28))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5172, 1))))
	if b9 != 1 {
		goto O
	}
	ca = 0
	*B(p.Add(a, v(u(r))+v(k[25]))) = b(ca)
O:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5173, 1))))
	if cb != 1 {
		goto P
	}
	cc = 0
	*B(p.Add(a, v(u(r))+v(k[26]))) = b(cc)
P:
	Fn44901(m, r)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *I(p.Add(a, k[27]))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 92, 4)))
	m.T0[cf].(func(*base.Module))(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto b
a:
	return 0
h:
	aN = 17710972
	b3 = i(*B(p.Add(a, k[28])))
	if b3&15 != 0 {
		goto R
	}
	aO = 0
	b4 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aN, i(4), 4))), base.Ui32(aO), base.Ui32(i(10))))
	if b4 == aO {
		goto S
	}
R:
	b5 = Fn9547(m, aN, 0)
	a = m.M
S:
	b6 = 0
	b7 = i(*B(p.Add(a, k[19])))
	if b7 == b6 {
		goto E
	}
	goto Q
i:
	X = 0
	if g == 27 {
		goto T
	}
	if g != 16 {
		l = X
		goto d
	}
T:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if bM != 112 {
		l = X
		goto d
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if bN != 108 {
		l = X
		goto d
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[31]))), 0, 1))))
	if bO == 95 {
		goto U
	}
	aI = 0
V:
	l = aI
d:
	if l == 0 {
		goto j
	}
	bP = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, bP, 512, Y, Y)
	a = m.M
	if Z == Y {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = l
	bQ = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = bQ
j:
	bR = *I(p.Add(a, u(e)))
	aa = 0
	aJ = Fn64572(m, bR, 128, aa, aa)
	a = m.M
	if aJ == aa {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 813
W:
	y = 36
X:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[24]))), 0, 1))))
	if aK == 47 {
		goto k
	}
	if aK == 92 {
		goto k
	}
	ab = -1
	aL = y + ab
	if aL != ab {
		y = aL
		goto X
	}
	ac = ab
Y:
	bS = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, bS, 64, ad, ad)
	a = m.M
	if ae == ad {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 35 - ac
	*I(p.Add(a, u(ae))) = ac + 504397
Z:
	bT = *I(p.Add(a, u(e)))
	af = 0
	ag = Fn64572(m, bT, 256, af, af)
	a = m.M
	if ag == af {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 19
	*I(p.Add(a, u(ag))) = 414694
aa:
	bU = Fn9627(m, e, 10384, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto ab
	}
	bZ = Fn9629(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(d))+28))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8964, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if b1 != 3 {
		goto ac
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = n
	*I(p.Add(a, v(u(f))+588)) = n
	*B(p.Add(a, v(u(f))+76)) = b(n)
	*H(p.Add(a, v(u(f))+68)) = h(n)
	aV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = aV
	*I(p.Add(a, v(u(f))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = n
ac:
	b2 = 0
	*B(p.Add(a, v(u(aM))+v(k[32]))) = b(b2)
	goto h
U:
	aI = 305676
	goto V
ab:
	bW = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bX = Fn9629(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
k:
	ac = y
	goto Y
}
func Fn45049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, c, bG, bH, bI, bJ, bK, al, bL, bM, bN, am, bO, an, ao i
	var bP, l, ap, aq, bQ, bR, n, bS, bT, D, ar, E, bU, bV, bW, bX i
	var bY, bZ, b0, b1, as, at, au, b2, F, b3, t, d, e, av, G, H i
	var aw, ax, b4, b5, ay, az, aA, K, aB, b6, b7, aC, w, aD, aE, L i
	var aF, aG, b8, aH, o, aI, aJ, N, aK, aL, aM, aN, g, b9, O, ca i
	var cb, aO, P, aP, Q, aQ, cc, cd, aR, R, S, ce, cf, x, y, aS i
	var T, V, W, aT, X, cg, Y, aU, Z, ch, aa, aV, z, aW, ab, ac i
	var ad, aX, aY, aZ, ci, cj, a0, a1, ae, a2, a3, a4, a5, ck, a6, cl i
	var af, ag, cm, a7, a8, a9, cn, A, ba, co, cp, cq, bb, cr, bc, cs i
	var bd, f, h, be, q, bf, bg, ah, bh, bi, bj, bk, bl, ct, cu, bm j
	var cv, cw, cx, cy, ai, bn, bo, bp, bq, br, C, bs, r, bt, bu, aj j
	var bv, bw, bx, by, bz, cz, cA, bA, cB, cC, bB, bC, s, ak, bD, bE j
	var cD j
	bF = m.G0
	b = bF - 64
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4)))
	bH = *I(p.Add(a, v(u(c))+324))
	if bG != bH {
		goto f
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 1))))
	if bI != 0 {
		goto f
	}
	bJ = *I(p.Add(a, v(u(l1))+v(k[33])))
	bK = *I(p.Add(a, v(u(l1))+v(k[34])))
	if bK < 0 {
		goto m
	}
	al = l1 + 4604
n:
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+bN*36)), 0, 4)))
	if am == bL {
		goto o
	}
	bO = Fn43669(m, am)
	a = m.M
	if bO != 0 {
		an = 1
		goto p
	}
o:
	an = 0
p:
	if an == 0 {
		goto a
	}
f:
	ao = *I(p.Add(a, v(u(l1))+1024))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if bP != 1 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 68, 4)))
	if l == 0 {
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if ap == aq {
		E = 1
		goto h
	}
	bQ = *I(p.Add(a, v(u(l))+32))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	n = ap
q:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+bR<<2+i(u(n)>>6)&67108860)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+n&255<<2)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 109, 1))))
	if aq+-1 == n {
		E = D
		goto h
	}
	ar = 1
	if D&ar != 0 {
		n = n + ar
		goto q
	}
	E = D
h:
	if E&1 == 0 {
		goto a
	}
g:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9088, 4)))
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(l1))+1640))
	if bV != 2 {
		goto a
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 337, 1))))
	if bW != 0 {
		goto a
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 366, 1))))
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, v(u(c))+328))
	bZ = *I(p.Add(a, v(u(c))+324))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b1 = *I(p.Add(a, v(u(l0))+16))
	as = (bY-bZ)>>3 + (b0-b1)>>4
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	bd = *J(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, v(u(c))+324))
	b2 = *I(p.Add(a, v(u(c))+328))
	if au == b2 {
		ak = bd
		goto r
	}
	F = l0 + 16
	b3 = *I(p.Add(a, v(u(l0))+16))
	f = bd
	t = au
	d = b3
s:
	e = *I(p.Add(a, v(u(l0))+20))
	if d == e {
		goto b
	}
	av = b + 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	be = 0
	q = 32
	bf = 2654435769
	bg = j(v(h) >> (uint(q) % 64))
	ah = 4294967295
	bh = 2135587861
	bi = h & ah
	bj = bh * bi
	bk = j(v(bj)>>(uint(q)%64)) + bh*bg
	bl = bk&ah + bf*bi
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8))) = be*h + be + bf*bg + j(v(bk)>>(uint(q)%64)) + j(v(bl)>>(uint(q)%64))
	*J(p.Add(a, u(av))) = bl<<(uint(q)%64) | bj&ah
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	cu = *J(p.Add(a, v(u(b))+16))
	bm = ct ^ cu
	G = base.I32_wrap_i64(bm) & 255
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cv = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))))
	aw = base.I32_wrap_i64(j(v(bm) >> (uint(cv) % 64)))
	ax = H + aw<<3
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if G|256 != b4 {
		goto t
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	ay = d + b5<<4
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	if h == cw {
		o = ay
		goto i
	}
t:
	az = aw + 1
	aA = *I(p.Add(a, v(u(l0))+32))
	if az == aA {
		goto u
	}
	K = az
v:
	aB = H + K<<3
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if G|512 != b6 {
		goto w
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = d + b7<<4
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	if h == cx {
		o = aC
		goto i
	}
w:
	w = G | 768
	aD = K
x:
	aE = aD + 1
	if aE == aA {
		goto y
	}
	L = aE
z:
	aF = H + L<<3
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if w != aG {
		goto A
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aH = d + b8<<4
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	if h != cy {
		goto j
	}
	o = aH
i:
	if o == e {
		goto b
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(o))+8)) = bn
	if ai < bn {
		goto B
	}
	bo = f
C:
	if f < ai {
		goto D
	}
	bp = f
E:
	s = bp
	A = d
c:
	ba = t + 8
	co = *I(p.Add(a, v(u(c))+328))
	if ba != co {
		f = s
		t = ba
		d = A
		goto s
	}
	ak = s
r:
	cp = i(*B(p.Add(a, v(u(c))+336)))
	if cp != 0 {
		goto F
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if bD < ak {
		goto G
	}
	bE = ak
H:
	*J(p.Add(a, u(l3))) = bE
F:
	if u(as) <= u(at) {
		goto d
	}
a:
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = cD
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = cq
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if bb == 0 {
		goto d
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	bc = cr << 3
	if bc == 0 {
		goto d
	}
	base.MemoryFill(m, bb, i(0), bc)
d:
	m.G0 = b + 64
	return
I:
	Fn43798(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	al = bJ
	goto n
b:
	if u(at) < u(as) {
		s = f
		A = d
		goto c
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	br = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(aI) <= u(e) {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bq
	*J(p.Add(a, u(e))) = br
	x = d
	y = e + 16
K:
	*I(p.Add(a, v(u(l0))+20)) = y
	aS = y + -16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	bs = 0
	r = 32
	bt = 2654435769
	bu = j(v(C) >> (uint(r) % 64))
	aj = 4294967295
	bv = 2135587861
	bw = C & aj
	bx = bv * bw
	by = j(v(bx)>>(uint(r)%64)) + bv*bu
	bz = by&aj + bt*bw
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bs*C + bs + bt*bu + j(v(by)>>(uint(r)%64)) + j(v(bz)>>(uint(r)%64))
	*J(p.Add(a, u(b))) = bz<<(uint(r)%64) | bx&aj
	cz = *J(p.Add(a, v(u(b))+8))
	cA = *J(p.Add(a, u(b)))
	bA = cz ^ cA
	T = base.I32_wrap_i64(bA)&255 | 256
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cB = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))))
	W = base.I32_wrap_i64(j(v(bA) >> (uint(cB) % 64)))
	aT = V + W<<3
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if u(X) < u(T) {
		ac = T
		ad = aT
		aX = X
		aY = W
		goto k
	}
	cg = *I(p.Add(a, v(u(l0))+32))
	Y = T
	aU = X
	Z = W
L:
	if Y != aU {
		goto l
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(V+Z<<3)), 4, 4)))
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(x+ch<<4)), 0, 8)))
	if C != cC {
		goto l
	}
	*I(p.Add(a, v(u(l0))+20)) = aS
	s = f
	A = x
	goto c
u:
	K = 0
	goto v
j:
	w = w + 256
	aD = L
	goto x
A:
	if u(aG) < u(w) {
		goto b
	}
	goto j
y:
	L = 0
	goto z
B:
	bo = ai
	goto C
D:
	bp = bo
	goto E
J:
	aJ = (e - d) >> 4
	N = aJ + 1
	if 268435456 <= u(N) {
		goto I
	}
	aK = aI - d
	aL = aK >> 3
	if u(N) < u(aL) {
		goto M
	}
	aM = N
N:
	if u(aK) < 2147483632 {
		goto O
	}
	aN = 268435455
P:
	g = Fn43799(m, b+44, aN, aJ, F)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = bq
	*J(p.Add(a, u(O))) = br
	*I(p.Add(a, v(u(b))+52)) = O + 16
	ca = *I(p.Add(a, v(u(b))+48))
	cb = *I(p.Add(a, v(u(l0))+20))
	aO = *I(p.Add(a, v(u(l0))+16))
	P = cb - aO
	aP = ca - P
	if P == 0 {
		goto Q
	}
	base.MemoryCopy(m, aP, aO, P)
Q:
	Q = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = aP
	aQ = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(l0))+20)) = aQ
	cc = *I(p.Add(a, v(u(l0))+24))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(l0))+24)) = cd
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Q
	*I(p.Add(a, v(u(b))+48)) = Q
	*I(p.Add(a, v(u(b))+52)) = Q
	*I(p.Add(a, v(u(b))+56)) = cc
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if aR == R {
		goto R
	}
	*I(p.Add(a, v(u(g))+8)) = R + (aR-R+15)&-16
R:
	S = *I(p.Add(a, u(g)))
	if S == 0 {
		goto S
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn9018(m, S, ce-S)
	a = m.M
S:
	cf = *I(p.Add(a, v(u(l0))+16))
	x = cf
	y = aQ
	goto K
M:
	aM = aL
	goto N
O:
	aN = aM
	goto P
e:
	return
k:
	aZ = (y - x) >> 4
	ci = *I(p.Add(a, v(u(l0))+36))
	if u(aZ) <= u(ci) {
		goto T
	}
	Fn45050(m, F)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto e
	}
U:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	s = f
	A = cn
	goto c
V:
	ac = aa
	ad = aW
	aX = ab
	aY = z
	goto k
l:
	aa = Y + 256
	aV = Z + 1
	if aV == cg {
		goto W
	}
	z = aV
X:
	aW = V + z<<3
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if u(aa) <= u(ab) {
		Y = aa
		aU = ab
		Z = z
		goto L
	}
	goto V
W:
	z = 0
	goto X
T:
	a0 = aZ + -1
	if aX == 0 {
		a7 = ac
		a8 = ad
		a9 = a0
		goto Y
	}
	a1 = ac
	ae = ad
	a2 = aY
	a3 = a0
Z:
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	bC = 32
	*J(p.Add(a, u(ae))) = base.I64_extend_i32_u(a3)<<(uint(bC)%64) | base.I64_extend_i32_u(a1)
	a4 = base.I32_wrap_i64(bB) + 256
	a5 = base.I32_wrap_i64(j(v(bB) >> (uint(bC) % 64)))
	ck = *I(p.Add(a, v(u(l0))+28))
	a6 = a2 + 1
	cl = *I(p.Add(a, v(u(l0))+32))
	if a6 == cl {
		goto aa
	}
	af = a6
ab:
	ag = ck + af<<3
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if cm != 0 {
		a1 = a4
		ae = ag
		a2 = af
		a3 = a5
		goto Z
	}
	a7 = a4
	a8 = ag
	a9 = a5
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = base.I64_extend_i32_u(a9)<<32 | base.I64_extend_i32_u(a7)
	goto U
aa:
	af = 0
	goto ab
G:
	bE = bD
	goto H
}
func Fn45362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, c, Z, e, aa, ab, ac, ad, ae, t, w, af, ag, x, y, ah i
	var ai, k, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, z, A, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, C, D, aT, aU, aV, E, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, F, bx, by, G, K, L, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, N, l, f, O, P, o, Q, bJ, q, R, bK, bL i
	var bM, bN, bO, bP, T, n, g, U, V, r, W, bQ, s, X, bR i
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0 j
	_, _, _, _ = bC, bG, bL, bO
	Y = m.G0
	c = Y - 3296
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3280, 4))) = 0
	*J(p.Add(a, v(u(c))+3272)) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = Fn45978(m, c+3188, l1+8, l1+20, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+4))
	ac = Fn45984(m, e, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	ae = 1
	*B(p.Add(a, u(l0))) = b(ae)
	t = *I(p.Add(a, v(u(c))+3272))
	w = *I(p.Add(a, v(u(c))+3276))
	af = base.I32_div_s(w-t, i(56))
	Fn45358(m, l0+4, t, w, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	bO = Fn45979(m, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+72)) = c + 3272
	T = c + 72
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g == 0 {
		goto h
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if g == U {
		s = g
		X = n
		goto i
	}
	V = U
j:
	r = V + -56
	Fn45325(m, r)
	a = m.M
	if r != g {
		V = r
		goto j
	}
	W = *I(p.Add(a, u(T)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	s = bQ
	X = W
i:
	*I(p.Add(a, v(u(n))+4)) = g
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn9018(m, s, bR-s)
	a = m.M
h:
	m.G0 = c + 3296
	return
k:
	bL = Fn45976(m, c+72)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto l
	}
	goto d
c:
	bI = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c + 3272
	N = c + 72
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if f == 0 {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if f == O {
		q = f
		R = l
		goto n
	}
	P = O
o:
	o = P + -56
	Fn45325(m, o)
	a = m.M
	if o != f {
		P = o
		goto o
	}
	Q = *I(p.Add(a, u(N)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	q = bJ
	R = Q
n:
	*I(p.Add(a, v(u(l))+4)) = f
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn9018(m, q, bK-q)
	a = m.M
m:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
e:
	return
a:
	bF = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = Fn45979(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto c
g:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if y == x {
		k = x
		goto p
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y+ah*1200)), 100, 4)))
	k = ai
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if al < 0 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3184)), 0, 4))) = am
	bS = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+3176)) = bS
r:
	aq = Fn45981(m, e, ak, c+3176, 15060140)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	aw = i(*S(p.Add(a, v(u(c))+3187)))
	if -1 < aw {
		goto t
	}
	ax = *I(p.Add(a, v(u(c))+3176))
	ay = *I(p.Add(a, v(u(c))+3184))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
t:
	if aq == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	az = 1
	*B(p.Add(a, u(l0))) = b(az)
	z = *I(p.Add(a, v(u(c))+3272))
	A = *I(p.Add(a, v(u(c))+3276))
	aA = base.I32_div_s(A-z, i(56))
	Fn45358(m, l0+4, z, A, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
q:
	an = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+3176, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
s:
	as = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3187, 1))))
	if -1 < at {
		goto v
	}
	au = *I(p.Add(a, v(u(c))+3176))
	av = *I(p.Add(a, v(u(c))+3184))
	Fn9018(m, au, av&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
u:
	aC = *I(p.Add(a, v(u(k))+48))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aE < 0 {
		goto w
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3168)), 0, 4))) = aF
	bU = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(c))+3160)) = bU
x:
	aJ = Fn45981(m, e, aD, c+3160, 15060140)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto y
	}
	aP = i(*S(p.Add(a, v(u(c))+3171)))
	if -1 < aP {
		goto z
	}
	aQ = *I(p.Add(a, v(u(c))+3160))
	aR = *I(p.Add(a, v(u(c))+3168))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
z:
	if aJ == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	aS = 1
	*B(p.Add(a, u(l0))) = b(aS)
	C = *I(p.Add(a, v(u(c))+3272))
	D = *I(p.Add(a, v(u(c))+3276))
	aT = base.I32_div_s(D-C, i(56))
	Fn45358(m, l0+4, C, D, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
w:
	aG = *I(p.Add(a, u(l3)))
	aH = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, c+3160, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto x
y:
	aL = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3171, 1))))
	if -1 < aM {
		goto B
	}
	aN = *I(p.Add(a, v(u(c))+3160))
	aO = *I(p.Add(a, v(u(c))+3168))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
A:
	*I(p.Add(a, v(u(c))+3156)) = 1
	aV = 0
	*H(p.Add(a, v(u(c))+80)) = h(aV)
	*J(p.Add(a, v(u(c))+72)) = 4294967296
	E = 1
	aW = Fn45975(m, c+72, k, E, E, 3, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto C
	}
D:
	base.MemoryFill(m, c+16, i(0), i(56))
	aY = *I(p.Add(a, v(u(e))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ*1200)), 100, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3284, 4))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3288, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3292, 4))) = c + 3284
	bW = *J(p.Add(a, v(u(c))+3288))
	*J(p.Add(a, v(u(c))+8)) = bW
	Fn45359(m, c+16, c+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	Fn45360(m, c+3272, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	bh = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < bh {
		goto E
	}
	bi = *I(p.Add(a, v(u(c))+60))
	bj = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
E:
	bk = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bk {
		goto F
	}
	bl = *I(p.Add(a, v(u(c))+44))
	bm = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
F:
	bn = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bn {
		goto G
	}
	bo = *I(p.Add(a, v(u(c))+28))
	bp = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
G:
	bq = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bq {
		goto H
	}
	br = *I(p.Add(a, v(u(c))+16))
	bs = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, br, bs&2147483647)
	a = m.M
H:
	bt = Fn45977(m, c+72)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt == 0 {
		goto D
	}
C:
	bv = Fn45976(m, c+72)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv != 0 {
		G = 1
		goto I
	}
	F = 0
	bx = Fn45980(m, e, F, F)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	G = bx
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*B(p.Add(a, u(l0))) = b(G)
	K = *I(p.Add(a, v(u(c))+3272))
	L = *I(p.Add(a, v(u(c))+3276))
	bz = base.I32_div_s(L-K, i(56))
	Fn45358(m, l0+4, K, L, bz)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto k
	}
b:
	bB = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn45976(m, c+72)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto J
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
f:
	a4 = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 16
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < a5 {
		goto K
	}
	a6 = *I(p.Add(a, v(u(d))+44))
	a7 = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
K:
	a8 = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < a8 {
		goto L
	}
	a9 = *I(p.Add(a, v(u(d))+28))
	ba = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
L:
	bb = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bb {
		goto M
	}
	bc = *I(p.Add(a, v(u(d))+12))
	bd = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
M:
	be = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < be {
		goto N
	}
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, W, aq, ar, as, X, at, au, n, av, aw, ax, ay, az, aA i
	var aB, c, aC, aD, r, Y, aE, s, Z, e, aa, t, aF, aG, aH, ab i
	var h, aI, w, x, aJ, aK, y, ac, o, ad, z, ae, A, aL, C, D i
	var aM, E, F, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, d, a3, a4, G, af, a5, H, ag, g, ah, K, a6 i
	var a7, a8, ai, l, a9, L, N, ba, bb, O, aj, q, ak, P, al, Q i
	var bc, R, T, bd, U, V, be, bf, bg, bh, bi, bj, am, bk, bl, bm i
	var bn, bo, bp, bq, an, ao, br, bs, bt, bu, bv i
	var bw, bx, by, bz j
	_, _, _, _, _, _, _, _ = aN, aQ, a1, be, bh, bm, bp, bt
	ap = m.G0
	b = ap - 32
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = W
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, 275251, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+24)) = 0
n:
	d = Fn9626(m, b+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	af = Fn64572(m, a4, 65536, G, G)
	a = m.M
	if af == G {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 1
o:
	a5 = *I(p.Add(a, u(d)))
	H = 0
	ag = Fn64572(m, a5, 2, H, H)
	a = m.M
	if ag == H {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 13661
p:
	g = 0
q:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[35]))), 0, 1))))
	if ah == 47 {
		goto e
	}
	if ah == 92 {
		goto e
	}
	g = g + -1
	goto q
f:
	ao = *I(p.Add(a, v(u(b))+24))
	if ao == 0 {
		goto r
	}
	br = *I(p.Add(a, v(u(b))+28))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto s
	}
r:
	m.G0 = b + 32
	return an
g:
	an = 1
	goto f
t:
	bp = Fn9629(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto g
a:
	bj = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if am == 0 {
		goto u
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, am)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
b:
	return 0
m:
	X = *I(p.Add(a, v(u(b))+24))
	if X == 0 {
		goto n
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if au < 0 {
		goto w
	}
	n = l1
x:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, n, av, aw, ax, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto y
	}
	c = Fn9626(m, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	Y = Fn64572(m, aD, 65536, r, r)
	a = m.M
	if Y == r {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 1
z:
	aE = *I(p.Add(a, u(c)))
	s = 0
	Z = Fn64572(m, aE, 2, s, s)
	a = m.M
	if Z == s {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 13662
A:
	e = 0
B:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	if aa == 47 {
		goto h
	}
	if aa == 92 {
		goto h
	}
	e = e + -1
	goto B
w:
	n = at
	goto x
C:
	a1 = Fn9629(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto g
y:
	f = Fn9646(m, b+8, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn25868(m, l0+8, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto D
	}
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aY {
		goto E
	}
	aZ = *I(p.Add(a, u(f)))
	a0 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
E:
	an = 0
	goto f
h:
	t = 0
	if e != -14 {
		h = t
		goto c
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[36]))), 0, 1))))
	if aF != 112 {
		h = t
		goto c
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[37]))), 0, 1))))
	if aG != 108 {
		h = t
		goto c
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[38]))), 0, 1))))
	if aH == 95 {
		goto F
	}
	ab = 0
G:
	h = ab
c:
	if h == 0 {
		goto i
	}
	aI = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aI, 512, w, w)
	a = m.M
	if x == w {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = h
	aJ = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aJ
i:
	aK = *I(p.Add(a, u(c)))
	y = 0
	ac = Fn64572(m, aK, 128, y, y)
	a = m.M
	if ac == y {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 53
H:
	o = 36
I:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[39]))), 0, 1))))
	if ad == 47 {
		goto j
	}
	if ad == 92 {
		goto j
	}
	z = -1
	ae = o + z
	if ae != z {
		o = ae
		goto I
	}
	A = z
J:
	aL = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aL, 64, C, C)
	a = m.M
	if D == C {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 35 - A
	*I(p.Add(a, u(D))) = A + 511915
K:
	aM = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aM, 256, E, E)
	a = m.M
	if F == E {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 12
	*I(p.Add(a, u(F))) = 358476
L:
	*I(p.Add(a, u(b))) = n
	aN = Fn9627(m, c, 13662, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto M
	}
	goto C
F:
	ab = 305676
	goto G
M:
	aP = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn9629(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
j:
	A = o
	goto J
D:
	aU = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aV {
		goto N
	}
	aW = *I(p.Add(a, u(f)))
	aX = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
e:
	K = 0
	if g != -14 {
		l = K
		goto d
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[36]))), 0, 1))))
	if a6 != 112 {
		l = K
		goto d
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[37]))), 0, 1))))
	if a7 != 108 {
		l = K
		goto d
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[38]))), 0, 1))))
	if a8 == 95 {
		goto O
	}
	ai = 0
P:
	l = ai
d:
	if l == 0 {
		goto k
	}
	a9 = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, a9, 512, L, L)
	a = m.M
	if N == L {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l
	ba = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = ba
k:
	bb = *I(p.Add(a, u(d)))
	O = 0
	aj = Fn64572(m, bb, 128, O, O)
	a = m.M
	if aj == O {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 62
Q:
	q = 36
R:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[39]))), 0, 1))))
	if ak == 47 {
		goto l
	}
	if ak == 92 {
		goto l
	}
	P = -1
	al = q + P
	if al != P {
		q = al
		goto R
	}
	Q = P
S:
	bc = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, bc, 64, R, R)
	a = m.M
	if T == R {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 35 - Q
	*I(p.Add(a, u(T))) = Q + 511915
T:
	bd = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, bd, 256, U, U)
	a = m.M
	if V == U {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 12
	*I(p.Add(a, u(V))) = 358476
U:
	be = Fn9627(m, d, 13661, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto V
	}
	goto t
O:
	ai = 305676
	goto P
V:
	bg = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = Fn9629(m, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
l:
	Q = q
	goto S
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn48240(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, y, c, B, C, D, e, E, f, F, z, G, H, K, L i
	var N, O, P, Q, R, T, U, g, V, h, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, k, ai, l, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, n, av, o, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, q, aI, r, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, s, aV, t, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, w, a8, a9, ba, bb, bc, bd, be, d, bf, bg, bh, bi, bj i
	var bk, bl, bm i
	var x, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA j
	_ = C
	A = m.G0
	b = A - 32
	m.G0 = b
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = x
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	y = l0 + 44
	base.MemoryFill(m, y, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11039448
	c = l0 + 4
	Fn48241(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12400(m, l0+8, 18389148)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 928472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 406314)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	z = 0
	Fn48023(m, c, z, e, f, z)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, u(f)))
	Fn9058(m, R)
	a = m.M
i:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto j
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
j:
	g = Fn11138(m, b+20, 965090)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 459957)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto k
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ae {
		goto l
	}
	af = *I(p.Add(a, u(h)))
	Fn9058(m, af)
	a = m.M
l:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto m
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
m:
	k = Fn11138(m, b+20, 850952)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 272666)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto n
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, u(l)))
	Fn9058(m, as)
	a = m.M
o:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto p
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
p:
	n = Fn11138(m, b+20, 965022)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 454527)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto q
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aE {
		goto r
	}
	aF = *I(p.Add(a, u(o)))
	Fn9058(m, aF)
	a = m.M
r:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto s
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
s:
	q = Fn11138(m, b+20, 848748)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = Fn11138(m, b+8, 266509)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	Fn48023(m, c, 4, q, r, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto t
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aR {
		goto u
	}
	aS = *I(p.Add(a, u(r)))
	Fn9058(m, aS)
	a = m.M
u:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto v
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
v:
	s = Fn11138(m, b+20, 846995)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = Fn11138(m, b+8, 264096)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	Fn48023(m, c, 5, s, t, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto w
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a4 {
		goto x
	}
	a5 = *I(p.Add(a, u(t)))
	Fn9058(m, a5)
	a = m.M
x:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto y
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
y:
	w = Fn11138(m, b+20, 131885)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn25388(m, y, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto z
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bl {
		goto A
	}
	bm = *I(p.Add(a, u(w)))
	Fn9058(m, bm)
	a = m.M
A:
	m.G0 = b + 32
	return l0
a:
	bd = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11039496
	be = m.G0
	d = be - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bf {
		goto B
	}
	bg = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bg)
	a = m.M
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	bh = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bh)
	a = m.M
	bi = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bi)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bj = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bj {
		goto C
	}
	bk = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bk)
	a = m.M
C:
	m.G0 = d + 16
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	return 0
b:
	N = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto D
	}
	P = *I(p.Add(a, u(e)))
	Fn9058(m, P)
	a = m.M
D:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
h:
	H = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < K {
		goto E
	}
	L = *I(p.Add(a, u(f)))
	Fn9058(m, L)
	a = m.M
E:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto b
c:
	ab = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ac {
		goto F
	}
	ad = *I(p.Add(a, u(g)))
	Fn9058(m, ad)
	a = m.M
F:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
k:
	Y = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Z {
		goto G
	}
	aa = *I(p.Add(a, u(h)))
	Fn9058(m, aa)
	a = m.M
G:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto c
d:
	ao = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ap {
		goto H
	}
	aq = *I(p.Add(a, u(k)))
	Fn9058(m, aq)
	a = m.M
H:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
n:
	al = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < am {
		goto I
	}
	an = *I(p.Add(a, u(l)))
	Fn9058(m, an)
	a = m.M
I:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto d
e:
	aB = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aC {
		goto J
	}
	aD = *I(p.Add(a, u(n)))
	Fn9058(m, aD)
	a = m.M
J:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
q:
	ay = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < az {
		goto K
	}
	aA = *I(p.Add(a, u(o)))
	Fn9058(m, aA)
	a = m.M
K:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto e
f:
	aO = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aP {
		goto L
	}
	aQ = *I(p.Add(a, u(q)))
	Fn9058(m, aQ)
	a = m.M
L:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
t:
	aL = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aM {
		goto M
	}
	aN = *I(p.Add(a, u(r)))
	Fn9058(m, aN)
	a = m.M
M:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto f
g:
	a1 = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a2 {
		goto N
	}
	a3 = *I(p.Add(a, u(s)))
	Fn9058(m, a3)
	a = m.M
N:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
w:
	aY = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < aZ {
		goto O
	}
	a0 = *I(p.Add(a, u(t)))
	Fn9058(m, a0)
	a = m.M
O:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto g
z:
	ba = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bb {
		goto P
	}
	bc = *I(p.Add(a, u(w)))
	Fn9058(m, bc)
	a = m.M
P:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
}
func Fn52112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var q u
	a := m.M
	var bf, y, bg, bh, bi, bj, c, bk, ap, bl, bm, bn, aq, bo, H, bp i
	var bq, br, bs, bt, r, K, l, L, n, N, d, O, bu, bv, P, e i
	var b, bw, bx, by, bz, bA, ar, bB, bC, as, at, Q, au, s, bD, R i
	var z, av, bE, bF, aw, t, ax, S, bG, bH, bI, ay, T, bJ, bK, bL i
	var az, bM, bN, bO, k, aA, bP, bQ, bR, aB, V, aC, aD, W, aE, bS i
	var aF, bT, bU, aG, X, bV, bW, Y, Z, bX, aH, bY, o, aI, aJ, aK i
	var aL, aM, aa, bZ, g, b0, b1, b2, ab, ac, b3, b4, b5, aN, b6, aO i
	var w, b7, b8, b9, ad, ae, ca, cb, aP, cc, aQ, aR, cd, aS, aT, aU i
	var aV, aW, aX, ce, af, f, ag, A, cf, cg, ah, ch, aY, ci, C, cj i
	var ck, cl, cm, aZ, cn, co, a0, a1, cp, a2, cq, cr, cs, ct, cu, a3 i
	var a4, ai, D, cv, cw, cx, cy, a5, a6, aj, cz, a7, cA, cB, cC, ak i
	var cD, x, cE, cF, cG, cH, E, cI, a8, al, cJ, h, cK, cL, cM, am i
	var an, cN, cO, cP, cQ, F i
	var cR, a9, cS, cT, cU, G, ao, cV, ba, cW, cX, bb, bc, cY, cZ, c0 j
	var bd, c1, c2, be, c3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bm, bq, bx, bC, bH, bJ, bN, b1, b4, b8, cb, cj, co, cr, cE, cL
	_, _ = cO, cQ
	bf = m.G0
	y = bf - 16
	m.G0 = y
	if l8 != 0 {
		goto q
	}
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8)))
	a9 = 1
	*J(p.Add(a, v(u(l0))+1224)) = cR + a9
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1232, 8)))
	*J(p.Add(a, v(u(l0))+1232)) = cS + a9
	bg = Fn52217(m, l2, l5, l6, l3, 36)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto r
	}
	F = 1
e:
	m.G0 = y + 16
	return F
d:
	cI = *I(p.Add(a, v(u(l0))+72))
	a8 = cI + -1
	*I(p.Add(a, v(u(l0))+72)) = a8
	if a8 != 0 {
		goto i
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if al == 0 {
		goto i
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 52, 4)))
	h = cJ
s:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if cK != 0 {
		goto t
	}
	cL = Fn9521(m, h, 1)
	a = m.M
u:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	*I(p.Add(a, v(u(h))+52)) = 0
	if h != al {
		h = cP
		goto s
	}
	*I(p.Add(a, v(u(l0))+144)) = 0
i:
	cQ = Fn9550(m, c)
	a = m.M
	F = E
	goto e
v:
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8)))
	be = 1
	*J(p.Add(a, v(u(l0))+1224)) = c2 + be
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1232, 8)))
	*J(p.Add(a, v(u(l0))+1232)) = c3 + be
	cG = Fn52217(m, l2, l5, l6, l3, 36)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	F = base.B2i32(cG != 0)
	goto e
j:
	c = l0 + 112
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bk&15 != 0 {
		goto w
	}
	ap = 0
	bl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(ap), base.Ui32(i(10))))
	if bl == ap {
		goto x
	}
w:
	bm = Fn9547(m, c, 0)
	a = m.M
x:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if bn != 1 {
		goto k
	}
	aq = l0 + 140
y:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if bo != 0 {
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if H != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
A:
	*I(p.Add(a, u(aq))) = l1
B:
	bq = Fn9522(m, l1, c)
	a = m.M
	br = *I(p.Add(a, v(u(l1))+52))
	if br != 0 {
		goto B
	}
	bs = i(*B(p.Add(a, v(u(l0))+1)))
	if bs != 0 {
		goto y
	}
k:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = bt + 1
	cT = j(*U(p.Add(a, v(u(l0))+8)))
	cU = base.I64_rem_u_s(l3, cT)
	ao = l3
	K = l5
	L = l6
	N = 0
	O = base.I32_wrap_i64(cU)
	G = ao
	r = K
	l = L
	n = N
	d = O
C:
	bu = i(*B(p.Add(a, v(u(l0))+3)))
	if bu != 1 {
		goto D
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8)))
	*J(p.Add(a, v(u(l0))+1224)) = cV + 1
	bv = *I(p.Add(a, v(u(l0))+8))
	P = bv - d
	if u(P) < u(l) {
		goto E
	}
	e = l
F:
	ba = G - base.I64_extend_i32_u(d)
	b = Fn52102(m, l0, l1, l2, ba, l4, 1, y+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if b != 0 {
		goto G
	}
	if l8 == 0 {
		C = n
		goto l
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1232, 8)))
	*J(p.Add(a, v(u(l0))+1232)) = cW + 1
	bx = Fn9550(m, c)
	a = m.M
	by = Fn52217(m, l2, r, e, G, 36)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = i(*B(p.Add(a, u(c))))
	if bA&15 != 0 {
		goto H
	}
	ar = 0
	bB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(ar), base.Ui32(i(10))))
	if bB == ar {
		goto I
	}
H:
	bC = Fn9547(m, c, 0)
	a = m.M
I:
	if by != 0 {
		goto J
	}
	as = n
K:
	C = as
l:
	if u(P) < u(l) {
		ao = ba + base.I64_extend_i32_u(e+d)
		K = r + e
		L = l - e
		N = C
		O = 0
		G = ao
		r = K
		l = L
		n = N
		d = O
		goto C
	}
	E = C
	goto d
q:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bj != 1 {
		goto v
	}
	goto j
r:
	bi = i(*B(p.Add(a, u(l0))))
	if bi != 0 {
		goto j
	}
	F = 0
	goto e
a:
	return 0
z:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = bp
	*I(p.Add(a, v(u(H))+52)) = l1
	goto A
L:
	*I(p.Add(a, v(u(b))+44)) = aP & -33
	a1 = *I(p.Add(a, v(u(b))+16))
	if a1 == 0 {
		goto M
	}
	cp = *I(p.Add(a, v(u(b))+44))
	a2 = cp | 8
	*I(p.Add(a, v(u(b))+44)) = a2
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 24, 4)))
	if cq == 0 {
		a3 = a2
		goto N
	}
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l1
	cr = Fn9522(m, l1, l0+112)
	a = m.M
	*I(p.Add(a, v(u(b))+64)) = 0
	cs = *I(p.Add(a, v(u(b))+16))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 24, 4)))
	if ct != 0 {
		goto O
	}
	cu = *I(p.Add(a, v(u(b))+44))
	a3 = cu
N:
	*I(p.Add(a, v(u(b))+44)) = a3 & -9
M:
	Fn52104(m, l0, b, 0)
	a = m.M
	a4 = *I(p.Add(a, v(u(b))+44))
	if a4&128 != 0 {
		goto m
	}
	if a4&1 != 0 {
		goto P
	}
	ai = *I(p.Add(a, u(b)))
	if ai != b {
		goto Q
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
n:
	*I(p.Add(a, u(b))) = 0
P:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if cx != 1 {
		goto R
	}
	cy = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = cy + -1
R:
	a5 = 0
	*I(p.Add(a, v(u(b))+48)) = a5
	a6 = *I(p.Add(a, v(u(b))+12))
	aj = *I(p.Add(a, v(u(b))+8))
	if aj == a5 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = a6
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = aj
	cz = *I(p.Add(a, v(u(b))+16))
	Fn52107(m, l0, cz)
	a = m.M
	a7 = 0
	*I(p.Add(a, v(u(b))+16)) = a7
	*J(p.Add(a, v(u(b))+40)) = 0
	cA = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+36)) = cA
	cB = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, u(b))) = cB
	cC = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(l0))+60)) = cC + 1
	ak = *I(p.Add(a, v(u(b))+24))
	if ak == a7 {
		goto m
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	x = cD
T:
	cE = Fn9517(m, x)
	a = m.M
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	*I(p.Add(a, v(u(x))+52)) = 0
	if x != ak {
		x = cF
		goto T
	}
	*I(p.Add(a, v(u(b))+24)) = 0
m:
	E = 1
	goto d
D:
	if l8 == 0 {
		E = n
		goto d
	}
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 8)))
	bd = 1
	*J(p.Add(a, v(u(l0))+1224)) = c0 + bd
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1232, 8)))
	*J(p.Add(a, v(u(l0))+1232)) = c1 + bd
	cj = Fn9550(m, c)
	a = m.M
	ck = Fn52217(m, l2, r, l, G, 36)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = i(*B(p.Add(a, u(c))))
	if cm&15 != 0 {
		goto U
	}
	aZ = 0
	cn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(aZ), base.Ui32(i(10))))
	if cn == aZ {
		goto V
	}
U:
	co = Fn9547(m, c, 0)
	a = m.M
V:
	if ck != 0 {
		goto W
	}
	a0 = n
X:
	E = a0
	goto d
E:
	e = P
	goto F
G:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if Q == 2 {
		s = at
		goto Y
	}
	au = at | 512
	*I(p.Add(a, v(u(b))+44)) = au
	s = au
Y:
	if s&1 != 0 {
		t = s
		goto f
	}
	switch Q + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		t = s
	}
f:
	if t&256 == 0 {
		T = t
		goto ab
	}
	ax = b + 24
ac:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if S != 0 {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = l1
ae:
	*I(p.Add(a, u(ax))) = l1
af:
	bH = Fn9522(m, l1, c)
	a = m.M
	bI = *I(p.Add(a, v(u(l1))+52))
	if bI != 0 {
		goto af
	}
	ay = *I(p.Add(a, v(u(b))+44))
	if ay&256 != 0 {
		goto ac
	}
	T = ay
ab:
	if T&1 != 0 {
		k = T
		goto ag
	}
	bJ = Fn9550(m, c)
	a = m.M
	if e == 0 {
		goto ah
	}
	bK = *I(p.Add(a, v(u(b))+32))
	base.MemoryCopy(m, bK+d, r, e)
ah:
	bL = i(*B(p.Add(a, u(c))))
	if bL&15 != 0 {
		goto ai
	}
	az = 0
	bM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(az), base.Ui32(i(10))))
	if bM == az {
		goto aj
	}
ai:
	bN = Fn9547(m, c, 0)
	a = m.M
aj:
	bO = *I(p.Add(a, v(u(b))+44))
	k = bO
ag:
	aA = k & 32
	if l8 != 0 {
		goto ak
	}
	if aA == 0 {
		o = k
		goto b
	}
	if d != 0 {
		o = k
		goto b
	}
	bP = *I(p.Add(a, v(u(l0))+8))
	if u(e) < u(bP) {
		o = k
		goto b
	}
	bQ = *I(p.Add(a, v(u(b))+16))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	aB = *I(p.Add(a, v(u(b))+12))
	V = *I(p.Add(a, v(u(b))+8))
	if V == 0 {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = aB
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = V
	aC = l0 + bR&127<<2
	aD = aC + 668
	*I(p.Add(a, v(u(b))+12)) = aD
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 668, 4)))
	*I(p.Add(a, v(u(b))+8)) = W
	if W == 0 {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = b + 8
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = b
	aE = *I(p.Add(a, v(u(b))+44))
	if aE&32 == 0 {
		goto an
	}
	*I(p.Add(a, v(u(b))+44)) = aE & -33
	bS = *I(p.Add(a, v(u(l0))+64))
	aF = -1
	*I(p.Add(a, v(u(l0))+64)) = bS + aF
	bT = *I(p.Add(a, v(u(l0))+1216))
	*I(p.Add(a, v(u(l0))+1216)) = bT + aF
an:
	bU = *I(p.Add(a, v(u(b))+44))
	o = bU
b:
	*I(p.Add(a, v(u(b))+44)) = o&-515 | 2
	aI = *I(p.Add(a, v(u(b))+36))
	if u(d) < u(aI) {
		goto ao
	}
	aJ = aI
ap:
	*I(p.Add(a, v(u(b))+36)) = aJ
	aK = *I(p.Add(a, v(u(b))+40))
	aL = e + d
	if u(aL) < u(aK) {
		goto aq
	}
	aM = aL
ar:
	*I(p.Add(a, v(u(b))+40)) = aM
	aa = *I(p.Add(a, v(u(b))+20))
	if aa == 0 {
		goto as
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	g = bZ
at:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if b0 != 0 {
		goto au
	}
	b1 = Fn9521(m, g, 1)
	a = m.M
av:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	*I(p.Add(a, v(u(g))+52)) = 0
	if g != aa {
		g = b5
		goto at
	}
	*I(p.Add(a, v(u(b))+20)) = 0
as:
	aN = *I(p.Add(a, v(u(b))+16))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4)))
	aO = b6 + -1
	*I(p.Add(a, v(u(aN))+24)) = aO
	if aO != 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if w == 0 {
		goto g
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if b7 != 0 {
		goto aw
	}
	b8 = Fn9521(m, w, 1)
	a = m.M
g:
	aP = *I(p.Add(a, v(u(b))+44))
	if aP&1 != 0 {
		goto L
	}
	cc = *I(p.Add(a, v(u(b))+28))
	aQ = cc + -1
	*I(p.Add(a, v(u(b))+28)) = aQ
	if aQ != 0 {
		goto c
	}
	aR = 1
	cd = i(*B(p.Add(a, v(u(b))+44)))
	if cd&aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if aS == 0 {
		aU = aR
		goto ax
	}
	aT = aS + -1
	*I(p.Add(a, v(u(b))+52)) = aT
	aU = base.B2i32(aT == 0)
ax:
	aV = 0
	if aU == aV {
		af = aV
		goto o
	}
	cX = *J(p.Add(a, v(u(l0))+16))
	aW = *I(p.Add(a, v(u(l0))+68))
	if v(base.I64_extend_i32_u(aW)) <= v(cX) {
		af = 0
		goto o
	}
	aX = 1
	ce = *I(p.Add(a, v(u(b))+48))
	if ce != aX {
		goto ay
	}
	*I(p.Add(a, v(u(l0))+68)) = aW + -1
ay:
	*I(p.Add(a, v(u(b))+48)) = 2
	af = aX
o:
	Fn52110(m, l0, b, af, 1)
	a = m.M
	bb = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = bb
	bc = bb + 1
	*J(p.Add(a, v(u(l0))+32)) = bc
	f = *I(p.Add(a, v(u(l0))+108))
	if f == 0 {
		goto c
	}
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	cZ = *J(p.Add(a, v(u(l0))+24))
	if v(bc-cY) <= v(cZ) {
		goto c
	}
	ag = *I(p.Add(a, u(f)))
	if ag != f {
		goto az
	}
	*J(p.Add(a, v(u(l0))+104)) = 0
p:
	ah = 0
	*I(p.Add(a, u(f))) = ah
	Fn52110(m, l0, f, ah, ah)
	a = m.M
	ch = *I(p.Add(a, v(u(f))+48))
	if ch == 1 {
		goto c
	}
	aY = 1
	*I(p.Add(a, v(u(f))+48)) = aY
	ci = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = ci + aY
c:
	C = n
	goto l
J:
	as = 1
	goto K
h:
	if u(e+d) < u(z) {
		goto aA
	}
	av = d
aB:
	Fn52103(m, l0, l1, b, av, d, base.B2i32(Q == 1))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(b))+44))
	aw = bF | 512
	*I(p.Add(a, v(u(b))+44)) = aw
	t = aw
	goto f
Z:
	R = *I(p.Add(a, v(u(l0))+8))
	if d != 0 {
		z = R
		goto h
	}
	if u(R) <= u(e) {
		t = s
		goto f
	}
	z = R
	goto h
aa:
	bD = *I(p.Add(a, v(u(l0))+8))
	z = bD
	goto h
aA:
	av = z
	goto aB
ad:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = bG
	*I(p.Add(a, v(u(S))+52)) = l1
	goto ae
ak:
	if aA != 0 {
		o = k
		goto b
	}
	aG = *I(p.Add(a, v(u(b))+12))
	X = *I(p.Add(a, v(u(b))+8))
	if X == 0 {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = aG
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = X
	bV = *I(p.Add(a, v(u(b))+16))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 12, 4)))
	Y = l0 + 156 + bW&127<<2
	*I(p.Add(a, v(u(b))+12)) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = Z
	if Z == 0 {
		goto aD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4))) = b + 8
aD:
	*I(p.Add(a, u(Y))) = b
	bX = *I(p.Add(a, v(u(l0))+64))
	aH = 1
	*I(p.Add(a, v(u(l0))+64)) = bX + aH
	bY = *I(p.Add(a, v(u(l0))+1216))
	*I(p.Add(a, v(u(l0))+1216)) = bY + aH
	o = k | 32
	goto b
ao:
	aJ = d
	goto ap
aq:
	aM = aK
	goto ar
au:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if b2 == 0 {
		goto aE
	}
	ab = g + 8
aF:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	b3 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(0), 4))), base.Ui32(ac), base.Ui32(ac+1)))
	if ac != b3 {
		goto aF
	}
	b4 = Fn9368(m, ab, 1)
	a = m.M
aE:
	goto av
aw:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if b9 == 0 {
		goto aG
	}
	ad = w + 8
aH:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ca = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ad, i(0), 4))), base.Ui32(ae), base.Ui32(ae+1)))
	if ae != ca {
		goto aH
	}
	cb = Fn9368(m, ad, 1)
	a = m.M
aG:
	goto g
az:
	A = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = A
	cf = *I(p.Add(a, v(u(l0))+104))
	if cf != f {
		goto aI
	}
	*I(p.Add(a, v(u(l0))+104)) = A
aI:
	cg = *I(p.Add(a, v(u(l0))+108))
	if cg != f {
		goto p
	}
	*I(p.Add(a, v(u(l0))+108)) = A
	goto p
W:
	a0 = 1
	goto X
Q:
	D = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = D
	cv = *I(p.Add(a, v(u(l0))+104))
	if cv != b {
		goto aJ
	}
	*I(p.Add(a, v(u(l0))+104)) = D
aJ:
	cw = *I(p.Add(a, v(u(l0))+108))
	if cw != b {
		goto n
	}
	*I(p.Add(a, v(u(l0))+108)) = D
	goto n
t:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if cM == 0 {
		goto aK
	}
	am = h + 8
aL:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), base.Ui32(an), base.Ui32(an+1)))
	if an != cN {
		goto aL
	}
	cO = Fn9368(m, am, 1)
	a = m.M
aK:
	goto u
}
func Fn53470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, c, s, as, F, G, w, at, K, au, av, aw, l, ax, ay, L i
	var az, N, aA, aB, aC, O, P, aD, aE, aF, aG, Q, aH, R, aI, aJ i
	var aK, aL, aM, aN, aO, aP, S, aQ, T, aR, aS, aT, aU, aV, aW, aX i
	var aY, V, d, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, x i
	var ba, t, bb, y, z, W, X, bc, Y, Z, aa, ab, A, bd, be, bf i
	var ac, bg, bh, ad, bi, n, ae, af, bj, bk, ag, bl, ah, ai, bm, bn i
	var bo, C, q, aj, ak, bp, bq, br, al, am, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, an, bG, ao, bH, bI, D, bJ, bK i
	var ap, bL, bM, bN, e, bO, bP, bQ, E, bR, bS, aq, bT, bU, bV, o i
	var r, g, bW, bX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aE, aJ, aL, aO, aS, aU, aX, a1, a5, a8, bj, bm, bp, bs, bA
	_, _, _, _, _, _ = bD, bJ, bM, bP, bR, bU
	ar = m.G0
	c = ar - 1936
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1928, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1932, 4))) = l2
	if l3 == 0 {
		w = 0
		goto m
	}
	if 10 < u(l3&28) {
		goto c
	}
	if 32767 < u(l3) {
		goto c
	}
	if (l3^i(u(l3&32)>>5))&1 != 0 {
		goto c
	}
	s = i(u(l3)>>6) & 15
	if s == 0 {
		goto n
	}
	if u(s) < 3 {
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if u(as+-9) < u(s) {
		goto c
	}
n:
	F = 12288
	if l3&F == F {
		goto c
	}
	G = 0
	if base.B2i32(l3&1024 != G)&base.B2i32(l3&6144 != G) != 0 {
		goto c
	}
	w = s
m:
	switch l5 + -1 {
	case 0, 3:
		goto o
	default:
	}
	Fn58989(m, 952626, 512239, 5624)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 1936
	return o
p:
	aq = Fn53089(m, c+1468, 1, 13411, c+1932)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = 11150416
	bU = Fn59015(m, aq)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	o = 68
	goto d
i:
	o = 11
	goto d
g:
	bR = Fn55506(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	o = E
	goto d
j:
	E = 11
	goto g
b:
	bO = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = Fn55506(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
a:
	return 0
h:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 113, 1))))
	if bF&32 != 0 {
		goto q
	}
	if ac != 0 {
		goto r
	}
	an = 11
s:
	D = an
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 284, 4))) = 2
	bJ = Fn57604(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		e = d
		goto b
	}
	ap = 10
	if D == ap {
		E = ap
		goto g
	}
	bL = *I(p.Add(a, v(u(c))+1932))
	bM = Fn57602(m, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		e = d
		goto b
	}
	E = D
	goto g
u:
	bD = Fn53157(m, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		e = d
		goto b
	}
	goto h
c:
	Fn58989(m, 1419010, 512239, 5623)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l3&2048 != 0 {
		goto v
	}
	K = Fn57585(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K != 10 {
		o = K
		goto d
	}
v:
	av = 0
	*B(p.Add(a, v(u(c))+1927)) = b(av)
	aw = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	l = Fn57598(m, l2, 180, 100, base.B2i32(l5 != 1)&aw, c+1927)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = i(*B(p.Add(a, v(u(c))+1927)))
	if ay != 0 {
		goto w
	}
	L = Fn57611(m, 1, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto k
	}
	N = Fn53089(m, c+1772, 1, 12126, c+1932)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 11150416
	aB = Fn59015(m, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		e = w
		goto b
	}
	switch L + -72 {
	case 0:
		o = 15
		goto d
	case 1:
		goto x
	default:
	}
	if L == 82 {
		goto p
	}
	goto i
w:
	aG = *I(p.Add(a, v(u(c))+1932))
	Q = Fn53468(m, l, aG, c, l4, 0, l0, c+1928, c+1467, c+1466)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Q == 10 {
		goto y
	}
	R = Fn53089(m, c+1312, 1, 12129, c+1932)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150416
	aJ = Fn59015(m, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	aL = Fn57604(m, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	aN = *I(p.Add(a, v(u(c))+1932))
	aO = Fn57602(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	o = Q
	goto d
k:
	goto a
x:
	O = c + 1932
	P = Fn52846(m, c+1620, 1, 12127, O, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 11150416
	aE = Fn59015(m, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		e = w
		goto b
	}
	o = 42
	goto d
y:
	S = Fn57595(m, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+1927)) = b(S)
	if S != 0 {
		goto z
	}
	T = Fn53089(m, c+1160, 1, 12130, c+1932)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 11150416
	aS = Fn59015(m, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aU = Fn57604(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	aW = *I(p.Add(a, v(u(c))+1932))
	aX = Fn57602(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	goto i
e:
	goto a
z:
	V = 0
	d = Fn55504(m, c+1140, V, l0, V)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if a0 == 0 {
		goto A
	}
	a1 = Fn57604(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		e = d
		goto b
	}
	goto j
f:
	goto a
A:
	a3 = *I(p.Add(a, v(u(c))+1928))
	f = Fn53399(m, l1, l0, a3, l5)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		e = d
		goto b
	}
	if f != 0 {
		goto B
	}
	a5 = Fn57604(m, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		e = d
		goto b
	}
	a7 = *I(p.Add(a, v(u(c))+1932))
	a8 = Fn57602(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		e = d
		goto b
	}
	goto j
B:
	x = *I(p.Add(a, k[40]))
	if 50799999 < u(l0+50800016) {
		goto C
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	A = ba + l0&3<<2 + 256
l:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	be = *I(p.Add(a, v(u(c))+1932))
	bf = i(*B(p.Add(a, v(u(c))+1467)))
	ac = Fn53377(m, bd, be, l4, f, 0, c, bf, -2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		e = d
		goto b
	}
	if l5 == 1 {
		goto h
	}
	if ac == 0 {
		goto h
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	ad = *I(p.Add(a, v(u(f))+76))
	if bh-ad == 96 {
		goto D
	}
	Fn58989(m, 1076812, 512239, 5727)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		e = d
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if t == 0 {
		bb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
		A = bb + l0&63<<2
		goto l
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	z = *I(p.Add(a, u(t)))
	if y != z {
		goto E
	}
	Y = 0
F:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aa = 2
	if Y != 0 {
		goto G
	}
	ab = Z + l0&63<<(uint(aa)%32)
H:
	A = ab
	goto l
E:
	W = Fn9494(m, z, l0, (y-z)>>2)
	a = m.M
	if W != 0 {
		goto I
	}
	X = y
J:
	bc = *I(p.Add(a, v(u(t))+4))
	Y = base.B2i32(X != bc)
	goto F
I:
	X = W
	goto J
G:
	ab = Z + l0&3<<(uint(aa)%32) + 256
	goto H
D:
	n = 0
	r = 0
	*J(p.Add(a, u(c))) = r
	ae = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = r
	*I(p.Add(a, v(u(c))+540)) = n
	*J(p.Add(a, v(u(c))+532)) = r
	af = c + 20
	*I(p.Add(a, v(u(c))+4)) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = n
	*I(p.Add(a, u(ae))) = af
	bj = 12
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ag = 1
	bl = bk + ag
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bl))
	*J(p.Add(a, v(u(c))+544)) = r
	ah = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = r
	*I(p.Add(a, v(u(c))+1084)) = n
	*J(p.Add(a, v(u(c))+1076)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = n
	ai = c + 564
	*I(p.Add(a, v(u(c))+548)) = ai
	*I(p.Add(a, u(ah))) = ai
	bm = 556
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bo = bn + ag
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bo))
	*I(p.Add(a, v(u(c))+1092)) = n
	*B(p.Add(a, v(u(c))+1090)) = b(n)
	*I(p.Add(a, v(u(c))+1104)) = n
	C = 1
	q = 0
	g = 0
	*J(p.Add(a, v(u(c))+544)) = g
	aj = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+1120)) = g
	*B(p.Add(a, v(u(c))+1128)) = b(C)
	*I(p.Add(a, v(u(c))+1084)) = q
	*J(p.Add(a, v(u(c))+1076)) = g
	ak = c + 564
	*I(p.Add(a, v(u(c))+548)) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = q
	*I(p.Add(a, u(aj))) = ak
	bp = 556
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	br = bq + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(br))
	*J(p.Add(a, u(c))) = g
	al = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+540)) = q
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
	am = c + 20
	*I(p.Add(a, v(u(c))+4)) = am
	*I(p.Add(a, u(al))) = am
	bs = 12
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bu = bt + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bu))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = g
	*H(p.Add(a, v(u(c))+1088)) = h(q)
	*B(p.Add(a, v(u(c))+1090)) = b(q)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	Fn53448(m, 33, l0, bv, 0, bw, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto K
	}
	Fn57561(m, c)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		goto u
	}
K:
	bz = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn53157(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		e = d
		goto b
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	e = d
	goto b
q:
	bG = *I(p.Add(a, v(u(f))+20))
	ao = 0
	bH = Fn53471(m, bG, 1, ao, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		e = d
		goto b
	}
	D = bH
	goto t
r:
	an = 10
	goto s
}
func Fn53848(m *base.Module, l0 int32) {
	a := m.M
	var bg, b, bh, bi, bj, g, c, bk, bl, t, w, aa, x, ab, ac, ad i
	var bm, y, z, bn, bo, bp, bq, br, bs, bt, bu, bv, A, C, ae, bw i
	var bx, by, bz, D, E, af, bA, bB, bC, F, bD, bE, bF, bG, ag, ah i
	var bH, bI, ai, n, bJ, aj, bK, bL, ak, bM, bN, bO, bP, al, bQ, bR i
	var bS i
	var G, bT, am, bU, bV, H, an, bW, ao, ap, aq, K, ar, bX, as, at j
	var o, bY, bZ, b0, au, L, av, b1, aw, ax, ay, N, az, b2, aA, aB j
	var O, P, h, q, d, aC, aD, aE, aF, aG, aH, aI, Q, b3, b4, aJ j
	var aK, b5, b6, R, aL, b7, aM, aN, aO, S, aP, b8, aQ, aR, T, aS j
	var l, r, e, aT, aU, aV, aW, aX, aY, aZ, W, b9, a0, a1, X, Y j
	var a2, f, a3, a4, s, a5, a6, a7, a8, a9, Z, ca, ba, bb, bc, bd j
	var cb, be, bf, cc j
	_, _, _, _, _, _ = bp, bu, bw, bA, bM, bQ
	bg = m.G0
	b = bg - 480
	m.G0 = b
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 37, 1))))
	if bi&16 != 0 {
		goto c
	}
	bj = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if bj != 1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4)))))
	if c == 0 {
		goto c
	}
	bk = *I(p.Add(a, u(l0)))
	if bk != c {
		goto f
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if bl&2 != 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+8))
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(208), 8)))))
	w = base.I32_wrap_i64(j(v(G) >> 32))
	aa = 65535
	x = base.I32_wrap_i64(G)
	if x != 0 {
		goto h
	}
	ab = 0
i:
	if w&aa == ab {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 429496729600
	ac = b + 68
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 476, 4))) = 321
	*I(p.Add(a, v(u(b))+472)) = 340902
	bT = *J(p.Add(a, v(u(b))+472))
	*J(p.Add(a, v(u(b))+56)) = bT
	ad = Fn59087(m, t, c, ac, -1, b+56, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+468)) = ad
	am = 0
	bU = *J(p.Add(a, u(c)))
	bV = j(*U(p.Add(a, v(u(c))+24)))
	y = 14870720
	H = am
	an = am
k:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(bV)>>(uint(H)%64)))&255<<6)), 0, 8)))
	ao = bW ^ an
	ap = H + 8
	if ap != 64 {
		y = y + 8
		H = ap
		an = ao
		goto k
	}
	aq = 0
	z = 14870720
	K = aq
	ar = aq
l:
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(z+base.I32_wrap_i64(j(v(ao^bU)>>(uint(K)%64)))&255<<6)), 0, 8)))
	as = bX ^ ar
	at = K + 8
	if at != 64 {
		z = z + 8
		K = at
		ar = as
		goto l
	}
	o = Fn53825(m, t, ad, w&65535, x, base.I64_extend_i32_u(base.I32_wrap_i64(as)), c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	bu = Fn53826(m, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bZ = *J(p.Add(a, u(c)))
	b0 = j(*U(p.Add(a, v(u(c))+24)))
	au = 0
	A = 14870720
	L = au
	av = au
m:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(A+base.I32_wrap_i64(j(v(b0)>>(uint(L)%64)))&255<<6)), 0, 8)))
	aw = b1 ^ av
	ax = L + 8
	if ax != 64 {
		A = A + 8
		L = ax
		av = aw
		goto m
	}
	ay = 0
	C = 14870720
	N = ay
	az = ay
n:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(C+base.I32_wrap_i64(j(v(aw^bZ)>>(uint(N)%64)))&255<<6)), 0, 8)))
	aA = b2 ^ az
	aB = N + 8
	if aB != 64 {
		C = C + 8
		N = aB
		az = aA
		goto n
	}
	O = 0
	ae = b + 32
	P = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	h = 4294967295
	q = aA & h
	d = 32
	aC = j(v(q) >> (uint(d) % 64))
	aD = j(v(P) >> (uint(d) % 64))
	aE = q & h
	aF = P & h
	aG = aE * aF
	aH = j(v(aG)>>(uint(d)%64)) + aE*aD
	aI = aH&h + aC*aF
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = O*P + O*q + aC*aD + j(v(aH)>>(uint(d)%64)) + j(v(aI)>>(uint(d)%64))
	*J(p.Add(a, u(ae))) = aI<<(uint(d)%64) | aG&h
	bw = 0
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	Q = *J(p.Add(a, k[41]))
	*I(p.Add(a, v(u(b))+68)) = 1683
	*I(p.Add(a, v(u(b))+64)) = 518928
	b3 = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+48)) = b3
	b4 = *J(p.Add(a, v(u(b))+40))
	aJ = q - Q*b4
	if v(aJ) < v(Q) {
		goto o
	}
	aK = Q
p:
	Fn58611(m, by+base.I32_wrap_i64(aJ-aK)*192, 0, b+48)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b5 = *J(p.Add(a, u(c)))
	b6 = j(*U(p.Add(a, v(u(c))+24)))
	D = 14870720
	R = O
	aL = 0
q:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(D+base.I32_wrap_i64(j(v(b6)>>(uint(R)%64)))&255<<6)), 0, 8)))
	aM = b7 ^ aL
	aN = R + 8
	if aN != 64 {
		D = D + 8
		R = aN
		aL = aM
		goto q
	}
	aO = 0
	E = 14870720
	S = aO
	aP = aO
r:
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(E+base.I32_wrap_i64(j(v(aM^b5)>>(uint(S)%64)))&255<<6)), 0, 8)))
	aQ = b8 ^ aP
	aR = S + 8
	if aR != 64 {
		E = E + 8
		S = aR
		aP = aQ
		goto r
	}
	af = b + 16
	T = *J(p.Add(a, k[42]))
	aS = 0
	l = 4294967295
	r = aQ & l
	e = 32
	aT = j(v(r) >> (uint(e) % 64))
	aU = j(v(T) >> (uint(e) % 64))
	aV = r & l
	aW = T & l
	aX = aV * aW
	aY = j(v(aX)>>(uint(e)%64)) + aV*aU
	aZ = aY&l + aT*aW
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8))) = aS*T + aS*r + aT*aU + j(v(aY)>>(uint(e)%64)) + j(v(aZ)>>(uint(e)%64))
	*J(p.Add(a, u(af))) = aZ<<(uint(e)%64) | aX&l
	bA = 0
	bB = *I(p.Add(a, k[43]))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	W = *J(p.Add(a, k[41]))
	b9 = *J(p.Add(a, v(u(b))+24))
	a0 = r - W*b9
	if v(a0) < v(W) {
		goto s
	}
	a1 = W
t:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bC+base.I32_wrap_i64(a0-a1)*192)), 128, 4)))
	bD = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if bD != 1 {
		goto b
	}
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4)))))
	if bE == 0 {
		goto b
	}
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4)))))
	if bF == c {
		goto u
	}
	Fn58989(m, 37150, 518928, 1691)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 255589, 518928, 1692)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 480
	return
j:
	Fn58989(m, 1084619, 518928, 1677)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1411894, 518928, 1669)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 36176, 518928, 1668)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = aa
	goto i
e:
	bo = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = Fn53826(m, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
a:
	return
o:
	aK = 0
	goto p
s:
	a1 = 0
	goto t
b:
	Fn53829(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
u:
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(208), 8)))))
	ag = 255
	if base.I32_wrap_i64(j(v(X)>>48))&ag != base.I32_wrap_i64(j(v(G)>>48))&ag {
		goto d
	}
	if base.I32_wrap_i64(X) != x {
		goto d
	}
	ah = 65535
	if base.I32_wrap_i64(j(v(X)>>32))&ah != w&ah {
		goto d
	}
	Fn52871(m, b+64, F+16, b+472)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = *J(p.Add(a, v(u(b))+72))
	a2 = 0
	f = 32
	a3 = j(v(o) >> (uint(f) % 64))
	a4 = j(v(Y) >> (uint(f) % 64))
	s = 4294967295
	a5 = o & s
	a6 = Y & s
	a7 = a5 * a6
	a8 = j(v(a7)>>(uint(f)%64)) + a5*a4
	a9 = a8&s + a3*a6
	*J(p.Add(a, v(u(b))+8)) = a2*Y + a2*o + a3*a4 + j(v(a8)>>(uint(f)%64)) + j(v(a9)>>(uint(f)%64))
	*J(p.Add(a, u(b))) = a9<<(uint(f)%64) | a7&s
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	Z = *J(p.Add(a, v(u(b))+64))
	ca = *J(p.Add(a, v(u(b))+8))
	ba = o - Z*ca
	if v(ba) < v(Z) {
		goto v
	}
	bb = Z
w:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bI+base.I32_wrap_i64(ba-bb)<<2)), 0, 4)))
	if ai == 0 {
		goto x
	}
	n = ai
y:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if bJ == t {
		goto z
	}
	aj = *I(p.Add(a, v(u(n))+8))
	if aj != 0 {
		n = aj
		goto y
	}
x:
	bK = 0
	bL = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if bL&8 == bK {
		goto b
	}
	ak = 0
	bM = 18451960
	bc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ak, i(18451960), 8)))))
	bd = bc + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ak, i(18451960), 8))), v(bd))
	cb = *J(p.Add(a, base.MemoryEA(m, 0, 18451968, 8)))
	if bc < cb {
		goto b
	}
	*J(p.Add(a, k[44])) = bd
	goto b
z:
	Fn53863(m, F, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if bP&4 == bO {
		goto b
	}
	al = 0
	bQ = 18451864
	be = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, al, i(18451864), 8)))))
	bf = be + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, al, i(18451864), 8))), v(bf))
	cc = *J(p.Add(a, base.MemoryEA(m, 0, 18451872, 8)))
	if be < cc {
		goto b
	}
	*J(p.Add(a, k[45])) = bf
	goto b
v:
	bb = 0
	goto w
}
func Fn54198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, c, K, az, aA, aB, L, f, aC, aD, N, aE, aF, aG, aH, aI i
	var aJ, aK, aL, O, P, Q, R, S, aM, g, T, aN, t, w, V, x i
	var aO, aP, aQ, aR, aS, aT, W, X, aU, Y, aV, Z, y, aa, ab, ac i
	var ad, aW, aX, aY, aZ, a0, a1, a2, a3, a4, e, a5, ae, af, a6, z i
	var ag, a7, ah, a8, ai, aj, a9, ak, ba, bb, bc, bd, be, bf, al, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, am, d, br, A, bs, an i
	var ao, ap, aq, bt, bu, l, n, ar, bv, as, bw, at, o, C, bx, au i
	var by, av, bz, bA, D, bB, q, bC, bD, E, aw, bE, bF, F, bG, G i
	var bH, bI, ax, bJ, r, bK, bL, bM, bN, bO, bP, bQ, bR, s i
	var bS j
	_, _ = bh, bO
	ay = m.G0
	c = ay - 48
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 372, 4)))
	if az == 0 {
		goto i
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 444, 4)))
	if aA != 64 {
		goto j
	}
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	L = 0
	f = Fn59045(m, aB, 760603, L, 1, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, v(u(f))+36)) = aD & -8380417
	N = 0
	aE = *I(p.Add(a, v(u(f))+28))
	aF = Fn53937(m, l2, f, N, aE, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 10 {
		goto d
	}
k:
	G = 168
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 3310
	*I(p.Add(a, v(u(c))+36)) = 517148
	bS = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+24)) = bS
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, bH, c+24)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
f:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if ax != 0 {
		goto l
	}
	bJ = 0
	r = *I(p.Add(a, k[46]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(bJ))
	bK = base.AtomicLoad32_8u(m, r, i(28))
	if bK != 1 {
		goto m
	}
	bL = 0
	base.AtomicStore32_8(m, r, i(28), bL)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn57688(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = bP + 1
m:
	Fn59042(m, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	s = G
b:
	m.G0 = c + 48
	return s
d:
	g = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 372, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	t = base.B2i32(aN == 0)
	if u(T) <= u(t) {
		ab = g
		ac = T
		goto n
	}
	w = t
	V = g
	x = t << 2
o:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 444, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 304, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aT+base.B2i32(aO == 64)<<2+x)), 0, 4)))
	if W != 0 {
		goto p
	}
	X = 0
q:
	aU = *I(p.Add(a, u(l1)))
	Y = Fn54249(m, X, l2, aU, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if Y != 0 {
		G = Y
		goto e
	}
	Z = w + 1
	y = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 372, 4)))
	if u(Z) < u(aa) {
		w = Z
		V = y
		x = x + 4
		goto o
	}
	ab = y
	ac = aa
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if ad&1536 == 0 {
		am = ad
		d = ab
		goto r
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aX = Fn56223(m, ac, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	switch aX {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
u:
	bf = i(*B(p.Add(a, v(u(l2))+49)))
	if bf&4 == 0 {
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 320, 4)))
	if al == 0 {
		goto w
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 52, 4)))
	bh = Fn53903(m, l2, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = -1
	bj = Fn56190(m, l2, 0, c+44)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto x
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 320, 4)))
	bm = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 48, 4))) = bm
	bn = Fn53981(m, l2, 762230, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+96)) = bn
x:
	bp = *I(p.Add(a, v(u(l2))+48))
	bq = *I(p.Add(a, u(l1)))
	am = bp
	d = bq
r:
	if am&256 != 0 {
		A = 4
		goto c
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	switch i(u(br)>>12) & 3 {
	default:
	case 1, 3:
		A = 2
		goto c
	case 2:
		goto y
	}
z:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4))) = bs
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 4)))
	if an == 1 {
		goto A
	}
	ao = 0
B:
	if an == 2 {
		goto C
	}
	ap = ao
D:
	*I(p.Add(a, v(u(l2))+228)) = ap
	aq = *I(p.Add(a, v(u(d))+132))
	if aq != 0 {
		goto E
	}
	l = 50
F:
	n = *I(p.Add(a, v(u(l2))+100))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	*I(p.Add(a, v(u(n))+32)) = ar&-64 | l
	if ar&65472 != 64 {
		as = n
		goto G
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 348, 4)))
	as = bv
G:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4)))
	if bw == 0 {
		goto H
	}
	at = 0
	o = as
	C = 100
I:
	bx = *I(p.Add(a, v(u(d))+120))
	au = bx + C
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+-95)), 0, 1))))
	if by&16 == 0 {
		D = l
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av == 0 {
		D = l
		goto g
	}
	bz = Fn54250(m, l3, av)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	D = bz
g:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	*I(p.Add(a, v(u(o))+32)) = bB&-64 | D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 348, 4)))
	if q != 0 {
		goto J
	}
	E = 0
h:
	aw = at + 1
	bE = *I(p.Add(a, v(u(d))+372))
	if u(aw) < u(bE) {
		at = aw
		o = E
		C = C + 112
		goto I
	}
H:
	bF = i(*B(p.Add(a, v(u(l2))+49)))
	if bF&1 != 0 {
		s = 0
		goto b
	}
	F = 0
	*I(p.Add(a, v(u(l2))+208)) = F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(204), 4))), u(F))
	s = F
	goto b
j:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 304, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 444, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aL+P<<2)), 0, 4)))
	if Q != 0 {
		goto K
	}
	R = 0
L:
	S = Fn54249(m, R, l2, O, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S != 0 {
		G = S
		goto e
	}
	goto d
a:
	return 0
K:
	R = Q + 32
	goto L
p:
	X = W + 32
	goto q
w:
	Fn58989(m, 205389, 517148, 3282)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a4 = *I(p.Add(a, v(u(l2))+20))
	e = Fn59045(m, a4, 762230, 0, 2, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	af = (ae + 1) & 1023
	*I(p.Add(a, v(u(e))+40)) = af | ae&-1024
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	z = a6 + af*12
	*I(p.Add(a, base.MemoryEA(m, v(u(z+-8)), 0, 4))) = 967292
	ag = z + -4
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	ah = z + -2
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	ai = 16
	aj = (a7 | a8<<(uint(ai)%32)) & 12578816
	*H(p.Add(a, u(ag))) = h(aj)
	a9 = i(u(aj|4194304) >> (uint(ai) % 32))
	*B(p.Add(a, u(ah))) = b(a9)
	ak = 0
	ba = *I(p.Add(a, v(u(e))+28))
	bb = Fn53937(m, l2, e, ak, ba, ak)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 10 {
		goto k
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 342, 1))) = b(be)
	goto u
s:
	aZ = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aZ
	*I(p.Add(a, v(u(c))+16)) = 762230
	Fn25222(m, l3, 1, 1280, 1571165, c+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 320, 4)))
	if a1 == 0 {
		goto M
	}
	Fn54730(m, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
M:
	*I(p.Add(a, u(c))) = 762230
	Fn52178(m, 1280, 0, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 168
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 224, 4))) = A
	goto z
y:
	A = 4
	goto c
A:
	ao = 2
	goto B
C:
	ap = 4
	goto D
E:
	bt = Fn54250(m, l3, aq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	l = bt
	goto F
J:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 342, 1))))
	if bC != 1 {
		E = q
		goto h
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 348, 4)))
	E = bD
	goto h
l:
	Fn53922(m, l2, ax, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn54239(m *base.Module, l0 int32) {
	a := m.M
	var d, A, c, C, D, E, F, f, g, h, G, H, l, K, L, n i
	var N, O, P, Q, R, o, T, U, q, V, W, X, Y, Z, aa, r i
	var s, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, t, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, x, y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var e, z, bi, bj, bk, bl, bm, bn j
	_, _ = P, X
	d = 0
	A = m.G0
	c = A - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = d
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+96)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = d
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+79)) = b(d)
	C = Fn54129(m, l0, 0, c+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	Fn54118(m, l0, 0, c+112, c+96, c+80, c+79)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+84))
	f = i(*S(p.Add(a, v(u(c))+91)))
	if f < 0 {
		goto f
	}
	g = f
g:
	if g == 0 {
		goto e
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = h
	z = 0
	*J(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = h
	*J(p.Add(a, v(u(c))+48)) = z
	Fn54233(m, c+80, 1, c+64, c+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, v(u(c))+64))
	L = i(*S(p.Add(a, v(u(c))+75)))
	if L < H {
		goto h
	}
	n = c + 64
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, l, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = 0
	o = *I(p.Add(a, k[48]))
	T = *I(p.Add(a, v(u(c))+48))
	U = i(*S(p.Add(a, v(u(c))+59)))
	if U < R {
		goto j
	}
	q = c + 48
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, o, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+80))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(c))+84)) = r
m:
	ab = i(*S(p.Add(a, v(u(c))+75)))
	if ab < 0 {
		goto n
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = ac
	bi = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+32)) = bi
o:
	ag = i(*S(p.Add(a, v(u(c))+59)))
	if ag < 0 {
		goto p
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ah
	bj = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = bj
q:
	*I(p.Add(a, v(u(c))+12)) = 11153984
	*I(p.Add(a, v(u(c))+8)) = 23169
	*I(p.Add(a, u(c))) = 23170
	Fn54236(m, c+32, c+16, c, 0, c+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto r
	}
	aF = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if w == 0 {
		goto s
	}
	aG = *I(p.Add(a, u(c)))
	m.T0[w].(func(*base.Module, i))(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto t
	}
s:
	aJ = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, v(u(c))+16))
	aL = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
u:
	aM = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aM {
		goto v
	}
	aN = *I(p.Add(a, v(u(c))+32))
	aO = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
v:
	aP = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aP {
		goto w
	}
	aQ = *I(p.Add(a, v(u(c))+48))
	aR = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
w:
	aS = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < aS {
		goto e
	}
	aT = *I(p.Add(a, v(u(c))+64))
	aU = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
e:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < aV {
		goto x
	}
	aW = *I(p.Add(a, u(l0)))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(x)
	*I(p.Add(a, v(u(l0))+4)) = x
y:
	aX = i(*B(p.Add(a, v(u(c))+79)))
	Fn54117(m, c+112, c+96, c+80, aX, 0, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	a9 = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < a9 {
		goto d
	}
	ba = *I(p.Add(a, v(u(c))+80))
	bb = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
d:
	bc = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < bc {
		goto z
	}
	bd = *I(p.Add(a, v(u(c))+96))
	be = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, bd, be&2147483647)
	a = m.M
z:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < bf {
		goto A
	}
	bg = *I(p.Add(a, v(u(c))+112))
	bh = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
A:
	m.G0 = c + 128
	return
a:
	aZ = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < a0 {
		goto B
	}
	a1 = *I(p.Add(a, v(u(c))+80))
	a2 = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
B:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < a3 {
		goto C
	}
	a4 = *I(p.Add(a, v(u(c))+96))
	a5 = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
C:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < a6 {
		goto D
	}
	a7 = *I(p.Add(a, v(u(c))+112))
	a8 = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	return
f:
	g = F
	goto g
b:
	ay = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < az {
		goto E
	}
	aA = *I(p.Add(a, v(u(c))+48))
	aB = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
E:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aC {
		goto F
	}
	aD = *I(p.Add(a, v(u(c))+64))
	aE = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
h:
	n = K
	goto i
j:
	q = T
	goto k
l:
	s = 0
	*B(p.Add(a, v(u(c))+91)) = b(s)
	*B(p.Add(a, v(u(c))+80)) = b(s)
	goto m
n:
	ad = *I(p.Add(a, v(u(c))+64))
	ae = *I(p.Add(a, v(u(c))+68))
	Fn7948(m, c+32, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto o
c:
	au = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < av {
		goto G
	}
	aw = *I(p.Add(a, v(u(c))+32))
	ax = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto b
p:
	ai = *I(p.Add(a, v(u(c))+48))
	aj = *I(p.Add(a, v(u(c))+52))
	Fn7948(m, c+16, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto q
r:
	am = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if t == 0 {
		goto H
	}
	ao = *I(p.Add(a, u(c)))
	m.T0[t].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto I
	}
H:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ar {
		goto J
	}
	as = *I(p.Add(a, v(u(c))+16))
	at = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, as, at&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto c
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = 0
	*B(p.Add(a, v(u(l0))+11)) = b(y)
	*B(p.Add(a, u(l0))) = b(y)
	goto y
}
func Fn54414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, c, s, ae, af, E, F, G, x, d, ag, ah, f, H, K, y i
	var ai, L, l, aj, z, ak, g, N, al, am, n, O, an, ao, t, A i
	var P, Q, ap, o, aq, h, ar, q, as, R, S, at, au, T, w, av i
	var C, aw, ax, ay, az, aA, aB, aC, V, aD, e, aE, D, W, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, X, Y, aO, r, aP, aQ, aR, aS, aT i
	var aU, aV, Z, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, aa, a7 i
	var a8, ab, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, ac, bl, bm, bn, bo, bp, bq, br j
	_, _, _, _, _ = aB, aM, aU, a2, bb
	ad = m.G0
	c = ad - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 1078
	*I(p.Add(a, v(u(c))+56)) = 518883
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	bg = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = bg
	Fn52839(m, ae+4, c+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+432))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == F {
		r = E
		goto d
	}
	x = G
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if l1 == 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if d == ag {
		goto b
	}
h:
	*I(p.Add(a, v(u(c))+52)) = 1090
	*I(p.Add(a, v(u(c))+48)) = 518883
	bh = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = bh
	Fn52839(m, d+12, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if H == K {
		goto c
	}
	y = H
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ai == s {
		goto j
	}
	L = y + 32
	if L == K {
		goto c
	}
	y = L
	goto i
a:
	return
k:
	bb = Fn56864(m, Z+4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, k[49]))
	Fn56866(m, bd+64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto l
	}
	m.G0 = c + 96
	return
m:
	ab = Fn9036(m, 4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 9706628
	Fn9040(m, ab, 9706744, 3542)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = Fn9036(m, 4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 9706628
	Fn9040(m, aa, 9706744, 3542)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), u(aP))
	aQ = base.AtomicLoad32_8u(m, r, i(32))
	if aQ != 1 {
		goto o
	}
	aR = 0
	base.AtomicStore32_8(m, r, i(32), aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = aV + 1
o:
	*I(p.Add(a, v(u(c))+36)) = 1122
	*I(p.Add(a, v(u(c))+32)) = 518883
	bq = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = bq
	Z = Fn54415(m, c+64, c, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56907(m, l2, aX+98392)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	aZ = *I(p.Add(a, k[49]))
	Fn56907(m, l2, aZ+98408)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	goto k
p:
	r = Y
	goto d
b:
	X = *I(p.Add(a, v(u(x))+4))
	Y = *I(p.Add(a, v(u(l0))+432))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X != aO {
		x = X
		goto g
	}
	goto p
c:
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aw))
	ax = base.AtomicLoad32_8u(m, d, i(40))
	if ax != 1 {
		goto q
	}
	ay = 0
	base.AtomicStore32_8(m, d, i(40), ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = aC + 1
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if V == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+44)) = 1106
	*I(p.Add(a, v(u(c))+40)) = 518883
	bp = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = bp
	Fn52839(m, V+131352, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 131084, 4)))
	if aE != s {
		goto r
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 131348, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if W == aF {
		goto s
	}
	*I(p.Add(a, v(u(D))+4)) = W
s:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 131384, 1))) = b(aG)
r:
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(131352), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, e, i(131380))
	if aI != 1 {
		goto b
	}
	aJ = 0
	base.AtomicStore32_8(m, e, i(131380), aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 131356, 4)))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = aN + 1
	goto b
j:
	l = Fn9055(m, 12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 0
	z = *I(p.Add(a, u(f)))
	ak = *I(p.Add(a, v(u(f))+4))
	if z == ak {
		t = z
		A = f
		goto t
	}
	g = z
	N = f
u:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bi
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = bj
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = bk
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ac
	if base.I32_wrap_i64(ac) == s {
		n = N
		goto v
	}
	Fn54402(m, l, c+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(d)))
	n = am
v:
	O = g + 32
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if O != an {
		g = O
		N = n
		goto u
	}
	ao = *I(p.Add(a, u(n)))
	t = ao
	A = n
t:
	if t == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = t
	Fn9058(m, t)
	a = m.M
w:
	Fn9058(m, A)
	a = m.M
	*I(p.Add(a, u(d))) = l
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if Q == ap {
		goto c
	}
	o = Fn9055(m, 12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = 0
	*J(p.Add(a, u(o))) = 0
	h = Q
x:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = bl
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = bn
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = bo
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if ar != s {
		goto y
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if q == 0 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 140, 4)))
	Fn9058(m, as)
	a = m.M
	R = 0
	*I(p.Add(a, v(u(q))+140)) = R
	S = *I(p.Add(a, v(u(q))+76))
	if S == R {
		goto z
	}
	Fn54401(m, S, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
z:
	Fn9058(m, q)
	a = m.M
f:
	T = h + 32
	w = *I(p.Add(a, v(u(d))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if T != av {
		h = T
		goto x
	}
	C = *I(p.Add(a, u(w)))
	if C == 0 {
		goto A
	}
	*I(p.Add(a, v(u(w))+4)) = C
	Fn9058(m, C)
	a = m.M
A:
	Fn9058(m, w)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = o
	goto c
y:
	Fn54402(m, o, c+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
e:
	a1 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn56864(m, Z+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, a4+64)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		{
			m.ExcTag = u(a1)
			m.ExcVals[0] = v(br)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, c, f, g, l, n, o, K, ao, ap, L, aq, ar, as, N, y i
	var at, q, z, au, av, aw, ax, ay, az, aA, aB, aC, d, r, O, P i
	var Q, aD, aE, aF, R, s, aG, aH, aI, t, A, aJ, S, aK, aL, C i
	var e, T, aM, aN, aO, D, aP, U, w, V, W, X, aQ, aR, aS, Y i
	var aT, Z, aU, aa, E, F, aV, aW, aX, x, ab, ac, ad, ae, aY, aZ i
	var G, a0, a1, a2, a3, a4, af, ag, a5, ah, ai, a6, a7, a8, a9, ba i
	var bb, bc, aj, bd, be, bf i
	var bg, bh, bi, ak, al, bj, bk, am j
	_, _ = aq, a2
	an = m.G0
	c = an - 128
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 24
	l = 65280
	n = 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = o<<(uint(g)%32) | o&l<<(uint(n)%32) | (i(u(o)>>(uint(n)%32))&l | i(u(o)>>(uint(g)%32)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	L = i(u(ap)>>1) & 15
	if L != 0 {
		goto g
	}
	bg = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = bg
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	*I(p.Add(a, v(u(c))+116)) = K
	*I(p.Add(a, v(u(c))+112)) = f<<(uint(g)%32) | f&l<<(uint(n)%32) | (i(u(f)>>(uint(n)%32))&l | i(u(f)>>(uint(g)%32)))
	*I(p.Add(a, v(u(c))+108)) = l1
	*I(p.Add(a, v(u(c))+104)) = l0
	*I(p.Add(a, v(u(c))+52)) = 353
	*I(p.Add(a, v(u(c))+48)) = 504256
	bh = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = bh
	z = 0
	au = Fn53750(m, c+112, c+120, 2, z, z, c+24, l0, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+100)) = au
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 8)))
	Fn56710(m, c+100, bi)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(c))+100))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 184, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 4)))
	aA = *I(p.Add(a, v(u(c))+104))
	Fn57541(m, ay+50, az, 4, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+100))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 184, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	O = 24
	P = 65280
	Q = 8
	if r<<(uint(O)%32)|r&P<<(uint(Q)%32)|(i(u(r)>>(uint(Q)%32))&P|i(u(r)>>(uint(O)%32))) == -1 {
		goto i
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 73, 1))))
	if u(aD<<8|aE) <= 37 {
		goto j
	}
i:
	aF = *I(p.Add(a, k[50]))
	R = d + 68
	if u((aF+-1)&R) <= 37 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aG = *I(p.Add(a, v(u(l1))+20))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 1))))
	if aH&32 == 0 {
		goto l
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	C = aI
d:
	if s == C {
		goto b
	}
	e = s
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(c))+84)) = T
	aM = *I(p.Add(a, v(u(l1))+20))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 1))))
	if aN&32 != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+84)) = T + -768
n:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))))
	D = 8
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 73, 1))))
	U = aO<<(uint(D)%32) | aP
	w = *I(p.Add(a, v(u(d))+68))
	V = 24
	W = 65280
	X = w<<(uint(V)%32) | w&W<<(uint(D)%32) | (i(u(w)>>(uint(D)%32))&W | i(u(w)>>(uint(V)%32)))
	if X == -1 {
		goto e
	}
	if 37 < u(U) {
		goto e
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = i(512) << (uint(L) % 32) & 130048
	aq = 0
	ar = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	N = (ar | as<<16) & 131071
	if N != 0 {
		goto o
	}
	y = 147456
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 2))) = h(y)
	at = i(u(y) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 126, 1))) = b(at)
	goto h
o:
	y = N | 131072
	goto p
a:
	return 0
q:
	Fn56774(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 128
	return 10
k:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if s == t {
		C = t
		goto d
	}
	A = s
s:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(aJ) <= 767 {
		goto b
	}
	S = A + 20
	if S == t {
		C = t
		goto d
	}
	A = S
	goto s
e:
	aR = *I(p.Add(a, k[50]))
	if u((aR+-1)&R) <= 37 {
		goto r
	}
	ak = base.I64_extend_i32_u(U)<<32 | base.I64_extend_i32_u(X)
	*J(p.Add(a, v(u(c))+72)) = ak
	*J(p.Add(a, v(u(c))+16)) = ak
	Fn56771(m, c+48, l1, c+16, c+84, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+88)) = al
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+68)) = Y
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(c))+64)) = aT
	Z = 0
	*I(p.Add(a, v(u(c))+60)) = Z
	*I(p.Add(a, v(u(c))+56)) = l1
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+48)) = Z
	if base.I32_wrap_i64(al) == -1 {
		goto c
	}
	if Y == 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(c))+84))
	aa = -1
	E = 8
	F = aU
t:
	aV = Fn56766(m, c+48, c+88)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+48))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	ab = 24
	ac = 65280
	ad = 8
	ae = x<<(uint(ab)%32) | x&ac<<(uint(ad)%32) | (i(u(x)>>(uint(ad)%32))&ac | i(u(x)>>(uint(ab)%32)))
	if ae != K {
		goto u
	}
	*I(p.Add(a, v(u(c))+100)) = aV
	Fn56733(m, c+100, F, c+64, c+68, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	af = aa + 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, u(ag)))
	if u((a5-ah)>>4) <= u(af) {
		goto q
	}
	ai = ah + E
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(ai+-8)), 0, 8)))
	Fn56713(m, c+48, bk)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+48))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a9 = *I(p.Add(a, v(u(c))+52))
	Fn57541(m, a7+44, a8, 4, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn56719(m, c+32, c+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	am = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+88)) = am
	if base.I32_wrap_i64(am) == -1 {
		goto c
	}
	bc = *I(p.Add(a, v(u(c))+68))
	if bc != 0 {
		aa = af
		E = E + 16
		F = 0
		goto t
	}
c:
	aj = e + 20
	bd = *I(p.Add(a, v(u(q))+4))
	if aj != bd {
		e = aj
		goto m
	}
	goto b
u:
	aZ = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+36)) = 353
	*I(p.Add(a, v(u(c))+32)) = 504256
	bj = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bj
	G = 0
	a0 = Fn53750(m, c+112, c+120, 2, G, G, c+8, aZ, G)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+100)) = a0
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+36)) = l0
	a2 = Fn56757(m, c+32, ae)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn56753(m, c+32, F, c+64, c+68, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn57246(m *base.Module, l0 int32) {
	a := m.M
	var aw, c, ax, e, R, ay, f, az, aA, S, r, T, s, t, aB, w i
	var aC, aD, l, x, aE, aF, U, b, n, W, y, aG, g, X, Y, aH i
	var aI, aJ, aK, aL, aM, Z, aa, z, ab, ac, A, ad, C, D, aN, E i
	var ae, af, F, aO, aP, ag, ah, ai, o, aj, G, ak, H, K, aQ, L i
	var aR, aS, aT, aU, al, am, q, N, aV, h, an, ao, aW, ap, aX, aY i
	var aZ, a0, a1, a2, a3, aq, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, ar, bh, bi, bj, bk, bl, bm, bn, bo, O, bp, P i
	var bq, Q, br, bs, bt, bu, bv, as, at, bw, au, av, bx, by j
	_, _ = aG, aV
	aw = m.G0
	c = aw - 16
	m.G0 = c
	ax = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ax == 1 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	e = l0 + 1656
	R = l0 + 1648
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1652, 4)))
	f = ay
f:
	if f == e {
		goto l
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if az != 1 {
		goto m
	}
	Fn53938(m, c+4, f+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
m:
	S = *I(p.Add(a, v(u(f))+4))
	if S == 0 {
		goto n
	}
	r = S
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if T != 0 {
		r = T
		goto o
	}
	f = r
	goto f
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *I(p.Add(a, v(u(c))+4))
	if P == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+8)) = P
	Fn9058(m, P)
	a = m.M
p:
	m.G0 = c + 16
	return
k:
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bo = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if O == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = O
	Fn9058(m, O)
	a = m.M
r:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
q:
	return
l:
	w = l0 + 1632
	aC = *I(p.Add(a, v(u(c))+8))
	aD = *I(p.Add(a, v(u(c))+4))
	l = aD
	x = 0
s:
	if l == aC {
		goto g
	}
	aE = i(*B(p.Add(a, k[51])))
	if aE != 1 {
		goto t
	}
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
n:
	s = f
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if base.B2i32(s == aB) == 0 {
		s = t
		goto u
	}
	f = t
	goto f
h:
	Fn57244(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
g:
	if x&1 == 0 {
		goto c
	}
	goto h
t:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if U == 0 {
		goto i
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = U
	W = e
v:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aG = base.B2i32(u(y) < u(b))
	if u(y) < u(b) {
		goto w
	}
	g = n
x:
	if u(y) < u(b) {
		goto y
	}
	X = 0
z:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n+X)), 0, 4)))
	if Y != 0 {
		n = Y
		W = g
		goto v
	}
	if g == e {
		goto i
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(aH) <= u(b) {
		goto A
	}
i:
	Fn58989(m, 1470454, 507661, 984)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
A:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	if aJ != 0 {
		goto B
	}
	Fn58989(m, 475431, 507661, 985)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	g = W
	goto x
y:
	X = 4
	goto z
B:
	Fn57236(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 8)))
	Q = Fn57209(m, bq)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, v(u(l0))+1652))
	if aa == e {
		af = Z
		goto C
	}
	z = aa
	ab = Z
D:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ac == 0 {
		goto E
	}
	A = ac
F:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ad != 0 {
		A = ad
		goto F
	}
	E = A
G:
	ae = ab + 1
	if E != e {
		z = E
		ab = ae
		goto D
	}
	af = ae
C:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	F = *I(p.Add(a, v(u(l0))+1664))
	if u(F+af) < 33 {
		ag = F
		goto H
	}
	if F != 0 {
		goto d
	}
	bs = *J(p.Add(a, v(u(l0))+1728))
	bt = Fn57209(m, bs)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	bv = *J(p.Add(a, v(u(l0))+1136))
	if v(bu+(base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i64_u(bt), d(0.1))))+511)&-512) < v(bv) {
		goto d
	}
	aP = *I(p.Add(a, v(u(l0))+1664))
	ag = aP
H:
	as = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	ai = l0 + 1656
	if ah == ai {
		av = as
		goto I
	}
	at = as
	o = ah
J:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if aj == 0 {
		goto K
	}
	G = aj
L:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ak != 0 {
		G = ak
		goto L
	}
	L = G
M:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	au = bw + at
	if L != ai {
		at = au
		o = L
		goto J
	}
	av = au
I:
	bx = *J(p.Add(a, v(u(l0))+1720))
	if v(bx) < v(Q-br+av+Q*base.I64_extend_i32_u(ag)) {
		goto d
	}
	aR = i(*B(p.Add(a, k[51])))
	if aR != 1 {
		goto N
	}
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
E:
	C = z
O:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aN {
		C = D
		goto O
	}
	E = D
	goto G
e:
	l = l + 4
	x = 1
	goto s
d:
	bd = i(*B(p.Add(a, k[51])))
	if bd != 1 {
		goto P
	}
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
K:
	H = o
Q:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != aQ {
		H = K
		goto Q
	}
	L = K
	goto M
N:
	aT = *I(p.Add(a, v(u(l0))+1660))
	if aT != 0 {
		goto R
	}
	Fn58989(m, 1464681, 507661, 954)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
R:
	al = *I(p.Add(a, u(e)))
	if al == 0 {
		goto j
	}
	am = e
	q = al
S:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aV = base.B2i32(u(N) < u(b))
	if u(N) < u(b) {
		goto T
	}
	h = q
U:
	if u(N) < u(b) {
		goto V
	}
	an = 0
W:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q+an)), 0, 4)))
	if ao != 0 {
		am = h
		q = ao
		goto S
	}
	if h == e {
		goto j
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if u(aW) <= u(b) {
		ap = h
		goto X
	}
j:
	ap = e
X:
	aX = *I(p.Add(a, v(u(l0))+1652))
	if ap == aX {
		goto Y
	}
	Fn58989(m, 1467596, 507661, 957)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
T:
	h = am
	goto U
V:
	an = 4
	goto W
Y:
	aZ = Fn57299(m, w, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 10 {
		goto Z
	}
	Fn57236(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+1108))
	a3 = *I(p.Add(a, v(u(l0))+1664))
	aq = Fn57248(m, a2, a3+1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn57296(m, w, b, aq)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 10 {
		goto aa
	}
	Fn58989(m, 795263, 507661, 969)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
Z:
	if x&1 != 0 {
		goto h
	}
	goto c
aa:
	a8 = Fn57306(m, w, aq, Q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 10 {
		goto ab
	}
	Fn58989(m, 795263, 507661, 974)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
ab:
	bb = *I(p.Add(a, v(u(l0))+1664))
	*I(p.Add(a, v(u(l0))+1664)) = bb + 1
	Fn57222(m, R, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
P:
	bf = *I(p.Add(a, v(u(l0))+1660))
	if bf != 0 {
		goto ac
	}
	Fn58989(m, 1464681, 507661, 945)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
ac:
	ar = *I(p.Add(a, v(u(l0))+1652))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 28, 4)))
	if bh == b {
		goto ad
	}
	Fn58989(m, 456187, 507661, 946)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
ad:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 1))))
	if bj != 0 {
		goto ae
	}
	Fn58989(m, 475448, 507661, 947)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
ae:
	bl = Fn57249(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 10 {
		goto g
	}
	goto e
	goto e
}
func Fn60188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, a2, c, ac, ad, k, a3, S, a4, a5, ae, a6, a7, af, a8, a9 i
	var ba, D, bb, ag, ah, ai, E, bc, F, bd, G, be, bf, aj, ak, al i
	var K, bg, bh, l, am, U, an, bi, n, bj, q, r, ao, V, W, ap i
	var L, d, bk, aq, bl, bm, bn, s, t, ar, as, f, N, at, bo, au i
	var bp, bq, X, av, aw, ax, ay, br, az, bs, bt, w, o, aA, aB, aC i
	var aD, bu, aE, aF, aG, bv, bw, x, aH, bx, by, aI, Y, Z, aJ, bz i
	var bA, bB, bC, aK, e, bD, aL, bE, bF, bG, y, z, aM, aN, g, O i
	var aO, bH, aP, bI, bJ, aa, aQ, aR, aS, aT, bK, aU, bL, bM, A, C i
	var bN, bO, aV, bP, bQ, bR, P, aW, aX, bS, aY, bT, bU, bV, bW, bX i
	var bY, bZ, aZ, a0, a1, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd i
	var ab, Q, ce, cf, cg j
	_, _, _, _, _, _, _, _, _, _, _, _ = a6, bv, bx, bB, bV, bY, b0, b2, b5, b8, ca, cc
	R = 0
	a2 = m.G0
	c = a2 - 400
	m.G0 = c
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 4))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8))) = ab
	*B(p.Add(a, v(u(c))+268)) = b(R)
	*J(p.Add(a, v(u(c))+260)) = 4294967321
	*I(p.Add(a, v(u(c))+256)) = c + 300
	ac = 11514844
	*I(p.Add(a, v(u(c))+252)) = ac
	ad = 11514704
	*I(p.Add(a, v(u(c))+248)) = ad
	k = Fn60239(m, c+248, l0, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if l1 != 0 {
		goto l
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if S == 0 {
		goto l
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if a4 == 0 {
		goto l
	}
	Fn60623(m, S)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto f
	}
l:
	Q = 0
	*J(p.Add(a, v(u(c))+240)) = Q
	*I(p.Add(a, v(u(c))+236)) = 24840
	*I(p.Add(a, v(u(c))+232)) = 24841
	*I(p.Add(a, v(u(c))+228)) = 24842
	*I(p.Add(a, v(u(c))+224)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = 4785074604081152
	*J(p.Add(a, v(u(c))+96)) = Q
	ae = 0
	*B(p.Add(a, v(u(c))+92)) = b(ae)
	*J(p.Add(a, v(u(c))+84)) = 4294967321
	*I(p.Add(a, v(u(c))+80)) = c + 124
	*I(p.Add(a, v(u(c))+76)) = ac
	*I(p.Add(a, v(u(c))+72)) = ad
	a6 = Fn60234(m, c+72, ae, 1114111)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	af = Fn60192(m, l0, c+72)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	ba = base.I32_div_s(a9, i(2))
	D = 0
u:
	if ba <= D {
		goto v
	}
	bb = *I(p.Add(a, v(u(af))+8))
	ag = bb + D<<3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+4)), 0, 4)))
	if l1 == 0 {
		goto w
	}
	E = ah
x:
	if ai <= E {
		goto p
	}
	Fn59887(m, E, c+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	E = E + 1
	goto x
c:
	return
y:
	ca = Fn60245(m, c+72)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	cc = Fn60245(m, k)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto c
	}
	m.G0 = c + 400
	return
f:
	b7 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = Fn60245(m, k)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto c
b:
	b4 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = Fn60245(m, c+72)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto f
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto f
v:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if G == 0 {
		goto m
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if be == 0 {
		goto m
	}
	bf = 2
	*H(p.Add(a, v(u(c))+12)) = h(bf)
	*I(p.Add(a, v(u(c))+8)) = 11515044
	aj = *I(p.Add(a, v(u(G))+4))
	if aj < 1 {
		goto q
	}
	ak = aj
	al = G
	K = 0
z:
	if ak <= K {
		l = 0
		goto A
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+K<<2)), 0, 4)))
	l = bh
A:
	if l1 == 0 {
		goto B
	}
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))))
	U = base.I32_extend16_s(am)
	an = 0
	if am&17 != 0 {
		n = an
		goto r
	}
	if U&2 == 0 {
		goto C
	}
	n = l + 6
r:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if U < 0 {
		goto D
	}
	q = U >> 5
E:
	r = an
F:
	if q <= r {
		goto g
	}
	ao = 1
	V = r + ao
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+r<<(uint(ao)%32))), 0, 2))))
	if W&64512 != 55296 {
		goto n
	}
	if V == q {
		goto n
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+V<<1)), 0, 2))))
	if ap&64512 != 56320 {
		goto n
	}
	L = r + 2
	d = W<<10 + ap + -56613888
G:
	if 55295 < u(d) {
		goto H
	}
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&268435454)), 11302144, 2))))
	s = bk<<2 + d&31
h:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s<<1)), 11302144, 2))))
	if t&8 != 0 {
		goto I
	}
	if t&2 == 0 {
		w = d
		goto d
	}
	o = d + base.I32_extend16_s(t)>>7
i:
	if o == d {
		r = L
		goto F
	}
	aA = i(*H(p.Add(a, v(u(c))+12)))
	if aA&1 == 0 {
		aC = aA
		goto J
	}
	aB = 2
	*H(p.Add(a, v(u(c))+12)) = h(aB)
	aC = aB
J:
	aD = 0
	bu = *I(p.Add(a, v(u(c))+16))
	aE = base.I32_extend16_s(aC)
	if aE < aD {
		goto K
	}
	aF = aE >> 5
L:
	if u(d) < 65536 {
		goto M
	}
	aG = -2
N:
	bv = Fn60381(m, c+8, aD, aF, n, 0, aG+L)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = L
	aH = o
O:
	bx = Fn60361(m, c+8, aH)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if x == q {
		goto P
	}
	aI = 1
	Y = x + aI
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+x<<(uint(aI)%32))), 0, 2))))
	if Z&64512 != 55296 {
		goto o
	}
	if Y == q {
		goto o
	}
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+Y<<1)), 0, 2))))
	if aJ&64512 != 56320 {
		goto o
	}
	aK = x + 2
	e = Z<<10 + aJ + -56613888
Q:
	if 55295 < u(e) {
		goto R
	}
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>4)&268435454)), 11302144, 2))))
	y = bD<<2 + e&31
j:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<1)), 11302144, 2))))
	if z&8 != 0 {
		goto S
	}
	if z&2 == 0 {
		A = e
		goto e
	}
	C = e + base.I32_extend16_s(z)>>7
k:
	x = aK
	aH = C
	goto O
p:
	D = D + 1
	goto u
w:
	F = ah
T:
	if ai <= F {
		goto p
	}
	Fn59886(m, F, c+224)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	F = F + 1
	goto T
m:
	b2 = Fn60239(m, l0, k, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	goto y
q:
	b0 = Fn60353(m, c+8)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto m
g:
	aZ = K + 1
	a0 = *I(p.Add(a, v(u(l0))+44))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if aZ < a1 {
		ak = a1
		al = a0
		K = aZ
		goto z
	}
	goto q
a:
	bX = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = Fn60353(m, c+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
B:
	bN = Fn60348(m, c+8, l, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aV = 0
	bP = Fn60337(m, bN, 1, aV, aV, 24373)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(c))+24))
	P = i(*T(p.Add(a, v(u(c))+12)))
	if P&2 != 0 {
		goto U
	}
	aW = bR
V:
	if P&17 != 0 {
		goto W
	}
	aX = aW
X:
	bS = *I(p.Add(a, v(u(c))+16))
	if P < 0 {
		goto Y
	}
	aY = P >> 5
Z:
	bT = Fn59888(m, aX, aY, c+224)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto g
	}
	bV = Fn60275(m, k, bP)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto g
C:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = bi
	goto r
D:
	q = bj
	goto E
n:
	L = V
	d = W
	goto G
H:
	if 65535 < u(d) {
		goto aa
	}
	if u(d) < 56320 {
		goto ab
	}
	aq = 0
ac:
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(d)>>4)&268435454)), 11302144, 2))))
	s = bl<<2 + d&31
	goto h
aa:
	if u(d) <= 1114111 {
		goto ad
	}
	s = 3596
	goto h
ab:
	aq = 640
	goto ac
ad:
	if !(u(d) <= 919551) {
		s = 13368
		goto h
	}
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>10)&4194302)), 11306304, 2))))
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&126+bm<<1)), 11302144, 2))))
	s = bn<<2 + d&31
	goto h
ae:
	o = 105
	goto i
d:
	o = w
	goto i
I:
	ar = i(u(t)>>3) & 8190
	as = i(*T(p.Add(a, base.MemoryEA(m, v(u(ar)), 11298048, 2))))
	if -1 < as {
		goto af
	}
	if d == 73 {
		goto ae
	}
	if d == 304 {
		w = d
		goto d
	}
af:
	f = as & 65535
	if f&512 != 0 {
		w = d
		goto d
	}
	N = ar + 11298050
	if t&2 == 0 {
		goto s
	}
	if f&16 == 0 {
		goto s
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&15)), 11296144, 1))))
	if f&256 != 0 {
		goto ag
	}
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+at<<1)), 0, 2))))
	X = bo
ah:
	if f&1024 != 0 {
		goto ai
	}
	av = X
aj:
	o = av + d
	goto i
s:
	if f&2 == 0 {
		goto ak
	}
	aw = 1
al:
	ax = -1
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(ax<<(uint(aw)%32))^j(ax))&f)), 11296144, 1))))
	if f&256 != 0 {
		goto am
	}
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+ay<<1)), 0, 2))))
	o = br
	goto i
ag:
	au = N + at<<2
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 2, 2))))
	X = bp<<16 | bq
	goto ah
ai:
	av = 0 - X
	goto aj
ak:
	if f&1 == 0 {
		w = d
		goto d
	}
	aw = 0
	goto al
am:
	az = N + ay<<2
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 2, 2))))
	w = bs<<16 | bt
	goto d
K:
	aF = bu
	goto L
M:
	aG = -1
	goto N
o:
	aK = Y
	e = Z
	goto Q
P:
	bz = Fn60285(m, k, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn60275(m, bz, c+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto g
R:
	if 65535 < u(e) {
		goto an
	}
	if u(e) < 56320 {
		goto ao
	}
	aL = 0
ap:
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(e)>>4)&268435454)), 11302144, 2))))
	y = bE<<2 + e&31
	goto j
an:
	if u(e) <= 1114111 {
		goto aq
	}
	y = 3596
	goto j
ao:
	aL = 640
	goto ap
aq:
	if !(u(e) <= 919551) {
		y = 13368
		goto j
	}
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>10)&4194302)), 11306304, 2))))
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>4)&126+bF<<1)), 11302144, 2))))
	y = bG<<2 + e&31
	goto j
ar:
	C = 105
	goto k
e:
	C = A
	goto k
S:
	aM = i(u(z)>>3) & 8190
	aN = i(*T(p.Add(a, base.MemoryEA(m, v(u(aM)), 11298048, 2))))
	if -1 < aN {
		goto as
	}
	if e == 73 {
		goto ar
	}
	if e == 304 {
		A = e
		goto e
	}
as:
	g = aN & 65535
	if g&512 != 0 {
		A = e
		goto e
	}
	O = aM + 11298050
	if z&2 == 0 {
		goto t
	}
	if g&16 == 0 {
		goto t
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g&15)), 11296144, 1))))
	if g&256 != 0 {
		goto at
	}
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+aO<<1)), 0, 2))))
	aa = bH
au:
	if g&1024 != 0 {
		goto av
	}
	aQ = aa
aw:
	C = aQ + e
	goto k
t:
	if g&2 == 0 {
		goto ax
	}
	aR = 1
ay:
	aS = -1
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(aS<<(uint(aR)%32))^j(aS))&g)), 11296144, 1))))
	if g&256 != 0 {
		goto az
	}
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+aT<<1)), 0, 2))))
	C = bK
	goto k
at:
	aP = O + aO<<2
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 2, 2))))
	aa = bI<<16 | bJ
	goto au
av:
	aQ = 0 - aa
	goto aw
ax:
	if g&1 == 0 {
		A = e
		goto e
	}
	aR = 0
	goto ay
az:
	aU = O + aT<<2
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 2))))
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 2, 2))))
	A = bL<<16 | bM
	goto e
U:
	aW = c + 14
	goto V
W:
	aX = 0
	goto X
Y:
	aY = bS
	goto Z
}
func Fn60238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var d, e, f i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	d = 0
	*B(p.Add(a, v(u(l0))+20)) = b(d)
	*J(p.Add(a, v(u(l0))+12)) = 4294967321
	*I(p.Add(a, v(u(l0))+8)) = l0 + 52
	*I(p.Add(a, v(u(l0))+4)) = 11514844
	*I(p.Add(a, u(l0))) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 4))) = d
	e = Fn60239(m, l0, l1, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn60239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, D, E, F, G, H, K, L, N, O, n, o, P, Q, R i
	var c, S, T, U, e, V, q, r, s, t, g, W, w, X, Y, Z i
	var aa, x, y, ab, ac, ad, ae, af, h, ag, ah, ai, l, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, f, aw, z, ax, ay, A i
	var az, aA i
	var aB j
	C = m.G0
	d = C - 16
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if D|E != 0 {
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if F&1 == 0 {
		goto h
	}
	G = Fn60243(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 1))) = b(K)
b:
	m.G0 = d + 16
	return l0
h:
	L = *I(p.Add(a, v(u(l1))+16))
	N = Fn60235(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = n
	o = n << 2
	if o == 0 {
		goto i
	}
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, P, Q, o)
i:
	if l2 != 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if R == 0 {
		goto e
	}
	c = Fn60392(m, 856)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11514932
	T = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 852, 4))) = T
	U = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(c))+848)) = U
	e = *I(p.Add(a, v(u(l1))+24))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 1))))
	*B(p.Add(a, v(u(c))+260)) = b(V)
	q = 4
	base.MemoryCopy(m, c+q, e+q, i(256))
	r = 264
	base.MemoryCopy(m, c+r, e+r, i(256))
	s = 520
	base.MemoryCopy(m, c+s, e+s, i(256))
	t = 776
	base.MemoryCopy(m, c+t, e+t, i(72))
	*I(p.Add(a, v(u(l0))+24)) = c
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if g == 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if W == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	w = *I(p.Add(a, v(u(l0))+44))
	if w != 0 {
		x = g
		y = w
		goto k
	}
	X = Fn60241(m, l0, d+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto l
	}
	Z = *I(p.Add(a, v(u(l1))+44))
	aa = *I(p.Add(a, v(u(l0))+44))
	x = Z
	y = aa
k:
	Fn60625(m, y, x, 24854, d+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+12))
	if ac <= 0 {
		goto c
	}
l:
	ad = Fn60243(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 1))) = b(af)
		goto b
	}
a:
	return 0
d:
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto m
	}
	if f == 11206224 {
		goto g
	}
	aw = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if z == aw {
		goto n
	}
	ax = *I(p.Add(a, k[52]))
	m.T0[z].(func(*base.Module, i, i))(m, ax, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	*J(p.Add(a, v(u(l0))+36)) = 0
m:
	A = *I(p.Add(a, v(u(l1))+36))
	if A == 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(l1))+40))
	Fn60244(m, l0, A, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, v(u(l0))+48)) = am
	goto d
p:
	*I(p.Add(a, v(u(l0))+48)) = 0
	at = Fn60243(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 1))) = b(av)
	goto b
j:
	*I(p.Add(a, v(u(l0))+24)) = 0
	aq = Fn60243(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 1))) = b(as)
	goto b
c:
	if l2 != 0 {
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if ai == 0 {
		goto d
	}
	l = Fn60392(m, 320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l == 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(l1))+48))
	al = *I(p.Add(a, v(u(l0))+44))
	am = Fn60327(m, l, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto q
	}
	goto o
f:
	h = *I(p.Add(a, v(u(l0))+44))
	if h == 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if ag == 0 {
		goto c
	}
	Fn60623(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
q:
	ao = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
n:
	Fn9058(m, f)
	a = m.M
	goto g
}
func Fn60249(m *base.Module, l0 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = d
	b = m.G0
	a = Fn60392(m, 152)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn60238(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	f = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn60327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, C, h, k, l, D, n, E, o, q, F, G, H, K, r, s i
	var t, w, c, x, L, y, N, O, P, Q, R, S, T, U, d, f i
	var z, A, V i
	var g, W, X j
	_ = R
	e = 0
	C = m.G0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = g
	*B(p.Add(a, v(u(l0))+24)) = b(e)
	*J(p.Add(a, v(u(l0))+16)) = 4294967321
	*I(p.Add(a, v(u(l0))+12)) = l0 + 56
	*I(p.Add(a, v(u(l0))+8)) = 11514844
	*I(p.Add(a, v(u(l0))+4)) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = e
	h = 4
	k = l1 + h
	l = Fn60239(m, l0+h, k, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = n
	*J(p.Add(a, v(u(l0))+164)) = 0
	*I(p.Add(a, v(u(l0))+160)) = l2
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))) = b(E)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	*I(p.Add(a, v(u(l0))+176)) = o
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 8)))
	*J(p.Add(a, v(u(l0))+180)) = W
	q = *I(p.Add(a, v(u(l1))+156))
	if q == k {
		r = l2
		s = o
		t = l
		goto e
	}
	F = Fn60249(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+176))
	K = *I(p.Add(a, v(u(l0))+160))
	r = K
	s = H
	t = F
e:
	*I(p.Add(a, v(u(l0))+156)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	c = w<<3 + s
	if 128 < c {
		goto f
	}
	x = l0 + 192
	*I(p.Add(a, v(u(l0))+164)) = x
	f = x
g:
	z = w << 2
	A = f + z
	*I(p.Add(a, v(u(l0))+168)) = A
	*I(p.Add(a, v(u(l0))+172)) = A + z
	if c == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(l1))+164))
	base.MemoryCopy(m, f, V, c)
	return l0
a:
	return 0
c:
	return l0
d:
	*I(p.Add(a, v(u(l0))+164)) = d
	if d != 0 {
		f = d
		goto g
	}
	*J(p.Add(a, v(u(l0))+180)) = 0
	goto c
h:
	T = Fn9055(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto d
b:
	Q = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = C
	R = Fn60245(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
f:
	L = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if y == L {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	O = m.T0[y].(func(*base.Module, i, i) i)(m, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = O
	goto d
}
func Fn61062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var aG, aH, ag, ah, aI, aJ, ai, aj, l, y, ak, n, c, al, am, aK i
	var aL, aM, aN, e, an, aO, k, ao, g, R, ap, aP, aQ, aR, S, aS i
	var z, J, K, aT, aU, aV, aW, aq, L, aX, T, N, A, O, aY, aZ i
	var a0, a1, U, q, ar, a2, as, V, at, au, av, a3, a4, W, X, C i
	var a5, a6, a7, a8, Y, r, aw, a9, ax, Z, ay, ba, bb, bc, bd, be i
	var x, aa, E, bf, bg, bh, bi, ab, o, bj, bk, az, P, ac, aA, ad i
	var ae, bl, aB, aC, bm, bn, bo, bp, Q, G, bq, br, bs, s, t, w i
	var aD, af, bt i
	var aE f
	var aF d
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 412, 4)))
	ag = aH + l1*68
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 6, 2))))
	if ah&1024 == 0 {
		goto k
	}
	aI = Fn61248(m, l0, l1, l2, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return aI
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 1))))
	if aj == 0 {
		af = l2
		goto l
	}
	l = ai
	y = l2
	ak = aj
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 2))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 21, 1))))
	if al != 0 {
		goto n
	}
	e = y
o:
	if ah&128 != 0 {
		k = c
		goto e
	}
	if n == 0 {
		k = c
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	if u(an) < 2 {
		k = c
		goto e
	}
	aO = base.I32_div_u_s(c, an)
	k = aO
e:
	ao = *I(p.Add(a, v(u(l))+4))
	g = l3 + ao
	R = ak & 255
	if R != 19 {
		goto p
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))))
	if ap == 0 {
		z = c
		J = e
		goto q
	}
	aP = i(*H(p.Add(a, v(u(l))+12)))
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3+aP)), 0, 2))))
	aR = i(*B(p.Add(a, v(u(l))+22)))
	S = -1
	aS = i(u(aQ)>>(uint(aR)%32)) & i(j(S<<(uint(ap)%32))^j(S))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aS)
	z = c + S
	J = e + 1
q:
	if z == 0 {
		s = z
		t = J
		goto b
	}
	base.MemoryCopy(m, J, g, z)
	s = z
	t = J
b:
	w = t + s
c:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 1))))
	if aD != 0 {
		l = l + 28
		y = w
		ak = aD
		goto m
	}
	af = w
l:
	Fn61159(m, l0, af, l4)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		return af - l2
	}
a:
	return 0
f:
	base.MemoryFill(m, e, i(0), c)
	s = c
	t = e
	goto b
r:
	if u(c) <= u(k) {
		Q = k
		goto s
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i, i, i) i)(m, n, g, g+c, k)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Q = bo
s:
	if u(Q) < u(c) {
		goto t
	}
	G = c
u:
	if G == 0 {
		goto v
	}
	base.MemoryCopy(m, e, g, G)
v:
	if u(c) <= u(Q) {
		s = c
		t = e
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 72, 4)))
	m.T0[br].(func(*base.Module, i, i, i, i))(m, n, e+G, c-G, 32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	s = c
	t = e
	goto b
w:
	ad = c
	ae = e
x:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-1+ao+ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(bl)
	aB = ae + 1
	aC = ad + -1
	if aC != 0 {
		ad = aC
		ae = aB
		goto x
	}
	w = aB
	goto c
g:
	w = aA
	goto c
n:
	am = y + 1
	aK = *I(p.Add(a, v(u(l))+8))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+aK)), 0, 1))))
	if aL&al != 0 {
		aM = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aM)
		aA = am
		goto g
	}
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aN)
	e = am
	goto o
p:
	K = i(*H(p.Add(a, v(u(l))+14)))
	if K&1 == 0 {
		goto y
	}
	if R == 7 {
		goto z
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, n, g, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	A = aV
	O = g
A:
	if u(A) <= u(k) {
		U = k
		goto B
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, n, O, O+A, k)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	U = a0
B:
	if u(A) < u(U) {
		goto C
	}
	q = U
D:
	if 255 <= u(q) {
		goto E
	}
	as = q
	V = e + 1
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(as)
	if q == 0 {
		goto G
	}
	base.MemoryCopy(m, V, O, q)
G:
	w = V + q
	goto c
y:
	if K&8 == 0 {
		goto H
	}
	at = 1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 1))))
	if au == at {
		goto I
	}
	av = 2
J:
	if au != 1 {
		goto K
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	W = a3
L:
	X = g + av
	if u(W) < u(c) {
		goto M
	}
	C = c
N:
	if u(C) <= u(k) {
		Y = k
		goto O
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i, i, i) i)(m, n, X, X+C, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Y = a7
O:
	if u(C) < u(Y) {
		goto P
	}
	r = Y
Q:
	if 255 <= u(r) {
		goto R
	}
	ax = r
	Z = e + 1
S:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ax)
	if r == 0 {
		goto T
	}
	base.MemoryCopy(m, Z, X, r)
T:
	w = Z + r
	goto c
z:
	aq = g + c
	if c == 0 {
		N = g
		goto h
	}
	L = g
U:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aX != 32 {
		N = L
		goto h
	}
	T = L + 1
	if u(T) < u(aq) {
		L = T
		goto U
	}
	N = T
h:
	A = aq - N
	O = N
	goto A
E:
	ar = 8
	a2 = q<<(uint(ar)%32) | i(u(q&65280)>>(uint(ar)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(a2)
	as = 255
	V = e + 3
	goto F
C:
	q = A
	goto D
H:
	if K&32 == 0 {
		goto V
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 22, 1))))
	switch ay + -1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	default:
		x = 0
	}
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g+ay)), 0, 4)))
	if u(x) < u(c) {
		goto aa
	}
	E = c
ab:
	if u(E) <= u(k) {
		ab = k
		goto ac
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i) i)(m, n, aa, aa+E, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ab = bh
ac:
	if u(E) < u(ab) {
		goto ad
	}
	o = ab
ae:
	if u(o) < 255 {
		goto af
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(o)
	bj = 255
	*B(p.Add(a, u(e))) = b(bj)
	bk = i(u(o) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(bk)
	P = e + 3
ag:
	if o == 0 {
		ac = P
		goto i
	}
	base.MemoryCopy(m, P, aa, o)
	ac = P
i:
	w = ac + o
	goto c
I:
	av = at
	goto J
K:
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	W = a4
	goto L
M:
	C = W
	goto N
R:
	aw = 8
	a9 = r<<(uint(aw)%32) | i(u(r&65280)>>(uint(aw)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(a9)
	ax = 255
	Z = e + 3
	goto S
P:
	r = C
	goto Q
V:
	if K&64 == 0 {
		goto r
	}
	switch R + -5 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
j:
	if c != 0 {
		goto w
	}
	aA = e
	goto g
Z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = be
	goto d
Y:
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	x = bc | bd<<16
	goto d
X:
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	x = bb
	goto d
W:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = ba
	goto d
aa:
	E = x
	goto ab
af:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	az = e + 1
	if o == 0 {
		ac = az
		goto i
	}
	P = az
	goto ag
ad:
	o = E
	goto ae
ai:
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_eq(aF, aF) != 0 {
		goto j
	}
	if c != 0 {
		goto f
	}
	s = c
	t = e
	goto b
ah:
	aE = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if base.F32_eq(aE, aE) != 0 {
		goto j
	}
	if c == 0 {
		s = c
		t = e
		goto b
	}
	goto f
t:
	G = Q
	goto u
}
func Fn63044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, d, h, s, c, ah, ai, z, aj, k, A, ak, C, e, t, al i
	var am, an, D, ao, E, F, G, ap, aq, H, ar, K, L, as, N, O i
	var l, at, P, Q, n, R, S, o, au, av, aw, q, T, ax, V, ay i
	var az, aA, aB, aC, W, X, f, aD, aE, aF, aG, w, Y, aH, aI, aJ i
	var aK, aL, aM, aN, g i
	var aO, aP, aQ, Z, aR, aS, aa, ab, ac, aT, aU, aV, aW, r, ad, x j
	var ae, aX, aY, af, aZ, a0, a1, y, a2, a3, a4, a5, a6, a7, a8, a9 j
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp j
	var bq j
	ag = m.G0
	d = ag - 16
	m.G0 = d
	h = 134
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if u(c) < u(s) {
		g = h
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if u(s+ah*192) <= u(c) {
		g = h
		goto a
	}
	ai = base.I32_rem_u_s(c-s, i(192))
	if c == 0 {
		g = h
		goto a
	}
	if ai != 0 {
		g = h
		goto a
	}
	aO = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 8))) = aP
	aQ = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+32)) = aQ
	Z = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+40)) = Z
	aR = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+48)) = aR
	aS = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(l0))+56)) = aS
	if Z != 0 {
		goto h
	}
	z = 0
	aj = m.G0
	k = aj - 16
	m.G0 = k
	A = Fn9115(m, z, 1, k+8)
	a = m.M
	if A == z {
		goto i
	}
	ak = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+28)), 0, 4))) = A
j:
	m.G0 = k + 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aV = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	r = aU*1000000000 + aV
k:
	C = l0 + 72
	ad = 0
	x = *J(p.Add(a, v(u(l1))+56))
	if x != ad {
		goto l
	}
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = ae
	y = ad
f:
	*J(p.Add(a, v(u(l0))+88)) = y
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 680, 8)))
	*J(p.Add(a, v(u(l0))+96)) = a2 * 1000000
	t = c + 24
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if al != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+64)) = t
g:
	L = 128
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t+L)), 0, 4)))
	*I(p.Add(a, v(u(l0))+68)) = as
	N = l0 + 480
	O = l1 + 484
	if N == O {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+676))
	if 191 < u(l+-1) {
		goto o
	}
	*I(p.Add(a, v(u(l0))+672)) = l
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, N, O, l)
b:
	at = i(*B(p.Add(a, v(u(l1))+88)))
	*B(p.Add(a, v(u(l0))+676)) = b(at)
	P = l0 + 680
	Q = l1 + 92
	if P == Q {
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+284))
	if 191 < u(n+-1) {
		goto p
	}
	*I(p.Add(a, v(u(l0))+872)) = n
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, P, Q, n)
c:
	R = l0 + 876
	S = l1 + 288
	if R == S {
		goto d
	}
	o = *I(p.Add(a, v(u(l1))+480))
	if 191 < u(o+-1) {
		goto q
	}
	*I(p.Add(a, v(u(l0))+1068)) = o
	if o == 0 {
		goto d
	}
	base.MemoryCopy(m, R, S, o)
d:
	au = *I(p.Add(a, v(u(l1))+72))
	av = *I(p.Add(a, v(u(l1))+76))
	Fn63355(m, au, av, l0+104, 64, l0+168)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 936, 4)))
	*I(p.Add(a, v(u(l0))+1588)) = q
	T = 0
	if q == T {
		V = T
		goto r
	}
	if q == 0 {
		goto s
	}
	base.MemoryCopy(m, l0+1072, l1+940, q)
s:
	ax = *I(p.Add(a, v(u(l0))+1588))
	V = ax
r:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 1072, 1))) = b(ay)
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+696)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1600)), 0, 1))) = b(az)
	aA = *I(p.Add(a, v(u(l1))+692))
	*I(p.Add(a, v(u(l0))+1596)) = aA
	a3 = *J(p.Add(a, v(u(l1))+700))
	*J(p.Add(a, v(u(l0))+1604)) = a3
	aB = *I(p.Add(a, v(u(l1))+688))
	*I(p.Add(a, v(u(l0))+1592)) = aB
	a4 = *J(p.Add(a, v(u(l1))+712))
	*J(p.Add(a, v(u(l0))+1616)) = a4
	a5 = *J(p.Add(a, v(u(l1))+720))
	*J(p.Add(a, v(u(l0))+1624)) = a5
	a6 = *J(p.Add(a, v(u(l1))+728))
	*J(p.Add(a, v(u(l0))+1632)) = a6
	a7 = *J(p.Add(a, v(u(l1))+736))
	*J(p.Add(a, v(u(l0))+1640)) = a7
	a8 = *J(p.Add(a, v(u(l1))+744))
	*J(p.Add(a, v(u(l0))+1648)) = a8
	a9 = *J(p.Add(a, v(u(l1))+752))
	*J(p.Add(a, v(u(l0))+1656)) = a9
	ba = *J(p.Add(a, v(u(l1))+760))
	*J(p.Add(a, v(u(l0))+1664)) = ba
	bb = *J(p.Add(a, v(u(l1))+768))
	*J(p.Add(a, v(u(l0))+1672)) = bb
	bc = *J(p.Add(a, v(u(l1))+776))
	*J(p.Add(a, v(u(l0))+1680)) = bc
	bd = *J(p.Add(a, v(u(l1))+784))
	*J(p.Add(a, v(u(l0))+1688)) = bd
	be = *J(p.Add(a, v(u(l1))+792))
	*J(p.Add(a, v(u(l0))+1696)) = be
	bf = *J(p.Add(a, v(u(l1))+800))
	*J(p.Add(a, v(u(l0))+1704)) = bf
	bg = *J(p.Add(a, v(u(l1))+808))
	*J(p.Add(a, v(u(l0))+1712)) = bg
	bh = *J(p.Add(a, v(u(l1))+816))
	*J(p.Add(a, v(u(l0))+1720)) = bh
	bi = *J(p.Add(a, v(u(l1))+824))
	*J(p.Add(a, v(u(l0))+1728)) = bi
	bj = *J(p.Add(a, v(u(l1))+832))
	*J(p.Add(a, v(u(l0))+1736)) = bj
	bk = *J(p.Add(a, v(u(l1))+840))
	*J(p.Add(a, v(u(l0))+1744)) = bk * 1000
	bl = *J(p.Add(a, v(u(l1))+848))
	*J(p.Add(a, v(u(l0))+1752)) = bl
	bm = *J(p.Add(a, v(u(l1))+856))
	*J(p.Add(a, v(u(l0))+1760)) = bm
	aC = i(*B(p.Add(a, v(u(l1))+872)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1776, 1))) = b(aC)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	X = *I(p.Add(a, v(u(l1))+888))
	if u(W) < u(X) {
		goto t
	}
	f = X
u:
	if f == 0 {
		goto v
	}
	*I(p.Add(a, v(u(l2))+4)) = f
	aD = i(*B(p.Add(a, v(u(l1))+884)))
	*B(p.Add(a, u(l2))) = b(aD)
	aE = *I(p.Add(a, v(u(l1))+924))
	*I(p.Add(a, v(u(l2))+40)) = aE
	if f == 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l2))+44))
	aG = *I(p.Add(a, v(u(l1))+928))
	base.MemoryCopy(m, aF, aG, f)
w:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1+916)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8))) = bn
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1+908)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8))) = bo
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l1+900)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = bp
	bq = *J(p.Add(a, v(u(l1))+892))
	*J(p.Add(a, v(u(l2))+8)) = bq
x:
	Y = 0
	aH = *I(p.Add(a, v(u(l1))+876))
	aI = *I(p.Add(a, v(u(l1))+880))
	aJ = *I(p.Add(a, v(u(l1))+868))
	aK = Fn52007(m, aJ, Y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	aM = i(*B(p.Add(a, v(u(l1))+864)))
	Fn63354(m, aH, aI, aK, aM, l0+172)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	g = Y
a:
	m.G0 = d + 16
	return g
h:
	aW = *J(p.Add(a, v(u(l1))+64))
	r = aW
	goto k
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	ab = 1000000000
	ac = base.I64_div_u_s(aa, ab)
	*J(p.Add(a, u(d))) = ac
	aT = aa - ac*ab
	*U(p.Add(a, v(u(d))+8)) = u(aT)
	goto j
l:
	e = *I(p.Add(a, v(u(l0))+12))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = (x - aX) * aY
	if r == 0 {
		af = 0
		*J(p.Add(a, v(u(l0))+80)) = af
		y = af
		goto f
	}
	aZ = *J(p.Add(a, u(e)))
	a0 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(l0))+80)) = (r - aZ) * a0
	a1 = *J(p.Add(a, v(u(e))+8))
	y = a1 * (r - x)
	goto f
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	an = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(an+384)), 0, 4)))
	if D != 0 {
		goto y
	}
	E = 0
z:
	F = *I(p.Add(a, v(u(c))+156))
	if u(E+-1) < u(am) {
		goto A
	}
	G = t
B:
	*I(p.Add(a, v(u(l0))+64)) = G
	if F == 0 {
		goto g
	}
	ap = *I(p.Add(a, v(u(c))+164))
	aq = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	if H != 0 {
		goto C
	}
	K = 0
D:
	if u(K+-1) < u(ap) {
		L = 136
		goto n
	}
	goto g
y:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1968, 4)))
	E = ao
	goto z
A:
	G = F
	goto B
C:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 1968, 4)))
	K = ar
	goto D
o:
	*I(p.Add(a, v(u(l0))+672)) = 0
	goto b
p:
	*I(p.Add(a, v(u(l0))+872)) = 0
	goto c
q:
	*I(p.Add(a, v(u(l0))+1068)) = 0
	goto d
e:
	return 0
v:
	w = 0
	*I(p.Add(a, v(u(l2))+40)) = w
	*I(p.Add(a, v(u(l2))+4)) = w
	*B(p.Add(a, u(l2))) = b(w)
	goto x
t:
	f = W
	goto u
}
func Fn64689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, c, aH, Q, aI, aJ, aK, R, aL, T, aM, aN, l, aO, aP, aQ i
	var W, aR, n, aS, X, Y, aT, e, z, Z, aa, aU, aV, aW, aX, ab i
	var aY, aZ, a0, a1, A, ac, a2, ad, a3, a4, a5, a6, a7, a8, a9, ae i
	var ba, bb, bc, bd, be, bf, af, bg, ag, ah, bh, bi, bj, bk, bl, ai i
	var aj, bm, bn, bo, bp, bq, br, bs, d, bt, bu, bv, g, bw, bx, by i
	var bz, bA, bB, bC, ak, al, f, r, C, s, h, bD, D, bE, am, bF i
	var E, bG, an, bH, t, bI, w, ao, ap, aq, F, ar, as, bJ, G, bK i
	var at, bL, H, bM, au, bN, x, bO, y, av, aw, ax, K, ay, az, aA i
	var bP, L, N, bQ, bR, aB, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, o, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var ch, ci, aC, cj, ck, q, cl, cm, cn, co, cp, P, cq, cr, aD, cs i
	var O i
	var aE, aF, ct, cu, cv, cw, cx, cy, cz, cA j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, a0, a6, bh, bn, bE, bG, bK, bM, bQ, b1, b9, cb, ce, cj, cq
	_ = cs
	aG = m.G0
	c = aG - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l0
	aH = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988028, 1))))
	if aH != 0 {
		goto p
	}
	Q = 0
	Fn52178(m, 3543, Q, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
q:
	O = 1
e:
	m.G0 = c + 80
	return O
h:
	cq = Fn64692(m, c+40)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto f
	}
	if aF == 0 {
		goto r
	}
	cA = *J(p.Add(a, v(u(l))+1440))
	*J(p.Add(a, v(u(l))+1440)) = cA | 262144
r:
	aD = *I(p.Add(a, v(u(c))+52))
	if aD == 0 {
		O = P
		goto e
	}
	cs = Fn9550(m, aD)
	a = m.M
	O = P
	goto e
i:
	cj = Fn64691(m, c+20)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if q == 0 {
		goto s
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn64686(m, n, cl)
	a = m.M
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn64686(m, n, cm)
	a = m.M
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 27, 1))))
	if -1 < cn {
		goto t
	}
	co = *I(p.Add(a, v(u(q))+16))
	cp = *I(p.Add(a, v(u(q))+24))
	Fn9018(m, co, cp&2147483647)
	a = m.M
t:
	Fn9018(m, q, 40)
	a = m.M
s:
	P = aC
	goto h
j:
	aC = 1
	goto i
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cd = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	if cd == 0 {
		goto u
	}
	m.ExcPending = 1
	goto c
p:
	aJ = Fn64679(m, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+60)) = 411
	*I(p.Add(a, v(u(c))+56)) = 509324
	*I(p.Add(a, v(u(c))+52)) = 23988000
	R = 23988000
	aL = i(*B(p.Add(a, base.MemoryEA(m, 23988000, 0, 1))))
	if aL&15 != 0 {
		goto v
	}
	T = 0
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if aM == T {
		goto w
	}
v:
	aN = Fn9547(m, R, 0)
	a = m.M
w:
	l = *I(p.Add(a, v(u(c))+64))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 1440, 8)))
	*J(p.Add(a, v(u(l))+1440)) = aE & -262145
	aO = 0
	*B(p.Add(a, v(u(c))+40)) = b(aO)
	aF = aE & 262144
	*I(p.Add(a, v(u(c))+44)) = c + 64
	aP = Fn64678(m, l, 11, c+48, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	if aP == 0 {
		goto x
	}
	W = 0
	Fn52178(m, 3543, W, W)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		P = 1
		goto h
	}
d:
	b8 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = Fn64692(m, c+40)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if aF == 0 {
		goto y
	}
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 1440, 8)))
	*J(p.Add(a, v(u(l))+1440)) = cy | 262144
y:
	cb = Fn12971(m, c+52)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto b
x:
	ct = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(23988048), 8))), base.Ui64(j(1))))
	n = Fn64690(m, c+28)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = n
	X = 0
	*B(p.Add(a, v(u(c))+20)) = b(X)
	Y = c + 72
	aT = *I(p.Add(a, k[48]))
	e = *I(p.Add(a, v(u(c))+48))
	z = X
z:
	if l2 <= z {
		goto A
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 304, 4)))
	if aa == 0 {
		goto B
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	aV = *I(p.Add(a, v(u(Z))+128))
	base.MemoryCopy(m, aU, aV, aa)
B:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	*I(p.Add(a, v(u(e))+168)) = aW
	aX = *I(p.Add(a, v(u(e))+48))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, j, i) i)(m, ab, ct+1, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = l1 + z<<2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a2 = *I(p.Add(a, v(u(e))+48))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a3 = Fn9478(m, ac)
	a = m.M
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 24, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i) i)(m, ad, ac, a3, aT)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(e))+4))
	a9 = *I(p.Add(a, v(u(e))+56))
	ae = Fn14820(m, a8, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ae == 0 {
		goto C
	}
	bb = *I(p.Add(a, u(A)))
	*I(p.Add(a, v(u(c))+4)) = ae
	*I(p.Add(a, u(c))) = bb
	Fn52178(m, 3544, 0, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(e))+4))
	Fn14731(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
D:
	z = z + 1
	goto z
a:
	b0 = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = Fn64691(m, c+20)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == 0 {
		goto E
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn64686(m, n, b3)
	a = m.M
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn64686(m, n, b4)
	a = m.M
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 27, 1))))
	if -1 < b5 {
		goto F
	}
	b6 = *I(p.Add(a, v(u(o))+16))
	b7 = *I(p.Add(a, v(u(o))+24))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
F:
	Fn9018(m, o, 40)
	a = m.M
E:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto d
G:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))))
	if -1 < bp {
		goto H
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	br = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, bq, br&2147483647)
	a = m.M
H:
	bs = *I(p.Add(a, v(u(e))+4))
	d = Fn9012(m, 40)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 0
	*B(p.Add(a, v(u(c))+76)) = b(bu)
	*I(p.Add(a, v(u(c))+72)) = 23988032
	bv = *I(p.Add(a, u(A)))
	g = Fn9646(m, d+16, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto I
	}
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 320, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = cv
	bC = 1
	*B(p.Add(a, v(u(c))+76)) = b(bC)
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 23988036, 4)))
	if ak != 0 {
		goto J
	}
	al = 23988036
	L = al
	N = al
g:
	bQ = 23988032
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = d
	bR = *I(p.Add(a, base.MemoryEA(m, 23988032, 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if aB == 0 {
		goto K
	}
	*I(p.Add(a, k[53])) = aB
K:
	bS = *I(p.Add(a, base.MemoryEA(m, 23988032, 4, 4)))
	Fn13373(m, bS, d)
	a = m.M
	bT = *I(p.Add(a, base.MemoryEA(m, 23988032, 8, 4)))
	*I(p.Add(a, k[54])) = bT + 1
L:
	bY = *I(p.Add(a, v(u(e))+4))
	Fn14731(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto D
A:
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto j
	}
	ai = 1
	*B(p.Add(a, v(u(c))+40)) = b(ai)
	*B(p.Add(a, v(u(c))+20)) = b(ai)
	aj = 0
	bm = *I(p.Add(a, v(u(c))+64))
	bn = Fn28316(m, bm, aj)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aC = aj
	goto i
C:
	bf = *I(p.Add(a, u(A)))
	af = Fn9646(m, c+68, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 23988032
	ah = Fn64696(m, ag, af)
	a = m.M
	if ah != 23988036 {
		goto M
	}
N:
	goto G
M:
	bh = Fn64697(m, ag, ah)
	a = m.M
	goto N
I:
	bx = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 0
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if by != 1 {
		goto k
	}
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < bz {
		goto k
	}
	bA = *I(p.Add(a, v(u(d))+16))
	bB = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
k:
	Fn9018(m, d, 40)
	a = m.M
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
O:
	*I(p.Add(a, v(u(c))+68)) = 0
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if bU != 1 {
		goto l
	}
	bV = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < bV {
		goto l
	}
	bW = *I(p.Add(a, v(u(d))+16))
	bX = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
l:
	Fn9018(m, d, 40)
	a = m.M
	goto L
J:
	r = ak
	s = 23988036
	f = r
	C = s
m:
	h = f + 16
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	bE = base.B2i32(D < 0)
	if D < 0 {
		goto P
	}
	am = g
Q:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	bG = base.B2i32(E < 0)
	if E < 0 {
		goto R
	}
	an = h
S:
	bH = *I(p.Add(a, v(u(h))+4))
	if E < 0 {
		goto T
	}
	t = E
U:
	bI = *I(p.Add(a, v(u(g))+4))
	if D < 0 {
		goto V
	}
	w = D
W:
	if u(t) < u(w) {
		goto X
	}
	ao = w
Y:
	ap = Fn9463(m, am, an, ao)
	a = m.M
	if ap != 0 {
		F = ap
		goto n
	}
	if w == t {
		F = 0
		goto n
	}
	if u(w) < u(t) {
		goto Z
	}
	aq = 1
aa:
	F = aq
n:
	ar = 0
	if -1 < base.I32_extend8_s(base.B2i32(ar < F)-base.B2i32(F < ar)) {
		goto ab
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if as != 0 {
		r = as
		s = f
		f = r
		C = s
		goto m
	}
	L = f
	N = f
	goto g
ac:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bP != 0 {
		goto O
	}
	L = f
	N = C
	goto g
ab:
	bJ = *I(p.Add(a, u(h)))
	G = i(*S(p.Add(a, v(u(h))+11)))
	bK = base.B2i32(G < 0)
	if G < 0 {
		goto ad
	}
	at = h
ae:
	bL = *I(p.Add(a, u(g)))
	H = i(*S(p.Add(a, v(u(g))+11)))
	bM = base.B2i32(H < 0)
	if H < 0 {
		goto af
	}
	au = g
ag:
	bN = *I(p.Add(a, v(u(g))+4))
	if H < 0 {
		goto ah
	}
	x = H
ai:
	bO = *I(p.Add(a, v(u(h))+4))
	if G < 0 {
		goto aj
	}
	y = G
ak:
	if u(x) < u(y) {
		goto al
	}
	av = y
am:
	aw = Fn9463(m, at, au, av)
	a = m.M
	if aw != 0 {
		K = aw
		goto o
	}
	if y == x {
		K = 0
		goto o
	}
	if u(y) < u(x) {
		goto an
	}
	ax = 1
ao:
	K = ax
o:
	ay = 0
	if -1 < base.I32_extend8_s(base.B2i32(ay < K)-base.B2i32(K < ay)) {
		goto ac
	}
	az = f + 4
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aA != 0 {
		r = aA
		s = az
		f = r
		C = s
		goto m
	}
	L = f
	N = az
	goto g
P:
	am = bD
	goto Q
R:
	an = bF
	goto S
T:
	t = bH
	goto U
V:
	w = bI
	goto W
X:
	ao = t
	goto Y
Z:
	aq = -1
	goto aa
ad:
	at = bJ
	goto ae
af:
	au = bL
	goto ag
ah:
	x = bN
	goto ai
aj:
	y = bO
	goto ak
al:
	av = x
	goto am
an:
	ax = -1
	goto ao
u:
	m.G0 = c
	ce = Fn9042(m, i(cz))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	Fn52473(m, 488359)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	O = 1
	goto e
f:
	return 0
}
func Fn65958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bn, L, N, ab, D, ac, bo, av, aw, ad, b, ae, bp, ax, ay, bq i
	var O, br, bs, bt, az, aA, aB, aC, bu, aD, aE, aF, aG, aH, aI, P i
	var bv, e, l, n, bw, bx, E, by, bz, aJ, aK, aL, Q, aM, af, aN i
	var aO, aP, o, F, bA, bB, aQ, q, ag, bC, bD, aR, ah, G, aS, aT i
	var ai, r, s, aj, aU, aV, ak, al, am, aW, aX, an, aY, ao, aZ, a0 i
	var a1, R, S, T, c, ap, t, w, a2, U, a3, x, a4, V, a5, a6 i
	var W, a7, aq, a8, a9, ba, K, y, bE, bF, bb, ar, z, bG, bH, bc i
	var as, d, bd, X, at, A, C, be, au, bI, bJ, bf, bg, bh, Y, Z i
	var bi, bj, bk, f, g, h, k, bl, aa i
	var bm j
	bn = m.G0
	L = bn - 16
	m.G0 = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(N+ab) {
		aa = 0
		goto c
	}
	D = l3 - N
	if u(ab) < u(D) {
		goto i
	}
	ad = N
	b = D
j:
	*I(p.Add(a, v(u(l1))+28)) = D
	ae = *I(p.Add(a, v(u(l1))+16))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	ax = i(1) << (uint(bp) % 32)
	if u(ax) < u(b-ae) {
		goto k
	}
	ay = ae
l:
	bq = *I(p.Add(a, v(u(l1))+24))
	if bq != 0 {
		goto m
	}
	O = ay
n:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	bs = *I(p.Add(a, v(u(l1))+92))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	az = bs + base.I32_wrap_i64(j(v(bm*-3523014627271114752)>>(uint(base.I64_extend_i32_u(64-bt))%64)))<<2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = l7 + -1
	aC = *I(p.Add(a, v(u(l1))+100))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if u(l6) <= 4294967292 {
		goto o
	}
	aj = 0
	aU = aB
p:
	aV = b + 9
	ak = -1
	al = i(j(ak<<(uint(br+ak)%32)) ^ j(ak))
	am = aC + b&al<<3
	aW = am + 4
	*I(p.Add(a, u(az))) = b
	aX = 1
	if u(aX) < u(O) {
		goto q
	}
	an = aX
r:
	if u(aA) < u(an) {
		f = aV
		g = aj
		h = am
		k = aW
		goto a
	}
	aY = b - al
	if u(b) < u(aY) {
		goto s
	}
	ao = aY
t:
	aZ = 4
	a0 = l4 + -3
	a1 = 0
	R = aV
	S = aj
	T = a1
	c = aA
	ap = aU
	t = am
	w = aW
	a2 = i(1) << (uint(bu) % 32)
	U = a1
u:
	a3 = ad + c
	if u(T) < u(U) {
		goto v
	}
	x = U
w:
	a4 = a3 + x
	V = l3 + x
	if u(V) < u(a0) {
		goto x
	}
	K = a4
	y = V
y:
	if u(l4+-1) <= u(y) {
		ar = K
		z = y
		goto d
	}
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bE != bF {
		ar = K
		z = y
		goto d
	}
	bb = 2
	ar = K + bb
	z = y + bb
d:
	if u(l4) <= u(z) {
		bc = z
		goto z
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bc = z + base.B2i32(bG == bH)
z:
	as = bc - V
e:
	d = as + x
	if u(d) <= u(ap) {
		A = R
		C = S
		be = ap
		goto A
	}
	bd = l0 + S<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4))) = d
	*I(p.Add(a, u(bd))) = b + 3 - c
	if u(R-c) < u(d) {
		goto B
	}
	X = R
C:
	at = S + 1
	if 4096 < u(d) {
		f = X
		g = at
		h = t
		k = w
		goto a
	}
	if l3+d == l4 {
		f = X
		g = at
		h = t
		k = w
		goto a
	}
	A = X
	C = at
	be = d
A:
	au = aC + c&al<<3
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3+d)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	if u(bJ) <= u(bI) {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = c
	if u(ao) < u(c) {
		goto E
	}
	f = A
	g = C
	h = L + 12
	k = w
a:
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bl
	*I(p.Add(a, v(u(l1))+28)) = f + -8
	aa = g
c:
	m.G0 = L + 16
	return aa
i:
	ac = ab
F:
	bo = Fn65935(m, l1, N+ac, l4, D, 5, 0)
	a = m.M
	av = bo + ac
	if u(av) < u(D) {
		ac = av
		goto F
	}
	aw = *I(p.Add(a, v(u(l1))+4))
	ad = aw
	b = l3 - aw
	goto j
k:
	ay = b - ax
	goto l
m:
	O = ae
	goto n
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	aE = 4095
	if u(aD) < u(aE) {
		goto G
	}
	aF = aE
H:
	aG = base.I32_wrap_i64(j(v(bm) >> 32))
	aH = l3 + 8
	aI = l4 + -3
	P = l3 + 4
	bv = *I(p.Add(a, v(u(l1))+12))
	e = 0
	l = l6
	n = aB
I:
	if l != 3 {
		goto J
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	E = bw + -1
K:
	if u(b-bv) <= u(E+-1) {
		r = e
		s = n
		goto b
	}
	if u(b-E) < u(O) {
		r = e
		s = n
		goto b
	}
	by = *I(p.Add(a, u(l3)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l3-E)), 0, 4)))
	if by != bz {
		r = e
		s = n
		goto b
	}
	aJ = 0 - E
	aK = P + aJ
	if u(P) < u(aI) {
		goto L
	}
	o = P
	F = aK
M:
	if u(l4+-1) <= u(o) {
		q = o
		ag = F
		goto f
	}
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if bA != bB {
		q = o
		ag = F
		goto f
	}
	aQ = 2
	q = o + aQ
	ag = F + aQ
f:
	if u(l4) <= u(q) {
		aR = q
		goto N
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aR = q + base.B2i32(bC == bD)
N:
	ah = aR - P
g:
	G = ah + 4
	if u(G) <= u(n) {
		r = e
		s = n
		goto b
	}
	aS = l0 + e<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = G
	aT = 1
	*I(p.Add(a, u(aS))) = l - l6 + aT
	ai = e + aT
	if u(aF) < u(G) {
		aa = ai
		goto c
	}
	if l3+G == l4 {
		aa = ai
		goto c
	}
	r = ai
	s = G
b:
	if l != l6+2 {
		e = r
		l = l + 1
		n = s
		goto I
	}
	aj = r
	aU = s
	goto p
G:
	aF = aD
	goto H
J:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l5+l<<2)), 0, 4)))
	E = bx
	goto K
L:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL != aG {
		goto O
	}
	Q = 0
P:
	aM = aH + aJ + Q
	af = aH + Q
	if u(aI) <= u(af) {
		o = af
		F = aM
		goto M
	}
	aN = Q + 4
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aO == aP {
		Q = aN
		goto P
	}
	ah = i(u(base.I32_ctz(aP^aO))>>3) + aN
	goto g
O:
	ah = i(u(base.I32_ctz(aL^aG)) >> 3)
	goto g
q:
	an = O
	goto r
s:
	ao = 0
	goto t
Q:
	f = A
	g = C
	h = Y
	k = Z
	goto a
v:
	x = T
	goto w
x:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if a5 != a6 {
		goto R
	}
	W = 0
S:
	a7 = ad + aZ + (c + x) + W
	aq = l3 + aZ + x + W
	if u(a0) <= u(aq) {
		K = a7
		y = aq
		goto y
	}
	a8 = W + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if a9 == ba {
		W = a8
		goto S
	}
	as = i(u(base.I32_ctz(ba^a9))>>3) + a8
	goto e
R:
	as = i(u(base.I32_ctz(a6^a5)) >> 3)
	goto e
B:
	X = d + c
	goto C
h:
	bj = a2 + -1
	if bj == 0 {
		f = A
		g = C
		h = Y
		k = Z
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if u(an) <= u(bk) {
		R = A
		S = C
		T = bh
		c = bk
		ap = be
		t = Y
		w = Z
		a2 = bj
		U = bi
		goto u
	}
	goto Q
E:
	bf = au + 4
	bg = bf
	bh = d
	Y = bf
	Z = w
	bi = U
	goto h
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c
	if !(u(c) <= u(ao)) {
		bg = au
		bh = T
		Y = t
		Z = au
		bi = d
		goto h
	}
	f = A
	g = C
	h = t
	k = L + 12
	goto a
}
func Fn65959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bn, L, N, ab, D, ac, bo, av, aw, ad, b, ae, bp, ax, ay, bq i
	var O, br, bs, bt, az, aA, aB, aC, bu, aD, aE, aF, aG, aH, aI, P i
	var bv, e, l, n, bw, bx, E, by, bz, aJ, aK, aL, Q, aM, af, aN i
	var aO, aP, o, F, bA, bB, aQ, q, ag, bC, bD, aR, ah, G, aS, aT i
	var ai, r, s, aj, aU, aV, ak, al, am, aW, aX, an, aY, ao, aZ, a0 i
	var a1, R, S, T, c, ap, t, w, a2, U, a3, x, a4, V, a5, a6 i
	var W, a7, aq, a8, a9, ba, K, y, bE, bF, bb, ar, z, bG, bH, bc i
	var as, d, bd, X, at, A, C, be, au, bI, bJ, bf, bg, bh, Y, Z i
	var bi, bj, bk, f, g, h, k, bl, aa i
	var bm j
	bn = m.G0
	L = bn - 16
	m.G0 = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(N+ab) {
		aa = 0
		goto c
	}
	D = l3 - N
	if u(ab) < u(D) {
		goto i
	}
	ad = N
	b = D
j:
	*I(p.Add(a, v(u(l1))+28)) = D
	ae = *I(p.Add(a, v(u(l1))+16))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	ax = i(1) << (uint(bp) % 32)
	if u(ax) < u(b-ae) {
		goto k
	}
	ay = ae
l:
	bq = *I(p.Add(a, v(u(l1))+24))
	if bq != 0 {
		goto m
	}
	O = ay
n:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	bs = *I(p.Add(a, v(u(l1))+92))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	az = bs + base.I32_wrap_i64(j(v(bm*-3523014627193847808)>>(uint(base.I64_extend_i32_u(64-bt))%64)))<<2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = l7 + -1
	aC = *I(p.Add(a, v(u(l1))+100))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if u(l6) <= 4294967292 {
		goto o
	}
	aj = 0
	aU = aB
p:
	aV = b + 9
	ak = -1
	al = i(j(ak<<(uint(br+ak)%32)) ^ j(ak))
	am = aC + b&al<<3
	aW = am + 4
	*I(p.Add(a, u(az))) = b
	aX = 1
	if u(aX) < u(O) {
		goto q
	}
	an = aX
r:
	if u(aA) < u(an) {
		f = aV
		g = aj
		h = am
		k = aW
		goto a
	}
	aY = b - al
	if u(b) < u(aY) {
		goto s
	}
	ao = aY
t:
	aZ = 4
	a0 = l4 + -3
	a1 = 0
	R = aV
	S = aj
	T = a1
	c = aA
	ap = aU
	t = am
	w = aW
	a2 = i(1) << (uint(bu) % 32)
	U = a1
u:
	a3 = ad + c
	if u(T) < u(U) {
		goto v
	}
	x = U
w:
	a4 = a3 + x
	V = l3 + x
	if u(V) < u(a0) {
		goto x
	}
	K = a4
	y = V
y:
	if u(l4+-1) <= u(y) {
		ar = K
		z = y
		goto d
	}
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bE != bF {
		ar = K
		z = y
		goto d
	}
	bb = 2
	ar = K + bb
	z = y + bb
d:
	if u(l4) <= u(z) {
		bc = z
		goto z
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bc = z + base.B2i32(bG == bH)
z:
	as = bc - V
e:
	d = as + x
	if u(d) <= u(ap) {
		A = R
		C = S
		be = ap
		goto A
	}
	bd = l0 + S<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4))) = d
	*I(p.Add(a, u(bd))) = b + 3 - c
	if u(R-c) < u(d) {
		goto B
	}
	X = R
C:
	at = S + 1
	if 4096 < u(d) {
		f = X
		g = at
		h = t
		k = w
		goto a
	}
	if l3+d == l4 {
		f = X
		g = at
		h = t
		k = w
		goto a
	}
	A = X
	C = at
	be = d
A:
	au = aC + c&al<<3
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3+d)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	if u(bJ) <= u(bI) {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = c
	if u(ao) < u(c) {
		goto E
	}
	f = A
	g = C
	h = L + 12
	k = w
a:
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bl
	*I(p.Add(a, v(u(l1))+28)) = f + -8
	aa = g
c:
	m.G0 = L + 16
	return aa
i:
	ac = ab
F:
	bo = Fn65935(m, l1, N+ac, l4, D, 6, 0)
	a = m.M
	av = bo + ac
	if u(av) < u(D) {
		ac = av
		goto F
	}
	aw = *I(p.Add(a, v(u(l1))+4))
	ad = aw
	b = l3 - aw
	goto j
k:
	ay = b - ax
	goto l
m:
	O = ae
	goto n
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	aE = 4095
	if u(aD) < u(aE) {
		goto G
	}
	aF = aE
H:
	aG = base.I32_wrap_i64(j(v(bm) >> 32))
	aH = l3 + 8
	aI = l4 + -3
	P = l3 + 4
	bv = *I(p.Add(a, v(u(l1))+12))
	e = 0
	l = l6
	n = aB
I:
	if l != 3 {
		goto J
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	E = bw + -1
K:
	if u(b-bv) <= u(E+-1) {
		r = e
		s = n
		goto b
	}
	if u(b-E) < u(O) {
		r = e
		s = n
		goto b
	}
	by = *I(p.Add(a, u(l3)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l3-E)), 0, 4)))
	if by != bz {
		r = e
		s = n
		goto b
	}
	aJ = 0 - E
	aK = P + aJ
	if u(P) < u(aI) {
		goto L
	}
	o = P
	F = aK
M:
	if u(l4+-1) <= u(o) {
		q = o
		ag = F
		goto f
	}
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if bA != bB {
		q = o
		ag = F
		goto f
	}
	aQ = 2
	q = o + aQ
	ag = F + aQ
f:
	if u(l4) <= u(q) {
		aR = q
		goto N
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aR = q + base.B2i32(bC == bD)
N:
	ah = aR - P
g:
	G = ah + 4
	if u(G) <= u(n) {
		r = e
		s = n
		goto b
	}
	aS = l0 + e<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = G
	aT = 1
	*I(p.Add(a, u(aS))) = l - l6 + aT
	ai = e + aT
	if u(aF) < u(G) {
		aa = ai
		goto c
	}
	if l3+G == l4 {
		aa = ai
		goto c
	}
	r = ai
	s = G
b:
	if l != l6+2 {
		e = r
		l = l + 1
		n = s
		goto I
	}
	aj = r
	aU = s
	goto p
G:
	aF = aD
	goto H
J:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l5+l<<2)), 0, 4)))
	E = bx
	goto K
L:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL != aG {
		goto O
	}
	Q = 0
P:
	aM = aH + aJ + Q
	af = aH + Q
	if u(aI) <= u(af) {
		o = af
		F = aM
		goto M
	}
	aN = Q + 4
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aO == aP {
		Q = aN
		goto P
	}
	ah = i(u(base.I32_ctz(aP^aO))>>3) + aN
	goto g
O:
	ah = i(u(base.I32_ctz(aL^aG)) >> 3)
	goto g
q:
	an = O
	goto r
s:
	ao = 0
	goto t
Q:
	f = A
	g = C
	h = Y
	k = Z
	goto a
v:
	x = T
	goto w
x:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if a5 != a6 {
		goto R
	}
	W = 0
S:
	a7 = ad + aZ + (c + x) + W
	aq = l3 + aZ + x + W
	if u(a0) <= u(aq) {
		K = a7
		y = aq
		goto y
	}
	a8 = W + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if a9 == ba {
		W = a8
		goto S
	}
	as = i(u(base.I32_ctz(ba^a9))>>3) + a8
	goto e
R:
	as = i(u(base.I32_ctz(a6^a5)) >> 3)
	goto e
B:
	X = d + c
	goto C
h:
	bj = a2 + -1
	if bj == 0 {
		f = A
		g = C
		h = Y
		k = Z
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if u(an) <= u(bk) {
		R = A
		S = C
		T = bh
		c = bk
		ap = be
		t = Y
		w = Z
		a2 = bj
		U = bi
		goto u
	}
	goto Q
E:
	bf = au + 4
	bg = bf
	bh = d
	Y = bf
	Z = w
	bi = U
	goto h
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c
	if !(u(c) <= u(ao)) {
		bg = au
		bh = T
		Y = t
		Z = au
		bi = d
		goto h
	}
	f = A
	g = C
	h = t
	k = L + 12
	goto a
}
func Fn66534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bk, c, G, au, bl, av, aw, bm, bn, ax, ay, K, g, bo, az, aA i
	var L, aB, aC, aD, N, n, O, P, aE, Q, bp, aF, q, d, R, aG i
	var S, bq, T, aH, U, z, aI, br, aJ, aK, V, W, aL, X, aM, aN i
	var bs, aO, r, Y, aP, aQ, aR, aS, Z, aa, ab, s, ac, aT, aU, bt i
	var ad, aV, aW, aX, ae, A, aY, t, aZ, af, w, k, C, a0, D, a1 i
	var bu, bv, ag, ah, ai, aj, ak, x, a2, a3, o, a4, bw, a5, a6, l i
	var E, a7, bx, by, e, al, y, a8, a9, ba, bb, am, an, bz, bc, bd i
	var be, ao, ap, bf, bg, aq, bh, ar, as, bi, bA, at, bB, bC, bD, bj i
	var f i
	var F j
	bk = m.G0
	c = bk - 64
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = F
	if l2 == 0 {
		goto g
	}
	G = l1
	au = l2
h:
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	av = 1
	aw = c + 32 + bl<<(uint(av)%32)
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	bn = bm + av
	*H(p.Add(a, u(aw))) = h(bn)
	ax = au + -1
	if ax != 0 {
		G = G + 2
		au = ax
		goto h
	}
g:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	K = c + 62
	g = 14
i:
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if bo != 0 {
		goto j
	}
	az = -1
	aA = g + az
	if aA != az {
		K = K + -2
		g = aA
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aB = 4
	*I(p.Add(a, u(l3))) = L + aB
	aC = 320
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))) = h(aC)
	aD = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 2, 2))) = h(aD)
	N = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = N + aB
	*H(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 2))) = h(aD)
	*H(p.Add(a, u(N))) = h(aC)
	bj = 1
k:
	*I(p.Add(a, u(l4))) = bj
	f = 0
a:
	return f
j:
	n = g + 1
	if u(ay) < u(n) {
		goto l
	}
	O = n
m:
	if u(n) < 2 {
		q = 1
		goto b
	}
	P = c + 32 | 2
	aE = g
	Q = 1
n:
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	if bp != 0 {
		q = Q
		goto b
	}
	aF = aE + -1
	if aF != 0 {
		P = P + 2
		aE = aF
		Q = Q + 1
		goto n
	}
	q = n
b:
	if u(q) < u(O) {
		goto o
	}
	d = q
p:
	R = 2
	aG = 1
q:
	S = -1
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+32+R)), 0, 2))))
	T = aG<<1 - bq
	if T < 0 {
		f = S
		goto a
	}
	aH = R + 2
	if aH != 32 {
		R = aH
		aG = T
		goto q
	}
	if T == 0 {
		goto r
	}
	if l0 == 0 {
		f = S
		goto a
	}
	if g != 0 {
		f = S
		goto a
	}
r:
	U = 0
	*H(p.Add(a, v(u(c))+2)) = h(U)
	z = U
	aI = U
s:
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+32|2+z)), 0, 2))))
	aJ = br + aI
	*H(p.Add(a, base.MemoryEA(m, v(u(c|4+z)), 0, 2))) = h(aJ)
	aK = z + 2
	if aK != 28 {
		z = aK
		aI = aJ
		goto s
	}
	if l2 == 0 {
		goto t
	}
	V = l1
	W = 0
u:
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if aL == 0 {
		goto v
	}
	X = 1
	aM = c + aL<<(uint(X)%32)
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	bs = aN + X
	*H(p.Add(a, u(aM))) = h(bs)
	*H(p.Add(a, base.MemoryEA(m, v(u(l5+aN<<(uint(X)%32))), 0, 2))) = h(W)
v:
	aO = W + 1
	if l2 != aO {
		V = V + 2
		W = aO
		goto u
	}
t:
	r = 0
	switch l0 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		Z = r
		aa = r
		ab = r
		s = r
		ac = r
	}
c:
	aT = i(1) << (uint(d) % 32)
	aU = -1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ad = 0
	aV = d
	aW = ad
	aX = q
	ae = aT
	A = bt
	aY = ad
	t = ad
	aZ = aU
z:
	af = i(1) << (uint(aV) % 32)
	w = aW
	k = aX
	C = aY
d:
	a0 = 1
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l5+C<<(uint(a0)%32))), 0, 2))))
	if u(s) <= u(D+a0) {
		goto A
	}
	ag = D
	ah = 0
e:
	ai = 2
	aj = k - t
	ak = i(-1) << (uint(aj) % 32)
	x = A + (i(u(w)>>(uint(t)%32))<<(uint(ai)%32) + i(j(af)+j(ak))<<(uint(ai)%32))
	a2 = af
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ah)
	*H(p.Add(a, base.MemoryEA(m, v(u(x+2)), 0, 2))) = h(ag)
	*B(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 1))) = b(aj)
	a3 = i(j(a2) + j(ak))
	if a3 != 0 {
		x = x + ak<<(uint(ai)%32)
		a2 = a3
		goto B
	}
	o = i(1) << (uint(k+-1) % 32)
C:
	if o&w != 0 {
		o = i(u(o) >> 1)
		goto C
	}
	a4 = c + 32 + k<<1
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 2))))
	a5 = -1
	a6 = bw + a5
	*H(p.Add(a, u(a4))) = h(a6)
	if o != 0 {
		goto D
	}
	l = 0
E:
	E = C + 1
	if a6&65535 != 0 {
		e = k
		goto F
	}
	if g-k == -1 {
		goto G
	}
	a7 = 1
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(l5+E<<(uint(a7)%32))), 0, 2))))
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+bx<<(uint(a7)%32))), 0, 2))))
	e = by
F:
	if u(e) <= u(d) {
		w = l
		k = e
		C = E
		goto d
	}
	al = l & i(j(aT)+j(aU))
	if al == aZ {
		w = l
		k = e
		C = E
		goto d
	}
	if t != 0 {
		goto H
	}
	y = d
I:
	a8 = e - y
	a9 = i(1) << (uint(a8) % 32)
	if u(n) <= u(e) {
		ap = a8
		bf = a9
		goto J
	}
	ba = 1
	bb = a9
	am = c + 32 + e<<(uint(ba)%32)
	an = e
K:
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	bc = bb - bz
	if bc < 1 {
		goto L
	}
	bd = 1
	be = an + bd
	if u(be) < u(n) {
		bb = bc << (uint(bd) % 32)
		am = am + 2
		an = be
		goto K
	}
	ao = g - y + ba
M:
	ap = ao
	bf = i(1) << (uint(ao) % 32)
J:
	bg = 1
	aq = bf + ae
	if ac&base.B2i32(852 < u(aq)) != 0 {
		f = bg
		goto a
	}
	if Z&base.B2i32(592 < u(aq)) != 0 {
		f = bg
		goto a
	}
	bh = *I(p.Add(a, u(l3)))
	ar = 2
	as = bh + al<<(uint(ar)%32)
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))) = b(d)
	*B(p.Add(a, u(as))) = b(ap)
	bi = A + af<<(uint(ar)%32)
	bA = i(u(bi-bh) >> (uint(ar) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 2, 2))) = h(bA)
	aV = ap
	aW = l
	aX = e
	ae = aq
	A = bi
	aY = E
	t = y
	aZ = al
	goto z
l:
	O = ay
	goto m
o:
	d = O
	goto p
f:
	Z = aP
	aa = aQ
	ab = aR
	s = aS
	ac = 0
	goto c
y:
	if 9 < u(d) {
		f = 1
		goto a
	}
	aP = 1
	aQ = 14742048
	aR = 14742112
	aS = 0
	goto f
x:
	if 9 < u(d) {
		f = 1
		goto a
	}
	Z = 0
	aa = 14741920
	ab = 14741984
	s = 257
	ac = 1
	goto c
w:
	Y = 0
	aP = Y
	aQ = Y
	aR = Y
	aS = 20
	goto f
G:
	if l == 0 {
		goto N
	}
	at = A + l<<2
	bB = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(at)), 2, 2))) = h(bB)
	*B(p.Add(a, v(u(at))+1)) = b(aj)
	bC = 64
	*B(p.Add(a, u(at))) = b(bC)
N:
	bD = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = bD + ae<<2
	bj = d
	goto k
A:
	if !(u(s) <= u(D)) {
		ag = 0
		ah = 96
		goto e
	}
	a1 = (D - s) << 1
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa+a1)), 0, 2))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+a1)), 0, 1))))
	ag = bu
	ah = bv
	goto e
D:
	l = (o+a5)&w + o
	goto E
H:
	y = t
	goto I
L:
	ao = an - y
	goto M
}
