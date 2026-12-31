package p168

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p167"
	"sync/atomic"
	p "unsafe"
)

func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, q, T, x, d, at, r, au, av, aw, y, ax, U, h, j, ay i
	var V, k, W, az, X, z, A, aA, aB, aC, s, aD, aE, Y, aF, aG i
	var aH, B, C, Z, aI, D, aa, aJ, e, E, aK, aL, c, aM, aN, aO i
	var F, aP, aQ, aR, aS, aT, aU, G, aV, aW, aX, aY, ab, aZ, ac, a0 i
	var ad, ae, a1, a2, a3, af, a4, H, b, a5, J, a6, a7, K, a8, a9 i
	var ag, ba, ah, L, N, bb, bc, bd, t, be, bf, O, ai, bg, P, bh i
	var Q, l, bi, aj, R, bj, bk, bl, w, ak, bm, bn, bo, S, bp, bq i
	var br, bs, al, am, f, n, o, g, an, ao, ap, bt, aq, ar, bu i
	_ = aY
	as = m.G0
	q = as - 16
	m.G0 = q
	if l0 != 0 {
		goto m
	}
	T = l1 + 216
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l0 == 0 {
		r = l1
		goto o
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = at
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if au != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 522226, 1078, 290522)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 20, 179, y, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = 0
	f = y
	n = l2 & 4
	o = U
	g = U
b:
	if n == 0 {
		aq = f
		ar = g
		goto q
	}
	an = f
	ao = o
	ap = g
r:
	Fn5391(m, ao)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aq = an
	ar = ap
q:
	Fn5498(m, aq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.G0 = q + 16
	return ar
m:
	T = l0 + 1768
	goto n
p:
	h = l2 & 4
	if h == 0 {
		goto s
	}
	j = Fn5389(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
	V = 0
	B = V
	C = V
h:
	an = 0
	ao = B
	ap = C
	goto r
a:
	return 0
c:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 560, 4)))
	c = Fn5496(m, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 522226, 1106, 290522)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 20, 524299, F, F)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = F
	n = h
	o = e
	g = 0
	goto b
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 4)))
	if Z != 0 {
		D = Z
		goto v
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	D = aI
v:
	aa = 0
	if l2&1 == aa {
		e = D
		E = aa
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = D
	E = aJ
	goto c
t:
	k = 0
w:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if W != 0 {
		goto x
	}
	X = -1
y:
	if X <= k {
		goto z
	}
	z = *I(p.Add(a, v(u(d))+8))
	A = 0
	if z == A {
		s = A
		goto d
	}
	if k < 0 {
		s = A
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aA <= k {
		s = 0
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+k<<2)), 0, 4)))
	s = aC
d:
	aD = Fn5401(m, j, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		k = k + 1
		goto w
	}
	B = j
	C = 0
	goto h
z:
	Y = 0
	aF = *I(p.Add(a, u(d)))
	aG = Fn5401(m, j, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		e = j
		E = Y
		goto c
	}
	B = j
	C = Y
	goto h
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = az
	goto y
u:
	aQ = *I(p.Add(a, u(d)))
	aR = Fn5501(m, c, e, aQ, E)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 522226, 1110, 290522)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 20, 524299, G, G)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = c
	n = h
	o = e
	g = G
	goto b
A:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aY = Fn5531(m, aX, aW&196608)
	a = m.M
	ab = Fn5483(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l2&8 == 0 {
		goto i
	}
	if 0 < ab {
		goto i
	}
	ac = 2
	if l2&16 == 0 {
		H = ac
		goto j
	}
	Fn2549(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	H = ac
j:
	b = Fn5495(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	J = 0
	if b == J {
		K = J
		goto k
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if a6 == 0 {
		K = J
		goto k
	}
	a7 = Fn4787(m, b, 0)
	a = m.M
	K = a7
k:
	Fn5659(m, K)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l2&2 == 0 {
		goto e
	}
	if b != 0 {
		goto B
	}
	ag = -1
C:
	if ag < 1 {
		goto e
	}
	if b != 0 {
		goto D
	}
	ah = -1
E:
	L = ah + -1
	N = 0
	if b == N {
		t = N
		goto f
	}
	if L < 0 {
		t = N
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bb <= L {
		t = 0
		goto f
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+L<<2)), 0, 4)))
	t = bd
f:
	be = Fn5218(m, t)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be&8192 == 0 {
		goto e
	}
	O = 0
	if b == O {
		P = O
		goto l
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ai == 0 {
		P = O
		goto l
	}
	bg = Fn4787(m, b, ai+-1)
	a = m.M
	P = bg
l:
	Fn5659(m, P)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	Q = H
	l = 0
F:
	if b != 0 {
		goto G
	}
	aj = -1
H:
	if aj <= l {
		goto I
	}
	R = 0
	if b == R {
		w = R
		goto g
	}
	if l < 0 {
		w = R
		goto g
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bj <= l {
		w = 0
		goto g
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+l<<2)), 0, 4)))
	w = bl
g:
	ak = Fn564(m, l0, l1, w, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ak == 1 {
		Q = 1
		l = l + 1
		goto F
	}
	Fn2571(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2573(m, 522226, 1154, 290522)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	S = 0
	Fn2574(m, 20, ak, S, S)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn4942(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = c
	n = h
	o = e
	g = S
	goto b
i:
	ad = 0
	if ad < ab {
		H = ad
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 522226, 1128, 290522)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 95 < u(ae) {
		af = 212246
		goto J
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ae<<2)), 9602344, 4)))
	af = a3
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = af
	Fn2574(m, 20, 134, 174300, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = c
	n = h
	o = e
	g = 0
	goto b
B:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ag = a9
	goto C
D:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ah = ba
	goto E
I:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn4942(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = b
	al = 1
	if u(al) < u(Q) {
		goto K
	}
	am = al
L:
	f = c
	n = h
	o = e
	g = am
	goto b
G:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = bi
	goto H
K:
	am = Q
	goto L
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, av, c, aw, ax, ay, az, n, aA, aB, aC, aD, aE, aF, aG, aH i
	var T, aI, U, aJ, aK, aL, aM, aN, aO, aP, V, aQ, W, aR, aS, aT i
	var X, aU, Y, Z, aV, aa, ab, aW, x, aX, y, aY, aZ, z, a0, a1 i
	var a2, e, f, ac, ad, ae, A, B, af, C, D, E, F, o, g, a3 i
	var ag, ah, q, ai, aj, G, H, r, ak, a4, h, k, al, am, an, K i
	var L, ao, N, O, P, Q, s, l, a5, ap, aq, t, ar, as, R, S i
	var w, at, a6, a7, a8, a9, ba, b i
	var au, bb, bc j
	_ = aE
	d = 0
	av = m.G0
	c = av - 80
	m.G0 = c
	if l0 == d {
		b = d
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aw != 0 {
		b = d
		goto a
	}
	switch l1 + -122 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5, 6, 7, 10, 11, 12, 13:
		goto g
	case 8:
		goto v
	case 9:
		goto w
	case 14:
		goto x
	default:
	}
	switch l1 + -50 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	switch l1 + -40 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch l1 + -76 {
	case 0:
		goto D
	case 1:
		goto g
	case 2:
		goto E
	default:
	}
	switch l1 + -99 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if l1 == 33 {
		goto H
	}
	if l1 != 110 {
		goto g
	}
	if l3 != 0 {
		goto I
	}
	b = 2
a:
	m.G0 = c + 80
	return b
g:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 84, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	b = a9
	goto a
w:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	b = a6
	goto a
s:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1996, 4)))
	k = 0
	al = 256
	am = -256
	an = 65024
	K = base.B2i32(l2 == al) | base.B2i32(l2&am == an)
	L = base.B2i32(h == al) | base.B2i32(h&am == an)
	if l2 == k {
		goto l
	}
	if L == 0 {
		goto l
	}
	if K == 0 {
		l = k
		goto b
	}
l:
	ao = 1
	if L|(base.B2i32(h == 0)|(K^ao)) != ao {
		l = k
		goto b
	}
	if L|K != 1 {
		goto J
	}
	if h != 0 {
		goto K
	}
	N = 65279
L:
	if N == 65279 {
		goto M
	}
	O = N
N:
	if O == 256 {
		goto O
	}
	P = O
P:
	if 65279 < P {
		goto c
	}
	if l2 != 0 {
		goto Q
	}
	Q = 65277
R:
	if Q == 65277 {
		goto S
	}
	s = Q
T:
	if s == 256 {
		l = k
		goto b
	}
	if 65278 < s {
		l = k
		goto b
	}
	if s < 65277 {
		goto c
	}
	if 65278 <= P {
		goto c
	}
	l = k
b:
	if l == 0 {
		b = d
		goto a
	}
	a5 = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if l2 != 0 {
		goto U
	}
	S = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2000)), 0, 4))) = S
	w = 1
h:
	at = w
V:
	b = base.B2i32(at != 0)
	goto a
v:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1996, 4)))
	b = a4
	goto a
r:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	f = 0
	ac = 256
	ad = -256
	ae = 65024
	A = base.B2i32(e == ac) | base.B2i32(e&ad == ae)
	B = base.B2i32(l2 == ac) | base.B2i32(l2&ad == ae)
	if e == f {
		goto n
	}
	if B == 0 {
		goto n
	}
	if A == 0 {
		g = f
		goto d
	}
n:
	af = 1
	if B|(base.B2i32(l2 == 0)|(A^af)) != af {
		g = f
		goto d
	}
	if B|A != 1 {
		goto W
	}
	if l2 != 0 {
		goto X
	}
	C = 65279
Y:
	if C == 65279 {
		goto Z
	}
	D = C
aa:
	if D == 256 {
		goto ab
	}
	E = D
ac:
	if 65279 < E {
		goto e
	}
	if e != 0 {
		goto ad
	}
	F = 65277
ae:
	if F == 65277 {
		goto af
	}
	o = F
ag:
	if o == 256 {
		g = f
		goto d
	}
	if 65278 < o {
		g = f
		goto d
	}
	if o < 65277 {
		goto e
	}
	if 65278 <= E {
		goto e
	}
	g = f
d:
	if g == 0 {
		b = d
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if l2 != 0 {
		goto ah
	}
	H = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1996)), 0, 4))) = H
	r = 1
i:
	ak = r
ai:
	b = base.B2i32(ak != 0)
	goto a
q:
	x = -1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if aX == 0 {
		b = x
		goto a
	}
	y = 0
	if l0 == y {
		z = y
		goto p
	}
	aY = *I(p.Add(a, u(l0)))
	if aY != 0 {
		z = y
		goto p
	}
	aZ = *I(p.Add(a, v(u(l0))+124))
	z = aZ
p:
	if z != 0 {
		b = x
		goto a
	}
	a0 = *I(p.Add(a, v(u(l0))+132))
	if a0 != 0 {
		b = x
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+1880))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 772, 4)))
	b = a2 & 1
	goto a
I:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	if ab == 0 {
		b = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ab
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	b = aW
	goto a
G:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	aa = aV & (l2 ^ -1)
	*I(p.Add(a, v(u(Z))+16)) = aa
	b = aa
	goto a
F:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	Y = aU | l2
	*I(p.Add(a, v(u(X))+16)) = Y
	b = Y
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 8
	b = 1
	goto a
D:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 4)))
	b = aT
	goto a
u:
	if u(l2+-33) < 4294967264 {
		b = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2024, 4))) = l2
	V = 1
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 60, 4)))
	if W == 0 {
		b = V
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, aR, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	b = V
	goto a
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2020, 4)))
	if u(aP) <= u(l2+-1) {
		b = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+2016)) = l2
	b = 1
	goto a
A:
	if u(l2+-16385) < 4294951423 {
		b = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2020, 4))) = l2
	aK = *I(p.Add(a, v(u(l0))+2016))
	if u(aK) <= u(l2) {
		goto aj
	}
	*I(p.Add(a, v(u(l0))+2016)) = l2
aj:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	aM = *I(p.Add(a, v(u(l0))+2328))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 80, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, aL, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	b = 1
	goto a
z:
	U = 0
	if l2 < U {
		b = U
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	*I(p.Add(a, v(u(l0))+2004)) = l2
	b = aJ
	goto a
y:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	b = aI
	goto a
E:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 4)))
	T = aH & (l2 ^ -1)
	*I(p.Add(a, v(u(l0))+1992)) = T
	b = T
	goto a
H:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 4)))
	*I(p.Add(a, v(u(l0))+1992)) = az | l2
	n = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(n))+8)) = l0 + 1992
	*I(p.Add(a, v(u(n))+4)) = 2
	*I(p.Add(a, u(n))) = 429435
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = au
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = aA
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = bc
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	aC = *I(p.Add(a, v(u(l0))+2324))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 72, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, aB, c+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	aG = *I(p.Add(a, v(u(l0))+1992))
	b = aG
	goto a
C:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2348, 4)))
	*I(p.Add(a, v(u(l0))+2348)) = l2
	b = ay
	goto a
B:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2348, 4)))
	b = ax
	goto a
f:
	return 0
e:
	g = 1
	goto d
W:
	if l2 == 0 {
		goto e
	}
	if 767 < l2 {
		goto e
	}
	if base.B2i32(e == 0)|base.B2i32(767 < e) != 0 {
		g = f
		goto d
	}
	goto e
X:
	C = l2
	goto Y
Z:
	D = 65277
	goto aa
ab:
	E = 65280
	goto ac
ad:
	F = e
	goto ae
af:
	o = 65279
	goto ag
ah:
	ah = l2 + -768
	q = 1
	if l2 == 256 {
		G = q
		goto j
	}
	ai = l2 + -65277
	aj = base.B2i32(u(ai) < 3)
	if u(ah) < 5 {
		G = aj
		goto j
	}
	if u(ai) <= 2 {
		G = aj
		goto j
	}
	ak = 0
	goto ai
j:
	if ag == 131071 {
		goto ak
	}
	if ag != 65536 {
		r = q
		goto i
	}
	if u(ah) < 5 {
		H = l2
		goto o
	}
	r = q
	goto i
ak:
	if G == 0 {
		r = q
		goto i
	}
	H = l2
	goto o
c:
	l = 1
	goto b
J:
	if h == 0 {
		goto c
	}
	if 767 < h {
		goto c
	}
	if base.B2i32(l2 == 0)|base.B2i32(767 < l2) != 0 {
		l = k
		goto b
	}
	goto c
K:
	N = h
	goto L
M:
	O = 65277
	goto N
O:
	P = 65280
	goto P
Q:
	Q = l2
	goto R
S:
	s = 65279
	goto T
U:
	aq = l2 + -768
	t = 1
	if l2 == 256 {
		R = t
		goto k
	}
	ar = l2 + -65277
	as = base.B2i32(u(ar) < 3)
	if u(aq) < 5 {
		R = as
		goto k
	}
	if u(ar) <= 2 {
		R = as
		goto k
	}
	at = 0
	goto V
k:
	if ap == 131071 {
		goto al
	}
	if ap != 65536 {
		w = t
		goto h
	}
	if u(aq) < 5 {
		S = l2
		goto m
	}
	w = t
	goto h
al:
	if R == 0 {
		w = t
		goto h
	}
	S = l2
	goto m
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cj, ck, cl, D, E, cm, c, cn, d, co, cp, cq, ah, aX, ai, t i
	var cr, aY, aZ, w, cs, a0, x, ct, a1, y, cu, a2, a3, a4, a5, a6 i
	var a7, a8, aj, a9, R, ak, ba, cv, cw, b, S, al, cx, cy, bb, cz i
	var am, z, cA, bc, bd, e, cB, cC, cD, be, cE, T, cF, cG, bf, an i
	var bg, bh, bi, ao, ap, g, bj, bk, aq, V, bl, bm, ar, as, bn, F i
	var bo, bp, bq, br, G, bs, H, at, f, au, bt, av, bu, aw, cH, J i
	var bv, K, W, X, Y, A, bw, L, N, cI, bx, ax, by, bz, Z, aa i
	var ay, bA, bB, ab, cJ, cK, h, k, az, aA, O, aB, bC, bD, bE, bF i
	var bG, bH, bI, P, l, n, o, ac, aC, ad, B, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, aD, bS, aE, bT, aF, bU, aG, bV, aH, bW, aI, aJ i
	var ae, aK, cL, cM, cN, cO, q, r, s, aL, C, aM, aN, aO, aP, bX i
	var cP, bY, bZ, cQ, cR, aQ, b0, cS, b1, cT, aR, b2, b3, b4, aS, aT i
	var cU, cV, b5 i
	var cW, aU, cX, b6, b7, b8, Q, cY, b9, cZ, ca, c0, af, cb, c1, cc j
	var c2, cd, aV, aW, c3, c4, ce, c5, c6, cf, c7, c8, ag, cg, c9, da j
	var ch, db, dc, ci j
	_, _, _, _, _ = cr, cs, ct, cu, cI
	Fn1421(m, l4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if l0 != 0 {
		D = l0
		goto h
	}
	ck = Fn1423(m, l4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	D = ck
h:
	E = Fn1423(m, l4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = Fn1423(m, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d = Fn1423(m, l4)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	cp = Fn1369(m, d, l3)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto b
	}
	ah = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aX+ai<<2+-4)), 0, 4)))
	cr = base.B2i32(65535 < u(t))
	if 65535 < u(t) {
		goto i
	}
	aY = ah
j:
	aZ = 0
	if 65535 < u(t) {
		goto k
	}
	w = t
l:
	cs = base.B2i32(255 < u(w))
	if 255 < u(w) {
		goto m
	}
	a0 = aZ
n:
	if 255 < u(w) {
		goto o
	}
	x = w
p:
	ct = base.B2i32(15 < u(x))
	if 15 < u(x) {
		goto q
	}
	a1 = 0
r:
	if 15 < u(x) {
		goto s
	}
	y = x
t:
	cu = base.B2i32(3 < u(y))
	if 3 < u(y) {
		goto u
	}
	a2 = 0
v:
	if 3 < u(y) {
		goto w
	}
	a3 = y
x:
	a4 = aY | base.B2i32(t != aZ) | a0 | a1 | a2 + base.B2i32(1 < u(a3))
	a5 = base.I32_rem_s(a4, i(32))
	a6 = ah - a5
	a7 = 0
	if a7 < ai {
		goto y
	}
	a8 = a7
z:
	aj = 32 - a4
	a9 = ah
	R = aX
	ak = a8
A:
	if ak == 0 {
		goto B
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = i(j(ba<<(uint(aj)%32)) | j(a9))
	a9 = i(u(ba)>>(uint(a5)%32)) & (i(u(a6)>>8) | a6)
	R = R + 4
	ak = ak + -1
	goto A
a:
	return 0
c:
	if l4 == 0 {
		goto d
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if b0 == 0 {
		goto C
	}
	*I(p.Add(a, v(u(l4))+36)) = b0 + -1
D:
	return aQ
b:
	aQ = 0
	goto c
i:
	aY = 16
	goto j
k:
	w = i(u(t) >> 16)
	goto l
m:
	a0 = 8
	goto n
o:
	x = i(u(w) >> 8)
	goto p
q:
	a1 = 4
	goto r
s:
	y = i(u(x) >> 4)
	goto t
u:
	a2 = 2
	goto v
w:
	a3 = i(u(y) >> 2)
	goto x
y:
	a8 = ai
	goto z
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	cv = Fn1476(m, c, l2, aj)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(d))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if S <= b {
		goto E
	}
	am = S
F:
	z = am - b
	cA = *I(p.Add(a, u(d)))
	bc = cA + b<<2
	if b == 1 {
		aU = 0
		goto G
	}
	cW = j(*U(p.Add(a, base.MemoryEA(m, v(u(bc+-8)), 0, 4))))
	aU = cW
G:
	bd = *I(p.Add(a, u(c)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bc+-4)), 0, 4)))
	cB = Fn1370(m, D, z)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = z
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = cD ^ be
	cE = *I(p.Add(a, u(D)))
	T = b + 1
	cF = Fn1370(m, E, T)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto b
	}
	bf = 2
	an = 0
	if an < z {
		goto H
	}
	bg = an
I:
	bh = 0
	if bh < b {
		goto J
	}
	bi = bh
K:
	ao = bd + z<<(uint(bf)%32)
	ap = an
	g = bd + am<<(uint(bf)%32) + -4
	bj = cE + z<<2
L:
	if ap == bg {
		goto M
	}
	bk = g + -4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aq == e {
		ab = -1
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if g != ao {
		goto N
	}
	b6 = 0
O:
	if e != 0 {
		goto P
	}
	Z = -1
Q:
	aa = V - Z*e
	ay = Z
	b7 = aU * (base.I64_extend_i32_u(Z) + 1)
R:
	b8 = b7 - aU
	if v(b8) <= v(base.I64_extend_i32_u(aa)<<32|b6) {
		ab = ay
		goto e
	}
	bA = ay + -1
	bB = aa + e
	if u(aa) <= u(bB) {
		aa = bB
		ay = bA
		b7 = b8
		goto R
	}
	ab = bA
e:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cK = *I(p.Add(a, u(d)))
	if 1 <= b {
		goto S
	}
	bG = 0
T:
	bH = *I(p.Add(a, u(E)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+b<<2)), 0, 4))) = bG
	bI = 0
	P = ao + -4
	if 1 <= T {
		goto U
	}
	aJ = 0
V:
	ae = bI
	aK = bi
W:
	if aK == 0 {
		goto X
	}
	cL = *I(p.Add(a, u(E)))
	cM = *I(p.Add(a, u(d)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM+ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cL+ae)), 0, 4))) = cN & (bI - aJ)
	ae = ae + 4
	aK = aK + -1
	goto W
E:
	al = b + 1
	cx = Fn1370(m, c, al)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	bb = (b-S)<<2 + 4
	if bb == 0 {
		goto Y
	}
	cz = *I(p.Add(a, u(c)))
	base.MemoryFill(m, cz+S<<2, i(0), bb)
Y:
	*I(p.Add(a, v(u(c))+4)) = al
	am = al
	goto F
H:
	bg = z
	goto I
J:
	bi = b
	goto K
M:
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = be
	bZ = 1
	if l1 == 0 {
		aQ = bZ
		goto c
	}
	cQ = Fn1478(m, l1, c, aj)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		aQ = bZ
		goto c
	}
	goto b
N:
	cX = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 4))))
	b6 = cX
	goto O
P:
	if u(aq) < u(e) {
		goto Z
	}
	bl = e
aa:
	bm = aq - bl
	ar = Fn1357(m, e)
	a = m.M
	if ar == 32 {
		bn = V
		F = e
		bo = bm
		goto ab
	}
	as = 32 - ar
	bn = V << (uint(as) % 32)
	F = e << (uint(as) % 32)
	bo = i(j(bm<<(uint(as)%32)) | j(i(u(V)>>(uint(ar)%32))))
ab:
	bp = 16
	bq = F << (uint(bp) % 32)
	br = F & 65535
	G = i(u(F) >> (uint(bp) % 32))
	bs = 0
	at = bn
	au = bo
	av = bs
	aw = bs
	H = at
	f = au
	bt = av
	bu = aw
ac:
	if i(u(f)>>16) == G {
		J = 65535
		goto ad
	}
	cH = base.I32_div_u_s(f, G)
	J = cH
ad:
	bv = J * G
	K = f - bv
	W = J * br
	X = bq * J
	Y = 0 - J
	A = bv
ae:
	if 65535 < u(K) {
		goto f
	}
	bw = 16
	if u(W) <= u(K<<(uint(bw)%32)|i(u(H)>>(uint(bw)%32))) {
		goto f
	}
	K = K + G
	W = W - br
	X = X - bq
	Y = Y + 1
	A = A - G
	goto ae
Z:
	bl = 0
	goto aa
af:
	if u(f) < u(L+(A+N)) {
		goto ag
	}
	bz = 0
ah:
	Z = bz - Y | bt
	goto Q
f:
	L = base.B2i32(u(H) < u(X))
	N = i(u(W) >> 16)
	cI = base.B2i32(u(f) < u(L+(A+N)))
	if bu&1 != 0 {
		goto af
	}
	if u(f) < u(L+(A+N)) {
		goto ai
	}
	bx = 0
aj:
	ax = 16
	if u(f) < u(L+(A+N)) {
		goto ak
	}
	by = 0
al:
	at = H << (uint(ax) % 32)
	au = (bx-L+(K-N))<<(uint(ax)%32) | i(u(H-X)>>(uint(ax)%32))
	av = (by - Y) << 16
	aw = 1
	H = at
	f = au
	bt = av
	bu = aw
	goto ac
ai:
	bx = F
	goto aj
ak:
	by = -1
	goto al
ag:
	bz = -1
	goto ah
S:
	Q = base.I64_extend_i32_u(ab)
	h = cJ
	k = cK
	az = b
	aA = 0
am:
	if 3 < u(az) {
		goto an
	}
	O = 0
	aB = aA
ao:
	if b&3<<2 == O {
		bG = aB
		goto T
	}
	cY = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+O)), 0, 4))))
	b9 = cY*Q + base.I64_extend_i32_u(aB)
	*U(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 4))) = u(b9)
	O = O + 4
	aB = base.I32_wrap_i64(j(v(b9) >> 32))
	goto ao
an:
	cZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	ca = cZ*Q + base.I64_extend_i32_u(aA)
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(ca)
	bC = 4
	c0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+bC)), 0, 4))))
	af = 32
	cb = c0*Q + j(v(ca)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+bC)), 0, 4))) = u(cb)
	bD = 8
	c1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+bD)), 0, 4))))
	cc = c1*Q + j(v(cb)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+bD)), 0, 4))) = u(cc)
	bE = 12
	c2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+bE)), 0, 4))))
	cd = c2*Q + j(v(cc)>>(uint(af)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+bE)), 0, 4))) = u(cd)
	bF = 16
	h = h + bF
	k = k + bF
	az = az + -4
	aA = base.I32_wrap_i64(j(v(cd) >> (uint(af) % 64)))
	goto am
U:
	l = P
	n = P
	o = bH
	ac = 0
	aC = T
ap:
	if 3 < u(aC) {
		goto aq
	}
	ad = ac
	B = 0
ar:
	if T&3<<2 == B {
		aJ = ad
		goto V
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n+B)), 0, 4)))
	bK = bJ - ad
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+B)), 0, 4))) = bK - bL
	ad = base.B2i32(u(bK) < u(bL)) + base.B2i32(u(bJ) < u(ad))
	B = B + 4
	goto ar
aq:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bN = bM - ac
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bN - bO
	if u(bM) < u(ac) {
		goto as
	}
	bP = 0
at:
	bQ = 4
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+bQ)), 0, 4)))
	aD = bP - base.B2i32(u(bN) < u(bO)) + bR
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(o+bQ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = aD - bS
	aE = 8
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(n+aE)), 0, 4)))
	aF = bT - base.B2i32(u(aD) < u(bS)) - base.B2i32(u(bR) < u(aD))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(o+aE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aE)), 0, 4))) = aF - bU
	aG = 12
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+aG)), 0, 4)))
	aH = bV - base.B2i32(u(aF) < u(bU)) - base.B2i32(u(bT) < u(aF))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(o+aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+aG)), 0, 4))) = aH - bW
	aI = 16
	l = l + aI
	n = n + aI
	o = o + aI
	ac = base.B2i32(u(bV) < u(aH)) + base.B2i32(u(aH) < u(bW))
	aC = aC + -4
	goto ap
as:
	bP = -1
	goto at
X:
	cO = *I(p.Add(a, u(E)))
	if 1 <= b {
		goto au
	}
	bX = 0
av:
	cP = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = bX + cP
	bY = bj + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4))) = ab - aJ
	ao = P
	ap = ap + 1
	g = bk
	bj = bY
	goto L
au:
	q = P
	r = P
	s = cO
	aV = 0
	aL = b
aw:
	if 3 < u(aL) {
		goto ax
	}
	aW = aV
	C = 0
ay:
	if b&3<<2 == C {
		goto az
	}
	c3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+C)), 0, 4))))
	c4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+C)), 0, 4))))
	ce = aW + c3 + c4
	*U(p.Add(a, base.MemoryEA(m, v(u(q+C)), 0, 4))) = u(ce)
	aW = j(v(ce) >> 32)
	C = C + 4
	goto ay
ax:
	c5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))))
	c6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))))
	cf = aV + c5 + c6
	*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = u(cf)
	aM = 4
	c7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+aM)), 0, 4))))
	c8 = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+aM)), 0, 4))))
	ag = 32
	cg = c7 + c8 + j(v(cf)>>(uint(ag)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(q+aM)), 0, 4))) = u(cg)
	aN = 8
	c9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+aN)), 0, 4))))
	da = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+aN)), 0, 4))))
	ch = c9 + da + j(v(cg)>>(uint(ag)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(q+aN)), 0, 4))) = u(ch)
	aO = 12
	db = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+aO)), 0, 4))))
	dc = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+aO)), 0, 4))))
	ci = db + dc + j(v(ch)>>(uint(ag)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(q+aO)), 0, 4))) = u(ci)
	aP = 16
	q = q + aP
	r = r + aP
	s = s + aP
	aV = j(v(ci) >> (uint(ag) % 64))
	aL = aL + -4
	goto aw
az:
	bX = base.I32_wrap_i64(aW)
	goto av
d:
	goto D
C:
	cS = *I(p.Add(a, v(u(l4))+24))
	b1 = cS + -1
	*I(p.Add(a, v(u(l4))+24)) = b1
	cT = *I(p.Add(a, v(u(l4))+20))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(cT+b1<<2)), 0, 4)))
	b2 = *I(p.Add(a, v(u(l4))+32))
	if u(b2) <= u(aR) {
		goto g
	}
	b3 = *I(p.Add(a, v(u(l4))+12))
	b4 = aR - b2
	*I(p.Add(a, v(u(l4))+12)) = b3 + b4
	aS = b4
	aT = (b3 + -1) & 15
aA:
	if aS == 0 {
		goto g
	}
	if aT != 0 {
		goto aB
	}
	cU = *I(p.Add(a, v(u(l4))+4))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = cV
	b5 = 15
aC:
	aS = aS + 1
	aT = b5
	goto aA
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = aR
	goto d
aB:
	b5 = aT + -1
	goto aC
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, J, t, w, g, x, j, n, e, K, o, L, b, y, N, d i
	var O, f, P, k, Q, l, R, S, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, z, aK, aL, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, A, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, c, B, bk, C, bl, q i
	var D, E, F, r, s, bm, bn, G, bo i
	H = Fn2069(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		w = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = w
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = w
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 0
		return 1
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	n = *I(p.Add(a, v(u(x))+128))
	e = 0
	if l3 != 0 {
		b = l3
		y = e
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = Fn1416(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o != 0 {
		b = o
		y = o
		goto d
	}
	return 0
a:
	return 0
d:
	Fn1421(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = Fn1423(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = Fn1423(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = Fn1423(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		c = e
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if S == 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(l2))+8))
	U = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, d, T, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = e
		goto b
	}
	W = Fn1449(m, f, d, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = e
		goto b
	}
	Y = Fn1443(m, d, d, f, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = e
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ab = Fn1443(m, f, d, aa, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	c = e
b:
	if b == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if B == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+36)) = B + -1
j:
	Fn1420(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return c
c:
	z = *I(p.Add(a, v(u(l2))+12))
	aK = *I(p.Add(a, v(u(l2))+20))
	if aK == 0 {
		goto k
	}
	aL = Fn1369(m, d, z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto f
	}
	c = e
	goto b
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if ad == 0 {
		goto l
	}
	ae = *I(p.Add(a, v(u(l2))+16))
	af = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, f, ae, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		c = e
		goto b
	}
	ah = *I(p.Add(a, v(u(l2))+8))
	ai = Fn1443(m, d, ah, f, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		c = e
		goto b
	}
	ak = *I(p.Add(a, v(u(l2))+8))
	al = Fn1446(m, k, ak, f, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = e
		goto b
	}
	an = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, d, k, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = e
		goto b
	}
	ap = Fn1449(m, d, f, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = e
		goto b
	}
	ar = Fn1443(m, f, d, f, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto c
	}
	c = e
	goto b
l:
	at = *I(p.Add(a, v(u(l2))+8))
	au = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, d, at, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = e
		goto b
	}
	aw = Fn1449(m, f, d, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = e
		goto b
	}
	ay = Fn1443(m, d, d, f, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = e
		goto b
	}
	aA = *I(p.Add(a, v(u(l2))+16))
	aB = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, f, aA, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		c = e
		goto b
	}
	aD = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, f, f, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = e
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+68))
	aG = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, f, f, aF, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = e
		goto b
	}
	aI = Fn1443(m, f, f, d, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = e
		goto b
	}
	goto c
f:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aR = Fn1449(m, aQ, d, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		c = e
		goto b
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = h
	aT = *I(p.Add(a, v(u(l2))+12))
	aU = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, l, aT, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		c = h
		goto b
	}
	aW = *I(p.Add(a, v(u(l2))+8))
	aX = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, k, aW, l, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = h
		goto b
	}
	aZ = Fn1450(m, k, k, 2, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = h
		goto b
	}
	a1 = Fn1449(m, d, k, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = h
		goto b
	}
	a3 = *I(p.Add(a, v(u(l1))+8))
	a4 = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, a3, f, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		c = h
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+8))
	a6 = Fn1446(m, A, A, d, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		c = h
		goto b
	}
	a8 = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, d, l, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = h
		goto b
	}
	ba = Fn1450(m, l, d, 3, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		c = h
		goto b
	}
	bc = *I(p.Add(a, v(u(l1))+8))
	bd = Fn1446(m, d, k, bc, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		c = h
		goto b
	}
	bf = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, f, d, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		c = h
		goto b
	}
	bh = *I(p.Add(a, v(u(l1))+12))
	bi = Fn1446(m, bh, d, l, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = base.B2i32(bi != 0)
	goto b
k:
	aN = *I(p.Add(a, v(u(l2))+16))
	aO = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, z, aN, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		c = e
		goto b
	}
	goto f
e:
	goto j
i:
	bk = *I(p.Add(a, v(u(b))+24))
	C = bk + -1
	*I(p.Add(a, v(u(b))+24)) = C
	bl = *I(p.Add(a, v(u(b))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bl+C<<2)), 0, 4)))
	D = *I(p.Add(a, v(u(b))+32))
	if u(D) <= u(q) {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = q - D
	*I(p.Add(a, v(u(b))+12)) = E + F
	r = F
	s = (E + -1) & 15
m:
	if r == 0 {
		goto g
	}
	if s != 0 {
		goto n
	}
	bm = *I(p.Add(a, v(u(b))+4))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bn
	G = 15
o:
	r = r + 1
	s = G
	goto m
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = q
	goto e
n:
	G = s + -1
	goto o
}
func Fn3343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, l, D, n, E, F, G, o, H, J, K, q, L, N, r i
	var O, g, s, P, Q, R, T, U, t, V, W, X, Y, Z, w, aa i
	var x, h, y, ab, ac, ad, ae, j, z, k, af, e, ag, ah, ai, aj i
	var ak, al, A, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, C, aG, f i
	d = l2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	switch l1 + -4097 {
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
	default:
	}
	if 13 < u(l1) {
		goto e
	}
	l = 1
	if l<<(uint(l1)%32)&2212 != 0 {
		f = l
		goto d
	}
	if l1 == 1 {
		goto r
	}
	if l1 != 13 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = D
b:
	return 1
d:
	return f
e:
	f = -2
	goto d
r:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if at == 64 {
		goto c
	}
	au = *I(p.Add(a, u(l3)))
	if au == 416 {
		goto c
	}
	av = *I(p.Add(a, u(l3)))
	if av == 675 {
		goto c
	}
	aw = *I(p.Add(a, u(l3)))
	if aw == 672 {
		goto c
	}
	ax = *I(p.Add(a, u(l3)))
	if ax == 673 {
		goto c
	}
	ay = *I(p.Add(a, u(l3)))
	if ay == 674 {
		goto c
	}
	az = *I(p.Add(a, u(l3)))
	if az == 1096 {
		goto c
	}
	aA = *I(p.Add(a, u(l3)))
	if aA == 1097 {
		goto c
	}
	aB = *I(p.Add(a, u(l3)))
	if aB == 1098 {
		goto c
	}
	aC = *I(p.Add(a, u(l3)))
	if aC == 1099 {
		goto c
	}
	aD = *I(p.Add(a, u(l3)))
	if aD == 1143 {
		goto c
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 527170, 355, 304973)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 16, 138, C, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return 0
q:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	return as
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn3734(m, ap, 527170, 341)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = l3
	if l3 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	goto b
o:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ao
	goto b
n:
	if d < 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	return 1
m:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = an
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	goto b
k:
	A = -2
	if d != A {
		goto t
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))))
	return am
j:
	g = -2
	if d != g {
		goto u
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if s != -1 {
		f = s
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+72))
	Q = Fn3130(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 36, 4)))
	return i(u(T)>>12) & 1
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 527170, 264, 304973)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 16, 139, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
h:
	n = Fn1922(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 527170, 255, 304973)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 16, 141, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
w:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn2032(m, J)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*I(p.Add(a, u(c))) = n
		goto b
	}
a:
	return 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = d
	goto b
u:
	if u(d+-2) < 4294967293 {
		f = g
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	if d == -1 {
		goto x
	}
	U = *I(p.Add(a, v(u(l0))+72))
	t = Fn3130(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+72))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	if X == 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 527170, 290, 304973)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 524556, w, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
x:
	ak = *I(p.Add(a, v(u(c))+8))
	Fn1987(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	goto b
y:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if x == 0 {
		f = g
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	y = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if ab != 1 {
		j = y
		goto f
	}
	ac = *I(p.Add(a, u(h)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad != 1 {
		j = y
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	j = base.B2i32(ae == 0)
f:
	if j != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+8))
	if z != 0 {
		e = z
		goto g
	}
	k = Fn1988(m, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = k
	if k != 0 {
		e = k
		goto g
	}
	return 0
g:
	if d != 0 {
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
		*I(p.Add(a, v(u(e))+36)) = ag | 4096
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
		*I(p.Add(a, v(u(e))+56)) = ah + 1
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(e))+36)) = ai & -4097
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	*I(p.Add(a, v(u(e))+56)) = aj + 1
	goto b
t:
	if u(d+-3) < 4294967294 {
		f = A
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(d)
	goto b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l3
	goto b
}
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, J, q, aW, aj, ak, al, z, g, K, L, am, aX, N, aY, aZ i
	var a0, an, ao, a1, a2, a3, O, a4, a5, ap, a6, a7, a8, a9, ba, bb i
	var aq, bc, r, P, s, bd, ar, as, at, A, h, Q, R, au, be, S i
	var bf, bg, bh, av, aw, bi, bj, bk, T, t, U, w, bl, ax, ay, az i
	var C, j, V, W, aA, bm, X, bn, bo, bp, aB, aC, bq, br, bs, Y i
	var bt, bu, aD, bv, aE, d, bw, b, bx, by, Z, bz, k, bA, bB, bC i
	var aa, bD, x, ab, y, bE, aF, aG, aH, D, l, ac, ad, aI, bF, ae i
	var bG, bH, bI, aJ, aK, bJ, bK, bL, af, e, n, bM, bN, bO, aL, bP i
	var bQ, bR, bS, bT, bU, bV, aM, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, f, aN, cf, cg, ch, ci i
	var aO, cj, ck, cl, E, cm, cn, aP, co, c, F, G, H, aQ, cp, aR i
	var cq, ag, aS, aT, aU, ah, ai, cr, cs, aV, ct, cu i
	_, _, _, _ = aX, be, bm, bF
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = J + -1
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if aW&4 == 0 {
		goto n
	}
	aj = *I(p.Add(a, v(u(o))+8))
	ak = 0
	if ak < aj {
		goto o
	}
	al = ak
p:
	z = 0
	g = z
	K = z
	L = z
	am = z
q:
	if al == g {
		goto r
	}
	aX = base.B2i32(q == g)
	if q == g {
		goto s
	}
	N = am
t:
	aY = *I(p.Add(a, u(o)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+K)), 0, 4)))
	a0 = Fn1357(m, aZ)
	a = m.M
	if q == g {
		goto u
	}
	an = 0
v:
	g = g + 1
	K = K + 4
	L = (N^-1)&32 + L + an
	am = N
	goto q
w:
	a7 = *I(p.Add(a, v(u(l3))+20))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	a9 = Fn1388(m, a7, a8)
	a = m.M
	if 0 < a9 {
		goto x
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 526095, 726, 70473)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aq = 0
	Fn2574(m, 4, 101, aq, aq)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	return -1
c:
	if O < 16385 {
		goto w
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 526095, 721, 70473)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ap = 0
	Fn2574(m, 4, 105, ap, ap)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return -1
n:
	if J != 0 {
		goto y
	}
	O = 0
	goto c
o:
	al = aj
	goto p
r:
	if J != 0 {
		goto z
	}
	ao = 0
A:
	O = ao
	goto c
s:
	N = -1
	goto t
u:
	an = a0
	goto v
z:
	ao = L
	goto A
y:
	a1 = *I(p.Add(a, u(o)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+q<<2)), 0, 4)))
	a3 = Fn1357(m, a2)
	a = m.M
	O = a3 + q<<5
	goto c
a:
	return 0
x:
	r = *I(p.Add(a, v(u(l3))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = P + -1
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if bd&4 == 0 {
		goto B
	}
	ar = *I(p.Add(a, v(u(r))+8))
	as = 0
	if as < ar {
		goto C
	}
	at = as
D:
	A = 0
	h = A
	Q = A
	R = A
	au = A
E:
	if at == h {
		goto F
	}
	be = base.B2i32(s == h)
	if s == h {
		goto G
	}
	S = au
H:
	bf = *I(p.Add(a, u(r)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+Q)), 0, 4)))
	bh = Fn1357(m, bg)
	a = m.M
	if s == h {
		goto I
	}
	av = 0
J:
	h = h + 1
	Q = Q + 4
	R = (S^-1)&32 + R + av
	au = S
	goto E
h:
	aE = 0
	d = -1
	bw = *I(p.Add(a, v(u(l3))+4))
	b = Fn1416(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
	F = aE
	G = d
	H = 0
d:
	if b == 0 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aQ == 0 {
		goto L
	}
	*I(p.Add(a, v(u(b))+36)) = aQ + -1
M:
	Fn1420(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn3736(m, F, H, 526095, 807)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return G
e:
	if T < 3073 {
		goto h
	}
	t = *I(p.Add(a, v(u(l3))+24))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = U + -1
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if bl&4 == 0 {
		goto N
	}
	ax = *I(p.Add(a, v(u(t))+8))
	ay = 0
	if ay < ax {
		goto O
	}
	az = ay
P:
	C = 0
	j = C
	V = C
	W = C
	aA = C
Q:
	if az == j {
		goto R
	}
	bm = base.B2i32(w == j)
	if w == j {
		goto S
	}
	X = aA
T:
	bn = *I(p.Add(a, u(t)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+V)), 0, 4)))
	bp = Fn1357(m, bo)
	a = m.M
	if w == j {
		goto U
	}
	aB = 0
V:
	j = j + 1
	V = V + 4
	W = (X^-1)&32 + W + aB
	aA = X
	goto Q
B:
	if P != 0 {
		goto W
	}
	T = 0
	goto e
C:
	at = ar
	goto D
F:
	if P != 0 {
		goto X
	}
	aw = 0
Y:
	T = aw
	goto e
G:
	S = -1
	goto H
I:
	av = bh
	goto J
X:
	aw = R
	goto Y
W:
	bi = *I(p.Add(a, u(r)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+s<<2)), 0, 4)))
	bk = Fn1357(m, bj)
	a = m.M
	T = bk + s<<5
	goto e
f:
	if Y < 65 {
		goto h
	}
	Fn2571(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2573(m, 526095, 733, 70473)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = 0
	Fn2574(m, 4, 101, aD, aD)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	return -1
N:
	if U != 0 {
		goto Z
	}
	Y = 0
	goto f
O:
	az = ax
	goto P
R:
	if U != 0 {
		goto aa
	}
	aC = 0
ab:
	Y = aC
	goto f
S:
	X = -1
	goto T
U:
	aB = bp
	goto V
aa:
	aC = W
	goto ab
Z:
	bq = *I(p.Add(a, u(t)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+w<<2)), 0, 4)))
	bs = Fn1357(m, br)
	a = m.M
	Y = bs + w<<5
	goto f
K:
	Fn1421(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = Fn1423(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = Fn1423(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if k != 0 {
		goto ac
	}
	Fn2571(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn2573(m, 526095, 744, 70473)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 4, 524291, aa, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	F = 0
	G = d
	H = aa
	goto d
ac:
	x = *I(p.Add(a, v(u(l3))+20))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = ab + -1
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if bE&4 == 0 {
		goto ad
	}
	aF = *I(p.Add(a, v(u(x))+8))
	aG = 0
	if aG < aF {
		goto ae
	}
	aH = aG
af:
	D = 0
	l = D
	ac = D
	ad = D
	aI = D
ag:
	if aH == l {
		goto ah
	}
	bF = base.B2i32(y == l)
	if y == l {
		goto ai
	}
	ae = aI
aj:
	bG = *I(p.Add(a, u(x)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+ac)), 0, 4)))
	bI = Fn1357(m, bH)
	a = m.M
	if y == l {
		goto ak
	}
	aJ = 0
al:
	l = l + 1
	ac = ac + 4
	ad = (ae^-1)&32 + ad + aJ
	aI = ae
	goto ag
g:
	e = base.I32_div_s(af+7, i(8))
	n = Fn3730(m, e, 526095, 748)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if n == 0 {
		F = aE
		G = d
		H = e
		goto d
	}
	if l0 <= e {
		goto am
	}
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 526095, 757, 70473)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aL = 0
	Fn2574(m, 4, 108, aL, aL)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c = d
b:
	F = n
	G = c
	H = e
	goto d
ad:
	if ab != 0 {
		goto an
	}
	af = 0
	goto g
ae:
	aH = aF
	goto af
ah:
	if ab != 0 {
		goto ao
	}
	aK = 0
ap:
	af = aK
	goto g
ai:
	ae = -1
	goto aj
ak:
	aJ = bI
	goto al
ao:
	aK = ad
	goto ap
an:
	bJ = *I(p.Add(a, u(x)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+y<<2)), 0, 4)))
	bL = Fn1357(m, bK)
	a = m.M
	af = bL + y<<5
	goto g
am:
	bQ = Fn1374(m, l1, l0, Z)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		c = d
		goto b
	}
	bS = *I(p.Add(a, v(u(l3))+20))
	bT = Fn1388(m, Z, bS)
	a = m.M
	if bT < 0 {
		goto aq
	}
	Fn2571(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn2573(m, 526095, 765, 70473)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aM = 0
	Fn2574(m, 4, 132, aM, aM)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = d
	goto b
aq:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 1))))
	if bX&2 == 0 {
		goto ar
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	bZ = *I(p.Add(a, v(u(l3))+20))
	b0 = Fn1466(m, l3+96, bY, bZ, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		c = d
		goto b
	}
ar:
	b2 = *I(p.Add(a, v(u(l3))+24))
	b3 = *I(p.Add(a, v(u(l3))+20))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	b5 = *I(p.Add(a, v(u(l3))+12))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 24, 4)))
	b7 = m.T0[b6].(func(*base.Module, i, i, i, i, i, i) i)(m, k, Z, b2, b3, b, b4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		c = d
		goto b
	}
	if l4 != 5 {
		goto j
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if ca&15 == 12 {
		goto j
	}
	cb = *I(p.Add(a, v(u(l3))+20))
	cc = Fn1439(m, k, cb, k)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		c = d
		goto b
	}
j:
	if 0 <= e {
		goto as
	}
	f = -1
at:
	if f < 0 {
		c = d
		goto b
	}
	aN = -1
	switch l4 + aN {
	case 0:
		goto au
	default:
	case 2:
		goto av
	case 4:
		goto aw
	}
	Fn2571(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn2573(m, 526095, 798, 70473)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = 0
	Fn2574(m, 4, 118, aO, aO)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = aN
	goto b
as:
	ce = Fn1378(m, k, n, e, 0, 1)
	a = m.M
	f = ce
	goto at
k:
	c = f
	goto b
l:
	if -1 < E {
		c = E
		goto b
	}
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 526095, 802, 70473)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aP = 0
	Fn2574(m, 4, 114, aP, aP)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = E
	goto b
au:
	ck = Fn4674(m, l2, e, n, f, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	E = ck
	goto l
av:
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, l2, n, f)
	goto k
aw:
	cf = Fn4737(m, l2, e, n, f, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	E = cf
	goto l
i:
	goto M
L:
	cp = *I(p.Add(a, v(u(b))+24))
	aR = cp + -1
	*I(p.Add(a, v(u(b))+24)) = aR
	cq = *I(p.Add(a, v(u(b))+20))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(cq+aR<<2)), 0, 4)))
	aS = *I(p.Add(a, v(u(b))+32))
	if u(aS) <= u(ag) {
		goto m
	}
	aT = *I(p.Add(a, v(u(b))+12))
	aU = ag - aS
	*I(p.Add(a, v(u(b))+12)) = aT + aU
	ah = aU
	ai = (aT + -1) & 15
ax:
	if ah == 0 {
		goto m
	}
	if ai != 0 {
		goto ay
	}
	cr = *I(p.Add(a, v(u(b))+4))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cs
	aV = 15
az:
	ah = ah + 1
	ai = aV
	goto ax
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = ag
	goto i
ay:
	aV = ai + -1
	goto az
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aL, d, c, ag, A, ah, ai, aM, aj, ak, al, aN, C, am, an, aO i
	var ao, ap, D, aq, aP, aQ, aR, aS, E, o, ar, aT, e, aU, aV, as i
	var aW, aX, F, aY, aZ, G, K, L, q, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, N, at, au, bb, bc, bd, O, be, bf, bg, bh, bi i
	var bj, bk, bl, av, bm, bn, bo, bp, bq, br, bs, bt, P, f, g, Q i
	var R, r, S, bu, bv, bw, aw, ax, ay, az, T, s, U, bx, by, bz i
	var aA, k, V, W, t, X, bA, bB, bC, aB, aC, aD, aE, Y, w, Z i
	var bD, bE, bF, aF, l, aa, ab, x, ac, bG, bH, bI, aG, aH, aI, aJ i
	var ad, y, ae, bJ, bK, bL, aK, z, bM, bN, bO, bP, af, bQ, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ j
	aL = m.G0
	d = aL - 160
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))) = 16
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 8)))
	*J(p.Add(a, v(u(d))+48)) = bS
	ag = c + 68
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, v(u(d))+56)) = bT
	A = 0
	ah = 1
j:
	ai = c + 75 + A
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aj = ah + aM
	*B(p.Add(a, u(ai))) = b(aj)
	ak = A + -1
	if ak != -16 {
		A = ak
		ah = i(u(aj) >> 8)
		goto j
	}
	bU = *J(p.Add(a, u(ag)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = bU
	bV = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(d))+64)) = bV
	al = c + 60
	aN = *I(p.Add(a, v(u(c))+20))
	if aN == 16 {
		D = 32
		goto k
	}
	C = 0
	am = 1
l:
	an = c + 75 + C
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ao = am + aO
	*B(p.Add(a, u(an))) = b(ao)
	ap = C + -1
	if ap != -16 {
		C = ap
		am = i(u(ao) >> 8)
		goto l
	}
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = bW
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, v(u(d))+80)) = bX
	D = 48
k:
	aq = 0
	aP = *I(p.Add(a, u(c)))
	aQ = Fn2724(m, aP, d, d+104, d+48, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		n = aq
		goto f
	}
	aS = *I(p.Add(a, v(u(d))+104))
	if aS != D {
		n = aq
		goto f
	}
	E = c + 28
	o = *I(p.Add(a, v(u(c))+20))
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, E, d, o)
m:
	ar = d + o
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(ar+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = bZ
	aT = *I(p.Add(a, v(u(c))+24))
	if aT == 0 {
		goto n
	}
	if l3 != 0 {
		goto i
	}
	if l1 != 0 {
		goto i
	}
	if l5 == 0 {
		goto g
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = 16
	base.MemoryFill(m, d+112, i(0), i(48))
	e = c + 96
	base.MemoryFill(m, e, i(0), i(48))
	aU = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 147, 1))) = b(aU)
	aV = 1
	*B(p.Add(a, v(u(d))+131)) = b(aV)
	if o == 16 {
		goto o
	}
	as = 48
p:
	aW = Fn7370(m, c, e, d+112, as)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(F)
	*H(p.Add(a, v(u(c))+80)) = h(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 8
	aY = i(*B(p.Add(a, v(u(c))+20)))
	aZ = aY + 16
	*B(p.Add(a, v(u(c))+83)) = b(aZ)
	if l3 != 0 {
		goto q
	}
	G = F
r:
	if l1 != 0 {
		goto s
	}
	K = 0
t:
	if l5 != 0 {
		goto u
	}
	L = 0
v:
	q = G + K + L
	*B(p.Add(a, v(u(c))+79)) = b(q)
	a0 = i(u(q) >> 8)
	*B(p.Add(a, v(u(c))+78)) = b(a0)
	a1 = i(u(q) >> 16)
	*B(p.Add(a, v(u(c))+77)) = b(a1)
	a2 = i(u(q) >> 24)
	*B(p.Add(a, v(u(c))+76)) = b(a2)
	a3 = Fn7371(m, c, l1, K)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto b
	}
	a5 = Fn7371(m, c, l5, L)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto b
	}
	a7 = Fn7371(m, c, l3, G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto b
	}
	a9 = Fn7371(m, c, 14761732, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+92))
	if N == 0 {
		goto w
	}
	at = c + 76
	au = 16 - N
	if au == 0 {
		goto x
	}
	base.MemoryFill(m, at+N, i(0), au)
x:
	bb = Fn7372(m, c, at)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto b
	}
w:
	bd = *I(p.Add(a, u(c)))
	O = 0
	be = Fn2723(m, bd, O, O, e, O, -1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto b
	}
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, v(u(c))+20))
	bi = Fn2724(m, bg, e, d+108, e+bh, 16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto b
	}
	bk = *I(p.Add(a, v(u(d))+108))
	if bk != 16 {
		goto b
	}
	bl = *I(p.Add(a, u(c)))
	av = c + 112
	bm = Fn2724(m, bl, av, d+108, e, 16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto b
	}
	bo = *I(p.Add(a, v(u(d))+108))
	if bo != 16 {
		goto b
	}
	bp = *I(p.Add(a, v(u(c))+20))
	if bp == 16 {
		goto g
	}
	bq = *I(p.Add(a, u(c)))
	br = Fn2724(m, bq, c+128, d+108, av, 16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	bt = *I(p.Add(a, v(u(d))+108))
	if bt == 16 {
		goto g
	}
b:
	n = 0
f:
	m.G0 = d + 160
	return n
a:
	return 0
h:
	z = 0
	bM = *I(p.Add(a, u(c)))
	bN = Fn2723(m, bM, z, z, E, z, -1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		n = z
		goto f
	}
	bP = *I(p.Add(a, v(u(c))+4))
	af = 0
	bQ = Fn2723(m, bP, af, af, E, af, -1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = base.B2i32(bQ != 0)
	goto f
n:
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(c))+20))
	if u(l2) < u(k) {
		goto y
	}
	V = k
z:
	if 32 < u(V) {
		goto c
	}
	W = V
	t = c + 28
	X = l1
A:
	if W == 0 {
		goto B
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	bC = bA ^ bB
	*B(p.Add(a, u(t))) = b(bC)
	aB = 1
	W = W + -1
	t = t + aB
	X = X + aB
	goto A
g:
	if l2 == 0 {
		goto h
	}
	P = c + 96
	f = *I(p.Add(a, v(u(l0))+132))
	if P == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(c))+20))
	if u(f) < u(g) {
		goto C
	}
	Q = g
D:
	if 32 < u(Q) {
		goto d
	}
	R = Q
	r = c + 28
	S = P
E:
	if R == 0 {
		goto F
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	bw = bu ^ bv
	*B(p.Add(a, u(r))) = b(bw)
	aw = 1
	R = R + -1
	r = r + aw
	S = S + aw
	goto E
o:
	as = 32
	goto p
q:
	G = l4
	goto r
s:
	K = l2
	goto t
u:
	L = l6
	goto v
d:
	goto h
C:
	Q = f
	goto D
F:
	if u(f) <= u(g) {
		goto d
	}
	ax = f - g
	ay = 16
	if u(ax) < u(ay) {
		goto G
	}
	az = ay
H:
	T = az
	s = c + 60
	U = P + g
I:
	if T == 0 {
		goto d
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	bz = bx ^ by
	*B(p.Add(a, u(s))) = b(bz)
	aA = 1
	T = T + -1
	s = s + aA
	U = U + aA
	goto I
G:
	az = ax
	goto H
J:
	if l3 == 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(c))+20))
	if u(l4) < u(l) {
		goto K
	}
	aa = l
L:
	if 32 < u(aa) {
		goto e
	}
	ab = aa
	x = c + 28
	ac = l3
M:
	if ab == 0 {
		goto N
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bI = bG ^ bH
	*B(p.Add(a, u(x))) = b(bI)
	aG = 1
	ab = ab + -1
	x = x + aG
	ac = ac + aG
	goto M
c:
	goto J
y:
	V = l2
	goto z
B:
	if u(l2) <= u(k) {
		goto c
	}
	aC = l2 - k
	aD = 16
	if u(aC) < u(aD) {
		goto O
	}
	aE = aD
P:
	Y = aE
	w = c + 60
	Z = l1 + k
Q:
	if Y == 0 {
		goto c
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	bF = bD ^ bE
	*B(p.Add(a, u(w))) = b(bF)
	aF = 1
	Y = Y + -1
	w = w + aF
	Z = Z + aF
	goto Q
O:
	aE = aC
	goto P
e:
	goto h
K:
	aa = l4
	goto L
N:
	if u(l4) <= u(l) {
		goto e
	}
	aH = l4 - l
	aI = 16
	if u(aH) < u(aI) {
		goto R
	}
	aJ = aI
S:
	ad = aJ
	y = c + 60
	ae = l3 + l
T:
	if ad == 0 {
		goto e
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	bL = bJ ^ bK
	*B(p.Add(a, u(y))) = b(bL)
	aK = 1
	ad = ad + -1
	y = y + aK
	ae = ae + aK
	goto T
R:
	aJ = aH
	goto S
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, c, w, e, ag, ah, ai, aj, x, f, ak, l, y, z, A, al i
	var B, C, E, am, an, F, g, ao, n, G, ap, H, o, aq, q, I i
	var J, K, ar, L, N, O, as, at, P, h, au, r, Q, R, av, aw i
	var j, S, T, ax, ay, az, U, aA, aB, aC, s, b, t, aD, aE, aF i
	var V, W, X, Y, aG, Z, aH, aI, aJ i
	var aV, aW, aK, aa, aL, ab, aX, aY, aM, k, aN, aZ, a0, aO, aP, ac d
	var a1, a2, aQ, aR, a3, a4, a5, a6, aS, ad, aT, ae, aU d
	if l0 == l1 {
		aJ = l2
		goto i
	}
	af = l1 - l0
	c = af >> 3
	if c < 2 {
		goto j
	}
	w = i(u(c+-2) >> 1)
	e = w
k:
	if u(w) < u(e) {
		goto c
	}
	ag = 3
	ah = l0 + e<<(uint(ag)%32)
	ai = 1
	aj = e << (uint(ai) % 32)
	x = aj | ai
	f = l0 + x<<(uint(ag)%32)
	ak = aj + 2
	if ak < c {
		goto l
	}
	l = f
	y = x
d:
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	if base.F64_lt(aK, aa) != 0 {
		goto c
	}
	A = l
	B = ah
	E = y
	ab = aK
	z = A
	al = B
	C = E
	aL = ab
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = aL
	if w < C {
		goto n
	}
	am = 1
	an = C << (uint(am) % 32)
	F = an | am
	g = l0 + F<<3
	ao = an + 2
	if ao < c {
		goto o
	}
	n = g
	G = F
e:
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if base.F64_lt(aM, aa) == 0 {
		A = n
		B = z
		E = G
		ab = aM
		z = A
		al = B
		C = E
		aL = ab
		goto m
	}
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = aa
c:
	if 0 < e {
		e = e + -1
		goto k
	}
j:
	if l1 == l2 {
		av = l1
		goto p
	}
	ap = l0 + 16
	H = l0 + 8
	o = l1
q:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(k, aN) == 0 {
		goto a
	}
	*D(p.Add(a, u(o))) = aN
	*D(p.Add(a, u(l0))) = k
	if c < 2 {
		goto a
	}
	aq = 1
	if af != 16 {
		goto r
	}
	q = H
	I = aq
f:
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(aO, k) != 0 {
		goto a
	}
	K = q
	L = l0
	O = I
	ac = aO
	J = K
	ar = L
	N = O
	aP = ac
s:
	*D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = aP
	if i(u(c+-2)>>1) < N {
		goto t
	}
	as = 1
	at = N << (uint(as) % 32)
	P = at | as
	h = l0 + P<<3
	au = at + 2
	if au < c {
		goto u
	}
	r = h
	Q = P
g:
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(aQ, k) == 0 {
		K = r
		L = J
		O = Q
		ac = aQ
		J = K
		ar = L
		N = O
		aP = ac
		goto s
	}
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 8))) = k
a:
	R = o + 8
	if R != l2 {
		o = R
		goto q
	}
	av = R
p:
	if c < 2 {
		goto v
	}
	aw = l1
	j = c
w:
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	S = 0
	T = l0
x:
	ax = 1
	ay = S << (uint(ax) % 32)
	az = ay | ax
	U = T + S<<3
	aA = U + 8
	aB = ay + 2
	if aB < j {
		goto y
	}
	s = az
	b = aA
h:
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = a5
	if s <= i(u(j+-2)>>1) {
		S = s
		T = b
		goto x
	}
	t = aw + -8
	if b != t {
		goto z
	}
	*D(p.Add(a, u(b))) = aR
b:
	if 2 < j {
		aw = t
		j = j + -1
		goto w
	}
v:
	aJ = av
i:
	return aJ
l:
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(aV, aW) == 0 {
		l = f
		y = x
		goto d
	}
	l = f + 8
	y = ak
	goto d
o:
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(aX, aY) == 0 {
		n = g
		G = F
		goto e
	}
	n = g + 8
	G = ao
	goto e
r:
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	if base.F64_lt(aZ, a0) == 0 {
		q = H
		I = aq
		goto f
	}
	q = ap
	I = 2
	goto f
u:
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(a1, a2) == 0 {
		r = h
		Q = P
		goto g
	}
	r = h + 8
	Q = au
	goto g
y:
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(U+8)), 0, 8)))
	aC = U + 16
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	if base.F64_lt(a3, a4) == 0 {
		s = az
		b = aA
		goto h
	}
	s = aB
	b = aC
	goto h
z:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*D(p.Add(a, u(b))) = a6
	*D(p.Add(a, u(t))) = aR
	aD = (b - l0 + 8) >> 3
	if aD < 2 {
		goto b
	}
	aE = i(u(aD+-2) >> 1)
	aF = l0 + aE<<3
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	ad = *D(p.Add(a, u(b)))
	if base.F64_lt(aS, ad) == 0 {
		goto b
	}
	W = aE
	Y = aF
	Z = b
	ae = aS
	V = W
	X = Y
	aG = Z
	aT = ae
A:
	*D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = aT
	if V == 0 {
		goto B
	}
	aH = i(u(V+-1) >> 1)
	aI = l0 + aH<<3
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	if base.F64_lt(aU, ad) != 0 {
		W = aH
		Y = aI
		Z = X
		ae = aU
		V = W
		X = Y
		aG = Z
		aT = ae
		goto A
	}
B:
	*D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = ad
	goto b
}
func Fn9271(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var A, r, aH, C, s, aI, D, E, F, t, aJ, G, h, g, w, d i
	var H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, a, o, x, l i
	var aC, aK, n, aL, e, aM, aN, y, aO, aP, aD, q, aQ, aE, f, aR i
	var aS, aF, aT, aU, aG, z i
	var aV j
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if A != 0 {
		h = l1
		g = A
		goto c
	}
	r = Fn9252(m, 879299)
	c = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if r == 0 {
		goto h
	}
	C = i(*B(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 1))))
	if C != 0 {
		h = r
		g = C
		goto c
	}
h:
	s = Fn9252(m, l0*12+9715616)
	c = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	D = i(*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))))
	if D != 0 {
		h = s
		g = D
		goto c
	}
i:
	E = 67
	F = 1036454
	t = Fn9252(m, 902395)
	c = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if t == 0 {
		w = E
		d = F
		goto e
	}
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(t)), 0, 1))))
	if G == 0 {
		w = E
		d = F
		goto e
	}
	h = t
	g = G
c:
	if g == 47 {
		o = h
		x = g
		l = 0
		goto j
	}
	w = g
	d = h
e:
	H = 1
	K = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 1))))
	if K == 0 {
		a = H
		goto a
	}
	if K == 47 {
		a = H
		goto a
	}
	L = 2
	N = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 1))))
	if N == 0 {
		a = L
		goto a
	}
	if N == 47 {
		a = L
		goto a
	}
	O = 3
	P = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 3, 1))))
	if P == 0 {
		a = O
		goto a
	}
	if P == 47 {
		a = O
		goto a
	}
	Q = 4
	R = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 4, 1))))
	if R == 0 {
		a = Q
		goto a
	}
	if R == 47 {
		a = Q
		goto a
	}
	S = 5
	T = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 5, 1))))
	if T == 0 {
		a = S
		goto a
	}
	if T == 47 {
		a = S
		goto a
	}
	U = 6
	V = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 6, 1))))
	if V == 0 {
		a = U
		goto a
	}
	if V == 47 {
		a = U
		goto a
	}
	W = 7
	X = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 7, 1))))
	if X == 0 {
		a = W
		goto a
	}
	if X == 47 {
		a = W
		goto a
	}
	Y = 8
	Z = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 8, 1))))
	if Z == 0 {
		a = Y
		goto a
	}
	if Z == 47 {
		a = Y
		goto a
	}
	aa = 9
	ab = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 9, 1))))
	if ab == 0 {
		a = aa
		goto a
	}
	if ab == 47 {
		a = aa
		goto a
	}
	ac = 10
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 10, 1))))
	if ad == 0 {
		a = ac
		goto a
	}
	if ad == 47 {
		a = ac
		goto a
	}
	ae = 11
	af = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 11, 1))))
	if af == 0 {
		a = ae
		goto a
	}
	if af == 47 {
		a = ae
		goto a
	}
	ag = 12
	ah = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 1))))
	if ah == 0 {
		a = ag
		goto a
	}
	if ah == 47 {
		a = ag
		goto a
	}
	ai = 13
	aj = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 13, 1))))
	if aj == 0 {
		a = ai
		goto a
	}
	if aj == 47 {
		a = ai
		goto a
	}
	ak = 14
	al = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 14, 1))))
	if al == 0 {
		a = ak
		goto a
	}
	if al == 47 {
		a = ak
		goto a
	}
	am = 15
	an = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 15, 1))))
	if an == 0 {
		a = am
		goto a
	}
	if an == 47 {
		a = am
		goto a
	}
	ao = 16
	ap = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ap == 0 {
		a = ao
		goto a
	}
	if ap == 47 {
		a = ao
		goto a
	}
	aq = 17
	ar = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 17, 1))))
	if ar == 0 {
		a = aq
		goto a
	}
	if ar == 47 {
		a = aq
		goto a
	}
	as = 18
	at = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 18, 1))))
	if at == 0 {
		a = as
		goto a
	}
	if at == 47 {
		a = as
		goto a
	}
	au = 19
	av = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 19, 1))))
	if av == 0 {
		a = au
		goto a
	}
	if av == 47 {
		a = au
		goto a
	}
	aw = 20
	ax = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 20, 1))))
	if ax == 0 {
		a = aw
		goto a
	}
	if ax == 47 {
		a = aw
		goto a
	}
	ay = 21
	az = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 21, 1))))
	if az == 0 {
		a = ay
		goto a
	}
	if az == 47 {
		a = ay
		goto a
	}
	aA = 22
	aB = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 22, 1))))
	if aB == 0 {
		a = aA
		goto a
	}
	if aB == 47 {
		a = aA
		goto a
	}
	a = 23
a:
	o = d
	x = w
	l = a
j:
	aC = 1036454
	if x == 46 {
		n = aC
		goto f
	}
	aK = i(*B(p.Add(c, base.MemoryEA(m, v(u(o+l)), 0, 1))))
	if aK != 0 {
		n = aC
		goto f
	}
	if x != 67 {
		e = o
		goto k
	}
	n = o
f:
	aL = i(*B(p.Add(c, base.MemoryEA(m, v(u(n)), 1, 1))))
	if aL == 0 {
		y = n
		goto g
	}
	e = n
k:
	aM = Fn9471(m, e, 1036454)
	c = m.M
	if aM == 0 {
		y = e
		goto g
	}
	aN = Fn9471(m, e, 759770)
	c = m.M
	if aN != 0 {
		goto l
	}
	y = e
g:
	if l0 != 0 {
		goto m
	}
	aO = i(*B(p.Add(c, base.MemoryEA(m, v(u(y)), 1, 1))))
	if aO == 46 {
		z = 9715524
		goto d
	}
m:
	return 0
b:
	return 0
d:
	return z
l:
	aP = 0
	aD = *I(p.Add(c, base.MemoryEA(m, 0, 17643636, 4)))
	if aD == aP {
		goto n
	}
	q = aD
o:
	aQ = Fn9471(m, e, q+8)
	c = m.M
	if aQ == 0 {
		z = q
		goto d
	}
	aE = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 32, 4)))
	if aE != 0 {
		q = aE
		goto o
	}
n:
	f = Fn9055(m, 36)
	c = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if f == 0 {
		goto p
	}
	aS = 0
	aV = *J(p.Add(c, k[0]))
	*J(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 8))) = aV
	aF = f + 8
	if l == aS {
		goto q
	}
	base.MemoryCopy(m, aF, e, l)
q:
	aT = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(aF+l)), 0, 1))) = b(aT)
	aU = *I(p.Add(c, k[1]))
	*I(p.Add(c, base.MemoryEA(m, v(u(f)), 32, 4))) = aU
	*I(p.Add(c, k[1])) = f
p:
	if l0|f != 0 {
		goto r
	}
	aG = 9715524
s:
	z = aG
	goto d
r:
	aG = f
	goto s
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aw, a, t, C, D, E, F, aa, G, H, ax, ay, ab, l, ac, K i
	var c, ad, g, w, ae, az, L, af, h, aA, aB, aC, ag, ah, aD, ai i
	var x, N, aj, y, n, O, P, Q, R, z, S, aE, ak, al, k, f i
	var d, e, A, am, an, ao, ap, aq, ar, T, as, U, aF, aG, at, V i
	var aH, aI, aJ, W, B, o, X, Y, au, av, q, r, s, Z i
	_ = aD
	aw = m.G0
	a = aw - 208
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 1
	t = l2 * l1
	if t == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l2
	D = a + 16 | 8
	F = l2
	G = l2
	C = D
	E = F
	aa = G
g:
	H = aa + l2 + E
	*I(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 4))) = H
	if u(H) < u(t) {
		D = C + 4
		F = H
		G = E
		C = D
		E = F
		aa = G
		goto g
	}
	if 1 <= t-l2 {
		goto h
	}
	R = l0
	z = 1
	S = 0
i:
	Fn9453(m, R, l2, l3, a+8, z, 0, a+16)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ak = *I(p.Add(b, v(u(a))+8))
	if z != 1 {
		goto d
	}
	if ak != 1 {
		goto d
	}
	if S == 0 {
		goto c
	}
d:
	al = 0 - l2
	k = R + al
	f = z
	d = S
	e = ak
b:
	if 1 < f {
		goto j
	}
	A = base.I32_ctz(e + -1)
	if A != 0 {
		goto k
	}
	am = base.I32_ctz(d)
	if am == 0 {
		goto l
	}
	W = am + 32
m:
	B = 0
	o = W + -32
	X = d
	Y = W
e:
	au = i(u(B) >> (uint(o) % 32))
	*I(p.Add(b, v(u(a))+12)) = au
	av = i(j(B<<(uint(32-o)%32)) | j(i(u(X)>>(uint(o)%32))))
	*I(p.Add(b, v(u(a))+8)) = av
	q = Y + f
	r = au
	s = av
n:
	Z = k + al
	if q != 1 {
		k = Z
		f = q
		d = r
		e = s
		goto b
	}
	if s != 1 {
		k = Z
		f = q
		d = r
		e = s
		goto b
	}
	if r != 0 {
		k = Z
		f = q
		d = r
		e = s
		goto b
	}
c:
	m.G0 = a + 208
	return
h:
	ax = *I(p.Add(b, v(u(a))+12))
	ay = *I(p.Add(b, v(u(a))+8))
	ab = 1
	l = l0
	ac = ay
	K = l2 * (l1 + -1)
	c = ab
	ad = ax
	g = ab
	w = 0
o:
	ae = 3
	if g&ae != ae {
		goto p
	}
	Fn9452(m, l, l2, l3, c, a+16)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = 2
	af = i(u(w) >> (uint(L) % 32))
	*I(p.Add(b, v(u(a))+12)) = af
	y = c + L
	n = af
	O = w<<30 | i(u(g)>>(uint(L)%32))
f:
	P = O | 1
	*I(p.Add(b, v(u(a))+8)) = P
	Q = l + l2
	if u(Q) < u(l0+t-l2) {
		l = Q
		ac = P
		K = K - l2
		c = y
		ad = n
		g = P
		w = n
		goto o
	}
	R = Q
	z = y
	S = n
	goto i
p:
	h = c + -1
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(a+16+h<<2)), 0, 4)))
	if u(aA) < u(K) {
		goto q
	}
	Fn9453(m, l, l2, l3, a+8, c, 0, a+16)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	if c != 1 {
		goto s
	}
	ag = 1
	ah = w<<(uint(ag)%32) | i(u(g)>>31)
	*I(p.Add(b, v(u(a))+12)) = ah
	y = 0
	n = ah
	O = g << (uint(ag) % 32)
	goto f
a:
	return
q:
	Fn9452(m, l, l2, l3, c, a+16)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
s:
	aD = base.B2i32(31 < u(h))
	if 31 < u(h) {
		goto t
	}
	ai = ad
u:
	if 31 < u(h) {
		goto v
	}
	x = h
w:
	if 31 < u(h) {
		goto x
	}
	N = g
y:
	aj = i(j(ai<<(uint(x)%32)) | j(i(u(N)>>(uint(32-x)%32))))
	*I(p.Add(b, v(u(a))+12)) = aj
	y = 1
	n = aj
	O = N << (uint(x) % 32)
	goto f
t:
	ai = ac
	goto u
v:
	x = c + -33
	goto w
x:
	N = 0
	goto y
j:
	ap = 2
	aq = i(u(e) >> 30)
	ar = d<<(uint(ap)%32) | aq
	T = 1
	*I(p.Add(b, v(u(a))+12)) = i(u(ar) >> (uint(T) % 32))
	*I(p.Add(b, v(u(a))+8)) = aq<<31 | e<<(uint(T)%32)&2147483646 ^ 3
	as = a + 16
	U = f + -2
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(as+U<<(uint(ap)%32))), 0, 4)))
	Fn9453(m, k-aF, l2, l3, a+8, f+-1, T, as)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	at = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, v(u(a))+12)) = i(u(at)>>31) | ar&-2
	V = 1
	*I(p.Add(b, v(u(a))+8)) = at<<(uint(V)%32) | V
	Fn9453(m, k, l2, l3, a+8, U, V, a+16)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(b, v(u(a))+12))
	aJ = *I(p.Add(b, v(u(a))+8))
	q = U
	r = aI
	s = aJ
	goto n
k:
	ao = 32
	if u(ao) <= u(A) {
		W = ao
		goto m
	}
	B = d
	o = A
	X = e
	Y = A
	goto e
l:
	an = 0
	B = d
	o = an
	X = e
	Y = an
	goto e
}
func Fn11662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, c, av, F, aw, ax, ay, G, az, K, L, N, aA, aB, aC, O i
	var aD, P, Q, R, aE, aF, d, aG, aH, aI, S, g, o, aJ, aK, aL i
	var T, aM, aN, aO, V, aP, aQ, W, aR, aS, aT, aU, aV, aW, aX, X i
	var Y, aY, aZ, a0, a1, a2, s, a3, a4, a5, Z, a6, t, a7, l, aa i
	var n, ab, a8, w, ac, x, a9, ba, bb, bc, y, bd, be, ad, ae, z i
	var bf, bg, af, bh, bi, ag, bj, ah, bk, ai, bl, bm, aj, e i
	var f, A, ak, bn, bo, bp, q, bq, C, al, D, r, br, am, bs, an j
	var bt, k, ao, ap, aq, E, ar, as, at, bu, bv j
	_, _ = a0, a1
	au = m.G0
	c = au - 672
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 132, 4)))
	f = m.T0[ax].(func(*base.Module, i) j)(m, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	L = 1
	if K != 0 {
		e = L
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	A = m.T0[aB].(func(*base.Module, i) j)(m, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+116))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		e = L
		goto b
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4))) = Q
	*I(p.Add(a, v(u(c))+620)) = 9
	*B(p.Add(a, v(u(c))+624)) = b(Q)
	*J(p.Add(a, v(u(c))+612)) = 1
	*I(p.Add(a, v(u(c))+628)) = c + 632
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 152, 4)))
	d = m.T0[aF].(func(*base.Module, i, i) i)(m, R, c+612)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	aH = *I(p.Add(a, v(u(l0))+116))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	if S != 0 {
		e = 1
		goto b
	}
	g = c + 592
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = base.I32_div_s(o+8, i(9))
	if o < 19 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aK != 0 {
		goto h
	}
	ak = 1000000000000000000
i:
	*J(p.Add(a, u(g))) = ak
	V = 2
j:
	aP = Fn28811(m, d, 30, V)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 59 < v(A) {
		goto c
	}
	if aP != 0 {
		goto c
	}
	D = *J(p.Add(a, v(u(c))+592))
	if 59 < v(D) {
		goto c
	}
	r = *J(p.Add(a, v(u(c))+600))
	br = j(v(r) >> 63)
	*B(p.Add(a, v(u(l0))+106)) = b(br)
	W = 1
	if r < 0 {
		e = W
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	if -1 < f {
		goto k
	}
	aR = *I(p.Add(a, v(u(l0))+116))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 107, 1))))
	if aT != 0 {
		goto d
	}
	aU = 1
	*B(p.Add(a, v(u(l1))+28)) = b(aU)
k:
	if v(f+-4294967296) < 18446744065119617025 {
		goto d
	}
	*U(p.Add(a, v(u(l1))+20)) = u(D)
	*U(p.Add(a, v(u(l1))+16)) = u(A)
	am = f >> 63
	bs = f ^ am - am
	*U(p.Add(a, v(u(l1))+12)) = u(bs)
	an = base.I64_div_u_s(r, j(1000))
	*U(p.Add(a, v(u(l1))+24)) = u(an)
	*I(p.Add(a, v(u(c))+28)) = 0
	aV = i(*B(p.Add(a, v(u(l0))+104)))
	aW = Fn11658(m, l1, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		e = W
		goto b
	}
	X = base.I32_wrap_i64(r - an*1000)
	Y = c + 28
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 1432, 8)))
	if base.I32_wrap_i64(j(v(bt&4294967296)>>32)) == 0 {
		goto l
	}
	a0 = Fn65695(m, l1, X, Y)
	a = m.M
m:
	a2 = *I(p.Add(a, v(u(c))+28))
	if a2 != 0 {
		goto d
	}
	e = 0
b:
	m.G0 = c + 672
	return e
a:
	return 0
c:
	aj = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	e = aj
	goto b
g:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 8 < u(o+-10) {
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bn = j(*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))))
	bo = j(*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))))
	q = bn*1000000000 + bo
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
	if u(aL+16) < 17 {
		C = 0
		goto o
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bq = j(*I(p.Add(a, base.MemoryEA(m, v(u(aN+aJ<<2)), 0, 4))))
	C = bq
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = C
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aO != 1 {
		goto p
	}
	al = 0
	*J(p.Add(a, v(u(g))+8)) = al - C
	*J(p.Add(a, u(g))) = al - q
p:
	V = 0
	goto j
h:
	ak = -1000000000000000000
	goto i
n:
	if 8 < u(o+-1) {
		q = 0
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bp = j(*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))))
	q = bp
	goto e
d:
	*I(p.Add(a, v(u(l1))+20)) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	s = c + 544
	a3 = *I(p.Add(a, v(u(l0))+116))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 107, 1))))
	if a5 != 0 {
		goto q
	}
	Z = -10
r:
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	if -1 < f {
		k = f
		l = s
		goto f
	}
	if -1 < Z {
		k = f
		l = s
		goto f
	}
	a7 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(a7)
	k = 0 - f
	l = c + 545
f:
	aa = Fn65655(m, t+15, k)
	a = m.M
	n = l + aa
	if aa&1 != 0 {
		goto s
	}
	w = n
	aq = k
t:
	if u(w) <= u(l) {
		goto u
	}
	ac = w
	E = aq
v:
	x = ac + -2
	ar = 100
	as = base.I64_div_u_s(E, ar)
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(E-as*ar)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(a9)
	if u(l) < u(x) {
		ac = x
		E = as
		goto v
	}
u:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ba)
	m.G0 = t + 16
	*U(p.Add(a, v(u(c))+20)) = u(D)
	*U(p.Add(a, v(u(c))+16)) = u(A)
	bb = Fn9424(m, n, 50637, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	y = n - (c + 544) + bb
	at = *J(p.Add(a, v(u(c))+600))
	if at == 0 {
		af = y
		goto w
	}
	bd = *I(p.Add(a, v(u(l0))+116))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 104, 1))))
	ae = 9
	if u(ad) < u(ae) {
		goto x
	}
	z = ae
y:
	*I(p.Add(a, u(c))) = z
	bu = j(*U(p.Add(a, base.MemoryEA(m, v(u((9-z)<<3)), 14720976, 4))))
	bv = base.I64_div_s(at, bu)
	*J(p.Add(a, v(u(c))+8)) = bv
	bf = Fn9424(m, c+544+y, 448371, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = bf + y
w:
	bh = m.G1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh+384)), 0, 4)))
	ag = c + 28
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ah = Fn65624(m, ag, 511, bj, c+544, af, 15078284, c+668)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(ai)
	*I(p.Add(a, v(u(c))+540)) = ah
	bl = Fn27278(m, bi, 1, c+28, 2, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = bl
	goto b
l:
	a1 = Fn65693(m, l1, X, Y)
	a = m.M
	goto m
q:
	Z = 10
	goto r
s:
	ab = n + -1
	ao = 10
	ap = base.I64_div_u_s(k, ao)
	a8 = base.I32_wrap_i64(k-ap*ao) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(a8)
	w = ab
	aq = ap
	goto t
x:
	z = ad
	goto y
}
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, W, c, e, r, X, Y, s, Z, aa, f, ab, ac, t, ad, ae i
	var af, ag, w, ah, ai, aj, ak, x, y, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, z, A, C, aw, d, D, E, ax, ay, F, az, aA i
	var l, n, g, G, o, aB, H, aC, K, L, aD, aE, aF, N, aG, aH i
	var O, aI, P, Q, R, S, aJ, T, h, aK, U, aL, aM, V, aN i
	var aO, aP j
	q = 0
	W = m.G0
	c = W - 336
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))) = b(q)
	e = 64
	*I(p.Add(a, v(u(c))+184)) = e
	r = 15060140
	*I(p.Add(a, v(u(c))+180)) = r
	*I(p.Add(a, v(u(c))+176)) = e
	*I(p.Add(a, v(u(c))+172)) = c + 256
	*B(p.Add(a, v(u(c))+168)) = b(q)
	*I(p.Add(a, v(u(c))+164)) = e
	*I(p.Add(a, v(u(c))+160)) = r
	*I(p.Add(a, v(u(c))+156)) = e
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, v(u(c))+152)) = c + 192
	Y = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 144, 4)))
	f = m.T0[aa].(func(*base.Module, i, i) i)(m, s, c+172)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, t, c+152)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 106, 1))))
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 106, 1))))
	if ak != 0 {
		goto b
	}
	x = i(u(X) >> 19)
	y = x&48 | l2
	al = 0
	*B(p.Add(a, v(u(l0))+106)) = b(al)
	base.MemoryFill(m, l1, i(0), i(40))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8))) = aO
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	ap = i(*B(p.Add(a, v(u(l0))+98)))
	aq = Fn11673(m, c+320, am, an, l1, ao, 0, 396564, ap, y|x&64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	if y&32 == 0 {
		goto c
	}
	as = i(*B(p.Add(a, v(u(l0))+98)))
	if as&255 == 11 {
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if at == 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if au == 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if av != 0 {
		goto c
	}
e:
	z = *I(p.Add(a, v(u(f))+4))
	A = 127
	if u(z) < u(A) {
		goto h
	}
	C = A
i:
	aw = *I(p.Add(a, u(f)))
	d = 0
j:
	D = c + 16 + d
	if C == d {
		goto k
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	if E != 0 {
		d = d + 1
		goto j
	}
l:
	ay = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ay+384)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1756, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	l = 1411
	n = 0
	g = -40
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	if l < o {
		goto f
	}
	if G+o <= l {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	H = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+(l-o)<<(uint(H)%32)+n<<(uint(H)%32))), 0, 4)))
	L = aC
n:
	*I(p.Add(a, v(u(c))+8)) = 378099
	*I(p.Add(a, u(c))) = 396564
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Fn25222(m, F, 1, 1411, L, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	T = 1
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	h = T
d:
	aK = i(*B(p.Add(a, v(u(c))+168)))
	if aK != 1 {
		goto o
	}
	U = 0
	*I(p.Add(a, v(u(c))+164)) = U
	*B(p.Add(a, v(u(c))+168)) = b(U)
	aL = *I(p.Add(a, v(u(c))+152))
	Fn9058(m, aL)
	a = m.M
o:
	aM = i(*B(p.Add(a, v(u(c))+188)))
	if aM != 1 {
		goto p
	}
	V = 0
	*I(p.Add(a, v(u(c))+184)) = V
	*B(p.Add(a, v(u(c))+188)) = b(V)
	aN = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, aN)
	a = m.M
p:
	m.G0 = c + 336
	return h
c:
	P = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = P
	Q = 0
	if P != 2 {
		h = Q
		goto d
	}
	R = *I(p.Add(a, v(u(l1))+8))
	if R == 0 {
		h = Q
		goto d
	}
	S = 0
	*I(p.Add(a, v(u(l1))+8)) = S
	aJ = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aJ + R*24
	h = S
	goto d
a:
	aE = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if aF != 1 {
		goto q
	}
	N = 0
	*I(p.Add(a, v(u(c))+164)) = N
	*B(p.Add(a, v(u(c))+168)) = b(N)
	aG = *I(p.Add(a, v(u(c))+152))
	Fn9058(m, aG)
	a = m.M
q:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))))
	if aH != 1 {
		goto r
	}
	O = 0
	*I(p.Add(a, v(u(c))+184)) = O
	*B(p.Add(a, v(u(c))+188)) = b(O)
	aI = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, aI)
	a = m.M
r:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
h:
	C = z
	goto i
k:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ax)
	goto l
g:
	L = 433701
	goto n
f:
	K = g + 4
	if K != 0 {
		n = G + n
		g = K
		goto m
	}
	goto g
	goto g
}
func Fn12393(m *base.Module, l0 int32) int64 {
	a := m.M
	var C, c, o, D, E, F, t, G, w, H, K, k, L, N, O, P i
	var Q, q, R, T, U, V, W, X, Y, d, Z, x, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, g, aj, e, ak, al, am, an, ao, ap, aq, f i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, y, aL, aM, z, aN i
	var aO, aP, A, aQ, aR, l, aS, r, h, aT, n, s j
	_ = O
	C = m.G0
	c = C - 48
	m.G0 = c
	o = Fn22698(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 73, 1))))
	if E != 0 {
		goto h
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(F)
	s = 0
d:
	m.G0 = c + 48
	return s
h:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(t)
	*I(p.Add(a, v(u(c))+40)) = t
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	k = m.T0[K].(func(*base.Module, i, i) i)(m, w, c+28)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	n = 0
e:
	aM = i(*B(p.Add(a, v(u(c))+44)))
	if aM != 1 {
		s = n
		goto d
	}
	z = 0
	*I(p.Add(a, v(u(c))+40)) = z
	*B(p.Add(a, v(u(c))+44)) = b(z)
	aN = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aN)
	a = m.M
	s = n
	goto d
c:
	return 0
a:
	aJ = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aK != 1 {
		goto j
	}
	y = 0
	*I(p.Add(a, v(u(c))+40)) = y
	*B(p.Add(a, v(u(c))+44)) = b(y)
	aL = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aL)
	a = m.M
j:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto c
i:
	O = Fn11009(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 0
	Q = m.G1
	q = Q + 384
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = Fn9694(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn22711(m, o, R, T, 2, c+24, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		n = 0
		goto e
	}
	X = Fn9694(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = Fn9646(m, c+12, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = Fn22723(m, o, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < af {
		goto l
	}
	ag = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
l:
	if x != 0 {
		goto m
	}
	h = 0
b:
	aG = *I(p.Add(a, u(q)))
	aH = *I(p.Add(a, v(u(c))+24))
	Fn15025(m, aG+776, 2, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = h
	goto e
k:
	ab = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto n
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
m:
	ai = *I(p.Add(a, u(q)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4260, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if aj != 1 {
		goto o
	}
	e = Fn9646(m, c+12, 9359917)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if al&128 != 0 {
		r = 1
		goto p
	}
	Fn15659(m, c+10, g, 859213, 20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto q
	}
	aS = j(*B(p.Add(a, v(u(c))+10)))
	r = aS
p:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aD {
		h = r
		goto b
	}
	aE = *I(p.Add(a, u(e)))
	aF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
	h = r
	goto b
o:
	f = Fn9646(m, c+12, 9359917)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if as&128 != 0 {
		l = A
		goto f
	}
	Fn15659(m, c+10, g, 859213, 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	au = i(*B(p.Add(a, v(u(c))+10)))
	if au != 0 {
		l = A
		goto f
	}
	Fn15659(m, c+8, g, 827511, 19)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	aR = j(*B(p.Add(a, v(u(c))+8)))
	l = aR
f:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aA {
		h = l
		goto b
	}
	aB = *I(p.Add(a, u(f)))
	aC = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
	h = l
	goto b
q:
	an = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ao {
		goto r
	}
	ap = *I(p.Add(a, u(e)))
	aq = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
g:
	aw = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, u(f)))
	az = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
}
func Fn12429(m *base.Module, l0 int32) int64 {
	a := m.M
	var H, K, c, L, o, N, O, P, Q, q, R, T, U, r, V, s i
	var W, X, t, Y, Z, w, aa, ab, ac, k, ad, ae, af, ag, ah, ai i
	var aj, ak, al, l, am, an, x, ao, f, y, z, ap, e, aq, d, ar i
	var as, at, au, av, aw, ax, A, ay, az, aA, aB, C, aC, g, aD, aE i
	var aF, aG, D, n, E, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F i
	var aR i
	var aS, aT, aU, aV, aW, G, h j
	_, _ = aM, aO
	H = 0
	K = m.G0
	c = K - 240
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(H)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 132, 4)))
	aS = m.T0[O].(func(*base.Module, i) j)(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	aT = m.T0[T].(func(*base.Module, i) j)(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(r)
	*I(p.Add(a, v(u(c))+36)) = r
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	V = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	t = m.T0[X].(func(*base.Module, i, i) i)(m, s, c+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 132, 4)))
	aU = m.T0[ab].(func(*base.Module, i) j)(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 106, 1))))
	if ae != 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 106, 1))))
	if ag&1 != 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 106, 1))))
	if ai != 1 {
		goto h
	}
c:
	aj = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	h = 0
d:
	aQ = i(*B(p.Add(a, v(u(c))+40)))
	if aQ != 1 {
		goto i
	}
	F = 0
	*I(p.Add(a, v(u(c))+36)) = F
	*B(p.Add(a, v(u(c))+40)) = b(F)
	aR = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aR)
	a = m.M
i:
	m.G0 = c + 240
	return h
b:
	return 0
j:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < az {
		goto k
	}
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
k:
	C = (f + 7) & 255
	if u(C) < 4 {
		goto l
	}
	g = base.I32_wrap_i64(aT)
m:
	G = aU & 4294967295
	if G != 0 {
		goto e
	}
	if g == 0 {
		goto e
	}
	if u(y) < 4294967292 {
		goto n
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	aE = base.I32_div_u_s(g, aD)
	n = aE
f:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aH)), 0, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < aJ {
		goto o
	}
	aK = *I(p.Add(a, v(u(d))+36))
	aL = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
o:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	aM = Fn8423(m, d+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn8075(m, d+56)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	h = base.I64_extend_i32_u(n)
	goto d
a:
	aw = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if ax != 1 {
		goto p
	}
	A = 0
	*I(p.Add(a, v(u(c))+36)) = A
	*B(p.Add(a, v(u(c))+40)) = b(A)
	ay = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ay)
	a = m.M
p:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
h:
	ak = Fn11009(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.MemoryFill(m, c+44, i(0), i(196))
	l = Fn52008(m, ak, 0, c+44)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l == 0 {
		an = 1
		*B(p.Add(a, v(u(l0))+106)) = b(an)
		h = 0
		goto d
	}
	x = base.I32_wrap_i64(aS) + -1
	if 30 < u(x) {
		f = 3
		goto q
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 9975628, 4)))
	f = ao
q:
	y = f + -253
	if 4294967291 < u(y) {
		goto g
	}
	z = f + -247
	if 7 < u(z) {
		goto r
	}
	if i(1)<<(uint(z)%32)&131 != 0 {
		goto g
	}
r:
	if f != 15 {
		ap = 1
		*B(p.Add(a, v(u(l0))+106)) = b(ap)
		h = 0
		goto d
	}
g:
	e = Fn9646(m, c+12, 9359917)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = Fn12430(m, c+44, e, 16)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto j
	}
	as = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < at {
		goto s
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
l:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 9919124, 4)))
	g = aC
	goto m
e:
	if G == 0 {
		goto t
	}
	D = g
u:
	n = D
	goto f
n:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	aG = base.I32_div_u_s(g, aF)
	n = aG
	goto f
t:
	D = 0
	goto u
}
func Fn15109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, c, w, x, d, k, T, U, V, W, X, y, Y, Z, z, aa i
	var ab, A, C, e, l, n, ac, ad, D, o, ae, f, af, g, ag, E i
	var ah, F, ai, aj, G, H, ak, al, am, an, ao, ap, aq, ar, as, h i
	var at, K, au, L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, N, aS, aT, aU, aV i
	var aW, O, aX, aY, aZ, a0, P, q, Q, r, s, a1, t i
	var a2, a3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ac, ag, ai, ak, am, ao, aq, at, av, ax, aA, aK, aO
	R = m.G0
	c = R - 48
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = l3 + 4
	if w == x {
		goto c
	}
	d = w
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	T = i(*S(p.Add(a, v(u(d))+27)))
	if T < 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = U
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = a2
f:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(y)
	*I(p.Add(a, v(u(c))+24)) = y
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Y = Fn28764(m, c+12, 1529709, 6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 233257023
	if k&z != z {
		goto g
	}
	aa = Fn28764(m, c+12, 806173, 14)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	am = Fn28764(m, c+12, 1531814, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l4 != 0 {
		goto h
	}
	ao = Fn28764(m, c+12, 1534395, 10)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	at = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	K = c + 32
k:
	au = *I(p.Add(a, v(u(c))+36))
	if h < 0 {
		goto l
	}
	L = h
m:
	av = Fn28764(m, c+12, K, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn28764(m, c+12, 1531695, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15772(m, l0, l1, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if k&1024 == 0 {
		goto n
	}
	aA = Fn28764(m, c+12, 846785, 18)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 88, 4)))
	m.T0[aD].(func(*base.Module, i))(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+12))
	aG = *I(p.Add(a, v(u(c))+16))
	aH = *I(p.Add(a, v(u(c))+20))
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, l2, aF, aG, aH)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 92, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aW = i(*B(p.Add(a, v(u(c))+28)))
	if aW != 1 {
		goto o
	}
	O = 0
	*I(p.Add(a, v(u(c))+24)) = O
	*B(p.Add(a, v(u(c))+28)) = b(O)
	aX = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aX)
	a = m.M
o:
	aY = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aY {
		goto p
	}
	aZ = *I(p.Add(a, v(u(c))+32))
	a0 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
p:
	P = *I(p.Add(a, v(u(d))+4))
	if P == 0 {
		goto q
	}
	q = P
r:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Q != 0 {
		q = Q
		goto r
	}
	t = q
s:
	if t != x {
		d = t
		goto d
	}
c:
	m.G0 = c + 48
	return
e:
	V = *I(p.Add(a, v(u(d))+16))
	W = *I(p.Add(a, v(u(d))+20))
	Fn7948(m, c+32, V, W)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto f
	}
t:
	return
a:
	aQ = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aR != 1 {
		goto u
	}
	N = 0
	*I(p.Add(a, v(u(c))+24)) = N
	*B(p.Add(a, v(u(c))+28)) = b(N)
	aS = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aS)
	a = m.M
u:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aT {
		goto v
	}
	aU = *I(p.Add(a, v(u(c))+32))
	aV = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto t
g:
	A = k & -1025
	if A == 0 {
		goto w
	}
	C = 0
	e = 1
	l = C
	n = C
x:
	if 233257023 < u(e) {
		goto b
	}
	if e&A == 0 {
		G = n
		goto y
	}
	if n == 0 {
		goto z
	}
	ac = Fn28764(m, c+12, 1553880, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
z:
	D = 12
	o = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	f = ae + l*D
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	ag = base.B2i32(g < o)
	if g < o {
		goto A
	}
	E = f
B:
	ah = *I(p.Add(a, v(u(f))+4))
	if g < o {
		goto C
	}
	F = g
D:
	ai = Fn28764(m, c+D, E, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = 1
y:
	H = 1
	e = e << (uint(H) % 32)
	l = l + H
	n = G
	goto x
w:
	ak = Fn28764(m, c+12, 945989, 5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
A:
	E = af
	goto B
C:
	F = ah
	goto D
h:
	aq = Fn28764(m, c+12, 1531767, 9)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
j:
	K = as
	goto k
l:
	L = au
	goto m
q:
	r = d
E:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != a1 {
		r = s
		goto E
	}
	t = s
	goto s
}
func Fn16102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, c, o, X, e, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah i
	var r, s, t, h, w, x, y, ai, aj, z, A, C, l, ak, d, al i
	var am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, G, aw, ax i
	var ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, f, aY, aZ, K i
	var L, a0, N, a1, O, P, a2, Q, a3, R, T, a4, U, a5, V, a6 i
	var a7, a8, a9, ba, n, bb, bc, bd, g i
	var be j
	_, _, _ = ao, aG, aM
	W = m.G0
	c = W - 832
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if X != l3 {
		g = 0
		goto c
	}
	e = Fn26321(m, 0, o, 7)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	Fn52178(m, 1524, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
g:
	g = 1
c:
	m.G0 = c + 832
	return g
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s != 0 {
		goto i
	}
	t = 0
	z = t
	A = t
j:
	C = 256
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 828, 4))) = C
	l = Fn9014(m, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = Fn9646(m, c+816, 1214205)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = Fn9478(m, D)
	a = m.M
	ao = Fn7953(m, d, D, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(c))+812)) = E
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if ar < E {
		goto k
	}
	F = d
l:
	as = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, F, c+812)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	ay = *I(p.Add(a, v(u(c))+812))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i, i) i)(m, z, A, aw, ax, l, c+828)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
	H = 0
	Fn52178(m, 4061, H, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(c))+812))
	aE = *I(p.Add(a, k[4]))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, aD)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn26325(m, 0, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 1
m:
	bb = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bb {
		g = n
		goto c
	}
	bc = *I(p.Add(a, u(d)))
	bd = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
	g = n
	goto c
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 1))))
	if ad&4 != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = af
	Fn52178(m, 4054, 0, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn26325(m, 0, e)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto g
	}
b:
	return 0
i:
	h = s
	w = r
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		h = y
		w = x
		goto n
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	aj = *I(p.Add(a, v(u(h))+24))
	z = aj
	A = ai
	goto j
e:
	n = base.B2i32(J != 0)
	goto m
a:
	a7 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a8 {
		goto o
	}
	a9 = *I(p.Add(a, u(d)))
	ba = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto b
k:
	F = aq
	goto l
d:
	aJ = *I(p.Add(a, v(u(c))+812))
	aK = *I(p.Add(a, k[4]))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.MemoryFill(m, c+32, i(0), i(766))
	*I(p.Add(a, v(u(c))+28)) = 766
	aO = *I(p.Add(a, v(u(c))+828))
	aP = *I(p.Add(a, v(u(q))+12))
	J = m.T0[aP].(func(*base.Module, i, i, i, i) i)(m, c+32, c+28, l, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J == 0 {
		goto p
	}
	Fn26325(m, 0, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
p:
	aS = *I(p.Add(a, v(u(l0))+8))
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 55, 1))) = b(aT)
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if aW == 0 {
		goto q
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	L = Fn52155(m, aY, aZ, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+72)) = L
	if L != 0 {
		goto r
	}
	N = 0
s:
	*I(p.Add(a, v(u(l2))+76)) = N
	a1 = *I(p.Add(a, v(u(l1))+12))
	O = *I(p.Add(a, v(u(c))+28))
	P = Fn52155(m, a1, c+32, O)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+80)) = P
	if P != 0 {
		goto t
	}
	Q = 0
u:
	*I(p.Add(a, v(u(l2))+84)) = Q
v:
	Fn9016(m, l)
	a = m.M
	a5 = *I(p.Add(a, v(u(l0))+8))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 52, 1))) = b(V)
	Fn26325(m, V, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto e
q:
	a3 = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(c))+28))
	T = Fn52155(m, a3, c+32, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = T
	if T != 0 {
		goto w
	}
	U = 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = U
	goto v
r:
	N = K
	goto s
t:
	Q = O
	goto u
w:
	U = R
	goto x
}
func Fn16229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, g, aj, ak, r, al, L, am, N, an, ao, e, l, O, ap, s i
	var aq, P, Q, d, n, ar, E, as, at, t, au, R, av, T, aw, w i
	var ax, U, ay, V, az, aA, aB, W, f, aC, aD, x, aE, X, aF, Y i
	var aG, y, aH, Z, aI, aa, aJ, aK, aL, aM, c, h, aN, z, b, A i
	var aO, j, ab, ac, aP, k, ad, B, aQ, F, o, aR, G, aS, C, aT i
	var ae, q, aU, D, aV, H, af, aW, ag, K, aX, aY, aZ, ah i
	_, _, _, _, _ = al, au, ax, aE, aH
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 1
	*J(p.Add(a, u(g))) = 4
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	al = base.B2i32(r < 0)
	if r < 0 {
		goto k
	}
	L = l1
l:
	am = *I(p.Add(a, v(u(l1))+4))
	if r < 0 {
		goto m
	}
	N = r
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[an].(func(*base.Module, i, i, i, i, i))(m, aj, L, N, g+8, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(g))+8))
	O = base.I32_popcnt(e)
	if 1 < u(O) {
		goto o
	}
	s = (e + -1) & l
c:
	aq = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aq+s<<2)), 0, 4)))
	if P == 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		goto a
	}
	d = Q
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n == l {
		goto q
	}
	if 1 < u(O) {
		goto r
	}
	E = n & (e + -1)
d:
	if E != s {
		goto a
	}
s:
	ah = *I(p.Add(a, u(d)))
	if ah != 0 {
		d = ah
		goto p
	}
a:
	m.G0 = g + 16
	return
k:
	L = ak
	goto l
m:
	N = am
	goto n
b:
	return
o:
	if u(l) < u(e) {
		s = l
		goto c
	}
	ap = base.I32_rem_u_s(l, e)
	s = ap
	goto c
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	au = base.B2i32(t < 0)
	if t < 0 {
		goto t
	}
	R = d + 8
u:
	av = *I(p.Add(a, v(u(d))+12))
	if t < 0 {
		goto v
	}
	T = t
w:
	aw = *I(p.Add(a, u(l1)))
	w = i(*S(p.Add(a, v(u(l1))+11)))
	ax = base.B2i32(w < 0)
	if w < 0 {
		goto x
	}
	U = l1
y:
	ay = *I(p.Add(a, v(u(l1))+4))
	if w < 0 {
		goto z
	}
	V = w
A:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, as, R, T, U, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto s
	}
	W = d
B:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if f == 0 {
		goto C
	}
	aC = *I(p.Add(a, v(u(l0))+36))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	aE = base.B2i32(x < 0)
	if x < 0 {
		goto D
	}
	X = f + 8
E:
	aF = *I(p.Add(a, v(u(f))+12))
	if x < 0 {
		goto F
	}
	Y = x
G:
	aG = *I(p.Add(a, u(l1)))
	y = i(*S(p.Add(a, v(u(l1))+11)))
	aH = base.B2i32(y < 0)
	if y < 0 {
		goto H
	}
	Z = l1
I:
	aI = *I(p.Add(a, v(u(l1))+4))
	if y < 0 {
		goto J
	}
	aa = y
K:
	aJ = *I(p.Add(a, v(u(l0))+40))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i, i) i)(m, aC, X, Y, Z, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		W = f
		goto B
	}
C:
	if d == f {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = d
L:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if aN == aM {
		goto M
	}
	if h != f {
		c = h
		goto L
	}
	goto a
r:
	if u(n) < u(e) {
		E = n
		goto d
	}
	ar = base.I32_rem_u_s(n, e)
	E = ar
	goto d
t:
	R = at
	goto u
v:
	T = av
	goto w
x:
	U = aw
	goto y
z:
	V = ay
	goto A
D:
	X = aD
	goto E
F:
	Y = aF
	goto G
H:
	Z = aG
	goto I
J:
	aa = aI
	goto K
M:
	z = *I(p.Add(a, v(u(c))+4))
	b = *I(p.Add(a, v(u(l0))+4))
	A = base.I32_popcnt(b)
	if 1 < u(A) {
		goto N
	}
	j = (b + -1) & z
e:
	ab = *I(p.Add(a, u(l0)))
	ac = ab + j<<2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	k = aP
O:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ad != c {
		k = ad
		goto O
	}
	if k == l0+12 {
		goto P
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if 1 < u(A) {
		goto Q
	}
	F = B & (b + -1)
f:
	if F == j {
		C = h
		goto R
	}
P:
	if h == 0 {
		goto S
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(A) {
		goto T
	}
	G = o & (b + -1)
g:
	if G == j {
		ae = h
		q = o
		goto h
	}
S:
	*I(p.Add(a, u(ac))) = 0
	aS = *I(p.Add(a, u(c)))
	C = aS
R:
	if C != 0 {
		goto U
	}
	H = 0
i:
	*I(p.Add(a, u(k))) = H
	af = 0
	*I(p.Add(a, u(c))) = af
	aW = *I(p.Add(a, v(u(l0))+20))
	ag = -1
	*I(p.Add(a, v(u(l0))+20)) = aW + ag
	K = c + 8
	Fn15895(m, c+20, af)
	a = m.M
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if ag < aX {
		goto V
	}
	aY = *I(p.Add(a, u(K)))
	aZ = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
V:
	Fn9058(m, c)
	a = m.M
	goto a
N:
	if u(z) < u(b) {
		j = z
		goto e
	}
	aO = base.I32_rem_u_s(z, b)
	j = aO
	goto e
h:
	if 1 < u(A) {
		goto W
	}
	D = q & (b + -1)
j:
	if D == j {
		H = ae
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+D<<2)), 0, 4))) = k
	aV = *I(p.Add(a, u(c)))
	H = aV
	goto i
Q:
	if u(B) < u(b) {
		F = B
		goto f
	}
	aQ = base.I32_rem_u_s(B, b)
	F = aQ
	goto f
T:
	if u(o) < u(b) {
		G = o
		goto g
	}
	aR = base.I32_rem_u_s(o, b)
	G = aR
	goto g
U:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	ae = C
	q = aT
	goto h
W:
	if u(q) < u(b) {
		D = q
		goto j
	}
	aU = base.I32_rem_u_s(q, b)
	D = aU
	goto j
}
func Fn16237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var at, d, c, S, T, U, t, w, au, V, D, av, aw, ax, ay, W i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, X i
	var Y, aO, aP, Z, aQ, e, aR, aS, x, aT, E, f, aa, aU, y, F i
	var G, ab, ac, aV, aW, aX, aY, o, ad, aZ, ae, a0, a1, q, J, a2 i
	var a3, a4, a5, K, a6, a7, n, a8, af, a9, ag, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, L, bx, by, ah, bz, g, z, h, bA, ai, bB, A, N, O i
	var aj, ak, bC, bD, bE, bF, r, al, bG, am, bH, bI, j, bJ, an, bK i
	var C, P, Q, ao, ap, bL, bM, bN, bO, s, aq, bP, ar, bQ, bR, l i
	var as, bS, bT, bU, R i
	_, _, _, _, _, _, _, _, _ = aE, aL, aW, a4, bg, bn, bD, bM, bT
	at = m.G0
	d = at - 3632
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l2*1200)), 100, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if l2 != 5 {
		goto l
	}
	T = 4
m:
	if l2 != 0 {
		goto n
	}
	U = 4
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S+U)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	au = *I(p.Add(a, u(c)))
	V = au + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = V
	*I(p.Add(a, v(u(c))+340)) = V
	D = *I(p.Add(a, v(u(c))+4))
	if D == 0 {
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if av&1 == 0 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 152, 4)))
	m.T0[ax].(func(*base.Module, i))(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	W = 0
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 24, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, w, az, aA, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, u(l4)))
	aH = *I(p.Add(a, v(u(l4))+4))
	aI = *I(p.Add(a, k[5]))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, t, aG, aH, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(c))+56))
	X = *I(p.Add(a, v(u(c))+160))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 38, 2))))
	aP = i(*H(p.Add(a, v(u(Y))+14)))
	Z = aO + aP
	Fn16211(m, d+48, aN, X, Z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 468, 4)))
	x = m.T0[aS].(func(*base.Module, i, i, i) i)(m, e, 0, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if x == 0 {
		goto p
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = E
	*B(p.Add(a, v(u(e))+177)) = b(E)
	f = d + 3120
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(E)
	aa = x + -120
	if 89 < u(aa) {
		goto q
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 11141184, 4)))
	y = f
	F = aU
	G = 511
r:
	if G == 0 {
		goto s
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ab)
	ac = 1
	if ab != 0 {
		y = y + ac
		F = F + ac
		G = G + -1
		goto r
	}
d:
	aX = i(*B(p.Add(a, u(f))))
	if aX == 0 {
		goto t
	}
	aY = Fn9471(m, f, 276951)
	a = m.M
	if aY != 0 {
		goto e
	}
t:
	o = 0
u:
	ad = f + o
	if 511 == o {
		goto v
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(aZ)
	ae = o + 1
	if ae != 14 {
		o = ae
		goto u
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = f
	*I(p.Add(a, v(u(d))+32)) = x
	Fn52178(m, 3501, 0, d+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+4))
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 288, 4))) = J
	*I(p.Add(a, v(u(q))+260)) = J
	*I(p.Add(a, v(u(q))+220)) = J
	a2 = *I(p.Add(a, u(q)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 480, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	R = -1
f:
	m.G0 = d + 3632
	return R
l:
	T = 8
	goto m
n:
	U = T
	goto o
a:
	return 0
p:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = K
	*B(p.Add(a, v(u(e))+177)) = b(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = 1
	a6 = *I(p.Add(a, v(u(c))+4))
	a7 = *I(p.Add(a, v(u(c))+56))
	n = Fn14719(m, a6, a7, d+48, 3, K)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if n == 137 {
		l = W
		goto b
	}
	if n == 120 {
		l = W
		goto b
	}
	if n != 0 {
		goto w
	}
x:
	if l3|base.B2i32(l5 != 0) == 0 {
		goto g
	}
	af = *I(p.Add(a, v(u(c))+56))
	if l5 == 0 {
		goto y
	}
	a9 = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 304, 4)))
	if ag == 0 {
		goto z
	}
	ba = *I(p.Add(a, v(u(c))+60))
	base.MemoryCopy(m, ba, af, ag)
z:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	bd = *I(p.Add(a, k[5]))
	be = *I(p.Add(a, u(w)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 24, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, w, bb, bc, bd)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, u(l5)))
	bj = *I(p.Add(a, v(u(l5))+4))
	bk = *I(p.Add(a, k[5]))
	bl = *I(p.Add(a, u(t)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 24, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i, i) i)(m, t, bi, bj, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(c))+4))
	bq = *I(p.Add(a, v(u(c))+60))
	br = *I(p.Add(a, v(u(c))+56))
	bs = Fn14821(m, bp, bq, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = bs
A:
	if L == 0 {
		goto g
	}
	g = L
	z = -1
B:
	if g == 120 {
		l = z
		goto b
	}
	if g == 137 {
		l = z
		goto b
	}
	if g == 169 {
		l = z
		goto b
	}
	h = d + 3120
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(bA)
	ai = g + -120
	if 89 < u(ai) {
		goto C
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ai<<2)), 11141184, 4)))
	A = h
	N = bB
	O = 511
D:
	if O == 0 {
		goto E
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aj)
	ak = 1
	if aj != 0 {
		A = A + ak
		N = N + ak
		O = O + -1
		goto D
	}
h:
	bE = i(*B(p.Add(a, u(h))))
	if bE == 0 {
		goto F
	}
	bF = Fn9471(m, h, 276951)
	a = m.M
	if bF != 0 {
		goto i
	}
F:
	r = 0
G:
	al = h + r
	if 511 == r {
		goto H
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(bG)
	am = r + 1
	if am != 14 {
		r = am
		goto G
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h
	*I(p.Add(a, v(u(d))+16)) = g
	Fn52178(m, 3501, 0, d+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
I:
	l = -1
b:
	as = *I(p.Add(a, v(u(c))+4))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 288, 4)))
	if bS == 0 {
		R = l
		goto f
	}
	bT = Fn14703(m, as)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	R = l
	goto f
q:
	aW = Fn9475(m, x, f, 512)
	a = m.M
	goto d
s:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aV)
	goto d
v:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(a0)
	goto e
w:
	j = d + 3120
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(bJ)
	an = n + -120
	if 89 < u(an) {
		goto J
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(an<<2)), 11141184, 4)))
	C = j
	P = bK
	Q = 511
K:
	if Q == 0 {
		goto L
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ao)
	ap = 1
	if ao != 0 {
		C = C + ap
		P = P + ap
		Q = Q + -1
		goto K
	}
j:
	bN = i(*B(p.Add(a, u(j))))
	if bN == 0 {
		goto M
	}
	bO = Fn9471(m, j, 276951)
	a = m.M
	if bO != 0 {
		goto k
	}
M:
	s = 0
N:
	aq = j + s
	if 511 == s {
		goto O
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[6]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(bP)
	ar = s + 1
	if ar != 14 {
		s = ar
		goto N
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = j
	*I(p.Add(a, u(d))) = n
	Fn52178(m, 3501, 0, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto I
P:
	g = ah
	z = 1
	goto B
g:
	bx = *I(p.Add(a, v(u(c))+4))
	by = *I(p.Add(a, v(u(c))+56))
	ah = Fn14724(m, bx, by, d+48, Z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ah == 0 {
		goto x
	}
	goto P
y:
	bu = *I(p.Add(a, v(u(c))+4))
	bv = Fn14822(m, bu, af)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	L = bv
	goto A
C:
	bD = Fn9475(m, g, h, 512)
	a = m.M
	goto h
E:
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bC)
	goto h
H:
	bH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(bH)
	goto i
J:
	bM = Fn9475(m, n, j, 512)
	a = m.M
	goto j
L:
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(bL)
	goto j
O:
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(bQ)
	goto k
}
func Fn16253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, d, V, W, c, aA, aB, l, aC, n, aD, o, aE, X, aF, Y i
	var Z, aG, aa, s, t, w, ab, ac, ad, ae, af, x, g, ag, ah, y i
	var aH, z, aI, ai, aJ, aK, aj, aL, ak, f, al, aM, q, aN, am, aO i
	var an, aP, A, C, aQ, aR, h, aS, aT, e, aU, aV, D, ao, aW, E i
	var ap, aX, F, aq, r, ar, G, as, H, aY, K, L, aZ, N, O, at i
	var a0, a1, a2, a3, a4, a5, a6, P, a7, a8, a9, au, av, ba, bb, bc i
	var Q, R, aw, T, bd, be, ax, bf, ay, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp j
	_, _, _, _, _, _ = aC, aE, aN, a0, a3, a5
	az = m.G0
	d = az - 48
	m.G0 = d
	V = 1
	if l1 != 0 {
		goto h
	}
	W = 9359917
i:
	c = Fn9646(m, d+36, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto j
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aC = base.B2i32(l < 0)
	if l < 0 {
		goto k
	}
	n = l
l:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	aE = base.B2i32(o < 0)
	if o < 0 {
		goto m
	}
	X = o
n:
	if n != X {
		Q = V
		goto b
	}
	aF = *I(p.Add(a, u(c)))
	if l < 0 {
		goto o
	}
	Y = c
p:
	Z = l0 + 24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if o < 0 {
		goto q
	}
	aa = Z
r:
	s = 0
	if n == s {
		x = s
		goto c
	}
	t = Y
	w = aa
	ab = n
s:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ac != ad {
		goto t
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		t = t + ae
		w = w + ae
		ab = af
		goto s
	}
	x = s
c:
	if x != 0 {
		Q = V
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto u
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	if g == ag {
		z = g
		goto v
	}
	ah = ag
w:
	y = ah + -24
	Fn16156(m, y)
	a = m.M
	if y != g {
		ah = y
		goto w
	}
	aH = *I(p.Add(a, u(l0)))
	z = aH
v:
	*I(p.Add(a, v(u(l0))+4)) = g
	aI = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, z, aI-z)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
u:
	ai = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l0))) = ai
	bn = *J(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, v(u(l0))+4)) = bn
	*J(p.Add(a, v(u(l0))+12)) = 0
	aJ = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < aJ {
		goto x
	}
	aK = *I(p.Add(a, v(u(l0))+24))
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(aj)
	*I(p.Add(a, v(u(l0))+28)) = aj
	aL = *I(p.Add(a, u(l0)))
	f = aL
y:
	al = 12
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aN = base.B2i32(q < 0)
	if q < 0 {
		goto z
	}
	am = q
A:
	switch am {
	case 0:
		A = al
		goto d
	case 1:
		goto B
	default:
	}
C:
	A = 0
d:
	C = f + A
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if aR < 0 {
		goto D
	}
	h = C
E:
	aS = Fn9471(m, h, 441596)
	a = m.M
	if aS == 0 {
		goto e
	}
	aT = Fn9471(m, h, 441722)
	a = m.M
	if aT == 0 {
		goto e
	}
	e = Fn9626(m, d+20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = 0
	ao = Fn64572(m, aV, 65536, D, D)
	a = m.M
	if ao == D {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 2
F:
	aW = *I(p.Add(a, u(e)))
	E = 0
	ap = Fn64572(m, aW, 2, E, E)
	a = m.M
	if ap == E {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 15148
G:
	aX = *I(p.Add(a, u(e)))
	F = 0
	aq = Fn64572(m, aX, 128, F, F)
	a = m.M
	if aq == F {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 237
H:
	r = 46
I:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 1))))
	if ar == 47 {
		goto f
	}
	if ar == 92 {
		goto f
	}
	G = -1
	as = r + G
	if as != G {
		r = as
		goto I
	}
	H = G
J:
	aY = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aY, 64, K, K)
	a = m.M
	if L == K {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 45 - H
	*I(p.Add(a, u(L))) = H + 503301
K:
	aZ = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, aZ, 256, N, N)
	a = m.M
	if O == N {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 6
	*I(p.Add(a, u(O))) = 377770
L:
	at = 441722
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = at
	*I(p.Add(a, u(d))) = h
	a0 = Fn9627(m, e, 15148, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto M
	}
	a5 = Fn9629(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	P = at
N:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if a7 != 0 {
		goto O
	}
	a8 = Fn9474(m, P)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17822456), 4))), u(a8))
g:
	bc = 1
	*B(p.Add(a, v(u(l0))+48)) = b(bc)
	Q = 0
b:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if R == aw {
		ay = R
		goto P
	}
	T = R
Q:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn26325(m, 0, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ax = T + 4
	if ax != aw {
		T = ax
		goto Q
	}
	bf = *I(p.Add(a, v(u(l0))+36))
	ay = bf
P:
	*I(p.Add(a, v(u(l0))+40)) = ay
	bg = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bg {
		goto R
	}
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
R:
	m.G0 = d + 48
	return Q
a:
	bj = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bk {
		goto S
	}
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
j:
	return 0
h:
	W = l1
	goto i
k:
	n = aB
	goto l
m:
	X = aD
	goto n
o:
	Y = aF
	goto p
q:
	aa = aG
	goto r
t:
	x = ac - ad
	goto c
x:
	ak = 0
	*B(p.Add(a, v(u(l0))+35)) = b(ak)
	*B(p.Add(a, v(u(l0))+24)) = b(ak)
	f = ai
	goto y
B:
	aO = *I(p.Add(a, u(f)))
	if q < 0 {
		goto T
	}
	an = f
U:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if aP == 42 {
		A = al
		goto d
	}
	goto C
z:
	am = aM
	goto A
T:
	an = aO
	goto U
e:
	P = h
	goto N
D:
	h = aQ
	goto E
f:
	H = r
	goto J
M:
	a2 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a3 = Fn9629(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
O:
	au = 0
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, au, i(17822456), 4)))))
	ba = Fn9474(m, P)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, au, i(17822456), 4))), u(ba))
	if av == 0 {
		goto g
	}
	Fn9058(m, av)
	a = m.M
	goto g
}
func Fn17250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, b, O, P, t, f, l, c, aE, aF, Q, R, aG, aH, aI, d i
	var S, aJ, aK, aL, w, T, aM, U, aN, x, y, z, aO, aP, V, aQ i
	var aR, W, aS, X, aT, A, Y, e, aU, aV, Z, aW, aX, aY, n, o i
	var C, aZ, a0, a1, a2, a3, aa, ab, ac, a4, a5, a6, D, ad, a7, a8 i
	var a9, ae, af, ag, q, ah, ai, aj, ba, ak, E, al, bb, am, F, an i
	var G, H, bc, bd, be, bf, ao, ap, aq, ar, K, bg, bh, bi, bj, bk i
	var as, bl, bm, g, h, bn, bo, bp, at, r, L, s, au, N, bq, av i
	var br, aw, ax, ay, bs, bt, bu, bv, az, bw, aA i
	var aB, aC j
	_ = bl
	aD = m.G0
	b = aD - 144
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = O + 32
	t = b + 124
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aB = 32
	aC = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.I64_extend_i32_u(l)<<(uint(aB)%64) | aC
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(t))) = base.I64_extend_i32_u(c)<<(uint(aB)%64) | aC
	if c == l {
		goto d
	}
	aE = *I(p.Add(a, u(f)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Q = 2
	R = aE + aF<<(uint(Q)%32)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(c)>>6)&67108860)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+c&255<<(uint(Q)%32))), 0, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 109, 1))))
	if aI != 1 {
		w = c
		goto c
	}
	d = c + 1
k:
	if l == d {
		goto l
	}
	S = 1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(d)>>6)&67108860)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+d&255<<2)), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 109, 1))))
	if aL != S {
		goto m
	}
	d = d + S
	goto k
n:
	T = *I(p.Add(a, v(u(b))+128))
	aM = *I(p.Add(a, v(u(b))+140))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	if T == U {
		goto o
	}
	aN = *I(p.Add(a, v(u(b))+124))
	x = T
	y = aN
	z = 1
p:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	V = 2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO+aP<<(uint(V)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+x&255<<(uint(V)%32))), 0, 4)))
	W = Fn17251(m, l0, l1, aR, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if W != 0 {
		goto q
	}
	X = 1
	aT = *I(p.Add(a, v(u(b))+128))
	A = *I(p.Add(a, v(u(b))+124))
	Y = *I(p.Add(a, v(u(b))+136))
	e = aT + X
r:
	if Y == e {
		n = Y
		goto s
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	Z = 2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU+aV<<(uint(Z)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+e&255<<(uint(Z)%32))), 0, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 109, 1))))
	if aY != 0 {
		e = e + 1
		goto r
	}
	n = e + 0
s:
	*I(p.Add(a, v(u(b))+128)) = n
	if n != U {
		x = n
		y = A
		z = z + (W ^ X)
		goto p
	}
o:
	if P == 0 {
		goto e
	}
	o = P
	C = 1
t:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	if aZ != 0 {
		goto f
	}
	a0 = *I(p.Add(a, v(u(o))+12))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a2 = Fn17251(m, l0, l1, a1, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto f
	}
	g = 381196
	h = C
b:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 52, 4)))
	bp = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 156, 4)))
	if at != 0 {
		goto u
	}
	r = 3088
v:
	L = 0
	s = -40
w:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[2]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[3]))), 0, 4)))
	if r < N {
		goto g
	}
	if au+N <= r {
		goto g
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	av = 2
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+(r-N)<<(uint(av)%32)+L<<(uint(av)%32))), 0, 4)))
	ax = br
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 184, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, ay)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = bu
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(b))) = h
	if at != 0 {
		goto y
	}
	az = 1140
z:
	Fn52179(m, az, ax, 0, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aA = 1
A:
	m.G0 = b + 144
	return aA
d:
	goto n
c:
	*I(p.Add(a, v(u(t))+4)) = w
	goto d
m:
	w = d + 0
	goto c
l:
	w = l
	goto c
q:
	g = 64270
	h = z
	goto b
a:
	return 0
e:
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 572, 4)))
	if ac == 0 {
		D = ab
		goto h
	}
	a4 = Fn17251(m, l0, l1, ac, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto B
	}
	g = 381543
	h = 1
	goto b
f:
	aa = *I(p.Add(a, u(o)))
	if aa != 0 {
		o = aa
		C = C + 1
		goto t
	}
	goto e
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 576, 4)))
	if ad == 0 {
		ae = D
		goto i
	}
	a7 = Fn17251(m, l0, l1, ad, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto C
	}
	g = 381181
	h = 1
	goto b
B:
	a6 = *I(p.Add(a, v(u(l0))+4))
	D = a6
	goto h
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 64, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if ag == 0 {
		goto j
	}
	q = ag
	ah = af
D:
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if aj == ai {
		ak = ai
		goto E
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	ak = ba
E:
	*I(p.Add(a, v(u(b))+124)) = ak
	E = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if al == E {
		am = E
		goto F
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	am = bb
F:
	*I(p.Add(a, v(u(b))+128)) = am
	F = E
G:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b+124+F)), 0, 4)))
	if an == 0 {
		goto H
	}
	G = an
	H = 1
I:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	be = Fn17251(m, l0, l1, bd, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto J
	}
	ao = *I(p.Add(a, u(G)))
	if ao != 0 {
		G = ao
		H = H + 1
		goto I
	}
H:
	ap = F + 4
	if ap != 8 {
		F = ap
		goto G
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if ar == 0 {
		goto j
	}
	q = ar
	ah = aq
	goto D
C:
	a9 = *I(p.Add(a, v(u(l0))+4))
	ae = a9
	goto i
j:
	aA = 0
	goto A
J:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if K != 0 {
		goto K
	}
	as = 1016807
L:
	*I(p.Add(a, v(u(b))+16)) = as
	bl = Fn9423(m, b+32, 80, 1485789, b+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = b + 32
	h = H
	goto b
K:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 144, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, K, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	as = bk
	goto L
u:
	r = 3087
	goto v
M:
	ax = 433701
	goto x
g:
	aw = s + 4
	if aw != 0 {
		L = au + L
		s = aw
		goto w
	}
	goto M
y:
	az = 1055
	goto z
}
func Fn18188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, n, aa, g, z, ab, ac, ad, ae, af, ag, ah, ai, aj, c, A i
	var C, o, ak, h, D, al, am, an, ao, ap, aq, ar, as, at, e, E i
	var au, F, av, aw, ax, G, ay, az, H, J, aA, aB, aC, aD, aE, aF i
	var K, d, q, L, N, O, aG, aH, aI, aJ, f, P, Q, aK, aL, aM i
	var aN, aO, r, R, s, aP, S, aQ, aR, aS, aT, aU, aV, aW, T, V i
	var aX, t, aY, aZ, a0, a1, a2, W, a3, a4, k, a5, a6, a7, a8, a9 i
	var ba, bb, X, bc, w i
	var x, Y, l, y, bd, be j
	_ = a7
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(Z)
	n = *I(p.Add(a, v(u(l0))+44))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if n == z {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	ad = Fn9471(m, ab, ac)
	a = m.M
	if ad != 0 {
		goto h
	}
g:
	ae = *I(p.Add(a, u(g)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 144, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
i:
	if c != 0 {
		goto j
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A == 0 {
		goto b
	}
c:
	return 0
h:
	ai = Fn11996(m, n, g, l1)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		c = ai
		goto i
	}
a:
	return 0
b:
	ba = *I(p.Add(a, v(u(l0))+44))
	bb = i(*B(p.Add(a, v(u(l0))+40)))
	if bb != 1 {
		goto k
	}
	X = 0
	*I(p.Add(a, v(u(l0))+36)) = X
	*B(p.Add(a, v(u(l0))+40)) = b(X)
	bc = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bc)
	a = m.M
k:
	w = 0
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = w
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ba
	return l0 + 24
j:
	C = l0 + 160
	o = *I(p.Add(a, v(u(l0))+44))
	ak = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if o == D {
		goto l
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	an = Fn9471(m, al, am)
	a = m.M
	if an != 0 {
		goto m
	}
l:
	ao = *I(p.Add(a, u(h)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, h, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
n:
	if e != 0 {
		goto o
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if E != 0 {
		goto c
	}
	goto b
m:
	as = Fn11996(m, o, h, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = as
	goto n
o:
	au = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 132, 4)))
	x = m.T0[aw].(func(*base.Module, i) j)(m, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 106, 1))))
	if az != 1 {
		goto p
	}
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H != 0 {
		goto c
	}
	goto b
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	Y = m.T0[aB].(func(*base.Module, i) j)(m, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+116))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 106, 1))))
	if aF != 1 {
		goto q
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		goto c
	}
	goto b
q:
	if x < 1 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = base.I64_extend_i32_u(d)
	if l < x {
		goto d
	}
	if v(Y) < v(l) {
		goto r
	}
	y = l
s:
	q = 0
	L = base.I32_wrap_i64(x) + -1
	if L == q {
		f = q
		goto t
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	O = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 108, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 16, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, N, O, O+d, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = aI
t:
	if y == 0 {
		r = q
		goto u
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Q = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, P, Q+f, Q+aK, base.I32_wrap_i64(y))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = aN
u:
	if u(d) < u(f) {
		goto d
	}
	R = d - f
	if u(r) < u(R) {
		goto v
	}
	s = R
w:
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))))
	aP = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aP+384)), 0, 4)))
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(S)), 1504, 4))))
	if v(be) < v(l-base.I64_extend_i32_u(s)+bd) {
		goto x
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aW != 1 {
		goto e
	}
	T = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, u(l1)))
	if u(T) < u(V) {
		goto e
	}
	aX = *I(p.Add(a, v(u(l1))+4))
	if u(V+aX) <= u(T) {
		goto e
	}
	t = l0 + 180
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if u(d) < u(aY) {
		goto y
	}
	aZ = Fn28750(m, t, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto z
	}
y:
	a1 = Fn28758(m, t, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		k = t
		goto f
	}
z:
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		goto c
	}
	goto b
d:
	return c
r:
	y = Y
	goto s
v:
	s = r
	goto w
x:
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 664, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn18164(m, l0, S, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return aU
f:
	a5 = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, v(u(e))+4))
	a7 = Fn28773(m, k, f, s, a5, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = a9
	return k
e:
	a3 = Fn28776(m, l1, c, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = a3
	goto f
}
func Fn18300(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, c, aI, T, W, aJ, X, aK, aL, aM, Y, aN, aO, Z, aa, t i
	var aP, aQ, l, aR, ab, ac, ad, w, ae, af, x, aS, ag, n, y, ah i
	var aT, aU, ai, aj, aV, aW, aX, o, aY, aZ, a0, a1, ak, z, a2, A i
	var C, a3, al, a4, am, a5, q, an, a6, a7, f, ao, E, a8, ap, a9 i
	var ba, aq, ar, F, bb, G, H, bc, as, bd, K, be, r, at, bf, au i
	var bg, bh, bi, bj, bk, g, av, L, N, bl, aw, ax, O, P, bm, ay i
	var Q, R, bn, az, bo i
	var bp, bq, aA, aB, aC, br, bs, bt, bu, e, s, S, aD, aE, aF, bv j
	var bw, bx, by, aG, h j
	var bz, bA, bB d
	_, _, _, _, _, _, _, _, _, _ = aL, aM, aN, aQ, aV, a7, a9, bh, bi, bo
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	W = 17704232
	aJ = i(*B(p.Add(a, base.MemoryEA(m, 17704232, 0, 1))))
	if aJ&15 != 0 {
		goto b
	}
	X = 0
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if aK == X {
		goto c
	}
b:
	aL = Fn9547(m, W, 0)
	a = m.M
c:
	bp = *J(p.Add(a, base.MemoryEA(m, 0, 17826056, 8)))
	if bp != 0 {
		goto d
	}
	aM = 0
	Y = 17696844
	aN = Fn9546(m, Y)
	a = m.M
	aO = *I(p.Add(a, k[8]))
	Z = *I(p.Add(a, k[9]))
	aa = *I(p.Add(a, k[10]))
	t = base.I32_rem_u_s(aO*3+Z, aa)
	*I(p.Add(a, k[8])) = t
	aP = base.I32_rem_u_s(Z+t+33, aa)
	*I(p.Add(a, k[9])) = aP
	bz = *D(p.Add(a, k[11]))
	aQ = Fn9550(m, Y)
	a = m.M
	l = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(t), bz), d(4.294967295e+09)))
	aR = base.I32_rem_u_s(l+T, i(1073741823))
	ab = 0
	bq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ab, i(14770832), 8)))))
	ac = aR
	ad = l + base.I32_wrap_i64(bq)
	w = ab
e:
	ae = 1073741823
	af = base.I32_rem_u_s(ad, ae)
	x = base.I32_rem_u_s(ac*3+af, ae)
	aS = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(x), d(1.073741823e+09)), d(255)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))) = b(aS)
	ag = w + 1
	if ag != 6 {
		ac = x
		ad = af + x + 33
		w = ag
		goto e
	}
	n = 14772144
	y = 5
f:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+1)), 0, 1))) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ah)>>4))), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aU)
	ai = -1
	aj = y + ai
	if aj != ai {
		n = n + -2
		y = aj
		goto f
	}
	aV = 0
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17826072, 1))) = b(aW)
	*J(p.Add(a, base.MemoryEA(m, 0, 17826080, 8))) = 4742290407612743680
	aX = *I(p.Add(a, k[12]))
	o = 1073741823
	aY = base.I32_rem_u_s(l+aX, o)
	*I(p.Add(a, k[13])) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 2368, 4)))
	a0 = base.I32_rem_u_s(l+aZ, o)
	*I(p.Add(a, k[14])) = a0
	a1 = *I(p.Add(a, k[13]))
	ak = *I(p.Add(a, k[14]))
	z = base.I32_rem_u_s(a1*3+ak, o)
	*I(p.Add(a, k[13])) = z
	a2 = base.I32_rem_u_s(ak+z+33, o)
	*I(p.Add(a, k[14])) = a2
	bA = *D(p.Add(a, k[15]))
	A = 4
	C = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(z), bA), d(16383)))&32767 | 32768
g:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[16]))), 0, 1))) = b(a3)
	al = A + -1
	if al != 0 {
		A = al
		C = i(u(C) >> 4)
		goto g
	}
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17826088, 4))) = a4
d:
	am = 0
	a5 = m.G0
	q = a5 - 16
	m.G0 = q
	an = Fn9115(m, am, 1, q+8)
	a = m.M
	if an == am {
		goto h
	}
	a6 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a6+28)), 0, 4))) = an
i:
	m.G0 = q + 16
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bt = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	bu = base.I64_div_u_s(bt, j(100))
	a7 = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17826088, 4)))
	e = bs*10000000 + bu + base.I64_extend_i32_u(f) + 122192928000000000
	s = *J(p.Add(a, k[17]))
	if v(e) <= v(s) {
		goto j
	}
	if f == 0 {
		h = e
		goto a
	}
	ao = base.I32_wrap_i64(e + (s ^ -1))
	if u(f) < u(ao) {
		goto k
	}
	E = ao
l:
	au = f - E
	aG = e - base.I64_extend_i32_u(E)
m:
	*I(p.Add(a, k[18])) = au
	h = aG
a:
	bg = 0
	*J(p.Add(a, k[17])) = h
	bh = Fn9550(m, 17704232)
	a = m.M
	bi = Fn28751(m, l0, 37, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 36
	bk = *I(p.Add(a, k[5]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = bk
	g = *I(p.Add(a, u(l0)))
	av = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(av)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 13, 1))) = b(av)
	L = base.I32_wrap_i64(h)
	N = 7
o:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(L&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 1))) = b(bl)
	aw = -1
	ax = N + aw
	if ax != aw {
		L = i(u(L) >> 4)
		N = ax
		goto o
	}
	O = base.I32_wrap_i64(j(v(h)>>32)) & 65535
	P = 12
p:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(O&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 1))) = b(bm)
	ay = P + -1
	if ay != 8 {
		O = i(u(O) >> 4)
		P = ay
		goto p
	}
	Q = base.I32_wrap_i64(j(v(h)>>48)) | 4096
	R = 0
q:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+17+R)), 0, 1))) = b(bn)
	az = R + -1
	if az != -4 {
		Q = i(u(Q) >> 4)
		R = az
		goto q
	}
	bo = Fn9465(m, g+18, 14772128)
	a = m.M
	m.G0 = c + 16
	return l0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aB = 1000000000
	aC = base.I64_div_u_s(aA, aB)
	*J(p.Add(a, u(c))) = aC
	br = aA - aC*aB
	*U(p.Add(a, v(u(c))+8)) = u(br)
	goto i
j:
	if e != s {
		S = e
		goto r
	}
	a8 = 0
	ap = f + 1
	*I(p.Add(a, k[18])) = ap
	S = e + base.I64_extend_i32_u(base.B2i32(ap != a8))
r:
	if v(s) < v(S) {
		h = S
		goto a
	}
	a9 = 0
	ba = *I(p.Add(a, k[13]))
	aq = *I(p.Add(a, k[14]))
	ar = 1073741823
	F = base.I32_rem_u_s(ba*3+aq, ar)
	*I(p.Add(a, k[13])) = F
	bb = base.I32_rem_u_s(aq+F+33, ar)
	*I(p.Add(a, k[14])) = bb
	bB = *D(p.Add(a, k[15]))
	G = 4
	H = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(F), bB), d(16383)))&32767 | 32768
s:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(H&15)), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[16]))), 0, 1))) = b(bc)
	as = G + -1
	if as != 0 {
		G = as
		H = i(u(H) >> 4)
		goto s
	}
	bd = 0
	*I(p.Add(a, k[18])) = bd
	K = 0
	be = m.G0
	r = be - 16
	m.G0 = r
	at = Fn9115(m, K, 1, r+8)
	a = m.M
	if at == K {
		goto t
	}
	bf = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bf+28)), 0, 4))) = at
u:
	m.G0 = r + 16
	bw = *J(p.Add(a, u(c)))
	bx = j(*I(p.Add(a, v(u(c))+8)))
	by = base.I64_div_u_s(bx, j(100))
	au = K
	aG = bw*10000000 + by + 122192928000000000
	goto m
k:
	E = f
	goto l
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aE = 1000000000
	aF = base.I64_div_u_s(aD, aE)
	*J(p.Add(a, u(c))) = aF
	bv = aD - aF*aE
	*U(p.Add(a, v(u(c))+8)) = u(bv)
	goto u
n:
	return 0
}
func Fn20356(m *base.Module, l0 int32) int64 {
	a := m.M
	var O, c, P, e, Q, w, R, S, x, T, V, W, X, Y, Z, aa i
	var y, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, o, an, ao i
	var z, ap, aq, ar, as, at, au, av, aw, A, ax, ay, az, q, r, C i
	var aA, s, D, g, aB, E, F, h, G, f, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0 i
	var H, K d
	var l, L, a1, a2, a3, a4, a5, t, N, n j
	_, _, _, _, _, _, _, _, _ = ap, au, aE, aN, aP, aS, aW, aX, aZ
	O = m.G0
	c = O - 272
	m.G0 = c
	P = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 144, 4)))
	x = m.T0[S].(func(*base.Module, i, i) i)(m, w, l0+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 4)))
	if W == 3 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 878768
	Fn52178(m, 1772, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	n = 0
d:
	m.G0 = c + 272
	return n
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(Z) < 2 {
		K = d(0)
		goto f
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 128, 4)))
	H = m.T0[ac].(func(*base.Module, i) d)(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if base.F64_lt(H, d(0)) != 0 {
		goto m
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 106, 1))))
	if ag&1 == 0 {
		K = H
		goto f
	}
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	if ai == 3 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1355479
	Fn52178(m, 1210, 0, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	n = 0
	goto d
a:
	return 0
f:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6321, 1))))
	if al == 1 {
		am = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(am)
		n = 0
		goto d
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = l
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+260)), 0, 1))) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = o
	*I(p.Add(a, v(u(c))+176)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = l
	*J(p.Add(a, v(u(c))+252)) = l
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	*I(p.Add(a, v(u(c))+208)) = an
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+212)) = ao
	z = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(c))+168)) = z
	ap = Fn9559(m, z+4, 0)
	a = m.M
	*I(p.Add(a, v(u(c))+172)) = 1
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if aq != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+32)) = 784235
	Fn52178(m, 3062, 0, c+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
	as = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(as)
	N = 0
p:
	aX = Fn20357(m, c+168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn44910(m, c+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	n = N
	goto d
e:
	aV = *I(p.Add(a, k[20]))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aV, i(516), 4))), base.Ui32(i(1))))
	N = t
	goto p
q:
	aU = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aU)
	t = base.I64_extend_i32_u(aJ)
	goto e
h:
	aR = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = Fn44910(m, c+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
g:
	aO = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn20357(m, c+168)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto h
o:
	at = *I(p.Add(a, k[20]))
	au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, at, i(516), 4))), base.Ui32(i(1))))
	av = Fn11009(m, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	A = 0
	ax = Fn44906(m, c+176, av, A, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto r
	}
	az = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(az)
	t = 0
	goto e
b:
	aL = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	aN = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aM, i(516), 4))), base.Ui32(i(1))))
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto g
r:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if q < 1 {
		goto i
	}
	r = c + 176
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 6552, 8)))
	C = 0
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	s = *I(p.Add(a, v(u(r))+40))
	if s < C {
		goto s
	}
	D = s
t:
	if D < q {
		f = C
		goto c
	}
	g = 0
	aB = *I(p.Add(a, v(u(r))+44))
	if s < g {
		goto u
	}
	E = c + 220
v:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q<<2+-4)), 0, 4)))
	if F == 0 {
		f = g
		goto c
	}
	h = F
w:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if L < a1 {
		f = g
		goto c
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if L < a2 {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if G == 0 {
		f = g
		goto c
	}
	h = G
	goto w
i:
	aI = *I(p.Add(a, k[20]))
	aJ = Fn44977(m, aI, e, c+176, K, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto q
x:
	if f == 0 {
		goto i
	}
	aC = 0
	aD = *I(p.Add(a, k[21]))
	aE = Fn44841(m, e+6544, aD, c+64, aC)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+48)) = c + 64
	Fn52178(m, 3173, 0, c+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	t = 0
	goto e
c:
	goto x
s:
	D = aA
	goto t
u:
	E = aB
	goto v
j:
	f = 1
	goto c
	goto j
}
func Fn23261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, h, e, t, af, b, ag, ah, ai, aj, w, x, ak, y, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, l i
	var f, aC, z, aD, n, A, C, aE, D, E, F, d, o, G, H, J i
	var aF, aG, aH, aI, aJ, aK, aL, K, L, N, O, P, Q, R, aM, aN i
	var aO, T, aP, aQ, aR, aS, aT, U, aU, aV, aW, aX, aY, V, aZ, W i
	var a0, a1, a2, a3, a4, X, a5, a6, a7, a8, a9, ba, q, g, r, bb i
	var Y, bc, s, Z, aa, bd, ab, ac, c i
	var be, ad j
	_, _, _, _ = aR, aX, a2, a7
	ae = m.G0
	h = ae - 16
	m.G0 = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	af = *I(p.Add(a, v(u(l1))+12))
	b = Fn9646(m, h+4, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = Fn15645(m, t, 2147482623, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 2147482623 {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 824, 4)))
	w = 2147482623
	if aj&w == w {
		goto f
	}
e:
	x = *I(p.Add(a, v(u(l0))+v(k[22])))
	ak = Fn9471(m, l0+3484, x+100)
	a = m.M
	if ak != 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i) i)(m, y, l0+3948, x+564)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < az {
		goto h
	}
	aA = *I(p.Add(a, u(b)))
	aB = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
h:
	if an != 0 {
		c = 0
		goto a
	}
d:
	l = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if f == l {
		c = l
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 232, 4)))
	if aC < 1 {
		c = l
		goto a
	}
	z = 0
	aD = *I(p.Add(a, v(u(f))+88))
	n = *I(p.Add(a, v(u(f))+80))
	if n < z {
		goto i
	}
	A = n
j:
	if A < 1 {
		c = z
		goto a
	}
	C = 0
	aE = *I(p.Add(a, v(u(f))+84))
	if n < C {
		goto k
	}
	D = f + 84
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E == 0 {
		c = C
		goto a
	}
	F = 0
	d = E
	o = 4
m:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if G == 0 {
		goto n
	}
	H = 9359917
	J = 0
	K = H
	ad = 0
	L = 15060140
	N = H
	O = J
	P = J
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 304, 4)))
	if R == 0 {
		goto p
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	aN = *I(p.Add(a, v(u(Q))+128))
	base.MemoryCopy(m, aM, aN, R)
p:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, T, N, O, L)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(e))+48))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i, i, i) i)(m, U, K, P, aU)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	V = 1
	aZ = *I(p.Add(a, v(u(e))+48))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, W, ad, V)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(e))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, j, i) i)(m, X, base.I64_extend_i32_u(G), 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = Fn26892(m, l0, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		c = V
		goto a
	}
	q = 0
	g = *I(p.Add(a, v(u(l0))+v(k[23])))
	if g == q {
		c = q
		goto a
	}
	r = F + 1
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	if bb <= r {
		c = q
		goto a
	}
	Y = 0
	bc = *I(p.Add(a, v(u(g))+88))
	s = *I(p.Add(a, v(u(g))+80))
	if s < Y {
		goto q
	}
	Z = s
r:
	if Z <= r {
		c = Y
		goto a
	}
	aa = 0
	bd = *I(p.Add(a, v(u(g))+84))
	if s < aa {
		goto s
	}
	ab = g + 84
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+o)), 0, 4)))
	if ac != 0 {
		F = r
		d = ac
		o = o + 4
		goto m
	}
	c = aa
a:
	m.G0 = h + 16
	return c
g:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aw {
		goto u
	}
	ax = *I(p.Add(a, u(b)))
	ay = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
u:
	c = 0
	goto a
f:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < at {
		goto d
	}
	au = *I(p.Add(a, u(b)))
	av = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
	goto d
c:
	ap = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aq {
		goto v
	}
	ar = *I(p.Add(a, u(b)))
	as = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
b:
	return 0
i:
	A = aD
	goto j
k:
	D = aE
	goto l
n:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	aG = *I(p.Add(a, v(u(d))+96))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	aI = *I(p.Add(a, v(u(d))+132))
	aJ = *I(p.Add(a, v(u(d))+128))
	aK = *I(p.Add(a, v(u(d))+104))
	aL = *I(p.Add(a, v(u(d))+100))
	K = aL
	ad = base.I64_extend_i32_u(aF + aG)
	L = aH
	N = aJ
	O = aI
	P = aK
	goto o
q:
	Z = bc
	goto r
s:
	ab = bd
	goto t
}
func Fn24396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, e, f, G, g, H, K, L, c, h, o, N, O, P, k i
	var Q, R, q, S, r, s, t, T, w, l, U, x, V, W, X, y i
	var z, n, Y, A, C, Z, aa, D i
	var E j
	F = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1108, 4)))
	e = *I(p.Add(a, v(u(l1))+1084))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(G-g) < 48 {
		goto b
	}
	*I(p.Add(a, v(u(f))+4)) = g + 48
	c = g
c:
	if c != 0 {
		goto d
	}
	return 1
b:
	H = Fn52150(m, f, 48)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = H
		goto c
	}
	m.ExcPending = 0
	m.G0 = F
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9761244
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = d
	h = 0
	*B(p.Add(a, v(u(c))+24)) = b(h)
	o = 1
	*I(p.Add(a, v(u(c))+20)) = o
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = E
	*I(p.Add(a, v(u(c))+36)) = 10276080
	*I(p.Add(a, u(c))) = 10276024
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1352, 4)))
	*J(p.Add(a, v(u(c))+8)) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(c))+28)) = N
	O = Fn23236(m, e, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		D = o
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	if k == 14814388 {
		r = h
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(d))+112)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	q = R + -1
	*I(p.Add(a, v(u(d))+120)) = q
	if q != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+116)) = d + 112
g:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	r = S
f:
	s = *I(p.Add(a, v(u(e))+180))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(e))+1352))
	w = s
	l = t
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if U != r {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, x, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z != 0 {
		w = y
		l = z
		goto i
	}
h:
	n = d
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if A != 0 {
		goto l
	}
	C = *I(p.Add(a, v(u(n))+12))
	if C != 0 {
		n = C
		goto k
	}
l:
	Z = Fn23247(m, e+148, c+36, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
e:
	return D
}
func Fn25662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, c, R, S, T, U, V, W, e, X, w, g, h, x, Y, k i
	var d, y, l, z, n, Z, o, aa, A, C, ab, ac, D, E, q, r i
	var f, F, G, s, H, ad, ae, af, J, ag, ah, ai, aj, ak, K, al i
	var am, an, ao, ap, L, N, aq, O, ar, as, at, au, av, aw, t, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, P, b i
	var aS j
	_, _, _ = Y, au, az
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 116, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 12 {
		goto h
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 672, 4)))
	e = m.T0[W].(func(*base.Module, i) i)(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	g = l1 + 164
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if x == w {
		goto f
	}
	Y = base.B2i32(e == 14)
	k = 0
	d = g
	y = h
	l = x
	z = h + 4
i:
	n = Fn25662(m, l0, l, c+12, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if o != 0 {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	A = aa + -1
	*I(p.Add(a, v(u(l1))+172)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A == 0 {
		D = g
		goto k
	}
	ac = *I(p.Add(a, v(u(l1))+168))
	if ac != C {
		goto l
	}
	D = d
k:
	*I(p.Add(a, v(u(l1))+168)) = D
l:
	*I(p.Add(a, u(d))) = ab
	q = k
	r = d
m:
	f = *I(p.Add(a, v(u(c))+8))
	F = *I(p.Add(a, u(l3)))
	if F != 0 {
		G = F
		goto n
	}
	*I(p.Add(a, u(l3))) = f
	G = f
n:
	switch f + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if H != 0 {
		k = q
		d = r
		y = s
		l = H
		z = s + 4
		goto i
	}
	if q&1 == 0 {
		goto f
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 224, 4)))
	m.T0[ae].(func(*base.Module, i))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if J == 0 {
		goto c
	}
	ag = *I(p.Add(a, u(l3)))
	if ag != 1 {
		goto c
	}
	if J != 1 {
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ai
	b = 0
b:
	m.G0 = c + 16
	return b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	*I(p.Add(a, u(l3))) = f
	b = n
	goto b
c:
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = P
	b = P
	goto b
d:
	aQ = Fn25710(m, l0, l1, l2, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = aQ
	goto b
h:
	aj = Fn25709(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	if aj == 0 {
		goto r
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 156, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 72, 4)))
	if ap == 3 {
		b = 1
		goto b
	}
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = L
	if am != 0 {
		goto s
	}
	N = 3
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = N
	b = L
	goto b
a:
	return 0
j:
	if l == o {
		E = k
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = o
	E = 1
u:
	q = E
	r = y
	goto m
q:
	if e == 14 {
		goto g
	}
	goto e
p:
	if e == 14 {
		goto e
	}
	goto g
o:
	if e == 14 {
		goto v
	}
	if G != 3 {
		goto e
	}
v:
	*I(p.Add(a, u(l3))) = 1
	goto e
r:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 204, 4)))
	O = m.T0[aq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = O
	if O == 1 {
		goto d
	}
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 668, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 668, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l1))+116))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 80, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i) i)(m, t, aC, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 188, 4)))
	aS = m.T0[aI].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aS < 0 {
		goto d
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 105, 1))))
	if aK != 1 {
		goto c
	}
	aL = *I(p.Add(a, u(l3)))
	if aL == 3 {
		goto c
	}
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 672, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 2 {
		goto c
	}
	goto d
s:
	N = 2
	goto t
}
func Fn25710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, b i
	d = Fn26088(m, l0, l1, l2, l3, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c != 0 {
		goto c
	}
	return 0
b:
	return b
a:
	return 0
c:
	f = Fn25709(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = 0
		goto b
	}
	h = *I(p.Add(a, u(l2)))
	j = Fn25662(m, l0, h, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn25791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, c, o, K, w, L, N, O, k, P, l, Q, q, R, x, y i
	var n, S, T, U, V, e, f, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var z, r, g, A, s, aq, t, ar, as, at j
	var au, av, C, E, aw, ax, ay, az, aA, aB, F d
	_, _, _, _, _ = N, Q, S, af, al
	G = m.G0
	c = G - 256
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if o == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 244, 4)))
	if w == 0 {
		goto b
	}
	L = Fn9478(m, l3)
	a = m.M
	N = Fn9639(m, w+56, l3, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
b:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4))) = k
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	l = *I(p.Add(a, v(u(l4))+4))
	Q = base.B2i32(l < k)
	if l < k {
		goto e
	}
	q = l4 + 8
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if l < k {
		goto g
	}
	x = l
h:
	y = c + 32
	n = q
i:
	if n != q+x<<2 {
		goto j
	}
	S = Fn25778(m, l4, c+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+196))
	if -1 < U {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	Fn9058(m, V)
	a = m.M
c:
	m.G0 = c + 256
	return
d:
	return
e:
	q = P
	goto f
g:
	x = R
	goto h
k:
	n = n + 4
	goto i
a:
	an = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	Fn9058(m, ap)
	a = m.M
l:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto d
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 2))) = h(f)
	*B(p.Add(a, v(u(c))+57)) = b(f)
	*I(p.Add(a, v(u(c))+168)) = f
	r = -4436860832214679552
	*J(p.Add(a, v(u(c))+144)) = r
	g = 0
	*J(p.Add(a, v(u(c))+136)) = g
	*J(p.Add(a, v(u(c))+128)) = r
	*J(p.Add(a, v(u(c))+120)) = r
	A = -4616189618054758400
	*J(p.Add(a, v(u(c))+112)) = A
	*I(p.Add(a, v(u(c))+104)) = f
	*J(p.Add(a, v(u(c))+96)) = g
	s = 1
	*J(p.Add(a, v(u(c))+88)) = s
	*J(p.Add(a, v(u(c))+80)) = s
	*J(p.Add(a, v(u(c))+72)) = A
	*J(p.Add(a, v(u(c))+60)) = g
	W = 255
	*B(p.Add(a, v(u(c))+59)) = b(W)
	*J(p.Add(a, v(u(c))+176)) = s
	X = i(*B(p.Add(a, v(u(c))+58)))
	Y = X & 252
	*B(p.Add(a, v(u(c))+58)) = b(Y)
	*I(p.Add(a, v(u(c))+156)) = l1
	*I(p.Add(a, v(u(c))+152)) = e
	Z = 29
	*B(p.Add(a, v(u(c))+56)) = b(Z)
	au = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+24)) = g
	av = Fn19052(m, l0, l1, c+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	*D(p.Add(a, v(u(c))+112)) = base.F64_mul(au, av)
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = t
	*J(p.Add(a, u(y))) = t
	C = *D(p.Add(a, v(u(e))+56))
	E = base.F64_mul(C, d(0.1))
	*D(p.Add(a, v(u(c))+40)) = E
	*D(p.Add(a, v(u(c))+24)) = E
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = C
	*I(p.Add(a, v(u(c))+216)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = c + 216
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = 0
	*I(p.Add(a, v(u(c))+248)) = 7831
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 300, 4)))
	ar = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(c))+8)) = ar
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, l1, c+8, 2, c+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aw = *D(p.Add(a, v(u(c))+112))
	*D(p.Add(a, v(u(c))+72)) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	*D(p.Add(a, v(u(c))+136)) = ax
	ah = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+60)) = ah
	ay = *D(p.Add(a, v(u(e))+72))
	az = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+128)) = base.F64_add(ay, az)
	aA = *D(p.Add(a, v(u(e))+64))
	aB = *D(p.Add(a, v(u(c))+24))
	F = base.F64_add(aA, aB)
	*D(p.Add(a, v(u(c))+120)) = F
	*D(p.Add(a, v(u(c))+144)) = F
	ai = i(*B(p.Add(a, v(u(c))+58)))
	aj = i(*B(p.Add(a, v(u(e))+2)))
	ak = ai&253 | aj&2
	*B(p.Add(a, v(u(c))+58)) = b(ak)
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = as
	al = Fn25784(m, l5, c+56, c+192, c, 9359917)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto k
m:
	ab = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if ac == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+32)) = 0
n:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn26374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, Z, c, aa, ab, H, J, n, K, f, L, o, ac, x, ad, q i
	var r, y, N, O, P, Q, R, ae, z, s, T, U, af, ag, ah, ai i
	var A, C, aj, ak, e, V, W, al, am, t, D, g, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, E, F, h, ay, az, aA, aB, aC, aD i
	var X, aE, aF, G, Y, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, l i
	var aX j
	_, _, _, _, _, _ = ah, ao, at, ay, aE, aS
	w = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = Fn9478(m, l0)
	a = m.M
	ab = Fn9478(m, l1)
	a = m.M
	if l2&256 == w {
		l = w
		goto b
	}
	H = l2 & 127
	J = H + -1
	if 7 < u(J) {
		l = w
		goto b
	}
	n = ab + aa
	K = n + 3
	f = c - (n+18)&-16
	m.G0 = f
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = L
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = 545311
	o = f + 1
	ac = m.G0
	x = ac - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c
	if l0 == L {
		R = o
		goto c
	}
	ad = *I(p.Add(a, v(u(x))+12))
	q = o
	r = l0
	y = ad
d:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(N)
	if N == 0 {
		goto h
	}
	O = 1
	q = q + O
	r = r + O
	goto d
b:
	m.G0 = c + 48
	return l
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 10809552, 4)))
	s = o
j:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if T == 45 {
		goto k
	}
	if T != 0 {
		goto e
	}
	U = Fn26422(m, 0, o, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	l = U
	goto b
c:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ae)
	goto i
m:
	R = q
	goto c
h:
	P = y + 4
	*I(p.Add(a, v(u(x))+12)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if Q != 0 {
		r = Q
		y = P
		goto d
	}
	goto m
l:
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17906060, 4)))
	A = *I(p.Add(a, k[24]))
	C = (n + 25) & -8
	if u(ai-A) < u(C) {
		goto n
	}
	*I(p.Add(a, k[24])) = A + C
	e = A
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = e
	V = e + 12
	if K == 0 {
		goto p
	}
	base.MemoryCopy(m, V, f, K)
p:
	W = n + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = W
	al = 0
	am = *I(p.Add(a, k[25]))
	t = (z + am + -1) & (al - z)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = t
	D = t + z
	g = (D + 63) & -64
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17906168, 4)))
	if u(g) <= u(an) {
		X = W
		goto q
	}
	ao = 0
	ap = *I(p.Add(a, k[26]))
	aq = *I(p.Add(a, k[27]))
	ar = Fn52207(m, ap, aq, g, 88)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, k[27])) = ar
	at = 0
	au = *I(p.Add(a, k[26]))
	av = *I(p.Add(a, k[28]))
	aw = Fn52207(m, au, av, g, 88)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, k[28])) = aw
	E = 0
	F = *I(p.Add(a, k[29]))
	h = g - F
	ay = base.B2i32(h == E)
	if h == E {
		goto r
	}
	az = 0
	aA = *I(p.Add(a, k[27]))
	base.MemoryFill(m, aA+F, az, h)
r:
	if h == E {
		goto s
	}
	aB = 0
	aC = *I(p.Add(a, k[28]))
	base.MemoryFill(m, aC+F, aB, h)
s:
	*I(p.Add(a, k[29])) = g
	aD = *I(p.Add(a, u(e)))
	X = aD
q:
	aE = 0
	*I(p.Add(a, k[30])) = t
	*I(p.Add(a, k[31])) = t
	*I(p.Add(a, k[25])) = D
	*I(p.Add(a, k[32])) = D
	aF = *I(p.Add(a, k[33]))
	G = 1
	Y = aF + G
	*I(p.Add(a, k[33])) = Y
	aG = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = aG + G
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = Y
	d = Fn9782(m, c+24, V, X+G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, k[35]))
	Fn26382(m, c+40, aI, d, d, c+36)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	if l2&32895 != 32773 {
		goto g
	}
	aK = *I(p.Add(a, k[36]))
	Fn26382(m, c+40, aK, d, d, c+36)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aQ != 0 {
		goto g
	}
	aR = *I(p.Add(a, k[37]))
	aS = Fn9405(m, 122558, 65, 1, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
g:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aU {
		l = e
		goto b
	}
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
	l = e
	goto b
e:
	s = s + 1
	goto j
k:
	ag = 95
	*B(p.Add(a, u(s))) = b(ag)
	goto e
a:
	return 0
n:
	aj = Fn52150(m, 17906052, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto o
f:
	aM = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aN {
		goto t
	}
	aO = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
}
func Fn26514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, o, Q, R, q, T, U, V, r, W, X, e, c, Y i
	var Z, aa, ab, ac, s, f, t, ad, ae, w, af, ag, ah, ai, x, g i
	var aj, y, z, ak, al, A, d, h, n, C, am, D, E, an, F, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, G, aH, aI, aJ, aK, aL, aM, aN, aO, H, aP, aQ, aR, l i
	var K, L, aS, N, aT, aU j
	_, _, _, _, _, _ = ah, aq, as, au, ax, aA
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 672, 4)))
	q = m.T0[R].(func(*base.Module, i) i)(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+352))
	if U != 0 {
		goto c
	}
h:
	V = *I(p.Add(a, v(u(l0))+140))
	if V != 0 {
		goto i
	}
	e = 0
j:
	if q == 0 {
		d = e
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	if K&1 == 0 {
		c = e
		goto k
	}
	L = -2
	*J(p.Add(a, v(u(l0))+552)) = K & L
	aS = *J(p.Add(a, v(u(l0))+544))
	*J(p.Add(a, v(u(l0))+544)) = aS & L
	c = e | 2
k:
	Y = *I(p.Add(a, v(u(l0))+156))
	if Y == 0 {
		d = c
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if Z&1 != 0 {
		d = c
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+572))
	if aa != 0 {
		d = c
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+472))
	if ab != 0 {
		d = c
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+72))
	if ac != 0 {
		d = c
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+160))
	if s == 0 {
		goto l
	}
	f = s
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = *I(p.Add(a, v(u(f))+8))
	if ad != ae {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	w = *I(p.Add(a, u(t)))
	N = 4294967692
	*J(p.Add(a, v(u(b))+16)) = N
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = N
	ah = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, w, b+8, 7, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	x = *I(p.Add(a, u(f)))
	if x != 0 {
		f = x
		goto m
	}
l:
	*I(p.Add(a, v(u(l0))+164)) = l0 + 160
	*J(p.Add(a, v(u(l0))+156)) = 0
	g = *I(p.Add(a, v(u(l0))+580))
	if 1 <= g {
		goto o
	}
	A = g + -1
p:
	*I(p.Add(a, v(u(l0))+580)) = A
	h = c | 4
q:
	n = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if C == n {
		l = n
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if am == 0 {
		l = n
		goto d
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	E = l1 + 6936
	Fn20658(m, b+32, E, 1, D, 128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[23]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if F == 0 {
		goto g
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ao == 0 {
		goto g
	}
	Fn20658(m, b+16, E, 0, 21099, 128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
g:
	if h&1 == 0 {
		goto r
	}
	aq = Fn20660(m, b+16, 349684)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
r:
	if h&2 == 0 {
		goto s
	}
	as = Fn20660(m, b+16, 96746)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
s:
	if h&4 == 0 {
		goto t
	}
	au = Fn20660(m, b+16, 349732)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
t:
	aC = i(*B(p.Add(a, v(u(b))+16)))
	if aC&1 == 0 {
		goto u
	}
	aD = *I(p.Add(a, v(u(b))+20))
	aE = *I(p.Add(a, v(u(b))+24))
	aF = i(*B(p.Add(a, v(u(b))+18)))
	aG = i(*B(p.Add(a, v(u(b))+17)))
	if aG != 0 {
		goto v
	}
	G = 2
w:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 10214465, 1))))
	Fn20663(m, aD, aE, aF, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto x
	}
u:
	aK = i(*B(p.Add(a, v(u(b))+32)))
	if aK&1 == 0 {
		goto c
	}
	aL = *I(p.Add(a, v(u(b))+36))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	aN = i(*B(p.Add(a, v(u(b))+34)))
	aO = i(*B(p.Add(a, v(u(b))+33)))
	if aO != 0 {
		goto y
	}
	H = 2
z:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 10214465, 1))))
	Fn20663(m, aL, aM, aN, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto A
	}
c:
	l = 0
d:
	m.G0 = b + 48
	return l
a:
	return 0
i:
	r = 1
	W = Fn26535(m, l0, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		l = r
		goto d
	}
	e = r
	goto j
b:
	if d == 0 {
		goto c
	}
	h = d
	goto q
o:
	aj = *I(p.Add(a, v(u(l0))+36))
	y = aj + g
	z = g << 2
	if z == 0 {
		goto B
	}
	ak = *I(p.Add(a, v(u(l0))+364))
	al = *I(p.Add(a, v(u(l0))+40))
	base.MemoryFill(m, ak+(al-y)<<2, i(0), z)
B:
	*I(p.Add(a, v(u(l0))+36)) = y
	A = -1
	goto p
e:
	az = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn10058(m, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
f:
	aw = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn10058(m, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto e
x:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	G = 3
	goto w
A:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	H = 3
	goto z
}
func Fn28807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, af, c, ag, y, ah, ai, z, aj, ak, al, h, am, an, ao, ap i
	var aq, ar, as, at, A, au, av, aw, ax, ay, az, aA, C, D, aB, E i
	var aC, d, k, l, n, F, G, H, K, L, o, aD, aE, aF, aG, aH i
	var N, aI, aJ, aK, aL, aM, aN, O, aO, P, aP, q, Q, aQ, R, aR i
	var S, T, U, V, e, r, s, t, W, X, Y, Z, aa, w, ab, aS i
	var aT, aU, aV, aW, ac, aX, x, aY, ad, aZ, a0, f, a1, ae, a2 i
	var a3, a4 j
	_, _, _, _ = am, ap, ar, aK
	g = 0
	af = m.G0
	c = af - 144
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(g)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(g)
	*I(p.Add(a, v(u(c))+132)) = 6
	*I(p.Add(a, v(u(c))+128)) = 15060140
	*I(p.Add(a, v(u(c))+120)) = c + 137
	*I(p.Add(a, v(u(c))+124)) = g
	if l5 != 0 {
		goto i
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if ag != 0 {
		goto j
	}
	y = 3
k:
	*I(p.Add(a, v(u(c))+124)) = y
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))))
	if ah != 1 {
		goto l
	}
	ai = *I(p.Add(a, u(l3)))
	h = ai
m:
	if h != 0 {
		goto n
	}
o:
	f = 1
b:
	a1 = i(*B(p.Add(a, v(u(c))+136)))
	if a1 != 1 {
		goto p
	}
	ae = 0
	*I(p.Add(a, v(u(c))+132)) = ae
	*B(p.Add(a, v(u(c))+136)) = b(ae)
	a2 = *I(p.Add(a, v(u(c))+120))
	Fn9058(m, a2)
	a = m.M
p:
	m.G0 = c + 144
	return f
q:
	if aT != 0 {
		goto o
	}
	a0 = 1
	*B(p.Add(a, u(l8))) = b(a0)
	f = P
	goto b
d:
	x = 1
	aY = i(*B(p.Add(a, v(u(c))+36)))
	if aY != x {
		f = x
		goto b
	}
	ad = 0
	*I(p.Add(a, v(u(c))+32)) = ad
	*B(p.Add(a, v(u(c))+36)) = b(ad)
	aZ = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aZ)
	a = m.M
	f = x
	goto b
a:
	aV = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if aW != 1 {
		goto r
	}
	ac = 0
	*I(p.Add(a, v(u(c))+132)) = ac
	*B(p.Add(a, v(u(c))+136)) = b(ac)
	aX = *I(p.Add(a, v(u(c))+120))
	Fn9058(m, aX)
	a = m.M
r:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	return 0
c:
	P = 0
	aP = *I(p.Add(a, u(l0)))
	q = i(*B(p.Add(a, v(u(l0))+21)))
	if q != 0 {
		goto s
	}
	Q = 4
t:
	aQ = *I(p.Add(a, v(u(l0))+8))
	if q != 0 {
		goto u
	}
	R = 4
v:
	aR = i(*B(p.Add(a, v(u(l0))+20)))
	if aR != 0 {
		goto w
	}
	S = aQ * R
x:
	if q != 0 {
		goto y
	}
	T = 3
z:
	U = aP + Q + S + T*l2
	V = *I(p.Add(a, v(u(c))+120))
	e = *I(p.Add(a, v(u(c))+124))
	r = 0
	if e == r {
		w = r
		goto e
	}
	s = U
	t = V
	W = e
A:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if X != Y {
		goto B
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		s = s + Z
		t = t + Z
		W = aa
		goto A
	}
	w = r
e:
	if w == 0 {
		f = P
		goto b
	}
	ab = U - l6
	if e == 0 {
		goto C
	}
	base.MemoryCopy(m, l7+ab, V, e)
C:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aT = Fn28201(m, aS, l1, ab, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto q
f:
	aN = i(*B(p.Add(a, v(u(c))+36)))
	if aN != 1 {
		goto c
	}
	O = 0
	*I(p.Add(a, v(u(c))+32)) = O
	*B(p.Add(a, v(u(c))+36)) = b(O)
	aO = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aO)
	a = m.M
	goto c
D:
	if aE != 0 {
		goto d
	}
	aM = 1
	*B(p.Add(a, u(l8))) = b(aM)
	goto f
n:
	aJ = i(*B(p.Add(a, v(u(l0))+21)))
	aK = Fn28793(m, h, c+120, 0, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
i:
	am = Fn9813(m, c+120, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if ao != 1 {
		goto E
	}
	ap = Fn28790(m, c+120, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
F:
	at = *I(p.Add(a, u(l0)))
	A = 0
	*B(p.Add(a, v(u(c))+36)) = b(A)
	*I(p.Add(a, v(u(c))+32)) = 80
	*I(p.Add(a, v(u(c))+28)) = 15060140
	*I(p.Add(a, v(u(c))+20)) = c + 37
	*I(p.Add(a, v(u(c))+24)) = A
	*I(p.Add(a, v(u(c))+12)) = 10839184
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = av
	aw = Fn28890(m, l3, c+12, c+20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	if aw != 0 {
		goto d
	}
	ay = *I(p.Add(a, v(u(c))+120))
	az = *I(p.Add(a, v(u(c))+20))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(aA)
	C = at + l4 - l6
	D = l7 + C
	aB = *I(p.Add(a, v(u(c))+20))
	E = aB + 1
	aC = *I(p.Add(a, v(u(c))+24))
	d = aC + -1
	k = 0
	if d == k {
		o = k
		goto h
	}
	l = D
	n = E
	F = d
G:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if G != H {
		goto H
	}
	K = 1
	L = F + -1
	if L != 0 {
		l = l + K
		n = n + K
		F = L
		goto G
	}
	o = k
h:
	if o == 0 {
		goto f
	}
	if d == 0 {
		goto I
	}
	base.MemoryCopy(m, D, E, d)
I:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aE = Fn28201(m, aD, l1, C, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto g
	}
	goto D
j:
	y = 5
	goto k
l:
	z = Fn28850(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 1
	*B(p.Add(a, v(u(l3))+24)) = b(ak)
	*I(p.Add(a, u(l3))) = z
	al = 0
	*B(p.Add(a, v(u(l3))+4)) = b(al)
	h = z
	goto m
E:
	ar = Fn28789(m, c+120, base.I32_extend16_s(l4))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto F
g:
	aG = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if aH != 1 {
		goto J
	}
	N = 0
	*I(p.Add(a, v(u(c))+32)) = N
	*B(p.Add(a, v(u(c))+36)) = b(N)
	aI = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aI)
	a = m.M
	*J(p.Add(a, v(u(c))+20)) = 0
J:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
H:
	o = G - H
	goto h
s:
	Q = 8
	goto t
u:
	R = 6
	goto v
w:
	S = 0
	goto x
y:
	T = 5
	goto z
B:
	w = X - Y
	goto e
}
func Fn31785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, B, C, D, k, l, f, g, E, n, d, o, F, V, W i
	var q, X, Y, G, H, r, e, Z, aa, ab, ac, ad, K, L, s, ae i
	var af, ag, ah, ai, N, aj, ak, t, O, al, am, P, Q, R, c, an i
	var w, x, ao, ap, aq, ar, as, at, au, av, aw, ax, h, ay, az, aA i
	var aB, aC, aD, aE, y, S, aF, aG, z, aH, T, aI, aJ, A, aK i
	var aL, aM, aN, aO, aP, aQ j
	_ = av
	U = m.G0
	b = U - 32
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	D = l1 + base.B2i32(B == C)
	k = 170
	l = base.I32_div_u_s(D, k)
	f = base.B2i32(D-l*k != 0)
	g = l + f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = base.I32_div_u_s(E, k)
	if u(g) < u(n) {
		goto d
	}
	d = n
e:
	if u(n) < u(g) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = d*-170 + E
	o = d
g:
	if o == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = F + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = V
	Fn31678(m, l0, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = o + -1
	goto g
d:
	d = g
	goto e
c:
	m.G0 = b + 32
	return
f:
	q = g - d
	X = *I(p.Add(a, v(u(l0))+12))
	Y = *I(p.Add(a, u(l0)))
	G = X - Y
	H = 2
	r = (B - C) >> (uint(H) % 32)
	if u(G>>(uint(H)%32)-r) < u(q) {
		goto h
	}
	e = l
i:
	if f-d+e != 0 {
		goto j
	}
	K = d
k:
	L = f + e
	s = 0
l:
	if L-d == s {
		goto m
	}
	ae = Fn9012(m, 4080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ae
	Fn31685(m, l0, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l0))+4))
	if ah-ai == 4 {
		goto n
	}
	N = 170
o:
	aj = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = N + aj
	s = s + 1
	goto l
a:
	return
h:
	P = G >> 1
	Q = q + r
	if u(Q) < u(P) {
		goto p
	}
	R = Q
q:
	c = Fn31680(m, b+12, R, r-d, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = q
r:
	if w != 0 {
		goto s
	}
	x = d
t:
	if x == 0 {
		goto u
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	Fn31788(m, c, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = aq + 4
	x = x + -1
	goto t
v:
	K = f + e
	goto k
j:
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, v(u(l0))+8))
	if Z == aa {
		goto v
	}
	ab = Fn9012(m, 4080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	Fn31679(m, l0, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = e + -1
	goto i
m:
	ak = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ak + K*-170
	t = 0
w:
	if L == t {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = O + 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = al
	Fn31678(m, l0, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = t + 1
	goto w
n:
	N = 169
	goto o
p:
	R = P
	goto q
x:
	w = w + -1
	goto r
b:
	aJ = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31689(m, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A == 0 {
		goto y
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, A, aK-A)
	a = m.M
y:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
u:
	aE = *I(p.Add(a, v(u(l0))+8))
	y = aE
z:
	S = *I(p.Add(a, v(u(l0))+4))
	if y != S {
		goto A
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aF = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = aF
	*I(p.Add(a, v(u(c))+4)) = S
	*J(p.Add(a, u(l0))) = aN
	aO = *J(p.Add(a, v(u(l0))+8))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aP
	*J(p.Add(a, v(u(c))+8)) = aO
	aG = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = aG + d*-170
	Fn31689(m, c)
	a = m.M
	z = *I(p.Add(a, u(c)))
	if z == 0 {
		goto B
	}
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, z, aH-z)
	a = m.M
B:
	goto c
s:
	ar = Fn9012(m, 4080)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = ar
	Fn31681(m, c, b+8)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto x
	}
C:
	au = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	if au != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = b
	av = Fn9042(m, i(aL))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = ax
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h != ay {
		goto E
	}
	Fn9045(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9018(m, aD, 4080)
	a = m.M
	h = h + 4
	goto D
F:
	aA = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		{
			m.ExcTag = u(aA)
			m.ExcVals[0] = v(aM)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	T = y + -4
	Fn31684(m, c, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	y = T
	goto z
}
func Fn33700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, B, C, D, k, l, f, g, E, n, d, o, F, V, W i
	var q, X, Y, G, H, r, e, Z, aa, ab, ac, ad, K, L, s, ae i
	var af, ag, ah, ai, N, aj, ak, t, O, al, am, P, Q, R, c, an i
	var w, x, ao, ap, aq, ar, as, at, au, av, aw, ax, h, ay, az, aA i
	var aB, aC, aD, aE, y, S, aF, aG, z, aH, T, aI, aJ, A, aK i
	var aL, aM, aN, aO, aP, aQ j
	_ = av
	U = m.G0
	b = U - 32
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, v(u(l0))+4))
	D = l1 + base.B2i32(B == C)
	k = 170
	l = base.I32_div_u_s(D, k)
	f = base.B2i32(D-l*k != 0)
	g = l + f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = base.I32_div_u_s(E, k)
	if u(g) < u(n) {
		goto d
	}
	d = n
e:
	if u(n) < u(g) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = d*-170 + E
	o = d
g:
	if o == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = F + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = V
	Fn33613(m, l0, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = o + -1
	goto g
d:
	d = g
	goto e
c:
	m.G0 = b + 32
	return
f:
	q = g - d
	X = *I(p.Add(a, v(u(l0))+12))
	Y = *I(p.Add(a, u(l0)))
	G = X - Y
	H = 2
	r = (B - C) >> (uint(H) % 32)
	if u(G>>(uint(H)%32)-r) < u(q) {
		goto h
	}
	e = l
i:
	if f-d+e != 0 {
		goto j
	}
	K = d
k:
	L = f + e
	s = 0
l:
	if L-d == s {
		goto m
	}
	ae = Fn9012(m, 4080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ae
	Fn33620(m, l0, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l0))+4))
	if ah-ai == 4 {
		goto n
	}
	N = 170
o:
	aj = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = N + aj
	s = s + 1
	goto l
a:
	return
h:
	P = G >> 1
	Q = q + r
	if u(Q) < u(P) {
		goto p
	}
	R = Q
q:
	c = Fn33615(m, b+12, R, r-d, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = q
r:
	if w != 0 {
		goto s
	}
	x = d
t:
	if x == 0 {
		goto u
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	Fn33703(m, c, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = aq + 4
	x = x + -1
	goto t
v:
	K = f + e
	goto k
j:
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, v(u(l0))+8))
	if Z == aa {
		goto v
	}
	ab = Fn9012(m, 4080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	Fn33614(m, l0, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = e + -1
	goto i
m:
	ak = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ak + K*-170
	t = 0
w:
	if L == t {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = O + 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = al
	Fn33613(m, l0, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = t + 1
	goto w
n:
	N = 169
	goto o
p:
	R = P
	goto q
x:
	w = w + -1
	goto r
b:
	aJ = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33624(m, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A == 0 {
		goto y
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, A, aK-A)
	a = m.M
y:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
u:
	aE = *I(p.Add(a, v(u(l0))+8))
	y = aE
z:
	S = *I(p.Add(a, v(u(l0))+4))
	if y != S {
		goto A
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aF = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = aF
	*I(p.Add(a, v(u(c))+4)) = S
	*J(p.Add(a, u(l0))) = aN
	aO = *J(p.Add(a, v(u(l0))+8))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aP
	*J(p.Add(a, v(u(c))+8)) = aO
	aG = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = aG + d*-170
	Fn33624(m, c)
	a = m.M
	z = *I(p.Add(a, u(c)))
	if z == 0 {
		goto B
	}
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, z, aH-z)
	a = m.M
B:
	goto c
s:
	ar = Fn9012(m, 4080)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = ar
	Fn33616(m, c, b+8)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto x
	}
C:
	au = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	if au != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = b
	av = Fn9042(m, i(aL))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = ax
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h != ay {
		goto E
	}
	Fn9045(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9018(m, aD, 4080)
	a = m.M
	h = h + 4
	goto D
F:
	aA = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		{
			m.ExcTag = u(aA)
			m.ExcVals[0] = v(aM)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	T = y + -4
	Fn33619(m, c, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	y = T
	goto z
}
func Fn37045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, b, C, a0, n, t, k, a1, c, a2, E, F, o, G, H, K i
	var a3, a4, L, N, O, a5, a6, P, Q, R, S, a7, a8, T, U, V i
	var W, X, a9, Y, Z, aa, ab, ba, ac, ad, w, ae, af, x, q, bb i
	var l, bc, e, bd, ag, ah, r, ai, aj, ak, be, bf, f, bg, bh, bi i
	var bj, bk, bl, bm, bn, al, bo, bp, am, g, bq, an, ao, s, ap, aq i
	var ar, br, bs, bt, bu, bv, bw, bx, y, z, as, by, A, at, bz, bA i
	var au, av, B, aw, ax, h i
	var ay, bB, az, bC, aA, aB, bD, aC, bE, aD, aE, bF, aF, bG, aG, aH d
	var bH, aI, bI, aJ, aK, bJ, aL, bK, aM, aN, bL, aO, bM, aP, aQ, bN d
	var aR, bO, aS, aT, bP, aU, bQ, aV, aW, bR, aX, bS, aY d
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 j
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl j
	_, _, _, _ = bm, bt, bw, bz
	aZ = m.G0
	b = aZ - 176
	m.G0 = b
	C = 1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch a0 - n {
	case 0, 1:
		h = C
		goto b
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	Y = b + 72
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = b7
	Fn36998(m, l0, Y, 2, 0)
	a = m.M
	b8 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = b8
	Z = b + 56
	b9 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = b9
	Fn36998(m, l0, Z, 1, 0)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, v(u(b))+48)) = aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*I(p.Add(a, v(u(b))+52)) = ab
	Fn37039(m, b+64, b+56, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = b + 40
	ad = b + 72
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = ca
	Fn36998(m, ad, ac, 1, 0)
	a = m.M
	w = C
	ae = aa
	af = ab
	x = 0
i:
	q = *I(p.Add(a, v(u(b))+40))
	bb = *I(p.Add(a, u(l1)))
	if q == bb {
		goto d
	}
	l = Fn36742(m, b+40)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = Fn36742(m, b+72)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = d(0)
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = cb | 2199023255552
	ag = *I(p.Add(a, v(u(l))+8))
	if ag == 0 {
		aI = aH
		goto j
	}
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	aI = bH
j:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = cc | 2199023255552
	ah = *I(p.Add(a, v(u(e))+8))
	if ah == 0 {
		aJ = aH
		goto k
	}
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	aJ = bI
k:
	cd = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = cd | 2199023255552
	r = *I(p.Add(a, v(u(l))+8))
	if base.F64_eq(aI, aJ) != 0 {
		goto l
	}
	aK = d(0)
	if r == 0 {
		aL = aK
		goto m
	}
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aL = bJ
m:
	ce = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = ce | 2199023255552
	ai = *I(p.Add(a, v(u(e))+8))
	if ai == 0 {
		aM = aK
		goto n
	}
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aM = bK
n:
	ak = base.F64_lt(aL, aM)
o:
	if ak == 0 {
		au = w
		av = x
		B = q
		goto p
	}
	be = Fn36742(m, b+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = Fn23507(m, b+8, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+72)) = q
	*I(p.Add(a, v(u(b))+4)) = af
	*I(p.Add(a, u(b))) = ae
	bh = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+76)) = bh
q:
	bi = Fn36742(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = Fn36742(m, b+72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	bm = Fn23509(m, bk, bi)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	al = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(b))+72)) = al
	bo = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+76)) = bo
	bp = *I(p.Add(a, u(l0)))
	if al == bp {
		goto r
	}
	am = 1
	Fn36998(m, b, b, am, am)
	a = m.M
	g = Fn36742(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	aQ = d(0)
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = cg | 2199023255552
	an = *I(p.Add(a, v(u(f))+8))
	if an == 0 {
		aR = aQ
		goto s
	}
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	aR = bN
s:
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = ch | 2199023255552
	ao = *I(p.Add(a, v(u(g))+8))
	if ao == 0 {
		aS = aQ
		goto t
	}
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	aS = bO
t:
	ci = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = ci | 2199023255552
	s = *I(p.Add(a, v(u(f))+8))
	if base.F64_eq(aR, aS) != 0 {
		goto u
	}
	aT = d(0)
	if s == 0 {
		aU = aT
		goto v
	}
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	aU = bP
v:
	cj = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = cj | 2199023255552
	ap = *I(p.Add(a, v(u(g))+8))
	if ap == 0 {
		aV = aT
		goto w
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	aV = bQ
w:
	ar = base.F64_lt(aU, aV)
x:
	if ar != 0 {
		goto q
	}
r:
	br = Fn36742(m, b+72)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = Fn23509(m, br, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	y = x + 1
	if y != 8 {
		A = w
		at = q
		goto y
	}
	z = b + 40
	Fn36998(m, z, z, 1, 0)
	a = m.M
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	by = *I(p.Add(a, u(l1)))
	A = base.B2i32(as == by)
	at = as
y:
	bz = Fn23508(m, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if y == 8 {
		h = A
		goto b
	}
	au = A
	av = y
	B = at
p:
	*I(p.Add(a, v(u(b))+72)) = B
	aw = *I(p.Add(a, v(u(b))+44))
	*I(p.Add(a, v(u(b))+76)) = aw
	ax = b + 40
	Fn36998(m, ax, ax, 1, 0)
	a = m.M
	w = au
	ae = B
	af = aw
	x = av
	goto i
b:
	m.G0 = b + 176
	return h & 1
d:
	h = 1
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = n
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = a8
	T = 1
	U = b + 104
	b3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = b3
	Fn36998(m, l0, U, T, 0)
	a = m.M
	V = b + 96
	b4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = b4
	Fn36998(m, l0, V, 2, 0)
	a = m.M
	W = b + 88
	b5 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = b5
	Fn36998(m, l0, W, 3, 0)
	a = m.M
	X = 1
	Fn36998(m, l1, l1, X, X)
	a = m.M
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+80)) = b6
	Fn37041(m, b+112, b+104, b+96, b+88, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = T
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = n
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = a6
	P = 1
	Q = b + 136
	b0 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = b0
	Fn36998(m, l0, Q, P, 0)
	a = m.M
	R = b + 128
	b1 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = b1
	Fn36998(m, l0, R, 2, 0)
	a = m.M
	S = 1
	Fn36998(m, l1, l1, S, S)
	a = m.M
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+120)) = b2
	Fn37040(m, b+144, b+136, b+128, b+120)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	h = P
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = n
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = a4
	L = 1
	N = b + 160
	bY = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = bY
	Fn36998(m, l0, N, L, 0)
	a = m.M
	O = 1
	Fn36998(m, l1, l1, O, O)
	a = m.M
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+152)) = bZ
	Fn37039(m, b+168, b+160, b+152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = L
	goto b
e:
	t = 1
	Fn36998(m, l1, l1, t, t)
	a = m.M
	k = Fn36742(m, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = Fn36742(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ay = d(0)
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = bT | 2199023255552
	E = *I(p.Add(a, v(u(k))+8))
	if E == 0 {
		az = ay
		goto z
	}
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	az = bB
z:
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = bU | 2199023255552
	F = *I(p.Add(a, v(u(c))+8))
	if F == 0 {
		aA = ay
		goto A
	}
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aA = bC
A:
	bV = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = bV | 2199023255552
	o = *I(p.Add(a, v(u(k))+8))
	if base.F64_eq(az, aA) != 0 {
		goto B
	}
	aB = d(0)
	if o == 0 {
		aC = aB
		goto C
	}
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aC = bD
C:
	bW = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bW | 2199023255552
	G = *I(p.Add(a, v(u(c))+8))
	if G == 0 {
		aD = aB
		goto D
	}
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	aD = bE
D:
	K = base.F64_lt(aC, aD)
E:
	if K == 0 {
		h = t
		goto b
	}
	Fn37037(m, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto d
	}
a:
	return 0
B:
	aE = d(0)
	if o == 0 {
		aF = aE
		goto F
	}
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aF = bF
F:
	bX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bX | 2199023255552
	H = *I(p.Add(a, v(u(c))+8))
	if H == 0 {
		aG = aE
		goto G
	}
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	aG = bG
G:
	K = base.F64_lt(aF, aG)
	goto E
l:
	aN = d(0)
	if r == 0 {
		aO = aN
		goto H
	}
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aO = bL
H:
	cf = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = cf | 2199023255552
	aj = *I(p.Add(a, v(u(e))+8))
	if aj == 0 {
		aP = aN
		goto I
	}
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	aP = bM
I:
	ak = base.F64_lt(aO, aP)
	goto o
c:
	bv = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = Fn23508(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
u:
	aW = d(0)
	if s == 0 {
		aX = aW
		goto J
	}
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aX = bR
J:
	ck = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = ck | 2199023255552
	aq = *I(p.Add(a, v(u(g))+8))
	if aq == 0 {
		aY = aW
		goto K
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	aY = bS
K:
	ar = base.F64_lt(aX, aY)
	goto x
}
func Fn40917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, T, c, f, x, y, e, U, z, V, W, X, A, C, E, Y i
	var Z, F, aa, h, ab, G, l, ac, ad, n, g, ae, af, ag, k, o i
	var q, r, s, t, H, ah, ai, aj, K, L, ak, al, N, O, am, P i
	var Q, R i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC j
	var aD, aE, aF j
	var aG, aH, aI, aJ, S d
	w = 0
	T = m.G0
	c = T - 192
	m.G0 = c
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = an
	f = 8
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
	*J(p.Add(a, v(u(l0))+16)) = 0
	x = l1 + f
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ap
	y = l2 + f
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = as
	at = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = at
	au = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+16)) = au
	av = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = av
	aw = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(c))) = aw
	e = Fn34203(m, c+16, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 1 <= e {
		goto d
	}
	z = 0
	P = z
	Q = w
	R = z
e:
	*I(p.Add(a, v(u(l0))+20)) = Q
	*I(p.Add(a, v(u(l0))+16)) = R
	*I(p.Add(a, v(u(l0))+24)) = P
	m.G0 = c + 192
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*J(p.Add(a, v(u(c))+176)) = 0
	if u(e) < 67108864 {
		goto f
	}
	Fn40532(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	al = *I(p.Add(a, v(u(c))+104))
	N = c + 176
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if O == 0 {
		goto g
	}
	am = *I(p.Add(a, u(N)))
	Fn9018(m, am, O<<5)
	a = m.M
g:
	P = al
	Q = s
	R = e
	goto e
a:
	aj = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = c + 176
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if L == 0 {
		goto h
	}
	ak = *I(p.Add(a, u(K)))
	Fn9018(m, ak, L<<5)
	a = m.M
h:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
f:
	W = Fn9012(m, e<<5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+128)) = e
	A = 0
	*I(p.Add(a, v(u(c))+120)) = A
	*I(p.Add(a, v(u(c))+184)) = e
	*I(p.Add(a, v(u(c))+176)) = W
	*I(p.Add(a, v(u(c))+124)) = c + 176
	C = c + 120
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if E == A {
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, E, Y<<5)
	a = m.M
i:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = ax
	Z = 0
	*B(p.Add(a, v(u(c))+168)) = b(Z)
	ay = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+152)) = ay
	F = c + 88
j:
	aa = Fn34202(m, c+32, c+48)
	a = m.M
	if aa^1 == 0 {
		goto k
	}
	h = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+112)) = h
	ab = i(*B(p.Add(a, v(u(c))+44)))
	if ab != 0 {
		goto l
	}
	G = 24
m:
	l = h + G
	*I(p.Add(a, v(u(c))+116)) = l
	Fn40789(m, c+120, c+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	az = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = aA
	S = d(0.5)
	*D(p.Add(a, v(u(c))+80)) = base.F64_mul(base.F64_add(aJ, aI), S)
	*D(p.Add(a, v(u(c))+72)) = base.F64_mul(base.F64_add(aH, aG), S)
	ad = *I(p.Add(a, v(u(c))+176))
	n = *I(p.Add(a, v(u(c))+180))
	g = ad + n<<5
	ae = *I(p.Add(a, v(u(c))+184))
	if n == ae {
		goto n
	}
	aB = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = aC
	aD = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = aE
	*I(p.Add(a, v(u(c))+180)) = n + 1
o:
	Fn34189(m, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
k:
	o = 8
	r = 1
	t = 0
	k = o
	q = r
	s = t
p:
	if u(e) <= u(k) {
		goto q
	}
	o = k << 3
	r = k
	t = s + 1
	k = o
	q = r
	s = t
	goto p
l:
	G = 0
	goto m
n:
	Fn40921(m, c+188, c+176, g, c+72)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
q:
	*I(p.Add(a, v(u(c))+112)) = q
	*I(p.Add(a, v(u(c))+116)) = i(u(q) >> 2)
	H = *I(p.Add(a, v(u(c))+176))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = H
	ah = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+68)) = H + ah<<5
	Fn40922(m, c+72, c+188, c+68, c+120, e, c+112, l0, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn41183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, c, N, e, f, r, l, aq, A, ar, O, as, P, at, au, av i
	var aw, ax, ay, az, s, Q, aA, C, R, S, T, aB, U, V, W, X i
	var Y, t, w, E, Z, aa, aC, ab, g, aD, F, ac, n, x, aE, aF i
	var aG, aH, G, ad, ae, aI, af, ag, y, K, ah, ai, aJ, aj, k, aK i
	var L, ak, o, z, aL, q, aM, al, aN, am, aO, aP, an i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 d
	var ao, a2, a3 j
	_, _ = aN, aO
	ap = m.G0
	c = ap - 272
	m.G0 = c
	N = 24
	e = l1 + N
	f = l2 + N
	r = 1
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(aQ, aR) != 0 {
		l = r
		goto b
	}
	aS = *D(p.Add(a, v(u(e))+8))
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(aS, aT) != 0 {
		l = r
		goto b
	}
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	aV = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(aU, aV) != 0 {
		l = r
		goto b
	}
	aW = *D(p.Add(a, v(u(e))+16))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(aW, aX) != 0 {
		l = r
		goto b
	}
	l = 0
b:
	if l != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	ar = *I(p.Add(a, v(u(l0))+16))
	O = *I(p.Add(a, v(u(l0))+12))
	as = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, v(u(l0))+4))
	at = *I(p.Add(a, u(l0)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if au != 1 {
		goto d
	}
	av = *I(p.Add(a, v(u(l1))+80))
	aw = *I(p.Add(a, v(u(l1))+84))
	if u(av+1) < u(aw) {
		goto a
	}
d:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if ax != 1 {
		goto e
	}
	ay = *I(p.Add(a, v(u(l2))+80))
	az = *I(p.Add(a, v(u(l2))+84))
	if u(ay+1) < u(az) {
		goto a
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, v(u(l2))+16))
	if -1 < Q {
		goto f
	}
	C = O + 4
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	S = *I(p.Add(a, v(u(l1))+72))
	T = 24
	aB = *I(p.Add(a, v(u(l1))+76))
	U = aB * T
	V = s + U
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	t = *I(p.Add(a, v(u(C))+4))
	w = S * T
	E = S
h:
	if U != w {
		goto i
	}
	F = V
j:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+264)) = R
	*I(p.Add(a, v(u(c))+260)) = s
	*I(p.Add(a, v(u(c))+256)) = F
	Fn29670(m, c+256, ac)
	a = m.M
	Fn29670(m, c+256, 1)
	a = m.M
	n = F
	x = E
k:
	if n == V {
		goto a
	}
	aE = Fn30875(m, 0-X, n, e, f, A)
	a = m.M
	if aE != 0 {
		goto a
	}
	aF = 0
	*B(p.Add(a, v(u(c))+252)) = b(aF)
	aG = 1
	*B(p.Add(a, v(u(c))+248)) = b(aG)
	*I(p.Add(a, v(u(c))+244)) = R
	*I(p.Add(a, v(u(c))+240)) = s
	aH = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+236)) = aH
	G = 24
	ad = n + G
	*I(p.Add(a, v(u(c))+232)) = ad
	*I(p.Add(a, v(u(c))+228)) = n
	*I(p.Add(a, v(u(c))+224)) = x
	*I(p.Add(a, v(u(c))+220)) = l1
	ae = *I(p.Add(a, v(u(l2))+72))
	aI = *I(p.Add(a, v(u(l2))+76))
	af = aI * G
	ag = t + af
	y = ae * G
	K = ae
l:
	if af != y {
		goto m
	}
	L = ag
n:
	ak = 1
	*B(p.Add(a, v(u(c))+216)) = b(ak)
	*I(p.Add(a, v(u(c))+212)) = Y
	*I(p.Add(a, v(u(c))+208)) = t
	*I(p.Add(a, v(u(c))+204)) = L
	Fn29670(m, c+204, ak)
	a = m.M
	o = L
	z = K
o:
	Fn29670(m, c+204, 1)
	a = m.M
	if o == ag {
		goto c
	}
	aL = Fn30875(m, 0-W, o, f, e, A)
	a = m.M
	if aL != 0 {
		goto c
	}
	q = 0
	*B(p.Add(a, v(u(c))+200)) = b(q)
	*B(p.Add(a, v(u(c))+196)) = b(q)
	*I(p.Add(a, v(u(c))+192)) = Y
	*I(p.Add(a, v(u(c))+188)) = t
	aM = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+184)) = aM
	al = o + 24
	*I(p.Add(a, v(u(c))+180)) = al
	*I(p.Add(a, v(u(c))+176)) = o
	*I(p.Add(a, v(u(c))+172)) = z
	*I(p.Add(a, v(u(c))+168)) = l2
	ao = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = ao
	*J(p.Add(a, v(u(c))+8)) = ao
	*H(p.Add(a, v(u(c))+36)) = h(q)
	*I(p.Add(a, v(u(c))+32)) = -1
	*B(p.Add(a, v(u(c))+28)) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, u(c))) = 10841320
	aN = Fn30876(m, c+40)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+60)) = am
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+44)) = at
	*I(p.Add(a, v(u(c))+124)) = am
	*I(p.Add(a, v(u(c))+120)) = z
	*I(p.Add(a, v(u(c))+108)) = as
	a2 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = a2
	a3 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = a3
	aO = Fn41196(m, c+220, c+168, c, ar, A, aq)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto p
	}
	o = al
	z = z + 1
	goto o
a:
	m.G0 = c + 272
	return
f:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	C = aA + Q*24
	goto g
i:
	Z = s + w
	aa = Z + 24
	aC = m.G0
	ab = 32
	g = aC - ab
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 10841320
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = aY
	aZ = *D(p.Add(a, v(u(aa))+8))
	*D(p.Add(a, v(u(g))+16)) = aZ
	aD = Fn30899(m, X, g+8, e, f)
	a = m.M
	m.G0 = g + ab
	if aD == 0 {
		F = Z
		goto j
	}
	w = w + 24
	E = E + 1
	goto h
m:
	ah = t + y
	ai = ah + 24
	aJ = m.G0
	aj = 32
	k = aJ - aj
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = 10841320
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = a0
	a1 = *D(p.Add(a, v(u(ai))+8))
	*D(p.Add(a, v(u(k))+16)) = a1
	aK = Fn30899(m, W, k+8, f, e)
	a = m.M
	m.G0 = k + aj
	if aK == 0 {
		L = ah
		goto n
	}
	y = y + 24
	K = K + 1
	goto l
c:
	an = 1
	Fn29670(m, c+256, an)
	a = m.M
	n = ad
	x = x + an
	goto k
p:
	return
}
func Fn43977(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var ab, c, s, O, P, ac, ad, ae, af, ag, ah, ai, d, aj, ak, t i
	var Q, al, w, R, f, S, x, am, an, ao, T, g, ap, y, z, aq i
	var ar, A, U, n, V, C, W, D, as, E, F, at, G, K, au, av i
	var aw, ax, ay, X, az, aA, L, aB, aC, aD, aE, N, e, aF, l, aG i
	var aH, o i
	var q, Y, r, aI, Z, aa j
	_, _, _ = au, ax, aC
	ab = m.G0
	c = ab - 2608
	m.G0 = c
	if base.B2i32(l2 == 0) == 0 {
		goto g
	}
	o = 0
b:
	m.G0 = c + 2608
	return o
g:
	s = l1
	q = l2
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Y = 2048
	if v(q) < v(Y) {
		goto i
	}
	r = Y
j:
	P = base.I32_wrap_i64(r)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, O, c+560, s, P)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto k
	}
	ag = Fn2553(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2562(m, ag, c+48, 512)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = Fn9626(m, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	Q = Fn64572(m, ak, 65536, t, t)
	a = m.M
	if Q == t {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 1
l:
	al = *I(p.Add(a, u(d)))
	w = 0
	R = Fn64572(m, al, 2, w, w)
	a = m.M
	if R == w {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 13323
m:
	f = 0
n:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[38]))), 0, 1))))
	if S == 47 {
		goto d
	}
	if S == 92 {
		goto d
	}
	f = f + -1
	goto n
o:
	aC = Fn9629(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	if N == 0 {
		goto p
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8964, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if aF == 3 {
		goto q
	}
r:
	*I(p.Add(a, u(c))) = c + 48
	Fn52178(m, 3801, 0, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	o = 1
	goto b
k:
	X = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	L = m.T0[aA].(func(*base.Module, i, i, j) i)(m, X, c+560, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L != 0 {
		o = L
		goto b
	}
	Z = q - r
	if Z != 0 {
		s = s + P
		q = Z
		goto h
	}
	o = L
	goto b
i:
	r = q
	goto j
a:
	return 0
d:
	x = 0
	if f != -8 {
		g = x
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[39]))), 0, 1))))
	if am != 112 {
		g = x
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[40]))), 0, 1))))
	if an != 108 {
		g = x
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[41]))), 0, 1))))
	if ao == 95 {
		goto s
	}
	T = 0
t:
	g = T
c:
	if g == 0 {
		goto e
	}
	ap = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, ap, 512, y, y)
	a = m.M
	if z == y {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	aq = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = aq
e:
	ar = *I(p.Add(a, u(d)))
	A = 0
	U = Fn64572(m, ar, 128, A, A)
	a = m.M
	if U == A {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 384
u:
	n = 34
v:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[42]))), 0, 1))))
	if V == 47 {
		goto f
	}
	if V == 92 {
		goto f
	}
	C = -1
	W = n + C
	if W != C {
		n = W
		goto v
	}
	D = C
w:
	as = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, as, 64, E, E)
	a = m.M
	if F == E {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 33 - D
	*I(p.Add(a, u(F))) = D + 511564
x:
	at = *I(p.Add(a, u(d)))
	G = 0
	K = Fn64572(m, at, 256, G, G)
	a = m.M
	if K == G {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 5
	*I(p.Add(a, u(K))) = 373731
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 48
	au = Fn9627(m, d, 13323, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto z
	}
	goto o
s:
	T = 305676
	goto t
z:
	aw = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn9629(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
f:
	D = n
	goto w
A:
	aG = 0
	*B(p.Add(a, v(u(N))+v(k[43]))) = b(aG)
	goto r
q:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = l
	*I(p.Add(a, v(u(e))+588)) = l
	*B(p.Add(a, v(u(e))+76)) = b(l)
	*H(p.Add(a, v(u(e))+68)) = h(l)
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = aa
	*I(p.Add(a, v(u(e))+72)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = l
	goto A
}
func Fn44350(m *base.Module, l0 int32, l1 int32) int32 {
	var af u
	a := m.M
	var ag, c, h, ah, ai, aj, ak, H, al, am, an, ao, ap, aq, K, ar i
	var as, at, au, o, av, aw, ax, ay, az, aA, w, x, q, L, y, aB i
	var N, aC, O, P, aD, aE, Q, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, z, aR, aS, R, r, l, aT, S, A, T, C, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, g, V, a4, d, D, s, a5, a6 i
	var a7, a8, W, a9, ba, bb, X, Y, e, E, bc, n, bd, be, bf, Z i
	var bg, bh, bi, bj, bk, bl, bm, aa, bn, bo, bp, bq, ab, br, bs, ac i
	var ad, bt, bu, F, bv, bw, bx, by, bz, bA, f i
	var bB, bC, G, bD, bE, bF, bG, bH, bI, bJ, bK, bL, t, ae, bM j
	_, _, _, _, _, _, _, _, _ = aH, aJ, aN, aV, ba, bh, br, bt, bz
	ag = m.G0
	c = ag - 960
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6588, 1))))
	if ah&2 != 0 {
		goto m
	}
	ai = *I(p.Add(a, v(u(h))+v(k[44])))
	if ai != 0 {
		goto n
	}
m:
	aj = *I(p.Add(a, v(u(h))+1792))
	if aj != 1 {
		goto o
	}
n:
	ak = i(*B(p.Add(a, v(u(h))+v(k[45]))))
	if ak&1 == 0 {
		K = h
		goto p
	}
	H = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i, i, i, i, i, i))(m, l1, 3, H, l0+360, 1233631, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+288))
	Fn45648(m, l1, ao, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+288))
	K = aq
p:
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44975(m, ar, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
o:
	at = *I(p.Add(a, v(u(l0))+56))
	if at != 42 {
		goto f
	}
	au = *I(p.Add(a, v(u(l0))+288))
	o = Fn45684(m, c+60, l1, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 1
	*I(p.Add(a, v(u(c))+48)) = 20
	*I(p.Add(a, v(u(c))+44)) = 903163
	*I(p.Add(a, v(u(c))+52)) = c + 44
	bB = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+32)) = bB
	aw = Fn45688(m, o, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	if aw != 0 {
		goto q
	}
	ay = *I(p.Add(a, v(u(l0))+288))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 1756, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	w = 6038
	x = 0
	q = -40
r:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[2]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[3]))), 0, 4)))
	if w < y {
		goto h
	}
	if L+y <= w {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	N = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+(w-y)<<(uint(N)%32)+x<<(uint(N)%32))), 0, 4)))
	P = aC
s:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = 829413
	Q = 1
	m.T0[aE].(func(*base.Module, i, i, i, i, i, i))(m, l1, Q, 6038, l0+360, P, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto g
	}
	bx = *I(p.Add(a, v(u(l0))+288))
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 6330, 1))) = b(by)
	bz = Fn45685(m, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	f = Q
b:
	m.G0 = c + 960
	return f
a:
	return 0
f:
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	aN = Fn9559(m, aM+4, aL)
	a = m.M
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	switch aO + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	aY = *I(p.Add(a, v(u(l0))+288))
	aZ = Fn44831(m, aY, l0+360)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		f = 1
		goto b
	}
	a1 = *I(p.Add(a, v(u(l0))+288))
	a2 = Fn44833(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+288))
	G = *J(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1896, 8))) = G
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6224, 4)))
	if V == 64 {
		goto v
	}
	if V != 2 {
		goto w
	}
v:
	a4 = *I(p.Add(a, v(u(g))+1184))
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 8248, 8))) = G
w:
	bD = *J(p.Add(a, v(u(l0))+204))
	*J(p.Add(a, v(u(g))+1936)) = bD
	bE = *J(p.Add(a, v(u(l0))+136))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6896, 4)))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(g+1808)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bF
	bG = *J(p.Add(a, v(u(g))+1800))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bG
	D = base.B2i32(a2 == 2)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a6 = *I(p.Add(a, u(c)))
	if a5 != a6 {
		goto i
	}
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if bH != bI {
		goto i
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1092, 1))))
	if a7 != 0 {
		goto x
	}
i:
	bJ = Fn61963(m)
	a = m.M
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if a8 != 0 {
		goto j
	}
	W = 0
	a9 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(W), base.Ui32(i(1))))
	if a9 == W {
		goto j
	}
y:
	ba = Fn9073(m)
	a = m.M
	bb = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if bb != 0 {
		goto y
	}
j:
	X = *I(p.Add(a, u(d)))
	bK = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = bK
	Y = 8
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 8))) = bL
	e = *I(p.Add(a, u(d)))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))) = b(E)
	*I(p.Add(a, v(u(e))+52)) = E
	bc = 1
	*B(p.Add(a, v(u(e))+49)) = b(bc)
	*B(p.Add(a, v(u(e))+48)) = b(D)
	t = 0
	*J(p.Add(a, v(u(e))+40)) = t
	*J(p.Add(a, v(u(e))+32)) = bJ
	*J(p.Add(a, v(u(e))+24)) = bE
	*J(p.Add(a, v(u(e))+16)) = G
	n = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 1104, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(n+1112)), 0, 8))) = t
	*J(p.Add(a, v(u(n))+1080)) = t
	*I(p.Add(a, v(u(n))+1088)) = E
	*I(p.Add(a, v(u(n))+1096)) = 255
	bd = *I(p.Add(a, v(u(d))+8))
	if bd != 0 {
		goto d
	}
	be = 0
	base.AtomicStore32_8(m, d, i(12), be)
k:
	bm = i(*B(p.Add(a, v(u(l0))+121)))
	if bm != 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+288))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 6228, 4)))
	if bn < 2 {
		goto e
	}
	bo = Fn44833(m, aa)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 2 {
		goto e
	}
	bq = *I(p.Add(a, v(u(l0))+288))
	ab = 1
	br = Fn14832(m, bq, ab, ab)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
e:
	ac = 0
	ae = *J(p.Add(a, v(u(l0))+216))
	if ae&9223372036854775807 == 0 {
		f = ac
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+288))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 6856, 8)))
	if bM&9223372036854775807 != 0 {
		f = ac
		goto b
	}
	bt = Fn45217(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	F = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18381568, 4)))
	bw = base.AtomicLoad32_8u(m, bv, F)
	if bw != 1 {
		f = F
		goto b
	}
	*J(p.Add(a, v(u(ad))+v(k[46]))) = ae
	f = F
	goto b
q:
	aJ = Fn45685(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
g:
	aG = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = Fn45685(m, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
z:
	P = 433701
	goto s
h:
	O = q + 4
	if O != 0 {
		x = L + x
		q = O
		goto r
	}
	goto z
u:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1716, 4)))
	if aW < 2 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+360)) = 5
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1732, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = aX
	goto c
t:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	if -1 < aP {
		goto c
	}
	aQ = *I(p.Add(a, k[21]))
	z = Fn44950(m, aQ, l0+424)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = z
	*I(p.Add(a, v(u(l0))+368)) = z
	if -1 < z {
		goto c
	}
	aS = 0
	R = *I(p.Add(a, k[19]))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(aS)
	r = R + 4
A:
	af++
	if af&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	S = 0
	A = l & 2147483647
	if A == 1 {
		goto B
	}
	T = l + -1
C:
	if A == 2147483647 {
		goto D
	}
	C = T
E:
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(l), base.Ui32(C)))
	if l != aU {
		goto A
	}
	if C != 0 {
		goto l
	}
	if aT != 0 {
		goto F
	}
	if -1 < l {
		goto l
	}
F:
	aV = Fn9368(m, r, A)
	a = m.M
l:
	f = 1
	goto b
B:
	T = S
	goto C
D:
	C = S
	goto E
d:
	goto k
x:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bf != 0 {
		*B(p.Add(a, v(u(s))+48)) = b(D)
		goto k
	}
	Z = 0
	bg = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(Z), base.Ui32(i(1))))
	if bg == Z {
		goto G
	}
H:
	bh = Fn9073(m)
	a = m.M
	bi = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if bi != 0 {
		goto H
	}
G:
	bj = *I(p.Add(a, u(d)))
	*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 48, 1))) = b(D)
	bk = *I(p.Add(a, v(u(d))+8))
	if bk != 0 {
		goto d
	}
	bl = 0
	base.AtomicStore32_8(m, d, i(12), bl)
	goto d
}
func Fn46019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, G, c, d, H, K, L, N, O, e, P, Q, R, T, U, f i
	var V, W, X, g, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, s, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, t, aT, aU, aV, aW, aX, aY, aZ, w, l, x, a0 i
	var a1, q, n, y, r, a2, z, a3, A, C, a4, a5, a6, a7, a8, a9 i
	var D, h, ba, E, bb, bc, F, bd i
	var be, bf, bg, bh, bi, bj, bk j
	_, _, _, _ = aU, a4, ba, bb
	o = 0
	G = m.G0
	c = G - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(o)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	d = Fn45321(m, c+60, 11)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	e = Fn9782(m, c+48, L, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	T = *I(p.Add(a, v(u(l1))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	f = Fn9782(m, c+36, R, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	W = *I(p.Add(a, v(u(l1))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	g = Fn9646(m, c+8, 9359917)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	Fn45343(m, c+20, d, e, f, base.I32_wrap_i64(be), g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = aw
	bj = *J(p.Add(a, v(u(c))+24))
	s = 0
	*B(p.Add(a, v(u(c))+24)) = b(s)
	*J(p.Add(a, v(u(c))+112)) = bj
	*B(p.Add(a, v(u(c))+35)) = b(s)
	ax = i(*B(p.Add(a, v(u(c))+20)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ay {
		goto h
	}
	az = *I(p.Add(a, u(g)))
	aA = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
h:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		goto i
	}
	aC = *I(p.Add(a, u(f)))
	aD = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
i:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aE {
		goto j
	}
	aF = *I(p.Add(a, u(e)))
	aG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < aH {
		goto k
	}
	aI = *I(p.Add(a, v(u(d))+36))
	aJ = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
k:
	aK = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < aK {
		goto l
	}
	aL = *I(p.Add(a, v(u(d))+20))
	aM = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
l:
	aN = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < aN {
		goto m
	}
	aO = *I(p.Add(a, v(u(d))+8))
	aP = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
m:
	if ax&1 == 0 {
		goto n
	}
	aQ = 1
	*B(p.Add(a, u(l5))) = b(aQ)
	aR = *I(p.Add(a, v(u(c))+112))
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if aS < 0 {
		goto o
	}
	t = c + 112
p:
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = 434411
	Fn52178(m, 3200, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	D = *I(p.Add(a, v(u(c))+112))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	ba = base.B2i32(h < 0)
	if h < 0 {
		goto q
	}
	E = c + 112
r:
	bb = Fn9465(m, l2, E)
	a = m.M
	bc = *I(p.Add(a, v(u(c))+116))
	if h < 0 {
		goto s
	}
	F = h
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = F
	if -1 < h {
		goto u
	}
	bd = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, D, bd&2147483647)
	a = m.M
u:
	m.G0 = c + 128
	return l2
a:
	a6 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))))
	if -1 < a7 {
		goto v
	}
	a8 = *I(p.Add(a, v(u(c))+112))
	a9 = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	return 0
c:
	am = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < an {
		goto w
	}
	ao = *I(p.Add(a, v(u(d))+36))
	ap = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
w:
	aq = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < aq {
		goto x
	}
	ar = *I(p.Add(a, v(u(d))+20))
	as = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, ar, as&2147483647)
	a = m.M
x:
	at = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < at {
		goto y
	}
	au = *I(p.Add(a, v(u(d))+8))
	av = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, au, av&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
d:
	ai = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aj {
		goto z
	}
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto c
e:
	ae = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < af {
		goto A
	}
	ag = *I(p.Add(a, u(f)))
	ah = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
g:
	aa = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto B
	}
	ac = *I(p.Add(a, u(g)))
	ad = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto e
n:
	aU = Fn7950(m, c+112, 1102213, 79)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l1)))
	if u(aW) < 4 {
		goto b
	}
	aX = *I(p.Add(a, v(u(l1))+12))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	if aY == 0 {
		goto b
	}
	aZ = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+384)), 0, 4)))
	l = 4030
	x = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1756, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 52, 4)))
	q = x
	n = -40
C:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[2]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 4)))
	if l < r {
		goto f
	}
	if y+r <= l {
		goto f
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	z = 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+(l-r)<<(uint(z)%32)+q<<(uint(z)%32))), 0, 4)))
	C = a3
D:
	a4 = Fn24115(m, w, l, x, 1, C, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
o:
	t = aR
	goto p
E:
	C = 433701
	goto D
f:
	A = n + 4
	if A != 0 {
		q = y + q
		n = A
		goto C
	}
	goto E
q:
	E = D
	goto r
s:
	F = bc
	goto t
}
func Fn48321(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, r, c, w, x, y, z, e, A, f, B, s, C, D, E i
	var F, G, H, K, L, N, O, P, g, Q, h, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, k, ae, l, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, n, ar, as, at, au, av, aw, ax, o, ay i
	var az, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM i
	var q, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	_ = y
	t = m.G0
	b = t - 32
	m.G0 = b
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	r = l0 + 44
	base.MemoryFill(m, r, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11041324
	c = l0 + 4
	w = Fn46608(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12400(m, l0+8, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 827964)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 228499)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	s = 0
	Fn48023(m, c, s, e, f, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, u(f)))
	Fn9058(m, N)
	a = m.M
f:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto g
	}
	P = *I(p.Add(a, u(e)))
	Fn9058(m, P)
	a = m.M
g:
	g = Fn11138(m, b+20, 768276)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 61394)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aa {
		goto i
	}
	ab = *I(p.Add(a, u(h)))
	Fn9058(m, ab)
	a = m.M
i:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ac {
		goto j
	}
	ad = *I(p.Add(a, u(g)))
	Fn9058(m, ad)
	a = m.M
j:
	k = Fn11138(m, b+20, 544931)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 1500027)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, u(l)))
	Fn9058(m, ao)
	a = m.M
l:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ap {
		goto m
	}
	aq = *I(p.Add(a, u(k)))
	Fn9058(m, aq)
	a = m.M
m:
	n = Fn11138(m, b+20, 228279)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn25388(m, r, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto n
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aw {
		goto o
	}
	ax = *I(p.Add(a, u(n)))
	Fn9058(m, ax)
	a = m.M
o:
	o = Fn11138(m, b+20, 1414895)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn25388(m, l0+56, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto p
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aL {
		goto q
	}
	aM = *I(p.Add(a, u(o)))
	Fn9058(m, aM)
	a = m.M
q:
	m.G0 = b + 32
	return l0
a:
	aD = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11041372
	aE = m.G0
	d = aE - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aF {
		goto r
	}
	aG = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aG)
	a = m.M
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	aH = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, aH)
	a = m.M
	aI = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, aI)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	aJ = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aJ {
		goto s
	}
	aK = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aK)
	a = m.M
s:
	m.G0 = d + 16
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
b:
	G = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < H {
		goto t
	}
	K = *I(p.Add(a, u(e)))
	Fn9058(m, K)
	a = m.M
t:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
e:
	D = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < E {
		goto u
	}
	F = *I(p.Add(a, u(f)))
	Fn9058(m, F)
	a = m.M
u:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto b
c:
	X = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Y {
		goto v
	}
	Z = *I(p.Add(a, u(g)))
	Fn9058(m, Z)
	a = m.M
v:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
h:
	U = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < V {
		goto w
	}
	W = *I(p.Add(a, u(h)))
	Fn9058(m, W)
	a = m.M
w:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto c
d:
	ak = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < al {
		goto x
	}
	am = *I(p.Add(a, u(k)))
	Fn9058(m, am)
	a = m.M
x:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
k:
	ah = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ai {
		goto y
	}
	aj = *I(p.Add(a, u(l)))
	Fn9058(m, aj)
	a = m.M
y:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto d
n:
	at = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < au {
		goto z
	}
	av = *I(p.Add(a, u(n)))
	Fn9058(m, av)
	a = m.M
z:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
p:
	aA = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aB {
		goto A
	}
	aC = *I(p.Add(a, u(o)))
	Fn9058(m, aC)
	a = m.M
A:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
}
func Fn48409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, c, d, Y, C, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, D i
	var aj, s, E, l, F, ak, G, e, H, al, J, am, b, an, n, t i
	var ao, ap, aq, ar, as, o, at, K, au, L, av, N, aw, q, ax, ay i
	var w, az, O, P, x, aA, aB, aC, f, y, aD, aE, aF, aG, aH, aI i
	var aJ, g, z, aK, aL, aM, aN, aO, Q, aP, aQ, aR, aS, R, aT, r i
	var aU, T, aV, U, aW, aX, aY, aZ, a0, a1, a2, a3, h, a4, k, A i
	var a5, a6, a7, a8, V, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var W, bk, bl i
	var bm, bn j
	_, _, _, _, _, _, _ = aF, aM, aU, aZ, a7, bg, bk
	X = m.G0
	c = X - 272
	m.G0 = c
	d = Fn47148(m, c+24, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	C = Fn48400(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn47144(m, d, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn47146(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	D = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = d + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 4, 4)))
	if E == 0 {
		goto f
	}
	l = E
	F = s
h:
	ak = Fn25398(m, l+16, D)
	a = m.M
	G = base.I32_extend8_s(ak)
	if G < 0 {
		goto i
	}
	e = l
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		l = H
		F = e
		goto h
	}
	if e == s {
		goto f
	}
	al = Fn25398(m, D, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(al) {
		J = e
		goto k
	}
f:
	J = s
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 28, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 108, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = an + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = n
	*I(p.Add(a, v(u(b))+340)) = n
	t = *I(p.Add(a, v(u(b))+4))
	if t == 0 {
		o = n
		goto g
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if ao&1 == 0 {
		o = n
		goto g
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 152, 4)))
	m.T0[aq].(func(*base.Module, i))(m, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(b))+344))
	o = as
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	K = i(u(at+31)>>3) & 536870908
	if K == 0 {
		goto l
	}
	au = *I(p.Add(a, u(o)))
	base.MemoryFill(m, au, i(255), K)
l:
	L = *I(p.Add(a, v(u(b))+340))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = i(u(av+31)>>3) & 536870908
	if N == 0 {
		goto m
	}
	aw = *I(p.Add(a, u(L)))
	base.MemoryFill(m, aw, i(255), N)
m:
	q = *I(p.Add(a, v(u(b))+4))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 476, 4)))
	w = m.T0[ay].(func(*base.Module, i, i) i)(m, q, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 260, 4))) = O
	if w != 0 {
		goto n
	}
	P = 2
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 288, 4))) = P
	x = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto p
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 48, 4)))
	m.T0[aB].(func(*base.Module, i, i, i))(m, x, w, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+4))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = y
	*I(p.Add(a, v(u(f))+260)) = y
	*I(p.Add(a, v(u(f))+220)) = y
	aD = *I(p.Add(a, u(f)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 480, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	W = 1
q:
	bk = Fn47150(m, d)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		m.G0 = c + 272
		return W
	}
b:
	return 0
c:
	bi = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bi {
		goto r
	}
	bj = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bj)
	a = m.M
r:
	W = base.B2i32(h != 0) & base.B2i32(h != 169)
	goto q
a:
	bf = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn47150(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto b
i:
	e = F
	goto j
n:
	P = O
	goto o
p:
	aH = *I(p.Add(a, v(u(b))+56))
	aI = Fn14704(m, x, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto s
	}
	g = *I(p.Add(a, v(u(b))+4))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = z
	*I(p.Add(a, v(u(g))+260)) = z
	*I(p.Add(a, v(u(g))+220)) = z
	aK = *I(p.Add(a, u(g)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 480, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
s:
	aO = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 304, 4)))
	if Q == 0 {
		goto t
	}
	aP = *I(p.Add(a, v(u(b))+60))
	aQ = *I(p.Add(a, v(u(b))+56))
	base.MemoryCopy(m, aP, aQ, Q)
t:
	Fn46547(m, c+12, l0+312)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	aU = base.B2i32(r < 0)
	if r < 0 {
		goto u
	}
	T = c + 12
v:
	aV = *I(p.Add(a, v(u(c))+16))
	if r < 0 {
		goto w
	}
	U = r
x:
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 24, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, R, T, U, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = *I(p.Add(a, v(u(b))+4))
	a2 = *I(p.Add(a, v(u(b))+60))
	a3 = *I(p.Add(a, v(u(b))+56))
	h = Fn14821(m, a1, a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+4))
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 4))) = A
	*I(p.Add(a, v(u(k))+260)) = A
	*I(p.Add(a, v(u(k))+220)) = A
	a5 = *I(p.Add(a, u(k)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 480, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	if h == 0 {
		goto c
	}
	if h == 169 {
		goto c
	}
	V = *I(p.Add(a, v(u(b))+4))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 48, 4)))
	m.T0[ba].(func(*base.Module, i, i, i))(m, V, h, 0)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		goto c
	}
d:
	bc = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bd {
		goto y
	}
	be = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, be)
	a = m.M
y:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
u:
	T = aT
	goto v
w:
	U = aV
	goto x
}
func Fn50144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, b, D, E, f, F, G, H, K, L, g, N, O, P, Q i
	var R, h, T, U, V, W, X, o, q, Y, r, Z, aa, ab, d, ac i
	var ad, k, ae, s, t, af, w, ag, ah, ai, e, aj, ak, al, am, l i
	var n, x, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, y, aO, aP i
	var aQ, aR, aS, aT, aU, z, A, B i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	_, _, _, _, _, _ = Z, ag, as, au, aw, aN
	C = m.G0
	c = C - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11077172
	b = Fn48790(m, l0, 11076512, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 11076328
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11076040
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aV
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = E
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aW
	f = b + 64
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 75, 1))))
	if F < 0 {
		goto h
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aX
	z = 72
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = G
i:
	g = b + 76
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 87, 1))))
	if N < 0 {
		goto j
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l1+76)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aY
	A = 84
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4))) = O
k:
	h = b + 88
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 99, 1))))
	if T < 0 {
		goto l
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aZ
	B = 96
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 4))) = U
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 11021644
	o = 104
	q = Fn48791(m, b+o, l1+o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	r = 116
	Z = Fn48792(m, b+r, l1+r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	k = b + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = 11021644
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	*I(p.Add(a, v(u(b))+128)) = ae
	s = 136
	t = Fn48791(m, b+s, l1+s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 148
	ag = Fn48792(m, b+w, l1+w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto o
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = l2 + 32
	l = b + 172
	base.MemoryFill(m, l, i(0), i(72))
	n = b + 132
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = a2
	x = b + 196
	Fn46246(m, l, l1+172, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	Fn46243(m, x, l1+196, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(b))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 32
	Fn50113(m, ap+376, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	m.G0 = c + 16
	return b
d:
	return 0
e:
	aM = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = 11076512
	y = *I(p.Add(a, base.MemoryEA(m, 11076512, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = y
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y+-24)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, 11076512, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aO)), 0, 4))) = aP
	aQ = *I(p.Add(a, u(b)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-20)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, 11076512, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aR)), 0, 4))) = aS
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aT {
		goto p
	}
	aU = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aU)
	a = m.M
p:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto d
h:
	H = *I(p.Add(a, v(u(l1))+64))
	K = *I(p.Add(a, v(u(l1))+68))
	Fn16351(m, f, H, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	goto i
f:
	aJ = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < aK {
		goto q
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, aL)
	a = m.M
q:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto e
j:
	P = *I(p.Add(a, v(u(l1))+76))
	Q = *I(p.Add(a, v(u(l1))+80))
	Fn16351(m, g, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	goto k
g:
	aG = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 87, 1))))
	if -1 < aH {
		goto r
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
r:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto f
l:
	V = *I(p.Add(a, v(u(l1))+88))
	W = *I(p.Add(a, v(u(l1))+92))
	Fn16351(m, h, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	goto m
b:
	aD = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 99, 1))))
	if -1 < aE {
		goto s
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, aF)
	a = m.M
s:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto g
n:
	ab = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if d == 0 {
		goto t
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46564(m, q, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46564(m, q, ad)
	a = m.M
	Fn46582(m, d+16)
	a = m.M
	Fn9018(m, d, 40)
	a = m.M
t:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto b
a:
	aA = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11021644
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	Fn46572(m, b+116, aB)
	a = m.M
	aC = *I(p.Add(a, v(u(k))+8))
	Fn46564(m, b+104, aC)
	a = m.M
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
o:
	ai = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	if e == 0 {
		goto u
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, t, aj)
	a = m.M
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, t, ak)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
u:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
c:
	ar = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn50109(m, b+220)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn50110(m, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn50111(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11021644
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	Fn46572(m, b+148, ay)
	a = m.M
	az = *I(p.Add(a, v(u(n))+8))
	Fn46564(m, b+136, az)
	a = m.M
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
}
func Fn51759(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, A, C, c, D, E, F, G, g, H, K, L, N, O, h i
	var P, Q, R, T, U, k, V, W, X, Y, Z, l, aa, ab, ac, ad i
	var ae, q, r, af, s, ag, ah, ai, f, aj, ak, al, n, o, t, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, w, x, y, z i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ j
	_, _, _, _ = ag, ap, ar, aI
	d = m.G0
	e = Fn52206(m, 296, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4))) = 11110144
	c = Fn48789(m, e, 11108680, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+128)) = 11108428
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11108004
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = E
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = G
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = aL
	g = c + 152
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 163, 1))))
	if H < 0 {
		goto k
	}
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aM
	w = 160
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))) = K
l:
	h = c + 164
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))))
	if P < 0 {
		goto m
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aN
	x = 172
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = Q
n:
	k = c + 176
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 187, 1))))
	if V < 0 {
		goto o
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = aO
	y = 184
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = W
p:
	l = c + 188
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	if aa < 0 {
		goto q
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aP
	z = 196
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = ab
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 11021644
	q = 204
	r = Fn48791(m, c+q, l0+q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = 216
	ag = Fn48792(m, c+s, l0+s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto s
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = al
	n = c + 232
	base.MemoryFill(m, n, i(0), i(48))
	o = c + 200
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 8))) = aS
	t = c + 256
	Fn46258(m, n, l0+232, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	Fn46254(m, t, l0+256, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
j:
	return e
i:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
b:
	aK = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto d
e:
	aH = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aI = Fn51264(m, c, 11108680)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
k:
	L = *I(p.Add(a, v(u(l0))+152))
	N = *I(p.Add(a, v(u(l0))+156))
	Fn16351(m, g, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	goto l
f:
	aE = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < aF {
		goto t
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aG)
	a = m.M
t:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto e
m:
	R = *I(p.Add(a, v(u(l0))+164))
	T = *I(p.Add(a, v(u(l0))+168))
	Fn16351(m, h, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto n
g:
	aB = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))))
	if -1 < aC {
		goto u
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, aD)
	a = m.M
u:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto f
o:
	X = *I(p.Add(a, v(u(l0))+176))
	Y = *I(p.Add(a, v(u(l0))+180))
	Fn16351(m, k, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto g
	}
	goto p
h:
	ay = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < az {
		goto v
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, aA)
	a = m.M
v:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto g
q:
	ac = *I(p.Add(a, v(u(l0))+188))
	ad = *I(p.Add(a, v(u(l0))+192))
	Fn16351(m, l, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	goto r
a:
	av = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 199, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, ax)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto h
s:
	ai = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	if f == 0 {
		goto x
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn46564(m, r, aj)
	a = m.M
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn46564(m, r, ak)
	a = m.M
	Fn46582(m, f+16)
	a = m.M
	Fn9018(m, f, 40)
	a = m.M
x:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
c:
	ao = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ap = Fn51703(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn51704(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11021644
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Fn46572(m, c+216, at)
	a = m.M
	au = *I(p.Add(a, v(u(o))+8))
	Fn46564(m, c+204, au)
	a = m.M
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
}
func Fn53163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, d, c, F, f, o, h, q, r, s, G, H, j, e, K i
	var t, L, N, O, w, P, Q, R, x, y, S, T, U, V, W, g i
	var z, l, A, C, D, X, Y, Z, aa, ab, ac, ad, n i
	_, _ = G, Y
	E = m.G0
	b = E - 144
	m.G0 = b
	if l2 == 0 {
		goto g
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d == 0 {
		goto h
	}
	c = Fn53194(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch c + -338 {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
	if c != 0 {
		goto j
	}
h:
	if l0 != 0 {
		goto k
	}
	f = 50
l:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if o == 47 {
		goto e
	}
	if o == 92 {
		goto e
	}
	h = -1
	q = f + h
	if q != h {
		f = q
		goto l
	}
	r = h
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = 11054
	s = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = r + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = 21382
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 1
	*I(p.Add(a, v(u(b))+80)) = 65536
	G = Fn16056(m, 1, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
n:
	if l1 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
b:
	if l4 == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	Fn9058(m, d)
	a = m.M
d:
	m.G0 = b + 144
	return
o:
	Fn12960(m, 424110)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 811844, 510573, 1448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn25222(m, l0, 1, 1230, 1278312, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
g:
	Fn58989(m, 206334, 518332, 21356)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 337 <= c {
		goto p
	}
	y = c * 24
	n = y + i(k[48])
	if l3 != 1 {
		goto q
	}
	if 337 <= u(c) {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>3)&536870908)), 18427020, 4)))
	if i(u(S)>>(uint(c)%32))&1 != 0 {
		goto r
	}
q:
	if l1 == 0 {
		goto s
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = T
s:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if U&1 == 0 {
		goto t
	}
	Fn58484(m, c, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	j = -106
	e = 14862384
u:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = Fn9478(m, t)
	a = m.M
	N = Fn9478(m, d)
	a = m.M
	O = Fn15754(m, K, t, L, d, N)
	a = m.M
	if O != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	if w&17 != 0 {
		goto v
	}
	Fn53195(m, e, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	x = j + 1
	if x != 231 {
		j = x
		e = e + 24
		goto u
	}
	goto b
a:
	return
e:
	r = f
	goto m
v:
	if w&16 == 0 {
		goto c
	}
	if 37 < u(j) {
		goto c
	}
	if l3 != 1 {
		goto w
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427033, 1))))
	if Q&4 != 0 {
		goto c
	}
w:
	Fn58484(m, 106, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
r:
	if c == 0 {
		goto b
	}
	g = 50
x:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[47]))), 0, 1))))
	if z == 47 {
		goto f
	}
	if z == 92 {
		goto f
	}
	l = -1
	A = g + l
	if A != l {
		g = A
		goto x
	}
	C = l
y:
	D = 64
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 4))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11055
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = C + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 21423
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 2
	*I(p.Add(a, u(b))) = 65536
	Y = Fn16056(m, 1, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
t:
	Fn53195(m, y+14862384, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	C = g
	goto y
}
func Fn53535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, g, aA, X, l, j, n, ag, aB, G, aC, ah, ai, x, y, aD i
	var Y, aE, aj, d, H, J, e, K, aF, o, ak, al, aG, q, am, L i
	var aH, Z, z, aI, aa, aJ, N, aK, A, an, aL, O, aM, ab, aN, h i
	var r, k, s, ao, aO, P, aP, ap, aq, C, D, aQ, ac, aR, ar, c i
	var Q, R, f, S, aS, t, as, at, aT, w, au, T, aU, ad, E, aV i
	var ae, aW, U, aX, F, av, aY, V, aZ, af, aw, a0, ax, a1, W, a2 i
	var ay i
	az = m.G0
	g = az - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	if 50799999 < u(l1+50800016) {
		h = l0
		goto s
	}
	aA = base.I32_rem_u_s(-17-l1, i(127))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aA + 1
	X = l0 + 40
	l = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if j == l {
		d = l
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ag = base.I32_popcnt(j)
	if 1 < u(ag) {
		goto t
	}
	G = (j + -1) & n
c:
	aC = *I(p.Add(a, u(X)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aC+G<<2)), 0, 4)))
	if ah == 0 {
		d = l
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ai == 0 {
		d = l
		goto a
	}
	x = ai
u:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y == n {
		goto v
	}
	if 1 < u(ag) {
		goto w
	}
	Y = y & (j + -1)
d:
	if Y != G {
		d = l
		goto a
	}
x:
	aj = *I(p.Add(a, u(x)))
	if aj != 0 {
		x = aj
		goto u
	}
	d = l
a:
	if d == 0 {
		goto y
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	J = *I(p.Add(a, u(d)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	K = base.I32_popcnt(e)
	if 1 < u(K) {
		goto z
	}
	o = (e + -1) & H
e:
	ak = *I(p.Add(a, u(X)))
	al = ak + o<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	q = aG
A:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if am != d {
		q = am
		goto A
	}
	if q == l0+48 {
		goto B
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(K) {
		goto C
	}
	Z = L & (e + -1)
f:
	if Z == o {
		N = J
		goto D
	}
B:
	if J == 0 {
		goto E
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if 1 < u(K) {
		goto F
	}
	aa = z & (e + -1)
g:
	if aa == o {
		A = z
		an = J
		goto h
	}
E:
	*I(p.Add(a, u(al))) = 0
	aJ = *I(p.Add(a, u(d)))
	N = aJ
D:
	if N != 0 {
		goto G
	}
	ab = 0
i:
	*I(p.Add(a, u(q))) = ab
	*I(p.Add(a, u(d))) = 0
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = aN + -1
	Fn9018(m, d, 16)
	a = m.M
y:
	h = l0 + 20
s:
	r = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == r {
		c = r
		goto b
	}
	s = *I(p.Add(a, u(g)))
	ao = base.I32_popcnt(k)
	if 1 < u(ao) {
		goto H
	}
	P = (k + -1) & s
j:
	aP = *I(p.Add(a, u(h)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aP+P<<2)), 0, 4)))
	if ap == 0 {
		c = r
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if aq == 0 {
		c = r
		goto b
	}
	C = aq
I:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == s {
		goto J
	}
	if 1 < u(ao) {
		goto K
	}
	ac = D & (k + -1)
k:
	if ac != P {
		c = r
		goto b
	}
L:
	ar = *I(p.Add(a, u(C)))
	if ar != 0 {
		C = ar
		goto I
	}
	c = r
b:
	if c == 0 {
		goto M
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	R = *I(p.Add(a, u(c)))
	f = *I(p.Add(a, v(u(h))+4))
	S = base.I32_popcnt(f)
	if 1 < u(S) {
		goto N
	}
	t = (f + -1) & Q
l:
	as = *I(p.Add(a, u(h)))
	at = as + t<<2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	w = aT
O:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if au != c {
		w = au
		goto O
	}
	if w == h+8 {
		goto P
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if 1 < u(S) {
		goto Q
	}
	ad = T & (f + -1)
m:
	if ad == t {
		U = R
		goto R
	}
P:
	if R == 0 {
		goto S
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if 1 < u(S) {
		goto T
	}
	ae = E & (f + -1)
n:
	if ae == t {
		F = E
		av = R
		goto o
	}
S:
	*I(p.Add(a, u(at))) = 0
	aW = *I(p.Add(a, u(c)))
	U = aW
R:
	if U != 0 {
		goto U
	}
	af = 0
p:
	*I(p.Add(a, u(w))) = af
	aw = 0
	*I(p.Add(a, u(c))) = aw
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = a0 + -1
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(ax)
	*I(p.Add(a, v(u(g))+8)) = h
	*I(p.Add(a, v(u(g))+4)) = aw
	a1 = m.G0
	W = a1 - 16
	m.G0 = W
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+8)), 4, 1))))
	if a2 != ax {
		goto V
	}
	ay = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = c + ay
	Fn53614(m, W+ay)
	a = m.M
V:
	Fn9018(m, c, 24)
	a = m.M
	m.G0 = W + 16
M:
	m.G0 = g + 16
	return base.B2i32(c != 0)
t:
	if u(n) < u(j) {
		G = n
		goto c
	}
	aB = base.I32_rem_u_s(n, j)
	G = aB
	goto c
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if aE != n {
		goto x
	}
	d = x
	goto a
w:
	if u(y) < u(j) {
		Y = y
		goto d
	}
	aD = base.I32_rem_u_s(y, j)
	Y = aD
	goto d
z:
	if u(H) < u(e) {
		o = H
		goto e
	}
	aF = base.I32_rem_u_s(H, e)
	o = aF
	goto e
h:
	if 1 < u(K) {
		goto W
	}
	O = A & (e + -1)
q:
	if O == o {
		ab = an
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+O<<2)), 0, 4))) = q
	aM = *I(p.Add(a, u(d)))
	ab = aM
	goto i
C:
	if u(L) < u(e) {
		Z = L
		goto f
	}
	aH = base.I32_rem_u_s(L, e)
	Z = aH
	goto f
F:
	if u(z) < u(e) {
		aa = z
		goto g
	}
	aI = base.I32_rem_u_s(z, e)
	aa = aI
	goto g
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	A = aK
	an = N
	goto h
W:
	if u(A) < u(e) {
		O = A
		goto q
	}
	aL = base.I32_rem_u_s(A, e)
	O = aL
	goto q
H:
	if u(s) < u(k) {
		P = s
		goto j
	}
	aO = base.I32_rem_u_s(s, k)
	P = aO
	goto j
J:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if aR != s {
		goto L
	}
	c = C
	goto b
K:
	if u(D) < u(k) {
		ac = D
		goto k
	}
	aQ = base.I32_rem_u_s(D, k)
	ac = aQ
	goto k
N:
	if u(Q) < u(f) {
		t = Q
		goto l
	}
	aS = base.I32_rem_u_s(Q, f)
	t = aS
	goto l
o:
	if 1 < u(S) {
		goto X
	}
	V = F & (f + -1)
r:
	if V == t {
		af = av
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as+V<<2)), 0, 4))) = w
	aZ = *I(p.Add(a, u(c)))
	af = aZ
	goto p
Q:
	if u(T) < u(f) {
		ad = T
		goto m
	}
	aU = base.I32_rem_u_s(T, f)
	ad = aU
	goto m
T:
	if u(E) < u(f) {
		ae = E
		goto n
	}
	aV = base.I32_rem_u_s(E, f)
	ae = aV
	goto n
U:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	F = aX
	av = U
	goto o
X:
	if u(F) < u(f) {
		V = F
		goto r
	}
	aY = base.I32_rem_u_s(F, f)
	V = aY
	goto r
}
func Fn54352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aE, b, h, E, F, G, J, aF, K, f, L, N, O, P, aG i
	var j, l, aH, c, Q, n, R, T, U, V, W, X, Y, Z, o, q i
	var aI, d, r, aa, ab, ac, ad, ae, af, ag, ah, s, t, aJ, e, ai i
	var aj, ak, aK, al, g, w, am, an, ao, x, ap, aq, ar, aL, aM, aN i
	var aO, y, as, at, au, z, av, aw, ax, aP, aQ, aR, aS, A, ay, az i
	var aA, C, aB, aC, aD, aT, aU, aV, aW i
	_, _, _ = aM, aQ, aU
	D = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	switch l1 {
	default:
	case 1:
		g = D
		goto b
	case 2:
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = 24
	F = 65280
	G = 8
	if h<<(uint(E)%32)|h&F<<(uint(G)%32)|(i(u(h)>>(uint(G)%32))&F|i(u(h)>>(uint(E)%32))) == -1 {
		goto c
	}
	J = 0
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if aF < J {
		goto i
	}
	K = 101
j:
	f = l0 + K
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	N = 8
	O = L<<(uint(N)%32) | i(u(L)>>(uint(N)%32))
	P = O & 65535
	aG = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = f & (aG - j)
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if aH <= -1 {
		goto k
	}
	c = P
d:
	if u(j) <= u(c) {
		goto l
	}
	if c != 0 {
		goto m
	}
	Q = 0
n:
	if Q != l2 {
		goto c
	}
	g = 1
b:
	m.G0 = b + 96
	return g
o:
	A = *I(p.Add(a, v(u(t))+34))
	ay = 24
	az = 65280
	aA = 8
	C = *I(p.Add(a, v(u(t))+4))
	aB = 24
	aC = 65280
	aD = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = C<<(uint(aB)%32) | C&aC<<(uint(aD)%32) | (i(u(C)>>(uint(aD)%32))&aC | i(u(C)>>(uint(aB)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = A<<(uint(ay)%32) | A&az<<(uint(aA)%32) | (i(u(A)>>(uint(aA)%32))&az | i(u(A)>>(uint(ay)%32)))
	*I(p.Add(a, v(u(b))+64)) = e
	*I(p.Add(a, v(u(b))+72)) = l2
	*I(p.Add(a, v(u(b))+68)) = (s + -1) & l2
	aT = *I(p.Add(a, k[37]))
	aU = Fn9386(m, aT, 1557723, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = *I(p.Add(a, v(u(q))+34))
	as = 24
	at = 65280
	au = 8
	z = *I(p.Add(a, v(u(q))+4))
	av = 24
	aw = 65280
	ax = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = z<<(uint(av)%32) | z&aw<<(uint(ax)%32) | (i(u(z)>>(uint(ax)%32))&aw | i(u(z)>>(uint(av)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y<<(uint(as)%32) | y&at<<(uint(au)%32) | (i(u(y)>>(uint(au)%32))&at | i(u(y)>>(uint(as)%32)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = (o + -1) & l2
	aP = *I(p.Add(a, k[37]))
	aQ = Fn9386(m, aP, 1557723, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *I(p.Add(a, v(u(l))+34))
	am = 24
	an = 65280
	ao = 8
	x = *I(p.Add(a, v(u(l))+4))
	ap = 24
	aq = 65280
	ar = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = x<<(uint(ap)%32) | x&aq<<(uint(ar)%32) | (i(u(x)>>(uint(ar)%32))&aq | i(u(x)>>(uint(ap)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = w<<(uint(am)%32) | w&an<<(uint(ao)%32) | (i(u(w)>>(uint(ao)%32))&an | i(u(w)>>(uint(am)%32)))
	*I(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+40)) = f
	*I(p.Add(a, v(u(b))+36)) = (j + -1) & f
	aL = *I(p.Add(a, k[37]))
	aM = Fn9386(m, aL, 1557723, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if base.I32_extend8_s(aK) < ak {
		goto q
	}
	al = 116
r:
	g = base.B2i32(aj != ak) & base.B2i32(ai == l0+al)
	goto b
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = 24
	ab = 65280
	ac = 8
	if r<<(uint(aa)%32)|r&ab<<(uint(ac)%32)|(i(u(r)>>(uint(ac)%32))&ab|i(u(r)>>(uint(aa)%32))) == -1 {
		g = D
		goto b
	}
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+-2)), 0, 2))))
	ae = 8
	af = ad<<(uint(ae)%32) | i(u(ad)>>(uint(ae)%32))
	ag = af & 65535
	ah = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	t = (ah - s) & l2
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 42, 1))))
	if aJ <= -1 {
		goto s
	}
	e = ag
f:
	if u(s) <= u(e) {
		goto o
	}
	ai = t + e
	aj = e
	goto e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = 24
	T = 65280
	U = 8
	if n<<(uint(R)%32)|n&T<<(uint(U)%32)|(i(u(n)>>(uint(U)%32))&T|i(u(n)>>(uint(R)%32))) == -1 {
		g = D
		goto b
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+-2)), 0, 2))))
	W = 8
	X = V<<(uint(W)%32) | i(u(V)>>(uint(W)%32))
	Y = X & 65535
	Z = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	q = (Z - o) & l2
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 42, 1))))
	if aI <= -1 {
		goto t
	}
	d = Y
g:
	if u(o) <= u(d) {
		goto p
	}
	ai = q + d
	aj = d
	goto e
i:
	K = 99
	goto j
k:
	if O&65535 == 0 {
		c = J
		goto d
	}
	c = (j + -1) & (f + P)
	goto d
m:
	Q = l + c
	goto n
t:
	if X&65535 == 0 {
		d = Z
		goto g
	}
	d = (o + -1) & (l2 + Y)
	goto g
s:
	if af&65535 == 0 {
		e = ah
		goto f
	}
	e = (s + -1) & (l2 + ag)
	goto f
q:
	al = 112
	goto r
a:
	return 0
}
func Fn54406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, c, T, h, d, V, W, C, f, X, D, w, Y, Z, aa i
	var x, E, F, ab, ac, y, z, e, n, ad, o, ae, af, ag, q, ah i
	var r, ai, A, aj, ak, al, am, l, G, g, an, H, K, ao, L, s i
	var ap, aq, ar, as, at, au, N, av, aw, O, ax, ay, P, az, aA i
	var Q, aB, t, aC, aD j
	_ = at
	R = l0
	S = m.G0
	c = S - 48
	m.G0 = c
	if l3 != 0 {
		h = l3
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = T
b:
	d = Fn9060(m, 1, 944)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 916, 4))) = h
	*I(p.Add(a, v(u(d))+912)) = l2
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 922, 1))) = b(W)
	if l1 == 0 {
		goto c
	}
	C = 0
	f = Fn59055(m, C, 131392, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	D = f + 16
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = Q
	w = f + 24
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = Y
	*I(p.Add(a, u(D))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	aa = Z + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(aa))
d:
	*I(p.Add(a, v(u(d))+908)) = f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	aB = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(E)+131392) <= v(aB) {
		y = x
		z = E
		goto e
	}
	F = Fn59052(m, f, 131392)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	y = F
	z = ac
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + 131392
	e = y + z
	base.MemoryFill(m, e, i(0), i(131392))
	*I(p.Add(a, v(u(d))+8)) = e
	n = Fn9055(m, 12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = o
	t = 0
	*J(p.Add(a, u(n))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 131348, 4))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 131380, 1))) = b(o)
	*I(p.Add(a, v(u(e))+v(k[49]))) = o
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[50]))), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[51]))), 0, 8))) = t
	*J(p.Add(a, v(u(e))+v(k[52]))) = t
	*I(p.Add(a, u(e))) = (o - ae) & (e + 65541)
	Fn53123(m, e+131352, 66, 518883, 853)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 855
	*I(p.Add(a, v(u(c))+28)) = 518883
	aC = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+8)) = aC
	Fn58606(m, e+131192, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	q = Fn9055(m, 12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = 0
	*J(p.Add(a, u(q))) = 0
	*I(p.Add(a, u(d))) = q
	r = Fn9055(m, 12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = A
	*J(p.Add(a, u(r))) = 0
	*B(p.Add(a, v(u(d))+920)) = b(R)
	*I(p.Add(a, v(u(d))+4)) = r
	*B(p.Add(a, v(u(d))+40)) = b(A)
	*I(p.Add(a, v(u(d))+36)) = A
	Fn53123(m, d+12, 67, 518883, 862)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 864
	*I(p.Add(a, v(u(c))+20)) = 518883
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 432, 4)))
	aD = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(c))) = aD
	Fn52839(m, ak+4, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(h))+432))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	G = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = G
	g = Fn54407(m, c+36, G, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = d
	H = 0
	*I(p.Add(a, u(g))) = H
	*I(p.Add(a, v(u(g))+4)) = l
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(g))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = g
	*I(p.Add(a, u(l))) = g
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	L = 1
	*I(p.Add(a, v(u(l))+8)) = ao + L
	s = *I(p.Add(a, v(u(h))+432))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), u(H))
	ap = base.AtomicLoad32_8u(m, s, i(32))
	if ap != L {
		goto i
	}
	aq = 0
	base.AtomicStore32_8(m, s, i(32), aq)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = au + 1
i:
	m.G0 = c + 48
	return d
a:
	return 0
h:
	P = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 9706628
	Fn9040(m, P, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = Fn9036(m, 4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9706628
	Fn9040(m, O, 9706744, 3542)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = Fn9036(m, 4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54446(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, aF, c, P, Q, aG, aH, y, aI, R, T, aJ, aK, aL, z, A i
	var aM, aN, W, aO, aP, aQ, X, C, aR, Y, aS, d, D, n, Z, aa i
	var aT, aU, aV, ab, ac, aW, aX, aY, ad, aZ, a0, a1, q, a2, ae, E i
	var F, a3, l, r, af, ag, a4, a5, a6, ah, t, ai, a7, a8, a9, aj i
	var ak, al, w, am, an, ao, G, ap, aq, ar, K, L, N, as, at, au i
	var av, s, ba, x, bb, aw, ax, ay, az, aA, aB, aC, aD, O, bc, bd i
	var be, bf, e, bg, bh, bi, bj, bk, bl i
	var o, bm, f, bn, bo, bp, bq, br, bs, bt, aE, bu j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aO, aT, aW, a7, bi, bk, bn, bo, bp, bq, br
	g = 0
	aF = m.G0
	c = aF - 1168
	m.G0 = c
	P = c + 32
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	Q = c + 44
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = g
	*J(p.Add(a, v(u(c))+556)) = o
	*I(p.Add(a, v(u(c))+28)) = Q
	aG = 36
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	y = 1
	aI = aH + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(aI))
	R = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	T = c + 588
	*I(p.Add(a, u(R))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*J(p.Add(a, v(u(c))+1100)) = o
	*I(p.Add(a, v(u(c))+572)) = T
	aJ = 580
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aL = aK + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aL))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = g
	*B(p.Add(a, v(u(c))+1114)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+16)) = A
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+20)) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	W = i(u(aN)>>(uint(y)%32)) & 15
	if W != 0 {
		goto f
	}
	bm = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = bm
g:
	d = c + 24
	D = 1
	n = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	Z = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = f
	aa = c + 588
	*I(p.Add(a, v(u(d))+548)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = n
	*I(p.Add(a, u(Z))) = aa
	aT = 556
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aV = aU + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aV))
	*J(p.Add(a, u(d))) = f
	ab = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	ac = c + 44
	*I(p.Add(a, v(u(d))+4)) = ac
	*I(p.Add(a, u(ab))) = ac
	aW = 12
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aY = aX + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aY))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ad = *I(p.Add(a, v(u(c))+1124))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 14862258, 1))))
	if aZ != 1 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1124)) = 2
h:
	if ad != 2 {
		goto i
	}
	a0 = i(*B(p.Add(a, v(u(c))+1114)))
	if a0 != 1 {
		goto j
	}
	a1 = *I(p.Add(a, v(u(c))+1116))
	q = a1<<6&8128 + 18416584
	a2 = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch a2 + -1 {
	case 0, 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	bn = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
c:
	ae = 0
	*I(p.Add(a, v(u(c))+1116)) = ae
	*B(p.Add(a, v(u(c))+1114)) = b(ae)
j:
	*I(p.Add(a, v(u(c))+1124)) = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 279
	*I(p.Add(a, v(u(c))+1160)) = 507366
	bs = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = bs
	E = 0
	F = Fn53750(m, c+16, c+8, 2, E, E, c, c+24, E)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	l = 39
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 2))))
	ag = 8
	if 2 < u((af<<(uint(ag)%32)|i(u(af)>>(uint(ag)%32))+-17853)&65535) {
		e = l
		goto a
	}
	bt = *J(p.Add(a, v(u(r))+8))
	if bt != -1 {
		e = l
		goto a
	}
	a4 = *I(p.Add(a, v(u(F))+64))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if a5&64 == 0 {
		goto d
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	ah = *I(p.Add(a, v(u(z))+48))
	if (base.B2i32(a6 < 0)^ah)&1 != 0 {
		e = l
		goto a
	}
	t = ah & 255
	ai = i(u(t)>>1) & 15
	if ai != 0 {
		goto o
	}
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	al = base.I32_wrap_i64(aE) & 131071
	w = base.I32_wrap_i64(j(v(aE) >> 32))
p:
	am = t & 32
	if t&128 != 0 {
		goto q
	}
	an = i(u(am) >> 5)
r:
	ao = w & 131071
	if ao == 16384 {
		K = 0
		goto s
	}
	G = 10
	ap = 0
t:
	aq = ap + 64
	ar = 1
	if u(ar<<(uint(G)%32)) < u(ao) {
		G = G + ar
		ap = aq
		goto t
	}
	K = aq
s:
	if an != 0 {
		goto u
	}
	L = K
v:
	if w&131072 == 0 {
		av = L
		goto w
	}
	N = 10
	as = 0
x:
	at = as + 2
	au = 1
	if u(au<<(uint(N)%32)) < u(al) {
		N = N + au
		as = at
		goto x
	}
	av = at | L
w:
	s = av | t<<4&3072
	ba = *I(p.Add(a, v(u(z))+36))
	x = Fn53409(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if s == -1 {
		e = l
		goto a
	}
	if s&x&2048 == 0 {
		goto y
	}
	aw = i(u(s)>>1) & 15
	if aw != 0 {
		goto z
	}
	ax = 5
A:
	ay = i(u(x)>>1) & 15
	if ay != 0 {
		goto B
	}
	az = 5
C:
	if ax != az {
		e = l
		goto a
	}
	aA = i(u(s)>>6) & 15
	if aA != 0 {
		goto D
	}
	aB = 5
E:
	aC = i(u(x)>>6) & 15
	if aC != 0 {
		goto F
	}
	aD = 5
G:
	if aB == aD {
		goto d
	}
	e = l
a:
	Fn57561(m, c+24)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bk = Fn53157(m, c+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	m.G0 = c + 1168
	return e
f:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(W) % 32) & 130048
	aO = 0
	aP = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	X = (aP | aQ<<16) & 131071
	if X != 0 {
		goto H
	}
	C = 147456
I:
	*H(p.Add(a, v(u(c))+12)) = h(C)
	aR = i(*B(p.Add(a, v(u(c))+14)))
	Y = 16
	aS = i(u(aR<<(uint(Y)%32)&16515072|C) >> (uint(Y) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(aS)
	goto g
H:
	C = X | 131072
	goto I
b:
	bh = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn53157(m, c+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto e
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
e:
	return 0
n:
	br = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto c
m:
	bq = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto c
l:
	bp = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto c
k:
	bo = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8))), base.Ui64(j(1))))
	goto c
d:
	if a4 != 0 {
		goto J
	}
	O = 0
K:
	bc = Fn54447(m, r+74, O, A, c+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto L
	}
	be = Fn54447(m, r+84, O, A, c+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be != 0 {
		e = 10
		goto a
	}
L:
	e = 39
	goto a
o:
	a7 = 0
	a8 = i(*H(p.Add(a, k[54])))
	a9 = i(*B(p.Add(a, k[55])))
	aj = (a8 | a9<<16) & 131071
	if aj != 0 {
		goto M
	}
	ak = 147456
N:
	al = i(512) << (uint(ai) % 32) & 130048
	w = ak
	goto p
M:
	ak = aj | 131072
	goto N
q:
	an = base.B2i32(am != 0) & i(u(w&131072)>>17)
	goto r
u:
	L = K | 33
	goto v
y:
	if s != x&-24577 {
		e = l
		goto a
	}
	goto d
z:
	ax = aw
	goto A
B:
	az = ay
	goto C
D:
	aB = aA
	goto E
F:
	aD = aC
	goto G
J:
	O = F + 64
	goto K
}
func Fn54532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, W, b, s, g, X, Y, Z, aa, d, t, H, w, ab, x, ac i
	var K, ad, ae, af, ag, y, L, h, z, e, ah, l, ai, aj, ak, A i
	var al, am, an, ao, N, ap, C, aq, ar, as, at, au, av, aw, ax, O i
	var D, n, ay, az, P, aA, aB, Q, aC, o, aD, R, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, E, S, q, F, aN, aO, aP, aQ, aR, aS, aT i
	var aU, G, T, aV, aW, r, aX, aY, aZ, a0, c i
	var a1, a2, a3, a4, a5 j
	_, _, _, _, _, _, _, _, _, _, _ = ae, as, aw, aE, aI, aL, aP, aT, aV, aY, a5
	f = 0
	W = m.G0
	b = W - 176
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a1 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	a2 = base.I64_rem_u_s(base.I64_extend_i32_u(s)*1048577+base.I64_extend_i32_u(i(u(g)>>6))^1653893711, a1)
	X = i(*B(p.Add(a, k[56])))
	if X != 1 {
		c = f
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514984, 1))))
	if Y&1 != 0 {
		c = f
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if (Z&131071+-1)&g == 1 {
		c = f
		goto b
	}
	aa = *I(p.Add(a, k[57]))
	d = aa + base.I32_wrap_i64(a2)*9120
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	if g != 5 {
		goto g
	}
	if s == 0 {
		c = f
		goto b
	}
g:
	H = base.I32_div_u_s(g, t)
	w = 0
	ab = *I(p.Add(a, k[58]))
	x = Fn53429(m, ab, s, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x == 0 {
		c = w
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	Fn53430(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = base.AtomicFence(m)
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(260), 4)))))
	ag = *I(p.Add(a, v(u(d))+240))
	if u(i(u(ag)>>1)) < u(af) {
		c = w
		goto b
	}
	y = H * t
	L = (H + 1) * t
	if u(L) < u(K) {
		goto h
	}
	h = K
i:
	if u(h) <= u(y) {
		c = w
		goto b
	}
	z = y
	e = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	ah = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+12)) = ah
	l = Fn54533(m, d, b+12, b+164)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l == 0 {
		G = e
		goto c
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 8)))
	if a3 == 0 {
		q = e
		goto d
	}
	aj = *I(p.Add(a, k[57]))
	ak = i(*B(p.Add(a, v(u(l))+23)))
	A = aj + ak*9120
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8916, 4)))
	am = *I(p.Add(a, v(u(A))+220))
	an = *I(p.Add(a, v(u(A))+240))
	ao = *I(p.Add(a, v(u(l))+84))
	if u(i(u((1024-am)*an)>>12)+ao) <= u(al&2147483647) {
		q = e
		goto d
	}
	N = e + 1
	ap = *I(p.Add(a, v(u(d))+248))
	if u(N) < u(i(u(ap)>>3)+5) {
		q = N
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+376)), 0, 4)))
	as = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, C, i(20), 4))), base.Ui32(ar)))
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), base.Ui32(i(1))))
	if at|268435456 != -1 {
		goto k
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = ax + 1
k:
	if l2 != 0 {
		goto l
	}
	O = 132
m:
	D = 0
	n = y
n:
	ay = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+164)) = ay
	az = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = n
	if (az&131071+-1)&n == 1 {
		E = D
		goto f
	}
	P = 0
	aA = Fn54531(m, b+172, P, 64, O, b+164, l1, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = aA + D
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if aC != 43 {
		E = Q
		goto f
	}
	o = Fn52838(m, b+12, 2, 11965)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150336
	R = o + 4
	aE = Fn9639(m, R, 1525357, 39)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	aG = Fn59032(m, R, b+164)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	aI = Fn9639(m, aG, 439665, 43)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	aV = Fn59015(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = Q
o:
	Fn57643(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *I(p.Add(a, k[59]))
	*I(p.Add(a, k[59])) = aZ + 1
	a5 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(4576), 8))), base.Ui64(base.I64_extend_i32_u(r))))
	a0 = *I(p.Add(a, k[60]))
	*I(p.Add(a, k[60])) = a0 + r
	c = r
b:
	m.G0 = b + 176
	return c
a:
	return 0
h:
	h = L
	goto i
p:
	c = 0
	goto b
c:
	T = z + 1
	if u(T) < u(h) {
		z = T
		e = G
		goto j
	}
	goto p
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	aN = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+376)), 0, 4)))
	aP = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, F, i(20), 4))), base.Ui32(aO)))
	aQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(i(1))))
	if aQ|268435456 != -1 {
		G = q
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	Fn57688(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = aU + 1
	G = q
	goto c
l:
	O = 131
	goto m
f:
	S = n + 1
	if u(S) < u(h) {
		D = E
		n = S
		goto n
	}
	r = E
	goto o
e:
	aK = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = Fn59015(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
}
func Fn54764(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, b, x, K, d, n, f, L, N, O, P, c, o, Q, R, S i
	var T, y, V, q, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, z, e, aj, ak, r, al, am, an, A, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, aH, aI i
	var h, aJ, aK, aL, B, aM, aN, aO, aP, aQ i
	var aR, aS, l, s, C, D, aT, aU, aV, E, aW, aX, aY, aZ, t, F j
	var a0, w, G, a1 j
	_, _, _, _, _, _, _ = ae, aj, am, aq, as, av, ax
	H = m.G0
	b = H - 880
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	if K == -1 {
		goto c
	}
	d = *I(p.Add(a, v(u(x))+44))
	n = b + 12
	f = l4
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 844, 4))) = 1
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 864, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 868, 4))) = l0
	aR = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+848)) = aR
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+840)) = N
	if f != 0 {
		goto i
	}
	O = Fn58867(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 459379
	o = Fn57816(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn57828(m, o, 498966, 23256, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn54699(m, b+840, b+176, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn57829(m, o, 1, 414543, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = Fn54700(m, b+840, o, 1022267)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	q = Fn54701(m, c, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn57887(m, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l2 != 0 {
		e = q
		goto d
	}
	if q != 10 {
		e = q
		goto d
	}
	l = *J(p.Add(a, u(l3)))
	if v(l) < v(l1) {
		goto k
	}
	s = l
l:
	if l == 0 {
		goto m
	}
	C = l + -1
n:
	if l1 != 0 {
		goto o
	}
	D = C
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 8))) = D
	*I(p.Add(a, v(u(b))+164)) = 2922
	*I(p.Add(a, v(u(b))+160)) = 505868
	aT = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, u(b))) = aT
	Fn52839(m, d+208, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *J(p.Add(a, v(u(d))+280))
	aV = *J(p.Add(a, v(u(d))+288))
	E = aV + 1
	if v(E) <= v(aU) {
		goto q
	}
	*J(p.Add(a, v(u(d))+280)) = E
q:
	Z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), u(Z))
	aa = base.AtomicLoad32_8u(m, d, i(236))
	if aa != 1 {
		goto r
	}
	ab = 0
	base.AtomicStore32_8(m, d, i(236), ab)
	ac = *I(p.Add(a, v(u(d))+212))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = af + 1
r:
	aW = *J(p.Add(a, u(l3)))
	if v(l1) <= v(aW) {
		z = 10
		goto s
	}
	ag = *I(p.Add(a, v(u(l0))+20))
	aX = *J(p.Add(a, v(u(d))+288))
	ah = Fn54761(m, l0, ag, aX, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = ah
s:
	aY = *J(p.Add(a, v(u(d))+280))
	*J(p.Add(a, u(l3))) = aY
	e = z
d:
	if e != 10 {
		goto t
	}
	if f != 0 {
		goto e
	}
	aj = Fn54703(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	*I(p.Add(a, v(u(b))+8)) = c
	Fn58874(m, c)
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
e:
	m.G0 = b + 880
	return e
c:
	Fn58989(m, 983195, 505868, 2860)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto c
i:
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 360, 8)))
	*J(p.Add(a, v(u(b))+168)) = aS
	c = f
	goto j
a:
	return 0
k:
	s = l1
	goto l
m:
	C = s
	goto n
o:
	D = s
	goto p
t:
	*J(p.Add(a, u(l3))) = 0
	r = Fn52838(m, b+8, 1, 12296)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150416
	am = Fn9639(m, n, 1476967, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	A = Fn59013(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn9478(m, A)
	a = m.M
	aq = Fn9639(m, n, A, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn9639(m, n, 1311448, 28)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	ax = Fn59015(m, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn58913(m, c, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if f != 0 {
		goto w
	}
	Fn58777(m, c, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if e != 17 {
		goto u
	}
	*J(p.Add(a, v(u(b))+8)) = 100000000
	aB = m.G0
	g = aB - 16
	m.G0 = g
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if t < 1 {
		goto f
	}
	F = base.I64_div_u_s(t, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = F
	a0 = F*3294967296 + t
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = u(a0)
	aC = m.G1
x:
	aD = Fn9094(m, g, g)
	a = m.M
	if aD != -1 {
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+28)), 0, 4)))
	if aE == 27 {
		goto x
	}
f:
	m.G0 = g + 16
	*I(p.Add(a, v(u(b))+8)) = c
	Fn58874(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn58876(m, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = 0
y:
	aM = *I(p.Add(a, v(u(l0))+320))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	if aN != -1 {
		f = B
		goto h
	}
	goto v
b:
	au = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn59015(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
w:
	Fn58777(m, c, b+168)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 17 {
		goto e
	}
	*J(p.Add(a, v(u(b))+8)) = 100000000
	aI = m.G0
	h = aI - 16
	m.G0 = h
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if w < 1 {
		goto g
	}
	G = base.I64_div_u_s(w, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = G
	a1 = G*3294967296 + w
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = u(a1)
	aJ = m.G1
z:
	aK = Fn9094(m, h, h)
	a = m.M
	if aK != -1 {
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+28)), 0, 4)))
	if aL == 27 {
		goto z
	}
g:
	m.G0 = h + 16
	B = c
	goto y
}
func Fn55265(m *base.Module, l0 int32) {
	a := m.M
	var au, c, av, aw, ax, w, J, ay, l, x, az, d, K, L, N, O i
	var P, n, aA, e, o, q, r, s, t, aB, aC, aD, aE, aF, y, Q i
	var aG, z, aH, f, aI, R, T, U, V, aJ, aK, W, aL, A, X, aM i
	var Y, aN, Z, aO, aa, ab, aP, aQ, C, ac, g, aR, ad, aS, aT, ae i
	var aU, af, D, ag, ah, aV, ai, aW, aj, aX, ak, al, aY, aZ, am, an i
	var E, j, a0, F, a1, ao, a2, a3, a4, ap, a5, aq, ar, G, as, a6 i
	var a7, a8, a9, at i
	_ = aC
	au = m.G0
	c = au - 32
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if av != 1 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+56))
	ax = *I(p.Add(a, v(u(l0))+88))
	w = aw - ax
	if u(w) < 8 {
		ac = w
		goto b
	}
	J = w
e:
	ay = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	x = l + -1
	az = *I(p.Add(a, v(u(l0))+84))
	d = az
	K = 4
f:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	N = 8
	O = L<<(uint(N)%32) | i(u(L)>>(uint(N)%32))
	P = O & 65535
	n = d & (ay - l)
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < aA {
		e = P
		goto c
	}
	if O&65535 != 0 {
		goto g
	}
	e = 0
c:
	if u(e) < u(l) {
		goto h
	}
	o = *I(p.Add(a, v(u(n))+34))
	q = *I(p.Add(a, v(u(n))+4))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q<<(uint(r)%32) | q&s<<(uint(t)%32) | (i(u(q)>>(uint(t)%32))&s | i(u(q)>>(uint(r)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = x & d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o<<(uint(r)%32) | o&s<<(uint(t)%32) | (i(u(o)>>(uint(t)%32))&s | i(u(o)>>(uint(r)%32)))
	aB = *I(p.Add(a, k[37]))
	aC = Fn9386(m, aB, 1557723, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
b:
	g = *I(p.Add(a, v(u(l0))+28))
	aR = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 38, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 39, 1))))
	ae = g + ad - (aS<<9 | aT<<1) + -8
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if aU < aR {
		goto j
	}
	af = 116
k:
	D = (ad + -1) & (g + af)
	ag = 8
	ah = D & 65280
	aV = D<<(uint(ag)%32) | i(u(ah)>>(uint(ag)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))) = h(aV)
	ai = 0
	aW = *I(p.Add(a, k[61]))
	aj = ae & (ai - aW)
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 42, 1))))
	if aX < ai {
		goto l
	}
	ak = -6
m:
	al = aj + ah + D&255 + ak
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aZ = ac + aY&240 + 1
	*B(p.Add(a, u(al))) = b(aZ)
	am = *I(p.Add(a, v(u(l0))+28))
	an = *I(p.Add(a, v(u(l0))+52))
	if an != 0 {
		goto n
	}
	E = 0
o:
	j = 8
	a0 = E<<(uint(j)%32) | i(u(E&65280)>>(uint(j)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 2))) = h(a0)
	F = *I(p.Add(a, v(u(l0))+28))
	a1 = *I(p.Add(a, v(u(l0))+56))
	ao = a1 + 2
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 43, 1))) = b(ao)
	a2 = i(*S(p.Add(a, v(u(F))+42)))
	a3 = i(u(a2&32768|ao) >> (uint(j) % 32))
	*B(p.Add(a, v(u(F))+42)) = b(a3)
	a4 = *I(p.Add(a, v(u(l0))+28))
	ap = i(*H(p.Add(a, v(u(l0))+56)))
	a5 = ap<<(uint(j)%32) | i(u(ap)>>(uint(j)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 54, 2))) = h(a5)
	aq = *I(p.Add(a, v(u(l0))+28))
	ar = *I(p.Add(a, v(u(l0))+36))
	if ar != 0 {
		goto p
	}
	G = 0
q:
	as = 8
	a6 = G<<(uint(as)%32) | i(u(G&65280)>>(uint(as)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 2))) = h(a6)
	a7 = *I(p.Add(a, v(u(l0))+28))
	a8 = 512
	*H(p.Add(a, base.MemoryEA(m, v(u(a7)), 50, 2))) = h(a8)
	a9 = *I(p.Add(a, v(u(l0))+28))
	at = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 52, 2))) = h(at)
	*B(p.Add(a, v(u(l0))+92)) = b(at)
	goto a
r:
	ac = C
	goto b
s:
	aG = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = aG + 4
	z = *I(p.Add(a, v(u(l0))+28))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 38, 1))))
	f = 8
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 39, 1))))
	R = aH<<(uint(f)%32) | aI
	T = 1
	U = R + T
	V = 65280
	aJ = U<<(uint(f)%32) | i(u(U&V)>>(uint(f)%32))
	*H(p.Add(a, v(u(z))+38)) = h(aJ)
	aK = *I(p.Add(a, v(u(l0))+28))
	W = aK + (l - R<<(uint(T)%32)) + -8
	aL = *I(p.Add(a, v(u(l0))+84))
	A = x & aL
	X = A & V
	aM = A<<(uint(f)%32) | i(u(X)>>(uint(f)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))) = h(aM)
	Y = 0
	aN = *I(p.Add(a, k[61]))
	Z = (Y - aN) & W
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 42, 1))))
	if aO < Y {
		goto t
	}
	aa = -6
u:
	ab = Z + X + A&255 + aa
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	aQ = aP&240 | 4
	*B(p.Add(a, u(ab))) = b(aQ)
	C = J + -4
	if 7 < u(C) {
		J = C
		goto e
	}
	goto r
g:
	e = x & (d + P)
	goto c
h:
	if e != 0 {
		goto v
	}
	y = 0
w:
	*I(p.Add(a, v(u(l0))+84)) = y
	Q = K + -1
	if Q != 0 {
		d = y
		K = Q
		goto f
	}
	goto s
d:
	return
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	y = n + e
	goto w
t:
	aa = -5
	goto u
j:
	af = 112
	goto k
l:
	ak = -5
	goto m
n:
	E = an - am
	goto o
p:
	G = ar - aq
	goto q
}
func Fn55343(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, r, c, W, X, Y, Z, s, aa, f, ab, ac, ad, ae, af i
	var t, ag, ah, w, x, g, d, ai, aj, ak, al, y, z, am, an, ao i
	var ap, aq, h, ar, A, C, D, as, E, F, G, H, K, k, at, L i
	var au, av, e, N, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ i
	var l, n, aK, aL, O, o, q, P, aM, Q, R, aN, S, T j
	_, _ = aj, aI
	V = m.G0
	b = V - 144
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if W != 1 {
		goto e
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if X&64 == 0 {
		goto e
	}
	Fn58989(m, 1465729, 509275, 1770)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = Fn55289(m, b+8, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if N == 10 {
		goto i
	}
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, u(l0)))
	Fn55203(m, ax, N, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Fn55332(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
f:
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aF, i(0), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4))) = b + 40
	Fn55286(m, b+136)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = Fn55308(m, b+60)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	m.G0 = b + 144
	return aG
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = *I(p.Add(a, v(u(c))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 496, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = f
	ab = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+120)) = ab
	ac = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(b))+124)) = ac
	ad = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(b))+128)) = ad
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 8))) = l
	*I(p.Add(a, v(u(b))+76)) = f
	*I(p.Add(a, v(u(b))+72)) = l0
	*I(p.Add(a, v(u(b))+68)) = 10
	*J(p.Add(a, v(u(b))+100)) = l
	*I(p.Add(a, v(u(b))+96)) = r
	*I(p.Add(a, v(u(b))+88)) = f
	*J(p.Add(a, v(u(b))+80)) = l
	*I(p.Add(a, v(u(b))+60)) = 11160628
	*I(p.Add(a, v(u(b))+116)) = aa
	ae = *I(p.Add(a, v(u(l0))+24))
	af = *I(p.Add(a, v(u(l0))+28))
	t = b + 120
	*I(p.Add(a, v(u(b))+64)) = t
	*I(p.Add(a, v(u(b))+92)) = t
	ag = Fn55159(m, c, (af-ae)>>2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+24))
	x = *I(p.Add(a, v(u(l0))+28))
	if w == x {
		q = 0
		goto g
	}
	g = w
	n = 0
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if ai == -1 {
		o = n
		goto h
	}
	*J(p.Add(a, v(u(b))+8)) = 0
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = aK
	aj = Fn55311(m, b+60, d+16, ag, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	O = j(*U(p.Add(a, v(u(d))+8)))
	if aL == O {
		goto k
	}
	Fn58989(m, 166847, 509275, 1797)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
g:
	z = 0
	*I(p.Add(a, v(u(b))+48)) = z
	P = 0
	*J(p.Add(a, v(u(b))+40)) = P
	*I(p.Add(a, v(u(b))+36)) = s
	*I(p.Add(a, v(u(b))+32)) = z
	*J(p.Add(a, v(u(b))+8)) = P
	am = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+16)) = am
	an = *I(p.Add(a, v(u(l0))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 8)))
	*J(p.Add(a, v(u(b))+24)) = aM
	if s != 0 {
		goto l
	}
	Fn58989(m, 205759, 517310, 1000)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto m
	}
	goto d
n:
	q = o
	goto g
h:
	y = g + 4
	if y != x {
		g = y
		n = o
		goto j
	}
	goto n
k:
	o = n + O
	goto h
l:
	if q == 0 {
		e = 10
		goto c
	}
	h = Fn55317(m, b+60)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if h == 10 {
		goto o
	}
	if h != 1502 {
		e = h
		goto c
	}
	A = *I(p.Add(a, v(u(b))+68))
	if A == 1502 {
		goto p
	}
	C = A
q:
	G = C
r:
	Q = 0
	H = *I(p.Add(a, v(u(b))+100))
	K = *I(p.Add(a, v(u(b))+104))
	if H == K {
		T = Q
		goto s
	}
	k = H
	R = Q
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 112, 8)))
	S = aN + R
	L = k + 4
	if L != K {
		k = L
		R = S
		goto t
	}
	T = S
s:
	if q == T {
		e = G
		goto c
	}
	Fn58989(m, 1465955, 509275, 1821)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	D = Fn55290(m, b+8, b+60)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D != 10 {
		e = D
		goto c
	}
	E = *I(p.Add(a, v(u(b))+68))
	if E == 1502 {
		goto u
	}
	F = E
v:
	G = F
	goto r
p:
	C = 10
	goto q
u:
	F = 10
	goto v
b:
	return 0
i:
	Fn55332(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = -1
	*I(p.Add(a, v(u(b))+136)) = l0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 4)))
	Fn55393(m, aD, b+136)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn56196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, P, l, Q, n, o, R, S, q, T, U, V, W, X, e i
	var r, Y, Z, aa, c, s, ab, ac, ad, t, d, w, ae, f, af, ag i
	var ah, ai, x, aj, ak, al, am, g, h, an, y, ao, ap, aq, ar, k i
	var as, z, at, au, av, aw, ax, A, ay, az, aA, aB, C, aC, aD, aE i
	var aF, D, aG, aH, aI, E, F, aJ, aK, G, aL, aM, H i
	var K, L, N, aN, aO, aP j
	O = m.G0
	b = O - 64
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 49, 1))))
	if Q&32 == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if o != 0 {
		q = o
		goto f
	}
e:
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	q = S
f:
	T = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = T
	Fn52877(m, q, 2, 1814, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	H = 155
g:
	m.G0 = b + 64
	return H
d:
	if l1 == 0 {
		goto h
	}
	Fn52820(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn52891(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = K
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = X
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r == 0 {
		goto i
	}
	Y = m.T0[r].(func(*base.Module, i) i)(m, base.I32_wrap_i64(K))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+48)) = Y
i:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = L
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(b))+40)) = aa
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(b))+44)) = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s == 0 {
		goto j
	}
	ab = m.T0[s].(func(*base.Module, i) i)(m, base.I32_wrap_i64(L))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		k = e
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = ab
j:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = N
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, v(u(b))+24)) = ad
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, v(u(b))+28)) = t
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if d == 0 {
		f = d
		goto k
	}
	w = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(N))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		g = d
		h = c
		goto c
	}
	*I(p.Add(a, v(u(b))+16)) = w
	f = w
k:
	af = Fn58272(m, l1, l2, b+48, b+32, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
	ax = *I(p.Add(a, v(u(b))+28))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if A == 0 {
		goto m
	}
	ay = *I(p.Add(a, v(u(b))+16))
	m.T0[A].(func(*base.Module, i))(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto n
	}
m:
	aB = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if C == 0 {
		goto o
	}
	aC = *I(p.Add(a, v(u(b))+32))
	m.T0[C].(func(*base.Module, i))(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto p
	}
o:
	aF = *I(p.Add(a, v(u(b))+60))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if D == 0 {
		goto q
	}
	aG = *I(p.Add(a, v(u(b))+48))
	m.T0[D].(func(*base.Module, i))(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto r
	}
q:
	E = *I(p.Add(a, v(u(l0))+8))
	if E == 0 {
		goto s
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	if F != 0 {
		G = F
		goto t
	}
s:
	aJ = m.G1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+384)), 0, 4)))
	G = aK
t:
	aL = Fn52799(m, af, 0, G)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		H = aL
		goto g
	}
a:
	return 0
h:
	Fn58989(m, 205001, 508076, 1613)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if z == 0 {
		goto u
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	m.T0[z].(func(*base.Module, i))(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
c:
	an = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if y == 0 {
		goto w
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	m.T0[y].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto x
	}
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	k = ar
	goto b
l:
	ah = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if x == 0 {
		goto y
	}
	aj = *I(p.Add(a, v(u(b))+16))
	m.T0[x].(func(*base.Module, i))(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto z
	}
y:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	g = f
	h = am
	goto c
z:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		g = f
		h = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		k = g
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
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56393(m *base.Module, l0 int32) {
	a := m.M
	var au, c, av, aw, ax, w, J, ay, l, x, az, d, K, L, N, O i
	var P, n, aA, e, o, q, r, s, t, aB, aC, aD, aE, aF, y, Q i
	var aG, z, aH, f, aI, R, T, U, V, aJ, aK, W, aL, A, X, aM i
	var Y, aN, Z, aO, aa, ab, aP, aQ, C, ac, g, aR, ad, aS, aT, ae i
	var aU, af, D, ag, ah, aV, ai, aW, aj, aX, ak, al, aY, aZ, am, an i
	var E, j, a0, F, a1, ao, a2, a3, a4, ap, a5, aq, ar, G, as, a6 i
	var a7, a8, a9, at i
	_ = aC
	au = m.G0
	c = au - 32
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if av != 1 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l0))+52))
	ax = *I(p.Add(a, v(u(l0))+80))
	w = aw - ax
	if u(w) < 8 {
		ac = w
		goto b
	}
	J = w
e:
	ay = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	x = l + -1
	az = *I(p.Add(a, v(u(l0))+76))
	d = az
	K = 4
f:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	N = 8
	O = L<<(uint(N)%32) | i(u(L)>>(uint(N)%32))
	P = O & 65535
	n = d & (ay - l)
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < aA {
		e = P
		goto c
	}
	if O&65535 != 0 {
		goto g
	}
	e = 0
c:
	if u(e) < u(l) {
		goto h
	}
	o = *I(p.Add(a, v(u(n))+34))
	q = *I(p.Add(a, v(u(n))+4))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q<<(uint(r)%32) | q&s<<(uint(t)%32) | (i(u(q)>>(uint(t)%32))&s | i(u(q)>>(uint(r)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = x & d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o<<(uint(r)%32) | o&s<<(uint(t)%32) | (i(u(o)>>(uint(t)%32))&s | i(u(o)>>(uint(r)%32)))
	aB = *I(p.Add(a, k[37]))
	aC = Fn9386(m, aB, 1557723, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
b:
	g = *I(p.Add(a, v(u(l0))+28))
	aR = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 38, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 39, 1))))
	ae = g + ad - (aS<<9 | aT<<1) + -8
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if aU < aR {
		goto j
	}
	af = 116
k:
	D = (ad + -1) & (g + af)
	ag = 8
	ah = D & 65280
	aV = D<<(uint(ag)%32) | i(u(ah)>>(uint(ag)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))) = h(aV)
	ai = 0
	aW = *I(p.Add(a, k[61]))
	aj = ae & (ai - aW)
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 42, 1))))
	if aX < ai {
		goto l
	}
	ak = -6
m:
	al = aj + ah + D&255 + ak
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aZ = ac + aY&240 + 1
	*B(p.Add(a, u(al))) = b(aZ)
	am = *I(p.Add(a, v(u(l0))+28))
	an = *I(p.Add(a, v(u(l0))+48))
	if an != 0 {
		goto n
	}
	E = 0
o:
	j = 8
	a0 = E<<(uint(j)%32) | i(u(E&65280)>>(uint(j)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 2))) = h(a0)
	F = *I(p.Add(a, v(u(l0))+28))
	a1 = *I(p.Add(a, v(u(l0))+52))
	ao = a1 + 2
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 43, 1))) = b(ao)
	a2 = i(*S(p.Add(a, v(u(F))+42)))
	a3 = i(u(a2&32768|ao) >> (uint(j) % 32))
	*B(p.Add(a, v(u(F))+42)) = b(a3)
	a4 = *I(p.Add(a, v(u(l0))+28))
	ap = i(*H(p.Add(a, v(u(l0))+52)))
	a5 = ap<<(uint(j)%32) | i(u(ap)>>(uint(j)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 54, 2))) = h(a5)
	aq = *I(p.Add(a, v(u(l0))+28))
	ar = *I(p.Add(a, v(u(l0))+32))
	if ar != 0 {
		goto p
	}
	G = 0
q:
	as = 8
	a6 = G<<(uint(as)%32) | i(u(G&65280)>>(uint(as)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 2))) = h(a6)
	a7 = *I(p.Add(a, v(u(l0))+28))
	a8 = 512
	*H(p.Add(a, base.MemoryEA(m, v(u(a7)), 50, 2))) = h(a8)
	a9 = *I(p.Add(a, v(u(l0))+28))
	at = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 52, 2))) = h(at)
	*B(p.Add(a, v(u(l0))+84)) = b(at)
	goto a
r:
	ac = C
	goto b
s:
	aG = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = aG + 4
	z = *I(p.Add(a, v(u(l0))+28))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 38, 1))))
	f = 8
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 39, 1))))
	R = aH<<(uint(f)%32) | aI
	T = 1
	U = R + T
	V = 65280
	aJ = U<<(uint(f)%32) | i(u(U&V)>>(uint(f)%32))
	*H(p.Add(a, v(u(z))+38)) = h(aJ)
	aK = *I(p.Add(a, v(u(l0))+28))
	W = aK + (l - R<<(uint(T)%32)) + -8
	aL = *I(p.Add(a, v(u(l0))+76))
	A = x & aL
	X = A & V
	aM = A<<(uint(f)%32) | i(u(X)>>(uint(f)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))) = h(aM)
	Y = 0
	aN = *I(p.Add(a, k[61]))
	Z = (Y - aN) & W
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 42, 1))))
	if aO < Y {
		goto t
	}
	aa = -6
u:
	ab = Z + X + A&255 + aa
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	aQ = aP&240 | 4
	*B(p.Add(a, u(ab))) = b(aQ)
	C = J + -4
	if 7 < u(C) {
		J = C
		goto e
	}
	goto r
g:
	e = x & (d + P)
	goto c
h:
	if e != 0 {
		goto v
	}
	y = 0
w:
	*I(p.Add(a, v(u(l0))+76)) = y
	Q = K + -1
	if Q != 0 {
		d = y
		K = Q
		goto f
	}
	goto s
d:
	return
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	y = n + e
	goto w
t:
	aa = -5
	goto u
j:
	af = 112
	goto k
l:
	ak = -5
	goto m
n:
	E = an - am
	goto o
p:
	G = ar - aq
	goto q
}
func Fn56496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, c, Y, Z, E, aa, ab, r, ac, F, ad, G, s, ae, af, ag i
	var n, b, H, f, g, ah, t, ai, aj, ak, al, am, an, h, K, w i
	var L, ao, ap, aq, ar, o, as, at, au, N, av, aw, ax, ay, az, O i
	var aA, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, aL, aM, q, aN i
	var x, aO, P, Q, R, y, S, aP, z, aQ, T, V, A, C, D, e i
	var aR, W i
	var aS, aT, aU, aV j
	_, _ = am, aK
	X = m.G0
	c = X - 1040
	m.G0 = c
	Y = Fn15245(m, l0, 256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		W = 0
		goto d
	}
	E = 0
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ab, i(108), 4)))))
	if r == aa {
		G = E
		s = E
		goto e
	}
	if u(r) < 19884108 {
		goto h
	}
	Fn56535(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		e = 0
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 1040
	return W
c:
	return 0
f:
	W = l
	goto d
a:
	aR = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto j
	}
	Fn9058(m, e)
	a = m.M
j:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = 3615
	*I(p.Add(a, v(u(c))+232)) = 507062
	ae = *I(p.Add(a, k[62]))
	aS = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+8)) = aS
	Fn52839(m, ae, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		e = s
		goto a
	}
	ag = *I(p.Add(a, k[62]))
	n = G
	b = s
	H = ag + 100
	f = s
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if g != 0 {
		goto l
	}
	ah = 0
	t = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, t, i(28))
	if ai != 1 {
		goto m
	}
	aj = 0
	base.AtomicStore32_8(m, t, i(28), aj)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		e = b
		goto a
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[53])) = an + 1
m:
	h = b
n:
	if h != f {
		goto o
	}
	l = 0
b:
	if b == 0 {
		goto f
	}
	Fn9058(m, b)
	a = m.M
	goto f
h:
	F = Fn56536(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		e = 0
		goto a
	}
	G = F + r*216
	s = F
	goto e
l:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 49, 1))))
	if aH&1 == 0 {
		A = n
		C = b
		D = f
		goto g
	}
	aU = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, v(u(c))+16)) = aU
	aI = *I(p.Add(a, v(u(g))+20))
	Fn53983(m, aI, c+832, 193, c+240, 584)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = b
		goto a
	}
	aK = Fn9465(m, c+24, c+240)
	a = m.M
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	aM = *I(p.Add(a, v(u(g))+36))
	*I(p.Add(a, v(u(c))+224)) = aM
	*I(p.Add(a, v(u(c))+220)) = i(u(aL)>>10) & 1023
	if u(n) <= u(f) {
		goto p
	}
	base.MemoryCopy(m, f, c+16, i(216))
	A = n
	C = b
	D = f + 216
g:
	n = A
	b = C
	H = g + 116
	f = D
	goto k
q:
	l = o
	goto b
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	aq = m.T0[ap].(func(*base.Module, i, j, i) i)(m, L, aT, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		e = b
		goto a
	}
	o = 1
	if aq != 0 {
		l = o
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	at = Fn56519(m, as, h+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		e = b
		goto a
	}
	if at != 0 {
		l = o
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 204, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 28, 4)))
	ay = m.T0[ax].(func(*base.Module, i, d) i)(m, N, base.F64_convert_i32_u(av))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		e = b
		goto a
	}
	if ay != 0 {
		l = o
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 208, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 28, 4)))
	aD = m.T0[aC].(func(*base.Module, i, d) i)(m, O, base.F64_convert_i32_u(aA))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		e = b
		goto a
	}
	if aD != 0 {
		l = o
		goto b
	}
	aF = Fn26892(m, l0, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		e = b
		goto a
	}
	if aF == 0 {
		h = h + 216
		goto n
	}
	goto q
p:
	q = f - b
	aN = base.I32_div_s(q, i(216))
	x = aN + 1
	if u(x) < 19884108 {
		goto r
	}
	Fn56535(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		e = b
		goto a
	}
	goto i
r:
	P = base.I32_div_s(n-b, i(216))
	Q = P << 1
	if u(x) < u(Q) {
		goto s
	}
	R = x
t:
	if u(P) < 9942053 {
		goto u
	}
	y = 19884107
v:
	S = Fn56536(m, y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = b
		goto a
	}
	z = S + q
	base.MemoryCopy(m, z, c+16, i(216))
	aQ = base.I32_div_s(q, i(-216))
	T = z + aQ*216
	if q == 0 {
		goto w
	}
	base.MemoryCopy(m, T, b, q)
w:
	V = 216
	if b == 0 {
		goto x
	}
	Fn9058(m, b)
	a = m.M
x:
	A = S + y*V
	C = T
	D = z + V
	goto g
s:
	R = Q
	goto t
u:
	y = R
	goto v
}
func Fn57170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, Q, c, r, s, R, S, t, T, w, x, V, W, X, Y, Z i
	var d, o, k, y, z, aa, ab, ac, A, C, ad, ae, af, ag, D, ah i
	var ai, E, aj, F, ak, G, al, n, K, L, am, N, an, ao, ap, aq i
	var ar, as, e, at, O, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH i
	var l, q, f, aI, P, aJ j
	_, _, _, _, _, _ = R, V, aa, ad, aE, aG
	g = 0
	Q = m.G0
	c = Q - 1328
	m.G0 = c
	r = c + 192
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = g
	s = c + 204
	*I(p.Add(a, u(r))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = g
	*J(p.Add(a, v(u(c))+716)) = l
	*I(p.Add(a, v(u(c))+188)) = s
	R = 196
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4)))))
	t = 1
	T = S + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(196), 4))), u(T))
	w = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = g
	x = c + 748
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = g
	*J(p.Add(a, v(u(c))+1260)) = l
	*I(p.Add(a, v(u(c))+732)) = x
	V = 740
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4)))))
	X = W + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(740), 4))), u(X))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = g
	*B(p.Add(a, v(u(c))+1274)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1288, 4))) = g
	base.MemoryFill(m, c+24, i(0), i(63))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = q
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))) = b(Y)
	*J(p.Add(a, v(u(c))+88)) = q
	*J(p.Add(a, v(u(c))+108)) = q
	Z = 1
	*B(p.Add(a, v(u(c))+104)) = b(Z)
	base.MemoryFill(m, c+120, i(0), i(60))
	d = c + 184
	o = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	y = c + 736
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	z = c + 748
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+744)), 0, 4))) = k
	*I(p.Add(a, u(y))) = z
	aa = 556
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ac = ab + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ac))
	*J(p.Add(a, u(d))) = f
	A = c + 192
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = k
	C = c + 204
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(A))) = C
	ad = 12
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	af = ae + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(af))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	Fn57163(m, l0, l1, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+156)) = 2
	*I(p.Add(a, v(u(c))+112)) = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 49, 1))))
	if ai&128 == 0 {
		goto e
	}
	E = 0
	Fn54359(m, l2, E, D, 2, c+24, 512443, 706, c+184, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	G = 0
	*I(p.Add(a, v(u(c))+160)) = G
	*B(p.Add(a, v(u(c))+116)) = b(G)
	*I(p.Add(a, v(u(c))+152)) = 3
g:
	al = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = *I(p.Add(a, v(u(c))+32))
	K = (al + -1) & n
	switch K + -99 {
	case 0, 2:
		goto b
	default:
	}
	if K&-5 == 112 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = 716
	*I(p.Add(a, v(u(c))+16)) = 512443
	aI = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = aI
	L = Fn59087(m, n, l2, 0, -1, c+8, l0+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = 0
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 2))))
	ao = Fn57923(m, N, n, l2, L, an, c+1324)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto d
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+ar&1+-6)), 0, 1))))
	if as&32 != 0 {
		goto b
	}
	e = Fn9055(m, 48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	O = Fn9036(m, 4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9706628
	Fn9040(m, O, 9706744, 3542)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = Fn53157(m, c+184)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	m.G0 = c + 1328
	return
a:
	aD = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn53157(m, c+184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
c:
	return
e:
	F = 0
	Fn54348(m, l2, F, D, 2, 1, c+24, F, 512443, 706, c+184)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
d:
	Fn57561(m, c+184)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
b:
	aA = Fn56607(m, c+24, c+184)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto g
	}
	goto d
h:
	P = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = P
	*I(p.Add(a, u(e))) = -1
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 1))) = b(aw)
	*I(p.Add(a, v(u(e))+40)) = 0
	*J(p.Add(a, v(u(e))+32)) = 0
	*J(p.Add(a, v(u(e))+24)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = P
	*I(p.Add(a, v(u(c))+1324)) = e
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	Fn57165(m, l0, i(u(ax&64)>>6), n, L, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn57166(m, l3, c+1324)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn57613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var Q, c, R, S, n, T, o, W, X, Y, Z, q, aa, r, ab, ac i
	var ad, ae, f, af, d, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, s, t, w, x, y, z, A, aJ, aK, aL, h, aM, e i
	var aN, aO, aP, aQ, aR, aS, aT, C, D, E, F, G, K, L, aU, aV i
	var N, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf i
	var O, bg, P, bh, bi, bj, bk j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = X, ab, ag, aj, al, an, ap, ar, at, av, ax, aA, aC, aF, aH, aN
	_, _, _, _, _, _, _, _, _ = aQ, aS, aX, aZ, a2, a4, a7, ba, bc
	Q = m.G0
	c = Q - 160
	m.G0 = c
	if l4 != 0 {
		goto g
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(R)
	S = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = S & -257
g:
	n = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18424828, 4)))
	o = 1
	*I(p.Add(a, k[63])) = T + o
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = n
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(18424836), 4))), base.Ui32(o)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427038, 1))))
	if Y&32 == n {
		goto d
	}
	Z = 0
	O = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, Z, i(18441400), 8))), base.Ui64(j(1))))
	bg = *J(p.Add(a, base.MemoryEA(m, 0, 18441408, 8)))
	if O < bg {
		goto d
	}
	*J(p.Add(a, k[64])) = O + 1
d:
	q = Fn57614(m, l0, l2, l3, l5, l4, c+156, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	ab = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(18424836), 4))), base.Ui32(i(1))))
	ac = i(*B(p.Add(a, k[65])))
	if ac&32 == r {
		goto e
	}
	ad = 0
	P = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, ad, i(18441400), 8))), base.Ui64(j(1))))
	bh = *J(p.Add(a, base.MemoryEA(m, 0, 18441416, 8)))
	if bh < P {
		goto e
	}
	*J(p.Add(a, k[66])) = P + -1
e:
	if q == l5 {
		goto f
	}
	ae = i(*B(p.Add(a, k[67])))
	if ae&1 != 0 {
		goto f
	}
	f = Fn52838(m, c+4, 1, 12639)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	d = f + 4
	ag = Fn9639(m, d, 1522358, 14)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = Fn9478(m, l1)
	a = m.M
	aj = Fn9639(m, d, l1, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn9639(m, d, 1512004, 18)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn8127(m, d, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn9639(m, d, 1553880, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn8123(m, d, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = Fn9639(m, d, 1510066, 38)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn8121(m, d, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn9639(m, d, 1515176, 45)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	g = m.G4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aA = Fn8117(m, d, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn9639(m, d, 1336134, 127)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aH = Fn59015(m, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = *I(p.Add(a, u(g)))
	t = *I(p.Add(a, k[68]))
	if t != 0 {
		x = t
		goto h
	}
	w = 17643464
	*I(p.Add(a, k[68])) = w
	x = w
h:
	y = s >> 31
	z = s ^ y - y
	if 79 < u(z) {
		goto i
	}
	A = z
j:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(A<<1)), 9714976, 2))))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aL = Fn9264(m, aJ+9713392, aK)
	a = m.M
	if aL == 0 {
		goto k
	}
	h = Fn52838(m, c+4, 1, 12640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	e = h + 4
	aN = Fn9639(m, e, 1515262, 13)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, u(g)))
	aQ = Fn8117(m, e, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = Fn9639(m, e, 1495779, 8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	C = *I(p.Add(a, u(g)))
	D = *I(p.Add(a, k[68]))
	if D != 0 {
		F = D
		goto l
	}
	E = 17643464
	*I(p.Add(a, k[68])) = E
	F = E
l:
	G = C >> 31
	K = C ^ G - G
	if 79 < u(K) {
		goto m
	}
	L = K
n:
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(L<<1)), 9714976, 2))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	N = Fn9264(m, aU+9713392, aV)
	a = m.M
	aW = Fn9478(m, N)
	a = m.M
	aX = Fn9639(m, e, N, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = Fn9639(m, e, 1498852, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a4 = Fn59015(m, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	l = Fn52838(m, c+4, 3, 12641)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	a7 = Fn9639(m, l+4, 1216648, 89)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto o
	}
	bc = Fn59015(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 1
	*B(p.Add(a, k[67])) = b(be)
f:
	bf = *I(p.Add(a, v(u(c))+156))
	m.G0 = c + 160
	return bf
a:
	return 0
b:
	aE = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn59015(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
i:
	A = 0
	goto j
c:
	a1 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a2 = Fn59015(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
m:
	L = 0
	goto n
o:
	a9 = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn59015(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
}
func Fn57628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, f, K, k, L, x, N, O, P, Q, R, S, T, c, U, V i
	var y, l, W, r, d, g, z, X, Y, Z, A, aa, ab, s, C, ac i
	var n, t, ad, D, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao i
	var E, ap, aq, ar, as, at, F i
	var au, q, e, w, av, aw, ax j
	_, _, _, _, _ = N, P, S, ai, as
	G = m.G0
	f = G - 160
	m.G0 = f
	if l2 == 0 {
		goto f
	}
	K = base.I32_rem_u_s(l1, l2)
	if K == 0 {
		goto g
	}
	k = Fn52838(m, f+8, 1, 12653)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	x = k + 4
	N = Fn9639(m, x, 1526809, 41)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = Fn9639(m, x, 110521, 31)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	as = Fn59015(m, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
h:
	m.G0 = f + 160
	return F
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1082770, 515009, 6072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = Fn9055(m, 76)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+29)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = q
	if l1 == 0 {
		goto j
	}
	if u(l1) < 38347923 {
		goto k
	}
	Fn57629(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto e
a:
	return 0
d:
	R = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	S = Fn59015(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
i:
	E = Fn9036(m, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1464300, 515009, 6040)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto m
	}
	m.ExcPending = 1
	goto a
b:
	af = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if o == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = o
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn9018(m, o, ag-o)
	a = m.M
n:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto c
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = 0
	*I(p.Add(a, v(u(c))+56)) = l2
	Fn58989(m, 1083526, 515009, 5954)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto e
k:
	y = l1 * 112
	l = Fn9012(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l
	*I(p.Add(a, v(u(c))+44)) = l
	r = l + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = r
	d = l
o:
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(g)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+73)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+100)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d+108)), 0, 1))) = b(g)
	z = d + 112
	if z != r {
		d = z
		goto o
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = w
	*I(p.Add(a, v(u(c))+56)) = l2
	*I(p.Add(a, v(u(c))+48)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+29)), 0, 8))) = w
	Fn54027(m, c, l0, 515009, 5957)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn57687(m, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+60)) = Y
	A = Fn57687(m, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+64)) = A
	Fn57688(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+44))
	C = *I(p.Add(a, v(u(c))+48))
	if s == C {
		goto l
	}
	ac = base.I32_div_s(C-s, i(112))
	n = s
	t = 0
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(t)
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 1))) = b(ad)
	D = t + 1
	if ac != D {
		n = n + 112
		t = D
		goto p
	}
	F = c
	goto h
m:
	m.G0 = f
	ai = Fn9042(m, i(aw))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	al = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		{
			m.ExcTag = u(al)
			m.ExcVals[0] = v(ax)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aP, D, aQ, f, aR, E, X, Y, aS, aT, F, aU, aV, Z, aa, G i
	var aW, aX, ab, ac, ad, ae, J, g, h, aY, aZ, af, s, a0, a1, a2 i
	var ag, a3, c, d, ah, a4, a5, ai, aj, ak, a6, al, am, K, t, o i
	var j, L, a7, N, w, an, ao, a8, a9, ap, ba, bb, bc, aq, ar, x i
	var q, r, as, O, P, Q, bd, R, y, S, be, bf, at, T, bg, bh i
	var au, bi, z, bj, bk, bl, av, aw, bm, U, e, ax, ay, l, bn, V i
	var az, aA, k, aB, aC, n, aD, aE, aF, aG, bo, aH, aI, A, bp, W i
	var aJ, aK, aL, aM, C, aN, aO i
	aP = l7
	D = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(aP)
	if l3 == D {
		E = D
		goto l
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 2))))
	E = aR
l:
	if l2 == 0 {
		g = D
		goto m
	}
	X = f + 15
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if u(Y) < 65 {
		goto n
	}
	aS = 0
	*B(p.Add(a, u(X))) = b(aS)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	J = aT
g:
	g = J
m:
	h = 0
	aY = Fn54281(m, l0, l2&65535)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	if l5 == 0 {
		c = g
		d = h
		goto a
	}
	if aY == 0 {
		c = g
		d = h
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if af == 0 {
		goto o
	}
	if af != 1 {
		c = g
		d = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if s&33554432 == 0 {
		goto p
	}
	c = i(u(s)>>10) & 1023
	d = h
a:
	ah = i(u(c+7) >> 3)
	if l6 != 0 {
		goto q
	}
	ai = ah + 5
	aj = 0
r:
	ak = ai + d
	if l2 != 0 {
		goto s
	}
	O = 0
	P = ak
t:
	if l4 == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = P
u:
	if E == 0 {
		aO = O
		goto v
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 68, 4)))
	R = 0
	y = bd + 32
	S = O + 2
w:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-19)), 0, 1))))
	if be&4 != 0 {
		goto x
	}
	bf = i(*B(p.Add(a, v(u(Q))+48)))
	if bf&1 != 0 {
		C = S
		goto i
	}
x:
	if u(R) < 15361 {
		goto y
	}
	at = 3
z:
	T = at + S
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	bh = i(*H(p.Add(a, v(u(l3))+2)))
	au = 20
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = bg + bh*au + bi*au
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 13, 1))))
	if bj&64 == 0 {
		goto A
	}
	bk = *I(p.Add(a, v(u(z))+8))
	*I(p.Add(a, v(u(f))+8)) = bk
	bl = *I(p.Add(a, u(z)))
	*I(p.Add(a, v(u(f))+4)) = bl
	av = f + 4
	aw = 3
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	switch bm + aw {
	case 0, 2:
		aI = aw
		goto B
	default:
	}
	U = *I(p.Add(a, u(av)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	if 128 <= u(e) {
		goto C
	}
	ax = 4
	if e != 0 {
		l = ax
		goto b
	}
	aF = 0
	aG = ax
D:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	if bo != 0 {
		goto E
	}
	aH = 0
F:
	aI = aH + aG
B:
	C = aI + T
i:
	aN = R + 1
	if E != aN {
		R = aN
		y = y + 40
		S = C
		goto w
	}
	aO = C
v:
	m.G0 = f + 16
	return aO + P
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if F&67108864 != 0 {
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Y<<2)), 76, 4)))
		J = aU
		goto g
	}
	if F&33554432 == 0 {
		goto G
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Z = 0
	aa = l2
	G = aV
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	ab = -1
	ac = i(u(aX^ab)>>8)&1 + Z
	ad = aa + ab
	if ad != 0 {
		Z = ac
		aa = ad
		G = G + 12
		goto H
	}
	ae = ac
I:
	J = ae
	goto g
G:
	ae = F & 1023
	goto I
h:
	return 0
p:
	if s&67108864 == 0 {
		goto J
	}
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 2))))
	c = a3
	d = h
	goto a
o:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if a0&64 == 0 {
		c = g
		d = h
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if a1&6 == 0 {
		c = g
		d = h
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(a2)>>10)&1023) <= u(l2) {
		c = g
		d = 1
		goto a
	}
	if 127 < u(l2) {
		goto K
	}
	ag = 1
L:
	c = g
	d = ag
	goto a
K:
	ag = 2
	goto L
J:
	c = s & 1023
	d = h
	goto a
q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 1))))
	ai = ah
	aj = base.B2i32(a5&1 == 0)
	goto r
s:
	a6 = i(*B(p.Add(a, v(u(f))+15)))
	al = a6 & 255
	am = l2
	K = 8
	t = l1 + 4
	o = 0
	j = ak
M:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	N = a7 + K
	w = *I(p.Add(a, base.MemoryEA(m, v(u(N+-8)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 1))))
	if u(an) <= u(al) {
		goto N
	}
	if u((an+-1)&255) < 254 {
		q = o
		r = j
		goto e
	}
N:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 21, 1))))
	if base.B2i32(u(ao) <= u(al))&base.B2i32(u((ao+-1)&255) < 254) != 0 {
		q = o
		r = j
		goto e
	}
	if L == -1 {
		q = o
		r = j
		goto e
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+2)), 0, 1))))
	ap = i(u(a8|a9<<16)>>12) & 1023
	if aj&base.B2i32(ap != 0) != 1 {
		goto O
	}
	ba = Fn53940(m, w, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	if ba == 0 {
		goto j
	}
	x = j
f:
	q = L + o
	r = x
e:
	as = am + -1
	if as != 0 {
		am = as
		K = K + 12
		t = t + 20
		o = q
		j = r
		goto M
	}
	O = q
	P = r
	goto t
j:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bc == 1 {
		goto d
	}
	if u(L) < 128 {
		goto k
	}
	aq = *I(p.Add(a, v(u(w))+8))
	if aq&16711680 != 0 {
		goto d
	}
	ar = aq & 255
	switch ar + -14 {
	case 0, 2:
		goto d
	case 1:
		goto k
	default:
	}
	if ar == 5 {
		goto d
	}
k:
	x = j + 1
	goto f
O:
	if ap != 0 {
		x = j
		goto f
	}
	goto j
d:
	x = j + 2
	goto f
y:
	at = 2
	goto z
A:
	A = *I(p.Add(a, v(u(z))+8))
	if A != -1 {
		goto P
	}
	aL = T
	aM = 2
Q:
	C = aM + aL
	goto i
b:
	bn = *I(p.Add(a, v(u(U))+4))
	V = bn
	az = l
	aA = e
R:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aB = 2
	if 128 <= u(k) {
		goto S
	}
	n = 1
c:
	aD = k + az + n
	aE = aA + -1
	if aE != 0 {
		V = V + 4
		az = aD
		aA = aE
		goto R
	}
	aF = i(u(e+7) >> 3)
	aG = aD
	goto D
C:
	if u(e) < 16384 {
		l = 5
		goto b
	}
	if u(e) < 2097152 {
		l = 6
		goto b
	}
	if u(e) < 268435456 {
		l = 7
		goto b
	}
	if 4294966271 < u(e) {
		l = 5
		goto b
	}
	if 4294836223 < u(e) {
		l = 6
		goto b
	}
	if 4278190079 < u(e) {
		goto T
	}
	ay = 8
U:
	l = ay
	goto b
T:
	ay = 7
	goto U
S:
	if u(k) < 16384 {
		n = aB
		goto c
	}
	if !(2097152 <= u(k)) {
		n = 3
		goto c
	}
	if !(268435456 <= u(k)) {
		n = 4
		goto c
	}
	if 4294966271 < u(k) {
		n = aB
		goto c
	}
	if 4294836223 < u(k) {
		n = 3
		goto c
	}
	if 4278190079 < u(k) {
		goto V
	}
	aC = 5
W:
	n = aC
	goto c
V:
	aC = 4
	goto W
E:
	aH = aF
	goto F
P:
	bp = i(*B(p.Add(a, v(u(Q))+48)))
	if bp&32 != 0 {
		goto X
	}
	W = 767
Y:
	if u(W) < u(A) {
		goto Z
	}
	aJ = A
aa:
	if u(A) < 128 {
		goto ab
	}
	aK = 2
ac:
	aL = aJ + T
	aM = aK
	goto Q
X:
	W = 3072
	goto Y
Z:
	aJ = W
	goto aa
ab:
	aK = 1
	goto ac
}
func Fn57940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, ax, b, ay, az, w, V, aA, x, y, aB, W, aC, X, z, Y i
	var aD, aE, aF, Z, A, C, D, E, F, G, c, aG, aa, aH, ab, aI i
	var J, ac, aJ, K, aK, ad, aL, aM, aN, aO, ae, aP, aQ, af, aR, ag i
	var aS, ah, d, L, e, k, f, l, ai, aT, N, n, aj, aU, o, q i
	var aV, aW, ak, r, g, al, am, aX, s, t, O, P, Q, R, an, S i
	var ao, ap, aq, ar, as, at, j, T, aY, au, aZ, av, a0, aw i
	_ = aP
	U = 0
	ax = m.G0
	b = ax - 16
	m.G0 = b
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 2))) = h(U)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 1))))
	if az&1 != 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l2 == 0 {
		goto h
	}
	V = -6
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 1))))
	x = aA & 64
	if x != 0 {
		goto i
	}
	y = V
j:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	if aB&1 == 0 {
		goto k
	}
	if x != 0 {
		goto l
	}
	W = 6
m:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(y-l2))), 0, 1))))
	C = W
	D = l2
	E = l2 << 1
	F = aC & 127
c:
	G = D + C
	c = G + F
	if w == 0 {
		goto n
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(c) <= u(aG) {
		ab = w
		goto o
	}
n:
	Fn9058(m, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	aa = Fn9055(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = aa
	ab = aa
o:
	if c == 0 {
		goto p
	}
	base.MemoryCopy(m, ab, l0-G, c)
p:
	aI = *I(p.Add(a, u(l3)))
	J = aI + G
	ac = J + -4
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	K = 8
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+-3)), 0, 1))))
	ad = (aJ<<(uint(K)%32)|aK)&63489 | E
	aL = ad<<(uint(K)%32) | i(u(ad&65280)>>(uint(K)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))) = h(aL)
	aw = J
q:
	m.G0 = b + 16
	return aw
g:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	switch aM & 7 {
	case 0:
		ae = U
		goto d
	case 1:
		goto r
	default:
	}
	Fn58989(m, 0, 518078, 1309)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	if aF&64 != 0 {
		goto s
	}
	Z = 6
t:
	A = 0
	C = Z
	D = A
	E = A
	F = A
	goto c
i:
	y = -7
	goto j
k:
	if x != 0 {
		goto u
	}
	X = 6
v:
	z = l2 << 1
	Y = l0 + (y - z)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1, 1))))
	C = X
	D = z
	E = z
	F = aD<<8&16128 | aE
	goto c
l:
	W = 7
	goto m
u:
	X = 7
	goto v
s:
	Z = 7
	goto t
a:
	return 0
d:
	aP = Fn57941(m, l0, l1, b+12, b+8, b+6, b+4, b+3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l2 != 0 {
		goto w
	}
	aq = af
	ar = 0
x:
	as = aq + 1
	at = l0 - as
	j = at + ar
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if T == 0 {
		goto y
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(j) <= u(aY) {
		av = T
		goto z
	}
y:
	Fn9058(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = j
	au = Fn9055(m, j)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = au
	av = au
z:
	if j == 0 {
		goto A
	}
	base.MemoryCopy(m, av, as, j)
A:
	a0 = *I(p.Add(a, u(l3)))
	aw = a0 + at
	goto q
r:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 33, 1))))
	ae = i(u(aO&16) >> 4)
	goto d
w:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	ag = 0
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ah = 1
	d = aR
	L = ag
	e = af
	k = ah
	f = ag
	l = aS
B:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 5, 1))))
	if aT&1 != 0 {
		o = k
		q = l
		goto C
	}
	if k&255 == 0 {
		goto D
	}
	N = k
	n = l
E:
	aj = N << 1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if N&aU != 0 {
		O = aj
		P = f
		Q = n
		goto e
	}
	o = aj
	q = n
C:
	if ae^ah|base.B2i32(L != 1) != 0 {
		goto F
	}
	O = o
	P = f + 4
	Q = q
e:
	R = e
	an = O
	S = P
	ao = Q
G:
	ap = L + 1
	if l2 != ap {
		d = d + 12
		L = ap
		e = R
		k = an
		f = S
		l = ao
		goto B
	}
	aq = R
	ar = S
	goto x
D:
	N = 1
	n = l + -1
	goto E
F:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 2))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+10)), 0, 1))))
	ak = i(u(aV|aW<<16)>>12) & 1023
	if ak != 0 {
		O = o
		P = f + ak
		Q = q
		goto e
	}
	r = e + -1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if al&16711680 != 0 {
		goto f
	}
	am = al & 255
	switch am + -14 {
	case 0, 2:
		goto f
	case 1:
		s = r
		t = g
		goto b
	default:
	}
	if am != 5 {
		s = r
		t = g
		goto b
	}
f:
	if -1 < base.I32_extend8_s(g) {
		s = r
		t = g
		goto b
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	s = e + -2
	t = g<<8&16128 | aX
b:
	R = s
	an = o
	S = t + f
	ao = q
	goto G
}
func Fn58085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, n, c, z, A, C, D, E, F, G, o, H, e, J, K i
	var L, N, O, g, P, q, Q, R, r, S, T, U, V, W, X, h i
	var Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah, f, ai, k, aj, ak i
	var al, am, an, ao, s, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, d, t, w, x i
	var aK, aL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, Q, T, W, Z, ab, ad, ag, aj, al, an, ar, at, ax, az
	_, _ = aB, aD
	y = m.G0
	b = y - 160
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4)))
	if n == 10 {
		goto f
	}
	c = n
j:
	*I(p.Add(a, v(u(l1))+296)) = 10
	switch c + -12 {
	case 0, 2, 7, 10, 22, 24, 25, 26, 34, 35, 44, 45, 46:
		goto d
	case 1, 3, 6, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 21, 28, 29, 30, 31, 32, 36, 37, 38, 40, 41, 42, 43:
		goto g
	case 4:
		goto k
	case 5, 33:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 27:
		goto o
	case 39:
		goto p
	default:
	}
	switch c + -111 {
	case 0, 4:
		goto d
	case 1, 2, 3:
		goto g
	default:
	}
	if c == 64 {
		goto d
	}
g:
	f = Fn52838(m, b, 1, 12800)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 761
	*I(p.Add(a, v(u(f))+152)) = 511683
	*I(p.Add(a, u(f))) = 11200404
	k = f + 4
	aj = Fn9639(m, k, 1526086, 19)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = Fn8117(m, k, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = Fn9639(m, k, 1550077, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	s = Fn59013(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = Fn9478(m, s)
	a = m.M
	ar = Fn9639(m, k, s, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	ax = Fn59017(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 160
	return x
b:
	t = *I(p.Add(a, v(u(l1))+296))
	if t == 10 {
		goto q
	}
	w = t
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = w
	*I(p.Add(a, v(u(l1))+296)) = 10
	x = 0
	goto h
d:
	if l3 == 0 {
		d = c
		goto b
	}
	Fn58913(m, l1, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn58777(m, l1, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
	if aH == 0 {
		d = c
		goto b
	}
	Fn54809(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn54808(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = c
	goto b
s:
	aD = Fn59017(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = Fn59015(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = 39
	goto b
u:
	az = Fn59015(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = 51
	goto b
l:
	Fn58913(m, l1, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn58777(m, l1, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = c
	goto b
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 16
	x = 1
	goto h
p:
	h = Fn52838(m, b, 1, 12799)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	l = h + 4
	Z = Fn9639(m, l, 1520440, 90)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = Fn8119(m, l, 15)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	ad = Fn9639(m, l, 290972, 57)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	goto u
o:
	g = Fn52838(m, b, 1, 12798)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	q = g + 4
	Q = Fn9639(m, q, 1551211, 273)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14853692, 4)))
	S = Fn9478(m, r)
	a = m.M
	T = Fn9639(m, q, r, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	goto t
m:
	e = Fn52838(m, b, 1, 12797)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = 736
	*I(p.Add(a, v(u(e))+152)) = 511683
	*I(p.Add(a, u(e))) = 11200404
	K = Fn9639(m, e+4, 1270600, 129)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto w
	}
	goto s
f:
	Fn58989(m, 795399, 511683, 667)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto f
k:
	Fn58920(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn57064(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l1))+296))
	if F == 10 {
		goto v
	}
	Fn57889(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+296))
	if o != 10 {
		c = o
		goto j
	}
	goto x
n:
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18426080, 1))))
	if z != 1 {
		goto d
	}
	Fn58913(m, l1, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn58777(m, l1, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = 35
		goto b
	}
a:
	return 0
w:
	m.ExcPending = 0
	m.G0 = b
	N = Fn59017(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	V = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn59015(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
e:
	af = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn59015(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
c:
	m.ExcPending = 0
	m.G0 = b
	at = Fn59017(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = d
	goto r
}
func Fn58570(m *base.Module) {
	a := m.M
	var g, b, d, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, H, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, e, f, c, Y, Z, aa i
	var ab j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, n, q, s, w, y, A, C, E, G, K, N, P, R, T, V
	_ = Z
	g = m.G0
	b = g - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11198600), i(96))
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = d
	*I(p.Add(a, v(u(b))+104)) = b + d
	ab = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = ab
	h = Fn52780(m, 18514688, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24209, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18514708, 404434)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24210, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18514720, 404450)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24211, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18514732, 152595)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24212, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18514744, 125528)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24213, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18514756, 161942)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24214, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18514768, 141385)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24215, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn11138(m, 18514780, 130403)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9255(m, 24216, 0, 1024)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	e = 9780912
	*I(p.Add(a, base.MemoryEA(m, 0, 18514820, 4))) = e
	f = 5069
	*I(p.Add(a, k[69])) = f
	*I(p.Add(a, k[70])) = 18514512
	*I(p.Add(a, k[71])) = 57032
	*I(p.Add(a, base.MemoryEA(m, 0, 18514960, 4))) = e
	*I(p.Add(a, k[72])) = f
	*I(p.Add(a, k[73])) = 18514524
	*I(p.Add(a, k[74])) = 226472
	c = 5
	*I(p.Add(a, k[75])) = c
	*I(p.Add(a, k[76])) = 11198812
	*I(p.Add(a, k[77])) = 24217
	*I(p.Add(a, k[78])) = 18514488
	*I(p.Add(a, k[79])) = 359479
	*I(p.Add(a, k[80])) = c
	*I(p.Add(a, k[81])) = 11198780
	*I(p.Add(a, k[82])) = 24218
	*I(p.Add(a, k[83])) = 18514476
	*I(p.Add(a, k[84])) = 249350
	*I(p.Add(a, k[85])) = c
	*I(p.Add(a, k[86])) = 11198748
	*I(p.Add(a, k[87])) = 24219
	*I(p.Add(a, k[88])) = 18514368
	*I(p.Add(a, k[89])) = 208380
	*I(p.Add(a, k[90])) = c
	*I(p.Add(a, k[91])) = 11198716
	*I(p.Add(a, k[92])) = 24220
	*I(p.Add(a, k[93])) = 18514380
	*I(p.Add(a, k[94])) = 208358
	*I(p.Add(a, k[95])) = c
	*I(p.Add(a, k[96])) = 24221
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515244, 4)))
	*I(p.Add(a, k[97])) = Y + 23
	*I(p.Add(a, k[98])) = 6
	*I(p.Add(a, k[99])) = 24222
	Z = Fn9255(m, 24223, X, 1024)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn59542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, W, c, E, X, t, Y, e, F, Z, G, aa, w, f, ab, ac i
	var ad, x, ae, J, af, y, ag, K, ah, o, q, r, ai, L, N, z i
	var aj, ak, al, am, an, ao, ap, aq, ar, O, A, as, P, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, s, aD, Q, aE, C, D, R, aF, S i
	var g, T, aG, aH, d, aI, h, aJ, aK, aL, aM, aN, aO, aP, aQ, U i
	var l, aR, aS, aT, aU, V i
	var aV, aW, aX, aY, aZ, a0 j
	_, _, _, _, _, _, _, _, _ = ak, an, aq, av, ay, aM, aP, aR, aT
	n = 0
	W = m.G0
	c = W - 208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = n
	E = Fn60464(m, n, 207467, 9359917, n, c+204)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = Fn60466(m, E, 156672, E, c+204)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(c))+200)) = e
	F = Fn59470(m, 4106)
	a = m.M
	if F == e {
		w = e
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2+i(k[100]))), 0, 4)))
	G = Fn59471(m, Z, l1)
	a = m.M
	if G == 0 {
		w = e
		goto f
	}
	aa = Fn59472(m, G+11230288, e)
	a = m.M
	w = aa
f:
	f = Fn60465(m, t, w, c+200, c+204)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+204))
	if ac < 1 {
		goto j
	}
	Fn60451(m, t, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	V = n
k:
	m.G0 = c + 208
	return V
a:
	return 0
j:
	x = c + 144
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(ae)
	*I(p.Add(a, v(u(x))+4)) = 40
	*I(p.Add(a, u(x))) = c + 153
	J = 0
	*I(p.Add(a, v(u(c))+196)) = J
	af = *I(p.Add(a, v(u(c))+144))
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(J)
	y = c + 88
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 1))) = b(ag)
	*I(p.Add(a, v(u(y))+4)) = 40
	*I(p.Add(a, u(y))) = c + 97
	K = 0
	*I(p.Add(a, v(u(c))+140)) = K
	ah = *I(p.Add(a, v(u(c))+88))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(K)
	o = *I(p.Add(a, v(u(c))+200))
	if o < 1 {
		goto g
	}
	q = o << 1
l:
	r = f + q
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+-2)), 0, 2))))
	if ai == 46 {
		goto m
	}
	L = q + -2
	if L == 0 {
		goto g
	}
	q = L
	goto l
c:
	aR = Fn59114(m, c+88)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn59114(m, P)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = l
	goto k
n:
	if f == 0 {
		l = Q
		goto c
	}
	U = 0
	*I(p.Add(a, v(u(c))+204)) = U
	l = U
	goto c
o:
	aO = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn59114(m, c+144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
b:
	aL = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = Fn59114(m, c+88)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto o
h:
	*I(p.Add(a, v(u(c))+16)) = f
	A = Fn60344(m, c+24, 0, c+16, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	P = Fn59305(m, c+144, A, c+204)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto p
	}
	ay = Fn60353(m, A)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = f
	Fn60451(m, t, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *I(p.Add(a, v(u(c))+88))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	s = Fn60034(m, 207467, aB, aC, c+204)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	Q = 0
	aE = *I(p.Add(a, v(u(c))+204))
	if Q < aE {
		goto n
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	R = 8
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if aF != 0 {
		goto q
	}
	S = D
r:
	g = C + S&65535
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	switch aG & 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
i:
	Fn60048(m, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	l = 0
	goto c
g:
	O = o
	goto h
m:
	*I(p.Add(a, v(u(c))+20)) = r
	N = (q + -2) >> 1
	z = Fn60344(m, c+24, 0, c+20, o+(N^-1))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	ak = Fn59305(m, c+88, z, c+204)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto u
	}
	aq = Fn60353(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = r
	O = N
	goto h
e:
	ap = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
u:
	am = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = Fn60353(m, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto e
d:
	ax = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
p:
	au = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn60353(m, A)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
q:
	S = D<<(uint(R)%32) | i(u(D)>>(uint(R)%32))
	goto r
t:
	h = Fn60392(m, 12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = s
	*I(p.Add(a, v(u(h))+4)) = g + T
	*I(p.Add(a, u(h))) = 11294444
	l = h
	goto c
s:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = Fn60392(m, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = s
	*I(p.Add(a, v(u(d))+8)) = aH
	*I(p.Add(a, v(u(d))+4)) = g + T
	*I(p.Add(a, u(d))) = 11294468
	l = d
	goto c
	goto a
}
func Fn60679(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, h, F, af, G, ag, ah, ai, H, aj, ak, al, am, an, ao, K i
	var ap, aq, ar, as, at, L, N, g, au, d, av, O, aw, e, f, r i
	var c, ax, ay, l, P, Q, az, n, R, s, aA, A, o, aB, C, aC i
	var t, aD, T, q, aE, w, aF, D, V, aG, W, aH, aI, aJ, aK, aL i
	var aM, x, aN, X, aO, Y, aP, y, aQ, Z, aR, aa, aS, aT, aU, aV i
	var aW, aX, ab, aY, z, E, aZ, ac, a0, a1, a2, ad, a3, a4, a5, a6 i
	var a7 i
	var a8, a9 j
	_, _, _, _, _, _, _, _, _ = ah, ax, aN, aQ, aY, a0, a1, a2, a3
	ae = m.G0
	h = ae - 32
	m.G0 = h
	F = 18527524
	af = i(*B(p.Add(a, base.MemoryEA(m, 18527524, 0, 1))))
	if af&15 != 0 {
		goto l
	}
	G = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ag == G {
		goto m
	}
l:
	ah = Fn9547(m, F, 0)
	a = m.M
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	H = ai + -1
	*I(p.Add(a, v(u(l0))+520)) = H
	if H != 0 {
		ad = 0
		goto n
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 668, 4)))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 8)))
	ak = i(*B(p.Add(a, v(u(l0))+676)))
	Fn60667(m, aj, a8, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(l0))+668))
	an = Fn52215(m, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	K = base.B2i32(an != 0)
	ap = i(*B(p.Add(a, v(u(l0))+665)))
	if ap != 1 {
		N = K
		goto o
	}
	aq = *I(p.Add(a, v(u(l0))+672))
	ar = Fn52215(m, aq, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	*B(p.Add(a, v(u(l0))+665)) = b(at)
	if ar != 0 {
		goto p
	}
	L = K
q:
	N = L
o:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18527552, 4)))
	au = *I(p.Add(a, u(l0)))
	d = Fn9646(m, h+8, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = Fn60676(m, g, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if O == 0 {
		goto d
	}
	e = O
r:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ax = base.B2i32(1 < u(base.I32_popcnt(c)))
	if 1 < u(base.I32_popcnt(c)) {
		goto s
	}
	l = (c + -1) & r
e:
	P = *I(p.Add(a, u(g)))
	Q = P + l<<2
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	n = az
t:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if R != e {
		n = R
		goto t
	}
	if n == g+12 {
		goto u
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(base.I32_popcnt(c)) {
		goto v
	}
	A = s & (c + -1)
f:
	if A == l {
		t = f
		goto w
	}
u:
	if f == 0 {
		goto x
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(base.I32_popcnt(c)) {
		goto y
	}
	C = o & (c + -1)
g:
	if C == l {
		T = f
		q = o
		goto h
	}
x:
	*I(p.Add(a, u(Q))) = 0
	aC = *I(p.Add(a, u(e)))
	t = aC
w:
	if t != 0 {
		goto z
	}
	D = 0
i:
	*I(p.Add(a, u(n))) = D
	V = 0
	*I(p.Add(a, u(e))) = V
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = aG + -1
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(W)
	*I(p.Add(a, v(u(h))+24)) = g + 16
	*I(p.Add(a, v(u(h))+20)) = V
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+24)), 4, 1))))
	if aH != W {
		goto j
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < aI {
		goto j
	}
	aJ = *I(p.Add(a, v(u(e))+8))
	aK = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
j:
	Fn9058(m, e)
	a = m.M
	if f == 0 {
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	aN = base.B2i32(x < 0)
	if x < 0 {
		goto A
	}
	X = f + 8
B:
	aO = *I(p.Add(a, v(u(f))+12))
	if x < 0 {
		goto C
	}
	Y = x
D:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aQ = base.B2i32(y < 0)
	if y < 0 {
		goto E
	}
	Z = d
F:
	aR = *I(p.Add(a, v(u(d))+4))
	if y < 0 {
		goto G
	}
	aa = y
H:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i, i) i)(m, aL, X, Y, Z, aa)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT == 0 {
		e = f
		goto r
	}
d:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aV {
		goto I
	}
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
I:
	ab = l0 + 564
	aY = Fn9546(m, 18400844)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	E = *I(p.Add(a, u(ab)))
	if E == 0 {
		ac = z
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = z
	aZ = *I(p.Add(a, k[101]))
	ac = aZ
J:
	if z == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = E
K:
	*I(p.Add(a, k[101])) = ac
	a0 = Fn9550(m, 18400844)
	a = m.M
	a1 = Fn9544(m, l0+576)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+536)), 0, 4)))
	Fn9058(m, l0)
	a = m.M
	ad = N
n:
	a3 = Fn9550(m, 18527524)
	a = m.M
	m.G0 = h + 32
	return ad
c:
	a4 = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a5 {
		goto L
	}
	a6 = *I(p.Add(a, u(d)))
	a7 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
a:
	return 0
b:
	goto a
p:
	L = 1
	goto q
s:
	if u(r) < u(c) {
		l = r
		goto e
	}
	ay = base.I32_rem_u_s(r, c)
	l = ay
	goto e
h:
	if 1 < u(base.I32_popcnt(c)) {
		goto M
	}
	w = q & (c + -1)
k:
	if w == l {
		D = T
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P+w<<2)), 0, 4))) = n
	aF = *I(p.Add(a, u(e)))
	D = aF
	goto i
v:
	if u(s) < u(c) {
		A = s
		goto f
	}
	aA = base.I32_rem_u_s(s, c)
	A = aA
	goto f
y:
	if u(o) < u(c) {
		C = o
		goto g
	}
	aB = base.I32_rem_u_s(o, c)
	C = aB
	goto g
z:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	T = t
	q = aD
	goto h
M:
	if u(q) < u(c) {
		w = q
		goto k
	}
	aE = base.I32_rem_u_s(q, c)
	w = aE
	goto k
A:
	X = aM
	goto B
C:
	Y = aO
	goto D
E:
	Z = aP
	goto F
G:
	aa = aR
	goto H
}
func Fn60931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, n, o, b, q, r, s, t, w, x, y, c, z, A, e, B i
	var h, C, E, F, G, f, H, k, I, g, K, L i
	var N, P, l, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	var ad, ae, af, ag, ah d
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax j
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN j
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 j
	O = m.G0
	n = O - 192
	m.G0 = n
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(P, l) != 0 {
		if base.F64_lt(l, N) == 0 {
			au = *J(p.Add(a, u(l0)))
			av = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = av
			x = 8
			y = l0 + x
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			c = l1 + x
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			*J(p.Add(a, u(y))) = ax
			*J(p.Add(a, u(l1))) = au
			*J(p.Add(a, u(c))) = aw
			S = *D(p.Add(a, u(c)))
			T = *D(p.Add(a, v(u(l2))+8))
			if base.F64_lt(S, T) == 0 {
			} else {
				ay = *J(p.Add(a, u(l1)))
				az = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = az
				aA = *J(p.Add(a, u(c)))
				z = l2 + 8
				aB = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
				*J(p.Add(a, u(c))) = aB
				*J(p.Add(a, u(l2))) = ay
				*J(p.Add(a, u(z))) = aA
			}
		} else {
			aq = *J(p.Add(a, u(l0)))
			ar = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = ar
			s = 8
			t = l0 + s
			as = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			w = l2 + s
			at = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			*J(p.Add(a, u(t))) = at
			*J(p.Add(a, u(l2))) = aq
			*J(p.Add(a, u(w))) = as
		}
	} else {
		if base.F64_lt(l, N) == 0 {
		} else {
			ai = *J(p.Add(a, u(l1)))
			aj = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aj
			o = 8
			b = l1 + o
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			q = l2 + o
			al = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			*J(p.Add(a, u(b))) = al
			*J(p.Add(a, u(l2))) = ai
			*J(p.Add(a, u(q))) = ak
			Q = *D(p.Add(a, v(u(l0))+8))
			R = *D(p.Add(a, u(b)))
			if base.F64_lt(Q, R) == 0 {
			} else {
				am = *J(p.Add(a, u(l0)))
				an = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = an
				r = l0 + 8
				ao = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
				ap = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(r))) = ap
				*J(p.Add(a, u(l1))) = am
				*J(p.Add(a, u(b))) = ao
			}
		}
	}
	U = *D(p.Add(a, v(u(l2))+8))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_lt(U, V) == 0 {
	} else {
		aC = *J(p.Add(a, u(l2)))
		aD = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = aD
		A = 8
		e = l2 + A
		aE = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		B = l3 + A
		aF = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
		*J(p.Add(a, u(e))) = aF
		*J(p.Add(a, u(l3))) = aC
		*J(p.Add(a, u(B))) = aE
		W = *D(p.Add(a, v(u(l1))+8))
		X = *D(p.Add(a, u(e)))
		if base.F64_lt(W, X) == 0 {
		} else {
			aG = *J(p.Add(a, u(l1)))
			aH = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aH
			h = l1 + 8
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			aJ = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(h))) = aJ
			*J(p.Add(a, u(l2))) = aG
			*J(p.Add(a, u(e))) = aI
			Y = *D(p.Add(a, v(u(l0))+8))
			Z = *D(p.Add(a, u(h)))
			if base.F64_lt(Y, Z) == 0 {
			} else {
				aK = *J(p.Add(a, u(l0)))
				aL = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aL
				C = 8
				E = l0 + C
				aM = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				F = l1 + C
				aN = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				*J(p.Add(a, u(E))) = aN
				*J(p.Add(a, u(l1))) = aK
				*J(p.Add(a, u(F))) = aM
			}
		}
	}
	aa = *D(p.Add(a, v(u(l3))+8))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_lt(aa, ab) == 0 {
	} else {
		aO = *J(p.Add(a, u(l3)))
		aP = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = aP
		G = 8
		f = l3 + G
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		H = l4 + G
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		*J(p.Add(a, u(f))) = aR
		*J(p.Add(a, u(l4))) = aO
		*J(p.Add(a, u(H))) = aQ
		ac = *D(p.Add(a, v(u(l2))+8))
		ad = *D(p.Add(a, u(f)))
		if base.F64_lt(ac, ad) == 0 {
		} else {
			aS = *J(p.Add(a, u(l2)))
			aT = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = aT
			k = l2 + 8
			aU = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			aV = *J(p.Add(a, u(f)))
			*J(p.Add(a, u(k))) = aV
			*J(p.Add(a, u(l3))) = aS
			*J(p.Add(a, u(f))) = aU
			ae = *D(p.Add(a, v(u(l1))+8))
			af = *D(p.Add(a, u(k)))
			if base.F64_lt(ae, af) == 0 {
			} else {
				aW = *J(p.Add(a, u(l1)))
				aX = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aX
				I = 8
				g = l1 + I
				aY = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				K = l2 + I
				aZ = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				*J(p.Add(a, u(g))) = aZ
				*J(p.Add(a, u(l2))) = aW
				*J(p.Add(a, u(K))) = aY
				ag = *D(p.Add(a, v(u(l0))+8))
				ah = *D(p.Add(a, u(g)))
				if base.F64_lt(ag, ah) == 0 {
				} else {
					a0 = *J(p.Add(a, u(l0)))
					a1 = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = a1
					L = l0 + 8
					a2 = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
					a3 = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(L))) = a3
					*J(p.Add(a, u(l1))) = a0
					*J(p.Add(a, u(g))) = a2
				}
			}
		}
	}
	m.G0 = n + 192
	return
}
func Fn62080(m *base.Module) {
	a := m.M
	var ci, bj, cj, F, ck, cl, cm, cn, bk, co, G, cp, cq, cr, cs, bl i
	var ct, H, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, Z, c7, c8, aa, c9, ab, bm i
	var da, w, db, dc, dd, de, bn, bo, df, dg, dh, ac, di, dj, ad, dk i
	var ae, bp, dl, x, dm, dn, do, dp, bq, br, dq, dr, ds, d, dt, du i
	var bs, K, dv, dw, L, dx, dy, dz, dA, dB, dC, af, e, dD, bt, N i
	var dE, dF, O, dG, dH, dI, dJ, dK, dL, l, dM, dN, dO, dP, dQ, dR i
	var dS, dT, f, dU, dV, bu, P, dW, dX, Q, dY, dZ, d0, d1, d2, d3 i
	var n, d4, d5, d6, d7, d8, d9, ea, eb, ag, ec, ed, ah, ee, ai, bv i
	var ef, aj, eg, bw, eh, ei, ej, ak, ek, el, al, em, am, bx, en, an i
	var eo, by, ep, eq, er, ao, es, et, ap, eu, aq, bz, ev, ar, ew, bA i
	var ex, ey, ez, eA, eB, eC, eD, eE, as, g, eF, eG, R, eH, eI, S i
	var eJ, eK, eL, eM, eN, eO, eP, at, eQ, eR, au, eS, av, bB, eT, y i
	var eU, eV, eW, eX, bC, bD, eY, eZ, e0, aw, e1, e2, ax, e3, ay, bE i
	var e4, z, e5, e6, e7, e8, bF, bG, e9, fa, fb, fc, az, aA, aB, bH i
	var fd, fe, ff, bI, bJ, fg, aC, aD, o, aE, fh, fi, aF, fj, aG, bK i
	var fk, A, fl, fm, fn, fo, bL, bM, fp, fq, fr, aH, fs, ft, aI, fu i
	var aJ, bN, fv, C, fw, fx, fy, fz, bO, bP, fA, fB, fC, aK, fD, fE i
	var aL, fF, aM, bQ, fG, D, fH, fI, fJ, fK, bR, bS, fL, fM, fN, fO i
	var aN, aO, aP, bT, fP, fQ, fR, bU, bV, fS, aQ, aR, q, fT, aS, aT i
	var aU, bW, fU, fV, fW, bX, bY, fX, aV, aW, r, fY, aX, aY, aZ, bZ i
	var fZ, f0, f1, b0, b1, f2, a0, a1, s, f3, a2, a3, a4, b2, f4, f5 i
	var f6, b3, b4, f7, a5, a6, t, b5, f8, a7, a8, b6, f9, ga, gb, b7 i
	var b8, a9, j, gc, gd, ge, ba, T, b9, E, ca, gf, gg, gh, gi, cb i
	var gj, bb, cc, cd, bc, bd, V, gk, be, bf, bg, ce, gl, gm, gn, cf i
	var cg, gp, bh, bi, W, h, gq, gr, ch, X, gs, gt, Y, gu, gv, gw i
	var gx, gy, gz, c, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c9, dd, df, dg, dk, do, dq, dr, dv, dw, dx, dy, dA, dE, dF, dG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dH, dJ, dW, dX, dY, dZ, d1, ee, eh, ei, em, ep, eq, eu, ex, ey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eC, eH, eI, eJ, eK, eM, eS, eW, eY, eZ, e3, e7, e9, fa, fd, fj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fn, fp, fq, fu, fy, fA, fB, fF, fJ, fL, fM, fP, fU, fZ, f4, gc
	_, _, _, _, _, _, _, _ = gg, gl, gs, gt, gu, gv, gx, gJ
	ci = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18699068, 4)))
	if bj == ci {
		goto b
	}
	Fn62085(m, bj)
	a = m.M
	cj = 0
	F = *I(p.Add(a, k[102]))
	if F == cj {
		goto b
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if -1 < ck {
		goto r
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9058(m, cl)
	a = m.M
r:
	Fn9018(m, F, 48)
	a = m.M
b:
	cm = 0
	*I(p.Add(a, k[102])) = cm
	cn = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18699072, 4)))
	if bk == cn {
		goto c
	}
	Fn62088(m, bk)
	a = m.M
	co = 0
	G = *I(p.Add(a, k[103]))
	if G == co {
		goto c
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if -1 < cp {
		goto s
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9058(m, cq)
	a = m.M
s:
	Fn9018(m, G, 48)
	a = m.M
c:
	cr = 0
	*I(p.Add(a, k[103])) = cr
	cs = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18699076, 4)))
	if bl == cs {
		goto d
	}
	Fn62089(m, bl)
	a = m.M
	ct = 0
	H = *I(p.Add(a, k[104]))
	if H == ct {
		goto d
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if -1 < cu {
		goto t
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	Fn9058(m, cv)
	a = m.M
t:
	Fn9018(m, H, 48)
	a = m.M
d:
	cw = 0
	*I(p.Add(a, k[104])) = cw
	cx = 0
	cy = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if cy == cx {
		goto u
	}
	Fn52056(m, 18710996)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = 0
	*B(p.Add(a, k[154])) = b(cA)
u:
	cB = 0
	cC = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if cC == cB {
		goto v
	}
	Fn52056(m, 18711128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 0
	*B(p.Add(a, k[155])) = b(cE)
v:
	cF = 0
	cG = i(*B(p.Add(a, k[105])))
	if cG == cF {
		goto w
	}
	Fn52056(m, 18527940)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 0
	*B(p.Add(a, k[105])) = b(cI)
w:
	cJ = 0
	cK = i(*B(p.Add(a, k[106])))
	if cK == cJ {
		goto x
	}
	Fn52056(m, 18695072)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 0
	*B(p.Add(a, k[106])) = b(cM)
x:
	cN = 0
	cO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18733392, 1))))
	if cO == cN {
		goto y
	}
	Fn52056(m, 18733268)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = 0
	*B(p.Add(a, k[156])) = b(cQ)
y:
	cR = 0
	cS = i(*B(p.Add(a, k[107])))
	if cS == cR {
		goto z
	}
	Fn52056(m, 18701468)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = 0
	*B(p.Add(a, k[107])) = b(cU)
z:
	cV = 0
	cW = i(*B(p.Add(a, k[108])))
	if cW == cV {
		goto A
	}
	Fn52056(m, 18701184)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 0
	*B(p.Add(a, k[108])) = b(cY)
A:
	cZ = 0
	c0 = i(*B(p.Add(a, k[109])))
	if c0 == cZ {
		goto B
	}
	Fn52056(m, 18695264)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 0
	*B(p.Add(a, k[109])) = b(c2)
B:
	c3 = 0
	c4 = i(*B(p.Add(a, k[110])))
	if c4 == c3 {
		goto C
	}
	Fn52056(m, 18666960)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = 0
	*B(p.Add(a, k[110])) = b(c6)
C:
	Z = 18528096
	c7 = base.AtomicLoad32_8u(m, Z, i(4))
	if c7 != 1 {
		goto D
	}
	c8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z, i(4244), 4)))))
	aa = 18532344
	c9 = Fn9546(m, aa)
	a = m.M
	ab = 0
E:
	bm = 18528244 + ab
	da = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bm, i(0), 4)))))
	if w == da {
		goto F
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	dc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(72), 4)))))
	dd = 68
	de = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	Fn61770(m, db, dc, 512, de)
	a = m.M
	bn = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4))), u(bn))
	Fn9018(m, w, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bm, i(0), 4))), u(bn))
F:
	bo = ab + 4
	if bo != 4096 {
		ab = bo
		goto E
	}
	df = Fn9550(m, aa)
	a = m.M
	dg = Fn9544(m, aa)
	a = m.M
	dh = 0
	base.AtomicStore32_8(m, Z, i(4), dh)
D:
	ac = 18532376
	di = base.AtomicLoad32_8u(m, ac, i(4))
	if di != 1 {
		goto G
	}
	dj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(4244), 4)))))
	ad = 18536624
	dk = Fn9546(m, ad)
	a = m.M
	ae = 0
H:
	bp = 18532524 + ae
	dl = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bp, i(0), 4)))))
	if x == dl {
		goto I
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	dn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	do = 68
	dp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	Fn61770(m, dm, dn, 448, dp)
	a = m.M
	bq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4))), u(bq))
	Fn9018(m, x, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bp, i(0), 4))), u(bq))
I:
	br = ae + 4
	if br != 4096 {
		ae = br
		goto H
	}
	dq = Fn9550(m, ad)
	a = m.M
	dr = Fn9544(m, ad)
	a = m.M
	ds = 0
	base.AtomicStore32_8(m, ac, i(4), ds)
G:
	d = 18661504
	dt = 0
	du = *I(p.Add(a, k[111]))
	bs = *I(p.Add(a, k[112]))
	if bs == dt {
		goto e
	}
	Fn9058(m, bs)
	a = m.M
	K = 1
	base.AtomicStore32_8(m, d, i(192), K)
	dv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(K)))
	dw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(K)))
	L = 136 * du
	dx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(L)))
	dy = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(L)))
	dz = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(K)))
	if dz != 0 {
		goto J
	}
	dA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
J:
	dB = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(L)))
	if u(L) <= u(dB) {
		goto e
	}
	dC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(dC))
e:
	af = 0
	*I(p.Add(a, k[111])) = af
	*I(p.Add(a, k[112])) = af
	e = 18660224
	dD = *I(p.Add(a, k[113]))
	bt = *I(p.Add(a, k[114]))
	if bt == af {
		goto f
	}
	Fn9058(m, bt)
	a = m.M
	N = 1
	base.AtomicStore32_8(m, e, i(192), N)
	dE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(N)))
	dF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(N)))
	O = 96 * dD
	dG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(O)))
	dH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(O)))
	dI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(N)))
	if dI != 0 {
		goto K
	}
	dJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
K:
	dK = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(O)))
	if u(O) <= u(dK) {
		goto f
	}
	dL = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(dL))
f:
	l = 0
	*I(p.Add(a, k[113])) = l
	*I(p.Add(a, k[114])) = l
	dM = *I(p.Add(a, k[115]))
	dN = *I(p.Add(a, k[116]))
	Fn61770(m, 18660480, dM, 1456, dN)
	a = m.M
	dO = *I(p.Add(a, k[115]))
	dP = *I(p.Add(a, k[117]))
	dQ = *I(p.Add(a, k[118]))
	Fn61770(m, 18660736, dO, dP, dQ)
	a = m.M
	dR = *I(p.Add(a, k[115]))
	dS = *I(p.Add(a, k[119]))
	dT = *I(p.Add(a, k[120]))
	Fn61770(m, 18660992, dR, dS, dT)
	a = m.M
	*I(p.Add(a, k[118])) = l
	*I(p.Add(a, k[116])) = l
	*I(p.Add(a, k[120])) = l
	*I(p.Add(a, k[115])) = l
	f = 18661248
	dU = 0
	dV = *I(p.Add(a, k[121]))
	bu = *I(p.Add(a, k[122]))
	if bu == dU {
		goto g
	}
	Fn9058(m, bu)
	a = m.M
	P = 1
	base.AtomicStore32_8(m, f, i(192), P)
	dW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(P)))
	dX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(P)))
	Q = 400 * dV
	dY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(Q)))
	dZ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(Q)))
	d0 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(P)))
	if d0 != 0 {
		goto L
	}
	d1 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
L:
	d2 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(Q)))
	if u(Q) <= u(d2) {
		goto g
	}
	d3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(d3))
g:
	n = 0
	*I(p.Add(a, k[121])) = n
	*I(p.Add(a, k[122])) = n
	d4 = *I(p.Add(a, k[123]))
	d5 = *I(p.Add(a, k[124]))
	Fn61770(m, 18659456, d4, 4160, d5)
	a = m.M
	d6 = *I(p.Add(a, k[123]))
	d7 = *I(p.Add(a, k[117]))
	d8 = *I(p.Add(a, k[125]))
	Fn61770(m, 18659712, d6, d7, d8)
	a = m.M
	d9 = *I(p.Add(a, k[123]))
	ea = *I(p.Add(a, k[119]))
	eb = *I(p.Add(a, k[126]))
	Fn61770(m, 18659968, d9, ea, eb)
	a = m.M
	*I(p.Add(a, k[125])) = n
	*I(p.Add(a, k[124])) = n
	*I(p.Add(a, k[126])) = n
	*I(p.Add(a, k[123])) = n
	ag = 18540956
	ec = base.AtomicLoad32_8u(m, ag, i(4))
	if ec != 1 {
		goto M
	}
	ed = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(660), 4)))))
	ah = 18541620
	ee = Fn9546(m, ah)
	a = m.M
	ai = 0
N:
	bv = 18541104 + ai
	ef = 0
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bv, i(0), 4)))))
	if aj == ef {
		goto O
	}
	Fn61636(m, ed, aj)
	a = m.M
	Fn9018(m, aj, 104)
	a = m.M
	eg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bv, i(0), 4))), u(eg))
O:
	bw = ai + 4
	if bw != 512 {
		ai = bw
		goto N
	}
	eh = Fn9550(m, ah)
	a = m.M
	ei = Fn9544(m, ah)
	a = m.M
	ej = 0
	base.AtomicStore32_8(m, ag, i(4), ej)
M:
	ak = 18542340
	ek = base.AtomicLoad32_8u(m, ak, i(4))
	if ek != 1 {
		goto P
	}
	el = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ak, i(660), 4)))))
	al = 18543004
	em = Fn9546(m, al)
	a = m.M
	am = 0
Q:
	bx = 18542488 + am
	en = 0
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bx, i(0), 4)))))
	if an == en {
		goto R
	}
	Fn61638(m, el, an)
	a = m.M
	Fn9018(m, an, 104)
	a = m.M
	eo = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bx, i(0), 4))), u(eo))
R:
	by = am + 4
	if by != 512 {
		am = by
		goto Q
	}
	ep = Fn9550(m, al)
	a = m.M
	eq = Fn9544(m, al)
	a = m.M
	er = 0
	base.AtomicStore32_8(m, ak, i(4), er)
P:
	ao = 18541648
	es = base.AtomicLoad32_8u(m, ao, i(4))
	if es != 1 {
		goto S
	}
	et = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(660), 4)))))
	ap = 18542312
	eu = Fn9546(m, ap)
	a = m.M
	aq = 0
T:
	bz = 18541796 + aq
	ev = 0
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bz, i(0), 4)))))
	if ar == ev {
		goto U
	}
	Fn61642(m, et, ar)
	a = m.M
	Fn9018(m, ar, 104)
	a = m.M
	ew = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bz, i(0), 4))), u(ew))
U:
	bA = aq + 4
	if bA != 512 {
		aq = bA
		goto T
	}
	ex = Fn9550(m, ap)
	a = m.M
	ey = Fn9544(m, ap)
	a = m.M
	ez = 0
	base.AtomicStore32_8(m, ao, i(4), ez)
S:
	eA = 0
	*B(p.Add(a, k[127])) = b(eA)
	eB = i(*B(p.Add(a, k[128])))
	if eB != 1 {
		goto V
	}
	eC = *I(p.Add(a, base.MemoryEA(m, 18667108, 0, 4)))
	eD = 0
	*B(p.Add(a, k[128])) = b(eD)
V:
	eE = 0
	as = *I(p.Add(a, k[129]))
	if as == eE {
		goto W
	}
	g = 18650752
	eF = 0
	eG = *I(p.Add(a, k[130]))
	if as == eF {
		goto h
	}
	Fn9058(m, as)
	a = m.M
	R = 1
	base.AtomicStore32_8(m, g, i(192), R)
	eH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(200), 4))), base.Ui32(R)))
	eI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(212), 4))), base.Ui32(R)))
	S = 32 * eG
	eJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(208), 4))), base.Ui32(S)))
	eK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(220), 4))), base.Ui32(S)))
	eL = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(R)))
	if eL != 0 {
		goto X
	}
	eM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(216), 4))), base.Ui32(i(1))))
X:
	eN = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), base.Ui32(S)))
	if u(S) <= u(eN) {
		goto h
	}
	eO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(224), 4))), u(eO))
h:
	eP = 0
	*I(p.Add(a, k[129])) = eP
W:
	at = 18642120
	eQ = base.AtomicLoad32_8u(m, at, i(4))
	if eQ != 1 {
		goto Y
	}
	eR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, at, i(4244), 4)))))
	au = 18646368
	eS = Fn9546(m, au)
	a = m.M
	av = 0
Z:
	bB = 18642268 + av
	eT = 0
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bB, i(0), 4)))))
	if y == eT {
		goto aa
	}
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	eV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(72), 4)))))
	eW = 68
	eX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(68), 4)))))
	Fn61770(m, eU, eV, 704, eX)
	a = m.M
	bC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(68), 4))), u(bC))
	Fn9018(m, y, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bB, i(0), 4))), u(bC))
aa:
	bD = av + 4
	if bD != 4096 {
		av = bD
		goto Z
	}
	eY = Fn9550(m, au)
	a = m.M
	eZ = Fn9544(m, au)
	a = m.M
	e0 = 0
	base.AtomicStore32_8(m, at, i(4), e0)
Y:
	aw = 18536676
	e1 = base.AtomicLoad32_8u(m, aw, i(4))
	if e1 != 1 {
		goto ab
	}
	e2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aw, i(4244), 4)))))
	ax = 18540924
	e3 = Fn9546(m, ax)
	a = m.M
	ay = 0
ac:
	bE = 18536824 + ay
	e4 = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bE, i(0), 4)))))
	if z == e4 {
		goto ad
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(e2)), 0, 4)))
	e6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
	e7 = 68
	e8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	Fn61770(m, e5, e6, 1984, e8)
	a = m.M
	bF = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4))), u(bF))
	Fn9018(m, z, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bE, i(0), 4))), u(bF))
ad:
	bG = ay + 4
	if bG != 4096 {
		ay = bG
		goto ac
	}
	e9 = Fn9550(m, ax)
	a = m.M
	fa = Fn9544(m, ax)
	a = m.M
	fb = 0
	base.AtomicStore32_8(m, aw, i(4), fb)
ab:
	Fn61905(m)
	a = m.M
	fc = 0
	az = *I(p.Add(a, k[131]))
	aA = *I(p.Add(a, k[132]))
	if aA == fc {
		aC = az
		aD = aA
		goto i
	}
	if az == 0 {
		aC = az
		aD = aA
		goto i
	}
	aB = 168
	bH = 0
ae:
	fd = 0
	fe = *I(p.Add(a, k[132]))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(fe+aB)), 0, 4)))
	Fn9058(m, ff)
	a = m.M
	bI = bH + 1
	bJ = *I(p.Add(a, k[131]))
	if u(bI) < u(bJ) {
		aB = aB + 256
		bH = bI
		goto ae
	}
	fg = *I(p.Add(a, k[132]))
	aC = bJ
	aD = fg
i:
	Fn61770(m, 18664320, aC, 256, aD)
	a = m.M
	o = 0
	*I(p.Add(a, k[132])) = o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701376), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701380), 4))), u(o))
	*I(p.Add(a, k[131])) = o
	aE = 18576044
	fh = base.AtomicLoad32_8u(m, aE, i(4))
	if fh != 1 {
		goto af
	}
	fi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aE, i(16532), 4)))))
	aF = 18592580
	fj = Fn9546(m, aF)
	a = m.M
	aG = 0
ag:
	bK = 18576192 + aG
	fk = 0
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bK, i(0), 4)))))
	if A == fk {
		goto ah
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 4)))
	fm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(72), 4)))))
	fn = 68
	fo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(68), 4)))))
	Fn61770(m, fl, fm, 704, fo)
	a = m.M
	bL = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(68), 4))), u(bL))
	Fn9018(m, A, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bK, i(0), 4))), u(bL))
ah:
	bM = aG + 4
	if bM != 16384 {
		aG = bM
		goto ag
	}
	fp = Fn9550(m, aF)
	a = m.M
	fq = Fn9544(m, aF)
	a = m.M
	fr = 0
	base.AtomicStore32_8(m, aE, i(4), fr)
af:
	aH = 18592608
	fs = base.AtomicLoad32_8u(m, aH, i(4))
	if fs != 1 {
		goto ai
	}
	ft = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aH, i(16532), 4)))))
	aI = 18609144
	fu = Fn9546(m, aI)
	a = m.M
	aJ = 0
aj:
	bN = 18592756 + aJ
	fv = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bN, i(0), 4)))))
	if C == fv {
		goto ak
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4)))
	fx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(72), 4)))))
	fy = 68
	fz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	Fn61770(m, fw, fx, 336, fz)
	a = m.M
	bO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4))), u(bO))
	Fn9018(m, C, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bN, i(0), 4))), u(bO))
ak:
	bP = aJ + 4
	if bP != 16384 {
		aJ = bP
		goto aj
	}
	fA = Fn9550(m, aI)
	a = m.M
	fB = Fn9544(m, aI)
	a = m.M
	fC = 0
	base.AtomicStore32_8(m, aH, i(4), fC)
ai:
	aK = 18609172
	fD = base.AtomicLoad32_8u(m, aK, i(4))
	if fD != 1 {
		goto al
	}
	fE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aK, i(32916), 4)))))
	aL = 18642092
	fF = Fn9546(m, aL)
	a = m.M
	aM = 0
am:
	bQ = 18609320 + aM
	fG = 0
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bQ, i(0), 4)))))
	if D == fG {
		goto an
	}
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 4)))
	fI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(72), 4)))))
	fJ = 68
	fK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
	Fn61770(m, fH, fI, 344, fK)
	a = m.M
	bR = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4))), u(bR))
	Fn9018(m, D, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bQ, i(0), 4))), u(bR))
an:
	bS = aM + 4
	if bS != 32768 {
		aM = bS
		goto am
	}
	fL = Fn9550(m, aL)
	a = m.M
	fM = Fn9544(m, aL)
	a = m.M
	fN = 0
	base.AtomicStore32_8(m, aK, i(4), fN)
al:
	fO = 0
	aN = *I(p.Add(a, k[133]))
	aO = *I(p.Add(a, k[134]))
	if aO == fO {
		aQ = aN
		aR = aO
		goto j
	}
	if aN == 0 {
		aQ = aN
		aR = aO
		goto j
	}
	aP = 168
	bT = 0
ao:
	fP = 0
	fQ = *I(p.Add(a, k[134]))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(fQ+aP)), 0, 4)))
	Fn9058(m, fR)
	a = m.M
	bU = bT + 1
	bV = *I(p.Add(a, k[133]))
	if u(bU) < u(bV) {
		aP = aP + 320
		bT = bU
		goto ao
	}
	fS = *I(p.Add(a, k[134]))
	aQ = bV
	aR = fS
j:
	Fn61770(m, 18665344, aQ, 320, aR)
	a = m.M
	q = 0
	*I(p.Add(a, k[134])) = q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(18701396), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(18701400), 4))), u(q))
	*I(p.Add(a, k[133])) = q
	fT = 0
	aS = *I(p.Add(a, k[135]))
	aT = *I(p.Add(a, k[136]))
	if aT == fT {
		aV = aS
		aW = aT
		goto k
	}
	if aS == 0 {
		aV = aS
		aW = aT
		goto k
	}
	aU = 168
	bW = 0
ap:
	fU = 0
	fV = *I(p.Add(a, k[136]))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV+aU)), 0, 4)))
	Fn9058(m, fW)
	a = m.M
	bX = bW + 1
	bY = *I(p.Add(a, k[135]))
	if u(bX) < u(bY) {
		aU = aU + 256
		bW = bX
		goto ap
	}
	fX = *I(p.Add(a, k[136]))
	aV = bY
	aW = fX
k:
	Fn61770(m, 18665600, aV, 256, aW)
	a = m.M
	r = 0
	*I(p.Add(a, k[136])) = r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(18701404), 4))), u(r))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(18701408), 4))), u(r))
	*I(p.Add(a, k[135])) = r
	fY = 0
	aX = *I(p.Add(a, k[137]))
	aY = *I(p.Add(a, k[138]))
	if aY == fY {
		a0 = aX
		a1 = aY
		goto l
	}
	if aX == 0 {
		a0 = aX
		a1 = aY
		goto l
	}
	aZ = 168
	bZ = 0
aq:
	fZ = 0
	f0 = *I(p.Add(a, k[138]))
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(f0+aZ)), 0, 4)))
	Fn9058(m, f1)
	a = m.M
	b0 = bZ + 1
	b1 = *I(p.Add(a, k[137]))
	if u(b0) < u(b1) {
		aZ = aZ + 192
		bZ = b0
		goto aq
	}
	f2 = *I(p.Add(a, k[138]))
	a0 = b1
	a1 = f2
l:
	Fn61770(m, 18665856, a0, 192, a1)
	a = m.M
	s = 0
	*I(p.Add(a, k[138])) = s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(18701412), 4))), u(s))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(18701416), 4))), u(s))
	*I(p.Add(a, k[137])) = s
	f3 = 0
	a2 = *I(p.Add(a, k[139]))
	a3 = *I(p.Add(a, k[140]))
	if a3 == f3 {
		a5 = a2
		a6 = a3
		goto m
	}
	if a2 == 0 {
		a5 = a2
		a6 = a3
		goto m
	}
	a4 = 168
	b2 = 0
ar:
	f4 = 0
	f5 = *I(p.Add(a, k[140]))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(f5+a4)), 0, 4)))
	Fn9058(m, f6)
	a = m.M
	b3 = b2 + 1
	b4 = *I(p.Add(a, k[139]))
	if u(b3) < u(b4) {
		a4 = a4 + 320
		b2 = b3
		goto ar
	}
	f7 = *I(p.Add(a, k[140]))
	a5 = b4
	a6 = f7
m:
	Fn61770(m, 18666112, a5, 320, a6)
	a = m.M
	t = 0
	*I(p.Add(a, k[140])) = t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18701420), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18701424), 4))), u(t))
	*I(p.Add(a, k[139])) = t
	b5 = 0
	f8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b5, i(18701436), 4)))))
	a7 = *I(p.Add(a, k[141]))
	if f8 == b5 {
		a9 = a7
		goto n
	}
	if a7 == 0 {
		a9 = a7
		goto n
	}
	a8 = 168
	b6 = 0
as:
	f9 = 0
	ga = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f9, i(18701436), 4)))))
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(ga+a8)), 0, 4)))
	Fn9058(m, gb)
	a = m.M
	b7 = b6 + 1
	b8 = *I(p.Add(a, k[141]))
	if u(b7) < u(b8) {
		a8 = a8 + 192
		b6 = b7
		goto as
	}
	a9 = b8
n:
	j = 0
	gc = 18701436
	gd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(18701436), 4)))))
	Fn61770(m, 18666368, a9, 192, gd)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(18701436), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(18701428), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(18701432), 4))), u(j))
	*I(p.Add(a, k[141])) = j
	ge = 0
	ba = *I(p.Add(a, k[142]))
	T = *I(p.Add(a, k[143]))
	if T == ge {
		bc = ba
		bd = T
		goto o
	}
	if ba == 0 {
		bc = ba
		bd = T
		goto o
	}
	b9 = T
	E = 204
	ca = 0
at:
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(b9+E+-36)), 0, 4)))
	Fn9058(m, gf)
	a = m.M
	gg = 0
	gh = *I(p.Add(a, k[144]))
	gi = *I(p.Add(a, k[143]))
	cb = -4
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(gi+E+cb)), 0, 4)))
	Fn61770(m, 18664576, gh, 4, gj)
	a = m.M
	bb = *I(p.Add(a, k[143]))
	*J(p.Add(a, base.MemoryEA(m, v(u(bb+E+cb)), 0, 8))) = 0
	cc = ca + 1
	cd = *I(p.Add(a, k[142]))
	if u(cc) < u(cd) {
		b9 = bb
		E = E + 256
		ca = cc
		goto at
	}
	bc = cd
	bd = bb
o:
	Fn61770(m, 18664576, bc, 256, bd)
	a = m.M
	V = 0
	*I(p.Add(a, k[143])) = V
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(18701384), 4))), u(V))
	*I(p.Add(a, k[142])) = V
	gk = 0
	be = *I(p.Add(a, k[144]))
	bf = *I(p.Add(a, k[145]))
	if bf == gk {
		bh = be
		bi = bf
		goto p
	}
	if be == 0 {
		bh = be
		bi = bf
		goto p
	}
	bg = 168
	ce = 0
au:
	gl = 0
	gm = *I(p.Add(a, k[145]))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(gm+bg)), 0, 4)))
	Fn9058(m, gn)
	a = m.M
	cf = ce + 1
	cg = *I(p.Add(a, k[144]))
	if u(cf) < u(cg) {
		bg = bg + 256
		ce = cf
		goto au
	}
	gp = *I(p.Add(a, k[145]))
	bh = cg
	bi = gp
p:
	Fn61770(m, 18664832, bh, 256, bi)
	a = m.M
	W = 0
	*I(p.Add(a, k[145])) = W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(18701388), 4))), u(W))
	*I(p.Add(a, k[144])) = W
	h = 18665088
	gq = 0
	gr = *I(p.Add(a, k[146]))
	ch = *I(p.Add(a, k[147]))
	if ch == gq {
		goto q
	}
	Fn9058(m, ch)
	a = m.M
	X = 1
	base.AtomicStore32_8(m, h, i(192), X)
	gs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(200), 4))), base.Ui32(X)))
	gt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(212), 4))), base.Ui32(X)))
	Y = 1344 * gr
	gu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(208), 4))), base.Ui32(Y)))
	gv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(220), 4))), base.Ui32(Y)))
	gw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(X)))
	if gw != 0 {
		goto av
	}
	gx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4))), base.Ui32(i(1))))
av:
	gy = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), base.Ui32(Y)))
	if u(Y) <= u(gy) {
		goto q
	}
	gz = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(224), 4))), u(gz))
q:
	c = 0
	*I(p.Add(a, k[147])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701392), 4))), u(c))
	*I(p.Add(a, k[146])) = c
	gA = *I(p.Add(a, k[148]))
	Fn61796(m, gA)
	a = m.M
	gB = *I(p.Add(a, k[149]))
	Fn61796(m, gB)
	a = m.M
	Fn61797(m, 18543040)
	a = m.M
	Fn61798(m, 18547316)
	a = m.M
	Fn61799(m, 18548520)
	a = m.M
	gC = *I(p.Add(a, k[150]))
	gD = *I(p.Add(a, k[151]))
	Fn61770(m, 18647936, gC, 4, gD)
	a = m.M
	*I(p.Add(a, k[150])) = c
	*I(p.Add(a, k[151])) = c
	Fn61800(m, 18565084)
	a = m.M
	Fn61801(m, 18569360)
	a = m.M
	Fn61802(m, 18570564)
	a = m.M
	Fn61803(m, 18574840)
	a = m.M
	gE = *I(p.Add(a, k[135]))
	gF = *I(p.Add(a, k[152]))
	Fn61770(m, 18649984, gE, 32, gF)
	a = m.M
	*I(p.Add(a, k[152])) = c
	gG = *I(p.Add(a, k[137]))
	gH = *I(p.Add(a, k[153]))
	Fn61770(m, 18650240, gG, 216, gH)
	a = m.M
	*I(p.Add(a, k[153])) = c
	gI = *I(p.Add(a, k[141]))
	gJ = 18695460
	gK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695460), 4)))))
	Fn61770(m, 18650496, gI, 36, gK)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695460), 4))), u(c))
	return
a:
	return
}
func Fn63922(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, h, Z, G, H, aa, ab, J, f, ac, j, ad, ae, l, af, ag i
	var n, ah, ai, o, aj, ak, q, K, r, al, am, s, an, ao, L, ap i
	var t, aq, ar, N, as, O, at, w, au, av, P, aw, Q, ax, R, d i
	var e, c, g, x, ay, y, z, S, az, aA, aB, T, A, aC, aD, V i
	var C, D, aE, aF, aG, aH, aI, aJ, E, aK, W, aL, aM, X, aN, F i
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if Y != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+28)) = h
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+32)) = Z
	if 14 < u(h) {
		goto d
	}
	G = h
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if aa == 0 {
		goto g
	}
	ab = Fn63400(m, H+36, G)
	a = m.M
	if ab == 0 {
		goto a
	}
g:
	J = 0
h:
	f = 1
	ac = *I(p.Add(a, v(u(l0))+28))
	switch ac + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	default:
		d = J
		e = f
	}
b:
	if d == 0 {
		goto a
	}
	c = d
	g = e
c:
	x = *I(p.Add(a, v(u(l0))+44))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if ay == 0 {
		goto w
	}
	y = x + 36
	z = c + 24
	S = 128
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if az != 0 {
		goto x
	}
	C = S
	D = z
e:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(z+C)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 656, 4)))
	aG = i(*B(p.Add(a, v(u(y))+12)))
	aH = *I(p.Add(a, v(u(y))+8))
	aI = Fn63386(m, 0, D, aE, x+49, aF, aG, aH)
	a = m.M
	if aI == 0 {
		goto y
	}
w:
	*B(p.Add(a, v(u(l0))+24)) = b(g)
	*I(p.Add(a, v(u(l0))+20)) = c
	aJ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+36)) = aJ
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*B(p.Add(a, v(u(l0))+26)) = b(base.B2i32(E == 13))
	aK = *I(p.Add(a, v(u(l0))+32))
	W = 1
	*I(p.Add(a, v(u(l0))+40)) = aK + W
	aL = (base.B2i32(16 < u(E)) | i(base.Ui32(i(24575))>>(uint(E&131071)%32))) & W
	*B(p.Add(a, v(u(l0))+25)) = b(aL)
	return 0
d:
	return 137
a:
	X = 1
	*I(p.Add(a, v(u(l0))+32)) = X
	aN = *I(p.Add(a, v(u(l0))+28))
	F = aN + X
	*I(p.Add(a, v(u(l0))+28)) = F
	if u(F) < 15 {
		G = F
		goto f
	}
	goto d
z:
	if K == 2 {
		goto A
	}
	R = 0
B:
	d = R
	e = q
	goto b
v:
	Q = 1
	ax = *I(p.Add(a, v(u(l0))+32))
	if ax != Q {
		goto a
	}
	c = 18700800
	g = Q
	goto c
p:
	P = 1
	aw = *I(p.Add(a, v(u(l0))+32))
	if aw != P {
		goto a
	}
	c = 18700608
	g = P
	goto c
u:
	w = *I(p.Add(a, v(u(l0))+32))
	if w == 0 {
		goto a
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(au) < u(w) {
		goto a
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	d = av + w*192 + -192
	e = f
	goto b
t:
	O = *I(p.Add(a, v(u(l0))+32))
	if O == 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O<<2+i(k[157]))), 0, 4)))
	d = at
	e = 0
	goto b
o:
	N = 1
	as = *I(p.Add(a, v(u(l0))+32))
	if as != N {
		goto a
	}
	c = 18700416
	g = N
	goto c
n:
	t = *I(p.Add(a, v(u(l0))+32))
	if t == 0 {
		goto a
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(aq) < u(t) {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	d = ar + t*320 + -320
	e = f
	goto b
s:
	L = 1
	ap = *I(p.Add(a, v(u(l0))+32))
	if ap != L {
		goto a
	}
	c = 18700992
	g = L
	goto c
r:
	s = *I(p.Add(a, v(u(l0))+32))
	if s == 0 {
		goto a
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(an) < u(s) {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	d = ao + s*192 + -192
	e = f
	goto b
q:
	r = *I(p.Add(a, v(u(l0))+32))
	if r == 0 {
		goto a
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(al) < u(r) {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	d = am + r<<8 + -256
	e = f
	goto b
m:
	q = 1
	K = *I(p.Add(a, v(u(l0))+32))
	if K != q {
		goto z
	}
	c = 18700032
	g = q
	goto c
l:
	o = *I(p.Add(a, v(u(l0))+32))
	if o == 0 {
		goto a
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(aj) < u(o) {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	d = ak + o*320 + -320
	e = f
	goto b
k:
	n = *I(p.Add(a, v(u(l0))+32))
	if n == 0 {
		goto a
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(ah) < u(n) {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	d = ai + n<<8 + -256
	e = f
	goto b
j:
	l = *I(p.Add(a, v(u(l0))+32))
	if l == 0 {
		goto a
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(af) < u(l) {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	d = ag + l<<8 + -256
	e = f
	goto b
i:
	j = *I(p.Add(a, v(u(l0))+32))
	if j == 0 {
		goto a
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(ad) < u(j) {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = ae + j<<8 + -256
	e = f
	goto b
A:
	R = 18700224
	goto B
y:
	aM = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = aM + 1
	J = c
	goto h
x:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aB = Fn27273(m)
	a = m.M
	T = *I(p.Add(a, v(u(c))+156))
	if u(aB+-1) < u(aA) {
		goto C
	}
	A = z
D:
	if T == 0 {
		C = S
		D = A
		goto e
	}
	aC = *I(p.Add(a, v(u(c))+164))
	aD = Fn27273(m)
	a = m.M
	if u(aD+-1) < u(aC) {
		goto E
	}
	V = 128
F:
	C = V
	D = A
	goto e
C:
	A = T
	goto D
E:
	V = 136
	goto F
}
func Fn64319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, ar, K, as, L, at, au, s, o, d, av, g, aw, N, t i
	var ax, O, w, P, ay, Q, az, h, aA, R, aB, S, T, aC, aD, aE i
	var V, x, y, z, W, q, A, aF, X, aG, aH, aI, aJ, e, C, aK i
	var aL, Y, Z, D, aa, aM, r, aN, ab, aO, ac, f, ad, k, ae, E i
	var af, aP, aQ, ag, F, G, aR, H, l, aS, ah, aT, aU, aV, ai, aW i
	var aj, ak, aX, al, aY, am, an, ao, aZ, a0, ap, a1, n i
	var a2, a3, a4, a5, a6 j
	_, _, _, _, _, _, _ = aw, aA, aD, aL, aN, aZ, a1
	aq = m.G0
	c = aq - 48
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ar != l1 {
		goto f
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	if a2 == a3 {
		n = 0
		goto a
	}
f:
	K = 1
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if as&3 != 2 {
		n = K
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3752, 4)))
	if L == 0 {
		n = K
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = L
	*I(p.Add(a, v(u(c))+16)) = 11576400
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+12, at, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(c))+12))
	if s != 0 {
		goto g
	}
	n = 1
a:
	m.G0 = c + 48
	return n
d:
	return 0
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	o = 0
	*I(p.Add(a, v(u(l0))+24)) = o
	d = l0 + 40
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	aw = base.B2i32(g < o)
	if g < o {
		goto h
	}
	N = g
i:
	if N == 0 {
		T = g
		goto j
	}
	t = l0 + 48
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if g < o {
		goto k
	}
	O = t
l:
	w = O
m:
	P = w + 72
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 0
	Q = w + 80
	az = *I(p.Add(a, v(u(d))+8))
	h = *I(p.Add(a, v(u(d))+4))
	aA = base.B2i32(h < 0)
	if h < 0 {
		goto n
	}
	R = t
o:
	aB = *I(p.Add(a, v(u(d))+12))
	if h < 0 {
		goto p
	}
	S = h
q:
	if Q != R+S*80 {
		w = Q
		goto m
	}
	T = h
j:
	if T < 0 {
		goto r
	}
	*I(p.Add(a, v(u(d))+4)) = 0
s:
	*I(p.Add(a, v(u(l0))+24)) = l1
	a4 = *J(p.Add(a, v(u(l1))+504))
	*J(p.Add(a, v(u(l0))+32)) = a4
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1284, 4)))
	aD = Fn64312(m, d, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(s))+1276))
	if V == 0 {
		goto t
	}
	x = l0 + 48
	y = V
u:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	q = *I(p.Add(a, v(u(l0))+44))
	if q < 0 {
		goto v
	}
	A = q
w:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if -1 < q {
		goto x
	}
	X = aF
y:
	if A != X {
		e = q
		C = W
		goto z
	}
	aG = Fn64312(m, d, A<<1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto A
	}
	aI = *I(p.Add(a, v(u(l0))+52))
	aJ = *I(p.Add(a, v(u(l0))+44))
	e = aJ
	C = aI
z:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aL = base.B2i32(e < 0)
	if e < 0 {
		goto B
	}
	Y = x
C:
	if e < 0 {
		goto D
	}
	Z = e
E:
	D = Y + Z*80
	if e < 0 {
		goto F
	}
	*I(p.Add(a, v(u(l0))+44)) = e + 1
G:
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4))) = aa
	*J(p.Add(a, v(u(D))+68)) = 0
	*B(p.Add(a, u(D))) = b(aa)
A:
	aM = *I(p.Add(a, v(u(l0))+48))
	r = *I(p.Add(a, v(u(l0))+44))
	aN = base.B2i32(r < 0)
	if r < 0 {
		goto H
	}
	ab = x
I:
	aO = *I(p.Add(a, v(u(l0))+52))
	if r < 0 {
		goto J
	}
	ac = r
K:
	f = ab + ac*80
	ad = f + -12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	ae = 64
	if u(k) < u(ae) {
		goto L
	}
	E = ae
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = E
	af = f + -80
	if k == 0 {
		ag = E
		goto N
	}
	if k == 0 {
		goto O
	}
	aP = *I(p.Add(a, v(u(z))+24))
	base.MemoryCopy(m, af, aP, k)
O:
	aQ = *I(p.Add(a, u(ad)))
	ag = aQ
N:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af+ag)), 0, 1))) = b(F)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(F)
	*I(p.Add(a, v(u(c))+36)) = F
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	G = Fn12281(m, z, c+47, c+24, 31)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	H = f + -8
	if G == 0 {
		goto P
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if l == 0 {
		goto Q
	}
	aS = *I(p.Add(a, u(G)))
	ah = Fn52206(m, l, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = l
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, ah, aS, l)
c:
	aX = i(*B(p.Add(a, v(u(c))+40)))
	if aX != 1 {
		goto R
	}
	al = 0
	*I(p.Add(a, v(u(c))+36)) = al
	*B(p.Add(a, v(u(c))+40)) = b(al)
	aY = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aY)
	a = m.M
R:
	am = *I(p.Add(a, u(y)))
	if am != 0 {
		y = am
		goto u
	}
t:
	an = 0
	ao = *I(p.Add(a, v(u(c))+12))
	if ao == an {
		goto S
	}
	aZ = Fn9550(m, ao+3128)
	a = m.M
S:
	n = an
	goto a
h:
	N = av
	goto i
k:
	O = ax
	goto l
n:
	R = az
	goto o
p:
	S = aB
	goto q
r:
	*I(p.Add(a, v(u(d))+12)) = 0
	goto s
b:
	a0 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ap == 0 {
		goto T
	}
	a1 = Fn9550(m, ap+3128)
	a = m.M
T:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto d
v:
	A = W
	goto w
x:
	X = 100
	goto y
B:
	Y = aK
	goto C
D:
	Z = C
	goto E
F:
	*I(p.Add(a, v(u(l0))+52)) = C + 1
	goto G
H:
	ab = aM
	goto I
J:
	ac = aO
	goto K
L:
	E = k
	goto M
Q:
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = ak
	goto c
P:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = aj
	goto c
e:
	aU = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if aV != 1 {
		goto U
	}
	ai = 0
	*I(p.Add(a, v(u(c))+36)) = ai
	*B(p.Add(a, v(u(c))+40)) = b(ai)
	aW = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aW)
	a = m.M
U:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
}
func Fn64518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, b, ai, Q, D, aj, ak, al, am, g, an, E, ao, e, R i
	var S, T, ap, aq, d, o, ar, q, as, r, U, s, t, G, k, at i
	var K, au, av, aw, V, W, L, X, N, Y, l, c, n, w, ax, x i
	var ay, Z, aa, y, az, O, aA, ab, z, aB, A, aC, aD, aE, aF, aG i
	var ac, ad, P, aH, aI, aJ, aK, aL, aM, aN, ae i
	var aO, aP, aQ, af j
	var ag, ah f
	_ = aH
	B = m.G0
	C = l0 + 428
	b = Fn64519(m, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aO
	Q = l0 + 448
	D = b + 8
	aj = Fn64457(m, Q, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+4)) = aj
	g = Fn64457(m, Q, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	E = l0 + 400
	*I(p.Add(a, v(u(b))+4)) = g
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	ao = *I(p.Add(a, v(u(l0))+444))
	ah = base.F32_convert_i32_u(ao + 1)
	e = *I(p.Add(a, v(u(l0))+404))
	if e == 0 {
		goto m
	}
	if base.F32_lt(base.F32_mul(ag, base.F32_convert_i32_u(e)), ah) == 0 {
		d = e
		goto n
	}
m:
	R = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	S = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ah, ag)))
	if u(S) < u(R) {
		goto o
	}
	T = S
p:
	Fn64516(m, E, T)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aq = *I(p.Add(a, v(u(l0))+404))
	d = aq
n:
	o = base.I32_popcnt(d)
	if 1 < u(o) {
		goto q
	}
	q = (d + -1) & g
e:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(as+q<<2)), 0, 4)))
	if r != 0 {
		goto r
	}
	l = o
	c = d
	n = 0
f:
	w = *I(p.Add(a, v(u(b))+4))
	if 1 < u(l) {
		goto s
	}
	x = w & (c + -1)
g:
	if n != 0 {
		goto t
	}
	ay = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, u(b))) = ay
	*I(p.Add(a, v(u(l0))+424)) = b
	Z = *I(p.Add(a, v(u(l0))+400))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+x<<2)), 0, 4))) = l0 + 424
	aa = *I(p.Add(a, u(b)))
	if aa == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if 1 < u(l) {
		goto u
	}
	O = y & (c + -1)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+O<<2)), 0, 4))) = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = b
	aD = 256
	*H(p.Add(a, u(l2))) = h(aD)
	aE = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+444)) = aE + 1
	ae = 0
v:
	return ae
a:
	ac = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto w
	}
	m.ExcPending = 1
c:
	return 0
l:
	al = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = B
	Fn64520(m, C, b, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
d:
	aF = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = B
	Fn64520(m, C, b, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
o:
	T = R
	goto p
q:
	if u(g) < u(d) {
		q = g
		goto e
	}
	ar = base.I32_rem_u_s(g, d)
	q = ar
	goto e
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if U == 0 {
		l = o
		c = d
		n = r
		goto f
	}
	s = 0
	t = r
	G = U
x:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if 1 < u(o) {
		goto y
	}
	K = k & (d + -1)
i:
	if K != q {
		N = t
		goto j
	}
	if k != g {
		V = 0
		goto z
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	av = Fn64455(m, G+8, D, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	V = base.B2i32(av == 0)
z:
	W = base.B2i32(V != s&1)
	if s&W != 0 {
		N = t
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if X != 0 {
		s = s | W
		t = L
		G = X
		goto x
	}
	N = L
j:
	Y = *I(p.Add(a, v(u(l0))+404))
	l = base.I32_popcnt(Y)
	c = Y
	n = N
	goto f
y:
	if u(k) < u(d) {
		K = k
		goto i
	}
	at = base.I32_rem_u_s(k, d)
	K = at
	goto i
s:
	if u(w) < u(c) {
		x = w
		goto g
	}
	ax = base.I32_rem_u_s(w, c)
	x = ax
	goto g
t:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(b))) = aA
	*I(p.Add(a, u(n))) = b
	ab = *I(p.Add(a, u(b)))
	if ab == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if 1 < u(l) {
		goto A
	}
	A = z & (c + -1)
k:
	if A == x {
		goto b
	}
	aC = *I(p.Add(a, u(E)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+A<<2)), 0, 4))) = b
	goto b
u:
	if u(y) < u(c) {
		O = y
		goto h
	}
	az = base.I32_rem_u_s(y, c)
	O = az
	goto h
A:
	if u(z) < u(c) {
		A = z
		goto k
	}
	aB = base.I32_rem_u_s(z, c)
	A = aB
	goto k
w:
	ad = i(af)
	m.G0 = B
	P = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 11578284
	*I(p.Add(a, u(P))) = 0
	aH = Fn9026(m, ad)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if aJ != 1 {
		goto B
	}
	aK = Fn9042(m, ad)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	Fn9043(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	ae = aM
	goto v
B:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto c
}
func Fn65482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, a0, ae, a1, af, ag, h, K, a2, L, ah, ai, aj, ak, al, am i
	var q, e, d, N, an, ao, ap, aq, ar, O, r, j, g, as, s, t i
	var P, a3, at, w, x, Q, y, a4, au, z, R, a5, a6, av, S, T i
	var aw, A, C, ax, D, k, l, n, U, ay, a7, az, V, E, aA, W i
	var a8, aB, aC, aD, aE, a9, aF, aG, ba, bb, f, aH, bc, aI, aJ, aK i
	var bd, aL, o, F, be, G, aM, aN, X, Y, Z, aO, aP, aQ, aR, aS i
	var aa, bf, aT, aU, ab, ac, ad, aV, aW, aX, aY, aZ, J, bg, c i
	if l1 == l2 {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if b == 0 {
		goto e
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if a0 != 2 {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(ae) < u(l1) {
		h = 0
		goto l
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a1+i(u(l1)>>6)&67108860)), 0, 4)))
	if af != 0 {
		goto m
	}
	ag = 0
n:
	h = ag
l:
	if u(ae) < u(l2) {
		goto b
	}
	K = 1
	if h == 0 {
		c = K
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a2+i(u(l2)>>6)&67108860)), 0, 4)))
	if L == 0 {
		c = K
		goto a
	}
	ah = L + l2&255<<1
	ai = ah + 512
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if aj == 0 {
		goto f
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if ak == 0 {
		goto f
	}
	if aj != ak {
		c = K
		goto a
	}
f:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if al == 0 {
		goto d
	}
	if L != 0 {
		goto o
	}
	am = 0
p:
	q = 0
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-512)), 0, 2))))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 0, 2))))
	N = q
q:
	an = N << 9
	ao = am + an
	ap = h + an
	if base.B2i32(e != q)&base.B2i32(d&65535 != q) != 0 {
		goto r
	}
	aq = 0
	D = ap
	k = aq
	l = ao
	n = aq
c:
	if u(e) <= u(k) {
		V = l
		E = n
		goto g
	}
	U = D
	ay = e - k
s:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if a7 != 0 {
		goto b
	}
	az = ay + -1
	if az != 0 {
		U = U + 1536
		ay = az
		goto s
	}
	V = l
	E = n
g:
	if u(d) <= u(E) {
		goto t
	}
	aA = d - E
	W = V
u:
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	if a8 != 0 {
		goto b
	}
	aB = aA + -1
	if aB != 0 {
		aA = aB
		W = W + 1536
		goto u
	}
t:
	aC = N + 1
	if aC != al {
		N = aC
		goto q
	}
d:
	return 0
b:
	return 1
a:
	return c
e:
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(aE) < u(l1) {
		f = aD
		goto h
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aF = i(u(l1) >> 8)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(a9+aF<<2)), 0, 4)))
	if aG == 0 {
		f = aD
		goto h
	}
	ba = *I(p.Add(a, v(u(b))+12))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+aF)), 0, 1))))
	f = aG + l1&255*bb<<1
h:
	aH = 1
	if u(aE) < u(l2) {
		c = aH
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aI = i(u(l2) >> 8)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bc+aI<<2)), 0, 4)))
	if aJ == 0 {
		c = aH
		goto a
	}
	aK = 1
	if f == 0 {
		c = aK
		goto a
	}
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	aL = *I(p.Add(a, v(u(b))+12))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+aI)), 0, 1))))
	F = aJ + l2&255*o<<1
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if bd != be {
		c = aK
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+i(u(l1)>>8))), 0, 1))))
	if u(G) <= u(o) {
		goto v
	}
	aM = 1
	aN = o << (uint(aM) % 32)
	X = 0
	if aN == X {
		aa = X
		goto i
	}
	Y = f
	Z = F
	aO = aN
w:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aP != aQ {
		goto x
	}
	aR = 1
	aS = aO + -1
	if aS != 0 {
		Y = Y + aR
		Z = Z + aR
		aO = aS
		goto w
	}
	aa = X
i:
	if aa != 0 {
		c = aM
		goto a
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+o<<1)), 0, 2))))
	return bf
m:
	ag = af + l1&255<<1 + 512
	goto n
o:
	am = ai
	goto p
r:
	ar = 0
	O = ap
	r = ar
	j = ao
	g = ar
y:
	as = r + 1
	if u(e) < u(as) {
		goto z
	}
	s = e
A:
	t = O
	P = r
B:
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if a3 != 0 {
		w = t
		x = P
		goto C
	}
	at = P + 1
	if s != at {
		t = t + 1536
		P = at
		goto B
	}
	w = O + r*-1536 + s*1536
	x = s
C:
	if x == e {
		V = j
		E = g
		goto g
	}
	if u(d) <= u(g) {
		z = j
		R = g
		goto D
	}
	Q = g
	y = j
E:
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if a4 == 0 {
		goto F
	}
	z = y
	R = Q
D:
	if R == d {
		ax = z
		goto j
	}
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	if a5 != a6 {
		goto b
	}
	av = 1536
	S = z + av
	T = w + av
	aw = 1
	A = R + aw
	C = x + aw
	if u(e) <= u(C) {
		D = T
		k = C
		l = S
		n = A
		goto c
	}
	if u(A) < u(d) {
		O = T
		r = C
		j = S
		g = A
		goto y
	}
	D = T
	k = C
	l = S
	n = A
	goto c
G:
	D = w
	k = x
	l = ax
	n = d
	goto c
z:
	s = as
	goto A
j:
	goto G
H:
	ax = j + d*1536 + g*-1536
	goto j
F:
	au = Q + 1
	if d != au {
		Q = au
		y = y + 1536
		goto E
	}
	goto H
v:
	aT = 1
	aU = G << (uint(aT) % 32)
	ab = 0
	if aU == ab {
		J = ab
		goto k
	}
	ac = f
	ad = F
	aV = aU
I:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aW != aX {
		goto J
	}
	aY = 1
	aZ = aV + -1
	if aZ != 0 {
		ac = ac + aY
		ad = ad + aY
		aV = aZ
		goto I
	}
	J = ab
k:
	if u(G) < u(o) {
		goto K
	}
	return J
x:
	aa = aP - aQ
	goto i
J:
	J = aW - aX
	goto k
K:
	if J != 0 {
		c = aT
		goto a
	}
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+G<<1)), 0, 2))))
	c = bg
	goto a
}
func Fn65795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var g, bH, f, G, ap, aq, ar, H, as, at, J, bI, h, d, au, K i
	var av, L, bJ, aw, bK, ax, ay, az, N, O, bL, P, Q, aA, aB, t i
	var aC, aD, aE, aF, R, aG, S, bM, aH, bN, aI, aJ, aK, T, U, bO i
	var V, W, aL, aM, w, aN, A, k, bP, bQ, bR, q, bS, aO, C, bT i
	var X, Y, aP, aQ, bU, aR, bV, aS, aT, aU, aV, aW, bW, e, l, n i
	var aX, aY, aZ, Z, a0, aa, ab, ac, a1, ad, a2, a3, a4, ae, a5, bX i
	var a6, a7, a8, af, j, r, s, ag, a9, ba, ah, ai, bb, bc, bY, bZ i
	var bd, be, bf, bg, x, b0, bh, bi, aj, D, bj, ak, al, am, o, b1 i
	var bk, bl, an, bm, ao, b2, b3, bn, bo, bp, bq, E, br, b4, b5, bs i
	var bt, bu, bv, bw, F, bx, b6, b7, y, by, bz, bA, bB, bC, b8, b9 i
	var z, bD, bE, bF, bG, c i
	_ = b0
	g = 0
	bH = m.G0
	f = bH - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l4
	G = (g - l7) & 3
	ap = l8 - G
	if u(l8) < u(ap) {
		goto l
	}
	aq = ap
m:
	if 6916 <= u(aq) {
		goto n
	}
	c = -66
a:
	m.G0 = f + 16
	return c
n:
	if l1 == 0 {
		c = g
		goto a
	}
	if l3 == 0 {
		c = g
		goto a
	}
	if u(l3) <= 131072 {
		goto o
	}
	c = -72
	goto a
l:
	aq = g
	goto m
o:
	if !(u(l5) <= 12) {
		c = -44
		goto a
	}
	if !(u(l4) <= 255) {
		c = -46
		goto a
	}
	if l4 != 0 {
		H = l4
		goto p
	}
	ar = 255
	*I(p.Add(a, v(u(f))+12)) = ar
	H = ar
p:
	as = l0 + l1
	at = 0
	J = base.B2i32(l10 == at) | base.B2i32(l11&4 == at)
	if J != 0 {
		goto q
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	if bI == 2 {
		goto b
	}
q:
	h = l7 + G
	if u(l8) < u(G) {
		goto r
	}
	d = h
s:
	if u(l3) < 40960 {
		goto c
	}
	if l11&8 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(f))+8)) = H
	au = f + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	av = K<<2 + 4
	if av == 0 {
		goto t
	}
	base.MemoryFill(m, d, i(0), av)
t:
	L = l2
u:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	aw = d + bJ<<2
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = 1
	*I(p.Add(a, u(aw))) = bK + ax
	ay = L + ax
	if u(ay) < u(l2+4096) {
		L = ay
		goto u
	}
	az = K + 1
	N = d + K<<2
v:
	O = az + -1
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bL == 0 {
		az = O
		N = N + -4
		goto v
	}
	*I(p.Add(a, u(au))) = O
	P = d
	Q = 0
	aA = -1
w:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if u(Q) < u(aB) {
		goto x
	}
	t = Q
y:
	aC = aA + 1
	if O != aC {
		P = P + 4
		Q = t
		aA = aC
		goto w
	}
	if u(t) <= 4294967176 {
		goto z
	}
	c = t
	goto a
b:
	bC = as - l0
	if l6 != 0 {
		goto A
	}
	b8 = Fn65791(m, l0, bC, l2, l3, l9)
	a = m.M
	z = b8
B:
	if 4294967176 < u(z) {
		bF = z
		goto d
	}
	if z != 0 {
		goto C
	}
	bG = 0
D:
	c = bG
	goto a
r:
	d = 0
	goto s
c:
	A = f + 12
	k = d + 2052
	if k&3 == 0 {
		goto E
	}
	q = -1
e:
	if u(q) <= 4294967176 {
		goto F
	}
	c = q
	goto a
z:
	*I(p.Add(a, v(u(f))+4)) = H
	aD = 4
	aE = f + aD
	aF = l2 + l3
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = R<<2 + aD
	if aG == 0 {
		goto G
	}
	base.MemoryFill(m, d, i(0), aG)
G:
	S = aF + -4096
H:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	aH = d + bM<<2
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = 1
	*I(p.Add(a, u(aH))) = bN + aI
	aJ = S + aI
	if u(aJ) < u(aF+0) {
		S = aJ
		goto H
	}
	aK = R + 1
	T = d + R<<2
I:
	U = aK + -1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bO == 0 {
		aK = U
		T = T + -4
		goto I
	}
	*I(p.Add(a, u(aE))) = U
	V = d
	W = 0
	aL = -1
J:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if u(W) < u(aM) {
		goto K
	}
	w = W
L:
	aN = aL + 1
	if U != aN {
		V = V + 4
		W = w
		aL = aN
		goto J
	}
	if u(w) <= 4294967176 {
		goto M
	}
	c = w
	goto a
x:
	t = aB
	goto y
M:
	if u(w+t) < 69 {
		c = g
		goto a
	}
	goto c
K:
	w = aM
	goto L
F:
	if q != l3 {
		goto N
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(bS)
	c = 1
	goto a
E:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if !(254 < u(bP)) {
		bQ = Fn65810(m, d, A, l2, l3, 1, k)
		a = m.M
		q = bQ
		goto e
	}
	*I(p.Add(a, u(A))) = 255
	bR = Fn65809(m, d, A, l2, l3, k, 4096)
	a = m.M
	q = bR
	goto e
N:
	if u(q) <= u(i(u(l3)>>7)+4) {
		c = g
		goto a
	}
	if l10 == 0 {
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	if aO != 1 {
		goto O
	}
	C = *I(p.Add(a, v(u(f))+12))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 1, 1))))
	if u(bT) < u(C) {
		aV = 0
		goto P
	}
	X = l9 + 4
	Y = h
	aP = 0
	aQ = C + 1
Q:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aR = 0
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aS = aP | base.B2i32(bU != aR)&base.B2i32(bV == aR)
	aT = 4
	aU = aQ + -1
	if aU != 0 {
		X = X + aT
		Y = Y + aT
		aP = aS
		aQ = aU
		goto Q
	}
	aV = base.B2i32(aS == 0)
P:
	if aV != 0 {
		goto R
	}
	*I(p.Add(a, u(l10))) = 0
	e = C
g:
	l = d + 1024
	if l5 != 0 {
		goto S
	}
	n = 11
T:
	aX = 4864
	if l11&2 != 0 {
		goto U
	}
	aY = 32 - base.I32_clz(l3)
	aZ = 33 - base.I32_clz(e)
	if u(aY) < u(aZ) {
		goto V
	}
	Z = aZ
W:
	a0 = 30 - base.I32_clz(l3+-1)
	if n != 0 {
		goto X
	}
	aa = 11
Y:
	if u(a0) < u(aa) {
		goto Z
	}
	ab = aa
aa:
	if u(ab) < u(Z) {
		goto ab
	}
	ac = ab
ac:
	a1 = 5
	if u(a1) < u(ac) {
		goto ad
	}
	ad = a1
ae:
	a2 = 12
	if u(ad) < u(a2) {
		goto af
	}
	a3 = a2
ag:
	al = a3
h:
	am = Fn65788(m, l, h, e, al, k, 4864)
	a = m.M
	if u(am) <= 4294967176 {
		goto ah
	}
	c = am
	goto a
f:
	bW = *I(p.Add(a, v(u(f))+12))
	e = bW
	goto g
O:
	aW = 0
	if J|base.B2i32(aO == aW) == aW {
		goto b
	}
	goto f
R:
	if J == 0 {
		goto b
	}
	e = C
	goto g
ah:
	o = Fn65786(m, l0, l1, l, e, am, k, 748)
	a = m.M
	if u(o) <= 4294967176 {
		goto ai
	}
	c = o
	goto a
S:
	n = l5
	goto T
U:
	if e != -1 {
		goto aj
	}
	a8 = 0
ak:
	af = 32 - base.I32_clz(a8)
	if u(af) <= u(n) {
		goto al
	}
	al = n
	goto h
V:
	Z = aY
	goto W
X:
	aa = n
	goto Y
Z:
	ab = a0
	goto aa
ab:
	ac = Z
	goto ac
ad:
	ad = ac
	goto ae
af:
	a3 = ad
	goto ag
aj:
	a4 = 0
	ae = h
	a5 = e + 1
am:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a6 = a4 + base.B2i32(bX != 0)
	a7 = a5 + -1
	if a7 != 0 {
		a4 = a6
		ae = ae + 4
		a5 = a7
		goto am
	}
	a8 = a6
	goto ak
al:
	j = -2
	r = af
	s = n
an:
	ag = Fn65788(m, l, h, e, r, k, aX)
	a = m.M
	if 4294967176 < u(ag) {
		aj = j
		D = s
		goto i
	}
	if u(r) <= u(af) {
		goto ao
	}
	if u(ag) < u(r) {
		ak = s
		goto j
	}
ao:
	a9 = Fn65786(m, d+2800, 4116, l, e, ag, k, aX)
	a = m.M
	if 4294967176 < u(a9) {
		aj = j
		D = s
		goto i
	}
	ba = 0
	if e < ba {
		bg = ba
		goto ap
	}
	ah = h
	ai = d + 1028
	bb = 0
	bc = e + 1
aq:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bd = bY*bZ + bb
	be = 4
	bf = bc + -1
	if bf != 0 {
		ah = ah + be
		ai = ai + be
		bb = bd
		bc = bf
		goto aq
	}
	bg = i(u(bd) >> 3)
ap:
	x = bg + a9
	if u(j+1) < u(x) {
		ak = s
		goto j
	}
	b0 = base.B2i32(u(x) < u(j))
	if u(x) < u(j) {
		goto ar
	}
	bh = s
as:
	if u(x) < u(j) {
		goto at
	}
	bi = j
au:
	aj = bi
	D = bh
i:
	bj = r + 1
	if u(bj) <= u(n) {
		j = aj
		r = bj
		s = D
		goto an
	}
	ak = D
j:
	al = ak
	goto h
ar:
	bh = r
	goto as
at:
	bi = x
	goto au
ai:
	if l10 == 0 {
		goto av
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	if b1 != 0 {
		goto aw
	}
	bw = o + 12
ax:
	if u(l3) <= u(bw) {
		c = g
		goto a
	}
	*I(p.Add(a, u(l10))) = 0
ay:
	F = l0 + o
	if l9 == 0 {
		goto az
	}
	base.MemoryCopy(m, l9, l, i(1028))
az:
	bx = as - F
	if l6 != 0 {
		goto aA
	}
	b6 = Fn65791(m, F, bx, l2, l3, l)
	a = m.M
	y = b6
aB:
	if 4294967176 < u(y) {
		bA = y
		goto k
	}
	if y != 0 {
		goto aC
	}
	bB = 0
aD:
	c = bB
	goto a
av:
	if u(l3) <= u(o+12) {
		c = g
		goto a
	}
	goto ay
aw:
	bk = 0
	if e < bk {
		goto b
	}
	bl = bk
	an = h
	bm = e + 1
	ao = l9 + 4
aE:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bn = b2*b3 + bl
	bo = 4
	bp = bm + -1
	if bp != 0 {
		bl = bn
		an = an + bo
		bm = bp
		ao = ao + bo
		goto aE
	}
	bq = e + 1
	E = h
	br = 0
aF:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+1028)), 0, 1))))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bs = b4*b5 + br
	bt = bq + -1
	if bt != 0 {
		bq = bt
		E = E + 4
		br = bs
		goto aF
	}
	bu = o + 12
	if u(l3) <= u(bu) {
		goto b
	}
	bv = 3
	if u(i(u(bn)>>(uint(bv)%32))) <= u(i(u(bs)>>(uint(bv)%32))+o) {
		goto b
	}
	bw = bu
	goto ax
aA:
	b7 = Fn65792(m, F, bx, l2, l3, l)
	a = m.M
	y = b7
	goto aB
k:
	bB = bA
	goto aD
aC:
	by = F + y - l0
	if u(by) < u(l3+-1) {
		goto aG
	}
	bz = 0
aH:
	bA = bz
	goto k
aG:
	bz = by
	goto aH
A:
	b9 = Fn65792(m, l0, bC, l2, l3, l9)
	a = m.M
	z = b9
	goto B
d:
	bG = bF
	goto D
C:
	bD = l0 + z - l0
	if u(bD) < u(l3+-1) {
		goto aI
	}
	bE = 0
aJ:
	bF = bE
	goto d
aI:
	bE = bD
	goto aJ
}
func Fn65845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, ai, aj, ak, al, U, bk, am, an, bl, V, W, ao, bm, ap i
	var bn, aq, ar, K, X, as, bo, d, at, g, au, bp, av, bq, aw, ax i
	var ay, az, aA, aB, aC, h, k, L, Y, br, bs, aD, aE, N, aF, Z i
	var aG, aH, aI, l, D, bt, bu, aJ, n, aa, bv, bw, aK, o, q, O i
	var aL, e, r, bx, by, aM, aN, ab, aO, ac, bz, aP, aQ, aR, aS, bA i
	var c, ad, E, P, ae, bB, F, aT, Q, aU, aV, aW, s, aX, aY, aZ i
	var a0, a1, G, t, bC, bD, a2, af, w, bE, bF, a3, f, R, a4, a5 i
	var a6, a7, a8, x, a9, ba, bb, bc, bd, J, y, bG, bH, be, ag, z i
	var bI, bJ, bf, ah, bg, S, A, bh, bi, T, bj i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - C
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	aj = i(1) << (uint(ai) % 32)
	ak = b - aj
	if u(b) < u(ak) {
		goto l
	}
	al = ak
m:
	U = *I(p.Add(a, v(u(l0))+16))
	bk = *I(p.Add(a, v(u(l0))+184))
	am = i(1) << (uint(bk) % 32)
	if u(am) < u(b-U) {
		goto n
	}
	an = U
o:
	bl = *I(p.Add(a, v(u(l0))+24))
	if bl != 0 {
		goto p
	}
	V = an
q:
	W = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(W) {
		goto r
	}
	ao = b
s:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	ap = 32 - bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aq = i(1) << (uint(bn) % 32)
	ar = *I(p.Add(a, v(u(l0))+12))
	K = C + ar
	X = -1
	as = *I(p.Add(a, v(u(l0))+92))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	d = *I(p.Add(a, v(u(l0))+180))
	at = *I(p.Add(a, v(u(l0))+100))
	g = W
t:
	if ao == g {
		goto u
	}
	au = 2
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(C+g)), 0, 4)))
	av = as + i(u(bp*-1640531535)>>(uint(ap)%32))<<(uint(au)%32)
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+g&i(j(X<<(uint(ai)%32))^j(X))<<(uint(au)%32))), 0, 4))) = bq
	*I(p.Add(a, u(av))) = g
	if bo == 0 {
		g = g + 1
		goto t
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = b
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = aw * -1640531535
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(ax)>>(uint(ap)%32))<<2)), 0, 4)))
	if u(ay) < u(V) {
		e = 3
		r = aq
		goto a
	}
	az = -3
	aA = 4
	aB = 3
	aC = l2 + az
	h = ay
	k = aB
	L = aq
v:
	Y = C + h
	br = *I(p.Add(a, base.MemoryEA(m, v(u(Y+k+-3)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1+az+k)), 0, 4)))
	if br != bs {
		q = k
		goto c
	}
	if u(l1) < u(aC) {
		goto w
	}
	l = l1
	D = Y
x:
	if u(l2+-1) <= u(l) {
		n = l
		aa = D
		goto d
	}
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if bt != bu {
		n = l
		aa = D
		goto d
	}
	aJ = 2
	n = l + aJ
	aa = D + aJ
d:
	if u(l2) <= u(n) {
		aK = n
		goto y
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aK = n + base.B2i32(bv == bw)
y:
	o = aK - l1
e:
	if u(o) <= u(k) {
		q = k
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + aB - h
	if l1+o != l2 {
		q = o
		goto c
	}
	e = o
	r = L
a:
	if r == 0 {
		T = e
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(bx+i(u(ax)>>(uint(32-by)%32))<<2)), 0, 4)))
	aN = *I(p.Add(a, v(u(d))+12))
	if u(aM) < u(aN) {
		T = e
		goto b
	}
	ab = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, v(u(d))+4))
	ac = ab - aO
	bz = *I(p.Add(a, v(u(d))+188))
	aP = i(1) << (uint(bz) % 32)
	aQ = ac - aP
	if u(ac) < u(aQ) {
		goto z
	}
	aR = aQ
A:
	aS = -1
	bA = *I(p.Add(a, v(u(d))+100))
	c = l1 + 4
	ad = r + aS
	E = aM
	P = e
B:
	ae = aO + E
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if bB != aw {
		A = P
		goto f
	}
	F = ae + 4
	aT = c + (ab - F)
	if u(aT) < u(l2) {
		goto C
	}
	Q = l2
D:
	aU = Q + -3
	if u(aU) <= u(c) {
		G = F
		t = c
		goto g
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aV != aW {
		goto E
	}
	bj = 8
	s = 0
F:
	aX = l1 + bj + s
	if u(aU) <= u(aX) {
		goto G
	}
	aY = s + 4
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ae+bj+s)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if aZ == a0 {
		s = aY
		goto F
	}
	f = i(u(base.I32_ctz(a0^aZ))>>3) + aY
h:
	if F+f != ab {
		bg = f
		goto H
	}
	R = c + f
	a4 = l2 + -3
	if u(R) < u(a4) {
		goto I
	}
	J = K
	y = R
J:
	if u(l2+-1) <= u(y) {
		ag = J
		z = y
		goto i
	}
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bG != bH {
		ag = J
		z = y
		goto i
	}
	be = 2
	ag = J + be
	z = y + be
i:
	if u(l2) <= u(z) {
		bf = z
		goto K
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bf = z + base.B2i32(bI == bJ)
K:
	ah = bf - R
j:
	bg = ah + f
H:
	S = bg + 4
	if u(S) <= u(P) {
		A = P
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + ac + 3 - (ar + E)
	if l1+S == l2 {
		bi = S
		goto L
	}
	A = S
f:
	if u(E) <= u(aR) {
		T = A
		goto b
	}
	if ad == 0 {
		T = A
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bA+E&i(j(aP)+j(aS))<<2)), 0, 4)))
	if u(aN) <= u(bh) {
		ad = ad + -1
		E = bh
		P = A
		goto B
	}
	bi = A
L:
	return bi
l:
	al = 0
	goto m
n:
	an = b - am
	goto o
p:
	V = U
	goto q
r:
	ao = W
	goto s
M:
	e = q
	r = O
	goto a
c:
	if u(h) <= u(al) {
		e = q
		r = L
		goto a
	}
	O = L + -1
	if O == 0 {
		e = q
		r = O
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(at+h&i(j(aj)+j(X))<<2)), 0, 4)))
	if u(V) <= u(aL) {
		h = aL
		k = q
		L = O
		goto v
	}
	goto M
w:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aE = *I(p.Add(a, u(l1)))
	if aD != aE {
		goto N
	}
	N = 0
O:
	aF = C + aA + h + N
	Z = l1 + aA + N
	if u(aC) <= u(Z) {
		l = Z
		D = aF
		goto x
	}
	aG = N + 4
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aH == aI {
		N = aG
		goto O
	}
	o = i(u(base.I32_ctz(aI^aH))>>3) + aG
	goto e
N:
	o = i(u(base.I32_ctz(aE^aD)) >> 3)
	goto e
b:
	return T
z:
	aR = 0
	goto A
E:
	f = i(u(base.I32_ctz(aW^aV)) >> 3)
	goto h
g:
	if u(Q+-1) <= u(t) {
		af = G
		w = t
		goto k
	}
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if bC != bD {
		af = G
		w = t
		goto k
	}
	a2 = 2
	af = G + a2
	w = t + a2
k:
	if u(Q) <= u(w) {
		a3 = w
		goto P
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	a3 = w + base.B2i32(bE == bF)
P:
	f = a3 - c
	goto h
C:
	Q = aT
	goto D
G:
	a1 = 4
	G = F + s + a1
	t = c + s + a1
	goto g
Q:
	ah = i(u(base.I32_ctz(a6^a5)) >> 3)
	goto j
I:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if a5 != a6 {
		goto Q
	}
	a7 = 4
	a8 = c + f
	x = 0
R:
	a9 = a8 + a7 + x
	if u(a4) <= u(a9) {
		goto S
	}
	ba = x + 4
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(K+a7+x)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if bb == bc {
		x = ba
		goto R
	}
	ah = i(u(base.I32_ctz(bc^bb))>>3) + ba
	goto j
S:
	bd = 4
	J = K + x + bd
	y = a8 + x + bd
	goto J
}
func Fn66196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var h, n, y, ac, ad, F, ae, af, ag, G, z, d, K, L, A, o i
	var ah, ai, C, D, N, aj, ak, al, am, O, P, Q, R, an, ao, ap i
	var aq, ar, T, V, W, as, X, Y, at i
	var E, au, q, av, r, aw, s, ax, t, ay, w, az, x, aA, k, aB j
	var l, Z, e, f, aa, c, ab, g j
	_ = ao
	h = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 10, 2))))
	y = n & 48
	if y != 32 {
		goto g
	}
	ac = Fn66163(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	return ac
g:
	F = base.I32_wrap_i64(l3)
	if F&7 == 0 {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return af
	}
c:
	return 0
h:
	E = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if E <= -1 {
		goto i
	}
	c = E
	L = l1 + 1
j:
	A = n & 1536
	o = n & 448
	if o != 192 {
		goto k
	}
	if A != 512 {
		g = c
		goto b
	}
	ab = 1
	g = j(v(c)>>(uint(ab)%64)) ^ (0 - c&ab)
b:
	if y == 48 {
		goto l
	}
	if y != 16 {
		goto e
	}
	Q = *I(p.Add(a, v(u(h))+4))
	R = l0 + i(u(Q)>>3)&536870908
	an = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = i(j(i(1)<<(uint(Q)%32)) | j(an))
e:
	if o != 192 {
		goto m
	}
	aq = *I(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 8))) = g
f:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if V == 0 {
		goto n
	}
	W = l0 + V
	as = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = as | base.I32_wrap_i64(l5)
n:
	return L
o:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if X == 0 {
		goto p
	}
	Y = l0 + X
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(Y))) = at | base.I32_wrap_i64(l5)
p:
	return 0
i:
	au = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	q = au<<7 | 127
	if q <= -1 {
		goto q
	}
	K = l1 + 2
	aa = q
r:
	c = aa & E
	L = K
	goto j
q:
	av = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	r = av<<14 | 16383
	if r <= -1 {
		goto s
	}
	d = l1 + 3
	e = q
	f = r
a:
	K = d
	aa = e & f
	goto r
s:
	aw = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	s = (aw<<21 | 2097151) & q
	if !(s <= -1) {
		d = l1 + 4
		e = s
		f = r
		goto a
	}
	ax = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	t = (ax<<28 | 268435455) & r
	if !(t <= -1) {
		d = l1 + 5
		e = s
		f = t
		goto a
	}
	ay = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	w = (ay<<35 | 34359738367) & s
	if !(w <= -1) {
		d = l1 + 6
		e = w
		f = t
		goto a
	}
	az = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	x = (az<<42 | 4398046511103) & t
	if !(x <= -1) {
		d = l1 + 7
		e = w
		f = x
		goto a
	}
	aA = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	k = (aA<<49 | 562949953421311) & w
	if !(k <= -1) {
		d = l1 + 8
		e = k
		f = x
		goto a
	}
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	l = (aB<<56 | 72057594037927935) & x
	if !(l <= -1) {
		d = l1 + 9
		e = k
		f = l
		goto a
	}
	G = l1 + 10
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if z == 1 {
		d = G
		e = k
		f = l
		goto a
	}
	if z < 0 {
		goto o
	}
	if z&1 != 0 {
		goto t
	}
	Z = l & 9223372036854775807
u:
	d = G
	e = k
	f = Z
	goto a
t:
	Z = l
	goto u
k:
	if o != 128 {
		g = c
		goto b
	}
	if n&1024 == 0 {
		goto v
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	ai = i(*H(p.Add(a, v(u(h))+8)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ah+l4+ai<<3)), 0, 4)))
	D = base.I32_wrap_i64(c)
	if A != 1536 {
		goto w
	}
	N = base.I32_extend16_s(C)
	if D < N {
		goto d
	}
	if N+i(u(C)>>16) <= D {
		goto d
	}
	g = c
	goto b
v:
	if A != 512 {
		g = c
		goto b
	}
	O = base.I32_wrap_i64(c)
	P = 1
	g = base.I64_extend_i32_s(i(u(O)>>(uint(P)%32)) ^ (0 - O&P))
	goto b
d:
	al = Fn66149(m, l0, l1, l3, l4, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	return al
w:
	aj = m.T0[C].(func(*base.Module, i) i)(m, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		g = c
		goto b
	}
	goto d
l:
	ao = Fn66152(m, l4, h, i(u(F)>>3), l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	goto e
m:
	ar = *I(p.Add(a, u(h)))
	T = l0 + ar
	if o == 128 {
		*U(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = u(g)
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(base.B2i32(g != 0))
	goto f
}
func Fn66204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var h, n, y, ad, ae, F, af, ag, ah, G, z, d, K, L, A, o i
	var ai, aj, C, D, N, ak, al, am, an, O, P, Q, R, ao, ap, aq i
	var T, ar, as, at, V, W, X, au, Y, Z, av i
	var E, aw, q, ax, r, ay, s, az, t, aA, w, aB, x, aC, k, aD j
	var l, aa, e, f, ab, c, ac, g j
	_ = ap
	h = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 10, 2))))
	y = n & 48
	if y != 32 {
		goto g
	}
	ad = Fn66163(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	return ad
g:
	F = base.I32_wrap_i64(l3)
	if F&7 == 0 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return ag
	}
c:
	return 0
h:
	E = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if E <= -1 {
		goto i
	}
	c = E
	L = l1 + 1
j:
	A = n & 1536
	o = n & 448
	if o != 192 {
		goto k
	}
	if A != 512 {
		g = c
		goto b
	}
	ac = 1
	g = j(v(c)>>(uint(ac)%64)) ^ (0 - c&ac)
b:
	if y == 48 {
		goto l
	}
	if y != 16 {
		goto e
	}
	Q = *I(p.Add(a, v(u(h))+4))
	R = l0 + i(u(Q)>>3)&536870908
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = i(j(i(1)<<(uint(Q)%32)) | j(ao))
e:
	T = Fn66153(m, l0, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if o != 192 {
		goto m
	}
	as = *I(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T+as)), 0, 8))) = g
f:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if W == 0 {
		goto n
	}
	X = l0 + W
	au = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = au | base.I32_wrap_i64(l5)
n:
	return L
o:
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if Y == 0 {
		goto p
	}
	Z = l0 + Y
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = av | base.I32_wrap_i64(l5)
p:
	return 0
i:
	aw = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	q = aw<<7 | 127
	if q <= -1 {
		goto q
	}
	K = l1 + 2
	ab = q
r:
	c = ab & E
	L = K
	goto j
q:
	ax = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	r = ax<<14 | 16383
	if r <= -1 {
		goto s
	}
	d = l1 + 3
	e = q
	f = r
a:
	K = d
	ab = e & f
	goto r
s:
	ay = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	s = (ay<<21 | 2097151) & q
	if !(s <= -1) {
		d = l1 + 4
		e = s
		f = r
		goto a
	}
	az = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	t = (az<<28 | 268435455) & r
	if !(t <= -1) {
		d = l1 + 5
		e = s
		f = t
		goto a
	}
	aA = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	w = (aA<<35 | 34359738367) & s
	if !(w <= -1) {
		d = l1 + 6
		e = w
		f = t
		goto a
	}
	aB = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	x = (aB<<42 | 4398046511103) & t
	if !(x <= -1) {
		d = l1 + 7
		e = w
		f = x
		goto a
	}
	aC = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	k = (aC<<49 | 562949953421311) & w
	if !(k <= -1) {
		d = l1 + 8
		e = k
		f = x
		goto a
	}
	aD = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	l = (aD<<56 | 72057594037927935) & x
	if !(l <= -1) {
		d = l1 + 9
		e = k
		f = l
		goto a
	}
	G = l1 + 10
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if z == 1 {
		d = G
		e = k
		f = l
		goto a
	}
	if z < 0 {
		goto o
	}
	if z&1 != 0 {
		goto t
	}
	aa = l & 9223372036854775807
u:
	d = G
	e = k
	f = aa
	goto a
t:
	aa = l
	goto u
k:
	if o != 128 {
		g = c
		goto b
	}
	if n&1024 == 0 {
		goto v
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	aj = i(*H(p.Add(a, v(u(h))+8)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ai+l4+aj<<3)), 0, 4)))
	D = base.I32_wrap_i64(c)
	if A != 1536 {
		goto w
	}
	N = base.I32_extend16_s(C)
	if D < N {
		goto d
	}
	if N+i(u(C)>>16) <= D {
		goto d
	}
	g = c
	goto b
v:
	if A != 512 {
		g = c
		goto b
	}
	O = base.I32_wrap_i64(c)
	P = 1
	g = base.I64_extend_i32_s(i(u(O)>>(uint(P)%32)) ^ (0 - O&P))
	goto b
d:
	am = Fn66149(m, l0, l1, l3, l4, l5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	return am
w:
	ak = m.T0[C].(func(*base.Module, i) i)(m, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		g = c
		goto b
	}
	goto d
l:
	ap = Fn66152(m, l4, h, i(u(F)>>3), l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto e
m:
	at = *I(p.Add(a, u(h)))
	V = T + at
	if o == 128 {
		*U(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = u(g)
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(base.B2i32(g != 0))
	goto f
}
