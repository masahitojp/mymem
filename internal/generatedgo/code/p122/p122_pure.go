package p122

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p121"
	"sync/atomic"
	p "unsafe"
)

func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, a3, b, a4, a5, a6, a7, a8, K, a9, ai, aj, ak, L, ba, bb i
	var N, al, O, bc, bd, P, be, s, bf, bg, am, an, bh, bi, bj, t i
	var ao, ap, bk, w, bl, bm, bn, aq, ar, as, at, bo, au, bp, C, bq i
	var br, Q, bs, R, av, bt, bu, bv, S, bw, bx, by, aw, T, bz, bA i
	var bB, ax, bC, ay, bD, U, c, d, f, e, V, az, bE, bF, D, aA i
	var aB, aC, aD, W, bG, bH, E, aE, X, bI, bJ, bK, aF, bL, o, aG i
	var bM, bN, bO, aH, bP, bQ, bR, bS, bT, aI, bU, aJ, bV, bW, bX, bY i
	var bZ, b0, aK, b1, aL, Y, b2, b3, b4, aM, Z, aa, b5, ab, aN, b6 i
	var aO, aP, b7, b8, b9, ac, aQ, aR, aS, ad, ca, cb, cc, aT, cd, aU i
	var ce, cf, cg, aV, ch, ci, cj, F, aW, q, ae, af, ag, ck, cl, l i
	var aX, cm, cn, aY, co, cp, cq, aZ, cr, cs, ct, cu, cv, a0, cw, cx i
	var cy, cz, a1, a2, r, cA, cB, x, y, z, A, cC, cD, cE, ah, cF i
	var g, k, cG, cH, n i
	var cI j
	G = 0
	a3 = m.G0
	b = a3 - 48
	m.G0 = b
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 2))) = h(G)
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))) = h(G)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if a4 == G {
		goto o
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if a5&2 == 0 {
		n = 1
		goto c
	}
o:
	a6 = *I(p.Add(a, v(u(l0))+916))
	if a6 == 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 523925, 850, 388080)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	K = 0
	Fn863(m, l0, 80, 786691, K, K)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = K
c:
	m.G0 = b + 48
	return n
p:
	ai = b + 28
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(ak) < 2 {
		O = aj
		goto g
	}
	L = *I(p.Add(a, u(l1)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))))
	N = ba<<8 | bb
	if ak+-2 != N {
		O = aj
		goto g
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	al = L + 2
	*I(p.Add(a, u(l1))) = al + N
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = N
	*I(p.Add(a, u(ai))) = al
	O = 1
g:
	if O != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 523925, 855, 388080)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 50, 159, P, P)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		n = P
		goto c
	}
a:
	return 0
q:
	s = b + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 18, 2))))
	switch bg & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if am != 0 {
		goto u
	}
	an = *I(p.Add(a, v(u(l0))+4))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = bh
	bi = *I(p.Add(a, v(u(an))+388))
	t = bi
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = t
	ao = b + 20
	ap = b + 12
	bk = m.G0
	w = bk - 16
	m.G0 = w
	bl = *I(p.Add(a, v(u(l0))+1768))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 18, 1))))
	if bm&3 == 0 {
		goto v
	}
	Fn498(m, l0, w+12, w+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 1
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if bn == 2 {
		goto w
	}
	aq = 9370452
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = aq
y:
	m.G0 = w + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2136, 4)))
	if C != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 523925, 872, 388080)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 109, 209, Q, Q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = Q
	goto c
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9370446
	t = 1
	goto f
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9370444
	t = 1
	goto f
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9370444
	t = 2
	goto f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = am
	bj = *I(p.Add(a, v(u(l0))+2128))
	t = bj
	goto f
v:
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if as != 0 {
		goto A
	}
	at = ar + 408
B:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bo
	if as != 0 {
		goto C
	}
	au = ar + 404
D:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bp
	goto y
w:
	aq = 9370448
	goto x
A:
	at = l0 + 2156
	goto B
C:
	au = l0 + 2152
	goto D
z:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2140, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	bt = i(*H(p.Add(a, v(u(l0))+914)))
	if bt == 0 {
		goto h
	}
	if av != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 523925, 882, 388080)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 47, 108, S, S)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	n = S
	goto c
h:
	bx = *I(p.Add(a, v(u(b))+16))
	by = *I(p.Add(a, v(u(b))+24))
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = aw
	T = Fn3730(m, 64, 523925, 663)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if T != 0 {
		goto E
	}
	Fn2571(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn2573(m, 523925, 665, 147696)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ax = 0
	Fn863(m, l0, 80, 786691, ax, ax)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = aw
	k = 0
b:
	Fn3734(m, k, 523925, 773)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn3734(m, g, 523925, 774)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	n = 0
	goto c
E:
	ay = Fn3730(m, 256, 523925, 668)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ay == 0 {
		goto F
	}
	U = av
	c = ay
	d = T
	f = 0
	e = 32
G:
	switch U {
	case 0:
		goto H
	case 1:
		goto i
	default:
	}
	*I(p.Add(a, v(u(b))+32)) = U + -2
	V = *I(p.Add(a, v(u(b))+28))
	az = 2
	*I(p.Add(a, v(u(b))+28)) = V + az
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	D = b + 28
	aA = b + 40
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if u(aC) < u(az) {
		X = aB
		goto j
	}
	aD = aC + -2
	W = *I(p.Add(a, u(D)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	E = bG<<8 | bH
	if u(aD) < u(E) {
		X = aB
		goto j
	}
	*I(p.Add(a, v(u(D))+4)) = aD - E
	aE = W + 2
	*I(p.Add(a, u(D))) = aE + E
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = E
	*I(p.Add(a, u(aA))) = aE
	X = 1
j:
	if X == 0 {
		goto i
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if bI != 0 {
		goto I
	}
i:
	Fn2571(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn2573(m, 523925, 679, 147696)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = 0
	Fn863(m, l0, 50, 159, aF, aF)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = c
	k = d
	goto b
F:
	Fn2571(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn2573(m, 523925, 670, 147696)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ah = 0
	Fn863(m, l0, 80, 786691, ah, ah)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g = ah
	k = T
	goto b
e:
	cC = *I(p.Add(a, v(u(b))+32))
	U = cC
	c = x
	d = y
	f = z
	e = A
	goto G
d:
	Fn3734(m, d, 523925, 1008)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn3734(m, c, 523925, 1009)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	n = r
	goto c
H:
	ci = *I(p.Add(a, v(u(b))+16))
	cj = *I(p.Add(a, v(u(b))+24))
	F = 1
	aW = 0
	q = cj
	ae = ci
	af = aW
	ag = aW
J:
	ck = *I(p.Add(a, v(u(b))+12))
	if u(ck) <= u(af) {
		r = F
		goto d
	}
	cl = *I(p.Add(a, v(u(b))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(cl+ag)), 0, 4)))
	aX = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = aX
	*I(p.Add(a, v(u(b))+36)) = aX
	if u(l) <= u(ae) {
		goto K
	}
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 523925, 929, 388080)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aY = 0
	Fn863(m, l0, 80, 786691, aY, aY)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
k:
	r = 0
	goto d
I:
	o = bE<<8 | bF
	aG = i(*H(p.Add(a, v(u(l0))+914)))
	if aG == 0 {
		goto l
	}
	if o != aG {
		goto L
	}
	bM = *I(p.Add(a, v(u(b))+32))
	if bM == 0 {
		goto l
	}
L:
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 523925, 690, 147696)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = 0
	Fn863(m, l0, 47, 108, aH, aH)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	g = c
	k = d
	goto b
l:
	bQ = Fn965(m, l0, o, R, C, 0, b+36)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto M
	}
	Fn2571(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn2573(m, 523925, 703, 147696)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aI = 0
	Fn863(m, l0, 47, 108, aI, aI)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = c
	k = d
	goto b
M:
	aJ = i(*H(p.Add(a, v(u(l0))+914)))
	if aJ == 0 {
		goto N
	}
	bV = Fn826(m, l0, aJ, b+40)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		g = c
		k = d
		goto b
	}
	r = 1
	goto d
N:
	bX = Fn965(m, l0, o, by, bx, 1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		x = c
		y = d
		z = f
		A = e
		goto e
	}
	bZ = Fn502(m, l0, o, 131076)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		x = c
		y = d
		z = f
		A = e
		goto e
	}
	aK = 772
	b1 = *I(p.Add(a, v(u(l0))+4))
	aL = Fn495(m, b1, o)
	a = m.M
	if aL != 0 {
		goto O
	}
	aQ = 0
P:
	if aQ == 0 {
		x = c
		y = d
		z = f
		A = e
		goto e
	}
	aR = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(d+f<<(uint(aR)%32))), 0, 2))) = h(o)
	cI = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f<<3)), 0, 8))) = cI
	aS = f + aR
	if aS != e {
		x = c
		y = d
		z = aS
		A = e
		goto e
	}
	ad = Fn3733(m, d, e<<1+64, 523925, 749)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if ad != 0 {
		goto Q
	}
	Fn2571(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2573(m, 523925, 752, 147696)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aT = 0
	Fn863(m, l0, 80, 786691, aT, aT)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = c
	k = d
	goto b
O:
	Y = 0
	b2 = *I(p.Add(a, v(u(l0))+12))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 116, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 40, 4)))
	aM = aL + b4&8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	if Z < Y {
		ac = Y
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	if aa < 0 {
		ac = Y
		goto m
	}
	if aa != 0 {
		goto R
	}
	ab = 1
S:
	if Z == 0 {
		aP = ab
		goto T
	}
	aN = 0
	b6 = Fn934(m, l0, aK, Z)
	a = m.M
	if b6 < aN {
		goto U
	}
	aO = ab
V:
	aP = aO
T:
	b7 = *I(p.Add(a, v(u(l0))+12))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 116, 4)))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 40, 1))))
	if b9&8 == 0 {
	}
	ac = 1 & aP
m:
	aQ = ac
	goto P
R:
	b5 = Fn934(m, l0, aK, aa)
	a = m.M
	ab = base.B2i32(b5 < 1)
	goto S
U:
	aO = aN
	goto V
Q:
	aU = Fn3733(m, c, e<<3+256, 523925, 758)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aU != 0 {
		goto W
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 523925, 760, 147696)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aV = 0
	Fn863(m, l0, 80, 786691, aV, aV)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = c
	k = ad
	goto b
W:
	x = aU
	y = ad
	z = e
	A = e + 32
	goto e
K:
	cp = i(*B(p.Add(a, v(u(l0))+1986)))
	if cp&64 == 0 {
		goto X
	}
	Fn827(m, l0, q, l, d, f, b+40, b+36, b+10)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aZ = i(*H(p.Add(a, v(u(b))+10)))
	if aZ == 0 {
		goto Y
	}
	cr = *I(p.Add(a, v(u(b))+36))
	cs = Fn826(m, l0, aZ, c+cr<<3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		r = F
		goto d
	}
	goto k
n:
	a1 = i(*H(p.Add(a, v(u(b))+10)))
	if a1 == 0 {
		goto Z
	}
	*H(p.Add(a, v(u(l0))+920)) = h(a1)
	r = F
	goto d
X:
	Fn827(m, l0, d, f, q, l, b+40, b+36, b+10)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a0 = i(*H(p.Add(a, v(u(b))+10)))
	if a0 == 0 {
		goto aa
	}
	cw = *I(p.Add(a, v(u(b))+40))
	cx = Fn826(m, l0, a0, c+cw<<3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto k
	}
	r = F
	goto d
Y:
	Fn827(m, l0, q, l, R, C, b+40, b+36, b+10)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto n
aa:
	Fn827(m, l0, R, C, q, l, b+40, b+36, b+10)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto n
Z:
	a2 = 1
	q = q + l<<(uint(a2)%32)
	ae = ae - l
	af = af + a2
	ag = ag + 4
	goto J
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var af, a4, d, a5, k, a6, y, ag, ah, l, r, z, a7, n, a8, A i
	var ai, a9, L, e, c, ba, bb, aj, bc, C, bd, D, be, o, bf, ak i
	var bg, s, bh, N, al, bi, bj, O, bk, bl, P, bm, bn, Q, am, an i
	var bo, ao, ap, aq, ar, as, at, bp, au, av, R, bq, br, bs, bt, bu i
	var aw, E, ax, bv, S, ay, bw, bx, az, by, bz, t, aA, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, aB, bJ, aC, aD, bK, bL, aE, bM, bN, aF i
	var T, aG, bO, aH, bP, bQ, bR, w, aI, U, F, bS, G, aJ, aK, H i
	var aL, aM, bT, aN, bU, aO, J, V, bV, x, q, f, bW, j, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aP, ca, cb, cc, aQ i
	var cd, ce, cf, aR, cg, aS, ch, aT, ci, cj, ck, cl, cm, cn, W, aU i
	var aV, X, K, g, h, aW, co, aX, cp, Y, aY, aZ, a0, Z, aa, cq i
	var cr, a1, a2, a3, ab, ac, ad, ae, cs, ct, cu i
	_ = bu
	af = 0
	a4 = m.G0
	d = a4 - 208
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = af
	*I(p.Add(a, v(u(d))+8)) = -1
	if l2 != 0 {
		k = af
		goto w
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	k = a5
w:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	y = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if ag != 0 {
		r = l5
		z = ag
		goto f
	}
	if 2047 < u(l4) {
		goto x
	}
	ah = 160
y:
	if l5 != 0 {
		goto z
	}
	l = ah
A:
	if l != 160 {
		goto B
	}
	r = l
	z = 1072115
f:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	n = Fn2612(m, l0, z, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if n != 0 {
		goto C
	}
D:
	A = 0
	ab = A
	ac = A
	ad = A
	ae = A
k:
	Fn1420(m, ab)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn1463(m, ac)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn2603(m, ae)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.G0 = d + 208
	return ad
C:
	ai = Fn2821(m, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if ai < 1 {
		goto g
	}
	if 511 < u(l4) {
		goto E
	}
	*I(p.Add(a, u(l6))) = 131072
g:
	a2 = 0
F:
	a3 = 0
	ab = a3
	ac = a3
	ad = a2
	ae = n
	goto k
B:
	if l == 256 {
		goto G
	}
	if l != 224 {
		goto H
	}
	r = l
	z = 1055631
	goto f
x:
	ah = 256
	goto y
z:
	l = l5
	goto A
G:
	r = l
	z = 1045053
	goto f
H:
	*I(p.Add(a, u(l6))) = 32
	goto D
a:
	return 0
E:
	if r != 0 {
		goto I
	}
	L = ai << 3
J:
	e = i(u(L) >> 3)
	if L&-72 == 160 {
		goto l
	}
	if e == 32 {
		goto l
	}
	*I(p.Add(a, u(l6))) = 32
	goto g
I:
	L = r
	goto J
l:
	if y == 0 {
		goto h
	}
	if u(e) <= u(a6) {
		goto K
	}
	*I(p.Add(a, u(l6))) = 262144
	goto g
h:
	c = Fn1416(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if c == 0 {
		a2 = 0
		goto F
	}
	Fn1421(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = Fn1423(m, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	C = Fn1423(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = Fn1423(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = Fn1423(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = Fn1423(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	s = Fn1423(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	N = (l4 + 63) & -64
	al = N + -1
	bi = Fn1475(m, s, 9391864, al)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto b
	}
	if l2 == 0 {
		goto L
	}
	O = 0
	bk = *I(p.Add(a, u(l1)))
	bl = *I(p.Add(a, v(u(l1))+4))
	if base.B2i32(bk != O) == base.B2i32(bl == O) {
		goto M
	}
	Q = k & 1
m:
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		goto N
	}
	if Q == 0 {
		goto O
	}
N:
	an = 0
	bo = base.I32_div_u_s(al, i(160))
	ao = -1
	ap = N<<2 + ao
	aq = e + ao
	ar = d + 80 + aq
	as = base.B2i32(y != an)
	at = an
P:
	if c != 0 {
		goto Q
	}
	au = 0
R:
	av = as
	R = at
S:
	bq = Fn1683(m, l7, 0, R)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto b
	}
	if av&1 != 0 {
		goto T
	}
	bs = Fn4483(m, au, d+48, e, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs < 1 {
		goto b
	}
T:
	bu = base.B2i32(e == 0)
	if e == 0 {
		goto U
	}
	base.MemoryCopy(m, d+16, d+48, e)
U:
	if e == 0 {
		goto V
	}
	base.MemoryCopy(m, d+144, d+48, e)
V:
	aw = R + 1
	E = aq
W:
	if E < 0 {
		goto X
	}
	ax = d + 16 + E
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	S = bv + 1
	*B(p.Add(a, u(ax))) = b(S)
	if S&255 != S {
		E = E + -1
		goto W
	}
X:
	ay = 0
	bw = Fn2624(m, d+48, e, d+80, ay, n, ay)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	az = 0
	by = Fn2624(m, d+16, e, d+144, az, n, az)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto b
	}
	t = 0
Y:
	if e == t {
		goto Z
	}
	aA = d + 80 + t
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+144+t)), 0, 1))))
	bC = bA ^ bB
	*B(p.Add(a, u(aA))) = b(bC)
	t = t + 1
	goto Y
K:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, d+48, y, e)
	goto h
c:
	if c == 0 {
		goto n
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if aW == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(c))+36)) = aW + -1
ab:
	ab = c
	ac = g
	ad = h
	ae = n
	goto k
d:
	g = 0
	h = K
	goto c
b:
	K = 0
	goto d
i:
	g = X
	h = 0
	goto c
L:
	P = k & 1
	if P == 0 {
		goto o
	}
	if y == 0 {
		goto ac
	}
	bm = *I(p.Add(a, v(u(l1))+24))
	if -1 < bm {
		goto o
	}
ac:
	*I(p.Add(a, u(l6))) = 512
	goto b
M:
	*I(p.Add(a, u(l6))) = 2048
	X = O
	goto i
o:
	if k&2 == 0 {
		Q = P
		goto m
	}
	bn = *I(p.Add(a, v(u(l1))+8))
	if bn != 0 {
		Q = P
		goto m
	}
	*I(p.Add(a, u(l6))) = 1024
	goto b
j:
	aU = 2
	if k&aU != 0 {
		goto ad
	}
	aV = 1
ae:
	g = W
	h = aV
	goto c
p:
	f = Fn1461(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	j = 0
	bX = Fn1464(m, f, q, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		g = f
		h = j
		goto c
	}
	if l2 == 0 {
		goto af
	}
	bZ = Fn1439(m, s, q, 9391864)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		g = f
		h = j
		goto c
	}
	b1 = Fn1434(m, aj, 0, s, x, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		X = f
		goto i
	}
	b3 = Fn3431(m, c, f, C, ak, q, aj, s, d+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		X = f
		goto i
	}
q:
	b8 = Fn1683(m, l7, 3, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		g = f
		h = j
		goto c
	}
	if l2 == 0 {
		W = f
		goto j
	}
	aP = *I(p.Add(a, u(l1)))
	if q == aP {
		goto ag
	}
	Fn1363(m, aP)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn1368(m, q)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = cb
ag:
	aQ = *I(p.Add(a, v(u(l1))+4))
	if x == aQ {
		goto ah
	}
	Fn1363(m, aQ)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn1368(m, x)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = ce
ah:
	aR = *I(p.Add(a, v(u(l1))+8))
	if C == aR {
		aT = C
		goto ai
	}
	Fn1363(m, aR)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aS = Fn1368(m, C)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = aS
	aT = aS
ai:
	ci = *I(p.Add(a, u(l1)))
	if ci == 0 {
		g = f
		h = j
		goto c
	}
	cj = *I(p.Add(a, v(u(l1))+4))
	if cj == 0 {
		g = f
		h = j
		goto c
	}
	if aT == 0 {
		g = f
		h = j
		goto c
	}
	ck = *I(p.Add(a, v(u(d))+12))
	cl = Fn3422(m, l1, d+48, e, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		g = f
		h = j
		goto c
	}
	cn = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(l1))+36)) = cn
	W = f
	goto j
O:
	bV = *I(p.Add(a, v(u(l1))+4))
	x = bV
	q = am
	goto p
aj:
	bP = Fn1683(m, l7, 2, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto b
	}
	if l2 != 0 {
		goto r
	}
	bR = *I(p.Add(a, v(u(d))+12))
	if bR == T {
		goto ak
	}
	*I(p.Add(a, u(l6))) = 65536
	goto b
Q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	au = bp
	goto R
al:
	aD = 0
	bK = Fn1683(m, l7, 2, aD)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		K = aD
		goto d
	}
	aE = 0
	bM = Fn1683(m, l7, 3, aE)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		K = aE
		goto d
	}
	if l2 != 0 {
		T = ap
		goto s
	}
	aF = *I(p.Add(a, v(u(l1))+24))
	if aF <= ap {
		T = aF
		goto s
	}
	*I(p.Add(a, u(l6))) = 4096
	goto b
Z:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	bE = bD | 128
	*B(p.Add(a, v(u(d))+80)) = b(bE)
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	bG = bF | 1
	*B(p.Add(a, u(ar))) = b(bG)
	bH = Fn1374(m, d+80, e, D)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto b
	}
	aB = Fn1690(m, D, c, l7)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 < aB {
		goto al
	}
	aC = 0
	if aB == aC {
		av = aC
		R = aw
		goto S
	}
	goto b
s:
	aG = Fn3430(m, c, n, T, bo, d+16, e, D, o, N, l7, d+12, l6)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 0 < aG {
		goto aj
	}
	aH = 0
	if aG != -1 {
		as = aH
		at = aw
		goto P
	}
	K = aH
	goto d
r:
	if k&3 == 1 {
		W = 0
		goto j
	}
	x = D
	q = o
	goto p
ak:
	w = *I(p.Add(a, u(l1)))
	if o == 0 {
		goto am
	}
	if w != 0 {
		goto an
	}
am:
	if o != 0 {
		goto ao
	}
	aI = base.B2i32(w != 0)
ap:
	V = aI
t:
	if V == 0 {
		goto r
	}
	*I(p.Add(a, u(l6))) = 8192
	goto b
an:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if U != 0 {
		goto aq
	}
	F = 1
ar:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if U != bS {
		J = F
		goto e
	}
	G = *I(p.Add(a, v(u(o))+4))
	aJ = *I(p.Add(a, v(u(w))+4))
	if aJ < G {
		J = F
		goto e
	}
	if U != 0 {
		goto as
	}
	aK = -1
at:
	if G < aJ {
		goto u
	}
	H = G<<2 + -4
	aL = G + 1
au:
	aM = aL + -1
	if 1 <= aM {
		goto av
	}
	V = 0
	goto t
ao:
	aI = -1
	goto ap
aq:
	F = -1
	goto ar
e:
	V = J
	goto t
as:
	aK = 1
	goto at
u:
	J = aK
	goto e
av:
	bT = *I(p.Add(a, u(o)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(bT+H)), 0, 4)))
	bU = *I(p.Add(a, u(w)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(bU+H)), 0, 4)))
	if u(aO) < u(aN) {
		J = F
		goto e
	}
	if u(aO) <= u(aN) {
		H = H + -4
		aL = aM
		goto au
	}
	goto u
af:
	if k&2 == 0 {
		goto q
	}
	b5 = *I(p.Add(a, v(u(l1))+8))
	b6 = Fn3435(m, c, f, q, x, b5, ak, l6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		g = f
		h = j
		goto c
	}
	goto q
ad:
	aV = aU
	goto ae
n:
	goto ab
aa:
	co = *I(p.Add(a, v(u(c))+24))
	aX = co + -1
	*I(p.Add(a, v(u(c))+24)) = aX
	cp = *I(p.Add(a, v(u(c))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(cp+aX<<2)), 0, 4)))
	aY = *I(p.Add(a, v(u(c))+32))
	if u(aY) <= u(Y) {
		goto v
	}
	aZ = *I(p.Add(a, v(u(c))+12))
	a0 = Y - aY
	*I(p.Add(a, v(u(c))+12)) = aZ + a0
	Z = a0
	aa = (aZ + -1) & 15
aw:
	if Z == 0 {
		goto v
	}
	if aa != 0 {
		goto ax
	}
	cq = *I(p.Add(a, v(u(c))+4))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = cr
	a1 = 15
ay:
	Z = Z + 1
	aa = a1
	goto aw
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = Y
	goto n
ax:
	a1 = aa + -1
	goto ay
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bU, c, ag, d, ah, F, ai, P, aj, ak, al, G, l, H, n, E i
	var o, g, q, h, r, s, e, am, bV, an, ao, ap, bW, aq, ar, as i
	var bX, at, au, av, bY, aw, ax, ay, bZ, az, aA, aB, aC, b0, aD, aE i
	var aF, aG, b1, aH, aI, aJ, aK, b2, aL, aM, aN, t, b3, w, b4, k i
	var aO, b5, aP, aQ, b6, aR, aS, b7, aT, aU, aV, aW, b8, aX, aY, b9 i
	var aZ, a0, ca, a1, a2, a3, Q, R, S, T, cb, U, cc, V, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, K, a4, a5, cn, co, cp, cq, cr i
	var a6, a7, a8, ad, z, C, x, f, a9, cs, ba, bb, bc, ct, bd, be i
	var bf, cu, bg, bh, bi, cv, bj, bk, bl, cw, bm, bn, bo, bp, cx, bq i
	var br, bs, bt, cy, bu, bv, bw, bx, cz, by, D, A, W, cA, X, cB i
	var Y, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, L, bz, bA, cM, cN i
	var cO, cP, cQ, Z, aa, y, cR, ab, cS, ac, bB, cT, bC, bD, cU, bE i
	var bF, cV, bG, bH, bI, bJ, cW, bK, bL, cX, bM, bN, cY, bO, bP, bQ i
	var N, O, bR, cZ, bS, c0, bT, c1, c2, c3, c4 i
	var ae, af j
	bU = m.G0
	c = bU - 32
	m.G0 = c
	ag = 8
	d = base.I32_div_s(l2+7, ag)
	ah = base.I32_div_s(l2, ag)
	if u(l2+-65) < 4294967232 {
		goto c
	}
	F = l2 - ah<<3
	ai = 8 - F
	P = c + ah
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ak = *I(p.Add(a, u(l5)))
	if l6 == 0 {
		goto G
	}
	al = d + -1
	l = l0
	n = l1
	o = l3
	q = aj
	r = ak
	G = l
	H = n
	E = o
	g = q
	h = r
a:
	if u(E) < u(d) {
		N = g
		O = h
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, v(u(c))+24)) = h
	Fn3606(m, c+24, l4, 1)
	a = m.M
	s = G + d
	e = 0
	switch al {
	case 0:
		aH = e
		aI = s
		aJ = e
		goto e
	case 1:
		aD = e
		aE = s
		aF = e
		goto f
	case 2:
		az = e
		aA = s
		aB = e
		goto g
	case 3:
		aw = e
		ax = s
		goto h
	case 4:
		at = e
		au = s
		goto i
	case 5:
		aq = e
		ar = s
		goto j
	case 6:
		an = e
		ao = s
		goto k
	case 7:
		goto H
	default:
		aL = e
		aM = e
		aN = s
	}
I:
	t = H + d
	b3 = *I(p.Add(a, v(u(c))+28))
	w = b3 ^ aM
	b4 = *I(p.Add(a, v(u(c))+24))
	k = b4 ^ aL
	switch al {
	case 0:
		a1 = t
		goto l
	case 1:
		aZ = t
		goto m
	case 2:
		aX = t
		goto n
	case 3:
		aV = t
		goto o
	case 4:
		aT = t
		goto p
	case 5:
		aR = t
		goto q
	case 6:
		aP = t
		goto r
	case 7:
		goto J
	default:
		a3 = t
	}
K:
	Q = E - d
	R = aN + d
	S = a3 + d
	if l2 == 32 {
		l = R
		n = S
		o = Q
		q = k
		r = g
		G = l
		H = n
		E = o
		g = q
		h = r
		goto a
	}
	if base.B2i32(l2 != 64) == 0 {
		l = R
		n = S
		o = Q
		q = w
		r = k
		G = l
		H = n
		E = o
		g = q
		h = r
		goto a
	}
	*B(p.Add(a, v(u(c))+12)) = b(w)
	T = 24
	cb = i(u(w) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+15)) = b(cb)
	U = 16
	cc = i(u(w) >> (uint(U) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(cc)
	V = 8
	cd = i(u(w) >> (uint(V) % 32))
	*B(p.Add(a, v(u(c))+13)) = b(cd)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	ce = i(u(k) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+11)) = b(ce)
	cf = i(u(k) >> (uint(U) % 32))
	*B(p.Add(a, v(u(c))+10)) = b(cf)
	cg = i(u(k) >> (uint(V) % 32))
	*B(p.Add(a, v(u(c))+9)) = b(cg)
	*B(p.Add(a, v(u(c))+4)) = b(g)
	ch = i(u(g) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(ch)
	ci = i(u(g) >> (uint(U) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(ci)
	cj = i(u(g) >> (uint(V) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(cj)
	*B(p.Add(a, u(c))) = b(h)
	ck = i(u(h) >> (uint(T) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(ck)
	cl = i(u(h) >> (uint(U) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(cl)
	cm = i(u(h) >> (uint(V) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(cm)
	if F == 0 {
		goto L
	}
	K = 0
M:
	if K == 8 {
		goto N
	}
	a4 = P + K
	a5 = 1
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+a5)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	cp = i(j(i(u(cn)>>(uint(ai)%32))) | j(co<<(uint(F)%32)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 1))) = b(cp)
	K = K + a5
	goto M
c:
	m.G0 = c + 32
	return
d:
	*B(p.Add(a, v(u(l5))+4)) = b(N)
	*B(p.Add(a, u(l5))) = b(O)
	bR = 24
	cZ = i(u(N) >> (uint(bR) % 32))
	*B(p.Add(a, v(u(l5))+7)) = b(cZ)
	bS = 16
	c0 = i(u(N) >> (uint(bS) % 32))
	*B(p.Add(a, v(u(l5))+6)) = b(c0)
	bT = 8
	c1 = i(u(N) >> (uint(bT) % 32))
	*B(p.Add(a, v(u(l5))+5)) = b(c1)
	c2 = i(u(O) >> (uint(bR) % 32))
	*B(p.Add(a, v(u(l5))+3)) = b(c2)
	c3 = i(u(O) >> (uint(bS) % 32))
	*B(p.Add(a, v(u(l5))+2)) = b(c3)
	c4 = i(u(O) >> (uint(bT) % 32))
	*B(p.Add(a, v(u(l5))+1)) = b(c4)
	goto c
G:
	a6 = d + -1
	a7 = l0
	a8 = l1
	ad = l3
	z = aj
	C = ak
O:
	if u(d) <= u(ad) {
		goto P
	}
	N = z
	O = C
	goto d
e:
	aK = aI + -1
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	aL = aJ | b2
	aM = aH
	aN = aK
	goto I
f:
	aG = aE + -1
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	aH = aD
	aI = aG
	aJ = b1<<8 | aF
	goto e
g:
	aC = aA + -1
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	aD = az
	aE = aC
	aF = b0<<16 | aB
	goto f
h:
	ay = ax + -1
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	az = aw
	aA = ay
	aB = bZ << 24
	goto g
i:
	av = au + -1
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	aw = at | bY
	ax = av
	goto h
j:
	as = ar + -1
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	at = bX<<8 | aq
	au = as
	goto i
k:
	ap = ao + -1
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	aq = bW<<16 | an
	ar = ap
	goto j
H:
	am = s + -1
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	an = bV << 24
	ao = am
	goto k
l:
	a2 = a1 + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(k)
	a3 = a2
	goto K
m:
	a0 = aZ + -1
	ca = i(u(k) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(ca)
	a1 = a0
	goto l
n:
	aY = aX + -1
	b9 = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(b9)
	aZ = aY
	goto m
o:
	aW = aV + -1
	b8 = i(u(k) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(b8)
	aX = aW
	goto n
p:
	aU = aT + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(w)
	aV = aU
	goto o
q:
	aS = aR + -1
	b7 = i(u(w) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(b7)
	aT = aS
	goto p
r:
	aQ = aP + -1
	b6 = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(b6)
	aR = aQ
	goto q
J:
	aO = t + -1
	b5 = i(u(w) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(b5)
	aP = aO
	goto r
L:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(c))) = ae
	l = R
	n = S
	o = Q
	q = base.I32_wrap_i64(j(v(ae) >> 32))
	r = base.I32_wrap_i64(ae)
	G = l
	H = n
	E = o
	g = q
	h = r
	goto a
N:
	cq = *I(p.Add(a, v(u(c))+4))
	cr = *I(p.Add(a, u(c)))
	l = R
	n = S
	o = Q
	q = cq
	r = cr
	G = l
	H = n
	E = o
	g = q
	h = r
	goto a
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = z
	*I(p.Add(a, v(u(c))+24)) = C
	Fn3606(m, c+24, l4, 1)
	a = m.M
	x = a7 + d
	f = 0
	switch a6 {
	case 0:
		bu = x
		bv = f
		bw = f
		goto s
	case 1:
		bq = f
		br = x
		bs = f
		goto t
	case 2:
		bm = x
		bn = f
		bo = f
		goto u
	case 3:
		bj = x
		bk = f
		goto v
	case 4:
		bg = x
		bh = f
		goto w
	case 5:
		bd = x
		be = f
		goto x
	case 6:
		ba = x
		bb = f
		goto y
	case 7:
		goto Q
	default:
		by = x
		D = f
		A = f
	}
R:
	if base.B2i32(l2 == 32) == 0 {
		goto S
	}
	Z = z
	aa = A
b:
	y = a8 + d
	cR = *I(p.Add(a, v(u(c))+28))
	ab = cR ^ D
	cS = *I(p.Add(a, v(u(c))+24))
	ac = cS ^ A
	switch a6 {
	case 0:
		bO = y
		goto z
	case 1:
		bM = y
		goto A
	case 2:
		bK = y
		goto B
	case 3:
		bI = y
		goto C
	case 4:
		bG = y
		goto D
	case 5:
		bE = y
		goto E
	case 6:
		bC = y
		goto F
	case 7:
		goto T
	default:
		bQ = y
	}
U:
	a7 = by + d
	a8 = bQ + d
	ad = ad - d
	z = aa
	C = Z
	goto O
s:
	bx = bu + -1
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	by = bx
	D = bv
	A = bw | cz
	goto R
t:
	bt = br + -1
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	bu = bt
	bv = bs
	bw = cy<<8 | bq
	goto s
u:
	bp = bm + -1
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = cx<<16 | bo
	br = bp
	bs = bn
	goto t
v:
	bl = bj + -1
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	bm = bl
	bn = bk
	bo = cw << 24
	goto u
w:
	bi = bg + -1
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	bj = bi
	bk = bh | cv
	goto v
x:
	bf = bd + -1
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	bg = bf
	bh = cu<<8 | be
	goto w
y:
	bc = ba + -1
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	bd = bc
	be = ct<<16 | bb
	goto x
Q:
	a9 = x + -1
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	ba = a9
	bb = cs << 24
	goto y
S:
	if base.B2i32(l2 != 64) == 0 {
		Z = A
		aa = D
		goto b
	}
	*B(p.Add(a, v(u(c))+12)) = b(D)
	W = 24
	cA = i(u(D) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+15)) = b(cA)
	X = 16
	cB = i(u(D) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(cB)
	Y = 8
	cC = i(u(D) >> (uint(Y) % 32))
	*B(p.Add(a, v(u(c))+13)) = b(cC)
	*B(p.Add(a, v(u(c))+8)) = b(A)
	cD = i(u(A) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+11)) = b(cD)
	cE = i(u(A) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+10)) = b(cE)
	cF = i(u(A) >> (uint(Y) % 32))
	*B(p.Add(a, v(u(c))+9)) = b(cF)
	*B(p.Add(a, v(u(c))+4)) = b(z)
	cG = i(u(z) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(cG)
	cH = i(u(z) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(cH)
	cI = i(u(z) >> (uint(Y) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(cI)
	*B(p.Add(a, u(c))) = b(C)
	cJ = i(u(C) >> (uint(W) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(cJ)
	cK = i(u(C) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(cK)
	cL = i(u(C) >> (uint(Y) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(cL)
	if F == 0 {
		goto V
	}
	L = 0
W:
	if L == 8 {
		goto X
	}
	bz = P + L
	bA = 1
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+bA)), 0, 1))))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	cO = i(j(i(u(cM)>>(uint(ai)%32))) | j(cN<<(uint(F)%32)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 1))) = b(cO)
	L = L + bA
	goto W
V:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(c))) = af
	Z = base.I32_wrap_i64(af)
	aa = base.I32_wrap_i64(j(v(af) >> 32))
	goto b
X:
	cP = *I(p.Add(a, v(u(c))+4))
	cQ = *I(p.Add(a, u(c)))
	Z = cQ
	aa = cP
	goto b
z:
	bP = bO + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))) = b(ac)
	bQ = bP
	goto U
A:
	bN = bM + -1
	cY = i(u(ac) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))) = b(cY)
	bO = bN
	goto z
B:
	bL = bK + -1
	cX = i(u(ac) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))) = b(cX)
	bM = bL
	goto A
C:
	bJ = bI + -1
	cW = i(u(ac) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))) = b(cW)
	bK = bJ
	goto B
D:
	bH = bG + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))) = b(ab)
	bI = bH
	goto C
E:
	bF = bE + -1
	cV = i(u(ab) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))) = b(cV)
	bG = bF
	goto D
F:
	bD = bC + -1
	cU = i(u(ab) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))) = b(cU)
	bE = bD
	goto E
T:
	bB = y + -1
	cT = i(u(ab) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(cT)
	bC = bB
	goto F
}
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ar, b, as, at, au, av, aw, ax, x, ay, az, aA, aB, aC, y, aD i
	var z, R, A, B, S, aE, aF, aG, T, o, U, aH, V, aI, W, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY i
	var C, aZ, a0, a1, a2, a3, a4, Y, a5, a6, a7, a8, a9, D, ba, c i
	var bb, bc, l, bd, Z, aa, be, bf, bg, e, bh, bi, bj, E, bk, ab i
	var ac, bl, bm, bn, bo, ad, q, ae, bp, bq, af, br, bs, f, bt, bu i
	var bv, F, bw, G, bx, by, bz, ag, bA, ah, ai, r, bB, aj, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ak, bO, n, al, H, bP i
	var bQ, am, bR, bS, bT, bU, an, bV, bW, bX, K, bY, bZ, b0, b1, b2 i
	var ao, L, b3, b4, N, b5, b6, b7, b8, b9, O, ca, ap, cb, cc, cd i
	var ce, cf, cg, P, ch, s, d, ci, Q, cj, ck, cl, aq, cm, cn, co i
	var cp, cq, cr, g, t, w, cs, ct, cu, h i
	var cv, cw, cx, cy j
	_, _, _ = aV, a6, bb
	ar = m.G0
	b = ar - 304
	m.G0 = b
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	au = Fn4149(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 21 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 525980, 195, 519865)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 35, 121, x, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	h = x
b:
	m.G0 = b + 304
	return h
l:
	az = *I(p.Add(a, v(u(l0))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	if aA != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 525980, 200, 519865)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 35, 101, y, y)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		h = y
		goto b
	}
a:
	return 0
m:
	z = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if S != 0 {
		goto n
	}
	T = z
	o = 1
o:
	U = 0
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = b + 156
	if V == U {
		goto p
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aI
p:
	W = b + 152
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if W == 0 {
		goto q
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = aK
q:
	aL = *I(p.Add(a, v(u(b))+152))
	aM = Fn4149(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 162 {
		goto r
	}
	aO = Fn4136(m, l5)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn4148(m, b+160, 80, aO, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < 0 {
		h = 0
		goto b
	}
s:
	aV = Fn2576(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+8))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	C = Fn2612(m, aX, b+160, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto h
	}
	a0 = *I(p.Add(a, v(u(b))+152))
	a1 = Fn4149(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn4140(m, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Y = Fn3098(m, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Y != 0 {
		c = Y
		goto h
	}
	a6 = Fn2580(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 525980, 227, 519865)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 35, 118, D, D)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = D
	goto b
n:
	aE = Fn1024(m, S)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	T = aG
	o = aE
	goto o
r:
	aS = *I(p.Add(a, v(u(b))+152))
	aT = Fn4148(m, b+160, 80, aS, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		h = U
		goto b
	}
	goto s
h:
	bb = Fn2578(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = Fn2821(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l < 1 {
		goto f
	}
	if l5 == 0 {
		goto i
	}
	if l7 != 0 {
		goto i
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	bf = *I(p.Add(a, v(u(aa))+24))
	bg = *I(p.Add(a, v(u(b))+156))
	e = Fn4856(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 525980, 122, 1005031)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 35, 524556, E, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = E
d:
	al = n
	H = -1
u:
	Fn2603(m, al)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn3114(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	am = 0
	if am <= H {
		s = H
		goto e
	}
	g = am
c:
	t = g
	w = 0
g:
	Fn3737(m, b+240, 64)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn3448(m, t)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn2603(m, C)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	h = w
	goto b
f:
	g = 0
	goto c
e:
	d = Fn3447(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	Q = 0
	cj = Fn3440(m, d, b+240, s, c, Q)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		t = d
		w = Q
		goto g
	}
	cl = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 20, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	cn = *I(p.Add(a, u(aq)))
	co = Fn3444(m, d, cm, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		t = d
		w = Q
		goto g
	}
	cq = Fn3445(m, d, l3, l4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	t = d
	w = base.B2i32(cq != 0)
	goto g
i:
	if u(Z+-982) < 2 {
		goto v
	}
	if Z != 809 {
		goto j
	}
v:
	bR = Fn3578(m, 1066440)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto j
	}
	bT = Fn3120(m, l1, l2, B, A, o, c, 96, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto w
	}
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+264)), 0, 8))) = cv
	an = 96
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(b+an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+256)), 0, 8))) = cw
	cx = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 8))) = cx
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = cy
	Fn3737(m, b+16, an)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	s = 32
	goto e
t:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ab != 0 {
		goto x
	}
	ad = 163
y:
	q = -128
z:
	ae = q + 8
	if ae != 0 {
		goto A
	}
	af = 0
B:
	br = Fn4140(m, af)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = Fn2612(m, bf, br, be)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if f != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 525980, 135, 1005031)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 35, 524557, F, F)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	n = F
	goto d
x:
	ac = b + 16
	if ac == 0 {
		goto D
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bl
D:
	bm = *I(p.Add(a, v(u(b))+16))
	bn = Fn4149(m, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = bn
	goto y
C:
	G = *I(p.Add(a, u(e)))
	if G == 0 {
		goto E
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if bx == 4 {
		goto F
	}
E:
	Fn2571(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn2573(m, 525980, 142, 1005031)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 35, 114, ag, ag)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	n = f
	goto d
G:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[0]))), 0, 4)))
	af = bq
	goto B
A:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[1]))), 0, 4)))
	if bp != ad {
		q = ae
		goto z
	}
	goto G
F:
	ah = *I(p.Add(a, v(u(e))+8))
	if ah != 0 {
		goto H
	}
	aj = 0
I:
	Fn2571(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn2573(m, 525980, 152, 1005031)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = aj
	Fn2574(m, 35, 114, 1453299, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	n = f
	goto d
J:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bG = *I(p.Add(a, u(ai)))
	bH = *I(p.Add(a, v(u(e))+4))
	bI = Fn1024(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn3120(m, l1, l2, bF, bG, bI, f, r, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if 0 < bK {
		al = f
		H = r
		goto u
	}
	Fn2571(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn2573(m, 525980, 160, 1005031)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 35, 786691, ak, ak)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = f
	goto d
H:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	r = Fn1024(m, ah)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if 4294967250 < u(r+-65) {
		goto J
	}
	aj = r
	goto I
j:
	if l6 == 0 {
		goto K
	}
	bZ = Fn4136(m, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn4148(m, b+16, 128, bZ, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 <= -1 {
		goto f
	}
	ao = 0
	L = Fn2612(m, ao, b+16, ao)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if L == 0 {
		g = 0
		goto c
	}
	if l7 != 0 {
		N = L
		goto k
	}
	Fn2603(m, L)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
L:
	ap = *I(p.Add(a, v(u(l0))+8))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 28, 4)))
	cd = Fn4243(m, l1, l2, B, A, 3, o, l, b+240, c, cb, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		s = l
		goto e
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 525980, 284, 519865)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 35, 107, P, P)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = P
	goto c
w:
	Fn2571(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn2573(m, 525980, 250, 519865)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 35, 107, K, K)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = K
	goto c
k:
	b5 = m.T0[l7].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l1, l2, B, A, 3, o, l, b+240, N)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if l6 == 0 {
		goto M
	}
	Fn2603(m, N)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
M:
	if b5 == 1 {
		s = l
		goto e
	}
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 525980, 274, 519865)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 35, 107, O, O)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	g = O
	goto c
K:
	if l7 == 0 {
		goto L
	}
	N = c
	goto k
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, e, D, E, F, G, H, K, L, N, O, P, Q, R, f i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag i
	var ah, ai, h, aj, ak, al, am, an, ao, k, ap, aq, ar, as, at, au i
	var av, aw, l, ax, ay, az, aA, n, aB, aC, aD, aE, aF, o, q, aG i
	var aH, aI, aJ, r, aK, aL, aM, aN, aO, aP, s, aQ, t, aR, d, aS i
	var aT, aU, aV, aW, aX, w, aY, aZ, a0, a1, x, a2, a3, a4, a5, y i
	var a6, a7, a8, a9, z, ba, bb, bc, bd, A, be, bf, bg, bh, B, bi i
	var bj, bk, bl, bm, bn, c i
	var bo, bp j
	_ = aT
	C = m.G0
	b = C - 400
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3, 20:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6, 24, 26:
		goto k
	default:
	case 8:
		goto l
	case 9:
		goto m
	case 11:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 22, 23, 25:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 21:
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = l3
	bm = Fn1302(m, l0, 1017803, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = i(u(bm^-1) >> 31)
b:
	m.G0 = b + 400
	return c
t:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = bj
	*I(p.Add(a, v(u(b))+312)) = bi
	*I(p.Add(a, v(u(b))+308)) = 9359917
	*I(p.Add(a, v(u(b))+304)) = l3
	bk = Fn1302(m, l0, 172102, b+304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = i(u(bk^-1) >> 31)
	goto b
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4))) = bf
	*I(p.Add(a, v(u(b))+296)) = be
	*I(p.Add(a, v(u(b))+292)) = 9359917
	*I(p.Add(a, v(u(b))+288)) = l3
	bg = Fn1302(m, l0, 172102, b+288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = i(u(bg^-1) >> 31)
	goto b
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 284, 4))) = bb
	*I(p.Add(a, v(u(b))+280)) = ba
	*I(p.Add(a, v(u(b))+276)) = 9359917
	*I(p.Add(a, v(u(b))+272)) = l3
	bc = Fn1302(m, l0, 172102, b+272)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = i(u(bc^-1) >> 31)
	goto b
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4))) = a7
	*I(p.Add(a, v(u(b))+264)) = a6
	*I(p.Add(a, v(u(b))+260)) = 9359917
	*I(p.Add(a, v(u(b))+256)) = l3
	a8 = Fn1302(m, l0, 172102, b+256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = i(u(a8^-1) >> 31)
	goto b
p:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	a3 = *I(p.Add(a, u(x)))
	a4 = Fn4271(m, l0, a2, a3, l3, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = base.B2i32(0 < a4)
	goto b
o:
	if u(l1+-875) < 4 {
		goto c
	}
	switch l1 + -471 {
	case 0, 3:
		goto c
	case 1, 2:
		goto d
	default:
	}
	if l1 == 467 {
		goto c
	}
	if l1 == 500 {
		goto c
	}
	if l1 != 485 {
		goto d
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 4))) = aQ
	t = 0
	aR = *I(p.Add(a, u(s)))
	d = Fn5601(m, t, b+320, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	aT = Fn1278(m, l0, 9332367)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = t
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4))) = 9359917
	*I(p.Add(a, v(u(b))+240)) = l3
	aO = Fn1302(m, l0, 883188, b+240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = base.B2i32(3 < aO)
	goto b
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = aL
	*I(p.Add(a, v(u(b))+232)) = aK
	*I(p.Add(a, v(u(b))+228)) = 9359917
	*I(p.Add(a, v(u(b))+224)) = l3
	aM = Fn1302(m, l0, 172102, b+224)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = i(u(aM^-1) >> 31)
	goto b
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = aH
	*I(p.Add(a, v(u(b))+216)) = aG
	*I(p.Add(a, v(u(b))+212)) = 9359917
	*I(p.Add(a, v(u(b))+208)) = l3
	aI = Fn1302(m, l0, 172102, b+208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = i(u(aI^-1) >> 31)
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = 9359917
	*I(p.Add(a, v(u(b))+192)) = l3
	av = Fn1302(m, l0, 172469, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		c = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ax = Fn4148(m, b+320, 80, l, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 1 <= ax {
		goto v
	}
	c = 0
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = 9359917
	*I(p.Add(a, v(u(b))+144)) = l3
	at = Fn1302(m, l0, 869160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = base.B2i32(3 < at)
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = 9359917
	*I(p.Add(a, v(u(b))+128)) = l3
	an = Fn1302(m, l0, 172469, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	aq = *I(p.Add(a, u(k)))
	ar = Fn5324(m, l0, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = 9359917
	*I(p.Add(a, v(u(b))+112)) = l3
	ah = Fn1302(m, l0, 172469, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ak = *I(p.Add(a, u(h)))
	al = Fn5324(m, l0, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 9359917
	*I(p.Add(a, v(u(b))+96)) = l3
	W = Fn1302(m, l0, 172469, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		c = 0
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Z = Fn1029(m, b+320, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		goto w
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8)))
	*J(p.Add(a, v(u(b))+80)) = bp
	ab = Fn1302(m, l0, 448906, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = base.B2i32(0 < ab)
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l3
	K = Fn1302(m, l0, 172469, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = 0
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn1017(m, b+320, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto x
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8)))
	*J(p.Add(a, v(u(b))+48)) = bo
	Q = Fn1302(m, l0, 448906, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = base.B2i32(0 < Q)
	goto b
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if D == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	E = Fn1302(m, l0, 912029, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = base.B2i32(3 < E)
	goto b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l3
	G = Fn1302(m, l0, 919071, b+16)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = base.B2i32(4 < G)
		goto b
	}
a:
	return 0
x:
	f = *I(p.Add(a, v(u(l2))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	T = *I(p.Add(a, u(f)))
	U = Fn5324(m, l0, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto b
w:
	g = *I(p.Add(a, v(u(l2))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ae = *I(p.Add(a, u(g)))
	af = Fn5324(m, l0, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto b
v:
	az = Fn4149(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = Fn4141(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if n == 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+180)) = n
	*I(p.Add(a, v(u(b))+176)) = b + 320
	aC = Fn1302(m, l0, 1422313, b+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = aC
A:
	c = i(u(o^-1) >> 31)
	goto b
z:
	*I(p.Add(a, v(u(b))+160)) = b + 320
	aE = Fn1302(m, l0, 202486, b+160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = aE
	goto A
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aZ = *I(p.Add(a, u(w)))
	a0 = Fn4271(m, l0, aY, aZ, l3, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = base.B2i32(0 < a0)
	goto b
u:
	aV = Fn4272(m, l0, d, l3, 131072)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn5604(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = base.B2i32(0 < aV)
	goto b
}
func Fn13387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, f, c, aW, aX, aY, aZ, a0, a1, K, a2, a3, a4, T, a5, U i
	var ab, L, ac, a6, a7, o, a8, a9, ba, bb, bc, bd, ad, be, ae, bf i
	var bg, bh, q, af, bi, ag, bj, ah, bk, y, bl, bm, bn, V, bo, bp i
	var bq, N, ai, br, bs, A, bt, bu, aj, bv, ak, bw, r, al, bx, am i
	var by, an, bz, O, bA, bB, bC, ao, bD, bE, bF, ap, bG, bH, aq, bI i
	var bJ, bK, bL, bM, bN, ar, bO, bP, bQ, bR, bS, bT, as, bU, at, bV i
	var s, au, bW, av, bX, aw, bY, P, bZ, Q, b0, k, b1, b2, ax, b3 i
	var l, b4, b5, ay, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch i
	var F, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw i
	var W, cx, az, cy, t, aA, cz, aB, cA, aC, cB, cC, cD, e, cE, R i
	var cF, aD, cG, X, cH, aE, cI, aF, cJ, cK, aG, aH, cL, cM, cN, cO i
	var cP, cQ, cR, aI, cS, w, aJ, cT, aK, cU, aL, cV, aM, cW, cX, cY i
	var g, aN, cZ, c0, aO, C, aP, c1, aQ, c2, Y, c3, c4, Z, c5, c6 i
	var c7, G, c8, c9, aa, da, db, dc, x, z, n i
	var dd, de, df, dg, dh, di, S, dj, aR, dk, aS, dl, dm, aT, E, aU j
	var dn, do j
	var dp d
	_ = cZ
	aV = m.G0
	f = aV - 816
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 196, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 84, 4)))
	K = m.T0[a1].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 84, 4)))
	T = m.T0[a4].(func(*base.Module, i) i)(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if K != T {
		goto r
	}
	ac = K
s:
	switch ac {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		n = 1
	}
b:
	m.G0 = f + 816
	return n
j:
	n = 0
	goto b
a:
	return 0
e:
	*I(p.Add(a, u(l1))) = z
	goto j
c:
	if x == 0 {
		n = 1
		goto b
	}
	z = x
	goto e
l:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	if c8 != 1 {
		x = G
		goto c
	}
	c9 = i(*B(p.Add(a, v(u(o))+4)))
	if c9&1 != 0 {
		x = G
		goto c
	}
	aa = *I(p.Add(a, u(o)))
	if aa == 0 {
		x = G
		goto c
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 4, 4)))
	m.T0[db].(func(*base.Module, i))(m, aa)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	x = G
	goto c
m:
	G = 0
	goto l
d:
	n = 1
	goto b
y:
	Y = 1
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	if c3 != Y {
		n = Y
		goto b
	}
	c4 = i(*B(p.Add(a, v(u(o))+4)))
	if c4&1 != 0 {
		n = Y
		goto b
	}
	Z = *I(p.Add(a, u(o)))
	if Z == 0 {
		goto d
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 4, 4)))
	m.T0[c6].(func(*base.Module, i))(m, Z)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
f:
	aP = 1
	c1 = i(*B(p.Add(a, v(u(f))+44)))
	if c1 != aP {
		goto z
	}
	aQ = 0
	*I(p.Add(a, v(u(f))+40)) = aQ
	*B(p.Add(a, v(u(f))+44)) = b(aQ)
	c2 = *I(p.Add(a, v(u(f))+28))
	Fn9058(m, c2)
	a = m.M
z:
	if aj != 3 {
		x = C
		goto c
	}
	n = aP
	goto b
x:
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4))) = aH
	*I(p.Add(a, v(u(f))+56)) = 9
	*B(p.Add(a, v(u(f))+60)) = b(aH)
	*J(p.Add(a, v(u(f))+48)) = 1
	*I(p.Add(a, v(u(f))+64)) = f + 68
	cL = *I(p.Add(a, u(c)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 152, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i) i)(m, c, f+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 72, 4)))
	if cQ == 3 {
		goto d
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if cR != 1 {
		goto A
	}
	aI = Fn9798(m, 120)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aI == 0 {
		goto n
	}
	w = Fn12990(m, aI)
	a = m.M
	aJ = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))) = b(aJ)
	*I(p.Add(a, u(w))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 8))) = 0
	*I(p.Add(a, v(u(w))+48)) = aJ
	*I(p.Add(a, v(u(w))+44)) = 15060140
	cT = 257
	*H(p.Add(a, v(u(w))+105)) = h(cT)
	*I(p.Add(a, v(u(w))+80)) = 0
	aK = 1
	*B(p.Add(a, v(u(w))+103)) = b(aK)
	cU = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cU&4096 != 0 {
		goto B
	}
	aL = 3
C:
	*I(p.Add(a, v(u(w))+52)) = aL
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, v(u(w))+56)) = dn
	cV = 1
	*B(p.Add(a, v(u(w))+64)) = b(cV)
	x = w
	goto c
u:
	cs = *I(p.Add(a, u(c)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 128, 4)))
	dp = m.T0[ct].(func(*base.Module, i) d)(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 72, 4)))
	if cw == 3 {
		n = 1
		goto b
	}
	W = 1
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if cx != W {
		goto D
	}
	az = Fn9798(m, 120)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if az == 0 {
		n = W
		goto b
	}
	t = Fn12990(m, az)
	a = m.M
	aA = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 98, 1))) = b(aA)
	*I(p.Add(a, u(t))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 8))) = 0
	*I(p.Add(a, v(u(t))+48)) = aA
	*I(p.Add(a, v(u(t))+44)) = 15060140
	cz = 257
	*H(p.Add(a, v(u(t))+105)) = h(cz)
	*I(p.Add(a, v(u(t))+80)) = 0
	aB = 1
	*B(p.Add(a, v(u(t))+103)) = b(aB)
	cA = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cA&4096 != 0 {
		goto E
	}
	aC = 3
F:
	*I(p.Add(a, v(u(t))+52)) = aC
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, v(u(t))+56)) = dm
	cB = 1
	*B(p.Add(a, v(u(t))+64)) = b(cB)
	z = t
	goto e
w:
	b6 = *I(p.Add(a, u(c)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 116, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, c)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 16 {
		goto j
	}
	ca = *I(p.Add(a, u(l2)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 116, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 16 {
		n = 0
		goto b
	}
	ce = *I(p.Add(a, u(c)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 532, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	F = cg + -1
G:
	if F == -1 {
		goto d
	}
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 540, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i) i)(m, c, F)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, u(l2)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 536, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, l2, F)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn13387(m, l0, ck, co)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto d
	}
	F = F + -1
	goto G
v:
	bP = *I(p.Add(a, u(c)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 132, 4)))
	S = m.T0[bQ].(func(*base.Module, i) j)(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 72, 4)))
	if bT == 3 {
		n = 1
		goto b
	}
	as = 1
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if bU != as {
		goto H
	}
	at = Fn9798(m, 120)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if at == 0 {
		n = as
		goto b
	}
	s = Fn12990(m, at)
	a = m.M
	au = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 98, 1))) = b(au)
	*I(p.Add(a, u(s))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 8))) = 0
	*I(p.Add(a, v(u(s))+48)) = au
	*I(p.Add(a, v(u(s))+44)) = 15060140
	bW = 257
	*H(p.Add(a, v(u(s))+105)) = h(bW)
	*I(p.Add(a, v(u(s))+80)) = 0
	av = 1
	*B(p.Add(a, v(u(s))+103)) = b(av)
	bX = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bX&4096 != 0 {
		goto I
	}
	aw = 3
J:
	*I(p.Add(a, v(u(s))+52)) = aw
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, v(u(s))+56)) = dj
	bY = 1
	*B(p.Add(a, v(u(s))+64)) = b(bY)
	z = s
	goto e
t:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if a6 != 245 {
		goto K
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn10026(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	a9 = *I(p.Add(a, u(c)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 160, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, c, o)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		y = o
		goto h
	}
	if bb != 0 {
		goto y
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if bd != 1 {
		goto L
	}
	ad = Fn9798(m, 120)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		y = o
		goto h
	}
	if ad != 0 {
		goto M
	}
	goto m
r:
	U = 3
	if K == U {
		L = U
		goto k
	}
	if T == 3 {
		L = U
		goto k
	}
	switch K + -2 {
	case 0, 2:
		goto N
	default:
		L = 1
	}
k:
	ac = L
	goto s
N:
	if (T+-2)&-3 != 0 {
		goto O
	}
	ab = 4
P:
	L = ab
	goto k
O:
	ab = 1
	goto P
K:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))) = b(N)
	ai = 766
	*I(p.Add(a, v(u(f))+40)) = ai
	*I(p.Add(a, v(u(f))+36)) = 15060140
	*I(p.Add(a, v(u(f))+32)) = ai
	*I(p.Add(a, v(u(f))+28)) = f + 48
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 144, 4)))
	A = m.T0[bs].(func(*base.Module, i, i) i)(m, c, f+28)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto g
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 72, 4)))
	if aj == 3 {
		C = N
		goto f
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if bv != 1 {
		goto Q
	}
	ak = Fn9798(m, 120)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto g
	}
	if ak == 0 {
		C = N
		goto f
	}
	r = Fn12990(m, ak)
	a = m.M
	al = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 98, 1))) = b(al)
	*I(p.Add(a, u(r))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 8))) = 0
	*I(p.Add(a, v(u(r))+48)) = al
	*I(p.Add(a, v(u(r))+44)) = 15060140
	bx = 257
	*H(p.Add(a, v(u(r))+105)) = h(bx)
	*I(p.Add(a, v(u(r))+80)) = 0
	am = 1
	*B(p.Add(a, v(u(r))+103)) = b(am)
	by = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if by&4096 != 0 {
		goto R
	}
	an = 3
S:
	*I(p.Add(a, v(u(r))+52)) = an
	df = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, v(u(r))+56)) = df
	bz = 1
	*B(p.Add(a, v(u(r))+64)) = b(bz)
	C = r
	goto f
h:
	bl = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	if y == 0 {
		goto i
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 1))))
	if bm != 1 {
		goto i
	}
	bn = i(*B(p.Add(a, v(u(y))+4)))
	if bn&1 != 0 {
		goto i
	}
	V = *I(p.Add(a, u(y)))
	if V == 0 {
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	m.T0[bp].(func(*base.Module, i))(m, V)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
i:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
M:
	q = Fn12990(m, ad)
	a = m.M
	af = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))) = b(af)
	*I(p.Add(a, u(q))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 8))) = 0
	*I(p.Add(a, v(u(q))+48)) = af
	*I(p.Add(a, v(u(q))+44)) = 15060140
	bi = 257
	*H(p.Add(a, v(u(q))+105)) = h(bi)
	*I(p.Add(a, v(u(q))+80)) = 0
	ag = 1
	*B(p.Add(a, v(u(q))+103)) = b(ag)
	bj = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bj&4096 != 0 {
		goto T
	}
	ah = 3
U:
	*I(p.Add(a, v(u(q))+52)) = ah
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, v(u(q))+56)) = dd
	bk = 1
	*B(p.Add(a, v(u(q))+64)) = b(bk)
	G = q
	goto l
L:
	ae = Fn9798(m, 128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		y = o
		goto h
	}
	if ae == 0 {
		goto m
	}
	bg = Fn13304(m, ae, o, c+56)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		y = 0
		goto h
	}
	z = bg
	goto e
T:
	ah = ag
	goto U
g:
	bM = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))))
	if bN != 1 {
		goto V
	}
	ar = 0
	*I(p.Add(a, v(u(f))+40)) = ar
	*B(p.Add(a, v(u(f))+44)) = b(ar)
	bO = *I(p.Add(a, v(u(f))+28))
	Fn9058(m, bO)
	a = m.M
V:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
Q:
	O = i(*B(p.Add(a, v(u(c))+98)))
	if 19 < u(O) {
		goto o
	}
	if i(1)<<(uint(O)%32)&949376 == 0 {
		goto o
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if O == 7 {
		goto W
	}
	ao = O
X:
	bD = Fn19392(m, l0, bA, bB, bC, ao, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto g
	}
	C = bD
	goto f
R:
	an = am
	goto S
o:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bG = Fn28306(m, bF, ap)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto g
	}
	aq = Fn9798(m, 128)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	if aq == 0 {
		C = N
		goto f
	}
	dg = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(f))+16)) = dg
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	dh = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+8)) = dh
	bK = Fn12941(m, aq, f+8, bG, ap, bJ, 4, 3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto g
	}
	C = bK
	goto f
W:
	ao = 12
	goto X
H:
	P = *I(p.Add(a, v(u(c))+80))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	Q = Fn9798(m, 128)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 1 {
		goto Y
	}
	if Q == 0 {
		goto d
	}
	k = Fn12990(m, Q)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(k))+44)) = 15078284
	aR = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 8))) = aR
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 8))) = S
	*I(p.Add(a, u(k))) = 9948728
	b1 = 8
	*B(p.Add(a, v(u(k))+98)) = b(b1)
	*I(p.Add(a, v(u(k))+80)) = P
	if S < aR {
		goto p
	}
	b2 = i(*B(p.Add(a, v(u(k))+107)))
	if b2&1 != 0 {
		goto p
	}
	*I(p.Add(a, v(u(k))+80)) = P + 1
p:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	ax = 1
	*B(p.Add(a, v(u(k))+103)) = b(ax)
	*B(p.Add(a, v(u(k))+64)) = b(ax)
	*J(p.Add(a, v(u(k))+56)) = dk
	b3 = 1
	*B(p.Add(a, v(u(k))+107)) = b(b3)
	*I(p.Add(a, u(k))) = 9928940
	z = k
	goto e
I:
	aw = av
	goto J
Y:
	if Q == 0 {
		goto d
	}
	l = Fn12990(m, Q)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	aS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 8))) = aS
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = S
	*I(p.Add(a, u(l))) = 9948728
	b4 = 8
	*B(p.Add(a, v(u(l))+98)) = b(b4)
	*I(p.Add(a, v(u(l))+80)) = P
	if S < aS {
		goto q
	}
	b5 = i(*B(p.Add(a, v(u(l))+107)))
	if b5&1 != 0 {
		goto q
	}
	*I(p.Add(a, v(u(l))+80)) = P + 1
q:
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	ay = 1
	*B(p.Add(a, v(u(l))+103)) = b(ay)
	*B(p.Add(a, v(u(l))+64)) = b(ay)
	*J(p.Add(a, v(u(l))+56)) = dl
	z = l
	goto e
D:
	cC = i(*B(p.Add(a, v(u(c))+104)))
	cD = *I(p.Add(a, v(u(c))+80))
	e = Fn9798(m, 136)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if e == 0 {
		n = W
		goto b
	}
	aT = *J(p.Add(a, v(u(c))+56))
	R = 0
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = E
	cF = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(e+cF)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	aD = 15060140
	*I(p.Add(a, v(u(e))+44)) = aD
	*B(p.Add(a, v(u(e))+40)) = b(R)
	*I(p.Add(a, v(u(e))+36)) = R
	*I(p.Add(a, v(u(e))+32)) = aD
	*I(p.Add(a, v(u(e))+28)) = R
	*J(p.Add(a, v(u(e))+20)) = E
	*I(p.Add(a, u(e))) = 9948048
	cG = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(cG)
	*H(p.Add(a, v(u(e))+96)) = h(R)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = E
	X = 1
	*B(p.Add(a, v(u(e))+76)) = b(X)
	*J(p.Add(a, v(u(e))+68)) = E
	*B(p.Add(a, v(u(e))+64)) = b(X)
	*J(p.Add(a, v(u(e))+56)) = E
	cH = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cH&4096 != 0 {
		goto Z
	}
	aE = 3
aa:
	*I(p.Add(a, v(u(e))+52)) = aE
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = aU
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = aU
	cI = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(cI+384)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	*I(p.Add(a, v(u(e))+20)) = cJ
	*I(p.Add(a, v(u(aF))+8)) = e
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8))) = dp
	*I(p.Add(a, u(e))) = 9950068
	*J(p.Add(a, v(u(e))+120)) = aT
	*B(p.Add(a, v(u(e))+104)) = b(cC)
	cK = 5
	*B(p.Add(a, v(u(e))+98)) = b(cK)
	aG = 1
	*B(p.Add(a, v(u(e))+64)) = b(aG)
	*J(p.Add(a, v(u(e))+56)) = aT
	*B(p.Add(a, v(u(e))+103)) = b(aG)
	*I(p.Add(a, v(u(e))+80)) = cD
	z = e
	goto e
E:
	aC = aB
	goto F
Z:
	aE = X
	goto aa
n:
	x = 0
	goto c
A:
	aM = Fn9798(m, 176)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	cX = i(*B(p.Add(a, v(u(c))+104)))
	cY = *I(p.Add(a, v(u(c))+80))
	g = Fn12990(m, aM)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = 0
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 140, 4))) = aN
	*I(p.Add(a, v(u(g))+128)) = 9
	*I(p.Add(a, u(g))) = 9921888
	*B(p.Add(a, v(u(g))+132)) = b(aN)
	*J(p.Add(a, v(u(g))+120)) = 1
	*I(p.Add(a, v(u(g))+136)) = g + 140
	cZ = Fn9901(m, g+120, cN)
	a = m.M
	do = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*B(p.Add(a, v(u(g))+104)) = b(cX)
	c0 = 246
	*B(p.Add(a, v(u(g))+98)) = b(c0)
	aO = 1
	*B(p.Add(a, v(u(g))+64)) = b(aO)
	*J(p.Add(a, v(u(g))+56)) = do
	*B(p.Add(a, v(u(g))+103)) = b(aO)
	*I(p.Add(a, v(u(g))+80)) = cY
	x = g
	goto c
B:
	aL = aK
	goto C
}
func Fn13869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, ac, f, K, ad, ae, a3, n, o, t, af, a4, a5, ag, ah, ai i
	var a6, w, a7, aj, ak, a8, L, h, g, al, a9, x, ba, am, an, bb i
	var ao, y, bc, ap, aq, bd, z, ar, be, bf, as, at, bg, au, c, d i
	var k, N, bh, av, A, aw, bi, ax, bj, ay, az, bk, aA, C, bl, aB i
	var bm, D, aC, bn, aD, bo, aE, aF, bp, E, aG, bq, aH, br, F, aI i
	var bs, aJ, bt, l, q, aK, bu, G, bv, aL, aM, bw, aN, H, bx, aO i
	var aP, by, aQ, aR, aS, O, r, P, Q, R, S, T, bz, I, s, bA i
	var aT, U, aU, aV, aW, aX, e i
	var bB, bC, bD, bE, bF, aY, V, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, W, X, aZ, b0, b1 j
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch j
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, a0, Y j
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL j
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 j
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh j
	var di, dj, dk, dl, dm, dn, do, Z, aa, a1, dp, dq, dr, ds, dt, du j
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, ab, dG, dH, dI j
	a2 = m.G0
	ac = a2 - 304
	m.G0 = ac
	f = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	l = l0 + 16
	q = l0 + 32
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	aa = *J(p.Add(a, v(u(l0))+16))
	a1 = *J(p.Add(a, u(l0)))
	if aa < a1 {
		goto m
	}
	if aa <= Z {
		goto b
	}
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(q))) = dq
	*J(p.Add(a, u(l))) = dp
	aK = l0 + 40
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	G = l0 + 24
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*B(p.Add(a, u(aK))) = b(dr)
	*B(p.Add(a, u(G))) = b(bu)
	ds = *J(p.Add(a, u(l)))
	if a1 <= ds {
		goto b
	}
	dt = *J(p.Add(a, u(l)))
	du = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = du
	*J(p.Add(a, u(l0))) = dt
	bv = i(*B(p.Add(a, u(G))))
	aL = l0 + 8
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*B(p.Add(a, u(G))) = b(dv)
	*B(p.Add(a, u(aL))) = b(bv)
b:
	aQ = l0 + 48
	if aQ == l1 {
		e = f
		goto a
	}
	aR = 0
	O = q
	P = aQ
	R = aR
	T = aR
	aS = O
	r = P
	Q = R
	S = T
n:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	if dG <= ab {
		aV = S
		goto g
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 1))))
	I = Q
o:
	s = l0 + I
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+40)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+56)), 0, 1))) = b(bA)
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+48)), 0, 8))) = dH
	if I != -32 {
		goto p
	}
	U = l0
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 1))) = b(bz)
	*J(p.Add(a, u(U))) = ab
	aU = S + 1
	if aU != 8 {
		aV = aU
		goto g
	}
	e = base.B2i32(r+16 == l1)
a:
	m.G0 = ac + 304
	return e
l:
	c = l0 + 16
	d = l0 + 32
	k = l0 + 48
	N = l1 + -16
	bh = m.G0
	av = bh - 192
	m.G0 = av
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if Y < cw {
		goto r
	}
	if Y <= a0 {
		goto c
	}
	cx = *J(p.Add(a, u(c)))
	cy = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = cy
	A = l0 + 24
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aw = l0 + 40
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	*B(p.Add(a, u(A))) = b(bi)
	*J(p.Add(a, u(d))) = cx
	*B(p.Add(a, u(aw))) = b(cz)
	cA = *J(p.Add(a, u(c)))
	cB = *J(p.Add(a, u(l0)))
	if cB <= cA {
		goto c
	}
	cC = *J(p.Add(a, u(l0)))
	cD = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = cD
	ax = l0 + 8
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	bj = i(*B(p.Add(a, u(A))))
	*B(p.Add(a, u(ax))) = b(bj)
	*J(p.Add(a, u(c))) = cC
	*B(p.Add(a, u(A))) = b(cE)
c:
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	cR = *J(p.Add(a, u(d)))
	if cR <= cQ {
		goto f
	}
	cS = *J(p.Add(a, u(d)))
	cT = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(d))) = cT
	D = l0 + 40
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aC = l0 + 56
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	*B(p.Add(a, u(D))) = b(bn)
	*J(p.Add(a, u(k))) = cS
	*B(p.Add(a, u(aC))) = b(cU)
	cV = *J(p.Add(a, u(d)))
	cW = *J(p.Add(a, u(c)))
	if cW <= cV {
		goto f
	}
	cX = *J(p.Add(a, u(c)))
	cY = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = cY
	aD = l0 + 24
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	bo = i(*B(p.Add(a, u(D))))
	*B(p.Add(a, u(aD))) = b(bo)
	*J(p.Add(a, u(d))) = cX
	*B(p.Add(a, u(D))) = b(cZ)
	c0 = *J(p.Add(a, u(c)))
	c1 = *J(p.Add(a, u(l0)))
	if c1 <= c0 {
		goto f
	}
	c2 = *J(p.Add(a, u(l0)))
	c3 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = c3
	aE = l0 + 8
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	aF = l0 + 24
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	*B(p.Add(a, u(aE))) = b(bp)
	*J(p.Add(a, u(c))) = c2
	*B(p.Add(a, u(aF))) = b(c4)
f:
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	c6 = *J(p.Add(a, u(k)))
	if c6 <= c5 {
		goto e
	}
	c7 = *J(p.Add(a, u(k)))
	c8 = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(k))) = c8
	E = l0 + 56
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	aG = l1 + -8
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	*B(p.Add(a, u(E))) = b(bq)
	*J(p.Add(a, u(N))) = c7
	*B(p.Add(a, u(aG))) = b(c9)
	da = *J(p.Add(a, u(k)))
	db = *J(p.Add(a, u(d)))
	if db <= da {
		goto e
	}
	dc = *J(p.Add(a, u(d)))
	dd = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(d))) = dd
	aH = l0 + 40
	de = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	br = i(*B(p.Add(a, u(E))))
	*B(p.Add(a, u(aH))) = b(br)
	*J(p.Add(a, u(k))) = dc
	*B(p.Add(a, u(E))) = b(de)
	df = *J(p.Add(a, u(d)))
	dg = *J(p.Add(a, u(c)))
	if dg <= df {
		goto e
	}
	dh = *J(p.Add(a, u(c)))
	di = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = di
	F = l0 + 24
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aI = l0 + 40
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	*B(p.Add(a, u(F))) = b(bs)
	*J(p.Add(a, u(d))) = dh
	*B(p.Add(a, u(aI))) = b(dj)
	dk = *J(p.Add(a, u(c)))
	dl = *J(p.Add(a, u(l0)))
	if dl <= dk {
		goto e
	}
	dm = *J(p.Add(a, u(l0)))
	dn = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = dn
	aJ = l0 + 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	bt = i(*B(p.Add(a, u(F))))
	*B(p.Add(a, u(aJ))) = b(bt)
	*J(p.Add(a, u(c))) = dm
	*B(p.Add(a, u(F))) = b(do)
e:
	m.G0 = av + 192
	e = f
	goto a
k:
	L = l1 + -16
	h = l0 + 32
	g = l0 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	X = *J(p.Add(a, v(u(l0))+16))
	aZ = *J(p.Add(a, u(l0)))
	if X < aZ {
		goto s
	}
	if X <= W {
		goto d
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(h))) = b1
	*J(p.Add(a, u(g))) = b0
	al = l0 + 40
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	x = l0 + 24
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*B(p.Add(a, u(al))) = b(b2)
	*B(p.Add(a, u(x))) = b(a9)
	b3 = *J(p.Add(a, u(g)))
	if aZ <= b3 {
		goto d
	}
	b4 = *J(p.Add(a, u(g)))
	b5 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(g))) = b5
	*J(p.Add(a, u(l0))) = b4
	ba = i(*B(p.Add(a, u(x))))
	am = l0 + 8
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*B(p.Add(a, u(x))) = b(b6)
	*B(p.Add(a, u(am))) = b(ba)
d:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if ci <= ch {
		e = f
		goto a
	}
	cj = *J(p.Add(a, u(h)))
	ck = *J(p.Add(a, u(L)))
	*J(p.Add(a, u(h))) = ck
	z = l0 + 40
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	ar = l1 + -8
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	*B(p.Add(a, u(z))) = b(be)
	*J(p.Add(a, u(L))) = cj
	*B(p.Add(a, u(ar))) = b(cl)
	cm = *J(p.Add(a, u(h)))
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if cn <= cm {
		e = f
		goto a
	}
	co = *J(p.Add(a, u(h)))
	cp = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(h))) = cp
	*J(p.Add(a, u(g))) = co
	bf = i(*B(p.Add(a, u(z))))
	as = l0 + 24
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*B(p.Add(a, u(z))) = b(cq)
	*B(p.Add(a, u(as))) = b(bf)
	cr = *J(p.Add(a, v(u(l0))+16))
	cs = *J(p.Add(a, u(l0)))
	if cs <= cr {
		e = f
		goto a
	}
	ct = *J(p.Add(a, u(g)))
	cu = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(g))) = cu
	*J(p.Add(a, u(l0))) = ct
	at = l0 + 24
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	au = l0 + 8
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*B(p.Add(a, u(at))) = b(cv)
	*B(p.Add(a, u(au))) = b(bg)
	e = f
	goto a
j:
	n = l0 + 16
	o = l1 + -16
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bG = *J(p.Add(a, u(l0)))
	if V < bG {
		goto t
	}
	if V <= aY {
		e = f
		goto a
	}
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	bI = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(n))) = bI
	t = l0 + 24
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	af = l1 + -8
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, u(t))) = b(a4)
	*J(p.Add(a, u(o))) = bH
	*B(p.Add(a, u(af))) = b(bJ)
	bK = *J(p.Add(a, v(u(l0))+16))
	bL = *J(p.Add(a, u(l0)))
	if bL <= bK {
		e = f
		goto a
	}
	bM = *J(p.Add(a, u(n)))
	bN = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(n))) = bN
	*J(p.Add(a, u(l0))) = bM
	a5 = i(*B(p.Add(a, u(t))))
	ag = l0 + 8
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*B(p.Add(a, u(t))) = b(bO)
	*B(p.Add(a, u(ag))) = b(a5)
	e = f
	goto a
i:
	K = l1 + -16
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if bC <= bB {
		e = f
		goto a
	}
	bD = *J(p.Add(a, u(l0)))
	bE = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(l0))) = bE
	ad = l0 + 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ae = l1 + -8
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	*B(p.Add(a, u(ad))) = b(a3)
	*J(p.Add(a, u(K))) = bD
	*B(p.Add(a, u(ae))) = b(bF)
	e = f
	goto a
t:
	if !(V <= aY) {
		bP = *J(p.Add(a, u(l0)))
		bQ = *J(p.Add(a, u(o)))
		*J(p.Add(a, u(l0))) = bQ
		ah = l0 + 8
		bR = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
		ai = l1 + -8
		a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
		*B(p.Add(a, u(ah))) = b(a6)
		*J(p.Add(a, u(o))) = bP
		*B(p.Add(a, u(ai))) = b(bR)
		e = f
		goto a
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	bT = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(n))) = bT
	*J(p.Add(a, u(l0))) = bS
	w = l0 + 24
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aj = l0 + 8
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*B(p.Add(a, u(w))) = b(bU)
	*B(p.Add(a, u(aj))) = b(a7)
	bV = *J(p.Add(a, u(o)))
	bW = *J(p.Add(a, v(u(l0))+16))
	if bW <= bV {
		e = f
		goto a
	}
	bX = *J(p.Add(a, u(n)))
	bY = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(n))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	ak = l1 + -8
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	*B(p.Add(a, u(w))) = b(a8)
	*J(p.Add(a, u(o))) = bX
	*B(p.Add(a, u(ak))) = b(bZ)
	e = f
	goto a
s:
	if !(X <= W) {
		b7 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		b8 = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(h))) = b8
		*J(p.Add(a, u(l0))) = b7
		an = l0 + 40
		bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
		ao = l0 + 8
		b9 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
		*B(p.Add(a, u(an))) = b(b9)
		*B(p.Add(a, u(ao))) = b(bb)
		goto d
	}
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	cb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(g))) = cb
	*J(p.Add(a, u(l0))) = ca
	y = l0 + 24
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ap = l0 + 8
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*B(p.Add(a, u(y))) = b(cc)
	*B(p.Add(a, u(ap))) = b(bc)
	cd = *J(p.Add(a, v(u(l0))+16))
	if cd <= W {
		goto d
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	cf = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(h))) = cf
	*J(p.Add(a, u(g))) = ce
	aq = l0 + 40
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*B(p.Add(a, u(aq))) = b(cg)
	*B(p.Add(a, u(y))) = b(bd)
	goto d
r:
	if !(Y <= a0) {
		cF = *J(p.Add(a, u(l0)))
		cG = *J(p.Add(a, u(d)))
		*J(p.Add(a, u(l0))) = cG
		ay = l0 + 8
		cH = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		az = l0 + 40
		bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
		*B(p.Add(a, u(ay))) = b(bk)
		*J(p.Add(a, u(d))) = cF
		*B(p.Add(a, u(az))) = b(cH)
		goto c
	}
	cI = *J(p.Add(a, u(l0)))
	cJ = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = cJ
	aA = l0 + 8
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	C = l0 + 24
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, u(aA))) = b(bl)
	*J(p.Add(a, u(c))) = cI
	*B(p.Add(a, u(C))) = b(cK)
	cL = *J(p.Add(a, u(d)))
	cM = *J(p.Add(a, u(c)))
	if cM <= cL {
		goto c
	}
	cN = *J(p.Add(a, u(c)))
	cO = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	aB = l0 + 40
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	*B(p.Add(a, u(C))) = b(bm)
	*J(p.Add(a, u(d))) = cN
	*B(p.Add(a, u(aB))) = b(cP)
	goto c
m:
	if !(aa <= Z) {
		dw = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		dx = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(q))) = dx
		*J(p.Add(a, u(l0))) = dw
		aM = l0 + 40
		bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
		aN = l0 + 8
		dy = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
		*B(p.Add(a, u(aM))) = b(dy)
		*B(p.Add(a, u(aN))) = b(bw)
		goto b
	}
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	dA = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = dA
	*J(p.Add(a, u(l0))) = dz
	H = l0 + 24
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	aO = l0 + 8
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*B(p.Add(a, u(H))) = b(dB)
	*B(p.Add(a, u(aO))) = b(bx)
	dC = *J(p.Add(a, v(u(l0))+16))
	if dC <= Z {
		goto b
	}
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	dE = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(q))) = dE
	*J(p.Add(a, u(l))) = dD
	aP = l0 + 40
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*B(p.Add(a, u(aP))) = b(dF)
	*B(p.Add(a, u(H))) = b(by)
	goto b
u:
	e = 1
	goto a
g:
	aW = 16
	aX = r + aW
	if aX != l1 {
		O = r
		P = aX
		R = Q + aW
		T = aV
		aS = O
		r = P
		Q = R
		S = T
		goto n
	}
	goto u
h:
	U = l0 + aT + 48
	goto q
p:
	aT = I + -16
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8)))
	if ab < dI {
		I = aT
		goto o
	}
	goto h
	goto h
}
func Fn15113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bl, c, at, bm, K, t, l, au, av, f, aw, ax, bn, ay, az, aA i
	var aB, aC, bo, bp, bq, br, bs, bt, aD, aE, aF, bu, bv, bw, bx, aG i
	var by, bz, bA, bB, L, bC, bD, aH, n, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, aI, bN, bO, N, z, o, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, aJ, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, O, b9, ca i
	var e, d, P, cb, aK, cc, aL, q, w, V, W, aM, X, aN, aO, A i
	var aP, aQ, Y, aR, C, Z, aS, cd, ce, cf, D, cg, ch, aa, aT, Q i
	var aU, aV, ci, cj, E, aW, aX, g, ck, aY, aZ, ab, ac, cl, cm, a0 i
	var cn, co, x, y, ad, ae, a1, af, a2, a3, F, a4, a5, ag, a6, a7 i
	var ah, a8, ai, aj, cp, G, ak, H, cq, cr, al, a9, R, ba, bb, cs i
	var am, T, ct, cu, bc, bd, h, cv, be, bf, an, ao, cw, U, cx, bg i
	var cy, cz, bh, ap, bi, aq, ar, cA, as, cB, cC, cD, r, cE, cF, cG i
	var cH, cI, cJ, bj, cK, cL, cM, cN, cO, cP, s, cQ, cR, cS, cT, cU i
	var cV, cW, bk, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6 j
	_, _ = bw, cd
	bl = m.G0
	c = bl - 80
	m.G0 = c
	at = l1 + 4
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	K = c + 28
	t = bm + 12
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if l == 0 {
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if au != 0 {
		goto u
	}
	av = 9359917
v:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if aw != 0 {
		goto w
	}
	ax = 9359917
x:
	bn = Fn9471(m, av, ax)
	a = m.M
	if bn != 0 {
		t = l
		goto b
	}
	ay = *I(p.Add(a, k[2]))
	az = *I(p.Add(a, u(l0)))
	if az != 0 {
		goto y
	}
	aA = 9359917
z:
	aB = *I(p.Add(a, v(u(f))+4))
	if aB != 0 {
		goto A
	}
	aC = 9359917
B:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 112, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 32, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i, i) i)(m, ay, aA, aC)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto C
	}
	if bq != 0 {
		t = l
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	bt = *I(p.Add(a, v(u(f))+36))
	if bs|bt == 0 {
		t = l
		goto b
	}
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(aD)
	*I(p.Add(a, v(u(c))+52)) = aD
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	aE = *I(p.Add(a, v(u(f))+24))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bu = Fn9478(m, aE)
	a = m.M
	Fn26873(m, aF, c+40, aE, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn28764(m, c+40, 1409169, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(f))+32))
	by = Fn9478(m, aG)
	a = m.M
	Fn26873(m, aF, c+40, aG, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn9694(m, c+40)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	L = Fn9646(m, c+64, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = L
	Fn15114(m, c+4, at, L, c+60)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto h
	}
	aH = *I(p.Add(a, v(u(c))+4))
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 28, 8)))
	*J(p.Add(a, v(u(c))+16)) = cY
	n = Fn15115(m, c+24, aH+36)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto h
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bJ {
		goto D
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bL = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
D:
	bM = *I(p.Add(a, v(u(c))+20))
	aI = *I(p.Add(a, v(u(f))+56))
	*I(p.Add(a, v(u(c))+20)) = bM | aI
	bN = *I(p.Add(a, v(u(c))+16))
	bO = *I(p.Add(a, v(u(f))+36))
	*I(p.Add(a, v(u(c))+16)) = bN | bO
	if aI == 0 {
		goto i
	}
	N = f + 72
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if z == 0 {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if o == 0 {
		N = z
		goto d
	}
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 15, 1))))
	if bP < 0 {
		goto E
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = bQ
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = c0
F:
	*I(p.Add(a, v(u(c))+60)) = c + 64
	Fn15116(m, c+4, n, c+64, c+60)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto j
	}
	bV = *I(p.Add(a, u(o)))
	bW = *I(p.Add(a, v(u(c))+4))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 28, 4)))
	aJ = c + 64
	*I(p.Add(a, v(u(c))+60)) = aJ
	Fn15116(m, c+4, n, aJ, c+60)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto j
	}
	b3 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b3)), 28, 4))) = bV | bX
	b4 = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < b4 {
		N = z
		goto d
	}
	b5 = *I(p.Add(a, v(u(c))+64))
	b6 = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
	N = z
	goto d
a:
	cV = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if cW != 1 {
		goto G
	}
	bk = 0
	*I(p.Add(a, v(u(c))+52)) = bk
	*B(p.Add(a, v(u(c))+56)) = b(bk)
	cX = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, cX)
	a = m.M
G:
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
C:
	return
c:
	cP = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto H
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn15122(m, n, cQ)
	a = m.M
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn15122(m, n, cR)
	a = m.M
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 27, 1))))
	if -1 < cS {
		goto I
	}
	cT = *I(p.Add(a, v(u(s))+16))
	cU = *I(p.Add(a, v(u(s))+24))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
I:
	Fn9018(m, s, 32)
	a = m.M
H:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
e:
	cL = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < cM {
		goto J
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cO = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, cN, cO&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto c
t:
	m.G0 = c + 80
	return
u:
	av = au
	goto v
w:
	ax = aw
	goto x
y:
	aA = az
	goto z
A:
	aC = aB
	goto B
h:
	bF = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bG {
		goto K
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bI = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto a
i:
	b7 = Fn9694(m, c+40)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	O = Fn9646(m, c+4, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+60)) = O
	Fn15114(m, c+64, at, O, c+60)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(c))+64))
	c2 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = c2
	if e+28 == c+16 {
		goto k
	}
	d = e + 36
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if cb != 0 {
		goto L
	}
	am = P
M:
	if am == K {
		goto k
	}
	T = am
N:
	Fn15121(m, c+64, d, T+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto e
	}
	cu = *I(p.Add(a, v(u(c))+64))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bc != 0 {
		goto O
	}
	bd = e + 40
	an = bd
	ao = bd
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = an
	cw = *I(p.Add(a, v(u(c))+60))
	U = *I(p.Add(a, v(u(c))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = cw
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = U
	cx = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	if bg == 0 {
		goto P
	}
	*I(p.Add(a, u(d))) = bg
P:
	cy = *I(p.Add(a, v(u(d))+4))
	Fn13373(m, cy, U)
	a = m.M
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = cz + 1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if bh == 0 {
		goto Q
	}
	ap = bh
R:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if bi != 0 {
		ap = bi
		goto R
	}
	as = ap
S:
	if as != K {
		T = as
		goto N
	}
k:
	cB = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < cB {
		goto T
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cD = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
T:
	r = *I(p.Add(a, v(u(c))+28))
	if r == 0 {
		goto U
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn15122(m, n, cE)
	a = m.M
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn15122(m, n, cF)
	a = m.M
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 27, 1))))
	if -1 < cG {
		goto V
	}
	cH = *I(p.Add(a, v(u(r))+16))
	cI = *I(p.Add(a, v(u(r))+24))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
V:
	Fn9018(m, r, 32)
	a = m.M
U:
	cJ = i(*B(p.Add(a, v(u(c))+56)))
	if cJ != 1 {
		t = l
		goto b
	}
	bj = 0
	*I(p.Add(a, v(u(c))+52)) = bj
	*B(p.Add(a, v(u(c))+56)) = b(bj)
	cK = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, cK)
	a = m.M
	t = l
	goto b
E:
	bR = *I(p.Add(a, v(u(o))+4))
	bS = *I(p.Add(a, v(u(o))+8))
	Fn7948(m, c+64, bR, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	goto F
j:
	bZ = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < b0 {
		goto W
	}
	b1 = *I(p.Add(a, v(u(c))+64))
	b2 = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto c
L:
	aK = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, v(u(e))+36)) = e + 40
	cc = *I(p.Add(a, v(u(e))+40))
	*J(p.Add(a, v(u(e))+40)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+64)) = d
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if aL != 0 {
		goto X
	}
	q = aK
Y:
	*I(p.Add(a, v(u(c))+72)) = q
	*I(p.Add(a, v(u(c))+68)) = q
	if q == 0 {
		goto m
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if w != 0 {
		goto Z
	}
	aR = 0
aa:
	*I(p.Add(a, v(u(c))+68)) = aR
	if P == K {
		goto m
	}
	C = P
	Z = q
ab:
	aS = 16
	cd = Fn9696(m, Z+aS, C+aS)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto ac
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4))) = cj
	E = *I(p.Add(a, v(u(c))+72))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aW != 0 {
		goto ad
	}
	aX = e + 40
	ab = aX
	ac = aX
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = ab
	cl = *I(p.Add(a, v(u(c))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = cl
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = E
	cm = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	if a0 == 0 {
		goto ae
	}
	*I(p.Add(a, u(d))) = a0
ae:
	cn = *I(p.Add(a, v(u(d))+4))
	Fn13373(m, cn, E)
	a = m.M
	co = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = co + 1
	x = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+72)) = x
	if x == 0 {
		goto af
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if y != 0 {
		goto ag
	}
	a6 = 0
ah:
	*I(p.Add(a, v(u(c))+68)) = a6
af:
	a7 = *I(p.Add(a, v(u(C))+4))
	if a7 == 0 {
		goto ai
	}
	ah = a7
aj:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if a8 != 0 {
		ah = a8
		goto aj
	}
	G = ah
ak:
	if x == 0 {
		ak = G
		goto o
	}
	if G != K {
		C = G
		Z = x
		goto ab
	}
	ak = G
o:
	H = c + 64
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	Fn15122(m, cq, cr)
	a = m.M
	al = *I(p.Add(a, v(u(H))+4))
	if al == 0 {
		goto al
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if a9 == 0 {
		bb = al
		goto am
	}
	R = a9
an:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if ba != 0 {
		R = ba
		goto an
	}
	*I(p.Add(a, v(u(H))+4)) = R
	bb = R
am:
	cs = *I(p.Add(a, u(H)))
	Fn15122(m, cs, bb)
	a = m.M
al:
	am = ak
	goto M
X:
	q = aL
	goto Y
m:
	ak = P
	goto o
Z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if q != V {
		goto ao
	}
	*I(p.Add(a, u(w))) = 0
	W = w
ap:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if aM == 0 {
		Y = W
		goto f
	}
	X = aM
aq:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aN != 0 {
		X = aN
		goto aq
	}
	W = X
	goto ap
f:
	aR = Y
	goto aa
ao:
	aO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aO
	if V == aO {
		Y = w
		goto f
	}
	A = V
p:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aP != 0 {
		A = aP
		goto p
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if aQ != 0 {
		A = aQ
		goto p
	}
	Y = A
	goto f
ac:
	cf = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 64
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	Fn15122(m, cg, ch)
	a = m.M
	aa = *I(p.Add(a, v(u(D))+4))
	if aa == 0 {
		goto ar
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if aT == 0 {
		aV = aa
		goto as
	}
	Q = aT
at:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if aU != 0 {
		Q = aU
		goto at
	}
	*I(p.Add(a, v(u(D))+4)) = Q
	aV = Q
as:
	ci = *I(p.Add(a, u(D)))
	Fn15122(m, ci, aV)
	a = m.M
ar:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto e
ad:
	g = aW
q:
	ck = Fn15126(m, E+16, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ck) {
		goto au
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aY != 0 {
		g = aY
		goto q
	}
	ab = g
	ac = g
	goto n
av:
	ab = g
	ac = g + 4
	goto n
au:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aZ != 0 {
		g = aZ
		goto q
	}
	goto av
ag:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x != ad {
		goto aw
	}
	*I(p.Add(a, u(y))) = 0
	ae = y
ax:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if a1 == 0 {
		ag = ae
		goto g
	}
	af = a1
ay:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if a2 != 0 {
		af = a2
		goto ay
	}
	ae = af
	goto ax
g:
	a6 = ag
	goto ah
aw:
	a3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = a3
	if ad == a3 {
		ag = y
		goto g
	}
	F = ad
r:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if a4 != 0 {
		F = a4
		goto r
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if a5 != 0 {
		F = a5
		goto r
	}
	ag = F
	goto g
ai:
	ai = C
az:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ai != cp {
		ai = aj
		goto az
	}
	G = aj
	goto ak
O:
	h = bc
s:
	cv = Fn15126(m, cu+16, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(cv) {
		goto aA
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if be != 0 {
		h = be
		goto s
	}
	an = h
	ao = h
	goto l
aB:
	an = h
	ao = h + 4
	goto l
aA:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bf != 0 {
		h = bf
		goto s
	}
	goto aB
Q:
	aq = T
aC:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if aq != cA {
		aq = ar
		goto aC
	}
	as = ar
	goto S
}
func Fn16030(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var C, aE, c, aF, aG, aH, Z, aa, ab, ac, d, aI, o, aJ, aK, aL i
	var ad, aM, aN, aO, aP, ae, q, aQ, aR, af, aS, ag, ah, aT, aU, ai i
	var aV, aW, aX, aY, aj, aZ, a0, a1, a2, ak, a3, al, a4, a5, a6, a7 i
	var r, a8, am, a9, ba, bb, bc, bd, an, be, bf, bg, bh, bi, ao, bj i
	var bk, bl, bm, D, s, E, bn, bo, bp, bq, br, bs, g, t, F, bt i
	var bu, bv, bw, bx, by, h, w, G, bz, bA, bB, bC, bD, bE, l, x i
	var H, bF, bG, bH, bI, bJ, bK, K, y, L, bL, bM, bN, bO, bP, z i
	var bQ, bR, bS, ap, bT, bU, bV, bW, bX, bY, bZ, b0, b1, e, b2, b3 i
	var b4, aq, b5, ar, f, b6, b7, N, as, b8, O, at, b9, P, au, A i
	var av, Q, aw, R, ca, S, T, cb, V, W, cc, cd, ce, cf, cg, ch i
	var ci, ax, X, n, Y, cj, ck, cl, cm, cn, co, ay, cp, cq, cr, cs i
	var az, ct, cu i
	var aA, aB, aC, aD, cv, cw, cx j
	_, _, _, _ = cc, cf, ch, cl
	C = 0
	aE = m.G0
	c = aE - 1824
	m.G0 = c
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = aA & -262145
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 1))))
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 14840792, 4)))
	Z = 342530
	aa = Fn15140(m, c+608, aG, aH, Z, 11, Z, 8)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(C)
	*I(p.Add(a, v(u(c))+88)) = 9970296
	*I(p.Add(a, v(u(c))+92)) = C
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if ab == C {
		goto o
	}
	*I(p.Add(a, v(u(c))+92)) = ab
o:
	*I(p.Add(a, v(u(l1))+v(k[3]))) = c + 88
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aB
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = ac
	*J(p.Add(a, v(u(c))+32)) = aB
	*I(p.Add(a, v(u(c))+76)) = ac
	d = Fn24009(m, l1, aa, c+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = 0
	if d == o {
		e = o
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 100, 4)))
	aK = Fn28112(m, 17822512, l1, aJ, 9970056)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		e = o
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 260, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, ad, 35)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		e = o
		goto b
	}
	ae = 0
	q = *I(p.Add(a, v(u(d))+4))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 476, 4)))
	af = m.T0[aR].(func(*base.Module, i, i) i)(m, q, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 260, 4))) = ag
	if af != 0 {
		goto p
	}
	ah = 2
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 288, 4))) = ah
	if af != 0 {
		e = ae
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	*I(p.Add(a, v(u(d))+168)) = aT
	aC = 1000000
	aD = base.I64_div_u_s(l2, aC)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1808, 8))) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1816, 8))) = l2 - aD*aC
	aU = *I(p.Add(a, v(u(d))+48))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 144, 4)))
	m.T0[aW].(func(*base.Module, i, i))(m, ai, c+1808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(d))+48))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 24, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i, i) i)(m, aj, l3, l4, l10)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		e = 1
		goto b
	}
	ak = 1
	a3 = *I(p.Add(a, v(u(d))+48))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 32, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, j, i) i)(m, al, base.I64_extend_i32_u(l5), ak)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		e = ak
		goto b
	}
	r = 1
	a8 = *I(p.Add(a, v(u(d))+48))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	cv = j(*U(p.Add(a, base.MemoryEA(m, 0, 17711180, 4))))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	bb = m.T0[ba].(func(*base.Module, i, j, i) i)(m, am, cv, r)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		e = r
		goto b
	}
	bd = *I(p.Add(a, v(u(d))+48))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 24, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, an, l6, l7, l10)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		e = r
		goto b
	}
	bi = *I(p.Add(a, v(u(d))+48))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 24, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, ao, l8, l9, l10)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl < 0 {
		e = r
		goto b
	}
	D = *I(p.Add(a, v(u(d))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if E == 0 {
		goto r
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	bp = bn & (bo ^ -1)
	*B(p.Add(a, u(E))) = b(bp)
	bq = *I(p.Add(a, v(u(d))+48))
	g = bq
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if F == 0 {
		goto s
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	bv = bt & (bu ^ -1)
	*B(p.Add(a, u(F))) = b(bv)
	bw = *I(p.Add(a, v(u(d))+48))
	h = bw
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if G == 0 {
		goto t
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	bB = bz & (bA ^ -1)
	*B(p.Add(a, u(G))) = b(bB)
	bC = *I(p.Add(a, v(u(d))+48))
	l = bC
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if H == 0 {
		goto u
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	bH = bF & (bG ^ -1)
	*B(p.Add(a, u(H))) = b(bH)
	bI = *I(p.Add(a, v(u(d))+48))
	K = bI
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if L == 0 {
		goto v
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	bN = bL & (bM ^ -1)
	*B(p.Add(a, u(L))) = b(bN)
h:
	z = 6
w:
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 364, 4)))
	if u(bR) <= u(z) {
		goto x
	}
	bS = *I(p.Add(a, v(u(d))+48))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bS+z<<2)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 148, 4)))
	m.T0[bU].(func(*base.Module, i))(m, ap)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	z = z + 1
	goto w
i:
	*B(p.Add(a, v(u(l1))+v(k[4]))) = b(aF)
	*J(p.Add(a, v(u(l1))+1440)) = aA
	ct = *I(p.Add(a, v(u(c))+36))
	if -1 < ct {
		goto y
	}
	cu = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, cu)
	a = m.M
y:
	m.G0 = c + 1824
	return az
a:
	cq = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if -1 < cr {
		goto z
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9058(m, cs)
	a = m.M
z:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	return 0
j:
	Fn24010(m, l1, c+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	az = ay
	goto i
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 288, 4))) = Y
	*I(p.Add(a, v(u(n))+260)) = Y
	*I(p.Add(a, v(u(n))+220)) = Y
	cj = *I(p.Add(a, u(n)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 480, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, n)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, v(u(d))+4))
	Fn14731(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ay = X
	goto j
k:
	X = 1
	goto c
l:
	ax = 1
	if d == 0 {
		az = ax
		goto i
	}
	ay = ax
	goto j
m:
	f = Fn9626(m, c+16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = 0
	as = Fn64572(m, b7, 65536, N, N)
	a = m.M
	if as == N {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 1
A:
	b8 = *I(p.Add(a, u(f)))
	O = 0
	at = Fn64572(m, b8, 2, O, O)
	a = m.M
	if at == O {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 10013
B:
	b9 = *I(p.Add(a, u(f)))
	P = 0
	au = Fn64572(m, b9, 128, P, P)
	a = m.M
	if au == P {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 989
C:
	A = 23
D:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[5]))), 0, 1))))
	if av == 47 {
		goto n
	}
	if av == 92 {
		goto n
	}
	Q = -1
	aw = A + Q
	if aw != Q {
		A = aw
		goto D
	}
	R = Q
E:
	ca = *I(p.Add(a, u(f)))
	S = 0
	T = Fn64572(m, ca, 64, S, S)
	a = m.M
	if T == S {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 22 - R
	*I(p.Add(a, u(T))) = R + 513464
F:
	cb = *I(p.Add(a, u(f)))
	V = 0
	W = Fn64572(m, cb, 256, V, V)
	a = m.M
	if W == V {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 11
	*I(p.Add(a, u(W))) = 312875
G:
	*I(p.Add(a, v(u(c))+4)) = c + 96
	*I(p.Add(a, u(c))) = 342524
	cc = Fn9627(m, f, 10013, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto H
	}
	ch = Fn9629(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ar != 0 {
		goto k
	}
	goto l
I:
	aq = 1
	b5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if b5 != 0 {
		X = aq
		goto c
	}
	ar = aq
	goto m
b:
	b2 = *I(p.Add(a, v(u(l1))+v(k[3])))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[3]))) = b3
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if b4 == 0 {
		ar = e
		goto m
	}
	if e == 0 {
		goto l
	}
	goto k
p:
	ah = ag
	goto q
r:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if br != 1 {
		g = D
		goto d
	}
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 17, 1))) = b(bs)
	g = D
	goto d
s:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if bx != 1 {
		h = g
		goto e
	}
	by = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))) = b(by)
	h = g
	goto e
t:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if bD != 1 {
		l = h
		goto f
	}
	bE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(bE)
	l = h
	goto f
u:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if bJ != 1 {
		K = l
		goto g
	}
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 17, 1))) = b(bK)
	K = l
	goto g
v:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if bO != 1 {
		goto h
	}
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 17, 1))) = b(bP)
	goto h
x:
	bW = *I(p.Add(a, v(u(d))+4))
	bX = *I(p.Add(a, v(u(d))+56))
	bY = Fn14820(m, bW, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, v(u(l1))+v(k[3])))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[3]))) = b1
	if bY != 0 {
		goto I
	}
	X = 0
	goto c
n:
	R = A
	goto E
H:
	ce = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = Fn9629(m, f)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
}
func Fn17431(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, N, k, O, P, Q, R, S, T, U, V, h, W, X, Y, e j
	var Z, aa, f, d j
	var ab, c, ac, r, s, ad, ae, af, ag, t, w, ah, ai, aj, x, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, y, z, aH, aI, aJ, aK, A, C, aL, aM i
	var aN, D, aO, aP, aQ, aR, E, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, l, a2, a3, a4, a5, a6, a7, a8, a9, n, ba, bb, bc, bd, F i
	var be, bf, bg, G, bh, K, bi, bj, L, bk, bl, bm, bn, bo, o, bp i
	var bq, br, bs, bt, bu, bv, bw, q, bx, by, bz i
	g = 0
	ab = m.G0
	c = ab - 176
	m.G0 = c
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	switch ac {
	case 0, 1:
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
		d = g
	}
a:
	m.G0 = c + 176
	return d
c:
	bv = i(*B(p.Add(a, v(u(c))+160)))
	if bv != 1 {
		d = f
		goto a
	}
	bw = i(*B(p.Add(a, v(u(c))+140)))
	if bw&1 != 0 {
		d = f
		goto a
	}
	q = *I(p.Add(a, v(u(c))+136))
	if q == 0 {
		d = f
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	m.T0[by].(func(*base.Module, i))(m, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	d = f
	goto a
y:
	if bk == 0 {
		goto z
	}
	bs = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bs)
	f = 0
	goto c
e:
	bm = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))))
	if bn != 1 {
		goto g
	}
	bo = i(*B(p.Add(a, v(u(c))+140)))
	if bo&1 != 0 {
		goto g
	}
	o = *I(p.Add(a, v(u(c))+136))
	if o == 0 {
		goto g
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, o)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
g:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
b:
	return 0
A:
	bd = *I(p.Add(a, v(u(c))+124))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if F == 0 {
		goto B
	}
	be = *I(p.Add(a, v(u(c))+112))
	m.T0[F].(func(*base.Module, i))(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto C
	}
B:
	G = i(*B(p.Add(a, v(u(l0))+107)))
	bh = i(*B(p.Add(a, v(u(c))+131)))
	if bh == 1 {
		goto D
	}
	if -1 < k {
		f = k
		goto c
	}
	K = 255
	bi = i(*B(p.Add(a, v(u(c))+130)))
	if G&K == bi&K {
		f = k
		goto c
	}
D:
	bj = i(*H(p.Add(a, v(u(l0))+246)))
	if G&1 != 0 {
		goto E
	}
	L = 984307
F:
	bk = Fn17429(m, bj, L, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	goto y
m:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(y)
	*B(p.Add(a, v(u(c))+140)) = b(y)
	z = 0
	*I(p.Add(a, v(u(c))+136)) = z
	*I(p.Add(a, v(u(c))+132)) = z
	aH = Fn17425(m, l0, c+136, c+132)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	if aH == 0 {
		goto G
	}
	aJ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aJ)
	e = 0
d:
	a8 = i(*B(p.Add(a, v(u(c))+160)))
	if a8 != 1 {
		d = e
		goto a
	}
	a9 = i(*B(p.Add(a, v(u(c))+140)))
	if a9&1 != 0 {
		d = e
		goto a
	}
	n = *I(p.Add(a, v(u(c))+136))
	if n == 0 {
		d = e
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	m.T0[bb].(func(*base.Module, i))(m, n)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	d = e
	goto a
j:
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 232, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, l0, c+136, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		d = 0
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	aF = *I(p.Add(a, v(u(c))+136))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	d = base.I64_extend_i32_u(aE*100 + aF*10000 + aG)
	goto a
k:
	U = Fn13011(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = U
	goto a
l:
	T = Fn13012(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	d = T
	goto a
n:
	S = Fn13013(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = S
	goto a
o:
	R = Fn13010(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = R
	goto a
p:
	Q = Fn17326(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	d = Q
	goto a
q:
	P = Fn12074(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	d = P
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 774641
	*I(p.Add(a, u(c))) = 845431
	Fn52178(m, 4032, 0, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	d = g
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 899342
	*I(p.Add(a, v(u(c))+16)) = 845431
	Fn52178(m, 4032, 0, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = g
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 856374
	*I(p.Add(a, v(u(c))+32)) = 845431
	Fn52178(m, 4032, 0, c+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	d = g
	goto a
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 774496
	*I(p.Add(a, v(u(c))+48)) = 845431
	Fn52178(m, 4032, 0, c+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = g
	goto a
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 899271
	*I(p.Add(a, v(u(c))+64)) = 845431
	Fn52178(m, 4032, 0, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = g
	goto a
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 856335
	*I(p.Add(a, v(u(c))+80)) = 845431
	Fn52178(m, 4032, 0, c+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = g
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 850271
	*I(p.Add(a, v(u(c))+96)) = 845431
	Fn52178(m, 4032, 0, c+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto H
	}
	d = g
	goto a
i:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(r)
	*B(p.Add(a, v(u(c))+140)) = b(r)
	s = 0
	*I(p.Add(a, v(u(c))+136)) = s
	*I(p.Add(a, v(u(c))+132)) = s
	ad = Fn17425(m, l0, c+136, c+132)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if ad != 0 {
		af = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(af)
		f = 0
		goto c
	}
	ag = i(*B(p.Add(a, v(u(l0))+106)))
	if ag != 0 {
		f = 0
		goto c
	}
	t = *I(p.Add(a, v(u(c))+132))
	if t != 0 {
		N = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		f = N
		goto c
	}
	w = 0
	*B(p.Add(a, v(u(c))+131)) = b(w)
	*B(p.Add(a, v(u(c))+130)) = b(w)
	*I(p.Add(a, v(u(c))+124)) = 10034940
	*I(p.Add(a, v(u(c))+120)) = 9775
	k = Fn28919(m, c+136, c+112, c+131, c+130)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto A
	}
	ai = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if x == 0 {
		goto I
	}
	ak = *I(p.Add(a, v(u(c))+112))
	m.T0[x].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto J
	}
I:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto e
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto b
K:
	if aX == 0 {
		goto L
	}
	a5 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a5)
	e = 0
	goto d
f:
	aZ = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))))
	if a0 != 1 {
		goto h
	}
	a1 = i(*B(p.Add(a, v(u(c))+140)))
	if a1&1 != 0 {
		goto h
	}
	l = *I(p.Add(a, v(u(c))+136))
	if l == 0 {
		goto h
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	m.T0[a3].(func(*base.Module, i))(m, l)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto M
	}
h:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
G:
	aK = i(*B(p.Add(a, v(u(l0))+106)))
	if aK != 0 {
		e = 0
		goto d
	}
	A = *I(p.Add(a, v(u(c))+132))
	if A != 0 {
		V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		e = V
		goto d
	}
	C = 0
	*B(p.Add(a, v(u(c))+131)) = b(C)
	*B(p.Add(a, v(u(c))+130)) = b(C)
	*I(p.Add(a, v(u(c))+124)) = 10035020
	*I(p.Add(a, v(u(c))+120)) = 9776
	h = Fn28919(m, c+136, c+112, c+131, c+130)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto N
	}
	aR = *I(p.Add(a, v(u(c))+124))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	if E == 0 {
		goto O
	}
	aS = *I(p.Add(a, v(u(c))+112))
	m.T0[E].(func(*base.Module, i))(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto P
	}
O:
	aV = i(*B(p.Add(a, v(u(c))+131)))
	if aV != 0 {
		goto Q
	}
	if h == 0 {
		e = h
		goto d
	}
	if v(h+-1901) < 255 {
		e = h
		goto d
	}
Q:
	aW = i(*H(p.Add(a, v(u(l0))+246)))
	aX = Fn17429(m, aW, 833244, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	goto K
N:
	aM = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if D == 0 {
		goto R
	}
	aO = *I(p.Add(a, v(u(c))+112))
	m.T0[D].(func(*base.Module, i))(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto S
	}
R:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto f
S:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto b
L:
	a6 = i(*B(p.Add(a, v(u(l0))+106)))
	if a6 != 0 {
		e = 0
		goto d
	}
	a7 = *I(p.Add(a, v(u(l0))+252))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8)))
	e = Y
	goto d
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	L = 984290
	goto F
z:
	bt = i(*B(p.Add(a, v(u(l0))+106)))
	if bt != 0 {
		f = 0
		goto c
	}
	bu = *I(p.Add(a, v(u(l0))+252))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	f = aa
	goto c
}
func Fn18657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, bB, d, ao, ap, n, bC, bD, bE, bF, bG, bH, bI, aq, ar, as i
	var bJ, H, at, bK, au, av, K, bL, bM, bN, aw, ax, f, bO, e, o i
	var bP, ay, az, q, L, bQ, N, O, bR, bS, g, bT, h, r, bU, aA i
	var aB, aC, c, aD, bV, bW, P, Q, R, aE, T, s, aF, bX, aG, U i
	var V, aH, aI, aJ, aK, aL, bY, W, l, aM, aN, t, aO, w, aP, X i
	var aQ, x, aR, y, Y, Z, aa, aS, aT, aU, aV, aW, ab, ac, aX, z i
	var aY, ad, aZ, ae, af, a0, a1, A, bZ, b0, a2, a3, ag, b1, b2, b3 i
	var b4, b5, b6, b7, b8, b9, a4, ah, a5, a6, a7, a8, ca, a9, cb, ai i
	var aj, cc, ba, bb, bc, bd, ak, cd, ce, cf, be, bf, bg, cg, ch, bh i
	var bi, bj, bk, ci, al, cj, ck, cl, k i
	var cm, C, bl, D, bm, bn, cn, bo, bp, am, bq, br, bs, E, bt, bu j
	var an, bv, bw, bx, F, by, bz, bA j
	_, _, _ = bL, b1, b4
	G = 0
	bB = m.G0
	d = bB - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(G)
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, v(u(l0))+4))
	if ao == ap {
		H = G
		goto f
	}
	n = ao
l:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cm = *J(p.Add(a, v(u(l0))+344))
	bD = *I(p.Add(a, v(u(l0))+4))
	bE = *I(p.Add(a, u(l0)))
	bF = base.I32_div_s(bD-bE, i(40))
	bG = Fn10167(m, bC, l1, cm, n, base.B2i32(1 < u(bF)), l0+452)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 72, 4)))
	if bG != 0 {
		goto g
	}
	if aq == 3 {
		goto g
	}
	ar = n + 40
	if ar == ap {
		goto m
	}
	n = ar
	goto l
b:
	m.G0 = d + 16
	return k
f:
	at = l0 + 368
	bK = *I(p.Add(a, v(u(l0))+376))
	au = *I(p.Add(a, v(u(l0))+372))
	av = bK - au
	K = H + 10
	if u(K) <= u(av) {
		ax = av
		f = au
		goto n
	}
	bL = Fn52151(m, at, K)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+376))
	aw = *I(p.Add(a, v(u(l0))+372))
	ax = bN - aw
	f = aw
n:
	if u(ax) < u(K) {
		goto o
	}
	bO = *I(p.Add(a, v(u(l0))+452))
	e = *I(p.Add(a, v(u(l0))+456))
	if u(e) < 128 {
		goto p
	}
	o = f
	C = base.I64_extend_i32_u(e)
q:
	bP = base.I32_wrap_i64(C) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(bP)
	ay = o + 1
	bl = j(v(C) >> 7)
	if 16383 < v(C) {
		o = ay
		C = bl
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(bl)
	q = o + 2
r:
	if e == 0 {
		L = q
		goto h
	}
	base.MemoryCopy(m, q, bO, e)
	L = q
h:
	*I(p.Add(a, v(u(d))+8)) = f
	aC = L + e - f
s:
	c = *I(p.Add(a, v(u(l0))+448))
	*I(p.Add(a, v(u(d))+4)) = 0
	aD = Fn16603(m, c, d+8, d+4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	bn = Fn18658(m, aD)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	P = base.I32_wrap_i64(bn)&255 | 256
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	cn = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 1))))
	R = base.I32_wrap_i64(j(v(bn) >> (uint(cn) % 64)))
	aE = Q + R<<3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if u(T) < u(P) {
		aZ = R
		ae = aE
		af = P
		a0 = T
		goto t
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aF = s + 1
	bX = *I(p.Add(a, v(u(c))+20))
	aG = *I(p.Add(a, u(c)))
	U = R
	V = P
	aH = T
u:
	if V != aH {
		goto i
	}
	aI = 3
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q+U<<(uint(aI)%32))), 4, 4)))
	aK = i(u(aJ) >> 9)
	aL = aG + aK<<2
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	W = aJ & 511
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bY+W<<(uint(aI)%32))), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bo = base.I64_extend_i32_u(aM)
	if aM < 0 {
		goto v
	}
	w = aF
	E = bo & 255
d:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	bt = base.I64_extend_i32_u(aP)
	X = base.I32_wrap_i64(E)
	if aP < 0 {
		goto w
	}
	y = l + 1
	F = bt & 255
e:
	if X != base.I32_wrap_i64(F) {
		goto i
	}
	Y = 0
	if X == Y {
		ab = Y
		goto j
	}
	Z = w
	aa = y
	aS = X
x:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aT != aU {
		goto y
	}
	aV = 1
	aW = aS + -1
	if aW != 0 {
		Z = Z + aV
		aa = aa + aV
		aS = aW
		goto x
	}
	ab = Y
j:
	if ab == 0 {
		goto z
	}
i:
	ac = V + 256
	aX = U + 1
	if aX == bX {
		goto A
	}
	z = aX
B:
	aY = Q + z<<3
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if u(ac) <= u(ad) {
		U = z
		V = ac
		aH = ad
		goto u
	}
	aZ = z
	ae = aY
	af = ac
	a0 = ad
t:
	a1 = *I(p.Add(a, v(u(c))+12))
	A = a1 + -1
	bZ = *I(p.Add(a, v(u(c))+24))
	if u(a1) <= u(bZ) {
		goto C
	}
	Fn18659(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
D:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	ak = *I(p.Add(a, v(u(l0))+448))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	ce = *I(p.Add(a, u(ak)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	be = (cd-ce)<<10 + cf<<3
	if u(be) < u(bd) {
		goto E
	}
	bf = 1
	*B(p.Add(a, v(u(d))+15)) = b(bf)
	bg = bf
F:
	cg = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(l0))+388)) = bg
	ch = *I(p.Add(a, v(u(l0))+372))
	*I(p.Add(a, v(u(l0))+372)) = ch + aC
	bh = 0
	bi = cg
	bj = i(u(A) >> 9)
	bk = A & 511
G:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	al = Fn18650(m, at, l0+408, l0+16, bh, ci, d+15)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(bi+bj<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ck+bk<<3)), 4, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = al
	if al == 0 {
		k = 2
		goto b
	}
	cl = i(*B(p.Add(a, v(u(d))+15)))
	k = cl
	goto b
m:
	bJ = *I(p.Add(a, v(u(l0))+456))
	H = bJ
	goto f
g:
	if aq == 3 {
		goto H
	}
	as = 0
I:
	k = as
	goto b
a:
	return 0
H:
	as = 2
	goto I
o:
	bQ = *I(p.Add(a, v(u(l0))+416))
	N = *I(p.Add(a, v(u(l0))+412))
	O = (H + 17) & -8
	if u(bQ-N) < u(O) {
		goto J
	}
	*I(p.Add(a, v(u(l0))+412)) = N + O
	g = N
K:
	if g != 0 {
		goto L
	}
	k = 2
	goto b
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(e)
	az = f + 1
	if e == 0 {
		L = az
		goto h
	}
	q = az
	goto r
J:
	bR = Fn52150(m, l0+408, O)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = bR
	goto K
L:
	bT = *I(p.Add(a, v(u(l0))+452))
	h = *I(p.Add(a, v(u(l0))+456))
	if u(h) < 128 {
		goto M
	}
	r = g
	D = base.I64_extend_i32_u(h)
N:
	bU = base.I32_wrap_i64(D) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(bU)
	aA = r + 1
	bm = j(v(D) >> 7)
	if 16383 < v(D) {
		r = aA
		D = bm
		goto N
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(bm)
	aB = r + 2
O:
	if h == 0 {
		goto k
	}
	base.MemoryCopy(m, aB, bT, h)
k:
	*I(p.Add(a, v(u(d))+8)) = g
	aC = 0
	goto s
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	if h == 0 {
		goto k
	}
	aB = g + 1
	goto O
C:
	if a0 != 0 {
		goto P
	}
	ba = ae
	bb = af
	bc = A
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8))) = base.I64_extend_i32_u(bc)<<32 | base.I64_extend_i32_u(bb)
	goto D
z:
	b7 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = b7 + -1
	if l2 == 0 {
		goto R
	}
	k = 0
	goto b
c:
	a2 = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	if a2 == 0 {
		goto S
	}
	m.ExcPending = 1
	goto a
v:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	bp = base.I64_extend_i32_u(aN)&255<<7 | bo&127
	if !(aN <= -1) {
		w = s + 2
		E = bp
		goto d
	}
	t = s + 3
	am = 14
	bq = bp
T:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+-1)), 0, 1))))
	br = (base.I64_extend_i32_u(aO)&255+-1)<<(uint(am)%64) + bq
	if 0 <= aO {
		w = t
		E = br
		goto d
	}
	bs = am + 7
	if bs != 70 {
		t = t + 1
		am = bs
		bq = br
		goto T
	}
	w = 0
	E = 0
	goto d
w:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	bu = base.I64_extend_i32_u(aQ)&255<<7 | bt&127
	if -1 < aQ {
		goto U
	}
	x = l + 3
	an = 14
	bv = bu
V:
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+-1)), 0, 1))))
	bw = (base.I64_extend_i32_u(aR)&255+-1)<<(uint(an)%64) + bv
	if 0 <= aR {
		y = x
		F = bw
		goto e
	}
	bx = an + 7
	if bx != 70 {
		x = x + 1
		an = bx
		bv = bw
		goto V
	}
	y = 0
	F = 0
	goto e
U:
	y = l + 2
	F = bu
	goto e
y:
	ab = aT - aU
	goto j
A:
	z = 0
	goto B
S:
	a3 = i(by)
	m.G0 = d
	ag = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 10109016
	*I(p.Add(a, u(ag))) = 0
	b1 = Fn9026(m, a3)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if b3 != 1 {
		goto W
	}
	b4 = Fn9042(m, a3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	k = 2
	goto b
W:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
R:
	b8 = *I(p.Add(a, u(aL)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+W<<3)), 4, 4)))
	bh = b9
	bi = aG
	bj = aK
	bk = W
	goto G
P:
	a4 = aZ
	ah = ae
	a5 = af
	a6 = A
X:
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	bA = 32
	*J(p.Add(a, u(ah))) = base.I64_extend_i32_u(a6)<<(uint(bA)%64) | base.I64_extend_i32_u(a5)
	a7 = base.I32_wrap_i64(bz) + 256
	a8 = base.I32_wrap_i64(j(v(bz) >> (uint(bA) % 64)))
	ca = *I(p.Add(a, v(u(c))+16))
	a9 = a4 + 1
	cb = *I(p.Add(a, v(u(c))+20))
	if a9 == cb {
		goto Y
	}
	ai = a9
Z:
	aj = ca + ai<<3
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if cc != 0 {
		a4 = ai
		ah = aj
		a5 = a7
		a6 = a8
		goto X
	}
	ba = aj
	bb = a7
	bc = a8
	goto Q
Y:
	ai = 0
	goto Z
E:
	bg = bd - be
	goto F
}
func Fn19053(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var aC, aD, T, U, V, C, W, X, aE, Y, t, Z, w, aa, ab, E i
	var h, x, bV, bW, bX, aF, aG, aH, aI, bY, bZ, aJ, e, aK, y, c i
	var ac, aL, b0, aM, G, aN, aO, K, aP, aQ, b1, ad, aR, b2, aS, aT i
	var g, q, b3, aU, aV, b4, aW, ae, b5, af, aX, b6, aY, aZ, a0, b7 i
	var b8, b9, a1, a2, ca, a3, a4, cb, a5, ag, cc, a6, cd, ce, cf, cg i
	var ch, ci, a7, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, a8, ct, cu i
	var cv, cw, cx, a9, cy, cz, cA, cB, cC, k, ba, ah, ai, aj, ak, al i
	var am, an, bb, L, ao, N, bc, bd, ap, be, bf, bg, cD, aq, bh, O i
	var ar, cE, cF, P, bi, cG, bj, bk, Q, bl, bm, bn, cH, bo, cI, b i
	var cJ, cK, cL, cM, cN, cO, cP, cQ, as, cR, bp, cS, cT, cU, cV, cW i
	var cX, cY, bq, cZ, c0, c1, c2, c3, br, c4, c5, c6, c7, c8, c9, da i
	var db, dc, dd, de, df, dg, dh, di, dj, dk, bs i
	var at, au, R, z, r, bt, bu, bv, l, bw, s, av, aw, bx, by, bz d
	var ax, ay, n, S, bA, az, bB, bC, bD, bE, bF, A, dl, o, aA, bG d
	var dm, aB, bH, dn, bI, bJ, bK, do, bL j
	var dp, dq, dr, bM, bN, bO, bP, bQ, bR, bS, bT, bU f
	_, _ = cB, dj
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aC == 0 {
		return d(-1)
	}
	aD = *I(p.Add(a, u(l1)))
	T = l0
	U = l1
	V = l2
	C = aD
	W = aD + aC<<2
	at = d(-1)
	X = 0
	au = d(1)
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 8)))
	aB = 0
	Y = 0
s:
	if base.I32_wrap_i64(j(v(dm)>>(uint(aB)%64)))&1 == 0 {
		goto t
	}
	t = T
	Z = U
	w = V
	aa = C
	ab = W
	R = at
	E = X
	z = au
	h = aE
	x = Y
u:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 160, 4)))
	r = Fn19055(m, t, h, x)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if base.F64_lt(r, d(1)) != 0 {
		s = r
		k = 1
		goto c
	}
	aF = x * 112
	aG = bW + aF
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 88, 4)))
	if aH == 0 {
		goto v
	}
	dp = *F(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if base.F32_ne(dp, f(-1)) != 0 {
		goto w
	}
v:
	aI = *I(p.Add(a, v(u(aG))+60))
	if aI == 0 {
		goto b
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if bY == 0 {
		goto b
	}
w:
	bZ = *I(p.Add(a, v(u(h))+24))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 160, 4)))
	e = aJ + aF
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aK == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	bH = 2305843009213693951
	c = 0
	ac = 24
x:
	if y == 0 {
		goto y
	}
	dq = *F(p.Add(a, base.MemoryEA(m, v(u(y+c<<2)), 0, 4)))
	if base.F32_ne(dq, f(-1)) != 0 {
		goto z
	}
y:
	aL = *I(p.Add(a, v(u(e))+60))
	if aL == 0 {
		goto b
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aL+c<<2)), 0, 4)))
	if b0 == 0 {
		goto b
	}
z:
	aM = *I(p.Add(a, v(u(e))+52))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aM+c*24)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aN == 0 {
		goto g
	}
	aO = *I(p.Add(a, v(u(w))+4))
	K = aO
A:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if aQ == 0 {
		goto h
	}
	b1 = *I(p.Add(a, v(u(aP))+4))
	ad = b1
	aR = aQ << 2
B:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if G == b2 {
		goto C
	}
	aS = aR + -4
	if aS == 0 {
		goto h
	}
	ad = ad + 4
	aR = aS
	goto B
D:
	if base.F64_ge(n, d(0)) == 0 {
		goto E
	}
	if base.F64_lt(S, n) != 0 {
		goto F
	}
	bA = n
G:
	return bA
i:
	bf = bd + 4
	if bf != ap {
		T = ao
		U = N
		V = bc
		C = bf
		W = ap
		at = n
		X = be
		au = S
		goto r
	}
	goto D
H:
	ao = T
	N = U
	bc = V
	bd = C
	ap = W
	n = at
	be = X
	S = au
	goto i
t:
	bL = aB + 1
	if bL != 64 {
		aB = bL
		Y = Y + 1
		goto s
	}
	goto H
a:
	return d(0)
j:
	do = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 64, 8)))
	bb = x
I:
	L = bb + 1
	if 63 < u(L) {
		ao = ah
		N = ai
		bc = aj
		bd = ak
		ap = al
		n = ax
		be = am
		S = ay
		goto i
	}
	if base.B2i32(j(v(do)>>(uint(base.I64_extend_i32_u(L))%64))&1 == 0) == 0 {
		t = ah
		Z = ai
		w = aj
		aa = ak
		ab = al
		R = ax
		E = am
		z = ay
		h = an
		x = L
		goto u
	}
	bb = L
	goto I
k:
	if ba == E {
		goto J
	}
	bz = R
K:
	ah = t
	ai = Z
	aj = w
	ak = aa
	al = ab
	ax = bz
	am = E
	ay = bx
	an = h
	goto j
c:
	if base.F64_lt(r, z) != 0 {
		goto L
	}
	av = z
M:
	if u(E) < u(k) {
		ah = t
		ai = Z
		aj = w
		ak = aa
		al = ab
		ax = s
		am = k
		ay = av
		an = h
		goto j
	}
	aw = s
	ba = k
	bx = av
	goto k
b:
	if base.F64_lt(r, z) != 0 {
		goto N
	}
	bw = z
O:
	aw = d(-1)
	ba = 0
	bx = bw
	goto k
l:
	bJ = bI & bH
	if c == 0 {
		goto P
	}
	if v(base.I64_popcnt(bJ)) < 2 {
		goto b
	}
P:
	g = c + 1
	if h != G {
		goto m
	}
	if x == 0 {
		goto n
	}
	q = aJ
Q:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(b3) <= u(c) {
		goto e
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 4)))
	if aU == 0 {
		goto R
	}
	dr = *F(p.Add(a, base.MemoryEA(m, v(u(aU+c<<2)), 0, 4)))
	if base.F32_ne(dr, f(-1)) != 0 {
		goto S
	}
R:
	aV = *I(p.Add(a, v(u(q))+60))
	if aV == 0 {
		goto e
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aV+c<<2)), 0, 4)))
	if b4 == 0 {
		goto e
	}
S:
	aW = *I(p.Add(a, v(u(q))+52))
	ae = aW
T:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = aM
	aX = ac
U:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b5 == b6 {
		goto V
	}
	aY = aX + -24
	if aY == 0 {
		goto e
	}
	af = af + 24
	aX = aY
	goto U
g:
	bI = 0
	goto l
h:
	aT = K + 16
	if aT != aO+aN<<4 {
		K = aT
		goto A
	}
	goto g
C:
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	bI = dn
	goto l
m:
	if u(g) < u(aK) {
		bH = bJ
		c = g
		ac = ac + 24
		goto x
	}
	goto b
n:
	if c != 0 {
		goto W
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(b8)), 96, 8)))
	if base.B2i32(bK == 0) == 0 {
		goto X
	}
	l = d(1)
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6936, 4)))
	if ag == 0 {
		s = l
		k = g
		goto c
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if cc == 0 {
		s = l
		k = g
		goto c
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 244, 4)))
	if a6 == 0 {
		s = l
		k = g
		goto c
	}
	cd = Fn9639(m, a6+56, 1527258, 9)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn8119(m, cd, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9639(m, cf, 1510798, 33)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(e))+56))
	cj = Fn9478(m, a7)
	a = m.M
	ck = Fn9639(m, ch, a7, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9639(m, ck, 1509791, 18)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn8130(m, cm, l)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn9639(m, co, 1527383, 16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 232, 4)))
	ct = Fn9478(m, a8)
	a = m.M
	cu = Fn9639(m, cq, a8, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9639(m, cu, 1409169, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	cy = Fn9478(m, a9)
	a = m.M
	cz = Fn9639(m, cw, a9, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn9639(m, cz, 9359890, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	s = l
	k = g
	goto c
e:
	a0 = q + 112
	if a0 != e {
		q = a0
		goto Q
	}
	goto n
V:
	aZ = ae + 24
	if aZ != aW+g*24 {
		ae = aZ
		goto T
	}
	goto m
W:
	a2 = c << 2
	bP = *F(p.Add(a, base.MemoryEA(m, v(u(y+a2)), 0, 4)))
	if base.F32_ne(bP, f(-1)) != 0 {
		bR = bP
		goto Y
	}
	ca = *I(p.Add(a, v(u(e))+60))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ca+a2)), 0, 4)))
	if a3 != 0 {
		goto Z
	}
	bQ = f(-1)
aa:
	bR = bQ
Y:
	a4 = (c + -1) << 2
	bS = *F(p.Add(a, base.MemoryEA(m, v(u(y+a4)), 0, 4)))
	if base.F32_ne(bS, f(-1)) != 0 {
		bU = bS
		goto ab
	}
	cb = *I(p.Add(a, v(u(e))+60))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(cb+a4)), 0, 4)))
	if a5 != 0 {
		goto ac
	}
	bT = f(-1)
ad:
	bU = bT
ab:
	l = base.F64_div(base.F64_promote_f32(bR), base.F64_promote_f32(bU))
	goto o
X:
	bM = *F(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if base.F32_ne(bM, f(-1)) != 0 {
		bO = bM
		goto ae
	}
	b9 = *I(p.Add(a, v(u(e))+60))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if a1 != 0 {
		goto af
	}
	bN = f(-1)
ag:
	bO = bN
ae:
	bt = base.F64_div(base.F64_promote_f32(bO), base.F64_convert_i64_u(bK))
	bu = d(1)
	if base.F64_lt(bt, bu) != 0 {
		goto ah
	}
	bv = bu
ai:
	l = bv
	goto o
af:
	bN = base.F32_convert_i32_u(a1)
	goto ag
ah:
	bv = bt
	goto ai
Z:
	bQ = base.F32_convert_i32_u(a3)
	goto aa
ac:
	bT = base.F32_convert_i32_u(a5)
	goto ad
N:
	bw = r
	goto O
L:
	av = r
	goto M
J:
	if base.F64_lt(R, aw) != 0 {
		goto aj
	}
	by = R
ak:
	bz = by
	goto K
aj:
	by = aw
	goto ak
E:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if bg == 0 {
		bG = n
		goto al
	}
	cD = *I(p.Add(a, u(N)))
	az = n
	aq = cD
	bh = bg << 2
am:
	bB = d(-1)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 104, 2))))
	cF = m.G0
	P = cF - 16
	m.G0 = P
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if bi == 0 {
		goto p
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 584, 1))))
	if cG != 0 {
		goto p
	}
	bk = ar + 4
an:
	Q = 0
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bl == Q {
		b = Q
		goto f
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 8, 4)))
	if bm == 0 {
		b = Q
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	if bn == 0 {
		b = Q
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = cE
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 4)))
	bo = Fn16383(m, cH, P+12)
	a = m.M
	if bo == 0 {
		goto q
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 12, 4)))
	b = cI
f:
	m.G0 = P + 16
	if b == 0 {
		o = bB
		goto d
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 20, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if cL != 0 {
		goto ao
	}
	if base.F64_eq(bC, d(0)) != 0 {
		o = bB
		goto d
	}
ao:
	cN = *I(p.Add(a, u(b)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 20, 4)))
	cP = m.T0[cO].(func(*base.Module, i) i)(m, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bD = base.F64_convert_i32_u(cP)
	bE = d(1)
	if base.F64_gt(bD, bE) != 0 {
		goto ap
	}
	bF = bE
aq:
	A = base.F64_div(base.F64_sub(d(1), bC), bF)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 6936, 4)))
	if as == 0 {
		o = A
		goto d
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if cR == 0 {
		o = A
		goto d
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 244, 4)))
	if bp == 0 {
		o = A
		goto d
	}
	cS = Fn9639(m, bp+56, 1509810, 26)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn8130(m, cS, A)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn9639(m, cU, 1527425, 11)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *I(p.Add(a, v(u(O))+24))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 232, 4)))
	cZ = Fn9478(m, bq)
	a = m.M
	c0 = Fn9639(m, cW, bq, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn9639(m, c0, 1409169, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(O))+40))
	c4 = Fn9478(m, br)
	a = m.M
	c5 = Fn9639(m, c2, br, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn9639(m, c5, 1519880, 24)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *I(p.Add(a, u(b)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 20, 4)))
	db = m.T0[da].(func(*base.Module, i) i)(m, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn8123(m, c7, db)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn9639(m, dd, 1516552, 39)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dl = *D(p.Add(a, v(u(b))+16))
	dh = Fn8130(m, df, base.F64_sub(d(1), dl))
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn9639(m, dh, 9329981, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	o = A
d:
	if base.F64_lt(az, o) != 0 {
		goto ar
	}
	aA = az
as:
	bs = bh + -4
	if bs != 0 {
		az = aA
		aq = aq + 4
		bh = bs
		goto am
	}
	bG = aA
al:
	return bG
F:
	bA = S
	goto G
q:
	b = 0
	goto f
p:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if bj == 0 {
		goto q
	}
	bk = bj + 248
	goto an
ap:
	bF = bD
	goto aq
ar:
	aA = o
	goto as
}
func Fn22161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, aa, e, H, ab, ac, l, n, s, ad, ae, af, ag, t, ah, ai i
	var I, g, f, aj, w, ak, al, am, x, an, ao, y, ap, aq, ar, as i
	var b, c, h, K, a1, at, z, au, av, aw, ax, ay, A, az, B, aA i
	var aB, aC, aD, C, aE, aF, D, aG, aH, k, o, aI, E, aJ, aK, aL i
	var F, aM, aN, aO, aP, aQ, L, q, N, O, P, Q, R, G, r, aR i
	var S, aS, aT, aU, aV, d i
	var a2, a3, a4, a5, a6, a7, aW, T, a8, a9, ba, bb, bc, bd, be, bf j
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	var bw, U, V, aX, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aY, W, cb, cc j
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs j
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI j
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY j
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de j
	var df, X, Y, aZ, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr j
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, Z, dC, dD, dE, dF, dG j
	a0 = m.G0
	aa = a0 - 304
	m.G0 = aa
	e = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	k = l0 + 16
	o = l0 + 32
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	Y = *J(p.Add(a, v(u(l0))+16))
	aZ = *J(p.Add(a, u(l0)))
	if Y < aZ {
		goto m
	}
	if Y <= X {
		goto b
	}
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(o))) = dh
	*J(p.Add(a, u(k))) = dg
	aI = l0 + 40
	di = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	E = l0 + 24
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(aI))) = dj
	*J(p.Add(a, u(E))) = di
	dk = *J(p.Add(a, u(k)))
	if aZ <= dk {
		goto b
	}
	dl = *J(p.Add(a, u(k)))
	dm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = dm
	*J(p.Add(a, u(l0))) = dl
	dn = *J(p.Add(a, u(E)))
	aJ = l0 + 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(E))) = do
	*J(p.Add(a, u(aJ))) = dn
b:
	aO = l0 + 48
	if aO == l1 {
		d = e
		goto a
	}
	aP = 0
	L = o
	N = aO
	P = aP
	R = aP
	aQ = L
	q = N
	O = P
	Q = R
n:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	if dC <= Z {
		aT = Q
		goto g
	}
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	G = O
o:
	r = l0 + G
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8))) = dE
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+48)), 0, 8))) = dF
	if G != -32 {
		goto p
	}
	S = l0
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = dD
	*J(p.Add(a, u(S))) = Z
	aS = Q + 1
	if aS != 8 {
		aT = aS
		goto g
	}
	d = base.B2i32(q+16 == l1)
a:
	m.G0 = aa + 304
	return d
l:
	b = l0 + 16
	c = l0 + 32
	h = l0 + 48
	K = l1 + -16
	a1 = m.G0
	at = a1 - 192
	m.G0 = at
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if W < cb {
		goto r
	}
	if W <= aY {
		goto c
	}
	cc = *J(p.Add(a, u(b)))
	cd = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cd
	z = l0 + 24
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	au = l0 + 40
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(z))) = cf
	*J(p.Add(a, u(c))) = cc
	*J(p.Add(a, u(au))) = ce
	cg = *J(p.Add(a, u(b)))
	ch = *J(p.Add(a, u(l0)))
	if ch <= cg {
		goto c
	}
	ci = *J(p.Add(a, u(l0)))
	cj = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cj
	av = l0 + 8
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	cl = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(av))) = cl
	*J(p.Add(a, u(b))) = ci
	*J(p.Add(a, u(z))) = ck
c:
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	cB = *J(p.Add(a, u(c)))
	if cB <= cA {
		goto f
	}
	cC = *J(p.Add(a, u(c)))
	cD = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = cD
	B = l0 + 40
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	aA = l0 + 56
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, u(B))) = cF
	*J(p.Add(a, u(h))) = cC
	*J(p.Add(a, u(aA))) = cE
	cG = *J(p.Add(a, u(c)))
	cH = *J(p.Add(a, u(b)))
	if cH <= cG {
		goto f
	}
	cI = *J(p.Add(a, u(b)))
	cJ = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cJ
	aB = l0 + 24
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cL = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(aB))) = cL
	*J(p.Add(a, u(c))) = cI
	*J(p.Add(a, u(B))) = cK
	cM = *J(p.Add(a, u(b)))
	cN = *J(p.Add(a, u(l0)))
	if cN <= cM {
		goto f
	}
	cO = *J(p.Add(a, u(l0)))
	cP = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cP
	aC = l0 + 8
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 24
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cR
	*J(p.Add(a, u(b))) = cO
	*J(p.Add(a, u(aD))) = cQ
f:
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	cT = *J(p.Add(a, u(h)))
	if cT <= cS {
		goto e
	}
	cU = *J(p.Add(a, u(h)))
	cV = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(h))) = cV
	C = l0 + 56
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	aE = l1 + -8
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, u(C))) = cX
	*J(p.Add(a, u(K))) = cU
	*J(p.Add(a, u(aE))) = cW
	cY = *J(p.Add(a, u(h)))
	cZ = *J(p.Add(a, u(c)))
	if cZ <= cY {
		goto e
	}
	c0 = *J(p.Add(a, u(c)))
	c1 = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = c1
	aF = l0 + 40
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	c3 = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(aF))) = c3
	*J(p.Add(a, u(h))) = c0
	*J(p.Add(a, u(C))) = c2
	c4 = *J(p.Add(a, u(c)))
	c5 = *J(p.Add(a, u(b)))
	if c5 <= c4 {
		goto e
	}
	c6 = *J(p.Add(a, u(b)))
	c7 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = c7
	D = l0 + 24
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aG = l0 + 40
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, u(D))) = c9
	*J(p.Add(a, u(c))) = c6
	*J(p.Add(a, u(aG))) = c8
	da = *J(p.Add(a, u(b)))
	db = *J(p.Add(a, u(l0)))
	if db <= da {
		goto e
	}
	dc = *J(p.Add(a, u(l0)))
	dd = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = dd
	aH = l0 + 8
	de = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	df = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(aH))) = df
	*J(p.Add(a, u(b))) = dc
	*J(p.Add(a, u(D))) = de
e:
	m.G0 = at + 192
	d = e
	goto a
k:
	I = l1 + -16
	g = l0 + 32
	f = l0 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	V = *J(p.Add(a, v(u(l0))+16))
	aX = *J(p.Add(a, u(l0)))
	if V < aX {
		goto s
	}
	if V <= U {
		goto d
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(g))) = by
	*J(p.Add(a, u(f))) = bx
	aj = l0 + 40
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	w = l0 + 24
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(aj))) = bA
	*J(p.Add(a, u(w))) = bz
	bB = *J(p.Add(a, u(f)))
	if aX <= bB {
		goto d
	}
	bC = *J(p.Add(a, u(f)))
	bD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = bD
	*J(p.Add(a, u(l0))) = bC
	bE = *J(p.Add(a, u(w)))
	ak = l0 + 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(w))) = bF
	*J(p.Add(a, u(ak))) = bE
d:
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if bU <= bT {
		d = e
		goto a
	}
	bV = *J(p.Add(a, u(g)))
	bW = *J(p.Add(a, u(I)))
	*J(p.Add(a, u(g))) = bW
	y = l0 + 40
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ap = l1 + -8
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(y))) = bY
	*J(p.Add(a, u(I))) = bV
	*J(p.Add(a, u(ap))) = bX
	bZ = *J(p.Add(a, u(g)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if b0 <= bZ {
		d = e
		goto a
	}
	b1 = *J(p.Add(a, u(g)))
	b2 = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(g))) = b2
	*J(p.Add(a, u(f))) = b1
	b3 = *J(p.Add(a, u(y)))
	aq = l0 + 24
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(y))) = b4
	*J(p.Add(a, u(aq))) = b3
	b5 = *J(p.Add(a, v(u(l0))+16))
	b6 = *J(p.Add(a, u(l0)))
	if b6 <= b5 {
		d = e
		goto a
	}
	b7 = *J(p.Add(a, u(f)))
	b8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = b8
	*J(p.Add(a, u(l0))) = b7
	ar = l0 + 24
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	as = l0 + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(ar))) = ca
	*J(p.Add(a, u(as))) = b9
	d = e
	goto a
j:
	l = l0 + 16
	n = l1 + -16
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	a8 = *J(p.Add(a, u(l0)))
	if T < a8 {
		goto t
	}
	if T <= aW {
		d = e
		goto a
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	ba = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(l))) = ba
	s = l0 + 24
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ad = l1 + -8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(s))) = bc
	*J(p.Add(a, u(n))) = a9
	*J(p.Add(a, u(ad))) = bb
	bd = *J(p.Add(a, v(u(l0))+16))
	be = *J(p.Add(a, u(l0)))
	if be <= bd {
		d = e
		goto a
	}
	bf = *J(p.Add(a, u(l)))
	bg = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = bg
	*J(p.Add(a, u(l0))) = bf
	bh = *J(p.Add(a, u(s)))
	ae = l0 + 8
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(s))) = bi
	*J(p.Add(a, u(ae))) = bh
	d = e
	goto a
i:
	H = l1 + -16
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if a3 <= a2 {
		d = e
		goto a
	}
	a4 = *J(p.Add(a, u(l0)))
	a5 = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(l0))) = a5
	ab = l0 + 8
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = l1 + -8
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = a7
	*J(p.Add(a, u(H))) = a4
	*J(p.Add(a, u(ac))) = a6
	d = e
	goto a
t:
	if !(T <= aW) {
		bj = *J(p.Add(a, u(l0)))
		bk = *J(p.Add(a, u(n)))
		*J(p.Add(a, u(l0))) = bk
		af = l0 + 8
		bl = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
		ag = l1 + -8
		bm = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
		*J(p.Add(a, u(af))) = bm
		*J(p.Add(a, u(n))) = bj
		*J(p.Add(a, u(ag))) = bl
		d = e
		goto a
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	bo = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = bo
	*J(p.Add(a, u(l0))) = bn
	t = l0 + 24
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	ah = l0 + 8
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, u(t))) = bq
	*J(p.Add(a, u(ah))) = bp
	br = *J(p.Add(a, u(n)))
	bs = *J(p.Add(a, v(u(l0))+16))
	if bs <= br {
		d = e
		goto a
	}
	bt = *J(p.Add(a, u(l)))
	bu = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(l))) = bu
	bv = *J(p.Add(a, u(t)))
	ai = l1 + -8
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(t))) = bw
	*J(p.Add(a, u(n))) = bt
	*J(p.Add(a, u(ai))) = bv
	d = e
	goto a
s:
	if !(V <= U) {
		bG = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		bH = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(g))) = bH
		*J(p.Add(a, u(l0))) = bG
		al = l0 + 40
		bI = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
		am = l0 + 8
		bJ = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
		*J(p.Add(a, u(al))) = bJ
		*J(p.Add(a, u(am))) = bI
		goto d
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bL = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = bL
	*J(p.Add(a, u(l0))) = bK
	x = l0 + 24
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	an = l0 + 8
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(x))) = bN
	*J(p.Add(a, u(an))) = bM
	bO = *J(p.Add(a, v(u(l0))+16))
	if bO <= U {
		goto d
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	bQ = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(g))) = bQ
	*J(p.Add(a, u(f))) = bP
	ao = l0 + 40
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	bS = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(ao))) = bS
	*J(p.Add(a, u(x))) = bR
	goto d
r:
	if !(W <= aY) {
		cm = *J(p.Add(a, u(l0)))
		cn = *J(p.Add(a, u(c)))
		*J(p.Add(a, u(l0))) = cn
		aw = l0 + 8
		co = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
		ax = l0 + 40
		cp = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		*J(p.Add(a, u(aw))) = cp
		*J(p.Add(a, u(c))) = cm
		*J(p.Add(a, u(ax))) = co
		goto c
	}
	cq = *J(p.Add(a, u(l0)))
	cr = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cr
	ay = l0 + 8
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	A = l0 + 24
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(ay))) = ct
	*J(p.Add(a, u(b))) = cq
	*J(p.Add(a, u(A))) = cs
	cu = *J(p.Add(a, u(c)))
	cv = *J(p.Add(a, u(b)))
	if cv <= cu {
		goto c
	}
	cw = *J(p.Add(a, u(b)))
	cx = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cx
	cy = *J(p.Add(a, u(A)))
	az = l0 + 40
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(A))) = cz
	*J(p.Add(a, u(c))) = cw
	*J(p.Add(a, u(az))) = cy
	goto c
m:
	if !(Y <= X) {
		dp = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		dq = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(o))) = dq
		*J(p.Add(a, u(l0))) = dp
		aK = l0 + 40
		dr = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
		aL = l0 + 8
		ds = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
		*J(p.Add(a, u(aK))) = ds
		*J(p.Add(a, u(aL))) = dr
		goto b
	}
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	du = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = du
	*J(p.Add(a, u(l0))) = dt
	F = l0 + 24
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aM = l0 + 8
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	*J(p.Add(a, u(F))) = dw
	*J(p.Add(a, u(aM))) = dv
	dx = *J(p.Add(a, v(u(l0))+16))
	if dx <= X {
		goto b
	}
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	dz = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(o))) = dz
	*J(p.Add(a, u(k))) = dy
	aN = l0 + 40
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	dB = *J(p.Add(a, u(F)))
	*J(p.Add(a, u(aN))) = dB
	*J(p.Add(a, u(F))) = dA
	goto b
u:
	d = 1
	goto a
g:
	aU = 16
	aV = q + aU
	if aV != l1 {
		L = q
		N = aV
		P = O + aU
		R = aT
		aQ = L
		q = N
		O = P
		Q = R
		goto n
	}
	goto u
h:
	S = l0 + aR + 48
	goto q
p:
	aR = G + -16
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8)))
	if Z < dG {
		G = aR
		goto o
	}
	goto h
	goto h
}
func Fn22733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, b, aZ, a0, a1, aq, x, a2, y, ar, z, c, a3, a4, A, as i
	var a5, C, at, f, au, D, a6, a7, a8, av, n, a9, E, F, ba, bb i
	var G, aw, r, ax, H, ay, K, bc, L, N, bd, O, P, be, bf, az i
	var bg, bh, bi, bj, bk, bl, bm, s, bn, bo, aA, aB, aC, g, aD, aE i
	var bp, d, bq, br, Q, aF, bs, R, aG, h, aH, S, bt, bu, bv, aI i
	var o, bw, T, U, bx, by, V, aJ, t, aK, W, aL, X, bz, Y, Z i
	var bA, aa, ab, bB, bC, bD, bE, bF, bG, bH, bI, ac, aM, aN, aO, e i
	var bJ, bK, ad, aP, bL, ae, aQ, l, aR, af, bM, bN, bO, aS, q, bP i
	var ag, ah, bQ, bR, ai, aT, w, aU, aj, aV, ak, bS, al, am, bT, an i
	var ao, bU, bV, bW, bX, bY, bZ, b0, ap, aW, aX i
	var b1, b2, b3, b4 j
	_, _, _, _, _, _, _, _, _, _ = a2, bg, bj, bl, bB, bE, bG, bU, bX, bZ
	aY = m.G0
	b = aY - 64
	m.G0 = b
	aZ = Fn22698(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 72, 1))))
	if a1 != 1 {
		s = 0
		goto b
	}
	aq = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = base.B2i32(x == 2)
	if x == 2 {
		goto r
	}
	y = aq
s:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 2 {
		goto t
	}
	z = -20
u:
	if ar < z {
		goto v
	}
	if ar <= y {
		s = aq
		goto b
	}
v:
	c = Fn9626(m, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = 0
	as = Fn64572(m, a4, 65536, A, A)
	a = m.M
	if as == A {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 2
w:
	a5 = *I(p.Add(a, u(c)))
	C = 0
	at = Fn64572(m, a5, 2, C, C)
	a = m.M
	if at == C {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 10991
x:
	f = 62
y:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 1))))
	if au == 47 {
		goto f
	}
	if au == 92 {
		goto f
	}
	f = f + -1
	goto y
b:
	bn = Fn22698(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aA == aB {
		aX = s
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 88, 4)))
	g = aA
	aD = s
z:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if u(aE) <= u(bp) {
		ac = aE
		aM = aD
		goto h
	}
	d = Fn9626(m, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = 0
	aF = Fn64572(m, br, 65536, Q, Q)
	a = m.M
	if aF == Q {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 2
A:
	bs = *I(p.Add(a, u(d)))
	R = 0
	aG = Fn64572(m, bs, 2, R, R)
	a = m.M
	if aG == R {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 11075
B:
	h = 62
C:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 1))))
	if aH == 47 {
		goto i
	}
	if aH == 92 {
		goto i
	}
	h = h + -1
	goto C
a:
	return 0
r:
	y = 19
	goto s
t:
	z = 0
	goto u
f:
	D = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&4521758820532224 == 0 {
		n = D
		goto c
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 1))))
	if a6 != 112 {
		n = D
		goto c
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 1))))
	if a7 != 108 {
		n = D
		goto c
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[9]))), 0, 1))))
	if a8 == 95 {
		goto D
	}
	av = 0
E:
	n = av
c:
	if n == 0 {
		goto j
	}
	a9 = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, a9, 512, E, E)
	a = m.M
	if F == E {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = n
	ba = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = ba
j:
	bb = *I(p.Add(a, u(c)))
	G = 0
	aw = Fn64572(m, bb, 128, G, G)
	a = m.M
	if aw == G {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 51
F:
	r = 58
G:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[9]))), 0, 1))))
	if ax == 47 {
		goto k
	}
	if ax == 92 {
		goto k
	}
	H = -1
	ay = r + H
	if ay != H {
		r = ay
		goto G
	}
	K = H
H:
	bc = *I(p.Add(a, u(c)))
	L = 0
	N = Fn64572(m, bc, 64, L, L)
	a = m.M
	if N == L {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 57 - K
	*I(p.Add(a, u(N))) = K + 512098
I:
	bd = *I(p.Add(a, u(c)))
	O = 0
	P = Fn64572(m, bd, 256, O, O)
	a = m.M
	if P == O {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 8
	*I(p.Add(a, u(P))) = 378049
J:
	be = *I(p.Add(a, u(l1)))
	bf = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = y
	*I(p.Add(a, v(u(b))+40)) = z
	*I(p.Add(a, v(u(b))+32)) = bf
	if be == 2 {
		goto K
	}
	az = 302373
L:
	*I(p.Add(a, v(u(b))+36)) = az
	bg = Fn9627(m, c, 10991, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto M
	}
	bl = Fn9629(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = 1
	goto b
D:
	av = 305676
	goto E
M:
	bi = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = Fn9629(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
k:
	K = r
	goto H
K:
	az = 228628
	goto L
g:
	m.G0 = b + 64
	return aX & 1
N:
	aX = ap
	goto g
h:
	if u(aC) <= u(ac) {
		aO = ac
		goto O
	}
	aN = *I(p.Add(a, v(u(g))+4))
	if u(aN) < u(aC) {
		ap = aM
		goto l
	}
	aO = aN
O:
	e = Fn9626(m, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = 0
	aP = Fn64572(m, bK, 65536, ad, ad)
	a = m.M
	if aP == ad {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 2
P:
	bL = *I(p.Add(a, u(e)))
	ae = 0
	aQ = Fn64572(m, bL, 2, ae, ae)
	a = m.M
	if aQ == ae {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 11076
Q:
	l = 62
R:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[6]))), 0, 1))))
	if aR == 47 {
		goto m
	}
	if aR == 92 {
		goto m
	}
	l = l + -1
	goto R
i:
	S = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&4521758820532224 == 0 {
		o = S
		goto d
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[7]))), 0, 1))))
	if bt != 112 {
		o = S
		goto d
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[8]))), 0, 1))))
	if bu != 108 {
		o = S
		goto d
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[9]))), 0, 1))))
	if bv == 95 {
		goto S
	}
	aI = 0
T:
	o = aI
d:
	if o == 0 {
		goto n
	}
	bw = *I(p.Add(a, u(d)))
	T = 0
	U = Fn64572(m, bw, 512, T, T)
	a = m.M
	if U == T {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = o
	bx = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = bx
n:
	by = *I(p.Add(a, u(d)))
	V = 0
	aJ = Fn64572(m, by, 128, V, V)
	a = m.M
	if aJ == V {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 61
U:
	t = 58
V:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[9]))), 0, 1))))
	if aK == 47 {
		goto o
	}
	if aK == 92 {
		goto o
	}
	W = -1
	aL = t + W
	if aL != W {
		t = aL
		goto V
	}
	X = W
W:
	bz = *I(p.Add(a, u(d)))
	Y = 0
	Z = Fn64572(m, bz, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 57 - X
	*I(p.Add(a, u(Z))) = X + 512098
X:
	bA = *I(p.Add(a, u(d)))
	aa = 0
	ab = Fn64572(m, bA, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 8
	*I(p.Add(a, u(ab))) = 378049
Y:
	b2 = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = b2
	bB = Fn9627(m, d, 11075, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto Z
	}
	bG = Fn9629(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, u(g)))
	ac = bI
	aM = 1
	goto h
S:
	aI = 305676
	goto T
Z:
	bD = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = Fn9629(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
o:
	X = t
	goto W
l:
	aW = g + 8
	if aW != aB {
		g = aW
		aD = ap
		goto z
	}
	goto N
m:
	af = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&4521758820532224 == 0 {
		q = af
		goto e
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[7]))), 0, 1))))
	if bM != 112 {
		q = af
		goto e
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[8]))), 0, 1))))
	if bN != 108 {
		q = af
		goto e
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[9]))), 0, 1))))
	if bO == 95 {
		goto aa
	}
	aS = 0
ab:
	q = aS
e:
	if q == 0 {
		goto p
	}
	bP = *I(p.Add(a, u(e)))
	ag = 0
	ah = Fn64572(m, bP, 512, ag, ag)
	a = m.M
	if ah == ag {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = q
	bQ = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = bQ
p:
	bR = *I(p.Add(a, u(e)))
	ai = 0
	aT = Fn64572(m, bR, 128, ai, ai)
	a = m.M
	if aT == ai {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 67
ac:
	w = 58
ad:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[9]))), 0, 1))))
	if aU == 47 {
		goto q
	}
	if aU == 92 {
		goto q
	}
	aj = -1
	aV = w + aj
	if aV != aj {
		w = aV
		goto ad
	}
	ak = aj
ae:
	bS = *I(p.Add(a, u(e)))
	al = 0
	am = Fn64572(m, bS, 64, al, al)
	a = m.M
	if am == al {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 57 - ak
	*I(p.Add(a, u(am))) = ak + 512098
af:
	bT = *I(p.Add(a, u(e)))
	an = 0
	ao = Fn64572(m, bT, 256, an, an)
	a = m.M
	if ao == an {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 8
	*I(p.Add(a, u(ao))) = 378049
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aO
	bU = Fn9627(m, e, 11076, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto ah
	}
	bZ = Fn9629(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ap = 1
	goto l
aa:
	aS = 305676
	goto ab
ah:
	bW = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bX = Fn9629(m, e)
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
q:
	ak = w
	goto ae
}
func Fn25120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, ak, c, e, x, al, y, z, am, an, P, ao, ap, aq, Q, ar i
	var as, at, au, av, aw, ax, R, n, o, d, ay, T, r, az, aA, aB i
	var aC, aD, aE, f, aF, aG, aH, A, aI, aJ, aK, aL, aM, g, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, h, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, C i
	var bj, bk, bl, s, bm, bn, U, V, bo, bp, bq, br, D, E, t, W i
	var F, bs, X, bt, Y, Z, bu, bv, bw, bx, by, q, bz, bA, bB, bC i
	var bD, bE, bF, bG, aa, bH, bI, G, H, w, ab, K, bJ, ac, bK, ad i
	var ae, bL, bM, bN, bO, bP, af, ag, bQ, ah, ai, bR, L, bS, bT, bU i
	var bV, aj, N, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, l, b6, b7 i
	var b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg j
	_, _, _, _, _, _ = aq, bu, b2, b4, b6, b8
	O = 0
	ak = m.G0
	c = ak - 208
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = O
	*I(p.Add(a, v(u(c))+184)) = O
	*I(p.Add(a, v(u(c))+180)) = l0
	x = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+132)) = x
	base.MemoryFill(m, c+136, i(0), i(40))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
	*I(p.Add(a, v(u(c))+176)) = al
	*I(p.Add(a, v(u(x))+184)) = c + 132
	*I(p.Add(a, v(u(c))+128)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if y == 0 {
		goto l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if z != 0 {
		goto m
	}
l:
	if l2 == 0 {
		goto n
	}
	am = *I(p.Add(a, v(u(l0))+1744))
	Fn25116(m, l0, 10739800, 0, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9016, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 1))))
	if bS != 1 {
		goto o
	}
	*J(p.Add(a, v(u(c))+96)) = 0
	bT = *I(p.Add(a, u(L)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 24, 4)))
	ce = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+8)) = ce
	m.T0[bU].(func(*base.Module, i, i, i))(m, L, l0, c+8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
o:
	aj = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9020, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 1))))
	if bW != 1 {
		l = aj
		goto b
	}
	*J(p.Add(a, v(u(c))+88)) = 0
	bX = *I(p.Add(a, u(N)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 24, 4)))
	cf = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, u(c))) = cf
	m.T0[bY].(func(*base.Module, i, i, i))(m, N, l0, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	l = aj
b:
	b6 = Fn46843(m, c+132)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	b8 = Fn46335(m, c+180)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	m.G0 = c + 208
	return l
c:
	Fn9058(m, d)
	a = m.M
	l = o
	goto b
a:
	b1 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = Fn46843(m, c+132)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto d
	}
	b4 = Fn46335(m, c+180)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
d:
	return 0
p:
	*I(p.Add(a, v(u(c))+32)) = d
	Fn52178(m, 1049, 0, c+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto c
m:
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14840800, 4)))
	if ap != z {
		R = y
		n = z
		goto q
	}
	aq = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = *I(p.Add(a, k[10]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, Q, ar, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto r
	}
	aw = *I(p.Add(a, v(u(l1))+4))
	ax = *I(p.Add(a, u(l1)))
	R = ax
	n = aw
q:
	o = 1
	d = Fn52206(m, n+o, 16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		l = o
		goto b
	}
	if n == 0 {
		goto s
	}
	base.MemoryCopy(m, d, R, n)
s:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))) = b(T)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = d
	r = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = r
	az = Fn28110(m, c+200, T)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto t
	}
	Fn9058(m, d)
	a = m.M
	if l2 == 0 {
		l = o
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+1744))
	Fn25116(m, l0, 10739800, 0, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = o
	goto b
n:
	P = 0
	Fn52178(m, 1046, P, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = 1
	goto b
g:
	if l2 != 0 {
		goto h
	}
	if s&233257023 != 0 {
		goto h
	}
	bm = Fn15191(m, l0, d, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+72)) = d
	U = e + 564
	*I(p.Add(a, v(u(c))+68)) = U
	V = e + 100
	*I(p.Add(a, v(u(c))+64)) = V
	Fn52178(m, 1044, 0, c+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 52, 4)))
	D = 1044
	E = bp
	t = -40
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[11]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[12]))), 0, 4)))
	if D < F {
		goto i
	}
	if W+F <= D {
		goto i
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	X = 2
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+(D-F)<<(uint(X)%32)+E<<(uint(X)%32))), 0, 4)))
	Z = bt
v:
	*I(p.Add(a, v(u(c))+56)) = d
	*I(p.Add(a, v(u(c))+52)) = U
	*I(p.Add(a, v(u(c))+48)) = V
	bu = Fn16042(m, 17823484, l0, 2, Z, c+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
j:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bj {
		s = C
		goto g
	}
	bk = *I(p.Add(a, u(f)))
	bl = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
	s = C
	goto g
w:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bg {
		goto x
	}
	bh = *I(p.Add(a, u(g)))
	bi = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
x:
	C = aP | aL
	goto j
y:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bd {
		goto z
	}
	be = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
z:
	s = a5 | a1
	goto g
r:
	bb = *I(p.Add(a, k[2]))
	Fn25116(m, l0, 14840796, 1, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto f
t:
	*I(p.Add(a, v(u(c))+196)) = r
	*I(p.Add(a, v(u(c))+192)) = d
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 840, 4)))
	aE = *I(p.Add(a, v(u(e))+836))
	if aD != aE {
		goto A
	}
	f = Fn9646(m, c+116, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn15645(m, e, 233257023, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	if aG != 233257023 {
		goto B
	}
	A = 233257023
	aI = *I(p.Add(a, v(u(e))+824))
	if aI&A == A {
		C = A
		goto j
	}
B:
	aJ = *I(p.Add(a, v(u(e))+20))
	aK = *I(p.Add(a, v(u(e))+40))
	aL = Fn15651(m, l0, e, aJ, aK, e+100, d, r, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	g = Fn9646(m, c+104, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	aO = *I(p.Add(a, v(u(e))+824))
	aP = Fn15645(m, e, aO, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto C
	}
	goto w
A:
	aZ = *I(p.Add(a, v(u(e))+20))
	a0 = *I(p.Add(a, v(u(e))+40))
	a1 = Fn15651(m, l0, e, aZ, a0, e+100, d, r, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = Fn9646(m, c+116, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(e))+824))
	a5 = Fn15645(m, e, a4, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto D
	}
	goto y
e:
	aV = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aW {
		goto E
	}
	aX = *I(p.Add(a, u(f)))
	aY = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
C:
	aR = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aS {
		goto F
	}
	aT = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto e
D:
	a7 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a8 {
		goto G
	}
	a9 = *I(p.Add(a, u(h)))
	ba = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
h:
	bw = Fn46334(m, l0, d, 2, c+184)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	by = *I(p.Add(a, v(u(l0))+1028))
	q = Fn11138(m, c+116, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn46840(m, by, q, c+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto H
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bF {
		goto I
	}
	bG = *I(p.Add(a, u(q)))
	Fn9058(m, bG)
	a = m.M
I:
	if bA != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+128))
	if aa != 0 {
		goto J
	}
	if l2 == 0 {
		goto p
	}
	bH = *I(p.Add(a, v(u(l0))+1756))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 52, 4)))
	G = 1049
	H = 0
	w = -40
K:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[11]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[12]))), 0, 4)))
	if G < K {
		goto k
	}
	if ab+K <= G {
		goto k
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	ac = 2
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+(G-K)<<(uint(ac)%32)+H<<(uint(ac)%32))), 0, 4)))
	ae = bK
L:
	*I(p.Add(a, v(u(c))+16)) = d
	Fn25222(m, l0, 0, 1049, ae, c+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	bM = *I(p.Add(a, v(u(l0))+1744))
	Fn25116(m, l0, 10739800, 0, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
M:
	Z = 433701
	goto v
i:
	Y = t + 4
	if Y != 0 {
		E = W + E
		t = Y
		goto u
	}
	goto M
H:
	bC = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bD {
		goto N
	}
	bE = *I(p.Add(a, u(q)))
	Fn9058(m, bE)
	a = m.M
N:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
J:
	bO = Fn25106(m, aa, c+188)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto c
	}
	af = *I(p.Add(a, v(u(c))+188))
	if af != 0 {
		ai = af
		goto O
	}
	ag = *I(p.Add(a, v(u(l0))+1744))
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if ag != 0 {
		goto P
	}
	ah = bQ
Q:
	ai = ah
O:
	Fn25116(m, l0, c+192, s, ai)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto f
R:
	ae = 433701
	goto L
k:
	ad = w + 4
	if ad != 0 {
		H = ab + H
		w = ad
		goto K
	}
	goto R
P:
	ah = ag
	goto Q
}
func Fn25605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, P, Q, aP i
	var aQ, aR, aS, R, aT, aU, aV, s, T, t, V, W, aW, w, x, aX i
	var aY, aZ, a0, a1, a2, a3, a4, X, a5, a6, Y, y, a7, Z, aa, a8 i
	var a9, ab, z, ba, ac, n, ad, bb, bc, A, o, ae, C, bd, af, be i
	var ag, ah, bf, bg, bh, ai, bi, bj, e, D, bk, bl, bm, q, bn, E i
	var bo, bp, bq, br, bs, aj, ak, bt, f, bu, bv, g, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, al, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, am, an, bS, bT, bU, ao, F, bV, bW, bX, bY, bZ, b0 i
	var b1, b2, b3, b4, ap, b5, b6, aq, b7, b8, G, H, r, ar, K, b9 i
	var as, ca, at, au, cb, cc, cd, ce, cf, av, d, aw, cg, ch, L, h i
	var ax, ay, ci, cj, az, aA, ck, cl, cm, cn, co, cp, aB, cq, cr, l i
	var cs, ct, N i
	var O, cu, cv, cw, cx, aC, cy, cz j
	_, _, _, _, _, _, _ = aN, bf, ce, cl, co, cq, cs
	aD = 0
	aE = m.G0
	c = aE - 704
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4))) = l1
	*I(p.Add(a, v(u(c))+96)) = aD
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, 225229, c+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+80)) = 488364
	Fn52178(m, 1235, 0, c+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	N = 1
g:
	m.G0 = c + 704
	return N
q:
	aK = *I(p.Add(a, v(u(c))+96))
	aL = *I(p.Add(a, k[13]))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, aK)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if Q != 2 {
		R = Q
		goto h
	}
	Fn15659(m, c+648, P, 1057963, 12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = i(*B(p.Add(a, v(u(c))+648)))
	if aQ != 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+64)) = 1057963
	Fn52178(m, 1227, 0, c+64)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto d
	}
a:
	return 0
h:
	if R != 1 {
		goto i
	}
	Fn15659(m, c+648, P, 867608, 13)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(*B(p.Add(a, v(u(c))+648)))
	if aU != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+48)) = 867608
	Fn52178(m, 1227, 0, c+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
r:
	aS = *I(p.Add(a, v(u(l0))+64))
	R = aS
	goto h
i:
	s = *I(p.Add(a, v(u(l0))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(T) {
		goto s
	}
	t = *I(p.Add(a, v(u(l0))+24))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(V) < 2 {
		goto t
	}
s:
	W = 0
	Fn52178(m, 1083, W, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
t:
	w = *I(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, v(u(l0))+16))
	if T == 0 {
		goto u
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 84, 4)))
	if 1 < u(aY) {
		goto c
	}
	aZ = *I(p.Add(a, u(s)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if a0 < 0 {
		goto c
	}
u:
	if V == 0 {
		goto v
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 84, 4)))
	if 1 < u(a2) {
		goto c
	}
	a3 = *I(p.Add(a, u(t)))
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4 < 0 {
		goto c
	}
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if X == 0 {
		goto w
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 84, 4)))
	if 1 < u(a6) {
		goto c
	}
	Y = *I(p.Add(a, u(x)))
	y = Y
x:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if a7 <= -1 {
		goto c
	}
	Z = y + 1
	if u(Z) < u(Y+X) {
		y = Z
		goto x
	}
w:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 84, 4)))
	if 1 < u(a9) {
		goto c
	}
	ab = *I(p.Add(a, u(w)))
	z = ab
y:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ba <= -1 {
		goto c
	}
	ac = z + 1
	if !(u(ab+aa) <= u(ac)) {
		z = ac
		goto y
	}
j:
	bh = *I(p.Add(a, v(u(l1))+64))
	if bh == 0 {
		goto z
	}
	ai = 0
	Fn52178(m, 1192, ai, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
c:
	n = 1638
	ad = 0
	bb = *I(p.Add(a, v(u(l1))+1756))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 52, 4)))
	A = ad
	o = -40
A:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[11]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[12]))), 0, 4)))
	if n < C {
		goto k
	}
	if ae+C <= n {
		goto k
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	af = 2
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+(n-C)<<(uint(af)%32)+A<<(uint(af)%32))), 0, 4)))
	ah = be
B:
	bf = Fn24115(m, l1, n, ad, 1, ah, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto j
C:
	ah = 433701
	goto B
k:
	ag = o + 4
	if ag != 0 {
		A = ae + A
		o = ag
		goto A
	}
	goto C
z:
	bj = *I(p.Add(a, v(u(l1))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	*I(p.Add(a, v(u(c))+696)) = e
	D = 0
	bk = *I(p.Add(a, v(u(l1))+1500))
	bl = Fn23949(m, l1, e, D, bk, D, D)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		N = 1
		goto g
	}
	O = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = O&-524545 | 524288
	q = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, v(u(c))+648)) = q
	base.MemoryFill(m, c+652, i(0), i(40))
	cu = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4316, 8))) = cu
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	*I(p.Add(a, v(u(c))+692)) = bn
	*I(p.Add(a, v(u(q))+184)) = c + 648
	E = *I(p.Add(a, v(u(l1))+v(k[15])))
	if E == 0 {
		aj = q
		goto D
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 108, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(bq))
	bs = *I(p.Add(a, v(u(l1))+1028))
	aj = bs
D:
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = ak
	*I(p.Add(a, v(u(c))+644)) = ak
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = Fn11138(m, c+96, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = Fn11138(m, c+612, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto l
	}
	bx = Fn46958(m, aj, f, g, c+644)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto E
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bF {
		goto F
	}
	bG = *I(p.Add(a, u(g)))
	Fn9058(m, bG)
	a = m.M
F:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bH {
		goto G
	}
	bI = *I(p.Add(a, u(f)))
	Fn9058(m, bI)
	a = m.M
G:
	al = 1
	if bx != 0 {
		l = al
		goto e
	}
	bJ = *I(p.Add(a, v(u(c))+644))
	if bJ != 0 {
		goto H
	}
	cx = *J(p.Add(a, v(u(e))+12))
	*J(p.Add(a, u(c))) = cx
	Fn52178(m, 1146, 0, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	l = al
e:
	cs = Fn46843(m, c+648)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+1440)) = O
	N = l
	goto g
m:
	cq = Fn25607(m, c+612)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	l = aB
	goto e
n:
	aB = 1
	goto m
o:
	aB = ap ^ 1
	goto m
b:
	cn = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = Fn46843(m, c+648)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8))) = O
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
l:
	bC = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bD {
		goto I
	}
	bE = *I(p.Add(a, u(f)))
	Fn9058(m, bE)
	a = m.M
I:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto b
E:
	bz = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bA {
		goto J
	}
	bB = *I(p.Add(a, u(g)))
	Fn9058(m, bB)
	a = m.M
J:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto l
H:
	*I(p.Add(a, v(u(c))+96)) = 10282684
	bL = Fn23960(m, l1, c+696, c+640, 32, c+96)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		l = 1
		goto e
	}
	*I(p.Add(a, v(u(c))+636)) = 0
	bN = *I(p.Add(a, v(u(c))+696))
	bO = *I(p.Add(a, v(u(c))+644))
	bP = Fn25604(m, l1, bN, bO, c+636)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		l = 1
		goto e
	}
	Fn23920(m, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	am = 0
	an = *I(p.Add(a, v(u(c))+696))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	Fn23896(m, l1, am, bS, bT, am)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+696))
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 100, 4))) = F
	*B(p.Add(a, v(u(c))+635)) = b(F)
	*B(p.Add(a, v(u(c))+612)) = b(F)
	*I(p.Add(a, v(u(c))+628)) = c + 636
	*I(p.Add(a, v(u(c))+624)) = c + 696
	*I(p.Add(a, v(u(c))+620)) = c + 635
	*I(p.Add(a, v(u(c))+616)) = c + 700
	bV = *I(p.Add(a, v(u(c))+644))
	bW = Fn25603(m, l1, ao, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto f
	}
	if bW == 0 {
		goto K
	}
	*I(p.Add(a, v(u(c))+16)) = 478349
	Fn52178(m, 1815, 0, c+16)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		goto n
	}
f:
	ck = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn25607(m, c+612)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto b
K:
	bZ = *I(p.Add(a, v(u(c))+700))
	*I(p.Add(a, v(u(c))+96)) = 10282684
	b0 = Fn23960(m, bZ, c+696, c+640, 32, c+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto f
	}
	if b0 != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+608)) = 0
	b2 = *I(p.Add(a, v(u(c))+700))
	b3 = *I(p.Add(a, v(u(c))+696))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 100, 4)))
	ap = Fn25606(m, l0, b2, b4, c+608)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto f
	}
	if ap == 0 {
		goto o
	}
	b6 = 1
	*B(p.Add(a, v(u(c))+635)) = b(b6)
	aq = *I(p.Add(a, v(u(c))+700))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 1756, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 52, 4)))
	G = 1087
	H = 0
	r = -40
L:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[11]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[12]))), 0, 4)))
	if G < K {
		goto p
	}
	if ar+K <= G {
		goto p
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	as = 2
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9+(G-K)<<(uint(as)%32)+H<<(uint(as)%32))), 0, 4)))
	au = ca
M:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8964, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 628, 4)))
	cd = *I(p.Add(a, v(u(c))+608))
	*I(p.Add(a, v(u(c))+32)) = cd
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+44)) = cc
	ce = Fn9423(m, c+96, 512, au, c+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto f
	}
	av = *I(p.Add(a, v(u(c))+700))
	aC = j(*U(p.Add(a, v(u(c))+608)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 6056, 8))) = aC
	d = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8964, 4)))
	aw = c + 96
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(cg+-3) < 2 {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 616, 8))) = 0
	*J(p.Add(a, v(u(d))+608)) = aC
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = ch
	L = d + 76
	if aw == 0 {
		goto O
	}
	h = 0
P:
	ax = L + h
	if h == 511 {
		goto Q
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(ay)
	if ay != 0 {
		h = h + 1
		goto P
	}
R:
	cj = Fn9478(m, L)
	a = m.M
	aA = cj
S:
	*I(p.Add(a, v(u(d))+72)) = 1
	*I(p.Add(a, v(u(d))+588)) = aA
N:
	goto o
T:
	au = 433701
	goto M
p:
	at = r + 4
	if at != 0 {
		H = ar + H
		r = at
		goto L
	}
	goto T
O:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(az)
	aA = az
	goto S
Q:
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(ci)
	goto R
}
func Fn25695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, a0, d, a1, a2, a3, a4, ad, a5, f, ae, E, a6, af, a7, a8 i
	var ag, ah, x, a9, F, ba, bb, bc, G, ai, r, K, bd, be, bf, bg i
	var aj, ak, al, bh, bi, bj, bk, bl, bm, bn, L, am, bo, bp, bq, br i
	var bs, an, N, O, bt, bu, bv, bw, bx, by, bz, P, Q, R, bA, bB i
	var bC, bD, ao, bE, bF, ap, aq, s, ar, bG, A, bH, S, bI, bJ, bK i
	var t, bL, bM, bN, bO, bP, bQ, bR, as, bS, l, c, bT, at, T, au i
	var av, aw, bU, bV, bW, V, bX, bY, bZ, b0, C, b1, b2, b3, b4, b5 i
	var ax, b6, g, ay, W, b7, az, b8, b9, aA, ca, aB, cb, k, aC, X i
	var cc, aD, cd, ce, aE, cf, cg, ch, Y, ci, cj, aF, ck, n, cl, cm i
	var aG, Z, cn, co, D, cp, aa, cq, cr, cs, w, ct, cu, cv, cw, cx i
	var e, aH, ab, cy, aI, cz, y, cA, aJ, cB, aK, aL, cC, aM, aN, cD i
	var cE, z, cF, cG, cH, cI, o i
	var cJ, cK, aO, cL, aP, aQ, q, aR, cM, aS, aT, aU, cN, aV, aW, aX j
	var aY, cO, aZ j
	ac = 0
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ac
	*I(p.Add(a, v(u(d))+24)) = d + 20
	*I(p.Add(a, v(u(d))+16)) = ac
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 188, 4)))
	cJ = m.T0[a2].(func(*base.Module, i) j)(m, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if cJ != 0 {
		goto g
	}
	cK = Fn10145(m, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if base.I32_wrap_i64(cK) != 0 {
		goto g
	}
	ad = Fn9798(m, 168)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ad == 0 {
		goto d
	}
	aO = 0
	f = Fn12990(m, ad)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8))) = aO
	ae = 1
	*I(p.Add(a, v(u(f))+136)) = ae
	*B(p.Add(a, v(u(f))+132)) = b(ae)
	E = 0
	*I(p.Add(a, v(u(f))+128)) = E
	*I(p.Add(a, v(u(f))+112)) = E
	a6 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a6)
	*I(p.Add(a, u(f))) = 9918340
	*B(p.Add(a, v(u(f))+104)) = b(E)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*I(p.Add(a, v(u(f))+116)) = f + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = aO
	cL = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aP = cL * 21
	if base.I32_wrap_i64(j(v(aP)>>32)) != 0 {
		goto n
	}
	af = base.I32_wrap_i64(aP)
o:
	*I(p.Add(a, v(u(f))+80)) = af
	a7 = 8
	*B(p.Add(a, v(u(f))+98)) = b(a7)
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(a8)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	aQ = 0
	*J(p.Add(a, v(u(f))+144)) = aQ
	ag = 1
	*I(p.Add(a, v(u(f))+80)) = ag
	*H(p.Add(a, v(u(f))+103)) = h(ag)
	*I(p.Add(a, u(f))) = 9756752
	*J(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 8))) = aQ
	o = f
b:
	m.G0 = d + 32
	return o
d:
	o = 0
	goto b
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 164, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 176, 4)))
	if x != 0 {
		F = ah
		goto p
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	F = a9
p:
	ba = *I(p.Add(a, v(u(l3))+168))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if F == bb {
		goto q
	}
	bc = m.G1
	G = F
r:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = Fn13253(m, r, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	if x == 0 {
		goto s
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 176, 4)))
	if be != 0 {
		goto c
	}
s:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 24, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 1708, 4)))
	if aj == 0 {
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	if al == -2 {
		goto h
	}
	bh = *I(p.Add(a, u(ak)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+al<<2)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 12, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 60, 4)))
	if 3 < u(bm) {
		goto e
	}
h:
	bn = *I(p.Add(a, v(u(l3))+164))
	L = bn
t:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if am == r {
		goto e
	}
	bo = *I(p.Add(a, u(L)))
	bp = Fn13253(m, am, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != K {
		L = bo
		goto t
	}
c:
	cf = *I(p.Add(a, v(u(l3))+168))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	if ai != cg {
		G = ai
		goto r
	}
q:
	if l1 == 0 {
		goto u
	}
	ch = *I(p.Add(a, v(u(d))+16))
	Z = ch
v:
	if Z == 0 {
		goto i
	}
	cn = m.G1
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+380)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aa = *I(p.Add(a, v(u(D))+4))
	if u(cp-aa) < 8 {
		goto w
	}
	*I(p.Add(a, v(u(D))+4)) = aa + 8
	w = aa
x:
	if w != 0 {
		goto y
	}
	ct = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4))) = 0
i:
	if l1 != 0 {
		goto z
	}
	cw = Fn9798(m, 200)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aY = 0
	e = Fn12990(m, cw)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = aY
	aH = 1
	*I(p.Add(a, v(u(e))+136)) = aH
	*B(p.Add(a, v(u(e))+132)) = b(aH)
	ab = 0
	*I(p.Add(a, v(u(e))+128)) = ab
	*I(p.Add(a, v(u(e))+112)) = ab
	cy = 8
	*B(p.Add(a, v(u(e))+98)) = b(cy)
	*I(p.Add(a, u(e))) = 9918340
	*B(p.Add(a, v(u(e))+104)) = b(ab)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = aY
	cO = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aZ = cO * 21
	if base.I32_wrap_i64(j(v(aZ)>>32)) != 0 {
		goto A
	}
	aI = base.I32_wrap_i64(aZ)
B:
	*I(p.Add(a, v(u(e))+80)) = aI
	*I(p.Add(a, u(e))) = 9762024
	cz = 8
	*B(p.Add(a, v(u(e))+98)) = b(cz)
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(y)
	*B(p.Add(a, v(u(e))+104)) = b(y)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+80)) = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 1))) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4))) = y
	*I(p.Add(a, v(u(e))+188)) = 14814388
	*I(p.Add(a, v(u(e))+184)) = y
	cA = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(e))+164)) = cA
	aJ = *I(p.Add(a, v(u(d))+28))
	*I(p.Add(a, v(u(e))+172)) = aJ
	*I(p.Add(a, v(u(e))+192)) = e + 188
	cB = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, u(e))) = 9761284
	if aJ != 0 {
		goto C
	}
	aK = e + 164
D:
	*I(p.Add(a, v(u(e))+168)) = aK
	z = e
E:
	cF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 103, 1))) = b(cF)
	cG = *I(p.Add(a, u(z)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 224, 4)))
	m.T0[cH].(func(*base.Module, i))(m, z)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		o = z
		goto b
	}
a:
	return 0
n:
	af = -1
	goto o
e:
	if x != 0 {
		s = x
		goto F
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 24, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 1708, 4)))
	if an == 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if O == -2 {
		goto f
	}
	bt = *I(p.Add(a, u(N)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 16, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+O<<2)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 60, 4)))
	if u(by) < 4 {
		goto f
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = l3 + 164
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R != 0 {
		goto G
	}
	aq = 0
H:
	s = aq
F:
	if s == r {
		goto c
	}
	ar = *I(p.Add(a, v(u(d))+16))
	if ar == 0 {
		goto k
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bc+380)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	S = *I(p.Add(a, v(u(A))+4))
	if u(bH-S) < 8 {
		goto I
	}
	*I(p.Add(a, v(u(A))+4)) = S + 8
	t = S
J:
	if t != 0 {
		goto K
	}
	bL = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = 0
k:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 116, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, s)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 1 {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 196, 4))) = l3
L:
	as = Fn9798(m, 296)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if as == 0 {
		goto d
	}
	l = 0
	c = Fn10571(m, as, r, s)
	a = m.M
	bT = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(bT)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	at = 1
	*I(p.Add(a, v(u(c))+80)) = at
	*I(p.Add(a, u(c))) = 9758276
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(l)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = q
	*B(p.Add(a, v(u(c))+272)) = b(l)
	*I(p.Add(a, v(u(c))+268)) = l
	T = 15060140
	*I(p.Add(a, v(u(c))+264)) = T
	*J(p.Add(a, v(u(c))+256)) = q
	*B(p.Add(a, v(u(c))+252)) = b(l)
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = T
	*J(p.Add(a, v(u(c))+236)) = q
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = T
	*I(p.Add(a, v(u(c))+220)) = l
	*B(p.Add(a, v(u(c))+216)) = b(at)
	au = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+172)) = au + 4
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = av
	*I(p.Add(a, v(u(c))+136)) = av
	*I(p.Add(a, u(c))) = 9757524
	*I(p.Add(a, v(u(d))+16)) = c
	aw = *I(p.Add(a, v(u(c))+116))
	bU = i(*B(p.Add(a, v(u(c))+105)))
	bV = Fn9831(m, c+168, c, aw, aw+4, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		o = l
		goto b
	}
	V = *I(p.Add(a, v(u(d))+16))
	bX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 103, 1))) = b(bX)
	if x == 0 {
		goto c
	}
	bY = *I(p.Add(a, u(V)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 248, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, V)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	C = 0
	b1 = *I(p.Add(a, v(u(d))+16))
	b2 = Fn26088(m, l0, b1, d+16, d+12, C)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		o = C
		goto b
	}
	b4 = *I(p.Add(a, v(u(d))+12))
	switch b4 + -2 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto c
	}
l:
	aq = ap
	goto H
f:
	bE = *I(p.Add(a, v(u(l3))+164))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	ap = bF
	goto l
G:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 156, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 24, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 1708, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if ao < O {
		P = Q
		goto j
	}
	if bz < ao {
		P = Q
		goto j
	}
	ap = R
	goto l
I:
	bI = Fn52150(m, A, 8)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		t = bI
		goto J
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = ar
	bM = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4))) = t
	*I(p.Add(a, v(u(d))+24)) = t
	bN = *I(p.Add(a, v(u(d))+28))
	*I(p.Add(a, v(u(d))+28)) = bN + 1
	goto k
M:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = Fn9693(m, 168, ca, 9685386)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aB == 0 {
		o = C
		goto b
	}
	aU = 0
	k = Fn12990(m, aB)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 8))) = aU
	aC = 1
	*I(p.Add(a, v(u(k))+136)) = aC
	*B(p.Add(a, v(u(k))+132)) = b(aC)
	X = 0
	*I(p.Add(a, v(u(k))+128)) = X
	*I(p.Add(a, v(u(k))+112)) = X
	cc = 8
	*B(p.Add(a, v(u(k))+98)) = b(cc)
	*I(p.Add(a, u(k))) = 9918340
	*B(p.Add(a, v(u(k))+104)) = b(X)
	*J(p.Add(a, v(u(k))+48)) = 4294967301
	*I(p.Add(a, v(u(k))+44)) = 15078284
	*I(p.Add(a, v(u(k))+116)) = k + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(k+152)), 0, 8))) = aU
	cN = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aV = cN * 21
	if base.I32_wrap_i64(j(v(aV)>>32)) != 0 {
		goto O
	}
	aD = base.I32_wrap_i64(aV)
P:
	*I(p.Add(a, v(u(k))+80)) = aD
	cd = 8
	*B(p.Add(a, v(u(k))+98)) = b(cd)
	ce = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 1))) = b(ce)
	*J(p.Add(a, v(u(k))+48)) = 4294967301
	*I(p.Add(a, v(u(k))+44)) = 15078284
	aW = 0
	*J(p.Add(a, v(u(k))+144)) = aW
	aE = 1
	*I(p.Add(a, v(u(k))+80)) = aE
	*H(p.Add(a, v(u(k))+103)) = h(aE)
	*I(p.Add(a, u(k))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(k+152)), 0, 8))) = aW
	*I(p.Add(a, v(u(d))+16)) = k
	goto c
N:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ax = Fn9693(m, 168, b5, 9685386)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if ax == 0 {
		o = C
		goto b
	}
	aR = 0
	g = Fn12990(m, ax)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 8))) = aR
	ay = 1
	*I(p.Add(a, v(u(g))+136)) = ay
	*B(p.Add(a, v(u(g))+132)) = b(ay)
	W = 0
	*I(p.Add(a, v(u(g))+128)) = W
	*I(p.Add(a, v(u(g))+112)) = W
	b7 = 8
	*B(p.Add(a, v(u(g))+98)) = b(b7)
	*I(p.Add(a, u(g))) = 9918340
	*B(p.Add(a, v(u(g))+104)) = b(W)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	*I(p.Add(a, v(u(g))+116)) = g + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 8))) = aR
	cM = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aS = cM * 21
	if base.I32_wrap_i64(j(v(aS)>>32)) != 0 {
		goto Q
	}
	az = base.I32_wrap_i64(aS)
R:
	*I(p.Add(a, v(u(g))+80)) = az
	b8 = 8
	*B(p.Add(a, v(u(g))+98)) = b(b8)
	b9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 1))) = b(b9)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	aT = 0
	*J(p.Add(a, v(u(g))+144)) = aT
	aA = 1
	*I(p.Add(a, v(u(g))+80)) = aA
	*H(p.Add(a, v(u(g))+103)) = h(aA)
	*I(p.Add(a, u(g))) = 9756752
	*J(p.Add(a, base.MemoryEA(m, v(u(g+152)), 0, 8))) = aT
	o = g
	goto b
Q:
	az = -1
	goto R
O:
	aD = -1
	goto P
u:
	Y = *I(p.Add(a, v(u(d))+16))
	ci = *I(p.Add(a, v(u(d))+20))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	if cj != 0 {
		Z = Y
		goto v
	}
	if Y != 0 {
		o = Y
		goto b
	}
	aF = Fn9798(m, 168)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	n = Fn10072(m, aF)
	a = m.M
	cl = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))) = b(cl)
	cm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 1))) = b(cm)
	*J(p.Add(a, v(u(n))+48)) = 4294967301
	*I(p.Add(a, v(u(n))+44)) = 15078284
	aX = 0
	*J(p.Add(a, v(u(n))+144)) = aX
	aG = 1
	*I(p.Add(a, v(u(n))+80)) = aG
	*H(p.Add(a, v(u(n))+103)) = h(aG)
	*I(p.Add(a, u(n))) = 9755912
	*J(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 8))) = aX
	o = n
	goto b
w:
	cq = Fn52150(m, D, 8)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		w = cq
		goto x
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = Z
	cu = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4))) = w
	*I(p.Add(a, v(u(d))+24)) = w
	cv = *I(p.Add(a, v(u(d))+28))
	*I(p.Add(a, v(u(d))+28)) = cv + 1
	goto i
z:
	aL = *I(p.Add(a, v(u(d))+28))
	if aL == 0 {
		goto m
	}
	cC = *I(p.Add(a, v(u(d))+20))
	if cC == 14814388 {
		goto m
	}
	aM = *I(p.Add(a, v(u(d))+24))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = aN
	if aN != 14814388 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4))) = aM
S:
	cD = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(l1))+164)) = cD
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	*I(p.Add(a, v(u(l1))+172)) = cE + aL
m:
	z = l1
	goto E
A:
	aI = -1
	goto B
C:
	aK = cB
	goto D
}
func Fn26708(m *base.Module, l0 int32) {
	a := m.M
	var G, ai, bn, aj, bo, bp, bq, br, bs, ak, H, al, bt, f, bu, am i
	var an, d, bv, ao, bw, bx, ap, by, c, aq, bz, bA, bB, bC, ar, o i
	var as, at, au, K, av, bD, h, aw, bE, q, bF, bG, L, ax, ay, bH i
	var bI, az, bJ, bK, bL, bM, bN, aA, N, g, O, bO, bP, bQ, bR, bS i
	var bT, bU, aB, bV, r, bW, P, bX, Q, s, t, w, bY, bZ, aC, aD i
	var aE, R, aF, b0, k, aG, b1, x, b2, b3, S, aH, aI, b4, y, b5 i
	var T, b6, aJ, aK, U, e, b7, aL, b8, b9, aM, ca, cb, cc, cd, aN i
	var V, aO, W, X, aP, aQ, ce, cf, Y, aR, aS, cg, ch, ci, cj, Z i
	var aT, aU, aa, aV, aW, ck, cl, cm, cn, aX, aY, ab, aZ, a0, co, cp i
	var cq, cr, a1, z, a2, a3, a4, ac, a5, cs, l, a6, ct, A, cu, cv i
	var ad, a7, a8, cw, cx, cy, cz, ae, a9, cA, cB, ba, cC, cD, af, C i
	var bb, cE, cF, cG, cH, cI, bc, bd, be, bf, D, bg, bh, bi, ag, bj i
	var cJ, n, bk, cK, E, cL, cM, ah, bl, bm, cN, cO, cP, cQ, cR, cS i
	var cT i
	var F j
	_, _, _, _, _, _, _, _ = bo, bq, bT, bW, b5, cm, cq, cE
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = G
	ai = *I(p.Add(a, v(u(l0))+4))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4300, 4)))
	if bn == 160 {
		goto i
	}
	aj = 3268
	bo = Fn9546(m, ai+aj)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 4))) = G
	bp = *I(p.Add(a, v(u(l0))+4))
	bq = Fn9550(m, bp+aj)
	a = m.M
j:
	br = *I(p.Add(a, v(u(l0))+12))
	if br == 0 {
		goto k
	}
	bs = *I(p.Add(a, v(u(l0))+68))
	if bs == 0 {
		goto b
	}
	ak = 0
	H = ak
	al = ak
l:
	bt = *I(p.Add(a, v(u(l0))+12))
	f = bt + H
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 4)))
	if am == 0 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 1768, 8))) = 0
m:
	an = f + 52
	d = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if d == 0 {
		goto d
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 1))))
	if bv != 1 {
		goto n
	}
	ao = 0
	*I(p.Add(a, v(u(d))+108)) = ao
	*B(p.Add(a, v(u(d))+112)) = b(ao)
	bw = *I(p.Add(a, v(u(d))+96))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, v(u(d))+96)) = 0
n:
	bx = *I(p.Add(a, v(u(d))+12))
	if bx == 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+12)) = 0
d:
	ap = 0
	*I(p.Add(a, u(an))) = ap
	by = *I(p.Add(a, u(f)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	if c == ap {
		goto o
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1695, 1))) = b(aq)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1712, 4))) = aq
o:
	Fn26709(m, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if 3 < u(bA+-2) {
		goto p
	}
	if c == 0 {
		goto q
	}
	Fn27324(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn27325(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
q:
	ar = f + 48
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if as == 0 {
		goto r
	}
	at = 0
	au = as
	K = at
	av = at
s:
	bD = *I(p.Add(a, v(u(o))+4))
	h = bD + K
	aw = h + 16
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if bE != 1 {
		L = au
		goto t
	}
	q = 0
	*B(p.Add(a, u(aw))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = q
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, bF)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4))) = q
	*I(p.Add(a, u(h))) = q
	bG = *I(p.Add(a, v(u(o))+8))
	L = bG
t:
	ax = av + 1
	if u(ax) < u(L) {
		au = L
		K = K + 36
		av = ax
		goto s
	}
	*I(p.Add(a, v(u(o))+8)) = 0
r:
	*I(p.Add(a, u(ar))) = 0
p:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if ay == 0 {
		goto e
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 432, 4)))
	if bH != 1 {
		goto e
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = F
	Fn27324(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
e:
	az = al + 1
	bJ = *I(p.Add(a, v(u(l0))+68))
	if u(az) < u(bJ) {
		H = H + 88
		al = az
		goto l
	}
b:
	cc = *I(p.Add(a, v(u(l0))+8))
	cd = *I(p.Add(a, v(u(l0))+16))
	if cc|cd == 0 {
		goto f
	}
	aN = *I(p.Add(a, v(u(l0))+68))
	if aN == 0 {
		goto f
	}
	V = 0
	aO = V
	W = V
	X = V
	aP = aN
u:
	aQ = *I(p.Add(a, v(u(l0))+8))
	if aQ == 0 {
		goto v
	}
	Y = aQ + W
w:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	if aS == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 1708, 4))) = 0
x:
	cg = *I(p.Add(a, u(aR)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 12, 4)))
	if ch != 0 {
		Z = aP
		goto y
	}
	Fn26709(m, Y)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, v(u(l0))+68))
	Z = cj
y:
	aT = aO + 1
	if u(aT) < u(Z) {
		aO = aT
		W = W + 136
		X = X + 4
		aP = Z
		goto u
	}
f:
	aU = *I(p.Add(a, v(u(l0))+228))
	if aU == 14814388 {
		goto z
	}
	aa = aU
A:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cm = m.T0[cl].(func(*base.Module, i) i)(m, aW)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aV != 14814388 {
		aa = aV
		goto A
	}
z:
	*I(p.Add(a, v(u(l0))+232)) = l0 + 228
	aX = 14814388
	*I(p.Add(a, v(u(l0))+228)) = aX
	*I(p.Add(a, v(u(l0))+236)) = 0
	aY = *I(p.Add(a, v(u(l0))+252))
	if aY == aX {
		goto B
	}
	ab = aY
C:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, a0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aZ != 14814388 {
		ab = aZ
		goto C
	}
B:
	*I(p.Add(a, v(u(l0))+256)) = l0 + 252
	*I(p.Add(a, v(u(l0))+252)) = 14814388
	a1 = 0
	*I(p.Add(a, v(u(l0))+260)) = a1
	z = l0 + 272
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if a2 == a1 {
		goto D
	}
	a3 = 0
	a4 = a2
	ac = a3
	a5 = a3
E:
	cs = *I(p.Add(a, v(u(z))+4))
	l = cs + ac
	a6 = l + 16
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	if ct != 1 {
		ad = a4
		goto F
	}
	A = 0
	*B(p.Add(a, u(a6))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4))) = A
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, cu)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = A
	*I(p.Add(a, u(l))) = A
	cv = *I(p.Add(a, v(u(z))+8))
	ad = cv
F:
	a7 = a5 + 1
	if u(a7) < u(ad) {
		a4 = ad
		ac = ac + 36
		a5 = a7
		goto E
	}
	*I(p.Add(a, v(u(z))+8)) = 0
D:
	a8 = *I(p.Add(a, v(u(l0))+416))
	if a8 == 0 {
		goto g
	}
	Fn26710(m, a8+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, v(u(l0))+416))
	Fn26710(m, cx+64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *I(p.Add(a, v(u(l0))+520))
	if cz == 0 {
		goto g
	}
	ae = 128
	a9 = 0
G:
	cA = *I(p.Add(a, v(u(l0))+416))
	Fn26710(m, cA+ae)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ba = a9 + 1
	cC = *I(p.Add(a, v(u(l0))+520))
	if u(ba) < u(cC) {
		ae = ae + 32
		a9 = ba
		goto G
	}
g:
	cD = *I(p.Add(a, v(u(l0))+576))
	af = cD
H:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if C == 0 {
		goto I
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if bb == 0 {
		goto J
	}
	cE = Fn13846(m, bb)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
J:
	Fn27324(m, C)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn27325(m, C)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, u(af)))
	af = cI
	goto H
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 4))) = G
	goto j
k:
	bK = *I(p.Add(a, v(u(l0))+4))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 1024, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 97, 1))))
	if bM != 1 {
		goto b
	}
	bN = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 344, 4)))
	if aA == 0 {
		goto K
	}
	N = aA
L:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 100, 4)))
	if g == 0 {
		goto M
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if O == 0 {
		goto c
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1697, 1))))
	if bO != 1 {
		goto c
	}
	bP = 0
	*B(p.Add(a, v(u(g))+1697)) = b(bP)
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1706, 1))))
	if bQ != 1 {
		goto c
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 260, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i) i)(m, O, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1768, 8))) = 0
M:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 212, 4)))
	if aB != 0 {
		N = aB
		goto L
	}
K:
	bV = *I(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, v(u(l0))+32))
	bW = base.B2i32(r < 0)
	if r < 0 {
		goto N
	}
	P = r
O:
	if P == 0 {
		goto P
	}
	bX = *I(p.Add(a, v(u(l0))+36))
	if r < 0 {
		goto Q
	}
	Q = l0 + 36
R:
	s = Q
S:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if w == 0 {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 1768, 8))) = 0
T:
	Fn27324(m, w)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn27325(m, w)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if aC == 0 {
		goto U
	}
	aD = 0
	aE = aC
	R = aD
	aF = aD
V:
	b0 = *I(p.Add(a, v(u(t))+4))
	k = b0 + R
	aG = k + 16
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if b1 != 1 {
		S = aE
		goto W
	}
	x = 0
	*B(p.Add(a, u(aG))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = x
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, b2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4))) = x
	*I(p.Add(a, u(k))) = x
	b3 = *I(p.Add(a, v(u(t))+8))
	S = b3
W:
	aH = aF + 1
	if u(aH) < u(S) {
		aE = S
		R = R + 36
		aF = aH
		goto V
	}
	*I(p.Add(a, v(u(t))+8)) = 0
U:
	aI = s + 8
	if aI != Q+P<<3 {
		s = aI
		goto S
	}
P:
	b4 = *I(p.Add(a, v(u(l0))+60))
	y = *I(p.Add(a, v(u(l0))+52))
	b5 = base.B2i32(y < 0)
	if y < 0 {
		goto X
	}
	T = y
Y:
	if T == 0 {
		goto Z
	}
	b6 = *I(p.Add(a, v(u(l0))+56))
	if y < 0 {
		goto aa
	}
	aJ = l0 + 56
ab:
	aK = T << 2
	U = aJ
ac:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if e == 0 {
		goto h
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 1))))
	if b7 != 1 {
		goto ad
	}
	aL = 0
	*I(p.Add(a, v(u(e))+108)) = aL
	*B(p.Add(a, v(u(e))+112)) = b(aL)
	b8 = *I(p.Add(a, v(u(e))+96))
	Fn9058(m, b8)
	a = m.M
	*J(p.Add(a, v(u(e))+96)) = 0
ad:
	b9 = *I(p.Add(a, v(u(e))+12))
	if b9 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(e))+12)) = 0
h:
	aM = aK + -4
	if aM != 0 {
		aK = aM
		U = U + 4
		goto ac
	}
Z:
	ca = *I(p.Add(a, v(u(l0))+32))
	if ca < 0 {
		goto ae
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
af:
	cb = *I(p.Add(a, v(u(l0))+52))
	if cb < 0 {
		goto ag
	}
	*I(p.Add(a, v(u(l0))+52)) = 0
	goto b
a:
	return
N:
	P = bV
	goto O
Q:
	Q = bX
	goto R
X:
	T = b4
	goto Y
aa:
	aJ = b6
	goto ab
ae:
	*I(p.Add(a, v(u(l0))+40)) = 0
	goto af
ag:
	*I(p.Add(a, v(u(l0))+60)) = 0
	goto b
v:
	ce = *I(p.Add(a, v(u(l0))+16))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+X)), 0, 4)))
	Y = cf
	goto w
I:
	*I(p.Add(a, v(u(l0))+580)) = l0 + 576
	*I(p.Add(a, v(u(l0))+576)) = 14814388
	*I(p.Add(a, v(u(l0))+584)) = 0
	bc = l0 + 588
	bd = bc
ah:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	if bf == 0 {
		goto ai
	}
	D = bf + 24
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if bg == 0 {
		goto aj
	}
	bh = 0
	bi = bg
	ag = bh
	bj = bh
ak:
	cJ = *I(p.Add(a, v(u(D))+4))
	n = cJ + ag
	bk = n + 16
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if cK != 1 {
		ah = bi
		goto al
	}
	E = 0
	*B(p.Add(a, u(bk))) = b(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = E
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, cL)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4))) = E
	*I(p.Add(a, u(n))) = E
	cM = *I(p.Add(a, v(u(D))+8))
	ah = cM
al:
	bl = bj + 1
	if u(bl) < u(ah) {
		bi = ah
		ag = ag + 36
		bj = bl
		goto ak
	}
	*I(p.Add(a, v(u(D))+8)) = 0
aj:
	bd = be
	goto ah
ai:
	*I(p.Add(a, v(u(l0))+592)) = bc
	*I(p.Add(a, v(u(l0))+588)) = 14814388
	bm = 0
	*I(p.Add(a, v(u(l0))+596)) = bm
	cN = *I(p.Add(a, v(u(l0))+408))
	if cN == bm {
		goto am
	}
	*I(p.Add(a, v(u(l0))+408)) = 0
am:
	cO = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 472, 4)))
	if cP != 1 {
		goto an
	}
	cQ = *I(p.Add(a, v(u(l0))+468))
	if cQ < 0 {
		goto ao
	}
	*I(p.Add(a, v(u(l0))+468)) = 0
ap:
	Fn26711(m, l0+464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *I(p.Add(a, v(u(l0))+492))
	if cS < 0 {
		goto aq
	}
	*I(p.Add(a, v(u(l0))+492)) = 0
ar:
	Fn26712(m, l0+488)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
an:
	return
ao:
	*I(p.Add(a, v(u(l0))+476)) = 0
	goto ap
aq:
	*I(p.Add(a, v(u(l0))+500)) = 0
	goto ar
}
func Fn27398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, g, ab, aR, aS, aT, aU, aV, aW, aX, ac, ad, aY, aZ, a0, a1 i
	var a2, ae, a3, a4, a5, a6, af, a7, a8, a9, ba, bb, bc, ag, ah, bd i
	var l, ai, be, bf, bg, bh, G, bi, bj, bk, aj, bl, bm, ak, bn, H i
	var bo, bp, bq, br, bs, q, bt, K, bu, bv, bw, f, bx, al, by, bz i
	var bA, bB, bC, bD, bE, am, bF, bG, bH, bI, bJ, bK, bL, r, bM, L i
	var bN, bO, bP, e, N, bQ, bR, bS, bT, an, bU, O, ao, s, ap, aq i
	var ar, bV, bW, bX, bY, as, bZ, b0, b1, b2, b3, t, w, b4, P, b5 i
	var b6, b7, c, b8, at, b9, ca, au, av, cb, aw, cc, cd, ce, cf, k i
	var cg, x, ch, ci, y, cj, Q, R, n, ax, S, ay, T, ck, o, U j
	var az, V, cl, cm, cn, co, cp j
	var aA, aB, aC, aD, z, A, W, C, X, E, cq, aE, cr, aF, aG, F d
	var aH, aI, aJ, Y, h, cs, Z, aK, aL, aM, ct, aN, aO, aP, cu, aa d
	_, _, _ = a9, bD, b1
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto j
	}
	aV = *I(p.Add(a, v(u(l0))+12))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 300, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 616, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = aX
b:
	m.G0 = g + 16
	return
j:
	ac = 0
	ad = *I(p.Add(a, v(u(l0))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, ad)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 140, 4)))
	if a2 != 0 {
		l = ac
		goto c
	}
	ae = *I(p.Add(a, v(u(l0))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto k
	}
	af = *I(p.Add(a, v(u(l0))+16))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, af)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l0))+16))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 80, 1))))
	if bc != 0 {
		l = ac
		goto c
	}
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if ah == 41 {
		goto l
	}
	if ah != 6 {
		l = 1
		goto c
	}
l:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 64, 4)))
	l = base.B2i32(bd != l0)
c:
	ai = *I(p.Add(a, v(u(l0))+16))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 40, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, ai)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 356, 4)))
	if G != 0 {
		goto m
	}
	x = 0
n:
	aj = *I(p.Add(a, v(u(l0))+16))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 40, 4)))
	ak = m.T0[bm].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 352, 4)))
	if H == 0 {
		goto o
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 132, 4)))
	ch = m.T0[bp].(func(*base.Module, i) j)(m, H)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = ch
d:
	bs = *I(p.Add(a, v(u(l0))+12))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 552, 8)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	K = *I(p.Add(a, v(u(q))+4))
	if u(bt-K) < 16 {
		goto p
	}
	*I(p.Add(a, v(u(q))+4)) = K + 16
	f = K
q:
	if f == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, v(u(f))+4)) = 0
	bx = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(f))) = bx
r:
	Q = cj & 32
	if l == 0 {
		goto s
	}
	al = *I(p.Add(a, v(u(l0))+16))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, al)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto e
	}
	bC = *I(p.Add(a, v(u(l0))+16))
	bD = Fn27401(m, l1, 0, bC, f, base.B2i32(Q != 0))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
e:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bJ != 1 {
		goto t
	}
	bK = *I(p.Add(a, v(u(f))+4))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	aq = bL
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = aq
	if l == 0 {
		goto b
	}
	ay = y + x
	if v(ay) < v(y) {
		goto v
	}
	T = ay
w:
	if x != 0 {
		goto x
	}
	if T == -1 {
		goto b
	}
x:
	ar = *I(p.Add(a, v(u(l0))+16))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto y
	}
	as = *I(p.Add(a, v(u(l0))+16))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, as)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, v(u(l0))+16))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(b3)), 64, 8)))
	if ck != 0 {
		goto b
	}
y:
	t = *I(p.Add(a, v(u(l0))+36))
	w = *I(p.Add(a, v(u(l1))+12))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	P = *I(p.Add(a, v(u(w))+4))
	if u(b4-P) < 136 {
		goto z
	}
	*I(p.Add(a, v(u(w))+4)) = P + 136
	c = P
A:
	if c != 0 {
		goto B
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	av = b8 & -3
C:
	cb = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(cb)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = l0 + 144
	aw = 0
	*B(p.Add(a, v(u(c))+121)) = b(aw)
	*J(p.Add(a, v(u(c))+112)) = x
	*J(p.Add(a, v(u(c))+104)) = T
	*I(p.Add(a, v(u(c))+96)) = t
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(cc)
	cl = j(v(Q) >> 5)
	*B(p.Add(a, v(u(c))+120)) = b(cl)
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = cd
	ce = i(*B(p.Add(a, v(u(t))+2)))
	cf = ce&2 | av
	*B(p.Add(a, v(u(c))+2)) = b(cf)
	k = *I(p.Add(a, v(u(c))+96))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	if base.F64_ge(F, d(0)) == aw {
		Y = d(-1)
		goto f
	}
	cm = *J(p.Add(a, v(u(c))+112))
	aH = base.F64_convert_i64_u(cm)
	if base.F64_le(F, aH) != 0 {
		Y = d(0)
		goto f
	}
	cn = *J(p.Add(a, v(u(c))+104))
	aI = base.F64_convert_i64_u(cn)
	if base.F64_gt(F, aI) != 0 {
		goto D
	}
	aJ = F
E:
	Y = base.F64_sub(aJ, aH)
f:
	*D(p.Add(a, v(u(c))+56)) = Y
	h = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 8)))
	if base.F64_lt(h, d(0)) == 0 {
		goto F
	}
	cs = *D(p.Add(a, v(u(k))+64))
	*D(p.Add(a, v(u(c))+64)) = cs
	aa = d(-1e+12)
g:
	*D(p.Add(a, v(u(c))+72)) = aa
	*I(p.Add(a, v(u(l0))+36)) = c
	goto b
a:
	return
m:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 132, 4)))
	cg = m.T0[bj].(func(*base.Module, i) j)(m, G)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	x = cg
	goto n
o:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 498, 1))))
	if br != 1 {
		y = -1
		goto d
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1448, 8)))
	y = ci
	goto d
p:
	bu = Fn52150(m, q, 16)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		f = bu
		goto q
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	am = 0
	bF = *I(p.Add(a, v(u(l0))+16))
	bG = Fn27401(m, l1, am, bF, am, base.B2i32(Q != 0))
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	*I(p.Add(a, v(u(g))+8)) = bG
	Fn27402(m, f, g+8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto e
t:
	r = *I(p.Add(a, v(u(l1))+12))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	L = *I(p.Add(a, v(u(r))+4))
	if u(bM-L) < 136 {
		goto G
	}
	*I(p.Add(a, v(u(r))+4)) = L + 136
	e = L
H:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = N
	R = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = R
	n = 0
	*J(p.Add(a, v(u(e))+80)) = n
	*J(p.Add(a, v(u(e))+72)) = R
	*J(p.Add(a, v(u(e))+64)) = R
	ax = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = ax
	*I(p.Add(a, v(u(e))+48)) = N
	*J(p.Add(a, v(u(e))+40)) = n
	S = 1
	*J(p.Add(a, v(u(e))+32)) = S
	*J(p.Add(a, v(u(e))+24)) = S
	*J(p.Add(a, v(u(e))+16)) = ax
	*J(p.Add(a, v(u(e))+4)) = n
	bQ = 255
	*B(p.Add(a, v(u(e))+3)) = b(bQ)
	*J(p.Add(a, v(u(e))+96)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+102)), 0, 8))) = n
	bR = i(*B(p.Add(a, v(u(e))+2)))
	bS = bR & 252
	*B(p.Add(a, v(u(e))+2)) = b(bS)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = S
	*I(p.Add(a, v(u(e))+96)) = f
	bT = 37
	*B(p.Add(a, u(e))) = b(bT)
	an = *I(p.Add(a, v(u(f))+8))
	if an != 0 {
		goto I
	}
	aG = d(0)
J:
	*D(p.Add(a, v(u(e))+56)) = aG
	aq = e
	goto u
G:
	bN = Fn52150(m, r, 136)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		e = bN
		goto H
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bU = *I(p.Add(a, v(u(f))+4))
	aA = d(0)
	aB = d(-1e+12)
	O = bU
	aC = aA
	ao = an << 3
	aD = aA
	z = aB
	A = aB
K:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 8)))
	if base.F64_ne(A, d(-1e+12)) != 0 {
		goto L
	}
	C = W
h:
	*D(p.Add(a, v(u(e))+64)) = C
	X = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 8)))
	if base.F64_ne(z, d(-1e+12)) != 0 {
		goto M
	}
	E = X
i:
	*D(p.Add(a, v(u(e))+72)) = E
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 8)))
	aE = base.F64_add(aD, cq)
	*D(p.Add(a, v(u(e))+80)) = aE
	cr = *D(p.Add(a, v(u(s))+56))
	aF = base.F64_add(aC, cr)
	ap = ao + -8
	if ap != 0 {
		O = O + 8
		aC = aF
		ao = ap
		aD = aE
		z = E
		A = C
		goto K
	}
	aG = aF
	goto J
L:
	if base.F64_eq(W, d(-1e+12)) != 0 {
		C = A
		goto h
	}
	C = base.F64_add(A, W)
	goto h
M:
	if base.F64_eq(X, d(-1e+12)) != 0 {
		E = z
		goto i
	}
	E = base.F64_add(z, X)
	goto i
v:
	T = -1
	goto w
z:
	b5 = Fn52150(m, w, 136)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		c = b5
		goto A
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(at)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = o
	U = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = U
	*J(p.Add(a, v(u(c))+80)) = o
	*J(p.Add(a, v(u(c))+72)) = U
	*J(p.Add(a, v(u(c))+64)) = U
	az = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = az
	*I(p.Add(a, v(u(c))+48)) = at
	*J(p.Add(a, v(u(c))+40)) = o
	V = 1
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, v(u(c))+24)) = V
	*J(p.Add(a, v(u(c))+16)) = az
	*J(p.Add(a, v(u(c))+4)) = o
	b9 = 255
	*B(p.Add(a, v(u(c))+3)) = b(b9)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = o
	ca = i(*B(p.Add(a, v(u(c))+2)))
	au = ca & -4
	*B(p.Add(a, v(u(c))+2)) = b(au)
	av = au
	goto C
D:
	aJ = aI
	goto E
F:
	Z = *D(p.Add(a, v(u(k))+56))
	if base.F64_lt(Z, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = h
		aa = h
		goto g
	}
	co = *J(p.Add(a, v(u(c))+104))
	aK = base.F64_div(base.F64_convert_i64_u(co), Z)
	aL = d(1)
	if base.F64_lt(aK, aL) != 0 {
		goto N
	}
	aM = aL
O:
	ct = *D(p.Add(a, v(u(k))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(aM, base.F64_sub(ct, h)), h)
	cp = *J(p.Add(a, v(u(c))+112))
	aN = base.F64_div(base.F64_convert_i64_u(cp), Z)
	aO = d(1)
	if base.F64_lt(aN, aO) != 0 {
		goto P
	}
	aP = aO
Q:
	cu = *D(p.Add(a, v(u(k))+64))
	aa = base.F64_add(base.F64_mul(aP, base.F64_sub(cu, h)), h)
	goto g
N:
	aM = aK
	goto O
P:
	aP = aN
	goto Q
}
func Fn37077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bi, c, N, ai, g, k, bj, l, aj, A, bk, bl, bm, ak, bn, al i
	var am, bo, O, bp, n, t, C, bq, an, P, Q, br, ao, ap, bs, R i
	var S, T, aq, ar, bt, bu, U, as, o, V, at, au, av, bv, bw, w i
	var bx, by, W, aw, ax, bz, bA, bB, ay, X, bC, az, bD, E, bE, aA i
	var bF, bG, bH, bI, F, bJ, bK, bL, bM, bN, aB, bO, bP, aC, q, Y i
	var aD, aE, aF, bQ, bR, x, bS, bT, Z, aG, aH, bU, bV, bW, aI, aa i
	var bX, aJ, bY, aK, bZ, aL, b0, b1, b2, b3, b4, b5, b6, r, b7, b8 i
	var b9, ca, cb, cc, y, z, cd, ce, cf, f, cg, aM, ch, ci, cj, ck i
	var cl, ab, aN, cm, G, cn, aO, aP, co, cp, aQ, aR, aS, cq, cr, aT i
	var aU, ac, K, ad, e, cs, ct, ae, cu, cv, aV, aW, cw, cx, L, aX i
	var aY, af, cy, cz, cA, cB, aZ, cC, cD, a0, cE, cF, a1, cG, a2, cH i
	var ag, cI, a3, cJ, a4, cK, s i
	var a5, a6, a7, ah, a8, cL, a9, ba, bb, bc, cM, cN, cO, cP d
	var cQ, cR, cS, cT, bd, cU, cV, cW, be, bf, bg, cX, bh j
	_, _, _ = cg, ck, cn
	bi = m.G0
	c = bi - 400
	m.G0 = c
	N = 1
	ai = 24
	g = l1 + ai
	k = l2 + ai
	bj = m.G0
	l = bj - 16
	m.G0 = l
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a5
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(l))) = a7
	if base.F64_lt(base.F64_sub(a6, a5), d(6.283185307179586)) == 0 {
		goto f
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	a8 = base.F64_sub(ah, a7)
	if base.F64_lt(a8, d(6.283185307179586)) == 0 {
		goto f
	}
	cL = Fn29993(m, l+8, l)
	a = m.M
	a9 = *D(p.Add(a, v(u(l))+8))
	ba = base.F64_add(cL, a9)
	if base.F64_gt(ba, a6) == 0 {
		goto f
	}
	bb = base.F64_add(a8, base.F64_add(ba, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bb, ah)), d(3.141592653589793)) != 0 {
		goto n
	}
	bc = bb
o:
	if base.F64_lt(bc, a9) != 0 {
		A = 1
		goto g
	}
f:
	aj = 1
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(cM, cN) != 0 {
		A = aj
		goto g
	}
	cO = *D(p.Add(a, v(u(g))+16))
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	if base.F64_gt(cO, cP) != 0 {
		A = aj
		goto g
	}
	A = 0
g:
	m.G0 = l + 16
	if A != 0 {
		s = N
		goto a
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if bk&1 != 0 {
		s = N
		goto a
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if bl&1 != 0 {
		s = N
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	bn = *I(p.Add(a, v(u(l1))+12))
	al = ak + bn*44
	am = *I(p.Add(a, v(u(l1))+16))
	if -1 < am {
		goto p
	}
	O = al + 4
q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	an = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = Q
	*I(p.Add(a, v(u(c))+392)) = P
	br = *I(p.Add(a, v(u(l2))+12))
	ao = ak + br*44
	ap = *I(p.Add(a, v(u(l2))+16))
	if -1 < ap {
		goto r
	}
	R = ao + 4
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = T
	*I(p.Add(a, v(u(c))+384)) = S
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, u(l1)))
	bt = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+380)) = bt
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+376)) = bu
	U = 0
	*I(p.Add(a, v(u(c))+372)) = U
	*I(p.Add(a, v(u(c))+368)) = U
	*I(p.Add(a, v(u(c))+364)) = U
	as = c + 392
	o = c + 372
	V = c + 368
	at = c + 364
	au = c + 380
	av = c + 376
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bw = *I(p.Add(a, v(u(l1))+72))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bv + bw*w
	bx = *I(p.Add(a, u(as)))
	by = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = bx + by*w + w
	W = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = W + w
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = W
	aw = W
t:
	ax = *I(p.Add(a, u(o)))
	bz = *I(p.Add(a, u(at)))
	if ax == bz {
		ay = aw
		goto u
	}
	bA = Fn32925(m, ar, ax, l1+w, k, t)
	a = m.M
	if bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, u(V)))
	ay = bB
u:
	*I(p.Add(a, u(o))) = ay
	E = 1
	*B(p.Add(a, v(u(c))+360)) = b(E)
	*I(p.Add(a, v(u(c))+356)) = Q
	*I(p.Add(a, v(u(c))+352)) = P
	bE = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bE
	Fn30113(m, c+348, E)
	a = m.M
	aA = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = aA
	*I(p.Add(a, v(u(c))+368)) = aA + 24
	Fn30113(m, c+348, 1)
	a = m.M
w:
	bF = *I(p.Add(a, v(u(c))+368))
	bG = *I(p.Add(a, v(u(c))+364))
	if bF == bG {
		s = E
		goto a
	}
	bH = *I(p.Add(a, v(u(c))+372))
	bI = Fn32925(m, 0-ar, bH, g, k, t)
	a = m.M
	if bI != 0 {
		s = E
		goto a
	}
	F = 0
	*B(p.Add(a, v(u(c))+312)) = b(F)
	bJ = 1
	*B(p.Add(a, v(u(c))+308)) = b(bJ)
	*I(p.Add(a, v(u(c))+304)) = Q
	*I(p.Add(a, v(u(c))+300)) = P
	bK = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bK
	bL = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bL
	bM = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bM
	bN = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bN
	*I(p.Add(a, v(u(c))+280)) = l1
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cQ
	aB = C + 8
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cR
	bO = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+276)) = bO
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+272)) = bP
	*I(p.Add(a, v(u(c))+268)) = F
	*I(p.Add(a, v(u(c))+264)) = F
	*I(p.Add(a, v(u(c))+260)) = F
	aC = c + 384
	q = c + 268
	Y = c + 264
	aD = c + 260
	aE = c + 276
	aF = c + 272
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bR = *I(p.Add(a, v(u(l2))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bQ + bR*x
	bS = *I(p.Add(a, u(aC)))
	bT = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bS + bT*x + x
	Z = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = Z + x
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = Z
	aG = Z
x:
	aH = *I(p.Add(a, u(q)))
	bU = *I(p.Add(a, u(aD)))
	if aH == bU {
		aI = aG
		goto y
	}
	bV = Fn32925(m, aq, aH, l2+x, g, t)
	a = m.M
	if bV != 0 {
		goto z
	}
	bW = *I(p.Add(a, u(Y)))
	aI = bW
y:
	*I(p.Add(a, u(q))) = aI
	aK = 1
	*B(p.Add(a, v(u(c))+256)) = b(aK)
	*I(p.Add(a, v(u(c))+252)) = T
	*I(p.Add(a, v(u(c))+248)) = S
	bZ = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bZ
	Fn30113(m, c+244, aK)
	a = m.M
	aL = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aL
	*I(p.Add(a, v(u(c))+264)) = aL + 24
	Fn30113(m, c+244, 1)
	a = m.M
A:
	b0 = *I(p.Add(a, v(u(c))+264))
	b1 = *I(p.Add(a, v(u(c))+260))
	if b0 == b1 {
		goto i
	}
	b2 = *I(p.Add(a, v(u(c))+268))
	b3 = Fn32925(m, 0-aq, b2, k, g, t)
	a = m.M
	if b3 != 0 {
		goto i
	}
	b4 = *I(p.Add(a, v(u(l1))+12))
	b5 = *I(p.Add(a, v(u(l2))+12))
	if b4 == b5 {
		goto B
	}
	b6 = *I(p.Add(a, v(u(c))+276))
	y = b6
b:
	z = 0
	*B(p.Add(a, v(u(c))+208)) = b(z)
	*B(p.Add(a, v(u(c))+204)) = b(z)
	*I(p.Add(a, v(u(c))+200)) = T
	*I(p.Add(a, v(u(c))+196)) = S
	cd = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = cd
	ce = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = ce
	cf = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = cf
	*I(p.Add(a, v(u(c))+180)) = y
	*I(p.Add(a, v(u(c))+176)) = l2
	cS = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cS
	cT = *J(p.Add(a, u(aB)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cT
	f = c + 24
	bd = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = bd
	*J(p.Add(a, v(u(f))+8)) = bd
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 2))) = h(z)
	*I(p.Add(a, v(u(f))+32)) = -1
	*B(p.Add(a, v(u(f))+28)) = b(z)
	*I(p.Add(a, v(u(f))+24)) = z
	*I(p.Add(a, u(f))) = 10841392
	cg = Fn33658(m, c+64)
	a = m.M
	aM = -1
	*I(p.Add(a, v(u(c))+84)) = aM
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+140)) = aM
	*I(p.Add(a, v(u(c))+124)) = an
	ch = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = ch
	cU = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cU
	ci = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+136)) = ci
	cV = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = cV
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ck = Fn33655(m, c+280, c+176, f, C, t, n)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto C
	}
	ab = 16
	aN = c + ab
	cm = m.G0
	G = cm - ab
	m.G0 = G
	Fn33633(m, G+8, n)
	a = m.M
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = cW
	cn = Fn33670(m, aN, cj)
	a = m.M
	m.G0 = G + ab
	aO = c + 8
	aP = *I(p.Add(a, v(u(n))+4))
	co = *I(p.Add(a, v(u(n))+16))
	cp = *I(p.Add(a, v(u(n))+20))
	aQ = co + cp
	aR = base.I32_div_u_s(aQ, i(26))
	aS = aP + aR<<2
	cq = *I(p.Add(a, v(u(n))+8))
	if cq != aP {
		goto D
	}
	aT = 0
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4))) = aT
	*I(p.Add(a, u(aO))) = aS
	be = *J(p.Add(a, v(u(c))+16))
	bf = 32
	bg = j(v(be) >> (uint(bf) % 64))
	cX = *J(p.Add(a, v(u(c))+8))
	bh = j(v(cX) >> (uint(bf) % 64))
	aU = base.I32_wrap_i64(bh)
	ac = base.I32_wrap_i64(bg)
	K = base.I32_wrap_i64(be)
F:
	ad = 0
G:
	e = ac + ad
	if e == aU {
		goto h
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 4)))
	if cs != ct {
		goto H
	}
	ae = 0
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	if cu == cv {
		L = ae
		goto c
	}
	aV = *I(p.Add(a, v(u(e))+40))
	aW = *I(p.Add(a, v(u(e))+24))
	if aW != 4 {
		goto j
	}
	if aV != 1 {
		goto j
	}
	cw = *I(p.Add(a, v(u(e))+96))
	aX = base.B2i32(cw == 1)
I:
	if aX != 0 {
		goto d
	}
h:
	a2 = base.B2i32(e != aU) & base.B2i32(bg != bh)
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))) = b(a2)
	if a2 != 0 {
		goto J
	}
	cH = *I(p.Add(a, v(u(c))+276))
	ag = cH
k:
	cI = *I(p.Add(a, v(u(c))+268))
	a3 = 24
	*I(p.Add(a, v(u(c))+268)) = cI + a3
	cJ = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = cJ + a3
	a4 = 1
	*I(p.Add(a, v(u(c))+276)) = ag + a4
	Fn30113(m, c+244, a4)
	a = m.M
	cK = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cK + 1
	goto A
a:
	m.G0 = c + 400
	return s
n:
	bc = ah
	goto o
p:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 28, 4)))
	O = bo + am*24
	goto q
r:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 28, 4)))
	R = bs + ap*24
	goto s
v:
	X = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = X + 24
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	az = 1
	*I(p.Add(a, u(au))) = bC + az
	*I(p.Add(a, u(V))) = X
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, u(av))) = bD + az
	aw = X
	goto t
J:
	s = 0
	goto a
z:
	aa = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = aa + 24
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aJ = 1
	*I(p.Add(a, u(aE))) = bX + aJ
	*I(p.Add(a, u(Y))) = aa
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(aF))) = bY + aJ
	aG = aa
	goto x
i:
	cD = *I(p.Add(a, v(u(c))+372))
	a0 = 24
	*I(p.Add(a, v(u(c))+372)) = cD + a0
	cE = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = cE + a0
	cF = *I(p.Add(a, v(u(c))+380))
	a1 = 1
	*I(p.Add(a, v(u(c))+380)) = cF + a1
	Fn30113(m, c+348, a1)
	a = m.M
	cG = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = cG + 1
	goto w
B:
	r = *I(p.Add(a, v(u(c))+276))
	b7 = *I(p.Add(a, v(u(l1))+16))
	b8 = *I(p.Add(a, v(u(l2))+16))
	if b7 != b8 {
		y = r
		goto b
	}
	if bq&1 == 0 {
		y = r
		goto b
	}
	b9 = *I(p.Add(a, v(u(c))+272))
	ca = *I(p.Add(a, v(u(c))+376))
	if b9 == ca+1 {
		ag = r
		goto k
	}
	cb = *I(p.Add(a, v(u(c))+380))
	if cb != 0 {
		y = r
		goto b
	}
	cc = *I(p.Add(a, v(u(l1))+84))
	if cc+-2 <= r {
		ag = r
		goto k
	}
	y = r
	goto b
C:
	return 0
D:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aT = cr + (aQ-aR*26)*152
	goto E
K:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ac = cC
	K = K + 4
	goto F
d:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aZ = ad + 152
	if 3952-ac+cB != aZ {
		ad = aZ
		goto G
	}
	goto K
H:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if af != 4 {
		goto l
	}
	if aY != 2 {
		goto l
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 4)))
	if cy != 2 {
		goto e
	}
	goto d
c:
	aX = L
	goto I
j:
	if aW != 3 {
		L = ae
		goto c
	}
	if aV != 1 {
		L = ae
		goto c
	}
	cx = *I(p.Add(a, v(u(e))+96))
	L = base.B2i32(cx == 1)
	goto c
e:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 1))))
	if cA != 1 {
		goto h
	}
	goto d
l:
	if af != 3 {
		goto m
	}
	if aY != 2 {
		goto m
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 4)))
	if cz != 2 {
		goto e
	}
	goto d
m:
	if 1 < u(af+-3) {
		goto h
	}
	goto e
	goto e
}
func Fn37813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, c, q, T, f, g, r, U, e, s, t, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, V, aU, aV, aW, aX, W, X, aY, C, E, F, aZ i
	var a0, Y, Z, a1, G, K, L, aa, ab, a2, a3, w, ac, k, N, ad i
	var ae, af, a4, a5, O, a6, a7, ag, ah, ai, a8, a9, aj, ba, ak, bb i
	var bc, z, bd, al, be, bf, bg, bh, n, bi, bj, bk, bl, A, bm, bn i
	var bo, am, l, P, an, ao, ap, bp, bq, Q, br, bs, aq, ar, bt, bu i
	var as, bv, at, bw, bx, au, by, av, bz, bA, bB, bC, x, bD, bE, bF i
	var aw, bG, bH, ax, bI, bJ, bK, bL, bM, bN, bO, bP, y, bQ, ay, bR i
	var bS, az, bT, bU, R, bV, bW, bX, aA, bY, aB, bZ, b0, b1, aC, b2 i
	var b3, aD, b4, b5, S, b6, b7, b8, aE, b9, aF, ca, cb, cc, cd, ce i
	var aG, cf, cg, aH, ch, ci, aI, cj, ck, aJ, cl, o i
	var cm, cn, co, cp, cq, cr, cs, ct d
	var cu, cv j
	_, _ = bH, bM
	aK = m.G0
	c = aK - 304
	m.G0 = c
	q = 1
	T = 24
	f = l1 + T
	g = l2 + T
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(cm, cn) != 0 {
		r = q
		goto d
	}
	co = *D(p.Add(a, u(f)))
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(co, cp) != 0 {
		r = q
		goto d
	}
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	cr = *D(p.Add(a, v(u(g))+8))
	if base.F64_lt(cq, cr) != 0 {
		r = q
		goto d
	}
	cs = *D(p.Add(a, v(u(f))+8))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(cs, ct) != 0 {
		r = q
		goto d
	}
	r = 0
d:
	if r != 0 {
		o = q
		goto c
	}
	U = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, v(u(l0))+8))
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, u(l0)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aQ != U {
		goto h
	}
	aR = *I(p.Add(a, v(u(l1))+64))
	aS = *I(p.Add(a, v(u(l1))+68))
	if u(aR+1) < u(aS) {
		o = U
		goto c
	}
h:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aT != 1 {
		goto i
	}
	V = 1
	aU = *I(p.Add(a, v(u(l2))+64))
	aV = *I(p.Add(a, v(u(l2))+68))
	if u(aU+V) < u(aV) {
		o = V
		goto c
	}
i:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aX = *I(p.Add(a, v(u(l1))+12))
	W = aW + aX*44
	X = *I(p.Add(a, v(u(l1))+16))
	if -1 < X {
		goto j
	}
	C = W + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	a0 = *I(p.Add(a, v(u(l2))+12))
	Y = aZ + a0*44
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto l
	}
	G = Y + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = a3
	w = 0
	*I(p.Add(a, v(u(c))+276)) = w
	*I(p.Add(a, v(u(c))+272)) = w
	*I(p.Add(a, v(u(c))+268)) = w
	ac = c + 296
	k = c + 276
	N = c + 272
	ad = c + 268
	ae = c + 284
	af = c + 280
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a4 + (w-a5)*O
	a6 = *I(p.Add(a, u(ac)))
	a7 = *I(p.Add(a, v(u(l1))+60))
	ag = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a6 + (w-a7)*O + ag
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ah + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ah
n:
	ai = *I(p.Add(a, u(k)))
	a8 = *I(p.Add(a, u(ad)))
	if ai == a8 {
		goto e
	}
	a9 = Fn29510(m, ab, ai+-24, l1+O, g, t)
	a = m.M
	if a9 == 0 {
		goto e
	}
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aj + -24
	*I(p.Add(a, u(N))) = aj
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(ae))) = ba + ak
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bb + ak
	goto n
c:
	m.G0 = c + 304
	return o
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = aY + X*24
	goto k
l:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	G = a1 + Z*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	bd = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = bd
	Fn30981(m, c+252, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = al
	*I(p.Add(a, v(u(c))+272)) = al + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	be = *I(p.Add(a, v(u(c))+272))
	bf = *I(p.Add(a, v(u(c))+268))
	if be == bf {
		o = z
		goto c
	}
	bg = *I(p.Add(a, v(u(c))+276))
	bh = Fn29510(m, 0-ab, bg+-24, f, g, t)
	a = m.M
	if bh != 0 {
		o = z
		goto c
	}
	n = 0
	*B(p.Add(a, v(u(c))+248)) = b(n)
	bi = 1
	*B(p.Add(a, v(u(c))+244)) = b(bi)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	bj = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bj
	bk = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = bk
	*I(p.Add(a, v(u(c))+216)) = l1
	bl = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bl + A
	bm = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bm + A
	bn = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bo
	*I(p.Add(a, v(u(c))+204)) = n
	*I(p.Add(a, v(u(c))+200)) = n
	*I(p.Add(a, v(u(c))+196)) = n
	am = c + 288
	l = c + 204
	P = c + 200
	an = c + 196
	ao = c + 212
	ap = c + 208
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bq = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bp + (n-bq)*Q
	br = *I(p.Add(a, u(am)))
	bs = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = br + (n-bs)*Q + A
	aq = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aq + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aq
q:
	ar = *I(p.Add(a, u(l)))
	bt = *I(p.Add(a, u(an)))
	if ar == bt {
		goto f
	}
	bu = Fn29510(m, aa, ar+-24, l2+Q, f, t)
	a = m.M
	if bu == 0 {
		goto f
	}
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + -24
	*I(p.Add(a, u(P))) = as
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bv + at
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bw + at
	goto q
e:
	bc = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bc
	goto o
r:
	o = 0
	goto c
s:
	au = 1
	*B(p.Add(a, v(u(c))+192)) = b(au)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	by = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = by
	Fn30981(m, c+180, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = av
	*I(p.Add(a, v(u(c))+200)) = av + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bz = *I(p.Add(a, v(u(c))+200))
	bA = *I(p.Add(a, v(u(c))+196))
	if bz == bA {
		goto g
	}
	bB = *I(p.Add(a, v(u(c))+204))
	bC = Fn29510(m, 0-aa, bB+-24, g, f, t)
	a = m.M
	if bC != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bD = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bD
	bE = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bE
	bF = *I(p.Add(a, v(u(c))+200))
	aw = -24
	*I(p.Add(a, v(u(c))+156)) = bF + aw
	bG = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bG + aw
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bH = Fn35543(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aP
	*I(p.Add(a, v(u(c))+108)) = ax
	*I(p.Add(a, v(u(c))+92)) = aN
	bI = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bI
	cu = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cu
	bJ = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bJ
	cv = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cv
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bL = *I(p.Add(a, u(s)))
	bM = Fn37211(m, c+216, c+144, c, aL, t, s)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto u
	}
	bO = *I(p.Add(a, u(s)))
	bP = *I(p.Add(a, v(u(s))+4))
	y = bO + (bK - bL)
v:
	if y == bP {
		goto w
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bQ + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
a:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch b1 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	y = y + 144
	goto v
f:
	bx = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(l))) = bx
	goto s
g:
	ci = *I(p.Add(a, v(u(c))+276))
	aI = -24
	*I(p.Add(a, v(u(c))+276)) = ci + aI
	cj = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cj + aI
	ck = *I(p.Add(a, v(u(c))+284))
	aJ = 1
	*I(p.Add(a, v(u(c))+284)) = ck + aJ
	Fn30981(m, c+252, aJ)
	a = m.M
	cl = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = cl + 1
	goto p
u:
	return 0
w:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 9, 1))))
	if cd != 0 {
		goto r
	}
	ce = *I(p.Add(a, v(u(c))+204))
	aG = -24
	*I(p.Add(a, v(u(c))+204)) = ce + aG
	cf = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = cf + aG
	cg = *I(p.Add(a, v(u(c))+212))
	aH = 1
	*I(p.Add(a, v(u(c))+212)) = cg + aH
	Fn30981(m, c+180, aH)
	a = m.M
	ch = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = ch + 1
	goto t
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))))
	if 246 < u((bZ+-58)&255) {
		goto a
	}
	b0 = 49
	*B(p.Add(a, v(u(aB))+4)) = b(b0)
	goto a
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 1))))
	if 246 < u((bV+-58)&255) {
		aA = R
		goto F
	}
	bW = 49
	*B(p.Add(a, v(u(R))+4)) = b(bW)
	bX = *I(p.Add(a, u(e)))
	aA = bX
F:
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 9, 1))) = b(bY)
	goto a
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 1))))
	if 245 < u((bT+-58)&255) {
		goto a
	}
	bU = 48
	*B(p.Add(a, v(u(az))+4)) = b(bU)
	goto a
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 1))))
	if 245 < u((bR+-58)&255) {
		goto a
	}
	bS = 48
	*B(p.Add(a, v(u(ay))+4)) = b(bS)
	goto a
D:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	if 246 < u((ca+-58)&255) {
		goto b
	}
	cb = 49
	*B(p.Add(a, v(u(aF))+4)) = b(cb)
	goto b
E:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 1))))
	if 246 < u((b6+-58)&255) {
		aE = S
		goto G
	}
	b7 = 49
	*B(p.Add(a, v(u(S))+4)) = b(b7)
	b8 = *I(p.Add(a, u(e)))
	aE = b8
G:
	b9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 9, 1))) = b(b9)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 1))))
	if 245 < u((b4+-58)&255) {
		goto b
	}
	b5 = 48
	*B(p.Add(a, v(u(aD))+4)) = b(b5)
	goto b
B:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 1))))
	if 245 < u((b2+-58)&255) {
		goto b
	}
	b3 = 48
	*B(p.Add(a, v(u(aC))+4)) = b(b3)
	goto b
}
func Fn44045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aY, g, ad, ae, aZ, a0, a1, a2, af, O, a3, t, a4, ag, P, ah i
	var a5, ai, aj, a6, a7, w, a8, a9, ba, bb, bc, x, bd, be, bf, Q i
	var bg, r, bh, ak, al, bi, am, bj, an, ao, bk, ap, aq, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, ar, bx, by, bz, bA, bB, bC i
	var bD, bE, as, bF, bG, bH, bI, bJ, bK, bL, at, bM, bN, bO, bP, au i
	var bQ, bR, av, bS, aw, c, d, R, l, bT, ax, ay, az, bU, aA, bV i
	var D, aB, aC, bW, bX, y, bY, bZ, S, aD, T, b0, E, aE, b1, b2 i
	var b3, aF, b4, e, f, s, b5, b6, aG, b7, F, aH, b8, b9, ca, aI i
	var cb, cc, aJ, cd, ce, cf, n, cg, ch, ci, cj, ck, cl, V, z, W i
	var cm, aK, aL, aM, aN, cn, A, X, co, aO, cp, cq, aP, cr, cs, ct i
	var o, cu, cv, cw, cx, cy, cz, Y, cA, aQ, cB, Z, aa, C, cC, aR i
	var cD, aS, cE, cF, q, cG, G, cH, cI, cJ, cK, cL, cM, cN, cO, cP i
	var K, aT, cQ, cR, ab, cS, cT, cU, L, aU i
	var cV, cW, cX, cY, aV, cZ, c0, c1, c2, c3, c4, aW, c5, aX, c6, ac j
	var c7, c8, N j
	_ = bd
	aY = m.G0
	g = aY - 16
	m.G0 = g
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ad
	ae = -12
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aZ)), 0, 4))) = a0
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l2
	*J(p.Add(a, v(u(l0))+28)) = 1
	if l5 != 0 {
		goto p
	}
	af = 1
q:
	*I(p.Add(a, v(u(l0))+24)) = af
	O = 0
	*I(p.Add(a, v(u(l0))+12)) = O
	a3 = 1
	*B(p.Add(a, v(u(l0))+8)) = b(a3)
	*I(p.Add(a, v(u(l0))+4)) = O
	*I(p.Add(a, u(l0))) = 11011844
	t = l0 + a2
	*I(p.Add(a, v(u(l0))+44)) = t + 88
	*I(p.Add(a, v(u(l0))+40)) = t + 40
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6331, 1))))
	ag = *I(p.Add(a, v(u(l2))+v(k[16])))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4))) = ag
	*I(p.Add(a, v(u(l0))+16)) = ag
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[17]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+48)), 0, 8))) = cV
	cW = *J(p.Add(a, v(u(l2))+v(k[18])))
	*J(p.Add(a, v(u(t))+40)) = cW
	P = *I(p.Add(a, v(u(l0))+40))
	if l7 != 0 {
		goto r
	}
	ah = O
s:
	a5 = ah | a4<<2&4
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 2))) = h(a5)
	*J(p.Add(a, v(u(P))+32)) = 0
	ai = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ai
	aj = -12
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+4))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(w)
	*H(p.Add(a, v(u(l0))+142)) = h(w)
	*B(p.Add(a, v(u(l0))+140)) = b(w)
	*I(p.Add(a, v(u(l0))+132)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+a6)), 0, 4))) = a7
	a8 = *I(p.Add(a, v(u(l2))+1712))
	*I(p.Add(a, v(u(l0))+136)) = a8
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+aj)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ba)), 92, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 42, 1))) = b(base.B2i32(bb != w))
	bc = m.G0
	x = bc - 16
	m.G0 = x
	if g == 0 {
		goto t
	}
	bd = Fn9092(m, 0, x)
	a = m.M
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = cX
	be = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	bf = base.I32_div_s(be, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.I64_extend_i32_s(bf)
t:
	m.G0 = x + 16
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aV = 1000000
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	c0 = base.I64_div_u_s(cY*aV+cZ, aV)
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[18]))), 0, 8)))
	c2 = c0 - c1
	*U(p.Add(a, v(u(l0))+12)) = u(c2)
	Q = 0
	bg = *I(p.Add(a, u(l0)))
	r = bg + -12
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ak = l0 + bh
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 100, 4)))
	if al == Q {
		am = Q
		goto u
	}
	bi = Fn9478(m, al)
	a = m.M
	am = bi
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4))) = am
	bj = *I(p.Add(a, u(r)))
	an = l0 + bj
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 96, 4)))
	if ao == 0 {
		ap = Q
		goto v
	}
	bk = Fn9478(m, ao)
	a = m.M
	ap = bk
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 136, 4))) = ap
	aq = *I(p.Add(a, v(u(l2))+1748))
	bl = *I(p.Add(a, v(u(l2))+v(k[19])))
	if aq == bl {
		goto w
	}
	bm = *I(p.Add(a, u(r)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+bm)), 190, 2))) = h(bn)
w:
	bo = *I(p.Add(a, u(r)))
	bp = *I(p.Add(a, v(u(l2))+1908))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+bo)), 3288, 2))) = h(bq)
	br = *I(p.Add(a, u(r)))
	bs = *I(p.Add(a, v(u(l2))+1440))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+br)), 152, 4))) = bs & 201342976
	bt = *I(p.Add(a, u(r)))
	bu = *I(p.Add(a, v(u(l2))+1736))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+bt)), 172, 2))) = h(bv)
	bw = *I(p.Add(a, u(l0)))
	ar = -12
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+ar)), 0, 4)))
	by = *I(p.Add(a, v(u(l2))+1752))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+bx)), 174, 2))) = h(bz)
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+ar)), 0, 4)))
	bC = *I(p.Add(a, v(u(l2))+1744))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+bB)), 176, 2))) = h(bD)
	bE = i(*B(p.Add(a, v(u(l2))+v(k[4]))))
	if bE != 1 {
		goto x
	}
	as = *I(p.Add(a, v(u(l2))+1764))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, as)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+-12)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+bK)), 180, 4))) = bL
	at = *I(p.Add(a, v(u(l2))+1764))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, at)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto g
	}
	au = *I(p.Add(a, u(l0)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(au+-12)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+bQ)), 104, 4))) = bR
	aw = au
y:
	if l9 != 0 {
		goto z
	}
	c = *I(p.Add(a, v(u(l0))+64))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	R = 0
	if l6 == R {
		goto A
	}
	e = 0
	f = R
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1184, 4)))
	if s == 0 {
		goto B
	}
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 14240, 1))) = b(b5)
B:
	if e&1 == 0 {
		goto C
	}
	if l5|f != 0 {
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 16, 4)))
	if aG == 0 {
		goto D
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	F = aG
E:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 1))))
	if b8&1 == 0 {
		goto F
	}
	b9 = *I(p.Add(a, v(u(F))+4))
	if b9 != b7 {
		goto d
	}
F:
	if aH != 0 {
		F = aH
		goto E
	}
D:
	ca = i(*B(p.Add(a, v(u(c))+1648)))
	c3 = *J(p.Add(a, v(u(c))+1440))
	aI = 0
	cb = *I(p.Add(a, v(u(c))+v(k[20])))
	cc = *I(p.Add(a, v(u(c))+v(k[21])))
	if cc < aI {
		goto G
	}
	aJ = c + 4604
H:
	cd = 0
	ce = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+cf*36)), 0, 4)))
	if n == cd {
		V = aI
		goto h
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 528, 4)))
	if cg != 0 {
		V = 1
		goto h
	}
	ch = *I(p.Add(a, v(u(n))+432))
	if ch != 2 {
		goto I
	}
	ci = *I(p.Add(a, v(u(n))+384))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	ck = *I(p.Add(a, v(u(n))+336))
	cl = *I(p.Add(a, v(u(n))+364))
	aW = base.I64_extend_i32_s(cj + ck - cl)
J:
	V = base.B2i32(aW != 0)
h:
	z = *I(p.Add(a, v(u(l0))+64))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6228, 4)))
	if c3&1572864 != 0 {
		goto K
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	A = cm
	X = 0
L:
	if A&32 == 0 {
		goto i
	}
	if 1 < u(W) {
		goto i
	}
	if A&1 != 0 {
		goto d
	}
i:
	if A&128 == 0 {
		goto M
	}
	if (base.B2i32(u(W) < 2)&A|X)&1 == 0 {
		goto j
	}
d:
	*J(p.Add(a, v(u(l0))+24)) = 4294967298
b:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	K = 0
	*B(p.Add(a, v(u(l0))+143)) = b(base.B2i32((cP+-1)&-3 == K))
	aT = *I(p.Add(a, v(u(d))+4))
	if aT == 114 {
		goto N
	}
	if aT != 36 {
		L = K
		goto e
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cQ)), 115, 1))))
	aU = base.B2i32(cR&64 == 0)
O:
	*B(p.Add(a, v(u(l0))+144)) = b(aU)
z:
	m.G0 = g + 16
	return l0
p:
	af = 2
	goto q
r:
	ah = 8
	goto s
k:
	*J(p.Add(a, v(u(l0))+24)) = 4294967297
	goto b
P:
	if Y == 0 {
		goto k
	}
	goto d
C:
	Z = 0
	if l5 == Z {
		q = Z
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+1024))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 17905328, 4)))
	if cC&524288 == 0 {
		goto Q
	}
	if 52 <= u(C) {
		q = 1
		goto c
	}
	q = base.I32_wrap_i64(j(base.Ui64(j(2216065685782527)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
c:
	if q&1 == 0 {
		goto R
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	G = cG + 40
	ac = 0
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if cH != 20 {
		N = ac
		goto f
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if cI != 0 {
		N = ac
		goto f
	}
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 8)))
	if c7 != 7235411361152596301 {
		N = ac
		goto f
	}
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	N = c8
f:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw+-12)), 0, 4)))
	*J(p.Add(a, v(u(l0))+24)) = 4294967298
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+cJ)), 3280, 8))) = N
	goto b
g:
	cA = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aQ == 0 {
		goto S
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if cB != 1 {
		goto T
	}
	Fn9058(m, aQ)
	a = m.M
T:
	*I(p.Add(a, v(u(l0))+4)) = 0
S:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	return 0
x:
	av = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(av+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+bS)), 180, 4))) = 0
	aw = av
	goto y
A:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 52 < l {
		goto U
	}
	if l == 1 {
		goto V
	}
	if l == 9 {
		goto W
	}
	if l == 31 {
		bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1027, 1))))
		e = bT ^ 1
		f = R
		goto a
	}
X:
	aF = 2
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l<<(uint(aF)%32))), 17905329, 1))))
	e = i(u(b4&aF) >> 1)
	f = 0
	goto a
l:
	if l == 108 {
		e = 1
		f = ax
		goto a
	}
	goto X
V:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 36, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	if aB == aC {
		T = 1
		goto m
	}
	bW = *I(p.Add(a, v(u(D))+32))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	y = aB
Y:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bW+bX<<2+i(u(y)>>6)&67108860)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+y&255<<2)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 109, 1))))
	if aC+-1 == y {
		T = S
		goto m
	}
	aD = 1
	if S&aD != 0 {
		y = y + aD
		goto Y
	}
	T = S
m:
	if T&1 != 0 {
		E = 0
		goto Z
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5180, 4)))
	E = base.B2i32(b0 == 2)
Z:
	aE = 1
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 156, 1))))
	if b2&aE == 0 {
		goto aa
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1442, 1))))
	if b3&24 != 0 {
		e = aE
		f = E
		goto a
	}
aa:
	e = E
	f = E
	goto a
W:
	az = 0
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1026, 1))))
	if bU != 1 {
		e = az
		f = az
		goto a
	}
	aA = 0
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1442, 1))))
	e = base.B2i32(bV&24 != aA)
	f = aA
	goto a
U:
	ax = 1
	ay = l + -53
	if 3 < u(ay) {
		goto l
	}
	if ay == 1 {
		goto l
	}
	e = 1
	f = ax
	goto a
G:
	aJ = cb
	goto H
I:
	c4 = *J(p.Add(a, v(u(n))+344))
	aW = c4
	goto J
K:
	if V != 0 {
		goto ab
	}
	aK = 51
ac:
	if ca&1 != 0 {
		goto ad
	}
	aL = 15
ae:
	if 1 < u(W) {
		goto af
	}
	aM = 170
ag:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aN<<2)), 17903616, 4)))
	A = aN
	X = base.B2i32(aK&aL&aM&cn != 0)
	goto L
ab:
	aK = 204
	goto ac
ad:
	aL = 240
	goto ae
af:
	aM = 85
	goto ag
j:
	co = i(*B(p.Add(a, v(u(z))+1648)))
	if co != 0 {
		goto k
	}
	aO = 0
	cp = *I(p.Add(a, v(u(z))+v(k[20])))
	cq = *I(p.Add(a, v(u(z))+v(k[21])))
	if cq < aO {
		goto ah
	}
	aP = z + 4604
ai:
	cr = 0
	cs = *I(p.Add(a, k[22]))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aP+ct*36)), 0, 4)))
	if o == cr {
		Y = aO
		goto n
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 528, 4)))
	if cu != 0 {
		Y = 1
		goto n
	}
	cv = *I(p.Add(a, v(u(o))+432))
	if cv != 2 {
		goto aj
	}
	cw = *I(p.Add(a, v(u(o))+384))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	cy = *I(p.Add(a, v(u(o))+336))
	cz = *I(p.Add(a, v(u(o))+364))
	aX = base.I64_extend_i32_s(cx + cy - cz)
ak:
	Y = base.B2i32(aX != 0)
n:
	goto P
M:
	if X != 0 {
		goto d
	}
	goto j
ah:
	aP = cp
	goto ai
aj:
	c5 = *J(p.Add(a, v(u(o))+344))
	aX = c5
	goto ak
R:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if cK != 1 {
		goto o
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 169, 1))))
	if cM != 1 {
		goto o
	}
	*J(p.Add(a, v(u(l0))+24)) = 4294967298
	if s == 0 {
		goto b
	}
	cN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 14240, 1))) = b(cN)
	goto b
Q:
	if C == 9 {
		goto al
	}
	if C != 1 {
		q = Z
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 524, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 156, 1))))
	if cD&1 != 0 {
		goto am
	}
	aS = 1
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 169, 1))))
	if cE != aS {
		q = aS
		goto c
	}
am:
	q = 0
	goto c
al:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1026, 1))))
	q = cF ^ 1
	goto c
o:
	*J(p.Add(a, v(u(l0))+24)) = 8589934593
	if s == 0 {
		goto b
	}
	cO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 14240, 1))) = b(cO)
	goto b
e:
	aU = L
	goto O
N:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 932, 4)))
	if ab == 0 {
		L = K
		goto e
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if cS != 10820260 {
		L = K
		goto e
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 88, 4)))
	L = base.B2i32(cU == 0)
	goto e
}
func Fn44906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, c, ba, bb, ao, D, V, ap, bc, bd, aq, ar, as, e, at, be i
	var bf, bg, E, W, au, X, bh, av, bi, bj, bk, bl, aw, bm, bn, bo i
	var bp, ax, F, ay, bq, q, r, Y, Z, br, d, az, aA, aB, aa, aC i
	var bs, aD, aE, ab, f, ac, s, aF, aG, aH, aI, G, H, aJ, aK, bt i
	var bu, ad, t, bv, ae, bw, bx, af, by, aL, ag, aM, bz, bA, aN, ah i
	var bB, bC, w, x, K, bD, g, bE, aO, bF, bG, aP, h, bH, bI, aQ i
	var bJ, aR, bK, bL, bM, bN, bO, bP, bQ, aS, bR, bS, L, bT, aT, ai i
	var bU, aU, bV, bW, aV, aW, aX, bX, aY, bY, N, aZ, aj, bZ, b0, b1 i
	var b2, a0, O, b3, b4, a1, a2, b5, b6, a3, b7, b8, b9, ca, cb, a4 i
	var ak, y, z, A, P, cc, cd, ce, l, C, n, cf, cg, ch, ci, cj i
	var ck, cl, al, Q, R, cm, cn, co, cp, T, am, cq, cr, a5, a6 i
	var a7, cs, ct, cu, cv, cw, cx, o, an, a8, cy, cz, cA, cB j
	_, _, _, _ = bj, bo, co, cq
	a9 = m.G0
	c = a9 - 96
	m.G0 = c
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
		goto o
	}
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(bb)
o:
	ao = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	if l3 == 0 {
		ar = l1
		goto p
	}
	D = l1
q:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ap = D + 1
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+1+V)), 0, 1))))
	if bc&8 != 0 {
		D = ap
		goto q
	}
	bd = base.B2i32(V == 43)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bd)
	if V == 43 {
		goto r
	}
	aq = D + 0
s:
	ar = aq
p:
	as = ar + -1
t:
	e = as + 1
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+1+at)), 0, 1))))
	if be&8 != 0 {
		as = e
		goto t
	}
	if at != 0 {
		goto u
	}
	a5 = c
	a6 = 0
v:
	m.G0 = a5 + 96
	return a6
r:
	aq = ap
	goto s
u:
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(bf)
	*I(p.Add(a, v(u(c))+88)) = l0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bg != 0 {
		F = l1
		goto e
	}
	E = 0
	W = e
w:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if au == 58 {
		goto x
	}
	if au != 0 {
		ax = E
		goto j
	}
	if ba == 0 {
		goto y
	}
	X = l0 + 4
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if bh&15 != 0 {
		goto z
	}
	av = 0
	bi = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, X, i(4), 4))), base.Ui32(av), base.Ui32(i(10))))
	if bi == av {
		goto A
	}
z:
	bj = Fn9547(m, X, 0)
	a = m.M
A:
	bk = 1
	*B(p.Add(a, v(u(c))+92)) = b(bk)
y:
	Fn44907(m, l0, E)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	aw = *I(p.Add(a, v(u(c))+88))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if bm == 0 {
		F = e
		goto e
	}
	bn = i(*B(p.Add(a, v(u(c))+92)))
	if bn&1 == 0 {
		F = e
		goto e
	}
	bo = Fn9550(m, aw+4)
	a = m.M
	bp = 0
	*B(p.Add(a, v(u(c))+92)) = b(bp)
	F = e
e:
	ay = l0 + 44
	bq = i(*B(p.Add(a, u(e))))
	q = c + 32
	r = l3
	Y = e
	Z = bq
k:
	br = *I(p.Add(a, k[23]))
	d = Y
	az = Z
B:
	aA = az & 255
	if aA != 44 {
		goto C
	}
	aB = d
D:
	aa = aB + 1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(br+1+aC)), 0, 1))))
	if bs&8 != 0 {
		aB = aa
		goto D
	}
	d = aa
	az = aC
	goto B
f:
	cq = Fn43801(m, T+88)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto l
	}
	a5 = T
	a6 = am
	goto v
c:
	cn = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = Fn43801(m, c+88)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto l
	}
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
l:
	return 0
j:
	E = ax
	W = W + 1
	goto w
x:
	ax = E + 1
	goto j
E:
	*I(p.Add(a, u(c))) = F
	Fn52178(m, 1772, 0, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	T = c
	am = 2
	goto f
C:
	if aA == 0 {
		goto F
	}
	if l2 == 0 {
		goto m
	}
	aD = 791116
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aE != 0 {
		goto G
	}
	aJ = aD
	aK = 0
H:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if aK-bt != 0 {
		goto m
	}
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(bu)
	al = r
	Q = d + 9
I:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R == 0 {
		r = al
		Y = Q
		Z = R
		goto k
	}
	if R == 44 {
		r = al
		Y = Q
		Z = R
		goto k
	}
J:
	goto E
F:
	T = c
	am = 0
	goto f
m:
	ad = c + 64
	a7 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = a7
	*J(p.Add(a, v(u(c))+56)) = a7
	t = Fn9646(m, c+72, 9359917)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	ae = Fn65742(m, c+56, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if ae != 0 {
		goto K
	}
	l = r
	C = d
	n = 27
d:
	cf = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < cf {
		goto L
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ch = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
L:
	if n != 0 {
		goto M
	}
	al = l
	Q = C
	goto I
G:
	ab = d + 1
	f = aD
	ac = 8
	s = aE
N:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if s&255 != aF {
		G = f
		H = s
		goto g
	}
	if aF == 0 {
		G = f
		H = s
		goto g
	}
	if ac == 0 {
		G = f
		H = s
		goto g
	}
	aG = 1
	aH = f + aG
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if aI != 0 {
		ab = ab + aG
		f = aH
		ac = ac + -1
		s = aI
		goto N
	}
	G = aH
	H = 0
g:
	aJ = G
	aK = H & 255
	goto H
b:
	ci = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))))
	if -1 < cj {
		goto O
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cl = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto c
K:
	bx = *I(p.Add(a, v(u(l0))+32))
	af = Fn44950(m, bx, c+56)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	aL = d + ae
	ag = 1
	if !(ag <= af) {
		l = 2
		C = aL
		n = ag
		goto d
	}
	aM = Fn44908(m, l0, af)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if aM != 0 {
		l = aM
		C = aL
		n = ag
		goto d
	}
	bA = *I(p.Add(a, k[23]))
	aN = d + ae + -1
P:
	ah = aN + 1
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA+1+bB)), 0, 1))))
	if bC&8 != 0 {
		aN = ah
		goto P
	}
	w = r
	x = ah
	K = af
Q:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if bD == 58 {
		goto R
	}
	l = w
	C = x
	n = 0
	goto d
S:
	l = y
	C = z
	n = A
	goto d
R:
	g = Fn9646(m, c+44, 9359917)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	aO = Fn65734(m, g, x+1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, k[23]))
	aP = x + aO
T:
	h = aP + 1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+1+bH)), 0, 1))))
	if bI&8 != 0 {
		aP = h
		goto T
	}
	if aO == 0 {
		goto U
	}
	aQ = c + 24
	cs = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = cs
	ct = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = ct
	bJ = i(*S(p.Add(a, v(u(c))+55)))
	if bJ < 0 {
		goto V
	}
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = cu
	aR = 8
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g+aR)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+aR)), 0, 4))) = bK
W:
	cv = *J(p.Add(a, u(aQ)))
	*J(p.Add(a, u(ad))) = cv
	cw = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+56)) = cw
	bO = i(*S(p.Add(a, v(u(c))+83)))
	if -1 < bO {
		goto X
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bQ = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
X:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = cx
	aS = 8
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q+aS)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+aS)), 0, 4))) = bR
	bS = *I(p.Add(a, v(u(l0))+32))
	L = Fn44950(m, bS, c+56)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aT = 1
	if aT <= L {
		goto Y
	}
	y = 2
	z = h
	A = aT
	P = L
h:
	cc = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < cc {
		goto Z
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ce = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
Z:
	if A == 0 {
		w = y
		x = z
		K = P
		goto Q
	}
	goto S
i:
	y = w
	z = ak
	A = 27
	P = K
	goto h
n:
	y = w
	z = a4
	A = 0
	P = K
	goto h
a:
	b8 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < b9 {
		goto aa
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cb = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto b
U:
	bV = *I(p.Add(a, v(u(l0))+44))
	bW = *I(p.Add(a, v(u(l0))+40))
	if bW < 0 {
		goto ab
	}
	aV = ay
ac:
	aW = K << 2
	aX = aV + aW + -4
	*I(p.Add(a, v(u(c))+12)) = aX
	o = Fn9459(m, h, c+16, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if 9223372036854775807 <= v(o) {
		ak = h
		goto i
	}
	aY = *I(p.Add(a, v(u(c))+16))
	if base.B2i32(o == 0) == 0 {
		goto ad
	}
	ak = aY
	goto i
V:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bM = *I(p.Add(a, v(u(c))+48))
	Fn7948(m, q, bL, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto W
Y:
	ai = Fn44908(m, l0, L)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if ai != 0 {
		goto ae
	}
	aU = w
af:
	y = aU
	z = h
	A = base.B2i32(ai != 0)
	P = L
	goto h
ae:
	aU = ai
	goto af
ab:
	aV = bV
	goto ac
ad:
	bY = *I(p.Add(a, k[23]))
	N = aY
ag:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aj = N + 1
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY+1+aZ)), 0, 1))))
	if bZ&8 != 0 {
		N = aj
		goto ag
	}
	if aZ == 45 {
		goto ah
	}
	a1 = N + 0
	a8 = o
ai:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if a2 == 0 {
		goto aj
	}
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	if cy <= o {
		goto ak
	}
aj:
	b5 = *I(p.Add(a, v(u(l0))+44))
	b6 = *I(p.Add(a, v(u(l0))+40))
	if b6 < 0 {
		goto al
	}
	a3 = ay
am:
	*I(p.Add(a, v(u(c))+12)) = a3 + aW + -4
ak:
	Fn44909(m, l0, c+12, o, a8+1, c+88)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a4 = a1
	goto n
ah:
	an = Fn9459(m, aj, c+16, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 9223372036854775807 <= v(an) {
		ak = aj
		goto i
	}
	b1 = *I(p.Add(a, v(u(c))+16))
	b2 = *I(p.Add(a, k[23]))
	a0 = b1 + -1
an:
	O = a0 + 1
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2+1+b3)), 0, 1))))
	if b4&8 != 0 {
		a0 = O
		goto an
	}
	if v(an) < v(o) {
		a4 = O
		goto n
	}
	a1 = O
	a8 = an
	goto ai
al:
	a3 = b5
	goto am
M:
	if n == 27 {
		goto J
	}
	T = c
	am = l
	goto f
}
func Fn45309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aa, c, z, ab, ac, ad, A, ae, af, g, h, ag, d, ah, ai i
	var C, n, aj, D, ak, al, o, am, E, an, ao, q, ap, F, aq, G i
	var ar, as, H, K, at, au, L, av, aw, ax, r, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, s, aL, aM, t, aN, N, aO, aP i
	var aQ, aR, aS, aT, aU, O, aV, aW, aX, aY, aZ, P, w, a0, Q, R i
	var a1, a2, a3, T, a4, a5, a6, U, V, a7, a8, a9, ba, x, bb, bc i
	var W, bd, k, be, X, bf, Y, bg, bh, bi, bj, bk, bl, Z, bm, bn i
	var bo, y, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, f, bI, bJ, bK, bL, bM, bN i
	var e, bO, bP, bQ, bR, bS, bT j
	_, _, _, _ = aX, be, bF, bL
	l = 0
	e = 0
	aa = m.G0
	c = aa - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = l
	*J(p.Add(a, v(u(c))+196)) = e
	z = c + 160
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+184)) = e
	*I(p.Add(a, v(u(c))+144)) = 14733840
	*I(p.Add(a, v(u(c))+148)) = l
	*J(p.Add(a, v(u(c))+152)) = e
	*I(p.Add(a, v(u(c))+176)) = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+128)) = e
	ab = Fn45366(m, l1, c+196)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		f = 1
		goto d
	}
	ad = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	ae = *I(p.Add(a, v(u(c))+200))
	af = *I(p.Add(a, v(u(c))+196))
	g = af
h:
	if g == ae {
		goto i
	}
	h = Fn45310(m, c+56, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = Fn45311(m, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	C = 1
	*I(p.Add(a, v(u(d))+8)) = ai | C
	n = *I(p.Add(a, v(u(d))+4))
	if n&C == 0 {
		D = n
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n&-2)), 0, 4)))
	D = aj
j:
	Fn66129(m, d+16, h, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = al | 2
	o = *I(p.Add(a, v(u(d))+4))
	if o&1 == 0 {
		E = o
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o&-2)), 0, 4)))
	E = am
k:
	Fn66129(m, d+20, c+68, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ao | 4
	q = *I(p.Add(a, v(u(d))+4))
	if q&1 == 0 {
		F = q
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q&-2)), 0, 4)))
	F = ap
l:
	Fn66129(m, d+24, c+80, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	G = 0
	*B(p.Add(a, v(u(c))+52)) = b(G)
	*I(p.Add(a, v(u(c))+48)) = G
	*I(p.Add(a, v(u(c))+44)) = 15060140
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+28)) = A
	*I(p.Add(a, v(u(c))+24)) = 10839184
	ar = Fn28890(m, c+96, c+24, c+36)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	if ar != 0 {
		goto m
	}
	H = *I(p.Add(a, v(u(c))+40))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1504, 4)))
	if u(H) <= u(K) {
		goto n
	}
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = 367165
	Fn52178(m, 1301, 0, c+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
m:
	au = i(*B(p.Add(a, v(u(c))+52)))
	if au != 1 {
		goto o
	}
	L = 0
	*I(p.Add(a, v(u(c))+48)) = L
	*B(p.Add(a, v(u(c))+52)) = b(L)
	av = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, av)
	a = m.M
o:
	aw = i(*B(p.Add(a, v(u(c))+120)))
	if aw != 1 {
		goto f
	}
	ax = i(*B(p.Add(a, v(u(c))+100)))
	if ax&1 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(c))+96))
	if r == 0 {
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
f:
	aB = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < aB {
		goto p
	}
	aC = *I(p.Add(a, v(u(c))+80))
	aD = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
p:
	aE = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < aE {
		goto q
	}
	aF = *I(p.Add(a, v(u(c))+68))
	aG = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
q:
	aH = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < aH {
		goto r
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aJ = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
r:
	f = 1
d:
	bI = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < bI {
		goto s
	}
	bJ = *I(p.Add(a, v(u(c))+128))
	bK = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
s:
	bL = Fn66054(m, c+144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = c + 196
	Fn45313(m, c+56)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	m.G0 = c + 208
	return f
a:
	bB = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < bC {
		goto t
	}
	bD = *I(p.Add(a, v(u(c))+128))
	bE = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
t:
	bF = Fn66054(m, c+144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = c + 196
	Fn45313(m, c+144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
b:
	return 0
u:
	bi = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bi {
		goto v
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bk = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
v:
	bl = i(*B(p.Add(a, v(u(c))+52)))
	if bl != 1 {
		goto w
	}
	Z = 0
	*I(p.Add(a, v(u(c))+48)) = Z
	*B(p.Add(a, v(u(c))+52)) = b(Z)
	bm = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, bm)
	a = m.M
w:
	bn = i(*B(p.Add(a, v(u(c))+120)))
	if bn != 1 {
		goto g
	}
	bo = i(*B(p.Add(a, v(u(c))+100)))
	if bo&1 != 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(c))+96))
	if y == 0 {
		goto g
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, y)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
g:
	bs = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < bs {
		goto x
	}
	bt = *I(p.Add(a, v(u(c))+80))
	bu = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
x:
	bv = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < bv {
		goto y
	}
	bw = *I(p.Add(a, v(u(c))+68))
	bx = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
y:
	by = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < by {
		goto z
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bA = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
z:
	g = g + 72
	goto h
i:
	aZ = *I(p.Add(a, v(u(c))+152))
	P = 1
	*I(p.Add(a, v(u(c))+152)) = aZ | P
	w = *I(p.Add(a, v(u(c))+148))
	if w&P == 0 {
		Q = w
		goto A
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w&-2)), 0, 4)))
	Q = a0
A:
	R = 17711136
	*I(p.Add(a, v(u(c))+56)) = R
	a1 = Fn9478(m, R)
	a = m.M
	*I(p.Add(a, v(u(c))+60)) = a1
	bR = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = bR
	Fn66128(m, c+176, c+8, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bS = Fn45991(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+184)) = bS
	T = 0
	*B(p.Add(a, v(u(c))+139)) = b(T)
	*B(p.Add(a, v(u(c))+128)) = b(T)
	a4 = *I(p.Add(a, v(u(c))+152))
	*I(p.Add(a, v(u(c))+152)) = a4 | 2
	a5 = Fn66277(m, c+144, c+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	U = 1
	if a5 == 0 {
		f = U
		goto d
	}
	V = 0
	a7 = Fn45980(m, l1, V, V)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		f = U
		goto d
	}
	a9 = 0
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 17703616, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 23, 1))))
	if bc < a9 {
		goto B
	}
	W = x + 12
C:
	bd = *I(p.Add(a, v(u(c))+128))
	k = i(*S(p.Add(a, v(u(c))+139)))
	be = base.B2i32(k < 0)
	if k < 0 {
		goto D
	}
	X = c + 128
E:
	bf = *I(p.Add(a, v(u(c))+132))
	if k < 0 {
		goto F
	}
	Y = k
G:
	bg = Fn45307(m, c, W, X, Y)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = bg
	goto d
c:
	aW = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn45312(m, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
e:
	aT = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if aU != 1 {
		goto H
	}
	O = 0
	*I(p.Add(a, v(u(c))+48)) = O
	*B(p.Add(a, v(u(c))+52)) = b(O)
	aV = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, aV)
	a = m.M
H:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
n:
	aK = *I(p.Add(a, v(u(c))+36))
	s = Fn9782(m, c+24, aK, H)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	aM = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = aM | 8
	t = *I(p.Add(a, v(u(d))+4))
	if t&1 == 0 {
		N = t
		goto I
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t&-2)), 0, 4)))
	N = aN
I:
	Fn66129(m, d+28, s, N)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto u
	}
	aP = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aQ {
		goto J
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aS = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto e
B:
	W = bb
	goto C
D:
	X = bd
	goto E
F:
	Y = bf
	goto G
	goto b
}
func Fn45563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, g, E, X, F, G, Y, Z, aa, ab, ac, H, ad, ae, af, ag i
	var n, ah, f, K, L, ai, N, aj, c, ak, al, o, O, am, q, P i
	var d, Q, r, an, ao, ap, R, e, aq, s, t, ar, as, w, S, h i
	var T, x, U, y, at, z, A, au, C, D, av, aw, ax, ay, az, V i
	var aA, aB, l i
	var aC, aD j
	_, _, _ = av, ay, aA
	W = m.G0
	g = W - 16
	m.G0 = g
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9716, 1))))
	if l1&X != 0 {
		goto h
	}
	F = 0
	if E&1 == F {
		l = F
		goto b
	}
h:
	G = *I(p.Add(a, v(u(l0))+1508))
	if E&1 == 0 {
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17708164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4))) = Y
i:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, l0, G)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+1508))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, H, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+v(k[24])))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1496, 1))))
	if ah != 1 {
		goto j
	}
	f = 0
k:
	K = l0 + 9720 + f
	if f == 511 {
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1892+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	if L != 0 {
		f = f + 1
		goto k
	}
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 2600, 4)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 10248, 8))) = aC
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 10264, 4))) = aj
	l = 0
b:
	m.G0 = g + 16
	return l
n:
	aA = Fn9629(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = 1
	goto b
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 10248, 8))) = 0
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 1))) = b(V)
	l = V
	goto b
d:
	c = Fn9626(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	O = Fn64572(m, al, 65536, o, o)
	a = m.M
	if O == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(c)))
	q = 0
	P = Fn64572(m, am, 2, q, q)
	a = m.M
	if P == q {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10728
p:
	d = 0
q:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if Q == 47 {
		goto e
	}
	if Q == 92 {
		goto e
	}
	d = d + -1
	goto q
a:
	return 0
l:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ai)
	goto m
e:
	r = 0
	if d != -10 {
		e = r
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[27]))), 0, 1))))
	if an != 112 {
		e = r
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[28]))), 0, 1))))
	if ao != 108 {
		e = r
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[29]))), 0, 1))))
	if ap == 95 {
		goto r
	}
	R = 0
s:
	e = R
c:
	if e == 0 {
		goto f
	}
	aq = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, aq, 512, s, s)
	a = m.M
	if t == s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	ar = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = ar
f:
	as = *I(p.Add(a, u(c)))
	w = 0
	S = Fn64572(m, as, 128, w, w)
	a = m.M
	if S == w {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 397
t:
	h = 26
u:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[30]))), 0, 1))))
	if T == 47 {
		goto g
	}
	if T == 92 {
		goto g
	}
	x = -1
	U = h + x
	if U != x {
		h = U
		goto u
	}
	y = x
v:
	at = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, at, 64, z, z)
	a = m.M
	if A == z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 25 - y
	*I(p.Add(a, u(A))) = y + 513078
w:
	au = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, au, 256, C, C)
	a = m.M
	if D == C {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 10
	*I(p.Add(a, u(D))) = 255874
x:
	av = Fn9627(m, c, 10728, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto y
	}
	goto n
r:
	R = 305676
	goto s
y:
	ax = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
g:
	y = h
	goto v
}
func Fn45803(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var bx, by, c, aE, Y, bz, bA, bB, aF, bC, bD, aG, G, s, bE, aH i
	var Z, aI, aa, bF, bG, aJ, bH, bI, aK, aL, bJ, bK, aM, bL, bM, aN i
	var H, t, bN, aO, ab, aP, ac, bO, bP, bQ, bR, bS, aQ, K, aR, aS i
	var w, aT, bT, bU, bV, bW, bX, bY, e, ad, L, aU, N, ae, bZ, x i
	var aV, aW, b0, b1, O, aX, af, b2, y, aY, aZ, b3, ag, l, n, ah i
	var b4, a0, P, a1, a2, z, a3, b5, Q, R, b6, b7, b8, f, b9, ca i
	var ai, a4, cb, aj, a5, h, a6, ak, cc, cd, ce, a7, o, cf, al, am i
	var cg, ch, an, a8, S, a9, ao, ba, ap, ci, aq, ar, cj, as, at, ck i
	var cl, cm, cn, co, cp, cq, A, bb, au, bc, av, aw, cr, cs, ax, ct i
	var q, cu, cv, bd, cw, T, be, bf, cx, bg, bh, cy, cz, bi, V, C i
	var cA, bj, ay, bk, az, cB, cC, cD, cE, cF, cG, cH, bl, W, D, cI i
	var bm, aA, bn, aB, cJ, cK, cL, cM, bo, bp, cN, cO, E, g, cP, bq i
	var cQ, r, cR, br, X, F, cS, bs, aC, bt, aD, cT, cU, cV, cW, cX i
	var bu, cY, cZ, bv i
	var c0, bw, c1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bG, bP, bZ, b2, ck, cn, cp, cC, cK, cU, cW, cY
	bx = 0
	by = m.G0
	c = by - 512
	m.G0 = c
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 491, 1))) = b(aE)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	bA = Fn9559(m, bz+4, bx)
	a = m.M
	bB = *I(p.Add(a, k[31]))
	if bB != 0 {
		goto v
	}
	aF = 0
	Fn52178(m, 1794, aF, aF)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto f
	}
	bD = 0
	aG = *I(p.Add(a, k[32]))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(bD)
	G = aG + 4
w:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aH = 0
	Z = s & 2147483647
	if Z == 1 {
		goto x
	}
	aI = s + -1
y:
	if Z == 2147483647 {
		goto z
	}
	aa = aI
A:
	bF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(s), base.Ui32(aa)))
	if s != bF {
		goto w
	}
	if aa != 0 {
		goto l
	}
	if bE != 0 {
		goto B
	}
	if -1 < s {
		goto l
	}
B:
	bG = Fn9368(m, G, Z)
	a = m.M
l:
	bv = aE
C:
	m.G0 = c + 512
	return bv & 1
v:
	*J(p.Add(a, v(u(c))+480)) = 0
	*I(p.Add(a, v(u(c))+60)) = l0
	*I(p.Add(a, v(u(c))+56)) = 11017488
	base.MemoryFill(m, c+64, i(0), i(413))
	aJ = 0
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aJ, i(17902520), 4)))))
	if aJ < bH {
		goto g
	}
	bI = *I(p.Add(a, v(u(l0))+1024))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 1008, 4)))
	if aK == 0 {
		goto D
	}
	if aK&2 == 0 {
		goto g
	}
D:
	aL = 0
	bJ = Fn45681(m, c+56, 1, aL, aL)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto g
	}
	aM = 0
	Fn52178(m, 3857, aM, aM)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	aN = *I(p.Add(a, k[32]))
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(bM)
	H = aN + 4
E:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aO = 0
	ab = t & 2147483647
	if ab == 1 {
		goto F
	}
	aP = t + -1
G:
	if ab == 2147483647 {
		goto H
	}
	ac = aP
I:
	bO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(t), base.Ui32(ac)))
	if t != bO {
		goto E
	}
	if ac != 0 {
		goto c
	}
	if bN != 0 {
		goto J
	}
	if -1 < t {
		goto c
	}
J:
	bP = Fn9368(m, H, ab)
	a = m.M
c:
	bu = 1
K:
	cY = Fn45682(m, c+56)
	a = m.M
	cZ = m.ExcPending
	if cZ == 0 {
		bv = bu
		goto C
	}
f:
	return 0
x:
	aI = aH
	goto y
z:
	aa = aH
	goto A
a:
	cV = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cW = Fn45682(m, c+56)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto f
	}
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto f
g:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 650, 1))))
	if bQ != 0 {
		goto L
	}
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 511, 1))) = b(bR)
	bS = 0
	aQ = *I(p.Add(a, k[33]))
	if aQ == bS {
		goto d
	}
	K = aQ
	aR = 18381848
M:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if aS < 0 {
		goto N
	}
	w = K
O:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(aS)>>29)&4)), 0, 4)))
	if aT != 0 {
		K = aT
		aR = w
		goto M
	}
	if w == 18381848 {
		goto d
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if 0 < bT {
		goto d
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if bU != 1 {
		goto d
	}
	bV = 0
	bW = *I(p.Add(a, k[31]))
	bX = Fn45801(m, l0, bW, bV, c+511)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = bX
P:
	if E != 0 {
		r = E
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if u(cP+-3) < 2 {
		r = E
		goto b
	}
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = bw
	bq = 0
	*I(p.Add(a, v(u(g))+588)) = bq
	*B(p.Add(a, v(u(g))+76)) = b(bq)
	*I(p.Add(a, v(u(g))+72)) = 1
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 628, 4)))
	*I(p.Add(a, v(u(g))+624)) = cQ
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = bw
	r = E
b:
	cR = 0
	br = *I(p.Add(a, k[32]))
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))) = b(cR)
	X = br + 4
Q:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	bs = 0
	aC = F & 2147483647
	if aC == 1 {
		goto R
	}
	bt = F + -1
S:
	if aC == 2147483647 {
		goto T
	}
	aD = bt
U:
	cT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4))), base.Ui32(F), base.Ui32(aD)))
	if F != cT {
		goto Q
	}
	if aD != 0 {
		goto m
	}
	if cS != 0 {
		goto V
	}
	if -1 < F {
		goto m
	}
V:
	cU = Fn9368(m, X, aC)
	a = m.M
m:
	bu = r
	goto K
F:
	aP = aO
	goto G
H:
	ac = aO
	goto I
L:
	cs = *I(p.Add(a, v(u(Y))+640))
	ax = Fn45594(m, 18381844, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if ax == 0 {
		goto W
	}
	q = ax + 1516
	cu = Fn9471(m, q, 230721)
	a = m.M
	if cu != 0 {
		goto X
	}
	bd = 1
Y:
	if bd == 0 {
		goto h
	}
	cw = *I(p.Add(a, v(u(l0))+1024))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 1008, 4)))
	be = T & 1
	if T == 0 {
		goto Z
	}
	if be == 0 {
		goto aa
	}
Z:
	if T&2 != 0 {
		goto ab
	}
	bf = 881393
ac:
	bg = bf
ad:
	*I(p.Add(a, v(u(c))+36)) = q
	if be != 0 {
		goto ae
	}
	bh = bg
af:
	*I(p.Add(a, v(u(c))+32)) = bh
	Fn52178(m, 3139, 0, c+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 0
	bi = *I(p.Add(a, k[32]))
	*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))) = b(cz)
	V = bi + 4
ag:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bj = 0
	ay = C & 2147483647
	if ay == 1 {
		goto ah
	}
	bk = C + -1
ai:
	if ay == 2147483647 {
		goto aj
	}
	az = bk
ak:
	cB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(C), base.Ui32(az)))
	if C != cB {
		goto ag
	}
	if az != 0 {
		goto n
	}
	if cA != 0 {
		goto al
	}
	if -1 < C {
		goto n
	}
al:
	cC = Fn9368(m, V, ay)
	a = m.M
n:
	goto c
d:
	e = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if ad == e {
		goto i
	}
	L = 18381848
	aU = L
	N = ad
am:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	bZ = base.B2i32(ae < e)
	if ae < e {
		goto an
	}
	x = N
ao:
	if ae < e {
		goto ap
	}
	aV = 0
aq:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N+aV)), 0, 4)))
	if aW != 0 {
		aU = x
		N = aW
		goto am
	}
	if x != L {
		goto ar
	}
as:
	O = ad
	aX = L
at:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	b2 = base.B2i32(af < e)
	if af < e {
		goto au
	}
	y = O
av:
	if af < e {
		goto aw
	}
	aY = 0
ax:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O+aY)), 0, 4)))
	if aZ != 0 {
		O = aZ
		aX = y
		goto at
	}
	if y == L {
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if e < b3 {
		goto i
	}
	ag = y + 24
o:
	l = 0
	n = ag
p:
	ah = 18382896
	b4 = 0
	a0 = *I(p.Add(a, k[33]))
	if a0 == b4 {
		Q = ah
		goto j
	}
	P = a0
	a1 = 18381848
ay:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if a2 < 0 {
		goto az
	}
	z = P
aA:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(a2)>>29)&4)), 0, 4)))
	if a3 != 0 {
		P = a3
		a1 = z
		goto ay
	}
	if z == 18381848 {
		Q = ah
		goto j
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if 0 < b5 {
		Q = ah
		goto j
	}
	Q = z + 24
j:
	if n == Q {
		E = l
		goto P
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if R == 0 {
		A = l
		goto e
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1710, 1))))
	if b6 == 0 {
		A = l
		goto e
	}
	b7 = Fn45801(m, l0, R, 0, c+511)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		A = l
		goto e
	}
	f = Fn9626(m, c+492)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = 0
	a4 = Fn64572(m, ca, 65536, ai, ai)
	a = m.M
	if a4 == ai {
		goto aB
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8))) = 1
aB:
	cb = *I(p.Add(a, u(f)))
	aj = 0
	a5 = Fn64572(m, cb, 2, aj, aj)
	a = m.M
	if a5 == aj {
		goto aC
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = 10532
aC:
	h = 35
aD:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[34]))), 0, 1))))
	if a6 == 47 {
		goto q
	}
	if a6 == 92 {
		goto q
	}
	h = h + -1
	goto aD
N:
	w = aR
	goto O
i:
	ag = 18382896
	goto o
an:
	x = aU
	goto ao
ap:
	aV = 4
	goto aq
ar:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	if e < b0 {
		goto as
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	ag = b1
	goto o
au:
	y = aX
	goto av
aw:
	aY = 4
	goto ax
az:
	z = a1
	goto aA
e:
	bb = *I(p.Add(a, v(u(n))+4))
	if bb == 0 {
		goto aE
	}
	au = bb
aF:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if bc != 0 {
		au = bc
		goto aF
	}
	l = A
	n = au
	goto p
q:
	ak = 0
	if (h+-3)&-5 != 17 {
		o = ak
		goto k
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[35]))), 0, 1))))
	if cc != 112 {
		o = ak
		goto k
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[36]))), 0, 1))))
	if cd != 108 {
		o = ak
		goto k
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[37]))), 0, 1))))
	if ce == 95 {
		goto aG
	}
	a7 = 0
aH:
	o = a7
k:
	if o == 0 {
		goto r
	}
	cf = *I(p.Add(a, u(f)))
	al = 0
	am = Fn64572(m, cf, 512, al, al)
	a = m.M
	if am == al {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = o
	cg = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = cg
r:
	ch = *I(p.Add(a, u(f)))
	an = 0
	a8 = Fn64572(m, ch, 128, an, an)
	a = m.M
	if a8 == an {
		goto aI
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = 709
aI:
	S = 31
aJ:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+i(k[37]))), 0, 1))))
	if a9 == 47 {
		goto s
	}
	if a9 == 92 {
		goto s
	}
	ao = -1
	ba = S + ao
	if ba != ao {
		S = ba
		goto aJ
	}
	ap = ao
aK:
	ci = *I(p.Add(a, u(f)))
	aq = 0
	ar = Fn64572(m, ci, 64, aq, aq)
	a = m.M
	if ar == aq {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = 30 - ap
	*I(p.Add(a, u(ar))) = ap + 519067
aL:
	cj = *I(p.Add(a, u(f)))
	as = 0
	at = Fn64572(m, cj, 256, as, as)
	a = m.M
	if at == as {
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = 10
	*I(p.Add(a, u(at))) = 369148
aM:
	*I(p.Add(a, v(u(c))+48)) = R + 1516
	ck = Fn9627(m, f, 10532, c+48)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto aN
	}
	cp = Fn9629(m, f)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	A = 1
	goto e
aG:
	a7 = 305676
	goto aH
aN:
	cm = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = Fn9629(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
s:
	ap = S
	goto aK
aE:
	av = n
aO:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if base.B2i32(av == cr) == 0 {
		av = aw
		goto aO
	}
	l = A
	n = aw
	goto p
W:
	bo = 1
	bp = *I(p.Add(a, v(u(Y))+640))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if cN == 0 {
		r = bo
		goto b
	}
	*I(p.Add(a, u(c))) = bp
	Fn52178(m, 3074, 0, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	r = bo
	goto b
h:
	cD = Fn9471(m, q, 230721)
	a = m.M
	if cD != 0 {
		goto t
	}
	cE = Fn23811(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = 351048
	Fn52178(m, 3139, 0, c+16)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 0
	bl = *I(p.Add(a, k[32]))
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(cH)
	W = bl + 4
aP:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	bm = 0
	aA = D & 2147483647
	if aA == 1 {
		goto aQ
	}
	bn = D + -1
aR:
	if aA == 2147483647 {
		goto aS
	}
	aB = bn
aT:
	cJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), base.Ui32(D), base.Ui32(aB)))
	if D != cJ {
		goto aP
	}
	if aB != 0 {
		goto u
	}
	if cI != 0 {
		goto aU
	}
	if -1 < D {
		goto u
	}
aU:
	cK = Fn9368(m, W, aA)
	a = m.M
u:
	goto c
X:
	cv = Fn9471(m, q, 20821)
	a = m.M
	bd = base.B2i32(cv == 0)
	goto Y
aa:
	cx = Fn9471(m, q, 230721)
	a = m.M
	if T&2 == 0 {
		goto h
	}
	if cx == 0 {
		goto h
	}
	bg = 881305
	goto ad
ab:
	bf = 881305
	goto ac
ae:
	bh = 881233
	goto af
ah:
	bk = bj
	goto ai
aj:
	az = bj
	goto ak
t:
	cL = Fn45801(m, l0, ax, 1, c+491)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	r = cL
	goto b
aQ:
	bn = bm
	goto aR
aS:
	aB = bm
	goto aT
R:
	bt = bs
	goto S
T:
	aD = bs
	goto U
}
func Fn46378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, b, a4, a5, A, a6, ai, aj, e, C, D, r, a7, c, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, ak, bl, bm, bn, al i
	var bo, bp, E, bq, am, an, br, ao, ap, f, aq, g, bs, bt, bu, bv i
	var bw, bx, by, bz, bA, bB, F, bC, bD, ar, h, G, as, bE, bF, H i
	var bG, bH, bI, bJ, K, bK, bL, at, l, n, au, s, av, o, bM, bN i
	var bO, bP, bQ, bR, bS, bT, aw, bU, bV, ax, bW, bX, bY, ay, bZ, b0 i
	var L, b1, b2, b3, az, b4, b5, N, b6, aA, b7, b8, aB, b9, ca, cb i
	var cc, cd, ce, cf, aC, cg, aD, O, aE, P, ch, Q, R, t, aF, ci i
	var aG, aH, aI, cj, ck, cl, cm, w, aJ, cn, aK, aL, aM, x, aN, co i
	var aO, aP, T, cp, q, cq, cr, cs, aQ, ct, d, cu, cv, W, aR, cw i
	var X, aS, cx, Y, aT, y, aU, Z, aV, aa, cy, ab, ac, cz, ad, ae i
	var cA, cB, aW, cC, cD, af, cE, cF, cG, cH, cI, ag, cJ, cK, cL, cM i
	var cN, ah, cO, cP, cQ, aX, aY, aZ, cR, cS, cT, cU, cV, cW, cX, cY i
	var cZ, c0, c1, c2, c3, c4, z, a0, c5, a1, a2 i
	var c6, c7, c8, c9, da, db j
	_, _, _, _, _, _, _, _, _, _, _, _ = ci, cn, co, cq, ct, cR, cU, cX, cZ, c1, c3, c5
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 316, 4)))
	A = m.T0[a5].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aj = *I(p.Add(a, u(A)))
	e = aj
	C = aj
j:
	if C == ai {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(b))+12)) = r
	base.MemoryFill(m, b+16, i(0), i(40))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, v(u(r))+184)) = b + 12
	*I(p.Add(a, v(u(b))+56)) = a7
	c = D + 32
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 84, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 92, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn46957(m, r, ba, be, b+60)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(b))+60))
	if bg|base.B2i32(bi == 0) != 0 {
		goto k
	}
	bj = *I(p.Add(a, u(c)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 104, 4)))
	ak = m.T0[bk].(func(*base.Module, i) i)(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	al = *I(p.Add(a, v(u(b))+60))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 304, 4)))
	E = m.T0[bp].(func(*base.Module, i) i)(m, al)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if D != 0 {
		goto l
	}
	am = 0
m:
	an = (bn - bm) >> 2
	br = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ao = *I(p.Add(a, u(E)))
	ap = ao
	f = ao
n:
	if ap == br {
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = aq + 32
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 116, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 1 {
		goto p
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 116, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 2 {
		goto d
	}
p:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 168, 4)))
	F = m.T0[bB].(func(*base.Module, i) i)(m, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ar = *I(p.Add(a, u(F)))
	h = ar
	G = 0
	as = ar
q:
	if as != bD {
		goto r
	}
	if G != an {
		goto d
	}
	bE = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 104, 4)))
	H = m.T0[bF].(func(*base.Module, i) i)(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bI = *I(p.Add(a, u(g)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 168, 4)))
	K = m.T0[bJ].(func(*base.Module, i) i)(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	at = *I(p.Add(a, u(K)))
	l = at
	n = bH
	au = at
	s = 0
s:
	if au == bL {
		aM = s
		goto f
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = av + 4
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 56, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, o)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto t
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 72, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		Q = n
		R = s
		goto g
	}
t:
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	ax = m.T0[bV].(func(*base.Module, i) i)(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+-48)), 0, 4)))
	ay = ax + bY
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 20, 4)))
	L = m.T0[b0].(func(*base.Module, i) i)(m, ay)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 36, 4)))
	N = m.T0[b5].(func(*base.Module, i) i)(m, az+4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b3 < 0 {
		goto u
	}
	aA = L
v:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if b8 < 0 {
		goto w
	}
	aB = N
x:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 112, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 32, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i, i) i)(m, aw, aA, aB)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ce = *I(p.Add(a, u(c)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 104, 4)))
	aC = m.T0[cf].(func(*base.Module, i) i)(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aD = 0
	O = s + base.B2i32(cb == aD)
	if n == cd {
		goto y
	}
	aE = 4
z:
	P = n + aE
	if H != aC {
		Q = P
		R = O
		goto g
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if P == ch {
		aM = O
		goto f
	}
	Q = P
	R = O
g:
	t = *I(p.Add(a, v(u(K))+4))
	aF = l + 4
	ci = base.B2i32(l == t)
	if l == t {
		goto A
	}
	aG = aF
B:
	if l == t {
		goto C
	}
	aH = aF
D:
	l = aH
	n = Q
	au = aG
	s = R
	goto s
b:
	return 0
h:
	c3 = Fn46843(m, b+12)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(A))+4))
	a0 = e + 4
	c5 = base.B2i32(e == z)
	if e == z {
		goto E
	}
	a1 = a0
F:
	if e == z {
		goto G
	}
	a2 = a0
H:
	e = a2
	C = a1
	goto j
I:
	c1 = Fn9629(m, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	goto h
e:
	m.G0 = b + 80
	return base.B2i32(C != ai)
k:
	cZ = Fn46843(m, b+12)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto e
a:
	cW = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cX = Fn46843(m, b+12)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto b
l:
	am = c
	goto m
o:
	T = b + 64
	cp = m.G0
	q = cp - 16
	m.G0 = q
	if T == 0 {
		goto J
	}
	cq = Fn9092(m, 0, q)
	a = m.M
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = c6
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	cs = base.I32_div_s(cr, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = base.I64_extend_i32_s(cs)
J:
	m.G0 = q + 16
	aQ = 0
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	c9 = c7*1000000 + c8
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aQ, i(17906848), 8))), v(c9))
	ct = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aQ, i(17906856), 4))), base.Ui32(i(1))))
	d = Fn9626(m, b+64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	W = 0
	aR = Fn64572(m, cv, 65536, W, W)
	a = m.M
	if aR == W {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = 2
K:
	cw = *I(p.Add(a, u(d)))
	X = 0
	aS = Fn64572(m, cw, 2, X, X)
	a = m.M
	if aS == X {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = 15129
L:
	cx = *I(p.Add(a, u(d)))
	Y = 0
	aT = Fn64572(m, cx, 128, Y, Y)
	a = m.M
	if aT == Y {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 3214
M:
	y = 31
N:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[38]))), 0, 1))))
	if aU == 47 {
		goto i
	}
	if aU == 92 {
		goto i
	}
	Z = -1
	aV = y + Z
	if aV != Z {
		y = aV
		goto N
	}
	aa = Z
O:
	cy = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, cy, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 30 - aa
	*I(p.Add(a, u(ac))) = aa + 515254
P:
	cz = *I(p.Add(a, u(d)))
	ad = 0
	ae = Fn64572(m, cz, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 35
	*I(p.Add(a, u(ae))) = 316910
Q:
	cA = *I(p.Add(a, u(c)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+-48)), 0, 4)))
	aW = am + cB
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 20, 4)))
	af = m.T0[cD].(func(*base.Module, i) i)(m, aW)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 11, 1))))
	cG = *I(p.Add(a, u(af)))
	cH = *I(p.Add(a, u(c)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 84, 4)))
	ag = m.T0[cI].(func(*base.Module, i) i)(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 11, 1))))
	cM = *I(p.Add(a, u(c)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 92, 4)))
	ah = m.T0[cN].(func(*base.Module, i) i)(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 11, 1))))
	if cL < 0 {
		goto R
	}
	aX = ag
S:
	*I(p.Add(a, v(u(b))+4)) = aX
	if cF < 0 {
		goto T
	}
	aY = af
U:
	*I(p.Add(a, u(b))) = aY
	if cQ < 0 {
		goto V
	}
	aZ = ah
W:
	*I(p.Add(a, v(u(b))+8)) = aZ
	cR = Fn9627(m, d, 15129, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	goto I
d:
	x = *I(p.Add(a, v(u(E))+4))
	aN = f + 4
	co = base.B2i32(f == x)
	if f == x {
		goto X
	}
	aO = aN
Y:
	if f == x {
		goto Z
	}
	aP = aN
aa:
	ap = aO
	f = aP
	goto n
f:
	if aM == an {
		goto h
	}
	goto d
r:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 56, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, aI+4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(F))+4))
	aJ = h + 4
	cn = base.B2i32(h == w)
	if h == w {
		goto ab
	}
	aK = aJ
ac:
	if h == w {
		goto ad
	}
	aL = aJ
ae:
	h = aL
	G = G + (cl ^ 1)
	as = aK
	goto q
u:
	aA = b2
	goto v
w:
	aB = b7
	goto x
y:
	aE = aD
	goto z
A:
	aG = t
	goto B
C:
	aH = l
	goto D
ab:
	aK = w
	goto ac
ad:
	aL = h
	goto ae
X:
	aO = x
	goto Y
Z:
	aP = f
	goto aa
i:
	aa = y
	goto O
c:
	cT = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cU = Fn9629(m, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
R:
	aX = cK
	goto S
T:
	aY = cG
	goto U
V:
	aZ = cP
	goto W
E:
	a1 = z
	goto F
G:
	a2 = e
	goto H
}
func Fn48255(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, B, c, F, G, H, e, K, f, L, D, N, O, P, Q i
	var R, T, U, V, W, X, Y, g, Z, h, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, k, am, l, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, n, az, o, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, q, aM, r, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, s, aZ, t, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, w, bc, x, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, y, bp, bq, br, bs, bt, bu, bv, z, bw, bx, by, bz, bA, bB i
	var bC, A, bD, bE, bF, bG, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP i
	var bQ, bR i
	var C, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 j
	var b7, b8, b9 j
	_ = G
	E = m.G0
	b = E - 32
	m.G0 = b
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = C
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	B = l0 + 44
	base.MemoryFill(m, B, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11039760
	c = l0 + 4
	Fn48256(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12400(m, l0+8, 18389196)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 895551)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 895546)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	D = 0
	Fn48023(m, c, D, e, f, D)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
k:
	g = Fn11138(m, b+20, 1011877)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 1011872)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ai {
		goto m
	}
	aj = *I(p.Add(a, u(h)))
	Fn9058(m, aj)
	a = m.M
m:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto n
	}
	al = *I(p.Add(a, u(g)))
	Fn9058(m, al)
	a = m.M
n:
	k = Fn11138(m, b+20, 930565)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 930560)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto o
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < av {
		goto p
	}
	aw = *I(p.Add(a, u(l)))
	Fn9058(m, aw)
	a = m.M
p:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ax {
		goto q
	}
	ay = *I(p.Add(a, u(k)))
	Fn9058(m, ay)
	a = m.M
q:
	n = Fn11138(m, b+20, 929411)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 929406)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto r
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(o)))
	Fn9058(m, aJ)
	a = m.M
s:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aK {
		goto t
	}
	aL = *I(p.Add(a, u(n)))
	Fn9058(m, aL)
	a = m.M
t:
	q = Fn11138(m, b+20, 928472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = Fn11138(m, b+8, 928468)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	Fn48023(m, c, 4, q, r, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto u
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aV {
		goto v
	}
	aW = *I(p.Add(a, u(r)))
	Fn9058(m, aW)
	a = m.M
v:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aX {
		goto w
	}
	aY = *I(p.Add(a, u(q)))
	Fn9058(m, aY)
	a = m.M
w:
	s = Fn11138(m, b+20, 965090)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = Fn11138(m, b+8, 965085)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto g
	}
	Fn48023(m, c, 5, s, t, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto x
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a8 {
		goto y
	}
	a9 = *I(p.Add(a, u(t)))
	Fn9058(m, a9)
	a = m.M
y:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < ba {
		goto z
	}
	bb = *I(p.Add(a, u(s)))
	Fn9058(m, bb)
	a = m.M
z:
	w = Fn11138(m, b+20, 929989)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	x = Fn11138(m, b+8, 924417)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto h
	}
	Fn48023(m, c, 6, w, x, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto A
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bl {
		goto B
	}
	bm = *I(p.Add(a, u(x)))
	Fn9058(m, bm)
	a = m.M
B:
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bn {
		goto C
	}
	bo = *I(p.Add(a, u(w)))
	Fn9058(m, bo)
	a = m.M
C:
	y = Fn11138(m, b+20, 134208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn25388(m, B, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto D
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bu {
		goto E
	}
	bv = *I(p.Add(a, u(y)))
	Fn9058(m, bv)
	a = m.M
E:
	z = Fn11138(m, b+20, 1452119)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn25388(m, B, z)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto F
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bB {
		goto G
	}
	bC = *I(p.Add(a, u(z)))
	Fn9058(m, bC)
	a = m.M
G:
	A = Fn11138(m, b+20, 1472541)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn25388(m, l0+56, A)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto H
	}
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bQ {
		goto I
	}
	bR = *I(p.Add(a, u(A)))
	Fn9058(m, bR)
	a = m.M
I:
	m.G0 = b + 32
	return l0
a:
	bI = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11039808
	bJ = m.G0
	d = bJ - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bK {
		goto J
	}
	bL = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bL)
	a = m.M
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bM)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bN)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bO = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bO {
		goto K
	}
	bP = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bP)
	a = m.M
K:
	m.G0 = d + 16
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	return 0
b:
	R = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto L
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
L:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
i:
	O = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < P {
		goto M
	}
	Q = *I(p.Add(a, u(f)))
	Fn9058(m, Q)
	a = m.M
M:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto b
c:
	af = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto N
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
N:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
l:
	ac = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ad {
		goto O
	}
	ae = *I(p.Add(a, u(h)))
	Fn9058(m, ae)
	a = m.M
O:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto c
d:
	as = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto P
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
P:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
o:
	ap = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto Q
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
Q:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto d
e:
	aF = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto R
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
R:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
r:
	aC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aD {
		goto S
	}
	aE = *I(p.Add(a, u(o)))
	Fn9058(m, aE)
	a = m.M
S:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto e
f:
	aS = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto T
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
T:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
u:
	aP = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aQ {
		goto U
	}
	aR = *I(p.Add(a, u(r)))
	Fn9058(m, aR)
	a = m.M
U:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto f
g:
	a5 = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto V
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
V:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
x:
	a2 = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a3 {
		goto W
	}
	a4 = *I(p.Add(a, u(t)))
	Fn9058(m, a4)
	a = m.M
W:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto g
h:
	bi = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bj {
		goto X
	}
	bk = *I(p.Add(a, u(w)))
	Fn9058(m, bk)
	a = m.M
X:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
A:
	bf = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bg {
		goto Y
	}
	bh = *I(p.Add(a, u(x)))
	Fn9058(m, bh)
	a = m.M
Y:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto h
D:
	br = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bs {
		goto Z
	}
	bt = *I(p.Add(a, u(y)))
	Fn9058(m, bt)
	a = m.M
Z:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
F:
	by = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bz {
		goto aa
	}
	bA = *I(p.Add(a, u(z)))
	Fn9058(m, bA)
	a = m.M
aa:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
H:
	bF = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bG {
		goto ab
	}
	bH = *I(p.Add(a, u(A)))
	Fn9058(m, bH)
	a = m.M
ab:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
}
func Fn54490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aw, b, r, T, ax, g, U, ay, az, aA, s, aB, t, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, V, W, f i
	var X, Y, c, Z, aa, aR, aS, aT, ab, w, aU, aV, aW, ac, x, aX i
	var y, aY, ad, z, aZ, a0, a1, a2, h, ae, af, a3, a4, a5, ag, a6 i
	var ah, n, a7, a8, a9, ba, bb, bc, bd, be, bf, G, bg, ai, o, K i
	var L, bh, bi, bj, aj, bk, A, ak, bl, al, bm, bn, am, an, C, d i
	var bo, bp, bq, br, q, bs, ao, ap, bt, D, bu, e, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aq, bK, bL, E, ar i
	var bM, N, as, bN, bO, bP, bQ, bR, bS, at, O, F, au, bT, P, av i
	var bU, bV, bW, bX, Q, bY, bZ, b0, b1, b2, b3, b4, l i
	var b5, b6, b7, b8, b9 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aF, aH, aL, aO, aZ, a7, a9, bb, be, bv, bx, bz, bB, bD, bF
	_, _, _, _, _, _, _ = bH, bO, bR, bV, bY, b1, b3
	R = 0
	aw = m.G0
	b = aw - 592
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 588, 4))) = R
	*I(p.Add(a, v(u(b))+176)) = 100
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if r&512 == R {
		goto s
	}
	l = 1
c:
	m.G0 = b + 592
	return l
s:
	T = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = (T - ax) & l0
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	ay = *I(p.Add(a, v(u(l1))+20))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 1))))
	if base.B2i32(U < T) == az&1 {
		goto t
	}
	Fn54491(m, g, l0, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = Fn52838(m, b+24, 1, 11861)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	t = s + 4
	aC = Fn9639(m, t, 1018972, 13)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	aE = i(*B(p.Add(a, v(u(g))+42)))
	aF = Fn8113(m, t, i(u(aE)>>7))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	aH = Fn9639(m, t, 1526964, 12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	aJ = *I(p.Add(a, v(u(l1))+20))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	aL = Fn8113(m, t, aK&1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	b3 = Fn59015(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
l:
	l = 0
	goto c
t:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if V&67108864 != 0 {
		goto u
	}
	W = 10
v:
	f = i(u(aQ)>>(uint(W)%32)) & 1023
	if U < 0 {
		goto h
	}
	X = l0 + -4
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	c = (i(u(Y)>>9) | Y<<7) & 1023
	Z = 0
	aa = base.B2i32(r&64 == Z) | base.B2i32(V&100663296 == Z)
	if aa != 0 {
		w = c
		goto i
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	aS = Fn9471(m, aR, 11155132)
	a = m.M
	if aS != 0 {
		goto w
	}
	if 1 < u(c) {
		goto m
	}
	w = c
i:
	if f == w {
		goto h
	}
	b6 = *J(p.Add(a, u(l1)))
	if b6 != 3 {
		goto x
	}
	if aa != 0 {
		x = c
		goto j
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	aV = Fn9471(m, aU, 11155132)
	a = m.M
	if aV != 0 {
		goto y
	}
	if 1 < u(c) {
		goto n
	}
	x = c
j:
	if f+-1 == x {
		goto h
	}
x:
	Fn54491(m, g, l0, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = Fn52838(m, b+24, 1, 11862)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150416
	ad = 4
	z = y + ad
	aZ = Fn9639(m, z, 1514022, ad)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	a1 = i(*B(p.Add(a, u(X))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	h = i(u(a1<<8|a2)>>1) & 1023
	ae = *I(p.Add(a, v(u(l1))+32))
	if ae&64 == 0 {
		n = h
		goto g
	}
	af = *I(p.Add(a, v(u(l1))+44))
	if af&100663296 == 0 {
		n = h
		goto g
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	a4 = Fn9471(m, a3, 11155132)
	a = m.M
	if a4 != 0 {
		goto z
	}
	if 1 < u(h) {
		goto o
	}
	n = h
g:
	a7 = Fn8115(m, z, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	a9 = Fn9639(m, z, 1521239, 21)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	bb = Fn8123(m, z, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto f
	}
	bV = Fn59015(m, y)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if l2 == 0 {
		goto l
	}
	bX = 0
	Q = *I(p.Add(a, k[39]))
	bY = Fn9391(m, 1527108, Q)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn57945(m, Q, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn9415(m, 10, Q)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		l = bX
		goto c
	}
a:
	return 0
e:
	aN = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn59015(m, s)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
u:
	W = 20
	goto v
h:
	*I(p.Add(a, v(u(b))+20)) = 3946
	*I(p.Add(a, v(u(b))+16)) = 507366
	b8 = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = b8
	G = Fn59087(m, l0, l1, b+176, -1, b+8, b+588)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if f == 0 {
		goto A
	}
	ai = 0
	o = ai
	K = G + 8
	L = ai
B:
	bh = i(*B(p.Add(a, v(u(l1))+47)))
	if bh&4 == 0 {
		aj = o
		goto C
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi+L)), 0, 2))))
	aj = bj
C:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	A = bk + aj*12
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bl = i(*B(p.Add(a, v(u(g))+42)))
	al = Fn53940(m, ak, i(u(bl)>>7))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
	am = 0
E:
	an = K + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if 0 <= C {
		goto F
	}
	d = -1
k:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 1))))
	if bo != 15 {
		q = al
		goto p
	}
	bp = i(*B(p.Add(a, v(u(l1))+33)))
	if bp&16 == 0 {
		q = al
		goto p
	}
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 2))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+10)), 0, 1))))
	q = i(u(bq|br<<16)>>12) & 1023
p:
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 2))))
	ao = bs & 4095
	if ao != 0 {
		goto G
	}
	if 4294967293 < u(d) {
		goto d
	}
	if d == -5 {
		goto d
	}
	if q == 0 {
		goto d
	}
	if d != q {
		goto q
	}
d:
	at = o + 1
	if f != at {
		o = at
		K = an
		L = L + 2
		goto B
	}
A:
	O = 1
	F = *I(p.Add(a, v(u(b))+588))
	if F == 0 {
		l = O
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	Fn59059(m, F)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if au == 0 {
		l = O
		goto c
	}
	P = au
H:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Fn59057(m, F, P)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if av != 0 {
		P = av
		goto H
	}
	l = O
	goto c
m:
	w = f
	goto i
w:
	if r&4096 != 0 {
		ab = 2
		goto I
	}
	aT = *I(p.Add(a, v(u(l1))+36))
	ab = i(u(aT)>>13)&1023 + 1
I:
	if u(c) <= u(ab) {
		w = c
		goto i
	}
	goto m
n:
	x = f
	goto j
y:
	if r&4096 != 0 {
		ac = 2
		goto J
	}
	aW = *I(p.Add(a, v(u(l1))+36))
	ac = i(u(aW)>>13)&1023 + 1
J:
	if u(c) <= u(ac) {
		x = c
		goto j
	}
	goto n
f:
	bd = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = Fn59015(m, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
o:
	a6 = *I(p.Add(a, v(u(l1))+40))
	if af&67108864 != 0 {
		goto K
	}
	ah = 10
L:
	n = i(u(a6)>>(uint(ah)%32)) & 1023
	goto g
z:
	if ae&4096 != 0 {
		ag = 2
		goto M
	}
	a5 = *I(p.Add(a, v(u(l1))+36))
	ag = i(u(a5)>>13)&1023 + 1
M:
	if u(h) <= u(ag) {
		n = h
		goto g
	}
	goto o
K:
	ah = 20
	goto L
D:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	am = bn & 268435455
	goto E
F:
	if C&536870912 != 0 {
		d = -2
		goto k
	}
	if C&268435456 != 0 {
		d = -5
		goto k
	}
	d = C&268435455 - am
	goto k
q:
	Fn54491(m, g, l0, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = Fn52838(m, b+24, 1, 13049)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150416
	e = D + 4
	bv = Fn9639(m, e, 1527484, 6)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	bx = Fn8123(m, e, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = Fn9639(m, e, 1513130, 8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = Fn8123(m, e, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = Fn9639(m, e, 1526964, 12)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = Fn8123(m, e, q)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if l2 == 0 {
		goto N
	}
	bH = Fn9639(m, e, 1536772, 2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 4)))
	if -1 < bJ {
		goto O
	}
	aq = -5
P:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 1))))
	Fn57950(m, e, l0, bK&240, G)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
N:
	E = *I(p.Add(a, v(u(b))+588))
	if E == 0 {
		goto r
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	Fn59059(m, E)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if ar == 0 {
		goto r
	}
	N = ar
Q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn59057(m, E, N)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if as != 0 {
		N = as
		goto Q
	}
r:
	bO = Fn59015(m, D)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto l
G:
	ap = d + 5
	if 4 < u(ap) {
		goto R
	}
	if i(1)<<(uint(ap)%32)&25 != 0 {
		goto d
	}
R:
	if u(d) <= u(ao) {
		goto d
	}
	goto q
b:
	bQ = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = Fn59015(m, D)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto a
O:
	aq = -6
	goto P
}
func Fn55471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, c, an, ao, ap, aq, ar, y, z, as, at, au, av, aw, ax, ay i
	var az, A, C, aA, aB, D, aC, aD, s, E, aE, aF, t, aG, aH, aI i
	var aJ, aK, aL, aM, o, aN, aO, aP, aQ, F, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, n, a0, a1, a2, q, a3, a4, a5, a6, G, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp i
	var bq, br, K, bs, bt, f, L, N, bu, bv, O, bw, P, Q, bx, by i
	var bz, w, g, R, T, bA, bB, bC, V, W, bD, bE, bF, bG, bH, bI i
	var x, r, X, Y, Z, bJ, bK, aa, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, ab, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, ac, cr, cs, ct, ad, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, ae, cE, cF, cG i
	var cH, cI, cJ, cK, cL, cM, cN, l, d, e, af, ag, ah, ai, aj, ak j
	var al, cO, cP, cQ, cR j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aq, au, aw, aJ, aQ, aX, a0, a6, bd, bf, bh, bj, bu, bx, bA, bD
	_, _, _, _, _, _, _, _, _, _ = bO, bX, b2, b4, b6, b8, ca, cj, cw, cy
	am = m.G0
	c = am - 1360
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1356, 4))) = 9916788
	*I(p.Add(a, v(u(c))+1352)) = 18245
	if l0 != 0 {
		goto n
	}
	an = 0
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18409500, 1))) = b(ao)
	if l2 == an {
		goto e
	}
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18409501, 1))) = b(ap)
	*I(p.Add(a, v(u(c))+1356)) = 9780912
	*I(p.Add(a, v(u(c))+1352)) = 5069
	*I(p.Add(a, v(u(c))+1344)) = 23432
	aq = Fn52650(m, 18516924, c+1344)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
e:
	cD = *I(p.Add(a, v(u(c))+1356))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	if ae == 0 {
		goto o
	}
	cE = *I(p.Add(a, v(u(c))+1344))
	m.T0[ae].(func(*base.Module, i))(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto p
	}
o:
	m.G0 = c + 1360
	return
h:
	cA = i(*S(p.Add(a, v(u(c))+1339)))
	if -1 < cA {
		goto e
	}
	cB = *I(p.Add(a, v(u(c))+1328))
	cC = *I(p.Add(a, v(u(c))+1336))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
	goto e
d:
	ad = *I(p.Add(a, k[42]))
	*I(p.Add(a, v(u(c))+1140)) = ad
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-12)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, 12, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1140+cu)), 0, 4))) = cv
	cw = Fn8158(m, t)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto f
	}
	cy = Fn8075(m, D)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto f
	}
	goto h
i:
	*B(p.Add(a, k[43])) = b(z)
	goto d
g:
	cp = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1356, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4)))
	if ac == 0 {
		goto q
	}
	cr = *I(p.Add(a, v(u(c))+1344))
	m.T0[ac].(func(*base.Module, i))(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto r
	}
q:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
f:
	return
n:
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18409501, 1))))
	*B(p.Add(a, k[40])) = b(y)
	as = i(*B(p.Add(a, k[41])))
	if as == y {
		goto e
	}
	at = 0
	*B(p.Add(a, k[41])) = b(at)
	au = Fn52650(m, 18516924, c+1344)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1336)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+1328)) = 0
	aw = Fn7950(m, c+1328, 11162416, 23)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn55447(m, c+1328)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1272)) = 0
	A = 9687832
	*I(p.Add(a, v(u(c))+1244)) = A
	C = *I(p.Add(a, base.MemoryEA(m, 4, 9687840, 4)))
	*I(p.Add(a, v(u(c))+1140)) = C
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, 8, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1140+aA)), 0, 4))) = aB
	D = c + 1244
	aC = *I(p.Add(a, v(u(c))+1140))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+-12)), 0, 4)))
	s = c + 1140 + aD
	E = c + 1144
	Fn8070(m, s, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto j
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 1))) = b(aF)
	*J(p.Add(a, v(u(s))+72)) = -4294967296
	*I(p.Add(a, v(u(c))+1244)) = A
	*I(p.Add(a, v(u(c))+1140)) = 9687812
	t = Fn8157(m, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto s
	}
	Fn8156(m, c+1140, c+1328, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(c))+1208))
	if aM == 0 {
		goto d
	}
	if l1 == 0 {
		goto t
	}
	o = Fn8127(m, c+1140, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+-12)), 0, 4)))
	aQ = Fn8422(m, c, o+aP+28)
	a = m.M
	F = Fn8427(m, c, 17640416)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto k
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 28, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, F, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto k
	}
	b6 = Fn8423(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn8135(m, o, aU)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn8097(m, o)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn8160(m, t)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto i
	}
	ce = *I(p.Add(a, v(u(c))+1140))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce+-12)), 0, 4)))
	ab = c + 1140 + cf
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	Fn8069(m, ab, cg|4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
c:
	cl = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1339, 1))))
	if -1 < cm {
		goto u
	}
	cn = *I(p.Add(a, v(u(c))+1328))
	co = *I(p.Add(a, v(u(c))+1336))
	Fn9018(m, cn, co&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto g
j:
	aI = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn8075(m, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto c
s:
	aH = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto j
a:
	ci = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = Fn24842(m, c+1140)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto c
t:
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	if c == 0 {
		goto v
	}
	a0 = Fn9092(m, 0, n)
	a = m.M
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(c))) = cK
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	a2 = base.I32_div_s(a1, i(1000))
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_s(a2)
v:
	m.G0 = n + 16
	cL = *J(p.Add(a, u(c)))
	cM = *J(p.Add(a, v(u(c))+8))
	q = Fn8127(m, c+1140, cL*1000000+cM)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-12)), 0, 4)))
	a6 = Fn8422(m, c, q+a5+28)
	a = m.M
	G = Fn8427(m, c, 17640416)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto l
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 28, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i) i)(m, G, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto l
	}
	bf = Fn8423(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn8135(m, q, ba)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn8097(m, q)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(c))+1140))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+-12)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c+1140+bm)), 16, 4)))
	if bn == 0 {
		goto w
	}
	bo = Fn8160(m, t)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+1140))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+-12)), 0, 4)))
	K = c + 1140 + br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	Fn8069(m, K, bs|4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
k:
	aW = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn8423(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
l:
	bc = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn8423(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto a
w:
	f = 0
	l = 0
	*J(p.Add(a, u(c))) = l
	L = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = l
	N = c + 20
	*I(p.Add(a, v(u(c))+4)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	*I(p.Add(a, u(L))) = N
	bu = 12
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	O = 1
	bw = bv + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bw))
	*J(p.Add(a, v(u(c))+544)) = l
	P = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	Q = c + 564
	*I(p.Add(a, v(u(c))+548)) = Q
	*I(p.Add(a, u(P))) = Q
	bx = 556
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bz = by + O
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bz))
	*I(p.Add(a, v(u(c))+1092)) = f
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1104)) = f
	w = 1
	g = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	R = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+1120)) = d
	*B(p.Add(a, v(u(c))+1128)) = b(w)
	*I(p.Add(a, v(u(c))+1084)) = g
	*J(p.Add(a, v(u(c))+1076)) = d
	T = c + 564
	*I(p.Add(a, v(u(c))+548)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = g
	*I(p.Add(a, u(R))) = T
	bA = 556
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bC = bB + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bC))
	*J(p.Add(a, u(c))) = d
	V = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = g
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	W = c + 20
	*I(p.Add(a, v(u(c))+4)) = W
	*I(p.Add(a, u(V))) = W
	bD = 12
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bF = bE + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bF))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(g)
	*B(p.Add(a, v(u(c))+1090)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	bG = Fn55490(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, k[44]))
	x = bG + bI
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x+-1000)), 0, 4)))
	X = 24
	Y = 65280
	Z = 8
	if r<<(uint(X)%32)|r&Y<<(uint(Z)%32)|(i(u(r)>>(uint(Z)%32))&Y|i(u(r)>>(uint(X)%32))) == 873422344 {
		goto x
	}
	Fn57561(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	Fn55451(m, c+1140)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
m:
	b4 = Fn53157(m, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
y:
	*B(p.Add(a, k[45])) = b(z)
	goto m
b:
	b1 = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = Fn53157(m, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
x:
	aa = x + -988
	bL = Fn9478(m, aa)
	a = m.M
	bM = Fn9639(m, c+1140, aa, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	bO = Fn55450(m, bM)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(c))+1140))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+-12)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c+1140+bR)), 16, 4)))
	if bS == 0 {
		goto z
	}
	Fn57561(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	Fn55451(m, c+1140)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto m
z:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(x+-996)), 0, 8)))
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	bV = Fn8127(m, c+1140, e<<(uint(af)%64)|e&ag<<(uint(ah)%64)|(e&ai<<(uint(aj)%64)|e&ak<<(uint(al)%64))|(j(v(e)>>(uint(al)%64))&ak|j(v(e)>>(uint(aj)%64))&ai|(j(v(e)>>(uint(ah)%64))&ag|j(v(e)>>(uint(af)%64)))))
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = Fn55450(m, bV)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	Fn57561(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	Fn55451(m, c+1140)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto y
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var be, c, t, bf, w, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, x, bv, bw, bx, e, by, Q, d, bz, bA, ar, as i
	var bB, bC, at, bD, y, R, au, T, V, W, z, av, aw, bE, ax, X i
	var ay, Y, Z, aa, A, az, aA, bF, aB, bG, ab, bH, aC, bI, bJ, aD i
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var C, b0, b1, f, b2, b3, D, b4, b5, E, b6, aE, b7, aF, F, b8 i
	var aG, b9, ca, cb, cc, cd, aH, ce, cf, ac, cg, ch, ci, g, cj, aI i
	var aJ, ad, l, ae, o, aK, aL, aM, aN, G, K, aO, aP, ck, aQ, aR i
	var af, n, ag, q, aS, aT, aU, aV, L, N, aW, aX, cl, cm, cn, aY i
	var co, ah, cp, cq, cr, cs, ct, cu, cv, aZ, cw, cx, a0, cy, O, ai i
	var aj, a1, a2, cz, a3, cA, cB, cC, cD, cE, cF, a4, cG, cH, ak, cI i
	var cJ, cK, a5, cL, cM, r, cN, a6, cO, cP, cQ, al, cR, cS, cT, cU i
	var cV, cW, cX, cY, am, cZ, c0, c1, c2, c3, c4, c5, c6, s, c7, c8 i
	var P, an, ao, a7, a8, c9, a9, da, db, dc, ba, dd, de, ap, df, aq i
	var dg, dh, bb, di, dj, dk, bc, dl, dm, dn, do, dp, dq, dr, ds, dt i
	var du i
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, bd, dH, dI, dJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bk, bm, bo, br, bt, bv, bK, bL, bP, bU, bY, b6, cL, cU, cX
	_, _, _, _, _ = dl, dm, do, dq, dt
	be = m.G0
	c = be - 1504
	m.G0 = c
	t = Fn52838(m, c+588, 3, 11977)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150376
	w = t + 4
	bg = Fn9639(m, w, 1537399, 25)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bk = Fn8121(m, w, (bi-bj)>>2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	bm = Fn9639(m, w, 1542108, 7)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	bo = Fn8123(m, w, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	bt = Fn59015(m, t)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = base.B2i32(l4 == x)
	if l4 == x {
		e = l1
		goto p
	}
	bw = Fn27255(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	e = bw
p:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6224, 4)))
	Q = *I(p.Add(a, v(u(e))+v(k[46])))
	d = Fn15634(m, c+588, Q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	bA = base.AtomicLoad32_8u(m, e, i(9081))
	ar = 228328
	as = 61366
	bB = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))))
	if bC != 1 {
		goto q
	}
	at = 0
	*I(p.Add(a, v(u(d))+72)) = at
	*B(p.Add(a, v(u(d))+76)) = b(at)
	bD = *I(p.Add(a, v(u(d))+60))
	Fn9058(m, bD)
	a = m.M
q:
	y = 0
	*B(p.Add(a, v(u(d))+76)) = b(y)
	*I(p.Add(a, v(u(d))+72)) = y
	*I(p.Add(a, v(u(d))+64)) = y
	*I(p.Add(a, v(u(d))+60)) = 9359917
	*I(p.Add(a, v(u(d))+68)) = bB
	R = Fn9478(m, ar)
	a = m.M
	if R == y {
		goto r
	}
	au = 95
	if u(R) < u(au) {
		goto s
	}
	T = au
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = T
	V = ar
	W = T
	z = d + 100
u:
	if W == 0 {
		goto v
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(av)
	aw = 1
	if av != 0 {
		V = V + aw
		W = W + -1
		z = z + aw
		goto u
	}
h:
	X = Fn9478(m, as)
	a = m.M
	if X == 0 {
		goto w
	}
	ay = 255
	if u(X) < u(ay) {
		goto x
	}
	Y = ay
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = Y
	Z = Y
	aa = as
	A = d + 564
z:
	if Z == 0 {
		goto A
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(az)
	aA = 1
	if az != 0 {
		Z = Z + -1
		aa = aa + aA
		A = A + aA
		goto z
	}
i:
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 853, 1))) = b(bG)
	*I(p.Add(a, v(u(d))+824)) = 2147483647
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4)))
	if ab == 0 {
		goto j
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4260, 4)))
	if bH != d {
		goto j
	}
	aC = 1
	base.AtomicStore32_8(m, ab, i(9081), aC)
	bI = *I(p.Add(a, v(u(d))+872))
	base.AtomicStore32_8(m, bI, i(9082), aC)
j:
	base.AtomicStore32_8(m, e, i(9081), bA)
	bJ = *I(p.Add(a, v(u(e))+v(k[46])))
	if d == bJ {
		goto B
	}
	aD = e + 3240
	bK = Fn9546(m, aD)
	a = m.M
	*I(p.Add(a, v(u(e))+v(k[46]))) = d
	bL = Fn9550(m, aD)
	a = m.M
B:
	bM = 0
	dw = *J(p.Add(a, k[47]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 8))) = dw
	dx = *J(p.Add(a, k[48]))
	*J(p.Add(a, v(u(c))+8)) = dx
	dy = *J(p.Add(a, k[49]))
	*J(p.Add(a, u(c))) = dy
	bN = Fn55497(m, e, c, l4, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto C
	}
	bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
C:
	bQ = 0
	bR = i(*B(p.Add(a, k[50])))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(bR)
	dz = *J(p.Add(a, k[51]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = dz
	dA = *J(p.Add(a, k[52]))
	*J(p.Add(a, v(u(c))+8)) = dA
	dB = *J(p.Add(a, k[53]))
	*J(p.Add(a, u(c))) = dB
	bS = Fn55497(m, e, c, l4, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto D
	}
	bU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
D:
	if l4 == x {
		goto k
	}
	bV = 0
	dC = *J(p.Add(a, k[54]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 8))) = dC
	dD = *J(p.Add(a, k[55]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = dD
	dE = *J(p.Add(a, k[56]))
	*J(p.Add(a, v(u(c))+8)) = dE
	dF = *J(p.Add(a, k[57]))
	*J(p.Add(a, u(c))) = dF
	bW = Fn55497(m, e, c, l4, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto k
	}
	bY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
k:
	bZ = *I(p.Add(a, u(l2)))
	C = bZ
E:
	b0 = *I(p.Add(a, u(l3)))
	if C == b0 {
		goto l
	}
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if b1 != 0 {
		goto l
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 84, 4)))
	D = m.T0[b3].(func(*base.Module, i) i)(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	b6 = base.B2i32(E < 0)
	if E < 0 {
		goto F
	}
	aE = D
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4))) = aE
	b7 = *I(p.Add(a, v(u(D))+4))
	if E < 0 {
		goto H
	}
	aF = E
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1472, 4))) = aF
	F = Fn26321(m, e, c+1468, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if F == 0 {
		goto J
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if aG != 0 {
		goto K
	}
J:
	Fn26325(m, e, F)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
b:
	db = *I(p.Add(a, u(f)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db+-48)), 0, 4)))
	ba = f + dc
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 20, 4)))
	ap = m.T0[de].(func(*base.Module, i) i)(m, ba)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aq = 0
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 11, 1))))
	if dh < aq {
		goto L
	}
	bb = ap
M:
	di = Fn55508(m, l0, e, aq, aq, bb, l4)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto d
	}
l:
	dk = *I(p.Add(a, v(u(e))+v(k[46])))
	if Q == dk {
		goto N
	}
	bc = e + 3240
	dl = Fn9546(m, bc)
	a = m.M
	*I(p.Add(a, v(u(e))+v(k[46]))) = Q
	dm = Fn9550(m, bc)
	a = m.M
N:
	*I(p.Add(a, v(u(e))+v(k[58]))) = by
	if l4 == x {
		goto O
	}
	Fn27256(m, e)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
O:
	do = Fn15630(m, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.G0 = c + 1504
	return
c:
	return
e:
	bq = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn59015(m, t)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto c
a:
	ds = i(m.ExcTag)
	dJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = Fn15630(m, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(dJ)
		m.ExcPending = 1
	}
	goto c
r:
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = ax
	*B(p.Add(a, v(u(d))+100)) = b(ax)
	goto h
s:
	T = R
	goto t
v:
	bE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bE)
	goto h
w:
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = aB
	*B(p.Add(a, v(u(d))+564)) = b(aB)
	goto i
x:
	Y = X
	goto y
A:
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bF)
	goto i
d:
	C = C + 4
	goto E
m:
	dq = Fn52847(m, c+1468)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto d
F:
	aE = b5
	goto G
H:
	aF = b7
	goto I
K:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	Fn26325(m, e, F)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 12 {
		goto b
	}
	cc = *I(p.Add(a, u(f)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc+-48)), 0, 4)))
	aH = f + cd
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 20, 4)))
	ac = m.T0[cf].(func(*base.Module, i) i)(m, aH)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
	if ci < 0 {
		goto P
	}
	g = ac
Q:
	cj = Fn9471(m, g, 305464)
	a = m.M
	if cj == 0 {
		goto d
	}
	aI = 1089357
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aJ != 0 {
		goto R
	}
	aO = aI
	aP = 0
S:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if aP-ck == 0 {
		goto d
	}
	aQ = 545277
	aR = i(*B(p.Add(a, u(g))))
	if aR != 0 {
		goto T
	}
	aW = aQ
	aX = 0
U:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if aX-cl == 0 {
		goto d
	}
	cm = *I(p.Add(a, u(f)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 72, 4)))
	aY = m.T0[cn].(func(*base.Module, i) i)(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1500, 4))) = -1
	ah = Fn11138(m, c+1468, 459957)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn46405(m, aY, ah, c+1500)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto V
	}
	cv = *I(p.Add(a, v(u(c))+1500))
	aZ = -1
	cw = i(*S(p.Add(a, v(u(c))+1479)))
	if aZ < cw {
		goto W
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn9058(m, cx)
	a = m.M
W:
	if cq|base.B2i32(cv == aZ) != 0 {
		goto b
	}
	a0 = *I(p.Add(a, v(u(c))+1500))
	if u(a0+50800016) < 50800000 {
		goto X
	}
	cy = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if O == cy {
		goto n
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	aj = *I(p.Add(a, u(O)))
	if ai != aj {
		goto Y
	}
	a3 = 0
Z:
	if a3 == 0 {
		goto n
	}
X:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if cA != 0 {
		goto d
	}
	cB = *I(p.Add(a, u(f)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 108, 4)))
	cD = m.T0[cC].(func(*base.Module, i) i)(m, f)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 16, 4)))
	ak = m.T0[cH].(func(*base.Module, i) i)(m, a4+4)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))))
	if cK < 0 {
		goto aa
	}
	a5 = ak
ab:
	cL = Fn55449(m, 11162352, a5)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+1500))
	*I(p.Add(a, v(u(c))+1468)) = r
	if 50799999 < u(r+50800016) {
		a6 = r
		goto ac
	}
	cN = base.I32_rem_u_s(-17-r, i(127))
	a6 = cN + 1
ac:
	bd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1480)), 0, 8))) = bd
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1488)), 0, 8))) = bd
	cO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1496)), 0, 4))) = cO
	cP = 1
	*H(p.Add(a, v(u(c))+1476)) = h(cP)
	*I(p.Add(a, v(u(c))+1472)) = a6
	cQ = *I(p.Add(a, base.MemoryEA(m, 0, 18514344, 4)))
	al = Fn58700(m, c+1468, r, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1488)) = al
	cS = Fn57620(m, al)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto o
	}
	if cS == 0 {
		goto m
	}
	cU = Fn55449(m, 11162352, al)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto o
	}
	goto m
P:
	g = ch
	goto Q
R:
	ad = g + 1
	l = aI
	ae = 3
	o = aJ
ad:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if o&255 != aK {
		G = l
		K = o
		goto f
	}
	if aK == 0 {
		G = l
		K = o
		goto f
	}
	if ae == 0 {
		G = l
		K = o
		goto f
	}
	aL = 1
	aM = l + aL
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aN != 0 {
		ad = ad + aL
		l = aM
		ae = ae + -1
		o = aN
		goto ad
	}
	G = aM
	K = 0
f:
	aO = G
	aP = K & 255
	goto S
T:
	af = g + 1
	n = aQ
	ag = 6
	q = aR
ae:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if q&255 != aS {
		L = n
		N = q
		goto g
	}
	if aS == 0 {
		L = n
		N = q
		goto g
	}
	if ag == 0 {
		L = n
		N = q
		goto g
	}
	aT = 1
	aU = n + aT
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aV != 0 {
		af = af + aT
		n = aU
		ag = ag + -1
		q = aV
		goto ae
	}
	L = aU
	N = 0
g:
	aW = L
	aX = N & 255
	goto U
V:
	cs = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1479, 1))))
	if -1 < ct {
		goto af
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn9058(m, cu)
	a = m.M
af:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
n:
	*I(p.Add(a, v(u(c))+1464)) = 0
	am = Fn11138(m, c+1468, 140802)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn46405(m, aY, am, c+1464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto ag
	}
	c5 = i(*S(p.Add(a, v(u(c))+1479)))
	if -1 < c5 {
		goto ah
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn9058(m, c6)
	a = m.M
ah:
	if c0 != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+1500))
	if u(s+50800016) < 50800000 {
		goto b
	}
	if s == 0 {
		goto b
	}
	c7 = *I(p.Add(a, v(u(c))+1464))
	if c7&2048 != 0 {
		goto b
	}
	c8 = 0
	P = *I(p.Add(a, k[59]))
	if P == c8 {
		goto ai
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	ao = *I(p.Add(a, u(P)))
	if an != ao {
		goto aj
	}
	a9 = 0
ak:
	if a9 != 0 {
		goto b
	}
ai:
	if u(s+51200015) < 399999 {
		goto b
	}
	da = *I(p.Add(a, k[60]))
	if s != da {
		goto d
	}
	goto b
Y:
	a1 = Fn9494(m, aj, a0, (ai-aj)>>2)
	a = m.M
	if a1 != 0 {
		goto al
	}
	a2 = ai
am:
	cz = *I(p.Add(a, v(u(O))+4))
	a3 = base.B2i32(a2 != cz)
	goto Z
al:
	a2 = a1
	goto am
aa:
	a5 = cJ
	goto ab
o:
	cW = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn52847(m, c+1468)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto a
ag:
	c2 = i(m.ExcTag)
	dI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1479, 1))))
	if -1 < c3 {
		goto an
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn9058(m, c4)
	a = m.M
an:
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dI)
		m.ExcPending = 1
	}
	goto a
aj:
	a7 = Fn9494(m, ao, s, (an-ao)>>2)
	a = m.M
	if a7 != 0 {
		goto ao
	}
	a8 = an
ap:
	c9 = *I(p.Add(a, v(u(P))+4))
	a9 = base.B2i32(a8 != c9)
	goto ak
ao:
	a8 = a7
	goto ap
L:
	bb = dg
	goto M
}
func Fn56201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, aj, b, d, H, s, K, ak, L, t, w, x, y, N, al, am i
	var O, an, P, ao, ap, aq, Q, ar, as, at, k, au, l, av, aw, ax i
	var ay, az, aA, aB, aC, aD, R, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, T, aS, h, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, z, a2, a3, a4, a5, a6, e, U, A, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, V, bh, bi, bj, bk, bl, bm, bn, bo, W, bp, bq i
	var C, br, X, Y, f, bs, Z, D, aa, bt, bu, ab, bv, bw, E, bx i
	var by, bz, ac, bA, bB, bC, bD, ad, n, bE, ae, af, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ag, bS, bT, bU, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, b4, ah, b5, b6, b7, b8, c, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, cv, ai, cw, cx, cy, cz, o, cA, q, cB, r i
	var F, cC, cD, cE, cF, cG, cH, cI, g, cJ, cK, cL, cM j
	_, _ = bE, bL
	G = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	if l3 != 0 {
		goto l
	}
	H = 0
	t = G
	w = H
	x = H
g:
	y = 1
	N = Fn56202(m, l0, l1, l2, l3, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l3 == 0 {
		r = y
		goto d
	}
	if N != 0 {
		r = y
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if am == 0 {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	P = *I(p.Add(a, v(u(O))+4))
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l5
	*I(p.Add(a, v(u(b))+48)) = l4
	*I(p.Add(a, v(u(b))+24)) = l2
	ao = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+40)) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	*I(p.Add(a, v(u(b))+28)) = ap
	*J(p.Add(a, u(b))) = F
	*I(p.Add(a, v(u(b))+36)) = P
	*I(p.Add(a, v(u(b))+32)) = an
	*I(p.Add(a, v(u(b))+44)) = l1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if aq != 0 {
		goto n
	}
	Q = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = Q
	ar = Fn56337(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto p
	}
	o = *I(p.Add(a, v(u(b))+12))
	if o == 0 {
		goto q
	}
	*I(p.Add(a, v(u(b))+16)) = o
	cA = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, o, cA-o)
	a = m.M
q:
	q = *I(p.Add(a, u(b)))
	if q == 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+4)) = q
	cB = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, cB-q)
	a = m.M
r:
	if ar != 0 {
		r = y
		goto d
	}
b:
	r = N
d:
	m.G0 = b + 80
	return r
l:
	s = 0
	if d == s {
		t = G
		w = s
		x = s
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	t = base.B2i32(K != ak)
	w = i(u(L&512) >> 9)
	x = i(u(L&8192) >> 13)
	goto g
a:
	return 0
m:
	cD = *J(p.Add(a, v(u(l2))+72))
	if cD&-1057730421325825 == 0 {
		goto s
	}
	if d != 0 {
		goto t
	}
s:
	Fn54169(m, l5, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn54139(m, l5, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 232, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto u
	}
	aC = *I(p.Add(a, u(l5)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 36, 4)))
	R = m.T0[aD].(func(*base.Module, i) i)(m, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 344, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if l5 != aK {
		goto b
	}
u:
	Fn54143(m, l2, l5, l4, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 132, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto b
	}
	aQ = *I(p.Add(a, u(l4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 192, 4)))
	T = m.T0[aR].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto h
	}
	h = Fn11138(m, b, 307376)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto h
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, T, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto v
	}
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < cx {
		goto w
	}
	cy = *I(p.Add(a, u(h)))
	Fn9058(m, cy)
	a = m.M
w:
	if aW == 0 {
		goto b
	}
	Fn54138(m, l5, l4)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
n:
	Q = P + 288
	goto o
p:
	at = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9018(m, k, au-k)
	a = m.M
x:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto y
	}
	*I(p.Add(a, v(u(b))+4)) = l
	av = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, av-l)
	a = m.M
y:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
t:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if a1 != z {
		e = z
		goto i
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 49, 1))))
	if a4&4 != 0 {
		e = z
		goto i
	}
	Fn56204(m, l2, l4, l5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(d))+72))
	e = a6
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if U&256 != 0 {
		goto e
	}
	if t == 0 {
		goto z
	}
	A = *I(p.Add(a, v(u(e))+36))
	if A != 0 {
		goto A
	}
	g = 2
c:
	Fn54164(m, l5, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*J(p.Add(a, v(u(e))+40)) = g
	Fn54159(m, g, l5, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	Fn54121(m, l5, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = m.G1
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+384)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 308, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, l5)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 100, 4)))
	cJ = m.T0[b6].(func(*base.Module, i) j)(m, ah+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(e))+20))
	c = Fn9646(m, b, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn54122(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto f
	}
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if cb < 0 {
		goto B
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = cc
	cK = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = cK
C:
	Fn54123(m, bZ, cJ, b+64, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto D
	}
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < cp {
		goto E
	}
	cq = *I(p.Add(a, v(u(b))+64))
	cr = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
E:
	cs = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < cs {
		goto e
	}
	ct = *I(p.Add(a, u(c)))
	cu = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ct, cu&2147483647)
	a = m.M
e:
	cv = *I(p.Add(a, v(u(d))+68))
	ai = *I(p.Add(a, v(u(d))+72))
	if cv != ai {
		goto b
	}
	Fn56207(m, ai, l4, l5)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
v:
	aY = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aZ {
		goto F
	}
	a0 = *I(p.Add(a, u(h)))
	Fn9058(m, a0)
	a = m.M
F:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
z:
	if w == 0 {
		goto j
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+-148)), 0, 4)))
	W = l5 + bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 112, 4)))
	C = m.T0[bq].(func(*base.Module, i) i)(m, W)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if X == Y {
		goto G
	}
	f = X
H:
	bs = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if D != 0 {
		goto I
	}
	aa = bs
J:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-48)), 0, 4)))
	ab = aa + bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 20, 4)))
	E = m.T0[bw].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if bz < 0 {
		goto K
	}
	ac = E
L:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 32, 4)))
	bC = m.T0[bB].(func(*base.Module, i, i, i) i)(m, Z, ac, 967292)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto j
	}
	ad = f + 4
	n = *I(p.Add(a, v(u(C))+4))
	bE = base.B2i32(f == n)
	if f == n {
		goto M
	}
	ae = ad
N:
	if f == n {
		goto O
	}
	af = ad
P:
	if af != Y {
		f = ae
		goto H
	}
G:
	bF = Fn56205(m, l5, 967292, 8, 9)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, u(l5)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 296, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, l5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn56206(m, bJ, bF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
j:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 304, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 100, 4)))
	cI = m.T0[bT].(func(*base.Module, i) j)(m, ag+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = cI
	goto c
A:
	if U&128 != 0 {
		goto k
	}
	if 4294567296 < u(A+50800016) {
		goto k
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if A != a7 {
		cF = *J(p.Add(a, v(u(e))+40))
		g = cF
		goto c
	}
k:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 232, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, l5)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto Q
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 304, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 100, 4)))
	cG = m.T0[bi].(func(*base.Module, i) j)(m, V+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = cG
	goto c
Q:
	bk = *I(p.Add(a, u(l5)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 148, 4)))
	cH = m.T0[bl].(func(*base.Module, i) j)(m, l5)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = cH
	goto c
I:
	aa = D + 32
	goto J
K:
	ac = by
	goto L
M:
	ae = f
	goto N
O:
	af = n
	goto P
f:
	cl = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < cm {
		goto R
	}
	cn = *I(p.Add(a, u(c)))
	co = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cn, co&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
B:
	cd = *I(p.Add(a, u(c)))
	ce = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, b+64, cd, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto f
	}
	goto C
D:
	ch = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < ci {
		goto S
	}
	cj = *I(p.Add(a, v(u(b))+64))
	ck = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto f
}
func Fn57614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
	a := m.M
	var aN, b, F, V, aO, aP, aQ, g, x, aR, W, aS, aT, aU, y, G i
	var X, aV, aW, Y, aX, h, aY, Z, H, aZ, aa, ab, K, ac, ad, ae i
	var a0, n, a1, a2, a3, af, a4, a5, L, ag, a6, a7, ah, r, l, a8 i
	var a9, ba, ai, aj, ak, N, bb, z, c, e, o, s, k, O, al, am i
	var an, A, ao, ap, aq, bc, bd, be, q, C, t, w, bf, ar, D, bg i
	var as, bh, at, au, av, bi, bj, aw, bk, bl, ax, ay, az, f, bm, aA i
	var bn, bo, bp, aB, P, bq, br, bs, bt, bu, aC, Q, R, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var aD, aE, aF, aG, bO, aH, bP, bQ, bR, bS, aI, E, bT, T, bU, bV i
	var aJ, bW, bX, bY, bZ, b0, b1, b2, b3, b4, U i
	var aK, aL, b5, b6, b7, aM, b8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bt, bv, bx, bz, bB, bD, bF, bH, bK, bM, bU, bW, bY, b1, b3
	aN = m.G0
	b = aN - 240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = l2
	base.MemoryCopy(m, b+192, l0, i(40))
	F = 0
	if l6 != 0 {
		g = F
		goto g
	}
	V = 0
	aO = i(*B(p.Add(a, v(u(b))+200)))
	if aO&255 == V {
		g = V
		goto g
	}
	aP = Fn57591(m, b+192, b+236, b+232)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = aP
g:
	x = b + 204
	if l6 != 0 {
		goto o
	}
	aR = *I(p.Add(a, v(u(b))+204))
	if aR == 0 {
		goto h
	}
o:
	W = *I(p.Add(a, v(u(b))+196))
	if W&2 == 0 {
		goto h
	}
	if W&16 != 0 {
		goto p
	}
	if l6 != 0 {
		y = l6
		goto q
	}
	aS = *I(p.Add(a, v(u(b))+232))
	aT = Fn57592(m, b+192, b+236, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = aT
q:
	if g == 0 {
		c = y
		e = F
		goto d
	}
	G = 0
	base.AtomicStore32_8(m, g, i(72), G)
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if u(g) < u(aV) {
		goto r
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(g) <= u(aW+-76) {
		c = y
		e = G
		goto d
	}
r:
	Fn9058(m, g)
	a = m.M
	c = y
	e = G
d:
	o = *I(p.Add(a, v(u(b))+232))
	*I(p.Add(a, v(u(b))+184)) = o
	*J(p.Add(a, v(u(b))+176)) = l4
	*I(p.Add(a, v(u(b))+168)) = o
	s = *I(p.Add(a, v(u(b))+236))
	*I(p.Add(a, v(u(b))+164)) = s
	*I(p.Add(a, v(u(b))+160)) = l1
	k = b + 12
	O = 0
	al = s
	am = 10
	an = o
	aK = l4
s:
	A = b + 160
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	ao = *I(p.Add(a, v(u(A))+8))
	ap = *I(p.Add(a, v(u(A))+4))
	aq = *I(p.Add(a, u(A)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+192)), 4, 1))))
	if bc&1 == 0 {
		goto t
	}
	bd = Fn9102(m, aq, ap, ao, aL)
	a = m.M
	q = bd
u:
	if q < 0 {
		aG = O
		goto i
	}
	C = q + O
	if C != o {
		goto v
	}
	t = 10
	if l4 == 0 {
		f = t
		goto b
	}
	w = *I(p.Add(a, v(u(b))+196))
	bf = i(*B(p.Add(a, v(u(b))+200)))
	if bf != 0 {
		goto w
	}
	if w&1 == 0 {
		f = t
		goto b
	}
w:
	if w&512 == 0 {
		goto x
	}
	if v(l4) < 2048 {
		f = t
		goto b
	}
	if w&16 == 0 {
		f = t
		goto b
	}
	if l3 == 0 {
		f = t
		goto b
	}
	ar = l3
	D = s
y:
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 1))))
	if -1 < bg {
		goto z
	}
	as = Fn57673(m, x, D)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if as != 10 {
		f = as
		goto b
	}
z:
	at = ar + -512
	if at != 0 {
		ar = at
		D = D + 512
		goto y
	}
	f = 10
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = f
	if c == 0 {
		goto j
	}
	bm = 0
	base.AtomicStore32_8(m, c, i(72), bm)
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if u(c) < u(bn) {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if u(c) <= u(bo+-76) {
		goto j
	}
A:
	Fn9058(m, c)
	a = m.M
j:
	if e == 0 {
		U = l3
		goto k
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-bp)
	a = m.M
	U = l3
k:
	m.G0 = b + 240
	return U
a:
	return 0
h:
	c = g
	e = F
	goto d
p:
	if g != 0 {
		goto B
	}
	Y = 0
	if v(l4) < 2048 {
		c = Y
		e = Y
		goto d
	}
	aX = 0
	h = *I(p.Add(a, v(u(b))+232))
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(h) <= u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(aY), d(1.3)))+-512) {
		goto C
	}
	Z = 0
	H = Fn9055(m, h+512)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if H == 0 {
		l = Z
		goto l
	}
	*I(p.Add(a, v(u(b))+8)) = H + 1
	*I(p.Add(a, v(u(b))+160)) = h + 511
	aa = b + 8
	ab = b + 160
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if u(K) < u(h) {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ad = (ac + 511) & -512
	ae = ad - ac
	if u(K-h) < u(ae) {
		goto m
	}
	*I(p.Add(a, u(aa))) = ad
	*I(p.Add(a, u(ab))) = K - ae
m:
	ah = 0
	r = *I(p.Add(a, v(u(b))+8))
	if r == ah {
		l = ah
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4))) = r - H
	l = r
l:
	a8 = *I(p.Add(a, v(u(b))+236))
	a9 = Fn57671(m, x, a8, h, l)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto D
	}
	ai = l
	aj = Z
	ak = l
E:
	*I(p.Add(a, v(u(b))+236)) = ai
	c = aj
	e = ak
	goto d
e:
	c = 0
	e = z
	goto d
D:
	N = 0
	if l == N {
		z = N
		goto e
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	Fn9058(m, l-bb)
	a = m.M
	z = N
	goto e
C:
	n = Fn57580(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = h
	a2 = *I(p.Add(a, v(u(b))+236))
	a3 = *I(p.Add(a, u(n)))
	af = (a3 + 511) & -512
	a4 = Fn57671(m, x, a2, h, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		ai = af
		aj = n
		ak = aX
		goto E
	}
	L = 0
	base.AtomicStore32_8(m, n, i(72), L)
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if u(n) < u(a6) {
		goto F
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if u(n) <= u(a7+-76) {
		z = L
		goto e
	}
F:
	Fn9058(m, n)
	a = m.M
	z = L
	goto e
B:
	Fn58989(m, 204340, 515009, 4890)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if c == 0 {
		goto n
	}
	bO = 0
	base.AtomicStore32_8(m, c, i(72), bO)
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if u(c) < u(bP) {
		goto G
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if u(c) <= u(bQ+-76) {
		goto n
	}
G:
	Fn9058(m, c)
	a = m.M
n:
	if e == 0 {
		goto H
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-bR)
	a = m.M
H:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if bS == 105 {
		goto I
	}
	*I(p.Add(a, u(l5))) = 100
I:
	aI = *I(p.Add(a, v(u(b))+196))
	if aI&32 != 0 {
		goto J
	}
	E = Fn52838(m, b+8, 2, 12638)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150336
	T = E + 4
	bU = Fn9639(m, T, 1514254, 19)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto f
	}
	if aI&1 != 0 {
		goto K
	}
	aJ = 347358
L:
	bW = Fn9639(m, T, aJ, 7)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto f
	}
	bY = Fn9639(m, T, 1328076, 21)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto f
	}
	b3 = Fn59015(m, E)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
J:
	U = aG
	goto k
M:
	aG = C
	goto i
t:
	be = Fn9103(m, aq, ap, ao, aL)
	a = m.M
	q = be
	goto u
v:
	aB = *I(p.Add(a, v(u(b))+196))
	if aB&32 != 0 {
		goto N
	}
	P = Fn52838(m, b+8, 2, 12637)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 11150336
	br = Fn8123(m, k, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = Fn9639(m, k, 1518052, 24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	aC = aB & 1
	if aC != 0 {
		goto O
	}
	Q = 293526
P:
	if aC != 0 {
		goto Q
	}
	R = 7
R:
	bv = Fn9639(m, k, Q, R)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	bx = Fn9639(m, k, 1510105, 7)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	bz = Fn8121(m, k, C)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	bB = Fn9639(m, k, 1513715, 7)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	bD = Fn9639(m, k, Q, R)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	bF = Fn9639(m, k, 346587, 10)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bH = Fn9639(m, k, 1157285, 25)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	bM = Fn59015(m, P)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
N:
	aD = an - q
	*I(p.Add(a, v(u(b))+168)) = aD
	aE = al + q
	*I(p.Add(a, v(u(b))+164)) = aE
	aM = aK + base.I64_extend_i32_u(q)
	*J(p.Add(a, v(u(b))+176)) = aM
	aF = am + -1
	if aF != 0 {
		O = C
		al = aE
		am = aF
		an = aD
		aK = aM
		goto s
	}
	goto M
x:
	if w&1 == 0 {
		goto S
	}
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(b+212)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = b5
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = b6
	au = 0
	av = Fn57674(m, b+8, b+192, s, l3, au, au)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if av != 10 {
		f = av
		goto b
	}
	bj = *I(p.Add(a, v(u(b))+196))
	aw = 0
	bk = Fn59062(m, i(u(bj&4)>>2), s, aw, aw)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = bk
	goto b
S:
	ax = 10
	if w&256 != 0 {
		goto T
	}
	ay = ax
U:
	if o == l3 {
		goto V
	}
	az = ay
W:
	f = az
	goto b
T:
	ay = 102
	goto U
V:
	az = ax
	goto W
c:
	bJ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bK = Fn59015(m, P)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
O:
	Q = 492509
	goto P
Q:
	R = 4
	goto R
f:
	b0 = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = Fn59015(m, E)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
K:
	aJ = 354649
	goto L
}
func Fn57704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, by, d, bz, ad, bA, bB, o, bC, c, bD, bE, ae, f, L, bF i
	var bG, af, bH, bI, ag, bJ, ah, N, bK, bL, r, bM, ai, aj, ak, al i
	var am, an, ao, ap, aq, s, O, ar, bN, as, at, au, bO, bP, P, av i
	var aw, ax, bQ, bR, ay, bS, bT, bU, az, bV, aA, bW, aB, bX, aC, bY i
	var bZ, b0, aD, aE, t, Q, q, aF, b1, b2, b3, aG, b4, aH, b5, R i
	var b6, b7, b8, T, aI, aJ, aK, aL, aM, aN, aO, g, aP, w, b9, l i
	var aQ, aR, U, e, ca, aS, V, W, aT, aU, cb, cc, X, Y, cd, aV i
	var Z, x, ce, cf, cg, aW, ch, y, ci, aX, aY, cj, aZ, a0, ck, cl i
	var a1, a2, cm, cn, co, cp, cq, a3, z, a4, a5, cr, cs, aa, ct, a6 i
	var cu, cv, a7, cw, a8, a9, ba, A, C, cx, n, bb, bc, bd, cy, cz i
	var ab, cA, be, cB, bf, bg, cC, bh, cD, cE, bi, bj, bk, bl, cF, cG i
	var cH, cI, cJ, ac, D, bm, bn, bo, E, bp, bq, br, cK, cL, cM, cN i
	var F, bs, bt, bu, G, bv, bw, bx, cO, cP, cQ, cR i
	var cS j
	_, _, _ = ci, cL, cP
	K = 0
	by = m.G0
	d = by - 496
	m.G0 = d
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ad = l3 + 8
	bA = *I(p.Add(a, v(u(l3))+4))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ad+bA<<2)), 0, 4)))
	o = bz&1073741823 + bB&268435455
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = (K - bC) & l0
	if c == K {
		goto c
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 45, 1))))
	ae = bD<<8 | bE
	if ae == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = 1298
	*I(p.Add(a, v(u(d))+68)) = 507245
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))) = 100
	*I(p.Add(a, v(u(d))+76)) = 0
	cS = *J(p.Add(a, v(u(d))+68))
	*J(p.Add(a, v(u(d))+56)) = cS
	f = c + ae
	L = Fn59087(m, f, l1, d+80, -1, d+56, d+76)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	af = bG & 1073741823
	bH = *I(p.Add(a, v(u(L))+4))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(L+8+bH<<2)), 0, 4)))
	if u(o) <= u(af+bI&268435455) {
		goto k
	}
	ag = *I(p.Add(a, v(u(d))+76))
	if ag == 0 {
		goto c
	}
	Fn57697(m, ag)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
c:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	N = ah & 255
	bK = i(*B(p.Add(a, v(u(c))+40)))
	bL = i(*B(p.Add(a, v(u(c))+41)))
	r = bK<<8 | bL
	bM = *I(p.Add(a, k[44]))
	if -1 < ah {
		goto l
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	ak = ai
	al = r + i(u(N<<8&32512|ai)>>1) + -120
	am = -132
m:
	an = 0
	ao = am + bM
	ap = ao - al
	if u(ao) < u(ap) {
		goto n
	}
	aq = ap
o:
	if u(aq) < u(o) {
		P = an
		goto p
	}
	if r != 0 {
		goto q
	}
	s = 0
r:
	if s != 0 {
		goto s
	}
	O = 0
t:
	ar = 8
	bN = O<<(uint(ar)%32) | i(u(O&65280)>>(uint(ar)%32))
	*H(p.Add(a, v(u(c))+40)) = h(bN)
	as = 8
	at = N<<(uint(as)%32)&32512 | ak&255
	*I(p.Add(a, base.MemoryEA(m, v(u(d+492)), 0, 4))) = at
	au = at + 1
	*B(p.Add(a, v(u(c))+43)) = b(au)
	bO = i(*S(p.Add(a, v(u(c))+42)))
	bP = i(u(bO&32768|au) >> (uint(as) % 32))
	*B(p.Add(a, v(u(c))+42)) = b(bP)
	P = s
p:
	if P != 0 {
		R = P
		goto d
	}
	ac = K
e:
	m.G0 = d + 496
	return ac
u:
	F = *I(p.Add(a, v(u(C))+34))
	bs = 24
	bt = 65280
	bu = 8
	G = *I(p.Add(a, v(u(C))+4))
	bv = 24
	bw = 65280
	bx = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = G<<(uint(bv)%32) | G&bw<<(uint(bx)%32) | (i(u(G)>>(uint(bx)%32))&bw | i(u(G)>>(uint(bv)%32)))
	*I(p.Add(a, v(u(d))+12)) = F<<(uint(bs)%32) | F&bt<<(uint(bu)%32) | (i(u(F)>>(uint(bu)%32))&bt | i(u(F)>>(uint(bs)%32)))
	*I(p.Add(a, u(d))) = n
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, v(u(d))+4)) = (A + -1) & e
	cO = *I(p.Add(a, k[39]))
	cP = Fn9386(m, cO, 1557723, d)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	D = *I(p.Add(a, v(u(w))+34))
	bm = 24
	bn = 65280
	bo = 8
	E = *I(p.Add(a, v(u(w))+4))
	bp = 24
	bq = 65280
	br = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = E<<(uint(bp)%32) | E&bq<<(uint(br)%32) | (i(u(E)>>(uint(br)%32))&bq | i(u(E)>>(uint(bp)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = D<<(uint(bm)%32) | D&bn<<(uint(bo)%32) | (i(u(D)>>(uint(bo)%32))&bn | i(u(D)>>(uint(bm)%32)))
	*I(p.Add(a, v(u(d))+32)) = l
	*I(p.Add(a, v(u(d))+40)) = l0
	*I(p.Add(a, v(u(d))+36)) = (g + -1) & l0
	cK = *I(p.Add(a, k[39]))
	cL = Fn9386(m, cK, 1557723, d+32)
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
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = *I(p.Add(a, v(u(l3))+4))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad+b6<<2)), 0, 4)))
	b8 = *I(p.Add(a, v(u(l3))+8))
	T = b8 & 1073741823
	aI = b7&268435455 + T
	if aI == 0 {
		goto w
	}
	base.MemoryCopy(m, R, l2-T, aI)
w:
	aJ = l0 + -2
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 2))))
	aL = 8
	aM = aK<<(uint(aL)%32) | i(u(aK)>>(uint(aL)%32))
	aN = aM & 65535
	aO = 0
	g = *I(p.Add(a, k[44]))
	aP = aO - g
	w = aP & l0
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 42, 1))))
	if b9 <= -1 {
		goto x
	}
	l = aN
f:
	if u(g) <= u(l) {
		goto v
	}
	if l != 0 {
		goto y
	}
	aQ = 0
z:
	aR = -1
	U = aQ & (g + aR)
	e = R + T
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(aP&e)), 42, 1))))
	if aR < ca {
		V = U
		goto A
	}
	if U != 0 {
		goto B
	}
	aS = 0
C:
	V = aS
A:
	W = -1
	aT = e + -2
	aU = 8
	cb = V<<(uint(aU)%32) | i(u(V&65280)>>(uint(aU)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))) = h(cb)
	cc = 0
	X = *I(p.Add(a, k[44]))
	Y = (X + W) & e
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u((cc-X)&l0)), 42, 1))))
	if W < cd {
		Z = Y
		goto D
	}
	if Y != 0 {
		goto E
	}
	aV = 0
F:
	Z = aV
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 1))) = b(Z)
	x = 8
	ce = i(u(Z) >> (uint(x) % 32))
	*B(p.Add(a, u(aJ))) = b(ce)
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	aW = cf<<(uint(x)%32) | cg + 1
	ch = aW<<(uint(x)%32) | i(u(aW&65280)>>(uint(x)%32))
	*H(p.Add(a, v(u(c))+54)) = h(ch)
	y = i(*S(p.Add(a, v(u(c))+42)))
	ci = base.B2i32(y < 0)
	if y < 0 {
		goto G
	}
	aX = -5
H:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4)))
	cj = i(u(aY) >> 5)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+aX)), 0, 1))) = b(cj)
	if y < 0 {
		goto I
	}
	aZ = -6
J:
	a0 = e + aZ
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	cl = ck & 240
	*B(p.Add(a, u(a0))) = b(cl)
	if y < 0 {
		goto K
	}
	a1 = -4
L:
	a2 = e + a1
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	cn = cm&7 | aY<<3
	*B(p.Add(a, u(a2))) = b(cn)
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	if co&16 != 0 {
		goto b
	}
	cp = i(*B(p.Add(a, v(u(c))+48)))
	cq = i(*B(p.Add(a, v(u(c))+49)))
	a3 = cp<<8 | cq
	if a3 != 0 {
		goto M
	}
	z = 0
N:
	if z != 0 {
		goto O
	}
	*I(p.Add(a, v(u(c))+50)) = 1280
b:
	bf = e - c
	bg = 8
	cC = bf<<(uint(bg)%32) | i(u(bf&65280)>>(uint(bg)%32))
	*H(p.Add(a, v(u(c))+48)) = h(cC)
	bh = Fn57705(m, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = i(*S(p.Add(a, v(u(c))+42)))
	if cE < 0 {
		goto P
	}
	bi = -6
Q:
	bj = bh + bi
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	bl = bk & 15
	cF = bl + 1 | bk&240
	*B(p.Add(a, u(bj))) = b(cF)
	if bl != 8 {
		goto R
	}
	cG = Fn57716(m, bh)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn57737(m, c, 0, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
R:
	if l4 == 0 {
		ac = e
		goto e
	}
	Fn57706(m, e, o, l0, l1, l4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ac = e
	goto e
k:
	av = -1
	aw = f + av
	ax = f + -2
	bQ = i(*S(p.Add(a, v(u(c))+42)))
	if av < bQ {
		goto S
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 1))))
	ay = 8
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-3)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4))) = i(u(bR<<(uint(ay)%32)|bS) >> 3)
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	az = (bT<<(uint(ay)%32) | bU) & 65535
	if az != 0 {
		goto T
	}
	t = 0
g:
	if t != 0 {
		goto U
	}
	Q = 0
V:
	q = 8
	aF = 65280
	b1 = Q<<(uint(q)%32) | i(u(Q&aF)>>(uint(q)%32))
	*H(p.Add(a, v(u(c))+44)) = h(b1)
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	aG = b2<<(uint(q)%32) | b3 - o
	b4 = aG<<(uint(q)%32) | i(u(aG&aF)>>(uint(q)%32))
	*H(p.Add(a, v(u(c))+46)) = h(b4)
	aH = *I(p.Add(a, v(u(d))+76))
	if aH == 0 {
		goto W
	}
	Fn57697(m, aH)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
W:
	R = f - af
	goto d
a:
	return 0
l:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	ak = aj
	al = r + i(u(aj<<1|N<<9)>>2) + -125
	am = -137
	goto m
n:
	aq = an
	goto o
q:
	s = c + r
	goto r
s:
	O = s + o - c
	goto t
S:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-5)), 0, 1))))
	aB = 8
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4))) = i(u(bW<<(uint(aB)%32)|bX) >> 3)
	aC = 0
	bY = *I(p.Add(a, k[44]))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	aD = (bZ<<(uint(aB)%32) | b0) & 65535
	if aD != 0 {
		goto X
	}
	aE = aC
Y:
	t = aE
	goto g
T:
	bV = 0
	aA = *I(p.Add(a, k[44]))
	t = (bV-aA)&f + (aA+-1)&(f+az)
	goto g
X:
	aE = (aC-bY)&f + aD
	goto Y
U:
	Q = t - c
	goto V
x:
	if aM&65535 == 0 {
		l = aO
		goto f
	}
	l = (g + -1) & (l0 + aN)
	goto f
y:
	aQ = w + l
	goto z
B:
	aS = U - (g+65535)&e
	goto C
E:
	aV = Y - (X+65535)&l0
	goto F
G:
	aX = -4
	goto H
I:
	aZ = -5
	goto J
K:
	a1 = -3
	goto L
O:
	if z != l0 {
		goto h
	}
	a4 = i(*H(p.Add(a, v(u(c))+50)))
	a5 = 8
	if (a4<<(uint(a5)%32)|i(u(a4)>>(uint(a5)%32)))&65535 == 1 {
		goto h
	}
	cr = 512
	*H(p.Add(a, v(u(c))+50)) = h(cr)
	cs = i(*B(p.Add(a, v(u(c))+52)))
	aa = 8
	ct = i(*B(p.Add(a, v(u(c))+53)))
	a6 = cs<<(uint(aa)%32) | ct + 1
	cu = a6<<(uint(aa)%32) | i(u(a6&65280)>>(uint(aa)%32))
	*H(p.Add(a, v(u(c))+52)) = h(cu)
	goto b
M:
	z = c + a3
	goto N
h:
	cv = i(*B(p.Add(a, u(aT))))
	a7 = -1
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+a7)), 0, 1))))
	a8 = cv<<8 | cw
	a9 = a8 & 65535
	ba = 0
	A = *I(p.Add(a, k[44]))
	C = (ba - A) & e
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if cx <= a7 {
		goto Z
	}
	n = a9
i:
	if u(A) <= u(n) {
		goto u
	}
	if n != 0 {
		goto aa
	}
	bb = 0
ab:
	if bb != z {
		goto j
	}
	bc = i(*H(p.Add(a, v(u(c))+50)))
	bd = 8
	if (bc<<(uint(bd)%32)|i(u(bc)>>(uint(bd)%32)))&65535 == 2 {
		goto j
	}
	cy = 256
	*H(p.Add(a, v(u(c))+50)) = h(cy)
	cz = i(*B(p.Add(a, v(u(c))+52)))
	ab = 8
	cA = i(*B(p.Add(a, v(u(c))+53)))
	be = cz<<(uint(ab)%32) | cA + 1
	cB = be<<(uint(ab)%32) | i(u(be&65280)>>(uint(ab)%32))
	*H(p.Add(a, v(u(c))+52)) = h(cB)
	goto b
Z:
	if a8&65535 == 0 {
		n = ba
		goto i
	}
	n = (A + -1) & (e + a9)
	goto i
j:
	*I(p.Add(a, v(u(c))+50)) = 1280
	goto b
aa:
	bb = C + n
	goto ab
P:
	bi = -5
	goto Q
}
func Fn59133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, U, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL j
	var V, h, aM, d, aN, aO, W, C, aP, aQ, X, aR, c, aS, T, aT i
	var o, aU, aV, Y, aW, aX, x, aY, aZ, Z, D, a0, a1, aa, E, ab i
	var a2, a3, a4, ac, a5, a6, ad, a7, a8, a9, ae, F, ba, bb, af, G i
	var bc, bd, e, ag, K, be, q, ah, bf, bg, bh, r, bi, ai, L, bj i
	var bk, aj, N, ak, bl, bm, bn, k, al, bo, am, bp, bq, br, bs, O i
	var bt, bu, an, P, ao, bv, bw, bx, by, s, ap, y, z, aq, l, Q i
	var ar, bz, bA, bB, bC, as, bD, bE, bF, t, at, n, g, au, bG, bH i
	var bI, A, R, bJ, bK, bL, bM, av, aw, bN, bO, bP, w, bQ, ax, bR i
	var bS, bT, ay, bU, bV, bW, az, f i
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	V = base.I32_wrap_i64(S)
	U = *J(p.Add(a, v(u(l0))+88))
	if V != 0 {
		goto w
	}
	h = base.I32_wrap_i64(U)
x:
	aM = *I(p.Add(a, v(u(l0))+16))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	aN = i(*B(p.Add(a, v(u(l0))+106)))
	if aN == 0 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = S
	aA = *J(p.Add(a, v(u(l0))+112))
	if aA != S {
		c = h
		goto g
	}
	aB = *J(p.Add(a, v(u(l0))+96))
	if base.I64_extend_i32_s(h) < aB {
		goto z
	}
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(aO)
d:
	ay = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ay)
	f = ay
b:
	return base.I32_extend8_s(f)
w:
	h = V
	goto x
A:
	Fn59135(m, l0, c, 0, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = i(*B(p.Add(a, v(u(l0))+106)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bW < 1 {
		goto B
	}
	az = 0
C:
	f = az
	goto b
D:
	if base.I64_extend_i32_s(c) <= U {
		goto A
	}
	goto d
e:
	f = 1
	goto b
c:
	f = 0
	goto b
g:
	aS = *I(p.Add(a, v(u(l0))+96))
	T = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 96, 4)))
	o = aS - aT
	if c <= o {
		goto E
	}
	aU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(aU)
	goto d
j:
	c = C
	goto g
y:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if aD < 0 {
		c = h
		goto g
	}
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(aR)
	goto c
z:
	W = 1
	C = h + W
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+h<<(uint(W)%32))), 0, 2))))
	if aP&64512 != 55296 {
		goto j
	}
	aC = *J(p.Add(a, v(u(l0))+24))
	if aC == base.I64_extend_i32_s(C) {
		goto j
	}
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+C<<1)), 0, 2))))
	if aQ&64512 == 56320 {
		goto F
	}
	X = C
G:
	c = X
	goto g
F:
	X = h + 2
	goto G
E:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 112, 4)))
	switch aV {
	case 0:
		goto H
	case 1, 5:
		goto I
	case 2:
		goto J
	case 3:
		goto D
	case 4:
		goto K
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 5
	goto c
J:
	t = c
k:
	at = 1
	n = t + at
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+t<<(uint(at)%32))), 0, 2))))
	if g&64512 != 55296 {
		goto L
	}
	aL = *J(p.Add(a, v(u(l0))+96))
	if aL == base.I64_extend_i32_s(n) {
		A = n
		R = g
		goto h
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+n<<1)), 0, 2))))
	if au&64512 != 56320 {
		A = n
		R = g
		goto h
	}
	A = t + 2
	R = g<<10 + au + -56613888
h:
	bJ = *I(p.Add(a, v(u(l0))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 124, 4)))
	bL = Fn60258(m, bK, R)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		w = A
		goto l
	}
	av = A
M:
	aw = 0
	Fn59135(m, l0, t, aw, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < bO {
		f = aw
		goto b
	}
	bP = i(*B(p.Add(a, v(u(l0))+106)))
	if bP != 0 {
		goto e
	}
	w = av
l:
	if w <= o {
		goto N
	}
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(bQ)
	goto d
I:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 128, 4)))
	s = c
m:
	ap = 1
	y = s + ap
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+s<<(uint(ap)%32))), 0, 2))))
	if z&64512 != 55296 {
		l = y
		Q = z
		goto i
	}
	aK = *J(p.Add(a, v(u(l0))+96))
	if aK == base.I64_extend_i32_s(y) {
		l = y
		Q = z
		goto i
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+y<<1)), 0, 2))))
	if aq&64512 != 56320 {
		l = y
		Q = z
		goto i
	}
	l = s + 2
	Q = z<<10 + aq + -56613888
i:
	if Q != by {
		goto O
	}
	ar = 0
	Fn59135(m, l0, s, ar, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < bA {
		f = ar
		goto b
	}
	bB = i(*B(p.Add(a, v(u(l0))+106)))
	if bB != 0 {
		goto e
	}
O:
	if l <= o {
		goto P
	}
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(bC)
	goto d
K:
	aF = *J(p.Add(a, v(u(l0))+56))
	if aF != base.I64_extend_i32_s(c) {
		G = c
		goto n
	}
	ad = 0
	Fn59135(m, l0, c, ad, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < a8 {
		f = ad
		goto b
	}
	a9 = i(*B(p.Add(a, v(u(l0))+106)))
	if a9 != 0 {
		goto e
	}
	ae = 1
	F = c + ae
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+c<<(uint(ae)%32))), 0, 2))))
	if ba&64512 != 55296 {
		goto o
	}
	aG = *J(p.Add(a, v(u(l0))+96))
	if aG == base.I64_extend_i32_s(F) {
		goto o
	}
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+F<<1)), 0, 2))))
	if bb&64512 == 56320 {
		goto Q
	}
	af = F
R:
	G = af
n:
	bc = *I(p.Add(a, v(u(l0))+4))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 1))))
	if bd&1 != 0 {
		goto S
	}
	e = G
p:
	ag = d + e<<1
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+-2)), 0, 2))))
	if K&57168 != 0 {
		r = e
		goto q
	}
	switch K + -10 {
	case 0, 1, 2:
		q = e
		goto f
	case 3:
		goto T
	default:
	}
	if u(K+-8232) < 2 {
		q = e
		goto f
	}
	if K == 133 {
		q = e
		goto f
	}
	r = e
q:
	if r < o {
		goto U
	}
	bi = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(bi)
	goto d
H:
	Y = 0
	Fn59135(m, l0, c, Y, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < aX {
		f = Y
		goto b
	}
	x = c
V:
	aY = i(*B(p.Add(a, v(u(l0))+106)))
	if aY != 0 {
		goto e
	}
	if x < o {
		goto W
	}
	aZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(aZ)
	goto c
a:
	return 0
W:
	Z = 1
	D = x + Z
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+x<<(uint(Z)%32))), 0, 2))))
	if a0&64512 != 55296 {
		goto r
	}
	aE = *J(p.Add(a, v(u(l0))+96))
	if aE == base.I64_extend_i32_s(D) {
		goto r
	}
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+D<<1)), 0, 2))))
	if a1&64512 == 56320 {
		goto X
	}
	aa = D
Y:
	E = aa
Z:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if ab == 0 {
		goto s
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	a3 = m.T0[ab].(func(*base.Module, i, j) i)(m, a2, base.I64_extend_i32_s(E))
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto s
	}
	*I(p.Add(a, u(l1))) = 66323
	goto c
r:
	E = D
	goto Z
X:
	aa = x + 2
	goto Y
s:
	ac = 0
	Fn59135(m, l0, E, ac, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(l1)))
	if a6 < 1 {
		x = E
		goto V
	}
	f = ac
	goto b
o:
	G = F
	goto n
Q:
	af = c + 2
	goto R
S:
	k = G
t:
	al = d + k<<1
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(al+-2)), 0, 2))))
	if bo != 10 {
		goto aa
	}
	am = 0
	Fn59135(m, l0, k, am, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < bq {
		f = am
		goto b
	}
	br = i(*B(p.Add(a, v(u(l0))+106)))
	if br != 0 {
		goto e
	}
aa:
	if k < o {
		goto ab
	}
	bs = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(bs)
	goto d
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 66323
	goto c
f:
	ah = 0
	Fn59135(m, l0, q, ah, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < bg {
		f = ah
		goto b
	}
	bh = i(*B(p.Add(a, v(u(l0))+106)))
	if bh != 0 {
		goto e
	}
	r = q
	goto q
T:
	aH = *J(p.Add(a, v(u(l0))+96))
	if aH <= base.I64_extend_i32_s(e) {
		q = e
		goto f
	}
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 2))))
	q = e + base.B2i32(be == 10)
	goto f
U:
	ai = 1
	L = r + ai
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+r<<(uint(ai)%32))), 0, 2))))
	if bj&64512 != 55296 {
		goto u
	}
	aI = *J(p.Add(a, v(u(l0))+96))
	if aI == base.I64_extend_i32_s(L) {
		goto u
	}
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+L<<1)), 0, 2))))
	if bk&64512 == 56320 {
		goto ad
	}
	aj = L
ae:
	N = aj
af:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if ak == 0 {
		e = N
		goto p
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	bm = m.T0[ak].(func(*base.Module, i, j) i)(m, bl, base.I64_extend_i32_s(N))
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		e = N
		goto p
	}
	goto ac
u:
	N = L
	goto af
ad:
	aj = r + 2
	goto ae
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 66323
	goto c
ab:
	O = k + 1
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if bt&64512 != 55296 {
		goto v
	}
	aJ = *J(p.Add(a, v(u(l0))+96))
	if aJ == base.I64_extend_i32_s(O) {
		goto v
	}
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+O<<1)), 0, 2))))
	if bu&64512 == 56320 {
		goto ah
	}
	an = O
ai:
	P = an
aj:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if ao == 0 {
		k = P
		goto t
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	bw = m.T0[ao].(func(*base.Module, i, j) i)(m, bv, base.I64_extend_i32_s(P))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		k = P
		goto t
	}
	goto ag
v:
	P = O
	goto aj
ah:
	an = k + 2
	goto ai
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 66323
	goto c
P:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if as == 0 {
		s = l
		goto m
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	bE = m.T0[as].(func(*base.Module, i, j) i)(m, bD, base.I64_extend_i32_s(l))
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		s = l
		goto m
	}
	goto ak
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 66323
	goto c
L:
	if 255 < u(g) {
		A = n
		R = g
		goto h
	}
	bG = *I(p.Add(a, v(u(l0))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 132, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+i(u(g)>>3))), 0, 1))))
	if i(u(bI)>>(uint(g&7)%32))&1 == 0 {
		w = n
		goto l
	}
	av = n
	goto M
N:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if ax == 0 {
		t = w
		goto k
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	bS = m.T0[ax].(func(*base.Module, i, j) i)(m, bR, base.I64_extend_i32_s(w))
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		t = w
		goto k
	}
	goto al
B:
	az = bV
	goto C
}
func Fn60714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, aa, e, H, ab, ac, l, n, s, ad, ae, af, ag, t, ah, ai i
	var I, g, f, aj, w, ak, al, am, x, an, ao, y, ap, aq, ar, as i
	var b, c, h, K, a1, at, z, au, av, aw, ax, ay, A, az, B, aA i
	var aB, aC, aD, C, aE, aF, D, aG, aH, k, o, aI, E, aJ, aK, aL i
	var F, aM, aN, aO, aP, aQ, L, q, N, O, P, Q, R, G, r, aR i
	var S, aS, aT, aU, aV, d i
	var a2, a3, a4, a5, a6, a7, aW, T, a8, a9, ba, bb, bc, bd, be, bf j
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	var bw, U, V, aX, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aY, W, cb, cc j
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs j
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI j
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY j
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de j
	var df, X, Y, aZ, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr j
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, Z, dC, dD, dE, dF, dG j
	a0 = m.G0
	aa = a0 - 304
	m.G0 = aa
	e = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	k = l0 + 16
	o = l0 + 32
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	Y = *J(p.Add(a, v(u(l0))+16))
	aZ = *J(p.Add(a, u(l0)))
	if v(Y) < v(aZ) {
		goto m
	}
	if v(Y) <= v(X) {
		goto b
	}
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(o))) = dh
	*J(p.Add(a, u(k))) = dg
	aI = l0 + 40
	di = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	E = l0 + 24
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(aI))) = dj
	*J(p.Add(a, u(E))) = di
	dk = *J(p.Add(a, u(k)))
	if v(aZ) <= v(dk) {
		goto b
	}
	dl = *J(p.Add(a, u(k)))
	dm = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = dm
	*J(p.Add(a, u(l0))) = dl
	dn = *J(p.Add(a, u(E)))
	aJ = l0 + 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(E))) = do
	*J(p.Add(a, u(aJ))) = dn
b:
	aO = l0 + 48
	if aO == l1 {
		d = e
		goto a
	}
	aP = 0
	L = o
	N = aO
	P = aP
	R = aP
	aQ = L
	q = N
	O = P
	Q = R
n:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	if v(dC) <= v(Z) {
		aT = Q
		goto g
	}
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	G = O
o:
	r = l0 + G
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8))) = dE
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+48)), 0, 8))) = dF
	if G != -32 {
		goto p
	}
	S = l0
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = dD
	*J(p.Add(a, u(S))) = Z
	aS = Q + 1
	if aS != 8 {
		aT = aS
		goto g
	}
	d = base.B2i32(q+16 == l1)
a:
	m.G0 = aa + 304
	return d
l:
	b = l0 + 16
	c = l0 + 32
	h = l0 + 48
	K = l1 + -16
	a1 = m.G0
	at = a1 - 192
	m.G0 = at
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(W) < v(cb) {
		goto r
	}
	if v(W) <= v(aY) {
		goto c
	}
	cc = *J(p.Add(a, u(b)))
	cd = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cd
	z = l0 + 24
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	au = l0 + 40
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(z))) = cf
	*J(p.Add(a, u(c))) = cc
	*J(p.Add(a, u(au))) = ce
	cg = *J(p.Add(a, u(b)))
	ch = *J(p.Add(a, u(l0)))
	if v(ch) <= v(cg) {
		goto c
	}
	ci = *J(p.Add(a, u(l0)))
	cj = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cj
	av = l0 + 8
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	cl = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(av))) = cl
	*J(p.Add(a, u(b))) = ci
	*J(p.Add(a, u(z))) = ck
c:
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	cB = *J(p.Add(a, u(c)))
	if v(cB) <= v(cA) {
		goto f
	}
	cC = *J(p.Add(a, u(c)))
	cD = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = cD
	B = l0 + 40
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	aA = l0 + 56
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, u(B))) = cF
	*J(p.Add(a, u(h))) = cC
	*J(p.Add(a, u(aA))) = cE
	cG = *J(p.Add(a, u(c)))
	cH = *J(p.Add(a, u(b)))
	if v(cH) <= v(cG) {
		goto f
	}
	cI = *J(p.Add(a, u(b)))
	cJ = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cJ
	aB = l0 + 24
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cL = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(aB))) = cL
	*J(p.Add(a, u(c))) = cI
	*J(p.Add(a, u(B))) = cK
	cM = *J(p.Add(a, u(b)))
	cN = *J(p.Add(a, u(l0)))
	if v(cN) <= v(cM) {
		goto f
	}
	cO = *J(p.Add(a, u(l0)))
	cP = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cP
	aC = l0 + 8
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 24
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cR
	*J(p.Add(a, u(b))) = cO
	*J(p.Add(a, u(aD))) = cQ
f:
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	cT = *J(p.Add(a, u(h)))
	if v(cT) <= v(cS) {
		goto e
	}
	cU = *J(p.Add(a, u(h)))
	cV = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(h))) = cV
	C = l0 + 56
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	aE = l1 + -8
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, u(C))) = cX
	*J(p.Add(a, u(K))) = cU
	*J(p.Add(a, u(aE))) = cW
	cY = *J(p.Add(a, u(h)))
	cZ = *J(p.Add(a, u(c)))
	if v(cZ) <= v(cY) {
		goto e
	}
	c0 = *J(p.Add(a, u(c)))
	c1 = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = c1
	aF = l0 + 40
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	c3 = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(aF))) = c3
	*J(p.Add(a, u(h))) = c0
	*J(p.Add(a, u(C))) = c2
	c4 = *J(p.Add(a, u(c)))
	c5 = *J(p.Add(a, u(b)))
	if v(c5) <= v(c4) {
		goto e
	}
	c6 = *J(p.Add(a, u(b)))
	c7 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = c7
	D = l0 + 24
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aG = l0 + 40
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, u(D))) = c9
	*J(p.Add(a, u(c))) = c6
	*J(p.Add(a, u(aG))) = c8
	da = *J(p.Add(a, u(b)))
	db = *J(p.Add(a, u(l0)))
	if v(db) <= v(da) {
		goto e
	}
	dc = *J(p.Add(a, u(l0)))
	dd = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = dd
	aH = l0 + 8
	de = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	df = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(aH))) = df
	*J(p.Add(a, u(b))) = dc
	*J(p.Add(a, u(D))) = de
e:
	m.G0 = at + 192
	d = e
	goto a
k:
	I = l1 + -16
	g = l0 + 32
	f = l0 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	V = *J(p.Add(a, v(u(l0))+16))
	aX = *J(p.Add(a, u(l0)))
	if v(V) < v(aX) {
		goto s
	}
	if v(V) <= v(U) {
		goto d
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(g))) = by
	*J(p.Add(a, u(f))) = bx
	aj = l0 + 40
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	w = l0 + 24
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(aj))) = bA
	*J(p.Add(a, u(w))) = bz
	bB = *J(p.Add(a, u(f)))
	if v(aX) <= v(bB) {
		goto d
	}
	bC = *J(p.Add(a, u(f)))
	bD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = bD
	*J(p.Add(a, u(l0))) = bC
	bE = *J(p.Add(a, u(w)))
	ak = l0 + 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(w))) = bF
	*J(p.Add(a, u(ak))) = bE
d:
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if v(bU) <= v(bT) {
		d = e
		goto a
	}
	bV = *J(p.Add(a, u(g)))
	bW = *J(p.Add(a, u(I)))
	*J(p.Add(a, u(g))) = bW
	y = l0 + 40
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ap = l1 + -8
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(y))) = bY
	*J(p.Add(a, u(I))) = bV
	*J(p.Add(a, u(ap))) = bX
	bZ = *J(p.Add(a, u(g)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if v(b0) <= v(bZ) {
		d = e
		goto a
	}
	b1 = *J(p.Add(a, u(g)))
	b2 = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(g))) = b2
	*J(p.Add(a, u(f))) = b1
	b3 = *J(p.Add(a, u(y)))
	aq = l0 + 24
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(y))) = b4
	*J(p.Add(a, u(aq))) = b3
	b5 = *J(p.Add(a, v(u(l0))+16))
	b6 = *J(p.Add(a, u(l0)))
	if v(b6) <= v(b5) {
		d = e
		goto a
	}
	b7 = *J(p.Add(a, u(f)))
	b8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = b8
	*J(p.Add(a, u(l0))) = b7
	ar = l0 + 24
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	as = l0 + 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(ar))) = ca
	*J(p.Add(a, u(as))) = b9
	d = e
	goto a
j:
	l = l0 + 16
	n = l1 + -16
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	a8 = *J(p.Add(a, u(l0)))
	if v(T) < v(a8) {
		goto t
	}
	if v(T) <= v(aW) {
		d = e
		goto a
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	ba = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(l))) = ba
	s = l0 + 24
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ad = l1 + -8
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(s))) = bc
	*J(p.Add(a, u(n))) = a9
	*J(p.Add(a, u(ad))) = bb
	bd = *J(p.Add(a, v(u(l0))+16))
	be = *J(p.Add(a, u(l0)))
	if v(be) <= v(bd) {
		d = e
		goto a
	}
	bf = *J(p.Add(a, u(l)))
	bg = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = bg
	*J(p.Add(a, u(l0))) = bf
	bh = *J(p.Add(a, u(s)))
	ae = l0 + 8
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(s))) = bi
	*J(p.Add(a, u(ae))) = bh
	d = e
	goto a
i:
	H = l1 + -16
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(a3) <= v(a2) {
		d = e
		goto a
	}
	a4 = *J(p.Add(a, u(l0)))
	a5 = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(l0))) = a5
	ab = l0 + 8
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = l1 + -8
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = a7
	*J(p.Add(a, u(H))) = a4
	*J(p.Add(a, u(ac))) = a6
	d = e
	goto a
t:
	if !(v(T) <= v(aW)) {
		bj = *J(p.Add(a, u(l0)))
		bk = *J(p.Add(a, u(n)))
		*J(p.Add(a, u(l0))) = bk
		af = l0 + 8
		bl = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
		ag = l1 + -8
		bm = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
		*J(p.Add(a, u(af))) = bm
		*J(p.Add(a, u(n))) = bj
		*J(p.Add(a, u(ag))) = bl
		d = e
		goto a
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	bo = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = bo
	*J(p.Add(a, u(l0))) = bn
	t = l0 + 24
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	ah = l0 + 8
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, u(t))) = bq
	*J(p.Add(a, u(ah))) = bp
	br = *J(p.Add(a, u(n)))
	bs = *J(p.Add(a, v(u(l0))+16))
	if v(bs) <= v(br) {
		d = e
		goto a
	}
	bt = *J(p.Add(a, u(l)))
	bu = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(l))) = bu
	bv = *J(p.Add(a, u(t)))
	ai = l1 + -8
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(t))) = bw
	*J(p.Add(a, u(n))) = bt
	*J(p.Add(a, u(ai))) = bv
	d = e
	goto a
s:
	if !(v(V) <= v(U)) {
		bG = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		bH = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(g))) = bH
		*J(p.Add(a, u(l0))) = bG
		al = l0 + 40
		bI = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
		am = l0 + 8
		bJ = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
		*J(p.Add(a, u(al))) = bJ
		*J(p.Add(a, u(am))) = bI
		goto d
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bL = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = bL
	*J(p.Add(a, u(l0))) = bK
	x = l0 + 24
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	an = l0 + 8
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(x))) = bN
	*J(p.Add(a, u(an))) = bM
	bO = *J(p.Add(a, v(u(l0))+16))
	if v(bO) <= v(U) {
		goto d
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	bQ = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(g))) = bQ
	*J(p.Add(a, u(f))) = bP
	ao = l0 + 40
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	bS = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(ao))) = bS
	*J(p.Add(a, u(x))) = bR
	goto d
r:
	if !(v(W) <= v(aY)) {
		cm = *J(p.Add(a, u(l0)))
		cn = *J(p.Add(a, u(c)))
		*J(p.Add(a, u(l0))) = cn
		aw = l0 + 8
		co = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
		ax = l0 + 40
		cp = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		*J(p.Add(a, u(aw))) = cp
		*J(p.Add(a, u(c))) = cm
		*J(p.Add(a, u(ax))) = co
		goto c
	}
	cq = *J(p.Add(a, u(l0)))
	cr = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cr
	ay = l0 + 8
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	A = l0 + 24
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(ay))) = ct
	*J(p.Add(a, u(b))) = cq
	*J(p.Add(a, u(A))) = cs
	cu = *J(p.Add(a, u(c)))
	cv = *J(p.Add(a, u(b)))
	if v(cv) <= v(cu) {
		goto c
	}
	cw = *J(p.Add(a, u(b)))
	cx = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cx
	cy = *J(p.Add(a, u(A)))
	az = l0 + 40
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, u(A))) = cz
	*J(p.Add(a, u(c))) = cw
	*J(p.Add(a, u(az))) = cy
	goto c
m:
	if !(v(Y) <= v(X)) {
		dp = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		dq = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(o))) = dq
		*J(p.Add(a, u(l0))) = dp
		aK = l0 + 40
		dr = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
		aL = l0 + 8
		ds = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
		*J(p.Add(a, u(aK))) = ds
		*J(p.Add(a, u(aL))) = dr
		goto b
	}
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	du = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = du
	*J(p.Add(a, u(l0))) = dt
	F = l0 + 24
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aM = l0 + 8
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	*J(p.Add(a, u(F))) = dw
	*J(p.Add(a, u(aM))) = dv
	dx = *J(p.Add(a, v(u(l0))+16))
	if v(dx) <= v(X) {
		goto b
	}
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	dz = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(o))) = dz
	*J(p.Add(a, u(k))) = dy
	aN = l0 + 40
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	dB = *J(p.Add(a, u(F)))
	*J(p.Add(a, u(aN))) = dB
	*J(p.Add(a, u(F))) = dA
	goto b
u:
	d = 1
	goto a
g:
	aU = 16
	aV = q + aU
	if aV != l1 {
		L = q
		N = aV
		P = O + aU
		R = aT
		aQ = L
		q = N
		O = P
		Q = R
		goto n
	}
	goto u
h:
	S = l0 + aR + 48
	goto q
p:
	aR = G + -16
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8)))
	if v(Z) < v(dG) {
		G = aR
		goto o
	}
	goto h
	goto h
}
func Fn61044(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var E, aN, aO, aP, F, x, G, H, aQ, b, aR, aS, K, L, aT, aU i
	var y, aV, aW, aX, z, N, aY, A, aZ, a0, O, l, P, Q, a1, a2 i
	var C, a3, a4, a5, a6, D, a7, R, a8, S, a9, ba, bb, T, U, bc i
	var V, bd, be, W, bf, bg, bh, X, bi, bj, Y, bk, bl, bm, Z, bn i
	var bo, aa, bp, bq, br, bs, ab, bt, bu, bv, ac, bw, bx, by, ad, bz i
	var bA, c, n, o, q, r, s, t, w, d, e, ae, af, ag, ah, ai j
	var aj, ak, f, al, am, an, ao, ap, aq, ar, g, as, at, au, av, aw j
	var ax, ay, h, az, aA, aB, aC, aD, aE, aF, k, aG, aH, aI, aJ, aK j
	var aL, aM j
	_ = bA
	if l1 < 0 {
		goto c
	}
	E = 0
	bA = Fn52220(m, l1, l2, E, E)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn52218(m, l1, l0, 20, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 20 {
		goto a
	}
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	x = i(*B(p.Add(a, u(l0))))
	if u(x) <= 13 {
		goto d
	}
	if F != 0 {
		goto e
	}
	G = 16
f:
	b = G
g:
	*J(p.Add(a, v(u(l0))+48)) = -1
	switch x {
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
	default:
	}
a:
	bz = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bz+496)), 0, 4))) = 127
	return 8
b:
	return 0
d:
	if F != 0 {
		goto v
	}
	H = 11538188
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H+x<<2)), 0, 4)))
	b = aQ
	goto g
e:
	G = 0
	goto f
v:
	H = 11538132
	goto w
t:
	*I(p.Add(a, v(u(l0))+64)) = 1
	*J(p.Add(a, v(u(l0))+40)) = l2 + 12
	bw = i(*B(p.Add(a, v(u(l0))+2)))
	bx = i(*B(p.Add(a, v(u(l0))+3)))
	by = i(*B(p.Add(a, v(u(l0))+1)))
	ad = bw<<8 | bx | by<<16
	*I(p.Add(a, v(u(l0))+28)) = ad
	*I(p.Add(a, v(u(l0))+24)) = ad
	k = *J(p.Add(a, v(u(l0))+4))
	aG = 56
	aH = 65280
	aI = 40
	aJ = 16711680
	aK = 24
	aL = 4278190080
	aM = 8
	*J(p.Add(a, v(u(l0))+48)) = k<<(uint(aG)%64) | k&aH<<(uint(aI)%64) | (k&aJ<<(uint(aK)%64) | k&aL<<(uint(aM)%64)) | (j(v(k)>>(uint(aM)%64))&aL | j(v(k)>>(uint(aK)%64))&aJ | (j(v(k)>>(uint(aI)%64))&aH | j(v(k)>>(uint(aG)%64))))
	return b
s:
	*I(p.Add(a, v(u(l0))+64)) = 1
	*J(p.Add(a, v(u(l0))+40)) = l2 + 11
	bu = i(*B(p.Add(a, v(u(l0))+1)))
	bv = i(*B(p.Add(a, v(u(l0))+2)))
	ac = bu<<8 | bv
	*I(p.Add(a, v(u(l0))+28)) = ac
	*I(p.Add(a, v(u(l0))+24)) = ac
	h = *J(p.Add(a, v(u(l0))+3))
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	*J(p.Add(a, v(u(l0))+48)) = h<<(uint(az)%64) | h&aA<<(uint(aB)%64) | (h&aC<<(uint(aD)%64) | h&aE<<(uint(aF)%64)) | (j(v(h)>>(uint(aF)%64))&aE | j(v(h)>>(uint(aD)%64))&aC | (j(v(h)>>(uint(aB)%64))&aA | j(v(h)>>(uint(az)%64))))
	return b
r:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 5
	bq = i(*B(p.Add(a, v(u(l0))+2)))
	br = i(*B(p.Add(a, v(u(l0))+3)))
	bs = i(*B(p.Add(a, v(u(l0))+1)))
	ab = bq<<8 | br | bs<<16
	*I(p.Add(a, v(u(l0))+24)) = ab
	bt = i(*B(p.Add(a, v(u(l0))+4)))
	*I(p.Add(a, v(u(l0))+28)) = ab + bt
	return b | 2
q:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 4
	bn = i(*B(p.Add(a, v(u(l0))+1)))
	bo = i(*B(p.Add(a, v(u(l0))+2)))
	aa = bn<<8 | bo
	*I(p.Add(a, v(u(l0))+24)) = aa
	bp = i(*B(p.Add(a, v(u(l0))+3)))
	*I(p.Add(a, v(u(l0))+28)) = aa + bp
	return b | 2
p:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 4
	bk = i(*B(p.Add(a, v(u(l0))+2)))
	bl = i(*B(p.Add(a, v(u(l0))+3)))
	bm = i(*B(p.Add(a, v(u(l0))+1)))
	Z = bk<<8 | bl | bm<<16
	*I(p.Add(a, v(u(l0))+28)) = Z
	*I(p.Add(a, v(u(l0))+24)) = Z
	return b | 2
o:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 3
	bi = i(*B(p.Add(a, v(u(l0))+1)))
	bj = i(*B(p.Add(a, v(u(l0))+2)))
	Y = bi<<8 | bj
	*I(p.Add(a, v(u(l0))+28)) = Y
	*I(p.Add(a, v(u(l0))+24)) = Y
	return b | 2
n:
	U = 1
	*I(p.Add(a, v(u(l0))+64)) = U
	*J(p.Add(a, v(u(l0))+40)) = l2 + 15
	bc = i(*B(p.Add(a, v(u(l0))+2)))
	V = 8
	bd = i(*B(p.Add(a, v(u(l0))+3)))
	be = i(*B(p.Add(a, v(u(l0))+1)))
	W = 16
	*I(p.Add(a, v(u(l0))+20)) = bc<<(uint(V)%32) | bd | be<<(uint(W)%32)
	bf = i(*B(p.Add(a, v(u(l0))+5)))
	bg = i(*B(p.Add(a, v(u(l0))+6)))
	bh = i(*B(p.Add(a, v(u(l0))+4)))
	X = bf<<(uint(V)%32) | bg | bh<<(uint(W)%32)
	*I(p.Add(a, v(u(l0))+28)) = X
	*I(p.Add(a, v(u(l0))+24)) = X
	g = *J(p.Add(a, v(u(l0))+7))
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	*J(p.Add(a, v(u(l0))+48)) = g<<(uint(as)%64) | g&at<<(uint(au)%64) | (g&av<<(uint(aw)%64) | g&ax<<(uint(ay)%64)) | (j(v(g)>>(uint(ay)%64))&ax | j(v(g)>>(uint(aw)%64))&av | (j(v(g)>>(uint(au)%64))&at | j(v(g)>>(uint(as)%64))))
	return b | U
m:
	R = 1
	*I(p.Add(a, v(u(l0))+64)) = R
	*J(p.Add(a, v(u(l0))+40)) = l2 + 13
	a8 = i(*B(p.Add(a, v(u(l0))+1)))
	S = 8
	a9 = i(*B(p.Add(a, v(u(l0))+2)))
	*I(p.Add(a, v(u(l0))+20)) = a8<<(uint(S)%32) | a9
	ba = i(*B(p.Add(a, v(u(l0))+3)))
	bb = i(*B(p.Add(a, v(u(l0))+4)))
	T = ba<<(uint(S)%32) | bb
	*I(p.Add(a, v(u(l0))+28)) = T
	*I(p.Add(a, v(u(l0))+24)) = T
	f = *J(p.Add(a, v(u(l0))+5))
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	*J(p.Add(a, v(u(l0))+48)) = f<<(uint(al)%64) | f&am<<(uint(an)%64) | (f&ao<<(uint(ap)%64) | f&aq<<(uint(ar)%64)) | (j(v(f)>>(uint(ar)%64))&aq | j(v(f)>>(uint(ap)%64))&ao | (j(v(f)>>(uint(an)%64))&am | j(v(f)>>(uint(al)%64))))
	return b | R
l:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 5
	a4 = i(*B(p.Add(a, v(u(l0))+2)))
	a5 = i(*B(p.Add(a, v(u(l0))+3)))
	a6 = i(*B(p.Add(a, v(u(l0))+1)))
	D = a4<<8 | a5 | a6<<16
	*I(p.Add(a, v(u(l0))+24)) = D
	*I(p.Add(a, v(u(l0))+20)) = D
	a7 = i(*B(p.Add(a, v(u(l0))+4)))
	*I(p.Add(a, v(u(l0))+28)) = D + a7
	return b | 3
k:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 4
	a1 = i(*B(p.Add(a, v(u(l0))+1)))
	a2 = i(*B(p.Add(a, v(u(l0))+2)))
	C = a1<<8 | a2
	*I(p.Add(a, v(u(l0))+24)) = C
	*I(p.Add(a, v(u(l0))+20)) = C
	a3 = i(*B(p.Add(a, v(u(l0))+3)))
	*I(p.Add(a, v(u(l0))+28)) = C + a3
	return b | 3
u:
	N = 1
	*I(p.Add(a, v(u(l0))+64)) = N
	*J(p.Add(a, v(u(l0))+40)) = l2 + 16
	aY = i(*B(p.Add(a, v(u(l0))+6)))
	A = 8
	aZ = i(*B(p.Add(a, v(u(l0))+7)))
	a0 = i(*B(p.Add(a, v(u(l0))+5)))
	O = aY<<(uint(A)%32) | aZ | a0<<16
	*I(p.Add(a, v(u(l0))+28)) = O
	*I(p.Add(a, v(u(l0))+24)) = O
	l = *I(p.Add(a, v(u(l0))+1))
	P = 24
	Q = 65280
	*I(p.Add(a, v(u(l0))+20)) = l<<(uint(P)%32) | l&Q<<(uint(A)%32) | (i(u(l)>>(uint(A)%32))&Q | i(u(l)>>(uint(P)%32)))
	e = *J(p.Add(a, v(u(l0))+8))
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	*J(p.Add(a, v(u(l0))+48)) = e<<(uint(ae)%64) | e&af<<(uint(ag)%64) | (e&ah<<(uint(ai)%64) | e&aj<<(uint(ak)%64)) | (j(v(e)>>(uint(ak)%64))&aj | j(v(e)>>(uint(ai)%64))&ah | (j(v(e)>>(uint(ag)%64))&af | j(v(e)>>(uint(ae)%64))))
	return b | N
j:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 4
	aV = i(*B(p.Add(a, v(u(l0))+2)))
	aW = i(*B(p.Add(a, v(u(l0))+3)))
	aX = i(*B(p.Add(a, v(u(l0))+1)))
	z = aV<<8 | aW | aX<<16
	*I(p.Add(a, v(u(l0))+28)) = z
	*I(p.Add(a, v(u(l0))+24)) = z
	*I(p.Add(a, v(u(l0))+20)) = z
	return b | 3
i:
	*J(p.Add(a, v(u(l0))+40)) = l2 + 3
	aT = i(*B(p.Add(a, v(u(l0))+1)))
	aU = i(*B(p.Add(a, v(u(l0))+2)))
	y = aT<<8 | aU
	*I(p.Add(a, v(u(l0))+28)) = y
	*I(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, v(u(l0))+20)) = y
	return b | 3
h:
	aR = i(*B(p.Add(a, v(u(l0))+2)))
	aS = i(*B(p.Add(a, v(u(l0))+1)))
	K = i(*B(p.Add(a, v(u(l0))+3)))
	L = aR<<8 | aS<<16 | K
	*I(p.Add(a, v(u(l0))+28)) = L
	if K&3 != 0 {
		goto a
	}
	if u(L) < 20 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+40)) = l2
	c = *J(p.Add(a, v(u(l0))+4))
	n = 56
	o = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	w = 8
	*J(p.Add(a, v(u(l0))+48)) = c<<(uint(n)%64) | c&o<<(uint(q)%64) | (c&r<<(uint(s)%64) | c&t<<(uint(w)%64)) | (j(v(c)>>(uint(w)%64))&t | j(v(c)>>(uint(s)%64))&r | (j(v(c)>>(uint(q)%64))&o | j(v(c)>>(uint(n)%64))))
	d = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, v(u(l0))+56)) = d<<(uint(n)%64) | d&o<<(uint(q)%64) | (d&r<<(uint(s)%64) | d&t<<(uint(w)%64)) | (j(v(d)>>(uint(w)%64))&t | j(v(d)>>(uint(s)%64))&r | (j(v(d)>>(uint(q)%64))&o | j(v(d)>>(uint(n)%64))))
	return b | 4
}
func Fn64491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, c, X, Y, a6, a7, a8, Z, a9, aa, ba, bb, bc, ab, ac, bd i
	var ad, be, bf, ae, af, ag, bg, y, bh, ah, ai, G, bi, bj, bk, bl i
	var bm, bn, bo, bp, aj, bq, br, bs, bt, ak, bu, al, bv, bw, bx, by i
	var bz, am, bA, H, bB, an, bC, bD, bE, bF, bG, ao, bH, bI, bJ, bK i
	var ap, bL, bM, bN, bO, d, bP, bQ, bR, k, bS, bT, K, r, aq, ar i
	var l, bU, as, o, at, au, av, bV, aw, bW, bX, ax, ay, bY, az, aA i
	var aB, L, N, bZ, b0, b1, b2, b3, b4, h, b5, b6, b7, w, aC, b8 i
	var aD, aE, b9, O, aF, aG, aH, z, ca, cb, P, A, cc, Q, C, cd i
	var aI, D, E, aJ, ce, aK, aL, cf, F, aM, aN, cg, ch, ci, aO, aP i
	var cj, ck, R, S, T, U, aQ, aR, cl, aS, cm, cn, co, aT, aU, cp i
	var V, cq, aV, cr, cs, W, s, aW, aX, n, ct, aY, q, aZ, a0, a1 i
	var cu, a2, cv, cw, e, f, g, a3, cx, t, cy, x, cz i
	var a4, cA, cB, cC j
	_, _ = bi, ch
	a5 = m.G0
	c = a5 - 48
	m.G0 = c
	X = l0 + 24
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if Y != 0 {
		goto h
	}
	a6 = *I(p.Add(a, v(u(l0))+24))
	a7 = *I(p.Add(a, v(u(l0))+36))
	a8 = *I(p.Add(a, v(u(l0))+32))
	Z = Fn64460(m, a6, a7*a8+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+44)) = Z
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aa
	ba = *I(p.Add(a, v(u(l0))+44))
	bb = *I(p.Add(a, v(u(l0))+36))
	bc = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+bb*bc)), 4, 4))) = aa
	ab = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+48)) = ab
	ac = ab + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = ac
	bd = *I(p.Add(a, v(u(l0))+28))
	ad = ac + bd
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	bf = be | 1
	*B(p.Add(a, u(ad))) = b(bf)
g:
	bE = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = bE + 1
	bF = *I(p.Add(a, v(u(l0))+52))
	bG = *I(p.Add(a, v(u(l0))+28))
	ao = bF + bG
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	bI = bH | 2
	*B(p.Add(a, u(ao))) = b(bI)
	bJ = *I(p.Add(a, v(u(l0))+52))
	bK = *I(p.Add(a, v(u(l0))+28))
	ap = bJ + bK
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	bM = bL & 251
	*B(p.Add(a, u(ap))) = b(bM)
	bN = *I(p.Add(a, v(u(l0))+52))
	bO = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(bN+bO)), 0, 4))) = 0
	d = *I(p.Add(a, v(u(l0))+52))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if bP != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l1
	bQ = 1
	*B(p.Add(a, v(u(d))+4)) = b(bQ)
	*I(p.Add(a, u(d))) = l0 + 8
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	k = Fn64459(m, d, l0+120, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	bT = i(*B(p.Add(a, v(u(d))+4)))
	if bT != 0 {
		t = k
		goto c
	}
	K = *I(p.Add(a, v(u(d))+8))
	if K == 0 {
		t = k
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aq = K + -4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	l = aq - ar
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	as = bU + -1
	*I(p.Add(a, v(u(l))+8)) = as
	o = *I(p.Add(a, u(d)))
	if as == 0 {
		goto j
	}
	at = (r+3)&-4 + 4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if at+ar != au {
		e = r
		f = o
		g = k
		goto b
	}
	*I(p.Add(a, v(u(l))+12)) = au - at
	e = r
	f = o
	g = k
b:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	*I(p.Add(a, v(u(a3))+4)) = cx - e
	t = g
c:
	Fn64492(m, X)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	x = t
d:
	m.G0 = c + 48
	return x
k:
	Fn64481(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bx = *I(p.Add(a, v(u(l0))+48))
	by = *I(p.Add(a, v(u(l0))+36))
	bz = *I(p.Add(a, v(u(l0))+32))
	am = by * bz
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+am)), 4, 4))) = y
	bA = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = bA
	H = y + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(H+am)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+48)) = y
	*I(p.Add(a, v(u(l0))+52)) = H
	bB = *I(p.Add(a, v(u(l0))+28))
	an = H + bB
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	bD = bC | 1
	*B(p.Add(a, u(an))) = b(bD)
	goto g
m:
	bp = *I(p.Add(a, v(u(l0))+28))
	aj = ae + bp
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	br = bq & 253
	*B(p.Add(a, u(aj))) = b(br)
	bs = *I(p.Add(a, v(u(l0))+52))
	bt = *I(p.Add(a, v(u(l0))+32))
	ak = bs + bt
	*I(p.Add(a, v(u(l0))+52)) = ak
	bu = *I(p.Add(a, v(u(l0))+28))
	al = ak + bu
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	bw = bv & 254
	*B(p.Add(a, u(al))) = b(bw)
	goto g
f:
	ah = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto n
	}
	m.ExcPending = 1
a:
	return 0
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	af = *I(p.Add(a, v(u(l0))+36))
	ag = *I(p.Add(a, v(u(l0))+32))
	if ae != Y+(af+-1)*ag+4 {
		goto m
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	y = Fn64460(m, bg, af*ag+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto f
	}
	goto l
n:
	ai = i(a4)
	m.G0 = c
	G = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 11578044
	*I(p.Add(a, u(G))) = 0
	bi = Fn9026(m, ai)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if bk != 1 {
		goto o
	}
	bl = Fn9042(m, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	Fn9043(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = bn
	goto d
o:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
e:
	ay = 0
	bY = i(*B(p.Add(a, v(u(l0))+57)))
	if bY != 1 {
		x = ay
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if az == aA {
		x = ay
		goto d
	}
	aB = l0 + 104
	L = az
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	bZ = 0
	*B(p.Add(a, v(u(c))+17)) = b(bZ)
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = d
	*B(p.Add(a, v(u(c))+9)) = b(b0)
	b1 = i(*B(p.Add(a, v(u(l0))+56)))
	b2 = 2 - b1
	*B(p.Add(a, v(u(c))+8)) = b(b2)
	b3 = *I(p.Add(a, u(N)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 4)))
	h = m.T0[b4].(func(*base.Module, i, i, i) i)(m, N, c+8, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if h != 0 {
		goto q
	}
	b6 = *I(p.Add(a, v(u(l0))+68))
	b7 = *I(p.Add(a, v(u(l0))+64))
	if u(b6-b7) < 9 {
		goto r
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if u(aC) <= u(w) {
		goto s
	}
	cA = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = cA
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4))) = b8
	aO = w + 12
t:
	*I(p.Add(a, v(u(l0))+96)) = aO
r:
	aP = L + 8
	if aP != aA {
		L = aP
		goto p
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = cj
	x = 0
	goto d
i:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if ax == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l1, ax)
	goto e
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = 16
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if av == 0 {
		goto u
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if l == bV {
		e = r
		f = o
		g = k
		goto b
	}
u:
	aw = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if l == bW {
		e = r
		f = o
		g = k
		goto b
	}
	Fn64412(m, aw, c+28)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = r
	f = o
	g = k
	goto b
q:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	R = *I(p.Add(a, v(u(l0))+92))
	if ck == R {
		aV = R
		goto v
	}
	S = 0
	T = S
	U = S
	aQ = R
	aR = S
w:
	cl = *I(p.Add(a, v(u(l0))+64))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(cl+U)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 20, 4)))
	m.T0[cn].(func(*base.Module, i, i))(m, aS, aQ+T)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aT = 12
	aU = aR + 1
	cp = *I(p.Add(a, v(u(l0))+96))
	V = *I(p.Add(a, v(u(l0))+92))
	cq = base.I32_div_s(cp-V, aT)
	if u(aU) < u(cq) {
		T = T + aT
		U = U + 8
		aQ = V
		aR = aU
		goto w
	}
	aV = V
v:
	*I(p.Add(a, v(u(l0))+96)) = aV
	cr = i(*B(p.Add(a, v(u(l0))+56)))
	if cr != 0 {
		t = h
		goto c
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if cs != 0 {
		t = h
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if W == 0 {
		t = h
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aW = W + -4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	n = aW - aX
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aY = ct + -1
	*I(p.Add(a, v(u(n))+8)) = aY
	q = *I(p.Add(a, u(d)))
	if aY == 0 {
		goto x
	}
	aZ = (s+3)&-4 + 4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aZ+aX != a0 {
		e = s
		f = q
		g = h
		goto b
	}
	*I(p.Add(a, v(u(n))+12)) = a0 - aZ
	e = s
	f = q
	g = h
	goto b
s:
	aD = *I(p.Add(a, v(u(l0))+92))
	aE = w - aD
	b9 = base.I32_div_s(aE, i(12))
	O = b9 + 1
	if 357913942 <= u(O) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = aB
	aF = base.I32_div_s(aC-aD, i(12))
	aG = aF << 1
	if u(O) < u(aG) {
		goto y
	}
	aH = O
z:
	if u(aF) < 178956970 {
		goto A
	}
	z = 357913941
B:
	if z != 0 {
		goto C
	}
	P = 0
D:
	A = P + aE
	cB = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cB
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4))) = cc
	Q = *I(p.Add(a, v(u(l0))+96))
	C = *I(p.Add(a, v(u(l0))+92))
	cd = base.I32_div_s(Q-C, i(-12))
	aI = A + cd*12
	if Q == C {
		F = C
		goto E
	}
	D = aI
	E = C
F:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = cC
	aJ = 8
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(E+aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+aJ)), 0, 4))) = ce
	aK = 12
	aL = E + aK
	if aL != Q {
		D = D + aK
		E = aL
		goto F
	}
	cf = *I(p.Add(a, v(u(l0))+92))
	F = cf
E:
	*I(p.Add(a, v(u(l0))+92)) = aI
	aM = 12
	aN = A + aM
	*I(p.Add(a, v(u(l0))+96)) = aN
	cg = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = P + z*aM
	*I(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+36)) = F
	*I(p.Add(a, v(u(c))+28)) = F
	*I(p.Add(a, v(u(c))+40)) = cg
	ch = Fn64483(m, c+28)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = aN
	goto t
C:
	ca = Fn64482(m, aB, z)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	P = ca
	goto D
y:
	aH = aG
	goto z
A:
	z = aH
	goto B
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = 16
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if a1 == 0 {
		goto G
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if n == cu {
		e = s
		f = q
		g = h
		goto b
	}
G:
	a2 = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if n == cv {
		e = s
		f = q
		g = h
		goto b
	}
	Fn64412(m, a2, c+28)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e = s
	f = q
	g = h
	goto b
}
func Fn65955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bS, W, X, an, L, ao, bT, aH, aI, N, b, ap, bU, aJ, aK, bV i
	var Y, bW, bX, bY, bZ, aL, aM, aN, aO, aq, aP, aQ, b0, aR, aS, O i
	var b1, e, n, o, b2, b3, P, b4, b5, aT, aU, aV, aW, Z, aX, ar i
	var aY, aZ, a0, q, Q, b6, b7, a1, r, as, b8, b9, a2, at, R, a3 i
	var a4, au, s, t, S, w, a5, aa, ca, a6, cb, a7, a8, a9, av, ab i
	var cc, ba, ac, bb, bc, bd, be, bf, bg, bh, x, bi, bj, bk, bl, bm i
	var T, y, cd, ce, bn, aw, z, cf, cg, bo, f, bp, A, U, bq, ax i
	var ay, az, br, bs, aA, bt, bu, bv, ad, ae, af, c, C, aB, D, bw i
	var ag, bx, E, by, ah, bz, bA, ai, bB, aC, bC, bD, bE, V, F, ch i
	var ci, bF, aD, G, cj, ck, bG, aE, d, bH, aj, aF, J, K, bI, aG i
	var cl, cm, bJ, bK, bL, ak, al, bM, bN, bO, g, h, k, l, bP, bQ i
	var bR, am i
	bS = m.G0
	W = bS - 16
	m.G0 = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(X+an) {
		am = 0
		goto d
	}
	L = l3 - X
	if u(an) < u(L) {
		goto l
	}
	N = X
	b = L
m:
	*I(p.Add(a, v(u(l1))+28)) = L
	ap = *I(p.Add(a, v(u(l1))+16))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	aJ = i(1) << (uint(bU) % 32)
	if u(aJ) < u(b-ap) {
		goto n
	}
	aK = ap
o:
	bV = *I(p.Add(a, v(u(l1))+24))
	if bV != 0 {
		goto p
	}
	Y = aK
q:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	bX = *I(p.Add(a, v(u(l1))+92))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	aL = bX + i(u(bY*-1640531535)>>(uint(32-bZ)%32))<<2
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	aO = 4095
	if u(aN) < u(aO) {
		goto r
	}
	aq = aO
s:
	aP = l7 + -1
	aQ = *I(p.Add(a, v(u(l1))+100))
	b0 = *I(p.Add(a, v(u(l1))+196))
	if u(l6) <= 4294967292 {
		goto t
	}
	S = 0
	w = aP
u:
	a5 = 1
	if u(a5) < u(Y) {
		goto v
	}
	aa = a5
w:
	if 2 < u(w) {
		A = S
		U = w
		goto b
	}
	ca = *I(p.Add(a, v(u(l1))+32))
	a6 = 32 - ca
	cb = *I(p.Add(a, u(l3)))
	a7 = *I(p.Add(a, v(u(l1))+96))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l1))+4))
	av = l3 - a9
	if u(av) <= u(a8) {
		goto x
	}
	ab = a8
y:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(a9+ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+i(u(cc*900185344)>>(uint(a6)%32))<<2)), 0, 4))) = ab
	ba = ab + 1
	if u(ba) < u(av) {
		ab = ba
		goto y
	}
x:
	*I(p.Add(a, u(l2))) = av
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(a7+i(u(cb*900185344)>>(uint(a6)%32))<<2)), 0, 4)))
	if u(ac) < u(aa) {
		A = S
		U = w
		goto b
	}
	bb = b - ac
	if 262143 < u(bb) {
		A = S
		U = w
		goto b
	}
	bc = N + ac
	bd = l4 + -3
	if u(l3) < u(bd) {
		goto z
	}
	T = bc
	y = l3
A:
	if u(l4+-1) <= u(y) {
		aw = T
		z = y
		goto e
	}
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if cd != ce {
		aw = T
		z = y
		goto e
	}
	bn = 2
	aw = T + bn
	z = y + bn
e:
	if u(l4) <= u(z) {
		bo = z
		goto B
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bo = z + base.B2i32(cf == cg)
B:
	f = bo - l3
f:
	if u(f) < 3 {
		A = S
		U = w
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = bb + 3
	if u(aq) < u(f) {
		goto C
	}
	if l3+f != l4 {
		A = 1
		U = f
		goto b
	}
C:
	bp = 1
	bQ = bp
	bR = b + bp
D:
	*I(p.Add(a, v(u(l1))+28)) = bR
	am = bQ
d:
	m.G0 = W + 16
	return am
l:
	ao = an
E:
	bT = Fn65935(m, l1, X+ao, l4, L, 3, 0)
	a = m.M
	aH = bT + ao
	if u(aH) < u(L) {
		ao = aH
		goto E
	}
	aI = *I(p.Add(a, v(u(l1))+4))
	N = aI
	b = l3 - aI
	goto m
n:
	aK = b - aJ
	goto o
p:
	Y = ap
	goto q
r:
	aq = aN
	goto s
t:
	aR = l3 + 7
	aS = l4 + -3
	O = l3 + 3
	b1 = *I(p.Add(a, v(u(l1))+12))
	e = 0
	n = l6
	o = aP
F:
	if n != 3 {
		goto G
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	P = b2 + -1
H:
	if u(b-b1) <= u(P+-1) {
		s = e
		t = o
		goto c
	}
	if u(b-P) < u(Y) {
		s = e
		t = o
		goto c
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3-P)), 0, 4)))
	b5 = *I(p.Add(a, u(l3)))
	if (b4^b5)&16777215 != 0 {
		s = e
		t = o
		goto c
	}
	aT = 0 - P
	aU = O + aT
	if u(O) < u(aS) {
		goto I
	}
	q = O
	Q = aU
J:
	if u(l4+-1) <= u(q) {
		r = q
		as = Q
		goto g
	}
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if b6 != b7 {
		r = q
		as = Q
		goto g
	}
	a1 = 2
	r = q + a1
	as = Q + a1
g:
	if u(l4) <= u(r) {
		a2 = r
		goto K
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	a2 = r + base.B2i32(b8 == b9)
K:
	at = a2 - O
h:
	R = at + 3
	if u(R) <= u(o) {
		s = e
		t = o
		goto c
	}
	a3 = l0 + e<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4))) = R
	a4 = 1
	*I(p.Add(a, u(a3))) = n - l6 + a4
	au = e + a4
	if u(aq) < u(R) {
		am = au
		goto d
	}
	if l3+R == l4 {
		am = au
		goto d
	}
	s = au
	t = R
c:
	if n != l6+2 {
		e = s
		n = n + 1
		o = t
		goto F
	}
	S = s
	w = t
	goto u
G:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l5+n<<2)), 0, 4)))
	P = b3
	goto H
I:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aV != aW {
		goto L
	}
	Z = 0
M:
	aX = aR + aT + Z
	ar = aR + Z
	if u(aS) <= u(ar) {
		q = ar
		Q = aX
		goto J
	}
	aY = Z + 4
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if aZ == a0 {
		Z = aY
		goto M
	}
	at = i(u(base.I32_ctz(a0^aZ))>>3) + aY
	goto h
L:
	at = i(u(base.I32_ctz(aW^aV)) >> 3)
	goto h
v:
	aa = Y
	goto w
b:
	bq = b + 9
	ax = -1
	ay = i(j(ax<<(uint(bW+ax)%32)) ^ j(ax))
	az = aQ + b&ay<<3
	br = az + 4
	*I(p.Add(a, u(aL))) = b
	if u(aM) < u(aa) {
		g = A
		h = bq
		k = az
		l = br
		goto a
	}
	bs = b - ay
	if u(b) < u(bs) {
		goto N
	}
	aA = bs
O:
	bt = 4
	bu = l4 + -3
	bv = 0
	ad = A
	ae = bv
	af = bq
	c = aM
	C = az
	aB = U
	D = br
	bw = i(1) << (uint(b0) % 32)
	ag = bv
P:
	bx = N + c
	if u(ae) < u(ag) {
		goto Q
	}
	E = ag
R:
	by = bx + E
	ah = l3 + E
	if u(ah) < u(bu) {
		goto S
	}
	V = by
	F = ah
T:
	if u(l4+-1) <= u(F) {
		aD = V
		G = F
		goto i
	}
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if ch != ci {
		aD = V
		G = F
		goto i
	}
	bF = 2
	aD = V + bF
	G = F + bF
i:
	if u(l4) <= u(G) {
		bG = G
		goto U
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bG = G + base.B2i32(cj == ck)
U:
	aE = bG - ah
j:
	d = aE + E
	if u(d) <= u(aB) {
		J = ad
		K = af
		bI = aB
		goto V
	}
	bH = l0 + ad<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4))) = d
	*I(p.Add(a, u(bH))) = b + 3 - c
	if u(af-c) < u(d) {
		goto W
	}
	aj = af
X:
	aF = ad + 1
	if 4096 < u(d) {
		g = aF
		h = aj
		k = C
		l = D
		goto a
	}
	if l3+d == l4 {
		g = aF
		h = aj
		k = C
		l = D
		goto a
	}
	J = aF
	K = aj
	bI = d
V:
	aG = aQ + c&ay<<3
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx+d)), 0, 1))))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	if u(cm) <= u(cl) {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = c
	if u(aA) < u(c) {
		goto Z
	}
	g = J
	h = K
	k = W + 12
	l = D
a:
	bP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bP
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bP
	bQ = g
	bR = h + -8
	goto D
aa:
	f = i(u(base.I32_ctz(bf^be)) >> 3)
	goto f
z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	bf = *I(p.Add(a, u(l3)))
	if be != bf {
		goto aa
	}
	bg = 4
	bh = N + ac
	x = 0
ab:
	bi = l3 + bg + x
	if u(bd) <= u(bi) {
		goto ac
	}
	bj = x + 4
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bh+bg+x)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	if bk == bl {
		x = bj
		goto ab
	}
	f = i(u(base.I32_ctz(bl^bk))>>3) + bj
	goto f
ac:
	bm = 4
	T = bh + x + bm
	y = l3 + x + bm
	goto A
N:
	aA = 0
	goto O
ad:
	g = J
	h = K
	k = ak
	l = al
	goto a
Q:
	E = ae
	goto R
S:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bz != bA {
		goto ae
	}
	ai = 0
af:
	bB = N + bt + (c + E) + ai
	aC = l3 + bt + E + ai
	if u(bu) <= u(aC) {
		V = bB
		F = aC
		goto T
	}
	bC = ai + 4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if bD == bE {
		ai = bC
		goto af
	}
	aE = i(u(base.I32_ctz(bE^bD))>>3) + bC
	goto j
ae:
	aE = i(u(base.I32_ctz(bA^bz)) >> 3)
	goto j
W:
	aj = d + c
	goto X
k:
	bN = bw + -1
	if bN == 0 {
		g = J
		h = K
		k = ak
		l = al
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if u(aa) <= u(bO) {
		ad = J
		ae = bL
		af = K
		c = bO
		C = ak
		aB = bI
		D = al
		bw = bN
		ag = bM
		goto P
	}
	goto ad
Z:
	bJ = aG + 4
	bK = bJ
	bL = d
	ak = bJ
	al = D
	bM = ag
	goto k
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = c
	if !(u(c) <= u(aA)) {
		bK = aG
		bL = ae
		ak = C
		al = aG
		bM = d
		goto k
	}
	g = J
	h = K
	k = C
	l = W + 12
	goto a
}
