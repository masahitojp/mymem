package p133

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p132"
	"sync/atomic"
	p "unsafe"
)

func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, d, e, Q, aC, aD, R, aE, aF, s, aG, S, k, T, aH, aI i
	var l, t, aJ, aK, U, c, aL, aM, aN, aO, w, aP, V, aQ, W, aR i
	var aS, aT, X, aU, Y, Z, aV, aW, aa, aX, f, ab, aY, aZ, ac, ad i
	var ae, af, a0, a1, x, a2, a3, o, ag, q, y, a4, z, r, A, a5 i
	var a6, a7, ah, ai, a8, a9, ba, bb, C, bc, D, bd, aj, ak, be, bf i
	var bg, bh, al, am, bi, bj, an, ao, ap, bk, bl, bm, bn, bo, bp, E i
	var bq, br, bs, bt, bu, F, bv, bw, bx, by, bz, G, bA, g, n, bB i
	var bC, aq, bD, ar, bE, as, bF, bG, j, bH, J, K, bI, bJ, bK, bL i
	var bM, bN, L, bO, bP, at, bQ, bR, au, av, aw, bS, bT, N, bU, ax i
	var bV, bW, ay, bX, az, bY, aA, bZ, b0, b1, b2, O, b3, b4, b5, P i
	var b6, b i
	aB = m.G0
	d = aB - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 1))))
	if aD&8 != 0 {
		k = e
		goto d
	}
	R = *I(p.Add(a, u(Q)))
	if R < 772 {
		k = e
		goto d
	}
	if R == 65536 {
		k = e
		goto d
	}
	if e != 116 {
		goto o
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 531720, 2718, 354764)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = 0
	Fn863(m, l0, 47, 370, s, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = s
b:
	m.G0 = d + 16
	return b
d:
	T = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 828, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 836, 4)))
	l = aI
	t = aH
p:
	if t != 0 {
		goto q
	}
	c = 0
r:
	if c == 0 {
		goto s
	}
	aL = Fn525(m, l0, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto t
	}
s:
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 531720, 2729, 354764)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 47, 370, w, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = w
	goto b
o:
	if e == 6 {
		goto u
	}
	S = e
v:
	k = S
	goto d
a:
	return 0
u:
	S = 912
	goto v
t:
	if k != -1 {
		f = k
		goto i
	}
	V = 0
	aQ = *I(p.Add(a, v(u(l0))+4))
	W = Fn221(m, l2, V, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if W != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn2573(m, 531720, 2738, 354764)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 47, 370, X, X)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = V
	goto b
q:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 2))))
	if aJ != l1 {
		goto x
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l+36)), 0, 4)))
	if aK != 0 {
		goto y
	}
	U = 0
z:
	c = U
	goto r
x:
	l = l + 60
	t = t + -1
	goto p
y:
	U = l
	goto z
i:
	ab = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 1))))
	if aZ&8 != 0 {
		goto f
	}
	ac = *I(p.Add(a, u(ab)))
	if ac < 772 {
		goto f
	}
	if ac == 65536 {
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ad == 64 {
		goto g
	}
	if ad == 675 {
		goto g
	}
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if f == ae {
		goto A
	}
	af = 6
	if f != af {
		goto g
	}
	if ae == 912 {
		o = af
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 531720, 2758, 354764)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = 0
	Fn863(m, l0, 47, 370, x, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = x
	goto b
w:
	Y = -1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if Z != Y {
		f = Z
		goto i
	}
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 531720, 2746, 354764)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 47, 370, aa, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b = Y
	goto b
h:
	ag = *I(p.Add(a, v(u(l0))+4))
	q = 0
	y = 9361680
B:
	if q != 9 {
		goto C
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 860, 4)))
	z = 0
	r = z
	A = z
D:
	if a4 == r {
		ai = z
		goto E
	}
	a5 = *I(p.Add(a, v(u(ag))+220))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+A)), 0, 4)))
	if a6 != o {
		goto F
	}
	ah = r + 9
G:
	*I(p.Add(a, u(d))) = ah
	ai = 1
E:
	if ai == 0 {
		goto H
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	a9 = *I(p.Add(a, u(d)))
	if a8 == a9 {
		goto I
	}
H:
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 531720, 2766, 354764)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	C = 0
	Fn863(m, l0, 47, 370, C, C)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b = C
	goto b
A:
	if f != 912 {
		o = f
		goto h
	}
	a3 = *I(p.Add(a, u(l2)))
	o = a3
	goto h
I:
	if f != 408 {
		goto J
	}
	D = *I(p.Add(a, v(u(l0))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 4)))
	if aj&8 != 0 {
		goto j
	}
	ak = *I(p.Add(a, u(D)))
	if ak < 772 {
		goto j
	}
	if ak != 65536 {
		goto K
	}
j:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 18, 1))))
	if bf&3 == 0 {
		an = D
		ao = aj
		goto L
	}
K:
	bg = Fn526(m, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if al == 0 {
		goto M
	}
	if bg != al {
		goto N
	}
M:
	am = *I(p.Add(a, v(u(l0))+12))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 116, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 40, 4)))
	an = am
	ao = bj
L:
	if ao&8 != 0 {
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if ap < 772 {
		goto k
	}
	if ap != 65536 {
		goto e
	}
k:
	bk = Fn527(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn513(m, l0, bk, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto O
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 531720, 2784, 354764)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	E = 0
	Fn863(m, l0, 47, 378, E, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b = E
	goto b
C:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if a7 == o {
		ah = q
		goto G
	}
	q = q + 1
	y = y + 8
	goto B
F:
	r = r + 1
	A = A + 8
	goto D
N:
	Fn2571(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn2573(m, 531720, 2777, 354764)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 47, 378, P, P)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b = P
	goto b
e:
	g = d + 12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 18, 2))))
	switch bB & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	bC = *I(p.Add(a, v(u(l0))+60))
	if bC != 1 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if aq == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aq
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	j = bD
c:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	J = bH
	K = j
S:
	if K == 0 {
		goto T
	}
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if l1 == bI {
		goto m
	}
	J = J + 2
	K = K + -1
	goto S
J:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 18, 1))))
	if bx&3 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn2573(m, 531720, 2798, 354764)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 40, 370, G, G)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	b = G
	goto b
O:
	if l1&65279 == 1027 {
		goto e
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 4)))
	if bs&196608 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2573(m, 531720, 2792, 354764)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	F = 0
	Fn863(m, l0, 40, 370, F, F)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b = F
	goto b
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9370524
	j = 1
	goto c
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9370522
	j = 1
	goto c
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9370522
	j = 2
	goto c
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if ar != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ar
		bE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
		j = bE
		goto c
	}
	as = *I(p.Add(a, v(u(l0))+4))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = bF
	bG = *I(p.Add(a, v(u(as))+832))
	j = bG
	goto c
m:
	bP = *I(p.Add(a, v(u(l0))+4))
	at = d + 8
	if c == 0 {
		goto n
	}
	bQ = *I(p.Add(a, v(u(c))+12))
	if bQ != 0 {
		goto U
	}
	av = 0
V:
	if at == 0 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = av
W:
	aw = 1
X:
	if aw != 0 {
		goto Y
	}
	Fn2571(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn2573(m, 531720, 2814, 354764)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	N = 0
	Fn863(m, l0, 40, 368, N, N)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	b = N
	goto b
T:
	bJ = *I(p.Add(a, v(u(c))+12))
	if bJ != 64 {
		goto Z
	}
	bK = *I(p.Add(a, v(u(l0))+1768))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 16, 4)))
	if bL&196609 == 0 {
		goto m
	}
Z:
	Fn2571(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn2573(m, 531720, 2810, 354764)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	L = 0
	Fn863(m, l0, 40, 370, L, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	b = L
	goto b
Y:
	ax = 8
	bV = l1<<(uint(ax)%32) | i(u(l1)>>(uint(ax)%32))
	*H(p.Add(a, v(u(d))+6)) = h(bV)
	bW = *I(p.Add(a, v(u(l0))+4))
	ay = Fn528(m, bW, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if ay == 0 {
		goto aa
	}
	az = *I(p.Add(a, v(u(d))+8))
	if az != 0 {
		goto ab
	}
	aA = 0
ac:
	bZ = Fn218(m, l0, 327693, ay, aA, d+6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto ad
	}
aa:
	Fn2571(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn2573(m, 531720, 2825, 354764)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	O = 0
	Fn863(m, l0, 40, 370, O, O)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b = O
	goto b
n:
	aw = 0
	goto X
U:
	bR = *I(p.Add(a, v(u(c))+16))
	au = Fn230(m, bP, bR)
	a = m.M
	if au == 0 {
		goto n
	}
	av = au
	goto V
ad:
	*I(p.Add(a, v(u(l0))+728)) = c
	b = 1
	goto b
ab:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = bY
	goto ac
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	a := m.M
	var af, c, r, ag, s, ah, t, P, w, ai, C, Q, E, F, R, S i
	var T, U, G, x, V, W, X, K, g, aj, ak, al, am, an, ao, ap i
	var Y, l, aq, ar, as, at, au, av, aw, ax, ay, Z, az, y, aA, aB i
	var aC, aD, aE, aF, aa, aG, aH, aI, aJ, aK, aL, aM, aN, ab, aO, z i
	var aP, aQ, aR, aS, aT, aU, ac, aV, aW, aX, aY, aZ, a0, L, a1, a2 i
	var n, f, e, ad, a3, ae, a4, A, N, a5, a6, O, o, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, q, bi, d, bj i
	var bk, bl, bm, bn, bo, bp, bq j
	_, _, _ = a7, ba, bc
	af = m.G0
	c = af - 192
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = 37
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r&2048 != 0 {
		goto l
	}
	s = c + 184 | 1
m:
	if r&1024 == 0 {
		t = s
		goto n
	}
	ah = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ah)
	t = s + 1
n:
	P = 260
	w = r & P
	if w == P {
		C = t
		goto o
	}
	ai = 10798
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(ai)
	C = t + 2
o:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if Q == 0 {
		G = C
		goto p
	}
	E = l5 + 1
	F = C
	R = Q
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(R)
	S = 1
	T = F + S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if U != 0 {
		E = E + S
		F = T
		R = U
		goto q
	}
	G = T
p:
	x = r & 16384
	if w == 256 {
		goto r
	}
	if w != 4 {
		goto s
	}
	if x != 0 {
		goto t
	}
	V = 102
u:
	K = V
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(K)
	*I(p.Add(a, v(u(c))+140)) = c + 144
	g = 0
	aj = base.AtomicLoad32_8u(m, g, i(17640228))
	if aj&1 != 0 {
		goto h
	}
	ak = Fn8947(m, 17640228)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		d = g
		goto a
	}
	if ak == 0 {
		goto h
	}
	am = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = am
	Fn8949(m, 17640228)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		d = g
		goto a
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(c))+48)) = aM
	*D(p.Add(a, v(u(c))+56)) = l4
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	ab = Fn8261(m, c+144, 30, aN, c+184, c+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if ab <= 29 {
		n = g
		f = ab
		goto d
	}
	z = 0
	aP = base.AtomicLoad32_8u(m, z, i(17640228))
	if aP&1 != 0 {
		goto i
	}
	aQ = Fn8947(m, 17640228)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		d = z
		goto a
	}
	if aQ == 0 {
		goto i
	}
	aS = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto w
	}
	*I(p.Add(a, k[0])) = aS
	Fn8949(m, 17640228)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		d = z
		goto a
	}
i:
	aX = *I(p.Add(a, k[0]))
	aY = *I(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(c))+40)) = l4
	*I(p.Add(a, v(u(c))+32)) = aY
	aZ = Fn8271(m, c+140, aX, c+184, c+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		d = z
		goto a
	}
	L = aZ
x:
	if L != -1 {
		goto y
	}
	Fn7932(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		d = 0
		goto a
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = 43
	*B(p.Add(a, v(u(c))+185)) = b(ag)
	s = c + 184 | 2
	goto m
A:
	if o == 0 {
		goto B
	}
	Fn9058(m, o)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	Fn9058(m, n)
	a = m.M
C:
	m.G0 = c + 192
	return bg
a:
	bj = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto D
	}
	Fn9058(m, d)
	a = m.M
D:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
b:
	return 0
d:
	e = *I(p.Add(a, v(u(c))+140))
	ad = e + f
	a3 = *I(p.Add(a, v(u(l2))+4))
	switch a3&176 + -16 {
	case 0:
		goto E
	default:
	case 16:
		A = ad
		goto e
	}
f:
	A = e
e:
	if e != c+144 {
		goto F
	}
	O = c + 80
	o = 0
G:
	a7 = Fn8422(m, c+68, l2+28)
	a = m.M
	Fn8272(m, e, A, ad, O, c+76, c+72, c+68)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto H
	}
	bc = Fn8423(m, c+68)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *I(p.Add(a, v(u(c))+76))
	bf = *I(p.Add(a, v(u(c))+72))
	bg = Fn9780(m, l1, O, be, bf, l2, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		q = o
		goto c
	}
	goto A
I:
	if x != 0 {
		goto J
	}
	Y = 97
K:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+140)) = c + 144
	l = 0
	aq = base.AtomicLoad32_8u(m, l, i(17640228))
	if aq&1 != 0 {
		goto j
	}
	ar = Fn8947(m, 17640228)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		d = l
		goto a
	}
	if ar == 0 {
		goto j
	}
	at = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = at
	Fn8949(m, 17640228)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		d = l
		goto a
	}
j:
	*D(p.Add(a, v(u(c))+16)) = l4
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	Z = Fn8261(m, c+144, 30, ay, c+184, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if Z <= 29 {
		n = l
		f = Z
		goto d
	}
	y = 0
	aA = base.AtomicLoad32_8u(m, y, i(17640228))
	if aA&1 != 0 {
		goto k
	}
	aB = Fn8947(m, 17640228)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		d = y
		goto a
	}
	if aB == 0 {
		goto k
	}
	aD = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto M
	}
	*I(p.Add(a, k[0])) = aD
	Fn8949(m, 17640228)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		d = y
		goto a
	}
k:
	aI = *I(p.Add(a, k[0]))
	*D(p.Add(a, u(c))) = l4
	aJ = Fn8271(m, c+140, aI, c+184, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		d = y
		goto a
	}
	L = aJ
	goto x
s:
	if w == 260 {
		goto I
	}
	if x != 0 {
		goto N
	}
	X = 103
O:
	K = X
	goto g
r:
	if x != 0 {
		goto P
	}
	W = 101
Q:
	K = W
	goto g
t:
	V = 70
	goto u
P:
	W = 69
	goto Q
N:
	X = 71
	goto O
v:
	ao = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		d = g
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
J:
	Y = 65
	goto K
L:
	av = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		d = l
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto b
M:
	aF = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = 0
	Fn8950(m, 17640228)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		d = aa
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	d = aa
	goto a
w:
	aU = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = 0
	Fn8950(m, 17640228)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		d = ac
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	d = ac
	goto a
y:
	a2 = *I(p.Add(a, v(u(c))+140))
	n = a2
	f = L
	goto d
E:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch ae + -43 {
	case 0, 2:
		goto R
	default:
	}
	if f < 2 {
		goto f
	}
	if ae != 48 {
		goto f
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if a4|32 != 120 {
		goto f
	}
	A = e + 2
	goto e
R:
	A = e + 1
	goto e
c:
	bi = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if q == 0 {
		goto S
	}
	Fn9058(m, q)
	a = m.M
S:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	d = n
	goto a
F:
	N = Fn9055(m, f<<1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		q = f
		goto c
	}
	if N != 0 {
		O = N
		o = N
		goto G
	}
	Fn7932(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		q = 0
		goto c
	}
	goto z
H:
	a9 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn8423(m, c+68)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	q = o
	goto c
	goto b
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	a := m.M
	var af, c, r, ag, s, ah, t, P, w, ai, C, Q, E, F, R, S i
	var T, U, G, x, V, W, X, K, g, aj, ak, al, am, an, ao, ap i
	var Y, l, aq, ar, as, at, au, av, aw, ax, ay, Z, az, y, aA, aB i
	var aC, aD, aE, aF, aa, aG, aH, aI, aJ, aK, aL, aM, aN, ab, aO, z i
	var aP, aQ, aR, aS, aT, aU, ac, aV, aW, aX, aY, aZ, a0, L, a1, a2 i
	var n, f, e, ad, a3, ae, a4, A, N, a5, a6, O, o, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, q, bi, d, bj i
	var bk, bl, bm, bn, bo, bp, bq j
	_, _, _ = a7, ba, bc
	af = m.G0
	c = af - 368
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8))) = 37
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r&2048 != 0 {
		goto l
	}
	s = c + 360 | 1
m:
	if r&1024 == 0 {
		t = s
		goto n
	}
	ah = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ah)
	t = s + 1
n:
	P = 260
	w = r & P
	if w == P {
		C = t
		goto o
	}
	ai = 10798
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(ai)
	C = t + 2
o:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if Q == 0 {
		G = C
		goto p
	}
	E = l5 + 1
	F = C
	R = Q
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(R)
	S = 1
	T = F + S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if U != 0 {
		E = E + S
		F = T
		R = U
		goto q
	}
	G = T
p:
	x = r & 16384
	if w == 256 {
		goto r
	}
	if w != 4 {
		goto s
	}
	if x != 0 {
		goto t
	}
	V = 102
u:
	K = V
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(K)
	*I(p.Add(a, v(u(c))+316)) = c + 320
	g = 0
	aj = base.AtomicLoad32_8u(m, g, i(17640228))
	if aj&1 != 0 {
		goto h
	}
	ak = Fn8947(m, 17640228)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		d = g
		goto a
	}
	if ak == 0 {
		goto h
	}
	am = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = am
	Fn8949(m, 17640228)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		d = g
		goto a
	}
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(c))+48)) = aM
	*D(p.Add(a, v(u(c))+56)) = l4
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	ab = Fn8261(m, c+320, 30, aN, c+360, c+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if ab <= 29 {
		n = g
		f = ab
		goto d
	}
	z = 0
	aP = base.AtomicLoad32_8u(m, z, i(17640228))
	if aP&1 != 0 {
		goto i
	}
	aQ = Fn8947(m, 17640228)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		d = z
		goto a
	}
	if aQ == 0 {
		goto i
	}
	aS = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto w
	}
	*I(p.Add(a, k[0])) = aS
	Fn8949(m, 17640228)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		d = z
		goto a
	}
i:
	aX = *I(p.Add(a, k[0]))
	aY = *I(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(c))+40)) = l4
	*I(p.Add(a, v(u(c))+32)) = aY
	aZ = Fn8271(m, c+316, aX, c+360, c+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		d = z
		goto a
	}
	L = aZ
x:
	if L != -1 {
		goto y
	}
	Fn7932(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		d = 0
		goto a
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = 43
	*B(p.Add(a, v(u(c))+361)) = b(ag)
	s = c + 360 | 2
	goto m
A:
	if o == 0 {
		goto B
	}
	Fn9058(m, o)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	Fn9058(m, n)
	a = m.M
C:
	m.G0 = c + 368
	return bg
a:
	bj = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto D
	}
	Fn9058(m, d)
	a = m.M
D:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
b:
	return 0
d:
	e = *I(p.Add(a, v(u(c))+316))
	ad = e + f
	a3 = *I(p.Add(a, v(u(l2))+4))
	switch a3&176 + -16 {
	case 0:
		goto E
	default:
	case 16:
		A = ad
		goto e
	}
f:
	A = e
e:
	if e != c+320 {
		goto F
	}
	O = c + 80
	o = 0
G:
	a7 = Fn8422(m, c+68, l2+28)
	a = m.M
	Fn8289(m, e, A, ad, O, c+76, c+72, c+68)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto H
	}
	bc = Fn8423(m, c+68)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *I(p.Add(a, v(u(c))+76))
	bf = *I(p.Add(a, v(u(c))+72))
	bg = Fn8280(m, l1, O, be, bf, l2, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		q = o
		goto c
	}
	goto A
I:
	if x != 0 {
		goto J
	}
	Y = 97
K:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+316)) = c + 320
	l = 0
	aq = base.AtomicLoad32_8u(m, l, i(17640228))
	if aq&1 != 0 {
		goto j
	}
	ar = Fn8947(m, 17640228)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		d = l
		goto a
	}
	if ar == 0 {
		goto j
	}
	at = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = at
	Fn8949(m, 17640228)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		d = l
		goto a
	}
j:
	*D(p.Add(a, v(u(c))+16)) = l4
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	Z = Fn8261(m, c+320, 30, ay, c+360, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if Z <= 29 {
		n = l
		f = Z
		goto d
	}
	y = 0
	aA = base.AtomicLoad32_8u(m, y, i(17640228))
	if aA&1 != 0 {
		goto k
	}
	aB = Fn8947(m, 17640228)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		d = y
		goto a
	}
	if aB == 0 {
		goto k
	}
	aD = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto M
	}
	*I(p.Add(a, k[0])) = aD
	Fn8949(m, 17640228)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		d = y
		goto a
	}
k:
	aI = *I(p.Add(a, k[0]))
	*D(p.Add(a, u(c))) = l4
	aJ = Fn8271(m, c+316, aI, c+360, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		d = y
		goto a
	}
	L = aJ
	goto x
s:
	if w == 260 {
		goto I
	}
	if x != 0 {
		goto N
	}
	X = 103
O:
	K = X
	goto g
r:
	if x != 0 {
		goto P
	}
	W = 101
Q:
	K = W
	goto g
t:
	V = 70
	goto u
P:
	W = 69
	goto Q
N:
	X = 71
	goto O
v:
	ao = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		d = g
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
J:
	Y = 65
	goto K
L:
	av = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		d = l
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto b
M:
	aF = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = 0
	Fn8950(m, 17640228)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		d = aa
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	d = aa
	goto a
w:
	aU = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = 0
	Fn8950(m, 17640228)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		d = ac
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	d = ac
	goto a
y:
	a2 = *I(p.Add(a, v(u(c))+316))
	n = a2
	f = L
	goto d
E:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch ae + -43 {
	case 0, 2:
		goto R
	default:
	}
	if f < 2 {
		goto f
	}
	if ae != 48 {
		goto f
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if a4|32 != 120 {
		goto f
	}
	A = e + 2
	goto e
R:
	A = e + 1
	goto e
c:
	bi = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if q == 0 {
		goto S
	}
	Fn9058(m, q)
	a = m.M
S:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	d = n
	goto a
F:
	N = Fn9055(m, f<<3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		q = f
		goto c
	}
	if N != 0 {
		O = N
		o = N
		goto G
	}
	Fn7932(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		q = 0
		goto c
	}
	goto z
H:
	a9 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn8423(m, c+68)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	q = o
	goto c
	goto b
}
func Fn9602(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bn, b, aI, aJ, aK, aL, aM, aN, aO, bo, R, y, S, aP, bp, T i
	var z, U, aQ, h, f, aR, k, aS, aT, aU i
	var aV, l, s, g, aW, aX, t, aY, w, aZ, V, a0, a1, a2, W, X j
	var a3, bq, Y, Z, aa, a4, a5, a6, ab, ac, br, bs, A, B, ad, ae j
	var af, a7, a8, e, C, D, a9, ba, E, F, ag, ah, G, H, ai, I j
	var bb, aj, K, ak, al, bc, am, an, bd, ao, ap, aq, ar, be, as, at j
	var au, av, bf, L, N, O, aw, ax, P, n, o, q, r, bg, ay, az j
	var bh, aA, aB, bi, aC, aD, bj, aE, aF, bt, bu, bv, bw, bx, by, bz j
	var bA, aG, Q, bk, x, aH, bl, bm, c, d j
	_, _ = bo, bp
	bn = m.G0
	b = bn - 96
	m.G0 = b
	aV = 281474976710655
	l = l4 & aV
	s = (l4 ^ l2) & j(-9223372036854775807-1)
	g = l2 & aV
	aW = j(v(g) >> 32)
	aX = 48
	aI = 32767
	aJ = base.I32_wrap_i64(j(v(l4)>>(uint(aX)%64))) & aI
	aK = base.I32_wrap_i64(j(v(l2)>>(uint(aX)%64))) & aI
	if u(aK+-32767) < 4294934530 {
		goto i
	}
	aL = -32767
	if u(aL) < u(aJ+aL) {
		A = l1
		B = l3
		ad = l
		ae = g
		af = aW
		U = 0
		goto b
	}
i:
	t = l2 & 9223372036854775807
	aY = 9223090561878065152
	if t == aY {
		goto j
	}
	aM = base.B2i32(v(t) < v(aY))
k:
	if aM != 0 {
		goto l
	}
	c = l1
	d = l2 | 140737488355328
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	m.G0 = b + 96
	return
b:
	aQ = aK + aJ + U
	a7 = 15
	a8 = ad << (uint(a7) % 64)
	e = 32
	C = j(v(a8)>>(uint(e)%64)) | 2147483648
	D = j(v(A) >> (uint(e) % 64))
	a9 = C * D
	ba = B << (uint(a7) % 64)
	E = j(v(ba) >> (uint(e) % 64))
	F = af | 65536
	ag = a9 + E*F
	ah = 4294967295
	G = (j(v(B)>>49) | a8) & ah
	H = ae & ah
	ai = ag + G*H
	I = ba & 4294934528
	bb = I * H
	aj = bb + E*D
	K = A & ah
	ak = aj + G*K
	al = ai + (base.I64_extend_i32_u(base.B2i32(v(aj) < v(bb))) + base.I64_extend_i32_u(base.B2i32(v(ak) < v(aj))))
	bc = G * F
	am = bc + C*H
	an = al + am<<(uint(e)%64)
	bd = I * F
	ao = bd + E*H
	ap = ao + C*K
	aq = ap + G*D
	ar = an + (j(v(aq)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(v(ao) < v(bd)))+base.I64_extend_i32_u(base.B2i32(v(ap) < v(ao)))+base.I64_extend_i32_u(base.B2i32(v(aq) < v(ap))))<<(uint(e)%64))
	be = I * D
	as = be + E*K
	at = ak + (j(v(as)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(v(as) < v(be)))<<(uint(e)%64))
	au = at + aq<<(uint(e)%64)
	av = ar + (base.I64_extend_i32_u(base.B2i32(v(at) < v(ak))) + base.I64_extend_i32_u(base.B2i32(v(au) < v(at))))
	bf = as << (uint(e) % 64)
	L = bf + I*K
	N = au + base.I64_extend_i32_u(base.B2i32(v(L) < v(bf)))
	O = av + base.I64_extend_i32_u(base.B2i32(v(N) < v(au)))
	aw = base.I64_extend_i32_u(base.B2i32(v(ag) < v(a9))) + base.I64_extend_i32_u(base.B2i32(v(ai) < v(ag))) + C*F + base.I64_extend_i32_u(base.B2i32(v(al) < v(ai))) + (base.I64_extend_i32_u(base.B2i32(v(am) < v(bc)))<<(uint(e)%64) | j(v(am)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(v(an) < v(al))) + base.I64_extend_i32_u(base.B2i32(v(ar) < v(an))) + base.I64_extend_i32_u(base.B2i32(v(av) < v(ar))) + base.I64_extend_i32_u(base.B2i32(v(O) < v(av)))
	if aw&281474976710656 == 0 {
		goto m
	}
	n = L
	o = N
	q = aw
	r = O
	h = aQ + -16382
n:
	if h < 32767 {
		goto o
	}
	c = 0
	d = s | 9223090561878065152
	goto a
l:
	w = l4 & 9223372036854775807
	aZ = 9223090561878065152
	if w == aZ {
		goto p
	}
	aN = base.B2i32(v(w) < v(aZ))
q:
	if aN != 0 {
		goto r
	}
	c = l3
	d = l4 | 140737488355328
	goto a
j:
	aM = base.B2i32(l1 == 0)
	goto k
r:
	if l1|(t^9223090561878065152) != 0 {
		goto s
	}
	if base.B2i32(l3|w == 0) == 0 {
		goto t
	}
	c = 0
	d = 9223231299366420480
	goto a
p:
	aN = base.B2i32(l3 == 0)
	goto q
s:
	if l3|(w^9223090561878065152) != 0 {
		goto u
	}
	V = 0
	if base.B2i32(l1|t == V) == 0 {
		goto v
	}
	c = V
	d = 9223231299366420480
	goto a
t:
	c = 0
	d = s | 9223090561878065152
	goto a
u:
	if l1|t != 0 {
		goto w
	}
	c = 0
	d = s
	goto a
v:
	c = V
	d = s | 9223090561878065152
	goto a
w:
	if l3|w == 0 {
		c = 0
		d = s
		goto a
	}
	if 281474976710655 < v(t) {
		Y = l1
		Z = g
		aa = aW
		S = 0
		goto x
	}
	aO = b + 80
	bo = base.B2i32(g == 0)
	if g == 0 {
		goto y
	}
	a0 = g
z:
	if g == 0 {
		goto A
	}
	a1 = 0
B:
	R = base.I32_wrap_i64(base.I64_clz(a0) + a1)
	y = R + -15
	if y&64 == 0 {
		goto C
	}
	W = 0
	X = l1 << (uint(base.I64_extend_i32_u(R+-79)) % 64)
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8))) = X
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	bq = *J(p.Add(a, v(u(b))+80))
	Y = bq
	Z = a3
	aa = j(v(a3) >> 32)
	S = 16 - R
x:
	if 281474976710655 < v(w) {
		A = Y
		B = l3
		ad = l
		ae = Z
		af = aa
		U = S
		goto b
	}
	aP = b + 64
	bp = base.B2i32(l == 0)
	if l == 0 {
		goto D
	}
	a4 = l
E:
	if l == 0 {
		goto F
	}
	a5 = 0
G:
	T = base.I32_wrap_i64(base.I64_clz(a4) + a5)
	z = T + -15
	if z&64 == 0 {
		goto H
	}
	ab = 0
	ac = l3 << (uint(base.I64_extend_i32_u(T+-79)) % 64)
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8))) = ac
	br = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	bs = *J(p.Add(a, v(u(b))+64))
	A = Y
	B = bs
	ad = br
	ae = Z
	af = aa
	U = S - T + 16
	goto b
y:
	a0 = l1
	goto z
A:
	a1 = 64
	goto B
C:
	if y == 0 {
		W = l1
		X = g
		goto c
	}
	a2 = base.I64_extend_i32_u(y)
	W = l1 << (uint(a2) % 64)
	X = j(v(l1)>>(uint(base.I64_extend_i32_u(64-y))%64)) | g<<(uint(a2)%64)
	goto c
D:
	a4 = l3
	goto E
F:
	a5 = 64
	goto G
H:
	if z == 0 {
		ab = l3
		ac = l
		goto d
	}
	a6 = base.I64_extend_i32_u(z)
	ab = l3 << (uint(a6) % 64)
	ac = j(v(l3)>>(uint(base.I64_extend_i32_u(64-z))%64)) | l<<(uint(a6)%64)
	goto d
m:
	ax = 63
	P = 1
	n = L << (uint(P) % 64)
	o = j(v(L)>>(uint(ax)%64)) | N<<(uint(P)%64)
	q = aw<<(uint(P)%64) | j(v(O)>>(uint(ax)%64))
	r = O<<(uint(P)%64) | j(v(N)>>(uint(ax)%64))
	h = aQ + -16383
	goto n
o:
	if 0 < h {
		goto I
	}
	f = 1 - h
	if 127 < u(f) {
		goto J
	}
	aR = b + 48
	k = h + 127
	if k&64 == 0 {
		goto K
	}
	ay = 0
	az = n << (uint(base.I64_extend_i32_u(h+63)) % 64)
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8))) = az
	aS = b + 32
	if k&64 == 0 {
		goto L
	}
	aA = 0
	aB = r << (uint(base.I64_extend_i32_u(h+63)) % 64)
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8))) = aB
	aT = b + 16
	if f&64 == 0 {
		goto M
	}
	aC = j(v(o) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aD = 0
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 8))) = aD
	if f&64 == 0 {
		goto N
	}
	aE = j(v(q) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	aF = 0
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aF
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	bu = *J(p.Add(a, v(u(b))+16))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	bx = *J(p.Add(a, v(u(b))+40))
	by = *J(p.Add(a, v(u(b))+24))
	bz = *J(p.Add(a, v(u(b))+8))
	bA = *J(p.Add(a, u(b)))
	aG = bt | bu | base.I64_extend_i32_u(base.B2i32(bv|bw != 0))
	Q = bx | by
	bk = bz
	x = bA
O:
	aH = bk | s
	if Q == j(-9223372036854775807-1) {
		goto P
	}
	aU = base.B2i32(-1 < Q)
Q:
	if aU != 0 {
		goto R
	}
	bl = x + 1
	c = bl
	d = aH + base.I64_extend_i32_u(base.B2i32(bl == 0))
	goto a
I:
	aG = n
	Q = o
	bk = base.I64_extend_i32_u(h)<<48 | q&281474976710655
	x = r
	goto O
J:
	c = 0
	d = s
	goto a
K:
	if k == 0 {
		ay = n
		az = o
		goto e
	}
	bg = base.I64_extend_i32_u(k)
	ay = n << (uint(bg) % 64)
	az = j(v(n)>>(uint(base.I64_extend_i32_u(64-k))%64)) | o<<(uint(bg)%64)
	goto e
L:
	if k == 0 {
		aA = r
		aB = q
		goto f
	}
	bh = base.I64_extend_i32_u(k)
	aA = r << (uint(bh) % 64)
	aB = j(v(r)>>(uint(base.I64_extend_i32_u(64-k))%64)) | q<<(uint(bh)%64)
	goto f
M:
	if f == 0 {
		aC = n
		aD = o
		goto g
	}
	bi = base.I64_extend_i32_u(f)
	aC = o<<(uint(base.I64_extend_i32_u(64-f))%64) | j(v(n)>>(uint(bi)%64))
	aD = j(v(o) >> (uint(bi) % 64))
	goto g
N:
	if f == 0 {
		aE = r
		aF = q
		goto h
	}
	bj = base.I64_extend_i32_u(f)
	aE = q<<(uint(base.I64_extend_i32_u(64-f))%64) | j(v(r)>>(uint(bj)%64))
	aF = j(v(q) >> (uint(bj) % 64))
	goto h
R:
	if aG|(Q^j(-9223372036854775807-1)) == 0 {
		goto S
	}
	c = x
	d = aH
	goto a
P:
	aU = base.B2i32(aG == 0)
	goto Q
S:
	bm = x + x&1
	c = bm
	d = aH + base.I64_extend_i32_u(base.B2i32(v(bm) < v(x)))
	goto a
}
func Fn14598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, h, al, am, an, ao, aT, ap, aq, ar, as, aU, aV, r, at, aW i
	var aX, aY, aZ, b, a0, a1, C, au, a2, D, av, f, aw, E, a3, a4 i
	var a5, ax, l, a6, F, G, a7, a8, H, ay, s, az, K, aA, L, a9 i
	var N, O, ba, P, Q, bb, bc, bd, be, bf, t, d, e, bg, bh, bi i
	var aB, bj, bk, w, o, R, bl, bm, x, aC, aD, aE, aF, S, y, q i
	var bn, c, bo, bp, T, aG, bq, U, aH, g, aI, V, br, bs, bt, aJ i
	var n, bu, W, X, bv, bw, Y, aK, z, aL, Z, aM, aa, bx, ab, ac i
	var by, ad, ae, bz, bA, bB, bC, bD, bE, bF, aN, aO, aP, af, bG, bH i
	var ag i
	var A, bI, aQ, ah, ai, bJ, aj, aR, bK, bL, ak, bM, bN j
	_, _, _, _, _, _ = bb, be, bz, bC, bE, bG
	aS = m.G0
	h = aS - 16
	m.G0 = h
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.B2i32(A == 0) == 0 {
		goto n
	}
	ag = 0
e:
	m.G0 = h + 16
	return ag
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 172, 4)))
	am = 0
	an = i(*B(p.Add(a, v(u(l2))+168)))
	ao = base.B2i32(am < al) | an
	if ao&1 == am {
		goto o
	}
	aT = *I(p.Add(a, v(u(l1))+20))
	ap = *I(p.Add(a, v(u(l1))+16))
	aq = aT - ap
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	aQ = *J(p.Add(a, v(u(l1))+8))
	ar = base.I32_wrap_i64(bI - aQ)
	if u(aq) < u(ar) {
		goto p
	}
	as = ar
q:
	aj = A
	r = as
	at = ap
	aR = aQ
r:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	aX = Fn52216(m, aW, at, r, aR, 20)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto s
	}
f:
	ag = -1
	goto e
t:
	bG = Fn9629(m, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
s:
	t = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l1))+24)) = t + r
	if ao&1 == 0 {
		ak = aj
		af = r
		goto u
	}
	d = t
	e = 0
v:
	if al < 1 {
		goto w
	}
	bg = *I(p.Add(a, v(u(l1))+20))
	if u(bg) <= u(d+4) {
		y = d
		q = e
		goto b
	}
w:
	bh = *I(p.Add(a, v(u(l2))+172))
	if bh < 1 {
		goto x
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = bi
g:
	o = d + w
	R = *I(p.Add(a, v(u(l1))+20))
	if u(R) <= u(o) {
		y = d
		q = e
		goto b
	}
	if an&1 == 0 {
		goto y
	}
	if u(R) <= u(o+4) {
		y = d
		q = e
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	x = bl + 4
z:
	if u(o) <= u(R-x) {
		goto A
	}
	if e != 0 {
		goto B
	}
	aC = x + w
C:
	aD = 1
	if u(aD) < u(e) {
		goto D
	}
	aE = aD
E:
	aN = d
	aO = aC
	aP = aE
F:
	ak = base.I64_extend_i32_u(aP)
	af = aN - t + aO
u:
	*I(p.Add(a, u(l1))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = ak
	bM = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l1))+8)) = bM + base.I64_extend_i32_u(af)
	bN = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l1))+32)) = bN - ak
	ag = af
	goto e
G:
	Fn52178(m, 1038, 1024, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = Fn9626(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = 0
	au = Fn64572(m, a1, 65536, C, C)
	a = m.M
	if au == C {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
H:
	a2 = *I(p.Add(a, u(b)))
	D = 0
	av = Fn64572(m, a2, 2, D, D)
	a = m.M
	if av == D {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 13131
I:
	f = 0
J:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 1))))
	if aw == 47 {
		goto h
	}
	if aw == 92 {
		goto h
	}
	f = f + -1
	goto J
o:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if ah == 0 {
		goto G
	}
	aU = *I(p.Add(a, u(l2)))
	if v(A) < v(ah) {
		goto K
	}
	ai = ah
L:
	bJ = *J(p.Add(a, v(u(l1))+8))
	aV = *I(p.Add(a, v(u(l1))+16))
	aj = ai
	r = aU * base.I32_wrap_i64(ai)
	at = aV
	aR = bJ
	goto r
p:
	as = aq
	goto q
K:
	ai = A
	goto L
a:
	return 0
h:
	E = 0
	if f != -6 {
		l = E
		goto c
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 1))))
	if a3 != 112 {
		l = E
		goto c
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 1))))
	if a4 != 108 {
		l = E
		goto c
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[4]))), 0, 1))))
	if a5 == 95 {
		goto M
	}
	ax = 0
N:
	l = ax
c:
	if l == 0 {
		goto i
	}
	a6 = *I(p.Add(a, u(b)))
	F = 0
	G = Fn64572(m, a6, 512, F, F)
	a = m.M
	if G == F {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = l
	a7 = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = a7
i:
	a8 = *I(p.Add(a, u(b)))
	H = 0
	ay = Fn64572(m, a8, 128, H, H)
	a = m.M
	if ay == H {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 1751
O:
	s = 28
P:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[5]))), 0, 1))))
	if az == 47 {
		goto j
	}
	if az == 92 {
		goto j
	}
	K = -1
	aA = s + K
	if aA != K {
		s = aA
		goto P
	}
	L = K
Q:
	a9 = *I(p.Add(a, u(b)))
	N = 0
	O = Fn64572(m, a9, 64, N, N)
	a = m.M
	if O == N {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 27 - L
	*I(p.Add(a, u(O))) = L + 504569
R:
	ba = *I(p.Add(a, u(b)))
	P = 0
	Q = Fn64572(m, ba, 256, P, P)
	a = m.M
	if Q == P {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 14
	*I(p.Add(a, u(Q))) = 234007
S:
	bb = Fn9627(m, b, 13131, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto T
	}
	goto t
M:
	ax = 305676
	goto N
T:
	bd = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	be = Fn9629(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
j:
	L = s
	goto Q
b:
	if q != 0 {
		aN = y
		aO = 0
		aP = q
		goto F
	}
	Fn52178(m, 1038, 1024, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = Fn9626(m, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = 0
	aG = Fn64572(m, bp, 65536, T, T)
	a = m.M
	if aG == T {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 1
U:
	bq = *I(p.Add(a, u(c)))
	U = 0
	aH = Fn64572(m, bq, 2, U, U)
	a = m.M
	if aH == U {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 13131
V:
	g = 0
W:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if aI == 47 {
		goto k
	}
	if aI == 92 {
		goto k
	}
	g = g + -1
	goto W
X:
	y = aF
	q = S
	goto b
x:
	aB = *I(p.Add(a, v(u(l2))+4))
	bj = *I(p.Add(a, v(u(l2))+48))
	if bj != 0 {
		w = aB
		goto g
	}
	bk = *I(p.Add(a, v(u(l2))+8))
	w = aB - bk
	goto g
y:
	bm = *I(p.Add(a, v(u(l2))+16))
	x = bm
	goto z
A:
	aF = o + x
	S = e + 1
	if v(base.I64_extend_i32_u(S)) < v(aj) {
		d = aF
		e = S
		goto v
	}
	goto X
B:
	aC = 0
	goto C
D:
	aE = e
	goto E
k:
	V = 0
	if g != -6 {
		n = V
		goto d
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 1))))
	if br != 112 {
		n = V
		goto d
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if bs != 108 {
		n = V
		goto d
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 1))))
	if bt == 95 {
		goto Y
	}
	aJ = 0
Z:
	n = aJ
d:
	if n == 0 {
		goto l
	}
	bu = *I(p.Add(a, u(c)))
	W = 0
	X = Fn64572(m, bu, 512, W, W)
	a = m.M
	if X == W {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = n
	bv = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = bv
l:
	bw = *I(p.Add(a, u(c)))
	Y = 0
	aK = Fn64572(m, bw, 128, Y, Y)
	a = m.M
	if aK == Y {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 1821
aa:
	z = 28
ab:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[5]))), 0, 1))))
	if aL == 47 {
		goto m
	}
	if aL == 92 {
		goto m
	}
	Z = -1
	aM = z + Z
	if aM != Z {
		z = aM
		goto ab
	}
	aa = Z
ac:
	bx = *I(p.Add(a, u(c)))
	ab = 0
	ac = Fn64572(m, bx, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 27 - aa
	*I(p.Add(a, u(ac))) = aa + 504569
ad:
	by = *I(p.Add(a, u(c)))
	ad = 0
	ae = Fn64572(m, by, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 14
	*I(p.Add(a, u(ae))) = 234007
ae:
	bz = Fn9627(m, c, 13131, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto af
	}
	bE = Fn9629(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto f
Y:
	aJ = 305676
	goto Z
af:
	bB = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	bC = Fn9629(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
m:
	aa = z
	goto ac
}
func Fn14682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, aU, d, P, aV, aW, aX, aY, aZ, a0, Q, c, aa, ab, ac, ad i
	var ae, af, l, ag, a1, ah, a2, a3, a4, a5, ai, a6, a7, a8, a9, R i
	var ba, bb, bc, S, s, bd, aj, be, ak, bf, bg, n, bh, bi, bj, bk i
	var al, bl, bm, bn, am, A, an, bo, bp, bq, br, ao, bs, bt, bu, bv i
	var bw, ap, bx, C, D, by, aq, ar, bz, E, t, T, V, as, at, bA i
	var au, av, aw, w, W, bB, ax, x, F, bC, bD, ay, bE, bF, az, bG i
	var aA, bH, bI, aB, X, G, aC, aD, e, bJ, f, aE, aF, bK, K, y i
	var aG, aH, aI, bL, bM, bN, bO, bP, bQ, bR, bS, L, bT, N, aJ, bU i
	var bV, bW, bX, o, O, aK, bY, bZ, aL, b0, b1, b2, b3, q, g, b4 i
	var b5, aM, b6, b7, b8, b9, Y, ca, cb, z, aN, aO, aP, cc, cd, Z i
	var ce, aQ, cf, cg, ch, ci, cj, ck, cl, cm, aR, cn, co, cp, cq, r i
	var cr, cs, aS j
	_, _ = bR, ca
	aT = 0
	aU = m.G0
	d = aU - 432
	m.G0 = d
	cr = *J(p.Add(a, base.MemoryEA(m, 0, 14770032, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = cr
	P = *I(p.Add(a, v(u(l0))+v(k[6])))
	if P == aT {
		goto r
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 108, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(aX))
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	Fn14681(m, d+8, l0, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	Q = *I(p.Add(a, v(u(d))+8))
	c = *I(p.Add(a, v(u(l0))+v(k[7])))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if l1 == 0 {
		goto s
	}
	ad = aa
	ae = c + 40
t:
	af = 0
	l = *I(p.Add(a, v(u(l0))+1184))
	if l == af {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if ag == 64 {
		goto u
	}
	if ag != 2 {
		goto b
	}
u:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 14236, 4)))
	if a1 == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l))+1508))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 108, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l))+v(k[8])))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, ai)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 2 {
		goto b
	}
	R = *I(p.Add(a, v(u(l))+v(k[8])))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 141, 1))))
	if ba != 0 {
		goto b
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 14240, 1))))
	if bb != 0 {
		goto b
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6924, 1))))
	if bc != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+1024))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 17905328, 4)))
	if bd&524288 == 0 {
		goto v
	}
	if 52 <= u(s) {
		n = 1
		goto c
	}
	n = base.I32_wrap_i64(j(base.Ui64(j(2216065685782527)) >> (uint(base.I64_extend_i32_u(s)) % 64)))
c:
	if n&1 == 0 {
		goto b
	}
	bh = i(*B(p.Add(a, v(u(l0))+v(k[9]))))
	if bh != 0 {
		goto b
	}
	bi = *I(p.Add(a, u(R)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+-12)), 0, 4)))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+bj)), 140, 2))))
	if bk != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 72, 4)))
	if bl != 3 {
		goto w
	}
	bm = i(*B(p.Add(a, v(u(l0))+v(k[10]))))
	if bm != 1 {
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 600, 4)))
	if bn != 1237 {
		goto b
	}
w:
	am = 1
	if Q == 0 {
		goto x
	}
	C = 1
	D = am
g:
	by = *I(p.Add(a, v(u(l0))+v(k[11])))
	if by == 0 {
		E = C
		t = ad
		T = ae
		V = af
		as = D
		goto j
	}
	aq = 0
	if l1 == aq {
		r = aq
		goto d
	}
	ar = 0
	Fn52178(m, 1422, ar, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	r = 2
d:
	m.G0 = d + 432
	return r
a:
	return 0
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 8))) = 0
	at = 0
	base.MemoryFill(m, d+8, i(0), i(413))
	if t == 0 {
		q = E
		g = at
		goto f
	}
	if E != 0 {
		q = E
		g = at
		goto f
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if bA != 0 {
		goto y
	}
	au = 0
	if l1 != 0 {
		goto z
	}
	av = au
A:
	aw = c + av + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = 0
	o = au
	O = aw
h:
	aK = 0
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l1<<4)), 8, 1))))
	if bY != 0 {
		q = aK
		g = o
		goto f
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if bZ < 2 {
		q = aK
		g = o
		goto f
	}
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 24, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i) i)(m, aL, l0, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	q = b2
	g = o
f:
	if l1 == 0 {
		goto k
	}
	if q != 0 {
		goto k
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 164, 4)))
	if b4 != 2 {
		goto l
	}
	*I(p.Add(a, v(u(T))+164)) = 3
l:
	b5 = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 16, 4)))
	b8 = m.T0[b7].(func(*base.Module, i, i, i) i)(m, aM, l0, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		Y = g
		goto i
	}
	z = b5
	aN = g
	aO = 1
B:
	if aN == 0 {
		goto m
	}
	aP = *I(p.Add(a, v(u(d))+24))
	if aP == 0 {
		goto m
	}
	Fn15025(m, l0+776, 2, aP)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	if V != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if cd != 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+40)) = -1
D:
	aS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = aS
	Z = 0
	*I(p.Add(a, v(u(c))+308)) = Z
	*J(p.Add(a, v(u(c))+296)) = aS
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(Z)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(Z)
	Fn52153(m, c+220)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6236, 4))) = 0
C:
	if a0&1 == 0 {
		goto E
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	*I(p.Add(a, v(u(l0))+v(k[12]))) = ce & -2
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	if aO != 0 {
		goto F
	}
	Fn44975(m, aQ, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
e:
	if as == 0 {
		r = z
		goto d
	}
	aR = *I(p.Add(a, v(u(l0))+1184))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 52, 4)))
	m.T0[co].(func(*base.Module, i, i))(m, aR, z)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, v(u(l0))+v(k[12])))
	*I(p.Add(a, v(u(l0))+v(k[12]))) = cq & -2
	r = z
	goto d
b:
	C = Q
	D = 0
	goto g
G:
	ap = 0
	bx = *I(p.Add(a, v(u(l0))+v(k[11])))
	if bx == ap {
		goto H
	}
	r = 0
	goto d
s:
	ab = c + 40
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aa != 0 {
		goto G
	}
	ad = ac
	ae = ab
	goto t
v:
	if s == 9 {
		goto I
	}
	if s != 1 {
		n = 0
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 524, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 156, 1))))
	if be&1 != 0 {
		goto J
	}
	ak = 1
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 169, 1))))
	if bf != ak {
		n = ak
		goto c
	}
J:
	n = 0
	goto c
I:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1026, 1))))
	n = bg ^ 1
	goto c
x:
	A = *I(p.Add(a, v(u(l0))+1184))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1508, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 108, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, an)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		C = 0
		D = am
		goto g
	}
	ao = 1
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 14236, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 141, 1))) = b(ao)
	bt = *I(p.Add(a, u(A)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	C = bv
	D = ao
	goto g
H:
	E = Q
	t = ac
	T = ab
	V = 1
	as = ap
	goto j
i:
	ca = Fn14683(m, l0, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	z = 1
	aN = Y
	aO = 0
	goto B
y:
	w = t
	W = 0
n:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))))
	ax = bB & 1
	x = W + ax
	F = *I(p.Add(a, u(w)))
	if l1 != 0 {
		goto K
	}
	bC = *I(p.Add(a, v(u(l0))+v(k[13])))
	bD = *I(p.Add(a, v(u(l0))+v(k[14])))
	if bD < 0 {
		goto L
	}
	ay = l0 + 4604
M:
	bE = *I(p.Add(a, v(u(w))+4))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	az = ay + bF*36
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	if bG == 0 {
		goto o
	}
	if ax == 0 {
		goto o
	}
	aA = az + 20
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 1))))
	bI = bH | 1
	*B(p.Add(a, v(u(aA))+8)) = b(bI)
o:
	if F != 0 {
		w = F
		W = x
		goto n
	}
	X = 0
p:
	G = c + X + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = x
	aC = V | base.B2i32(x == 0)
	aD = l2 | aC
	if aD != 0 {
		goto q
	}
	e = d + 28
	bJ = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(bJ)
	f = 0
N:
	aE = e + f
	if f == 192 {
		goto O
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+7)), 0, 1))) = b(aF)
	if aF != 0 {
		f = f + 1
		goto N
	}
P:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	K = 0
	y = f + 8
Q:
	aG = e + y
	if K == 192 {
		goto R
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(aH)
	aI = 1
	if aH != 0 {
		K = K + aI
		y = y + aI
		goto Q
	}
S:
	bM = y + -5
	*H(p.Add(a, u(e))) = h(bM)
	bN = i(*H(p.Add(a, v(u(e))+2)))
	bO = y - bN + -8
	*H(p.Add(a, v(u(e))+4)) = h(bO)
	*I(p.Add(a, v(u(d))+428)) = 1772
	*I(p.Add(a, v(u(d))+424)) = 508768
	*I(p.Add(a, v(u(d))+24)) = 0
	*J(p.Add(a, v(u(d))+8)) = 8589934592
	cs = j(*U(p.Add(a, v(u(l0))+1500)))
	bP = Fn15017(m, l0+776, d+8, cs)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto q
	}
	bR = Fn14683(m, l0, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	r = 1
	goto d
z:
	av = 16
	goto A
T:
	X = aB
	goto p
K:
	aB = 16
	if 1 < u(x) {
		X = aB
		goto p
	}
	if F != 0 {
		w = F
		W = x
		goto n
	}
	goto T
L:
	ay = bC
	goto M
q:
	L = aD ^ 1
	if aC != 0 {
		o = L
		O = G
		goto h
	}
	bT = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	N = t
U:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 1))))
	if bU&1 == 0 {
		goto V
	}
	bV = *I(p.Add(a, v(u(N))+4))
	if bV != bT {
		goto W
	}
V:
	if aJ != 0 {
		N = aJ
		goto U
	}
	o = L
	O = G
	goto h
O:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+7)), 0, 1))) = b(bK)
	goto P
R:
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(bL)
	goto S
W:
	bW = Fn15141(m, l0, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		Y = L
		goto i
	}
	o = L
	O = G
	goto h
k:
	if q != 0 {
		Y = g
		goto i
	}
	goto l
E:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if ci != 64 {
		goto e
	}
	cj = *I(p.Add(a, v(u(l0))+1184))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 14180, 4)))
	if z^1|base.B2i32(ck == 0) != 0 {
		goto e
	}
	cl = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44975(m, cl, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto e
F:
	Fn28456(m, l0, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn44974(m, aQ, l0, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a5, e, ae, af, a6, a7, R, ag, ah, a8, a9, ba, ai, aj, bb, S i
	var ak, al, k, n, T, bc, am, bd, be, bf, bg, bh, bi, bj, an, o i
	var ao, bk, w, bl, bm, bn, bo, bp, bq, ap, F, br, bs, bt, bu, bv i
	var bw, bx, x, aq, ar, by, U, bz, f, V, as, at, G, au, W, K i
	var bA, av, L, bB, aw, ax, y, bC, z, A, bD, bE, N, X, ay, bF i
	var bG, az, aA, bH, aB, bI, bJ, aC, bK, aD, aE, aF, d, Y, Z, bL i
	var aG, bM, bN, bO, O, aa, bP, bQ, aH, aI, bR, bS, bT, bU, bV, bW i
	var q, aJ, aK, aL, ab, C, aM, bX, aN, bY, bZ, b0, b1, b2, b3, aO i
	var ac, aP, c, aQ, aR, l, r, P, b4, aS, b5, b6, b7, b8, b9, ca i
	var cb, aT, cc, cd, aU, ce, aV, aW, s, aX, g, cf, cg, ch, t, ci i
	var cj, ck, cl, cm, D, aY, aZ, cn, co, cp, a0, cq, E, cr, cs, ct i
	var cu, cv, cw, a1, Q, cx, cy, cz, cA, cB, cC, cD, cE, cF, ad, a2 i
	var a3, cG, cH, cI, a4, cJ, cK i
	var cL, cM, cN, cO, cP, cQ j
	_ = bw
	a5 = m.G0
	e = a5 - 33296
	m.G0 = e
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	af = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 364, 4)))
	if a6 == 0 {
		S = af
		goto n
	}
	a7 = *I(p.Add(a, v(u(l1))+48))
	R = a7
	ag = 0
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 256, 4)))
	m.T0[a9].(func(*base.Module, i, i))(m, ah, l3-ae)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ai = ag + 1
	aj = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 364, 4)))
	if u(ai) < u(bb) {
		R = R + 4
		ag = ai
		goto o
	}
	S = aj
n:
	if l4 == 0 {
		U = S
		goto i
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al == 0 {
		U = S
		goto i
	}
	k = 0
	n = al
	T = ak
p:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc+i(u(am)>>3))), 0, 1))))
	if i(u(bd)>>(uint(am&7)%32))&1 == 0 {
		x = k
		goto c
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	if be == 0 {
		x = k
		goto c
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 136, 1))))
	if bf&1 != 0 {
		x = k
		goto c
	}
	bg = *I(p.Add(a, u(n)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 168, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 252 {
		x = k
		goto c
	}
	an = e + 528 + k<<3
	o = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ao = 0
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	w = bk + ao
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	switch bl + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
		ap = ao
	}
u:
	F = ap
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = F
	br = *I(p.Add(a, v(u(o))+4))
	bs = *I(p.Add(a, v(u(o))+156))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(br+bs)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = bt
	bu = *I(p.Add(a, u(o)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 136, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, o)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = k + 1
c:
	aq = T + 4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar != 0 {
		k = x
		n = ar
		T = aq
		goto p
	}
	by = *I(p.Add(a, u(l1)))
	U = by
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 8))) = 0
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 364, 4)))
	*I(p.Add(a, v(u(e))+516)) = bz
	*I(p.Add(a, v(u(e))+512)) = e
	f = e + 512
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	as = 7
	at = V + as
	G = i(-2) << (uint(at&as) % 32)
	au = *I(p.Add(a, u(f)))
	if V != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = au
w:
	*I(p.Add(a, v(u(f))+8)) = 0
	*B(p.Add(a, v(u(f))+11)) = b(G)
g:
	K = *I(p.Add(a, v(u(e))+512))
	bA = *I(p.Add(a, v(u(e))+516))
	av = i(u(bA+31)>>3) & 536870908
	if av == 0 {
		goto x
	}
	base.MemoryFill(m, K, i(255), av)
x:
	L = e + 512
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aw = 31
	ax = 5
	y = i(u(bB+aw) >> (uint(ax) % 32))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	z = i(u(bC+aw) >> (uint(ax) % 32))
	if u(y) < u(z) {
		goto y
	}
	A = z
z:
	if A == 0 {
		goto A
	}
	bD = *I(p.Add(a, u(L)))
	bE = *I(p.Add(a, u(l2)))
	N = bD
	X = bE
	ay = A
B:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(N))) = bF & bG
	az = 4
	aA = ay + -1
	if aA != 0 {
		N = N + az
		X = X + az
		ay = aA
		goto B
	}
A:
	if u(z) < u(y) {
		goto C
	}
	bH = *I(p.Add(a, u(L)))
	aB = bH + y<<2 + -4
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, u(aB))) = bI & (bJ ^ -1)
C:
	if u(z) <= u(y) {
		goto j
	}
	aC = (z - A) << 2
	if aC == 0 {
		goto j
	}
	bK = *I(p.Add(a, u(L)))
	base.MemoryFill(m, bK+A<<2, i(0), aC)
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if aE != 0 {
		goto D
	}
	ac = 0
k:
	aP = 0
	c = ac
E:
	if l4 == 0 {
		goto l
	}
	aQ = *I(p.Add(a, v(u(l1))+176))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if aR == 0 {
		goto l
	}
	l = 0
	r = aR
	P = aQ
F:
	b4 = *I(p.Add(a, u(l2)))
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 2))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4+i(u(aS)>>3))), 0, 1))))
	if i(u(b5)>>(uint(aS&7)%32))&1 == 0 {
		D = l
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	if b6 == 0 {
		D = l
		goto d
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 136, 1))))
	if b7&1 != 0 {
		D = l
		goto d
	}
	b8 = *I(p.Add(a, u(r)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 168, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, r)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 252 {
		D = l
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 128, 4)))
	aU = m.T0[cd].(func(*base.Module, i, i) i)(m, aT, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aV = e + 528 + l<<3
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	s = *I(p.Add(a, u(P)))
	aX = *I(p.Add(a, u(aV)))
	if u(aU) < u(aX) {
		goto G
	}
	g = aX
H:
	if g == 0 {
		goto I
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cf+cg)), 0, 4)))
	base.MemoryCopy(m, aW, ch, g)
I:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4)))
	switch ci + -1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
	}
e:
	cl = *I(p.Add(a, v(u(s))+4))
	cm = *I(p.Add(a, v(u(s))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(cl+cm)), 0, 4))) = aW
	D = l + 1
d:
	aY = P + 4
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if aZ != 0 {
		l = D
		r = aZ
		P = aY
		goto F
	}
l:
	if c == 0 {
		goto N
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(cn+co)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = cp
	a0 = 0
	cq = *I(p.Add(a, v(u(c))+4))
	E = cq + a0
	cr = *I(p.Add(a, v(u(c))+156))
	switch cr + -1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		a1 = a0
	}
S:
	Q = a1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = Q
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	*I(p.Add(a, v(u(c))+160)) = cy
	*I(p.Add(a, v(u(c))+204)) = cx
	cP = *J(p.Add(a, v(u(c))+168))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 8)))
	*J(p.Add(a, v(u(c))+168)) = cQ
	cz = i(*B(p.Add(a, v(u(c))+176)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
	*B(p.Add(a, v(u(c))+176)) = b(cA)
	*B(p.Add(a, v(u(c))+220)) = b(cz)
	*J(p.Add(a, v(u(c))+212)) = cP
	cB = *I(p.Add(a, v(u(c))+164))
	cC = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+164)) = cC
	*I(p.Add(a, v(u(c))+208)) = cB
N:
	cD = *I(p.Add(a, u(l1)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 364, 4)))
	if cE == 0 {
		goto T
	}
	cF = *I(p.Add(a, v(u(l1))+48))
	ad = cF
	a2 = 0
U:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 256, 4)))
	m.T0[cH].(func(*base.Module, i, i))(m, a3, ae-l3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a4 = a2 + 1
	cJ = *I(p.Add(a, u(l1)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 364, 4)))
	if u(a4) < u(cK) {
		ad = ad + 4
		a2 = a4
		goto U
	}
T:
	m.G0 = e + 33296
	return aP
a:
	return 0
t:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ap = bq
	goto u
s:
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	F = bo | bp<<16
	goto f
r:
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	F = bn
	goto f
q:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	F = bm
	goto f
v:
	W = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = au + i(u(V+31)>>(uint(W)%32))&536870908 + -4
	switch i(u(at)>>(uint(W)%32)) & W {
	default:
		goto w
	case 1:
		goto V
	case 2:
		goto W
	case 3:
	}
	*I(p.Add(a, v(u(f))+8)) = -16777216
	*B(p.Add(a, v(u(f))+10)) = b(G)
	goto g
W:
	*I(p.Add(a, v(u(f))+8)) = -256
	*B(p.Add(a, v(u(f))+9)) = b(G)
	goto g
V:
	*I(p.Add(a, v(u(f))+8)) = -1
	*B(p.Add(a, v(u(f))+8)) = b(G)
	goto g
y:
	A = y
	goto z
D:
	aF = *I(p.Add(a, v(u(e))+524))
	d = aE
	Y = aD
	Z = 0
X:
	bL = *I(p.Add(a, u(l2)))
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL+i(u(aG)>>3))), 0, 1))))
	if i(u(bM)>>(uint(aG&7)%32))&1 == 0 {
		q = Z
		goto m
	}
	if u(aF) < u(K) {
		goto Y
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 20, 4)))
	O = K
	aa = bO
Z:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(O))) = bP | bQ
	aH = 4
	aI = O + aH
	if u(aI) <= u(aF) {
		O = aI
		aa = aa + aH
		goto Z
	}
Y:
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 376, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		q = Z
		goto m
	}
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8)))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 8)))
	*J(p.Add(a, v(u(d))+160)) = cM
	*J(p.Add(a, v(u(d))+204)) = cL
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 8)))
	cO = *J(p.Add(a, v(u(d))+168))
	*J(p.Add(a, v(u(d))+212)) = cO
	bV = i(*B(p.Add(a, v(u(d))+176)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 1))))
	*B(p.Add(a, v(u(d))+176)) = b(bW)
	*B(p.Add(a, v(u(d))+220)) = b(bV)
	*J(p.Add(a, v(u(d))+168)) = cN
	q = d
m:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if aJ != 0 {
		d = aJ
		Y = Y + 4
		Z = q
		goto X
	}
	aK = *I(p.Add(a, v(u(l1))+176))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL == 0 {
		ac = q
		goto k
	}
	ab = aK + 4
	C = aL
aa:
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 2))))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(u(aM)>>3))), 0, 1))))
	if i(u(bX)>>(uint(aM&7)%32))&1 == 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	if aN == 0 {
		goto b
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 1))))
	if bY&1 != 0 {
		goto b
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	b0 = Fn13080(m, bZ, C, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 72, 4)))
	if b3 != 3 {
		goto b
	}
	aP = 1
	c = q
	goto E
ab:
	ac = q
	goto k
b:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aO != 0 {
		ab = ab + 4
		C = aO
		goto aa
	}
	goto ab
G:
	g = aU
	goto H
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
	goto e
L:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(g)
	cj = i(u(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(cj)
	ck = i(u(g) >> 8)
	*B(p.Add(a, v(u(t))+1)) = b(ck)
	goto e
K:
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(g)
	goto e
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(g)
	goto e
R:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a1 = cw
	goto S
Q:
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	Q = cu | cv<<16
	goto h
P:
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	Q = ct
	goto h
O:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Q = cs
	goto h
}
func Fn16099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, w, b, x, y, n, e, z, o, k, A, C, D, E, F, G i
	var H, K, L, N, O, P, f, Q, R, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, q, af, ag, c, ah, r, ai, aj, ak, al, am i
	var g, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s i
	var aB, aC, d, aD, t, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB i
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	_, _, _, _, _ = D, W, as, aO, a3
	l = 0
	w = m.G0
	b = w - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l
	*I(p.Add(a, v(u(b))+116)) = l
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(b))+120)) = x
	*I(p.Add(a, v(u(b))+112)) = b + 116
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bC = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 1))))
	n = b + 112
	e = Fn9646(m, b+56, 9970928)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 16
	k = Fn52206(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	if k == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bC
	*I(p.Add(a, u(k))) = 9971128
	*I(p.Add(a, v(u(k))+4)) = 0
k:
	D = Fn28845(m, b+104, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto m
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
m:
	*I(p.Add(a, v(u(b))+92)) = 0
	*I(p.Add(a, v(u(b))+88)) = 9971128
	P = *I(p.Add(a, v(u(l0))+8))
	bE = j(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 1))))
	*J(p.Add(a, v(u(b))+96)) = bE
	f = Fn9646(m, b+56, 9970950)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+88))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b+88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	W = Fn28845(m, b+104, f, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ac {
		goto n
	}
	ad = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
n:
	q = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	c = Fn9782(m, b+76, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+56)) = 9823728
	*I(p.Add(a, v(u(b))+60)) = 0
	r = b + 64
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ai < 0 {
		goto o
	}
	bG = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bG
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = aj
p:
	g = Fn9646(m, b+24, 9970963)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(b))+56))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, b+56)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	as = Fn28845(m, b+104, g, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ay {
		goto q
	}
	az = *I(p.Add(a, u(g)))
	aA = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
q:
	s = *I(p.Add(a, v(u(l0))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	d = Fn9782(m, b+44, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = 9823728
	*I(p.Add(a, v(u(b))+28)) = 0
	t = b + 32
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aE < 0 {
		goto r
	}
	bI = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bI
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = aF
s:
	h = Fn9646(m, b+12, 9970976)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *I(p.Add(a, v(u(b))+24))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 24, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, b+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	aO = Fn28845(m, b+104, h, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aU {
		goto t
	}
	aV = *I(p.Add(a, u(h)))
	aW = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
t:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = *I(p.Add(a, v(u(b))+104))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 24, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, b+104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	a3 = Fn28843(m, l1, (aY-aX)>>2, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	bo = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < bo {
		goto u
	}
	bp = *I(p.Add(a, v(u(b))+32))
	bq = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
u:
	br = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < br {
		goto v
	}
	bs = *I(p.Add(a, u(d)))
	bt = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
v:
	bu = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < bu {
		goto w
	}
	bv = *I(p.Add(a, v(u(b))+64))
	bw = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
w:
	bx = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bx {
		goto x
	}
	by = *I(p.Add(a, u(c)))
	bz = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
x:
	bA = *I(p.Add(a, v(u(b))+116))
	Fn15689(m, n, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto g
	}
	m.G0 = b + 128
	return 0
a:
	bl = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn15689(m, n, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto g
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
g:
	return 0
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto y
	}
	H = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
d:
	Y = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto z
	}
	aa = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
h:
	bh = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bi {
		goto A
	}
	bj = *I(p.Add(a, u(c)))
	bk = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
o:
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, r, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	goto p
b:
	bd = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < be {
		goto B
	}
	bf = *I(p.Add(a, v(u(b))+64))
	bg = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto h
e:
	au = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < av {
		goto C
	}
	aw = *I(p.Add(a, u(g)))
	ax = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
i:
	a9 = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ba {
		goto D
	}
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto b
r:
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, t, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto i
	}
	goto s
c:
	a5 = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < a6 {
		goto E
	}
	a7 = *I(p.Add(a, v(u(b))+32))
	a8 = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto i
f:
	aQ = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aR {
		goto F
	}
	aS = *I(p.Add(a, u(h)))
	aT = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto c
}
func Fn17440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, C, D, E, F, G, K, L, N, O, P, l, n i
	var Q, R, S, o, T, U, V, W, q, X, Y, Z, aa, r, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, s, aB, t, aC, aD, aE, aF, w i
	var aG, aH, aI, x, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT i
	var y, aU, g, aV, aW, k, aX, aY, aZ, e i
	var a0, a1, a2 j
	var a3 d
	z = m.G0
	c = z - 176
	m.G0 = c
	f = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	switch A {
	case 0, 1, 5:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9, 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	default:
		e = f
	}
a:
	m.G0 = c + 176
	return e
d:
	aV = i(*B(p.Add(a, v(u(c))+168)))
	if aV != 1 {
		e = g
		goto a
	}
	aW = i(*B(p.Add(a, v(u(c))+148)))
	if aW&1 != 0 {
		e = g
		goto a
	}
	k = *I(p.Add(a, v(u(c))+144))
	if k == 0 {
		e = g
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	m.T0[aY].(func(*base.Module, i))(m, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	e = g
	goto a
f:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	base.MemoryCopy(m, l1, aU, i(40))
	g = 0
	goto d
v:
	aS = i(*B(p.Add(a, v(u(l0))+106)))
	if (aK|aS)&1 == 0 {
		goto w
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	g = 1
	goto d
c:
	aM = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if aN != 1 {
		goto e
	}
	aO = i(*B(p.Add(a, v(u(c))+148)))
	if aO&1 != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(c))+144))
	if h == 0 {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
b:
	return 0
x:
	aB = *I(p.Add(a, v(u(c))+120))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if t == 0 {
		goto y
	}
	aC = *I(p.Add(a, v(u(c))+108))
	m.T0[t].(func(*base.Module, i))(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto z
	}
y:
	aF = *I(p.Add(a, v(u(c))+136))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if w == 0 {
		goto A
	}
	aG = *I(p.Add(a, v(u(c))+124))
	m.T0[w].(func(*base.Module, i))(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto B
	}
A:
	x = 0
	if T == x {
		g = x
		goto d
	}
	aJ = i(*H(p.Add(a, v(u(l0))+246)))
	aK = Fn17429(m, aJ, 927860, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	goto v
j:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 232, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		e = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	s = 0
	*I(p.Add(a, v(u(l1))+8)) = s
	*J(p.Add(a, u(l1))) = 0
	e = s
	goto a
k:
	av = Fn13073(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	e = av
	goto a
l:
	at = Fn13074(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	e = at
	goto a
m:
	ar = Fn17325(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	e = ar
	goto a
n:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 128, 4)))
	a3 = m.T0[am].(func(*base.Module, i) d)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = i(*B(p.Add(a, v(u(l0))+106)))
	if ao != 1 {
		goto C
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	e = 1
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 774641
	*I(p.Add(a, u(c))) = 845431
	Fn52178(m, 4032, 0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	e = f
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 899342
	*I(p.Add(a, v(u(c))+16)) = 845431
	Fn52178(m, 4032, 0, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = f
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 856374
	*I(p.Add(a, v(u(c))+32)) = 845431
	Fn52178(m, 4032, 0, c+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = f
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 774496
	*I(p.Add(a, v(u(c))+48)) = 845431
	Fn52178(m, 4032, 0, c+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = f
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 899271
	*I(p.Add(a, v(u(c))+64)) = 845431
	Fn52178(m, 4032, 0, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	e = f
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 856335
	*I(p.Add(a, v(u(c))+80)) = 845431
	Fn52178(m, 4032, 0, c+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	e = f
	goto a
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 850271
	*I(p.Add(a, v(u(c))+96)) = 845431
	Fn52178(m, 4032, 0, c+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto D
	}
	e = f
	goto a
i:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(l)
	*B(p.Add(a, v(u(c))+148)) = b(l)
	n = 0
	*I(p.Add(a, v(u(c))+144)) = n
	*I(p.Add(a, v(u(c))+140)) = n
	Q = Fn17425(m, l0, c+144, c+140)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto E
	}
	S = i(*B(p.Add(a, v(u(l0))+106)))
	if S != 1 {
		goto F
	}
E:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	g = 1
	goto d
h:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 232, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		e = 1
		goto a
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	e = 0
	goto a
g:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	a0 = m.T0[D].(func(*base.Module, i) j)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = i(*B(p.Add(a, v(u(l0))+106)))
	if F == 1 {
		base.MemoryFill(m, l1, i(0), i(40))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
		e = 1
		goto a
	}
	G = Fn27290(m, a0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = G
	goto a
F:
	o = *I(p.Add(a, v(u(c))+140))
	if o != 0 {
		y = o
		goto f
	}
	*I(p.Add(a, v(u(c))+136)) = 10035184
	*I(p.Add(a, v(u(c))+132)) = 9780
	*I(p.Add(a, v(u(c))+120)) = 9781020
	*I(p.Add(a, v(u(c))+116)) = 5072
	T = Fn28923(m, c+144, c+124, c+108, l1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto x
	}
	V = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if q == 0 {
		goto G
	}
	X = *I(p.Add(a, v(u(c))+108))
	m.T0[q].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto H
	}
G:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if r == 0 {
		goto I
	}
	ab = *I(p.Add(a, v(u(c))+124))
	m.T0[r].(func(*base.Module, i))(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto J
	}
I:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto b
C:
	ap = Fn27289(m, a3, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	e = ap
	goto a
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aT = *I(p.Add(a, v(u(l0))+252))
	y = aT
	goto f
}
func Fn25748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, c, q, Q, R, S, A, B, r, e, s, t, w, T, U, V i
	var l, C, D, E, F, W, X, Y, G, H, J, f, x, K, g, Z i
	var h, aa, y, j, d, b, n, L, ab, ac, ad, k, z, N, ae, af i
	var ag, o, O i
	P = m.G0
	c = P - 80
	m.G0 = c
	switch l3 {
	case 0, 1:
		goto a
	case 2:
		goto c
	default:
	}
	if 128 < l3 {
		goto d
	}
	if l0 == l1 {
		goto a
	}
	A = l0 + 72
	if A == l1 {
		goto a
	}
	r = l0
	s = A
	w = 0
	B = r
	e = s
	t = w
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, e, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, e, i(72))
	l = t
g:
	C = l0 + l
	D = 72
	base.MemoryCopy(m, C+D, C, D)
	if l != 0 {
		goto h
	}
	G = l0
i:
	base.MemoryCopy(m, G, c+8, i(72))
f:
	H = 72
	J = e + H
	if J != l1 {
		r = e
		s = J
		w = t + H
		B = r
		e = s
		t = w
		goto e
	}
a:
	m.G0 = c + 80
	return
c:
	q = l1 + -72
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, q, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, l0, i(72))
	base.MemoryCopy(m, l0, q, i(72))
	base.MemoryCopy(m, q, c+8, i(72))
	goto a
b:
	return
d:
	f = i(u(l3) >> 1)
	x = l3 - f
	K = f * 72
	g = l0 + K
	if l5 < l3 {
		goto j
	}
	Fn25749(m, l0, g, l2, f, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	h = l4 + K
	Fn25749(m, g, l1, l2, x, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	y = l4 + l3*72
	j = l0
	d = h
	b = l4
k:
	if d != y {
		goto l
	}
	if b == h {
		goto a
	}
	n = 0
m:
	base.MemoryCopy(m, j+n, b+n, i(72))
	L = n + 72
	if b+L != h {
		n = L
		goto m
	}
	goto a
n:
	G = F + 72
	goto i
h:
	E = l + -72
	F = E + l0
	W = *I(p.Add(a, u(l2)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, c+8, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		l = E
		goto g
	}
	goto n
o:
	if k == y {
		goto a
	}
	o = 0
p:
	base.MemoryCopy(m, N+o, k+o, i(72))
	O = o + 72
	if k+O != y {
		o = O
		goto p
	}
	goto a
j:
	Fn25748(m, l0, g, l2, f, l4, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn25748(m, g, l1, l2, x, l4, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	Fn25750(m, l0, g, l1, l2, f, x, l4, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, d, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto q
	}
	base.MemoryCopy(m, j, d, i(72))
	k = d + 72
	z = b
r:
	N = j + 72
	if z == h {
		goto o
	}
	j = N
	d = k
	b = z
	goto k
q:
	base.MemoryCopy(m, j, b, i(72))
	k = d
	z = b + 72
	goto r
}
func Fn25749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, o, J, K, L, y, e, f, q, r, N, O, P, s, t, z i
	var Q, R, S, A, j, B, C, k, D, c, T, E, U, b, d, g i
	var l, F, V, W, X, w, h, G, n, H i
	switch l3 {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if 8 < l3 {
		goto f
	}
	if l0 == l1 {
		goto a
	}
	base.MemoryCopy(m, l4, l0, i(72))
	y = l0 + 72
	if y == l1 {
		goto a
	}
	e = l4
	f = y
	q = 0
g:
	r = e + 72
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		j = r
		goto c
	}
	base.MemoryCopy(m, r, e, i(72))
	if e == l4 {
		j = l4
		goto c
	}
	s = q
h:
	t = l4 + s
	z = t + -72
	Q = *I(p.Add(a, u(l2)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, f, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		j = t
		goto c
	}
	base.MemoryCopy(m, t, z, i(72))
	A = s + -72
	if A != 0 {
		s = A
		goto h
	}
	j = l4
c:
	base.MemoryCopy(m, j, f, i(72))
	B = 72
	C = f + B
	if C != l1 {
		e = r
		f = C
		q = q + B
		goto g
	}
a:
	return
e:
	x = l4 + 72
	o = l1 + -72
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, o, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto i
	}
	base.MemoryCopy(m, l4, o, i(72))
	base.MemoryCopy(m, x, l0, i(72))
	return
d:
	base.MemoryCopy(m, l4, l0, i(72))
	return
i:
	base.MemoryCopy(m, l4, l0, i(72))
	base.MemoryCopy(m, x, o, i(72))
	return
b:
	return
f:
	k = i(u(l3) >> 1)
	D = k * 72
	c = l0 + D
	Fn25748(m, l0, c, l2, k, l4, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	E = l3 - k
	Fn25748(m, c, l1, l2, E, l4+D, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	b = l0
	d = c
	g = l4
j:
	if d != l1 {
		goto k
	}
	if b == c {
		goto a
	}
	l = 0
l:
	base.MemoryCopy(m, g+l, b+l, i(72))
	F = l + 72
	if b+F == c {
		goto a
	}
	l = F
	goto l
m:
	if h == l1 {
		goto a
	}
	n = 0
n:
	base.MemoryCopy(m, G+n, h+n, i(72))
	H = n + 72
	if h+H != l1 {
		n = H
		goto n
	}
	goto a
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, d, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	base.MemoryCopy(m, g, d, i(72))
	w = b
	h = d + 72
p:
	G = g + 72
	if w != c {
		b = w
		d = h
		g = G
		goto j
	}
	goto m
o:
	base.MemoryCopy(m, g, b, i(72))
	w = b + 72
	h = d
	goto p
}
func Fn26871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, c, aj, ak, l, al, C, am, D, e, o, an, ao, E, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, F, az, aA, aB, G, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, q, aM, aN, aO, aP, aQ, aR, r, aS i
	var aT, aU, aV, aW, aX, K, L, aY, aZ, N, s, O, a0, P, f, t i
	var Q, a1, a2, R, S, T, a3, a4, a5, U, V, W, w, a6, X, a7 i
	var x, a8, a9, ba, bb, g, Y, bc, bd, be, bf, bg, Z, aa, bh, bi i
	var bj, bk, ab, bl, ac, bm, bn, bo, bp, bq, y, z, br, bs, bt, ad i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ae, bH, bI i
	var bJ, bK, A, bL, af, bM, bN, ag, bO, d i
	var bP, bQ, n, ah, bR, bS j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = an, at, av, aA, aK, aS, a4, a8, bm, bo, bs, bv, by, bD, bI
	ai = m.G0
	c = ai - 896
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 168, 4)))
	l = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	am = i(*B(p.Add(a, v(u(l1))+101)))
	if am&16 != 0 {
		goto l
	}
	if C == 0 {
		goto m
	}
n:
	d = 0
b:
	m.G0 = c + 896
	return d
a:
	return 0
m:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = e
	o = i(*B(p.Add(a, v(u(l1))+107)))
	if o&1 != 0 {
		d = e
		goto b
	}
	if o&8 == 0 {
		goto o
	}
	an = Fn28764(m, l2, 1476967, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 828, 4))) = E
	*I(p.Add(a, v(u(c))+820)) = E
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+824)) = aq
	*I(p.Add(a, v(u(c))+816)) = c + 48
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	Fn28094(m, ar, l0, c+816)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	at = Fn28763(m, l2, c+816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	av = Fn28764(m, l2, 1475708, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	bN = i(*B(p.Add(a, v(u(c))+832)))
	if bN != 1 {
		goto h
	}
	ag = 0
	*I(p.Add(a, v(u(c))+828)) = ag
	*B(p.Add(a, v(u(c))+832)) = b(ag)
	bO = *I(p.Add(a, v(u(c))+816))
	Fn9058(m, bO)
	a = m.M
h:
	d = 1
	goto b
l:
	if C != 0 {
		goto n
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = D
	d = D
	goto b
o:
	if o&2 == 0 {
		goto p
	}
	aA = Fn28764(m, l2, 836491, 17)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 1
	aC = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 208, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		d = G
		goto b
	}
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 208, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn28768(m, l2, base.I64_extend_i32_u(aI))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = G
	goto b
g:
	ax = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 1))))
	if ay != 1 {
		goto q
	}
	F = 0
	*I(p.Add(a, v(u(c))+828)) = F
	*B(p.Add(a, v(u(c))+832)) = b(F)
	az = *I(p.Add(a, v(u(c))+816))
	Fn9058(m, az)
	a = m.M
q:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
p:
	q = *I(p.Add(a, v(u(l1))+12))
	if q == 0 {
		goto r
	}
	aM = i(*B(p.Add(a, v(u(l1))+106)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	r = base.B2i32(aM&aN != 0)
i:
	aS = base.B2i32(l == 252)
	if l == 252 {
		goto j
	}
	if r&1 != 0 {
		goto j
	}
	aT = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 308, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(aX)
	K = 766
	*I(p.Add(a, v(u(c))+40)) = K
	*I(p.Add(a, v(u(c))+36)) = aV
	*I(p.Add(a, v(u(c))+32)) = K
	*I(p.Add(a, v(u(c))+28)) = c + 48
	L = *I(p.Add(a, u(l1)))
	if l != 16 {
		goto s
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	bQ = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	N = c + 48 | 2
	s = 0
	n = bQ
t:
	O = 1
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n)&O)), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+816+s+64)), 0, 1))) = b(a0)
	P = N + O
	f = s + -1
	ah = 1
	if v(ah) < v(n) {
		N = P
		s = f
		n = j(v(n) >> (uint(ah) % 64))
		goto t
	}
	t = 0
	Q = t - f
	if Q == t {
		goto u
	}
	base.MemoryCopy(m, c+48|2, c+816+f+65, Q)
u:
	a1 = 10082
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 2))) = h(a1)
	a2 = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(a2)
	R = 3
	S = R - f
	*I(p.Add(a, v(u(c))+32)) = S
	if f != R {
		V = t
		W = S
		goto k
	}
e:
	A = 1
	bL = i(*B(p.Add(a, v(u(c))+44)))
	if bL != A {
		d = A
		goto b
	}
	af = 0
	*I(p.Add(a, v(u(c))+40)) = af
	*B(p.Add(a, v(u(c))+44)) = b(af)
	bM = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bM)
	a = m.M
	d = A
	goto b
r:
	aO = i(*B(p.Add(a, v(u(l1))+16)))
	if aO == 1 {
		aP = i(*B(p.Add(a, v(u(l1))+17)))
		r = aP
		goto i
	}
	aQ = *I(p.Add(a, v(u(l1))+24))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 1690, 1))))
	r = aR
	goto i
f:
	bK = i(*B(p.Add(a, v(u(c))+832)))
	if bK != 1 {
		goto e
	}
	Fn9058(m, g)
	a = m.M
	goto e
j:
	if l == 252 {
		d = e
		goto b
	}
	if l3 == 0 {
		d = e
		goto b
	}
	if q == 0 {
		d = e
		goto b
	}
	bI = Fn28764(m, l2, 878768, 4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto h
d:
	bF = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bG != 1 {
		goto v
	}
	ae = 0
	*I(p.Add(a, v(u(c))+40)) = ae
	*B(p.Add(a, v(u(c))+44)) = b(ae)
	bH = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bH)
	a = m.M
v:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
w:
	if l3 == 0 {
		goto e
	}
	bD = Fn28764(m, l2, 1494757, 2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	goto e
k:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 1))) = b(w)
	*I(p.Add(a, v(u(c))+828)) = w
	*I(p.Add(a, v(u(c))+824)) = 15060140
	*J(p.Add(a, v(u(c))+816)) = 0
	a6 = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 88, 4)))
	x = a7 * W
	if x == a6 {
		g = w
		Y = X
		goto x
	}
	a8 = Fn28751(m, c+816, x, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	ba = *I(p.Add(a, k[16]))
	bb = *I(p.Add(a, v(u(c))+816))
	g = bb
	Y = ba
x:
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 308, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	bg = *I(p.Add(a, v(u(c))+28))
	Z = *I(p.Add(a, v(u(c))+32))
	aa = Fn28777(m, Y, g, x, be, bg, Z, Z, c+24, c+20, c+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = *I(p.Add(a, v(u(c))+24))
	bj = *I(p.Add(a, v(u(c))+20))
	if bi|bj == 0 {
		goto y
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ab = *I(p.Add(a, v(u(c))+32))
	bl = *I(p.Add(a, v(u(l2))+4))
	ac = ab<<1 + bl + 3
	if u(ac) <= u(bk) {
		goto z
	}
	bm = Fn28751(m, l2, ac, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
z:
	bo = Fn28764(m, l2, 40081, 2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	bq = *I(p.Add(a, v(u(c))+28))
	y = ab
	z = bq
A:
	if y == 0 {
		goto f
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*I(p.Add(a, u(c))) = br
	bs = Fn9423(m, c+13, 3, 763970, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	ad = c + 13
	bu = Fn9478(m, ad)
	a = m.M
	bv = Fn28764(m, l2, ad, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	y = y + -1
	z = z + 1
	goto A
s:
	T = c + 28
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 76, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, l1, T, T)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(c))+32))
	if U == 0 {
		goto w
	}
	V = l3
	W = U
	goto k
c:
	bA = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 1))))
	if bB != 1 {
		goto B
	}
	bC = *I(p.Add(a, v(u(c))+816))
	Fn9058(m, bC)
	a = m.M
B:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
y:
	if V == 0 {
		goto C
	}
	Fn28103(m, l2, g, aa)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	goto f
C:
	by = Fn28764(m, l2, g, aa)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn29331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, U, e, f, aP, g, V, x, W, C, q, r, y, aQ, aR i
	var aS, aT, aU, aV, aW, aX, X, aY, aZ, a0, a1, Y, Z, E, F, a2 i
	var a3, aa, G, K, ab, ac, a4, a5, L, ad, k, N, ae, af, ag, a6 i
	var a7, s, a8, a9, O, ah, ai, ba, bb, bc, aj, P, bd, ak, be, z i
	var bf, al, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, am, bp, bq, an i
	var l, Q, ao, ap, aq, br, bs, t, bt, bu, R, ar, as, bv, bw, bx i
	var at, S, by, au, bz, av, bA, aw, bB, bC, bD, bE, w, bF, bG, bH i
	var bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, bR, n, ay, az, aA, bS i
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, T, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bJ, bO
	aO = m.G0
	c = aO - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(T, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = V
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != W {
		goto h
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = W
		goto a
	}
h:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto i
	}
	X = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+X) < u(aZ) {
		o = X
		goto a
	}
i:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Y = 20
	Z = a0 + a1*Y
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	aa = a2 + a3*Y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a5
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ad = c + 376
	k = c + 356
	N = c + 352
	ae = c + 348
	af = c + 364
	ag = c + 360
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a6 + a7*s
	a8 = *I(p.Add(a, u(ad)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a8 + a9*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
j:
	ai = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, u(ae)))
	if ai == ba {
		aj = ah
		goto k
	}
	bb = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if bb != 0 {
		goto l
	}
	bc = *I(p.Add(a, u(N)))
	aj = bc
k:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bf = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bf
	Fn30113(m, c+332, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = al
	*I(p.Add(a, v(u(c))+352)) = al + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bg = *I(p.Add(a, v(u(c))+352))
	bh = *I(p.Add(a, v(u(c))+348))
	if bg == bh {
		o = z
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+356))
	bj = Fn29994(m, 0-ac, bi, e, f, r)
	a = m.M
	if bj != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bk = 1
	*B(p.Add(a, v(u(c))+292)) = b(bk)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bl = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bl
	bm = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bm
	bn = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bo
	*I(p.Add(a, v(u(c))+264)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ce
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bq
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	an = c + 368
	l = c + 252
	Q = c + 248
	ao = c + 244
	ap = c + 260
	aq = c + 256
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = br + bs*t
	bt = *I(p.Add(a, u(an)))
	bu = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bt + bu*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	ar = R
n:
	as = *I(p.Add(a, u(l)))
	bv = *I(p.Add(a, u(ao)))
	if as == bv {
		at = ar
		goto o
	}
	bw = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bw != 0 {
		goto p
	}
	bx = *I(p.Add(a, u(Q)))
	at = bx
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bA = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bA
	Fn30113(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bB = *I(p.Add(a, v(u(c))+248))
	bC = *I(p.Add(a, v(u(c))+244))
	if bB == bC {
		goto e
	}
	bD = *I(p.Add(a, v(u(c))+252))
	bE = Fn29994(m, 0-ab, bD, f, e, r)
	a = m.M
	if bE != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bF = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bF
	bG = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bG
	bH = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bH
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bI
	*I(p.Add(a, v(u(c))+160)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bJ = Fn29995(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aR
	bK = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bK
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bL = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bL
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bN = *I(p.Add(a, u(q)))
	bO = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, u(q)))
	bR = *I(p.Add(a, v(u(q))+4))
	n = bQ + (bM - bN)
s:
	if n == bR {
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto u
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az != 2 {
		goto v
	}
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aN = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bd + ak
	*I(p.Add(a, u(N))) = P
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + ak
	ah = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = by + au
	*I(p.Add(a, u(Q))) = S
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bz + au
	ar = S
	goto n
e:
	b4 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b6 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b7 + 1
	goto m
r:
	return 0
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto w
	}
	b0 = *I(p.Add(a, v(u(c))+252))
	aC = 24
	*I(p.Add(a, v(u(c))+252)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b2 + aD
	Fn30113(m, c+228, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b3 + 1
	goto q
v:
	switch ay + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch az + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bV != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, u(aB))) = b(bX)
	goto b
}
func Fn35197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, h, r, aa, ab, k, ac, ad, ae, g, o, C, E, af, s i
	var ag, ah, l, t, F, w, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, G, x, aB, aC, H, y, aD i
	var K, aE, e, L, N, aF, aG, O, P, aH, f, Q, R, aI, aJ, S i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, U, aW, V i
	var aX, aY, n, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, W, z, bi, X, bj, Y, A, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw i
	var q, bx, by, bz, bA, bB, bC, bD, bE, bF j
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV d
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 d
	_, _ = ad, aU
	Z = m.G0
	c = Z - 144
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h != r {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 0
	*J(p.Add(a, v(u(c))+56)) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = aa
j:
	if k != ab {
		goto k
	}
	Fn35198(m, c+56, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn35156(m, c+56)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
i:
	T = 8
	U = l2 + T
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = bD
	bE = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8))) = bE
	bF = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(c))) = bF
	aW = 0
	*B(p.Add(a, v(u(c))+104)) = b(aW)
	V = h + 24
	if V != r {
		goto l
	}
	Fn35160(m, h, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
m:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 8)))
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 8)))
	if base.F64_ge(base.F64_sub(bX, bW), d(6.283185307179586)) == 0 {
		goto c
	}
	*J(p.Add(a, v(u(c))+80)) = 4609753056924675352
	bY = Fn29898(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*D(p.Add(a, v(u(c))+56)) = bY
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = bZ
	bd = *I(p.Add(a, u(l1)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 20, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(bf)), 16, 8)))
	*D(p.Add(a, v(u(c))+128)) = b0
	bh = m.G0
	W = 16
	z = bh - W
	m.G0 = z
	bi = Fn29441(m, c+136, c+56, z+15)
	a = m.M
	m.G0 = z + W
	if bi == 0 {
		goto n
	}
	b1 = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+136)) = b1
n:
	X = l0 + 4
	bj = m.G0
	Y = 16
	A = bj - Y
	m.G0 = A
	bk = Fn29441(m, c+128, c+80, A+15)
	a = m.M
	m.G0 = A + Y
	if bk != 0 {
		goto o
	}
	b2 = *D(p.Add(a, v(u(c))+128))
	b3 = *D(p.Add(a, v(u(c))+80))
	if base.F64_lt(b2, b3) == 0 {
		goto d
	}
	bl = Fn33801(m, c+80, X, c+104)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		goto d
	}
o:
	b4 = *D(p.Add(a, v(u(c))+80))
	*D(p.Add(a, v(u(c))+128)) = b4
d:
	b5 = *D(p.Add(a, v(u(c))+136))
	b6 = *D(p.Add(a, v(u(c))+56))
	if base.F64_gt(b5, b6) == 0 {
		goto e
	}
	bn = Fn33801(m, c+56, X, c+104)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto e
	}
	b7 = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+136)) = b7
e:
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 16, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	b8 = *D(p.Add(a, v(u(c))+136))
	*D(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 8))) = b8
	bt = *I(p.Add(a, u(l1)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 24, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	b9 = *D(p.Add(a, v(u(c))+128))
	*D(p.Add(a, base.MemoryEA(m, v(u(bv)), 16, 8))) = b9
	goto c
f:
	k = k + 24
	goto j
a:
	aT = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn35156(m, c+56)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
b:
	return
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if g == o {
		goto f
	}
	q = 9221120237041090560
	*J(p.Add(a, v(u(c))+24)) = q
	*J(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, u(c))) = 10841468
	*J(p.Add(a, v(u(c))+48)) = q
	*J(p.Add(a, v(u(c))+40)) = q
	C = 10841392
	*I(p.Add(a, v(u(c))+8)) = C
	*I(p.Add(a, v(u(c))+32)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = o
	*I(p.Add(a, v(u(c))+68)) = g
	E = l2 + 8
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bx
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = by
	bz = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = bz
	bA = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = bA
	af = 0
	*B(p.Add(a, v(u(c))+79)) = b(af)
	s = g + 24
	if s != o {
		goto p
	}
	Fn35160(m, g, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
q:
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	if base.F64_ge(base.F64_sub(bH, bG), d(6.283185307179586)) == 0 {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = 4609753056924675352
	bI = Fn29898(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+128)) = bI
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	*D(p.Add(a, v(u(c))+104)) = bJ
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 8)))
	*D(p.Add(a, v(u(c))+96)) = bK
	aA = m.G0
	G = 16
	x = aA - G
	m.G0 = x
	aB = Fn29441(m, c+104, c+128, x+15)
	a = m.M
	m.G0 = x + G
	if aB == 0 {
		goto s
	}
	bL = *D(p.Add(a, v(u(c))+128))
	*D(p.Add(a, v(u(c))+104)) = bL
s:
	aC = m.G0
	H = 16
	y = aC - H
	m.G0 = y
	aD = Fn29441(m, c+96, c+136, y+15)
	a = m.M
	m.G0 = y + H
	if aD != 0 {
		goto t
	}
	bM = *D(p.Add(a, v(u(c))+96))
	bN = *D(p.Add(a, v(u(c))+136))
	if base.F64_lt(bM, bN) == 0 {
		goto g
	}
	K = c + 68
	aE = m.G0
	e = aE - 32
	m.G0 = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, u(K)))
	aF = base.I32_div_s(L-N, i(24))
	if u(aF) < 4 {
		O = 0
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 0
	*I(p.Add(a, v(u(e))+8)) = 10841392
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = bO
	*I(p.Add(a, v(u(e))+4)) = L
	*I(p.Add(a, u(e))) = N
	aG = Fn34262(m, e+8, e, c+79)
	a = m.M
	O = base.B2i32(0 < aG)
u:
	m.G0 = e + 32
	if O == 0 {
		goto g
	}
t:
	bP = *D(p.Add(a, v(u(c))+136))
	*D(p.Add(a, v(u(c))+96)) = bP
g:
	bQ = *D(p.Add(a, v(u(c))+104))
	bR = *D(p.Add(a, v(u(c))+128))
	if base.F64_gt(bQ, bR) == 0 {
		goto h
	}
	P = c + 68
	aH = m.G0
	f = aH - 32
	m.G0 = f
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = *I(p.Add(a, u(P)))
	aI = base.I32_div_s(Q-R, i(24))
	if u(aI) < 4 {
		S = 0
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = 0
	*I(p.Add(a, v(u(f))+8)) = 10841392
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = bS
	*I(p.Add(a, v(u(f))+4)) = Q
	*I(p.Add(a, u(f))) = R
	aJ = Fn34262(m, f+8, f, c+79)
	a = m.M
	S = base.B2i32(0 < aJ)
v:
	m.G0 = f + 32
	if S == 0 {
		goto h
	}
	bT = *D(p.Add(a, v(u(c))+128))
	*D(p.Add(a, v(u(c))+104)) = bT
h:
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bU = *D(p.Add(a, v(u(c))+104))
	*D(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 8))) = bU
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bV = *D(p.Add(a, v(u(c))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 8))) = bV
r:
	Fn35161(m, c+56, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
p:
	Fn35174(m, c+112, g, s, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = g + 48
	w = s
	l = t
	F = w
w:
	if l == o {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = l
	*I(p.Add(a, v(u(c))+136)) = F
	Fn35175(m, c, c+136, c+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = l + 24
	w = l
	l = t
	F = w
	goto w
l:
	Fn35174(m, c, h, V, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	n = h + 48
x:
	if n == r {
		goto m
	}
	*I(p.Add(a, v(u(c))+84)) = n
	*I(p.Add(a, v(u(c))+80)) = n + -24
	Fn35175(m, l1, c+80, c+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	n = n + 24
	goto x
}
func Fn35906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aF, c, O, aG, aH, aI, aJ, P, aK, aL, Q, aM, y, z, A, R i
	var aN, C, D, E, S, T, aO, aP, g, U, d, F, V, W, X, o i
	var G, aQ, aR, aS, aT, Y, Z, aa, aU, aV, ab, aW, ac, aX, aY, q i
	var aZ, ad, K, a0, a1, a2, a3, ae, f, a4, a5, a6, a7, r, a8, a9 i
	var ba, af, e, L, ag, ah, ai, bb, bc, N, bd, be, aj, ak, bf, bg i
	var al, bh, am, bi, bj, an, bk, ao, bl, bm, bn, bo, bp, bq, br, bs i
	var s, ap, bt, t, bu, bv, bw, bx, k, by, bz, bA, aq, bB, l, bC i
	var ar, bD, bE, bF, bG, bH, as, at, bI, au, w, bJ, av, bK, bL, aw i
	var ax, ay, bM, bN, az, aA, bO, bP, x, bQ, aB, bR, aC, bS, bT, aD i
	var bU, bV, aE, bW, n i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	_, _, _ = bC, bG, bJ
	aF = m.G0
	c = aF - 400
	m.G0 = c
	O = 1
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aG != O {
		goto h
	}
	aH = *I(p.Add(a, v(u(l2))+64))
	aI = *I(p.Add(a, v(u(l2))+68))
	if u(aH+1) < u(aI) {
		n = O
		goto b
	}
h:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aJ != 1 {
		goto i
	}
	P = 1
	aK = *I(p.Add(a, v(u(l5))+64))
	aL = *I(p.Add(a, v(u(l5))+68))
	if u(aK+P) < u(aL) {
		n = P
		goto b
	}
i:
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto j
	}
	y = l1 + 4
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+392)) = A
	R = *I(p.Add(a, v(u(l5))+16))
	if -1 < R {
		goto l
	}
	C = l4 + 4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = E
	S = *I(p.Add(a, u(l5)))
	T = *I(p.Add(a, u(l2)))
	aO = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aP
	g = 0
	*I(p.Add(a, v(u(c))+372)) = g
	*I(p.Add(a, v(u(c))+368)) = g
	*I(p.Add(a, v(u(c))+364)) = g
	U = c + 392
	d = c + 372
	F = c + 368
	V = c + 364
	W = c + 380
	X = c + 376
	o = 24
	G = l5 + o
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aR = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aQ + (g-aR)*o
	aS = *I(p.Add(a, u(U)))
	aT = *I(p.Add(a, v(u(l2))+60))
	Y = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aS + (g-aT)*o + Y
	Z = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = Z + Y
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = Z
n:
	aa = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, u(V)))
	if aa == aU {
		goto d
	}
	aV = Fn29994(m, T, aa+-24, l2+o, G, l9)
	a = m.M
	if aV == 0 {
		goto d
	}
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ab + -24
	*I(p.Add(a, u(F))) = ab
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ac = 1
	*I(p.Add(a, u(W))) = aW + ac
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = aX + ac
	goto n
b:
	m.G0 = c + 400
	return n
j:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	y = aM + Q*24
	goto k
l:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	C = aN + R*24
	goto m
o:
	q = 1
	*B(p.Add(a, v(u(c))+360)) = b(q)
	*I(p.Add(a, v(u(c))+356)) = z
	*I(p.Add(a, v(u(c))+352)) = A
	aZ = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aZ
	Fn30283(m, c+348, q)
	a = m.M
	ad = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ad
	*I(p.Add(a, v(u(c))+368)) = ad + -24
	K = l2 + 24
	Fn30283(m, c+348, 1)
	a = m.M
p:
	a0 = *I(p.Add(a, v(u(c))+368))
	a1 = *I(p.Add(a, v(u(c))+364))
	if a0 == a1 {
		n = q
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+372))
	a3 = Fn29994(m, 0-T, a2+-24, K, G, l9)
	a = m.M
	if a3 != 0 {
		n = q
		goto b
	}
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bX
	ae = l8 + 8
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = bY
	f = 0
	*B(p.Add(a, v(u(c))+312)) = b(f)
	a4 = 1
	*B(p.Add(a, v(u(c))+308)) = b(a4)
	*I(p.Add(a, v(u(c))+304)) = z
	*I(p.Add(a, v(u(c))+300)) = A
	a5 = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = a5
	a6 = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = a6
	*I(p.Add(a, v(u(c))+280)) = l2
	a7 = *I(p.Add(a, v(u(c))+368))
	r = -24
	*I(p.Add(a, v(u(c))+292)) = a7 + r
	a8 = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = a8 + r
	a9 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = ba
	*I(p.Add(a, v(u(c))+268)) = f
	*I(p.Add(a, v(u(c))+264)) = f
	*I(p.Add(a, v(u(c))+260)) = f
	af = c + 384
	e = c + 268
	L = c + 264
	ag = c + 260
	ah = c + 276
	ai = c + 272
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bc = *I(p.Add(a, v(u(l5))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bb + (f-bc)*N
	bd = *I(p.Add(a, u(af)))
	be = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = bd + (f-be)*N + r
	aj = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = aj + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aj
q:
	ak = *I(p.Add(a, u(e)))
	bf = *I(p.Add(a, u(ag)))
	if ak == bf {
		goto e
	}
	bg = Fn29994(m, S, ak+-24, l5+N, K, l9)
	a = m.M
	if bg == 0 {
		goto e
	}
	al = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = al + -24
	*I(p.Add(a, u(L))) = al
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	am = 1
	*I(p.Add(a, u(ah))) = bh + am
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = bi + am
	goto q
d:
	aY = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(d))) = aY
	goto o
r:
	n = 0
	goto b
s:
	an = 1
	*B(p.Add(a, v(u(c))+256)) = b(an)
	*I(p.Add(a, v(u(c))+252)) = D
	*I(p.Add(a, v(u(c))+248)) = E
	bk = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bk
	Fn30283(m, c+244, an)
	a = m.M
	ao = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ao
	*I(p.Add(a, v(u(c))+264)) = ao + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bl = *I(p.Add(a, v(u(c))+264))
	bm = *I(p.Add(a, v(u(c))+260))
	if bl == bm {
		goto f
	}
	bn = *I(p.Add(a, v(u(c))+268))
	bo = Fn29994(m, 0-S, bn+-24, G, K, l9)
	a = m.M
	if bo != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bp = *I(p.Add(a, v(u(l2))+12))
	bq = *I(p.Add(a, v(u(l5))+12))
	if bp != bq {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+16))
	bs = *I(p.Add(a, v(u(l5))+16))
	if br != bs {
		goto a
	}
	if l6 == 0 {
		goto u
	}
	s = *I(p.Add(a, v(u(c))+276))
	ap = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto v
	}
	if ap < s {
		t = s
		goto g
	}
v:
	if ap < s {
		goto a
	}
	x = s
c:
	bQ = *I(p.Add(a, v(u(c))+268))
	aB = -24
	*I(p.Add(a, v(u(c))+268)) = bQ + aB
	bR = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bR + aB
	aC = 1
	*I(p.Add(a, v(u(c))+276)) = x + aC
	Fn30283(m, c+244, aC)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bS + 1
	goto t
e:
	bj = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(e))) = bj
	goto s
f:
	bT = *I(p.Add(a, v(u(c))+372))
	aD = -24
	*I(p.Add(a, v(u(c))+372)) = bT + aD
	bU = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bU + aD
	bV = *I(p.Add(a, v(u(c))+380))
	aE = 1
	*I(p.Add(a, v(u(c))+380)) = bV + aE
	Fn30283(m, c+348, aE)
	a = m.M
	bW = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bW + 1
	goto p
a:
	bZ = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bZ
	b0 = *J(p.Add(a, u(ae)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = b0
	k = 0
	*B(p.Add(a, v(u(c))+208)) = b(k)
	*B(p.Add(a, v(u(c))+204)) = b(k)
	*I(p.Add(a, v(u(c))+200)) = D
	*I(p.Add(a, v(u(c))+196)) = E
	by = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = by
	bz = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bz
	bA = *I(p.Add(a, v(u(c))+264))
	aq = -24
	*I(p.Add(a, v(u(c))+188)) = bA + aq
	bB = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bB + aq
	*I(p.Add(a, v(u(c))+176)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bC = Fn30236(m, c+64)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+84)) = ar
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+140)) = ar
	*I(p.Add(a, v(u(c))+124)) = l3
	bD = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = bD
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = b1
	bE = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = bE
	b2 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+128)) = b2
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bG = Fn35910(m, c+280, c+176, l, l8, l9, l10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto w
	}
	as = 8
	at = c + as
	bI = m.G0
	au = 16
	w = bI - au
	m.G0 = w
	Fn35917(m, w+as, l10)
	a = m.M
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = b3
	bJ = Fn35918(m, at, bF)
	a = m.M
	m.G0 = w + au
	av = *I(p.Add(a, v(u(l10))+4))
	bK = *I(p.Add(a, v(u(l10))+16))
	bL = *I(p.Add(a, v(u(l10))+20))
	aw = bK + bL
	ax = base.I32_div_u_s(aw, i(28))
	ay = av + ax<<2
	bM = *I(p.Add(a, v(u(l10))+8))
	if bM != av {
		goto x
	}
	az = 0
y:
	*I(p.Add(a, v(u(c))+4)) = az
	*I(p.Add(a, u(c))) = ay
	b4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b4
	b5 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b5
	aA = Fn35916(m, c+16)
	a = m.M
	if aA == 0 {
		goto z
	}
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bO)
z:
	if aA != 0 {
		goto r
	}
	bP = *I(p.Add(a, v(u(c))+276))
	x = bP
	goto c
g:
	bu = *I(p.Add(a, v(u(c))+272))
	bv = *I(p.Add(a, v(u(c))+376))
	if bu == bv+1 {
		x = t
		goto c
	}
	bw = *I(p.Add(a, v(u(c))+380))
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l2))+68))
	if bx+-2 <= t {
		x = t
		goto c
	}
	goto a
u:
	if l7 == 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(c))+276))
	t = bt
	goto g
w:
	return 0
x:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = bN + (aw-ax*28)*144
	goto y
}
func Fn35975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aG, c, O, aH, aI, aJ, aK, P, aL, aM, Q, aN, y, z, A, aO i
	var aP, R, S, aQ, C, D, E, T, U, aR, aS, g, V, d, F, W i
	var X, Y, o, G, aT, aU, aV, aW, Z, aa, ab, aX, aY, ac, aZ, ad i
	var a0, a1, q, a2, ae, K, a3, a4, a5, a6, af, f, a7, a8, a9, ba i
	var r, bb, bc, bd, ag, e, L, ah, ai, aj, be, bf, N, bg, bh, ak i
	var al, bi, bj, am, bk, an, bl, bm, ao, bn, ap, bo, bp, bq, br, bs i
	var bt, bu, bv, s, aq, bw, t, bx, by, bz, bA, k, bB, bC, bD, ar i
	var bE, l, bF, as, bG, bH, bI, bJ, bK, at, au, bL, av, w, bM, aw i
	var bN, bO, ax, ay, az, bP, bQ, aA, aB, bR, bS, x, bT, aC, bU, aD i
	var bV, bW, aE, bX, bY, aF, bZ, n i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8 j
	_, _, _ = bF, bJ, bM
	aG = m.G0
	c = aG - 400
	m.G0 = c
	O = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aH != O {
		goto h
	}
	aI = *I(p.Add(a, v(u(l2))+64))
	aJ = *I(p.Add(a, v(u(l2))+68))
	if u(aI+1) < u(aJ) {
		n = O
		goto b
	}
h:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aK != 1 {
		goto i
	}
	P = 1
	aL = *I(p.Add(a, v(u(l5))+64))
	aM = *I(p.Add(a, v(u(l5))+68))
	if u(aL+P) < u(aM) {
		n = P
		goto b
	}
i:
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto j
	}
	y = l1 + 4
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+392)) = A
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aP = *I(p.Add(a, v(u(l5))+12))
	R = aO + aP*44
	S = *I(p.Add(a, v(u(l5))+16))
	if -1 < S {
		goto l
	}
	C = R + 4
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = E
	T = *I(p.Add(a, u(l5)))
	U = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aS
	g = 0
	*I(p.Add(a, v(u(c))+372)) = g
	*I(p.Add(a, v(u(c))+368)) = g
	*I(p.Add(a, v(u(c))+364)) = g
	V = c + 392
	d = c + 372
	F = c + 368
	W = c + 364
	X = c + 380
	Y = c + 376
	o = 24
	G = l5 + o
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aU = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aT + (g-aU)*o
	aV = *I(p.Add(a, u(V)))
	aW = *I(p.Add(a, v(u(l2))+60))
	Z = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = aV + (g-aW)*o + Z
	aa = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = aa + Z
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aa
n:
	ab = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, u(W)))
	if ab == aX {
		goto d
	}
	aY = Fn29994(m, U, ab+-24, l2+o, G, l9)
	a = m.M
	if aY == 0 {
		goto d
	}
	ac = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = ac + -24
	*I(p.Add(a, u(F))) = ac
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ad = 1
	*I(p.Add(a, u(X))) = aZ + ad
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(Y))) = a0 + ad
	goto n
b:
	m.G0 = c + 400
	return n
j:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	y = aN + Q*24
	goto k
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	C = aQ + S*24
	goto m
o:
	q = 1
	*B(p.Add(a, v(u(c))+360)) = b(q)
	*I(p.Add(a, v(u(c))+356)) = z
	*I(p.Add(a, v(u(c))+352)) = A
	a2 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = a2
	Fn30283(m, c+348, q)
	a = m.M
	ae = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ae
	*I(p.Add(a, v(u(c))+368)) = ae + -24
	K = l2 + 24
	Fn30283(m, c+348, 1)
	a = m.M
p:
	a3 = *I(p.Add(a, v(u(c))+368))
	a4 = *I(p.Add(a, v(u(c))+364))
	if a3 == a4 {
		n = q
		goto b
	}
	a5 = *I(p.Add(a, v(u(c))+372))
	a6 = Fn29994(m, 0-U, a5+-24, K, G, l9)
	a = m.M
	if a6 != 0 {
		n = q
		goto b
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = b0
	af = l8 + 8
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = b1
	f = 0
	*B(p.Add(a, v(u(c))+312)) = b(f)
	a7 = 1
	*B(p.Add(a, v(u(c))+308)) = b(a7)
	*I(p.Add(a, v(u(c))+304)) = z
	*I(p.Add(a, v(u(c))+300)) = A
	a8 = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = a8
	a9 = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = a9
	*I(p.Add(a, v(u(c))+280)) = l2
	ba = *I(p.Add(a, v(u(c))+368))
	r = -24
	*I(p.Add(a, v(u(c))+292)) = ba + r
	bb = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bb + r
	bc = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bd
	*I(p.Add(a, v(u(c))+268)) = f
	*I(p.Add(a, v(u(c))+264)) = f
	*I(p.Add(a, v(u(c))+260)) = f
	ag = c + 384
	e = c + 268
	L = c + 264
	ah = c + 260
	ai = c + 276
	aj = c + 272
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bf = *I(p.Add(a, v(u(l5))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = be + (f-bf)*N
	bg = *I(p.Add(a, u(ag)))
	bh = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bg + (f-bh)*N + r
	ak = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ak + r
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ak
q:
	al = *I(p.Add(a, u(e)))
	bi = *I(p.Add(a, u(ah)))
	if al == bi {
		goto e
	}
	bj = Fn29994(m, T, al+-24, l5+N, K, l9)
	a = m.M
	if bj == 0 {
		goto e
	}
	am = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = am + -24
	*I(p.Add(a, u(L))) = am
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	an = 1
	*I(p.Add(a, u(ai))) = bk + an
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bl + an
	goto q
d:
	a1 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(d))) = a1
	goto o
r:
	n = 0
	goto b
s:
	ao = 1
	*B(p.Add(a, v(u(c))+256)) = b(ao)
	*I(p.Add(a, v(u(c))+252)) = D
	*I(p.Add(a, v(u(c))+248)) = E
	bn = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bn
	Fn30283(m, c+244, ao)
	a = m.M
	ap = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ap
	*I(p.Add(a, v(u(c))+264)) = ap + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bo = *I(p.Add(a, v(u(c))+264))
	bp = *I(p.Add(a, v(u(c))+260))
	if bo == bp {
		goto f
	}
	bq = *I(p.Add(a, v(u(c))+268))
	br = Fn29994(m, 0-T, bq+-24, G, K, l9)
	a = m.M
	if br != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l2))+12))
	bt = *I(p.Add(a, v(u(l5))+12))
	if bs != bt {
		goto a
	}
	bu = *I(p.Add(a, v(u(l2))+16))
	bv = *I(p.Add(a, v(u(l5))+16))
	if bu != bv {
		goto a
	}
	if l6 == 0 {
		goto u
	}
	s = *I(p.Add(a, v(u(c))+276))
	aq = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto v
	}
	if aq < s {
		t = s
		goto g
	}
v:
	if aq < s {
		goto a
	}
	x = s
c:
	bT = *I(p.Add(a, v(u(c))+268))
	aC = -24
	*I(p.Add(a, v(u(c))+268)) = bT + aC
	bU = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bU + aC
	aD = 1
	*I(p.Add(a, v(u(c))+276)) = x + aD
	Fn30283(m, c+244, aD)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bV + 1
	goto t
e:
	bm = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(e))) = bm
	goto s
f:
	bW = *I(p.Add(a, v(u(c))+372))
	aE = -24
	*I(p.Add(a, v(u(c))+372)) = bW + aE
	bX = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bX + aE
	bY = *I(p.Add(a, v(u(c))+380))
	aF = 1
	*I(p.Add(a, v(u(c))+380)) = bY + aF
	Fn30283(m, c+348, aF)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bZ + 1
	goto p
a:
	b2 = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = b2
	b3 = *J(p.Add(a, u(af)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = b3
	k = 0
	*B(p.Add(a, v(u(c))+208)) = b(k)
	*B(p.Add(a, v(u(c))+204)) = b(k)
	*I(p.Add(a, v(u(c))+200)) = D
	*I(p.Add(a, v(u(c))+196)) = E
	bB = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bB
	bC = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bC
	bD = *I(p.Add(a, v(u(c))+264))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = bD + ar
	bE = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bE + ar
	*I(p.Add(a, v(u(c))+176)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bF = Fn30236(m, c+64)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+84)) = as
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+140)) = as
	*I(p.Add(a, v(u(c))+124)) = l3
	bG = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = bG
	b4 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = b4
	bH = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = bH
	b5 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+128)) = b5
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bJ = Fn35910(m, c+280, c+176, l, l8, l9, l10)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto w
	}
	at = 8
	au = c + at
	bL = m.G0
	av = 16
	w = bL - av
	m.G0 = w
	Fn35917(m, w+at, l10)
	a = m.M
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = b6
	bM = Fn35918(m, au, bI)
	a = m.M
	m.G0 = w + av
	aw = *I(p.Add(a, v(u(l10))+4))
	bN = *I(p.Add(a, v(u(l10))+16))
	bO = *I(p.Add(a, v(u(l10))+20))
	ax = bN + bO
	ay = base.I32_div_u_s(ax, i(28))
	az = aw + ay<<2
	bP = *I(p.Add(a, v(u(l10))+8))
	if bP != aw {
		goto x
	}
	aA = 0
y:
	*I(p.Add(a, v(u(c))+4)) = aA
	*I(p.Add(a, u(c))) = az
	b7 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b7
	b8 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b8
	aB = Fn35916(m, c+16)
	a = m.M
	if aB == 0 {
		goto z
	}
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bR)
z:
	if aB != 0 {
		goto r
	}
	bS = *I(p.Add(a, v(u(c))+276))
	x = bS
	goto c
g:
	bx = *I(p.Add(a, v(u(c))+272))
	by = *I(p.Add(a, v(u(c))+376))
	if bx == by+1 {
		x = t
		goto c
	}
	bz = *I(p.Add(a, v(u(c))+380))
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(l2))+68))
	if bA+-2 <= t {
		x = t
		goto c
	}
	goto a
u:
	if l7 == 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(c))+276))
	t = bw
	goto g
w:
	return 0
x:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = bQ + (ax-ay*28)*144
	goto y
}
func Fn36827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, t, S, T, U, V, w, W, X, Y, Z, x, aa, ab, ac i
	var ad, y, ae, af, ag, ah, z, ai, aj, ak, al, A, am, B, an, C i
	var ao, ap, aq, ar, D, as, at, au, av, g, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, d, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, aP i
	var E, aQ, aR, aS, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, n, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, c, bn, bo, bp, bq, F, br, bs, bt, G, bu, H i
	var bv, bw, bx, by, e, bz, bA, bB, J, bC, bD, bE, K, bF, bG, bH i
	var bI, bJ, L, bK, bL, bM, N, bN, O, bO, bP, P, bQ, bR, bS, l i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, Q i
	var b8, b9, ca, cb, cc, cd, ce, o, cf, cg, ch, q, ci, cj, ck, r i
	var s, cl, cm, cn, f i
	var co, cp, cq, cr, cs, ct, cu j
	R = m.G0
	b = R - 48
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		goto e
	}
	w = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 2 {
		goto e
	}
	x = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 4 {
		goto e
	}
	y = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 7 {
		goto e
	}
	z = *I(p.Add(a, u(l2)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 774496
	A = ak + -1
	if 6 < u(A) {
		B = 842672
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2)), 10844992, 4)))
	B = am
m:
	*I(p.Add(a, v(u(b))+32)) = B
	Fn52178(m, 4032, 0, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 1
d:
	m.G0 = b + 48
	return f
e:
	C = *I(p.Add(a, u(l2)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	switch aq + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = 1
		goto d
	case 3:
		goto p
	case 6:
		goto q
	}
a:
	return 0
r:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = g
	s = 0
	if r == s {
		f = s
		goto d
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	m.T0[cm].(func(*base.Module, i))(m, r)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = s
	goto d
q:
	c = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 24, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	F = *I(p.Add(a, u(c)))
	if bp == 0 {
		goto s
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 774496
	G = bs + -1
	if 6 < u(G) {
		H = 842672
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(G<<2)), 10844992, 4)))
	H = bu
t:
	*I(p.Add(a, u(b))) = H
	Fn52178(m, 4032, 0, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	q = 1
h:
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	m.T0[cj].(func(*base.Module, i))(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	f = q
	goto d
i:
	f = 0
	goto d
p:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l3))) = bm
	*I(p.Add(a, u(l2))) = bl
	goto i
o:
	d = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	h = Fn34724(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
u:
	aK = *I(p.Add(a, u(d)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 40, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	if aM != 0 {
		goto v
	}
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 60, 4)))
	E = m.T0[aP].(func(*base.Module, i) i)(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	k = m.T0[aS].(func(*base.Module, i) i)(m, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 28, 4)))
	m.T0[aV].(func(*base.Module, i, i))(m, h, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto j
	}
	aX = *I(p.Add(a, u(d)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	m.T0[aY].(func(*base.Module, i))(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto j
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	m.T0[bf].(func(*base.Module, i))(m, k)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto u
n:
	D = *I(p.Add(a, u(l2)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto k
	}
	g = Fn34724(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto k
	}
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 28, 4)))
	m.T0[az].(func(*base.Module, i, i))(m, g, ax)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto r
	}
	aB = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
k:
	goto a
g:
	bh = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
v:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = h
	if n == 0 {
		goto w
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
w:
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	m.T0[bc].(func(*base.Module, i))(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
f:
	a4 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	m.T0[a6].(func(*base.Module, i))(m, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto g
j:
	a0 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	m.T0[a2].(func(*base.Module, i))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto f
l:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, o)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	q = J ^ 1
	goto h
c:
	cb = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	m.T0[cd].(func(*base.Module, i))(m, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
s:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	e = Fn34724(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
x:
	bA = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 40, 4)))
	J = m.T0[bB].(func(*base.Module, i) i)(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if J != 0 {
		goto y
	}
	bD = *I(p.Add(a, u(c)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 56, 4)))
	K = m.T0[bE].(func(*base.Module, i) i)(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, K)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	L = *I(p.Add(a, u(c)))
	if bI == 1 {
		goto z
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 774496
	N = bL + -1
	if 6 < u(N) {
		O = 842672
		goto A
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 10844992, 4)))
	O = bN
A:
	*I(p.Add(a, v(u(b))+16)) = O
	Fn52178(m, 4032, 0, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	o = e
	goto l
B:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	m.T0[b9].(func(*base.Module, i))(m, l)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto x
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = e
	if Q != 0 {
		o = Q
		goto l
	}
	q = 0
	goto h
b:
	b4 = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 4, 4)))
	m.T0[b6].(func(*base.Module, i))(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto c
z:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	P = m.T0[bP].(func(*base.Module, i) i)(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	l = m.T0[bS].(func(*base.Module, i) i)(m, P)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 28, 4)))
	m.T0[bV].(func(*base.Module, i, i))(m, e, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto C
	}
	bX = *I(p.Add(a, u(c)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 36, 4)))
	m.T0[bY].(func(*base.Module, i))(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		goto B
	}
C:
	b0 = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	m.T0[b2].(func(*base.Module, i))(m, l)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn37483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, x, V, C, q, r, y, W, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, Z, aY, E, F, G, aa, aZ i
	var K, L, N, ab, ac, a0, a1, s, ad, k, O, ae, af, ag, a2, a3 i
	var P, a4, a5, ah, ai, aj, a6, a7, ak, a8, al, a9, ba, z, bb, am i
	var bc, bd, be, bf, n, bg, bh, bi, bj, A, bk, an, bl, bm, ao, l i
	var Q, ap, aq, ar, bn, bo, R, bp, bq, as, at, br, bs, au, bt, av i
	var bu, bv, aw, bw, ax, bx, by, bz, bA, t, bB, bC, bD, ay, bE, bF i
	var az, bG, bH, bI, bJ, bK, bL, bM, bN, w, bO, aA, bP, bQ, bR, aB i
	var bS, bT, bU, bV, bW, aC, bX, bY, aD, bZ, b0, aE, b1, b2, aF, b3 i
	var o i
	var aG, aH, aI, S, aJ, b4, aK, aL, aM, aN, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce j
	_, _ = bF, bK
	aO = m.G0
	c = aO - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(S, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto b
	}
	b4 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b4, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto b
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aN = aM
j:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b5, b6) != 0 {
		x = U
		goto c
	}
	b7 = *D(p.Add(a, v(u(e))+8))
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b7, b8) != 0 {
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
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != V {
		goto k
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		o = V
		goto a
	}
k:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto l
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		o = Y
		goto a
	}
l:
	Z = *I(p.Add(a, v(u(l1))+16))
	if -1 < Z {
		goto m
	}
	E = X + 4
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
	a0 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a1
	s = 0
	*I(p.Add(a, v(u(c))+340)) = s
	*I(p.Add(a, v(u(c))+336)) = s
	*I(p.Add(a, v(u(c))+332)) = s
	ad = c + 360
	k = c + 340
	O = c + 336
	ae = c + 332
	af = c + 348
	ag = c + 344
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a2 + (s-a3)*P
	a4 = *I(p.Add(a, u(ad)))
	a5 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a4 + (s-a5)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, u(ae)))
	if aj == a6 {
		goto d
	}
	a7 = Fn29994(m, ac, aj+-24, l1+P, f, r)
	a = m.M
	if a7 == 0 {
		goto d
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = a8 + al
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	E = aY + Z*24
	goto n
o:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	K = aZ + aa*24
	goto p
r:
	z = 1
	*B(p.Add(a, v(u(c))+328)) = b(z)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bb = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bb
	Fn30283(m, c+316, z)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bc = *I(p.Add(a, v(u(c))+336))
	bd = *I(p.Add(a, v(u(c))+332))
	if bc == bd {
		o = z
		goto a
	}
	be = *I(p.Add(a, v(u(c))+340))
	bf = Fn29994(m, 0-ac, be+-24, e, f, r)
	a = m.M
	if bf != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bg = 1
	*B(p.Add(a, v(u(c))+276)) = b(bg)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bh = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bh
	bi = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bi
	*I(p.Add(a, v(u(c))+248)) = l1
	bj = *I(p.Add(a, v(u(c))+336))
	A = -24
	*I(p.Add(a, v(u(c))+260)) = bj + A
	bk = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bk + A
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = b9
	an = y + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = ca
	bl = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bm
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bo = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bn + (n-bo)*R
	bp = *I(p.Add(a, u(ao)))
	bq = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bp + (n-bq)*R + A
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + A
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, u(ap)))
	if at == br {
		goto e
	}
	bs = Fn29994(m, ab, at+-24, l2+R, e, r)
	a = m.M
	if bs == 0 {
		goto e
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bt + av
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bu + av
	goto t
d:
	ba = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = ba
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bw = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bw
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bx = *I(p.Add(a, v(u(c))+232))
	by = *I(p.Add(a, v(u(c))+228))
	if bx == by {
		goto f
	}
	bz = *I(p.Add(a, v(u(c))+236))
	bA = Fn29994(m, 0-ab, bz+-24, f, e, r)
	a = m.M
	if bA != 0 {
		goto f
	}
	t = 0
	*B(p.Add(a, v(u(c))+176)) = b(t)
	*B(p.Add(a, v(u(c))+172)) = b(t)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bB = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bB
	bC = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bC
	bD = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bD + ay
	bE = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bE + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	cb = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cb
	cc = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cc
	*H(p.Add(a, v(u(c))+28)) = h(t)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(t)
	*I(p.Add(a, v(u(c))+16)) = t
	bF = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aQ
	bG = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bG
	cd = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cd
	bH = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bH
	ce = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = ce
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bJ = *I(p.Add(a, u(q)))
	bK = Fn30234(m, c+248, c+144, c, y, r, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto x
	}
	bM = *I(p.Add(a, u(q)))
	bN = *I(p.Add(a, v(u(q))+4))
	w = bM + (bI - bJ)
y:
	if w == bN {
		goto z
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(w+32)), 0, 4)))
	if bO != 4 {
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bP+-58)&255) {
		goto g
	}
	bQ = 50
	*B(p.Add(a, u(aA))) = b(bQ)
g:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if bR != 4 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bS+-58)&255) {
		goto h
	}
	bT = 50
	*B(p.Add(a, u(aB))) = b(bT)
h:
	w = w + 144
	goto y
e:
	bv = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bv
	goto v
f:
	b0 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b0 + aE
	b1 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b1 + aE
	b2 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b2 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = b3 + 1
	goto s
x:
	return 0
z:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto u
	}
	bW = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = bW + aC
	bX = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bX + aC
	bY = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = bY + aD
	Fn30283(m, c+212, aD)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bZ + 1
	goto w
}
func Fn39185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, y, V, n, r, s, z, W, aQ i
	var X, aR, aS, aT, aU, aV, Y, aW, aX, C, E, Z, aY, F, G, K i
	var aa, ab, aZ, a0, L, ac, k, N, ad, ae, af, a1, a2, t, a3, a4 i
	var O, ag, ah, a5, a6, a7, ai, P, a8, aj, a9, A, ba, ak, bb, bc i
	var bd, be, o, bf, bg, bh, bi, bj, al, bk, bl, am, l, Q, an, ao i
	var ap, bm, bn, R, bo, bp, aq, ar, as, bq, br, at, bs, au, bt, bu i
	var av, bv, aw, bw, bx, by, bz, w, bA, bB, bC, ax, bD, bE, ay, bF i
	var bG, bH, bI, bJ, bK, bL, bM, x, bN, az, bO, bP, bQ, bR, aA, bS i
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, q i
	var aG, aH, aI, S, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bE, bJ
	aO = m.G0
	c = aO - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(S, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, S)), d(3.141592653589793)) != 0 {
		goto g
	}
	aN = aM
h:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto d
	}
c:
	U = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		y = U
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
		y = U
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		q = 1
		goto a
	}
	V = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != V {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		q = V
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	Y = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+Y) < u(aX) {
		q = Y
		goto a
	}
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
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
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*t
	a3 = *I(p.Add(a, u(ac)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a3 + a4*t + t
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + t
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ag = O
m:
	ah = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ad)))
	if ah == a5 {
		ai = ag
		goto n
	}
	a6 = Fn29994(m, ab, ah, l1+t, f, s)
	a = m.M
	if a6 != 0 {
		goto o
	}
	a7 = *I(p.Add(a, u(N)))
	ai = a7
n:
	*I(p.Add(a, u(k))) = ai
	A = 1
	*B(p.Add(a, v(u(c))+344)) = b(A)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	ba = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = ba
	Fn30113(m, c+332, A)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = ak
	*I(p.Add(a, v(u(c))+352)) = ak + 24
	Fn30113(m, c+332, 1)
	a = m.M
p:
	bb = *I(p.Add(a, v(u(c))+352))
	bc = *I(p.Add(a, v(u(c))+348))
	if bb == bc {
		q = A
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+356))
	be = Fn29994(m, 0-ab, bd, e, f, s)
	a = m.M
	if be != 0 {
		q = A
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(c))+296)) = b(o)
	bf = 1
	*B(p.Add(a, v(u(c))+292)) = b(bf)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bg = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bg
	bh = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bh
	bi = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bi
	bj = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bj
	*I(p.Add(a, v(u(c))+264)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cd
	al = z + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ce
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bl
	*I(p.Add(a, v(u(c))+252)) = o
	*I(p.Add(a, v(u(c))+248)) = o
	*I(p.Add(a, v(u(c))+244)) = o
	am = c + 368
	l = c + 252
	Q = c + 248
	an = c + 244
	ao = c + 260
	ap = c + 256
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + (o-bn)*R
	bo = *I(p.Add(a, u(am)))
	bp = *I(p.Add(a, v(u(l2))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bo + (o-bp)*R + aq
	ar = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ar
q:
	as = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(an)))
	if as == bq {
		goto e
	}
	br = Fn29994(m, aa, as+-24, l2+R, e, s)
	a = m.M
	if br == 0 {
		goto e
	}
	at = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = at + -24
	*I(p.Add(a, u(Q))) = at
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bs + au
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bt + au
	goto q
a:
	m.G0 = c + 384
	return q
g:
	aN = S
	goto h
k:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	F = aY + Z*24
	goto l
o:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a8 + aj
	*I(p.Add(a, u(N))) = P
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a9 + aj
	ag = P
	goto m
r:
	q = 0
	goto a
s:
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = K
	bv = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bv
	Fn30283(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + -24
	Fn30283(m, c+228, 1)
	a = m.M
t:
	bw = *I(p.Add(a, v(u(c))+248))
	bx = *I(p.Add(a, v(u(c))+244))
	if bw == bx {
		goto f
	}
	by = *I(p.Add(a, v(u(c))+252))
	bz = Fn29994(m, 0-aa, by+-24, f, e, s)
	a = m.M
	if bz != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = K
	bA = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bA
	bB = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bB
	bC = *I(p.Add(a, v(u(c))+248))
	ax = -24
	*I(p.Add(a, v(u(c))+172)) = bC + ax
	bD = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bD + ax
	*I(p.Add(a, v(u(c))+160)) = l2
	cf = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cf
	cg = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bE = Fn29995(m, c+32)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+52)) = ay
	*I(p.Add(a, v(u(c))+36)) = aR
	*I(p.Add(a, v(u(c))+116)) = ay
	*I(p.Add(a, v(u(c))+100)) = aQ
	bF = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bF
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bG = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bG
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bI = *I(p.Add(a, u(r)))
	bJ = Fn39051(m, c+264, c+160, c, z, s, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto u
	}
	bL = *I(p.Add(a, u(r)))
	bM = *I(p.Add(a, v(u(r))+4))
	x = bL + (bH - bI)
v:
	if x == bM {
		goto w
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bN + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
b:
	x = x + 160
	goto v
e:
	bu = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bu
	goto s
f:
	b4 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b6 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b7 + 1
	goto p
u:
	return 0
w:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto r
	}
	b0 = *I(p.Add(a, v(u(c))+252))
	aC = -24
	*I(p.Add(a, v(u(c))+252)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b2 + aD
	Fn30283(m, c+228, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b3 + 1
	goto t
x:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	if bV != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, v(u(aB))+1)) = b(bX)
	goto b
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	if 246 < u((bS+-58)&255) {
		goto A
	}
	bT = 49
	*B(p.Add(a, v(u(aA))+1)) = b(bT)
A:
	bU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(bU)
	goto b
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	bP = *I(p.Add(a, v(u(az))+28))
	if bO != bP {
		goto b
	}
	bQ = *I(p.Add(a, u(n)))
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 9, 1))) = b(bR)
	goto b
}
func Fn39277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, U, e, f, aP, g, V, x, W, C, q, r, y, aQ, aR i
	var aS, aT, aU, aV, aW, aX, X, aY, aZ, a0, a1, Y, Z, E, F, a2 i
	var a3, aa, G, K, ab, ac, a4, a5, L, ad, k, N, ae, af, ag, a6 i
	var a7, s, a8, a9, O, ah, ai, ba, bb, bc, aj, P, bd, ak, be, z i
	var bf, al, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, am, bp, bq, an i
	var l, Q, ao, ap, aq, br, bs, t, bt, bu, R, ar, as, bv, bw, bx i
	var at, S, by, au, bz, av, bA, aw, bB, bC, bD, bE, w, bF, bG, bH i
	var bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, bR, n, ay, az, aA, bS i
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, T, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bJ, bO
	aO = m.G0
	c = aO - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(T, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = V
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != W {
		goto h
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = W
		goto a
	}
h:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto i
	}
	X = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+X) < u(aZ) {
		o = X
		goto a
	}
i:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Y = 20
	Z = a0 + a1*Y
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	aa = a2 + a3*Y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a5
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ad = c + 376
	k = c + 356
	N = c + 352
	ae = c + 348
	af = c + 364
	ag = c + 360
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a6 + a7*s
	a8 = *I(p.Add(a, u(ad)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a8 + a9*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
j:
	ai = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, u(ae)))
	if ai == ba {
		aj = ah
		goto k
	}
	bb = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if bb != 0 {
		goto l
	}
	bc = *I(p.Add(a, u(N)))
	aj = bc
k:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bf = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bf
	Fn30113(m, c+332, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = al
	*I(p.Add(a, v(u(c))+352)) = al + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bg = *I(p.Add(a, v(u(c))+352))
	bh = *I(p.Add(a, v(u(c))+348))
	if bg == bh {
		o = z
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+356))
	bj = Fn29994(m, 0-ac, bi, e, f, r)
	a = m.M
	if bj != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bk = 1
	*B(p.Add(a, v(u(c))+292)) = b(bk)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bl = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bl
	bm = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bm
	bn = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bo
	*I(p.Add(a, v(u(c))+264)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ce
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bq
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	an = c + 368
	l = c + 252
	Q = c + 248
	ao = c + 244
	ap = c + 260
	aq = c + 256
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = br + bs*t
	bt = *I(p.Add(a, u(an)))
	bu = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bt + bu*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	ar = R
n:
	as = *I(p.Add(a, u(l)))
	bv = *I(p.Add(a, u(ao)))
	if as == bv {
		at = ar
		goto o
	}
	bw = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bw != 0 {
		goto p
	}
	bx = *I(p.Add(a, u(Q)))
	at = bx
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bA = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bA
	Fn30113(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bB = *I(p.Add(a, v(u(c))+248))
	bC = *I(p.Add(a, v(u(c))+244))
	if bB == bC {
		goto e
	}
	bD = *I(p.Add(a, v(u(c))+252))
	bE = Fn29994(m, 0-ab, bD, f, e, r)
	a = m.M
	if bE != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bF = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bF
	bG = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bG
	bH = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bH
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bI
	*I(p.Add(a, v(u(c))+160)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bJ = Fn29995(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aR
	bK = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bK
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bL = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bL
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bN = *I(p.Add(a, u(q)))
	bO = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, u(q)))
	bR = *I(p.Add(a, v(u(q))+4))
	n = bQ + (bM - bN)
s:
	if n == bR {
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto u
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az != 2 {
		goto v
	}
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aN = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bd + ak
	*I(p.Add(a, u(N))) = P
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + ak
	ah = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = by + au
	*I(p.Add(a, u(Q))) = S
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bz + au
	ar = S
	goto n
e:
	b4 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b6 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b7 + 1
	goto m
r:
	return 0
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto w
	}
	b0 = *I(p.Add(a, v(u(c))+252))
	aC = 24
	*I(p.Add(a, v(u(c))+252)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b2 + aD
	Fn30113(m, c+228, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b3 + 1
	goto q
v:
	switch ay + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch az + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bV != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, u(aB))) = b(bX)
	goto b
}
func Fn39432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, q, P, e, f, r, Q, k, s, t, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, R, aM, aN, aO, aP, S, y, z, aQ, aR, T, U i
	var aS, A, C, E, V, W, aT, aU, F, X, g, G, Y, Z, aa, aV i
	var aW, w, aX, aY, H, ab, ac, aZ, a0, a1, ad, K, a2, ae, a3, x i
	var a4, af, a5, a6, a7, a8, l, a9, ba, bb, bc, bd, be, bf, ag, h i
	var L, ah, ai, aj, bg, bh, N, bi, bj, ak, al, am, bk, bl, an, bm i
	var ao, bn, bo, ap, bp, aq, bq, br, bs, bt, O, bu, bv, bw, ar, bx i
	var as, at, by, bz, bA, bB, bC, bD, bE, bF, n, bG, bH, bI, bJ, au i
	var bK, bL, av, bM, bN, aw, bO, bP, bQ, bR, ax, bS, bT, bU, bV, bW i
	var ay, bX, bY, az, bZ, b0, aA, b1, b2, aB, b3, o i
	var b4, b5, b6, b7, b8, b9, ca, cb d
	var cc, cd j
	_ = bC
	aC = m.G0
	c = aC - 336
	m.G0 = c
	q = 1
	P = 24
	e = l1 + P
	f = l2 + P
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b4, b5) != 0 {
		r = q
		goto c
	}
	b6 = *D(p.Add(a, u(e)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b6, b7) != 0 {
		r = q
		goto c
	}
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b9 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b8, b9) != 0 {
		r = q
		goto c
	}
	ca = *D(p.Add(a, v(u(e))+8))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ca, cb) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto b
	}
	Q = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aI != Q {
		goto f
	}
	aJ = *I(p.Add(a, v(u(l1))+64))
	aK = *I(p.Add(a, v(u(l1))+68))
	if u(aJ+1) < u(aK) {
		o = Q
		goto b
	}
f:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aL != 1 {
		goto g
	}
	R = 1
	aM = *I(p.Add(a, v(u(l2))+64))
	aN = *I(p.Add(a, v(u(l2))+68))
	if u(aM+R) < u(aN) {
		o = R
		goto b
	}
g:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+12))
	S = aO + aP*20
	y = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	*I(p.Add(a, v(u(c))+328)) = y
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aR = *I(p.Add(a, v(u(l2))+12))
	T = aQ + aR*44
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
	aT = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aU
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
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aW = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aV + aW*w
	aX = *I(p.Add(a, u(X)))
	aY = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aX + aY*w + w
	H = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = H + w
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = H
	ab = H
j:
	ac = *I(p.Add(a, u(g)))
	aZ = *I(p.Add(a, u(Y)))
	if ac == aZ {
		ad = ab
		goto k
	}
	a0 = Fn29510(m, W, ac, l1+w, f, t)
	a = m.M
	if a0 != 0 {
		goto l
	}
	a1 = *I(p.Add(a, u(G)))
	ad = a1
k:
	*I(p.Add(a, u(g))) = ad
	x = 1
	*B(p.Add(a, v(u(c))+296)) = b(x)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = y
	a4 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = a4
	Fn29670(m, c+284, x)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + 24
	Fn29670(m, c+284, 1)
	a = m.M
m:
	a5 = *I(p.Add(a, v(u(c))+304))
	a6 = *I(p.Add(a, v(u(c))+300))
	if a5 == a6 {
		o = x
		goto b
	}
	a7 = *I(p.Add(a, v(u(c))+308))
	a8 = Fn29510(m, 0-W, a7, e, f, t)
	a = m.M
	if a8 != 0 {
		o = x
		goto b
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	a9 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a9)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = y
	ba = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = ba
	bb = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = bb
	bc = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bc
	bd = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bd
	*I(p.Add(a, v(u(c))+248)) = l1
	be = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bf
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	ag = c + 320
	h = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bh = *I(p.Add(a, v(u(l2))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bg + (l-bh)*N
	bi = *I(p.Add(a, u(ag)))
	bj = *I(p.Add(a, v(u(l2))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bi + (l-bj)*N + ak
	al = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
n:
	am = *I(p.Add(a, u(h)))
	bk = *I(p.Add(a, u(ah)))
	if am == bk {
		goto d
	}
	bl = Fn29510(m, V, am+-24, l2+N, e, t)
	a = m.M
	if bl == 0 {
		goto d
	}
	an = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = an + -24
	*I(p.Add(a, u(L))) = an
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ai))) = bm + ao
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bn + ao
	goto n
b:
	m.G0 = c + 336
	return o
h:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	A = aS + U*24
	goto i
l:
	K = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = K + 24
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = a2 + ae
	*I(p.Add(a, u(G))) = K
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = a3 + ae
	ab = K
	goto j
o:
	o = 0
	goto b
p:
	ap = 1
	*B(p.Add(a, v(u(c))+224)) = b(ap)
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+216)) = E
	bp = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bp
	Fn30981(m, c+212, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+232)) = aq + -24
	Fn30981(m, c+212, 1)
	a = m.M
q:
	bq = *I(p.Add(a, v(u(c))+232))
	br = *I(p.Add(a, v(u(c))+228))
	if bq == br {
		goto e
	}
	bs = *I(p.Add(a, v(u(c))+236))
	bt = Fn29510(m, 0-V, bs+-24, f, e, t)
	a = m.M
	if bt != 0 {
		goto e
	}
	O = 0
	*B(p.Add(a, v(u(c))+208)) = b(O)
	*B(p.Add(a, v(u(c))+204)) = b(O)
	*I(p.Add(a, v(u(c))+200)) = C
	*I(p.Add(a, v(u(c))+196)) = E
	bu = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bu
	bv = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bv
	bw = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = bw + ar
	bx = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bx + ar
	*I(p.Add(a, v(u(c))+176)) = l2
	as = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4))) = O
	at = -1
	*I(p.Add(a, v(u(c))+60)) = at
	*I(p.Add(a, v(u(c))+44)) = aH
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = aF
	by = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = by
	cc = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cc
	bz = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bz
	cd = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cd
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bB = *I(p.Add(a, u(s)))
	bC = Fn38085(m, c+248, c+176, as, aD, t, s)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto r
	}
	bE = *I(p.Add(a, u(s)))
	bF = *I(p.Add(a, v(u(s))+4))
	n = bE + (bA - bB)
s:
	if n == bF {
		goto t
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	switch bG + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
a:
	n = n + 168
	goto s
d:
	bo = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(h))) = bo
	goto p
e:
	b0 = *I(p.Add(a, v(u(c))+308))
	aA = 24
	*I(p.Add(a, v(u(c))+308)) = b0 + aA
	b1 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = b1 + aA
	b2 = *I(p.Add(a, v(u(c))+316))
	aB = 1
	*I(p.Add(a, v(u(c))+316)) = b2 + aB
	Fn29670(m, c+284, aB)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = b3 + 1
	goto m
r:
	return 0
t:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))))
	if bV != 0 {
		goto o
	}
	bW = *I(p.Add(a, v(u(c))+236))
	ay = -24
	*I(p.Add(a, v(u(c))+236)) = bW + ay
	bX = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bX + ay
	bY = *I(p.Add(a, v(u(c))+244))
	az = 1
	*I(p.Add(a, v(u(c))+244)) = bY + az
	Fn30981(m, c+212, az)
	a = m.M
	bZ = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bZ + 1
	goto q
u:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))))
	if 245 < u((bS+-58)&255) {
		goto a
	}
	bT = 48
	*B(p.Add(a, v(u(ax))+1)) = b(bT)
	goto a
w:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if 246 < u((bO+-58)&255) {
		goto x
	}
	bP = 49
	*B(p.Add(a, v(u(aw))+1)) = b(bP)
x:
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(bQ)
	goto a
v:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n+104)), 0, 4)))
	au = bI + bJ*44
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	bL = *I(p.Add(a, v(u(au))+28))
	if bK != bL {
		goto a
	}
	av = *I(p.Add(a, u(k)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bM+-58)&255) {
		goto a
	}
	bN = 49
	*B(p.Add(a, u(av))) = b(bN)
	goto a
}
func Fn39597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, U, e, f, aP, g, V, x, W, C, q, r, y, aQ, aR i
	var aS, aT, aU, aV, aW, aX, X, aY, aZ, a0, a1, Y, Z, E, F, a2 i
	var a3, aa, G, K, ab, ac, a4, a5, L, ad, k, N, ae, af, ag, a6 i
	var a7, s, a8, a9, O, ah, ai, ba, bb, bc, aj, P, bd, ak, be, z i
	var bf, al, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, am, bp, bq, an i
	var l, Q, ao, ap, aq, br, bs, t, bt, bu, R, ar, as, bv, bw, bx i
	var at, S, by, au, bz, av, bA, aw, bB, bC, bD, bE, w, bF, bG, bH i
	var bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, bR, n, ay, az, aA, bS i
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, T, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bJ, bO
	aO = m.G0
	c = aO - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(T, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = V
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != W {
		goto h
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = W
		goto a
	}
h:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto i
	}
	X = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+X) < u(aZ) {
		o = X
		goto a
	}
i:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Y = 20
	Z = a0 + a1*Y
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	aa = a2 + a3*Y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a5
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ad = c + 376
	k = c + 356
	N = c + 352
	ae = c + 348
	af = c + 364
	ag = c + 360
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a6 + a7*s
	a8 = *I(p.Add(a, u(ad)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a8 + a9*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
j:
	ai = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, u(ae)))
	if ai == ba {
		aj = ah
		goto k
	}
	bb = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if bb != 0 {
		goto l
	}
	bc = *I(p.Add(a, u(N)))
	aj = bc
k:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bf = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bf
	Fn30113(m, c+332, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = al
	*I(p.Add(a, v(u(c))+352)) = al + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bg = *I(p.Add(a, v(u(c))+352))
	bh = *I(p.Add(a, v(u(c))+348))
	if bg == bh {
		o = z
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+356))
	bj = Fn29994(m, 0-ac, bi, e, f, r)
	a = m.M
	if bj != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bk = 1
	*B(p.Add(a, v(u(c))+292)) = b(bk)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bl = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bl
	bm = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bm
	bn = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bo
	*I(p.Add(a, v(u(c))+264)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ce
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bq
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	an = c + 368
	l = c + 252
	Q = c + 248
	ao = c + 244
	ap = c + 260
	aq = c + 256
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = br + bs*t
	bt = *I(p.Add(a, u(an)))
	bu = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bt + bu*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	ar = R
n:
	as = *I(p.Add(a, u(l)))
	bv = *I(p.Add(a, u(ao)))
	if as == bv {
		at = ar
		goto o
	}
	bw = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bw != 0 {
		goto p
	}
	bx = *I(p.Add(a, u(Q)))
	at = bx
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bA = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bA
	Fn30113(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bB = *I(p.Add(a, v(u(c))+248))
	bC = *I(p.Add(a, v(u(c))+244))
	if bB == bC {
		goto e
	}
	bD = *I(p.Add(a, v(u(c))+252))
	bE = Fn29994(m, 0-ab, bD, f, e, r)
	a = m.M
	if bE != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bF = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bF
	bG = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bG
	bH = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bH
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bI
	*I(p.Add(a, v(u(c))+160)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bJ = Fn29995(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aR
	bK = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bK
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bL = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bL
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bN = *I(p.Add(a, u(q)))
	bO = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, u(q)))
	bR = *I(p.Add(a, v(u(q))+4))
	n = bQ + (bM - bN)
s:
	if n == bR {
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto u
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az != 2 {
		goto v
	}
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aN = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bd + ak
	*I(p.Add(a, u(N))) = P
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + ak
	ah = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = by + au
	*I(p.Add(a, u(Q))) = S
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bz + au
	ar = S
	goto n
e:
	b4 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b6 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b7 + 1
	goto m
r:
	return 0
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto w
	}
	b0 = *I(p.Add(a, v(u(c))+252))
	aC = 24
	*I(p.Add(a, v(u(c))+252)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b2 + aD
	Fn30113(m, c+228, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b3 + 1
	goto q
v:
	switch ay + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch az + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bV != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, u(aB))) = b(bX)
	goto b
}
func Fn39602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, R, e, f, aN, g, S, t, T, w, o, q, x, aO, aP i
	var aQ, aR, aS, aT, aU, aV, U, aW, aX, aY, aZ, V, z, A, a0, a1 i
	var W, X, a2, C, E, F, Y, Z, a3, a4, G, aa, h, H, ab, ac i
	var ad, a5, a6, r, a7, a8, K, ae, af, a9, ba, bb, ag, L, bc, ah i
	var bd, y, be, ai, bf, bg, bh, bi, l, bj, bk, bl, bm, bn, aj, bo i
	var bp, ak, k, N, al, am, an, bq, br, O, bs, bt, ao, ap, aq, bu i
	var bv, ar, bw, as, bx, by, at, bz, au, bA, bB, bC, bD, P, bE, bF i
	var bG, av, bH, aw, ax, bI, bJ, bK, bL, bM, bN, bO, bP, s, bQ, bR i
	var bS, bT, ay, bU, bV, az, bW, bX, bY, bZ, b0, b1, aA, b2, b3, aB i
	var b4, b5, aC, b6, b7, aD, b8, n i
	var aE, aF, aG, Q, aH, b9, aI, aJ, aK, aL, ca, cb, cc, cd d
	var ce, cf, cg, ch, ci, cj j
	_ = bM
	aM = m.G0
	c = aM - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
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
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(Q, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b9 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b9, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aL = aK
h:
	if base.F64_lt(aL, aI) != 0 {
		t = 1
		goto d
	}
c:
	S = 1
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ca, cb) != 0 {
		t = S
		goto d
	}
	cc = *D(p.Add(a, v(u(e))+8))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cc, cd) != 0 {
		t = S
		goto d
	}
	t = 0
d:
	m.G0 = g + 16
	if t != 0 {
		n = 1
		goto a
	}
	T = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != T {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		n = T
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	U = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+U) < u(aX) {
		n = U
		goto a
	}
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	V = aY + aZ*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l2))+12))
	W = a0 + a1*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a4
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a5 + a6*r
	a7 = *I(p.Add(a, u(aa)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a7 + a8*r + r
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + r
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	a9 = *I(p.Add(a, u(ab)))
	if af == a9 {
		ag = ae
		goto n
	}
	ba = Fn29994(m, Z, af, l1+r, f, q)
	a = m.M
	if ba != 0 {
		goto o
	}
	bb = *I(p.Add(a, u(H)))
	ag = bb
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	be = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = be
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bf = *I(p.Add(a, v(u(c))+368))
	bg = *I(p.Add(a, v(u(c))+364))
	if bf == bg {
		n = y
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+372))
	bi = Fn29994(m, 0-Z, bh, e, f, q)
	a = m.M
	if bi != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+312)) = b(l)
	bj = 1
	*B(p.Add(a, v(u(c))+308)) = b(bj)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bk = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bk
	bl = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bl
	bm = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bm
	bn = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bn
	*I(p.Add(a, v(u(c))+280)) = l1
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ce
	aj = x + 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cf
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bp
	*I(p.Add(a, v(u(c))+268)) = l
	*I(p.Add(a, v(u(c))+264)) = l
	*I(p.Add(a, v(u(c))+260)) = l
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bq + (l-br)*O
	bs = *I(p.Add(a, u(ak)))
	bt = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bs + (l-bt)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	bu = *I(p.Add(a, u(al)))
	if aq == bu {
		goto e
	}
	bv = Fn29994(m, Y, aq+-24, l2+O, e, q)
	a = m.M
	if bv == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bw + as
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bx + as
	goto q
a:
	m.G0 = c + 400
	return n
g:
	aL = Q
	goto h
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = a2 + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = bc + ah
	*I(p.Add(a, u(H))) = L
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bd + ah
	ae = L
	goto m
r:
	n = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bz = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bz
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bA = *I(p.Add(a, v(u(c))+264))
	bB = *I(p.Add(a, v(u(c))+260))
	if bA == bB {
		goto f
	}
	bC = *I(p.Add(a, v(u(c))+268))
	bD = Fn29994(m, 0-Y, bC+-24, f, e, q)
	a = m.M
	if bD != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bE = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bE
	bF = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bF
	bG = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bG + av
	bH = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bH + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cg = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cg
	ch = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = ch
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aR
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aP
	bI = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bI
	ci = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = ci
	bJ = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bJ
	cj = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cj
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bL = *I(p.Add(a, u(o)))
	bM = Fn38394(m, c+280, c+176, aw, x, q, o)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto u
	}
	bO = *I(p.Add(a, u(o)))
	bP = *I(p.Add(a, v(u(o))+4))
	s = bO + (bK - bL)
v:
	if s == bP {
		goto w
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 4)))
	switch bQ + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	s = s + 168
	goto v
e:
	by = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = by
	goto s
f:
	b5 = *I(p.Add(a, v(u(c))+372))
	aC = 24
	*I(p.Add(a, v(u(c))+372)) = b5 + aC
	b6 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b6 + aC
	b7 = *I(p.Add(a, v(u(c))+380))
	aD = 1
	*I(p.Add(a, v(u(c))+380)) = b7 + aD
	Fn30113(m, c+348, aD)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b8 + 1
	goto p
u:
	return 0
w:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))))
	if b0 != 0 {
		goto r
	}
	b1 = *I(p.Add(a, v(u(c))+268))
	aA = -24
	*I(p.Add(a, v(u(c))+268)) = b1 + aA
	b2 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b2 + aA
	b3 = *I(p.Add(a, v(u(c))+276))
	aB = 1
	*I(p.Add(a, v(u(c))+276)) = b3 + aB
	Fn30283(m, c+244, aB)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b4 + 1
	goto t
y:
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bY)
	goto b
x:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 4)))
	ay = bS + bT*44
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bV = *I(p.Add(a, v(u(ay))+28))
	if bU != bV {
		goto b
	}
	az = *I(p.Add(a, u(w)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bW+-58)&255) {
		goto b
	}
	bX = 49
	*B(p.Add(a, u(az))) = b(bX)
	goto b
}
func Fn40393(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var am, c, an, ao, ap, aq, ar, as, at, au, q, av, aw, ax, ay, az i
	var aA, z, aB, A, C, aC, E, r, F, G, aD, aE, H, aF, K, aG i
	var L, aH, aI, aJ, aK, aL, aM, N, e, aN, s, g, k, O, aO, aP i
	var aQ, P, t, aR, aS, Q, R, S, h, aT, aU, T, aV, aW, U, V i
	var aX, aY, W, w, aZ, X, a0, Y, a1, Z, a2, aa, a3, ab, a4, a5 i
	var ac, x, a6, a7, a8, l, ad, n, ae i
	var a9, ba, bb, af, bc, bd, be, ag, bf, bg, f d
	var bh, ah, bi, ai, bj, aj, bk, bl, bm, bn, bo, bp, bq, y, br, bs j
	var o, bt, bu, ak, al, bv j
	am = m.G0
	c = am - 224
	m.G0 = c
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 44, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 1 {
		goto h
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a9 = Fn40387(m, ar, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = a9
b:
	m.G0 = c + 224
	return f
h:
	at = Fn40412(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 1 {
		goto i
	}
	q = c + 176
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = 0
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(q))) = bh
	Fn40919(m, q)
	a = m.M
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	ba = Fn40383(m, av, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		f = ba
		goto b
	}
a:
	return d(0)
i:
	ax = Fn40414(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 44, 4)))
	z = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = z + -1
	if u(z) < u(A) {
		goto j
	}
	C = A
k:
	if u(C) <= u(ax) {
		goto l
	}
	Fn34223(m, c+88, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = c + 136
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = F
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = ah
	G = c + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(F)
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = bi
	*I(p.Add(a, v(u(c))+132)) = E
	*I(p.Add(a, v(u(c))+128)) = E
	ai = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+48)) = ai
	*J(p.Add(a, v(u(c))+104)) = ai
	bj = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+32)) = bj
	aD = Fn40916(m, c+48, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto m
	}
	H = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = H
	aF = i(*B(p.Add(a, v(u(c))+116)))
	if aF != 0 {
		goto n
	}
	K = 24
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = H + K
	bb = Fn40756(m, c+176, l0, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = bb
	goto b
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 44, 4)))
	T = m.T0[aU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn34156(m, c+80, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	U = base.I32_wrap_i64(y)
	if h == U {
		goto d
	}
	if h+24 != U {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = h
	if 1 < u(T) {
		goto p
	}
	V = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = h + V
	be = Fn40918(m, c+176, l1, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = be
	goto b
j:
	C = 0
	goto k
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 44, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn34156(m, c+120, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = aj
	aM = *I(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+144)) = aj
	N = 8
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l2+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = bk
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bm = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bm
	bn = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = bn
	*J(p.Add(a, v(u(c))+160)) = bl
	bo = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+16)) = bo
	bp = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, u(c))) = bp
	e = Fn40917(m, c+176, c+16, c, c+160)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 0
	if u(aJ) < 2 {
		goto r
	}
	s = 24
s:
	g = L
	k = L
	O = 1
t:
	if g == aM {
		goto e
	}
	*I(p.Add(a, v(u(c))+168)) = 1
	*I(p.Add(a, v(u(c))+160)) = k
	*I(p.Add(a, v(u(c))+164)) = s + k
	Fn40758(m, e, c+160, c+216)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+164)) = g + s
	*I(p.Add(a, v(u(c))+160)) = g
	af = Fn40759(m, c+216, c+160, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	bc = *D(p.Add(a, v(u(c))+208))
	if (O|base.F64_lt(af, bc))&1 == 0 {
		goto u
	}
	*D(p.Add(a, v(u(c))+208)) = af
	aQ = m.G0
	P = 16
	t = aQ - P
	m.G0 = t
	aR = Fn29441(m, c+208, c+144, t+15)
	a = m.M
	m.G0 = t + P
	if aR != 0 {
		goto e
	}
u:
	R = 24
	g = g + R
	k = k + R
	O = 0
	goto t
n:
	K = 0
	goto o
r:
	s = 0
	goto s
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if S == 0 {
		goto v
	}
	Fn40786(m, S, e)
	a = m.M
	*I(p.Add(a, v(u(e))+24)) = 0
v:
	*J(p.Add(a, v(u(e))+16)) = 0
	bd = *D(p.Add(a, v(u(c))+208))
	f = bd
	goto b
f:
	aS = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if Q == 0 {
		goto w
	}
	Fn40786(m, Q, e)
	a = m.M
	*I(p.Add(a, v(u(e))+24)) = 0
w:
	*J(p.Add(a, v(u(e))+16)) = 0
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
d:
	Fn34223(m, c+104, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(w)
	*I(p.Add(a, v(u(c))+136)) = w
	*I(p.Add(a, v(u(c))+132)) = W
	*I(p.Add(a, v(u(c))+128)) = W
	br = *J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = br
	bs = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bs
	o = 0
	*J(p.Add(a, v(u(c))+120)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = o
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = bt
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+176)) = bu
	*I(p.Add(a, v(u(c))+200)) = w
	*J(p.Add(a, v(u(c))+192)) = o
	if 1 < u(T) {
		goto x
	}
	ak = 4294967296
y:
	al = ak | base.I64_extend_i32_u(h)
	*J(p.Add(a, v(u(c))+144)) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = y
	*J(p.Add(a, v(u(c))+72)) = al
	*J(p.Add(a, v(u(c))+64)) = y
	Fn40757(m, c+176, c+72, c+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+216)) = 0
	X = 1
z:
	a0 = Fn34202(m, c+160, c+128)
	a = m.M
	if a0^1 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+152)) = 1
	Y = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+144)) = Y
	a1 = i(*B(p.Add(a, v(u(c))+172)))
	if a1 != 0 {
		goto A
	}
	Z = 24
B:
	*I(p.Add(a, v(u(c))+148)) = Y + Z
	Fn40758(m, c+176, c+144, c+216)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+144)) = aa
	a3 = i(*B(p.Add(a, v(u(c))+172)))
	if a3 != 0 {
		goto C
	}
	ab = 24
D:
	*I(p.Add(a, v(u(c))+148)) = aa + ab
	ag = Fn40759(m, c+216, c+144, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	bf = *D(p.Add(a, v(u(c))+120))
	if (X|base.F64_lt(ag, bf))&1 == 0 {
		goto E
	}
	*D(p.Add(a, v(u(c))+120)) = ag
	a5 = m.G0
	ac = 16
	x = a5 - ac
	m.G0 = x
	a6 = Fn29441(m, c+120, c+208, x+15)
	a = m.M
	m.G0 = x + ac
	if a6 != 0 {
		goto g
	}
E:
	Fn34189(m, c+160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	X = 0
	goto z
p:
	V = 24
	goto q
x:
	ak = o
	goto y
g:
	n = c + 176
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ae == 0 {
		goto F
	}
	Fn40786(m, ae, n)
	a = m.M
	*I(p.Add(a, v(u(n))+24)) = 0
F:
	*J(p.Add(a, v(u(n))+16)) = 0
	bg = *D(p.Add(a, v(u(c))+120))
	f = bg
	goto b
c:
	a8 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 176
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if ad == 0 {
		goto G
	}
	Fn40786(m, ad, l)
	a = m.M
	*I(p.Add(a, v(u(l))+24)) = 0
G:
	*J(p.Add(a, v(u(l))+16)) = 0
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
A:
	Z = 0
	goto B
C:
	ab = 0
	goto D
}
func Fn43154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, c, R, e, f, aN, g, S, t, T, w, o, q, x, aO, aP i
	var aQ, aR, aS, aT, aU, aV, U, aW, aX, aY, aZ, V, z, A, a0, a1 i
	var W, X, a2, C, E, F, Y, Z, a3, a4, G, aa, h, H, ab, ac i
	var ad, a5, a6, r, a7, a8, K, ae, af, a9, ba, bb, ag, L, bc, ah i
	var bd, y, be, ai, bf, bg, bh, bi, l, bj, bk, bl, bm, bn, aj, bo i
	var bp, ak, k, N, al, am, an, bq, br, O, bs, bt, ao, ap, aq, bu i
	var bv, ar, bw, as, bx, by, at, bz, au, bA, bB, bC, bD, P, bE, bF i
	var bG, av, bH, aw, ax, bI, bJ, bK, bL, bM, bN, bO, bP, s, bQ, bR i
	var bS, bT, ay, bU, bV, az, bW, bX, bY, bZ, b0, b1, aA, b2, b3, aB i
	var b4, b5, aC, b6, b7, aD, b8, n i
	var aE, aF, aG, Q, aH, b9, aI, aJ, aK, aL, ca, cb, cc, cd d
	var ce, cf, cg, ch, ci, cj j
	_ = bM
	aM = m.G0
	c = aM - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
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
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aH = base.F64_sub(Q, aG)
	if base.F64_lt(aH, d(6.283185307179586)) == 0 {
		goto c
	}
	b9 = Fn29993(m, g+8, g)
	a = m.M
	aI = *D(p.Add(a, v(u(g))+8))
	aJ = base.F64_add(b9, aI)
	if base.F64_gt(aJ, aF) == 0 {
		goto c
	}
	aK = base.F64_add(aH, base.F64_add(aJ, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aK, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aL = aK
h:
	if base.F64_lt(aL, aI) != 0 {
		t = 1
		goto d
	}
c:
	S = 1
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ca, cb) != 0 {
		t = S
		goto d
	}
	cc = *D(p.Add(a, v(u(e))+8))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cc, cd) != 0 {
		t = S
		goto d
	}
	t = 0
d:
	m.G0 = g + 16
	if t != 0 {
		n = 1
		goto a
	}
	T = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aS != T {
		goto i
	}
	aT = *I(p.Add(a, v(u(l1))+64))
	aU = *I(p.Add(a, v(u(l1))+68))
	if u(aT+1) < u(aU) {
		n = T
		goto a
	}
i:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aV != 1 {
		goto j
	}
	U = 1
	aW = *I(p.Add(a, v(u(l2))+64))
	aX = *I(p.Add(a, v(u(l2))+68))
	if u(aW+U) < u(aX) {
		n = U
		goto a
	}
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l1))+12))
	V = aY + aZ*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l2))+12))
	W = a0 + a1*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a4
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a5 + a6*r
	a7 = *I(p.Add(a, u(aa)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a7 + a8*r + r
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + r
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	a9 = *I(p.Add(a, u(ab)))
	if af == a9 {
		ag = ae
		goto n
	}
	ba = Fn29994(m, Z, af, l1+r, f, q)
	a = m.M
	if ba != 0 {
		goto o
	}
	bb = *I(p.Add(a, u(H)))
	ag = bb
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	be = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = be
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bf = *I(p.Add(a, v(u(c))+368))
	bg = *I(p.Add(a, v(u(c))+364))
	if bf == bg {
		n = y
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+372))
	bi = Fn29994(m, 0-Z, bh, e, f, q)
	a = m.M
	if bi != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+312)) = b(l)
	bj = 1
	*B(p.Add(a, v(u(c))+308)) = b(bj)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bk = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bk
	bl = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bl
	bm = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bm
	bn = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bn
	*I(p.Add(a, v(u(c))+280)) = l1
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ce
	aj = x + 8
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cf
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bp
	*I(p.Add(a, v(u(c))+268)) = l
	*I(p.Add(a, v(u(c))+264)) = l
	*I(p.Add(a, v(u(c))+260)) = l
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bq + (l-br)*O
	bs = *I(p.Add(a, u(ak)))
	bt = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bs + (l-bt)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	bu = *I(p.Add(a, u(al)))
	if aq == bu {
		goto e
	}
	bv = Fn29994(m, Y, aq+-24, l2+O, e, q)
	a = m.M
	if bv == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = bw + as
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bx + as
	goto q
a:
	m.G0 = c + 400
	return n
g:
	aL = Q
	goto h
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = a2 + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = bc + ah
	*I(p.Add(a, u(H))) = L
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bd + ah
	ae = L
	goto m
r:
	n = 0
	goto a
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bz = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bz
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bA = *I(p.Add(a, v(u(c))+264))
	bB = *I(p.Add(a, v(u(c))+260))
	if bA == bB {
		goto f
	}
	bC = *I(p.Add(a, v(u(c))+268))
	bD = Fn29994(m, 0-Y, bC+-24, f, e, q)
	a = m.M
	if bD != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bE = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bE
	bF = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bF
	bG = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bG + av
	bH = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bH + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cg = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cg
	ch = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = ch
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aR
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aP
	bI = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bI
	ci = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = ci
	bJ = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bJ
	cj = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cj
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bL = *I(p.Add(a, u(o)))
	bM = Fn38394(m, c+280, c+176, aw, x, q, o)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto u
	}
	bO = *I(p.Add(a, u(o)))
	bP = *I(p.Add(a, v(u(o))+4))
	s = bO + (bK - bL)
v:
	if s == bP {
		goto w
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 4)))
	switch bQ + -2 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
b:
	s = s + 168
	goto v
e:
	by = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = by
	goto s
f:
	b5 = *I(p.Add(a, v(u(c))+372))
	aC = 24
	*I(p.Add(a, v(u(c))+372)) = b5 + aC
	b6 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b6 + aC
	b7 = *I(p.Add(a, v(u(c))+380))
	aD = 1
	*I(p.Add(a, v(u(c))+380)) = b7 + aD
	Fn30113(m, c+348, aD)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b8 + 1
	goto p
u:
	return 0
w:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))))
	if b0 != 0 {
		goto r
	}
	b1 = *I(p.Add(a, v(u(c))+268))
	aA = -24
	*I(p.Add(a, v(u(c))+268)) = b1 + aA
	b2 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b2 + aA
	b3 = *I(p.Add(a, v(u(c))+276))
	aB = 1
	*I(p.Add(a, v(u(c))+276)) = b3 + aB
	Fn30283(m, c+244, aB)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b4 + 1
	goto t
y:
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bY)
	goto b
x:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(s+104)), 0, 4)))
	ay = bS + bT*44
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bV = *I(p.Add(a, v(u(ay))+28))
	if bU != bV {
		goto b
	}
	az = *I(p.Add(a, u(w)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bW+-58)&255) {
		goto b
	}
	bX = 49
	*B(p.Add(a, u(az))) = b(bX)
	goto b
}
func Fn43356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, U, e, f, aP, g, V, x, W, C, q, r, y, aQ, aR i
	var aS, aT, aU, aV, aW, aX, X, aY, aZ, a0, a1, Y, Z, E, F, a2 i
	var a3, aa, G, K, ab, ac, a4, a5, L, ad, k, N, ae, af, ag, a6 i
	var a7, s, a8, a9, O, ah, ai, ba, bb, bc, aj, P, bd, ak, be, z i
	var bf, al, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, am, bp, bq, an i
	var l, Q, ao, ap, aq, br, bs, t, bt, bu, R, ar, as, bv, bw, bx i
	var at, S, by, au, bz, av, bA, aw, bB, bC, bD, bE, w, bF, bG, bH i
	var bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, bR, n, ay, az, aA, bS i
	var bT, bU, bV, aB, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, T, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bJ, bO
	aO = m.G0
	c = aO - 384
	m.G0 = c
	U = 24
	e = l1 + U
	f = l2 + U
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(T, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, T)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		x = 1
		goto d
	}
c:
	V = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		x = V
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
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
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != W {
		goto h
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = W
		goto a
	}
h:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto i
	}
	X = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+X) < u(aZ) {
		o = X
		goto a
	}
i:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Y = 20
	Z = a0 + a1*Y
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = F
	*I(p.Add(a, v(u(c))+376)) = E
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	aa = a2 + a3*Y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = K
	*I(p.Add(a, v(u(c))+368)) = G
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = a5
	L = 0
	*I(p.Add(a, v(u(c))+356)) = L
	*I(p.Add(a, v(u(c))+352)) = L
	*I(p.Add(a, v(u(c))+348)) = L
	ad = c + 376
	k = c + 356
	N = c + 352
	ae = c + 348
	af = c + 364
	ag = c + 360
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a6 + a7*s
	a8 = *I(p.Add(a, u(ad)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a8 + a9*s + s
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + s
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
j:
	ai = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, u(ae)))
	if ai == ba {
		aj = ah
		goto k
	}
	bb = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if bb != 0 {
		goto l
	}
	bc = *I(p.Add(a, u(N)))
	aj = bc
k:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = F
	*I(p.Add(a, v(u(c))+336)) = E
	bf = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = bf
	Fn30113(m, c+332, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = al
	*I(p.Add(a, v(u(c))+352)) = al + 24
	Fn30113(m, c+332, 1)
	a = m.M
m:
	bg = *I(p.Add(a, v(u(c))+352))
	bh = *I(p.Add(a, v(u(c))+348))
	if bg == bh {
		o = z
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+356))
	bj = Fn29994(m, 0-ac, bi, e, f, r)
	a = m.M
	if bj != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bk = 1
	*B(p.Add(a, v(u(c))+292)) = b(bk)
	*I(p.Add(a, v(u(c))+288)) = F
	*I(p.Add(a, v(u(c))+284)) = E
	bl = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bl
	bm = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = bm
	bn = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bo
	*I(p.Add(a, v(u(c))+264)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = cd
	am = y + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = ce
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bq
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	an = c + 368
	l = c + 252
	Q = c + 248
	ao = c + 244
	ap = c + 260
	aq = c + 256
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = br + bs*t
	bt = *I(p.Add(a, u(an)))
	bu = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bt + bu*t + t
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	ar = R
n:
	as = *I(p.Add(a, u(l)))
	bv = *I(p.Add(a, u(ao)))
	if as == bv {
		at = ar
		goto o
	}
	bw = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if bw != 0 {
		goto p
	}
	bx = *I(p.Add(a, u(Q)))
	at = bx
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+240)) = b(av)
	*I(p.Add(a, v(u(c))+236)) = K
	*I(p.Add(a, v(u(c))+232)) = G
	bA = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bA
	Fn30113(m, c+228, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aw
	*I(p.Add(a, v(u(c))+248)) = aw + 24
	Fn30113(m, c+228, 1)
	a = m.M
q:
	bB = *I(p.Add(a, v(u(c))+248))
	bC = *I(p.Add(a, v(u(c))+244))
	if bB == bC {
		goto e
	}
	bD = *I(p.Add(a, v(u(c))+252))
	bE = Fn29994(m, 0-ab, bD, f, e, r)
	a = m.M
	if bE != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = K
	*I(p.Add(a, v(u(c))+180)) = G
	bF = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bF
	bG = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bG
	bH = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bH
	bI = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bI
	*I(p.Add(a, v(u(c))+160)) = l2
	cf = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = cf
	cg = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = cg
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bJ = Fn29995(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aT
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aR
	bK = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bK
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bL = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bL
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bN = *I(p.Add(a, u(q)))
	bO = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, u(q)))
	bR = *I(p.Add(a, v(u(q))+4))
	n = bQ + (bM - bN)
s:
	if n == bR {
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ay == 2 {
		goto u
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if az != 2 {
		goto v
	}
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 246 < u((bS+-58)&255) {
		goto b
	}
	bT = 49
	*B(p.Add(a, u(aA))) = b(bT)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 384
	return o
f:
	aN = T
	goto g
l:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bd + ak
	*I(p.Add(a, u(N))) = P
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = be + ak
	ah = P
	goto j
w:
	o = 0
	goto a
p:
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = by + au
	*I(p.Add(a, u(Q))) = S
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bz + au
	ar = S
	goto n
e:
	b4 = *I(p.Add(a, v(u(c))+356))
	aE = 24
	*I(p.Add(a, v(u(c))+356)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+364))
	aF = 1
	*I(p.Add(a, v(u(c))+364)) = b6 + aF
	Fn30113(m, c+332, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = b7 + 1
	goto m
r:
	return 0
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	if bZ != 0 {
		goto w
	}
	b0 = *I(p.Add(a, v(u(c))+252))
	aC = 24
	*I(p.Add(a, v(u(c))+252)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+260))
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = b2 + aD
	Fn30113(m, c+228, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = b3 + 1
	goto q
v:
	switch ay + -1 {
	case 0, 2:
		goto x
	default:
	}
	switch az + -1 {
	case 0, 2:
	default:
		goto b
	}
x:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bV != 0 {
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, u(aB))) = b(bX)
	goto b
}
func Fn44838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, al, E, am, an, ao, s, ap, aq, ar, as, at, au, av, aw, ax j
	var ay j
	var az, b, F, G, aA, f, aB, aC, aD, aE, aF, aG, aH, aI, aJ, t i
	var w, aK, aL, H, x, K, aM, d, h, l, aN, aO, aP, y, z, aQ i
	var aR, L, aS, N, aT, e, aU, A, O, P, aV, aW, Q, aX, R, n i
	var T, U, aY, o, aZ, a0, V, W, a1, a2, a3, a4, a5, c, a6, a7 i
	var a8, a9, ba, bb, X, bc, Y, Z, aa, bd, ab, q, ac, ad, be, r i
	var bf, bg, ae, af, bh, bi, ag, bj, bk, bl, C, ah, bm, bn, bo, bp i
	var D, bq, br, bs, bt, bu, ai, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var aj, ak i
	_, _, _, _, _ = a3, bo, bA, bL, bS
	g = 0
	az = m.G0
	b = az - 144
	m.G0 = b
	F = b + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+60)) = g
	*I(p.Add(a, v(u(b))+56)) = 14721240
	G = Fn9646(m, b+76, 9359917)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	*J(p.Add(a, u(F))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = 1
	f = Fn65726(m, b+104, b+56)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+56)) = 14721240
	aG = i(*S(p.Add(a, v(u(b))+87)))
	if -1 < aG {
		goto l
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aI = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
l:
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = E
	*J(p.Add(a, v(u(b))+56)) = E
	aJ = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	t = 34
m:
	w = t + 1
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+t+-34)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+1+aK)), 0, 1))))
	if aL&8 != 0 {
		t = w
		goto m
	}
	H = l1 + w
	x = H + -35
	K = b + 56
	aM = m.G0
	d = aM - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = x
	*I(p.Add(a, v(u(d))+8)) = K
	if K != 0 {
		goto n
	}
	h = 0
o:
	l = 1
	switch i(4) {
	case 0:
		goto p
	default:
		e = l
	case 4:
		goto g
	case 6:
		goto q
	}
a:
	m.G0 = d + 16
	if e != 0 {
		goto r
	}
	aU = *I(p.Add(a, k[17]))
	A = w
s:
	O = 1
	P = A + O
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+A+O)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+1+aV)), 0, 1))))
	if aW&8 != 0 {
		A = P
		goto s
	}
	Q = b + 56
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = am
	an = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+40)) = an
	aX = *I(p.Add(a, k[17]))
	R = aX + 1
	n = P
t:
	T = n + 1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+U)), 0, 1))))
	if aY&8 != 0 {
		n = T
		goto t
	}
	if U == 58 {
		goto u
	}
	V = n + 0
	W = 1
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = V
	*I(p.Add(a, u(Q))) = W
	a1 = *I(p.Add(a, v(u(b))+56))
	if a1 == 0 {
		goto w
	}
	a2 = *I(p.Add(a, v(u(b))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = a2
	a3 = Fn65726(m, l0+8, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14721240
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 135, 1))))
	if -1 < b7 {
		goto x
	}
	b8 = *I(p.Add(a, v(u(b))+124))
	b9 = *I(p.Add(a, v(u(b))+132))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
x:
	m.G0 = b + 144
	return
e:
	return
k:
	aC = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 14721240
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 87, 1))))
	if -1 < aD {
		goto y
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aF = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto e
d:
	b4 = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < b4 {
		goto f
	}
	b5 = *I(p.Add(a, u(c)))
	b6 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
	goto f
z:
	*I(p.Add(a, v(u(b))+56)) = 14721240
	bY = i(*S(p.Add(a, v(u(b))+87)))
	if -1 < bY {
		goto A
	}
	bZ = *I(p.Add(a, v(u(b))+76))
	b0 = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
A:
	b1 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < b1 {
		goto d
	}
	b2 = *I(p.Add(a, v(u(b))+16))
	b3 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
	goto d
c:
	bU = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14721240
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 135, 1))))
	if -1 < bV {
		goto B
	}
	bW = *I(p.Add(a, v(u(b))+124))
	bX = *I(p.Add(a, v(u(b))+132))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto e
r:
	bR = *I(p.Add(a, v(u(b))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = bR
	bS = Fn65726(m, l0+8, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	goto f
n:
	h = d + 8
	goto o
h:
	e = 0
	goto a
g:
	y = 1
	z = -16
C:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[18]))), 0, 4)))
	aR = Fn65746(m, aQ, d+12, h)
	a = m.M
	if aR != 0 {
		e = y
		goto a
	}
	L = *I(p.Add(a, v(u(d))+12))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aS != 45 {
		e = y
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = L + 1
	N = z + 4
	if N != 0 {
		z = N
		goto C
	}
	aT = Fn65746(m, 6, d+12, h)
	a = m.M
	if aT != 0 {
		e = y
		goto a
	}
	goto h
q:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aO != 123 {
		e = l
		goto a
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 37, 1))))
	if aP != 125 {
		e = l
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = H + -34
	goto g
p:
	aN = Fn65746(m, 16, d+12, h)
	a = m.M
	if aN == 0 {
		goto h
	}
	e = l
	goto a
u:
	o = T
D:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+aZ)), 0, 1))))
	if a0&8 != 0 {
		o = o + 1
		goto D
	}
	aj = 0
	V = o + aj
	W = aj
	goto v
w:
	a5 = *I(p.Add(a, v(u(b))+60))
	c = Fn9646(m, b+28, 9359917)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	Fn44836(m, b+56, l1, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < a8 {
		goto E
	}
	a9 = *I(p.Add(a, u(c)))
	ba = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
E:
	ao = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, u(c))) = ao
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = bb
	X = *I(p.Add(a, v(u(b))+68))
	bc = *I(p.Add(a, v(u(c))+4))
	Y = i(*S(p.Add(a, v(u(c))+11)))
	if Y < 0 {
		goto F
	}
	Z = Y
G:
	if Z == 0 {
		ag = X
		goto H
	}
	aa = b + 56
	bd = *I(p.Add(a, k[17]))
	ab = bd + 1
	q = X
I:
	ac = q + 1
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+ad)), 0, 1))))
	if be&8 != 0 {
		q = ac
		goto I
	}
	if ad == 58 {
		goto J
	}
	ae = q + 0
	af = 1
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ae
	*I(p.Add(a, u(aa))) = af
	bh = *I(p.Add(a, v(u(b))+56))
	if bh != 0 {
		goto L
	}
	bi = *I(p.Add(a, v(u(b))+60))
	ag = bi
H:
	s = Fn9459(m, l1+ag, b+56, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if 9223372036854775807 <= v(s) {
		goto i
	}
	if s == 0 {
		goto i
	}
	bk = *I(p.Add(a, v(u(b))+56))
	bl = *I(p.Add(a, k[17]))
	C = bk
M:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl+1+ah)), 0, 1))))
	if bm&8 != 0 {
		C = C + 1
		goto M
	}
	if ah == 0 {
		goto N
	}
i:
	bn = *I(p.Add(a, v(u(b))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = bn
	bo = Fn65726(m, l0+8, f)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		goto d
	}
b:
	bN = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bO {
		goto O
	}
	bP = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto c
L:
	bK = *I(p.Add(a, v(u(b))+96))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = bK
	bL = Fn65726(m, l0+8, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto d
F:
	Z = bc
	goto G
J:
	r = ac
P:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+bf)), 0, 1))))
	if bg&8 != 0 {
		r = r + 1
		goto P
	}
	ak = 0
	ae = r + ak
	af = ak
	goto K
N:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ap
	aq = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = aq
	D = b + 16
	bq = i(*S(p.Add(a, v(u(c))+11)))
	if bq < 0 {
		goto Q
	}
	ar = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = ar
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = br
R:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = as
	*I(p.Add(a, v(u(b))+56)) = 14721240
	at = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+60)) = at
	ai = b + 76
	bv = i(*S(p.Add(a, v(u(b))+27)))
	if bv < 0 {
		goto S
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = au
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4))) = bw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+88)) = s
	bA = Fn65726(m, l0+8, b+56)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto U
	}
	goto z
Q:
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, D, bs, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto R
j:
	bG = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < bH {
		goto V
	}
	bI = *I(p.Add(a, v(u(b))+16))
	bJ = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto b
S:
	bx = *I(p.Add(a, v(u(b))+16))
	by = *I(p.Add(a, v(u(b))+20))
	Fn7948(m, ai, bx, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto j
	}
	goto T
U:
	bC = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 14721240
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 87, 1))))
	if -1 < bD {
		goto W
	}
	bE = *I(p.Add(a, v(u(b))+76))
	bF = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto j
}
func Fn52993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, c, G, K, ax, ay, f, az, L, aA, aB, aC, aD, N, O, r i
	var aE, s, P, Q, R, aF, aG, T, U, aH, aI, d, V, aJ, aK, aL i
	var aM, t, aN, aO, aP, aQ, aR, aS, W, aT, l, aU, aV, aW, X, aX i
	var aY, aZ, a0, Y, a1, a2, Z, a3, w, a4, a5, a6, aa, ab, a7, a8 i
	var ac, x, a9, ba, bb, bc, bd, C, be, bf, bg, bh, bi, bj, ad, bk i
	var bl, D, bm, ae, af, e, ag, E, bn, bo, bp, bq, br, bs, ah, bt i
	var n, bu, bv, bw, ai, bx, by, bz, bA, aj, y, bB, ak, al, bC, bD i
	var o, am, bE, bF, an, ao, ap, bG, aq, ar, bH, bI, as, bJ, at, bK i
	var z, bL, bM, bN, au, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var av, g, bZ, b0, q i
	var A, F, b1, b2, b3, k, b4 j
	_, _, _, _ = aE, bB, bX, bZ
	aw = m.G0
	c = aw - 784
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if G == 0 {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	if K != 0 {
		f = K
		goto n
	}
m:
	ax = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	f = ay
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if L == 30 {
		goto o
	}
	if L != 8 {
		goto p
	}
o:
	if l4 == 0 {
		goto q
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 208, 4)))
	A = m.T0[aB].(func(*base.Module, i) j)(m, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if N == aD {
		goto f
	}
	O = 18406848
	r = N
r:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	aE = base.B2i32(v(F) < v(A))
	if v(F) < v(A) {
		goto s
	}
	s = r
t:
	if v(F) < v(A) {
		goto u
	}
	P = 0
v:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r+P)), 0, 4)))
	if Q != 0 {
		O = s
		r = Q
		goto r
	}
	if s == 18406848 {
		goto f
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	if v(A) < v(b1) {
		goto f
	}
q:
	R = 0
	Fn52178(m, 1148, R, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = 138
d:
	m.G0 = c + 784
	return q
h:
	bE = Fn52861(m, c+272, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		q = 207
		goto d
	}
	*I(p.Add(a, v(u(c))+36)) = l2
	*J(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+20)) = c + 272
	base.MemoryFill(m, c+40, i(0), i(208))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = k
	an = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 2))) = h(an)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+220)), 0, 8))) = k
	*J(p.Add(a, v(u(c))+184)) = k
	*I(p.Add(a, v(u(c))+180)) = c + 176
	*J(p.Add(a, v(u(c))+212)) = k
	*J(p.Add(a, v(u(c))+252)) = k
	ao = 1
	*B(p.Add(a, v(u(c))+250)) = b(ao)
	*H(p.Add(a, v(u(c))+248)) = h(an)
	*B(p.Add(a, v(u(c))+240)) = b(ao)
	ap = Fn52976(m, c+16, c+268)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if ap != 0 {
		g = ap
		goto c
	}
	aq = *I(p.Add(a, v(u(c))+268))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	if ar&8192 == 0 {
		goto w
	}
	*I(p.Add(a, u(c))) = c + 272
	Fn52877(m, d, 2, 1814, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	g = 155
c:
	bZ = Fn52974(m, c+16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	q = g
	goto d
g:
	be = *I(p.Add(a, u(l4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 132, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		o = t
		goto e
	}
	bi = *I(p.Add(a, u(l4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+-148)), 0, 4)))
	ad = l4 + bj
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 112, 4)))
	D = m.T0[bl].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ae == af {
		o = t
		goto e
	}
	e = ae
x:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = ag + 32
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 200, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto y
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 276, 4)))
	ah = m.T0[bs].(func(*base.Module, i) i)(m, E)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto i
	}
	n = Fn11138(m, c+16, 124234)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 40, 4)))
	ai = m.T0[bw].(func(*base.Module, i, i) i)(m, ah, n)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto z
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bC {
		o = ai
		goto e
	}
	bD = *I(p.Add(a, u(n)))
	Fn9058(m, bD)
	a = m.M
	o = ai
e:
	am = C | o
	goto h
A:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bc {
		C = X
		goto g
	}
	bd = *I(p.Add(a, u(l)))
	Fn9058(m, bd)
	a = m.M
	C = X
	goto g
p:
	Y = Fn52812(m, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 1))))
	if a2&1 != 0 {
		goto B
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	a3 = m.G0
	w = a3 - 16
	m.G0 = w
	Fn14679(m, f, 0, Z, w+8)
	a = m.M
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 225, 1))))
	if a4 != 0 {
		goto j
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1442, 1))))
	if a5&24 == 0 {
		goto j
	}
	Fn14679(m, f, 1, Z, w+8)
	a = m.M
j:
	a6 = 1
	*B(p.Add(a, v(u(Y))+225)) = b(a6)
	m.G0 = w + 16
B:
	aa = *I(p.Add(a, v(u(l0))+8))
	if aa == 0 {
		goto C
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	if ab != 0 {
		ac = ab
		goto D
	}
C:
	a7 = m.G1
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+384)), 0, 4)))
	ac = a8
D:
	x = 0
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459576, 1))))
	ba = Fn52967(m, ac, l1, l2, l3, l4, a9, 1, x, x, x, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	q = ba
	goto d
f:
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if aG != 0 {
		q = 165
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+8))
	if T == 0 {
		goto E
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 44, 4)))
	if U != 0 {
		d = U
		goto F
	}
E:
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	d = aI
F:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = V
	aJ = *I(p.Add(a, u(l4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 132, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		am = V
		goto h
	}
	t = 0
	aN = *I(p.Add(a, u(l4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 132, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		C = t
		goto g
	}
	aR = *I(p.Add(a, u(l4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 192, 4)))
	W = m.T0[aS].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto k
	}
	l = Fn11138(m, c+16, 307376)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto k
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	X = m.T0[aW].(func(*base.Module, i, i) i)(m, W, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto G
	}
	goto A
a:
	return 0
s:
	s = O
	goto t
u:
	P = 4
	goto v
G:
	aY = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aZ {
		goto H
	}
	a0 = *I(p.Add(a, u(l)))
	Fn9058(m, a0)
	a = m.M
H:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
k:
	goto a
y:
	aj = e + 4
	y = *I(p.Add(a, v(u(D))+4))
	bB = base.B2i32(e == y)
	if e == y {
		goto I
	}
	ak = aj
J:
	if e == y {
		goto K
	}
	al = aj
L:
	if al != af {
		e = ak
		goto x
	}
	o = t
	goto e
z:
	by = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bz {
		goto M
	}
	bA = *I(p.Add(a, u(n)))
	Fn9058(m, bA)
	a = m.M
M:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
I:
	ak = e
	goto J
K:
	al = y
	goto L
N:
	if bU == 10 {
		goto O
	}
	av = 168
P:
	g = av
	goto c
b:
	bW = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn52974(m, c+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
w:
	if ar&1048576 != 0 {
		g = 197
		goto c
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 312, 4)))
	as = Fn52812(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	bK = m.G0
	z = bK - 16
	m.G0 = z
	Fn14679(m, d, 0, at, z+8)
	a = m.M
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 225, 1))))
	if bL != 0 {
		goto l
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1442, 1))))
	if bM&24 == 0 {
		goto l
	}
	Fn14679(m, d, 1, at, z+8)
	a = m.M
l:
	bN = 1
	*B(p.Add(a, v(u(as))+225)) = b(bN)
	m.G0 = z + 16
	au = Fn52978(m, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if au != 0 {
		g = au
		goto c
	}
	if bI == -1 {
		goto Q
	}
	bP = *I(p.Add(a, u(l4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 196, 4)))
	bR = m.T0[bQ].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	Fn54136(m, bR, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
Q:
	if am == 0 {
		g = 0
		goto c
	}
	bU = Fn54146(m, l4, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	goto N
O:
	av = 0
	goto P
}
func Fn55108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aW, e, h, aX, d, ao, aY, k, aZ, ap, aq, s, t, a0, V, A i
	var ar, a1, W, X, a2, Y, as, a3, at, a4, au, a5, av, aw, w, c i
	var a6, Z, ax, x, a7, a8, a9, ba, bb, bc, aa, ay, ab, bd, ac, az i
	var be, bf, bg, bh, aA, bi, aB, aC, r, bj, bk, l, y, bl, C, aD i
	var bm, bn, ad, D, g, bo, ae, aE, bp, bq, af, aF, ag, br, aG, aH i
	var bs, aI, bt, bu, E, G, H, aJ, bv, K, aK, n, L, N, O, bw i
	var z, P, bx, by, bz, bA, bB, Q, ah, aL, o, aM, bC, q, R, aN i
	var aO, ai, bD, aP, T, aQ, bE, aj, bF, aR, bG, ak, al, am, bH, aS i
	var aT i
	var bI, bJ, U, an, bK j
	var aU, aV, bL f
	aW = m.G0
	e = aW - 16
	m.G0 = e
	h = Fn12247(m, l1, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto p
	}
	w = 0
c:
	c = Fn9012(m, 128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	Z = 0
	*I(p.Add(a, u(c))) = Z
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(Z)
	*I(p.Add(a, v(u(e))+8)) = l1
	*I(p.Add(a, v(u(e))+4)) = c
	ax = c + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a7 < Z {
		goto q
	}
	bI = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = bI
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = a8
r:
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = U
	an = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = an
	*J(p.Add(a, v(u(c))+112)) = an
	ac = 0
	*I(p.Add(a, v(u(c))+104)) = ac
	*J(p.Add(a, v(u(c))+96)) = U
	*J(p.Add(a, v(u(c))+88)) = an
	*I(p.Add(a, v(u(c))+80)) = ac
	*I(p.Add(a, v(u(c))+36)) = -1
	az = 32
	*I(p.Add(a, v(u(c))+64)) = az
	*J(p.Add(a, v(u(c))+56)) = U
	*I(p.Add(a, v(u(c))+48)) = az
	*J(p.Add(a, v(u(c))+40)) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c+31)), 0, 4))) = ac
	be = Fn9060(m, 1, 16384)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+72)) = be
	bg = Fn9060(m, 1, 16384)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = bg
	aA = 1
	*B(p.Add(a, v(u(e))+12)) = b(aA)
	aU = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bi = *I(p.Add(a, v(u(l1))+12))
	aV = base.F32_convert_i32_u(bi + aA)
	if d == 0 {
		goto s
	}
	if base.F32_lt(base.F32_mul(aU, base.F32_convert_i32_u(d)), aV) == 0 {
		q = d
		R = w
		goto d
	}
s:
	aB = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	aC = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aV, aU)))
	if u(aC) < u(aB) {
		goto t
	}
	r = aC
u:
	if r == 1 {
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto v
	}
	l = r
f:
	y = *I(p.Add(a, v(u(l1))+4))
	if u(y) < u(l) {
		g = l
		goto w
	}
	if u(y) <= u(l) {
		goto b
	}
	bl = *I(p.Add(a, v(u(l1))+12))
	bL = *F(p.Add(a, v(u(l1))+16))
	C = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(bl), bL)))
	if u(y) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(y)) {
		goto g
	}
	if u(C) < 2 {
		goto x
	}
	aD = i(1) << (uint(32-base.I32_clz(C+-1)) % 32)
y:
	ad = aD
z:
	if u(ad) < u(l) {
		goto A
	}
	D = ad
B:
	if u(y) <= u(D) {
		goto b
	}
	if D == 0 {
		goto C
	}
	g = D
w:
	if u(g) < 1073741824 {
		goto D
	}
	Fn9770(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aS)
	*I(p.Add(a, u(l0))) = aT
	m.G0 = e + 16
	return
p:
	ao = base.I32_popcnt(d)
	if 1 < u(ao) {
		goto E
	}
	k = (d + -1) & h
i:
	aZ = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+k<<2)), 0, 4)))
	if ap == 0 {
		w = k
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if aq == 0 {
		w = k
		goto c
	}
	s = aq
F:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == h {
		goto G
	}
	if 1 < u(ao) {
		goto H
	}
	V = t & (d + -1)
j:
	if V != k {
		w = k
		goto c
	}
I:
	aw = *I(p.Add(a, u(s)))
	if aw != 0 {
		s = aw
		goto F
	}
	w = k
	goto c
E:
	if u(h) < u(d) {
		k = h
		goto i
	}
	aY = base.I32_rem_u_s(h, d)
	k = aY
	goto i
G:
	A = s + 8
	ar = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if W < ar {
		goto J
	}
	X = W
K:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if Y < 0 {
		goto L
	}
	as = Y
M:
	if X != as {
		av = ar
		goto N
	}
	a3 = *I(p.Add(a, u(A)))
	if W < 0 {
		goto O
	}
	at = A
P:
	a4 = *I(p.Add(a, u(l2)))
	if Y < 0 {
		goto Q
	}
	au = l2
R:
	a5 = Fn9463(m, at, au, X)
	a = m.M
	av = base.B2i32(a5 == 0)
N:
	if av == 0 {
		goto I
	}
	aS = 0
	aT = s
	goto h
H:
	if u(t) < u(d) {
		V = t
		goto j
	}
	a0 = base.I32_rem_u_s(t, d)
	V = a0
	goto j
J:
	X = a1
	goto K
L:
	as = a2
	goto M
O:
	at = a3
	goto P
Q:
	au = a4
	goto R
q:
	a9 = *I(p.Add(a, u(x)))
	ba = *I(p.Add(a, v(u(x))+4))
	Fn7948(m, ax, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		goto r
	}
	bc = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aa = e + 4
	ay = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = ay
	if ab == ay {
		goto S
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 1))))
	if bd != 1 {
		goto T
	}
	Fn55106(m, ab+8)
	a = m.M
T:
	Fn9018(m, ab, 128)
	a = m.M
S:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
d:
	aN = *I(p.Add(a, u(l1)))
	aO = aN + R<<2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if ai != 0 {
		goto U
	}
	bD = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = bD
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(aO))) = l1 + 8
	aP = *I(p.Add(a, u(c)))
	if aP == 0 {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aQ = q + -1
	if q&aQ != 0 {
		goto V
	}
	aj = T & aQ
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+aj<<2)), 0, 4))) = c
k:
	aR = 1
	bG = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bG + aR
	ak = 0
	*I(p.Add(a, v(u(e))+4)) = ak
	al = e + 4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = ak
	if am == ak {
		goto W
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 1))))
	if bH != 1 {
		goto X
	}
	Fn55106(m, am+8)
	a = m.M
X:
	Fn9018(m, am, 128)
	a = m.M
W:
	aS = aR
	aT = c
	goto h
b:
	o = *I(p.Add(a, v(u(l1))+4))
	aM = o + -1
	if o&aM != 0 {
		goto Y
	}
	q = o
	R = aM & h
	goto d
Z:
	aI = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aE
	if aI == 0 {
		E = aE
		goto aa
	}
	bt = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aI, bt<<2)
	a = m.M
	bu = *I(p.Add(a, u(l1)))
	E = bu
aa:
	*I(p.Add(a, v(u(l1))+4)) = g
	if ae == 0 {
		goto ab
	}
	base.MemoryFill(m, E, i(0), ae)
ab:
	G = *I(p.Add(a, v(u(l1))+8))
	if G == 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aJ = base.I32_popcnt(g)
	if 1 < u(aJ) {
		goto ac
	}
	K = H & (g + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+K<<2)), 0, 4))) = l1 + 8
	aK = *I(p.Add(a, u(G)))
	if aK == 0 {
		goto b
	}
	n = aK
	L = G
	N = K
ad:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(aJ) {
		goto ae
	}
	z = O & (g + -1)
n:
	if z != N {
		goto af
	}
	Q = n
	ah = N
o:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aL != 0 {
		n = aL
		L = Q
		N = ah
		goto ad
	}
	goto b
C:
	aG = *I(p.Add(a, u(l1)))
	aH = 0
	*I(p.Add(a, u(l1))) = aH
	if aG == aH {
		goto ag
	}
	bs = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aG, bs<<2)
	a = m.M
ag:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto b
e:
	bq = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	af = e + 4
	aF = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = aF
	if ag == aF {
		goto ah
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 1))))
	if br != 1 {
		goto ai
	}
	Fn55106(m, ag+8)
	a = m.M
ai:
	Fn9018(m, ag, 128)
	a = m.M
ah:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
t:
	r = aB
	goto u
v:
	bj = Fn7927(m, r)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto e
	}
	l = bj
	goto f
g:
	bm = Fn7927(m, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	ad = bm
	goto z
x:
	aD = C
	goto y
A:
	D = l
	goto B
D:
	ae = g << 2
	aE = Fn9012(m, ae)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	goto Z
ac:
	if u(H) < u(g) {
		K = H
		goto m
	}
	bv = base.I32_rem_u_s(H, g)
	K = bv
	goto m
ae:
	if u(O) < u(g) {
		z = O
		goto n
	}
	bw = base.I32_rem_u_s(O, g)
	z = bw
	goto n
af:
	P = E + z<<2
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bx == 0 {
		*I(p.Add(a, u(P))) = L
		Q = n
		ah = z
		goto o
	}
	by = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = by
	bz = *I(p.Add(a, u(P)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	*I(p.Add(a, u(n))) = bA
	bB = *I(p.Add(a, u(P)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = n
	Q = L
	ah = N
	goto o
Y:
	if !(u(o) <= u(h)) {
		q = o
		R = h
		goto d
	}
	bC = base.I32_rem_u_s(h, o)
	q = o
	R = bC
	goto d
U:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(c))) = bF
	*I(p.Add(a, u(ai))) = c
	goto k
V:
	if u(T) < u(q) {
		aj = T
		goto l
	}
	bE = base.I32_rem_u_s(T, q)
	aj = bE
	goto l
}
func Fn55453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, c, D, w, l, af, g, ag, E, ah, n, F, ai, e, aj, G i
	var ak, al, am, an, f, ao, H, ap, o, aq, ar, as, at, au, av, aw i
	var ax, K, ay, x, L, az, aA, aB, N, O, aC, P, aD, q, aE, r i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R i
	var aT, aU, aV, aW, aX, aY, S, aZ, y, a0, a1, T, a2, a3, a4, a5 i
	var a6, V, a7, W, a8, z, a9, ba, bb, bc, bd, be, X, bf, bg, s i
	var bh, bi, bj, bk, bl, bm, A, Y, Z, bn, bo, aa, bp, bq, h, br i
	var bs, ab, ac, bt, bu, bv, t, bw, ad, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, bS i
	var bT, bU, bV, bW, bX, bY, bZ, C i
	var b0, b1, b2, b3, b4, b5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, au, aF, aI, aK, aN, aQ, aU, bb, bl, bx, bA, bD, bF, bQ, bY
	ae = m.G0
	c = ae - 256
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if D == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = Fn55512(m, g+4, D, w)
	a = m.M
	if ag == l {
		n = l
		goto f
	}
	if u(w) < 34 {
		n = l
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if u(E) < 34 {
		n = l
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	n = base.B2i32(u(E) <= u(w)) & base.B2i32(ah == 1)
f:
	m.G0 = g + 16
	if n != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 209510
	F = 3863
	Fn52178(m, F, 0, c+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	C = F
i:
	m.G0 = c + 256
	return C
h:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = 406
	*I(p.Add(a, v(u(c))+100)) = 513028
	b0 = *J(p.Add(a, v(u(c))+100))
	*J(p.Add(a, v(u(c))+72)) = b0
	Fn52839(m, e+32, c+72)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	G = Fn55454(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G != 0 {
		d = G
		goto b
	}
	al = *I(p.Add(a, k[19]))
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	f = Fn55534(m, al, am, an, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = f
	switch l6 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	R = 1815
	*I(p.Add(a, u(c))) = 433820
	Fn52178(m, R, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = R
b:
	bS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), u(bS))
	bT = base.AtomicLoad32_8u(m, e, i(60))
	if bT != 1 {
		C = d
		goto i
	}
	bU = 0
	base.AtomicStore32_8(m, e, i(60), bU)
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	Fn57688(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto p
	}
	bY = 0
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = bZ + 1
	C = d
	goto i
c:
	return 0
q:
	*I(p.Add(a, u(l2))) = bH
	d = 0
	goto b
a:
	bJ = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), u(bK))
	bL = base.AtomicLoad32_8u(m, e, i(60))
	if bL != 1 {
		goto r
	}
	bM = 0
	base.AtomicStore32_8(m, e, i(60), bM)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	Fn57688(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto s
	}
	bQ = 0
	bR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = bR + 1
r:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto c
t:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if bv == 0 {
		goto u
	}
	t = Fn52838(m, c+100, 3, 13457)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150376
	ad = t + 4
	bx = Fn9639(m, ad, 1548074, 21)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto j
	}
	bz = *I(p.Add(a, u(l4)))
	bA = Fn8119(m, ad, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto j
	}
	bF = Fn59015(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
u:
	bH = Fn55582(m, A, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto q
k:
	bt = *I(p.Add(a, k[19]))
	Fn55540(m, bt, ac)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = ab
	goto b
d:
	bg = 0
	s = *I(p.Add(a, k[19]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(32), 4))), u(bg))
	bh = base.AtomicLoad32_8u(m, s, i(60))
	if bh != 1 {
		goto v
	}
	bi = 0
	base.AtomicStore32_8(m, s, i(60), bi)
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	Fn57688(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = bm + 1
v:
	A = *I(p.Add(a, v(u(c))+252))
	Y = 0
	Z = Fn55557(m, A+180, l1, Y, Y, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if Z != 0 {
		h = Z
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if bo != 0 {
		h = 0
		goto g
	}
	aa = Fn55456(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aa != 0 {
		h = aa
		goto g
	}
	Fn55457(m, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = 0
g:
	*I(p.Add(a, v(u(c))+96)) = 532
	*I(p.Add(a, v(u(c))+92)) = 513028
	br = *I(p.Add(a, k[19]))
	b3 = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+24)) = b3
	Fn52839(m, br+32, c+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	ab = h
	ac = A
	goto k
w:
	bb = Fn59015(m, o)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, u(l2)))
	be = *I(p.Add(a, u(l3)))
	X = Fn55711(m, f, l1, bd, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if X != 0 {
		ab = X
		ac = f
		goto k
	}
	goto d
x:
	aU = Fn59015(m, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(c))+252))
	if aW != 0 {
		goto d
	}
	aX = *I(p.Add(a, k[19]))
	aY = *I(p.Add(a, u(l2)))
	S = Fn55537(m, aX, aY, 1, c+252)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto b
	}
	y = *I(p.Add(a, v(u(c))+252))
	a0 = *I(p.Add(a, u(l2)))
	a1 = *I(p.Add(a, u(l3)))
	T = Fn55581(m, y, a0, a1, l5, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if T != 0 {
		z = T
		goto l
	}
	a3 = Fn55455(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto y
	}
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 173, 1))) = b(a5)
y:
	a6 = *I(p.Add(a, k[19]))
	V = Fn55549(m, a6, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if V != 0 {
		z = V
		goto l
	}
	W = Fn55454(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	z = W
l:
	a9 = *I(p.Add(a, k[19]))
	Fn55540(m, a9, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = z
	goto b
o:
	if f != 0 {
		goto d
	}
	Q = 1815
	*I(p.Add(a, v(u(c))+64)) = 393384
	Fn52178(m, Q, 0, c+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = Q
	goto b
m:
	if f == 0 {
		goto z
	}
	aw = *I(p.Add(a, k[19]))
	Fn55540(m, aw, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 1815
	*I(p.Add(a, v(u(c))+48)) = 393525
	Fn52178(m, K, 0, c+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = K
	goto b
n:
	if f != 0 {
		goto A
	}
	H = 1815
	*I(p.Add(a, v(u(c))+16)) = 393566
	Fn52178(m, H, 0, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = H
	goto b
A:
	o = Fn52838(m, c+100, 3, 13457)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	ar = Fn9639(m, o+4, 69468, 32)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto w
	}
	at = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn59015(m, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
z:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3444, 4)))
	L = *I(p.Add(a, v(u(l1))+3384))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902520), 4)))))
	if az < 1 {
		goto B
	}
	aA = *I(p.Add(a, k[21]))
	aB = Fn9471(m, aA, x)
	a = m.M
	if aB != 0 {
		goto C
	}
	N = 3871
	O = 0
	Fn52178(m, N, O, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = N
	goto b
B:
	q = Fn52838(m, c+100, 3, 13457)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	r = q + 4
	aF = Fn9639(m, r, 1510202, 27)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	aH = Fn9478(m, L)
	a = m.M
	aI = Fn9639(m, r, L, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	aK = Fn9639(m, r, 1015363, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	aM = Fn9478(m, x)
	a = m.M
	aN = Fn9639(m, r, x, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	goto x
C:
	P = 3634
	*I(p.Add(a, v(u(c))+32)) = 1
	Fn52178(m, P, 0, c+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = P
	goto b
e:
	aP = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = Fn59015(m, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
j:
	bC = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = Fn59015(m, t)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, az, c, A, n, Q, R, S, f, o, T, U, V, W, q, X i
	var Y, Z, r, s, aA, C, aa, D, aB, aC, aD, ab, aE, aF, aG, ac i
	var E, aH, ad, aI, F, t, aJ, e, ae, af, aK, aL, aM, aN, aO, w i
	var G, ag, ah, aP, x, ai, aj, ak, al, aQ, aR, am, aS, an, aT, aU i
	var aV, ao, aW, ap, aq, aX, aY, ar, aZ, K, a0, L, a1, a2, d, N i
	var a3, O, a4, y, as, at, au, av, a5, a6, a7, a8, aw, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, ax, ay, g, bl, l, bm, bn i
	var bo, bp, P i
	var bq, br, bs j
	_, _ = aE, bo
	z = 0
	az = m.G0
	c = az - 131152
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 54, 4)))
	Q = 24
	R = 65280
	S = 8
	f = n<<(uint(Q)%32) | n&R<<(uint(S)%32) | (i(u(n)>>(uint(S)%32))&R | i(u(n)>>(uint(Q)%32)))
	if f == z {
		P = z
		goto c
	}
	o = *I(p.Add(a, v(u(A))+48))
	T = 24
	U = 65280
	V = 8
	W = o<<(uint(T)%32) | o&U<<(uint(V)%32) | (i(u(o)>>(uint(V)%32))&U | i(u(o)>>(uint(T)%32)))
	if W == -1 {
		P = z
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 58, 4)))
	X = 24
	Y = 65280
	Z = 8
	r = q<<(uint(X)%32) | q&Y<<(uint(Z)%32) | (i(u(q)>>(uint(Z)%32))&Y | i(u(q)>>(uint(X)%32)))
	s = Fn9014(m, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if r == 0 {
		goto g
	}
	C = r
	aa = W
	D = s
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 131092, 4))) = aa
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+v(k[22]))) = aB
	aC = *I(p.Add(a, v(u(l0))+20))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 48, 4)))
	ab = i(u(aD)>>1) & 15
	if ab != 0 {
		goto j
	}
	bq = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 131144, 8))) = bq
k:
	*I(p.Add(a, v(u(c))+20)) = 270
	*I(p.Add(a, v(u(c))+16)) = 517560
	br = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = br
	F = 0
	t = Fn53750(m, c+131088, c+131144, 2, F, F, c+8, l5, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 2))))
	af = 8
	switch (ae<<(uint(af)%32)|i(u(ae)>>(uint(af)%32)))&65535 + -25 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
	Fn58989(m, 1010057, 517560, 286)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 131152
	return P
d:
	return 0
e:
	bm = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = bm - l
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = bn + l
	bo = Fn66533(m, c+131088)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	Fn9016(m, s)
	a = m.M
	P = l
	goto c
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ay = f - l2
	if u(ax) < u(ay) {
		goto p
	}
	g = ay
q:
	if g == 0 {
		l = g
		goto e
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	base.MemoryCopy(m, bl, c+16+l2, g)
	l = g
	goto e
a:
	bk = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, s)
	a = m.M
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 131128, 4))) = 0
	*J(p.Add(a, v(u(c))+v(k[23]))) = 0
	a6 = Fn66531(m, c+131088, 15, 1068516, 56)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto r
	}
	Fn58989(m, 883999, 517560, 212)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
s:
	if O == 0 {
		goto g
	}
	Fn58989(m, 361881, 517560, 204)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 131144, 4))) = i(512) << (uint(ab) % 32) & 130048
	aE = 0
	aF = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	ac = (aF | aG<<16) & 131071
	if ac != 0 {
		goto t
	}
	E = 147456
u:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 131148, 2))) = h(E)
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 131150, 1))))
	ad = 16
	aI = i(u(aH<<(uint(ad)%32)&16515072|E) >> (uint(ad) % 32))
	*B(p.Add(a, v(u(c))+v(k[24]))) = b(aI)
	goto k
t:
	E = ac | 131072
	goto u
f:
	if d == 0 {
		goto v
	}
	base.MemoryCopy(m, D, N, d)
v:
	if u(d) <= u(C) {
		goto w
	}
	Fn58989(m, 290431, 517560, 294)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
n:
	aU = *I(p.Add(a, v(u(l0))+20))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	ao = i(u(aV)>>1) & 15
	aW = *I(p.Add(a, k[25]))
	if ao != 0 {
		goto x
	}
	ap = aW & 131071
y:
	aq = *I(p.Add(a, u(l1)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 53, 1))))
	ar = e + ap - (aX<<9 | aY<<1) + -12
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	K = 8
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 1))))
	L = e + aZ<<(uint(K)%32) + a0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 5, 1))))
	d = a1<<(uint(K)%32) | a2 + -8
	N = L + K
	goto f
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 39, 4)))
	ai = 24
	aj = 65280
	ak = 8
	al = x<<(uint(ai)%32) | x&aj<<(uint(ak)%32) | (i(u(x)>>(uint(ak)%32))&aj | i(u(x)>>(uint(ai)%32)))
	aQ = *I(p.Add(a, v(u(l0))+20))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	am = i(u(aR)>>1) & 15
	aS = *I(p.Add(a, k[25]))
	if am != 0 {
		goto z
	}
	an = aS & 131071
A:
	if u(an+-57) < u(al) {
		goto B
	}
	d = al
	N = e + 49
	goto f
l:
	*I(p.Add(a, v(u(c))+24)) = l0
	*I(p.Add(a, v(u(c))+20)) = l5
	*I(p.Add(a, v(u(c))+16)) = t
	aK = Fn56833(m, c+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn56834(m, c+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(t))+184))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 54, 4)))
	G = 24
	ag = 65280
	ah = 8
	d = w<<(uint(G)%32) | w&ag<<(uint(ah)%32) | (i(u(w)>>(uint(ah)%32))&ag | i(u(w)>>(uint(G)%32)))
	N = e + aK*66 + aM*G + 136
	goto f
B:
	Fn58989(m, 1471190, 517560, 290)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
z:
	an = i(512) << (uint(am) % 32) & 130048
	goto A
x:
	ap = i(512) << (uint(ao) % 32) & 130048
	goto y
w:
	O = C - d
	if O == 0 {
		goto C
	}
	a4 = *I(p.Add(a, v(u(t))+184))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	as = 24
	at = 65280
	au = 8
	av = y<<(uint(as)%32) | y&at<<(uint(au)%32) | (i(u(y)>>(uint(au)%32))&at | i(u(y)>>(uint(as)%32)))
	if av != -1 {
		C = O
		aa = av
		D = D + d
		goto i
	}
C:
	goto s
r:
	*I(p.Add(a, v(u(c))+v(k[22]))) = s
	*I(p.Add(a, v(u(c))+v(k[26]))) = r
	if l2 != 0 {
		goto h
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(aw) < u(f) {
		goto h
	}
	*I(p.Add(a, v(u(c))+v(k[27]))) = aw
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(c))+v(k[28]))) = a9
	ba = Fn66532(m, c+131088, 4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 1 {
		goto D
	}
	Fn58989(m, 957518, 517560, 224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, v(u(c))+v(k[27]))) = 131072
	*I(p.Add(a, v(u(c))+v(k[28]))) = c + 16
	be = Fn66532(m, c+131088, 4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 1 {
		goto E
	}
	Fn58989(m, 957518, 517560, 235)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
D:
	bd = *I(p.Add(a, v(u(c))+v(k[29])))
	l = bd
	goto e
E:
	bh = *I(p.Add(a, v(u(c))+v(k[29])))
	if bh == f {
		goto F
	}
	Fn58989(m, 295160, 517560, 238)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
F:
	if u(l2) < u(f) {
		goto o
	}
	Fn58989(m, 361167, 517560, 239)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
p:
	g = ax
	goto q
}
func Fn57187(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, c, l, aj, f, F, G, ak, al, K, am, L, N, an, ao, ap i
	var aq, ar, r, d, A, n, O, P, as, at, au, Q, R, av, aw, ax i
	var o, ay, az, S, aA, T, aB, V, aC, t, W, aD, aE, aF, aG, aH i
	var e, aI, X, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Y, Z, aS, q i
	var aT, aU, aV, aW, aX, aY, aZ, a0, w, aa, ab, a1, a2, ac, a3, a4 i
	var x, a5, y, a6, C, D, ad, E, ae, a7, a8, a9, af, ba, s, bb i
	var bc, bd, be, z, bf, bg, bh i
	var k, ag, g, bi, bj, bk, ah, bl, bm, bn j
	_, _, _, _, _, _, _, _ = ak, an, as, av, aV, aX, bc, bg
	ai = m.G0
	c = ai - 1376
	m.G0 = c
	l = Fn57161(m, c+48, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 44, 48))) = f
	k = 0
	*J(p.Add(a, v(u(c))+36)) = k
	F = c + 240
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c+248), 0, 4))) = f
	G = c + 252
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, base.MemoryEA32(m, u(c), 232, 240))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c), 772, 776))) = f
	*J(p.Add(a, v(u(c))+764)) = k
	*I(p.Add(a, v(u(c))+236)) = G
	ak = 244
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(244), 4)))))
	K = 1
	am = al + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(244), 4))), u(am))
	L = c + 784
	*J(p.Add(a, base.MemoryEA32(m, u(L), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c+792), 0, 4))) = f
	N = c + 796
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, base.MemoryEA32(m, u(c), 776, 784))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1316, 1320))) = f
	*J(p.Add(a, v(u(c))+1308)) = k
	*I(p.Add(a, v(u(c))+780)) = N
	an = 788
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(788), 4)))))
	ap = ao + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(788), 4))), u(ap))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1324, 1328))) = f
	*B(p.Add(a, v(u(c))+1322)) = b(f)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1336, 1340))) = f
	base.MemoryFill(m, c+72, i(0), i(63))
	ag = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+144), 0, 8))) = ag
	*J(p.Add(a, v(u(c))+136)) = ag
	aq = 1
	*B(p.Add(a, v(u(c))+152)) = b(aq)
	base.MemoryFill(m, c+168, i(0), i(56))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(ar), 100, 104)))
	d = c + 232
	A = 1
	n = 0
	g = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 544, 552))) = g
	O = c + 784
	*J(p.Add(a, base.MemoryEA32(m, u(O), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1120, 1128))) = g
	*B(p.Add(a, base.MemoryEA32(m, u(d), 1128, 1129))) = b(A)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = g
	P = c + 796
	*I(p.Add(a, v(u(d))+548)) = P
	*I(p.Add(a, base.MemoryEA32(m, u(c+792), 0, 4))) = n
	*I(p.Add(a, u(O))) = P
	as = 556
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	au = at + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(au))
	*J(p.Add(a, u(d))) = g
	Q = c + 240
	*J(p.Add(a, base.MemoryEA32(m, u(Q), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA32(m, u(c+248), 0, 4))) = n
	R = c + 252
	*I(p.Add(a, v(u(d))+4)) = R
	*I(p.Add(a, u(Q))) = R
	av = 12
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ax = aw + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ax))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+204)) = 3
	o = 0
	*I(p.Add(a, v(u(c))+212)) = o
	*B(p.Add(a, v(u(c))+164)) = b(o)
	*J(p.Add(a, v(u(c))+156)) = 4294967296
	*I(p.Add(a, v(u(c))+168)) = o
	*J(p.Add(a, v(u(c))+220)) = 0
	*I(p.Add(a, v(u(c))+148)) = o
	*I(p.Add(a, v(u(c))+180)) = o
	ay = *I(p.Add(a, base.MemoryEA32(m, u(r), 20, 24)))
	az = i(*B(p.Add(a, base.MemoryEA32(m, u(ay), 49, 50))))
	if az&128 == o {
		goto g
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1372, 1376))) = 565
	*I(p.Add(a, v(u(c))+1368)) = 338747
	bi = *J(p.Add(a, v(u(c))+1368))
	*J(p.Add(a, v(u(c))+24)) = bi
	S = 0
	Fn54362(m, S, r, c+72, S, c+24, c+232)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	V = 0
	*I(p.Add(a, v(u(c))+208)) = V
	*B(p.Add(a, v(u(c))+164)) = b(V)
	*I(p.Add(a, v(u(c))+200)) = 3
i:
	aC = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	t = *I(p.Add(a, v(u(c))+80))
	W = (aC + -1) & t
	switch W + -99 {
	case 0, 2:
		goto d
	default:
	}
	if W&-5 == 112 {
		goto d
	}
	*I(p.Add(a, v(u(c))+1372)) = 655
	*I(p.Add(a, v(u(c))+1368)) = 512443
	bk = *J(p.Add(a, v(u(c))+1368))
	*J(p.Add(a, v(u(c))+8)) = bk
	aD = Fn59087(m, t, r, 0, -1, c+8, l+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l)))
	aG = *I(p.Add(a, base.MemoryEA32(m, u(aF), 48, 52)))
	aH = i(*B(p.Add(a, base.MemoryEA32(m, u(t+aG&1+-6), 0, 1))))
	if aH&32 != 0 {
		goto d
	}
	e = Fn9055(m, 48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	X = Fn9036(m, 4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA32(m, u(X), 0, 4))) = 9706628
	Fn9040(m, X, 9706744, 3542)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
b:
	be = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA32(m, u(c), 36, 40)))
	if z == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 40, 44))) = z
	bf = *I(p.Add(a, base.MemoryEA32(m, u(c), 44, 48)))
	Fn9018(m, z, bf-z)
	a = m.M
k:
	bg = Fn57162(m, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto c
l:
	aX = Fn53157(m, c+232)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *I(p.Add(a, v(u(c))+40))
	a0 = *I(p.Add(a, v(u(c))+36))
	w = a0
m:
	if w != aZ {
		goto n
	}
	C = 10
e:
	D = *I(p.Add(a, v(u(c))+36))
	ad = *I(p.Add(a, v(u(c))+40))
	if D == ad {
		s = D
		goto o
	}
	E = D
p:
	ae = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA32(m, u(ae), 44, 45))))
	if a7 != 1 {
		goto q
	}
	a8 = Fn57157(m, ae)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn9058(m, a8)
	a = m.M
q:
	af = E + 4
	if af != ad {
		E = af
		goto p
	}
	ba = *I(p.Add(a, v(u(c))+36))
	s = ba
o:
	if s == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+40)) = s
	bb = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, s, bb-s)
	a = m.M
r:
	bc = Fn57162(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	m.G0 = c + 1376
	return C
a:
	aU = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn53157(m, c+232)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto b
g:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1372, 1376))) = 568
	*I(p.Add(a, v(u(c))+1368)) = 338747
	bj = *J(p.Add(a, v(u(c))+1368))
	*J(p.Add(a, v(u(c))+16)) = bj
	T = 0
	Fn54360(m, T, r, 1, c+72, T, c+16, c+232)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
s:
	aR = *I(p.Add(a, v(u(c))+212))
	Fn9058(m, aR)
	a = m.M
	Y = 0
	*I(p.Add(a, v(u(c))+212)) = Y
	Z = *I(p.Add(a, v(u(c))+148))
	if Z == Y {
		goto t
	}
	Fn54401(m, Z, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+148)) = 0
t:
	q = 0
	*I(p.Add(a, v(u(c))+168)) = q
	*I(p.Add(a, v(u(c))+88)) = q
	*I(p.Add(a, v(u(c))+80)) = q
	*B(p.Add(a, v(u(c))+164)) = b(q)
	*I(p.Add(a, v(u(c))+208)) = q
	*I(p.Add(a, v(u(c))+200)) = q
	*I(p.Add(a, v(u(c))+160)) = 8
	Fn57561(m, c+232)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto l
d:
	aP = Fn54338(m, c+72, c+232)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto i
	}
	goto s
j:
	ah = -1
	*J(p.Add(a, base.MemoryEA32(m, u(e), 8, 16))) = ah
	*I(p.Add(a, u(e))) = -1
	aL = 1
	*B(p.Add(a, base.MemoryEA32(m, u(e), 44, 45))) = b(aL)
	*I(p.Add(a, v(u(e))+40)) = 0
	*J(p.Add(a, v(u(e))+32)) = 0
	*J(p.Add(a, v(u(e))+24)) = 4294967295
	*J(p.Add(a, base.MemoryEA32(m, u(e+16), 0, 8))) = ah
	*I(p.Add(a, v(u(c))+68)) = e
	aM = *I(p.Add(a, base.MemoryEA32(m, u(r), 32, 36)))
	Fn57165(m, l, i(u(aM&64)>>6), t, aD, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn57166(m, c+36, c+68)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
u:
	C = ac
	goto e
n:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	*I(p.Add(a, v(u(c))+72)) = aa
	ab = Fn57188(m, aa)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ab != 10 {
		C = ab
		goto e
	}
	*I(p.Add(a, v(u(c))+240)) = 0
	*J(p.Add(a, v(u(c))+232)) = 0
	Fn57166(m, c+232, c+72)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	ac = Fn57189(m, c+232)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(c))+232))
	if y == 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+236)) = y
	a6 = *I(p.Add(a, v(u(c))+240))
	Fn9018(m, y, a6-y)
	a = m.M
v:
	if ac == 10 {
		w = w + 4
		goto m
	}
	goto u
f:
	a4 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA32(m, u(c), 232, 236)))
	if x == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 236, 240))) = x
	a5 = *I(p.Add(a, base.MemoryEA32(m, u(c), 240, 244)))
	Fn9018(m, x, a5-x)
	a = m.M
w:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto b
}
func Fn57568(m *base.Module, l0 int32) {
	a := m.M
	var e, b, d, o, q, r, f, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, J, K, L, N, g, O, P, Q, R, S, T i
	var W, X, Y, Z, aa, ab, l, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, c, ax, ay i
	var az, aA, aB, n, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, w, z, D, H, K, Q, T, X, ae, ah, al, am, an, aq, au
	_, _, _, _, _ = aw, aF, aI, aM, aN
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 63 < e {
		goto d
	}
	if 8 < u(e) {
		goto a
	}
	if i(1)<<(uint(e)%32)&278 == 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	switch e + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
b:
	an = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4))), base.Ui32(i(1))))
a:
	*I(p.Add(a, u(l0))) = 0
	return
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 500378, 444)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 0, 500378, 444)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *I(p.Add(a, u(l0)))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ax != 0 {
		goto m
	}
	ay = 0
	base.AtomicStore32_8(m, c, i(5), ay)
m:
	az = 0
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aA == az {
		goto n
	}
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aB != -268435456 {
		goto o
	}
n:
	n = 536870912
	aC = 0
	aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(n)))
	if aD+n <= aC {
		goto h
	}
	aE = base.AtomicLoad32_8u(m, c, i(4))
	if aE != 1 {
		goto a
	}
	aF = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = aJ + 1
	goto a
p:
	aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(268435456))))
	goto a
q:
	h = *I(p.Add(a, u(l0)))
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+376)), 0, 4)))
	aq = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, h, i(20), 4))), base.Ui32(ap)))
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(i(1))))
	if ar|268435456 != -1 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = av + 1
	goto a
f:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if Y != 0 {
		goto r
	}
	Z = 0
	base.AtomicStore32_8(m, b, i(117), Z)
r:
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if aa == 0 {
		goto s
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if ab != -268435456 {
		goto t
	}
s:
	l = 536870912
	ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(l)))
	if ac+l <= 0 {
		goto j
	}
	ad = base.AtomicLoad32_8u(m, b, i(116))
	if ad != 1 {
		goto b
	}
	ae = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ai + 1
	goto b
g:
	K = 120
	aV = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(120), 8)))))
	aW = aV + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, b, i(120), 8))), v(aW))
	aX = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(120), 8)))))
	if aX != 0 {
		goto b
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if L < 1 {
		goto u
	}
	N = 0
	base.AtomicStore32_8(m, b, i(117), N)
	g = 268435456
	O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(g)))
	if O+g <= g {
		goto k
	}
	P = base.AtomicLoad32_8u(m, b, i(116))
	if P != 1 {
		goto b
	}
	Q = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = W + 1
	goto b
e:
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+376)), 0, 4)))
	D = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(132), 4))), base.Ui32(C)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(i(1))))
	if E|268435456 != -1 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = J + 1
	goto b
d:
	if e == 64 {
		goto q
	}
	if e == 128 {
		goto l
	}
	if e != 256 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	o = 8
	aS = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(8), 8)))))
	aT = aS + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(8), 8))), v(aT))
	aU = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(8), 8)))))
	if aU != 0 {
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if q < 1 {
		goto p
	}
	r = 0
	base.AtomicStore32_8(m, d, i(5), r)
	f = 268435456
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(f)))
	if s+f <= f {
		goto i
	}
	t = base.AtomicLoad32_8u(m, d, i(4))
	if t != 1 {
		goto a
	}
	w = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 0
		A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[20])) = A + 1
		goto a
	}
c:
	return
u:
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(i(268435456))))
	goto b
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if aj == -536870912 {
		goto v
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if ak != -805306368 {
		goto w
	}
v:
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(i(536870912))))
	goto b
w:
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4))), base.Ui32(i(1))))
	goto b
o:
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aK == -536870912 {
		goto x
	}
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aL != -805306368 {
		goto y
	}
x:
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto a
y:
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn58129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, c, F, af, o, y, q, G, e, ag, ah, ai, K, aj, ak i
	var al, L, am, an, N, f, ao, ap, O, k, aq, ar, as, at, au, av i
	var aw, P, ax, z, ay, A, C, Q, R, D, S, r, az, t, aA, T i
	var aB, aC, aD, aE, l, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, U, aT, aU, aV, aW, aX, aY, aZ, W, s, a0, w, a1 i
	var X, a2, a3, a4, a5, n, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, Y, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var Z, g, bv, x, E, aa, h, bw, ab, bx, d, by, ac, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, ad, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 j
	var b5, b6, b7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aG, aL, aN, aQ, aW, a2, a7, bc, be, bh, bn, bp, br, bP, bQ
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bS, bT, bV, bW, bX, bY, bZ, b1, b2, b3, b4, b5
	ae = m.G0
	b = ae - 192
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	y = o & 255
	q = F + y<<6 + 56
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16384, 4)))
	switch ag + -1 {
	case 0, 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
	bP = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
d:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	K = o << 2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	L = al + K
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 1))))
	if am != 0 {
		goto q
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	f = an
r:
	*I(p.Add(a, v(u(b))+184)) = 4453
	*I(p.Add(a, v(u(b))+180)) = 511683
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bU = *J(p.Add(a, v(u(b))+180))
	*J(p.Add(a, v(u(b))+16)) = bU
	O = 0
	k = Fn59087(m, e, ap, O, -1, b+16, b+188)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+176)) = 0
	ar = *I(p.Add(a, v(u(c))+12))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))))
	au = Fn57923(m, f, e, as, k, at, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	z = ax & 1023
	if z == 0 {
		D = O
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	A = ay + 8
	C = z + -1
s:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	R = base.B2i32(Q == -1)
	if Q == -1 {
		D = R
		goto i
	}
	if C != 0 {
		A = A + 20
		C = C + -1
		goto s
	}
	D = R
i:
	if au < 1 {
		goto t
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = S + y<<6 + 56
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16384, 4)))
	switch az + -1 {
	case 0, 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
	}
	bV = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
f:
	t = Fn52838(m, b+24, 1, 13646)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	T = t + 4
	aB = Fn9639(m, T, 1517709, 34)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	l = Fn54261(m, T, aE+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = Fn9639(m, l, 1524434, 10)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(c))+12))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	aL = Fn54262(m, l, aK+20)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = Fn9639(m, l, 1550077, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn54515(m, l, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = Fn9639(m, l, 1553880, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if -1 < aS {
		goto y
	}
	U = -5
z:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 1))))
	Fn57950(m, l, e, aT&240, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	br = Fn59015(m, t)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
e:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bu+o<<2)), 0, 4)))
	if Z != G {
		goto A
	}
	if Z != 0 {
		ad = k
		goto B
	}
A:
	g = *I(p.Add(a, v(u(b))+188))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	x = g + bv
	E = 0
	aa = *I(p.Add(a, v(u(g))+20))
	if aa == E {
		d = E
		goto j
	}
	h = aa
C:
	if u(x) < u(h) {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if u(h+bw) < u(x) {
		goto k
	}
	d = h
j:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if x == d+by {
		goto h
	}
	ac = x - d
	*I(p.Add(a, v(u(d))+40)) = ac
	if g == d {
		goto h
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if ac != bz {
		goto h
	}
	Fn59057(m, g, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	Fn59059(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 4498
	*I(p.Add(a, v(u(b))+24)) = 511683
	bC = *I(p.Add(a, v(u(c))+12))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	b7 = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = b7
	bE = Fn59087(m, e, bD, 0, -1, b+8, b+188)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(c))+24))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+o<<2)), 0, 4))) = G
	ad = bE
B:
	bI = *I(p.Add(a, v(u(c))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = *I(p.Add(a, v(u(b))+188))
	bL = Fn58298(m, e, bJ, ad, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(c))+8))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bO+o<<2)), 0, 4))) = bL
	m.G0 = b + 192
	return 10
p:
	bT = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto d
o:
	bS = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto d
n:
	bR = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto d
m:
	bQ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto d
q:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	f = N
	goto r
a:
	return 0
t:
	aY = i(*B(p.Add(a, v(u(P))+32)))
	if D|base.B2i32(aY&128 == 0) != 0 {
		goto e
	}
	aZ = *I(p.Add(a, v(u(b))+176))
	if u(aZ) < u(z) {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	s = W + y<<6 + 56
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16384, 4)))
	switch a0 + -1 {
	case 0, 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
	b1 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
g:
	w = Fn52838(m, b+24, 1, 13647)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	X = w + 4
	a2 = Fn9639(m, X, 1517533, 17)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	a4 = *I(p.Add(a, v(u(c))+12))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	n = Fn54261(m, X, a5+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = Fn9639(m, n, 1524434, 10)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = *I(p.Add(a, v(u(c))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	bc = Fn54262(m, n, bb+20)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	be = Fn9639(m, n, 1550077, 2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	Fn54515(m, n, f)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	bh = Fn9639(m, n, 1553880, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if -1 < bj {
		goto H
	}
	Y = -5
I:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 1))))
	Fn57950(m, n, e, bk&240, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	bp = Fn59015(m, w)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto e
x:
	bZ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto f
w:
	bY = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto f
v:
	bX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto f
u:
	bW = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto f
b:
	aV = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn59015(m, t)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
y:
	U = -6
	goto z
G:
	b5 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto g
F:
	b4 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto g
E:
	b3 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto g
D:
	b2 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto g
c:
	bm = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = Fn59015(m, w)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
H:
	Y = -6
	goto I
l:
	d = E
	goto j
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, g, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ab != 0 {
		h = ab
		goto C
	}
	goto l
	goto l
}
func Fn58339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var aV, c, e, aW, aX, q, C, V, g, aY, W, aZ, f, a0, X, a1 i
	var a2, a3, l, a4, a5, Y, a6, a7, Z, aa, a8, ab, a9, ac, ba, r i
	var n, bb, bc, bd, be, ad, bf, ae, s, t, af, ag, ah, D, bg, ai i
	var aj, ak, al, h, bh, am, an, bi, bj, ao, E, ap, F, aq, bk, bl i
	var ar, G, K, bm, bn, as, w, at, au, av, L, bo, aw, ax, ay, az i
	var k, bp, aA, bq, br, aB, N, aC, O, aD, bs, bt, aE, P, Q, bu i
	var x, aF, o, R, bv, bw, d, bx, by, bz, bA, bB, bC, bD, aG, bE i
	var bF, bG, bH, S, bI, aH, bJ, aI, bK, bL, bM, aJ, aK, bN, bO, bP i
	var bQ, aL, bR, aM, bS, bT, aN, aO, bU, bV, aP, aQ, y, aR, bW, aS i
	var T, U, bX, bY, aT, bZ, b0, aU, b1, b2, b3, b4, b5, z, b6, A i
	var b7 i
	var b8, b9 j
	aV = m.G0
	c = aV - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12))) = 0
	*J(p.Add(a, u(c))) = 0
	e = *I(p.Add(a, base.MemoryEA32(m, u(l10), 0, 4)))
	if e == 0 {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA32(m, u(l1), 184, 188)))
	if e != aW {
		goto f
	}
	aX = *I(p.Add(a, base.MemoryEA32(m, u(e), 44, 48)))
	q = e + aX
	C = 0
	V = *I(p.Add(a, v(u(e))+20))
	if V == C {
		f = C
		goto g
	}
	g = V
p:
	if u(q) < u(g) {
		goto h
	}
	aY = *I(p.Add(a, base.MemoryEA32(m, u(g), 40, 44)))
	if u(g+aY) < u(q) {
		goto h
	}
	f = g
g:
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(f), 40, 44)))
	if q == f+a0 {
		goto d
	}
	X = q - f
	*I(p.Add(a, v(u(f))+40)) = X
	if e == f {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(f), 44, 48)))
	if X != a1 {
		goto d
	}
	Fn59057(m, e, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
d:
	Fn59059(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
f:
	if l8 == 0 {
		goto i
	}
	l = 0
q:
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(l6), 40, 44)))
	a5 = i(*B(p.Add(a, base.MemoryEA32(m, u(l6), 47, 48))))
	if a5&4 != 0 {
		goto r
	}
	Y = 10
s:
	if u(i(u(a4)>>(uint(Y)%32))&1023) <= u(l) {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(l5), 40, 44)))
	a7 = i(*B(p.Add(a, base.MemoryEA32(m, u(l5), 47, 48))))
	if a7&4 != 0 {
		goto t
	}
	Z = 10
u:
	aa = i(u(a6)>>(uint(Z)%32)) & 1023
	if l != 0 {
		ab = 0
		goto v
	}
	a8 = i(*B(p.Add(a, v(u(l6))+33)))
	ab = i(u(a8&16) >> 4)
v:
	if aa == 0 {
		goto w
	}
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(l6), 60, 64)))
	ac = a9 + l*12
	ba = *I(p.Add(a, base.MemoryEA32(m, u(l5), 60, 64)))
	r = ba
	n = 0
x:
	if n != 0 {
		goto y
	}
	bb = i(*B(p.Add(a, v(u(l5))+33)))
	if (ab^-1)&i(u(bb&16)>>4) != 0 {
		goto j
	}
y:
	bc = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	if bc != bd {
		goto j
	}
	be = i(*H(p.Add(a, base.MemoryEA32(m, u(r+8), 0, 2))))
	ad = be & 4095
	if ad == 0 {
		s = n
		goto k
	}
	bf = i(*H(p.Add(a, base.MemoryEA32(m, u(ac), 8, 10))))
	if u(bf&4095+-1) < u(ad) {
		s = n
		goto k
	}
j:
	ae = n + 1
	if aa != ae {
		r = r + 12
		n = ae
		goto x
	}
w:
	s = -1
k:
	if s != -1 {
		goto z
	}
	t = *I(p.Add(a, v(u(c))+4))
	af = *I(p.Add(a, v(u(c))+8))
	if u(af) <= u(t) {
		goto A
	}
	*I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4))) = 0
	x = t + 4
e:
	*I(p.Add(a, v(u(c))+4)) = x
	l = l + 1
	goto q
l:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *I(p.Add(a, u(c)))
	if A == 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+4)) = A
	b7 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, b7-A)
	a = m.M
B:
	m.G0 = c + 32
	return bv
C:
	*J(p.Add(a, base.MemoryEA32(m, u(l1), 104, 112))) = b8
	goto c
b:
	b5 = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if z == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = z
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12)))
	Fn9018(m, z, b6-z)
	a = m.M
D:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	return 0
E:
	f = C
	goto g
h:
	W = *I(p.Add(a, base.MemoryEA32(m, u(g), 8, 12)))
	Fn59057(m, e, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if W != 0 {
		g = W
		goto p
	}
	goto E
i:
	if l4 != 0 {
		goto F
	}
	aF = 4
G:
	o = 0
H:
	R = *I(p.Add(a, base.MemoryEA32(m, u(l1), 16, 20)))
	bv = base.B2i32(u(i(u(R)>>7)&1023) <= u(o))
	if u(i(u(R)>>7)&1023) <= u(o) {
		goto I
	}
	bw = *I(p.Add(a, base.MemoryEA32(m, u(l1), 20, 24)))
	d = bw + o*72
	bx = *I(p.Add(a, base.MemoryEA32(m, u(d), 68, 72)))
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(d))+64))
	if by == 0 {
		goto m
	}
	bz = i(*B(p.Add(a, base.MemoryEA32(m, u(l5), 32, 33))))
	if bz&64 == 0 {
		goto m
	}
	if l6 == 0 {
		goto J
	}
	bA = i(*B(p.Add(a, base.MemoryEA32(m, u(l6), 33, 34))))
	if bA&32 == 0 {
		goto a
	}
J:
	if R&8 != 0 {
		goto K
	}
	if l4 == 0 {
		goto a
	}
	bB = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 283, 284))))
	if bB&1 != 0 {
		goto n
	}
a:
	o = o + 1
	goto H
r:
	Y = 20
	goto s
z:
	bn = *I(p.Add(a, base.MemoryEA32(m, u(l5), 60, 64)))
	as = *I(p.Add(a, base.MemoryEA32(m, u(bn+s*12), 0, 4)))
	w = *I(p.Add(a, v(u(c))+4))
	at = *I(p.Add(a, v(u(c))+8))
	if u(at) <= u(w) {
		goto L
	}
	*I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4))) = as
	x = w + 4
	goto e
t:
	Z = 20
	goto u
A:
	ag = *I(p.Add(a, u(c)))
	ah = (t - ag) >> 2
	D = ah + 1
	if u(D) < 1073741824 {
		goto M
	}
	Fn58340(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto l
M:
	ai = af - ag
	aj = ai >> 1
	if u(D) < u(aj) {
		goto N
	}
	ak = D
O:
	if u(ai) < 2147483644 {
		goto P
	}
	al = 1073741823
Q:
	h = Fn58341(m, c+12, al, ah, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA32(m, u(c), 20, 24)))
	an = 0
	*I(p.Add(a, base.MemoryEA32(m, u(am), 0, 4))) = an
	bi = *I(p.Add(a, v(u(c))+16))
	bj = *I(p.Add(a, v(u(c))+4))
	ao = *I(p.Add(a, u(c)))
	E = bj - ao
	ap = bi - E
	if E == an {
		goto R
	}
	base.MemoryCopy(m, ap, ao, E)
R:
	F = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA32(m, u(h), 0, 4))) = F
	aq = am + 4
	*I(p.Add(a, v(u(c))+4)) = aq
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, u(c))) = ap
	*I(p.Add(a, v(u(c))+20)) = F
	bk = *I(p.Add(a, v(u(c))+8))
	bl = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	*I(p.Add(a, v(u(c))+8)) = bl
	*I(p.Add(a, v(u(c))+24)) = bk
	ar = *I(p.Add(a, base.MemoryEA32(m, u(h), 4, 8)))
	G = *I(p.Add(a, base.MemoryEA32(m, u(h), 8, 12)))
	if ar == G {
		goto S
	}
	*I(p.Add(a, v(u(h))+8)) = G + (ar-G+3)&-4
S:
	K = *I(p.Add(a, u(h)))
	if K == 0 {
		goto T
	}
	bm = *I(p.Add(a, base.MemoryEA32(m, u(h), 12, 16)))
	Fn9018(m, K, bm-K)
	a = m.M
T:
	x = aq
	goto e
N:
	ak = aj
	goto O
P:
	al = ak
	goto Q
L:
	au = *I(p.Add(a, u(c)))
	av = (w - au) >> 2
	L = av + 1
	if u(L) < 1073741824 {
		goto U
	}
	Fn58340(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto l
U:
	aw = at - au
	ax = aw >> 1
	if u(L) < u(ax) {
		goto V
	}
	ay = L
W:
	if u(aw) < 2147483644 {
		goto X
	}
	az = 1073741823
Y:
	k = Fn58341(m, c+12, az, av, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA32(m, u(c), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(aA), 0, 4))) = as
	bq = *I(p.Add(a, v(u(c))+16))
	br = *I(p.Add(a, v(u(c))+4))
	aB = *I(p.Add(a, u(c)))
	N = br - aB
	aC = bq - N
	if N == 0 {
		goto Z
	}
	base.MemoryCopy(m, aC, aB, N)
Z:
	O = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4))) = O
	aD = aA + 4
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, v(u(c))+16)) = O
	*I(p.Add(a, u(c))) = aC
	*I(p.Add(a, v(u(c))+20)) = O
	bs = *I(p.Add(a, v(u(c))+8))
	bt = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	*I(p.Add(a, v(u(c))+8)) = bt
	*I(p.Add(a, v(u(c))+24)) = bs
	aE = *I(p.Add(a, base.MemoryEA32(m, u(k), 4, 8)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(k), 8, 12)))
	if aE == P {
		goto aa
	}
	*I(p.Add(a, v(u(k))+8)) = P + (aE-P+3)&-4
aa:
	Q = *I(p.Add(a, u(k)))
	if Q == 0 {
		goto ab
	}
	bu = *I(p.Add(a, base.MemoryEA32(m, u(k), 12, 16)))
	Fn9018(m, Q, bu-Q)
	a = m.M
ab:
	x = aD
	goto e
V:
	ay = ax
	goto W
X:
	az = ay
	goto Y
F:
	aF = 8
	goto G
I:
	aU = *I(p.Add(a, base.MemoryEA32(m, u(l5), 20, 24)))
	b1 = i(*B(p.Add(a, base.MemoryEA32(m, u(aU), 49, 50))))
	if b1&4 == 0 {
		goto c
	}
	if l8 != 0 {
		goto ac
	}
	b2 = *I(p.Add(a, base.MemoryEA32(m, u(l5), 32, 36)))
	if b2&64 != 0 {
		goto ad
	}
ac:
	b3 = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 198, 199))))
	if b3 != 1 {
		goto c
	}
ad:
	b8 = Fn54801(m, aU, l2, l5, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	goto C
m:
	aN = *I(p.Add(a, base.MemoryEA32(m, u(d+aF), 0, 4)))
	if l8 == 0 {
		aT = -1
		goto ae
	}
	aO = *I(p.Add(a, u(c)))
	bU = *I(p.Add(a, base.MemoryEA32(m, u(l5), 60, 64)))
	bV = *I(p.Add(a, base.MemoryEA32(m, u(bU+aN*12), 0, 4)))
	aP = *I(p.Add(a, v(u(c))+4))
	aQ = (aP - aO) >> 2
	if aQ == 0 {
		goto o
	}
	y = aO
	aR = aQ
af:
	bW = *I(p.Add(a, base.MemoryEA32(m, u(y), 0, 4)))
	if bW != bV {
		goto ag
	}
	T = y
ah:
	if T != 0 {
		goto ai
	}
	U = aP
aj:
	bX = *I(p.Add(a, v(u(c))+4))
	if U == bX {
		goto a
	}
	bY = *I(p.Add(a, u(c)))
	aT = (U - bY) >> 2
ae:
	bZ = Fn58343(m, l0, l1, l2, l5, l6, l7, aN, d, aT, l9, l10)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ == 0 {
		goto c
	}
	goto a
n:
	bC = *I(p.Add(a, base.MemoryEA32(m, u(l3), 8, 12)))
	bD = i(*H(p.Add(a, v(u(l3))+2)))
	aG = 20
	bE = *I(p.Add(a, v(u(l5))+20))
	bF = *I(p.Add(a, base.MemoryEA32(m, u(bE), 68, 72)))
	bG = *I(p.Add(a, v(u(d))+8))
	bH = *I(p.Add(a, base.MemoryEA32(m, u(bF+bG*40), 32, 36)))
	S = bC + bD*aG + bH*aG
	bI = i(*B(p.Add(a, base.MemoryEA32(m, u(S), 16, 17))))
	if bI == 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(S))+8))
	if aH != -1 {
		goto ak
	}
	bJ = *I(p.Add(a, v(u(d))+28))
	aI = l0 + bJ
	bK = i(*B(p.Add(a, base.MemoryEA32(m, u(aI), 0, 1))))
	bL = i(*B(p.Add(a, v(u(d))+32)))
	bM = bK | bL
	*B(p.Add(a, u(aI))) = b(bM)
	aJ = *I(p.Add(a, v(u(d))+20))
	if aJ == 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(d))+16))
	bN = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	base.MemoryCopy(m, l0+aK, bN+aK, aJ)
	goto a
K:
	if l4 == 0 {
		goto a
	}
	goto n
ak:
	bO = *I(p.Add(a, v(u(d))+16))
	bP = *I(p.Add(a, u(S)))
	Fn58338(m, l0+bO, d, l5, bP, aH)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(d))+32))
	if aL == 0 {
		goto a
	}
	bR = *I(p.Add(a, v(u(d))+28))
	aM = l0 + bR
	bS = i(*B(p.Add(a, base.MemoryEA32(m, u(aM), 0, 1))))
	bT = bS & (aL ^ -1)
	*B(p.Add(a, u(aM))) = b(bT)
	goto a
o:
	T = 0
	goto ah
ag:
	aS = aR + -1
	if aS != 0 {
		y = y + 4
		aR = aS
		goto af
	}
	goto o
ai:
	U = T
	goto aj
}
func Fn58429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, ak, al, q, am, y, G, H, an, J, e, K, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, g, L, N, O i
	var r, z, A, aE, s, aF, t, aG, P, aH, Q, R, aI, aJ, S, T i
	var U, f, j, aK, n, aL, c, k, V, aM, aN, aO, C, d, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, h, a4, W i
	var a5, w, D, a6, E, a7, X, a8, Y, a9, ba, bb, bc, Z, aa, ab i
	var ac, bd, be, ad, ae, af, l, o, ag, ah, F, bf, ai, bg, aj, bh i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ak = *I(p.Add(a, v(u(l1))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ak)
	if x != 0 {
		goto f
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(al)
	ah = l2 + 2
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 552, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 520, 4)))
	ai = ah - F
	*I(p.Add(a, v(u(F))+520)) = ai
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	aj = -16777217
	*I(p.Add(a, v(u(l3))+560)) = bg - bf&aj + ai&aj
	return
h:
	Fn58989(m, 116002, 516888, 677)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = l2 + 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	y = am + 40
	G = 0
	H = x
i:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	J = -1
	e = i(u(an^J)>>13)&1 + G
	K = H + J
	if K != 0 {
		y = y + 96
		G = e
		H = K
		goto i
	}
	if u(e) < 128 {
		goto j
	}
	if 16383 < u(e) {
		goto k
	}
	ao = i(u(e)>>8) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ao)
	g = 2
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))) = b(e)
	L = g
l:
	N = l3 + 544
	O = x
	r = q + L
	z = l2 + 256
	A = 0
m:
	if u(r+30) <= u(z) {
		f = r
		j = z
		goto n
	}
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1089, 1))) = b(aE)
	s = *I(p.Add(a, v(u(l3))+552))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 520, 4)))
	t = r - s
	*I(p.Add(a, v(u(s))+520)) = t
	aG = *I(p.Add(a, v(u(l3))+560))
	P = -16777217
	*I(p.Add(a, v(u(l3))+560)) = aG - aF&P + t&P
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	Q = -3
	if u(Q) < u(aH+Q) {
		goto o
	}
	if u(t+256) < 513 {
		S = t
		T = s
		goto p
	}
	R = Fn53450(m, N)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 520, 4)))
	S = aJ
	T = R
p:
	U = T + S
	f = U
	j = U + 256
n:
	aK = *I(p.Add(a, v(u(l1))+28))
	n = aK + A
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+41)), 0, 1))))
	if aL&32 != 0 {
		l = f
		o = j
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n+36)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	V = k & 65535
	if 127 < u(V) {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(k)
	C = 1
e:
	d = f + C
	if 127 < u(c) {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	h = 1
b:
	w = d + h
s:
	D = w + c
	if u(j) <= u(D) {
		goto t
	}
	if c == 0 {
		l = D
		o = j
		goto d
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4)))
	base.MemoryCopy(m, w, a6, c)
	l = D
	o = j
d:
	ag = O + -1
	if ag != 0 {
		O = ag
		r = l
		z = o
		A = A + 96
		goto m
	}
	ah = l
	goto g
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	L = 1
	goto l
k:
	if !(2097151 < u(e)) {
		ap = i(u(e) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(ap)
		aq = i(u(e)>>16) | 192
		*B(p.Add(a, v(u(l2))+1)) = b(aq)
		g = 3
		goto a
	}
	if !(268435455 < u(e)) {
		ar = i(u(e) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(ar)
		as = i(u(e) >> 16)
		*B(p.Add(a, v(u(l2))+2)) = b(as)
		at = i(u(e)>>24) | 224
		*B(p.Add(a, v(u(l2))+1)) = b(at)
		g = 4
		goto a
	}
	if !(u(e) < 4294966272) {
		au = i(u(e)>>8) & 251
		*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(au)
		g = 2
		goto a
	}
	if !(u(e) < 4294836224) {
		av = i(u(e) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(av)
		aw = i(u(e)>>16) & 253
		*B(p.Add(a, v(u(l2))+1)) = b(aw)
		g = 3
		goto a
	}
	if !(u(e) < 4278190080) {
		ax = 254
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(ax)
		ay = i(u(e) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(ay)
		az = i(u(e) >> 16)
		*B(p.Add(a, v(u(l2))+2)) = b(az)
		g = 4
		goto a
	}
	aA = 240
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(aA)
	aB = i(u(e) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(aB)
	aC = i(u(e) >> 16)
	*B(p.Add(a, v(u(l2))+3)) = b(aC)
	aD = i(u(e) >> 24)
	*B(p.Add(a, v(u(l2))+2)) = b(aD)
	g = 5
	goto a
o:
	Fn58989(m, 116002, 516888, 647)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
q:
	if !(16383 < u(V)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(k)
		aM = i(u(k)>>8) | 128
		*B(p.Add(a, u(f))) = b(aM)
		C = 2
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(k)
	aN = 192
	*B(p.Add(a, u(f))) = b(aN)
	aO = i(u(k) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(aO)
	C = 3
	goto e
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
	a4 = i(u(c)>>8) & 251
	*B(p.Add(a, u(d))) = b(a4)
	W = d + 2
	if c != -1 {
		w = W
		goto s
	}
	l = W
	o = j
	goto d
r:
	if !(16383 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
		aP = i(u(c)>>8) | 128
		*B(p.Add(a, u(d))) = b(aP)
		h = 2
		goto b
	}
	if !(2097151 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
		aQ = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+1)) = b(aQ)
		aR = i(u(c)>>16) | 192
		*B(p.Add(a, u(d))) = b(aR)
		h = 3
		goto b
	}
	if !(268435455 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
		aS = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aS)
		aT = i(u(c) >> 16)
		*B(p.Add(a, v(u(d))+1)) = b(aT)
		aU = i(u(c)>>24) | 224
		*B(p.Add(a, u(d))) = b(aU)
		h = 4
		goto b
	}
	if 4294966271 < u(c) {
		goto u
	}
	if !(u(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
		aV = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+1)) = b(aV)
		aW = i(u(c)>>16) & 253
		*B(p.Add(a, u(d))) = b(aW)
		h = 3
		goto b
	}
	if !(u(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
		aX = 254
		*B(p.Add(a, u(d))) = b(aX)
		aY = i(u(c) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aY)
		aZ = i(u(c) >> 16)
		*B(p.Add(a, v(u(d))+1)) = b(aZ)
		h = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
	a0 = 240
	*B(p.Add(a, u(d))) = b(a0)
	a1 = i(u(c) >> 8)
	*B(p.Add(a, v(u(d))+3)) = b(a1)
	a2 = i(u(c) >> 16)
	*B(p.Add(a, v(u(d))+2)) = b(a2)
	a3 = i(u(c) >> 24)
	*B(p.Add(a, v(u(d))+1)) = b(a3)
	h = 5
	goto b
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 552, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 520, 4)))
	X = w - E
	*I(p.Add(a, v(u(E))+520)) = X
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 560, 4)))
	Y = -16777217
	*I(p.Add(a, v(u(l3))+560)) = a8 - a7&Y + X&Y
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4)))
	Fn57535(m, l3, a9, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1089, 1))) = b(bb)
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	Z = -3
	if u(Z) < u(bc+Z) {
		goto h
	}
	aa = *I(p.Add(a, v(u(l3))+552))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 520, 4)))
	if u(ab+256) < 513 {
		ad = aa
		ae = ab
		goto v
	}
	ac = Fn53450(m, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 520, 4)))
	ad = ac
	ae = be
v:
	af = ad + ae
	l = af
	o = af + 256
	goto d
}
func Fn58477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var be, c, s, an, t, bf, ao, ap, aq, ar, k, as, at, d, bg, au i
	var z, bh, bi, bj, bk, av, bl, bm, aw, bn, A, ax, bo, ay, bp, az i
	var bq, br, bs, aA, C, bt, D, bu, aB, bv, aC, bw, aD, bx, E, by i
	var w, F, bz, bA, aE, aF, bB, G, K, bC, bD, aG, bE, aH, bF, aI i
	var L, bG, N, e, bH, bI, bJ, O, bK, bL, bM, aJ, aK, P, aL, Q i
	var bN, bO, R, S, T, V, bP, bQ, bR, W, aM, bS, f, l, n, aN i
	var X, aO, Y, aP, aQ, bT, bU, Z, aa, b, aR, aS, aT, aU, x, bV i
	var ab, bW, ac, aV, bX, aW, aX, y, bY, bZ, ad, ae, b0, b1, af, aY i
	var b2, aZ, a0, a1, a2, a3, o, ag, b3, b4, q, ah, b5, a4, ai, a5 i
	var a6, b6, b7, aj, ak, r, b8, a7, b9, ca, a8, cb, g, a9, ba, cc i
	var al, bb, cd, bc, ce i
	var bd, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, am j
	be = m.G0
	c = be - 32
	m.G0 = c
	if l9 == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if s == 0 {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if an == s {
		ar = s
		goto j
	}
	t = an
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn58135(m, bf)
	a = m.M
	ao = *I(p.Add(a, v(u(t))+8))
	if ao == 0 {
		goto l
	}
	Fn9058(m, ao)
	a = m.M
l:
	ap = *I(p.Add(a, v(u(t))+4))
	aq = *I(p.Add(a, u(l9)))
	if ap != aq {
		t = ap
		goto k
	}
	ar = aq
j:
	Fn58089(m, ar)
	a = m.M
e:
	k = 0
	as = l0
m:
	at = 0
	d = Fn59055(m, at, 1024, at)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	au = d + 16
	bd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = bd
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bd
	z = d + 24
	bh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = bh
	*I(p.Add(a, u(au))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	bj = bi + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(bj))
n:
	if l8 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = 0
o:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	av = 0
	bl = Fn58762(m, l0, l1, as, l2, bk, d, c+28, av, l8, av, l9)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn59059(m, k)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	A = aw
p:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn59057(m, k, A)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ax != 0 {
		A = ax
		goto p
	}
f:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if ay != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 0
b:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if ba == 0 {
		goto r
	}
	al = ba
s:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	Fn59057(m, d, al)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if bb != 0 {
		al = bb
		goto s
	}
r:
	m.G0 = c + 32
	if bl != 0 {
		goto t
	}
	bc = 20
u:
	return bc
a:
	return 0
v:
	ce = *I(p.Add(a, v(u(c))+28))
	k = d
	as = ce
	goto m
q:
	*I(p.Add(a, v(u(c))+24)) = 1311
	*I(p.Add(a, v(u(c))+20)) = 506296
	bp = *I(p.Add(a, u(l3)))
	cf = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = cf
	az = Fn59087(m, ay, l2, bp, -1, c+8, l5)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = az
	br = *I(p.Add(a, v(u(c))+28))
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 34, 2))))
	aA = bs & 4095
	if aA != 0 {
		N = aA
		goto g
	}
	C = *I(p.Add(a, v(u(l2))+20))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 49, 1))))
	if bt&128 != 0 {
		goto w
	}
	D = -3
x:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	aB = i(u(bu)>>10) & 1023
	bv = i(*B(p.Add(a, v(u(l2))+32)))
	if bv&64 == 0 {
		goto y
	}
	aC = -1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aD = bw & 1023
	if aD == 0 {
		G = aC
		goto d
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 64, 4)))
	E = 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	w = by
	F = 0
z:
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if bz&4095 != 0 {
		goto h
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bA != bx+D*E+aB*E+E {
		goto h
	}
	K = F
A:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if bC&4 == 0 {
		L = K
		goto B
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aG = bD + K*12
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 16, 4)))
	bF = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 2))))
	if bF&4095 != 0 {
		goto C
	}
	aI = aH & 32767
D:
	L = aI
B:
	if L != 0 {
		goto E
	}
	N = 0
g:
	e = br + N
	cg = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	ch = j(*B(p.Add(a, u(e))))
	ci = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cj = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	ck = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	cl = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bH = *I(p.Add(a, v(u(l2))+20))
	bI = Fn54279(m, l4, cg<<32|ch<<40|ci<<24|cj<<16|ck<<8|cl, bH+20)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto v
	}
	O = *I(p.Add(a, u(l3)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	bL = *I(p.Add(a, v(u(O))+4))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(O+8+bL<<2)), 0, 4)))
	aJ = bK&1073741823 + bM&268435455
	aK = (aJ + 7) & 2147483640
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	cm = j(*U(p.Add(a, v(u(P))+28)))
	if v(base.I64_extend_i32_u(aK)+base.I64_extend_i32_u(aL)) <= v(cm) {
		R = P
		S = aL
		goto i
	}
	Q = Fn59052(m, l6, aJ)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if Q != 0 {
		goto F
	}
	T = 0
G:
	V = *I(p.Add(a, u(l3)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(V+8+bP<<2)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	W = bR & 1073741823
	aM = bQ&268435455 + W
	if aM == 0 {
		goto H
	}
	bS = *I(p.Add(a, v(u(c))+28))
	base.MemoryCopy(m, T, bS-W, aM)
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = T + W
	if l8 == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if f == 0 {
		goto b
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 2))))
	n = i(*H(p.Add(a, v(u(f))+2)))
	aN = (l + n) * 20
	X = aN + 28
	aO = (aN + 35) & 8388600
	Y = *I(p.Add(a, v(u(l6))+20))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	cn = j(*U(p.Add(a, v(u(Y))+28)))
	if v(base.I64_extend_i32_u(aO)+base.I64_extend_i32_u(aP)) <= v(cn) {
		Z = aP
		aa = Y
		goto I
	}
	aQ = Fn59052(m, l6, X)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 4)))
	Z = bU
	aa = aQ
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4))) = Z + aO
	b = aa + Z
	if X == 0 {
		goto J
	}
	base.MemoryFill(m, b, i(0), X)
J:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(l)
	*H(p.Add(a, v(u(b))+2)) = h(n)
	aR = 0
	*H(p.Add(a, u(b))) = h(aR)
	aS = b + 28
	*I(p.Add(a, v(u(b))+8)) = aS
	*H(p.Add(a, v(u(b))+4)) = h(n)
	aT = n * 20
	if l != 0 {
		goto K
	}
	aU = aR
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = aU
	if n == 0 {
		goto M
	}
	x = 0
N:
	bV = *I(p.Add(a, v(u(b))+8))
	ab = bV + x
	bW = *I(p.Add(a, v(u(f))+8))
	ac = bW + x
	co = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = co
	aV = 16
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+aV)), 0, 4))) = bX
	aW = 8
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(ac+aW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab+aW)), 0, 8))) = cp
	aX = x + 20
	if aT != aX {
		x = aX
		goto N
	}
M:
	if l == 0 {
		goto O
	}
	y = 0
P:
	bY = *I(p.Add(a, v(u(b))+8))
	bZ = i(*H(p.Add(a, v(u(b))+2)))
	ad = 20
	ae = bY + bZ*ad + y
	b0 = *I(p.Add(a, v(u(f))+8))
	b1 = i(*H(p.Add(a, v(u(f))+2)))
	af = b0 + b1*ad + y
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cq
	aY = 16
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af+aY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+aY)), 0, 4))) = b2
	aZ = 8
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(af+aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+aZ)), 0, 8))) = cr
	a0 = y + ad
	if l*20 != a0 {
		y = a0
		goto P
	}
O:
	*I(p.Add(a, u(l8))) = b
	a1 = i(*H(p.Add(a, v(u(b))+12)))
	if a1 == 0 {
		goto b
	}
	a2 = 0
	a3 = a2
	o = a1
	ag = a2
Q:
	b3 = *I(p.Add(a, v(u(b))+8))
	b4 = i(*H(p.Add(a, v(u(b))+2)))
	q = b3 + b4*20 + ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+13)), 0, 1))))
	if b5&64 == 0 {
		goto R
	}
	if ah == -1 {
		g = o
		goto c
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if a4 == 0 {
		g = o
		goto c
	}
	ai = *I(p.Add(a, v(u(l6))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	cs = j(*U(p.Add(a, v(u(ai))+28)))
	if v(base.I64_extend_i32_u(a5)+24) <= v(cs) {
		aj = ai
		ak = a5
		goto S
	}
	a6 = Fn59052(m, l6, 24)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 4)))
	aj = a6
	ak = b7
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4))) = ak + 24
	r = aj + ak
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = am
	Fn58096(m, r, a4, l6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a8 = r
T:
	*I(p.Add(a, u(q))) = a8
	cb = i(*H(p.Add(a, v(u(b))+12)))
	g = cb
c:
	a9 = a3 + 1
	if u(a9) < u(g&65535) {
		a3 = a9
		o = g
		ag = ag + 20
		goto Q
	}
	goto b
w:
	D = -2
	goto x
d:
	K = G
	goto A
y:
	aF = 0
	bB = Fn54283(m, l2, aB+1+D, aF, aF)
	a = m.M
	G = bB
	goto d
h:
	aE = F + 1
	if aD != aE {
		w = w + 12
		F = aE
		goto z
	}
	G = aC
	goto d
C:
	aI = i(u(aH) >> 16)
	goto D
E:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(az+L<<2)), 8, 4)))
	N = bG & 268435455
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4))) = S + aK
	T = R + S
	goto G
F:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	R = Q
	S = bO
	goto i
K:
	aU = aS + aT
	goto L
R:
	if ah == -1 {
		g = o
		goto c
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if a7 == 0 {
		g = o
		goto c
	}
	b9 = Fn59051(m, l6, a7, ah)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a8 = b9
	goto T
t:
	bc = 10
	goto u
}
func Fn59449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var L, aC, c, aD, N, aE, n, o, O, aF, aG, aH, aI, aJ, q, P i
	var Q, w, R, aK, S, aL, aM, T, U, aN, aO, aP, aQ, aR, x, y i
	var aS, V, aT, aU, aV, aW, aX, z, A, C, aY, W, aZ, a0, X, Y i
	var D, e, f, g, Z, aa, ab, a1, ac, a2, r, E, ad, a3, ae, a4 i
	var a5, a6, a7, af, a8, a9, ba, bb, bc, bd, be, bf, bg, ag, ah, bh i
	var ai, bi, s, aj, bj, ak, bk, t, al, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, am, bv, an, bw, ao, ap, d, F, bx, aq, G, ar, as i
	var by, at, bz, bA, au, J, bB, bC, K, bD, bE, bF, bG, bH, av, aw i
	var ax, bI, bJ, bK, bL, ay, bM, bN, bO, bP, bQ, bR, bS, bT, bU, az i
	var aA, aB, l i
	var bV, bW, bX, bY j
	_, _, _, _, _, _, _, _, _, _ = a8, bd, bf, bm, br, bt, bF, bK, bQ, bS
	L = 0
	aC = m.G0
	c = aC - 240
	m.G0 = c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if L < aD {
		l = L
		goto b
	}
	N = 1
	aE = m.G0
	n = aE - 16
	m.G0 = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if O == 0 {
		goto l
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aG = Fn60511(m, o, O, aF, l2, n+12)
	a = m.M
	q = aG
m:
	P = 0
	if q < P {
		U = P
		goto n
	}
	Q = *I(p.Add(a, v(u(l1))+8))
	if Q == 0 {
		goto o
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+q<<1)), 0, 2))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	if w < R {
		S = w
		goto p
	}
	aK = *I(p.Add(a, v(u(o))+28))
	S = w - R + aK
p:
	T = S | 1610612736
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4))) = T
	U = 1
n:
	m.G0 = n + 16
	if U == 0 {
		l = N
		goto b
	}
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, l3, l6, l7)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(l7)))
	if 0 < aR {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if x == 0 {
		l = N
		goto b
	}
	if x < 1 {
		goto f
	}
	y = x * 12
	if y == 0 {
		A = 11206224
		goto r
	}
	aS = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if V == aS {
		goto s
	}
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	aU = m.T0[V].(func(*base.Module, i, i) i)(m, aT, y)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	z = aU
t:
	if z == 0 {
		goto f
	}
	A = z
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if C == 11206224 {
		goto g
	}
	aY = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if W == aY {
		goto u
	}
	aZ = *I(p.Add(a, k[30]))
	m.T0[W].(func(*base.Module, i, i))(m, aZ, C)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	*I(p.Add(a, u(l5))) = A
	X = 1
	Y = *I(p.Add(a, u(l6)))
	if Y < X {
		aB = Y
		goto h
	}
	D = l0 + 4
	e = 11515044
	f = A
	g = aP
	Z = 0
v:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch aa {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	r = base.I32_rem_u_s(aa&16777215, i(19683))
	E = 27
	ad = base.I32_div_u_s(r, E)
	a3 = base.I32_rem_u_s(ad, E)
	ae = 96
	a4 = a3 | ae
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 237, 1))) = b(a4)
	a5 = r - ad*E | ae
	*B(p.Add(a, v(u(c))+236)) = b(a5)
	if u(r) < 729 {
		af = 2
		goto y
	}
	a6 = base.I32_div_u_s(r, i(729))
	a7 = a6 + 96
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 238, 1))) = b(a7)
	af = 3
y:
	a8 = Fn60345(m, c+168, c+236, af, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
i:
	ba = Fn59457(m, D, c+168, l7)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ba
	bf = Fn60353(m, c+168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(g)))
	switch ag {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	s = 0
	aj = Fn59470(m, 4106)
	a = m.M
	if aj == s {
		t = s
		goto j
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aj<<2+i(k[31]))), 0, 4)))
	ak = Fn59471(m, bj, i(u(ag)>>24))
	a = m.M
	if ak == 0 {
		t = s
		goto j
	}
	bk = Fn59472(m, ak+11230288, s)
	a = m.M
	t = bk
j:
	if t != 0 {
		goto C
	}
	al = 11207606
	*I(p.Add(a, v(u(c))+120)) = al
	*I(p.Add(a, v(u(c))+116)) = 1
	*I(p.Add(a, v(u(c))+20)) = al
	bl = 8
	*H(p.Add(a, v(u(c))+108)) = h(bl)
	*I(p.Add(a, v(u(c))+104)) = e
d:
	bo = Fn59457(m, D, c+104, l7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4))) = bo
	bt = Fn60353(m, c+104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	am = *I(p.Add(a, u(g)))
	if u(am) < 2 {
		goto E
	}
	bv = *I(p.Add(a, u(l7)))
	if bv < 1 {
		goto F
	}
E:
	an = 11207606
	*I(p.Add(a, v(u(c))+56)) = an
	*I(p.Add(a, v(u(c))+52)) = 1
	*I(p.Add(a, v(u(c))+4)) = an
	bw = 8
	*H(p.Add(a, v(u(c))+44)) = h(bw)
	*I(p.Add(a, v(u(c))+40)) = e
e:
	bN = Fn59457(m, D, c+40, l7)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = bN
	bS = Fn60353(m, c+40)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, u(l7)))
	if 1 <= bU {
		goto c
	}
	az = Z + 1
	aA = *I(p.Add(a, u(l6)))
	if aA <= az {
		aB = aA
		goto h
	}
	f = f + 12
	g = g + 4
	Z = az
	goto v
b:
	m.G0 = c + 240
	return l
l:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aJ = Fn60512(m, o, aH, aI, l2, n+12)
	a = m.M
	q = aJ
	goto m
o:
	aL = *I(p.Add(a, v(u(l1))+12))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+q<<2)), 0, 4)))
	T = aM
	goto q
a:
	return 0
h:
	*I(p.Add(a, u(l6))) = aB * 3
	l = X
	goto b
c:
	l = 0
	goto b
f:
	*I(p.Add(a, u(l7))) = 7
	goto c
s:
	aW = Fn9055(m, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = aW
	goto t
u:
	Fn9058(m, C)
	a = m.M
	goto g
x:
	ac = 11207608
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = ac
	a2 = 136
	*H(p.Add(a, v(u(c))+172)) = h(a2)
	*I(p.Add(a, v(u(c))+180)) = 5
	*I(p.Add(a, v(u(c))+36)) = ac
	*I(p.Add(a, v(u(c))+168)) = e
	goto i
w:
	ab = 11207606
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = ab
	*I(p.Add(a, v(u(c))+180)) = 1
	*I(p.Add(a, v(u(c))+32)) = ab
	a1 = 8
	*H(p.Add(a, v(u(c))+172)) = h(a1)
	*I(p.Add(a, v(u(c))+168)) = e
	goto i
z:
	bc = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn60353(m, c+168)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
B:
	ai = 11207618
	*I(p.Add(a, v(u(c))+120)) = ai
	bi = 200
	*H(p.Add(a, v(u(c))+108)) = h(bi)
	*I(p.Add(a, v(u(c))+116)) = 7
	*I(p.Add(a, v(u(c))+28)) = ai
	*I(p.Add(a, v(u(c))+104)) = e
	goto d
A:
	ah = 11207606
	*I(p.Add(a, v(u(c))+120)) = ah
	*I(p.Add(a, v(u(c))+116)) = 1
	*I(p.Add(a, v(u(c))+24)) = ah
	bh = 8
	*H(p.Add(a, v(u(c))+108)) = h(bh)
	*I(p.Add(a, v(u(c))+104)) = e
	goto d
C:
	bm = Fn60345(m, c+104, t, 4, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
D:
	bq = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn60353(m, c+104)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
F:
	ao = am & 16777215
	ap = base.I32_div_u_s(ao, i(19683))
	if u(ao) < 14348907 {
		goto H
	}
	d = ap + -729
I:
	if 26 < u(d) {
		goto J
	}
	F = 0
	if d < F {
		J = F
		goto k
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if bx <= d {
		J = F
		goto k
	}
	aq = *I(p.Add(a, u(l4)))
	if aq == 0 {
		goto K
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+d<<1)), 0, 2))))
	ar = *I(p.Add(a, v(u(l3))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	if G < as {
		at = G
		goto L
	}
	by = *I(p.Add(a, v(u(ar))+28))
	at = G - as + by
L:
	au = at | 1610612736
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4))) = au
	J = 1
k:
	if J == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 0
	bB = *I(p.Add(a, u(l3)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 4)))
	K = m.T0[bC].(func(*base.Module, i, i, i) i)(m, l3, c+236, l7)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+232)) = K
	bE = *I(p.Add(a, v(u(c))+236))
	bF = Fn60344(m, c+40, 1, c+232, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto O
	}
	*I(p.Add(a, v(u(c))+12)) = K
	goto e
N:
	*I(p.Add(a, u(l7))) = 2
	ay = 11207606
	*I(p.Add(a, v(u(c))+56)) = ay
	*I(p.Add(a, v(u(c))+52)) = 1
	*I(p.Add(a, v(u(c))+8)) = ay
	bM = 8
	*H(p.Add(a, v(u(c))+44)) = h(bM)
	*I(p.Add(a, v(u(c))+40)) = e
	goto e
J:
	av = 27
	aw = base.I32_div_u_s(d&65535, av)
	ax = 64
	bI = aw | ax
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 237, 1))) = b(bI)
	bJ = d - aw*av | ax
	*B(p.Add(a, v(u(c))+236)) = b(bJ)
	bK = Fn60345(m, c+40, c+236, 2, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto e
H:
	d = ap
	goto I
K:
	bz = *I(p.Add(a, v(u(l4))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+d<<2)), 0, 4)))
	au = bA
	goto M
O:
	bH = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = K
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
G:
	bP = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn60353(m, c+40)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
}
func Fn60337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, b, e, Z, t, c, aa, ab, ac, ad, ae, af, w, x, ag, ah i
	var y, l, z, ai, A, n, o, aj, ak, B, C, al, am, an, ao, ap i
	var d, aq, ar, as, at, au, av, aw, ax, D, E, F, G, ay, az, aA i
	var K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, f, aW, L, N, aX, aY, aZ, O, q, P i
	var a0, a1, a2, a3, Q, R, a4, T, r, a5, g, a6, V, a7, a8, a9 i
	var W, ba, bb, bc, bd, be, bf, bg, bh i
	var bi, X, bj, s, bk, bl j
	_, _, _, _ = aw, aL, be, bg
	Y = m.G0
	b = Y - 896
	m.G0 = b
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if u(e) < 32 {
		goto f
	}
	if e&17 != 0 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = base.I32_extend16_s(e)
	if t < 0 {
		goto k
	}
	c = t >> 5
l:
	if e&8 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 764, 4))) = 0
	aa = 2
	*H(p.Add(a, v(u(b))+704)) = h(aa)
	*I(p.Add(a, v(u(b))+700)) = 11515044
n:
	if 28 < c {
		goto g
	}
	w = 1
o:
	x = l0 + 6
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ah = i(*H(p.Add(a, v(u(l0))+4)))
	y = ah & 2
	if y != 0 {
		goto p
	}
	l = ag
q:
	if c < 1 {
		goto h
	}
	z = c << 1
	if z == 0 {
		goto h
	}
	base.MemoryCopy(m, b+768, l, z)
h:
	if w != 0 {
		goto r
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	if y != 0 {
		goto s
	}
	A = ai
t:
	B = l
	C = A
u:
	if l3 == 0 {
		goto v
	}
	*I(p.Add(a, v(u(b))+696)) = b + 768
	al = Fn60346(m, b+700, 0, b+696, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	*I(p.Add(a, v(u(b))+4)) = b + 768
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 28, 4)))
	m.T0[aU].(func(*base.Module, i, i))(m, l3, al)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
v:
	f = m.T0[l4].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l1, l2, l3, B, C, b+768, c, 0, b+764)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+764))
	if 0 < L {
		goto x
	}
	N = i(*H(p.Add(a, v(u(l0))+4)))
	if 1023 < f {
		goto y
	}
	aX = N&31 | f<<5
	*H(p.Add(a, v(u(l0))+4)) = h(aX)
b:
	bg = Fn60353(m, b+700)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto i
	}
f:
	m.G0 = b + 896
	return l0
k:
	c = Z
	goto l
a:
	bd = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = Fn60353(m, b+700)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto i
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
i:
	return 0
j:
	P = 0
	*I(p.Add(a, v(u(b))+64)) = P
	a0 = Fn60343(m, l0, q, q, P, b+64, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+764)) = 0
	a2 = *I(p.Add(a, v(u(l0))+16))
	a3 = i(*H(p.Add(a, v(u(l0))+4)))
	Q = a3 & 2
	if Q != 0 {
		goto z
	}
	R = a2
A:
	a4 = *I(p.Add(a, v(u(l0))+12))
	if Q != 0 {
		goto B
	}
	T = a4
C:
	r = m.T0[l4].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l1, l2, l3, R, T, O, c, 0, b+764)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+64))
	if g == 0 {
		goto d
	}
	if g == 11206224 {
		goto d
	}
	a6 = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if V == a6 {
		goto D
	}
	a7 = *I(p.Add(a, k[30]))
	m.T0[V].(func(*base.Module, i, i))(m, a7, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	a9 = *I(p.Add(a, v(u(b))+764))
	if 0 < a9 {
		goto E
	}
	W = i(*H(p.Add(a, v(u(l0))+4)))
	if 1023 < r {
		goto F
	}
	ba = W&31 | r<<5
	*H(p.Add(a, v(u(l0))+4)) = h(ba)
	goto b
g:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ap = i(*H(p.Add(a, v(u(l0))+4)))
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+488)), 0, 8))) = X
	*J(p.Add(a, v(u(b))+480)) = X
	*I(p.Add(a, v(u(b))+476)) = 100
	*I(p.Add(a, v(u(b))+472)) = b + 496
	if ap&2 != 0 {
		goto G
	}
	d = ao
H:
	if l3 == 0 {
		goto I
	}
	*I(p.Add(a, v(u(b))+60)) = d
	aq = Fn60346(m, b+700, 0, b+60, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto J
	}
	*I(p.Add(a, v(u(b))+12)) = d
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, l3, aq)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
I:
	aw = m.T0[l4].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l1, l2|16384, l3, b+64, 200, d, c, b+472, b+764)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(b))+764))
	if 0 < D {
		goto K
	}
	E = *I(p.Add(a, v(u(b))+484))
	if E < 1 {
		goto L
	}
	F = E + c
	G = 0
	ay = Fn60343(m, l0, F, F, 1, G, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto e
	}
L:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+46)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = s
	*J(p.Add(a, v(u(b))+38)) = s
	aA = 257
	*H(p.Add(a, v(u(b))+36)) = h(aA)
	K = 0
	*I(p.Add(a, v(u(b))+32)) = K
	aB = *I(p.Add(a, v(u(b))+480))
	*I(p.Add(a, v(u(b))+28)) = aB
	*I(p.Add(a, v(u(b))+24)) = K
	aC = *I(p.Add(a, v(u(b))+472))
	*I(p.Add(a, v(u(b))+20)) = aC
M:
	aD = i(*S(p.Add(a, v(u(b))+36)))
	aE = Fn59317(m, b+20, aD, b+764)
	a = m.M
	if aE != 0 {
		goto N
	}
	aF = *I(p.Add(a, v(u(b))+764))
	if aF < 1 {
		goto e
	}
	Fn60339(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
e:
	Fn59311(m, b+472)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
m:
	if e&4 != 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 764, 4))) = 0
	ab = 2
	*H(p.Add(a, v(u(b))+704)) = h(ab)
	*I(p.Add(a, v(u(b))+700)) = 11515044
P:
	if 59 <= c {
		goto g
	}
	w = 0
	goto o
O:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ad = 0
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac+-4, i(0), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 764, 4))) = ad
	af = 2
	*H(p.Add(a, v(u(b))+704)) = h(af)
	*I(p.Add(a, v(u(b))+700)) = 11515044
	if ae != 1 {
		goto n
	}
	goto P
p:
	l = x
	goto q
r:
	n = 29
	o = 0
	aj = Fn60343(m, l0, n, n, o, o, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	B = x
	C = n
	goto u
s:
	A = 29
	goto t
w:
	an = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = b + 768
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
G:
	d = l0 + 6
	goto H
Q:
	aQ = *I(p.Add(a, v(u(b))+484))
	Fn59311(m, b+472)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	O = d
	q = aQ + c
	goto j
c:
	aO = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn59311(m, b+472)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
J:
	as = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto c
K:
	if D == 15 {
		goto Q
	}
	Fn60339(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	goto e
N:
	aH = *I(p.Add(a, v(u(b))+56))
	aI = *I(p.Add(a, v(u(b))+40))
	aJ = *I(p.Add(a, v(u(b))+52))
	aK = *I(p.Add(a, v(u(b))+44))
	aL = Fn60381(m, l0, aH, aI, b+64, aJ, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	goto M
x:
	if L == 15 {
		O = b + 768
		q = f
		goto j
	}
	Fn60339(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	*I(p.Add(a, v(u(l0))+8)) = f
	aY = N | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(aY)
	goto b
z:
	R = l0 + 6
	goto A
B:
	T = 29
	goto C
D:
	Fn9058(m, g)
	a = m.M
	goto d
E:
	Fn60339(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
F:
	*I(p.Add(a, v(u(l0))+8)) = r
	bb = W | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(bb)
	goto b
}
func Fn61058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ah, f, c, ai, q, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var x, y, at, au, av, z, A, C, aw, ax, ay, az, aA, D, aB, E i
	var aC, F, aD, r, aE, aF, aG, aH, aI, aJ, aK, G, aL, aM, aN, aO i
	var aP, K, aQ, L, aR, aS, N, aT, O, aU, P, aV, aW, Q, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, s, a8, a9, ba, bb, R, bc i
	var bd, be, bf, bg, S, t, bh, bi, bj, bk, T, bl, bm, bn, g, bo i
	var bp, bq, V, br, bs, bt, bu, W, X, Y, k, bv, Z, bw, bx, by i
	var aa, bz, bA, ab, l, bB, ac, bC, bD, bE, bF, d, bG, bH, bI i
	var ad, bJ, bK, bL, ae, n, o, bM, af, w, ag j
	_, _, _, _, _, _, _, _, _, _ = am, aS, aT, aW, aX, a3, a5, bp, bD, bF
	e = l1
	ah = m.G0
	f = ah - 16
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch e {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = 0
	case 5:
		goto d
	case 6:
		goto l
	case 7, 18:
		goto m
	case 8, 19:
		goto n
	case 9:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 16:
		goto r
	case 17:
		goto e
	case 21:
		goto s
	case 22:
		goto t
	case 23:
		goto u
	case 24:
		goto v
	case 27:
		goto w
	case 28:
		goto x
	case 29:
		goto y
	case 30, 31:
		goto z
	case 35:
		goto A
	}
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(e)
	bG = 0
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if bH < bG {
		goto B
	}
	Fn61083(m, 5, l0, f+15, 1, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
B:
	m.G0 = f + 16
	return d
c:
	d = 0
	goto a
A:
	l = c + 704
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bB&15 != 0 {
		goto C
	}
	ac = 0
	bC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if bC == ac {
		goto D
	}
C:
	bD = Fn9547(m, l, 0)
	a = m.M
D:
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 1))) = b(bE)
	bF = Fn9550(m, l)
	a = m.M
	goto c
z:
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	if X == W {
		d = W
		goto a
	}
	Y = X
	k = 6
E:
	switch e + -30 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
f:
	ab = Y + -1
	if ab != 0 {
		Y = ab
		k = k + 68
		goto E
	}
	goto c
y:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))) = bu
	goto c
u:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if bs != 0 {
		d = 0
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = bt | 32
	goto c
k:
	br = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 562, 1))) = b(br)
	goto c
j:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 562, 1))) = b(V)
	d = V
	goto a
t:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 1))))
	if aY != 0 {
		goto H
	}
	aZ = *I(p.Add(a, v(u(c))+464))
	a0 = Fn60877(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+556))
	a3 = Fn52113(m, aZ, a0, a2, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
H:
	a5 = Fn61080(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = i(*B(p.Add(a, v(u(c))+599)))
	if a7 != 1 {
		g = 0
		goto g
	}
	s = 0
	*B(p.Add(a, v(u(c))+599)) = b(s)
	a8 = m.G1
	a9 = *I(p.Add(a, v(u(c))+556))
	ba = Fn52238(m, a9, s)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	R = a8 + 496
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	be = Fn52238(m, bd, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *I(p.Add(a, u(R)))
	if ba != 0 {
		goto I
	}
	S = 0
J:
	if be != 0 {
		goto K
	}
	t = S
L:
	if t == 0 {
		g = s
		goto g
	}
	bh = 1
	*B(p.Add(a, v(u(c))+597)) = b(bh)
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 456, 4)))
	Fn61061(m, 126, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	T = *I(p.Add(a, u(l0)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 200, 1))))
	bm = bl | 2
	*B(p.Add(a, v(u(T))+200)) = b(bm)
	Fn60824(m, l0, 0, 518571, 174)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	g = t
g:
	bo = *I(p.Add(a, v(u(c))+312))
	if bo == 0 {
		d = g
		goto a
	}
	bp = Fn61095(m, l0, -1, l0+184)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	d = g
	goto a
w:
	O = 18400732
	aU = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if aU&15 != 0 {
		goto M
	}
	P = 0
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aV == P {
		goto N
	}
M:
	aW = Fn9547(m, O, 0)
	a = m.M
N:
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = Q
	aX = Fn9550(m, 18400732)
	a = m.M
	d = Q
	goto a
s:
	K = 18400732
	aQ = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if aQ&15 != 0 {
		goto O
	}
	L = 0
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if aR == L {
		goto P
	}
O:
	aS = Fn9547(m, K, 0)
	a = m.M
P:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = N
	aT = Fn9550(m, 18400732)
	a = m.M
	d = N
	goto a
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if aC == 2 {
		d = 1
		goto a
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
	if ae == 0 {
		d = 0
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	if F == 0 {
		goto Q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	r = aD + 6
	n = ae
	o = 0
R:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aE&1 != 0 {
		w = n
		goto h
	}
	bM = j(*U(p.Add(a, v(u(c))+308)))
	if o+1 == bM {
		w = n
		goto h
	}
	af = n & base.I64_rotl(j(-2), o)
	*J(p.Add(a, v(u(c))+152)) = af
	aF = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aF | 1
	w = af
h:
	ag = o + 1
	if base.I64_extend_i32_u(F) != ag {
		r = r + 68
		n = w
		o = ag
		goto R
	}
Q:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 597, 1))))
	if aG != 0 {
		goto i
	}
	aH = 1
	*B(p.Add(a, v(u(c))+597)) = b(aH)
	aI = i(*B(p.Add(a, v(u(c))+200)))
	aJ = aI | 9
	*B(p.Add(a, v(u(c))+200)) = b(aJ)
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 598, 1))))
	if aK != 0 {
		goto i
	}
	G = 1
	*B(p.Add(a, v(u(c))+598)) = b(G)
	aL = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+196)) = aL + G
i:
	aM = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, c+24, aM, i(56))
	aN = *I(p.Add(a, v(u(c))+556))
	aO = Fn61096(m, aN, c, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	d = aO
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4))) = 64
	goto c
p:
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4))) = E
	d = E
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = -1
	goto c
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if z&64 == 0 {
		D = z
		goto S
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if A == 0 {
		goto T
	}
	C = *I(p.Add(a, v(u(l0))+168))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4)))
	base.MemoryCopy(m, C, C+aw<<1, A)
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	*I(p.Add(a, v(u(l0))+304)) = ax
	bL = *J(p.Add(a, v(u(l0))+240))
	*J(p.Add(a, v(u(l0))+224)) = bL
	ay = *I(p.Add(a, v(u(l0))+320))
	*I(p.Add(a, v(u(l0))+308)) = ay
	az = *I(p.Add(a, v(u(l0))+348))
	*I(p.Add(a, v(u(l0))+300)) = az | 4
	aA = *I(p.Add(a, v(u(l0))+296))
	D = aA
S:
	*I(p.Add(a, v(u(l0))+296)) = D & -73
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(l0))+204)) = aB
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4))) = 25255
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = av | 8
	goto c
m:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = as | 64
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if x == 0 {
		goto U
	}
	y = *I(p.Add(a, v(u(l0))+168))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4)))
	base.MemoryCopy(m, y+at<<1, y, x)
U:
	bJ = *J(p.Add(a, v(u(l0))+300))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 8))) = bJ
	bK = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(l0))+240)) = bK
	au = *I(p.Add(a, v(u(l0))+308))
	*I(p.Add(a, v(u(l0))+320)) = au
	if e == 18 {
		d = 0
		goto a
	}
	goto e
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = ar | 4
	goto c
d:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = aq & -5
	goto c
x:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 4)))
	if ap != 1 {
		d = 0
		goto a
	}
	goto d
v:
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(ai)
	ad = -1
	*J(p.Add(a, v(u(l0))+264)) = ad
	*J(p.Add(a, v(u(l0))+224)) = ad
	q = 0
	*I(p.Add(a, v(u(l0))+304)) = q
	aj = i(*B(p.Add(a, v(u(l0))+296)))
	if aj&2 == q {
		goto V
	}
	ak = *I(p.Add(a, v(u(l0))+336))
	al = *I(p.Add(a, v(u(l0))+300))
	am = Fn52084(m, l0+368, 1, 0, base.B2i32(ak != 2), i(u(al&1024)>>10))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
V:
	ao = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = ao&1 | 48
	d = q
	goto a
b:
	return 0
I:
	S = bc
	goto J
K:
	t = bg
	goto L
G:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	aa = by + k
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	bA = bz & 65534
	*H(p.Add(a, u(aa))) = h(bA)
	goto f
F:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	Z = bv + k
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	bx = bw | 1
	*H(p.Add(a, u(Z))) = h(bx)
	goto f
}
func Fn61501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, e, as, at, z, au, c, g, av, aw, ax, O, A, ay, az, aA i
	var P, aB, n, C, Q, aC, o, R, aD, aE, q, S, aF, aG, T, V i
	var aH, W, X, aI, r, aJ, Y, aK, aL, aM, s, aN, Z, aO, aP, D i
	var E, aQ, aR, aS, aT, aU, aV, aa, aW, aX, aY, d, ab, aZ, f, a0 i
	var a1, ac, a2, a3, a4, ad, F, a5, a6, G, a7, ae, af, t, ag, ah i
	var w, K, a8, a9 i
	var ai, aj, ak, al, ba, bb, bc, L, am, an, ao, bd, be, bf, ap, x j
	var l, bg, bh, y, aq, N j
	_, _, _ = ay, aS, aU
	ar = m.G0
	e = ar - 16
	m.G0 = e
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	at = m.G1
	if as != 1 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 1))))
	if au != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(at+544)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if av != 1 {
		A = 32
		goto h
	}
	if c == 0 {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if aw != 1 {
		goto a
	}
	ax = i(*B(p.Add(a, k[32])))
	if ax != 0 {
		goto i
	}
	O = 34
j:
	A = O
h:
	ay = 0
	az = i(*B(p.Add(a, k[33])))
	aA = i(*B(p.Add(a, k[34])))
	if aA != 0 {
		goto k
	}
	P = 1
l:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 5, 1))))
	if aB != 0 {
		goto m
	}
	n = 0
n:
	C = A | az<<3&8 | n
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(l0))+4)) = C
	ai = 0
	if n&1 == 0 {
		L = ai
		goto o
	}
	Q = 0
	aC = m.G0
	o = aC - 16
	m.G0 = o
	R = Fn9115(m, Q, 1, o+8)
	a = m.M
	if R == Q {
		goto p
	}
	aD = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+28)), 0, 4))) = R
q:
	m.G0 = o + 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bc = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	L = bb*1000000000 + bc
o:
	*J(p.Add(a, v(u(l0))+24)) = L
	if u(n) < 16 {
		ap = ai
		goto r
	}
	aE = m.G0
	q = aE - 16
	m.G0 = q
	S = Fn9115(m, 3, 1, q+8)
	a = m.M
	if S == 0 {
		goto s
	}
	aF = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+28)), 0, 4))) = S
t:
	m.G0 = q + 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bf = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	ap = be*1000000000 + bf
r:
	*J(p.Add(a, v(u(l0))+32)) = ap
	if c == 0 {
		goto e
	}
	if g != 0 {
		goto u
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3856, 4)))
	T = *I(p.Add(a, v(u(c))+3848))
	if u(T) <= u(aG) {
		goto v
	}
	*I(p.Add(a, v(u(c))+3856)) = T
v:
	V = *I(p.Add(a, v(u(c))+3844))
	*I(p.Add(a, v(u(c))+3852)) = V
	*I(p.Add(a, v(u(c))+3848)) = V
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3872, 4)))
	W = *I(p.Add(a, v(u(c))+3864))
	if u(W) <= u(aH) {
		goto w
	}
	*I(p.Add(a, v(u(c))+3872)) = W
w:
	X = *I(p.Add(a, v(u(c))+3860))
	*I(p.Add(a, v(u(c))+3868)) = X
	*I(p.Add(a, v(u(c))+3864)) = X
e:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4))) = D
	*I(p.Add(a, v(u(l0))+56)) = D
	*H(p.Add(a, v(u(l0))+2)) = h(D)
	base.MemoryFill(m, l0+64, i(0), i(72))
	*I(p.Add(a, v(u(l0))+20)) = c
	if l2 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+136, l1, l2)
f:
	*J(p.Add(a, v(u(l0))+336)) = 0
	E = 0
	*B(p.Add(a, v(u(l0))+1)) = b(E)
	*I(p.Add(a, v(u(l0))+328)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+344)), 0, 1))) = b(E)
	if A&4 == E {
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
	*J(p.Add(a, v(u(c))+456)) = x + 1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3344, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18695440, 4)))
	if u(aQ) < u(aR) {
		goto x
	}
	*I(p.Add(a, v(u(l0))+8)) = C & 59
	aS = 0
	aT = *I(p.Add(a, k[35]))
	*I(p.Add(a, k[35])) = aT + 1
c:
	m.G0 = e + 16
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	goto c
i:
	O = 38
	goto j
k:
	P = 17
	goto l
m:
	n = P
	goto n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	ak = 1000000000
	al = base.I64_div_u_s(aj, ak)
	*J(p.Add(a, u(e))) = al
	ba = aj - al*ak
	*U(p.Add(a, v(u(e))+8)) = u(ba)
	goto q
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	am = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	an = 1000000000
	ao = base.I64_div_u_s(am, an)
	*J(p.Add(a, u(e))) = ao
	bd = am - ao*an
	*U(p.Add(a, v(u(e))+8)) = u(bd)
	goto t
u:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3856, 4)))
	r = *I(p.Add(a, v(u(c))+3848))
	if u(r) <= u(aI) {
		goto y
	}
	*I(p.Add(a, v(u(c))+3856)) = r
y:
	aJ = *I(p.Add(a, v(u(c))+3852))
	if u(r) <= u(aJ) {
		goto z
	}
	*I(p.Add(a, v(u(c))+3852)) = r
z:
	Y = *I(p.Add(a, v(u(c))+3844))
	*I(p.Add(a, v(u(l0))+40)) = Y
	*I(p.Add(a, v(u(c))+3848)) = Y
	aK = *I(p.Add(a, v(u(c))+3852))
	*I(p.Add(a, v(u(l0))+44)) = aK
	aL = *I(p.Add(a, v(u(c))+3844))
	*I(p.Add(a, v(u(c))+3852)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3872, 4)))
	s = *I(p.Add(a, v(u(c))+3864))
	if u(s) <= u(aM) {
		goto A
	}
	*I(p.Add(a, v(u(c))+3872)) = s
A:
	aN = *I(p.Add(a, v(u(c))+3868))
	if u(s) <= u(aN) {
		goto B
	}
	*I(p.Add(a, v(u(c))+3868)) = s
B:
	Z = *I(p.Add(a, v(u(c))+3860))
	*I(p.Add(a, v(u(l0))+48)) = Z
	*I(p.Add(a, v(u(c))+3864)) = Z
	aO = *I(p.Add(a, v(u(c))+3868))
	*I(p.Add(a, v(u(l0))+52)) = aO
	aP = *I(p.Add(a, v(u(c))+3860))
	*I(p.Add(a, v(u(c))+3868)) = aP
	goto e
x:
	aU = 2200
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	aa = aV & -4
	aW = aa | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(aW))
	l = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3348, 4)))
	aY = *I(p.Add(a, v(u(c))+3344))
	d = aX + aY*1456
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = l
	bg = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, u(d))) = bg
	ab = 2
	*I(p.Add(a, v(u(d))+24)) = ab
	*J(p.Add(a, v(u(d))+8)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 680, 8))) = l
	*J(p.Add(a, v(u(d))+64)) = l
	*J(p.Add(a, v(u(d))+56)) = L
	*I(p.Add(a, v(u(d))+48)) = z
	*J(p.Add(a, v(u(d))+16)) = l
	Fn61976(m, d+484, l1, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto C
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 864, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 880, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 936, 4))) = f
	*B(p.Add(a, v(u(d))+884)) = b(f)
	*B(p.Add(a, v(u(d))+872)) = b(f)
	*J(p.Add(a, v(u(d))+700)) = 0
	*I(p.Add(a, v(u(d))+688)) = f
	a0 = *I(p.Add(a, k[16]))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 940, 1))) = b(f)
	*B(p.Add(a, v(u(d))+692)) = b(f)
	*I(p.Add(a, v(u(d))+868)) = a1
	base.MemoryFill(m, d+888, i(0), i(40))
	base.MemoryFill(m, d+712, i(0), i(152))
	ac = 2
	*I(p.Add(a, v(u(c))+3288)) = ac
	*J(p.Add(a, v(u(c))+3280)) = x
	*I(p.Add(a, v(u(c))+568)) = ac
	*J(p.Add(a, v(u(c))+552)) = x
	a2 = *I(p.Add(a, v(u(c))+3344))
	if a2 == 0 {
		ad = f
		F = ab
		y = l
		goto D
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+-1412)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+-1432)), 0, 4)))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(d+-1448)), 0, 8)))
	ad = a3 + 1
	F = a4
	y = bh
D:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3496, 4)))
	if a5 != 1 {
		G = F
		N = y
		goto g
	}
	aq = *J(p.Add(a, v(u(c))+3360))
	if v(aq) <= v(y) {
		G = F
		N = y
		goto g
	}
	a6 = *I(p.Add(a, v(u(c))+3376))
	G = a6
	N = aq
g:
	*I(p.Add(a, v(u(d))+44)) = ad
	*I(p.Add(a, v(u(d))+40)) = G
	*J(p.Add(a, v(u(d))+32)) = N
	if g == 0 {
		goto E
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	*B(p.Add(a, v(u(d))+88)) = b(a7)
	ae = d + 92
	af = g + 16
	if ae == af {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 208, 4)))
	if 191 < u(t+-1) {
		goto F
	}
	*I(p.Add(a, v(u(d))+284)) = t
	if t == 0 {
		goto d
	}
	base.MemoryCopy(m, ae, af, t)
d:
	ag = d + 288
	ah = g + 212
	if ag == ah {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 404, 4)))
	if 191 < u(w+-1) {
		goto G
	}
	*I(p.Add(a, v(u(d))+480)) = w
	if w == 0 {
		goto b
	}
	base.MemoryCopy(m, ag, ah, w)
b:
	*I(p.Add(a, v(u(d))+76)) = l4
	*I(p.Add(a, v(u(d))+72)) = l3
	*I(p.Add(a, v(u(l0))+56)) = d
	a8 = *I(p.Add(a, v(u(c))+3344))
	*I(p.Add(a, v(u(c))+3344)) = a8 + 1
	a9 = aa + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(a9))
	goto c
C:
	return
E:
	K = 0
	*I(p.Add(a, v(u(d))+480)) = K
	*I(p.Add(a, v(u(d))+284)) = K
	*B(p.Add(a, v(u(d))+88)) = b(K)
	goto b
F:
	*I(p.Add(a, v(u(d))+284)) = 0
	goto d
G:
	*I(p.Add(a, v(u(d))+480)) = 0
	goto b
}
func Fn61779(m *base.Module, l0 int32, l1 int32) int32 {
	var G u
	a := m.M
	var a5, d, ak, al, a6, K, a7, a8, a9, t, am, x, an, ao, ba, ap i
	var bb, bc, bd, aq, be, bf, bg, ar, n, L, as, N, O, P, at, bh i
	var f, bi, Q, bj, R, au, av, S, T, aw, bk, V, y, ax, bl, ay i
	var bm, W, az, bn, X, w, aA, aB, bo, aC, bp, bq, aD, c, br, q i
	var z, bs, bt, aE, bu, bv, bw, bx, by, aF, bz, bA, aG, bB, bC, bD i
	var bE, bF, bG, aH, bH, g, bI, Y, bJ, Z, aI, aJ, aa, ab, aK, bK i
	var ac, A, aL, bL, aM, bM, ad, aN, bN, aO, e, aP, C, r, o, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, aQ, bX, bY, bZ, b0, D, ae, af i
	var aR, b1, aS, aT, aU, b2, aV, b3, ag, aW, b4, ah, s, E, b5, b6 i
	var b7, b8, b9, ca, cb, aX, cc, cd, ce, aY, cf, aZ, cg, ai, a0, ch i
	var F, ci, cj, a1, ck, cl, cm, a2, cn, a3, a4, co, cp, cq, cr, l i
	var aj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bb, bq, bs, bt, bu, bv, bx, bG, bH, bV, b5, b6, b7, b8, ca
	_ = ce
	a5 = m.G0
	d = a5 - 272
	m.G0 = d
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4)))
	if ak != 0 {
		t = ak
		goto e
	}
	al = 0
	a6 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695196, 1))))
	if a6 == al {
		goto q
	}
	K = Fn52043(m, 18695092)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+484)) = K
	if K != 0 {
		t = K
		goto e
	}
q:
	a8 = 0
	a9 = *I(p.Add(a, k[36]))
	*I(p.Add(a, k[36])) = a9 + 1
	l = al
a:
	m.G0 = d + 272
	return l
e:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(am)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4))) = am
	if d+12 == l1 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 4)))
	if 254 < u(x+-1) {
		goto d
	}
	*I(p.Add(a, v(u(d))+268)) = x
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, d+12, l1, x)
d:
	an = 0
r:
	ao = Fn52062(m, 18695072, t, d+12, 260)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if u(ao) < 2 {
		goto s
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = ap
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ap, i(728), 4))), base.Ui32(i(1))))
	bc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(8), 4))), u(bc))
	bd = *I(p.Add(a, v(u(d))+8))
	l = bd
	goto a
b:
	return 0
t:
	cq = 0
	cr = *I(p.Add(a, base.MemoryEA(m, 0, 18542340, 4)))
	*I(p.Add(a, k[36])) = cr + 1
	l = cq
	goto a
f:
	co = 0
	cp = *I(p.Add(a, base.MemoryEA(m, 0, 18542340, 4)))
	*I(p.Add(a, k[36])) = cp + 1
	l = co
	goto a
s:
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(8), 4))), u(aq))
	be = base.AtomicLoad32_8u(m, aq, i(18542345))
	if be == 1 {
		bf = 0
		bg = *I(p.Add(a, base.MemoryEA(m, 0, 18542340, 4)))
		*I(p.Add(a, k[36])) = bg + 1
		l = bf
		goto a
	}
	ar = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ar, i(18542416), 4)))))
	if n == ar {
		goto g
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542352), 4)))))
	as = L + n
	if u(L) < u(as) {
		O = as
		P = L
		goto u
	}
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(18542352), 4))), u(N))
	O = n
	P = N
u:
	if u(O) <= u(P) {
		goto g
	}
	at = P
v:
	bh = base.I32_rem_u_s(at, n)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bh<<2, i(18542488), 4)))))
	if f == 0 {
		goto w
	}
	bi = base.AtomicLoad32_8u(m, f, i(0))
	if bi != 0 {
		goto h
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	au = R + Q
	if u(R) < u(au) {
		S = R
		T = au
		goto x
	}
	av = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), u(av))
	S = av
	T = Q
x:
	if u(T) <= u(S) {
		goto i
	}
	aw = S
y:
	G++
	if G&8191 == 0 {
		base.SpinRelax()
	}
	bk = base.I32_rem_u_s(aw, Q)
	V = bj + bk*768
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(436), 4)))))
	if y&3 != 0 {
		goto j
	}
	ax = y | 1
	bl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(436), 4))), base.Ui32(y), base.Ui32(ax)))
	if bl != y {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = ax
	W = V
z:
	if W != 0 {
		aO = f
		e = W
		goto k
	}
w:
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542352), 4))), base.Ui32(i(1))))
	if u(az) < u(O) {
		at = az
		goto v
	}
g:
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542480), 4)))))
	if u(bn) <= u(n) {
		goto l
	}
	X = n
	w = n<<2 + 18542488
A:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if aA != 0 {
		g = aA
		goto B
	}
	aB = 18543004
	bo = i(*B(p.Add(a, base.MemoryEA(m, 18543004, 0, 1))))
	if bo&15 != 0 {
		goto C
	}
	aC = 0
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aB, i(4), 4))), base.Ui32(aC), base.Ui32(i(10))))
	if bp == aC {
		goto D
	}
C:
	bq = Fn9547(m, aB, 0)
	a = m.M
D:
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	if aD != 0 {
		aH = aD
		goto E
	}
	c = Fn9012(m, 104)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	base.MemoryFill(m, c, i(0), i(104))
	q = 0
	z = 1
	base.AtomicStore32_8(m, q, i(18666816), z)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666820), 4))), base.Ui32(z)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666840), 4))), base.Ui32(z)))
	aE = 104
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666828), 4))), base.Ui32(aE)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(18666848), 4))), base.Ui32(aE)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(18666836), 4))), base.Ui32(z)))
	if bw != 0 {
		goto F
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
F:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(104))))
	if 103 < u(by) {
		goto G
	}
	aF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aF, i(18666844), 4))), u(aF))
G:
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542480), 4)))))
	if u(X+1) < u(bz) {
		aG = 128
		goto H
	}
	bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
	aG = bA
H:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(aG))
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18543000), 4)))))
	bC = Fn61637(m, bB, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC != 0 {
		goto I
	}
	bE = 18542340
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(bE))
	bF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(c))
	bG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bF, i(18542416), 4))), base.Ui32(i(1))))
	aH = c
E:
	bH = Fn9550(m, 18543004)
	a = m.M
	g = aH
B:
	bI = base.AtomicLoad32_8u(m, g, i(0))
	if bI != 0 {
		goto m
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	aI = Z + Y
	if u(Z) < u(aI) {
		aa = Z
		ab = aI
		goto J
	}
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(aJ))
	aa = aJ
	ab = Y
J:
	if u(ab) <= u(aa) {
		goto n
	}
	aK = aa
K:
	G++
	if G&8191 == 0 {
		base.SpinRelax()
	}
	bK = base.I32_rem_u_s(aK, Y)
	ac = bJ + bK*768
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(436), 4)))))
	if A&3 != 0 {
		goto o
	}
	aL = A | 1
	bL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(436), 4))), base.Ui32(A), base.Ui32(aL)))
	if bL != A {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = aL
	ad = ac
L:
	if ad != 0 {
		aO = g
		e = ad
		goto k
	}
	aN = X + 1
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542480), 4)))))
	if u(bN) <= u(aN) {
		goto l
	}
	X = aN
	w = w + 4
	goto A
c:
	cg = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(728), 4))), u(cg))
	ai = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 2))) = h(ai)
	*I(p.Add(a, u(e))) = ai
	*B(p.Add(a, v(u(e))+32)) = b(ai)
	base.MemoryFill(m, e+40, i(0), i(392))
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+720)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(e+712)), 0, 8))) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 704, 8))) = aj
	a0 = Fn52057(m, 18695072, t, d+8)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(d))+8))
	if a0 != 0 {
		goto M
	}
	ci = *I(p.Add(a, v(u(d))+4))
	cj = ci&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(436), 4))), u(cj))
	l = F
	goto a
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 696, 4))) = 0
	goto c
l:
	aY = 0
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 18542340, 4)))
	aZ = 1
	*I(p.Add(a, k[36])) = cf + aZ
	base.AtomicStore32_8(m, aY, i(18542345), aZ)
	l = aY
	goto a
I:
	r = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	bP = *I(p.Add(a, k[37]))
	bQ = *I(p.Add(a, k[38]))
	bR = *I(p.Add(a, k[39]))
	bS = *I(p.Add(a, k[40]))
	bT = *I(p.Add(a, k[41]))
	bU = *I(p.Add(a, k[42]))
	bV = 68
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	Fn61770(m, 18651008, o, 768, bW)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(r))
	aQ = 32
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn61770(m, 18651264, bU*o, aQ, bX)
	a = m.M
	*I(p.Add(a, v(u(c))+80)) = r
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	Fn61770(m, 18651520, bT*o, aQ, bY)
	a = m.M
	*I(p.Add(a, v(u(c))+84)) = r
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	Fn61770(m, 18651776, bS*o, 216, bZ)
	a = m.M
	*I(p.Add(a, v(u(c))+88)) = r
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Fn61770(m, 18652032, bR*o, 88, b0)
	a = m.M
	*I(p.Add(a, v(u(c))+92)) = r
	if bP != 0 {
		goto O
	}
	D = r
P:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if ae == 0 {
		ag = ae
		goto p
	}
	if D == 0 {
		ag = ae
		goto p
	}
	af = 0
	aR = D
Q:
	b1 = *I(p.Add(a, v(u(c))+96))
	aS = b1 + af
	aT = aS + 4
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if aU == 0 {
		goto R
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	Fn61770(m, 18652288, b2, 32, aU)
	a = m.M
	*I(p.Add(a, u(aT))) = 0
R:
	aV = aR + -1
	if aV != 0 {
		af = af + 8
		aR = aV
		goto Q
	}
	b3 = *I(p.Add(a, v(u(c))+96))
	ag = b3
p:
	Fn61770(m, 18652288, D, 8, ag)
	a = m.M
	aW = 0
	*I(p.Add(a, v(u(c))+96)) = aW
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Fn61770(m, 18652544, bO*o, 36, b4)
	a = m.M
	*I(p.Add(a, v(u(c))+100)) = aW
	ah = 104
	Fn9018(m, c, ah)
	a = m.M
	s = 0
	E = 1
	base.AtomicStore32_8(m, s, i(18666816), E)
	b5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666824), 4))), base.Ui32(E)))
	b6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666836), 4))), base.Ui32(E)))
	b7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666832), 4))), base.Ui32(ah)))
	b8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(18666844), 4))), base.Ui32(ah)))
	b9 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(18666840), 4))), base.Ui32(E)))
	if b9 != 0 {
		goto S
	}
	ca = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
S:
	cb = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(104))))
	if 103 < u(cb) {
		goto T
	}
	aX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aX, i(18666848), 4))), u(aX))
T:
	cc = 0
	cd = *I(p.Add(a, k[36]))
	*I(p.Add(a, k[36])) = cd + 1
	ce = Fn9550(m, 18543004)
	a = m.M
	l = cc
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4))) = aO
	*I(p.Add(a, v(u(d))+8)) = e
	aP = e + 440
	if aP == d+12 {
		goto c
	}
	C = *I(p.Add(a, v(u(d))+268))
	if 254 < u(C+-1) {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 696, 4))) = C
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, aP, d+12, C)
	goto c
h:
	W = 0
	goto z
i:
	bm = 1
	base.AtomicStore32_8(m, f, i(0), bm)
	goto h
j:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		aw = ay
		goto y
	}
	goto i
m:
	ad = 0
	goto L
n:
	bM = 1
	base.AtomicStore32_8(m, g, i(0), bM)
	goto m
o:
	aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	if u(aM) < u(ab) {
		aK = aM
		goto K
	}
	goto n
O:
	D = bQ * o
	goto P
M:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 432, 4)))
	ck = *I(p.Add(a, v(u(d))+4))
	cl = ck & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, F, i(436), 4))), u(cl))
	cm = base.AtomicLoad32_8u(m, a1, i(0))
	if cm != 1 {
		goto U
	}
	a2 = 0
	base.AtomicStore32_8(m, a1, a2, a2)
U:
	cn = base.AtomicLoad32_8u(m, i(0), i(18542345))
	if cn != 1 {
		goto V
	}
	a3 = 0
	base.AtomicStore32_8(m, a3, i(18542345), a3)
V:
	if a0 < 1 {
		goto t
	}
	a4 = an + 1
	if a4 != 4 {
		an = a4
		goto r
	}
	goto f
	goto f
}
func Fn62181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ae, c, C, D, l, af, x, f, ag, ah, ai, aj, y, ak, E i
	var al, am, z, F, an, G, ao, ap, aq, ar, as, H, at, K, L, N i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, n, aG, aH, o i
	var aI, q, O, P, aJ, aK, aL, aM, aN, aO, aP, Q, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, R, T, be, bf, bg, bh, bi, bj, bk, bl, bm, V i
	var bn, r, s, bo, W, bp, bq, g, br, X, bs, bt, bu, bv, bw, bx i
	var by, bz, h, bA, Y, bB, bC, bD, bE, bF, bG, bH, bI, e, bJ, Z i
	var t, bK, bL, aa, bM, ab, w, bN, bO, ac, bP, bQ, bR, bS, ad, bT i
	var A, bU, bV, bW, bX, bY, bZ j
	_, _, _, _, _, _, _, _, _, _, _ = ag, aj, am, ap, aI, aT, aZ, bq, bP, bQ, bR
	d = 0
	ae = m.G0
	c = ae - 4640
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1140)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4616, 1))) = b(d)
	*I(p.Add(a, v(u(c))+v(k[43]))) = d
	*I(p.Add(a, v(u(c))+v(k[44]))) = d
	*J(p.Add(a, v(u(c))+v(k[45]))) = A
	*I(p.Add(a, v(u(c))+v(k[46]))) = d
	*I(p.Add(a, v(u(c))+3212)) = d
	*I(p.Add(a, v(u(c))+2180)) = d
	*I(p.Add(a, v(u(c))+1148)) = 1
	*B(p.Add(a, v(u(c))+32)) = b(d)
	*J(p.Add(a, v(u(c))+1132)) = A
	*B(p.Add(a, v(u(c))+v(k[47]))) = b(d)
	*B(p.Add(a, v(u(c))+v(k[48]))) = b(d)
	*B(p.Add(a, v(u(c))+3216)) = b(d)
	*B(p.Add(a, v(u(c))+2184)) = b(d)
	*B(p.Add(a, v(u(c))+1152)) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	if C == d {
		goto e
	}
	af = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	f = c + 32
	ag = Fn9466(m, f, C, 64)
	a = m.M
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 1))) = b(ah)
	ai = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(c))+100)) = ai
	aj = base.B2i32(l == x)
	if l == x {
		goto b
	}
	y = l + 3184
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ak&15 != 0 {
		goto f
	}
	E = 0
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if al == E {
		goto b
	}
f:
	am = Fn9547(m, y, 0)
	a = m.M
b:
	z = c + 1152
	F = 17820852
	an = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if an&15 != 0 {
		goto g
	}
	G = 0
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ao == G {
		goto h
	}
g:
	ap = Fn9547(m, F, 0)
	a = m.M
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1104, 4))) = aq
	ar = *I(p.Add(a, v(u(l2))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1108, 4))) = ar & 1023
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 1))))
	if as != 0 {
		goto i
	}
	H = 17820880
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1112, 4))) = at
	K = 0
	*I(p.Add(a, v(u(c))+1132)) = K
	*B(p.Add(a, v(u(c))+104)) = b(K)
	base.MemoryFill(m, z, i(0), i(1025))
	L = c + 3216
	N = c + 2184
	*I(p.Add(a, v(u(c))+2180)) = 0
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 44, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto k
	}
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto c
	}
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 48, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = Fn9646(m, c+4628, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	aI = base.B2i32(o < 0)
	if o < 0 {
		goto l
	}
	q = o
m:
	*I(p.Add(a, v(u(c))+2180)) = q
	O = *I(p.Add(a, u(n)))
	if q == 0 {
		goto n
	}
	if o < 0 {
		goto o
	}
	P = n
p:
	base.MemoryCopy(m, z, P, q)
n:
	aJ = *I(p.Add(a, v(u(c))+2180))
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+aJ)), 0, 1))) = b(aK)
	if -1 < o {
		goto c
	}
	aL = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, O, aL&2147483647)
	a = m.M
c:
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 44, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1148)) = aO
k:
	Q = c + 4256
	aQ = *I(p.Add(a, u(l2)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 24, 4)))
	bU = m.T0[aR].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = bU
	aT = Fn9423(m, N, 1025, 448906, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9478(m, N)
	a = m.M
	*I(p.Add(a, v(u(c))+3212)) = aV
	aW = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 28, 4)))
	bV = m.T0[aX].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, u(c))) = bV
	aZ = Fn9423(m, L, 1025, 47650, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9478(m, L)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[46]))) = a1
	a2 = *I(p.Add(a, u(l2)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 76, 4)))
	bW = m.T0[a3].(func(*base.Module, i) j)(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+v(k[45]))) = bW
	a5 = *I(p.Add(a, u(l2)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 64, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn9478(m, a7)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[44]))) = a9
	ba = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 64, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+v(k[44])))
	if R == 0 {
		goto q
	}
	base.MemoryCopy(m, Q, bc, R)
q:
	T = c + 4356
	be = *I(p.Add(a, u(l2)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 68, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9478(m, bg)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[43]))) = bi
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 68, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(c))+v(k[43])))
	if V == 0 {
		goto r
	}
	base.MemoryCopy(m, T, bl, V)
r:
	bn = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901484, 4)))
	if r == bn {
		goto s
	}
	s = r + 304
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bo&15 != 0 {
		goto t
	}
	W = 0
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if bp == W {
		goto u
	}
t:
	bq = Fn9547(m, s, 0)
	a = m.M
u:
	g = Fn9646(m, c+4628, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = Fn22312(m, r+56, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto v
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bx {
		goto w
	}
	by = *I(p.Add(a, u(g)))
	bz = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
w:
	if X != 0 {
		e = X
		goto x
	}
	h = Fn9646(m, c+4628, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Y = Fn22312(m, r+28, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto y
	}
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bG {
		goto z
	}
	bH = *I(p.Add(a, u(h)))
	bI = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
z:
	if Y == 0 {
		goto d
	}
	e = Y
x:
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*J(p.Add(a, v(u(c))+v(k[45]))) = bZ
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 67, 1))))
	if Z < 0 {
		goto A
	}
	t = Z
B:
	*I(p.Add(a, v(u(c))+v(k[44]))) = t
	if t == 0 {
		goto C
	}
	bK = *I(p.Add(a, v(u(e))+56))
	bL = i(*S(p.Add(a, v(u(e))+67)))
	if bL < 0 {
		goto D
	}
	aa = e + 56
E:
	base.MemoryCopy(m, Q, aa, t)
C:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 79, 1))))
	if ab < 0 {
		goto F
	}
	w = ab
G:
	*I(p.Add(a, v(u(c))+v(k[43]))) = w
	if w == 0 {
		goto d
	}
	bN = *I(p.Add(a, v(u(e))+68))
	bO = i(*S(p.Add(a, v(u(e))+79)))
	if bO < 0 {
		goto H
	}
	ac = e + 68
I:
	base.MemoryCopy(m, T, ac, w)
d:
	bP = Fn9550(m, s)
	a = m.M
s:
	bQ = Fn9550(m, 17820852)
	a = m.M
	if l == x {
		goto J
	}
	bR = Fn9550(m, l+3184)
	a = m.M
J:
	bS = 1
	*B(p.Add(a, v(u(c))+v(k[49]))) = b(bS)
e:
	ad = 32
	Fn62183(m, D+ad, c+ad)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.G0 = c + 4640
	return
i:
	H = l + 1732
	goto j
a:
	return
l:
	q = aH
	goto m
o:
	P = O
	goto p
v:
	bt = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bu {
		goto K
	}
	bv = *I(p.Add(a, u(g)))
	bw = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
y:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bD {
		goto L
	}
	bE = *I(p.Add(a, u(h)))
	bF = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
A:
	t = bJ
	goto B
D:
	aa = bK
	goto E
F:
	w = bM
	goto G
H:
	ac = bN
	goto I
}
func Fn63425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, X, d, q, c, f, Y, Z, aa, g, ab, r, s, ac, ad, ae i
	var af, ag, t, w, ah, ai, aj, ak, x, y, z, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, k, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs i
	var ct, cu, cv, cw, cx, A, C, D, cy, cz, cA, cB, cC, cD, cE, cF i
	var cG, cH, cI, cJ, E, F, G, cK, cL, cM, cN, cO, cP, cQ, cR, K i
	var e, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 j
	var c7, c8, c9, da, db, dc, dd, de, df, L, N, O, P, Q, R, l j
	var S, T, n, V, W j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af, aj, aD, aI, aN, aS, aX, a2, a7, bc, bh, bm, br, bw, bB, bG
	_, _, _, _, _, _, _, _ = bL, bQ, bV, b0, b5, ca, cf, ck
	o = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if q == o {
		goto d
	}
	c = q
	f = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = Y
g:
	switch r & 65535 {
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
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 21:
		goto C
	case 22:
		goto D
	case 23:
		goto E
	case 24:
		goto F
	case 25:
		goto G
	case 26:
		goto H
	case 27:
		goto I
	case 28:
		goto J
	default:
	}
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if K != 0 {
		c = K
		f = f + 4
		goto e
	}
d:
	m.G0 = d + 16
	return 0
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(g)>>3))), 0, 1))))
	if i(u(ab)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	r = g
	goto g
J:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(cG)), 536, 8)))
	if n == 0 {
		goto K
	}
	V = 1000000
	W = base.I64_div_u_s(n, V)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = n - W*V
	cH = *I(p.Add(a, u(c)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 144, 4)))
	m.T0[cI].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	goto a
I:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(cu)), 528, 8)))
	if l == 0 {
		goto L
	}
	S = 1000000
	T = base.I64_div_u_s(l, S)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l - T*S
	cv = *I(p.Add(a, u(c)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 144, 4)))
	m.T0[cw].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto a
H:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 520, 8)))
	Q = 1000000
	R = base.I64_div_u_s(P, Q)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P - R*Q
	cr = *I(p.Add(a, u(c)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 144, 4)))
	m.T0[cs].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	goto a
G:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(cm)), 512, 8)))
	N = 1000000
	O = base.I64_div_u_s(L, N)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = L - O*N
	cn = *I(p.Add(a, u(c)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 144, 4)))
	m.T0[co].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto a
F:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	df = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 504, 8)))
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 32, 4)))
	ck = m.T0[cj].(func(*base.Module, i, j, i) i)(m, c, df, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
E:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 496, 8)))
	cd = *I(p.Add(a, u(c)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 32, 4)))
	cf = m.T0[ce].(func(*base.Module, i, j, i) i)(m, c, de, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	goto a
D:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(b7)), 488, 8)))
	b8 = *I(p.Add(a, u(c)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, j, i) i)(m, c, dd, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	goto a
C:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(b2)), 480, 8)))
	b3 = *I(p.Add(a, u(c)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 32, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, j, i) i)(m, c, dc, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	goto a
B:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 472, 8)))
	bY = *I(p.Add(a, u(c)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 32, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, j, i) i)(m, c, db, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto a
A:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	da = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 464, 8)))
	bT = *I(p.Add(a, u(c)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 32, 4)))
	bV = m.T0[bU].(func(*base.Module, i, j, i) i)(m, c, da, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto a
z:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(bN)), 456, 8)))
	bO = *I(p.Add(a, u(c)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 32, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, j, i) i)(m, c, c9, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto a
y:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(bI)), 448, 8)))
	bJ = *I(p.Add(a, u(c)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 32, 4)))
	bL = m.T0[bK].(func(*base.Module, i, j, i) i)(m, c, c8, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto a
x:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 440, 8)))
	bE = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 32, 4)))
	bG = m.T0[bF].(func(*base.Module, i, j, i) i)(m, c, c7, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto a
w:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(by)), 432, 8)))
	bz = *I(p.Add(a, u(c)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 32, 4)))
	bB = m.T0[bA].(func(*base.Module, i, j, i) i)(m, c, c6, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto a
v:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 424, 8)))
	bu = *I(p.Add(a, u(c)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 32, 4)))
	bw = m.T0[bv].(func(*base.Module, i, j, i) i)(m, c, c5, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	goto a
u:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 416, 8)))
	bp = *I(p.Add(a, u(c)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	br = m.T0[bq].(func(*base.Module, i, j, i) i)(m, c, c4, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
t:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 408, 8)))
	bk = *I(p.Add(a, u(c)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 4)))
	bm = m.T0[bl].(func(*base.Module, i, j, i) i)(m, c, c3, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto a
s:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 400, 8)))
	bf = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	bh = m.T0[bg].(func(*base.Module, i, j, i) i)(m, c, c2, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto a
r:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 392, 8)))
	ba = *I(p.Add(a, u(c)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 32, 4)))
	bc = m.T0[bb].(func(*base.Module, i, j, i) i)(m, c, c1, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto a
q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 384, 8)))
	a5 = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, j, i) i)(m, c, c0, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
p:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 376, 8)))
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, c, cZ, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
o:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 368, 8)))
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 32, 4)))
	aX = m.T0[aW].(func(*base.Module, i, j, i) i)(m, c, cY, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto a
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 360, 8)))
	aQ = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 32, 4)))
	aS = m.T0[aR].(func(*base.Module, i, j, i) i)(m, c, cX, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto a
m:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 352, 8)))
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	aN = m.T0[aM].(func(*base.Module, i, j, i) i)(m, c, cW, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
l:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 344, 8)))
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, j, i) i)(m, c, cV, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
k:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 336, 8)))
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, j, i) i)(m, c, cU, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 328, 1))))
	if au != 0 {
		goto M
	}
	e = 2
N:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch av + -1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
	case 7:
		goto S
	}
c:
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 324, 4)))
	if w == 0 {
		goto T
	}
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i) i)(m, c, t+68, w, 16044356)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, c, s, ac, 16044356)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto a
	}
b:
	return 0
T:
	x = 0
	y = *I(p.Add(a, v(u(c))+12))
	if y == x {
		goto U
	}
	z = y + x
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	an = al | am
	*B(p.Add(a, u(z))) = b(an)
V:
	goto a
U:
	ao = i(*B(p.Add(a, v(u(c))+16)))
	if ao != 1 {
		goto W
	}
	ap = 1
	*B(p.Add(a, v(u(c))+17)) = b(ap)
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+384)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = as
W:
	goto V
M:
	e = 1
	goto N
S:
	az = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = e
	goto c
R:
	ay = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = u(e)
	goto c
Q:
	k = *I(p.Add(a, v(u(c))+4))
	cS = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(cS)
	cT = j(v(e) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(cT)
	*B(p.Add(a, u(k))) = b(e)
	goto c
P:
	ax = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))) = h(e)
	goto c
O:
	aw = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(e)
	goto c
L:
	A = 0
	C = *I(p.Add(a, v(u(c))+12))
	if C == A {
		goto X
	}
	D = C + A
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	cA = cy | cz
	*B(p.Add(a, u(D))) = b(cA)
Y:
	goto a
X:
	cB = i(*B(p.Add(a, v(u(c))+16)))
	if cB != 1 {
		goto Z
	}
	cC = 1
	*B(p.Add(a, v(u(c))+17)) = b(cC)
	cD = m.G1
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD+384)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cF
Z:
	goto Y
K:
	E = 0
	F = *I(p.Add(a, v(u(c))+12))
	if F == E {
		goto aa
	}
	G = F + E
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	cM = cK | cL
	*B(p.Add(a, u(G))) = b(cM)
ab:
	goto a
aa:
	cN = i(*B(p.Add(a, v(u(c))+16)))
	if cN != 1 {
		goto ac
	}
	cO = 1
	*B(p.Add(a, v(u(c))+17)) = b(cO)
	cP = m.G1
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+384)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cR
ac:
	goto ab
}
func Fn63582(m *base.Module, l0 int32, l1 int32) {
	var f u
	a := m.M
	var R, aT, b0, b1, b2, b3, aU, b4, aV, b5, b6, b7, b8, n, o, h j
	var q, aW, S, b9, T, V, W, X, aX, aY, aZ, Y, r, Z, aa, a0 j
	var ab, ca, ac, ad, ae, af, a1, a2, a3, ag, ah, s, ai, a4, aj, cb j
	var ak, al, am, an, a5, a6, a7, ao, t, ap, aq, a8, ar, cc, as, at j
	var au, av, a9, ba, bb, aw, ax, ay, az, bc, cd, ce, cf, cg, bd, ch j
	var be, bf, ci, cj, ck, cl, bg, cm, bh, bi, cn, co, cp, cq, bj, cr j
	var bk, bl, cs, ct, cu, cv, bm, cw, bn, cx, cy, cz, cA, w, aA, aB j
	var x, bo, aC, cB, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bp, bq, y j
	var br, cC, z j
	var cD, c, bs, k, cE, bt, bu, A, bv, bw, C, bx, by, l, bz, aM i
	var cF, bA, bB, bC, g, bD, D, E, cG, cH, bE, F, aN, bF, G, cI i
	var H, cJ, cK, bG, bH, bI, cL, cM, bJ, aO, K, cN, cO, bK, bL, bM i
	var bN, cP, bO, aP, d, cQ, e, cR, cS, L, N, bP, aQ, bQ, O, cT i
	var P, cU, cV, bR, bS, bT, cW, cX, bU, aR, Q, cY, cZ, bV, bW, bX i
	var bY, c0, bZ, aS, c1 i
	_, _ = cJ, cU
	R = 0
	cD = m.G0
	c = cD - 48
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = R
	*J(p.Add(a, v(u(c))+24)) = -1
	bs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	k = l0 + 24
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(cE)
	bt = l0 + 28
	bu = l1 + 12
	if bt == bu {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	if 191 < u(A+-1) {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4))) = A
	if A == 0 {
		goto a
	}
	base.MemoryCopy(m, bt, bu, A)
a:
	bv = l0 + 224
	bw = l1 + 208
	if bv == bw {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	if 191 < u(C+-1) {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 392, 4))) = C
	if C == 0 {
		goto b
	}
	base.MemoryCopy(m, bv, bw, C)
b:
	bx = c + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if u(by) < 65 {
		goto w
	}
	l = 0
x:
	if l == 0 {
		goto y
	}
	bz = l
	aM = l1 + 420
z:
	cF = 0
	bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aM, i(0), 4)))))
	if bA == cF {
		goto A
	}
	Fn61955(m, bA+200, bx)
	a = m.M
A:
	bB = bz + -1
	if bB != 0 {
		bz = bB
		aM = aM + 4
		goto z
	}
y:
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(676), 4)))))
	if bC == 0 {
		goto B
	}
	Fn61955(m, bC+200, bx)
	a = m.M
B:
	g = c + 8
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(416), 4)))))
	if bD == 0 {
		goto C
	}
	D = 32
D:
	E = bD + D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(E+-24)), 0, 8)))
	if aT == 0 {
		goto g
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = b0 + aT
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(E+-16)), 0, 8)))
	*J(p.Add(a, v(u(g))+8)) = b1 + b2
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(E+-8)), 0, 8)))
	if v(b3) <= v(aU) {
		goto E
	}
	*J(p.Add(a, v(u(g))+16)) = aU
E:
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if v(aV) <= v(b4) {
		goto g
	}
	*J(p.Add(a, v(u(g))+24)) = aV
g:
	if u(D+-32) < 288 {
		D = D + 32
		goto D
	}
C:
	if bs&3 != 2 {
		goto c
	}
	cG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if bs != cG {
		goto c
	}
	cH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(412), 4)))))
	if cH < 1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	bE = 18565084
	*I(p.Add(a, u(c))) = bE
	F = c + 4
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if 1048575 < u(aN) {
		goto d
	}
	bF = aN & 1023
	G = i(u(aN) >> 10)
F:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	cI = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18565232+G<<2, i(0), 4)))))
	if H == cI {
		goto d
	}
	cJ = 68
	cK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(68), 4)))))
	bG = 9216
	bH = bF * bG
	bI = cK + bH
	cL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(68), 4)))))
	cM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(72), 4)))))
	bJ = cL + cM*bG
	if u(bJ) <= u(bI) {
		goto i
	}
	aO = bH
	K = bI
G:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	cN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K+8, i(0), 4)))))
	if cN&3 != 2 {
		goto H
	}
	cO = base.I32_div_s(aO, i(9216))
	bK = cO + G<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = bK
	bO = bK + 1
	aP = K
I:
	*I(p.Add(a, u(F))) = bO
	if aP == 0 {
		goto h
	}
	d = aP
J:
	f++
	if f&511 == 0 {
		base.SpinRelax()
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if cQ != l1 {
		goto K
	}
	if l == 0 {
		goto L
	}
	b5 = *J(p.Add(a, v(u(c))+16))
	b6 = *J(p.Add(a, v(u(c))+32))
	b7 = *J(p.Add(a, v(u(c))+24))
	b8 = *J(p.Add(a, v(u(c))+8))
	e = d + 168
	n = b5
	o = b6
	h = b7
	q = b8
M:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-128)), 0, 1))))
	if cR != 1 {
		aw = n
		ax = o
		ay = h
		az = q
		goto j
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(e+-120)), 0, 8)))
	if aW == 0 {
		aX = n
		aY = h
		aZ = q
		goto k
	}
	S = aW + q
	*J(p.Add(a, v(u(c))+8)) = S
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+-112)), 0, 8)))
	T = b9 + n
	*J(p.Add(a, v(u(c))+16)) = T
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e+-104)), 0, 8)))
	if v(h) <= v(V) {
		W = h
		goto N
	}
	*J(p.Add(a, v(u(c))+24)) = V
	W = V
N:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e+-96)), 0, 8)))
	if v(X) <= v(o) {
		aX = T
		aY = W
		aZ = S
		goto k
	}
	*J(p.Add(a, v(u(c))+32)) = X
	Y = T
	r = W
	Z = S
	aa = X
O:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(e+-88)), 0, 8)))
	if a0 == 0 {
		a1 = Y
		a2 = r
		a3 = Z
		goto l
	}
	ab = a0 + Z
	*J(p.Add(a, v(u(c))+8)) = ab
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(e+-80)), 0, 8)))
	ac = ca + Y
	*J(p.Add(a, v(u(c))+16)) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e+-72)), 0, 8)))
	if v(r) <= v(ad) {
		ae = r
		goto P
	}
	*J(p.Add(a, v(u(c))+24)) = ad
	ae = ad
P:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(e+-64)), 0, 8)))
	if v(af) <= v(aa) {
		a1 = ac
		a2 = ae
		a3 = ab
		goto l
	}
	*J(p.Add(a, v(u(c))+32)) = af
	ag = ac
	ah = af
	s = ae
	ai = ab
Q:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+-56)), 0, 8)))
	if a4 == 0 {
		a5 = ag
		a6 = s
		a7 = ai
		goto m
	}
	aj = a4 + ai
	*J(p.Add(a, v(u(c))+8)) = aj
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e+-48)), 0, 8)))
	ak = cb + ag
	*J(p.Add(a, v(u(c))+16)) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e+-40)), 0, 8)))
	if v(s) <= v(al) {
		am = s
		goto R
	}
	*J(p.Add(a, v(u(c))+24)) = al
	am = al
R:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e+-32)), 0, 8)))
	if v(an) <= v(ah) {
		a5 = ak
		a6 = am
		a7 = aj
		goto m
	}
	*J(p.Add(a, v(u(c))+32)) = an
	ao = ak
	t = am
	ap = aj
	aq = an
S:
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8)))
	if a8 == 0 {
		a9 = ao
		ba = t
		bb = ap
		goto n
	}
	ar = a8 + ap
	*J(p.Add(a, v(u(c))+8)) = ar
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
	as = cc + ao
	*J(p.Add(a, v(u(c))+16)) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	if v(t) <= v(at) {
		au = t
		goto T
	}
	*J(p.Add(a, v(u(c))+24)) = at
	au = at
T:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if v(av) <= v(aq) {
		a9 = as
		ba = au
		bb = ar
		goto n
	}
	*J(p.Add(a, v(u(c))+32)) = av
	aw = as
	ax = av
	ay = au
	az = ar
j:
	if u(e+8) < u(d+l*136+40) {
		e = e + 136
		n = aw
		o = ax
		h = ay
		q = az
		goto M
	}
L:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8744, 1))))
	if cS != 1 {
		goto e
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8752, 8)))
	if bc == 0 {
		goto o
	}
	cd = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = cd + bc
	ce = *J(p.Add(a, v(u(c))+16))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8760, 8)))
	*J(p.Add(a, v(u(c))+16)) = ce + cf
	cg = *J(p.Add(a, v(u(c))+24))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8768, 8)))
	if v(cg) <= v(bd) {
		goto U
	}
	*J(p.Add(a, v(u(c))+24)) = bd
U:
	ch = *J(p.Add(a, v(u(c))+32))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8776, 8)))
	if v(be) <= v(ch) {
		goto o
	}
	*J(p.Add(a, v(u(c))+32)) = be
o:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8784, 8)))
	if bf == 0 {
		goto p
	}
	ci = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = ci + bf
	cj = *J(p.Add(a, v(u(c))+16))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8792, 8)))
	*J(p.Add(a, v(u(c))+16)) = cj + ck
	cl = *J(p.Add(a, v(u(c))+24))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8800, 8)))
	if v(cl) <= v(bg) {
		goto V
	}
	*J(p.Add(a, v(u(c))+24)) = bg
V:
	cm = *J(p.Add(a, v(u(c))+32))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8808, 8)))
	if v(bh) <= v(cm) {
		goto p
	}
	*J(p.Add(a, v(u(c))+32)) = bh
p:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8816, 8)))
	if bi == 0 {
		goto q
	}
	cn = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = cn + bi
	co = *J(p.Add(a, v(u(c))+16))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8824, 8)))
	*J(p.Add(a, v(u(c))+16)) = co + cp
	cq = *J(p.Add(a, v(u(c))+24))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8832, 8)))
	if v(cq) <= v(bj) {
		goto W
	}
	*J(p.Add(a, v(u(c))+24)) = bj
W:
	cr = *J(p.Add(a, v(u(c))+32))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8840, 8)))
	if v(bk) <= v(cr) {
		goto q
	}
	*J(p.Add(a, v(u(c))+32)) = bk
q:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8848, 8)))
	if bl == 0 {
		goto e
	}
	cs = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = cs + bl
	ct = *J(p.Add(a, v(u(c))+16))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8856, 8)))
	*J(p.Add(a, v(u(c))+16)) = ct + cu
	cv = *J(p.Add(a, v(u(c))+24))
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8864, 8)))
	if v(cv) <= v(bm) {
		goto X
	}
	*J(p.Add(a, v(u(c))+24)) = bm
X:
	cw = *J(p.Add(a, v(u(c))+32))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8872, 8)))
	if v(bn) <= v(cw) {
		goto e
	}
	*J(p.Add(a, v(u(c))+32)) = bn
e:
	cx = *J(p.Add(a, v(u(c))+32))
	cy = *J(p.Add(a, v(u(c))+24))
	cz = *J(p.Add(a, v(u(c))+16))
	cA = *J(p.Add(a, v(u(c))+8))
	L = 8904
	w = cx
	aA = cA
	aB = cz
	x = cy
Y:
	N = d + L
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(N+-24)), 0, 8)))
	if bo == 0 {
		aH = w
		aI = aA
		aJ = aB
		aK = x
		goto r
	}
	aC = bo + aA
	*J(p.Add(a, v(u(c))+8)) = aC
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(N+-16)), 0, 8)))
	aD = cB + aB
	*J(p.Add(a, v(u(c))+16)) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(N+-8)), 0, 8)))
	if v(x) <= v(aE) {
		aF = x
		goto Z
	}
	*J(p.Add(a, v(u(c))+24)) = aE
	aF = aE
Z:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	if v(aG) <= v(w) {
		aH = w
		aI = aC
		aJ = aD
		aK = aF
		goto r
	}
	*J(p.Add(a, v(u(c))+32)) = aG
	aH = aG
	aI = aC
	aJ = aD
	aK = aF
r:
	if u(L+-8904) < 288 {
		L = L + 32
		w = aH
		aA = aI
		aB = aJ
		x = aK
		goto Y
	}
K:
	bP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, u(F)))
	if 1048575 < u(aQ) {
		goto f
	}
	bQ = aQ & 1023
	O = i(u(aQ) >> 10)
aa:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	cT = 0
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bP+148+O<<2, i(0), 4)))))
	if P == cT {
		goto f
	}
	cU = 68
	cV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(68), 4)))))
	bR = 9216
	bS = bQ * bR
	bT = cV + bS
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(68), 4)))))
	cX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(72), 4)))))
	bU = cW + cX*bR
	if u(bU) <= u(bT) {
		goto s
	}
	aR = bS
	Q = bT
ab:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	cY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+8, i(0), 4)))))
	if cY&3 != 2 {
		goto ac
	}
	cZ = base.I32_div_s(aR, i(9216))
	bV = cZ + O<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = bV
	bZ = bV + 1
	aS = Q
ad:
	*I(p.Add(a, u(F))) = bZ
	if aS != 0 {
		d = aS
		goto J
	}
h:
	aL = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = aL
	if aL == 0 {
		goto t
	}
	bp = *J(p.Add(a, v(u(c))+24))
	bq = *J(p.Add(a, v(u(c))+32))
	if v(bq) < v(bp) {
		goto t
	}
	c1 = *I(p.Add(a, v(u(l0))+12))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 8))) = y * bq
	*J(p.Add(a, v(u(l0))+440)) = y * bp
	br = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+432)) = y * br
	cC = base.I64_div_u_s(br, aL)
	*J(p.Add(a, v(u(l0))+448)) = y * cC
c:
	m.G0 = c + 48
	return
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4))) = 0
	goto a
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 392, 4))) = 0
	goto b
w:
	l = by
	goto x
d:
	cP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bE, i(8), 4)))))
	bO = cP
	aP = 0
	goto I
i:
	bN = G + 1
	if bN != 1024 {
		bF = 0
		G = bN
		goto F
	}
	goto d
H:
	bL = 9216
	bM = K + bL
	if u(bM) < u(bJ) {
		aO = aO + bL
		K = bM
		goto G
	}
	goto i
k:
	Y = aX
	r = aY
	Z = aZ
	aa = o
	goto O
l:
	ag = a1
	ah = aa
	s = a2
	ai = a3
	goto Q
m:
	ao = a5
	t = a6
	ap = a7
	aq = ah
	goto S
n:
	aw = a9
	ax = aq
	ay = ba
	az = bb
	goto j
f:
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bP, i(8), 4)))))
	bZ = c0
	aS = 0
	goto ad
s:
	bY = O + 1
	if bY != 1024 {
		bQ = 0
		O = bY
		goto aa
	}
	goto f
ac:
	bW = 9216
	bX = Q + bW
	if u(bX) < u(bU) {
		aR = aR + bW
		Q = bX
		goto ab
	}
	goto s
t:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = z
	goto c
}
func Fn65854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, w, d, c, bh, aj, N, ak, bi, al, am, an, O, x, y, bj i
	var z, l, A, ao, ap, aq, bk, bl, ar, P, as, at, au, Q, av, aw i
	var bm, bn, R, S, e, ax, ay, az, aA, aB, aC, T, bo, bp, C, aD i
	var bq, aE, D, U, V, br, bs, n, aF, aG, bt, bu, aH, W, aI, aJ i
	var aK, X, aL, aM, aN, bv, bw, bx, o, aO, by, aP, E, F, Y, aQ i
	var bz, aR, aS, Z, aT, aU, q, aa, aV, aW, aX, G, ab, r, aY, aZ i
	var ac, a0, a1, a2, a3, a4, ad, f, ae, af, bA, bB, a5, a6, K, a7 i
	var ag, a8, a9, ba, g, s, bC, bD, bb, h, ah, bE, bF, bc, k, L i
	var bd, ai i
	var be, t, bf j
	bg = m.G0
	w = bg - 256
	m.G0 = w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aj = i(1) << (uint(bh) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(aj) < u(c-N) {
		goto g
	}
	ak = N
h:
	bi = *I(p.Add(a, v(u(l0))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	am = 5
	if u(al) < u(am) {
		goto i
	}
	an = am
j:
	be = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	x = *I(p.Add(a, v(u(l0))+40))
	y = *I(p.Add(a, v(u(l0))+92))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bj != 0 {
		goto k
	}
	z = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	D = l
	U = x
	V = y
b:
	if u(c) <= u(D) {
		goto m
	}
	br = *I(p.Add(a, v(u(l0))+4))
	bs = *I(p.Add(a, v(u(l0))+36))
	n = D
n:
	aF = z + n&7<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(br+8+n)), 0, 4)))
	bu = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(aF))) = i(u(bt*-1640531535^bu) >> (uint(24-bs) % 32))
	aH = i(u(aG)>>3) & 536870880
	W = U + aH
	aI = 31
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if aJ&aI == 1 {
		goto o
	}
	aK = 0
p:
	X = aK + (aJ+-1)&31
	*B(p.Add(a, u(W))) = b(X)
	*B(p.Add(a, base.MemoryEA(m, v(u(W+X)), 0, 1))) = b(aG)
	aL = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V+aH<<(uint(aL)%32)+X<<(uint(aL)%32))), 0, 4))) = n
	aM = n + 1
	if u(aM) < u(c) {
		n = aM
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aN = z + c&7<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(aN))) = i(u(bw*-1640531535^base.I32_wrap_i64(be)) >> (uint(24-O) % 32))
	o = bv
q:
	if bi != 0 {
		goto r
	}
	aO = ak
s:
	by = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = by + o
	aP = i(u(o)>>3) & 536870880
	E = x + aP
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Y = 36
	aQ = 0
t:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(E+Y+-8)), 0, 4)))
	aR = bz ^ o&255*16843009
	aS = -2139062144
	Z = aQ<<4 | i(u((aR|aS+-16843009|aR)&aS*2113665)>>28)
	aT = Y + -4
	if 7 < u(aT) {
		Y = aT
		aQ = Z
		goto t
	}
	aU = y + aP<<2
	if Z == -1 {
		r = 0
		goto a
	}
	t = base.I64_extend_i32_u(base.I32_rotr(Z^-1, F))
	q = 0
	aa = i(1) << (uint(an) % 32)
u:
	if t == 0 {
		goto v
	}
	aV = base.I32_ctz(base.I32_wrap_i64(t))
w:
	aW = (aV + F) & 31
	if aW == 0 {
		G = q
		ab = aa
		goto x
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aU+aW<<2)), 0, 4)))
	if u(aX) < u(aO) {
		r = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))) = aX
	G = q + 1
	ab = aa + -1
x:
	bf = (t + -1) & t
	if bf == 0 {
		r = G
		goto a
	}
	if ab != 0 {
		t = bf
		q = G
		aa = ab
		goto u
	}
	r = G
a:
	aY = 31
	if F&aY == 1 {
		goto y
	}
	aZ = 0
z:
	ac = aZ + (F+-1)&31
	*B(p.Add(a, u(E))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(E+ac)), 0, 1))) = b(o)
	a0 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a0 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+ac<<2)), 0, 4))) = a0
	if r != 0 {
		goto A
	}
	ai = 3
c:
	m.G0 = w + 256
	return ai
g:
	ak = c - aj
	goto h
i:
	an = al
	goto j
k:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = c
	o = i(u(bx*-1640531535^base.I32_wrap_i64(be)) >> (uint(24-O) % 32))
	goto q
l:
	if 4294967199 < u(l) {
		R = x
		S = y
		goto B
	}
	A = 0
C:
	ao = l + A
	ap = z + ao&7<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+l+A)), 0, 4)))
	bl = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(ap))) = i(u(bk*-1640531535^bl) >> (uint(24-O) % 32))
	ar = i(u(aq)>>3) & 536870880
	P = x + ar
	as = 31
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if at&as == 1 {
		goto D
	}
	au = 0
E:
	Q = au + (at+-1)&31
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(aq)
	av = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+ar<<(uint(av)%32)+Q<<(uint(av)%32))), 0, 4))) = ao
	aw = A + 1
	if aw != 96 {
		A = aw
		goto C
	}
	bm = *I(p.Add(a, v(u(l0))+40))
	bn = *I(p.Add(a, v(u(l0))+92))
	R = bm
	S = bn
B:
	e = c + -32
	ax = 1
	ay = l1 + ax
	az = d + e
	aA = ay - az + ax
	aB = 8
	if u(aA) < u(aB) {
		goto F
	}
	aC = aB
G:
	if u(ay) < u(az) {
		goto H
	}
	T = aC
I:
	if u(e+T) <= u(e) {
		D = e
		U = R
		V = S
		goto b
	}
	bo = *I(p.Add(a, v(u(l0))+36))
	bp = *I(p.Add(a, v(u(l0))+80))
	C = e
	aD = T
J:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+C&7<<2)), 0, 4))) = i(u(bq*-1640531535^bp) >> (uint(24-bo) % 32))
	aE = aD + -1
	if aE != 0 {
		C = C + 1
		aD = aE
		goto J
	}
	D = e
	U = R
	V = S
	goto b
D:
	au = as
	goto E
F:
	aC = aA
	goto G
H:
	T = 0
	goto I
o:
	aK = aI
	goto p
r:
	aO = N
	goto s
v:
	aV = 0
	goto w
y:
	aZ = aY
	goto z
A:
	a1 = -3
	a2 = 4
	a3 = 3
	a4 = l2 + a1
	ad = 0
	f = a3
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w+ad<<2)), 0, 4)))
	af = d + ae
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(af+f+-3)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a1+f)), 0, 4)))
	if bA != bB {
		L = f
		goto d
	}
	if u(l1) < u(a4) {
		goto L
	}
	g = l1
	s = af
M:
	if u(l2+-1) <= u(g) {
		h = g
		ah = s
		goto e
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bC != bD {
		h = g
		ah = s
		goto e
	}
	bb = 2
	h = g + bb
	ah = s + bb
e:
	if u(l2) <= u(h) {
		bc = h
		goto N
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bc = h + base.B2i32(bE == bF)
N:
	k = bc - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a3 - ae
	if l1+k == l2 {
		ai = k
		goto c
	}
	L = k
d:
	bd = ad + 1
	if bd != r {
		ad = bd
		f = L
		goto K
	}
	ai = L
	goto c
L:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a5 != a6 {
		goto O
	}
	K = 0
P:
	a7 = d + a2 + ae + K
	ag = l1 + a2 + K
	if u(a4) <= u(ag) {
		g = ag
		s = a7
		goto M
	}
	a8 = K + 4
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if a9 == ba {
		K = a8
		goto P
	}
	k = i(u(base.I32_ctz(ba^a9))>>3) + a8
	goto f
O:
	k = i(u(base.I32_ctz(a6^a5)) >> 3)
	goto f
}
