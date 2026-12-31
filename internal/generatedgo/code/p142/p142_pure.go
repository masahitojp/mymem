package p142

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p141"
	"sync/atomic"
	p "unsafe"
)

func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, aB, c, aC, o, aa, aD, aE, ab, aF, aG, aH, aI, aJ, ac, aK i
	var aL, aM, y, aN, aO, z, aP, aQ, aR, A, aS, ad, aT, aU, aV, aW i
	var aX, ae, aY, aZ, a0, a1, a2, a3, af, a4, a5, g, a6, a7, a8, ag i
	var a9, ah, ai, ba, q, aj, ak, bb, al, am, an, ao, s, bc, bd, ap i
	var be, aq, h, C, bf, bg, D, bh, E, bi, bj, F, G, bk, bl, H i
	var bm, ar, j, k, d, bn, bo, bp, J, bq, r, br, bs, as, bt, K i
	var at, L, au, e, N, O, l, P, av, aw, t, Q, n, R, S, T i
	var U, V, W, X, ax, ay, bu, bv, bw, bx, by, az, bz, w, bA, aA i
	var Y, Z, x i
	f = l1
	aB = m.G0
	c = aB - 528
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aC != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2352, 4)))
	if u(l3) < u(o) {
		goto s
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2364, 4)))
	if u(aa+o) <= u(l3) {
		goto t
	}
s:
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 532120, 301, 142720)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ab = 0
	Fn863(m, l0, 80, 271, ab, ab)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	x = -1
d:
	m.G0 = c + 528
	return x
t:
	aG = *I(p.Add(a, v(u(l0))+164))
	if aG != 4 {
		ac = aa
		goto u
	}
	aH = Fn623(m, l0, l3, 0, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(l0))+2364))
	ac = aJ
u:
	*I(p.Add(a, v(u(l0))+2352)) = 0
	if ac != 0 {
		goto g
	}
	aK = *I(p.Add(a, v(u(l0))+2280))
	if aK != -1 {
		goto v
	}
	aL = *I(p.Add(a, v(u(l0))+2108))
	if aL < 1 {
		goto g
	}
v:
	Fn860(m, l0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	y = 0
	if l0 == y {
		z = y
		goto h
	}
	aN = *I(p.Add(a, u(l0)))
	if aN != 0 {
		z = y
		goto h
	}
	aO = *I(p.Add(a, v(u(l0))+124))
	z = aO
h:
	if z == 0 {
		goto e
	}
	aP = *I(p.Add(a, v(u(l0))+132))
	if aP != 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(l0))+164))
	if aQ == 6 {
		goto e
	}
	aR = *I(p.Add(a, v(u(l0))+56))
	A = m.T0[aR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if A < 0 {
		x = A
		goto d
	}
	if A == 0 {
		goto b
	}
e:
	ad = *I(p.Add(a, v(u(l0))+2364))
	if ad == 0 {
		g = o
		goto i
	}
	if u(l3) < u(ad) {
		goto j
	}
	aT = i(*B(p.Add(a, v(u(l0))+1992)))
	if aT&2 != 0 {
		goto w
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2372, 4)))
	if aU != l2 {
		goto j
	}
w:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2368, 1))))
	if aV == f {
		goto x
	}
j:
	Fn2571(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn2573(m, 532120, 263, 353999)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = 0
	Fn863(m, l0, 80, 127, ae, ae)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto b
	}
a:
	return 0
f:
	*I(p.Add(a, v(u(l0))+2352)) = Y
	x = Z
	goto d
i:
	if g != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2372, 4))) = l2
	*B(p.Add(a, v(u(l0))+2368)) = b(f)
	*I(p.Add(a, v(u(l0))+2364)) = 0
y:
	if l3 != g {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l3
A:
	x = 1
	goto d
x:
	aZ = *I(p.Add(a, v(u(l0))+2336))
	a0 = *I(p.Add(a, v(u(l0))+2328))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 28, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, aZ)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = Fn614(m, l0, 1, a2, 532120, 344)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if af <= 0 {
		Y = o
		Z = af
		goto f
	}
	a5 = *I(p.Add(a, v(u(l0))+2364))
	*I(p.Add(a, v(u(l0))+2364)) = 0
	g = a5 + o
	goto i
z:
	a6 = *I(p.Add(a, v(u(l0))+308))
	if a6 < 1 {
		goto B
	}
	a7 = *I(p.Add(a, v(u(l0))+12))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 80, 4)))
	ag = m.T0[a8].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if ag <= 0 {
		Y = g
		Z = ag
		goto f
	}
B:
	ah = *I(p.Add(a, v(u(l0))+1880))
	if ah == 0 {
		goto k
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 760, 1))))
	if 3 < u((ai+-1)&255) {
		goto k
	}
	q = i(256) << (uint(ai) % 32)
C:
	aj = *I(p.Add(a, v(u(l0))+1880))
	if aj == 0 {
		goto l
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 760, 1))))
	if 3 < u((ak+-1)&255) {
		goto l
	}
	bb = *I(p.Add(a, v(u(l0))+2016))
	al = i(256) << (uint(ak) % 32)
	if u(al) < u(bb) {
		s = al
		goto D
	}
l:
	am = *I(p.Add(a, v(u(l0))+2016))
	an = *I(p.Add(a, v(u(l0))+2020))
	if u(am) < u(an) {
		goto E
	}
	ao = an
F:
	s = ao
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = s
	if q == 0 {
		goto m
	}
	if s == 0 {
		goto m
	}
	if u(s) <= u(q) {
		goto G
	}
m:
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 532120, 391, 142720)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ap = 0
	Fn863(m, l0, 80, 786691, ap, ap)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
k:
	ba = *I(p.Add(a, v(u(l0))+2020))
	q = ba
	goto C
E:
	ao = am
	goto F
G:
	aq = *I(p.Add(a, v(u(l0))+36))
	if aq == 772 {
		goto H
	}
	h = aq
I:
	C = 0
	if l0 == C {
		D = C
		goto n
	}
	bf = *I(p.Add(a, u(l0)))
	if bf != 0 {
		D = C
		goto n
	}
	bg = *I(p.Add(a, v(u(l0))+116))
	D = bg
n:
	if D != 13 {
		j = h
		goto c
	}
	bh = *I(p.Add(a, v(u(l0))+2276))
	if bh != 0 {
		j = h
		goto c
	}
	E = 0
	if l0 == E {
		F = E
		goto o
	}
	bi = *I(p.Add(a, u(l0)))
	if bi != 0 {
		F = E
		goto o
	}
	bj = *I(p.Add(a, v(u(l0))+36))
	F = bj
o:
	if F&-256 != 768 {
		j = h
		goto c
	}
	G = 0
	if l0 == G {
		H = G
		goto p
	}
	bk = *I(p.Add(a, u(l0)))
	if bk != 0 {
		H = G
		goto p
	}
	bl = *I(p.Add(a, v(u(l0))+36))
	H = bl
p:
	if H < 770 {
		j = h
		goto c
	}
	bm = *I(p.Add(a, v(u(l0))+1840))
	if bm != 0 {
		goto J
	}
	ar = 769
K:
	j = ar
c:
	k = g
	d = l3 - g
L:
	bn = *I(p.Add(a, v(u(l0))+2336))
	bo = *I(p.Add(a, v(u(l0))+2328))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	J = m.T0[bp].(func(*base.Module, i, i, i, i, i) i)(m, bn, f, d, q, c+524)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+524))
	if u(r) <= u(q) {
		goto M
	}
	Fn2571(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2573(m, 532120, 430, 142720)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	as = 0
	Fn863(m, l0, 80, 786691, as, as)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
H:
	h = 771
	goto I
J:
	ar = h
	goto K
M:
	K = *I(p.Add(a, v(u(l0))+2024))
	if u(J) < u(K) {
		goto N
	}
	at = K
O:
	if K != 0 {
		goto P
	}
	L = J
Q:
	au = 32
	if u(L) < u(au) {
		goto R
	}
	e = au
S:
	N = base.I32_div_u_s(d, e)
	if u(N) < u(r) {
		goto T
	}
	O = e
	l = c
	P = l2 + k
U:
	if O == 0 {
		goto V
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = j
	O = O + -1
	l = l + 16
	P = P + r
	goto U
q:
	*I(p.Add(a, v(u(l0))+2364)) = ay
	bu = *I(p.Add(a, v(u(l0))+2336))
	bv = *I(p.Add(a, v(u(l0))+2328))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 24, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i) i)(m, bu, c, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	az = Fn614(m, l0, 1, bx, 532120, 471)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if az <= 0 {
		Y = k
		Z = az
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+2364))
	if d == w {
		aA = d
		goto W
	}
	if f != 23 {
		goto r
	}
	bA = i(*B(p.Add(a, v(u(l0))+1992)))
	if bA&1 == 0 {
		goto r
	}
	aA = w
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aA + k
	*I(p.Add(a, v(u(l0))+2364)) = 0
	goto A
V:
	ay = e * r
	goto q
T:
	av = d - N*e
	aw = 0
	Q = N + base.B2i32(av != aw)
	R = c
	T = av + -1
	V = e
	X = aw
	t = Q
	n = R
	S = T
	U = V
	W = X
X:
	if U != 0 {
		goto Y
	}
	ay = d
	goto q
N:
	at = J
	goto O
P:
	L = at
	goto Q
R:
	e = L
	goto S
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = l2 + k + W
	*I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4))) = j
	ax = -1
	Q = t - base.B2i32(S == 0)
	R = n + 16
	T = S + ax
	V = U + ax
	X = W + t
	t = Q
	n = R
	S = T
	U = V
	W = X
	goto X
r:
	k = w + k
	d = d - w
	goto L
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, h, j, k, Y, A, Z, C, aa, D, ab, ac, W, g, t, w i
	var x, y, V, E, d, ad, F, ae, G, af, H, J, ag, ah, l, ai i
	var aj, ak, al, am, n, an, ao, ap, aq, ar, o, as, at, au, av, aw i
	var q, K, e, ax, L, ay, N, az, O, P, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, X, aQ, r, f, aR, c i
	var aS, b, aT, aU, Q, aV, R, s, aW, aX, aY, aZ, a0, S, a1, a2 i
	var a3, a4, a5, T, a6, a7, a8, a9, ba, U i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 24
	j = 65280
	k = 8
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l2))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, v(u(l2))+4))
	D = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4)))
	W = ac >> 1
	g = l2
	t = z<<(uint(h)%32) | z&j<<(uint(k)%32) | (i(u(z)>>(uint(k)%32))&j | i(u(z)>>(uint(h)%32))) ^ Y
	w = A<<(uint(h)%32) | A&j<<(uint(k)%32) | (i(u(A)>>(uint(k)%32))&j | i(u(A)>>(uint(h)%32))) ^ Z
	x = C<<(uint(h)%32) | C&j<<(uint(k)%32) | (i(u(C)>>(uint(k)%32))&j | i(u(C)>>(uint(h)%32))) ^ aa
	y = D<<(uint(h)%32) | D&j<<(uint(k)%32) | (i(u(D)>>(uint(k)%32))&j | i(u(D)>>(uint(h)%32))) ^ ab
	V = W + -1
	for {
		E = 14
		d = 1020
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(E)%32))&d)), 9480512, 4)))
		F = 22
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(F)%32))&d)), 9479488, 4)))
		G = 6
		af = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(G)%32))&d)), 9481536, 4)))
		H = 255
		J = 2
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(y&H<<(uint(J)%32))), 9482560, 4)))
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4)))
		l = ad ^ ae ^ af ^ ag ^ ah
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(E)%32))&d)), 9480512, 4)))
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(F)%32))&d)), 9479488, 4)))
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>(uint(G)%32))&d)), 9481536, 4)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u(t&H<<(uint(J)%32))), 9482560, 4)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
		n = ai ^ aj ^ ak ^ al ^ am
		an = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>(uint(E)%32))&d)), 9480512, 4)))
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>(uint(F)%32))&d)), 9479488, 4)))
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(G)%32))&d)), 9481536, 4)))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(w&H<<(uint(J)%32))), 9482560, 4)))
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4)))
		o = an ^ ao ^ ap ^ aq ^ ar
		as = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(t)>>(uint(E)%32))&d)), 9480512, 4)))
		at = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>(uint(F)%32))&d)), 9479488, 4)))
		au = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>(uint(G)%32))&d)), 9481536, 4)))
		av = *I(p.Add(a, base.MemoryEA(m, v(u(x&H<<(uint(J)%32))), 9482560, 4)))
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
		q = as ^ at ^ au ^ av ^ aw
		if V == 0 {
			break
		}
		K = 14
		e = 1020
		ax = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(K)%32))&e)), 9480512, 4)))
		L = 22
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(L)%32))&e)), 9479488, 4)))
		N = 6
		az = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(N)%32))&e)), 9481536, 4)))
		O = 255
		P = 2
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(q&O<<(uint(P)%32))), 9482560, 4)))
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(K)%32))&e)), 9480512, 4)))
		aD = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(L)%32))&e)), 9479488, 4)))
		aE = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(N)%32))&e)), 9481536, 4)))
		aF = *I(p.Add(a, base.MemoryEA(m, v(u(l&O<<(uint(P)%32))), 9482560, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
		aH = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(K)%32))&e)), 9480512, 4)))
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(L)%32))&e)), 9479488, 4)))
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(N)%32))&e)), 9481536, 4)))
		aK = *I(p.Add(a, base.MemoryEA(m, v(u(n&O<<(uint(P)%32))), 9482560, 4)))
		aL = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(K)%32))&e)), 9480512, 4)))
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(L)%32))&e)), 9479488, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(N)%32))&e)), 9481536, 4)))
		aP = *I(p.Add(a, base.MemoryEA(m, v(u(o&O<<(uint(P)%32))), 9482560, 4)))
		X = g + 32
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
		g = X
		t = ax ^ ay ^ az ^ aA ^ aB
		w = aC ^ aD ^ aE ^ aF ^ aG
		x = aH ^ aI ^ aJ ^ aK ^ aL
		y = aM ^ aN ^ aO ^ aP ^ aQ
		V = V + -1
		continue
		break
	}
	r = 16
	f = 255
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(r)%32))&f)), 9483584, 1))))
	c = 24
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(c)%32)))), 9483584, 1))))
	b = 8
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(b)%32))&f)), 9483584, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&f)), 9483584, 1))))
	Q = l2 + W<<5
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = aR<<(uint(r)%32) | aS<<(uint(c)%32) | aT<<(uint(b)%32) | aU ^ aV
	s = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R<<(uint(c)%32) | R&s<<(uint(b)%32) | (i(u(R)>>(uint(b)%32))&s | i(u(R)>>(uint(c)%32)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(r)%32))&f)), 9483584, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(c)%32)))), 9483584, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(b)%32))&f)), 9483584, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&f)), 9483584, 1))))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Q+4)), 0, 4)))
	S = aW<<(uint(r)%32) | aX<<(uint(c)%32) | aY<<(uint(b)%32) | aZ ^ a0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = S<<(uint(c)%32) | S&s<<(uint(b)%32) | (i(u(S)>>(uint(b)%32))&s | i(u(S)>>(uint(c)%32)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(r)%32))&f)), 9483584, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(c)%32)))), 9483584, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>(uint(b)%32))&f)), 9483584, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&f)), 9483584, 1))))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Q+b)), 0, 4)))
	T = a1<<(uint(r)%32) | a2<<(uint(c)%32) | a3<<(uint(b)%32) | a4 ^ a5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = T<<(uint(c)%32) | T&s<<(uint(b)%32) | (i(u(T)>>(uint(b)%32))&s | i(u(T)>>(uint(c)%32)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>(uint(r)%32))&f)), 9483584, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>(uint(c)%32)))), 9483584, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>(uint(b)%32))&f)), 9483584, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&f)), 9483584, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Q+12)), 0, 4)))
	U = a6<<(uint(r)%32) | a7<<(uint(c)%32) | a8<<(uint(b)%32) | a9 ^ ba
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = U<<(uint(c)%32) | U&s<<(uint(b)%32) | (i(u(U)>>(uint(b)%32))&s | i(u(U)>>(uint(c)%32)))
	return
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, af, b, ag, ah, ai, K, aj, ak, q, al, am, r, an, ao, ap i
	var aq, ar, s, as, L, N, at, au, t, av, w, aw, x, j, d, f i
	var e, ax, ay, az, aA, aB, y, aC, O, aD, P, aE, Q, aF, aG, aH i
	var R, aI, aJ, k, S, aK, aL, aM, z, aN, aO, aP, aQ, A, aR, aS i
	var aT, T, aU, aV, aW, aX, B, aY, l, aZ, U, V, a0, C, D, E i
	var a1, a2, a3, F, a4, a5, W, a6, X, g, a7, a8, a9, G, ba, Y i
	var bb, bc, Z, bd, be, bf, bg, aa, bh, ab, bi, bj, ac, bk, bl, bm i
	var bn, ad, bo, bp, bq, H, br, bs, bt, J, bu, h, bv, bw, ae, c i
	var bx, by, bz, n i
	o = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	if l0 == o {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ag != 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 525735, 42, 85771)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 6, 134, K, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = o
d:
	m.G0 = b + 16
	return n
n:
	Fn3353(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if q != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 525735, 50, 85771)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 6, 154, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = r
b:
	Fn3353(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	by = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, by)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		n = c
		goto d
	}
a:
	return 0
o:
	if l3 == 0 {
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ao == ap {
		goto f
	}
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 525735, 54, 85771)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 6, 101, s, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = s
	goto d
f:
	L = *I(p.Add(a, v(u(l0))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	if N == 0 {
		goto g
	}
	if N == L {
		goto g
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 525735, 62, 85771)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 786691, t, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = t
	goto b
g:
	w = Fn2972(m, L, 14)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	x = 0
	j = 1
	d = x
	f = x
	e = x
q:
	if f != 0 {
		goto h
	}
	if 2 < u(j) {
		goto h
	}
	Fn2943(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	if j != 1 {
		goto r
	}
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = *I(p.Add(a, v(u(l0))+8))
	y = Fn2944(m, aA, w, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if y != 0 {
		goto s
	}
	O = 0
	C = O
	D = O
	E = e
i:
	j = j + 1
	d = C
	f = D
	e = E
	goto q
c:
	bv = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ae = 0
	*I(p.Add(a, v(u(b))+12)) = ae
	if ae < h {
		n = 1
		goto d
	}
	c = h
	goto b
p:
	Fn2571(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2573(m, 525735, 68, 85771)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 6, 134, J, J)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c = J
	goto b
h:
	if f != 0 {
		goto t
	}
	Fn2943(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 525735, 157, 85771)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 6, 134, F, F)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = F
	goto b
j:
	aK = *I(p.Add(a, v(u(l0))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = *I(p.Add(a, v(u(l0))+8))
	z = Fn2973(m, S, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = z
	if z != 0 {
		goto u
	}
	U = 0
	V = e
v:
	Fn2977(m, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	C = k
	D = U
	E = V
	goto i
s:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	k = y
	S = aJ
	goto j
r:
	aD = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aE = *I(p.Add(a, v(u(l0))+8))
	Q = Fn2945(m, P, w, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Q != 0 {
		k = Q
		S = P
		goto j
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525735, 117, 85771)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 6, 150, R, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = -2
	goto b
u:
	aO = *I(p.Add(a, v(u(l0))+72))
	aP = *I(p.Add(a, v(u(l0))+4))
	aQ = *I(p.Add(a, v(u(l0))+8))
	A = Fn3228(m, aO, aP, b+12, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l3 == 0 {
		l = e
		goto e
	}
	if A == 0 {
		l = e
		goto e
	}
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, v(u(l0))+8))
	T = Fn3228(m, l3, aS, b+12, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if T != 0 {
		l = T
		goto e
	}
	Fn2943(m, k)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn2573(m, 525735, 146, 85771)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 6, 134, B, B)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = B
	goto b
e:
	aZ = *I(p.Add(a, v(u(b))+12))
	if aZ != 0 {
		C = k
		D = A
		E = l
		goto i
	}
	U = A
	V = l
	goto v
t:
	*I(p.Add(a, v(u(l0))+20)) = d
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	W = *I(p.Add(a, v(u(d))+12))
	if W != 0 {
		goto w
	}
	X = 0
x:
	g = m.T0[a5].(func(*base.Module, i) i)(m, X)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = g
	if g != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 525735, 165, 85771)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 6, 134, G, G)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = G
	goto b
w:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	X = a6
	goto x
y:
	if l1 == 8192 {
		goto z
	}
	if l1 != 4096 {
		goto A
	}
	if e == 0 {
		goto B
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if Y == 0 {
		goto k
	}
	bb = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, g, f, e, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	h = bb
	goto c
A:
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 525735, 195, 85771)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 6, 134, H, H)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = H
	goto b
z:
	if e == 0 {
		goto C
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if ab == 0 {
		goto l
	}
	bi = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, g, f, e, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	h = bi
	goto c
k:
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 525735, 177, 85771)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 6, 150, aa, aa)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = -2
	goto b
B:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if Z == 0 {
		goto k
	}
	bd = m.T0[Z].(func(*base.Module, i, i, i) i)(m, g, f, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = bd
	goto c
l:
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 525735, 189, 85771)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 6, 150, ad, ad)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = -2
	goto b
C:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if ac == 0 {
		goto l
	}
	bk = m.T0[ac].(func(*base.Module, i, i, i) i)(m, g, f, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	h = bk
	goto c
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var r, c, f, s, t, w, x, h, y, k, d, z, A, C, D, E i
	var F, G, H, K, L, N, O, P, Q, R, T, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, l i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, n, aB, o, e i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, q, bc, bd, be, bf, bg, bh, bi, bj, g, bk, bl i
	var bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw j
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l0 == 0 {
		goto c
	}
	s = 17640152
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = s
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640152), 4)))))
	if t == -1 {
		goto d
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640152, c+28, 3642)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *I(p.Add(a, base.MemoryEA(m, 4, 17640152, 4)))
	h = x + -1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = *I(p.Add(a, v(u(f))+8))
	if u((y-k)>>2) <= u(h) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k+h<<2)), 0, 4)))
	if d == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = D
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < H {
		goto f
	}
	K = *I(p.Add(a, u(l8)))
	L = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
f:
	bp = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l8))) = bp
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = N
g:
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ad)
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(ah)
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < am {
		goto h
	}
	an = *I(p.Add(a, u(l6)))
	ao = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
h:
	br = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l6))) = br
	l = c + 20
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = ap
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 24, 4)))
	m.T0[ar].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < at {
		goto i
	}
	au = *I(p.Add(a, u(l7)))
	av = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
i:
	bs = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l7))) = bs
	aw = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = aw
	g = d
j:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 36, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = bm
	m.G0 = c + 32
	return
b:
	Fn8163(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 17640144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = ax
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640144), 4)))))
	if ay == -1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640144, c+28, 3642)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	aA = *I(p.Add(a, base.MemoryEA(m, 4, 17640144, 4)))
	n = aA + -1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	o = *I(p.Add(a, v(u(f))+8))
	if u((aB-o)>>2) <= u(n) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+n<<2)), 0, 4)))
	if e == 0 {
		goto b
	}
	if l1 == 0 {
		goto l
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 44, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aF
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	m.T0[aH].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < aJ {
		goto m
	}
	aK = *I(p.Add(a, u(l8)))
	aL = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
m:
	bt = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l8))) = bt
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aM
n:
	aY = *I(p.Add(a, u(e)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(a0)
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 16, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(a4)
	a6 = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 20, 4)))
	m.T0[a7].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < a9 {
		goto o
	}
	ba = *I(p.Add(a, u(l6)))
	bb = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
o:
	bv = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l6))) = bv
	q = c + 20
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = bc
	bd = *I(p.Add(a, u(e)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 24, 4)))
	m.T0[be].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < bg {
		goto p
	}
	bh = *I(p.Add(a, u(l7)))
	bi = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
p:
	bw = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l7))) = bw
	bj = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = bj
	g = e
	goto j
a:
	return
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = R
	T = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c+12, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < X {
		goto q
	}
	Y = *I(p.Add(a, u(l8)))
	Z = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
q:
	bq = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l8))) = bq
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aa
	goto g
l:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	m.T0[aO].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aQ
	aR = *I(p.Add(a, u(e)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 28, 4)))
	m.T0[aS].(func(*base.Module, i, i))(m, c+12, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < aU {
		goto r
	}
	aV = *I(p.Add(a, u(l8)))
	aW = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
r:
	bu = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(l8))) = bu
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aX
	goto n
}
func Fn8888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, Q, R, e, S, T, U, V, f, g, a4, W, X, Y, Z, a5 i
	var a6, a7, aa, k, ab, ac, ad, ae, l, n, a8, af, ag, ah, ai, a9 i
	var o, ba, bb, bc, aj, ak, q, al, am, an, r, s, bd, be, ao, ap i
	var aq, bf, bg, bh, bi, bj, t, ar, w, as, at, au, x, y, bk, bl i
	var av, aw, ax, bm, bn, bo, bp, ay, az, z, aA, aB, aC, A, C, bq i
	var br, aD, aE, aF, bs, bt, bu, bv, aG, aH, D, aI, aJ, aK, E, F i
	var bw, bx, aL, aM, by, aN, aO, G, aP, aQ, aR, K, L, bz, bA, aS i
	var aT, aU, bB, bC, bD, aV, bE, c, bF, bG, bH, bI, bJ, bK, bL, bM i
	var aW, N, aX, aY, aZ, O, P, bN, bO, a0, a1, a2, bP, bQ, bR, d i
	var bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2 j
	_, _, _, _, _ = bf, bm, bs, bB, bP
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Q = 1
	*I(p.Add(a, v(u(l1))+20)) = a3 + Q
	R = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	S = e + Q
	T = *I(p.Add(a, v(u(l1))+8))
	if u(S) <= u(T) {
		X = R
		Y = e
		Z = S
		goto f
	}
	U = T << 1
	V = e + 993
	if u(V) < u(U) {
		goto g
	}
	f = V
h:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, R, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l1))+4))
	X = g
	Y = W
	Z = W + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = Z
	a5 = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(a5)
	Fn8741(m, l0+16, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a7 + -1
	aa = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	ab = k + 1
	ac = *I(p.Add(a, v(u(l1))+8))
	if u(ab) <= u(ac) {
		ag = aa
		ah = k
		ai = ab
		goto i
	}
	ad = ac << 1
	ae = k + 993
	if u(ae) < u(ad) {
		goto j
	}
	l = ae
k:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, aa, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l1))+4))
	ag = n
	ah = af
	ai = af + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = ai
	a9 = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+ah)), 0, 1))) = b(a9)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 0 {
		goto l
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	m.T0[bb].(func(*base.Module, i, i))(m, o, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aj&1 == 0 {
		t = aj
		goto m
	}
	ak = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	al = *I(p.Add(a, v(u(l1))+8))
	if u(q+6) <= u(al) {
		ao = ak
		ap = q
		goto n
	}
	am = al << 1
	an = q + 998
	if u(an) < u(am) {
		goto o
	}
	r = an
p:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, ak, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	be = *I(p.Add(a, v(u(l1))+4))
	ao = s
	ap = be
n:
	aq = ao + ap
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 61806, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = bg
	bh = i(*H(p.Add(a, base.MemoryEA(m, 0, 61810, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq+4)), 0, 2))) = h(bh)
	bi = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bi + 6
	bj = *I(p.Add(a, v(u(l0))+32))
	t = bj
m:
	if t&2 == 0 {
		ay = t
		goto q
	}
	ar = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, v(u(l1))+4))
	as = *I(p.Add(a, v(u(l1))+8))
	if u(w+9) <= u(as) {
		av = ar
		aw = w
		goto r
	}
	at = as << 1
	au = w + 1001
	if u(au) < u(at) {
		goto s
	}
	x = au
t:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, ar, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(l1))+4))
	av = y
	aw = bl
r:
	ax = av + aw
	bm = 0
	b0 = *J(p.Add(a, base.MemoryEA(m, 0, 407616, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = b0
	bn = i(*B(p.Add(a, base.MemoryEA(m, 0, 407624, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+8)), 0, 1))) = b(bn)
	bo = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bo + 9
	bp = *I(p.Add(a, v(u(l0))+32))
	ay = bp
q:
	if ay&4 == 0 {
		goto u
	}
	az = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, v(u(l1))+4))
	aA = *I(p.Add(a, v(u(l1))+8))
	if u(z+9) <= u(aA) {
		aD = az
		aE = z
		goto v
	}
	aB = aA << 1
	aC = z + 1001
	if u(aC) < u(aB) {
		goto w
	}
	A = aC
x:
	*I(p.Add(a, v(u(l1))+8)) = A
	C = Fn9061(m, az, A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = C
	if C == 0 {
		goto b
	}
	br = *I(p.Add(a, v(u(l1))+4))
	aD = C
	aE = br
v:
	aF = aD + aE
	bs = 0
	b1 = *J(p.Add(a, base.MemoryEA(m, 0, 96797, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = b1
	bt = i(*B(p.Add(a, base.MemoryEA(m, 0, 96805, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aF+8)), 0, 1))) = b(bt)
	bu = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bu + 9
u:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	switch bv + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
A:
	c = *I(p.Add(a, v(u(l0))+24))
	if c == 0 {
		goto c
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 16, 4)))
	m.T0[bG].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if bI&192 == 64 {
		goto c
	}
	bJ = *I(p.Add(a, u(c)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 20, 4)))
	m.T0[bK].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
c:
	bM = *I(p.Add(a, v(u(l0))+28))
	if bM == 0 {
		goto d
	}
	aW = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, v(u(l1))+4))
	aX = *I(p.Add(a, v(u(l1))+8))
	if u(N+10) <= u(aX) {
		a0 = aW
		a1 = N
		goto B
	}
	aY = aX << 1
	aZ = N + 1002
	if u(aZ) < u(aY) {
		goto C
	}
	O = aZ
D:
	*I(p.Add(a, v(u(l1))+8)) = O
	P = Fn9061(m, aW, O)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = P
	if P == 0 {
		goto b
	}
	bO = *I(p.Add(a, v(u(l1))+4))
	a0 = P
	a1 = bO
B:
	a2 = a0 + a1
	bP = 0
	b2 = *J(p.Add(a, base.MemoryEA(m, 0, 1513764, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = b2
	bQ = i(*H(p.Add(a, base.MemoryEA(m, 0, 1513772, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(a2+8)), 0, 2))) = h(bQ)
	bR = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bR + 10
	d = *I(p.Add(a, v(u(l0))+28))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 16, 4)))
	m.T0[bT].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if bV&192 == 64 {
		goto d
	}
	bW = *I(p.Add(a, u(d)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 20, 4)))
	m.T0[bX].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
d:
	return
b:
	Fn9185(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = U
	goto h
a:
	return
j:
	l = ad
	goto k
o:
	r = am
	goto p
s:
	x = at
	goto t
w:
	A = aB
	goto x
e:
	bE = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bE + aV
	goto A
z:
	aN = 3
	aO = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l1))+4))
	aP = *I(p.Add(a, v(u(l1))+8))
	if u(G+aN) <= u(aP) {
		aS = aO
		aT = G
		goto E
	}
	aQ = aP << 1
	aR = G + 995
	if u(aR) < u(aQ) {
		goto F
	}
	K = aR
G:
	*I(p.Add(a, v(u(l1))+8)) = K
	L = Fn9061(m, aO, K)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = L
	if L == 0 {
		goto b
	}
	bA = *I(p.Add(a, v(u(l1))+4))
	aS = L
	aT = bA
E:
	aU = aS + aT
	bB = 0
	bC = i(*H(p.Add(a, base.MemoryEA(m, 0, 1498875, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 2))) = h(bC)
	bD = i(*B(p.Add(a, base.MemoryEA(m, 0, 1498877, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aU+2)), 0, 1))) = b(bD)
	aV = aN
	goto e
y:
	aG = 2
	aH = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, v(u(l1))+4))
	aI = *I(p.Add(a, v(u(l1))+8))
	if u(D+aG) <= u(aI) {
		aL = aH
		aM = D
		goto H
	}
	aJ = aI << 1
	aK = D + 994
	if u(aK) < u(aJ) {
		goto I
	}
	E = aK
J:
	*I(p.Add(a, v(u(l1))+8)) = E
	F = Fn9061(m, aH, E)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = F
	if F == 0 {
		goto b
	}
	bx = *I(p.Add(a, v(u(l1))+4))
	aL = F
	aM = bx
H:
	by = 9760
	*H(p.Add(a, base.MemoryEA(m, v(u(aL+aM)), 0, 2))) = h(by)
	aV = aG
	goto e
I:
	E = aJ
	goto J
F:
	K = aQ
	goto G
C:
	O = aY
	goto D
}
func Fn13921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, j, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, k, bn, bo, bp, bq, br, bs, bt, bu, bv, l, e, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, n, o, bG, f, q, bH, bI, r i
	var s, t, bJ, g, w, bK, bL, x, y, z, bM, h, A, bN, bO, C i
	var d, bP, bQ i
	D = m.G0
	c = D - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch j {
	case 0:
		goto f
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		l = j
		goto e
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 21:
		goto u
	case 23:
		goto v
	default:
	case 34:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	}
b:
	m.G0 = c + 16
	return
e:
	e = 100
	switch l&255 + -13 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		goto b
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16, 17, 18, 20, 22, 23, 25, 26, 27, 28, 30, 31, 32:
		goto G
	case 19:
		goto H
	case 29:
		d = e
		goto d
	}
c:
	bv = i(*B(p.Add(a, u(l0))))
	l = bv
	goto e
x:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	bt = Fn13967(m, bs, c+4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
	goto c
u:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if bm != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if k == 0 {
		goto c
	}
	bn = *I(p.Add(a, u(l1)))
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(bo)
	*I(p.Add(a, v(u(c))+4)) = bn
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13968(m, k, c+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
y:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bj = Fn13967(m, bi, c+4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	goto b
v:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bd = Fn13967(m, bc, c+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	goto b
w:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a8 = Fn13967(m, a7, c+4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
	goto b
t:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a3 = Fn13967(m, a2, c+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto c
	}
	goto b
s:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aY = Fn13967(m, aX, c+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto c
	}
	goto b
r:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aT = Fn13967(m, aS, c+4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	goto b
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aO = Fn13967(m, aN, c+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto c
	}
	goto b
p:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aH = Fn13967(m, aG, c+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto c
	}
	goto b
o:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aC = Fn13967(m, aB, c+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	goto b
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	ax = Fn13967(m, aw, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	goto b
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	as = Fn13967(m, ar, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	goto b
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	an = Fn13967(m, am, c+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	goto b
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ai = Fn13967(m, ah, c+4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	goto b
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ad = Fn13967(m, ac, c+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	goto b
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Y = Fn13967(m, X, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	goto b
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = Fn13967(m, S, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto b
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	O = Fn13967(m, N, c+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	H = Fn13967(m, G, c+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto b
a:
	return
d:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	Fn13921(m, bP, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	d = 96
	goto d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	bM = *I(p.Add(a, v(u(y))+4))
	h = bM
	A = z << 2
I:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13921(m, bN, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		h = h + 4
		A = C
		goto I
	}
	goto b
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto b
	}
	bJ = *I(p.Add(a, v(u(s))+4))
	g = bJ
	w = t << 2
J:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13921(m, bK, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		g = g + 4
		w = x
		goto J
	}
	goto b
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto b
	}
	bG = *I(p.Add(a, v(u(n))+4))
	f = bG
	q = o << 2
K:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13921(m, bH, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	r = q + -4
	if r != 0 {
		f = f + 4
		q = r
		goto K
	}
	goto b
H:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13921(m, bE, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = 108
	goto d
F:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13921(m, bC, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = e
	goto d
E:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13921(m, bA, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = e
	goto d
D:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13921(m, by, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d = e
	goto d
C:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13921(m, bw, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = e
	goto d
}
func Fn13968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, j, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, k, bn, bo, bp, bq, br, bs, bt, bu, bv, l, e, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, n, o, bG, f, q, bH, bI, r i
	var s, t, bJ, g, w, bK, bL, x, y, z, bM, h, A, bN, bO, C i
	var d, bP, bQ i
	D = m.G0
	c = D - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch j {
	case 0:
		goto f
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		l = j
		goto e
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 21:
		goto u
	case 23:
		goto v
	default:
	case 34:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	}
b:
	m.G0 = c + 16
	return
e:
	e = 100
	switch l&255 + -13 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		goto b
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16, 17, 18, 20, 22, 23, 25, 26, 27, 28, 30, 31, 32:
		goto G
	case 19:
		goto H
	case 29:
		d = e
		goto d
	}
c:
	bv = i(*B(p.Add(a, u(l0))))
	l = bv
	goto e
x:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	bt = Fn13967(m, bs, c+4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
	goto c
u:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if bm != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if k == 0 {
		goto c
	}
	bn = *I(p.Add(a, u(l1)))
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(bo)
	*I(p.Add(a, v(u(c))+4)) = bn
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13968(m, k, c+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
y:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bj = Fn13967(m, bi, c+4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	goto b
v:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bd = Fn13967(m, bc, c+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	goto b
w:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a8 = Fn13967(m, a7, c+4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
	goto b
t:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a3 = Fn13967(m, a2, c+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto c
	}
	goto b
s:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aY = Fn13967(m, aX, c+4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto c
	}
	goto b
r:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aT = Fn13967(m, aS, c+4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	goto b
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aM
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aO = Fn13967(m, aN, c+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto c
	}
	goto b
p:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aH = Fn13967(m, aG, c+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto c
	}
	goto b
o:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aC = Fn13967(m, aB, c+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	goto b
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	ax = Fn13967(m, aw, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	goto b
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	as = Fn13967(m, ar, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	goto b
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	an = Fn13967(m, am, c+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	goto b
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ai = Fn13967(m, ah, c+4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	goto b
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ad = Fn13967(m, ac, c+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	goto b
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Y = Fn13967(m, X, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	goto b
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = Fn13967(m, S, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto b
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	O = Fn13967(m, N, c+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	H = Fn13967(m, G, c+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto b
a:
	return
d:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	Fn13968(m, bP, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	d = 96
	goto d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto b
	}
	bM = *I(p.Add(a, v(u(y))+4))
	h = bM
	A = z << 2
I:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13968(m, bN, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		h = h + 4
		A = C
		goto I
	}
	goto b
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto b
	}
	bJ = *I(p.Add(a, v(u(s))+4))
	g = bJ
	w = t << 2
J:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13968(m, bK, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		g = g + 4
		w = x
		goto J
	}
	goto b
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto b
	}
	bG = *I(p.Add(a, v(u(n))+4))
	f = bG
	q = o << 2
K:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13968(m, bH, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	r = q + -4
	if r != 0 {
		f = f + 4
		q = r
		goto K
	}
	goto b
H:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13968(m, bE, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = 108
	goto d
F:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13968(m, bC, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = e
	goto d
E:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13968(m, bA, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = e
	goto d
D:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13968(m, by, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d = e
	goto d
C:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13968(m, bw, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = e
	goto d
}
func Fn15227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, R, b, w, d, T, f, x, U, V, g, h, W, y, X, Y i
	var Z, aa, ab, ac, z, A, c, ad, ae, k, af, C, ag, D, ah, ai i
	var aj, ak, al, am, l, t, an, ao, n, ap, E, aq, F, ar, as, at i
	var au, av, aw, ax, ay, o, az, G, aA, H, aB, aC, aD, aE, aF, aG i
	var aH, aI, q, aJ, K, aK, L, aL, aM, aN, aO, aP, aQ, aR, aS, r i
	var aT, N, aU, O, aV, aW, aX, aY, aZ, a0, a1, a2, s, a3, P, a4 i
	var Q, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = T, af, ah, ap, ar, az, aB, aJ, aL, aT, aV, a3, a5
	e = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	T = base.B2i32(d < e)
	if d < e {
		goto d
	}
	f = d
e:
	if f != 0 {
		goto f
	}
	if d < 0 {
		goto g
	}
	bA = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = bA
	x = 8
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = U
c:
	m.G0 = b + 16
	return
h:
	bx = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bx {
		goto c
	}
	by = *I(p.Add(a, u(c)))
	bz = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
	goto c
g:
	bv = *I(p.Add(a, u(l1)))
	Fn7948(m, l0, bv, w)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto i
	}
	goto c
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	V = *I(p.Add(a, u(l1)))
	if d < e {
		goto j
	}
	g = l1
k:
	h = e
l:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 1))))
	if W != 32 {
		goto m
	}
	y = h + 1
	if f != y {
		h = y
		goto l
	}
n:
	Fn15478(m, b+4, 1025488)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < Y {
		goto o
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
o:
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l0))) = bB
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = ab
	ac = *I(p.Add(a, v(u(l1))+4))
	z = i(*S(p.Add(a, v(u(l1))+11)))
	if z < 0 {
		goto p
	}
	A = z
q:
	c = Fn9781(m, b+4, A+-1, 32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	af = base.B2i32(k < 0)
	if k < 0 {
		goto r
	}
	C = c
s:
	ag = *I(p.Add(a, v(u(c))+4))
	if k < 0 {
		goto t
	}
	D = k
u:
	ah = Fn7953(m, l0, C, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto v
	}
	goto h
d:
	f = w
	goto e
j:
	g = V
	goto k
a:
	br = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < bs {
		goto w
	}
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
i:
	return
x:
	l = g
y:
	if l == g+f {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch t + -34 {
	case 0:
		goto z
	case 1, 2, 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
	}
	switch t + -60 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
A:
	Fn7959(m, l0, base.I32_extend8_s(t))
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	l = l + 1
	goto y
m:
	if h != -1 {
		goto x
	}
	goto n
p:
	A = ac
	goto q
v:
	aj = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ak {
		goto F
	}
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
r:
	C = ae
	goto s
t:
	D = ag
	goto u
G:
	bo = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bo {
		goto b
	}
	bp = *I(p.Add(a, v(u(b))+4))
	bq = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
	goto b
H:
	bl = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bl {
		goto b
	}
	bm = *I(p.Add(a, v(u(b))+4))
	bn = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
	goto b
I:
	bi = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bi {
		goto b
	}
	bj = *I(p.Add(a, v(u(b))+4))
	bk = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
	goto b
J:
	bf = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bf {
		goto b
	}
	bg = *I(p.Add(a, v(u(b))+4))
	bh = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
	goto b
K:
	bc = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bc {
		goto b
	}
	bd = *I(p.Add(a, v(u(b))+4))
	be = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, bd, be&2147483647)
	a = m.M
	goto b
C:
	Fn15478(m, b+4, 1021300)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	a3 = base.B2i32(s < 0)
	if s < 0 {
		goto L
	}
	P = b + 4
M:
	a4 = *I(p.Add(a, v(u(b))+8))
	if s < 0 {
		goto N
	}
	Q = s
O:
	a5 = Fn7953(m, l0, P, Q)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto P
	}
	goto K
z:
	Fn15478(m, b+4, 1021283)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	aT = base.B2i32(r < 0)
	if r < 0 {
		goto Q
	}
	N = b + 4
R:
	aU = *I(p.Add(a, v(u(b))+8))
	if r < 0 {
		goto S
	}
	O = r
T:
	aV = Fn7953(m, l0, N, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto U
	}
	goto J
B:
	Fn15478(m, b+4, 1021355)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	aJ = base.B2i32(q < 0)
	if q < 0 {
		goto V
	}
	K = b + 4
W:
	aK = *I(p.Add(a, v(u(b))+8))
	if q < 0 {
		goto X
	}
	L = q
Y:
	aL = Fn7953(m, l0, K, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto Z
	}
	goto I
E:
	Fn15478(m, b+4, 1021295)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	az = base.B2i32(o < 0)
	if o < 0 {
		goto aa
	}
	G = b + 4
ab:
	aA = *I(p.Add(a, v(u(b))+8))
	if o < 0 {
		goto ac
	}
	H = o
ad:
	aB = Fn7953(m, l0, G, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto ae
	}
	goto H
D:
	Fn15478(m, b+4, 1021290)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	ap = base.B2i32(n < 0)
	if n < 0 {
		goto af
	}
	E = b + 4
ag:
	aq = *I(p.Add(a, v(u(b))+8))
	if n < 0 {
		goto ah
	}
	F = n
ai:
	ar = Fn7953(m, l0, E, F)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto G
	}
	at = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < au {
		goto aj
	}
	av = *I(p.Add(a, v(u(b))+4))
	aw = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, av, aw&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
af:
	E = ao
	goto ag
ah:
	F = aq
	goto ai
ae:
	aD = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aE {
		goto ak
	}
	aF = *I(p.Add(a, v(u(b))+4))
	aG = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
aa:
	G = ay
	goto ab
ac:
	H = aA
	goto ad
Z:
	aN = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aO {
		goto al
	}
	aP = *I(p.Add(a, v(u(b))+4))
	aQ = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
V:
	K = aI
	goto W
X:
	L = aK
	goto Y
U:
	aX = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aY {
		goto am
	}
	aZ = *I(p.Add(a, v(u(b))+4))
	a0 = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
Q:
	N = aS
	goto R
S:
	O = aU
	goto T
P:
	a7 = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < a8 {
		goto an
	}
	a9 = *I(p.Add(a, v(u(b))+4))
	ba = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
L:
	P = a2
	goto M
N:
	Q = a4
	goto O
}
func Fn15374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, ag, L, ah, t, ai, aF, N, O, aj, e, w, x, ak, al, aG i
	var y, P, aH, A, aI, am, Q, aJ, an, R, n, g, ao, c, o, aK i
	var ap, q, S, C, aL, aq, ar, aM, T, d, h, aN, U, aO, aP, D i
	var aQ, aR, V, aS, as, aT, at, W, E, aU, au, X, k, aV, av, r i
	var Y, F, aW, aX, aw, Z, G, aY, ax, ay, aZ, aa, f, z, a0, j i
	var a1, a2, H, a3, a4, a5, a6, az, ab, J, a7, aA, ac, aB, a8, aC i
	var a9, ba, aD, ad, l, bb, aE, s, ae, K, bc i
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if af == 0 {
		t = l1
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ag == 0 {
		N = l1
		O = af
		goto b
	}
	L = ag
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if ah != 0 {
		L = ah
		goto k
	}
	t = L
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ai != 0 {
		N = t
		O = ai
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aF
	ak = 1
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != al {
		goto m
	}
	*I(p.Add(a, u(x))) = w
	if e != l0 {
		goto n
	}
	y = w
	P = 0
c:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		R = y
		goto o
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aI {
		goto p
	}
	*I(p.Add(a, u(A))) = e
q:
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4))) = e
	*I(p.Add(a, u(e))) = am
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = Q
	if Q == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4))) = e
r:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aJ)
	if y == l1 {
		goto s
	}
	an = y
t:
	R = an
o:
	if R == 0 {
		goto a
	}
	if aH&1 == 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	n = R
	g = P
v:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto w
	}
	if ao&1 != 0 {
		T = n
		d = g
		goto x
	}
	aK = 1
	*B(p.Add(a, v(u(g))+12)) = b(aK)
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ap)
	q = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = S
	if S == ap {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = c
y:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aL {
		goto z
	}
	*I(p.Add(a, u(C))) = q
A:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	aq = *I(p.Add(a, u(g)))
	if n == aq {
		goto B
	}
	ar = n
C:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	T = ar
	d = aM
x:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto D
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aN != 1 {
		goto E
	}
D:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if U == 0 {
		goto F
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 1))))
	if aO != 1 {
		as = U
		goto d
	}
F:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aP)
	D = *I(p.Add(a, v(u(d))+8))
	if D == T {
		goto G
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if aQ != 0 {
		aA = T
		ac = D
		goto e
	}
G:
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(aR)
	return
b:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4))) = aj
	e = N
	w = O
	x = aj
	ak = 0
	goto l
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = l0
	P = al
	goto c
n:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = l0
	P = aG
	goto c
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto q
s:
	an = e
	goto t
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))) = b(bb)
	aE = 1
	*B(p.Add(a, v(u(l))+12)) = b(aE)
	s = *I(p.Add(a, u(l)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 1))) = b(aE)
	if ae == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = l
H:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bc {
		goto I
	}
	*I(p.Add(a, u(K))) = s
J:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	return
g:
	aD = z
	ad = f
	goto f
a:
	return
u:
	ba = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(ba)
	goto a
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if ac == a8 {
		goto K
	}
	aC = 0
L:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aC)), 0, 4)))
	n = aA
	g = a9
	goto v
w:
	if ao&1 != 0 {
		aa = n
		f = g
		goto M
	}
	aX = 1
	*B(p.Add(a, v(u(g))+12)) = b(aX)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = Z
	if Z == aw {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4))) = c
N:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != aY {
		goto O
	}
	*I(p.Add(a, u(G))) = o
P:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	ax = *I(p.Add(a, v(u(g))+4))
	if n == ax {
		goto Q
	}
	ay = n
R:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	aa = ay
	f = aZ
M:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto S
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if a0 != 1 {
		goto g
	}
S:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto T
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if a1 != 1 {
		goto U
	}
T:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(a2)
	H = *I(p.Add(a, v(u(f))+8))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if a3 != 1 {
		goto V
	}
	if H != aa {
		aA = aa
		ac = H
		goto e
	}
V:
	a4 = 1
	*B(p.Add(a, v(u(H))+12)) = b(a4)
	return
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto A
B:
	ar = g
	goto C
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))) = b(aV)
	av = 1
	*B(p.Add(a, v(u(k))+12)) = b(av)
	r = *I(p.Add(a, v(u(k))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 1))) = b(av)
	if Y == 0 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4))) = k
W:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != aW {
		goto X
	}
	*I(p.Add(a, u(F))) = r
Y:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	return
i:
	aT = 1
	*B(p.Add(a, v(u(h))+12)) = b(aT)
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(at)
	W = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = W
	if W == at {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = d
Z:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != aU {
		goto aa
	}
	*I(p.Add(a, u(E))) = h
ab:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	au = d
	X = h
	goto h
d:
	au = as
	X = d
	goto h
E:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if V == 0 {
		goto i
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 1))))
	if aS == 1 {
		goto i
	}
	as = V
	goto d
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ab
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto Y
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto P
Q:
	ay = g
	goto R
U:
	if z == 0 {
		goto ac
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if a5 != 1 {
		goto g
	}
ac:
	a6 = 1
	*B(p.Add(a, v(u(j))+12)) = b(a6)
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(az)
	ab = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ab
	if ab == az {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = f
ad:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != a7 {
		goto ae
	}
	*I(p.Add(a, u(J))) = j
af:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aD = f
	ad = j
	goto f
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto af
K:
	aC = 4
	goto L
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto J
}
func Fn16292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, c, f, ac, C, x, ad, ae, af, ag, ah, D, E, ai, aj i
	var ak, al, F, am, an, ao, ap, G, H, aq, d, ar, as, l, at, au i
	var av, aw, ax, K, ay, az, aA, o, aB, aC, y, aD, aE, g, aF, aG i
	var L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, N, aQ, s, aR, O, aS i
	var P, aT, aU, aV, t, aW, Q, aX, R, aY, aZ, e, a0, a1, a2, a3 i
	var h, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, T, be, bf, bg, q i
	var U, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, w, V, br, r, W i
	var bs, X, Y, Z, z, bt, bu, n, bv, bw, bx, by, bz, bA, bB, bC i
	var bD i
	var aa, bE, bF, bG, bH j
	_, _, _, _, _, _, _, _, _, _ = aj, ay, aM, aR, aT, aW, aY, a1, bn, bp
	A = 0
	ab = m.G0
	c = ab - 240
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	f = Fn9782(m, c+52, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		T = A
		goto e
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = C
	aa = 0
	*J(p.Add(a, v(u(c))+40)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = C
	*J(p.Add(a, v(u(c))+24)) = aa
	x = 1
	if 256 < u(l3) {
		n = x
		goto c
	}
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 4276, 1))))
	if af != 0 {
		goto g
	}
	ag = Fn16277(m, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		h = 0
		goto b
	}
	if ag != 0 {
		n = x
		goto c
	}
g:
	if l3 != 0 {
		goto h
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = D
	n = D
c:
	bv = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < bv {
		goto i
	}
	bw = *I(p.Add(a, v(u(c))+40))
	bx = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
i:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < by {
		goto j
	}
	bz = *I(p.Add(a, u(f)))
	bA = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
j:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bB {
		goto k
	}
	bC = *I(p.Add(a, v(u(c))+64))
	bD = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
k:
	m.G0 = c + 240
	return n
d:
	U = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = U
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(U+-12)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+bh)), 0, 4))) = bi
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 9686584
	bj = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = bj
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < bk {
		goto l
	}
	bl = *I(p.Add(a, v(u(d))+44))
	bm = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	bn = Fn8423(m, d+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto f
	}
	bp = Fn8075(m, d+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	w = i(*S(p.Add(a, v(u(c))+35)))
	if q != 0 {
		z = 1
		goto m
	}
	V = 0
	br = *I(p.Add(a, v(u(c))+28))
	if w < V {
		goto n
	}
	r = w
o:
	if 766 < u(r) {
		Y = V
		Z = 1
		goto p
	}
	W = 0
	if r == W {
		goto q
	}
	bs = *I(p.Add(a, v(u(c))+24))
	if w < 0 {
		goto r
	}
	X = c + 24
s:
	base.MemoryCopy(m, l0, X, r)
q:
	Y = r
	Z = W
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Y
	z = Z
m:
	if -1 < w {
		n = z
		goto c
	}
	bt = *I(p.Add(a, v(u(c))+24))
	bu = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
	n = z
	goto c
e:
	be = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(T) {
		goto t
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
f:
	return 0
u:
	q = 0
	goto d
b:
	a4 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(h) {
		goto v
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
v:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < a7 {
		goto w
	}
	a8 = *I(p.Add(a, v(u(c))+40))
	a9 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
w:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ba {
		goto x
	}
	bb = *I(p.Add(a, u(f)))
	bc = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
x:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	T = bd
	goto e
h:
	E = 0
	Fn52328(m, c, 21)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		h = E
		goto b
	}
	aj = Fn7950(m, c+40, c, 20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		h = E
		goto b
	}
	al = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = Fn16288(m, F, f, c+40, c+64, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		h = al
		goto b
	}
	if an != 0 {
		n = x
		goto c
	}
	ap = 0
	G = *I(p.Add(a, k[1]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	d = Fn15194(m, c+88)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		h = ap
		goto b
	}
	if aq != 0 {
		q = 1
		goto d
	}
	as = 36
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(as)
	l = d + 8
	at = Fn9639(m, l, c+76, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		e = l
		goto a
	}
	av = Fn9639(m, at, 1015256, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		e = l
		goto a
	}
	ax = 36
	*B(p.Add(a, v(u(c))+76)) = b(ax)
	K = 1
	ay = Fn9639(m, av, c+76, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		e = l
		goto a
	}
	if u(H+-4095001) < 4290873295 {
		q = K
		goto d
	}
	aA = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))) = b(aA)
	o = Fn16289(m, l, c+239)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		e = l
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	y = aC + -12
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+aD)), 12, 4))) = 3
	aE = *I(p.Add(a, u(y)))
	g = o + aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = aF | 16384
	aG = *I(p.Add(a, u(y)))
	L = o + aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, v(u(L))+4)) = aH&-75 | 8
	aI = base.I32_div_u_s(H, i(1000))
	aJ = Fn8119(m, o, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		e = g
		goto a
	}
	aL = 36
	*B(p.Add(a, v(u(c))+76)) = b(aL)
	aM = Fn9639(m, aJ, c+76, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		e = g
		goto a
	}
	Fn15195(m, c+76, d+12, c+239)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		e = g
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = aP
	bE = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+24)) = bE
	N = 1
	aQ = *I(p.Add(a, v(u(c))+44))
	s = i(*S(p.Add(a, v(u(c))+51)))
	aR = base.B2i32(s < 0)
	if s < 0 {
		goto y
	}
	O = s
z:
	if O != 20 {
		q = N
		goto d
	}
	aS = *I(p.Add(a, v(u(c))+40))
	if s < 0 {
		goto A
	}
	P = c + 40
B:
	aT = Fn7953(m, c+24, P, 20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		e = g
		goto a
	}
	aV = *I(p.Add(a, v(u(c))+68))
	t = i(*S(p.Add(a, v(u(c))+75)))
	aW = base.B2i32(t < 0)
	if t < 0 {
		goto C
	}
	Q = t
D:
	if Q != 43 {
		q = N
		goto d
	}
	aX = *I(p.Add(a, v(u(c))+64))
	if t < 0 {
		goto E
	}
	R = c + 64
F:
	aY = Fn7953(m, c+24, R, 43)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		e = g
		goto a
	}
	goto u
a:
	a0 = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = Fn15197(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		h = e
		goto b
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	h = a3
	goto b
y:
	O = aQ
	goto z
A:
	P = aS
	goto B
C:
	Q = aV
	goto D
E:
	R = aX
	goto F
n:
	r = br
	goto o
r:
	X = bs
	goto s
}
func Fn18147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, c, aI, H, K, aJ, g, aK, L, aL, N, aM, aN, h, aO, O i
	var aP, P, aQ, aR, l, aS, Q, aT, aU, R, aV, s, n, aW, aX, o i
	var aY, aZ, a0, S, a1, a2, T, a3, t, a4, U, a5, a6, a7, a8, d i
	var V, W, a9, ba, w, X, Y, Z, aa, ab, bb, bc, ac, bd, be, ad i
	var bf, x, ae, bg, y, bh, bi, bj, bk, af, bl, bm, bn, bo, z, A i
	var q, ag, C, bp, ah, bq, ai, aj, br, D, bs, r, bt, bu, ak, bv i
	var bw, al, bx, E, by, bz, bA, bB, bC, bD, bE, am, bF, bG, an, bH i
	var bI, ao, bJ, F, bK, bL, ap, bM, aq, ar, as, at, au, bN, bO, bP i
	var av, bQ, G, bR, bS, aw, bT, bU, ax, bV, e, bW, ay, bX, az, aA i
	var aB, aC, aD, bY, f, bZ, aE, b0, b1, aF, b2 i
	var b3, aG, b4, b5 j
	aH = m.G0
	c = aH - 464
	m.G0 = c
	base.MemoryFill(m, c+368, i(0), i(80))
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(aI)
	H = 80
	*I(p.Add(a, v(u(c))+360)) = H
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = K
	*I(p.Add(a, v(u(c))+352)) = H
	*I(p.Add(a, v(u(c))+348)) = c + 368
	aJ = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+384)), 0, 4)))
	aK = 0
	*B(p.Add(a, v(u(c))+344)) = b(aK)
	L = 17
	*I(p.Add(a, v(u(c))+340)) = L
	*I(p.Add(a, v(u(c))+336)) = K
	*I(p.Add(a, v(u(c))+332)) = L
	*I(p.Add(a, v(u(c))+328)) = c + 308
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 144, 4)))
	h = m.T0[aN].(func(*base.Module, i, i) i)(m, N, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if h != 0 {
		goto j
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O == 0 {
		goto k
	}
e:
	f = 0
c:
	bZ = i(*B(p.Add(a, v(u(c))+344)))
	if bZ != 1 {
		goto l
	}
	aE = 0
	*I(p.Add(a, v(u(c))+340)) = aE
	*B(p.Add(a, v(u(c))+344)) = b(aE)
	b0 = *I(p.Add(a, v(u(c))+328))
	Fn9058(m, b0)
	a = m.M
l:
	b1 = i(*B(p.Add(a, v(u(c))+364)))
	if b1 != 1 {
		goto m
	}
	aF = 0
	*I(p.Add(a, v(u(c))+360)) = aF
	*B(p.Add(a, v(u(c))+364)) = b(aF)
	b2 = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, b2)
	a = m.M
m:
	m.G0 = c + 464
	return f
a:
	bW = i(*B(p.Add(a, v(u(c))+292)))
	if bW != 1 {
		goto n
	}
	ay = 0
	*I(p.Add(a, v(u(c))+288)) = ay
	*B(p.Add(a, v(u(c))+292)) = b(ay)
	bX = *I(p.Add(a, v(u(c))+276))
	Fn9058(m, bX)
	a = m.M
n:
	*I(p.Add(a, v(u(c))+20)) = c + 296
	az = c + 20
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if aB == 0 {
		goto o
	}
	Fn14958(m, aA, aB)
	a = m.M
	aC = *I(p.Add(a, u(az)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	Fn9018(m, aD, bY-aD)
	a = m.M
o:
	f = e
	goto c
f:
	e = 0
	goto a
b:
	bR = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 1))))
	if bS != 1 {
		goto p
	}
	aw = 0
	*I(p.Add(a, v(u(c))+340)) = aw
	*B(p.Add(a, v(u(c))+344)) = b(aw)
	bT = *I(p.Add(a, v(u(c))+328))
	Fn9058(m, bT)
	a = m.M
p:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bU != 1 {
		goto q
	}
	ax = 0
	*I(p.Add(a, v(u(c))+360)) = ax
	*B(p.Add(a, v(u(c))+364)) = b(ax)
	bV = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bV)
	a = m.M
q:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	return 0
k:
	bO = *I(p.Add(a, v(u(l0))+44))
	bP = i(*B(p.Add(a, v(u(l0))+40)))
	if bP != 1 {
		goto r
	}
	av = 0
	*I(p.Add(a, v(u(l0))+36)) = av
	*B(p.Add(a, v(u(l0))+40)) = b(av)
	bQ = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bQ)
	a = m.M
r:
	G = 0
	*B(p.Add(a, v(u(l0))+40)) = b(G)
	*I(p.Add(a, v(u(l0))+36)) = G
	*I(p.Add(a, v(u(l0))+28)) = G
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bO
	f = l0 + 24
	goto c
j:
	aP = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 144, 4)))
	l = m.T0[aR].(func(*base.Module, i, i) i)(m, P, c+348)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if l != 0 {
		goto s
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		goto e
	}
	aT = *I(p.Add(a, v(u(l0))+44))
	aU = i(*B(p.Add(a, v(u(l0))+40)))
	if aU != 1 {
		goto t
	}
	R = 0
	*I(p.Add(a, v(u(l0))+36)) = R
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	aV = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aV)
	a = m.M
t:
	s = 0
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	*I(p.Add(a, v(u(l0))+36)) = s
	*I(p.Add(a, v(u(l0))+28)) = s
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aT
	f = l0 + 24
	goto c
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1700, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	aX = *I(p.Add(a, v(u(l0))+116))
	o = l0 + 106
	aY = Fn18148(m, c+308, n, aW, aX, 70296, g, o)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if a0 != 1 {
		goto u
	}
	S = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	if S != 0 {
		goto e
	}
	a1 = *I(p.Add(a, v(u(l0))+44))
	a2 = i(*B(p.Add(a, v(u(l0))+40)))
	if a2 != 1 {
		goto v
	}
	T = 0
	*I(p.Add(a, v(u(l0))+36)) = T
	*B(p.Add(a, v(u(l0))+40)) = b(T)
	a3 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a3)
	a = m.M
v:
	t = 0
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	*I(p.Add(a, v(u(l0))+36)) = t
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a1
	f = l0 + 24
	goto c
u:
	*I(p.Add(a, v(u(c))+304)) = 0
	*J(p.Add(a, v(u(c))+296)) = 0
	base.MemoryFill(m, c+20, i(0), i(256))
	a4 = 0
	*B(p.Add(a, v(u(c))+292)) = b(a4)
	U = 256
	*I(p.Add(a, v(u(c))+288)) = U
	*I(p.Add(a, v(u(c))+280)) = U
	a5 = *I(p.Add(a, k[2]))
	*I(p.Add(a, v(u(c))+284)) = a5
	*I(p.Add(a, v(u(c))+276)) = c + 20
	a6 = *I(p.Add(a, v(u(l0))+128))
	a7 = *I(p.Add(a, v(u(l0))+116))
	Fn18149(m, c+8, c+20, a6, a7, 70296, o)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	d = c + 296
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if V == 0 {
		goto w
	}
	Fn14958(m, d, V)
	a = m.M
	W = *I(p.Add(a, u(d)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, W, a9-W)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
	*J(p.Add(a, u(d))) = 0
w:
	ba = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+296)) = ba
	b3 = *J(p.Add(a, v(u(c))+12))
	w = 0
	*I(p.Add(a, v(u(c))+16)) = w
	*J(p.Add(a, v(u(c))+300)) = b3
	*J(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = c + 8
	X = c + 460
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == w {
		goto x
	}
	Fn14958(m, Y, Z)
	a = m.M
	aa = *I(p.Add(a, u(X)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn9018(m, ab, bb-ab)
	a = m.M
x:
	bc = i(*B(p.Add(a, u(o))))
	if bc != 1 {
		goto y
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		e = w
		goto a
	}
	bd = *I(p.Add(a, v(u(l0))+44))
	be = i(*B(p.Add(a, v(u(l0))+40)))
	if be != 1 {
		goto z
	}
	ad = 0
	*I(p.Add(a, v(u(l0))+36)) = ad
	*B(p.Add(a, v(u(l0))+40)) = b(ad)
	bf = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bf)
	a = m.M
z:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bd
	e = l0 + 24
	goto a
d:
	bK = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 1))))
	if bL != 1 {
		goto A
	}
	ap = 0
	*I(p.Add(a, v(u(c))+288)) = ap
	*B(p.Add(a, v(u(c))+292)) = b(ap)
	bM = *I(p.Add(a, v(u(c))+276))
	Fn9058(m, bM)
	a = m.M
A:
	*I(p.Add(a, v(u(c))+20)) = c + 296
	aq = c + 20
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if as == 0 {
		goto B
	}
	Fn14958(m, ar, as)
	a = m.M
	at = *I(p.Add(a, u(aq)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn9018(m, au, bN-au)
	a = m.M
B:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto b
y:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bg = Fn52391(m, n)
	a = m.M
	y = Fn2803(m, bg)
	a = m.M
	if 1 < u(y) {
		goto C
	}
	aG = base.I64_extend_i32_u(ae)
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 15060140
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bj = *I(p.Add(a, k[3]))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+n<<2)), 0, 4)))
	af = i(u(bk) >> 3)
	if u(bi) <= u(af) {
		goto g
	}
	bl = *I(p.Add(a, v(u(c))+300))
	bm = *I(p.Add(a, v(u(c))+296))
	if bl != bm {
		goto g
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 52, 4)))
	z = 3237
	A = 0
	q = -40
E:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[4]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[5]))), 0, 4)))
	if z < C {
		goto h
	}
	if ag+C <= z {
		goto h
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	ah = 2
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+(z-C)<<(uint(ah)%32)+A<<(uint(ah)%32))), 0, 4)))
	aj = bq
F:
	*I(p.Add(a, u(c))) = af
	Fn25222(m, g, 1, 3237, aj, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
g:
	D = l0 + 160
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	r = base.I32_wrap_i64(aG)
	if u(r) < u(bs) {
		goto i
	}
	bt = Fn28750(m, D, r)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if bt == 0 {
		goto i
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	if ak != 0 {
		goto f
	}
	bv = *I(p.Add(a, v(u(l0))+44))
	bw = i(*B(p.Add(a, v(u(l0))+40)))
	if bw != 1 {
		goto G
	}
	al = 0
	*I(p.Add(a, v(u(l0))+36)) = al
	*B(p.Add(a, v(u(l0))+40)) = b(al)
	bx = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bx)
	a = m.M
G:
	E = 0
	*B(p.Add(a, v(u(l0))+40)) = b(E)
	*I(p.Add(a, v(u(l0))+36)) = E
	*I(p.Add(a, v(u(l0))+28)) = E
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bv
	e = l0 + 24
	goto a
C:
	bh = base.I32_div_u_s(ae, y)
	aG = (base.I64_extend_i32_u(bh) + 1) * base.I64_extend_i32_u(y)
	goto D
H:
	aj = 433701
	goto F
h:
	ai = q + 4
	if ai != 0 {
		A = ag + A
		q = ai
		goto E
	}
	goto H
i:
	by = *I(p.Add(a, u(h)))
	bz = *I(p.Add(a, v(u(h))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bB = *I(p.Add(a, u(l)))
	bC = *I(p.Add(a, v(u(l))+4))
	bD = *I(p.Add(a, v(u(c))+300))
	bE = *I(p.Add(a, v(u(c))+296))
	if bD == bE {
		goto I
	}
	am = c + 296
J:
	bF = Fn52390(m, by, bz, bA, bB, bC, n, aY, 1, am)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	if bF != r {
		goto K
	}
	*I(p.Add(a, v(u(l0))+164)) = r
	e = D
	goto a
I:
	am = 0
	goto J
K:
	an = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(an)
	if an != 0 {
		goto f
	}
	bH = *I(p.Add(a, v(u(l0))+44))
	bI = i(*B(p.Add(a, v(u(l0))+40)))
	if bI != 1 {
		goto L
	}
	ao = 0
	*I(p.Add(a, v(u(l0))+36)) = ao
	*B(p.Add(a, v(u(l0))+40)) = b(ao)
	bJ = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bJ)
	a = m.M
L:
	F = 0
	*B(p.Add(a, v(u(l0))+40)) = b(F)
	*I(p.Add(a, v(u(l0))+36)) = F
	*I(p.Add(a, v(u(l0))+28)) = F
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bH
	e = l0 + 24
	goto a
}
func Fn18944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, n, ai, aj, E, o, ak, t, F, q, G, H, r, K, w i
	var al, x, am, c, an, ao, ap, k, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, L, aB, aC, aD, aE, aF, N, O, P, y, Q, f, aG i
	var aH, aI, aJ, aK, aL, R, aM, g, aN, aO, aP, aQ, aR, aS, h, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, T, l, s, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, z, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, U, bs, V, bt, bu, bv, bw, W, bx, X i
	var Y, by, Z, bz, bA, bB, bC, bD, e i
	var bE, bF, aa, ab j
	var A, bG, ac, C, bH, bI, bJ, ad, ae, bK, bL, af, ag d
	ah = m.G0
	b = ah - 48
	m.G0 = b
	n = 1
	ai = Fn18721(m, l0, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = n
		goto c
	}
	E = 8
	o = Fn9646(m, b+E, 113420)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = l1 + 12
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+E)), 4, 4)))
	if F == 0 {
		goto e
	}
	q = F
	G = t
h:
	H = Fn28863(m, q, q+16, o)
	a = m.M
	if H != 0 {
		goto i
	}
	r = q
j:
	if H != 0 {
		goto k
	}
	K = 0
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q+K)), 0, 4)))
	if w != 0 {
		q = w
		G = r
		goto h
	}
	if r == t {
		goto e
	}
	al = Fn28863(m, w, o, r+16)
	a = m.M
	if al == 0 {
		x = r
		goto m
	}
e:
	x = t
m:
	if x != l1+12 {
		goto n
	}
	c = 0
o:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, u(o)))
	ap = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
p:
	if c != 0 {
		goto q
	}
	k = Fn9646(m, b+8, 113420)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn18711(m, l2, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto r
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bB {
		e = n
		goto c
	}
	bC = *I(p.Add(a, u(k)))
	bD = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
	e = n
c:
	m.G0 = b + 48
	return e
a:
	return 0
i:
	r = G
	goto j
k:
	K = 4
	goto l
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	c = am
	goto o
q:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 7 {
		goto s
	}
	Fn18714(m, l2, c, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = n
	goto c
r:
	as = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto t
	}
	au = *I(p.Add(a, u(k)))
	av = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
s:
	L = l0 + 72
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aC = *I(p.Add(a, v(u(c))+8))
	aD = Fn18934(m, L, (aB-aC)>>2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		e = n
		goto c
	}
	aF = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+8))
	if aF == N {
		goto f
	}
	O = 0
	P = N
	y = O
	Q = O
u:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P+y)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 7 {
		goto v
	}
	Fn18714(m, l2, f, 16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	e = 1
	goto c
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if Y != 0 {
		goto w
	}
	Fn18709(m, l2, 36)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = n
	goto c
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	R = *I(p.Add(a, v(u(f))+8))
	if 15 < u(aL-R) {
		goto x
	}
	Fn18714(m, l2, f, 18)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
x:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 4 {
		goto y
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
y:
	aS = *I(p.Add(a, v(u(f))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 3 {
		goto z
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	ab = bF
A:
	T = *I(p.Add(a, v(u(f))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 4 {
		goto B
	}
	Fn18714(m, l2, s, 16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
z:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if aX != 0 {
		goto g
	}
	aY = *I(p.Add(a, u(h)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 2 {
		goto g
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if 0 < aa {
		ab = aa
		goto A
	}
	Fn18714(m, l2, h, 26)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
g:
	Fn18714(m, l2, h, 16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
B:
	A = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 4 {
		goto C
	}
	Fn18714(m, l2, l, 16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
C:
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = bG
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(ac, d(0)) != 0 {
		goto D
	}
	if base.F64_gt(ac, d(1)) == 0 {
		goto E
	}
D:
	Fn18714(m, l2, g, 25)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
E:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bf == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if z == 0 {
		goto d
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 28, 4)))
	bi = m.T0[bh].(func(*base.Module, i, d) i)(m, z, A)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto F
	}
	bk = *I(p.Add(a, u(l2)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8964, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 72, 4)))
	if bm != 3 {
		goto d
	}
F:
	Fn18714(m, l2, s, 28)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
d:
	bo = Fn18689(m, l2, b+40)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto G
	}
	Fn18714(m, l2, l, 28)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
G:
	C = *D(p.Add(a, v(u(b))+40))
	if base.F64_lt(A, C) == 0 {
		goto H
	}
	Fn18714(m, l2, l, 31)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
H:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if U != 0 {
		goto I
	}
	bH = *D(p.Add(a, v(u(g))+8))
	ae = bH
J:
	*J(p.Add(a, v(u(b))+32)) = ab
	*D(p.Add(a, v(u(b))+24)) = ae
	*D(p.Add(a, v(u(b))+16)) = A
	*D(p.Add(a, v(u(b))+8)) = C
	bv = Fn18935(m, L, b+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	W = Q + 1
	bx = *I(p.Add(a, v(u(c))+12))
	X = *I(p.Add(a, v(u(c))+8))
	if u((bx-X)>>2) <= u(W) {
		goto f
	}
	P = X
	y = y + 4
	Q = W
	goto u
I:
	bs = *I(p.Add(a, v(u(l0))+76))
	V = bs + U<<5
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(V+-24)), 0, 8)))
	if base.F64_lt(bI, C) != 0 {
		goto K
	}
	Fn18714(m, l2, l, 30)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
K:
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(V+-16)), 0, 8)))
	ad = *D(p.Add(a, v(u(g))+8))
	if base.F64_ge(bJ, ad) == 0 {
		ae = ad
		goto J
	}
	Fn18714(m, l2, g, 32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	Z = 1
	bz = *I(p.Add(a, v(u(l0))+76))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(bz+Y<<5+-16)), 0, 8)))
	bL = *D(p.Add(a, v(u(l0))+16))
	af = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bK, bL))), d(-1))
	ag = d(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != Z {
		e = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = Z
	goto c
}
func Fn23090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, y, z, P, Q, R, T, f, W, X, g, Y, Z, h, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, l, ak, al, n, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, r, aD i
	var aE, s, aF, aG, aH, A, d, aI, B, aJ, aK, t, aL, aM, aN, C i
	var e, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, w, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, D i
	var E, F, G, bg, bh, bi, bj, bk, bl, bm, bn, bo, q, H, J, K i
	var bp, bq, L, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, o, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var x, bT, bU, N i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 j
	_, _, _, _, _ = bt, bv, bI, bT, b2
	O = m.G0
	b = O - 112
	m.G0 = b
	y = 5
	if l1 == 1 {
		goto k
	}
	z = 6
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	R = Fn23147(m, l0, z, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if R != 0 {
		N = y
		goto m
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = f
	base.MemoryFill(m, b+68, i(0), i(40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = W
	*I(p.Add(a, v(u(f))+184)) = b + 64
	*I(p.Add(a, v(u(b))+60)) = 0
	if l1 != 1 {
		goto n
	}
	X = *I(p.Add(a, u(l2)))
	g = Fn11138(m, b+12, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l2))+8))
	h = Fn11138(m, b+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	ab = Fn47050(m, f, g, h, b+60)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto p
	}
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
p:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aB {
		goto q
	}
	aC = *I(p.Add(a, u(g)))
	Fn9058(m, aC)
	a = m.M
q:
	if ab == 0 {
		goto h
	}
r:
	x = 8
i:
	bT = Fn46843(m, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	N = x
m:
	m.G0 = b + 112
	return N
k:
	z = y
	goto l
e:
	return 0
c:
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bK {
		goto s
	}
	bL = *I(p.Add(a, v(u(c))+24))
	bM = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
s:
	bN = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bN {
		goto t
	}
	bO = *I(p.Add(a, v(u(c))+12))
	bP = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
t:
	bQ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bQ {
		goto u
	}
	bR = *I(p.Add(a, u(c)))
	bS = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
u:
	x = o
	goto i
v:
	o = 5
	goto c
b:
	bH = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bI = Fn46843(m, b+64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto e
h:
	r = *I(p.Add(a, v(u(b))+60))
	if r != 0 {
		goto w
	}
	x = 2
	goto i
n:
	aj = *I(p.Add(a, u(l2)))
	l = Fn11138(m, b+12, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l2))+8))
	n = Fn11138(m, b+48, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto j
	}
	an = Fn47051(m, f, l, n, b+60)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto x
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < av {
		goto y
	}
	aw = *I(p.Add(a, u(n)))
	Fn9058(m, aw)
	a = m.M
y:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ax {
		goto z
	}
	ay = *I(p.Add(a, u(l)))
	Fn9058(m, ay)
	a = m.M
z:
	if an != 0 {
		goto r
	}
	goto h
g:
	ag = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ah {
		goto A
	}
	ai = *I(p.Add(a, u(g)))
	Fn9058(m, ai)
	a = m.M
A:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto b
o:
	ad = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ae {
		goto B
	}
	af = *I(p.Add(a, u(h)))
	Fn9058(m, af)
	a = m.M
B:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto g
j:
	as = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < at {
		goto C
	}
	au = *I(p.Add(a, u(l)))
	Fn9058(m, au)
	a = m.M
C:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
x:
	ap = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aq {
		goto D
	}
	ar = *I(p.Add(a, u(n)))
	Fn9058(m, ar)
	a = m.M
D:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto j
w:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 128, 4)))
	s = m.T0[aE].(func(*base.Module, i) i)(m, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if aH < 0 {
		goto E
	}
	A = s
F:
	d = Fn9646(m, b+48, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(b))+60))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 132, 4)))
	t = m.T0[aK].(func(*base.Module, i) i)(m, B)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if aN < 0 {
		goto G
	}
	C = t
H:
	e = Fn9646(m, b, C)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	c = Fn15510(m, b+12, d, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto I
	}
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aY {
		goto J
	}
	aZ = *I(p.Add(a, u(e)))
	a0 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
J:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a1 {
		goto K
	}
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
K:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	w = 1
	a5 = Fn15662(m, a4, c, 17821784, w, w, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto L
	}
	o = 8
	goto c
E:
	A = aG
	goto F
f:
	aU = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aV {
		goto M
	}
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto b
G:
	C = aM
	goto H
I:
	aQ = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aR {
		goto N
	}
	aS = *I(p.Add(a, u(e)))
	aT = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto f
a:
	bx = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < by {
		goto O
	}
	bz = *I(p.Add(a, v(u(c))+24))
	bA = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
O:
	bB = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bB {
		goto P
	}
	bC = *I(p.Add(a, v(u(c))+12))
	bD = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
P:
	bE = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bE {
		goto Q
	}
	bF = *I(p.Add(a, u(c)))
	bG = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto b
L:
	a7 = *I(p.Add(a, v(u(l0))+1028))
	a8 = *I(p.Add(a, v(u(b))+60))
	a9 = Fn47041(m, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto d
	}
	if l1 != 1 {
		goto R
	}
	bb = Fn18584(m, l0, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto d
	}
R:
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if bd == 1 {
		goto S
	}
	be = *I(p.Add(a, u(l2)))
	Fn43759(m, l0, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	E = 1
	*I(p.Add(a, v(u(l0))+v(k[6]))) = E
	F = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = E
	G = 1
	bg = *I(p.Add(a, v(u(l0))+1032))
	bh = *I(p.Add(a, v(u(l0))+1036))
	bi = Fn26993(m, l0, G, bg, bh, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto T
	}
	*I(p.Add(a, v(u(l0))+1640)) = F
	if D != 2 {
		goto U
	}
	*I(p.Add(a, v(u(l0))+v(k[6]))) = 2
U:
	if bi != 0 {
		goto d
	}
S:
	bl = Fn28316(m, l0, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto d
	}
	bn = Fn28312(m, l0, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto d
	}
	q = 0
	b2 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, q, i(17902208), 8))), base.Ui64(j(1))))
	if l1 == 1 {
		goto V
	}
	H = 6344
W:
	J = l0 + H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		o = q
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	L = Fn23186(m, K, bp, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+48)) = L
	if L == 0 {
		o = q
		goto c
	}
	Fn23188(m, J, b+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = q
	goto c
d:
	bt = Fn28317(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn28314(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto v
T:
	bk = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = F
	if D != 2 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
X:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
V:
	H = 6348
	goto W
}
func Fn25304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ai, e, aj, F, x, G, ak, al, l, H, am, an, ao, n, K, ap i
	var g, o, aq, ar, y, L, as, N, c, at, au, av, aw, ax, ay, az i
	var aA, aB, O, aC, aD, aE, aF, aG, aH, aI, aJ, P, aK, aL, aM, aN i
	var z, A, C, aO, aP, aQ, aR, aS, Q, aT, aU, aV, aW, aX, aY, aZ i
	var R, a0, a1, f, d, q, S, T, a2, a3, U, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var k, bp, bq, br, bs, V, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, r, D, bL, bM, bN, bO, bP, bQ i
	var bR, s, E, W, X, Y, Z, bS, aa, ab, ac, t, bT, bU, ad, bV i
	var h, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, ae, b9 i
	var ca, cb, cc, af, cd, ce, cf, ag, w i
	var ah, cg, ch, ci, cj j
	_ = bQ
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	F = i(u(aj) >> 1)
	*I(p.Add(a, v(u(l4))+8)) = F
	*I(p.Add(a, v(u(l4))+4)) = F
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x != G {
		goto i
	}
	w = 0
c:
	m.G0 = e + 32
	return w
i:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = x
	H = 0
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak+al<<2+i(u(l)>>6)&67108860)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+l&255<<2)), 0, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 109, 1))))
	n = H + ao
	K = l + 1
	if G != K {
		l = K
		H = n
		goto j
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = 0
	o = x
k:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, v(u(l0))+20))
	y = 2
	L = i(u(o)>>8) << (uint(y) % 32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq+ar<<(uint(y)%32)+L)), 0, 4)))
	N = o & 255 << (uint(y) % 32)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(as+N)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 116, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 2 {
		goto d
	}
	ax = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 672, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 54 {
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 260, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 252, 4)))
	m.T0[aH].(func(*base.Module, i, i))(m, O, aE)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(c))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 288, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i) i)(m, P, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aM
	z = l2 + 160
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if C == 0 {
		z = A
		goto e
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 80, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, c, C, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		z = A
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 260, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 252, 4)))
	m.T0[aY].(func(*base.Module, i, i))(m, Q, aV)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = Fn9798(m, 168)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	f = *I(p.Add(a, v(u(e))+16))
	d = Fn12990(m, R)
	a = m.M
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ah
	q = 1
	*I(p.Add(a, v(u(d))+136)) = q
	*B(p.Add(a, v(u(d))+132)) = b(q)
	*I(p.Add(a, v(u(d))+128)) = q
	*I(p.Add(a, v(u(d))+112)) = 0
	*I(p.Add(a, v(u(d))+120)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = 2147483647
	*I(p.Add(a, v(u(d))+160)) = a1
	*I(p.Add(a, u(d))) = 9917552
	*I(p.Add(a, v(u(d))+116)) = d + 120
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(S)
	cg = *J(p.Add(a, v(u(f))+56))
	*J(p.Add(a, v(u(d))+56)) = cg
	T = 64
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+T)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 1))) = b(a2)
	a3 = i(*B(p.Add(a, v(u(f))+98)))
	*B(p.Add(a, v(u(d))+98)) = b(a3)
	U = 52
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f+U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 4))) = a4
	ch = *J(p.Add(a, v(u(f))+44))
	*J(p.Add(a, v(u(d))+44)) = ch
	a5 = *I(p.Add(a, v(u(f))+80))
	*I(p.Add(a, v(u(d))+80)) = a5
	a6 = i(*B(p.Add(a, v(u(f))+104)))
	*B(p.Add(a, v(u(d))+104)) = b(a6)
	a7 = i(*B(p.Add(a, v(u(f))+107)))
	*B(p.Add(a, v(u(d))+107)) = b(a7)
	a8 = i(*B(p.Add(a, v(u(f))+109)))
	*B(p.Add(a, v(u(d))+109)) = b(a8)
	a9 = S | 16
	*B(p.Add(a, v(u(d))+111)) = b(a9)
	*B(p.Add(a, v(u(d))+105)) = b(q)
	*I(p.Add(a, v(u(e))+16)) = d
	*I(p.Add(a, v(u(e))+12)) = d
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 300, 4)))
	bb = Fn25306(m, ba+464, e+12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto b
	}
	bd = *I(p.Add(a, v(u(e))+16))
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 103, 1))) = b(be)
	bf = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 116, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 2 {
		k = c
		goto f
	}
	bj = *I(p.Add(a, u(c)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 672, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 54 {
		k = c
		goto f
	}
	bn = *I(p.Add(a, v(u(c))+116))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	k = bo
f:
	bp = i(*B(p.Add(a, v(u(c))+109)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 109, 1))) = b(bp)
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, v(u(l0))+20))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bq+br<<2+L)), 0, 4)))
	V = bs + N
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 16, 4)))
	if bu == 3 {
		goto l
	}
	Fn24138(m, l1, V, k)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = k
	bw = *I(p.Add(a, v(u(e))+16))
	D = bw
m:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 224, 4)))
	m.T0[bM].(func(*base.Module, i))(m, D)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, v(u(e))+16))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 109, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 109, 1))) = b(bP)
	bQ = Fn12335(m, l4, e+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	W = s - E
	if u(n) <= u(g) {
		goto n
	}
	Z = g ^ -1 - l5 + W
o:
	bS = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+Z<<2)), 0, 4))) = bS
	aa = 1
	ab = o + aa
	if ab != s {
		g = g + aa
		o = ab
		goto k
	}
	ac = 0
	if s == E {
		w = ac
		goto c
	}
	t = E
p:
	bT = *I(p.Add(a, u(l0)))
	bU = *I(p.Add(a, v(u(l0))+20))
	ad = 2
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bT+bU<<(uint(ad)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bV+t&255<<(uint(ad)%32))), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 116, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 2 {
		goto q
	}
	b0 = *I(p.Add(a, u(h)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 672, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, h)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 54 {
		goto g
	}
q:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 111, 1))))
	if b4&16 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 10755904
	*I(p.Add(a, v(u(e))+24)) = 14773
	*I(p.Add(a, v(u(e))+20)) = l2
	*I(p.Add(a, v(u(e))+16)) = l1
	b5 = Fn26530(m, l1, h, e+16)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto r
	}
	cc = *I(p.Add(a, v(u(e))+28))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	if af == 0 {
		goto s
	}
	cd = *I(p.Add(a, v(u(e))+16))
	m.T0[af].(func(*base.Module, i))(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto t
	}
s:
	if b5 != 0 {
		goto b
	}
g:
	ag = t + 1
	if s != ag {
		t = ag
		goto p
	}
	w = ac
	goto c
b:
	w = 1
	goto c
d:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 596, 1))))
	if bx != 1 {
		goto h
	}
	by = *I(p.Add(a, v(u(l2))+156))
	if by != 0 {
		goto h
	}
	bz = *I(p.Add(a, u(c)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 188, 4)))
	ci = m.T0[bA].(func(*base.Module, i) j)(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ci&6917529027641081855 == 0 {
		goto u
	}
h:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if bC&16 == 0 {
		goto v
	}
u:
	bD = *I(p.Add(a, u(c)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 272, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	r = bF
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = r
	if r == 0 {
		goto b
	}
	D = r
	goto m
a:
	return 0
v:
	bH = *I(p.Add(a, u(c)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 288, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	r = bJ
	goto w
n:
	X = g - n
	if u(X) < u(W-(n+l5)) {
		goto x
	}
	Y = g
y:
	Z = Y
	goto o
x:
	Y = X
	goto y
r:
	b7 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	if ae == 0 {
		goto z
	}
	b9 = *I(p.Add(a, v(u(e))+16))
	m.T0[ae].(func(*base.Module, i))(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto A
	}
z:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
A:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, R, t, w, d, x, T, y, z, A, B, b, U, e, V i
	var C, W, X, Y, Z, aa, D, E, f, g, F, ab, ac, ad, h, k i
	var ae, af, ag, G, ah, ai, H, l, aj, K, n, L, ak, al, N, O i
	var o, q, P, am, an, ao, r, s, ap i
	var aq, ar j
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(R-t, i(12))
	d = w + 1
	if 357913942 <= u(d) {
		goto b
	}
	x = 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = base.I32_div_s(T-t, x)
	z = y << 1
	if u(d) < u(z) {
		goto c
	}
	A = d
d:
	if u(y) < 178956970 {
		goto e
	}
	B = 357913941
f:
	b = Fn25384(m, c+x, B, w, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if V < 0 {
		goto g
	}
	aq = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aq
	C = 8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 4))) = W
h:
	ag = *I(p.Add(a, v(u(b))+8))
	G = 12
	*I(p.Add(a, v(u(b))+8)) = ag + G
	ah = *I(p.Add(a, v(u(b))+4))
	ai = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, u(l0)))
	l = ai - H
	aj = base.I32_div_s(l, i(-12))
	K = ah + aj*G
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, K, H, l)
i:
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = n
	*I(p.Add(a, u(l0))) = K
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(l0))+4)) = L
	ak = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = al
	*I(p.Add(a, v(u(b))+12)) = ak
	*I(p.Add(a, u(b))) = n
	N = *I(p.Add(a, v(u(b))+4))
	O = *I(p.Add(a, v(u(b))+8))
	if N == O {
		goto j
	}
	o = O
k:
	q = o + -12
	*I(p.Add(a, v(u(b))+8)) = q
	P = -1
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+P)), 0, 1))))
	if am <= P {
		goto l
	}
	r = q
m:
	if N != r {
		o = r
		goto k
	}
j:
	s = *I(p.Add(a, u(b)))
	if s == 0 {
		goto n
	}
	ap = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, s, ap-s)
	a = m.M
n:
	m.G0 = c + 32
	return L
b:
	Fn25383(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = z
	goto d
e:
	B = A
	goto f
a:
	return 0
g:
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, e, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto h
	}
	aa = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if D == E {
		goto o
	}
	f = E
p:
	g = f + -12
	*I(p.Add(a, v(u(b))+8)) = g
	F = -1
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 1))))
	if ab <= F {
		goto q
	}
	h = g
r:
	if D != h {
		f = h
		goto p
	}
o:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto s
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, k, ae-k)
	a = m.M
s:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
q:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, ac)
	a = m.M
	ad = *I(p.Add(a, v(u(b))+8))
	h = ad
	goto r
l:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, an)
	a = m.M
	ao = *I(p.Add(a, v(u(b))+8))
	r = ao
	goto m
}
func Fn25624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, av, c, R, aw, S, ax, q, ay, az, aA, aB, r, g, d, T i
	var U, o, V, aC, aD, W, aE, X, aF, Y, aG, Z, aH, s, aI, aJ i
	var aK, aL, t, aM, w, x, aN, aO, aa, aP, ab, y, z, A, aQ, aR i
	var ac, aS, ad, aT, C, aU, aV, aW, aX, D, ae, af, E, ag, aY, ah i
	var aZ, F, a0, a1, a2, a3, h, a4, a5, ai, f, G, a6, a7, aj, a8 i
	var ak, a9, K, ba, bb, bc, bd, e, L, k, be, bf, bg, N, O, al i
	var am, an, ao, ap, aq, bh, bi, l, bj, bk, bl, bm, bn, bo, bp, bq i
	var n, br, ar, bs, as, bt, at, bu, P, bv, bw, bx, by, bz, bA, au i
	var bB i
	var bC j
	_, _, _, _, _, _, _ = aQ, a4, a6, bj, bl, bn, bp
	Q = 0
	av = m.G0
	c = av - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(Q)
	*I(p.Add(a, v(u(c))+24)) = Q
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aw = *I(p.Add(a, v(u(l0))+60))
	if R == aw {
		goto p
	}
	S = R + -4
	*I(p.Add(a, v(u(l0))+64)) = S
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	r = ax
h:
	g = l0 + 72
	d = r
d:
	T = 32
	if d&-5 == 9 {
		goto q
	}
	U = d
r:
	if d == 10 {
		goto s
	}
	o = U
t:
	if d == -2147483648 {
		n = o
		goto b
	}
	if o == l1 {
		n = o
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 108, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	W = m.T0[aD].(func(*base.Module, i, i) i)(m, V, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if W != 0 {
		y = W
		goto u
	}
	X = *I(p.Add(a, v(u(l0))+272))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 92, 4)))
	if aF != 2 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+64))
	aG = *I(p.Add(a, v(u(l0))+60))
	if Y == aG {
		goto v
	}
	Z = Y + -4
	*I(p.Add(a, v(u(l0))+64)) = Z
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	t = aH
w:
	if t == -2147483648 {
		goto e
	}
	aM = *I(p.Add(a, v(u(l0))+272))
	w = aM
	x = t
x:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	aa = m.T0[aO].(func(*base.Module, i, i) i)(m, w, x&255|d<<8&65280)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aa == 0 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = x
	*I(p.Add(a, v(u(l0))+64)) = ab + 4
	y = aa
u:
	if y == 1 {
		E = d
		goto i
	}
	z = d
	A = 1
y:
	if u(y) <= u(A) {
		E = z
		goto i
	}
	aQ = Fn9813(m, l2, base.I32_extend8_s(z))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+64))
	aS = *I(p.Add(a, v(u(l0))+60))
	if ac == aS {
		goto z
	}
	ad = ac + -4
	*I(p.Add(a, v(u(l0))+64)) = ad
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	D = aT
A:
	ae = -2147483648
	if D == ae {
		n = ae
		goto b
	}
	af = D
B:
	z = af
	A = A + 1
	goto y
a:
	bz = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bA != 1 {
		goto C
	}
	au = 0
	*I(p.Add(a, v(u(c))+24)) = au
	*B(p.Add(a, v(u(c))+28)) = b(au)
	bB = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bB)
	a = m.M
C:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	return 0
p:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if q != ay {
		*I(p.Add(a, v(u(l0))+88)) = q + 1
		az = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
		r = az
		goto h
	}
	aA = Fn52090(m, l0+72)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = aA
	goto h
q:
	U = T
	goto r
s:
	o = T
	goto t
f:
	as = *I(p.Add(a, v(u(l0))+64))
	bt = *I(p.Add(a, v(u(l0))+60))
	if as == bt {
		goto D
	}
	at = as + -4
	*I(p.Add(a, v(u(l0))+64)) = at
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	d = bu
	goto d
b:
	br = i(*B(p.Add(a, v(u(c))+28)))
	if br != 1 {
		goto E
	}
	ar = 0
	*I(p.Add(a, v(u(c))+24)) = ar
	*B(p.Add(a, v(u(c))+28)) = b(ar)
	bs = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bs)
	a = m.M
E:
	m.G0 = c + 32
	return n
j:
	f = h
	G = ai
k:
	switch G {
	case 0:
		goto F
	default:
	}
	if f == -2147483648 {
		n = f
		goto b
	}
	if f == 59 {
		goto G
	}
	a6 = Fn9813(m, c+12, base.I32_extend8_s(f))
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+64))
	a8 = *I(p.Add(a, v(u(l0))+60))
	if aj == a8 {
		goto H
	}
	ak = aj + -4
	*I(p.Add(a, v(u(l0))+64)) = ak
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	e = a9
l:
	if 13 < u(e) {
		L = e
		goto m
	}
	if i(1)<<(uint(e)%32)&9728 != 0 {
		goto I
	}
	L = e
m:
	f = L
	G = 1
	goto k
n:
	ai = 1
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
	n = -2147483648
	goto b
v:
	s = *I(p.Add(a, v(u(l0))+88))
	aI = *I(p.Add(a, v(u(l0))+92))
	if s != aI {
		*I(p.Add(a, v(u(l0))+88)) = s + 1
		aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
		w = X
		x = aJ
		goto x
	}
	aK = Fn52090(m, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = aK
	goto w
i:
	if E != 38 {
		goto J
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	ag = *I(p.Add(a, v(u(l0))+64))
	aY = *I(p.Add(a, v(u(l0))+60))
	if ag == aY {
		goto K
	}
	ah = ag + -4
	*I(p.Add(a, v(u(l0))+64)) = ah
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	h = aZ
o:
	if 13 < u(h) {
		goto n
	}
	if i(1)<<(uint(h)%32)&9728 == 0 {
		goto n
	}
	ai = 0
	goto j
z:
	C = *I(p.Add(a, v(u(l0))+88))
	aU = *I(p.Add(a, v(u(l0))+92))
	if C != aU {
		*I(p.Add(a, v(u(l0))+88)) = C + 1
		aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
		af = aV
		goto B
	}
	aW = Fn52090(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	D = aW
	goto A
J:
	a4 = Fn9813(m, l2, base.I32_extend8_s(E))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
K:
	F = *I(p.Add(a, v(u(l0))+88))
	a0 = *I(p.Add(a, v(u(l0))+92))
	if F != a0 {
		*I(p.Add(a, v(u(l0))+88)) = F + 1
		a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
		h = a1
		goto o
	}
	a2 = Fn52090(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = a2
	goto o
I:
	f = e
	G = 0
	goto k
G:
	k = *I(p.Add(a, v(u(c))+12))
	be = *I(p.Add(a, v(u(c))+16))
	switch be + -2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
g:
	bl = Fn9813(m, l2, 38)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn28763(m, l2, c+12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn9813(m, l2, 59)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
F:
	L = 32
	goto m
H:
	K = *I(p.Add(a, v(u(l0))+88))
	ba = *I(p.Add(a, v(u(l0))+92))
	if K != ba {
		*I(p.Add(a, v(u(l0))+88)) = K + 1
		bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
		e = bb
		goto l
	}
	bc = Fn52090(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = bc
	goto l
c:
	bj = Fn9813(m, l2, l)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto f
N:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bh != 1953461617 {
		goto O
	}
	l = 34
	goto c
M:
	N = k
	O = 250203
	al = 3
P:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if am != an {
		goto Q
	}
	ao = 1
	ap = al + -1
	if ap != 0 {
		N = N + ao
		O = O + ao
		al = ap
		goto P
	}
	aq = 0
R:
	if aq != 0 {
		goto g
	}
	l = 38
	goto c
L:
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if bf == 29799 {
		l = 62
		goto c
	}
	bg = i(*H(p.Add(a, u(k))))
	if bg != 29804 {
		goto g
	}
	l = 60
	goto c
Q:
	aq = am - an
	goto R
O:
	bi = *I(p.Add(a, u(k)))
	if bi != 1936683105 {
		goto g
	}
	l = 39
	goto c
D:
	P = *I(p.Add(a, v(u(l0))+88))
	bv = *I(p.Add(a, v(u(l0))+92))
	if P != bv {
		*I(p.Add(a, v(u(l0))+88)) = P + 1
		bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		d = bw
		goto d
	}
	bx = Fn52090(m, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = bx
	goto d
}
func Fn25788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aE, c, E, aF, V, aG, aH, W, aI, n, X, aJ, aK, aL, aM, Y i
	var r, aN, s, aO, F, aP, Z, t, aQ, aR, aS, aT, aa, aU, w, aV i
	var G, aW, aX, ab, aY, x, K, aZ, ac, L, N, f, y, a0, a1, a2 i
	var a3, O, a4, z, ad, ae, af, ag, ah, g, e, a5, a6, a7, ai, a8 i
	var a9, aj, ak, ba, bb, al, am, an, ao, bc, ap, P, Q, R, aq, ar i
	var l, bd, be, bf, bg, bh, as, bi, bj, bk, bl, bm i
	var bn, at, A, au, o, bo, bp, C, av, bq, S, aw, br, T, bs, ax j
	var ay, bt, bu j
	var k, q, az, bv, bw, bx, aA, by, bz, bA, aB, bB, bC, U, bD, bE d
	var bF, bG, bH, bI, bJ, bK, aC, aD, bL, bM, bN d
	_, _, _, _ = aG, aO, aQ, bi
	aE = m.G0
	c = aE - 240
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if E == 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aF == 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 244, 4)))
	if V == 0 {
		goto c
	}
	aG = Fn9639(m, V+56, 1560193, 24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 332, 4)))
	if W == 0 {
		goto h
	}
	aI = *I(p.Add(a, v(u(l2))+320))
	n = aI + 44
	X = W
i:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(n+-28)), 0, 8)))
	if 0 < bn {
		goto j
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	*I(p.Add(a, u(l4))) = aJ | aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(l4))+4)) = aL | aM
j:
	Y = X + -1
	if Y != 0 {
		n = n + 80
		X = Y
		goto i
	}
h:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = r
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = at
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	s = *I(p.Add(a, v(u(l5))+4))
	aO = base.B2i32(s < r)
	if s < r {
		goto k
	}
	F = l5 + 8
l:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if s < r {
		goto m
	}
	Z = s
n:
	t = F
o:
	if t != F+Z<<2 {
		goto p
	}
	aQ = Fn25778(m, l5, c+216)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(c))+220))
	if -1 < aS {
		goto q
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	Fn9058(m, aT)
	a = m.M
q:
	m.G0 = c + 240
	return
e:
	return
k:
	F = aN
	goto l
m:
	Z = aP
	goto n
a:
	bk = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if -1 < bl {
		goto r
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	Fn9058(m, bm)
	a = m.M
r:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto e
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aU = 256
	*H(p.Add(a, v(u(c))+214)) = h(aU)
	w = 0
s:
	if w == 2 {
		goto t
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+214+w)), 0, 1))))
	base.MemoryCopy(m, c+72, aa, i(136))
	A = *J(p.Add(a, v(u(c))+96))
	G = base.I32_wrap_i64(A)
	if A&1 == 0 {
		goto u
	}
	*J(p.Add(a, v(u(c))+64)) = 1
	x = G
	o = A
f:
	if o&1 == 0 {
		goto v
	}
	*J(p.Add(a, v(u(c))+64)) = o
	L = base.I32_wrap_i64(o)
g:
	N = aV & 1
	f = 0
	y = L
	k = d(0)
w:
	a0 = *I(p.Add(a, v(u(l2))+332))
	if u(f) < u(a0) {
		goto x
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = bo
	a1 = *I(p.Add(a, v(u(c))+76))
	bp = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bp
	a2 = Fn26021(m, l3, a1, c+8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = a2
	C = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+96)) = C
	O = 0
	if C == 1 {
		l = O
		goto b
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 336, 8)))
	if av == 1 {
		l = O
		goto b
	}
	if C&1 == 0 {
		goto y
	}
	l = base.B2i32(av&C != 1)
b:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 388, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 300, 4)))
	bf = *I(p.Add(a, v(u(l2))+332))
	*I(p.Add(a, v(u(c))+40)) = bf
	*I(p.Add(a, v(u(c))+36)) = l2 + 316
	*I(p.Add(a, v(u(c))+32)) = l0
	Fn13958(m, c+72, be, c+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if N == 0 {
		as = 9359917
		goto z
	}
	bh = 1
	*B(p.Add(a, v(u(c))+176)) = b(bh)
	bL = *D(p.Add(a, v(u(c))+136))
	*D(p.Add(a, v(u(c))+136)) = base.F64_add(k, bL)
	bM = *D(p.Add(a, v(u(c))+144))
	*D(p.Add(a, v(u(c))+144)) = base.F64_add(k, bM)
	bN = *D(p.Add(a, v(u(c))+152))
	*D(p.Add(a, v(u(c))+152)) = base.F64_add(k, bN)
	as = 238906
z:
	*J(p.Add(a, v(u(c))+16)) = 0
	bt = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = bt
	bi = Fn25784(m, l1, c+72, c+216, c, as)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l != 0 {
		w = w + 1
		goto s
	}
t:
	t = t + 4
	goto o
u:
	aW = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, v(u(c))+64)) = 1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ab = aX << 6
	if ab == 0 {
		x = G
		o = A
		goto f
	}
	Fn19048(m, c+64, aW, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	au = *J(p.Add(a, v(u(c))+96))
	x = base.I32_wrap_i64(au)
	o = au
	goto f
v:
	K = *I(p.Add(a, v(u(c))+64))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ac = aZ<<3 | 4
	if ac == 0 {
		L = K
		goto g
	}
	base.MemoryCopy(m, K, x, ac)
	L = K
	goto g
y:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ao == 0 {
		l = O
		goto b
	}
	bc = *I(p.Add(a, v(u(l2))+336))
	ap = 8
	P = bc + ap
	Q = y + ap
	R = ao + -1
A:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	aq = base.B2i32(ax&ay != 0)
	if ax&ay != 0 {
		l = aq
		goto b
	}
	ar = 8
	if R != 0 {
		P = P + ar
		Q = Q + ar
		R = R + -1
		goto A
	}
	l = aq
	goto b
x:
	a4 = *I(p.Add(a, v(u(l2))+320))
	z = a4 + f*80
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	if 0 < bq {
		an = y
		aD = k
		goto B
	}
	S = *J(p.Add(a, v(u(c))+64))
	if S&1 == 0 {
		goto C
	}
	aw = S | j(1)<<(uint(base.I64_extend_i32_u(f+1))%64)
	*J(p.Add(a, v(u(c))+64)) = aw
	af = base.I32_wrap_i64(aw)
D:
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = T
	q = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 56, 8)))
	az = base.F64_mul(q, d(0.1))
	*D(p.Add(a, v(u(c))+48)) = az
	*D(p.Add(a, v(u(c))+32)) = az
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	if ag == 0 {
		goto E
	}
	ah = *I(p.Add(a, v(u(z))+68))
	g = ah
F:
	e = c + 32
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	switch a5 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
d:
	al = g + 12
	if al != ah+ag*12 {
		g = al
		goto F
	}
E:
	bG = *D(p.Add(a, v(u(c))+128))
	bH = *D(p.Add(a, v(u(z))+24))
	*D(p.Add(a, v(u(c))+128)) = base.F64_mul(bG, bH)
	bI = *D(p.Add(a, v(u(c))+136))
	if N != 0 {
		goto J
	}
	am = c + 32
K:
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*D(p.Add(a, v(u(c))+136)) = base.F64_add(bI, bJ)
	bK = *D(p.Add(a, v(u(c))+56))
	if N != 0 {
		goto L
	}
	aC = k
M:
	an = af
	aD = aC
B:
	f = f + 1
	y = an
	k = aD
	goto w
C:
	ad = base.I32_wrap_i64(S)
	ae = ad + i(u(f)>>3)&536870904
	br = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	*J(p.Add(a, v(u(ae))+8)) = br | j(1)<<(uint(base.I64_extend_i32_u(f&63))%64)
	af = ad
	goto D
I:
	bb = *I(p.Add(a, u(g)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(U, bD)
	bE = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_add(U, bE)
	bF = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(e))+8)) = base.F64_add(U, bF)
	goto d
H:
	ba = *I(p.Add(a, u(g)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(ba)), 64, 8)))
	aB = base.F64_mul(q, bA)
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(e))) = base.F64_add(aB, bB)
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(aB, bC)
	goto d
G:
	a6 = *I(p.Add(a, v(u(l0))+1024))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 97, 1))))
	if a7 != 0 {
		goto N
	}
	ai = 8988
O:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ai)), 8, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bs = *J(p.Add(a, v(u(l0))+1360))
	if base.F64_lt(base.F64_mul(q, base.F64_convert_i32_s(a9)), base.F64_convert_i64_u(bs)) != 0 {
		goto P
	}
	aj = 40
Q:
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(a8+aj)), 0, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ak = *I(p.Add(a, u(g)))
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 56, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 64, 8)))
	*D(p.Add(a, v(u(e))+24)) = base.F64_add(bw, base.F64_add(base.F64_mul(bx, d(0.1)), aA))
	by = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_add(base.F64_mul(q, aA), by)
	bz = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(e))+16)) = base.F64_add(bz, base.F64_mul(bv, base.F64_add(q, d(0))))
	goto d
N:
	ai = 9000
	goto O
P:
	aj = 24
	goto Q
J:
	am = c + 48
	goto K
L:
	aC = base.F64_add(k, bK)
	goto M
}
func Fn26943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, c, f, ak, O, al, am, h, x, P, an, l, ao, ap, Q, aq i
	var ar, as, o, at, y, au, av, aw, d, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, z, aG, aH, aI, q, aJ, A, aK, aL, r, aM, aN, aO, aP i
	var R, S, aQ, C, aR, aS, aT, aU, aV, aW, aX, aY, D, aZ, s, a0 i
	var T, a1, a2, E, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, t i
	var be, V, bf, bg, W, bh, X, bi, bj, bk, w, e, Y, bl, Z, aa i
	var bm, bn, bo, bp, bq, br, bs, F, G, bt, bu, ab, K, ac, bv, bw i
	var bx, ad, by, bz, ae, bA, af, bB, bC, g, L, bD, ag, ah, ai, bE i
	var bF, bG, N, bH i
	var n, bI, bJ, bK j
	_, _, _, _, _, _, _, _, _, _, _ = am, aN, aW, aY, aZ, a2, bd, bg, bm, bo, bC
	aj = m.G0
	c = aj - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 2840
	*I(p.Add(a, v(u(c))+16)) = 503812
	f = l1 + 3240
	*I(p.Add(a, v(u(c))+12)) = f
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ak&15 != 0 {
		goto k
	}
	O = 0
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if al == O {
		goto l
	}
k:
	am = Fn9547(m, f, 0)
	a = m.M
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	P = *I(p.Add(a, v(u(h))+24))
	an = *I(p.Add(a, v(u(h))+20))
	l = *I(p.Add(a, u(h)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if ao != 0 {
		goto m
	}
	ap = base.AtomicLoad32_8u(m, l1, i(3296))
	if ap != 1 {
		goto b
	}
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Q == 0 {
		goto n
	}
	aq = *I(p.Add(a, v(u(l1))+v(k[7])))
	if aq != 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	ar = Fn9471(m, l, Q)
	a = m.M
	if ar != 0 {
		goto b
	}
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	y = *I(p.Add(a, v(u(o))+4))
	if u(at-y) < 56 {
		goto o
	}
	*I(p.Add(a, v(u(o))+4)) = y + 56
	d = y
p:
	if d == 0 {
		goto q
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = n
	*I(p.Add(a, u(d))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 15060140
	*J(p.Add(a, v(u(d))+40)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = n
q:
	ax = *I(p.Add(a, v(u(l1))+v(k[8])))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ax
	if l == 0 {
		goto r
	}
	ay = *I(p.Add(a, v(u(l0))+12))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn9478(m, l)
	a = m.M
	aB = Fn52155(m, az, l, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = aB
e:
	aE = i(*H(p.Add(a, v(u(l1))+v(k[9]))))
	if aE == 0 {
		goto f
	}
	if P != 0 {
		goto s
	}
	aF = *I(p.Add(a, v(u(h))+44))
	if aF == 0 {
		goto f
	}
s:
	z = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4260, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 60, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if aI == 0 {
		R = z
		goto g
	}
	q = *I(p.Add(a, v(u(z))+12))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	A = *I(p.Add(a, v(u(q))+4))
	if u(aJ-A) < 264 {
		goto t
	}
	*I(p.Add(a, v(u(q))+4)) = A + 264
	r = A
u:
	if r != 0 {
		goto v
	}
	D = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = D
	aZ = Fn9550(m, f)
	a = m.M
	s = l1 + 3128
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if a0&15 != 0 {
		goto w
	}
	T = 0
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if a1 == T {
		goto x
	}
w:
	a2 = Fn9547(m, s, 0)
	a = m.M
x:
	E = *I(p.Add(a, v(u(l1))+1072))
	if E == 0 {
		goto y
	}
	a3 = *I(p.Add(a, v(u(l0))+12))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 4)))
	a5 = Fn9478(m, E)
	a = m.M
	a6 = Fn52155(m, a4, E, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = a6
y:
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if a8 != 1053 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 476047
z:
	a9 = *I(p.Add(a, v(u(l1))+v(k[10])))
	*I(p.Add(a, v(u(d))+16)) = a9
	ba = *I(p.Add(a, v(u(l0))+12))
	bb = Fn26944(m, ba, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = bb
	bd = Fn9550(m, s)
	a = m.M
	t = l1 + 3156
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if be&15 != 0 {
		goto A
	}
	V = 0
	bf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(V), base.Ui32(i(10))))
	if bf == V {
		goto B
	}
A:
	bg = Fn9547(m, t, 0)
	a = m.M
B:
	W = *I(p.Add(a, v(u(l1))+1160))
	if W == 0 {
		goto C
	}
	bh = *I(p.Add(a, v(u(l1))+1156))
	w = bh
	e = W
i:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+24)) = Y
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9065, 1))))
	if bl != 1 {
		F = w
		G = e
		goto D
	}
	if e != 0 {
		goto E
	}
	Z = 860078
F:
	if e != 0 {
		goto G
	}
	aa = 6
H:
	bm = Fn28764(m, c+12, Z, aa)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if e == 0 {
		goto I
	}
	bo = Fn28764(m, c+12, w, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
I:
	bq = Fn9694(m, c+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	bs = *I(p.Add(a, v(u(c))+16))
	F = bq
	G = bs
D:
	if F == 0 {
		goto J
	}
	bt = *I(p.Add(a, v(u(l0))+12))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(G) < u(ab) {
		goto K
	}
	K = ab
L:
	ac = Fn52155(m, bu, F, K)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = ac
	bz = *I(p.Add(a, v(u(l1))+1736))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = bz
	if ac != 0 {
		goto M
	}
	ae = 0
N:
	*I(p.Add(a, v(u(d))+44)) = ae
J:
	bA = i(*B(p.Add(a, v(u(c))+28)))
	if bA != 1 {
		goto O
	}
	af = 0
	*I(p.Add(a, v(u(c))+24)) = af
	*B(p.Add(a, v(u(c))+28)) = b(af)
	bB = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bB)
	a = m.M
O:
	bC = Fn9550(m, t)
	a = m.M
	bK = *J(p.Add(a, v(u(l1))+v(k[11])))
	*J(p.Add(a, v(u(d))+8)) = bK
	g = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if L != bD {
		N = L
		goto P
	}
	ag = L << 1
	ah = 20
	if u(ah) < u(ag) {
		goto Q
	}
	ai = ah
R:
	bE = Fn26858(m, g, ai)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto j
	}
	bG = *I(p.Add(a, v(u(g))+8))
	N = bG
P:
	*I(p.Add(a, v(u(g))+8)) = N + 1
	bH = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+N<<2)), 0, 4))) = d
j:
	m.G0 = c + 32
	return
b:
	aY = Fn9550(m, f)
	a = m.M
	goto j
o:
	au = Fn52150(m, o, 56)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		d = au
		goto p
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	aV = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn12971(m, c+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
r:
	aD = *I(p.Add(a, v(u(l1))+v(k[7])))
	if aD != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 228345
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 228483
	goto e
g:
	if P != 0 {
		goto S
	}
	S = 9359917
T:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aQ != 0 {
		goto U
	}
	C = S
V:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aS = Fn9478(m, C)
	a = m.M
	aT = Fn52155(m, aR, C, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	D = aT
	goto h
f:
	aP = *I(p.Add(a, v(u(l0))+12))
	R = aP
	goto g
t:
	aK = Fn52150(m, q, 264)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	r = aK
	goto u
v:
	aM = i(*H(p.Add(a, v(u(l1))+v(k[9]))))
	*I(p.Add(a, v(u(c))+4)) = aM
	*I(p.Add(a, u(c))) = x
	aN = Fn9423(m, r, 262, 50992, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	D = r
	goto h
S:
	S = an
	goto T
U:
	C = x
	goto V
C:
	X = 0
	bi = base.AtomicLoad32_8u(m, l1, i(1060))
	if bi != 1 {
		w = X
		e = X
		goto i
	}
	bj = *I(p.Add(a, v(u(l1))+1032))
	bk = *I(p.Add(a, v(u(l1))+1036))
	w = bj
	e = bk
	goto i
d:
	bw = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bx != 1 {
		goto W
	}
	ad = 0
	*I(p.Add(a, v(u(c))+24)) = ad
	*B(p.Add(a, v(u(c))+28)) = b(ad)
	by = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, by)
	a = m.M
W:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
E:
	Z = 1547408
	goto F
G:
	aa = 8
	goto H
K:
	K = G
	goto L
M:
	ae = K
	goto N
Q:
	ai = ag
	goto R
}
func Fn27387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ay, az, aA, c, aB, o, w, f, aC, aD, R, S, aE, aF, aG, g i
	var T, aH, aI, aJ, A, U, aK, V, aL, C, D, aM, aN, W, aO, aP i
	var aQ, aR, aS, E, X, k, aT, aU, Y, aV, aW, aX, x, aY, aZ, a0 i
	var a1, q, a2, F, a3, a4, a5, Z, aa, G, ab, ac, a6, r, ad, a7 i
	var y, a8, a9, K, ae, af, ag, L, ah, ai, ba, s, aj, bb, z, bc i
	var bd, N, ak, l, be, bf, bg, al, O, bh, bi, am, bj, bk, bl, bm i
	var bn, bo, bp, an, ao, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, ap, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, n, P, bT, aq, ar, bU, bV, bW, bX, as, bY, t i
	var at, bZ, b0, b1, b2, au i
	var Q, av, aw, e, b3, b4, ax j
	_, _, _ = aQ, a3, bW
	ay = l6
	az = 0
	Q = 0
	aA = m.G0
	c = aA - 144
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = Q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 2))) = h(az)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = Q
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = aB
	*I(p.Add(a, v(u(c))+108)) = l2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	av = 32
	aw = base.I64_extend_i32_u(o)
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(w)<<(uint(av)%64) | aw
	f = *I(p.Add(a, v(u(o))+4))
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(f)<<(uint(av)%64) | aw
	if f == w {
		goto d
	}
	aC = *I(p.Add(a, u(o)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	R = 2
	S = aC + aD<<(uint(R)%32)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(f)>>6)&67108860)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+f&255<<(uint(R)%32))), 0, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 109, 1))))
	if aG != 1 {
		A = f
		goto c
	}
	g = f + 1
h:
	if w == g {
		goto i
	}
	T = 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(g)>>6)&67108860)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+g&255<<2)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 109, 1))))
	if aJ != T {
		goto j
	}
	g = g + T
	goto h
k:
	U = *I(p.Add(a, v(u(c))+4))
	aK = *I(p.Add(a, v(u(c))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	if U == V {
		goto l
	}
	aL = *I(p.Add(a, u(c)))
	C = U
	D = aL
m:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	W = 2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aN<<(uint(W)%32)+i(u(C)>>6)&67108860)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+C&255<<(uint(W)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = aP
	aQ = Fn12335(m, c+112, c+104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(c))+4))
	E = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, v(u(c))+12))
	k = aS + 1
n:
	if X != k {
		goto o
	}
	x = X
p:
	*I(p.Add(a, v(u(c))+4)) = x
	if x != V {
		C = x
		D = E
		goto m
	}
l:
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+380)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e
	a1 = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 2))) = h(a1)
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+89)), 0, 4))) = q
	*J(p.Add(a, v(u(c))+32)) = -1
	*B(p.Add(a, v(u(c))+72)) = b(q)
	*I(p.Add(a, v(u(c))+68)) = q
	a2 = 1
	*B(p.Add(a, v(u(c))+64)) = b(a2)
	*I(p.Add(a, v(u(c))+96)) = q
	*J(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(c))) = a0
	*J(p.Add(a, v(u(c))+40)) = e
	*J(p.Add(a, v(u(c))+76)) = e
	*I(p.Add(a, v(u(c))+86)) = q
	F = l0 + 24
	a3 = Fn25169(m, F, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto q
	}
	af = *I(p.Add(a, v(u(c))+8))
	if af == 0 {
		goto r
	}
	ag = 0
	L = ag
	ah = ag
	ai = af
s:
	ba = *I(p.Add(a, v(u(c))+4))
	s = ba + L
	aj = s + 16
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if bb != 1 {
		N = ai
		goto t
	}
	z = 0
	*B(p.Add(a, u(aj))) = b(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 4))) = z
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bc)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4))) = z
	*I(p.Add(a, u(s))) = z
	bd = *I(p.Add(a, v(u(c))+8))
	N = bd
t:
	ak = ah + 1
	if u(ak) < u(N) {
		L = L + 36
		ah = ak
		ai = N
		goto s
	}
r:
	l = 0
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 76, 4)))
	Fn26736(m, bf, F, c+112, l, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(ay)
	al = l7 ^ 1
	*B(p.Add(a, v(u(l0))+107)) = b(al)
	if l8 != 0 {
		d = l8
		goto e
	}
	O = *I(p.Add(a, v(u(l0))+4))
	if O == 0 {
		d = l8
		goto e
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 124, 4)))
	if bh == 0 {
		goto u
	}
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 1))) = b(bi)
u:
	am = *I(p.Add(a, v(u(O))+16))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		n = l
		goto b
	}
	bn = *I(p.Add(a, v(u(l0))+4))
	bo = Fn27388(m, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		n = l
		goto b
	}
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		n = l
		goto b
	}
	bu = *I(p.Add(a, v(u(an))+16))
	d = bu
e:
	if d == 0 {
		n = l
		goto b
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 2 {
		goto v
	}
	bz = *I(p.Add(a, u(d)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 3 {
		goto w
	}
v:
	bD = *I(p.Add(a, u(d)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 2 {
		goto x
	}
	ap = 1
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = ap
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(base.B2i32(0 < b4))
z:
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 110, 1))) = b(bJ)
f:
	bK = *I(p.Add(a, u(d)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 3 {
		goto A
	}
	bO = *I(p.Add(a, u(d)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 2 {
		n = l
		goto b
	}
A:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1395, 1))))
	n = i(u(bS&4) >> 2)
b:
	P = Fn27307(m, l1, F, c+112, 0, l3, 1, l4, -1, l5)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = P
	aq = base.B2i32(P == 0)
	if aq|al != 0 {
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 260, 4)))
	bW = m.T0[bV].(func(*base.Module, i, i) i)(m, ar, 25)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+128))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	if n|base.B2i32(bY == 0) != 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(as))+4))
	at = 0
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 468, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, i, i) i)(m, t, at, at)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 288, 4))) = 1
B:
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 260, 4))) = au
	*B(p.Add(a, v(u(t))+177)) = b(au)
g:
	m.G0 = c + 144
	return aq
d:
	goto k
c:
	*I(p.Add(a, v(u(c))+4)) = A
	goto d
j:
	A = g + 0
	goto c
i:
	A = w
	goto c
a:
	return 0
C:
	x = k
	goto p
o:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	Y = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT+aU<<(uint(Y)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+k&255<<(uint(Y)%32))), 0, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 109, 1))))
	if aX != 0 {
		k = k + 1
		goto n
	}
	goto C
q:
	a5 = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if Z == 0 {
		goto D
	}
	aa = 0
	G = aa
	ab = aa
	ac = Z
E:
	a6 = *I(p.Add(a, v(u(c))+4))
	r = a6 + G
	ad = r + 16
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if a7 != 1 {
		K = ac
		goto F
	}
	y = 0
	*B(p.Add(a, u(ad))) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = y
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = y
	*I(p.Add(a, u(r))) = y
	a9 = *I(p.Add(a, v(u(c))+8))
	K = a9
F:
	ae = ab + 1
	if u(ae) < u(K) {
		G = G + 36
		ab = ae
		ac = K
		goto E
	}
D:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
w:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	if ax < 1 {
		goto f
	}
	bH = *I(p.Add(a, v(u(d))+40))
	bI = *I(p.Add(a, v(u(d))+36))
	if u(bH+(bI^-1)) <= u(base.I32_wrap_i64(ax)) {
		goto f
	}
	goto z
x:
	ap = 2
	goto y
}
func Fn28085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, e, Q, x, R, y, T, U, V, W, X, Y, Z, r, z, aa i
	var ab, ac, ad, ae, af, A, ag, ah, C, ai, aj, ak, al, am, an, ao i
	var n, D, ap, aq, ar, E, as, o, b, g, q, at, au, av, aw, ax i
	var ay, az, aA, c, aB, F, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, s i
	var G, a1, a2, a3, a4, a5, a6, f, a7, a8, H, a9, ba, bb, bc, bd i
	var be, bf, t, bg, bh, J, bi, bj, bk, bl, bm, bn, bo, w, bp, bq i
	var K, br, bs, bt, bu, bv, bw, bx, L, N, by, bz, bA, bB, bC, bD i
	var O, bE, h, bF, bG, l, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, d i
	var bW, bX j
	_, _, _, _, _, _ = R, ah, a8, bh, bq, bD
	P = m.G0
	e = P - 32
	m.G0 = e
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14840800, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Q != x {
		r = x
		goto i
	}
	R = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	T = *I(p.Add(a, k[12]))
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, y, T, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto n
	}
	d = 4
c:
	m.G0 = e + 32
	return d
i:
	if r != 18 {
		A = r
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, z, 542566, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto o
	}
	d = 6
	goto c
n:
	Z = *I(p.Add(a, v(u(l0))+4))
	r = Z
	goto i
a:
	return 0
j:
	ag = *I(p.Add(a, k[13]))
	if A != ag {
		goto e
	}
	ah = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ai = *I(p.Add(a, k[14]))
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 32, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, C, ai, aj)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = -36
p:
	D = *I(p.Add(a, k[2]))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[15]))), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	E = m.T0[ar].(func(*base.Module, i, i, i) i)(m, D, ap, ao)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	if n != 0 {
		n = n + 4
		goto p
	}
q:
	if E != 0 {
		goto r
	}
	d = 10
	goto c
o:
	af = *I(p.Add(a, v(u(l0))+4))
	A = af
	goto j
f:
	d = 7
	goto c
e:
	d = 2
	goto c
r:
	o = *I(p.Add(a, k[2]))
	b = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 4 {
		goto s
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+at)), 0, 1))))
	if au != 112 {
		goto g
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+av)), 0, 1))))
	if aw != 114 {
		goto g
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+ax)), 0, 1))))
	if ay != 111 {
		goto g
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+az)), 0, 1))))
	if aA != 99 {
		f = 4
		goto d
	}
h:
	d = 3
	goto c
d:
	a7 = *I(p.Add(a, k[16]))
	if f != a7 {
		t = f
		goto t
	}
	a8 = 0
	H = *I(p.Add(a, k[2]))
	a9 = *I(p.Add(a, k[17]))
	ba = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 32, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, H, a9, ba)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto f
	}
	bf = *I(p.Add(a, v(u(l1))+4))
	t = bf
t:
	bg = *I(p.Add(a, k[18]))
	if t != bg {
		w = t
		goto u
	}
	bh = 0
	J = *I(p.Add(a, k[2]))
	bi = *I(p.Add(a, k[19]))
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i) i)(m, J, bi, bj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto f
	}
	bo = *I(p.Add(a, v(u(l1))+4))
	w = bo
u:
	bp = *I(p.Add(a, k[20]))
	if w != bp {
		L = w
		goto v
	}
	bq = 0
	K = *I(p.Add(a, k[2]))
	br = *I(p.Add(a, k[21]))
	bs = *I(p.Add(a, u(l1)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 32, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i) i)(m, K, br, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto f
	}
	bx = *I(p.Add(a, v(u(l1))+4))
	L = bx
v:
	if L != 13 {
		goto k
	}
	N = *I(p.Add(a, k[2]))
	by = *I(p.Add(a, u(l1)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 112, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 32, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i, i) i)(m, N, 462395, by)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto k
	}
	d = 8
	goto c
g:
	f = 4
	goto d
s:
	if u(g) < 5 {
		f = g
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aB)), 0, 1))))
	switch F + -101 {
	case 0:
		goto w
	case 1, 2:
		goto b
	case 3:
		goto x
	default:
	}
	if F != 116 {
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aQ)), 0, 1))))
	if aR != 105 {
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 1))))
	if aT != 109 {
		goto b
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aU)), 0, 1))))
	if aV == 101 {
		goto h
	}
b:
	if g != 11 {
		s = g
		goto y
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, o, 342530, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto l
	}
	a0 = *I(p.Add(a, v(u(l1))+4))
	s = a0
y:
	if s != 8 {
		f = s
		goto d
	}
	G = *I(p.Add(a, k[2]))
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, G, 342332, a1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto l
	}
	a6 = *I(p.Add(a, v(u(l1))+4))
	f = a6
	goto d
w:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aI)), 0, 1))))
	if aJ != 118 {
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aK)), 0, 1))))
	if aL != 101 {
		goto b
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 1))))
	if aN != 110 {
		goto b
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 1))))
	if aP == 116 {
		goto h
	}
	goto b
x:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 1))))
	if aD != 101 {
		goto b
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 1))))
	if aF != 108 {
		goto b
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aG)), 0, 1))))
	if aH == 112 {
		goto h
	}
	goto b
l:
	d = 5
	goto c
k:
	bD = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	bE = *I(p.Add(a, k[14]))
	h = Fn11138(m, e+20, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, u(l1)))
	l = Fn11138(m, e+8, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto m
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, O, h, l)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto z
	}
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bS {
		goto A
	}
	bT = *I(p.Add(a, u(l)))
	Fn9058(m, bT)
	a = m.M
A:
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bU {
		goto B
	}
	bV = *I(p.Add(a, u(h)))
	Fn9058(m, bV)
	a = m.M
B:
	if bK == 0 {
		goto e
	}
	d = 9
	goto c
m:
	bP = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bQ {
		goto C
	}
	bR = *I(p.Add(a, u(h)))
	Fn9058(m, bR)
	a = m.M
C:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
z:
	bM = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bN {
		goto D
	}
	bO = *I(p.Add(a, u(l)))
	Fn9058(m, bO)
	a = m.M
D:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto m
}
func Fn28924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, bI, c, as, bJ, bK, at, bL, bM, au, av, bN, bO, bP, bQ, aw i
	var bR, bS, bT, ax, ay, az, bU, R, bV, x, aA, y, aB, bW, S, aC i
	var T, bX, bY, bZ, b0, b1, aD, aE, V, b2, W, aF, z, aG, b3, X i
	var aH, Y, b4, b5, b6, b7, b8, aI, b9, ca, cb, cc, f, cd, ce, A i
	var cf, cg, aJ, ch, aK, l, aL, aM, n, aN, C, ci, cj, E, ck, aO i
	var F, cl, Z, aa, aP, cm, aQ, aR, cn, aS, aT, aU, o, co, cp, aV i
	var aW, ab, ac, ad, aX, cq, aY, aZ, cr, a0, cs, ct, ae, af, G, a1 i
	var ag, cu, a2, cv, a3, a4, cw, cx, cy, cz, cA, a5, a6, a7, ah, a8 i
	var cB, a9, K, cC, cD, ba, cE, g, cF, cG, L, cH, cI, bb, cJ, bc i
	var q, bd, be, r, bf, N, cK, cL, O, cM, bg, P, cN, ai, aj, bh i
	var cO, bi, bj, cP, bk, s, bl, cQ, e, cR, cS, cT, cU, cV, cW, cX i
	var cY, bm, cZ, c0, bn, bo, bp, ak, al, am, an, bq, c1, br, bs, c2 i
	var c3, c4, c5, c6, c7, c8, bt, c9, da i
	var db, Q, t, bu, bv, bw, ao, bx, by, w, bz, bA, bB, ap, bC, bD j
	var dc, dd, bE, bF, bG, aq j
	var bH d
	ar = 0
	bI = m.G0
	c = bI - 192
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = ar
	*I(p.Add(a, v(u(c))+184)) = l2
	*I(p.Add(a, v(u(c))+180)) = l1
	as = Fn28892(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	switch as {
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
	case 6, 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11, 12:
		goto r
	case 13:
		goto s
	default:
	}
b:
	da = *I(p.Add(a, v(u(c))+188))
	m.G0 = c + 192
	return da
t:
	if bN != 0 {
		goto u
	}
	c4 = *I(p.Add(a, v(u(c))+16))
	c5 = *I(p.Add(a, v(u(c))+20))
	c6 = i(*B(p.Add(a, v(u(c))+136)))
	Fn28925(m, c4, c5, c6, c+180)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
u:
	c8 = i(*B(p.Add(a, v(u(c))+32)))
	if c8 != 1 {
		goto b
	}
	bt = 0
	*I(p.Add(a, v(u(c))+28)) = bt
	*B(p.Add(a, v(u(c))+32)) = b(bt)
	c9 = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, c9)
	a = m.M
	goto b
e:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if cQ != 1 {
		bn = bl
		goto v
	}
	e = bl + 8
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch cR {
	case 0:
		goto w
	case 1, 3:
		goto x
	case 2:
		goto y
	default:
		bG = 0
	}
z:
	aq = bG
f:
	*J(p.Add(a, v(u(c))+16)) = aq
	bn = c + 16
v:
	bo = l2 - s
	bp = 8
	if u(bo) < u(bp) {
		goto A
	}
	ak = bp
B:
	if l2 == s {
		goto C
	}
	al = l1 + s
	am = bn + 7
	an = al
	bq = ak
D:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(c1)
	br = -1
	bs = bq + br
	if bs != 0 {
		am = am + br
		an = an + 1
		bq = bs
		goto D
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	c3 = c2 ^ 128
	*B(p.Add(a, u(al))) = b(c3)
C:
	*I(p.Add(a, v(u(c))+188)) = ak + s
	goto b
c:
	s = 0
	goto e
s:
	if l2 == 0 {
		K = ar
		goto E
	}
	cB = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(cB)
	a9 = 1
	*I(p.Add(a, v(u(c))+188)) = a9
	K = a9
E:
	if u(l2) <= u(K) {
		goto F
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if cD != 0 {
		goto G
	}
	ba = l0 + 16
H:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+K)), 0, 1))) = b(cE)
	*I(p.Add(a, v(u(c))+188)) = K + 1
F:
	g = c + 180
	cF = Fn28897(m, l0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	L = Fn28898(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = m.G0
	bb = cI - 16
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	q = cJ - bc
	bd = 4
	if u(q) < u(bd) {
		goto I
	}
	be = bd
J:
	if u(q) < u(L) {
		goto K
	}
	r = 0
L:
	bf = q - r
	if u(bf) < u(L) {
		goto M
	}
	N = L
N:
	if N == 0 {
		goto O
	}
	cK = *I(p.Add(a, u(g)))
	base.MemoryCopy(m, cK+bc, cF, N)
O:
	cL = *I(p.Add(a, v(u(g))+8))
	O = N + cL
	*I(p.Add(a, v(u(g))+8)) = O
	if q == r {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4))) = L
	cM = *I(p.Add(a, v(u(g))+4))
	bg = cM - O
	if u(r) < u(bg) {
		goto Q
	}
	P = bg
R:
	if P == 0 {
		bk = O
		goto S
	}
	cN = *I(p.Add(a, u(g)))
	ai = bb + 12 | 3
	aj = cN + O
	bh = 0 - P
T:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(cO)
	bi = 1
	bj = bh + bi
	if bj != 0 {
		ai = ai + -1
		aj = aj + bi
		bh = bj
		goto T
	}
	cP = *I(p.Add(a, v(u(g))+8))
	bk = cP
S:
	*I(p.Add(a, v(u(g))+8)) = bk + P
P:
	goto b
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(ah)
	a8 = 1
	*I(p.Add(a, v(u(c))+188)) = a8
	s = a8
	goto e
r:
	if l2 == 0 {
		goto c
	}
	ah = 11
	goto d
q:
	if l2 == 0 {
		goto c
	}
	ah = 10
	goto d
p:
	if l2 == 0 {
		goto c
	}
	ah = 9
	goto d
o:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if cx != 1 {
		goto U
	}
	cy = *I(p.Add(a, u(l0)))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 1))))
	a5 = cz
V:
	if l2 == 0 {
		goto b
	}
	a6 = 1
	*I(p.Add(a, v(u(c))+188)) = a6
	if a5&a6 != 0 {
		goto W
	}
	a7 = 7
X:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(a7)
	goto b
n:
	if l2 != 0 {
		goto Y
	}
	o = 0
Z:
	co = Fn28893(m, l0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = co
	aV = l2 - o
	aW = 4
	if u(aV) < u(aW) {
		goto aa
	}
	ab = aW
ab:
	if l2 == o {
		goto ac
	}
	ac = l1 + o
	ad = c + 16 | 3
	aX = ab
ad:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(cq)
	aY = -1
	aZ = aX + aY
	if aZ != 0 {
		ac = ac + 1
		ad = ad + aY
		aX = aZ
		goto ad
	}
ac:
	*I(p.Add(a, v(u(c))+188)) = ab + o
	cr = m.G1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cr+384)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 1756, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 52, 4)))
	ae = 1235
	af = 0
	G = -40
ae:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[4]))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[5]))), 0, 4)))
	if ae < ag {
		goto g
	}
	if a1+ag <= ae {
		goto g
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 4)))
	a2 = 2
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu+(ae-ag)<<(uint(a2)%32)+af<<(uint(a2)%32))), 0, 4)))
	a4 = cv
af:
	*I(p.Add(a, u(c))) = 142234
	Fn25222(m, a0, 1, 1235, a4, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
m:
	if l2 == 0 {
		goto ag
	}
	cc = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(cc)
	*I(p.Add(a, v(u(c))+188)) = 1
ag:
	f = c + 180
	cd = Fn28897(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	A = Fn28898(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = m.G0
	aJ = cg - 16
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = ch - aK
	aL = 4
	if u(l) < u(aL) {
		goto ah
	}
	aM = aL
ai:
	if u(l) < u(A) {
		goto aj
	}
	n = 0
ak:
	aN = l - n
	if u(aN) < u(A) {
		goto al
	}
	C = A
am:
	if C == 0 {
		goto an
	}
	ci = *I(p.Add(a, u(f)))
	base.MemoryCopy(m, ci+aK, cd, C)
an:
	cj = *I(p.Add(a, v(u(f))+8))
	E = C + cj
	*I(p.Add(a, v(u(f))+8)) = E
	if l == n {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4))) = A
	ck = *I(p.Add(a, v(u(f))+4))
	aO = ck - E
	if u(n) < u(aO) {
		goto ap
	}
	F = aO
aq:
	if F == 0 {
		aS = E
		goto ar
	}
	cl = *I(p.Add(a, u(f)))
	Z = aJ + 12 | 3
	aa = cl + E
	aP = 0 - F
as:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(cm)
	aQ = 1
	aR = aP + aQ
	if aR != 0 {
		Z = Z + -1
		aa = aa + aQ
		aP = aR
		goto as
	}
	cn = *I(p.Add(a, v(u(f))+8))
	aS = cn
ar:
	*I(p.Add(a, v(u(f))+8)) = aS + F
ao:
	goto b
l:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if b8 != 0 {
		goto at
	}
	aI = l0
au:
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	b9 = Fn65639(m, bH, 1, 34, c+16, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn28925(m, c+16, b9, base.F64_lt(bH, d(0)), c+180)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
k:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if b1 != 0 {
		goto av
	}
	aD = l0
aw:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	aE = 16
	V = c + aE
	b2 = m.G0
	W = b2 - aE
	m.G0 = W
	if !(-1 < w) {
	}
	aF = Fn65655(m, W+15, w)
	a = m.M
	z = V + aF
	if aF&1 != 0 {
		goto ax
	}
	X = z
	bB = w
ay:
	if u(X) <= u(V) {
		goto az
	}
	aH = X
	ap = bB
aA:
	Y = aH + -2
	bC = 100
	bD = base.I64_div_u_s(ap, bC)
	b4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ap-bD*bC)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))) = h(b4)
	if u(V) < u(Y) {
		aH = Y
		ap = bD
		goto aA
	}
az:
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(b5)
	m.G0 = W + 16
	Fn28925(m, c+16, z-(c+16), 0, c+180)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
j:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if bT != 0 {
		goto aB
	}
	ax = l0
aC:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	ay = 16
	az = c + ay
	bU = m.G0
	R = bU - ay
	m.G0 = R
	if -1 < Q {
		t = Q
		x = az
		goto aD
	}
	bV = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bV)
	t = 0 - Q
	x = c + 17
aD:
	aA = Fn65655(m, R+15, t)
	a = m.M
	y = x + aA
	if aA&1 != 0 {
		goto aE
	}
	S = y
	bw = t
aF:
	if u(S) <= u(x) {
		goto aG
	}
	aC = S
	ao = bw
aH:
	T = aC + -2
	bx = 100
	by = base.I64_div_u_s(ao, bx)
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ao-by*bx)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))) = h(bX)
	if u(x) < u(T) {
		aC = T
		ao = by
		goto aH
	}
aG:
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(bY)
	m.G0 = R + 16
	Fn28925(m, c+16, y-(c+16), base.I32_wrap_i64(j(v(Q)>>63)), c+180)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
i:
	at = 0
	*I(p.Add(a, v(u(c))+144)) = at
	*I(p.Add(a, v(u(c))+132)) = 9
	*B(p.Add(a, v(u(c))+136)) = b(at)
	*J(p.Add(a, v(u(c))+124)) = 1
	*I(p.Add(a, v(u(c))+140)) = c + 144
	bL = Fn28900(m, l0, c+124)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto b
	}
	au = 0
	*B(p.Add(a, v(u(c))+32)) = b(au)
	*I(p.Add(a, v(u(c))+28)) = 84
	*I(p.Add(a, v(u(c))+24)) = 15078284
	*I(p.Add(a, v(u(c))+20)) = au
	*I(p.Add(a, v(u(c))+16)) = c + 33
	av = 0
	bN = Fn28812(m, 30, c+124, av, av, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto aI
	}
	goto t
h:
	if l2 == 0 {
		goto b
	}
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(bK)
	*I(p.Add(a, v(u(c))+188)) = 1
	goto b
a:
	return 0
aI:
	bP = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if bQ != 1 {
		goto aJ
	}
	aw = 0
	*I(p.Add(a, v(u(c))+28)) = aw
	*B(p.Add(a, v(u(c))+32)) = b(aw)
	bR = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bR)
	a = m.M
aJ:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
aB:
	ax = bS + 8
	goto aC
aE:
	aB = y + -1
	bu = 10
	bv = base.I64_div_u_s(t, bu)
	bW = base.I32_wrap_i64(t-bv*bu) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(bW)
	S = aB
	bw = bv
	goto aF
av:
	aD = b0 + 8
	goto aw
ax:
	aG = z + -1
	bz = 10
	bA = base.I64_div_u_s(w, bz)
	b3 = base.I32_wrap_i64(w-bA*bz) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(b3)
	X = aG
	bB = bA
	goto ay
at:
	aI = b7 + 8
	goto au
ah:
	aM = l
	goto ai
aj:
	n = aM
	goto ak
al:
	C = aN
	goto am
ap:
	F = n
	goto aq
Y:
	aT = 6
	if as == aT {
		goto aK
	}
	aU = aT
aL:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(aU)
	o = 1
	goto Z
aK:
	aU = 5
	goto aL
aa:
	ab = aV
	goto ab
aM:
	a4 = 433701
	goto af
g:
	a3 = G + 4
	if a3 != 0 {
		af = a1 + af
		G = a3
		goto ae
	}
	goto aM
U:
	cA = i(*B(p.Add(a, v(u(l0))+20)))
	a5 = base.B2i32(cA == 7)
	goto V
W:
	a7 = 8
	goto X
G:
	ba = cC + 8
	goto H
I:
	be = q
	goto J
K:
	r = be
	goto L
M:
	N = bf
	goto N
Q:
	P = r
	goto R
y:
	cV = *I(p.Add(a, v(u(e))+20))
	cW = *I(p.Add(a, v(u(e))+16))
	cX = *I(p.Add(a, v(u(e))+8))
	cY = *I(p.Add(a, v(u(e))+4))
	if cY != 0 {
		goto aN
	}
	bm = cX * 24
aO:
	cZ = *I(p.Add(a, v(u(e))+12))
	dd = j(*U(p.Add(a, v(u(e))+24)))
	bE = base.I64_extend_i32_s(cV|cW<<6|(bm+cZ)<<12)<<24 + dd
	c0 = i(*B(p.Add(a, v(u(e))+28)))
	if c0 != 0 {
		goto aP
	}
	bF = bE
aQ:
	bG = bF
	goto z
x:
	dc = Fn65699(m, e)
	a = m.M
	aq = dc
	goto f
w:
	cS = *I(p.Add(a, u(e)))
	cT = *I(p.Add(a, v(u(e))+4))
	cU = *I(p.Add(a, v(u(e))+8))
	aq = base.I64_extend_i32_u((cS*13+cT)<<5|cU) << 41
	goto f
aN:
	bm = 0
	goto aO
aP:
	bF = 0 - bE
	goto aQ
A:
	ak = bo
	goto B
}
func Fn32458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, av, aw, ax, ay, az, aA, aB, aC, K, L, aD, t, w, x i
	var aE, aF, N, O, aG, y, z, A, P, Q, aH, aI, k, R, e, C i
	var S, T, U, n, D, aJ, aK, aL, aM, V, W, X, aN, aO, Y, aP i
	var Z, aQ, aR, aa, aS, ab, E, aT, aU, aV, aW, g, aX, aY, aZ, a0 i
	var o, a1, a2, a3, ac, f, F, ad, ae, af, a4, a5, G, a6, a7, ag i
	var ah, a8, a9, ai, ba, aj, bb, bc, ak, bd, al, be, bf, bg, bh, bi i
	var bj, bk, bl, q, am, bm, r, bn, bo, bp, bq, l, br, bs, bt, an i
	var bu, d, bv, ao, bw, bx, by, bz, bA, s, bB, ap, bC, aq, bD, bE i
	var ar, bF, bG, as, bH i
	var at, bI, bJ j
	_, _ = bv, by
	au = m.G0
	c = au - 416
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if av != 1 {
		goto h
	}
	aw = *I(p.Add(a, v(u(l2))+80))
	ax = *I(p.Add(a, v(u(l2))+84))
	if u(aw+1) < u(ax) {
		goto b
	}
h:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ay != 1 {
		goto i
	}
	az = *I(p.Add(a, v(u(l5))+80))
	aA = *I(p.Add(a, v(u(l5))+84))
	if u(az+1) < u(aA) {
		goto b
	}
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, v(u(l2))+12))
	K = aB + aC*44
	L = *I(p.Add(a, v(u(l2))+16))
	if -1 < L {
		goto j
	}
	t = K + 4
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aF = *I(p.Add(a, v(u(l5))+12))
	N = aE + aF*44
	O = *I(p.Add(a, v(u(l5))+16))
	if -1 < O {
		goto l
	}
	y = N + 4
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = A
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aI
	k = 0
	*I(p.Add(a, v(u(c))+388)) = k
	*I(p.Add(a, v(u(c))+384)) = k
	*I(p.Add(a, v(u(c))+380)) = k
	R = c + 408
	e = c + 388
	C = c + 384
	S = c + 380
	T = c + 396
	U = c + 392
	n = 24
	D = l5 + n
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aK = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aJ + (k-aK)*n
	aL = *I(p.Add(a, u(R)))
	aM = *I(p.Add(a, v(u(l2))+76))
	V = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aL + (k-aM)*n + V
	W = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = W + V
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = W
n:
	X = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, u(S)))
	if X == aN {
		goto d
	}
	aO = Fn30875(m, Q, X+-24, l2+n, D, l9)
	a = m.M
	if aO == 0 {
		goto d
	}
	Y = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = Y + -24
	*I(p.Add(a, u(C))) = Y
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(T))) = aP + Z
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aQ + Z
	goto n
b:
	m.G0 = c + 416
	return 1
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	t = aD + L*24
	goto k
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	y = aG + O*24
	goto m
o:
	aa = 1
	*B(p.Add(a, v(u(c))+376)) = b(aa)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aS = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aS
	Fn30981(m, c+364, aa)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ab
	*I(p.Add(a, v(u(c))+384)) = ab + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
p:
	aT = *I(p.Add(a, v(u(c))+384))
	aU = *I(p.Add(a, v(u(c))+380))
	if aT == aU {
		goto b
	}
	aV = *I(p.Add(a, v(u(c))+388))
	aW = Fn30875(m, 0-Q, aV+-24, E, D, l9)
	a = m.M
	if aW != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+360)) = b(g)
	aX = 1
	*B(p.Add(a, v(u(c))+356)) = b(aX)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aY = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aY
	aZ = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aZ
	*I(p.Add(a, v(u(c))+328)) = l2
	a0 = *I(p.Add(a, v(u(c))+384))
	o = -24
	*I(p.Add(a, v(u(c))+340)) = a0 + o
	a1 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = a1 + o
	a2 = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a3
	*I(p.Add(a, v(u(c))+316)) = g
	*I(p.Add(a, v(u(c))+312)) = g
	*I(p.Add(a, v(u(c))+308)) = g
	ac = c + 400
	f = c + 316
	F = c + 312
	ad = c + 308
	ae = c + 324
	af = c + 320
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a5 = *I(p.Add(a, v(u(l5))+72))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a4 + (g-a5)*G
	a6 = *I(p.Add(a, u(ac)))
	a7 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a6 + (g-a7)*G + o
	ag = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ag + o
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ag
q:
	ah = *I(p.Add(a, u(f)))
	a8 = *I(p.Add(a, u(ad)))
	if ah == a8 {
		goto e
	}
	a9 = Fn30875(m, P, ah+-24, l5+G, E, l9)
	a = m.M
	if a9 == 0 {
		goto e
	}
	ai = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ai + -24
	*I(p.Add(a, u(F))) = ai
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = ba + aj
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bb + aj
	goto q
d:
	aR = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aR
	goto o
r:
	ak = 1
	*B(p.Add(a, v(u(c))+304)) = b(ak)
	*I(p.Add(a, v(u(c))+300)) = z
	*I(p.Add(a, v(u(c))+296)) = A
	bd = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = bd
	Fn30981(m, c+292, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = al
	*I(p.Add(a, v(u(c))+312)) = al + -24
	Fn30981(m, c+292, 1)
	a = m.M
s:
	be = *I(p.Add(a, v(u(c))+312))
	bf = *I(p.Add(a, v(u(c))+308))
	if be == bf {
		goto f
	}
	bg = *I(p.Add(a, v(u(c))+316))
	bh = Fn30875(m, 0-P, bg+-24, D, E, l9)
	a = m.M
	if bh != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l2))+12))
	bj = *I(p.Add(a, v(u(l5))+12))
	if bi != bj {
		goto a
	}
	bk = *I(p.Add(a, v(u(l2))+16))
	bl = *I(p.Add(a, v(u(l5))+16))
	if bk != bl {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+324))
	am = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if am < q {
		r = q
		goto g
	}
u:
	if am < q {
		goto a
	}
	s = q
c:
	bB = *I(p.Add(a, v(u(c))+316))
	ap = -24
	*I(p.Add(a, v(u(c))+316)) = bB + ap
	bC = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bC + ap
	aq = 1
	*I(p.Add(a, v(u(c))+324)) = s + aq
	Fn30981(m, c+292, aq)
	a = m.M
	bD = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bD + 1
	goto s
e:
	bc = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(f))) = bc
	goto r
f:
	bE = *I(p.Add(a, v(u(c))+388))
	ar = -24
	*I(p.Add(a, v(u(c))+388)) = bE + ar
	bF = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bF + ar
	bG = *I(p.Add(a, v(u(c))+396))
	as = 1
	*I(p.Add(a, v(u(c))+396)) = bG + as
	Fn30981(m, c+364, as)
	a = m.M
	bH = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bH + 1
	goto p
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = A
	br = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = br
	bs = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bs
	bt = *I(p.Add(a, v(u(c))+312))
	an = -24
	*I(p.Add(a, v(u(c))+268)) = bt + an
	bu = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bu + an
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	at = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = at
	*J(p.Add(a, v(u(d))+8)) = at
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bv = Fn31138(m, c+48)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+68)) = ao
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ao
	*I(p.Add(a, v(u(c))+156)) = l3
	bw = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bw
	bI = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bI
	bx = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bx
	bJ = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bJ
	by = Fn31216(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto v
	}
	bA = *I(p.Add(a, v(u(c))+324))
	s = bA
	goto c
g:
	bn = *I(p.Add(a, v(u(c))+320))
	bo = *I(p.Add(a, v(u(c))+392))
	if bn == bo+1 {
		s = r
		goto c
	}
	bp = *I(p.Add(a, v(u(c))+396))
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(l2))+84))
	if bq+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(c))+324))
	r = bm
	goto g
v:
	return 0
}
func Fn32612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var av, c, aw, ax, ay, az, aA, aB, aC, aD, L, N, aE, t, w, x i
	var aF, aG, O, P, aH, y, z, A, Q, R, aI, aJ, g, S, e, C i
	var T, U, V, n, D, aK, aL, aM, aN, W, X, Y, aO, aP, Z, aQ i
	var aa, aR, aS, ab, aT, ac, E, aU, aV, aW, aX, o, aY, aZ, a0, a1 i
	var ad, a2, a3, a4, ae, f, F, af, ag, ah, a5, a6, k, a7, a8, G i
	var ai, aj, a9, ba, bb, ak, K, bc, al, bd, am, be, an, bf, bg, bh i
	var bi, bj, bk, bl, bm, q, ao, bn, r, bo, bp, bq, br, l, bs, bt i
	var bu, bv, d, bw, ap, bx, by, bz, bA, bB, s, bC, aq, bD, ar, bE i
	var bF, as, bG, bH, at, bI i
	var au, bJ, bK j
	_, _ = bw, bz
	av = m.G0
	c = av - 416
	m.G0 = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aw != 1 {
		goto g
	}
	ax = *I(p.Add(a, v(u(l2))+80))
	ay = *I(p.Add(a, v(u(l2))+84))
	if u(ax+1) < u(ay) {
		goto b
	}
g:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if az != 1 {
		goto h
	}
	aA = *I(p.Add(a, v(u(l5))+80))
	aB = *I(p.Add(a, v(u(l5))+84))
	if u(aA+1) < u(aB) {
		goto b
	}
h:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aD = *I(p.Add(a, v(u(l2))+12))
	L = aC + aD*44
	N = *I(p.Add(a, v(u(l2))+16))
	if -1 < N {
		goto i
	}
	t = L + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aG = *I(p.Add(a, v(u(l5))+12))
	O = aF + aG*44
	P = *I(p.Add(a, v(u(l5))+16))
	if -1 < P {
		goto k
	}
	y = O + 4
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = A
	*I(p.Add(a, v(u(c))+400)) = z
	Q = *I(p.Add(a, u(l5)))
	R = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aJ
	g = 0
	*I(p.Add(a, v(u(c))+388)) = g
	*I(p.Add(a, v(u(c))+384)) = g
	*I(p.Add(a, v(u(c))+380)) = g
	S = c + 408
	e = c + 388
	C = c + 384
	T = c + 380
	U = c + 396
	V = c + 392
	n = 24
	D = l5 + n
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aL = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aK + (g-aL)*n
	aM = *I(p.Add(a, u(S)))
	aN = *I(p.Add(a, v(u(l2))+76))
	W = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aM + (g-aN)*n + W
	X = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = X + W
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = X
m:
	Y = *I(p.Add(a, u(e)))
	aO = *I(p.Add(a, u(T)))
	if Y == aO {
		goto d
	}
	aP = Fn30875(m, R, Y+-24, l2+n, D, l9)
	a = m.M
	if aP == 0 {
		goto d
	}
	Z = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = Z + -24
	*I(p.Add(a, u(C))) = Z
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aa = 1
	*I(p.Add(a, u(U))) = aQ + aa
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = aR + aa
	goto m
b:
	m.G0 = c + 416
	return 1
i:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	t = aE + N*24
	goto j
k:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	y = aH + P*24
	goto l
n:
	ab = 1
	*B(p.Add(a, v(u(c))+376)) = b(ab)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aT = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aT
	Fn30981(m, c+364, ab)
	a = m.M
	ac = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ac
	*I(p.Add(a, v(u(c))+384)) = ac + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
o:
	aU = *I(p.Add(a, v(u(c))+384))
	aV = *I(p.Add(a, v(u(c))+380))
	if aU == aV {
		goto b
	}
	aW = *I(p.Add(a, v(u(c))+388))
	aX = Fn30875(m, 0-R, aW+-24, E, D, l9)
	a = m.M
	if aX != 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(c))+360)) = b(o)
	aY = 1
	*B(p.Add(a, v(u(c))+356)) = b(aY)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aZ = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aZ
	a0 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = a0
	*I(p.Add(a, v(u(c))+328)) = l2
	a1 = *I(p.Add(a, v(u(c))+384))
	ad = -24
	*I(p.Add(a, v(u(c))+340)) = a1 + ad
	a2 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = a2 + ad
	a3 = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a4
	*I(p.Add(a, v(u(c))+316)) = o
	*I(p.Add(a, v(u(c))+312)) = o
	*I(p.Add(a, v(u(c))+308)) = o
	ae = c + 400
	f = c + 316
	F = c + 312
	af = c + 308
	ag = c + 324
	ah = c + 320
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a5 + a6*k
	a7 = *I(p.Add(a, u(ae)))
	a8 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = a7 + a8*k + k
	G = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ai = G
p:
	aj = *I(p.Add(a, u(f)))
	a9 = *I(p.Add(a, u(af)))
	if aj == a9 {
		ak = ai
		goto q
	}
	ba = Fn30875(m, Q, aj, l5+k, E, l9)
	a = m.M
	if ba != 0 {
		goto r
	}
	bb = *I(p.Add(a, u(F)))
	ak = bb
q:
	*I(p.Add(a, u(f))) = ak
	am = 1
	*B(p.Add(a, v(u(c))+304)) = b(am)
	*I(p.Add(a, v(u(c))+300)) = A
	*I(p.Add(a, v(u(c))+296)) = z
	be = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = be
	Fn29670(m, c+292, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = an
	*I(p.Add(a, v(u(c))+312)) = an + 24
	Fn29670(m, c+292, 1)
	a = m.M
s:
	bf = *I(p.Add(a, v(u(c))+312))
	bg = *I(p.Add(a, v(u(c))+308))
	if bf == bg {
		goto e
	}
	bh = *I(p.Add(a, v(u(c))+316))
	bi = Fn30875(m, 0-Q, bh, D, E, l9)
	a = m.M
	if bi != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l2))+12))
	bk = *I(p.Add(a, v(u(l5))+12))
	if bj != bk {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+16))
	bm = *I(p.Add(a, v(u(l5))+16))
	if bl != bm {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+324))
	ao = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if ao < q {
		r = q
		goto f
	}
u:
	if ao < q {
		goto a
	}
	s = q
c:
	bC = *I(p.Add(a, v(u(c))+316))
	aq = 24
	*I(p.Add(a, v(u(c))+316)) = bC + aq
	bD = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bD + aq
	ar = 1
	*I(p.Add(a, v(u(c))+324)) = s + ar
	Fn29670(m, c+292, ar)
	a = m.M
	bE = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bE + 1
	goto s
d:
	aS = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aS
	goto n
r:
	K = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = K + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	al = 1
	*I(p.Add(a, u(ag))) = bc + al
	*I(p.Add(a, u(F))) = K
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = bd + al
	ai = K
	goto p
e:
	bF = *I(p.Add(a, v(u(c))+388))
	as = -24
	*I(p.Add(a, v(u(c))+388)) = bF + as
	bG = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bG + as
	bH = *I(p.Add(a, v(u(c))+396))
	at = 1
	*I(p.Add(a, v(u(c))+396)) = bH + at
	Fn30981(m, c+364, at)
	a = m.M
	bI = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bI + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = A
	*I(p.Add(a, v(u(c))+276)) = z
	bs = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bs
	bt = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+268)) = bt
	bu = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bu
	bv = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bv
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	au = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = au
	*J(p.Add(a, v(u(d))+8)) = au
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bw = Fn31138(m, c+48)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+68)) = ap
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ap
	*I(p.Add(a, v(u(c))+156)) = l3
	bx = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bx
	bJ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bJ
	by = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = by
	bK = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bK
	bz = Fn31124(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, v(u(c))+324))
	s = bB
	goto c
f:
	bo = *I(p.Add(a, v(u(c))+320))
	bp = *I(p.Add(a, v(u(c))+392))
	if bo == bp+1 {
		s = r
		goto c
	}
	bq = *I(p.Add(a, v(u(c))+396))
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+84))
	if br+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+324))
	r = bn
	goto f
v:
	return 0
}
func Fn35699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aE, c, K, aF, aG, aH, aI, L, aJ, aK, aL, aM, N, r, s, aN i
	var aO, O, P, aP, t, w, x, Q, R, aQ, aR, y, S, d, z, T i
	var U, V, f, A, aS, aT, aU, aV, C, W, X, aW, aX, aY, Y, D i
	var aZ, Z, a0, o, a1, aa, ab, E, a2, a3, a4, a5, g, a6, a7, a8 i
	var a9, ba, bb, bc, ac, e, F, ad, ae, af, bd, be, G, bf, bg, ag i
	var ah, ai, bh, bi, aj, bj, ak, bk, bl, al, bm, am, bn, bo, bp, bq i
	var br, bs, bt, bu, an, ao, bv, bw, k, bx, by, bz, ap, bA, l, bB i
	var aq, bC, bD, bE, bF, bG, ar, as, bH, at, q, bI, au, bJ, bK, av i
	var aw, ax, bL, bM, ay, az, bN, bO, aA, bP, bQ, aB, bR, bS, aC, bT i
	var bU, aD, bV, n i
	var bW, bX, bY, bZ, b0 j
	_, _, _ = bB, bF, bI
	aE = m.G0
	c = aE - 352
	m.G0 = c
	K = 1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aF != K {
		goto g
	}
	aG = *I(p.Add(a, v(u(l2))+64))
	aH = *I(p.Add(a, v(u(l2))+68))
	if u(aG+1) < u(aH) {
		n = K
		goto b
	}
g:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aI != 1 {
		goto h
	}
	L = 1
	aJ = *I(p.Add(a, v(u(l5))+64))
	aK = *I(p.Add(a, v(u(l5))+68))
	if u(aJ+L) < u(aK) {
		n = L
		goto b
	}
h:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	N = aL + aM*20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = s
	*I(p.Add(a, v(u(c))+344)) = r
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aO = *I(p.Add(a, v(u(l5))+12))
	O = aN + aO*44
	P = *I(p.Add(a, v(u(l5))+16))
	if -1 < P {
		goto i
	}
	t = O + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = x
	Q = *I(p.Add(a, u(l5)))
	R = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aR
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	S = c + 344
	d = c + 324
	z = c + 320
	T = c + 316
	U = c + 332
	V = c + 328
	f = 24
	A = l5 + f
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aT = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aS + aT*f
	aU = *I(p.Add(a, u(S)))
	aV = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aU + aV*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	W = C
k:
	X = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, u(T)))
	if X == aW {
		Y = W
		goto l
	}
	aX = Fn29510(m, R, X, l2+f, A, l9)
	a = m.M
	if aX != 0 {
		goto m
	}
	aY = *I(p.Add(a, u(z)))
	Y = aY
l:
	*I(p.Add(a, u(d))) = Y
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = r
	a1 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = a1
	Fn29670(m, c+300, o)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = aa
	ab = 24
	*I(p.Add(a, v(u(c))+320)) = aa + ab
	E = l2 + ab
	Fn29670(m, c+300, 1)
	a = m.M
n:
	a2 = *I(p.Add(a, v(u(c))+320))
	a3 = *I(p.Add(a, v(u(c))+316))
	if a2 == a3 {
		n = o
		goto b
	}
	a4 = *I(p.Add(a, v(u(c))+324))
	a5 = Fn29510(m, 0-R, a4, E, A, l9)
	a = m.M
	if a5 != 0 {
		n = o
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+296)) = b(g)
	a6 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a6)
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = r
	a7 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a7
	a8 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a8
	a9 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a9
	ba = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = ba
	*I(p.Add(a, v(u(c))+264)) = l2
	bb = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bc
	*I(p.Add(a, v(u(c))+252)) = g
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = g
	ac = c + 336
	e = c + 252
	F = c + 248
	ad = c + 244
	ae = c + 260
	af = c + 256
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	be = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bd + (g-be)*G
	bf = *I(p.Add(a, u(ac)))
	bg = *I(p.Add(a, v(u(l5))+60))
	ag = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bf + (g-bg)*G + ag
	ah = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ah + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ah
o:
	ai = *I(p.Add(a, u(e)))
	bh = *I(p.Add(a, u(ad)))
	if ai == bh {
		goto c
	}
	bi = Fn29510(m, Q, ai+-24, l5+G, E, l9)
	a = m.M
	if bi == 0 {
		goto c
	}
	aj = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = aj + -24
	*I(p.Add(a, u(F))) = aj
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(ae))) = bj + ak
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = bk + ak
	goto o
b:
	m.G0 = c + 352
	return n
i:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	t = aP + P*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(U))) = aZ + Z
	*I(p.Add(a, u(z))) = D
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = a0 + Z
	W = D
	goto k
p:
	n = 0
	goto b
q:
	al = 1
	*B(p.Add(a, v(u(c))+240)) = b(al)
	*I(p.Add(a, v(u(c))+236)) = w
	*I(p.Add(a, v(u(c))+232)) = x
	bm = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bm
	Fn30981(m, c+228, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = am
	*I(p.Add(a, v(u(c))+248)) = am + -24
	Fn30981(m, c+228, 1)
	a = m.M
r:
	bn = *I(p.Add(a, v(u(c))+248))
	bo = *I(p.Add(a, v(u(c))+244))
	if bn == bo {
		goto d
	}
	bp = *I(p.Add(a, v(u(c))+252))
	bq = Fn29510(m, 0-Q, bp+-24, A, E, l9)
	a = m.M
	if bq != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+12))
	bs = *I(p.Add(a, v(u(l5))+12))
	if br != bs {
		goto a
	}
	bt = *I(p.Add(a, v(u(l2))+16))
	bu = *I(p.Add(a, v(u(l5))+16))
	if bt != bu {
		goto a
	}
	if l6 == 0 {
		goto s
	}
	an = *I(p.Add(a, v(u(c))+260))
	ao = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto t
	}
	if ao < an {
		goto e
	}
t:
	if ao < an {
		goto a
	}
f:
	bO = *I(p.Add(a, v(u(c))+252))
	aA = -24
	*I(p.Add(a, v(u(c))+252)) = bO + aA
	bP = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bP + aA
	bQ = *I(p.Add(a, v(u(c))+260))
	aB = 1
	*I(p.Add(a, v(u(c))+260)) = bQ + aB
	Fn30981(m, c+228, aB)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bR + 1
	goto r
c:
	bl = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bl
	goto q
d:
	bS = *I(p.Add(a, v(u(c))+324))
	aC = 24
	*I(p.Add(a, v(u(c))+324)) = bS + aC
	bT = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bT + aC
	bU = *I(p.Add(a, v(u(c))+332))
	aD = 1
	*I(p.Add(a, v(u(c))+332)) = bU + aD
	Fn29670(m, c+300, aD)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bV + 1
	goto n
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bx = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bx
	by = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = by
	bz = *I(p.Add(a, v(u(c))+248))
	ap = -24
	*I(p.Add(a, v(u(c))+204)) = bz + ap
	bA = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bA + ap
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bB = Fn29511(m, c+64)
	a = m.M
	aq = -1
	*I(p.Add(a, v(u(c))+84)) = aq
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = aq
	*I(p.Add(a, v(u(c))+132)) = l3
	bC = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bC
	bW = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bW
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bD
	bX = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bX
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bF = Fn35402(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto u
	}
	ar = 8
	as = c + ar
	bH = m.G0
	at = 16
	q = bH - at
	m.G0 = q
	Fn35353(m, q+ar, l10)
	a = m.M
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = bY
	bI = Fn35354(m, as, bE)
	a = m.M
	m.G0 = q + at
	au = *I(p.Add(a, v(u(l10))+4))
	bJ = *I(p.Add(a, v(u(l10))+16))
	bK = *I(p.Add(a, v(u(l10))+20))
	av = bJ + bK
	aw = base.I32_div_u_s(av, i(25))
	ax = au + aw<<2
	bL = *I(p.Add(a, v(u(l10))+8))
	if bL != au {
		goto v
	}
	ay = 0
w:
	*I(p.Add(a, v(u(c))+4)) = ay
	*I(p.Add(a, u(c))) = ax
	bZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bZ
	b0 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b0
	az = Fn35352(m, c+16)
	a = m.M
	if az == 0 {
		goto x
	}
	bN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bN)
x:
	if az != 0 {
		goto p
	}
	goto f
e:
	bv = *I(p.Add(a, v(u(c))+256))
	bw = *I(p.Add(a, v(u(c))+328))
	if bv == bw+1 {
		goto f
	}
	goto a
s:
	if l7 == 0 {
		goto a
	}
	goto e
u:
	return 0
v:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = bM + (av-aw*25)*160
	goto w
}
func Fn35735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aB, c, L, aC, aD, aE, aF, N, aG, aH, s, t, w, x, O, P i
	var aI, aJ, y, Q, d, z, R, S, T, f, A, aK, aL, aM, aN, C i
	var U, V, aO, aP, aQ, W, D, aR, X, aS, o, aT, Y, Z, E, aU i
	var aV, aW, aX, aa, q, aY, aZ, a0, a1, a2, a3, a4, ab, e, F, ac i
	var ad, ae, a5, a6, g, a7, a8, G, af, ag, a9, ba, bb, ah, K, bc i
	var ai, bd, aj, be, ak, bf, bg, bh, bi, bj, bk, bl, bm, al, am, bn i
	var bo, k, bp, bq, br, bs, l, bt, an, bu, bv, bw, bx, by, ao, ap i
	var bz, aq, r, bA, ar, bB, bC, as, at, au, bD, bE, av, aw, bF, bG i
	var ax, bH, bI, ay, bJ, bK, az, bL, bM, aA, bN, n i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW j
	_, _, _ = bt, bx, bA
	aB = m.G0
	c = aB - 416
	m.G0 = c
	L = 1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aC != L {
		goto f
	}
	aD = *I(p.Add(a, v(u(l2))+64))
	aE = *I(p.Add(a, v(u(l2))+68))
	if u(aD+1) < u(aE) {
		n = L
		goto b
	}
f:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aF != 1 {
		goto g
	}
	N = 1
	aG = *I(p.Add(a, v(u(l5))+64))
	aH = *I(p.Add(a, v(u(l5))+68))
	if u(aG+N) < u(aH) {
		n = N
		goto b
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+408)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = w
	x = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(c))+400)) = x
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+396)) = aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = aJ
	y = 0
	*I(p.Add(a, v(u(c))+388)) = y
	*I(p.Add(a, v(u(c))+384)) = y
	*I(p.Add(a, v(u(c))+380)) = y
	Q = c + 408
	d = c + 388
	z = c + 384
	R = c + 380
	S = c + 396
	T = c + 392
	f = 24
	A = l5 + f
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aL = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aK + aL*f
	aM = *I(p.Add(a, u(Q)))
	aN = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aM + aN*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	U = C
h:
	V = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, u(R)))
	if V == aO {
		W = U
		goto i
	}
	aP = Fn29994(m, P, V, l2+f, A, l9)
	a = m.M
	if aP != 0 {
		goto j
	}
	aQ = *I(p.Add(a, u(z)))
	W = aQ
i:
	*I(p.Add(a, u(d))) = W
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = s
	*I(p.Add(a, v(u(c))+368)) = t
	aT = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aT
	Fn30113(m, c+364, o)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = Y
	Z = 24
	*I(p.Add(a, v(u(c))+384)) = Y + Z
	E = l2 + Z
	Fn30113(m, c+364, 1)
	a = m.M
k:
	aU = *I(p.Add(a, v(u(c))+384))
	aV = *I(p.Add(a, v(u(c))+380))
	if aU == aV {
		n = o
		goto b
	}
	aW = *I(p.Add(a, v(u(c))+388))
	aX = Fn29994(m, 0-P, aW, E, A, l9)
	a = m.M
	if aX != 0 {
		n = o
		goto b
	}
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = bO
	aa = l8 + 8
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = bP
	q = 0
	*B(p.Add(a, v(u(c))+328)) = b(q)
	aY = 1
	*B(p.Add(a, v(u(c))+324)) = b(aY)
	*I(p.Add(a, v(u(c))+320)) = s
	*I(p.Add(a, v(u(c))+316)) = t
	aZ = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = aZ
	a0 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a0
	a1 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = a1
	a2 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = a2
	*I(p.Add(a, v(u(c))+296)) = l2
	a3 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+292)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = a4
	*I(p.Add(a, v(u(c))+284)) = q
	*I(p.Add(a, v(u(c))+280)) = q
	*I(p.Add(a, v(u(c))+276)) = q
	ab = c + 400
	e = c + 284
	F = c + 280
	ac = c + 276
	ad = c + 292
	ae = c + 288
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a5 + a6*g
	a7 = *I(p.Add(a, u(ab)))
	a8 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a7 + a8*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	af = G
l:
	ag = *I(p.Add(a, u(e)))
	a9 = *I(p.Add(a, u(ac)))
	if ag == a9 {
		ah = af
		goto m
	}
	ba = Fn29994(m, O, ag, l5+g, E, l9)
	a = m.M
	if ba != 0 {
		goto n
	}
	bb = *I(p.Add(a, u(F)))
	ah = bb
m:
	*I(p.Add(a, u(e))) = ah
	aj = 1
	*B(p.Add(a, v(u(c))+272)) = b(aj)
	*I(p.Add(a, v(u(c))+268)) = w
	*I(p.Add(a, v(u(c))+264)) = x
	be = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = be
	Fn30113(m, c+260, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = ak
	*I(p.Add(a, v(u(c))+280)) = ak + 24
	Fn30113(m, c+260, 1)
	a = m.M
o:
	bf = *I(p.Add(a, v(u(c))+280))
	bg = *I(p.Add(a, v(u(c))+276))
	if bf == bg {
		goto c
	}
	bh = *I(p.Add(a, v(u(c))+284))
	bi = Fn29994(m, 0-O, bh, A, E, l9)
	a = m.M
	if bi != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l2))+12))
	bk = *I(p.Add(a, v(u(l5))+12))
	if bj != bk {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+16))
	bm = *I(p.Add(a, v(u(l5))+16))
	if bl != bm {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	al = *I(p.Add(a, v(u(c))+292))
	am = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto q
	}
	if am < al {
		goto d
	}
q:
	if am < al {
		goto a
	}
e:
	bG = *I(p.Add(a, v(u(c))+284))
	ax = 24
	*I(p.Add(a, v(u(c))+284)) = bG + ax
	bH = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bH + ax
	bI = *I(p.Add(a, v(u(c))+292))
	ay = 1
	*I(p.Add(a, v(u(c))+292)) = bI + ay
	Fn30113(m, c+260, ay)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bJ + 1
	goto o
b:
	m.G0 = c + 416
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = 1
	*I(p.Add(a, u(S))) = aR + X
	*I(p.Add(a, u(z))) = D
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aS + X
	U = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = bc + ai
	*I(p.Add(a, u(F))) = K
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bd + ai
	af = K
	goto l
c:
	bK = *I(p.Add(a, v(u(c))+388))
	az = 24
	*I(p.Add(a, v(u(c))+388)) = bK + az
	bL = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bL + az
	bM = *I(p.Add(a, v(u(c))+396))
	aA = 1
	*I(p.Add(a, v(u(c))+396)) = bM + aA
	Fn30113(m, c+364, aA)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bN + 1
	goto k
a:
	bQ = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bQ
	bR = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = bR
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bp = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bp
	bq = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+204)) = bq
	br = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = br
	bs = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bs
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bt = Fn29995(m, c+64)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+84)) = an
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = an
	*I(p.Add(a, v(u(c))+132)) = l3
	bu = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bu
	bS = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bS
	bv = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bv
	bT = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bT
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bx = Fn35739(m, c+296, c+192, l, l8, l9, l10)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto s
	}
	ao = 8
	ap = c + ao
	bz = m.G0
	aq = 16
	r = bz - aq
	m.G0 = r
	Fn35752(m, r+ao, l10)
	a = m.M
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = bU
	bA = Fn35753(m, ap, bw)
	a = m.M
	m.G0 = r + aq
	ar = *I(p.Add(a, v(u(l10))+4))
	bB = *I(p.Add(a, v(u(l10))+16))
	bC = *I(p.Add(a, v(u(l10))+20))
	as = bB + bC
	at = base.I32_div_u_s(as, i(25))
	au = ar + at<<2
	bD = *I(p.Add(a, v(u(l10))+8))
	if bD != ar {
		goto t
	}
	av = 0
u:
	*I(p.Add(a, v(u(c))+4)) = av
	*I(p.Add(a, u(c))) = au
	bV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bV
	bW = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bW
	aw = Fn35751(m, c+16)
	a = m.M
	if aw == 0 {
		goto v
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bF)
v:
	if aw != 0 {
		goto r
	}
	goto e
d:
	bn = *I(p.Add(a, v(u(c))+288))
	bo = *I(p.Add(a, v(u(c))+392))
	if bn == bo+1 {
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	av = bE + (as-at*25)*160
	goto u
}
func Fn37594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, c, g, Y, k, l, t, a7, a8, Z, aa, a9, ba, ab, w, ac i
	var q, r, ad, ae, bb, bc, af, n, O, ag, ah, ai, bd, be, x, bf i
	var bg, P, aj, ak, bh, bi, bj, al, Q, bk, am, bl, C, E, an, R i
	var S, bm, bn, bo, bp, bq, br, bs, bt, ao, o, T, ap, aq, ar, bu i
	var bv, y, bw, bx, U, as, at, by, bz, bA, au, V, bB, av, bC, aw i
	var F, ax, G, W, bD, bE, bF, bG, bH, bI, ay, bJ, z, bK, az, e i
	var bL, aA, bM, bN, aB, A, bO, bP, aC, K, bQ, aD, aE, bR, bS, aF i
	var aG, aH, bT, bU, aI, aJ, X, L, f, aK, aL, bV, bW, aM, bX, bY i
	var bZ, b0, b1, b2, b3, aN, N, b4, b5, aO, b6, aP, b7, b8, aQ, aR i
	var aS, aT, b9, aU, ca, aV, cb, aW, aX, cc, aY, cd, aZ, ce, s, a0 i
	var cf, cg, ch, ci, cj, ck, cl, cm d
	var a1, cn, co, cp, a2, a3, a4, cq, a5 j
	_, _ = bL, bQ
	a6 = m.G0
	c = a6 - 336
	m.G0 = c
	g = 1
	Y = 24
	k = l1 + Y
	l = l2 + Y
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(cf, cg) != 0 {
		t = g
		goto c
	}
	ch = *D(p.Add(a, v(u(k))+8))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8)))
	if base.F64_gt(ch, ci) != 0 {
		t = g
		goto c
	}
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8)))
	ck = *D(p.Add(a, v(u(l))+16))
	if base.F64_lt(cj, ck) != 0 {
		t = g
		goto c
	}
	cl = *D(p.Add(a, v(u(k))+16))
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	if base.F64_gt(cl, cm) != 0 {
		t = g
		goto c
	}
	t = 0
c:
	if t != 0 {
		s = g
		goto a
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if a7&1 != 0 {
		s = g
		goto a
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if a8&1 != 0 {
		s = g
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aa = *I(p.Add(a, v(u(l0))+12))
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ab = *I(p.Add(a, v(u(l0))+20))
	w = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = q
	r = *I(p.Add(a, v(u(ac))+4))
	*I(p.Add(a, v(u(c))+328)) = r
	*I(p.Add(a, v(u(c))+324)) = q
	*I(p.Add(a, v(u(c))+320)) = r
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+316)) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+312)) = bc
	af = c + 328
	n = c + 308
	O = c + 304
	ag = c + 300
	ah = c + 316
	ai = c + 312
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	be = *I(p.Add(a, v(u(l1))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bd + be*x
	bf = *I(p.Add(a, u(af)))
	bg = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = bf + bg*x + x
	P = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = P + x
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	aj = P
h:
	ak = *I(p.Add(a, u(n)))
	bh = *I(p.Add(a, u(ag)))
	if ak == bh {
		al = aj
		goto i
	}
	bi = Fn30875(m, ae, ak, l1+x, l, w)
	a = m.M
	if bi != 0 {
		goto j
	}
	bj = *I(p.Add(a, u(O)))
	al = bj
i:
	*I(p.Add(a, u(n))) = al
	C = 1
	*B(p.Add(a, v(u(c))+296)) = b(C)
	*I(p.Add(a, v(u(c))+292)) = q
	*I(p.Add(a, v(u(c))+288)) = r
	E = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = E
	Fn29670(m, c+284, C)
	a = m.M
	*I(p.Add(a, v(u(c))+308)) = E
	an = E + 24
	*I(p.Add(a, v(u(c))+304)) = an
	Fn29670(m, c+284, 1)
	a = m.M
	R = E
	S = an
k:
	bm = *I(p.Add(a, v(u(c))+300))
	if S == bm {
		s = C
		goto a
	}
	bn = Fn30875(m, 0-ae, R, k, l, w)
	a = m.M
	if bn != 0 {
		s = C
		goto a
	}
	bo = 0
	*B(p.Add(a, v(u(c))+280)) = b(bo)
	bp = 1
	*B(p.Add(a, v(u(c))+276)) = b(bp)
	*I(p.Add(a, v(u(c))+272)) = q
	*I(p.Add(a, v(u(c))+268)) = r
	bq = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = bq
	*I(p.Add(a, v(u(c))+260)) = S
	*I(p.Add(a, v(u(c))+256)) = R
	br = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = br
	*I(p.Add(a, v(u(c))+248)) = l1
	bs = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+244)) = bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+240)) = bt
	ao = c + 320
	o = c + 236
	T = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bv = *I(p.Add(a, v(u(l2))+72))
	y = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bu + bv*y
	bw = *I(p.Add(a, u(ao)))
	bx = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bw + bx*y + y
	U = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = U + y
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = U
	as = U
l:
	at = *I(p.Add(a, u(o)))
	by = *I(p.Add(a, u(ap)))
	if at == by {
		au = as
		goto m
	}
	bz = Fn30875(m, ad, at, l2+y, k, w)
	a = m.M
	if bz != 0 {
		goto n
	}
	bA = *I(p.Add(a, u(T)))
	au = bA
m:
	*I(p.Add(a, u(o))) = au
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = q
	*I(p.Add(a, v(u(c))+216)) = r
	F = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = F
	Fn29670(m, c+212, aw)
	a = m.M
	*I(p.Add(a, v(u(c))+236)) = F
	ax = F + 24
	*I(p.Add(a, v(u(c))+232)) = ax
	Fn29670(m, c+212, 1)
	a = m.M
	G = F
	W = ax
o:
	bD = *I(p.Add(a, v(u(c))+228))
	if W == bD {
		goto e
	}
	bE = Fn30875(m, 0-ad, G, l, k, w)
	a = m.M
	if bE != 0 {
		goto e
	}
	bF = *I(p.Add(a, v(u(l1))+12))
	bG = *I(p.Add(a, v(u(l2))+12))
	if bF != bG {
		goto d
	}
	bH = *I(p.Add(a, v(u(l1))+16))
	bI = *I(p.Add(a, v(u(l2))+16))
	if bH != bI {
		goto d
	}
	if ba&1 == 0 {
		goto d
	}
	ay = *I(p.Add(a, v(u(c))+240))
	bJ = *I(p.Add(a, v(u(c))+312))
	if ay == bJ+1 {
		aQ = G
		aR = ay
		goto f
	}
d:
	z = 0
	*B(p.Add(a, v(u(c))+208)) = b(z)
	*B(p.Add(a, v(u(c))+204)) = b(z)
	*I(p.Add(a, v(u(c))+200)) = q
	*I(p.Add(a, v(u(c))+196)) = r
	bK = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bK
	*I(p.Add(a, v(u(c))+188)) = W
	*I(p.Add(a, v(u(c))+184)) = G
	az = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = az
	*I(p.Add(a, v(u(c))+176)) = l2
	e = c + 24
	a1 = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = a1
	*J(p.Add(a, v(u(e))+8)) = a1
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 2))) = h(z)
	*I(p.Add(a, v(u(e))+32)) = -1
	*B(p.Add(a, v(u(e))+28)) = b(z)
	*I(p.Add(a, v(u(e))+24)) = z
	*I(p.Add(a, u(e))) = 10841320
	bL = Fn31732(m, c+64)
	a = m.M
	aA = -1
	*I(p.Add(a, v(u(c))+84)) = aA
	*I(p.Add(a, v(u(c))+68)) = ab
	*I(p.Add(a, v(u(c))+140)) = aA
	*I(p.Add(a, v(u(c))+136)) = az
	*I(p.Add(a, v(u(c))+124)) = ab
	bM = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bM
	cn = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = cn
	co = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = co
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	aB = c + 16
	A = Fn37598(m, c+248, c+176, e, a9, w, aa)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto g
	}
	bP = m.G0
	aC = 16
	K = bP - aC
	m.G0 = K
	Fn31705(m, K+8, A)
	a = m.M
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = cp
	bQ = Fn31744(m, aB, bN)
	a = m.M
	m.G0 = K + aC
	aD = c + 8
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	aF = bR + bS
	aG = base.I32_div_u_s(aF, i(26))
	aH = aE + aG<<2
	bT = *I(p.Add(a, v(u(A))+8))
	if bT != aE {
		goto p
	}
	aI = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = aI
	*I(p.Add(a, u(aD))) = aH
	a2 = *J(p.Add(a, v(u(c))+16))
	a3 = 32
	a4 = j(v(a2) >> (uint(a3) % 64))
	cq = *J(p.Add(a, v(u(c))+8))
	a5 = j(v(cq) >> (uint(a3) % 64))
	aJ = base.I32_wrap_i64(a5)
	X = base.I32_wrap_i64(a4)
	L = base.I32_wrap_i64(a2)
r:
	f = X
	aK = X + -3952
s:
	if f == aJ {
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 1))))
	if bV != 1 {
		goto b
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4)))
	if bW != 0 {
		goto b
	}
	aM = *I(p.Add(a, u(aL)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 44, 4)))
	bZ = m.T0[bY].(func(*base.Module, i) i)(m, aM)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto g
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 4)))
	if b1 != 0 {
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 4)))
	if b2 != bZ+-2 {
		goto b
	}
	b3 = m.G0
	aN = 16
	N = b3 - aN
	m.G0 = N
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8))) = 0
	b4 = Fn29370(m, f+64, N+8)
	a = m.M
	m.G0 = N + aN
	if b4 == 0 {
		goto b
	}
	a0 = 152
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aO = aK + a0
	if b5 != aO {
		f = f + a0
		aK = aO
		goto s
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	X = b6
	L = L + 4
	goto r
a:
	m.G0 = c + 336
	return s
j:
	Q = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = Q + 24
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	am = 1
	*I(p.Add(a, u(ah))) = bk + am
	*I(p.Add(a, u(O))) = Q
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = bl + am
	aj = Q
	goto h
t:
	s = 0
	goto a
n:
	V = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = V + 24
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bB + av
	*I(p.Add(a, u(T))) = V
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bC + av
	as = V
	goto l
e:
	cb = *I(p.Add(a, v(u(c))+308))
	aW = 24
	aX = cb + aW
	*I(p.Add(a, v(u(c))+308)) = aX
	cc = *I(p.Add(a, v(u(c))+304))
	aY = cc + aW
	*I(p.Add(a, v(u(c))+304)) = aY
	cd = *I(p.Add(a, v(u(c))+316))
	aZ = 1
	*I(p.Add(a, v(u(c))+316)) = cd + aZ
	Fn29670(m, c+284, aZ)
	a = m.M
	ce = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = ce + 1
	R = aX
	S = aY
	goto k
f:
	aS = 24
	aT = aQ + aS
	*I(p.Add(a, v(u(c))+236)) = aT
	b9 = *I(p.Add(a, v(u(c))+232))
	aU = b9 + aS
	*I(p.Add(a, v(u(c))+232)) = aU
	ca = *I(p.Add(a, v(u(c))+244))
	aV = 1
	*I(p.Add(a, v(u(c))+244)) = ca + aV
	Fn29670(m, c+212, aV)
	a = m.M
	*I(p.Add(a, v(u(c))+240)) = aR + 1
	G = aT
	W = aU
	goto o
g:
	return 0
p:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = bU + (aF-aG*26)*152
	goto q
u:
	aP = base.B2i32(f != aJ) & base.B2i32(a4 != a5)
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aP)
	if aP != 0 {
		goto t
	}
	b7 = *I(p.Add(a, v(u(c))+240))
	b8 = *I(p.Add(a, v(u(c))+236))
	aQ = b8
	aR = b7
	goto f
b:
	goto u
}
func Fn37828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, o, R, e, f, q, S, aB, r, s, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, T, aL, aM, aN, aO, U, V, A, C, aP, aQ, W i
	var E, F, X, Y, aR, aS, G, Z, g, K, aa, ab, ac, aT, aU, t i
	var aV, aW, L, ad, ae, aX, aY, aZ, af, N, a0, ag, a1, y, a2, ah i
	var a3, a4, a5, a6, z, a7, a8, a9, ba, bb, bc, bd, ai, k, O, aj i
	var ak, al, be, bf, w, bg, bh, P, am, an, bi, bj, bk, ao, Q, bl i
	var ap, bm, aq, bn, ar, bo, bp, bq, br, x, bs, bt, bu, bv, bw, as i
	var bx, by, bz, bA, bB, bC, bD, at, bE, l, au, av, bF, bG, bH, bI i
	var bJ, aw, bK, bL, ax, bM, bN, ay, bO, bP, az, bQ, n i
	var bR, bS, bT, bU, bV, bW, bX, bY d
	var bZ, b0 j
	_, _ = bw, bB
	aA = m.G0
	c = aA - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bR, bS) != 0 {
		q = o
		goto b
	}
	bT = *D(p.Add(a, u(e)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bT, bU) != 0 {
		q = o
		goto b
	}
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bW = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bV, bW) != 0 {
		q = o
		goto b
	}
	bX = *D(p.Add(a, v(u(e))+8))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bX, bY) != 0 {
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
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != S {
		goto g
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		n = S
		goto a
	}
g:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto h
	}
	T = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+T) < u(aM) {
		n = T
		goto a
	}
h:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+12))
	U = 20
	V = aN + aO*U
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = C
	*I(p.Add(a, v(u(c))+312)) = A
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aQ = *I(p.Add(a, v(u(l2))+12))
	W = aP + aQ*U
	E = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = E
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aS
	G = 0
	*I(p.Add(a, v(u(c))+292)) = G
	*I(p.Add(a, v(u(c))+288)) = G
	*I(p.Add(a, v(u(c))+284)) = G
	Z = c + 312
	g = c + 292
	K = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aU = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + aU*t
	aV = *I(p.Add(a, u(Z)))
	aW = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aV + aW*t + t
	L = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = L + t
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	ad = L
i:
	ae = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(aa)))
	if ae == aX {
		af = ad
		goto j
	}
	aY = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aY != 0 {
		goto k
	}
	aZ = *I(p.Add(a, u(K)))
	af = aZ
j:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	a2 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a2
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
l:
	a3 = *I(p.Add(a, v(u(c))+288))
	a4 = *I(p.Add(a, v(u(c))+284))
	if a3 == a4 {
		n = y
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+292))
	a6 = Fn29510(m, 0-Y, a5, e, f, s)
	a = m.M
	if a6 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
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
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	O = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bf = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + bf*w
	bg = *I(p.Add(a, u(ai)))
	bh = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bg + bh*w + w
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + w
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	am = P
m:
	an = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(aj)))
	if an == bi {
		ao = am
		goto n
	}
	bj = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bj != 0 {
		goto o
	}
	bk = *I(p.Add(a, u(O)))
	ao = bk
n:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = E
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bn
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
p:
	bo = *I(p.Add(a, v(u(c))+216))
	bp = *I(p.Add(a, v(u(c))+212))
	if bo == bp {
		goto e
	}
	bq = *I(p.Add(a, v(u(c))+220))
	br = Fn29510(m, 0-X, bq, f, e, s)
	a = m.M
	if br != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = E
	bs = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bs
	bt = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bt
	bu = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bu
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bv
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bw = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aG
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aE
	bx = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bx
	bZ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bZ
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = by
	b0 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b0
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bA = *I(p.Add(a, u(r)))
	bB = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto q
	}
	bD = *I(p.Add(a, u(r)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bE = *I(p.Add(a, v(u(r))+4))
	l = bD + (bz - bA)
r:
	if l == bE {
		goto s
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if au == 2 {
		goto c
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if av == 2 {
		goto c
	}
	switch au + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch av + -1 {
	case 0, 2:
		goto f
	default:
	}
d:
	l = l + 160
	goto r
a:
	m.G0 = c + 320
	return n
k:
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = a0 + ag
	*I(p.Add(a, u(K))) = N
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = a1 + ag
	ad = N
	goto i
t:
	n = 0
	goto a
o:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bl + ap
	*I(p.Add(a, u(O))) = Q
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bm + ap
	am = Q
	goto m
e:
	bN = *I(p.Add(a, v(u(c))+292))
	ay = 24
	*I(p.Add(a, v(u(c))+292)) = bN + ay
	bO = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bO + ay
	bP = *I(p.Add(a, v(u(c))+300))
	az = 1
	*I(p.Add(a, v(u(c))+300)) = bP + az
	Fn29670(m, c+268, az)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bQ + 1
	goto l
q:
	return 0
s:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 9, 1))))
	if bI != 0 {
		goto t
	}
	bJ = *I(p.Add(a, v(u(c))+220))
	aw = 24
	*I(p.Add(a, v(u(c))+220)) = bJ + aw
	bK = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bK + aw
	bL = *I(p.Add(a, v(u(c))+228))
	ax = 1
	*I(p.Add(a, v(u(c))+228)) = bL + ax
	Fn29670(m, c+196, ax)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bM + 1
	goto p
c:
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 9, 1))) = b(bH)
	goto d
f:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bF != 0 {
		goto d
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bG != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn38882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aw, c, L, ax, ay, az, aA, N, aB, aC, s, t, aD, aE, O, w i
	var x, P, Q, aF, aG, y, R, d, z, S, T, U, g, A, aH, aI i
	var aJ, aK, C, V, W, aL, aM, aN, X, D, aO, Y, aP, q, aQ, Z i
	var aa, E, aR, aS, aT, aU, ab, r, aV, aW, aX, aY, aZ, a0, a1, ac i
	var e, F, ad, ae, af, a2, a3, k, a4, a5, G, ag, ah, a6, a7, a8 i
	var ai, K, a9, aj, ba, ak, bb, al, bc, bd, be, bf, bg, bh, bi, bj i
	var am, an, bk, bl, l, bm, bn, bo, bp, n, bq, ao, br, bs, bt, bu i
	var bv, bw, bx, by, ap, bz, f, bA, aq, ar, bB, bC, bD, bE, bF, bG i
	var bH, as, bI, bJ, at, bK, bL, au, bM, bN, av, bO, o i
	var bP, bQ, bR, bS, bT, bU j
	_, _ = bq, bv
	aw = m.G0
	c = aw - 400
	m.G0 = c
	L = 1
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ax != L {
		goto g
	}
	ay = *I(p.Add(a, v(u(l2))+64))
	az = *I(p.Add(a, v(u(l2))+68))
	if u(ay+1) < u(az) {
		o = L
		goto b
	}
g:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aA != 1 {
		goto h
	}
	N = 1
	aB = *I(p.Add(a, v(u(l5))+64))
	aC = *I(p.Add(a, v(u(l5))+68))
	if u(aB+N) < u(aC) {
		o = N
		goto b
	}
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+392)) = t
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aE = *I(p.Add(a, v(u(l5))+12))
	O = aD + aE*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = x
	*I(p.Add(a, v(u(c))+384)) = w
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aG
	y = 0
	*I(p.Add(a, v(u(c))+372)) = y
	*I(p.Add(a, v(u(c))+368)) = y
	*I(p.Add(a, v(u(c))+364)) = y
	R = c + 392
	d = c + 372
	z = c + 368
	S = c + 364
	T = c + 380
	U = c + 376
	g = 24
	A = l5 + g
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aI = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aH + aI*g
	aJ = *I(p.Add(a, u(R)))
	aK = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aJ + aK*g + g
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
i:
	W = *I(p.Add(a, u(d)))
	aL = *I(p.Add(a, u(S)))
	if W == aL {
		X = V
		goto j
	}
	aM = Fn29994(m, Q, W, l2+g, A, l9)
	a = m.M
	if aM != 0 {
		goto k
	}
	aN = *I(p.Add(a, u(z)))
	X = aN
j:
	*I(p.Add(a, u(d))) = X
	q = 1
	*B(p.Add(a, v(u(c))+360)) = b(q)
	*I(p.Add(a, v(u(c))+356)) = s
	*I(p.Add(a, v(u(c))+352)) = t
	aQ = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aQ
	Fn30113(m, c+348, q)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+368)) = Z + aa
	E = l2 + aa
	Fn30113(m, c+348, 1)
	a = m.M
l:
	aR = *I(p.Add(a, v(u(c))+368))
	aS = *I(p.Add(a, v(u(c))+364))
	if aR == aS {
		o = q
		goto b
	}
	aT = *I(p.Add(a, v(u(c))+372))
	aU = Fn29994(m, 0-Q, aT, E, A, l9)
	a = m.M
	if aU != 0 {
		o = q
		goto b
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bP
	ab = l8 + 8
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = bQ
	r = 0
	*B(p.Add(a, v(u(c))+312)) = b(r)
	aV = 1
	*B(p.Add(a, v(u(c))+308)) = b(aV)
	*I(p.Add(a, v(u(c))+304)) = s
	*I(p.Add(a, v(u(c))+300)) = t
	aW = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = aW
	aX = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = aX
	aY = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = aY
	aZ = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = aZ
	*I(p.Add(a, v(u(c))+280)) = l2
	a0 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = a1
	*I(p.Add(a, v(u(c))+268)) = r
	*I(p.Add(a, v(u(c))+264)) = r
	*I(p.Add(a, v(u(c))+260)) = r
	ac = c + 384
	e = c + 268
	F = c + 264
	ad = c + 260
	ae = c + 276
	af = c + 272
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l5))+56))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a2 + a3*k
	a4 = *I(p.Add(a, u(ac)))
	a5 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a4 + a5*k + k
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ag = G
m:
	ah = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, u(ad)))
	if ah == a6 {
		ai = ag
		goto n
	}
	a7 = Fn29994(m, P, ah, l5+k, E, l9)
	a = m.M
	if a7 != 0 {
		goto o
	}
	a8 = *I(p.Add(a, u(F)))
	ai = a8
n:
	*I(p.Add(a, u(e))) = ai
	ak = 1
	*B(p.Add(a, v(u(c))+256)) = b(ak)
	*I(p.Add(a, v(u(c))+252)) = x
	*I(p.Add(a, v(u(c))+248)) = w
	bb = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bb
	Fn30113(m, c+244, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = al
	*I(p.Add(a, v(u(c))+264)) = al + 24
	Fn30113(m, c+244, 1)
	a = m.M
p:
	bc = *I(p.Add(a, v(u(c))+264))
	bd = *I(p.Add(a, v(u(c))+260))
	if bc == bd {
		goto d
	}
	be = *I(p.Add(a, v(u(c))+268))
	bf = Fn29994(m, 0-P, be, A, E, l9)
	a = m.M
	if bf != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+12))
	bh = *I(p.Add(a, v(u(l5))+12))
	if bg != bh {
		goto a
	}
	bi = *I(p.Add(a, v(u(l2))+16))
	bj = *I(p.Add(a, v(u(l5))+16))
	if bi != bj {
		goto a
	}
	if l6 == 0 {
		goto q
	}
	am = *I(p.Add(a, v(u(c))+276))
	an = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto r
	}
	if an < am {
		goto e
	}
r:
	if an < am {
		goto a
	}
f:
	bH = *I(p.Add(a, v(u(c))+268))
	as = 24
	*I(p.Add(a, v(u(c))+268)) = bH + as
	bI = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bI + as
	bJ = *I(p.Add(a, v(u(c))+276))
	at = 1
	*I(p.Add(a, v(u(c))+276)) = bJ + at
	Fn30113(m, c+244, at)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bK + 1
	goto p
b:
	m.G0 = c + 400
	return o
k:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aO + Y
	*I(p.Add(a, u(z))) = D
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aP + Y
	V = D
	goto i
s:
	o = 0
	goto b
o:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a9 + aj
	*I(p.Add(a, u(F))) = K
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + aj
	ag = K
	goto m
d:
	bL = *I(p.Add(a, v(u(c))+372))
	au = 24
	*I(p.Add(a, v(u(c))+372)) = bL + au
	bM = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bM + au
	bN = *I(p.Add(a, v(u(c))+380))
	av = 1
	*I(p.Add(a, v(u(c))+380)) = bN + av
	Fn30113(m, c+348, av)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bO + 1
	goto l
a:
	bR = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bR
	bS = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bS
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = x
	*I(p.Add(a, v(u(c))+196)) = w
	bm = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bm
	bn = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bn
	bo = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bo
	bp = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bp
	*I(p.Add(a, v(u(c))+176)) = l5
	n = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 2))) = h(l)
	*I(p.Add(a, v(u(n))+24)) = -1
	*B(p.Add(a, v(u(n))+20)) = b(l)
	*I(p.Add(a, v(u(n))+16)) = l
	bq = Fn29995(m, c+48)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+68)) = ao
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = ao
	*I(p.Add(a, v(u(c))+116)) = l3
	br = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = br
	bT = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bT
	bs = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bs
	bU = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bU
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bu = *I(p.Add(a, u(l10)))
	bv = Fn29978(m, c+280, c+176, n, l8, l9, l10)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto t
	}
	bx = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+12)) = bx
	by = *I(p.Add(a, u(l10)))
	*I(p.Add(a, v(u(c))+8)) = by + (bt - bu)
	ap = c + 8
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	f = bz
u:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if f == bA {
		goto v
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if aq == 2 {
		goto w
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	if ar != 2 {
		goto x
	}
w:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37903(m, bB)
	a = m.M
c:
	f = f + 160
	goto u
e:
	bk = *I(p.Add(a, v(u(c))+272))
	bl = *I(p.Add(a, v(u(c))+376))
	if bk == bl+1 {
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
	if bG != 0 {
		goto s
	}
	goto f
v:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))))
	goto y
x:
	switch aq + -1 {
	case 0, 2:
		goto z
	default:
	}
	switch ar + -1 {
	case 0, 2:
	default:
		goto c
	}
z:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if bC != 0 {
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 4)))
	if bD != 0 {
		goto c
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37978(m, bE)
	a = m.M
	goto c
}
func Fn39134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, c, o, R, e, f, q, S, aA, r, s, aB, aC, aD, T, aE i
	var aF, aG, aH, aI, U, aJ, aK, A, C, aL, aM, V, E, F, W, X i
	var aN, aO, G, Y, g, K, Z, aa, ab, aP, aQ, t, aR, aS, L, ac i
	var ad, aT, aU, aV, ae, N, aW, af, aX, y, aY, ag, aZ, a0, a1, a2 i
	var z, a3, a4, a5, a6, a7, a8, a9, ah, k, O, ai, aj, ak, ba, bb i
	var w, bc, bd, P, al, am, be, bf, bg, an, Q, bh, ao, bi, ap, bj i
	var aq, bk, bl, bm, bn, x, bo, bp, bq, br, bs, ar, bt, bu, bv, bw i
	var bx, by, bz, as, bA, l, at, au, bB, bC, bD, bE, bF, av, bG, bH i
	var aw, bI, bJ, ax, bK, bL, ay, bM, n i
	var bN, bO, bP, bQ, bR, bS, bT, bU d
	var bV, bW j
	_, _ = bs, bx
	az = m.G0
	c = az - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bN, bO) != 0 {
		q = o
		goto b
	}
	bP = *D(p.Add(a, u(e)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bP, bQ) != 0 {
		q = o
		goto b
	}
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bS = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bR, bS) != 0 {
		q = o
		goto b
	}
	bT = *D(p.Add(a, v(u(e))+8))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bT, bU) != 0 {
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
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != S {
		goto g
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = S
		goto a
	}
g:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto h
	}
	U = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+U) < u(aK) {
		n = U
		goto a
	}
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = C
	*I(p.Add(a, v(u(c))+312)) = A
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	V = aL + aM*20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = E
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aO
	G = 0
	*I(p.Add(a, v(u(c))+292)) = G
	*I(p.Add(a, v(u(c))+288)) = G
	*I(p.Add(a, v(u(c))+284)) = G
	Y = c + 312
	g = c + 292
	K = c + 288
	Z = c + 284
	aa = c + 300
	ab = c + 296
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aP + aQ*t
	aR = *I(p.Add(a, u(Y)))
	aS = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aR + aS*t + t
	L = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = L + t
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	ac = L
i:
	ad = *I(p.Add(a, u(g)))
	aT = *I(p.Add(a, u(Z)))
	if ad == aT {
		ae = ac
		goto j
	}
	aU = Fn29510(m, X, ad, l1+t, f, s)
	a = m.M
	if aU != 0 {
		goto k
	}
	aV = *I(p.Add(a, u(K)))
	ae = aV
j:
	*I(p.Add(a, u(g))) = ae
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	aY = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aY
	Fn29670(m, c+268, y)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ag
	*I(p.Add(a, v(u(c))+288)) = ag + 24
	Fn29670(m, c+268, 1)
	a = m.M
l:
	aZ = *I(p.Add(a, v(u(c))+288))
	a0 = *I(p.Add(a, v(u(c))+284))
	if aZ == a0 {
		n = y
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+292))
	a2 = Fn29510(m, 0-X, a1, e, f, s)
	a = m.M
	if a2 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a3 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a3)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a4 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a4
	a5 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a5
	a6 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a6
	a7 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a7
	*I(p.Add(a, v(u(c))+232)) = l1
	a8 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a9
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ah = c + 304
	k = c + 220
	O = c + 216
	ai = c + 212
	aj = c + 228
	ak = c + 224
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bb = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ba + bb*w
	bc = *I(p.Add(a, u(ah)))
	bd = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bc + bd*w + w
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + w
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	al = P
m:
	am = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(ai)))
	if am == be {
		an = al
		goto n
	}
	bf = Fn29510(m, W, am, l2+w, e, s)
	a = m.M
	if bf != 0 {
		goto o
	}
	bg = *I(p.Add(a, u(O)))
	an = bg
n:
	*I(p.Add(a, u(k))) = an
	ap = 1
	*B(p.Add(a, v(u(c))+208)) = b(ap)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = E
	bj = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bj
	Fn29670(m, c+196, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = aq
	*I(p.Add(a, v(u(c))+216)) = aq + 24
	Fn29670(m, c+196, 1)
	a = m.M
p:
	bk = *I(p.Add(a, v(u(c))+216))
	bl = *I(p.Add(a, v(u(c))+212))
	if bk == bl {
		goto e
	}
	bm = *I(p.Add(a, v(u(c))+220))
	bn = Fn29510(m, 0-W, bm, f, e, s)
	a = m.M
	if bn != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = E
	bo = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bo
	bp = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bp
	bq = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bq
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = br
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bs = Fn29511(m, c+32)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+52)) = ar
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = ar
	*I(p.Add(a, v(u(c))+100)) = aD
	bt = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bt
	bV = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bV
	bu = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bu
	bW = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bW
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bw = *I(p.Add(a, u(r)))
	bx = Fn29491(m, c+232, c+160, c, aB, s, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto q
	}
	bz = *I(p.Add(a, u(r)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bA = *I(p.Add(a, v(u(r))+4))
	l = bz + (bv - bw)
r:
	if l == bA {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au == 2 {
		goto c
	}
	switch at + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch au + -1 {
	case 0, 2:
		goto f
	default:
	}
d:
	l = l + 160
	goto r
a:
	m.G0 = c + 320
	return n
k:
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = 1
	*I(p.Add(a, u(aa))) = aW + af
	*I(p.Add(a, u(K))) = N
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = aX + af
	ac = N
	goto i
t:
	n = 0
	goto a
o:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(aj))) = bh + ao
	*I(p.Add(a, u(O))) = Q
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = bi + ao
	al = Q
	goto m
e:
	bJ = *I(p.Add(a, v(u(c))+292))
	ax = 24
	*I(p.Add(a, v(u(c))+292)) = bJ + ax
	bK = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+300))
	ay = 1
	*I(p.Add(a, v(u(c))+300)) = bL + ay
	Fn29670(m, c+268, ay)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bM + 1
	goto l
q:
	return 0
s:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 9, 1))))
	if bE != 0 {
		goto t
	}
	bF = *I(p.Add(a, v(u(c))+220))
	av = 24
	*I(p.Add(a, v(u(c))+220)) = bF + av
	bG = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bG + av
	bH = *I(p.Add(a, v(u(c))+228))
	aw = 1
	*I(p.Add(a, v(u(c))+228)) = bH + aw
	Fn29670(m, c+196, aw)
	a = m.M
	bI = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bI + 1
	goto p
c:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 9, 1))) = b(bD)
	goto d
f:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bB != 0 {
		goto d
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bC != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn40717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c, o, R, e, f, q, S, aK, T, r, aL, aM, aN, U, aO i
	var aP, aQ, aR, aS, V, aT, aU, W, aV, C, E, F, aW, aX, X, Y i
	var aY, G, K, L, Z, aa, aZ, a0, s, ab, g, N, ac, ad, ae, a1 i
	var a2, O, a3, a4, af, ag, ah, a5, a6, ai, a7, aj, a8, a9, y, ba i
	var ak, bb, bc, bd, be, l, bf, bg, bh, bi, z, bj, bk, bl, al, k i
	var P, am, an, ao, bm, bn, Q, bo, bp, ap, aq, bq, br, ar, bs, as i
	var bt, bu, at, bv, au, bw, bx, by, bz, t, bA, bB, bC, av, bD, w i
	var bE, aw, bF, bG, bH, ax, x, bI, bJ, ay, A, bK, az, bL, bM, aA i
	var aB, aC, bN, bO, aD, aE, bP, bQ, aF, bR, bS, aG, bT, bU, aH, bV i
	var bW, aI, bX, n i
	var bY, bZ, b0, b1, b2, b3, b4, b5 d
	var b6, b7, b8, b9, ca j
	_, _ = bE, bK
	aJ = m.G0
	c = aJ - 336
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bY, bZ) != 0 {
		q = o
		goto b
	}
	b0 = *D(p.Add(a, u(e)))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(b0, b1) != 0 {
		q = o
		goto b
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b3 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(b2, b3) != 0 {
		q = o
		goto b
	}
	b4 = *D(p.Add(a, v(u(e))+8))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b4, b5) != 0 {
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
	U = *I(p.Add(a, v(u(l0))+4))
	aO = *I(p.Add(a, u(l0)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aP != S {
		goto f
	}
	aQ = *I(p.Add(a, v(u(l1))+64))
	aR = *I(p.Add(a, v(u(l1))+68))
	if u(aQ+1) < u(aR) {
		n = S
		goto a
	}
f:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aS != 1 {
		goto g
	}
	V = 1
	aT = *I(p.Add(a, v(u(l2))+64))
	aU = *I(p.Add(a, v(u(l2))+68))
	if u(aT+V) < u(aU) {
		n = V
		goto a
	}
g:
	W = *I(p.Add(a, v(u(l1))+16))
	if -1 < W {
		goto h
	}
	C = U + 4
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+328)) = F
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aX = *I(p.Add(a, v(u(l2))+12))
	X = aW + aX*44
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
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = a0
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
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = a1 + (s-a2)*O
	a3 = *I(p.Add(a, u(ab)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a3 + (s-a4)*O + af
	ag = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ag
l:
	ah = *I(p.Add(a, u(g)))
	a5 = *I(p.Add(a, u(ac)))
	if ah == a5 {
		goto c
	}
	a6 = Fn29510(m, aa, ah+-24, l1+O, f, r)
	a = m.M
	if a6 == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ai + -24
	*I(p.Add(a, u(N))) = ai
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = a7 + aj
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a8 + aj
	goto l
a:
	m.G0 = c + 336
	return n
h:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	C = aV + W*24
	goto i
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	G = aY + Y*24
	goto k
m:
	y = 1
	*B(p.Add(a, v(u(c))+296)) = b(y)
	*I(p.Add(a, v(u(c))+292)) = E
	*I(p.Add(a, v(u(c))+288)) = F
	ba = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = ba
	Fn30981(m, c+284, y)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = ak
	*I(p.Add(a, v(u(c))+304)) = ak + -24
	Fn30981(m, c+284, 1)
	a = m.M
n:
	bb = *I(p.Add(a, v(u(c))+304))
	bc = *I(p.Add(a, v(u(c))+300))
	if bb == bc {
		n = y
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+308))
	be = Fn29510(m, 0-aa, bd+-24, e, f, r)
	a = m.M
	if be != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	bf = 1
	*B(p.Add(a, v(u(c))+276)) = b(bf)
	*I(p.Add(a, v(u(c))+272)) = E
	*I(p.Add(a, v(u(c))+268)) = F
	bg = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = bg
	bh = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = bh
	*I(p.Add(a, v(u(c))+248)) = l1
	bi = *I(p.Add(a, v(u(c))+304))
	z = -24
	*I(p.Add(a, v(u(c))+260)) = bi + z
	bj = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bj + z
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bl
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	al = c + 320
	k = c + 236
	P = c + 232
	am = c + 228
	an = c + 244
	ao = c + 240
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bm + (l-bn)*Q
	bo = *I(p.Add(a, u(al)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bo + (l-bp)*Q + z
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + z
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ap
o:
	aq = *I(p.Add(a, u(k)))
	bq = *I(p.Add(a, u(am)))
	if aq == bq {
		goto d
	}
	br = Fn29510(m, Z, aq+-24, l2+Q, e, r)
	a = m.M
	if br == 0 {
		goto d
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(P))) = ar
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	as = 1
	*I(p.Add(a, u(an))) = bs + as
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = bt + as
	goto o
c:
	a9 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a9
	goto m
p:
	n = 0
	goto a
q:
	at = 1
	*B(p.Add(a, v(u(c))+224)) = b(at)
	*I(p.Add(a, v(u(c))+220)) = K
	*I(p.Add(a, v(u(c))+216)) = L
	bv = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bv
	Fn30981(m, c+212, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = au
	*I(p.Add(a, v(u(c))+232)) = au + -24
	Fn30981(m, c+212, 1)
	a = m.M
r:
	bw = *I(p.Add(a, v(u(c))+232))
	bx = *I(p.Add(a, v(u(c))+228))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+236))
	bz = Fn29510(m, 0-Z, by+-24, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, v(u(c))+208)) = b(t)
	*B(p.Add(a, v(u(c))+204)) = b(t)
	*I(p.Add(a, v(u(c))+200)) = K
	*I(p.Add(a, v(u(c))+196)) = L
	bA = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bA
	bB = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bB
	bC = *I(p.Add(a, v(u(c))+232))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bC + av
	bD = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bD + av
	*I(p.Add(a, v(u(c))+176)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bE = Fn35543(m, c+64)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+84)) = aw
	*I(p.Add(a, v(u(c))+68)) = aO
	*I(p.Add(a, v(u(c))+140)) = aw
	*I(p.Add(a, v(u(c))+124)) = aN
	bF = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bF
	b6 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b6
	bG = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = bG
	b7 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = b7
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	ax = c + 8
	x = Fn40694(m, c+248, c+176, w, aL, r, T)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto s
	}
	bJ = m.G0
	ay = 16
	A = bJ - ay
	m.G0 = A
	Fn35556(m, A+8, x)
	a = m.M
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = b8
	bK = Fn35557(m, ax, bH)
	a = m.M
	m.G0 = A + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aA = bL + bM
	aB = base.I32_div_u_s(aA, i(28))
	aC = az + aB<<2
	bN = *I(p.Add(a, v(u(x))+8))
	if bN != az {
		goto t
	}
	aD = 0
u:
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, u(c))) = aC
	b9 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b9
	ca = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = ca
	aE = Fn35555(m, c+16)
	a = m.M
	if aE == 0 {
		goto v
	}
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(bP)
v:
	if aE != 0 {
		goto p
	}
	bQ = *I(p.Add(a, v(u(c))+236))
	aF = -24
	*I(p.Add(a, v(u(c))+236)) = bQ + aF
	bR = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bR + aF
	bS = *I(p.Add(a, v(u(c))+244))
	aG = 1
	*I(p.Add(a, v(u(c))+244)) = bS + aG
	Fn30981(m, c+212, aG)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bT + 1
	goto r
d:
	bu = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bu
	goto q
e:
	bU = *I(p.Add(a, v(u(c))+308))
	aH = -24
	*I(p.Add(a, v(u(c))+308)) = bU + aH
	bV = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bV + aH
	bW = *I(p.Add(a, v(u(c))+316))
	aI = 1
	*I(p.Add(a, v(u(c))+316)) = bW + aI
	Fn30981(m, c+284, aI)
	a = m.M
	bX = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bX + 1
	goto n
s:
	return 0
t:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = bO + (aA-aB*28)*144
	goto u
}
func Fn40829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, T, e, f, aV, g, U, x, V, aW, W, q, y, X, aX i
	var Y, aY, aZ, a0, a1, a2, Z, a3, a4, C, E, aa, a5, F, G, K i
	var ab, ac, a6, a7, L, ad, k, N, ae, af, ag, a8, a9, r, ba, bb i
	var O, ah, ai, bc, bd, be, aj, P, bf, ak, bg, z, bh, al, bi, bj i
	var bk, bl, n, bm, bn, bo, bp, bq, am, br, bs, an, l, Q, ao, ap i
	var aq, bt, bu, R, bv, bw, ar, as, at, bx, by, au, bz, av, bA, bB i
	var aw, bC, ax, bD, bE, bF, bG, s, bH, bI, bJ, ay, bK, t, bL, az i
	var bM, bN, bO, aA, w, bP, bQ, aB, A, bR, aC, bS, bT, aD, aE, aF i
	var bU, bV, aG, aH, bW, bX, aI, bY, bZ, aJ, b0, b1, aK, b2, b3, aL i
	var b4, o i
	var aM, aN, aO, S, aP, b5, aQ, aR, aS, aT, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf, cg, ch, ci j
	_, _ = bL, bR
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
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = base.F64_add(b5, aQ)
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
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		x = U
		goto c
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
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
	Y = *I(p.Add(a, v(u(l0))+4))
	aY = *I(p.Add(a, u(l0)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aZ != V {
		goto h
	}
	a0 = *I(p.Add(a, v(u(l1))+64))
	a1 = *I(p.Add(a, v(u(l1))+68))
	if u(a0+1) < u(a1) {
		o = V
		goto a
	}
h:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a2 != 1 {
		goto i
	}
	Z = 1
	a3 = *I(p.Add(a, v(u(l2))+64))
	a4 = *I(p.Add(a, v(u(l2))+68))
	if u(a3+Z) < u(a4) {
		o = Z
		goto a
	}
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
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
	a6 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+396)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = a7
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
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a8 + a9*r
	ba = *I(p.Add(a, u(ad)))
	bb = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = ba + bb*r + r
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + r
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
l:
	ai = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, u(ae)))
	if ai == bc {
		aj = ah
		goto m
	}
	bd = Fn29994(m, ac, ai, l1+r, f, q)
	a = m.M
	if bd != 0 {
		goto n
	}
	be = *I(p.Add(a, u(N)))
	aj = be
m:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+376)) = b(z)
	*I(p.Add(a, v(u(c))+372)) = E
	*I(p.Add(a, v(u(c))+368)) = C
	bh = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = bh
	Fn30113(m, c+364, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = al
	*I(p.Add(a, v(u(c))+384)) = al + 24
	Fn30113(m, c+364, 1)
	a = m.M
o:
	bi = *I(p.Add(a, v(u(c))+384))
	bj = *I(p.Add(a, v(u(c))+380))
	if bi == bj {
		o = z
		goto a
	}
	bk = *I(p.Add(a, v(u(c))+388))
	bl = Fn29994(m, 0-ac, bk, e, f, q)
	a = m.M
	if bl != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+328)) = b(n)
	bm = 1
	*B(p.Add(a, v(u(c))+324)) = b(bm)
	*I(p.Add(a, v(u(c))+320)) = E
	*I(p.Add(a, v(u(c))+316)) = C
	bn = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = bn
	bo = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = bo
	bp = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = bp
	bq = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bq
	*I(p.Add(a, v(u(c))+296)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = ca
	am = y + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = cb
	br = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+292)) = br
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = bs
	*I(p.Add(a, v(u(c))+284)) = n
	*I(p.Add(a, v(u(c))+280)) = n
	*I(p.Add(a, v(u(c))+276)) = n
	an = c + 400
	l = c + 284
	Q = c + 280
	ao = c + 276
	ap = c + 292
	aq = c + 288
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bu = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bt + (n-bu)*R
	bv = *I(p.Add(a, u(an)))
	bw = *I(p.Add(a, v(u(l2))+60))
	ar = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bv + (n-bw)*R + ar
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + ar
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
p:
	at = *I(p.Add(a, u(l)))
	bx = *I(p.Add(a, u(ao)))
	if at == bx {
		goto d
	}
	by = Fn29994(m, ab, at+-24, l2+R, e, q)
	a = m.M
	if by == 0 {
		goto d
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	av = 1
	*I(p.Add(a, u(ap))) = bz + av
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bA + av
	goto p
a:
	m.G0 = c + 416
	return o
f:
	aT = S
	goto g
j:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 28, 4)))
	F = a5 + aa*24
	goto k
n:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bf + ak
	*I(p.Add(a, u(N))) = P
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bg + ak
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
	bC = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bC
	Fn30283(m, c+260, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = ax
	*I(p.Add(a, v(u(c))+280)) = ax + -24
	Fn30283(m, c+260, 1)
	a = m.M
s:
	bD = *I(p.Add(a, v(u(c))+280))
	bE = *I(p.Add(a, v(u(c))+276))
	if bD == bE {
		goto e
	}
	bF = *I(p.Add(a, v(u(c))+284))
	bG = Fn29994(m, 0-ab, bF+-24, f, e, q)
	a = m.M
	if bG != 0 {
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+224)) = b(s)
	*B(p.Add(a, v(u(c))+220)) = b(s)
	*I(p.Add(a, v(u(c))+216)) = G
	*I(p.Add(a, v(u(c))+212)) = K
	bH = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bH
	bI = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bI
	bJ = *I(p.Add(a, v(u(c))+280))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bJ + ay
	bK = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bK + ay
	*I(p.Add(a, v(u(c))+192)) = l2
	cc = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = cc
	cd = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = cd
	t = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 2))) = h(s)
	*I(p.Add(a, v(u(t))+24)) = -1
	*B(p.Add(a, v(u(t))+20)) = b(s)
	*I(p.Add(a, v(u(t))+16)) = s
	bL = Fn29995(m, c+64)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+84)) = az
	*I(p.Add(a, v(u(c))+68)) = aY
	*I(p.Add(a, v(u(c))+148)) = az
	*I(p.Add(a, v(u(c))+132)) = aX
	bM = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bM
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = ce
	bN = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bN
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = cf
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aA = c + 8
	w = Fn40846(m, c+296, c+192, t, y, q, W)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto t
	}
	bQ = m.G0
	aB = 16
	A = bQ - aB
	m.G0 = A
	Fn35752(m, A+8, w)
	a = m.M
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = cg
	bR = Fn35753(m, aA, bO)
	a = m.M
	m.G0 = A + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aD = bS + bT
	aE = base.I32_div_u_s(aD, i(25))
	aF = aC + aE<<2
	bU = *I(p.Add(a, v(u(w))+8))
	if bU != aC {
		goto u
	}
	aG = 0
v:
	*I(p.Add(a, v(u(c))+4)) = aG
	*I(p.Add(a, u(c))) = aF
	ch = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = ch
	ci = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = ci
	aH = Fn35751(m, c+16)
	a = m.M
	if aH == 0 {
		goto w
	}
	bW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(bW)
w:
	if aH != 0 {
		goto q
	}
	bX = *I(p.Add(a, v(u(c))+284))
	aI = -24
	*I(p.Add(a, v(u(c))+284)) = bX + aI
	bY = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bY + aI
	bZ = *I(p.Add(a, v(u(c))+292))
	aJ = 1
	*I(p.Add(a, v(u(c))+292)) = bZ + aJ
	Fn30283(m, c+260, aJ)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b0 + 1
	goto s
d:
	bB = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bB
	goto r
e:
	b1 = *I(p.Add(a, v(u(c))+388))
	aK = 24
	*I(p.Add(a, v(u(c))+388)) = b1 + aK
	b2 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = b2 + aK
	b3 = *I(p.Add(a, v(u(c))+396))
	aL = 1
	*I(p.Add(a, v(u(c))+396)) = b3 + aL
	Fn30113(m, c+364, aL)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = b4 + 1
	goto o
t:
	return 0
u:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = bV + (aD-aE*25)*160
	goto v
}
func Fn42086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var h, A, aV, aW, l, C, aX, aY, aZ, n, E, a0, a1, F, G, a2 i
	var a3, a4, a5, a6, a7, a8 i
	var a9, ba, c, ac, bb, r, s, bc, bd, be, bf, e, bg, bh, bi, bj d
	var g, o, ad, H, bk, I, K, ae, af, bl, bm, bn, bo, t, w, bp d
	var bq, br, bs, f, x, L, N, O, P, Q, bt, R, ag, S, ah, T d
	var ai, bu, aj, y, bv, ak, z, bw, bx, al, by, am, an, bz, ao, q d
	var ap, aq, ar, as, bA, at, U, V, W, X, bB, au, av, Y, aw, Z d
	var ax, ay, az, bC, bD, aA, aB, aa, aC, aD, ab, aE, aF d
	_ = aY
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = base.AtomicLoad32_8u(m, i(0), i(18372784))
	if aH&1 != 0 {
		goto f
	}
	aI = Fn8947(m, 18372784)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372776, 8))) = 4586165620538955093
	Fn8949(m, 18372784)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = base.AtomicLoad32_8u(m, i(0), i(18372800))
	if aL&1 != 0 {
		goto g
	}
	aM = Fn8947(m, 18372800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372792, 8))) = 4599676419421066581
	Fn8949(m, 18372800)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	aP = base.AtomicLoad32_8u(m, i(0), i(18372816))
	if aP&1 != 0 {
		goto h
	}
	aQ = Fn8947(m, 18372816)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372808, 8))) = 4589468260265693457
	Fn8949(m, 18372816)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_add(a9, ba)
	c = Fn42001(m, b+40, l1+24, l0+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aU = m.G0
	h = aU - 16
	m.G0 = h
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto l
	}
	if u(A) < 1045430272 {
		e = c
		goto b
	}
	bb = Fn11985(m, c, d(0), 0)
	a = m.M
	e = bb
b:
	m.G0 = h + 16
	aW = m.G0
	l = aW - 16
	m.G0 = l
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto m
	}
	if u(C) < 1044381696 {
		g = c
		goto d
	}
	bg = Fn11988(m, c, d(0), 0)
	a = m.M
	g = bg
d:
	m.G0 = l + 16
	o = d(1)
	ad = base.F64_div(o, base.F64_sub(o, base.F64_mul(e, base.F64_mul(ac, e))))
	H = base.F64_sqrt(ad)
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	I = base.F64_div(bk, H)
	K = base.F64_mul(I, I)
	ae = base.F64_mul(g, g)
	af = base.F64_mul(base.F64_add(base.F64_mul(ae, d(3)), o), K)
	aY = 0
	bl = *D(p.Add(a, base.MemoryEA(m, 0, 18372776, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(c, base.F64_mul(base.F64_mul(base.F64_div(base.F64_mul(g, H), base.F64_mul(ad, base.F64_mul(base.F64_sub(o, ac), H))), K), base.F64_sub(d(0.5), base.F64_mul(af, bl))))
	bm = *D(p.Add(a, base.MemoryEA(m, 0, 18372808, 8)))
	bn = *D(p.Add(a, k[22]))
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto n
	}
	if u(E) < 1044816030 {
		f = d(1)
		goto c
	}
	bo = Fn11982(m, c, d(0))
	a = m.M
	f = bo
c:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(I, base.F64_add(base.F64_mul(base.F64_mul(ae, K), base.F64_sub(base.F64_mul(af, bm), bn)), o)), f)
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))))
	if a1 != 1 {
		goto e
	}
	F = l0 + 296
	x = d(0)
	G = 15
	L = x
	N = x
	O = x
	P = x
o:
	if G == 0 {
		goto e
	}
	Fn42085(m, F, l1, l4, l5, b+40, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = *D(p.Add(a, v(u(b))+32))
	bt = *D(p.Add(a, u(l3)))
	R = base.F64_sub(Q, bt)
	ag = base.F64_abs(R)
	S = *D(p.Add(a, v(u(b))+40))
	ah = *D(p.Add(a, u(l2)))
	T = base.F64_sub(S, ah)
	ai = base.F64_abs(T)
	if base.F64_lt(ai, d(1e-10)) == 0 {
		goto p
	}
	if base.F64_lt(ag, d(1e-10)) != 0 {
		goto e
	}
p:
	if base.F64_gt(ai, d(1e-06)) != 0 {
		goto q
	}
	if base.F64_gt(ag, d(1e-06)) == 0 {
		at = ah
		U = L
		V = N
		W = O
		X = P
		goto r
	}
q:
	bu = *D(p.Add(a, u(l4)))
	*D(p.Add(a, v(u(b))+16)) = bu
	aj = *D(p.Add(a, u(l5)))
	if base.F64_gt(aj, d(0)) != 0 {
		goto s
	}
	y = d(1e-06)
t:
	*D(p.Add(a, v(u(b))+24)) = base.F64_add(aj, y)
	Fn42085(m, F, l1, b+16, b+24, b+8, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bv = *D(p.Add(a, u(l5)))
	*D(p.Add(a, v(u(b))+24)) = bv
	ak = *D(p.Add(a, u(l4)))
	if base.F64_gt(ak, d(0)) != 0 {
		goto u
	}
	z = d(1e-06)
v:
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(ak, z)
	bw = *D(p.Add(a, v(u(b))+8))
	bx = *D(p.Add(a, u(b)))
	Fn42085(m, F, l1, b+16, b+24, b+8, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = base.F64_div(base.F64_sub(bw, S), y)
	by = *D(p.Add(a, u(b)))
	am = base.F64_div(base.F64_sub(by, Q), z)
	an = base.F64_div(base.F64_neg(base.F64_sub(bx, Q)), y)
	bz = *D(p.Add(a, v(u(b))+8))
	ao = base.F64_div(base.F64_sub(bz, S), z)
	q = base.F64_add(base.F64_mul(al, am), base.F64_mul(an, ao))
	if base.F64_eq(q, d(0)) != 0 {
		ap = L
		aq = N
		ar = O
		as = P
		goto w
	}
	ap = base.F64_div(al, q)
	aq = base.F64_div(an, q)
	ar = base.F64_div(base.F64_neg(ao), q)
	as = base.F64_div(am, q)
w:
	bA = *D(p.Add(a, u(l2)))
	at = bA
	U = ap
	V = aq
	W = ar
	X = as
r:
	if base.F64_eq(at, d(0)) != 0 {
		goto i
	}
	bB = *D(p.Add(a, u(l5)))
	au = d(0.3)
	av = base.F64_add(base.F64_mul(T, X), base.F64_mul(R, W))
	if base.F64_gt(av, au) != 0 {
		goto x
	}
	Y = av
y:
	if base.F64_lt(Y, d(-0.3)) != 0 {
		goto z
	}
	aw = Y
A:
	Z = base.F64_sub(bB, aw)
	*D(p.Add(a, u(l5))) = Z
	ax = d(-3.141592653589793)
	if base.F64_lt(Z, ax) != 0 {
		az = ax
		goto B
	}
	ay = d(3.141592653589793)
	if base.F64_gt(Z, ay) == 0 {
		goto i
	}
	az = ay
B:
	*D(p.Add(a, u(l5))) = az
i:
	bC = *D(p.Add(a, u(l3)))
	if base.F64_eq(bC, d(0)) != 0 {
		goto j
	}
	bD = *D(p.Add(a, u(l4)))
	aA = d(0.3)
	aB = base.F64_add(base.F64_mul(T, V), base.F64_mul(R, U))
	if base.F64_gt(aB, aA) != 0 {
		goto C
	}
	aa = aB
D:
	if base.F64_lt(aa, d(-0.3)) != 0 {
		goto E
	}
	aC = aa
F:
	*D(p.Add(a, u(l4))) = base.F64_sub(bD, aC)
	a5 = base.AtomicLoad32_8u(m, i(0), i(18372832))
	if a5&1 != 0 {
		goto k
	}
	a6 = Fn8947(m, 18372832)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372824, 8))) = 4609753056924675352
	Fn8949(m, 18372832)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
k:
	aD = *D(p.Add(a, u(l4)))
	ab = *D(p.Add(a, base.MemoryEA(m, 0, 18372824, 8)))
	aE = base.F64_neg(ab)
	if base.F64_lt(aD, aE) != 0 {
		aF = aE
		goto G
	}
	if base.F64_gt(aD, ab) == 0 {
		goto j
	}
	aF = ab
G:
	*D(p.Add(a, u(l4))) = aF
j:
	G = G + -1
	L = U
	N = V
	O = W
	P = X
	goto o
a:
	return
l:
	if !(u(A) < 2146435072) {
		e = base.F64_sub(c, c)
		goto b
	}
	aV = Fn11984(m, c, h)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	s = *D(p.Add(a, u(h)))
	switch aV & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	bc = Fn11985(m, s, r, 1)
	a = m.M
	e = bc
	goto b
J:
	bf = Fn11982(m, s, r)
	a = m.M
	e = base.F64_neg(bf)
	goto b
I:
	be = Fn11985(m, s, r, 1)
	a = m.M
	e = base.F64_neg(be)
	goto b
H:
	bd = Fn11982(m, s, r)
	a = m.M
	e = bd
	goto b
m:
	if !(u(C) < 2146435072) {
		g = base.F64_sub(c, c)
		goto d
	}
	aX = Fn11984(m, c, l)
	a = m.M
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	bj = Fn11988(m, bh, bi, aX&1)
	a = m.M
	g = bj
	goto d
n:
	if !(u(E) < 2146435072) {
		f = base.F64_sub(c, c)
		goto c
	}
	a0 = Fn11984(m, c, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch a0 & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bp = Fn11982(m, w, t)
	a = m.M
	f = bp
	goto c
M:
	bs = Fn11985(m, w, t, 1)
	a = m.M
	f = bs
	goto c
L:
	br = Fn11982(m, w, t)
	a = m.M
	f = base.F64_neg(br)
	goto c
K:
	bq = Fn11985(m, w, t, 1)
	a = m.M
	f = base.F64_neg(bq)
	goto c
e:
	m.G0 = b + 48
	return
s:
	y = d(-1e-06)
	goto t
u:
	z = d(-1e-06)
	goto v
x:
	Y = au
	goto y
z:
	aw = d(-0.3)
	goto A
C:
	aa = aA
	goto D
E:
	aC = d(-0.3)
	goto F
}
func Fn44193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var an, c, E, F, ao, ap, aq, ar, G, t, as, f, K, L, N, at i
	var au, av, aw, ax, n, O, ay, az, aA, P, Q, aB, o, aC, aD, R i
	var aE, aF, aG, aH, aI, w, aJ, aK, aL, aM, aN, S, aO, g, aP, T i
	var aQ, aR, aS, U, aT, aU, aV, V, aW, aX, x, aY, aZ, a0, W, a1 i
	var a2, a3, a4, q, X, a5, e, a6, a7, Y, Z, a8, a9, y, aa, ab i
	var r, ac, ad, ba, bb, bc, ae, af, bd, be, z, bf, ag, ah, bg, bh i
	var ai, bi, bj, bk, bl, bm, bn, A, aj, bo, bp, bq, s, br, bs, bt i
	var bu, bv, ak, bw, bx, C, by, bz, bA, D i
	var bB, bC, l, d, bD, bE, bF, al, am, bG, bH j
	_, _, _ = aZ, bc, bt
	an = m.G0
	c = an - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = E
	F = -12
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ao)), 0, 4))) = ap
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+F)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l2
	if l6 != 0 {
		goto h
	}
	G = 1
i:
	*I(p.Add(a, v(u(l0))+24)) = G
	t = 0
	*I(p.Add(a, v(u(l0))+12)) = t
	as = 1
	*B(p.Add(a, v(u(l0))+8)) = b(as)
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, u(l0))) = 11011844
	f = l0 + ar
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4))) = K
	*I(p.Add(a, v(u(l0))+44)) = f + 88
	*I(p.Add(a, v(u(l0))+40)) = f + 40
	*I(p.Add(a, v(u(l0))+16)) = K
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[23]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4528, 8)))
	*J(p.Add(a, v(u(f))+40)) = bC
	L = *I(p.Add(a, v(u(l0))+40))
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 2))) = h(t)
	l = 0
	*J(p.Add(a, v(u(L))+32)) = l
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = N
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N+-12)), 0, 4)))
	au = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+at)), 0, 4))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 8))) = l
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17901524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = av
	aw = Fn44194(m, l0+172, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+332)), 0, 8))) = d
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 4))) = n
	*J(p.Add(a, v(u(l0))+304)) = d
	*I(p.Add(a, v(u(l0))+296)) = n
	*I(p.Add(a, v(u(l0))+288)) = n
	*J(p.Add(a, v(u(l0))+280)) = d
	*I(p.Add(a, v(u(l0))+132)) = n
	*I(p.Add(a, v(u(l0))+312)) = l0 + 296
	O = l0 + 304
	*I(p.Add(a, v(u(l0))+300)) = O
	ay = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4))) = l7
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+-12)), 0, 4)))
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aA)), 96, 8))) = bD
	P = l0 + 300
	Q = Fn9012(m, 80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = Fn43999(m, Q, l3, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	R = 0
	Fn44009(m, o, l2, l3, R, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	*I(p.Add(a, v(u(l0))+324)) = o
	if w == 0 {
		goto l
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	m.T0[aK].(func(*base.Module, i))(m, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
l:
	if l3 != 0 {
		goto m
	}
	S = 1
n:
	aO = *I(p.Add(a, u(l0)))
	g = aO + -12
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = 0
	*I(p.Add(a, v(u(l0))+276)) = T
	al = 0
	*J(p.Add(a, v(u(l0))+268)) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aP)), 108, 4))) = S
	aQ = *I(p.Add(a, u(g)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+aQ)), 104, 2))) = h(T)
	aR = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aR)), 92, 4))) = l7
	am = *J(p.Add(a, v(u(l2))+1440))
	if am&67108864 == al {
		goto o
	}
	aS = *I(p.Add(a, u(g)))
	U = l0 + aS
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 104, 2))))
	aU = aT | 2
	*H(p.Add(a, v(u(U))+104)) = h(aU)
o:
	if am&134217728 == 0 {
		goto p
	}
	aV = *I(p.Add(a, u(g)))
	V = l0 + aV
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 104, 2))))
	aX = aW | 4
	*H(p.Add(a, v(u(V))+104)) = h(aX)
p:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1800, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2147483647
	if x == 0 {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i) i)(m, x, c+12, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(c))+12))
	if W == 2147483647 {
		goto f
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+a2)), 156, 4))) = W
f:
	if l8 == 0 {
		goto d
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-12)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))))
	X = Fn52206(m, q, 16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+a4)), 164, 4))) = X
	if q == 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	base.MemoryCopy(m, X, l8, q)
d:
	e = l0 + 140
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-12)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+a7)), 108, 4)))
	if u(Y) < 129 {
		goto q
	}
	Z = 0
r:
	a8 = Fn52159(m, e, Z, Y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = l0 + 328
	if a8 != 0 {
		goto s
	}
	if l5 == 0 {
		goto e
	}
	aa = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if u(aa) < u(ab) {
		goto t
	}
	r = ab
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(r) < u(ac) {
		goto v
	}
	ad = i(u(ac+31)>>3) & 536870908
	if ad == 0 {
		goto w
	}
	ba = *I(p.Add(a, u(e)))
	bb = *I(p.Add(a, u(l5)))
	base.MemoryCopy(m, ba, bb, ad)
w:
	bc = *I(p.Add(a, v(u(e))+4))
e:
	bj = *I(p.Add(a, u(l3)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 364, 4)))
	bl = Fn52159(m, y, 0, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
x:
	bx = *I(p.Add(a, v(u(l0))+40))
	C = 0
	by = *I(p.Add(a, v(u(l0))+268))
	if by == C {
		D = C
		goto g
	}
	bz = *I(p.Add(a, v(u(l0))+140))
	if bz == 0 {
		D = C
		goto g
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	D = base.B2i32(bA != 0)
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 42, 1))) = b(D)
	m.G0 = c + 16
	return l0
h:
	G = 2
	goto i
c:
	bv = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ak == 0 {
		goto y
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if bw != 1 {
		goto z
	}
	Fn9058(m, ak)
	a = m.M
z:
	*I(p.Add(a, v(u(l0))+4)) = 0
y:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
b:
	return 0
a:
	bn = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	aj = 0
	*I(p.Add(a, v(u(l0))+324)) = aj
	if A == aj {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	m.T0[bp].(func(*base.Module, i))(m, A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if s == 0 {
		goto B
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn44195(m, P, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn44195(m, P, bs)
	a = m.M
	Fn9018(m, s, 20)
	a = m.M
B:
	bt = Fn44196(m, aw)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto c
j:
	aD = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, Q, 80)
	a = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
k:
	aF = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	m.T0[aH].(func(*base.Module, i))(m, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
m:
	aM = *I(p.Add(a, v(u(l0))+324))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	S = aN
	goto n
q:
	Z = l0 + 236
	goto r
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	goto e
v:
	ae = i(u(r) >> 5)
	af = ae << 2
	if af == 0 {
		goto C
	}
	bd = *I(p.Add(a, u(e)))
	be = *I(p.Add(a, u(l5)))
	base.MemoryCopy(m, bd, be, af)
C:
	z = r & 31
	if z == 0 {
		goto D
	}
	bf = *I(p.Add(a, u(e)))
	ag = ae << 2
	ah = bf + ag
	bg = *I(p.Add(a, u(l5)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+ag)), 0, 4)))
	ai = -1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = bh&i(u(ai)>>(uint(32-z)%32)) | bi&(ai<<(uint(z)%32))
D:
	goto e
t:
	r = aa
	goto u
	goto b
}
func Fn44347(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, c, G, H, J, K, d, L, N, O, P, e, Q, R, S i
	var T, f, U, V, W, X, g, Y, Z, aa, ab, h, ac, ad, ae, af i
	var j, ag, ah, ai, aj, k, ak, al, am, an, l, ao, ap, aq, ar, n i
	var as, at, au, av, o, aw, ax, ay, az, q, aA, aB, aC, aD, r, aE i
	var aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, aO, aP, w, aQ, aR i
	var aS, aT, x, aU, aV, aW, aX, y, aY, aZ, a0, a1, z, a2, a3, a4 i
	var a5, A, a6, a7, a8, a9, B, ba, bb, bc, bd, C, be, bf, bg, bh i
	var D, bi, bj, bk, bl, E, bm, bn, bo i
	b = m.G0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if c == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+464))
	m.T0[c].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
b:
	K = *I(p.Add(a, v(u(l0))+460))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if d == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+448))
	m.T0[d].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	P = *I(p.Add(a, v(u(l0))+436))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if e == 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+424))
	m.T0[e].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
f:
	T = *I(p.Add(a, v(u(l0))+420))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if f == 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+408))
	m.T0[f].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
h:
	X = *I(p.Add(a, v(u(l0))+396))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if g == 0 {
		goto j
	}
	Y = *I(p.Add(a, v(u(l0))+384))
	m.T0[g].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
j:
	ab = *I(p.Add(a, v(u(l0))+380))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if h == 0 {
		goto l
	}
	ac = *I(p.Add(a, v(u(l0))+368))
	m.T0[h].(func(*base.Module, i))(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
l:
	af = *I(p.Add(a, v(u(l0))+356))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if j == 0 {
		goto n
	}
	ag = *I(p.Add(a, v(u(l0))+344))
	m.T0[j].(func(*base.Module, i))(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto o
	}
n:
	aj = *I(p.Add(a, v(u(l0))+340))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if k == 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(l0))+328))
	m.T0[k].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
p:
	an = *I(p.Add(a, v(u(l0))+316))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if l == 0 {
		goto r
	}
	ao = *I(p.Add(a, v(u(l0))+304))
	m.T0[l].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto s
	}
r:
	ar = *I(p.Add(a, v(u(l0))+300))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if n == 0 {
		goto t
	}
	as = *I(p.Add(a, v(u(l0))+288))
	m.T0[n].(func(*base.Module, i))(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto u
	}
t:
	av = *I(p.Add(a, v(u(l0))+276))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if o == 0 {
		goto v
	}
	aw = *I(p.Add(a, v(u(l0))+264))
	m.T0[o].(func(*base.Module, i))(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto w
	}
v:
	az = *I(p.Add(a, v(u(l0))+260))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if q == 0 {
		goto x
	}
	aA = *I(p.Add(a, v(u(l0))+248))
	m.T0[q].(func(*base.Module, i))(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto y
	}
x:
	aD = *I(p.Add(a, v(u(l0))+236))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if r == 0 {
		goto z
	}
	aE = *I(p.Add(a, v(u(l0))+224))
	m.T0[r].(func(*base.Module, i))(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto A
	}
z:
	aH = *I(p.Add(a, v(u(l0))+220))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if s == 0 {
		goto B
	}
	aI = *I(p.Add(a, v(u(l0))+208))
	m.T0[s].(func(*base.Module, i))(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto C
	}
B:
	aL = *I(p.Add(a, v(u(l0))+196))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	if t == 0 {
		goto D
	}
	aM = *I(p.Add(a, v(u(l0))+184))
	m.T0[t].(func(*base.Module, i))(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto E
	}
D:
	aP = *I(p.Add(a, v(u(l0))+180))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if w == 0 {
		goto F
	}
	aQ = *I(p.Add(a, v(u(l0))+168))
	m.T0[w].(func(*base.Module, i))(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto G
	}
F:
	aT = *I(p.Add(a, v(u(l0))+156))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	if x == 0 {
		goto H
	}
	aU = *I(p.Add(a, v(u(l0))+144))
	m.T0[x].(func(*base.Module, i))(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto I
	}
H:
	aX = *I(p.Add(a, v(u(l0))+140))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if y == 0 {
		goto J
	}
	aY = *I(p.Add(a, v(u(l0))+128))
	m.T0[y].(func(*base.Module, i))(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto K
	}
J:
	a1 = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if z == 0 {
		goto L
	}
	a2 = *I(p.Add(a, v(u(l0))+104))
	m.T0[z].(func(*base.Module, i))(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto M
	}
L:
	a5 = *I(p.Add(a, v(u(l0))+100))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if A == 0 {
		goto N
	}
	a6 = *I(p.Add(a, v(u(l0))+88))
	m.T0[A].(func(*base.Module, i))(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto O
	}
N:
	a9 = *I(p.Add(a, v(u(l0))+76))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if B == 0 {
		goto P
	}
	ba = *I(p.Add(a, v(u(l0))+64))
	m.T0[B].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto Q
	}
P:
	bd = *I(p.Add(a, v(u(l0))+60))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if C == 0 {
		goto R
	}
	be = *I(p.Add(a, v(u(l0))+48))
	m.T0[C].(func(*base.Module, i))(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto S
	}
R:
	bh = *I(p.Add(a, v(u(l0))+36))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	if D == 0 {
		goto T
	}
	bi = *I(p.Add(a, v(u(l0))+24))
	m.T0[D].(func(*base.Module, i))(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto U
	}
T:
	bl = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if E == 0 {
		goto V
	}
	bm = *I(p.Add(a, v(u(l0))+8))
	m.T0[E].(func(*base.Module, i))(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto W
	}
V:
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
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
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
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
C:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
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
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, a4, c, K, a5, a6, a7, ad, a8, a9, ae, ba, af, bb, bc, bd i
	var be, bf, bg, d, bh, ag, bi, ah, ai, aj, ak, bj, al, V, am, an i
	var ao, ap, bk, aq, y, e, ar, o, W, as, C, at, au, bl, L, av i
	var bm, aw, X, ax, ay, az, aA, bn, aB, z, f, aC, Y, aD, D, aE i
	var aF, bo, N, aG, bp, aH, Z, aI, aJ, aK, aL, bq, aM, A, g, aN i
	var aa, aO, E, aP, aQ, br, O, bs, aR, bt, bu, bv, bw, bx, P, by i
	var bz, aS, bA, l, Q, R, bB, bC, bD, ab, ac, bE, bF, aT, bG, aU i
	var bH, q, bI, aV, bJ, aW, bK, bL, bM, aX, bN, bO, bP, bQ, aY, aZ i
	var s, a0, bR, bS, bT, a1, bU, r, bV, a2, bW, F, G, S, bX, a3 i
	var bY, T i
	var bZ, b0, b1, b2, b3, t, b4, b5, b6, b7, b8, w, b9, ca, cb, cc j
	var cd, x, ce, cf j
	_, _, _, _, _, _ = a8, bb, bd, bL, bN, bQ
	n = 0
	a4 = m.G0
	c = a4 - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(n)
	*I(p.Add(a, v(u(c))+36)) = n
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	K = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	a6 = Fn15060(m, l0, 524288, a5, K, K, K, K)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		r = n
		goto b
	}
	ad = 1
	if a6 != 0 {
		T = ad
		goto j
	}
	a8 = Fn45232(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		r = n
		goto b
	}
	ae = Fn45236(m, c+8, 18381604)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		r = n
		goto b
	}
	af = l0 + 6592
	bb = Fn45237(m, af, ae)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		r = n
		goto b
	}
	bd = Fn24085(m, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		r = n
		goto b
	}
	bf = Fn45238(m, af)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		r = n
		goto b
	}
	if bf == 0 {
		T = ad
		goto j
	}
	d = Fn52206(m, 424, 16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		r = n
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d
	if d == 0 {
		S = 1
		goto k
	}
	if 3 < u(l2) {
		goto o
	}
	ag = 0
	Fn52178(m, 1835, ag, ag)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
e:
	F = d
	G = 1
f:
	Fn9058(m, F)
	a = m.M
	S = G
k:
	bX = i(*B(p.Add(a, v(u(c))+40)))
	if bX != 1 {
		T = S
		goto j
	}
	a3 = 0
	*I(p.Add(a, v(u(c))+36)) = a3
	*B(p.Add(a, v(u(c))+40)) = b(a3)
	bY = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bY)
	a = m.M
	T = S
j:
	m.G0 = c + 48
	return T
b:
	bV = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if r&1 == 0 {
		goto p
	}
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = a2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(a2)
	bW = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, bW)
	a = m.M
p:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	return 0
a:
	bT = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if a1 == 0 {
		goto q
	}
	Fn9058(m, a1)
	a = m.M
q:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	r = bU
	goto b
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ah
	ai = 4
	aj = l1 + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = aj
	if l2 != ai {
		goto r
	}
	ak = 0
	Fn52178(m, 1835, ak, ak)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
r:
	al = 1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if V == 253 {
		goto s
	}
	am = 9
t:
	if V == 252 {
		goto u
	}
	an = am
v:
	if u(V) < 252 {
		goto w
	}
	ao = an
x:
	if u(ao) <= u(l2+-4) {
		goto y
	}
	ap = 0
	Fn52178(m, 1835, ap, ap)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	F = d
	G = al
	goto f
y:
	aq = 1477774
	y = c + 44
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 250 < u(ar) {
		goto z
	}
	*I(p.Add(a, u(y))) = e + 1
	bZ = j(*B(p.Add(a, u(e))))
	t = bZ
g:
	if 255 < v(t) {
		s = aq
		goto c
	}
	o = l1 + l2
	W = *I(p.Add(a, v(u(c))+44))
	if v(base.I64_extend_i32_s(o-W)) < v(t) {
		s = aq
		goto c
	}
	as = base.I32_wrap_i64(t)
	C = 0
A:
	at = d + C
	if as == C {
		goto B
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at+12)), 0, 1))) = b(au)
	if au != 0 {
		C = C + 1
		goto A
	}
C:
	L = W + as
	*I(p.Add(a, v(u(c))+44)) = L
	if u(L) < u(o) {
		goto D
	}
	av = 0
	Fn52178(m, 1835, av, av)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
s:
	am = 4
	goto t
u:
	an = 3
	goto v
w:
	ao = al
	goto x
c:
	a0 = 0
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a0, i(14844664), 4)))))
	m.T0[bR].(func(*base.Module, i, i, i))(m, 1105, s, a0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
z:
	switch ar + -251 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*I(p.Add(a, u(y))) = e + 9
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8)))
	t = b3
	goto g
G:
	*I(p.Add(a, u(y))) = e + 4
	b1 = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	b2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	t = b1 | b2<<16
	goto g
F:
	*I(p.Add(a, u(y))) = e + 3
	b0 = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	t = b0
	goto g
E:
	*I(p.Add(a, u(y))) = e + 1
	t = 4294967295
	goto g
B:
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at+12)), 0, 1))) = b(bl)
	goto C
D:
	aw = 1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if X == 253 {
		goto H
	}
	ax = 9
I:
	if X == 252 {
		goto J
	}
	ay = ax
K:
	if u(X) < 252 {
		goto L
	}
	az = ay
M:
	if u(az) <= u(o-L) {
		goto N
	}
	aA = 0
	Fn52178(m, 1835, aA, aA)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	F = d
	G = aw
	goto f
N:
	aB = 1492109
	z = c + 44
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 250 < u(aC) {
		goto O
	}
	*I(p.Add(a, u(z))) = f + 1
	b4 = j(*B(p.Add(a, u(f))))
	w = b4
h:
	if 96 < v(w) {
		s = aB
		goto c
	}
	Y = *I(p.Add(a, v(u(c))+44))
	if v(base.I64_extend_i32_s(o-Y)) < v(w) {
		s = aB
		goto c
	}
	aD = base.I32_wrap_i64(w)
	D = 0
P:
	aE = d + D
	if aD == D {
		goto Q
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+268)), 0, 1))) = b(aF)
	if aF != 0 {
		D = D + 1
		goto P
	}
R:
	N = Y + aD
	*I(p.Add(a, v(u(c))+44)) = N
	if u(N) < u(o) {
		goto S
	}
	aG = 0
	Fn52178(m, 1835, aG, aG)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto e
H:
	ax = 4
	goto I
J:
	ay = 3
	goto K
L:
	az = aw
	goto M
O:
	switch aC + -251 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
	*I(p.Add(a, u(z))) = f + 9
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8)))
	w = b8
	goto h
V:
	*I(p.Add(a, u(z))) = f + 4
	b6 = j(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	b7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	w = b6 | b7<<16
	goto h
U:
	*I(p.Add(a, u(z))) = f + 3
	b5 = j(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	w = b5
	goto h
T:
	*I(p.Add(a, u(z))) = f + 1
	w = 4294967295
	goto h
Q:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+268)), 0, 1))) = b(bo)
	goto R
S:
	aH = 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if Z == 253 {
		goto W
	}
	aI = 9
X:
	if Z == 252 {
		goto Y
	}
	aJ = aI
Z:
	if u(Z) < 252 {
		goto aa
	}
	aK = aJ
ab:
	if u(aK) <= u(o-N) {
		goto ac
	}
	aL = 0
	Fn52178(m, 1835, aL, aL)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	F = d
	G = aH
	goto f
ac:
	aM = 1492553
	A = c + 44
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 250 < u(aN) {
		goto ad
	}
	*I(p.Add(a, u(A))) = g + 1
	b9 = j(*B(p.Add(a, u(g))))
	x = b9
i:
	if 32 < v(x) {
		s = aM
		goto c
	}
	aa = *I(p.Add(a, v(u(c))+44))
	if v(base.I64_extend_i32_s(o-aa)) < v(x) {
		s = aM
		goto c
	}
	aO = base.I32_wrap_i64(x)
	E = 0
ae:
	aP = d + E
	if aO == E {
		goto af
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+365)), 0, 1))) = b(aQ)
	if aQ != 0 {
		E = E + 1
		goto ae
	}
ag:
	O = aa + aO
	*I(p.Add(a, v(u(c))+44)) = O
	if u(o) < u(O+10) {
		s = 544078
		goto c
	}
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 398, 2))) = h(bs)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 6, 4)))
	*I(p.Add(a, v(u(d))+8)) = aR
	if aR != 0 {
		goto ah
	}
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(a, v(u(d))+8)) = bt
ah:
	bu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 420, 1))) = b(bu)
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, v(u(d))+400)) = bv
	bw = Fn45239(m, l0, c+24)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto ai
	}
	P = Fn9694(m, c+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(c))+28))
	aS = d + 404
	bA = m.G0
	l = bA - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = P
	*I(p.Add(a, v(u(l))+8)) = aS
	if aS != 0 {
		goto aj
	}
	Q = 0
ak:
	R = 1
	switch bz + -32 {
	case 0:
		goto al
	default:
		q = R
	case 4:
		goto l
	case 6:
		goto am
	}
d:
	m.G0 = l + 16
	bI = q ^ 1
	*B(p.Add(a, v(u(d))+420)) = b(bI)
ai:
	aV = 17711184
	bJ = i(*B(p.Add(a, base.MemoryEA(m, 17711184, 0, 1))))
	if bJ&15 != 0 {
		goto an
	}
	aW = 0
	bK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aV, i(4), 4))), base.Ui32(aW), base.Ui32(i(10))))
	if bK == aW {
		goto ao
	}
an:
	bL = Fn9547(m, aV, 0)
	a = m.M
ao:
	bM = *I(p.Add(a, v(u(l0))+v(k[24])))
	if bM == 0 {
		goto m
	}
	aX = Fn45246(m, 18381576, l0+4512)
	a = m.M
	if aX == 0 {
		goto m
	}
	bN = Fn45247(m, 18381576, aX)
	a = m.M
m:
	Fn45241(m, c+8, d, d, c+4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = i(*B(p.Add(a, v(u(c))+12)))
	bQ = Fn9550(m, 17711184)
	a = m.M
	aY = (bP ^ 1) & 255
	aZ = *I(p.Add(a, v(u(c))+4))
	if aZ == 0 {
		S = aY
		goto k
	}
	F = aZ
	G = aY
	goto f
W:
	aI = 4
	goto X
Y:
	aJ = 3
	goto Z
aa:
	aK = aH
	goto ab
ad:
	switch aN + -251 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	*I(p.Add(a, u(A))) = g + 9
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 8)))
	x = cd
	goto i
ar:
	*I(p.Add(a, u(A))) = g + 4
	cb = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	cc = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	x = cb | cc<<16
	goto i
aq:
	*I(p.Add(a, u(A))) = g + 3
	ca = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	x = ca
	goto i
ap:
	*I(p.Add(a, u(A))) = g + 1
	x = 4294967295
	goto i
af:
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+365)), 0, 1))) = b(br)
	goto ag
aj:
	Q = l + 8
	goto ak
n:
	q = 0
	goto d
l:
	ab = 1
	ac = -16
as:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[25]))), 0, 4)))
	bF = Fn65746(m, bE, l+12, Q)
	a = m.M
	if bF != 0 {
		q = ab
		goto d
	}
	aT = *I(p.Add(a, v(u(l))+12))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if bG != 45 {
		q = ab
		goto d
	}
	*I(p.Add(a, v(u(l))+12)) = aT + 1
	aU = ac + 4
	if aU != 0 {
		ac = aU
		goto as
	}
	bH = Fn65746(m, 6, l+12, Q)
	a = m.M
	if bH != 0 {
		q = ab
		goto d
	}
	goto n
am:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if bC != 123 {
		q = R
		goto d
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 37, 1))))
	if bD != 125 {
		q = R
		goto d
	}
	*I(p.Add(a, v(u(l))+12)) = P + 1
	goto l
al:
	bB = Fn65746(m, 16, l+12, Q)
	a = m.M
	if bB == 0 {
		goto n
	}
	q = R
	goto d
}
func Fn46365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.M
	var S, T, l, U, a, s, t, w, n, d, x, V, y, W, X, Y i
	var Z, aa, z, A, ab, C, o, D, E, F, G, K, ac, L, q, N i
	var O, P, ad, Q, r, R i
	var f, k, g, e, ae j
	_ = Z
	S = l5
	T = l6
	l = 0
	f = 0
	U = m.G0
	a = U - 2576
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a+2020)), 0, 1))) = b(l)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2040)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2048)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 2012, 8))) = f
	*J(p.Add(c, v(u(a))+2004)) = 2199023256064
	s = 18399584
	*I(p.Add(c, v(u(a))+2000)) = s
	*I(p.Add(c, v(u(a))+1996)) = s
	*I(p.Add(c, v(u(a))+1992)) = l
	*J(p.Add(c, v(u(a))+1984)) = f
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 2028, 4))) = l
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 2032, 8))) = f
	*I(p.Add(c, v(u(a))+2024)) = 4192
	base.MemoryFill(m, a+2080, i(0), i(69))
	base.MemoryFill(m, a+2152, i(0), i(68))
	k = *J(p.Add(c, base.MemoryEA(m, 0, 11021408, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 2228, 8))) = k
	*J(p.Add(c, v(u(a))+2220)) = k
	base.MemoryFill(m, a+2240, i(0), i(137))
	base.MemoryFill(m, a+2380, i(0), i(65))
	t = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+2464)), 0, 1))) = b(t)
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2456)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2480)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+2488)), 0, 8))) = g
	*B(p.Add(c, base.MemoryEA(m, v(u(a+2496)), 0, 1))) = b(t)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 2448, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 2472, 8))) = g
	base.MemoryFill(m, a+2500, i(0), i(69))
	w = 0
	*B(p.Add(c, v(u(a))+244)) = b(w)
	*I(p.Add(c, v(u(a))+240)) = w
	*J(p.Add(c, v(u(a))+232)) = 0
	base.MemoryFill(m, a+144, i(0), i(84))
	base.MemoryFill(m, a+248, i(0), i(84))
	n = 0
	*I(p.Add(c, v(u(a))+1868)) = n
	*H(p.Add(c, v(u(a))+348)) = h(n)
	*I(p.Add(c, v(u(a))+344)) = n
	*J(p.Add(c, v(u(a))+336)) = -1
	base.MemoryFill(m, a+352, i(0), i(1514))
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+1896)), 0, 1))) = b(d)
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1916)), 0, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+1924)), 0, 1))) = b(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1936)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1941)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1960)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+1968)), 0, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+1976)), 0, 1))) = b(d)
	*J(p.Add(c, v(u(a))+1888)) = e
	*J(p.Add(c, v(u(a))+1880)) = 2199023256064
	x = 18399584
	*I(p.Add(c, v(u(a))+1876)) = x
	*I(p.Add(c, v(u(a))+1872)) = x
	*I(p.Add(c, v(u(a))+1904)) = d
	*J(p.Add(c, v(u(a))+1908)) = e
	*I(p.Add(c, v(u(a))+1900)) = 4192
	*J(p.Add(c, v(u(a))+1928)) = e
	*J(p.Add(c, v(u(a))+1952)) = e
	*I(p.Add(c, v(u(a))+188)) = l1
	*I(p.Add(c, v(u(a))+144)) = a + 1984
	*I(p.Add(c, v(u(a))+64)) = d
	*I(p.Add(c, v(u(a))+44)) = d
	*I(p.Add(c, v(u(a))+20)) = d
	*B(p.Add(c, v(u(a))+116)) = b(d)
	*B(p.Add(c, v(u(a))+112)) = b(d)
	*B(p.Add(c, v(u(a))+108)) = b(d)
	*B(p.Add(c, v(u(a))+72)) = b(d)
	*I(p.Add(c, v(u(a))+60)) = a + 56
	*I(p.Add(c, v(u(a))+56)) = 14814388
	*B(p.Add(c, v(u(a))+140)) = b(d)
	*J(p.Add(c, v(u(a))+128)) = k
	*J(p.Add(c, v(u(a))+120)) = k
	*I(p.Add(c, v(u(a))+88)) = d
	*I(p.Add(c, v(u(a))+136)) = l3
	*I(p.Add(c, v(u(a))+36)) = l2
	*I(p.Add(c, v(u(a))+12)) = 9359917
	*I(p.Add(c, v(u(a))+76)) = d
	*I(p.Add(c, v(u(a))+52)) = d
	*B(p.Add(c, v(u(a))+48)) = b(d)
	if 15 < l2 {
		goto c
	}
	switch l2 + -4 {
	case 0, 1:
		goto b
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto d
	default:
	}
	if l2 != 0 {
		goto a
	}
b:
	*I(p.Add(c, v(u(a))+40)) = l4
a:
	y = 0
	*I(p.Add(c, v(u(a))+104)) = y
	W = 1
	*B(p.Add(c, v(u(a))+100)) = b(W)
	*J(p.Add(c, v(u(a))+92)) = 0
	*B(p.Add(c, v(u(a))+90)) = b(T)
	*B(p.Add(c, v(u(a))+89)) = b(y)
	*B(p.Add(c, v(u(a))+88)) = b(S)
	*I(p.Add(c, v(u(a))+68)) = l7
	Fn46340(m, l0, a+144, a+8)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	E = *I(p.Add(c, v(u(a))+1928))
	F = 0
	*I(p.Add(c, v(u(a))+1928)) = F
	if E == F {
		goto f
	}
	Fn9058(m, E)
	c = m.M
f:
	G = *I(p.Add(c, v(u(a))+1868))
	if G == 0 {
		goto g
	}
	K = 0
	*I(p.Add(c, v(u(a))+1868)) = K
	ac = *I(p.Add(c, v(u(a))+1884))
	*I(p.Add(c, v(u(a))+1880)) = ac
	*I(p.Add(c, v(u(a))+1892)) = K
	L = 18399584
	*I(p.Add(c, v(u(a))+1876)) = L
	*I(p.Add(c, v(u(a))+1872)) = L
	q = G
h:
	N = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	c = m.M
	if N != 0 {
		q = N
		goto h
	}
g:
	O = *I(p.Add(c, v(u(a))+1992))
	if O == 0 {
		goto i
	}
	P = 0
	*I(p.Add(c, v(u(a))+1992)) = P
	ad = *I(p.Add(c, v(u(a))+2008))
	*I(p.Add(c, v(u(a))+2004)) = ad
	*I(p.Add(c, v(u(a))+2016)) = P
	Q = 18399584
	*I(p.Add(c, v(u(a))+2000)) = Q
	*I(p.Add(c, v(u(a))+1996)) = Q
	r = O
j:
	R = *I(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	c = m.M
	if R != 0 {
		r = R
		goto j
	}
i:
	m.G0 = a + 2576
	return
d:
	*I(p.Add(c, v(u(a))+36)) = 14
	goto a
c:
	if l2 == 246 {
		goto b
	}
	if l2 != 16 {
		goto a
	}
	V = 1
	*B(p.Add(c, v(u(a))+91)) = b(V)
	goto a
e:
	Y = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = Fn14699(m, a+144)
	c = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	z = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 1992, 4)))
	if z == 0 {
		goto l
	}
	A = 0
	*I(p.Add(c, v(u(a))+1992)) = A
	ab = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 2008, 4)))
	*I(p.Add(c, v(u(a))+2004)) = ab
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 2016, 4))) = A
	C = 18399584
	*I(p.Add(c, v(u(a))+2000)) = C
	*I(p.Add(c, v(u(a))+1996)) = C
	o = z
m:
	D = *I(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	c = m.M
	if D != 0 {
		o = D
		goto m
	}
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
k:
	return
}
func Fn52313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aE, Y, k, c, h, Z, aF, aa, aG, ab, aH, ac, ad, ae, af i
	var l, ag, aI, aJ, ah, s, ai, aj, t, A, C, D, ak, E, F, al i
	var g, am, an, aK, aL, aM, aN, aO, aP, ao, G, aQ, H, aR, w, f i
	var aS, K, aT, b, n, x, ap, aU, L, aV, aW, aX, d, N, aY, aq i
	var ar, as, aZ, O, a0, a1, o, a2, a3, P, a4, at, a5, Q, a6, a7 i
	var au, a8, R, a9, ba, S, bb, e, T, bc, av, aw, ax, bd, U, be i
	var bf, q, bg, bh, V, bi, ay, bj, W, bk, bl, bm, X, az, bn, bo i
	var aA, y, bp, aB, aC, bq, aD, br, bs, bt, bu, bv, z i
	var bw j
	r = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 1))))
	if aE != r {
		z = r
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = l0
	Y = *I(p.Add(a, u(l0)))
	k = l0 + 4
	if Y == k {
		z = r
		goto a
	}
	c = Y
	h = l0 + 16
h:
	Z = *I(p.Add(a, v(u(l0))+272))
	if Z == 0 {
		goto i
	}
	aa = c + Z
j:
	aG = *I(p.Add(a, v(u(l0))+292))
	ab = m.T0[aG].(func(*base.Module, i, i, i) i)(m, l3, aa, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if ab == 0 {
		goto k
	}
	ac = 4
	ad = h + ac
	ae = c + i(u(ab)>>29)&ac
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if af != k {
		c = af
		h = ad
		goto h
	}
	z = r
a:
	return z
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ag = *I(p.Add(a, u(c)))
	if ag != k {
		goto l
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = l
m:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ao = aP
	G = h
n:
	if -1 < ao {
		goto o
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aR = *I(p.Add(a, u(l0)))
	if H == aR {
		aA = H
		goto d
	}
	w = H
	f = G
p:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if -1 < aS {
		aA = w
		goto d
	}
	K = f + -4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if w != n {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if ap < 0 {
		d = x
		N = f
		goto r
	}
	*I(p.Add(a, v(u(x))+8)) = ap | -2147483648
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = aU & 2147483647
	L = *I(p.Add(a, v(u(b))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = aV
	aW = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = b
	*I(p.Add(a, u(f))) = x
	*I(p.Add(a, u(L))) = b
	aX = *I(p.Add(a, v(u(b))+4))
	d = aX
	N = f + 4
r:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	if -1 < as {
		goto s
	}
	if -1 < aq {
		o = d
		goto b
	}
	X = d
	az = N
t:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(X))+8)) = bn & 2147483647
	bo = *I(p.Add(a, u(l0)))
	if b != bo {
		w = b
		f = az + -4
		goto p
	}
	y = b
e:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(y))+8)) = bp | -2147483648
o:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if aB == 0 {
		goto u
	}
	aC = *I(p.Add(a, v(u(l0))+272))
	if aC == 0 {
		goto v
	}
	aD = c + aC
w:
	br = *I(p.Add(a, v(u(l0))+296))
	m.T0[aB].(func(*base.Module, i, i, i))(m, aD, 1, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
u:
	bt = *I(p.Add(a, v(u(l0))+288))
	bu = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+288)) = bt - (l2 + bu) + -12
	Fn9058(m, c)
	a = m.M
	bv = *I(p.Add(a, v(u(l0))+276))
	*I(p.Add(a, v(u(l0))+276)) = bv + -1
	z = 0
	goto a
i:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aa = aF
	goto j
c:
	return 0
l:
	if l == k {
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = ag
		goto m
	}
	ah = 4
	s = h + ah
	ai = c + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aj != k {
		goto x
	}
	g = l
	am = ai
	an = s
y:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = g
	*I(p.Add(a, u(s))) = g + 4
	bw = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(g))) = bw
	aN = *I(p.Add(a, v(u(g))+8))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = aN&2147483647 | aO&-2147483648
	ao = aL
	G = an
	goto n
x:
	A = aj
	D = l
	E = s
	t = A
	C = D
	ak = E
z:
	F = ak + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = C
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if al != k {
		A = al
		D = t
		E = F
		t = A
		C = D
		ak = E
		goto z
	}
	g = t
	am = C
	an = F
	goto y
d:
	y = aA
	goto e
f:
	bm = *I(p.Add(a, u(l0)))
	y = bm
	goto e
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if au < 0 {
		e = n
		T = f
		goto A
	}
	*I(p.Add(a, v(u(n))+8)) = au | -2147483648
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = a8 & 2147483647
	R = *I(p.Add(a, u(b)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	*I(p.Add(a, u(b))) = a9
	ba = *I(p.Add(a, u(K)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = R
	S = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = b + S
	*I(p.Add(a, u(f))) = n + S
	*I(p.Add(a, v(u(R))+4)) = b
	bb = *I(p.Add(a, u(b)))
	e = bb
	T = f + S
A:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	if -1 < ax {
		goto B
	}
	if av <= -1 {
		X = e
		az = T
		goto t
	}
	q = e
g:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	V = -2147483648
	*I(p.Add(a, v(u(q))+8)) = bg&2147483647 | bh&V
	bi = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = bi | V
	ay = *I(p.Add(a, u(q)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	*I(p.Add(a, v(u(ay))+8)) = bj | V
	W = *I(p.Add(a, u(b)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	*I(p.Add(a, u(b))) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(T+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4))) = W
	*I(p.Add(a, v(u(W))+4)) = b
	goto f
b:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = -2147483648
	*I(p.Add(a, v(u(o))+8)) = a2&2147483647 | a3&P
	a4 = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = a4 | P
	at = *I(p.Add(a, v(u(o))+4))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	*I(p.Add(a, v(u(at))+8)) = a5 | P
	Q = *I(p.Add(a, v(u(b))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(N+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = Q
	*I(p.Add(a, u(Q))) = b
	goto f
s:
	if -1 < aq {
		o = d
		goto b
	}
	*I(p.Add(a, v(u(ar))+8)) = as | -2147483648
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = aZ & 2147483647
	O = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, u(d))) = a0
	*I(p.Add(a, v(u(b))+4)) = O
	*I(p.Add(a, v(u(O))+4)) = d
	a1 = *I(p.Add(a, v(u(b))+4))
	o = a1
	goto b
B:
	if -1 < av {
		q = e
		goto g
	}
	*I(p.Add(a, v(u(aw))+8)) = ax | -2147483648
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = bd & 2147483647
	U = *I(p.Add(a, v(u(e))+4))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, v(u(e))+4)) = be
	*I(p.Add(a, u(b))) = U
	*I(p.Add(a, u(U))) = e
	bf = *I(p.Add(a, u(b)))
	q = bf
	goto g
v:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aD = bq
	goto w
}
func Fn52622(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, c, G, H, J, K, d, L, N, O, P, e, Q, R, S i
	var T, f, U, V, W, X, g, Y, Z, aa, ab, h, ac, ad, ae, af i
	var j, ag, ah, ai, aj, k, ak, al, am, an, l, ao, ap, aq, ar, n i
	var as, at, au, av, o, aw, ax, ay, az, q, aA, aB, aC, aD, r, aE i
	var aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, aO, aP, w, aQ, aR i
	var aS, aT, x, aU, aV, aW, aX, y, aY, aZ, a0, a1, z, a2, a3, a4 i
	var a5, A, a6, a7, a8, a9, B, ba, bb, bc, bd, C, be, bf, bg, bh i
	var D, bi, bj, bk, bl, E, bm, bn, bo i
	b = m.G0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if c == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+464))
	m.T0[c].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
b:
	K = *I(p.Add(a, v(u(l0))+460))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if d == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+448))
	m.T0[d].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	P = *I(p.Add(a, v(u(l0))+436))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if e == 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+424))
	m.T0[e].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
f:
	T = *I(p.Add(a, v(u(l0))+420))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if f == 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+408))
	m.T0[f].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
h:
	X = *I(p.Add(a, v(u(l0))+396))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if g == 0 {
		goto j
	}
	Y = *I(p.Add(a, v(u(l0))+384))
	m.T0[g].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
j:
	ab = *I(p.Add(a, v(u(l0))+380))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if h == 0 {
		goto l
	}
	ac = *I(p.Add(a, v(u(l0))+368))
	m.T0[h].(func(*base.Module, i))(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
l:
	af = *I(p.Add(a, v(u(l0))+356))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if j == 0 {
		goto n
	}
	ag = *I(p.Add(a, v(u(l0))+344))
	m.T0[j].(func(*base.Module, i))(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto o
	}
n:
	aj = *I(p.Add(a, v(u(l0))+340))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if k == 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(l0))+328))
	m.T0[k].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
p:
	an = *I(p.Add(a, v(u(l0))+316))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if l == 0 {
		goto r
	}
	ao = *I(p.Add(a, v(u(l0))+304))
	m.T0[l].(func(*base.Module, i))(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto s
	}
r:
	ar = *I(p.Add(a, v(u(l0))+300))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if n == 0 {
		goto t
	}
	as = *I(p.Add(a, v(u(l0))+288))
	m.T0[n].(func(*base.Module, i))(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto u
	}
t:
	av = *I(p.Add(a, v(u(l0))+276))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if o == 0 {
		goto v
	}
	aw = *I(p.Add(a, v(u(l0))+264))
	m.T0[o].(func(*base.Module, i))(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto w
	}
v:
	az = *I(p.Add(a, v(u(l0))+260))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if q == 0 {
		goto x
	}
	aA = *I(p.Add(a, v(u(l0))+248))
	m.T0[q].(func(*base.Module, i))(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto y
	}
x:
	aD = *I(p.Add(a, v(u(l0))+236))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if r == 0 {
		goto z
	}
	aE = *I(p.Add(a, v(u(l0))+224))
	m.T0[r].(func(*base.Module, i))(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto A
	}
z:
	aH = *I(p.Add(a, v(u(l0))+220))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if s == 0 {
		goto B
	}
	aI = *I(p.Add(a, v(u(l0))+208))
	m.T0[s].(func(*base.Module, i))(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto C
	}
B:
	aL = *I(p.Add(a, v(u(l0))+196))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	if t == 0 {
		goto D
	}
	aM = *I(p.Add(a, v(u(l0))+184))
	m.T0[t].(func(*base.Module, i))(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto E
	}
D:
	aP = *I(p.Add(a, v(u(l0))+180))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if w == 0 {
		goto F
	}
	aQ = *I(p.Add(a, v(u(l0))+168))
	m.T0[w].(func(*base.Module, i))(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto G
	}
F:
	aT = *I(p.Add(a, v(u(l0))+156))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	if x == 0 {
		goto H
	}
	aU = *I(p.Add(a, v(u(l0))+144))
	m.T0[x].(func(*base.Module, i))(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto I
	}
H:
	aX = *I(p.Add(a, v(u(l0))+140))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if y == 0 {
		goto J
	}
	aY = *I(p.Add(a, v(u(l0))+128))
	m.T0[y].(func(*base.Module, i))(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto K
	}
J:
	a1 = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	if z == 0 {
		goto L
	}
	a2 = *I(p.Add(a, v(u(l0))+104))
	m.T0[z].(func(*base.Module, i))(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto M
	}
L:
	a5 = *I(p.Add(a, v(u(l0))+100))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if A == 0 {
		goto N
	}
	a6 = *I(p.Add(a, v(u(l0))+88))
	m.T0[A].(func(*base.Module, i))(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto O
	}
N:
	a9 = *I(p.Add(a, v(u(l0))+76))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if B == 0 {
		goto P
	}
	ba = *I(p.Add(a, v(u(l0))+64))
	m.T0[B].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto Q
	}
P:
	bd = *I(p.Add(a, v(u(l0))+60))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if C == 0 {
		goto R
	}
	be = *I(p.Add(a, v(u(l0))+48))
	m.T0[C].(func(*base.Module, i))(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto S
	}
R:
	bh = *I(p.Add(a, v(u(l0))+36))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	if D == 0 {
		goto T
	}
	bi = *I(p.Add(a, v(u(l0))+24))
	m.T0[D].(func(*base.Module, i))(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto U
	}
T:
	bl = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if E == 0 {
		goto V
	}
	bm = *I(p.Add(a, v(u(l0))+8))
	m.T0[E].(func(*base.Module, i))(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto W
	}
V:
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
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
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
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
C:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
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
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, Y, Z, A, aa, ab, g, ac, C, h, e, ad, ae, af, l i
	var ag, ah, ai, D, E, aj, ak, d, al, am, an, ao, ap, F, aq, x i
	var ar, as, G, at, au, av, aw, n, ax, ay, az, aA, aB, aC, aD, H i
	var aE, aF, aG, aH, aI, K, L, aJ, N, aK, aL, aM, O, aN, aO, aP i
	var aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, o, aZ, a0, a1, a2, a3 i
	var a4, P, y, z, Q, a5, a6, q, R, a7, a8, a9, ba, bb, bc, bd i
	var be, r, S, bf, bg, bh, bi, bj, bk, bl, bm, T, bn, bo, bp, s i
	var bq, br, bs, bt, bu, bv, V, bw, bx, t, W, by, bz, bA, bB, bC i
	var bD, bE, w i
	var bF, bG, bH, bI, bJ j
	_, _, _, _, _, _ = a3, a9, bb, bd, bu, bw
	X = m.G0
	c = X - 592
	m.G0 = c
	Y = Fn52861(m, c+80, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		w = 207
		goto d
	}
	A = Fn52798(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	g = Fn52869(m, ab, c+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if C == 0 {
		goto i
	}
	h = C
m:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 380, 4)))
	if e == 0 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1112, 4)))
	if ad != 12231 {
		goto o
	}
	Fn57561(m, e+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
o:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1145, 1))) = b(af)
	*J(p.Add(a, u(e))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 384, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1112, 4)))
	if ag != 12231 {
		goto p
	}
	Fn57561(m, l+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
p:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1145, 1))) = b(ai)
	*J(p.Add(a, u(l))) = 0
n:
	D = *I(p.Add(a, v(u(h))+348))
	if D != 0 {
		h = D
		goto m
	}
i:
	d = Fn52812(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	Fn52818(m, d, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn9478(m, l1)
	a = m.M
	if u(an) < 1000 {
		goto q
	}
	Fn58989(m, 1081370, 518332, 14526)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 592
	return w
b:
	return 0
l:
	E = 165
	aj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aj != 0 {
		w = E
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 4 < u(ak) {
		w = E
		goto d
	}
	goto i
s:
	Fn52819(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto t
	}
	w = by
	goto d
a:
	bA = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto u
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto b
q:
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4)))
	if u(ap) < 2 {
		goto j
	}
	if F != 0 {
		goto j
	}
	Fn58989(m, 1083563, 518332, 14531)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
j:
	*I(p.Add(a, v(u(d))+428)) = F + 1
	x = 0
	if l2 == x {
		r = x
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+-48)), 0, 4)))
	G = l2 + as
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		r = x
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	base.MemoryFill(m, c+32, i(0), i(40))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = ax
	*I(p.Add(a, v(u(n))+184)) = c + 28
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 36, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 36, 4)))
	H = m.T0[aD].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 232, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, H)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH != 0 {
		goto v
	}
	K = 0
w:
	L = Fn54106(m, l0, n, aA, K, c+80, c+76, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if L != 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if N == 0 {
		goto k
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 62, 1))))
	if aK&16 == 0 {
		goto f
	}
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	O = m.T0[aM].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 232, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+24)) = 14552
	*I(p.Add(a, v(u(c))+20)) = 518332
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	bF = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = bF
	Fn52839(m, aS, c+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+76))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if aU&16 == 0 {
		goto x
	}
	Fn53913(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(aW)
	aX = *I(p.Add(a, v(u(f))+60))
	*I(p.Add(a, v(u(f))+60)) = aX | 2097152
x:
	aY = 0
	o = *I(p.Add(a, k[26]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aY))
	aZ = base.AtomicLoad32_8u(m, o, i(28))
	if aZ != 1 {
		goto f
	}
	a0 = 0
	base.AtomicStore32_8(m, o, i(28), a0)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = a4 + 1
f:
	P = 0
	y = *I(p.Add(a, v(u(c))+76))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	if z == P {
		q = P
		goto g
	}
	Q = 0
	if u(z+51200015) < 399999 {
		q = Q
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if z == a5 {
		q = Q
		goto g
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 1))))
	q = base.B2i32(a6&128 == 0)
g:
	R = 0
	Fn53890(m, y, R, R)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	bd = Fn46843(m, c+28)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = q
e:
	S = Fn58115(m, c+80, d, 1, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if S != 10 {
		t = S
		goto h
	}
	if g == 0 {
		goto y
	}
	bg = *I(p.Add(a, u(A)))
	Fn52962(m, bg, c+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
y:
	if r != 0 {
		goto z
	}
	t = 10
h:
	W = 0
	by = Fn52799(m, t, W, W)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto s
k:
	bb = Fn46843(m, c+28)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if L != 4 {
		r = 0
		goto e
	}
	t = 11
	goto h
c:
	a8 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = Fn46843(m, c+28)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
v:
	K = l2
	goto w
z:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 144, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 60, 4)))
	bH = m.T0[bo].(func(*base.Module, i) j)(m, T+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = s
	base.MemoryFill(m, c+32, i(0), i(40))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = bq
	*I(p.Add(a, v(u(s))+184)) = c + 28
	br = Fn54174(m, s, bH)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto A
	}
	if br != 0 {
		goto B
	}
	V = 10
C:
	bw = Fn46843(m, c+28)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	t = V
	goto h
A:
	bt = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = Fn46843(m, c+28)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
B:
	V = 11
	goto C
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, aa, aG, aH, aI, q, aJ, g, aK, aL, ab, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r, a2, l, a3 i
	var a4, ac, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, s, t i
	var w, n, e, f, x, ad, bh, ae, af, ag, ah, bi, ai, G, aj, bj i
	var ak, al, bk, bl, bm, bn, am, bo, bp, bq, br, bs, bt, K, L, an i
	var bu, ao, bv, bw, bx, by, ap, bz, bA, bB, bC, bD, bE, N, O, aq i
	var bF, P, bG, bH, y, ar, Q, bI, as, R, bJ, bK, bL, bM, S, z i
	var A, at, T, bN, W, au, av, aw, X, C, bO, bP, bQ, D, E, ax i
	var ay, az, bR, aA, aB, F, o, Y, bS, bT, bU, bV, bW, aC, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, d i
	var b6, b7, aD, b8, Z, b9, aE, ca, cb, cc, cd j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aN, aP, aR, aT, aW, a3, a6, a8, ba, bc, bf, bk, bo, bv, bz
	_, _ = bY, b2
	aF = m.G0
	c = aF - 160
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if aa != 0 {
		goto f
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408297, 1))))
	if aG&255 != 0 {
		goto f
	}
	aH = 0
	aI = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408305, 1))))
	if aI != 0 {
		d = aH
		goto b
	}
	q = Fn52838(m, c+8, 1, 12240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	g = q + 4
	aK = Fn9639(m, g, 1526537, 11)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	ab = *I(p.Add(a, k[30]))
	aM = Fn9478(m, ab)
	a = m.M
	aN = Fn9639(m, g, ab, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = Fn9639(m, g, 1555618, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = Fn9639(m, g, 347124, 90)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = Fn9639(m, g, 1241030, 23)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	b2 = Fn59015(m, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 0
	b5 = 1
	*B(p.Add(a, k[31])) = b(b5)
	d = b4
b:
	m.G0 = c + 160
	return d
f:
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if aa != aY {
		goto g
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408353, 1))))
	if aZ&255 != 0 {
		goto g
	}
	a0 = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408361, 1))))
	if a1 != 0 {
		d = a0
		goto b
	}
	r = Fn52838(m, c+8, 1, 12241)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150416
	l = r + 4
	a3 = Fn9639(m, l, 1526537, 11)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	ac = *I(p.Add(a, k[32]))
	a5 = Fn9478(m, ac)
	a = m.M
	a6 = Fn9639(m, l, ac, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	a8 = Fn9639(m, l, 1555618, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	ba = Fn9639(m, l, 347124, 90)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	bc = Fn9639(m, l, 1241001, 28)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	bY = Fn59015(m, r)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		b0 = 0
		b1 = 1
		*B(p.Add(a, k[33])) = b(b1)
		d = b0
		goto b
	}
a:
	return 0
c:
	aV = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn59015(m, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = 24
	w = 65280
	n = 8
	e = s<<(uint(t)%32) | s&w<<(uint(n)%32) | (i(u(s)>>(uint(n)%32))&w | i(u(s)>>(uint(t)%32)))
	f = c + n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ad = x<<(uint(t)%32) | x&w<<(uint(n)%32) | (i(u(x)>>(uint(n)%32))&w | i(u(x)>>(uint(t)%32)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	ae = i(u(ad)>>6) & 15
	if ae != 0 {
		goto j
	}
	af = 16384
k:
	ag = af & 130560
	ah = bh<<16&-131072 | ag
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = i(u(ad)>>1) & 15
	if ai != 0 {
		goto l
	}
	G = ah & 16645632
	aj = ag
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(G)
	bj = i(u(G) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(bj)
	*I(p.Add(a, u(f))) = aj | bi&-131072
	ak = *I(p.Add(a, v(u(l0))+20))
	if ak != 0 {
		goto n
	}
	al = *I(p.Add(a, k[34]))
	if al != 0 {
		goto o
	}
	bk = 0
	bl = *I(p.Add(a, k[29]))
	bm = base.I32_div_u_s(i(1048576), bl)
	bn = *I(p.Add(a, k[35]))
	am = bm * bn
	K = am
	L = am
p:
	if u(L) < u(K) {
		goto q
	}
	an = K
r:
	F = e
	o = an
e:
	Y = 0
	if o == Y {
		d = Y
		goto b
	}
	bS = Fn53481(m, l0, F+o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		d = Y
		goto b
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	bV = *I(p.Add(a, u(f)))
	bW = base.I32_div_u_s(i(1048576), bV&131071)
	aC = bU & (0 - bW)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = aC
	Fn57541(m, l1+8, aC, 4, l2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 1
	goto b
d:
	be = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = Fn59015(m, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
j:
	af = i(512) << (uint(ae) % 32)
	goto k
l:
	G = ah | 131072
	aj = i(512) << (uint(ai) % 32) & 130048
	goto m
n:
	bu = *I(p.Add(a, k[28]))
	if ak != bu {
		goto s
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18408356, 4)))
	if ao != 0 {
		goto t
	}
	bv = 0
	bw = *I(p.Add(a, k[29]))
	bx = base.I32_div_u_s(i(1048576), bw)
	by = *I(p.Add(a, k[35]))
	ap = bx * by
	N = ap
	O = ap
u:
	if u(O) < u(N) {
		goto v
	}
	aq = N
w:
	F = e
	o = aq
	goto e
o:
	bo = 0
	bp = *I(p.Add(a, k[29]))
	bq = base.I32_div_u_s(i(1048576), bp)
	br = *I(p.Add(a, k[35]))
	bs = *I(p.Add(a, k[36]))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+-208)), 0, 4)))
	K = bq * br
	L = al - bt
	goto p
q:
	an = L
	goto r
s:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	if aD != 0 {
		Z = aD
		goto h
	}
	bF = base.AtomicLoad32_8u(m, l0, i(33))
	if bF != 1 {
		Z = 0
		goto h
	}
	b8 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	Z = b8
h:
	b9 = j(*U(p.Add(a, u(f))))
	aE = b9 & 131071
	ca = base.I64_div_u_s(Z, aE)
	P = base.I32_wrap_i64(ca)
	if P == 0 {
		goto x
	}
	bG = base.I32_rem_u_s(e, P)
	X = e
	C = P - bG
y:
	bO = *I(p.Add(a, v(u(l0))+8))
	if bO == 0 {
		F = X
		o = C
		goto e
	}
	cb = Fn7923(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, k[29]))
	D = base.I32_div_u_s(i(16777216), bQ)
	E = *I(p.Add(a, v(u(l0))+8))
	cc = *J(p.Add(a, u(l0)))
	if 99999999 < cb-cc {
		goto z
	}
	if u(D<<4) <= u(E) {
		goto i
	}
	az = E << 1
A:
	*I(p.Add(a, v(u(l0))+8)) = az
i:
	cd = Fn7923(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*J(p.Add(a, u(l0))) = cd
	aA = *I(p.Add(a, v(u(l0))+8))
	if u(aA) < u(C) {
		goto B
	}
	aB = aA
C:
	F = X
	o = aB
	goto e
t:
	bz = 0
	bA = *I(p.Add(a, k[29]))
	bB = base.I32_div_u_s(i(1048576), bA)
	bC = *I(p.Add(a, k[35]))
	bD = *I(p.Add(a, k[37]))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+-208)), 0, 4)))
	N = bB * bC
	O = ao - bE
	goto u
v:
	aq = O
	goto w
x:
	bH = 0
	y = *I(p.Add(a, k[29]))
	if u(y) < 32769 {
		goto D
	}
	ar = 4194304
E:
	if u(y) < 16385 {
		goto F
	}
	Q = ar
G:
	bI = base.I32_rem_u_s(Q, y)
	as = base.I32_wrap_i64(aE)
	R = base.I32_div_u_s(Q-bI, as)
	if u(R) <= u(e) {
		S = e
		z = y
		A = as
		goto H
	}
	bJ = Fn53316(m, l0, R+-1, l1, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		d = bH
		goto b
	}
	bL = *I(p.Add(a, u(f)))
	bM = *I(p.Add(a, k[29]))
	S = R
	z = bM
	A = bL & 131071
H:
	if u(z) < 32769 {
		goto I
	}
	at = 4194304
J:
	if u(z) < 16385 {
		goto K
	}
	T = at
L:
	bN = base.I32_rem_u_s(T, z)
	W = base.I32_div_u_s(T-bN, A)
	au = W << 5
	if u(A) < u(au) {
		goto M
	}
	av = au
N:
	if u(S) < u(av) {
		goto O
	}
	aw = W << 2
P:
	X = S
	C = aw
	goto y
D:
	ar = 2097152
	goto E
F:
	Q = 1048576
	goto G
I:
	at = 2097152
	goto J
K:
	T = 1048576
	goto L
M:
	av = A
	goto N
O:
	aw = W
	goto P
z:
	if u(E) <= u(D) {
		goto i
	}
	ax = i(u(E) >> 1)
	if u(D) < u(ax) {
		goto Q
	}
	ay = D
R:
	az = ay
	goto A
Q:
	ay = ax
	goto R
B:
	aB = C
	goto C
}
func Fn54146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, b, ag, ah, y, ai, f, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, z, av, aw, l, ax, ay, A, B, d, n, C, D, g i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, E, aI, aJ, F, aK, aL, o i
	var aM, aN, aO, G, q, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var c, r, a0, a1, a2, a3, a4, a5, a6, a7, a8, H, s, a9, K, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, t, bk, bl, bm, L, bn, bo i
	var w, bp, bq, br, x, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, N, bF, bG, bH, h, O, P, Q, e, bI, bJ, bK, R, T i
	var U, V, W, bL, bM, bN, bO, k, X, bP, Y, Z, bQ, aa, ab, ac i
	var ad, ae, bR i
	var bS, bT, bU, bV, bW, bX, bY j
	_, _, _, _, _ = am, bt, bw, by, bP
	af = m.G0
	b = af - 192
	m.G0 = b
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 196, 4)))
	y = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	f = Fn11138(m, b+8, 307376)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	am = m.T0[al].(func(*base.Module, i, i) i)(m, y, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ar {
		goto h
	}
	as = *I(p.Add(a, u(f)))
	Fn9058(m, as)
	a = m.M
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4))) = 0
	*J(p.Add(a, v(u(b))+176)) = 0
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+-148)), 0, 4)))
	z = l0 + au
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	l = m.T0[aw].(func(*base.Module, i) i)(m, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	A = *I(p.Add(a, u(l)))
	B = A
	d = A
i:
	if B != ay {
		goto j
	}
	n = *I(p.Add(a, v(u(b))+176))
	C = *I(p.Add(a, v(u(b))+180))
	if n != C {
		goto k
	}
	h = n
	O = 10
l:
	P = b + 176
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if h == Q {
		goto m
	}
	e = Q + -12
n:
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+11)), 0, 1))))
	if -1 < bI {
		goto o
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
o:
	if e != h {
		e = e + -12
		goto n
	}
m:
	*I(p.Add(a, v(u(P))+4)) = h
	*I(p.Add(a, v(u(b))+8)) = b + 176
	R = b + 8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if U == 0 {
		goto p
	}
	Fn14958(m, T, U)
	a = m.M
	V = *I(p.Add(a, u(R)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	Fn9018(m, W, bL-W)
	a = m.M
p:
	m.G0 = b + 192
	return O
g:
	ao = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ap {
		goto q
	}
	aq = *I(p.Add(a, u(f)))
	Fn9058(m, aq)
	a = m.M
q:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
e:
	return 0
d:
	goto e
a:
	bQ = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = b + 176
	aa = b + 188
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac == 0 {
		goto r
	}
	Fn14958(m, ab, ac)
	a = m.M
	ad = *I(p.Add(a, u(aa)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	Fn9018(m, ae, bR-ae)
	a = m.M
r:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto e
c:
	k = *I(p.Add(a, v(u(l))+4))
	X = d + 4
	bP = base.B2i32(d == k)
	if d == k {
		goto s
	}
	Y = X
t:
	if d == k {
		goto u
	}
	Z = X
v:
	B = Y
	d = Z
	goto i
w:
	bM = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bM {
		goto c
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bO = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
	goto c
k:
	c = n
	r = 10
x:
	if c == C {
		goto y
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if a0 < 0 {
		goto z
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = a1
	bU = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(b))+160)) = bU
A:
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+-148)), 0, 4)))
	a7 = *I(p.Add(a, v(u(b))+160))
	a8 = i(*S(p.Add(a, v(u(b))+171)))
	if a8 < 0 {
		goto B
	}
	H = b + 160
C:
	s = Fn11138(m, b+8, H)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	K = l0 + a6
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 108, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, K, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto D
	}
	bi = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bi {
		goto E
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bj)
	a = m.M
E:
	if bc != 0 {
		N = r
		goto F
	}
	t = Fn52838(m, b+8, 1, 13941)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+-48)), 0, 4)))
	L = l0 + bm
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 20, 4)))
	w = m.T0[bo].(func(*base.Module, i) i)(m, L)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if br < 0 {
		goto G
	}
	x = w
H:
	bs = Fn9478(m, x)
	a = m.M
	bt = Fn9639(m, b+12, x, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto f
	}
	by = Fn59015(m, t)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*I(p.Add(a, u(b))) = 1285111
	Fn52178(m, 1815, 0, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	N = 11
F:
	bF = i(*S(p.Add(a, v(u(b))+171)))
	if -1 < bF {
		goto I
	}
	bG = *I(p.Add(a, v(u(b))+160))
	bH = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
I:
	c = c + 12
	r = N
	goto x
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D != 0 {
		goto J
	}
	g = 0
K:
	*I(p.Add(a, v(u(b))+160)) = g
	*I(p.Add(a, v(u(b))+172)) = b + 160
	if l1 != 0 {
		goto L
	}
	az = Fn54099(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto c
	}
	aB = *I(p.Add(a, v(u(b))+160))
	aC = Fn54098(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	Fn54147(m, b+172, 307979)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn54147(m, b+172, 84561)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
J:
	g = D + 32
	goto K
L:
	aG = Fn54099(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto M
	}
	E = *I(p.Add(a, v(u(b))+160))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-48)), 0, 4)))
	F = E + aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	o = m.T0[aL].(func(*base.Module, i) i)(m, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if aO < 0 {
		goto N
	}
	G = o
O:
	q = Fn9646(m, b+8, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn25868(m, b+176, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto P
	}
	goto w
M:
	Fn54147(m, b+172, 307979)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn54147(m, b+172, 84561)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn54147(m, b+172, 486622)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn54147(m, b+172, 473157)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn54147(m, b+172, 124234)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
N:
	G = aN
	goto O
P:
	aR = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aS {
		goto Q
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
b:
	bB = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < bC {
		goto R
	}
	bD = *I(p.Add(a, v(u(b))+160))
	bE = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
y:
	bh = *I(p.Add(a, v(u(b))+176))
	h = bh
	O = r
	goto l
z:
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, b+160, a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto A
B:
	H = a7
	goto C
D:
	be = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bf {
		goto S
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bg)
	a = m.M
S:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
f:
	bv = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = Fn59015(m, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto b
G:
	x = bq
	goto H
s:
	Y = k
	goto t
u:
	Z = d
	goto v
}
func Fn54166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, c, R, T, U, z, V, W, e, X, f, s, A i
	var B, C, g, Y, Z, aa, ab, ac, D, h, ad, ae, af, ag, ah, ai i
	var k, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, l i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, t, aK, E i
	var F, d, G, w, aL, aM, H, aN, x, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, J, a0, y, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, K, r, bb, L, N, bc, bd, be, n, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, o, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz, q, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO j
	_, _, _, _, _ = ak, ay, a4, bb, bg
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	c = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-148)), 0, 4)))
	z = c + U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 4)))
	e = m.T0[W].(func(*base.Module, i) i)(m, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	s = i(u(f)>>1) & 15
	if f&32 == 0 {
		goto i
	}
	A = 192
	if f&A == A {
		goto b
	}
	if f&1 == 0 {
		goto b
	}
	if 5 < u(s) {
		goto b
	}
	if s != 0 {
		goto j
	}
	B = 2
k:
	g = B
l:
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 232, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto m
	}
	ac = *I(p.Add(a, v(u(l1))+48))
	D = i(u(ac)>>1) & 15
	if D == 0 {
		goto n
	}
	h = Fn11138(m, b, 361187)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn46405(m, e, h, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto o
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bd {
		goto p
	}
	be = *I(p.Add(a, u(h)))
	Fn9058(m, be)
	a = m.M
p:
	if ae|base.B2i32(bc == 0) != 0 {
		goto d
	}
	n = Fn11138(m, b, 361187)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn27152(m, e, n, i(1)<<(uint(D+-1)%32))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto q
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bl {
		goto d
	}
	bm = *I(p.Add(a, u(n)))
	Fn9058(m, bm)
	a = m.M
d:
	bn = *I(p.Add(a, u(c)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 172, 4)))
	m.T0[bo].(func(*base.Module, i, i))(m, c, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	o = Fn11138(m, b, 388819)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 40, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i) i)(m, e, o)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto r
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < by {
		goto s
	}
	bz = *I(p.Add(a, u(o)))
	Fn9058(m, bz)
	a = m.M
s:
	if bt == 0 {
		goto c
	}
	q = Fn11138(m, b, 388819)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn54165(m, e, q, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto t
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bF {
		goto c
	}
	bG = *I(p.Add(a, u(q)))
	Fn9058(m, bG)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
u:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto v
	}
	aH = *I(p.Add(a, u(k)))
	Fn9058(m, aH)
	a = m.M
v:
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 308, 4)))
	t = m.T0[aJ].(func(*base.Module, i) i)(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if E == F {
		goto d
	}
	d = E
w:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = G + 32
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 72, 4)))
	H = m.T0[aM].(func(*base.Module, i) i)(m, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	x = Fn11138(m, b, 361309)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, H, x)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto x
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aW {
		goto y
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, aX)
	a = m.M
y:
	if aR == 0 {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 72, 4)))
	J = m.T0[aZ].(func(*base.Module, i) i)(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto g
	}
	y = Fn11138(m, b, 361309)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto g
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 44, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i) i)(m, J, y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto z
	}
	a9 = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < a9 {
		goto f
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, ba)
	a = m.M
f:
	K = d + 4
	r = *I(p.Add(a, v(u(t))+4))
	bb = base.B2i32(d == r)
	if d == r {
		goto A
	}
	L = K
B:
	if d == r {
		goto C
	}
	N = K
D:
	if N != F {
		d = L
		goto w
	}
	goto d
E:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aE {
		goto c
	}
	aF = *I(p.Add(a, u(l)))
	Fn9058(m, aF)
	a = m.M
	goto c
b:
	Fn58989(m, 1419036, 500725, 444)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = 192
	if f&C == C {
		goto b
	}
	if s != 0 {
		goto b
	}
	g = f&1 | 4
	goto l
j:
	B = 3
	goto k
m:
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 168, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == g {
		goto c
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 104, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto h
	}
	l = Fn11138(m, b, 100086)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto h
	}
	ay = Fn46350(m, av, l, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto F
	}
	goto E
n:
	k = Fn11138(m, b, 361187)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn27152(m, e, k, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto G
	}
	goto u
o:
	ag = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ah {
		goto H
	}
	ai = *I(p.Add(a, u(h)))
	Fn9058(m, ai)
	a = m.M
H:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
G:
	am = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < an {
		goto I
	}
	ao = *I(p.Add(a, u(k)))
	Fn9058(m, ao)
	a = m.M
I:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
F:
	aA = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aB {
		goto J
	}
	aC = *I(p.Add(a, u(l)))
	Fn9058(m, aC)
	a = m.M
J:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
x:
	aT = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aU {
		goto K
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, aV)
	a = m.M
K:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
z:
	a6 = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < a7 {
		goto L
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
L:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
g:
	goto a
A:
	L = d
	goto B
C:
	N = r
	goto D
q:
	bi = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bj {
		goto M
	}
	bk = *I(p.Add(a, u(n)))
	Fn9058(m, bk)
	a = m.M
M:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
r:
	bv = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bw {
		goto N
	}
	bx = *I(p.Add(a, u(o)))
	Fn9058(m, bx)
	a = m.M
N:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
t:
	bC = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bD {
		goto O
	}
	bE = *I(p.Add(a, u(q)))
	Fn9058(m, bE)
	a = m.M
O:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54780(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var n, aA, c, O, P, aB, aC, Q, aD, R, S, aE, aF, aG, T, V i
	var y, aH, aI, aJ, d, C, o, W, X, aK, aL, aM, Y, Z, aN, aO i
	var aP, aa, aQ, aR, s, aS, aT, aU, D, aV, aW, aX, aY, t, aZ, a0 i
	var w, a1, a2, x, a3, a4, ab, ac, ad, E, F, z, A, a5, ae, a6 i
	var a7, a8, af, a9, ag, G, ba, K, bb, bc, bd, be, bf, bg, bh, bi i
	var ah, ai, bj, aj, bk, ak, bl, bm, al, bn, am, an, ao, bo, bp, bq i
	var br, bs, bt, ap, bu, L, aq, bv, bw, bx, by, ar, bz, bA, bB, bC i
	var f, bD, bE, bF, bG, bH, as, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, at, au, bT, bU, bV, bW, bX, bY, bZ, av, b0, b1, e, N i
	var q, aw, ax, b2, b3, b4, ay, az, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd i
	var r, g, ce, l, cf j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aE, aI, aK, aN, aT, bc, be, bg, bv, bM, bP, bT, b0, b2, b5
	_, _ = ca, cc
	n = 0
	aA = m.G0
	c = aA - 1344
	m.G0 = c
	O = c + 56
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = n
	P = c + 68
	*I(p.Add(a, u(O))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = n
	*J(p.Add(a, v(u(c))+580)) = r
	*I(p.Add(a, v(u(c))+52)) = P
	aB = 60
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	Q = 1
	aD = aC + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(aD))
	R = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = n
	S = c + 612
	*I(p.Add(a, u(R))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = n
	*J(p.Add(a, v(u(c))+1124)) = r
	*I(p.Add(a, v(u(c))+596)) = S
	aE = 604
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	aG = aF + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(aG))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4))) = n
	*B(p.Add(a, v(u(c))+1138)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = n
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 320, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 44, 4)))
	aH = i(*B(p.Add(a, v(u(V))+36)))
	if aH&8 != 0 {
		goto i
	}
	aI = Fn54765(m, T, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
i:
	d = c + 48
	C = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	W = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(C)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = g
	X = c + 612
	*I(p.Add(a, v(u(d))+548)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = o
	*I(p.Add(a, u(W))) = X
	aK = 556
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aM = aL + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aM))
	*J(p.Add(a, u(d))) = g
	Y = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = o
	Z = c + 68
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, u(Y))) = Z
	aN = 12
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aP = aO + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aP))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aa = c + 1188
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 248, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	s = 0
j:
	if u(s) < u(aR) {
		goto k
	}
	Fn57561(m, c+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn53157(m, c+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.G0 = c + 1344
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = Fn59017(m, K)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b9 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = Fn53157(m, c+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
d:
	return
k:
	D = *I(p.Add(a, v(u(y))+248))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if u(s) < u(aV) {
		goto m
	}
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
m:
	aX = *I(p.Add(a, v(u(D))+4))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	t = aX + aY*s
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	Fn54773(m, c+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(t)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 47, 1))))
	if a4&4 != 0 {
		goto n
	}
	ab = 10
o:
	ac = i(u(a3)>>(uint(ab)%32)) & 1023
	if ac == 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 336, 4)))
	E = 0
	F = E
	z = E
	A = E
p:
	a5 = *I(p.Add(a, v(u(x))+60))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a5+F*12)), 0, 4)))
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 2))))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	a8 = *I(p.Add(a, u(t)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	if af != 0 {
		ah = af
		goto f
	}
	a9 = i(*H(p.Add(a, v(u(ae))+6)))
	ag = a9 & 32767
	G = Fn52007(m, ag, 16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if G != 0 {
		goto q
	}
	K = Fn52838(m, c+1184, 1, 12286)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1340, 4))) = 295
	*I(p.Add(a, v(u(c))+1336)) = 505868
	bc = Fn9639(m, aa, 1516771, 33)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto g
	}
	be = Fn8119(m, aa, ag)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	goto l
e:
	bo = i(*B(p.Add(a, v(u(c))+20)))
	if bo != 1 {
		goto h
	}
	Fn57561(m, c+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 320, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1188, 4))) = 3591
	*I(p.Add(a, v(u(c))+1184)) = 505868
	ce = *J(p.Add(a, v(u(c))+1184))
	*J(p.Add(a, u(c))) = ce
	Fn58611(m, br, 0, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(w))+320))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 44, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 312, 1))))
	if bu&1 == 0 {
		ar = ap
		goto r
	}
	L = 0
	aq = 1
	bv = Fn54781(m, w, L, L, L, aq, aq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(w))+320))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 44, 4)))
	ar = by
r:
	bz = *I(p.Add(a, u(t)))
	bA = *I(p.Add(a, v(u(c))+24))
	Fn54782(m, ar, bz, l1, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(w))+320))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 44, 4)))
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bD != 0 {
		goto s
	}
	bE = 0
	base.AtomicStore32_8(m, f, i(5), bE)
s:
	bF = 0
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bG == bF {
		goto t
	}
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bH != -268435456 {
		goto u
	}
t:
	as = 536870912
	bI = 0
	bJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(as)))
	if bI < bJ+as {
		goto v
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
n:
	ab = 20
	goto o
f:
	*I(p.Add(a, v(u(c))+32)) = ah
	ai = a7 + a6&1023*20
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = bj
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	*I(p.Add(a, v(u(c))+12)) = aj
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 340, 1))))
	*B(p.Add(a, v(u(c))+40)) = b(bk)
	ak = 1
	*B(p.Add(a, v(u(c))+20)) = b(ak)
	if u(aj+ak) < 2 {
		am = z
		an = A
		goto w
	}
	if A != 0 {
		goto x
	}
	Fn54776(m, c+8, 0, ad)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
y:
	al = 1
	bn = *I(p.Add(a, v(u(c))+12))
	am = z + bn + al
	an = A + al
w:
	ao = F + 1
	if ao != ac {
		F = ao
		z = am
		A = an
		goto p
	}
	goto e
q:
	bi = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4))) = G
	ah = G
	goto f
g:
	m.ExcPending = 0
	m.G0 = c
	bg = Fn59017(m, K)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn54777(m, c+8, z, 0, ad)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto y
h:
	Fn54774(m, c+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	s = s + 1
	goto j
b:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 252, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, 0, 18408188, 4)))
	bW = base.I32_div_u_s(bV, i(5))
	if u(bW) < u(bU) {
		goto z
	}
	bX = 0
	bY = i(*B(p.Add(a, k[38])))
	if bY&1 == bX {
		goto A
	}
z:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 264, 4)))
	av = 0
	b0 = Fn54783(m, bZ, 1, av, av)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
A:
	e = c + 48
	N = 1
	q = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = l
	aw = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(e))+1084)) = q
	*J(p.Add(a, v(u(e))+1076)) = l
	ax = c + 612
	*I(p.Add(a, v(u(e))+548)) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = q
	*I(p.Add(a, u(aw))) = ax
	b2 = 556
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	b4 = b3 + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(b4))
	*J(p.Add(a, u(e))) = l
	ay = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = l
	*I(p.Add(a, v(u(e))+540)) = q
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = q
	az = c + 68
	*I(p.Add(a, v(u(e))+4)) = az
	*I(p.Add(a, u(ay))) = az
	b5 = 12
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	b7 = b6 + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(b7))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(q)
	*B(p.Add(a, v(u(e))+1090)) = b(q)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	goto h
u:
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bR == -536870912 {
		au = 536870912
		goto B
	}
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if bS == -805306368 {
		goto C
	}
	at = 1
D:
	au = at
B:
	bT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(au)))
	goto b
v:
	bL = base.AtomicLoad32_8u(m, f, i(4))
	if bL != 1 {
		goto b
	}
	bM = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, f, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	Fn57688(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 0
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = bQ + 1
	goto b
C:
	at = 536870912
	goto D
}
func Fn55406(m *base.Module, l0 int32) {
	a := m.M
	var a4, d, aj, ak, a5, a6, D, al, t, E, am, an, F, a7, l, a8 i
	var f, w, G, ao, a9, ap, aq, ba, ar, as, x, H, bb, y, at, J i
	var au, K, L, av, bc, aw, ax, N, ay, bd, o, g, be, n, z, O i
	var bf, az, P, aA, bg, aB, aC, A, Q, bh, q, aD, R, aE, S, T i
	var aF, bi, aG, aH, aI, aJ, bj, r, bk, aK, U, h, bl, aL, bm, aM i
	var aN, aO, aP, bn, V, bo, s, W, X, bp, b, Y, c, e, k, bq i
	var aQ, Z, br, aR, aa, aS, aT, B, ab, bs, C, aU, ac, ad, aV, bt i
	var aW, aX, aY, ae, af, ag, ah, aZ, a0, a1, bu, ai, a2, bv, a3, bw i
	var bx, by j
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(aj) < 512 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+16)) = aj + -512
	ak = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = ak + 4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = a5
	Fn55407(m, l0, d+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
j:
	D = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, v(u(l0))+4))
	t = D - al
	E = *I(p.Add(a, v(u(l0))+12))
	am = *I(p.Add(a, u(l0)))
	an = E - am
	if u(an) <= u(t) {
		goto k
	}
	F = Fn55408(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if E == D {
		goto l
	}
	l = *I(p.Add(a, v(u(l0))+8))
	a8 = *I(p.Add(a, v(u(l0))+12))
	if l != a8 {
		o = l
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	if u(f) <= u(w) {
		goto m
	}
	G = l - f
	ao = 2
	a9 = base.I32_div_s((f-w)>>(uint(ao)%32)+1, i(-2))
	ap = a9 << (uint(ao) % 32)
	aq = f + ap
	if l == f {
		ar = f
		goto n
	}
	if G == 0 {
		goto o
	}
	base.MemoryCopy(m, aq, f, G)
o:
	ba = *I(p.Add(a, v(u(l0))+4))
	ar = ba
n:
	*I(p.Add(a, v(u(l0))+4)) = ar + ap
	o = aq + G
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = F
	*I(p.Add(a, v(u(l0))+8)) = o + 4
	goto b
a:
	return
k:
	aK = 1
	if E == am {
		goto p
	}
	U = an >> (uint(aK) % 32)
q:
	h = Fn55409(m, U)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aL = Fn55408(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		a3 = h
		goto e
	}
	aM = U << 2
	aN = h + aM
	aO = h + t
	if t != aM {
		s = aO
		W = aN
		X = h
		goto f
	}
	if D == al {
		goto r
	}
	aP = 2
	bn = base.I32_div_s(t>>(uint(aP)%32)+1, i(-2))
	s = aO + bn<<(uint(aP)%32)
	W = aN
	X = h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aL
	bp = *I(p.Add(a, v(u(l0))+8))
	b = s
	Y = bp
	c = s + 4
	e = W
	k = X
s:
	bq = *I(p.Add(a, v(u(l0))+4))
	if Y != bq {
		goto t
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+4)) = b
	aQ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = k
	if aQ == 0 {
		goto u
	}
	Fn9058(m, aQ)
	a = m.M
u:
	goto b
l:
	g = *I(p.Add(a, v(u(l0))+4))
	be = *I(p.Add(a, u(l0)))
	if g == be {
		goto v
	}
	r = g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4))) = F
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = F
	Fn55407(m, l0, d+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	as = 1
	if l == w {
		goto w
	}
	x = (l - w) >> (uint(as) % 32)
x:
	H = Fn55409(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	y = H + x&-4
	at = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, v(u(l0))+4))
	if at == J {
		N = y
		goto y
	}
	au = at - J
	K = J
	L = y
	av = au
z:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = bc
	aw = 4
	ax = av + -4
	if ax != 0 {
		K = K + aw
		L = L + aw
		av = ax
		goto z
	}
	N = y + au
y:
	*I(p.Add(a, v(u(l0))+12)) = H + x<<2
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(l0))+4)) = y
	ay = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = H
	if ay == 0 {
		o = N
		goto c
	}
	Fn9058(m, ay)
	a = m.M
	bd = *I(p.Add(a, v(u(l0))+8))
	o = bd
	goto c
w:
	x = as
	goto x
v:
	n = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+12))
	if u(z) <= u(n) {
		goto A
	}
	O = 2
	bf = base.I32_div_s((z-n)>>(uint(O)%32)+1, O)
	az = bf << (uint(O) % 32)
	P = n - g
	aA = n + az - P
	if n == g {
		aB = n
		goto B
	}
	if P == 0 {
		goto C
	}
	base.MemoryCopy(m, aA, g, P)
C:
	bg = *I(p.Add(a, v(u(l0))+8))
	aB = bg
B:
	*I(p.Add(a, v(u(l0))+8)) = aB + az
	r = aA
	goto d
A:
	aC = 1
	if z == g {
		goto D
	}
	A = (z - g) >> (uint(aC) % 32)
E:
	Q = Fn55409(m, A)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	q = Q + (A+3)&-4
	aD = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	if aD == R {
		aI = q
		goto F
	}
	aE = aD - R
	S = R
	T = q
	aF = aE
G:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = bi
	aG = 4
	aH = aF + -4
	if aH != 0 {
		S = S + aG
		T = T + aG
		aF = aH
		goto G
	}
	aI = q + aE
F:
	*I(p.Add(a, v(u(l0))+12)) = Q + A<<2
	*I(p.Add(a, v(u(l0))+8)) = aI
	*I(p.Add(a, v(u(l0))+4)) = q
	aJ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = Q
	if aJ == 0 {
		r = q
		goto d
	}
	Fn9058(m, aJ)
	a = m.M
	bj = *I(p.Add(a, v(u(l0))+4))
	r = bj
	goto d
D:
	A = aC
	goto E
p:
	U = aK
	goto q
e:
	bw = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, a3)
	a = m.M
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
g:
	bv = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if ai == 0 {
		goto H
	}
	Fn9058(m, ai)
	a = m.M
H:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	a3 = a2
	goto e
r:
	V = Fn55409(m, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		ai = aL
		a2 = h
		goto g
	}
	Fn9058(m, h)
	a = m.M
	s = V
	W = V + 4
	X = V
	goto f
t:
	if b == k {
		goto I
	}
	ae = c
	af = e
	ag = b
	ah = k
h:
	aZ = -4
	a0 = ag + aZ
	a1 = Y + aZ
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = bu
	b = a0
	Y = a1
	c = ae
	e = af
	k = ah
	goto s
I:
	if u(e) <= u(c) {
		goto J
	}
	Z = 2
	br = base.I32_div_s((e-c)>>(uint(Z)%32)+1, Z)
	aR = c + br<<(uint(Z)%32)
	aa = c - b
	aS = aR - aa
	if c == b {
		goto i
	}
	if aa == 0 {
		goto i
	}
	base.MemoryCopy(m, aS, b, aa)
i:
	ae = aR
	af = e
	ag = aS
	ah = k
	goto h
J:
	aT = 1
	if e == b {
		goto K
	}
	B = (e - b) >> (uint(aT) % 32)
L:
	ab = Fn55409(m, B)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		ai = 0
		a2 = k
		goto g
	}
	C = ab + (B+3)&-4
	if c == b {
		aY = C
		goto M
	}
	aU = c - b
	ac = b
	ad = C
	aV = aU
N:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = bt
	aW = 4
	aX = aV + -4
	if aX != 0 {
		ac = ac + aW
		ad = ad + aW
		aV = aX
		goto N
	}
	aY = C + aU
M:
	Fn9058(m, k)
	a = m.M
	ae = aY
	af = ab + B<<2
	ag = C
	ah = ab
	goto h
K:
	B = aT
	goto L
}
func Fn58176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) {
	a := m.M
	var q, aI, c, P, Q, aJ, aK, R, aL, S, T, aM, aN, aO, V, aP i
	var d, E, t, W, X, aQ, aR, aS, Y, Z, aT, aU, aV, aa, aW, A i
	var aX, F, aY, aZ, a0, a1, ab, ac, a2, a3, a4, e, G, w, ad, ae i
	var a5, a6, a7, af, ag, a8, a9, ba, ah, bb, z, ai, bc, bd, aj, be i
	var K, ak, bf, al, bg, bh, bi, am, bj, L, an, bk, ao, ap, bl, bm i
	var f, N, x, aq, ar, bn, bo, bp, as, at, bq, br, bs, au, bt, bu i
	var bv, r, bw, C, O, av, s, bx, aw, by, g, bz, ax, bA, bB, bC i
	var bD, D, bE, bF, ay, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var y, az, k, l, aA, n, o, aB, aC, aD, aE, aF, aG, aH, bP j
	_, _, _, _, _, _, _, _, _, _, _ = aJ, aM, aQ, aT, a5, a8, bc, bn, bq, bL, bN
	q = 0
	y = 0
	aI = m.G0
	c = aI - 1248
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1244, 4))) = l3
	P = c + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = q
	Q = c + 124
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, v(u(c))+104)) = y
	*I(p.Add(a, v(u(c))+644)) = q
	*J(p.Add(a, v(u(c))+636)) = y
	*I(p.Add(a, v(u(c))+108)) = Q
	aJ = 116
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(116), 4)))))
	R = 1
	aL = aK + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(116), 4))), u(aL))
	S = c + 656
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 4))) = q
	T = c + 668
	*I(p.Add(a, u(S))) = T
	*J(p.Add(a, v(u(c))+648)) = y
	*I(p.Add(a, v(u(c))+1188)) = q
	*J(p.Add(a, v(u(c))+1180)) = y
	*I(p.Add(a, v(u(c))+652)) = T
	aM = 660
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(660), 4)))))
	aO = aN + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(660), 4))), u(aO))
	*I(p.Add(a, v(u(c))+1196)) = q
	*B(p.Add(a, v(u(c))+1194)) = b(q)
	*I(p.Add(a, v(u(c))+1208)) = q
	base.MemoryFill(m, c+16, i(0), i(63))
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = az
	*J(p.Add(a, v(u(c))+80)) = az
	V = 0
	*I(p.Add(a, v(u(c))+100)) = V
	aP = 1
	*B(p.Add(a, v(u(c))+96)) = b(aP)
	*I(p.Add(a, v(u(c))+12)) = V
	d = c + 104
	E = 1
	t = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = k
	W = c + 656
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(E)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = k
	X = c + 668
	*I(p.Add(a, v(u(d))+548)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 4))) = t
	*I(p.Add(a, u(W))) = X
	aQ = 556
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aS = aR + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aS))
	*J(p.Add(a, u(d))) = k
	Y = c + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = k
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = t
	Z = c + 124
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, u(Y))) = Z
	aT = 12
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aV = aU + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aV))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = k
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	if l4 != 0 {
		goto k
	}
	aa = 2
l:
	Fn54348(m, l0, 0, l7, 4, aa, c+16, 0, 513281, 3241, c+104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+64))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	F = i(u(aX)>>13) & 1023
	if u(A) < u(F) {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aZ = *I(p.Add(a, v(u(c))+24))
	switch (aY+-1)&aZ + -99 {
	case 0, 2:
		goto f
	default:
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if a1&4 != 0 {
		goto m
	}
	ab = 10
n:
	ac = i(u(a0)>>(uint(ab)%32)) & 1023
	if l5 != 98 {
		goto o
	}
	if A != ac {
		goto b
	}
	a2 = Fn54389(m, c+16, c+104)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 10
g:
	if l6 == 0 {
		goto b
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bD != 10 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+32))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 56, 8)))
	aB = 56
	aC = 65280
	aD = 40
	aE = 16711680
	aF = 24
	aG = 4278190080
	aH = 8
	if v(l6) <= v(o<<(uint(aB)%64)|o&aC<<(uint(aD)%64)|(o&aE<<(uint(aF)%64)|o&aG<<(uint(aH)%64))|(j(v(o)>>(uint(aH)%64))&aG|j(v(o)>>(uint(aF)%64))&aE|(j(v(o)>>(uint(aD)%64))&aC|j(v(o)>>(uint(aB)%64))))) {
		goto b
	}
	bF = *I(p.Add(a, v(u(D))+64))
	if bF != 0 {
		goto q
	}
	ay = 0
r:
	Fn57718(m, D, ay, l6, c+104)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	Fn57561(m, c+104)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bN = Fn53157(m, c+104)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto h
	}
	m.G0 = c + 1248
	return
a:
	bK = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = Fn53157(m, c+104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto h
	}
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
h:
	return
k:
	aa = 33
	goto l
c:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	Fn54046(m, l1, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 19
	goto b
d:
	ap = Fn54364(m, 19, c+16, c+12, c+1244, l7, c+8, c+4, 0, c+104)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ap
	if ap != 1000 {
		goto s
	}
	if l4 != 0 {
		goto t
	}
	Fn57561(m, c+104)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = c + 104
	N = 1
	x = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = n
	aq = c + 656
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(f))+1084)) = x
	*J(p.Add(a, v(u(f))+1076)) = n
	ar = c + 668
	*I(p.Add(a, v(u(f))+548)) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 4))) = x
	*I(p.Add(a, u(aq))) = ar
	bn = 556
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bp = bo + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bp))
	*J(p.Add(a, u(f))) = n
	as = c + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = n
	*I(p.Add(a, v(u(f))+540)) = x
	*J(p.Add(a, v(u(f))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = x
	at = c + 124
	*I(p.Add(a, v(u(f))+4)) = at
	*I(p.Add(a, u(as))) = at
	bq = 12
	br = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	bs = br + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(bs))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = n
	*H(p.Add(a, v(u(f))+1088)) = h(x)
	*B(p.Add(a, v(u(f))+1090)) = b(x)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	au = 0
	Fn54348(m, l0, au, l7, 4, 33, c+16, au, 513281, 3382, c+104)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
t:
	bu = Fn54370(m, 19, c+16, c+12, c+1244, l7, c+8, c+4, 0, c+104)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = bu
s:
	r = *I(p.Add(a, v(u(c))+1244))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	C = r + bw
	O = 0
	av = *I(p.Add(a, v(u(r))+20))
	if av == O {
		g = O
		goto i
	}
	s = av
u:
	if u(C) < u(s) {
		goto j
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if u(s+bx) < u(C) {
		goto j
	}
	g = s
i:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if C == g+bz {
		goto e
	}
	ax = C - g
	*I(p.Add(a, v(u(g))+40)) = ax
	if r == g {
		goto e
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if ax != bA {
		goto e
	}
	Fn59057(m, r, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
e:
	Fn59059(m, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto g
f:
	if l5 == 98 {
		goto b
	}
	bg = i(*B(p.Add(a, v(u(l0))+32)))
	if bg&128 == 0 {
		goto d
	}
	if u(F) <= u(A) {
		goto v
	}
	bh = *I(p.Add(a, v(u(c))+56))
	if u(bh) < u(F) {
		goto d
	}
v:
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))))
	if bi&1023 == 0 {
		goto c
	}
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(l7)), 2, 2))))
	if am == 0 {
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	L = bj + 8
	an = am
w:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if bk == -1 {
		goto d
	}
	ao = an + -1
	if ao == 0 {
		goto c
	}
	L = L + 20
	an = ao
	goto w
m:
	ab = 20
	goto n
o:
	if A == ac {
		goto b
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l7)), 2, 2))))
	if aj == 0 {
		goto c
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	K = be + 8
	ak = aj
x:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bf == -1 {
		goto d
	}
	al = ak + -1
	if al == 0 {
		goto c
	}
	K = K + 20
	ak = al
	goto x
p:
	if l4 != 0 {
		goto y
	}
	Fn57561(m, c+104)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = c + 104
	G = 1
	w = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = l
	ad = c + 656
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(G)
	*I(p.Add(a, v(u(e))+1084)) = w
	*J(p.Add(a, v(u(e))+1076)) = l
	ae = c + 668
	*I(p.Add(a, v(u(e))+548)) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 4))) = w
	*I(p.Add(a, u(ad))) = ae
	a5 = 556
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	a7 = a6 + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(a7))
	*J(p.Add(a, u(e))) = l
	af = c + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = l
	*I(p.Add(a, v(u(e))+540)) = w
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = w
	ag = c + 124
	*I(p.Add(a, v(u(e))+4)) = ag
	*I(p.Add(a, u(af))) = ag
	a8 = 12
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	ba = a9 + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(ba))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(w)
	*B(p.Add(a, v(u(e))+1090)) = b(w)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	ah = 0
	Fn54348(m, l0, ah, l7, 4, 33, c+16, ah, 513281, 3288, c+104)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
y:
	z = 0
	ai = 16
	aA = 0
	bc = Fn54390(m, l2, z, c+ai, ai, z, aA, aA, z, c+104, z, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto g
z:
	g = O
	goto i
j:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Fn59057(m, r, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aw != 0 {
		s = aw
		goto u
	}
	goto z
q:
	ay = D + 64
	goto r
}
func Fn58981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, c, f, e, y, aa, ab, ac, z, s, ad, ae, af, ag, ah, ai i
	var A, aj, ak, al, am, an, ao, ap, aq, g, C, D, E, n, ar, as i
	var F, at, au, av, aw, d, t, o, G, K, ax, ay, az, L, N, aA i
	var aB, aC, O, aD, aE, aF, r, aG, P, aH, aI, aJ, w, aK, aL, aM i
	var Q, aN, x, aO, aP, R, aQ, aR, aS, aT, aU, aV, aW, aX, S, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk i
	var bl, T, W, bm, q, l, bn, bo, bp, bq, br, bs, bt, bu, bv, X j
	var Y, bw, bx, by j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, aj, ap, ar, au, ax, aA, aY, a4, a8, ba, bj, bn, bo, bp, bq
	_ = br
	Z = m.G0
	c = Z - 1200
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 224
	*I(p.Add(a, v(u(c))+48)) = 338445
	bl = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+40)) = bl
	y = e + 4
	Fn52839(m, y, c+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn58802(m, e+84, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if ac != 2 {
		goto g
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4))) = z
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 240, 4))) = s
	if s == z {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 236, 4))) = f
h:
	*I(p.Add(a, v(u(e))+96)) = f
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if ad != 0 {
		goto i
	}
	*I(p.Add(a, v(u(e))+100)) = f
i:
	ae = 104
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(104), 4)))))
	ag = af + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(104), 4))), u(ag))
	ah = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if ai&2 == ah {
		goto e
	}
	A = 0
	aj = 18443320
	T = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18443320), 8)))))
	W = T + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18443320), 8))), v(W))
	bm = *J(p.Add(a, base.MemoryEA(m, 0, 18443328, 8)))
	if T < bm {
		goto e
	}
	*J(p.Add(a, k[39])) = W
e:
	be = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(be))
	bf = base.AtomicLoad32_8u(m, e, i(32))
	if bf != 1 {
		goto j
	}
	bg = 0
	base.AtomicStore32_8(m, e, i(32), bg)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = bk + 1
j:
	m.G0 = c + 1200
	return
a:
	return
g:
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, e, i(32))
	if al != 1 {
		goto k
	}
	am = 0
	base.AtomicStore32_8(m, e, i(32), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = aq + 1
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 4)))
	C = c + 612
	D = c + 68
l:
	E = c + 56
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = q
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = n
	*I(p.Add(a, u(E))) = D
	*J(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = n
	*J(p.Add(a, v(u(c))+580)) = q
	*I(p.Add(a, v(u(c))+52)) = D
	ar = 60
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	F = 1
	at = as + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(at))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = n
	*J(p.Add(a, v(u(c))+1124)) = q
	*I(p.Add(a, v(u(c))+600)) = C
	*I(p.Add(a, v(u(c))+596)) = C
	au = 604
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	aw = av + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(aw))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4))) = n
	*B(p.Add(a, v(u(c))+1138)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = n
	d = c + 48
	t = 1
	o = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	G = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = l
	K = c + 612
	*I(p.Add(a, v(u(d))+548)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = o
	*I(p.Add(a, u(G))) = K
	ax = 556
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	az = ay + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(az))
	*J(p.Add(a, u(d))) = l
	L = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = o
	N = c + 68
	*I(p.Add(a, v(u(d))+4)) = N
	*I(p.Add(a, u(L))) = N
	aA = 12
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aC = aB + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aC))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	if l1 == 0 {
		goto f
	}
	O = *I(p.Add(a, v(u(c))+1148))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(O<<2)), 14862258, 1))))
	if aD != 1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+1148)) = 2
m:
	if O != 2 {
		goto f
	}
	aE = i(*B(p.Add(a, v(u(c))+1138)))
	if aE != 1 {
		goto n
	}
	aF = *I(p.Add(a, v(u(c))+1140))
	r = aF<<6&8128 + 18416584
	aG = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aG + -1 {
	case 0, 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
	bn = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
c:
	P = 0
	*I(p.Add(a, v(u(c))+1140)) = P
	*B(p.Add(a, v(u(c))+1138)) = b(P)
n:
	*I(p.Add(a, v(u(c))+1148)) = 2
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 4))) = 224
	*I(p.Add(a, v(u(c))+1192)) = 338445
	bs = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+32)) = bs
	Fn52839(m, g+4, c+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 4)))
	*I(p.Add(a, v(u(c))+1188)) = aI
	aJ = *I(p.Add(a, v(u(f))+180))
	*I(p.Add(a, v(u(c))+1184)) = aJ
	*I(p.Add(a, v(u(c))+1196)) = 127
	*I(p.Add(a, v(u(c))+1192)) = 501171
	bt = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+24)) = bt
	w = 0
	aK = Fn53750(m, c+1184, f+184, 2, w, w, c+24, c+48, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 184, 4)))
	Q = Fn53324(m, aM+60, 0, c+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if Q == 0 {
		goto d
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 8)))
	*J(p.Add(a, v(u(c))+1184)) = bu
	*I(p.Add(a, v(u(c))+1196)) = 52
	*I(p.Add(a, v(u(c))+1192)) = 501370
	bv = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+16)) = bv
	x = 0
	aO = Fn53750(m, c+1184, g+44, 2, x, x, c+16, c+48, x)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	R = *I(p.Add(a, u(f)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(R) < u(i(u(aQ)>>4)) {
		goto s
	}
	Fn58989(m, 792520, 501370, 104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*I(p.Add(a, v(u(c))+52)) = 224
	*I(p.Add(a, v(u(c))+48)) = 338445
	by = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+8)) = by
	Fn52839(m, y, c+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn58976(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
u:
	ba = Fn53157(m, c+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	goto t
b:
	a7 = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn53157(m, c+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
r:
	br = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
q:
	bq = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
p:
	bp = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
o:
	bo = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8))), base.Ui64(j(1))))
	goto c
d:
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, g, i(32))
	if a0 != 1 {
		goto v
	}
	a1 = 0
	base.AtomicStore32_8(m, g, i(32), a1)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = a5 + 1
v:
	Fn57561(m, c+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto u
s:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 184, 4)))
	Fn57541(m, aS+R<<2+72, -1, 4, c+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 204, 4)))
	*I(p.Add(a, v(u(g))+56)) = aU - aV
	aW = 0
	aX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if aX&1 == aW {
		goto d
	}
	S = 0
	aY = 18443224
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, S, i(18443224), 8)))))
	Y = X + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, S, i(18443224), 8))), v(Y))
	bw = *J(p.Add(a, base.MemoryEA(m, 0, 18443240, 8)))
	if bw < X {
		goto d
	}
	*J(p.Add(a, k[40])) = Y
	goto d
}
func Fn64931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, af, F, c, ag, s, n, ah, ai, d, aj, t, ak, G, K i
	var al, am, an, ao, ap, aq, ar, L, as, e, at, o, w, N, au, av i
	var aw, ax, O, ay, az, aA, aB, aC, P, x, aD, aE, q, f, aF, y i
	var Q, aG, aH, aI, aJ, g, aK, z, R, aL, aM, aN, aO, aP, aQ, T i
	var aR, V, aS, aT, aU, W, X, aV, Y, aW, Z, aa, ab, ac, r, aX i
	var aY, A, aZ, a0, a1, ad, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var C, bc, bd, be, bf, bg, ae, l i
	var bh, bi j
	_, _, _, _, _ = aw, aA, aH, aN, a7
	D = 0
	E = m.G0
	if l2 == 0 {
		C = D
		goto d
	}
	if l0 != 0 {
		c = l0
		goto j
	}
	af = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	if F == 0 {
		goto e
	}
	c = F
j:
	ag = Fn9471(m, l1, 103434)
	a = m.M
	if ag != 0 {
		goto k
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(6288), 4)))))
	if s != 1053 {
		goto l
	}
	n = 2
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(n)
	return 0
e:
	return 1
m:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = bi
	return 0
n:
	bd = Fn9471(m, l1, 103469)
	a = m.M
	if bd != 0 {
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8964, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 72, 4)))
	switch bf {
	case 0:
		l = 32
		goto b
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	}
	l = 64
b:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(l)
	return 0
c:
	m.ExcPending = 0
	m.G0 = E
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return C
k:
	ah = Fn9471(m, l1, 65613)
	a = m.M
	if ah != 0 {
		goto s
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6100, 4)))
	if ai == 0 {
		goto e
	}
	d = Fn9014(m, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 1
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(t)
	*I(p.Add(a, v(u(d))+16)) = t
	*I(p.Add(a, v(u(d))+12)) = 15060140
	*I(p.Add(a, v(u(d))+8)) = t
	ak = *I(p.Add(a, v(u(c))+v(k[42])))
	G = 4
	K = d + G
	Fn25202(m, ak+G, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	*I(p.Add(a, v(u(d))+12)) = 16044116
	return 0
l:
	if s == 3024 {
		goto t
	}
	if s == 1317 {
		n = 8
		goto f
	}
	n = 1
	goto f
t:
	n = 16
	goto f
g:
	bb = Fn9478(m, X)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = bb
	*I(p.Add(a, u(l2))) = X
	C = D
	goto d
a:
	a6 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto u
	}
	m.ExcPending = 1
	goto c
s:
	am = Fn9471(m, l1, 490146)
	a = m.M
	if am == 0 {
		an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6224, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(an == 8192))
		return 0
	}
	ao = Fn9471(m, l1, 490012)
	a = m.M
	if ao == 0 {
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6224, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(ap == 4096))
		return 0
	}
	aq = Fn9471(m, l1, 56335)
	a = m.M
	if aq != 0 {
		goto v
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if ar != 0 {
		goto w
	}
	L = 0
	Fn26621(m, c, L, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	e = Fn9014(m, 24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = o
	*J(p.Add(a, u(e))) = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(o)
	*I(p.Add(a, v(u(e))+16)) = o
	*I(p.Add(a, v(u(e))+12)) = 15060140
	w = e + 4
	N = *I(p.Add(a, v(u(c))+1160))
	if N == o {
		goto x
	}
	au = *I(p.Add(a, v(u(c))+1156))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4)))
	aw = Fn28767(m, w, au, N, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w
	return 0
v:
	aC = Fn9471(m, l1, 250568)
	a = m.M
	if aC != 0 {
		goto y
	}
	P = 9359917
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4260, 4)))
	if x == 0 {
		q = P
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	if aD == 0 {
		q = P
		goto i
	}
	aE = *I(p.Add(a, v(u(x))+60))
	q = aE
i:
	f = Fn9014(m, 24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(y)
	*I(p.Add(a, v(u(f))+16)) = y
	*I(p.Add(a, v(u(f))+12)) = 15060140
	*I(p.Add(a, v(u(f))+8)) = y
	*J(p.Add(a, u(f))) = 1
	Q = f + 4
	aG = Fn9478(m, q)
	a = m.M
	aH = Fn28764(m, Q, q, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Q
	return 0
x:
	O = *I(p.Add(a, v(u(c))+1036))
	if O == 0 {
		goto h
	}
	ay = *I(p.Add(a, v(u(c))+1032))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 4)))
	aA = Fn28767(m, w, ay, O, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
y:
	aJ = Fn9471(m, l1, 542626)
	a = m.M
	if aJ != 0 {
		goto z
	}
	g = Fn9014(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 1
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))) = b(z)
	*I(p.Add(a, v(u(g))+16)) = z
	*I(p.Add(a, v(u(g))+12)) = 15060140
	*I(p.Add(a, v(u(g))+8)) = z
	R = g + 4
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1076, 4)))
	aN = Fn28764(m, R, aL, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = R
	return 0
z:
	aP = Fn9471(m, l1, 90307)
	a = m.M
	if aP != 0 {
		goto A
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if aQ != 0 {
		goto B
	}
	T = 1736
C:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 4)))
	aS = Fn9478(m, V)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = aS
	*I(p.Add(a, u(l2))) = V
	return 0
A:
	aT = Fn9471(m, l1, 447165)
	a = m.M
	if aT != 0 {
		goto D
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 10835456, 4)))
	if W != 160 {
		goto g
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4500, 4)))
	if aV == 3 {
		goto g
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = Y
	*I(p.Add(a, u(l2))) = 9359917
	return Y
B:
	T = 1164
	goto C
D:
	aW = Fn9471(m, l1, 447383)
	a = m.M
	if aW != 0 {
		goto E
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4500, 4)))
	if Z == 21 {
		goto F
	}
	r = Z*12 + 17904752
G:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if aY < 0 {
		goto H
	}
	A = r
I:
	aZ = Fn9478(m, A)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = aZ
	*I(p.Add(a, u(l2))) = A
	return 0
E:
	a0 = Fn9471(m, l1, 404348)
	a = m.M
	if a0 != 0 {
		goto n
	}
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6328, 1))) = b(a1)
	ad = *I(p.Add(a, v(u(c))+1764))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, ad)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto m
F:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17710360, 4)))
	if aa < 2 {
		goto J
	}
	ab = 17905004
K:
	if aa != 0 {
		goto L
	}
	ac = 17905004
M:
	r = ac
	goto G
J:
	ab = 17905172
	goto K
L:
	ac = ab
	goto M
H:
	A = aX
	goto I
u:
	m.G0 = E
	a7 = Fn9042(m, i(bh))
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	Fn52473(m, 95242)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	C = 1
	goto d
r:
	return 0
q:
	l = 1024
	goto b
p:
	bg = i(*B(p.Add(a, v(u(c))+v(k[41]))))
	if bg != 0 {
		goto N
	}
	ae = 256
O:
	l = ae
	goto b
o:
	l = 128
	goto b
N:
	ae = 512
	goto O
}
func Fn65957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bl, L, N, aa, D, ab, bm, au, av, ac, b, ad, bn, aw, ax, bo i
	var O, bp, bq, br, bs, ay, az, aA, aB, bt, aC, aD, aE, aF, aG, E i
	var bu, e, l, n, bv, bw, F, bx, by, aH, aI, aJ, aK, P, aL, ae i
	var aM, aN, aO, o, G, bz, bA, aP, q, af, bB, bC, aQ, ag, J, aR i
	var aS, ah, r, s, ai, aT, aU, aj, ak, al, aV, aW, am, aX, an, aY i
	var aZ, a0, Q, R, S, c, ao, t, w, a1, T, a2, x, a3, U, a4 i
	var a5, V, a6, ap, a7, a8, a9, K, y, bD, bE, ba, aq, z, bF, bG i
	var bb, ar, d, bc, W, as, A, C, bd, at, bH, bI, be, bf, bg, X i
	var Y, bh, bi, bj, f, g, h, k, bk, Z i
	bl = m.G0
	L = bl - 16
	m.G0 = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(N+aa) {
		Z = 0
		goto c
	}
	D = l3 - N
	if u(aa) < u(D) {
		goto i
	}
	ac = N
	b = D
j:
	*I(p.Add(a, v(u(l1))+28)) = D
	ad = *I(p.Add(a, v(u(l1))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	aw = i(1) << (uint(bn) % 32)
	if u(aw) < u(b-ad) {
		goto k
	}
	ax = ad
l:
	bo = *I(p.Add(a, v(u(l1))+24))
	if bo != 0 {
		goto m
	}
	O = ax
n:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	bq = *I(p.Add(a, v(u(l1))+92))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	ay = bq + i(u(br*-1640531535)>>(uint(32-bs)%32))<<2
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aA = l7 + -1
	aB = *I(p.Add(a, v(u(l1))+100))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	if u(l6) <= 4294967292 {
		goto o
	}
	ai = 0
	aT = aA
p:
	aU = b + 9
	aj = -1
	ak = i(j(aj<<(uint(bp+aj)%32)) ^ j(aj))
	al = aB + b&ak<<3
	aV = al + 4
	*I(p.Add(a, u(ay))) = b
	aW = 1
	if u(aW) < u(O) {
		goto q
	}
	am = aW
r:
	if u(az) < u(am) {
		f = aU
		g = ai
		h = aV
		k = al
		goto a
	}
	aX = b - ak
	if u(b) < u(aX) {
		goto s
	}
	an = aX
t:
	aY = 4
	aZ = l4 + -3
	a0 = 0
	Q = aU
	R = ai
	S = a0
	c = az
	ao = aT
	t = aV
	w = al
	a1 = i(1) << (uint(bt) % 32)
	T = a0
u:
	a2 = ac + c
	if u(S) < u(T) {
		goto v
	}
	x = T
w:
	a3 = a2 + x
	U = l3 + x
	if u(U) < u(aZ) {
		goto x
	}
	K = a3
	y = U
y:
	if u(l4+-1) <= u(y) {
		aq = K
		z = y
		goto d
	}
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if bD != bE {
		aq = K
		z = y
		goto d
	}
	ba = 2
	aq = K + ba
	z = y + ba
d:
	if u(l4) <= u(z) {
		bb = z
		goto z
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bb = z + base.B2i32(bF == bG)
z:
	ar = bb - U
e:
	d = ar + x
	if u(d) <= u(ao) {
		A = Q
		C = R
		bd = ao
		goto A
	}
	bc = l0 + R<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4))) = d
	*I(p.Add(a, u(bc))) = b + 3 - c
	if u(Q-c) < u(d) {
		goto B
	}
	W = Q
C:
	as = R + 1
	if 4096 < u(d) {
		f = W
		g = as
		h = t
		k = w
		goto a
	}
	if l3+d == l4 {
		f = W
		g = as
		h = t
		k = w
		goto a
	}
	A = W
	C = as
	bd = d
A:
	at = aB + c&ak<<3
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+d)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	if u(bI) <= u(bH) {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c
	if u(an) < u(c) {
		goto E
	}
	f = A
	g = C
	h = t
	k = L + 12
a:
	bk = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bk
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bk
	*I(p.Add(a, v(u(l1))+28)) = f + -8
	Z = g
c:
	m.G0 = L + 16
	return Z
i:
	ab = aa
F:
	bm = Fn65935(m, l1, N+ab, l4, D, 4, 0)
	a = m.M
	au = bm + ab
	if u(au) < u(D) {
		ab = au
		goto F
	}
	av = *I(p.Add(a, v(u(l1))+4))
	ac = av
	b = l3 - av
	goto j
k:
	ax = b - aw
	goto l
m:
	O = ad
	goto n
o:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	aD = 4095
	if u(aC) < u(aD) {
		goto G
	}
	aE = aD
H:
	aF = l3 + 8
	aG = l4 + -3
	E = l3 + 4
	bu = *I(p.Add(a, v(u(l1))+12))
	e = 0
	l = l6
	n = aA
I:
	if l != 3 {
		goto J
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	F = bv + -1
K:
	if u(b-bu) <= u(F+-1) {
		r = e
		s = n
		goto b
	}
	if u(b-F) < u(O) {
		r = e
		s = n
		goto b
	}
	bx = *I(p.Add(a, u(l3)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l3-F)), 0, 4)))
	if bx != by {
		r = e
		s = n
		goto b
	}
	aH = 0 - F
	aI = E + aH
	if u(E) < u(aG) {
		goto L
	}
	o = E
	G = aI
M:
	if u(l4+-1) <= u(o) {
		q = o
		af = G
		goto f
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if bz != bA {
		q = o
		af = G
		goto f
	}
	aP = 2
	q = o + aP
	af = G + aP
f:
	if u(l4) <= u(q) {
		aQ = q
		goto N
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aQ = q + base.B2i32(bB == bC)
N:
	ag = aQ - E
g:
	J = ag + 4
	if u(J) <= u(n) {
		r = e
		s = n
		goto b
	}
	aR = l0 + e<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4))) = J
	aS = 1
	*I(p.Add(a, u(aR))) = l - l6 + aS
	ah = e + aS
	if u(aE) < u(J) {
		Z = ah
		goto c
	}
	if l3+J == l4 {
		Z = ah
		goto c
	}
	r = ah
	s = J
b:
	if l != l6+2 {
		e = r
		l = l + 1
		n = s
		goto I
	}
	ai = r
	aT = s
	goto p
G:
	aE = aC
	goto H
J:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l5+l<<2)), 0, 4)))
	F = bw
	goto K
L:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aJ != aK {
		goto O
	}
	P = 0
P:
	aL = aF + aH + P
	ae = aF + P
	if u(aG) <= u(ae) {
		o = ae
		G = aL
		goto M
	}
	aM = P + 4
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aN == aO {
		P = aM
		goto P
	}
	ag = i(u(base.I32_ctz(aO^aN))>>3) + aM
	goto g
O:
	ag = i(u(base.I32_ctz(aK^aJ)) >> 3)
	goto g
q:
	am = O
	goto r
s:
	an = 0
	goto t
Q:
	f = A
	g = C
	h = X
	k = Y
	goto a
v:
	x = S
	goto w
x:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if a4 != a5 {
		goto R
	}
	V = 0
S:
	a6 = ac + aY + (c + x) + V
	ap = l3 + aY + x + V
	if u(aZ) <= u(ap) {
		K = a6
		y = ap
		goto y
	}
	a7 = V + 4
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if a8 == a9 {
		V = a7
		goto S
	}
	ar = i(u(base.I32_ctz(a9^a8))>>3) + a7
	goto e
R:
	ar = i(u(base.I32_ctz(a5^a4)) >> 3)
	goto e
B:
	W = d + c
	goto C
h:
	bi = a1 + -1
	if bi == 0 {
		f = A
		g = C
		h = X
		k = Y
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if u(am) <= u(bj) {
		Q = A
		R = C
		S = bg
		c = bj
		ao = bd
		t = X
		w = Y
		a1 = bi
		T = bh
		goto u
	}
	goto Q
E:
	be = at + 4
	bf = be
	bg = d
	X = t
	Y = be
	bh = T
	goto h
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = c
	if !(u(c) <= u(an)) {
		bf = at
		bg = S
		X = at
		Y = w
		bh = d
		goto h
	}
	f = A
	g = C
	h = L + 12
	k = w
	goto a
}
func Fn66000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var an, bq, e, ao, g, T, ap, w, aq, C, U, D, ar, br, bs, as i
	var bt, bu, at, V, x, au, h, av, aw, E, ax, ay, bv, F, bw, G i
	var az, aA, aB, aC, aD, aE, aF, aG, bx, aH, aI, c, W, o, X, Y i
	var aJ, aK, k, q, Z, H, aL, aM, aN, by, aO, aP, aQ, aR, aS, aT i
	var aa, ab, bz, aU, aV, aW, f, aX, aY, K, ac, bA, aZ, L, N, bB i
	var a0, a1, a2, bC, a3, ad, ae, O, bD, a4, a5, a6, a7, y, a8, bE i
	var r, l, n, s, d, a9, z, af, P, ba, bb, ag, ah, bc, bd, ai i
	var A, be, bf, bg, bh, aj, Q, bi, bF, bj, bk, bl, ak, al, t, bm i
	var bn, bo, am i
	var bG, bp, bH, bI, R j
	an = 0
	bq = m.G0
	e = bq - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = an
	*I(p.Add(a, v(u(e))+8)) = an
	ao = -44
	if u(l4) < 1492 {
		am = ao
		goto d
	}
	g = l3 + 1236
	T = -72
	if l2 == 0 {
		c = T
		goto a
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	w = ap & 255
	if -1 < ap {
		goto e
	}
	aq = i(u(w+-126) >> 1)
	if u(l2) <= u(aq) {
		c = T
		goto a
	}
	C = w + -127
	if 256 <= u(C) {
		c = -20
		goto a
	}
	if C == 0 {
		goto f
	}
	U = 0
	D = l1 + 1
g:
	ar = g + U
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bs = i(u(br) >> 4)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bs)
	as = 1
	bt = i(*B(p.Add(a, u(D))))
	bu = bt & 15
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(bu)
	at = U + 2
	if u(at) < u(C) {
		U = at
		D = D + as
		goto g
	}
	x = C
	au = aq
h:
	base.MemoryFill(m, l3, i(0), i(52))
	h = -20
	if x == 0 {
		c = h
		goto a
	}
	av = x
	aw = 0
	E = g
i:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if 12 < u(ax) {
		c = h
		goto a
	}
	ay = l3 + ax<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	F = 1
	*I(p.Add(a, u(ay))) = bv + F
	bw = i(*B(p.Add(a, u(E))))
	G = F<<(uint(bw)%32)>>(uint(F)%32) + aw
	az = av + -1
	if az != 0 {
		av = az
		aw = G
		E = E + F
		goto i
	}
	if G == 0 {
		c = h
		goto a
	}
	aA = base.I32_clz(G)
	if 11 < u(aA^28) {
		c = h
		goto a
	}
	aB = 32 - aA
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = aB
	aC = i(1)<<(uint(aB)%32) - G
	aD = base.I32_clz(aC)
	if i(base.Ui32(i(-2147483648))>>(uint(aD)%32)) != aC {
		c = h
		goto a
	}
	aE = 32 - aD
	*B(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 1))) = b(aE)
	aF = 2
	aG = l3 + aE<<(uint(aF)%32)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, u(aG))) = bx + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if u(aH) < u(aF) {
		c = h
		goto a
	}
	if aH&1 != 0 {
		c = h
		goto a
	}
	aI = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = x + aI
	c = au + aI
a:
	W = c
j:
	if 4294967176 < u(W) {
		goto k
	}
	o = *I(p.Add(a, v(u(e))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = X & 255
	aJ = 10
	if u(Y) < u(aJ) {
		goto l
	}
	aK = aJ
m:
	k = aK + 1
	q = *I(p.Add(a, v(u(e))+12))
	if u(q) <= u(k) {
		goto n
	}
	f = q
c:
	if u(Y+1) < u(f) {
		am = ao
		goto d
	}
	*I(p.Add(a, u(l0))) = f<<16&16711680 | X&-16776961
	aX = l3 + 52
	aY = -1
	K = l3
	ac = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+52)), 0, 4))) = ac
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aZ = aY + 1
	if f != aZ {
		aY = aZ
		K = K + 4
		ac = bA + ac
		goto o
	}
	if o < 4 {
		ae = 0
		goto p
	}
	L = 0
q:
	N = 0
r:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+L+N)), 0, 1))))
	a0 = aX + bB<<2
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a2 = 1
	*I(p.Add(a, u(a0))) = a1 + a2
	bC = L + N
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+980+a1)), 0, 1))) = b(bC)
	a3 = N + a2
	if a3 != 4 {
		N = a3
		goto r
	}
	ad = L + 4
	if ad < o+-3 {
		L = ad
		goto q
	}
	ae = ad
p:
	if o <= ae {
		goto s
	}
	O = ae
t:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+O)), 0, 1))))
	a4 = aX + bD<<2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = 1
	*I(p.Add(a, u(a4))) = a5 + a6
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+980+a5)), 0, 1))) = b(O)
	a7 = O + a6
	if o != a7 {
		O = a7
		goto t
	}
s:
	y = l3 + 980
	a8 = 1
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = a8
	l = 0
	n = bE
u:
	s = f + a8 - r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3+r<<2)), 0, 4)))
	a9 = 1
	z = a9 << (uint(r) % 32) >> (uint(a9) % 32)
	switch z + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	case 3:
		goto x
	case 7:
		goto y
	}
	if d < 1 {
		goto b
	}
	bl = 1
	ak = l0 + l<<(uint(bl)%32)
	al = 0
z:
	if z < 1 {
		goto A
	}
	bI = j(*B(p.Add(a, base.MemoryEA(m, v(u(y+(al+n))), 0, 1))))
	R = (bI<<8 | base.I64_extend_i32_u(s&255)) * 281479271743489
	t = ak
	bm = 0
B:
	*J(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 8))) = R
	bn = bm + 16
	if bn < z {
		t = t + 32
		bm = bn
		goto B
	}
A:
	bo = al + 1
	if bo != d {
		ak = ak + z<<(uint(bl)%32)
		al = bo
		goto z
	}
b:
	if r != f {
		r = r + 1
		l = d*z + l
		n = d + n
		goto u
	}
k:
	am = W
d:
	m.G0 = e + 16
	return am
e:
	if u(l2) <= u(w) {
		c = T
		goto a
	}
	V = Fn65800(m, g, 255, l1+1, w, 6, l3+104, 876, 0)
	a = m.M
	if 4294967176 < u(V) {
		c = V
		goto a
	}
	x = V
	au = w
	goto h
f:
	base.MemoryFill(m, l3, i(0), i(52))
	W = -20
	goto j
n:
	if u(k) <= u(q) {
		f = k
		goto c
	}
	Z = k - q
	if o == 0 {
		goto C
	}
	H = g
	aL = o
D:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aM != 0 {
		goto E
	}
	aN = 0
F:
	by = aN + aM
	*B(p.Add(a, u(H))) = b(by)
	aO = aL + -1
	if aO != 0 {
		H = H + 1
		aL = aO
		goto D
	}
C:
	if q == 0 {
		goto G
	}
	aP = X & 255
	aQ = 10
	if u(aP) < u(aQ) {
		goto H
	}
	aR = aQ
I:
	aS = 2
	aT = k
	aa = aR<<(uint(aS)%32) + l3 + 4
	ab = l3 + q<<(uint(aS)%32)
J:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bz
	aU = -4
	aV = aT + -1
	if u(Z) < u(aV) {
		aT = aV
		aa = aa + aU
		ab = ab + aU
		goto J
	}
G:
	aW = Z << 2
	if aW == 0 {
		f = k
		goto c
	}
	base.MemoryFill(m, l3+4, i(0), aW)
	f = k
	goto c
l:
	aK = Y
	goto m
E:
	aN = Z
	goto F
H:
	aR = aP
	goto I
v:
	if d < 1 {
		goto b
	}
	aj = y + n
	Q = l0 + 5 + l<<1
	bi = d
K:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bF)
	bj = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+bj)), 0, 1))) = b(s)
	bk = bi + bj
	if bk != 0 {
		aj = aj + 1
		Q = Q + 2
		bi = bk
		goto K
	}
	goto b
w:
	if d < 1 {
		goto b
	}
	ai = y + n
	A = l0 + l<<1
	be = d
L:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+7)), 0, 1))) = b(bf)
	*B(p.Add(a, base.MemoryEA(m, v(u(A+6)), 0, 1))) = b(s)
	*B(p.Add(a, base.MemoryEA(m, v(u(A+5)), 0, 1))) = b(bf)
	bg = A + 4
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))) = b(s)
	bh = be + -1
	if bh != 0 {
		ai = ai + 1
		A = bg
		be = bh
		goto L
	}
	goto b
x:
	if d < 1 {
		goto b
	}
	ag = l0 + 4 + l<<1
	ah = y + n
	bc = d
M:
	bH = j(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = (bH<<8 | base.I64_extend_i32_u(s&255)) * 281479271743489
	bd = bc + -1
	if bd != 0 {
		ag = ag + 8
		ah = ah + 1
		bc = bd
		goto M
	}
	goto b
y:
	if d < 1 {
		goto b
	}
	af = y + n
	P = l0 + 12 + l<<1
	ba = d
N:
	bG = j(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bp = (bG<<8 | base.I64_extend_i32_u(s&255)) * 281479271743489
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(P+-8)), 0, 8))) = bp
	bb = ba + -1
	if bb != 0 {
		af = af + 1
		P = P + 16
		ba = bb
		goto N
	}
	goto b
	goto b
}
func Fn66420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, c, a7, e, dd, a8, de, af, df, a9, dg, dh, di, ag, E, ah i
	var ba, F, bb, ai, dj, bc, bd, dk, be, bf, aj, bg, dl, bh, bi, dm i
	var bj, dn, ak, do, bk, dp, dq, dr, al, bl, bm, bn, ds, bo, dt, bp i
	var du, G, am, bq, H, br, an, dv, bs, bt, dw, bu, ao, bv, bw, dx i
	var bx, by, bz, bA, dy, bB, bC, dz, g, dA, bD, dB, bE, ap, dC, bF i
	var dD, dE, dF, aq, K, ar, bG, L, bH, as, dG, bI, bJ, dH, bK, bL i
	var at, bM, dI, bN, bO, bP, d, bQ, dJ, h, dK, bR, dL, bS, au, dM i
	var bT, dN, dO, dP, av, bU, bV, bW, bX, bY, bZ, dQ, b0, dR, dS, b1 i
	var dT, N, aw, b2, O, b3, ax, dU, b4, b5, dV, b6, ay, b7, b8, b9 i
	var ca, dW, dX, cb, cc, cd, ce, cf, cg, dY, ch, ci, cj, az, ck, k i
	var cl, aA, dZ, d0, aB, aC, q, aD, d1, d2, d3, d4, d5, d6, l i
	var f, cm, P, cn, co, cp, r, s, Q, cq, R, cr, cs, ct, aE, aF j
	var aG, cu, cv, cw, cx, cy, cz, cA, aH, aI, cB, cC, T, U, cD, V j
	var cE, cF, d7, t, cG, aJ, aK, n, cH, aL, aM, d8, cI, w, d9, x j
	var W, cJ, cK, X, Y, cL, Z, cM, cN, ea, cO, aa, cP, aN, aO, y j
	var cQ, aP, cR, cS, cT, cU, aQ, ab, ac, o, cV, aR, aS, aT, aU, ad j
	var cW, aV, aW, z, cX, aX, cY, cZ, c0, c1, aY, A, c2, aZ, a0, c3 j
	var c4, ae, c5, a1, a2, C, c6, a3, c7, c8, c9, da, a4, D, db, a5 j
	var a6 j
	dc = m.G0
	c = dc - 144
	m.G0 = c
	if 39 < u(l1) {
		goto d
	}
	a7 = l2 + 41
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = a7
	*I(p.Add(a, v(u(l2))+88)) = a7
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e < 0 {
		goto r
	}
	if 11 < u(e) {
		goto s
	}
	cm = f << (uint(base.I64_extend_i32_u(e)) % 64)
	if base.B2i32(cm == 0) == 0 {
		goto t
	}
	ag = 0
u:
	E = ag + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = E
	if u(E) <= u(l1) {
		goto v
	}
	ah = E - l1
	ba = *I(p.Add(a, v(u(l2))+92))
	F = ba - ah
	*I(p.Add(a, v(u(l2))+92)) = F
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if 53 < bb {
		goto g
	}
	if bb != 53 {
		goto a
	}
	if ah == 1 {
		goto w
	}
	ai = 1 - ah
x:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+ai)), 0, 1))))
	if dj != 48 {
		goto g
	}
	bc = ai + 1
	if bc != 0 {
		ai = bc
		goto x
	}
w:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-1)), 0, 1))))
	if bd != 46 {
		be = bd
		goto y
	}
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-2)), 0, 1))))
	be = dk
y:
	if be&129 != 1 {
		goto a
	}
g:
	Fn66433(m, l2, l3)
	a = m.M
a:
	l = 1
c:
	m.G0 = c + 144
	return l
d:
	l = 0
	goto c
b:
	cj = *I(p.Add(a, v(u(l2))+92))
	az = cj + -1
	ck = *I(p.Add(a, v(u(l2))+88))
	if u(az) < u(ck) {
		q = cj
		aD = az
		goto z
	}
	k = az
	cl = ck
A:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aA == 46 {
		aB = cl
		goto B
	}
	if aA != 57 {
		goto C
	}
	dZ = 48
	*B(p.Add(a, u(k))) = b(dZ)
	d0 = *I(p.Add(a, v(u(l2))+88))
	aB = d0
B:
	aC = k + -1
	if u(aB) <= u(aC) {
		k = aC
		cl = aB
		goto A
	}
	q = k + 0
	aD = aC
z:
	d1 = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(d1)
	*I(p.Add(a, v(u(l2))+88)) = aD
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	d3 = i(*B(p.Add(a, u(q))))
	*B(p.Add(a, v(u(q))+1)) = b(d3)
	*B(p.Add(a, u(q))) = b(d2)
	d4 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = d4 + 1
	d5 = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = d5 + -1
D:
	goto a
E:
	if u(e) < 4294967172 {
		goto d
	}
	bO = c + 128
	t = -1
	bP = 0
	d = bP - e
	if d&64 == bP {
		goto F
	}
	aJ = 0
	aK = t << (uint(base.I64_extend_i32_u(d+-64)) % 64)
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 8))) = aK
	n = 0
	bQ = c + 112
	if d&64 == 0 {
		goto G
	}
	aL = j(v(n) >> (uint(base.I64_extend_i32_u(d+-64)) % 64))
	aM = 0
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 8))) = aM
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	cI = -1
	w = d8 ^ cI
	d9 = *J(p.Add(a, v(u(c))+128))
	x = d9 ^ cI
	W = x & f
	cJ = *J(p.Add(a, v(u(c))+112))
	cK = *J(p.Add(a, v(u(c))+120))
	dJ = m.G0
	h = dJ - 32
	m.G0 = h
	if base.B2i32(cJ|cK == 0) == 0 {
		goto H
	}
	av = 0
I:
	m.G0 = h + 32
	if av != 0 {
		goto J
	}
	bU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bU
	if base.B2i32(W == 0) == bU {
		goto K
	}
	cO = 0
	ac = cO
	o = cO
L:
	bZ = c + 80
	if d&64 == 0 {
		goto M
	}
	aR = j(v(o) >> (uint(base.I64_extend_i32_u(d+-64)) % 64))
	aS = 0
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8))) = aR
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 8, 8))) = aS
	dQ = *I(p.Add(a, v(u(l2))+88))
	b0 = dQ + -1
	*I(p.Add(a, v(u(l2))+88)) = b0
	dR = *I(p.Add(a, v(u(c))+80))
	dS = dR + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))) = b(dS)
	b1 = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = b1 + 1
	dT = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))) = b(dT)
	ay = l1
	aT = ac & x
	aU = o & w
N:
	if ay == 0 {
		ae = aT
		c5 = aU
		goto O
	}
	b7 = ay
	ad = aT
	cW = aU
P:
	b8 = c + 64
	aV = 10
	aW = 0
	z = 32
	cX = j(v(ad) >> (uint(z) % 64))
	aX = 4294967295
	cY = ad & aX
	cZ = aV * cY
	c0 = j(v(cZ)>>(uint(z)%64)) + aV*cX
	c1 = c0&aX + aW*cY
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 8))) = aW*ad + cW*aV + aW*cX + j(v(c0)>>(uint(z)%64)) + j(v(c1)>>(uint(z)%64))
	*J(p.Add(a, u(b8))) = c1<<(uint(z)%64) | cZ&aX
	b9 = c + 48
	aY = *J(p.Add(a, v(u(c))+64))
	A = *J(p.Add(a, v(u(c))+72))
	if d&64 == 0 {
		goto Q
	}
	aZ = j(v(A) >> (uint(base.I64_extend_i32_u(d+-64)) % 64))
	a0 = 0
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 8))) = a0
	ca = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = ca + 1
	dW = *I(p.Add(a, v(u(c))+48))
	dX = dW + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))) = b(dX)
	c3 = A & w
	c4 = aY & x
	cb = b7 + -1
	if cb != 0 {
		b7 = cb
		ad = c4
		cW = c3
		goto P
	}
	ae = c4
	c5 = c3
O:
	cc = c + 32
	a1 = 10
	a2 = 0
	C = 32
	c6 = j(v(ae) >> (uint(C) % 64))
	a3 = 4294967295
	c7 = ae & a3
	c8 = a1 * c7
	c9 = j(v(c8)>>(uint(C)%64)) + a1*c6
	da = c9&a3 + a2*c7
	*J(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 8))) = a2*ae + c5*a1 + a2*c6 + j(v(c9)>>(uint(C)%64)) + j(v(da)>>(uint(C)%64))
	*J(p.Add(a, u(cc))) = da<<(uint(C)%64) | c8&a3
	cd = c + 16
	a4 = *J(p.Add(a, v(u(c))+32))
	D = *J(p.Add(a, v(u(c))+40))
	if d&64 == 0 {
		goto R
	}
	a5 = j(v(D) >> (uint(base.I64_extend_i32_u(d+-64)) % 64))
	a6 = 0
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 8))) = a6
	ce = i(*S(p.Add(a, v(u(c))+16)))
	if 5 < ce {
		goto b
	}
	if ce != 5 {
		goto a
	}
	if a4&x|D&w != 0 {
		goto b
	}
	cf = *I(p.Add(a, v(u(l2))+92))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf+-1)), 0, 1))))
	if cg != 46 {
		ch = cg
		goto S
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf+-2)), 0, 1))))
	ch = dY
S:
	ci = 1
	if ch&129 != ci {
		l = ci
		goto c
	}
	goto b
s:
	if 75 < u(e) {
		goto d
	}
	cz = 0
	if e&64 == 0 {
		goto T
	}
	aH = 0
	aI = f << (uint(base.I64_extend_i32_u(e+-64)) % 64)
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aI
	cB = *J(p.Add(a, u(c)))
	cC = *J(p.Add(a, v(u(c))+8))
	dz = m.G0
	g = dz - 32
	m.G0 = g
	if base.B2i32(cB|cC == 0) == 0 {
		goto U
	}
	aq = 0
V:
	m.G0 = g + 32
	K = aq + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = K
	if u(K) <= u(l1) {
		goto W
	}
	ar = K - l1
	bG = *I(p.Add(a, v(u(l2))+92))
	L = bG - ar
	*I(p.Add(a, v(u(l2))+92)) = L
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if 53 < bH {
		goto n
	}
	if bH != 53 {
		goto o
	}
	if ar == 1 {
		goto X
	}
	as = 1 - ar
Y:
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+as)), 0, 1))))
	if dG != 48 {
		goto n
	}
	bI = as + 1
	if bI != 0 {
		as = bI
		goto Y
	}
X:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-1)), 0, 1))))
	if bJ != 46 {
		bK = bJ
		goto Z
	}
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-2)), 0, 1))))
	bK = dH
Z:
	if bK&129 != 1 {
		goto o
	}
n:
	Fn66433(m, l2, l3)
	a = m.M
o:
	goto a
r:
	if u(e) < 4294967236 {
		goto E
	}
	cp = -1
	bi = 0
	r = base.I64_extend_i32_u(bi - e)
	s = cp<<(uint(r)%64) ^ cp
	Q = f & s
	cq = j(v(f) >> (uint(r) % 64))
	if base.B2i32(cq == 0) == bi {
		goto aa
	}
	al = 0
ab:
	if al != 0 {
		goto ac
	}
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bl
	if base.B2i32(Q == 0) == bl {
		goto ad
	}
	aF = 0
ae:
	ds = *I(p.Add(a, v(u(l2))+88))
	bo = ds + -1
	*I(p.Add(a, v(u(l2))+88)) = bo
	dt = base.I32_wrap_i64(j(v(aF)>>(uint(r)%64))) + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))) = b(dt)
	bp = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = bp + 1
	du = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))) = b(du)
	ao = l1
	aG = aF & s
af:
	if ao == 0 {
		cx = aG
		goto ag
	}
	bv = ao
	cu = aG
ah:
	bw = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = bw + 1
	cv = cu * 10
	dx = base.I32_wrap_i64(j(v(cv)>>(uint(r)%64))) + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))) = b(dx)
	cw = cv & s
	bx = bv + -1
	if bx != 0 {
		bv = bx
		cu = cw
		goto ah
	}
	cx = cw
ag:
	cy = cx * 10
	by = base.I32_extend8_s(base.I32_wrap_i64(j(v(cy) >> (uint(r) % 64))))
	if 5 < by {
		goto b
	}
	if by != 5 {
		goto a
	}
	if cy&s != 0 {
		goto b
	}
	bz = *I(p.Add(a, v(u(l2))+92))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+-1)), 0, 1))))
	if bA != 46 {
		bB = bA
		goto ai
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz+-2)), 0, 1))))
	bB = dy
ai:
	bC = 1
	if bB&129 == bC {
		goto b
	}
	l = bC
	goto c
t:
	P = cm
aj:
	dd = *I(p.Add(a, v(u(l2))+88))
	a8 = dd + -1
	*I(p.Add(a, v(u(l2))+88)) = a8
	cn = 10
	co = base.I64_div_u_s(P, cn)
	de = base.I32_wrap_i64(P-co*cn) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(de)
	if 9 < v(P) {
		P = co
		goto aj
	}
	af = *I(p.Add(a, v(u(l2))+88))
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	a9 = af + -1
	*I(p.Add(a, v(u(l2))+88)) = a9
	dg = *I(p.Add(a, v(u(l2))+92))
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(df)
	dh = *I(p.Add(a, v(u(l2))+88))
	di = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 1, 1))) = b(di)
	ag = dg - af
	goto u
v:
	if l1-E == 0 {
		goto a
	}
	bf = l1 ^ -1 + ag
ak:
	aj = 1
	bg = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = bg + aj
	dl = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))) = b(dl)
	bh = bf + aj
	if bh != 0 {
		bf = bh
		goto ak
	}
	l = aj
	goto c
ac:
	G = al + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = G
	if u(G) <= u(l1) {
		goto al
	}
	am = G - l1
	bq = *I(p.Add(a, v(u(l2))+92))
	H = bq - am
	*I(p.Add(a, v(u(l2))+92)) = H
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if 53 < br {
		goto e
	}
	if br != 53 {
		goto p
	}
	if Q != 0 {
		goto e
	}
	if am == 1 {
		goto am
	}
	an = 1 - am
an:
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq+an)), 0, 1))))
	if dv != 48 {
		goto e
	}
	bs = an + 1
	if bs != 0 {
		an = bs
		goto an
	}
am:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-1)), 0, 1))))
	if bt != 46 {
		bu = bt
		goto ao
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-2)), 0, 1))))
	bu = dw
ao:
	if bu&129 != 1 {
		goto p
	}
e:
	Fn66433(m, l2, l3)
	a = m.M
p:
	goto a
aa:
	R = cq
ap:
	dm = *I(p.Add(a, v(u(l2))+88))
	bj = dm + -1
	*I(p.Add(a, v(u(l2))+88)) = bj
	cr = 10
	cs = base.I64_div_u_s(R, cr)
	dn = base.I32_wrap_i64(R-cs*cr) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))) = b(dn)
	if 9 < v(R) {
		R = cs
		goto ap
	}
	ak = *I(p.Add(a, v(u(l2))+88))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	bk = ak + -1
	*I(p.Add(a, v(u(l2))+88)) = bk
	dp = *I(p.Add(a, v(u(l2))+92))
	*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))) = b(do)
	dq = *I(p.Add(a, v(u(l2))+88))
	dr = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 1, 1))) = b(dr)
	al = dp - ak
	goto ab
ad:
	bm = 0
	ct = Q
aq:
	bn = bm + -1
	aE = ct * 10
	if v(aE) <= v(s) {
		bm = bn
		ct = aE
		goto aq
	}
	*I(p.Add(a, u(l3))) = bn
	aF = aE
	goto ae
al:
	ao = l1 - G
	aG = Q
	goto af
T:
	if e == 0 {
		aH = f
		aI = cz
		goto m
	}
	cA = base.I64_extend_i32_u(e)
	aH = f << (uint(cA) % 64)
	aI = j(v(f)>>(uint(base.I64_extend_i32_u(64-e))%64)) | cz<<(uint(cA)%64)
	goto m
U:
	T = cB
	U = cC
ar:
	cD = 10
	V = 0
	Fn9613(m, g+16, T, U, cD, V)
	a = m.M
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	Fn9611(m, g, cE, cF, cD, V)
	a = m.M
	dA = *I(p.Add(a, v(u(l2))+88))
	bD = dA + -1
	*I(p.Add(a, v(u(l2))+88)) = bD
	d7 = *J(p.Add(a, u(g)))
	dB = base.I32_wrap_i64(T-d7) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))) = b(dB)
	if U == V {
		goto as
	}
	bE = base.B2i32(U != V)
at:
	if bE != 0 {
		T = cE
		U = cF
		goto ar
	}
	ap = *I(p.Add(a, v(u(l2))+88))
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	bF = ap + -1
	*I(p.Add(a, v(u(l2))+88)) = bF
	dD = *I(p.Add(a, v(u(l2))+92))
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))) = b(dC)
	dE = *I(p.Add(a, v(u(l2))+88))
	dF = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 1, 1))) = b(dF)
	aq = dD - ap
	goto V
as:
	bE = base.B2i32(9 < v(T))
	goto at
W:
	if l1-K == 0 {
		goto a
	}
	bL = l1 ^ -1 + aq
au:
	at = 1
	bM = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = bM + at
	dI = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))) = b(dI)
	bN = bL + at
	if bN != 0 {
		bL = bN
		goto au
	}
	l = at
	goto c
F:
	if d == 0 {
		aJ = t
		aK = t
		goto h
	}
	cG = t << (uint(base.I64_extend_i32_u(d)) % 64)
	aJ = cG
	aK = j(v(t)>>(uint(base.I64_extend_i32_u(64-d))%64)) | cG
	goto h
G:
	if d == 0 {
		aL = f
		aM = n
		goto i
	}
	cH = base.I64_extend_i32_u(d)
	aL = n<<(uint(base.I64_extend_i32_u(64-d))%64) | j(v(f)>>(uint(cH)%64))
	aM = j(v(n) >> (uint(cH) % 64))
	goto i
J:
	N = av + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = N
	if u(N) <= u(l1) {
		goto av
	}
	aw = N - l1
	b2 = *I(p.Add(a, v(u(l2))+92))
	O = b2 - aw
	*I(p.Add(a, v(u(l2))+92)) = O
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 53 < b3 {
		goto f
	}
	if b3 != 53 {
		goto q
	}
	if W != 0 {
		goto f
	}
	if aw == 1 {
		goto aw
	}
	ax = 1 - aw
ax:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2+ax)), 0, 1))))
	if dU != 48 {
		goto f
	}
	b4 = ax + 1
	if b4 != 0 {
		ax = b4
		goto ax
	}
aw:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+-1)), 0, 1))))
	if b5 != 46 {
		b6 = b5
		goto ay
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+-2)), 0, 1))))
	b6 = dV
ay:
	if b6&129 != 1 {
		goto q
	}
f:
	Fn66433(m, l2, l3)
	a = m.M
q:
	goto a
H:
	X = cJ
	Y = cK
az:
	cL = 10
	Z = 0
	Fn9613(m, h+16, X, Y, cL, Z)
	a = m.M
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	Fn9611(m, h, cM, cN, cL, Z)
	a = m.M
	dK = *I(p.Add(a, v(u(l2))+88))
	bR = dK + -1
	*I(p.Add(a, v(u(l2))+88)) = bR
	ea = *J(p.Add(a, u(h)))
	dL = base.I32_wrap_i64(X-ea) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))) = b(dL)
	if Y == Z {
		goto aA
	}
	bS = base.B2i32(Y != Z)
aB:
	if bS != 0 {
		X = cM
		Y = cN
		goto az
	}
	au = *I(p.Add(a, v(u(l2))+88))
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	bT = au + -1
	*I(p.Add(a, v(u(l2))+88)) = bT
	dN = *I(p.Add(a, v(u(l2))+92))
	*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))) = b(dM)
	dO = *I(p.Add(a, v(u(l2))+88))
	dP = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 1, 1))) = b(dP)
	av = dN - au
	goto I
aA:
	bS = base.B2i32(9 < v(X))
	goto aB
K:
	bV = 0
	aa = W
	cP = n
aC:
	bW = c + 96
	aN = 10
	aO = 0
	y = 32
	cQ = j(v(aa) >> (uint(y) % 64))
	aP = 4294967295
	cR = aa & aP
	cS = aN * cR
	cT = j(v(cS)>>(uint(y)%64)) + aN*cQ
	cU = cT&aP + aO*cR
	*J(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 8))) = aO*aa + cP*aN + aO*cQ + j(v(cT)>>(uint(y)%64)) + j(v(cU)>>(uint(y)%64))
	*J(p.Add(a, u(bW))) = cU<<(uint(y)%64) | cS&aP
	bX = bV + -1
	aQ = *J(p.Add(a, v(u(c))+96))
	ab = *J(p.Add(a, v(u(c))+104))
	if ab == w {
		goto aD
	}
	bY = base.B2i32(v(ab) <= v(w))
aE:
	if bY != 0 {
		bV = bX
		aa = aQ
		cP = ab
		goto aC
	}
	*I(p.Add(a, u(l3))) = bX
	ac = aQ
	o = ab
	goto L
aD:
	bY = base.B2i32(v(aQ) <= v(x))
	goto aE
M:
	if d == 0 {
		aR = ac
		aS = o
		goto j
	}
	cV = base.I64_extend_i32_u(d)
	aR = o<<(uint(base.I64_extend_i32_u(64-d))%64) | j(v(ac)>>(uint(cV)%64))
	aS = j(v(o) >> (uint(cV) % 64))
	goto j
av:
	ay = l1 - N
	aT = W
	aU = n
	goto N
Q:
	if d == 0 {
		aZ = aY
		a0 = A
		goto k
	}
	c2 = base.I64_extend_i32_u(d)
	aZ = A<<(uint(base.I64_extend_i32_u(64-d))%64) | j(v(aY)>>(uint(c2)%64))
	a0 = j(v(A) >> (uint(c2) % 64))
	goto k
R:
	if d == 0 {
		a5 = a4
		a6 = D
		goto l
	}
	db = base.I64_extend_i32_u(d)
	a5 = D<<(uint(base.I64_extend_i32_u(64-d))%64) | j(v(a4)>>(uint(db)%64))
	a6 = j(v(D) >> (uint(db) % 64))
	goto l
C:
	d6 = aA + 1
	*B(p.Add(a, u(k))) = b(d6)
	goto D
}
